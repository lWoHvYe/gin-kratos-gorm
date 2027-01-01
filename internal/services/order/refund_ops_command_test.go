package order

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/refundops"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

// fakeRefundTaskClient is the narrow AfterSales command surface used by the
// Order refund-ops worker tests. It records every call and can inject
// transient or permanent failures.
type fakeRefundTaskClient struct {
	mu sync.Mutex

	precheckStatus      string
	precheckAmountState string
	precheckAfterStatus string
	precheckEffective   int64
	precheckOwner       string
	precheckLeaseUntil  int64
	precheckErr         error

	applyStatus string
	applyErr    error
	applyFn     func(*pb.RefundTaskApplyCommandRequest) (*pb.RefundTaskCommandReply, error)

	precheckCalls []*pb.RefundTaskPrecheckRequest
	applyCalls    []*pb.RefundTaskApplyCommandRequest
}

func (f *fakeRefundTaskClient) Precheck(_ context.Context, in *pb.RefundTaskPrecheckRequest, _ ...grpc.CallOption) (*pb.RefundTaskCommandReply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.precheckCalls = append(f.precheckCalls, in)
	if f.precheckErr != nil {
		return nil, f.precheckErr
	}
	return &pb.RefundTaskCommandReply{
		RefundId: in.GetRefundId(), Status: f.precheckStatus, AmountState: f.precheckAmountState,
		AfterSaleStatus: f.precheckAfterStatus, EffectiveAmountCent: f.precheckEffective,
		LeaseOwner: f.precheckOwner, LeaseUntilUnix: f.precheckLeaseUntil,
	}, nil
}

func (f *fakeRefundTaskClient) ApplyCommand(_ context.Context, in *pb.RefundTaskApplyCommandRequest, _ ...grpc.CallOption) (*pb.RefundTaskCommandReply, error) {
	f.mu.Lock()
	f.applyCalls = append(f.applyCalls, in)
	fn := f.applyFn
	err := f.applyErr
	status := f.applyStatus
	f.mu.Unlock()
	if fn != nil {
		return fn(in)
	}
	if err != nil {
		return nil, err
	}
	if status == "" {
		status = taskPendingStatus
	}
	return &pb.RefundTaskCommandReply{
		RefundId: in.GetRefundId(), Status: status, Applied: true,
	}, nil
}

func (f *fakeRefundTaskClient) applyCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.applyCalls)
}

type fakeRefundOpsTokenParser struct {
	claims RefundOpsClaims
	err    error
}

func (p *fakeRefundOpsTokenParser) ParseRefundOpsToken(string) (RefundOpsClaims, error) {
	if p.err != nil {
		return RefundOpsClaims{}, p.err
	}
	return p.claims, nil
}

const taskPendingStatus = "PENDING"

type refundOpsScenario struct {
	svc      *Service
	db       *sql.DB
	payments *fakePaymentPort
	ff       *fakeFulfillmentPort
	tasks    *fakeRefundTaskClient
	refundID string
	orderNo  string
	batchID  string
	authID   string
	opID     string
	action   string
}

func newRefundOpsScenario(t *testing.T, orderNo, paymentNo, action, authState string) *refundOpsScenario {
	t.Helper()
	svc, payments, ff, refundID := tccReviewFixture(t, orderNo, paymentNo)
	db := svc.db
	if _, err := svc.TccCancelMarkPaid(context.Background(), &pb.TccPaymentRequest{
		OrderNo: orderNo, PaymentNo: paymentNo, PaidCent: 10000,
	}); err == nil {
		t.Fatal("expected the TCC review to park the batch in MANUAL_HOLD")
	}
	batch := loadTccBatchRow(t, db, orderNo, paymentNo)
	tasks := &fakeRefundTaskClient{precheckStatus: taskPendingStatus}
	svc.refundOpsTokens = &fakeRefundOpsTokenParser{claims: RefundOpsClaims{
		UserID: 77, Roles: []string{"ops"}, TokenID: "tok:test",
	}}
	svc.EnableRefundOpsCommand(tasks, "secret", "")
	sc := &refundOpsScenario{
		svc: svc, db: db, payments: payments, ff: ff, tasks: tasks,
		refundID: refundID, orderNo: orderNo, batchID: batch.BatchID,
		authID: "AUTH-" + orderNo, opID: "OP-" + orderNo, action: action,
	}
	sc.seedAuthorization(t, authState, 10000, time.Now().Add(time.Hour), sql.NullTime{})
	return sc
}

func (sc *refundOpsScenario) seedAuthorization(t *testing.T, state string, amount int64, expires time.Time, usedAt sql.NullTime) {
	t.Helper()
	var authorizedAt, reviewedAt any
	if state != refundOpsDraft {
		authorizedAt = time.Now()
	}
	if state == refundOpsSecondApproved {
		reviewedAt = time.Now()
	}
	ownerApproval := ""
	if sc.action == refundOpsActionAbandon {
		ownerApproval = "OWNER-APPROVAL"
	}
	if _, err := sc.db.Exec(`INSERT INTO refund_ops_authorizations
		(authorization_id, op_id, action, refund_id, order_no, group_no, after_sale_no, batch_id,
		 amount_cent, state, operator_id, reason_code, evidence_ref, ticket, owner_approval_ref,
		 authorized_at, reviewed_at, expires_at, used_at, version, created_at, updated_at)
		VALUES (?,?,?,?,?,'G1',?,?,?,?,?, 'RC',?,?,?,?,?,?,?, 1,
		        DATE_SUB(NOW(3), INTERVAL 1 HOUR), NOW(3))`,
		sc.authID, sc.opID, sc.action, sc.refundID, sc.orderNo, sc.refundID, sc.batchID, amount, state, 77,
		"S6:NO_WAYBILL:"+sc.orderNo+"/G1",
		"RVW:"+sc.refundID, ownerApproval, authorizedAt, reviewedAt, expires.UTC(), usedAt); err != nil {
		t.Fatalf("seed refund ops authorization: %v", err)
	}
	if state != refundOpsDraft {
		if _, err := sc.db.Exec(`INSERT INTO refund_ops_approvals
			(authorization_id, role, user_id, token_id, approved_at) VALUES (?, 'authorizer', 11, 'tok:authorizer', NOW(3))`,
			sc.authID); err != nil {
			t.Fatalf("seed refund ops authorizer: %v", err)
		}
	}
}

func (sc *refundOpsScenario) executeExpectConflict(t *testing.T) {
	t.Helper()
	if _, err := sc.svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{
		Token: "ops-token", AuthorizationId: sc.authID,
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("Execute = %v, want conflict", err)
	}
}

func (sc *refundOpsScenario) execute(t *testing.T) *pb.RefundOpsActionReply {
	t.Helper()
	reply, err := sc.svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{
		Token: "ops-token", AuthorizationId: sc.authID,
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	return reply
}

func (sc *refundOpsScenario) runWorker(t *testing.T) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := sc.svc.runRefundOpsCommandsOnce(context.Background(), sc.db, logger); err != nil {
		t.Fatalf("refund-ops worker: %v", err)
	}
}

func (sc *refundOpsScenario) commandStatus(t *testing.T) (status, lastError string, attempts int) {
	t.Helper()
	var lease sql.NullTime
	if err := sc.db.QueryRow(`SELECT status, last_error, attempts, lease_until
		FROM refund_ops_commands WHERE op_id = ?`, sc.opID).
		Scan(&status, &lastError, &attempts, &lease); err != nil {
		t.Fatalf("load refund ops command: %v", err)
	}
	return status, lastError, attempts
}

func (sc *refundOpsScenario) authState(t *testing.T) (state string, used bool, version int64) {
	t.Helper()
	var usedAt sql.NullTime
	if err := sc.db.QueryRow(`SELECT state, used_at, version FROM refund_ops_authorizations
		WHERE authorization_id = ?`, sc.authID).Scan(&state, &usedAt, &version); err != nil {
		t.Fatalf("load refund ops authorization: %v", err)
	}
	return state, usedAt.Valid, version
}

func refundOpsActionResult(t *testing.T, db *sql.DB, opID, branch string) (string, bool) {
	t.Helper()
	var result string
	err := db.QueryRow(`SELECT result FROM refund_ops_actions WHERE op_id = ? AND branch = ?`, opID, branch).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false
	}
	if err != nil {
		t.Fatalf("load refund ops action %s: %v", branch, err)
	}
	return result, true
}

func refundOpsAdmission(t *testing.T, db *sql.DB, refundID string) (result, state string, version int64) {
	t.Helper()
	if err := db.QueryRow(`SELECT result, state, version FROM order_refund_admissions WHERE refund_id = ?`, refundID).
		Scan(&result, &state, &version); err != nil {
		t.Fatalf("load refund admission: %v", err)
	}
	return result, state, version
}

func refundOpsBatch(t *testing.T, db *sql.DB, batchID string) (state, lastError string, version int64) {
	t.Helper()
	if err := db.QueryRow(`SELECT state, last_error, version FROM refund_batches WHERE batch_id = ?`, batchID).
		Scan(&state, &lastError, &version); err != nil {
		t.Fatalf("load refund batch: %v", err)
	}
	return state, lastError, version
}

func refundOpsApplicationState(t *testing.T, db *sql.DB, refundID string) string {
	t.Helper()
	var state string
	if err := db.QueryRow(`SELECT state FROM refund_applications WHERE refund_id = ?`, refundID).Scan(&state); err != nil {
		t.Fatalf("load refund application: %v", err)
	}
	return state
}

func TestRefundOpsExecuteEnqueuesRearmCommand(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-EXEC-1", "PAY-OPS-EXEC-1", refundOpsActionRearm, refundOpsApproved)
	reply := sc.execute(t)
	if reply.GetState() != refundOpsExecuting {
		t.Fatalf("Execute state = %s, want EXECUTING", reply.GetState())
	}
	state, used, version := sc.authState(t)
	if state != refundOpsExecuting || !used {
		t.Fatalf("authorization = %s used=%v, want EXECUTING used", state, used)
	}
	if version != 2 {
		t.Fatalf("authorization version = %d, want 2", version)
	}
	status, _, attempts := sc.commandStatus(t)
	if status != refundOpsCommandPending || attempts != 0 {
		t.Fatalf("command = %s attempts=%d, want PENDING/0", status, attempts)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchEnqueue); !ok || result != refundOpsResultOK {
		t.Fatalf("ENQUEUE action = %q ok=%v, want OK", result, ok)
	}
	if _, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); ok {
		t.Fatal("Execute must not apply the Order side")
	}
	if _, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); ok {
		t.Fatal("Execute must not call AfterSales")
	}
	if got := sc.tasks.applyCount(); got != 0 {
		t.Fatalf("ApplyCommand calls after Execute = %d, want 0", got)
	}
}

func TestRefundOpsExecuteRejectsIneligibleAuthorization(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-EXEC-2", "PAY-OPS-EXEC-2", refundOpsActionRearm, refundOpsApproved)
	// Replace the seeded APPROVED authorization with each rejection case.
	cases := []struct {
		name       string
		action     string
		state      string
		amount     int64
		expires    time.Time
		used       bool
		authSuffix string
	}{
		{"draft", refundOpsActionRearm, refundOpsDraft, 10000, time.Now().Add(time.Hour), false, "DRAFT"},
		{"expired", refundOpsActionRearm, refundOpsApproved, 10000, time.Now().Add(-time.Minute), false, "EXPIRED"},
		{"already-used", refundOpsActionRearm, refundOpsApproved, 10000, time.Now().Add(time.Hour), true, "USED"},
		{"needs-second-approval", refundOpsActionRearm, refundOpsApproved, 100000, time.Now().Add(time.Hour), false, "SECOND"},
		{"revoked", refundOpsActionRearm, refundOpsRevoked, 10000, time.Now().Add(time.Hour), false, "REVOKED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc.action = tc.action
			sc.authID = "AUTH-" + sc.orderNo + "-" + tc.authSuffix
			sc.opID = "OP-" + sc.orderNo + "-" + tc.authSuffix
			usedAt := sql.NullTime{}
			if tc.used {
				usedAt = sql.NullTime{Time: time.Now(), Valid: true}
			}
			sc.seedAuthorization(t, tc.state, tc.amount, tc.expires, usedAt)
			_, err := sc.svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{
				Token: "ops-token", AuthorizationId: sc.authID,
			})
			if !apperr.IsCode(err, apperr.CodeConflict) {
				t.Fatalf("Execute %s = %v, want CONFLICT", tc.name, err)
			}
			var commands int
			if err := sc.db.QueryRow(`SELECT COUNT(*) FROM refund_ops_commands WHERE op_id = ?`, sc.opID).Scan(&commands); err != nil {
				t.Fatal(err)
			}
			if commands != 0 {
				t.Fatalf("%s enqueued %d commands, want 0", tc.name, commands)
			}
		})
	}
}

func TestRefundOpsExecuteRequiresOpsAdminRole(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-EXEC-3", "PAY-OPS-EXEC-3", refundOpsActionRearm, refundOpsApproved)
	sc.svc.refundOpsTokens = &fakeRefundOpsTokenParser{claims: RefundOpsClaims{
		UserID: 9, Roles: []string{"finance"}, TokenID: "tok:finance",
	}}
	if _, err := sc.svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{
		Token: "finance-token", AuthorizationId: sc.authID,
	}); !apperr.IsCode(err, apperr.CodePermissionDenied) {
		t.Fatalf("Execute with finance role = %v, want PERMISSION_DENIED", err)
	}
}

func TestRefundOpsExecuteFailsClosedWithoutCommandConfig(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-EXEC-4", "PAY-OPS-EXEC-4", refundOpsActionRearm, refundOpsApproved)
	sc.svc.EnableRefundOpsCommand(nil, "", "")
	if _, err := sc.svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{
		Token: "ops-token", AuthorizationId: sc.authID,
	}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("Execute without config = %v, want UNAVAILABLE", err)
	}
}

func seedRefundOpsCommand(t *testing.T, db *sql.DB, opID, authID, action, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO refund_ops_commands
		(op_id, authorization_id, action, payload, status, attempts, next_at,
		 lease_owner, lease_until, last_error, created_at, updated_at)
		VALUES (?,?,?,?,?,0,NOW(3),'',NULL,'',NOW(3),NOW(3))`,
		opID, authID, action, `{"refund_id":"r"}`, status); err != nil {
		t.Fatalf("seed refund ops command: %v", err)
	}
}

func seedRefundOpsAction(t *testing.T, db *sql.DB, opID, authID, action, branch, result string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO refund_ops_actions
		(op_id, authorization_id, action, branch, refund_id, before_version, after_version,
		 before_state, after_state, operator_id, result, detail, created_at)
		VALUES (?,?,?,?,'',0,0,'','',77,?,'seed',NOW(3))`,
		opID, authID, action, branch, result); err != nil {
		t.Fatalf("seed refund ops action: %v", err)
	}
}

func TestRefundOpsRetryRequiresAllThreeStates(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-RETRY-1", "PAY-OPS-RETRY-1", refundOpsActionRearm, refundOpsUnknown)
	seedRefundOpsCommand(t, sc.db, sc.opID, sc.authID, refundOpsActionRearm, refundOpsCommandFailed)
	seedRefundOpsAction(t, sc.db, sc.opID, sc.authID, refundOpsActionRearm, refundOpsBranchOrderApply, refundOpsResultOK)

	reply, err := sc.svc.Retry(context.Background(), &pb.RefundOpsRetryRequest{
		Token: "ops-token", AuthorizationId: sc.authID,
	})
	if err != nil {
		t.Fatalf("Retry: %v", err)
	}
	if reply.GetState() != refundOpsUnknown {
		t.Fatalf("Retry state = %s, want UNKNOWN", reply.GetState())
	}
	status, _, _ := sc.commandStatus(t)
	if status != refundOpsCommandPending {
		t.Fatalf("command = %s, want PENDING", status)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchRetry); !ok || result != refundOpsResultOK {
		t.Fatalf("RETRY action = %q ok=%v, want OK", result, ok)
	}
	state, _, _ := sc.authState(t)
	if state != refundOpsUnknown {
		t.Fatalf("authorization = %s, want UNKNOWN until the worker completes", state)
	}
}

func TestRefundOpsRetryRejectsOtherStates(t *testing.T) {
	cases := []struct {
		name          string
		authState     string
		commandStatus string
		applyResult   string
		addApply      bool
	}{
		{"auth-not-unknown", refundOpsExecuting, refundOpsCommandFailed, refundOpsResultOK, true},
		{"command-not-failed", refundOpsUnknown, refundOpsCommandDone, refundOpsResultOK, true},
		{"order-apply-missing", refundOpsUnknown, refundOpsCommandFailed, "", false},
		{"order-apply-rejected", refundOpsUnknown, refundOpsCommandFailed, refundOpsResultRejected, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newRefundOpsScenario(t, "ORD-OPS-RETRY-"+tc.name, "PAY-OPS-RETRY-"+tc.name, refundOpsActionRearm, tc.authState)
			seedRefundOpsCommand(t, sc.db, sc.opID, sc.authID, refundOpsActionRearm, tc.commandStatus)
			if tc.addApply {
				seedRefundOpsAction(t, sc.db, sc.opID, sc.authID, refundOpsActionRearm, refundOpsBranchOrderApply, tc.applyResult)
			}
			_, err := sc.svc.Retry(context.Background(), &pb.RefundOpsRetryRequest{
				Token: "ops-token", AuthorizationId: sc.authID,
			})
			if !apperr.IsCode(err, apperr.CodeConflict) {
				t.Fatalf("Retry %s = %v, want CONFLICT", tc.name, err)
			}
		})
	}
}

func TestRefundOpsWorkerRearmCompletesOrderAndAfterSales(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-REARM-1", "PAY-OPS-REARM-1", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	admissionResult, admissionState, admissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	batchState, _, _ := refundOpsBatch(t, sc.db, sc.batchID)
	if admissionResult != refundReviewRequired || admissionState != refundPending {
		t.Fatalf("precondition admission = %s/%s", admissionResult, admissionState)
	}
	if batchState != refundBatchManualHold {
		t.Fatalf("precondition batch = %s", batchState)
	}

	sc.runWorker(t)

	admissionResult, admissionState, afterAdmissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	if admissionResult != refundPending || admissionState != refundPending {
		t.Fatalf("admission = %s/%s, want PENDING_REMOTE/PENDING_REMOTE", admissionResult, admissionState)
	}
	if afterAdmissionVersion != admissionVersion+1 {
		t.Fatalf("admission version = %d, want %d", afterAdmissionVersion, admissionVersion+1)
	}
	batchState, _, _ = refundOpsBatch(t, sc.db, sc.batchID)
	if batchState != refundBatchAdmitting {
		t.Fatalf("batch = %s, want ADMITTING", batchState)
	}
	if appState := refundOpsApplicationState(t, sc.db, sc.refundID); appState != refundApplicationPending {
		t.Fatalf("application = %s, want PENDING", appState)
	}
	if state, used, _ := sc.authState(t); state != refundOpsExecuted || !used {
		t.Fatalf("authorization = %s used=%v, want EXECUTED used", state, used)
	}
	status, lastError, _ := sc.commandStatus(t)
	if status != refundOpsCommandDone || lastError != "" {
		t.Fatalf("command = %s last_error=%q, want DONE/empty", status, lastError)
	}
	for _, branch := range []string{refundOpsBranchEnqueue, refundOpsBranchOrderApply, refundOpsBranchAfterSalesApply} {
		if result, ok := refundOpsActionResult(t, sc.db, sc.opID, branch); !ok || result != refundOpsResultOK {
			t.Fatalf("%s action = %q ok=%v, want OK", branch, result, ok)
		}
	}
	if got := sc.tasks.applyCount(); got != 1 {
		t.Fatalf("ApplyCommand calls = %d, want 1", got)
	}
	call := sc.tasks.applyCalls[0]
	if call.GetOpId() != sc.opID || call.GetRefundId() != sc.refundID || call.GetAction() != refundOpsActionRearm {
		t.Fatalf("ApplyCommand request = %+v", call)
	}
	claims, err := refundops.Verify("secret", "", call.GetToken(), time.Now())
	if err != nil {
		t.Fatalf("signed token did not verify: %v", err)
	}
	if claims.OpID != sc.opID || claims.AuthorizationID != sc.authID ||
		claims.RefundID != sc.refundID || claims.Action != refundOpsActionRearm || claims.Branch != "APPLY" {
		t.Fatalf("token claims = %+v", claims)
	}
}

func TestRefundOpsWorkerAbandonCompletesOrderAndAfterSales(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-ABANDON-1", "PAY-OPS-ABANDON-1", refundOpsActionAbandon, refundOpsApproved)
	admissionResult, admissionState, admissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	sc.execute(t)
	sc.tasks.applyStatus = "FAILED_PERMANENT"
	sc.runWorker(t)

	if appState := refundOpsApplicationState(t, sc.db, sc.refundID); appState != "FAILED_PERMANENT" {
		t.Fatalf("application = %s, want FAILED_PERMANENT", appState)
	}
	batchState, lastError, _ := refundOpsBatch(t, sc.db, sc.batchID)
	if batchState != refundBatchManualHold {
		t.Fatalf("batch = %s, want MANUAL_HOLD", batchState)
	}
	if !strings.HasPrefix(lastError, "REFUND_OPS_ABANDON") {
		t.Fatalf("batch last_error = %q, want REFUND_OPS_ABANDON detail", lastError)
	}
	// Abandon must not write the admission.
	afterResult, afterState, afterVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	if afterResult != admissionResult || afterState != admissionState || afterVersion != admissionVersion {
		t.Fatalf("admission changed to %s/%s v%d, want %s/%s v%d",
			afterResult, afterState, afterVersion, admissionResult, admissionState, admissionVersion)
	}
	if state, _, _ := sc.authState(t); state != refundOpsExecuted {
		t.Fatalf("authorization = %s, want EXECUTED", state)
	}
	if status, _, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("command = %s, want DONE", status)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultOK {
		t.Fatalf("ORDER_APPLY action = %q ok=%v, want OK", result, ok)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); !ok || result != refundOpsResultOK {
		t.Fatalf("AFTERSALES_APPLY action = %q ok=%v, want OK", result, ok)
	}
	var detail string
	if err := sc.db.QueryRow(`SELECT detail FROM refund_ops_actions
		WHERE op_id = ? AND branch = ?`, sc.opID, refundOpsBranchAfterSalesApply).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, "FAILED_PERMANENT") {
		t.Fatalf("AFTERSALES_APPLY detail = %q, want the task FAILED_PERMANENT", detail)
	}
	if got := sc.tasks.applyCount(); got != 1 || sc.tasks.applyCalls[0].GetAction() != refundOpsActionAbandon {
		t.Fatalf("ApplyCommand calls = %d action=%s", got, sc.tasks.applyCalls[0].GetAction())
	}
}

func TestRefundOpsWorkerPermanentApplyFailureIsUnknownThenRetry(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-UNKNOWN-1", "PAY-OPS-UNKNOWN-1", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	sc.tasks.applyErr = apperr.Conflict("REFUND_OPS_TASK_STATE: task moved")
	sc.runWorker(t)

	if state, _, _ := sc.authState(t); state != refundOpsUnknown {
		t.Fatalf("authorization = %s, want UNKNOWN", state)
	}
	status, lastError, _ := sc.commandStatus(t)
	if status != refundOpsCommandFailed || lastError == "" {
		t.Fatalf("command = %s last_error=%q, want FAILED with detail", status, lastError)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultOK {
		t.Fatalf("ORDER_APPLY action = %q ok=%v, want OK", result, ok)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); !ok || result != refundOpsResultUnknown {
		t.Fatalf("AFTERSALES_APPLY action = %q ok=%v, want UNKNOWN", result, ok)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApplyRetry); ok && result != refundOpsResultOK {
		t.Fatalf("AFTERSALES_APPLY_RETRY action = %q, want OK", result)
	}
	// The Order side stays applied; UNKNOWN is not rolled back.
	if result, state, _ := refundOpsAdmission(t, sc.db, sc.refundID); result != refundPending || state != refundPending {
		t.Fatalf("admission after UNKNOWN = %s/%s, want PENDING_REMOTE/PENDING_REMOTE", result, state)
	}

	// Retry only re-applies AfterSales: no Order CAS is repeated.
	if _, err := sc.svc.Retry(context.Background(), &pb.RefundOpsRetryRequest{
		Token: "ops-token", AuthorizationId: sc.authID,
	}); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	sc.tasks.applyErr = nil
	sc.tasks.applyStatus = taskPendingStatus
	sc.runWorker(t)

	if state, _, _ := sc.authState(t); state != refundOpsExecuted {
		t.Fatalf("authorization after retry = %s, want EXECUTED", state)
	}
	if status, _, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("command after retry = %s, want DONE", status)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApplyRetry); !ok || result != refundOpsResultOK {
		t.Fatalf("AFTERSALES_APPLY_RETRY action = %q ok=%v, want OK", result, ok)
	}
	if got := sc.tasks.applyCount(); got != 2 {
		t.Fatalf("ApplyCommand calls = %d, want 2 (failure + retry)", got)
	}
}

func TestRefundOpsWorkerTransientFailureRetriesWithoutReapplyingOrder(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-TRANSIENT-1", "PAY-OPS-TRANSIENT-1", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	sc.tasks.applyErr = apperr.Unavailable("aftersales down", nil)
	sc.runWorker(t)

	status, lastError, _ := sc.commandStatus(t)
	if status != refundOpsCommandPending || lastError == "" {
		t.Fatalf("command = %s last_error=%q, want PENDING with retry detail", status, lastError)
	}
	if state, _, _ := sc.authState(t); state != refundOpsExecuting {
		t.Fatalf("authorization = %s, want EXECUTING while retrying", state)
	}
	_, _, admissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	_, _, batchVersion := refundOpsBatch(t, sc.db, sc.batchID)
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultOK {
		t.Fatalf("ORDER_APPLY action = %q ok=%v, want OK", result, ok)
	}
	if _, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); ok {
		t.Fatal("transient failure must not append AFTERSALES_APPLY")
	}

	// Make the backoff due and retry: the Order CAS is not repeated.
	if _, err := sc.db.Exec(`UPDATE refund_ops_commands SET next_at = NOW(3) WHERE op_id = ?`, sc.opID); err != nil {
		t.Fatal(err)
	}
	sc.tasks.applyErr = nil
	sc.runWorker(t)

	if status, _, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("command after retry = %s, want DONE", status)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); !ok || result != refundOpsResultOK {
		t.Fatalf("AFTERSALES_APPLY action = %q ok=%v, want OK", result, ok)
	}
	if state, _, _ := sc.authState(t); state != refundOpsExecuted {
		t.Fatalf("authorization after retry = %s, want EXECUTED", state)
	}
	if _, _, afterVersion := refundOpsAdmission(t, sc.db, sc.refundID); afterVersion != admissionVersion {
		t.Fatalf("admission version changed %d -> %d; Order CAS was repeated", admissionVersion, afterVersion)
	}
	if _, _, afterVersion := refundOpsBatch(t, sc.db, sc.batchID); afterVersion != batchVersion {
		t.Fatalf("batch version changed %d -> %d; Order CAS was repeated", batchVersion, afterVersion)
	}
	if got := sc.tasks.applyCount(); got != 2 {
		t.Fatalf("ApplyCommand calls = %d, want 2", got)
	}
}

func TestRefundOpsWorkerHonorsCommandLease(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-LEASE-1", "PAY-OPS-LEASE-1", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	// An active lease belongs to another worker: this pass must not claim it.
	if _, err := sc.db.Exec(`UPDATE refund_ops_commands
		SET status = ?, lease_owner = 'other-worker',
		    lease_until = DATE_ADD(NOW(3), INTERVAL 1 MINUTE)
		WHERE op_id = ?`, refundOpsCommandProcessing, sc.opID); err != nil {
		t.Fatal(err)
	}
	sc.runWorker(t)
	if status, _, _ := sc.commandStatus(t); status != refundOpsCommandProcessing {
		t.Fatalf("active lease command = %s, want PROCESSING untouched", status)
	}
	if got := sc.tasks.applyCount(); got != 0 {
		t.Fatalf("ApplyCommand calls with active lease = %d, want 0", got)
	}
	if _, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); ok {
		t.Fatal("active lease must not apply the Order side")
	}
	// An expired lease is claimable and the worker completes the command.
	if _, err := sc.db.Exec(`UPDATE refund_ops_commands
		SET lease_until = DATE_SUB(NOW(3), INTERVAL 1 SECOND) WHERE op_id = ?`, sc.opID); err != nil {
		t.Fatal(err)
	}
	sc.runWorker(t)
	if status, _, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("expired lease command = %s, want DONE", status)
	}
	if got := sc.tasks.applyCount(); got != 1 {
		t.Fatalf("ApplyCommand calls after lease expiry = %d, want 1", got)
	}
}

func TestRefundOpsWorkerPrecheckRejectsWithZeroBusinessWrites(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*refundOpsScenario)
	}{
		{"payment-succeeded", func(sc *refundOpsScenario) {
			sc.payments.refundFacts = map[string]*pb.Refund{
				sc.refundID: {RefundId: sc.refundID, Status: tccRefundStatusSucceeded, AmountCent: 10000},
			}
		}},

		{"task-terminal", func(sc *refundOpsScenario) {
			sc.tasks.precheckStatus = "DONE"
		}},
		{"task-active-lease", func(sc *refundOpsScenario) {
			sc.tasks.precheckOwner = "other"
			sc.tasks.precheckLeaseUntil = time.Now().Add(time.Minute).Unix()
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newRefundOpsScenario(t, "ORD-OPS-PRE-"+tc.name, "PAY-OPS-PRE-"+tc.name, refundOpsActionRearm, refundOpsApproved)
			admissionResult, admissionState, admissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
			batchState, _, batchVersion := refundOpsBatch(t, sc.db, sc.batchID)
			sc.execute(t)
			tc.setup(sc)
			sc.runWorker(t)

			status, lastError, _ := sc.commandStatus(t)
			if status != refundOpsCommandFailed || lastError == "" {
				t.Fatalf("command = %s last_error=%q, want FAILED with reason", status, lastError)
			}
			if state, _, _ := sc.authState(t); state != refundOpsUnknown {
				t.Fatalf("authorization = %s, want UNKNOWN", state)
			}
			if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultRejected {
				t.Fatalf("ORDER_APPLY action = %q ok=%v, want REJECTED", result, ok)
			}
			if _, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); ok {
				t.Fatal("precheck rejection must not call AfterSales")
			}
			if got := sc.tasks.applyCount(); got != 0 {
				t.Fatalf("ApplyCommand calls = %d, want 0", got)
			}
			if result, state, version := refundOpsAdmission(t, sc.db, sc.refundID); result != admissionResult ||
				state != admissionState || version != admissionVersion {
				t.Fatalf("admission = %s/%s v%d, want %s/%s v%d",
					result, state, version, admissionResult, admissionState, admissionVersion)
			}
			if state, _, version := refundOpsBatch(t, sc.db, sc.batchID); state != batchState || version != batchVersion {
				t.Fatalf("batch = %s v%d, want %s v%d", state, version, batchState, batchVersion)
			}
			if appState := refundOpsApplicationState(t, sc.db, sc.refundID); appState != refundApplicationPending {
				t.Fatalf("application = %s, want PENDING", appState)
			}
		})
	}
}

func TestRefundOpsWorkerFailsClosedWithoutCommandConfig(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-CONFIG-1", "PAY-OPS-CONFIG-1", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	sc.svc.EnableRefundOpsCommand(nil, "secret", "")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := sc.svc.runRefundOpsCommandsOnce(context.Background(), sc.db, logger); err == nil {
		t.Fatal("worker without the AfterSales client did not fail closed")
	}
	if status, _, _ := sc.commandStatus(t); status != refundOpsCommandPending {
		t.Fatalf("command = %s, want untouched PENDING", status)
	}
}

func TestRefundOpsWorkerRearmAllowsShipped(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-REARM-SHIPPED", "PAY-OPS-REARM-SHIPPED", refundOpsActionRearm, refundOpsApproved)
	sc.ff.shipments = []*pb.Shipment{{
		ShipmentNo: "SHIP-REARM", OrderNo: sc.orderNo,
		FulfillmentGroupNo: "G1", Status: "SHIPPED",
	}}
	if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations SET evidence_ref = 'S6:SHIP-REARM' WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	sc.execute(t)
	sc.runWorker(t)
	if status, lastError, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("command = %s last_error=%q, want DONE", status, lastError)
	}
	if result, state, _ := refundOpsAdmission(t, sc.db, sc.refundID); result != refundPending || state != refundPending {
		t.Fatalf("admission = %s/%s, want PENDING_REMOTE/PENDING_REMOTE", result, state)
	}
	if state, _, _ := refundOpsBatch(t, sc.db, sc.batchID); state != refundBatchAdmitting {
		t.Fatalf("batch = %s, want ADMITTING", state)
	}
	if sc.tasks.applyCount() != 1 {
		t.Fatalf("ApplyCommand calls = %d, want 1", sc.tasks.applyCount())
	}
}

func TestRefundOpsExecuteAbandonRejectsShipped(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-ABANDON-SHIPPED", "PAY-OPS-ABANDON-SHIPPED", refundOpsActionAbandon, refundOpsApproved)
	sc.ff.shipments = []*pb.Shipment{{
		ShipmentNo: "SHIP-ABANDON", OrderNo: sc.orderNo,
		FulfillmentGroupNo: "G1", Status: "SHIPPED",
	}}
	admissionResult, admissionState, admissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	sc.executeExpectConflict(t)
	if state, used, _ := sc.authState(t); state != refundOpsApproved || used {
		t.Fatalf("authorization = %s used=%v, want APPROVED/unused", state, used)
	}
	if sc.tasks.applyCount() != 0 {
		t.Fatalf("ApplyCommand calls = %d, want 0", sc.tasks.applyCount())
	}
	if result, state, version := refundOpsAdmission(t, sc.db, sc.refundID); result != admissionResult ||
		state != admissionState || version != admissionVersion {
		t.Fatalf("admission changed by rejected abandon: %s/%s v%d", result, state, version)
	}
}

func TestRefundOpsWorkerTccOrderOnlySkipsAfterSales(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-TCC-SKIP", "PAY-OPS-TCC-SKIP", refundOpsActionRearm, refundOpsApproved)
	if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations SET after_sale_no = '' WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	sc.execute(t)
	sc.runWorker(t)
	if status, lastError, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("command = %s last_error=%q, want DONE", status, lastError)
	}
	if got := sc.tasks.applyCount(); got != 0 {
		t.Fatalf("ApplyCommand calls = %d, want 0 for a TCC/legacy command", got)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchAfterSalesApply); !ok || result != refundOpsResultSkipped {
		t.Fatalf("AFTERSALES_APPLY action = %q ok=%v, want SKIPPED", result, ok)
	}
	if state, _, _ := sc.authState(t); state != refundOpsExecuted {
		t.Fatalf("authorization = %s, want EXECUTED", state)
	}
}

func TestRefundOpsWorkerOrdinaryAbandonAdmissionOnly(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-ORD-ABANDON", "PAY-OPS-ORD-ABANDON", refundOpsActionAbandon, refundOpsApproved)
	// Ordinary REVIEW has no refund_applications row and no TCC batch.
	if _, err := sc.db.Exec(`DELETE FROM refund_applications WHERE refund_id = ?`, sc.refundID); err != nil {
		t.Fatal(err)
	}
	if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations SET batch_id = '' WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	admissionResult, admissionState, admissionVersion := refundOpsAdmission(t, sc.db, sc.refundID)
	sc.execute(t)
	sc.runWorker(t)
	if status, lastError, _ := sc.commandStatus(t); status != refundOpsCommandDone {
		t.Fatalf("command = %s last_error=%q, want DONE", status, lastError)
	}
	if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultOK {
		t.Fatalf("ORDER_APPLY action = %q ok=%v, want OK", result, ok)
	}
	if result, state, version := refundOpsAdmission(t, sc.db, sc.refundID); result != admissionResult ||
		state != admissionState || version != admissionVersion {
		t.Fatalf("admission = %s/%s v%d, want unchanged %s/%s v%d", result, state, version, admissionResult, admissionState, admissionVersion)
	}
	if got := sc.tasks.applyCount(); got != 1 {
		t.Fatalf("ApplyCommand calls = %d, want 1 (AfterSales owns the task)", got)
	}
}

func TestRefundOpsWorkerRejectsForeignBatch(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-BATCH-MISMATCH", "PAY-OPS-BATCH-MISMATCH", refundOpsActionRearm, refundOpsApproved)
	if _, err := sc.db.Exec(`INSERT INTO refund_batches
		(batch_id, source, order_no, payment_no, attempt_seq, state, version, created_at, updated_at)
		VALUES ('FOREIGN-BATCH', 'tcc', ?, ?, 1, 'MANUAL_HOLD', 1, NOW(3), NOW(3))`,
		sc.orderNo, "PAY-OTHER"); err != nil {
		t.Fatal(err)
	}
	if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations SET batch_id = 'FOREIGN-BATCH' WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	sc.executeExpectConflict(t)
	var count int
	if err := sc.db.QueryRow(`SELECT COUNT(*) FROM refund_ops_commands WHERE op_id = ?`, sc.opID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched batch enqueued %d commands", count)
	}
}

func TestRefundOpsExecutePrecheckRejectsUnsafeTarget(t *testing.T) {
	cases := []struct {
		name   string
		action string
		setup  func(*refundOpsScenario)
	}{
		{"payment-succeeded", refundOpsActionRearm, func(sc *refundOpsScenario) {
			sc.payments.refundFacts = map[string]*pb.Refund{
				sc.refundID: {RefundId: sc.refundID, Status: tccRefundStatusSucceeded, AmountCent: 10000},
			}
		}},
		{"task-terminal", refundOpsActionRearm, func(sc *refundOpsScenario) {
			sc.tasks.precheckStatus = "DONE"
		}},
		{"shipment-shipped-abandon", refundOpsActionAbandon, func(sc *refundOpsScenario) {
			sc.ff.shipments = []*pb.Shipment{{
				ShipmentNo: "SHIP-PRECHECK", OrderNo: sc.orderNo,
				FulfillmentGroupNo: "G1", Status: "SHIPPED",
			}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newRefundOpsScenario(t, "ORD-OPS-EXEC-PRE-"+tc.name, "PAY-OPS-EXEC-PRE-"+tc.name, tc.action, refundOpsApproved)
			tc.setup(sc)
			sc.executeExpectConflict(t)
			if state, used, _ := sc.authState(t); state != refundOpsApproved || used {
				t.Fatalf("authorization = %s used=%v, want APPROVED/unused", state, used)
			}
			var count int
			if err := sc.db.QueryRow(`SELECT COUNT(*) FROM refund_ops_commands WHERE op_id = ?`, sc.opID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("unsafe target enqueued %d commands", count)
			}
		})
	}
}

func TestRefundOpsExecuteRejectsEmptyBatchWithApplication(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-EMPTY-BATCH", "PAY-OPS-EMPTY-BATCH", refundOpsActionRearm, refundOpsApproved)
	if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations SET batch_id = '' WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	sc.executeExpectConflict(t)
	var count int
	if err := sc.db.QueryRow(`SELECT COUNT(*) FROM refund_ops_commands WHERE op_id = ?`, sc.opID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("empty batch enqueued %d commands", count)
	}
}

func TestRefundOpsExecuteRejectsBatchWithoutApplication(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-NO-APP", "PAY-OPS-NO-APP", refundOpsActionRearm, refundOpsApproved)
	if _, err := sc.db.Exec(`DELETE FROM refund_applications WHERE refund_id = ?`, sc.refundID); err != nil {
		t.Fatal(err)
	}
	sc.executeExpectConflict(t)
	if state, used, _ := sc.authState(t); state != refundOpsApproved || used {
		t.Fatalf("authorization = %s used=%v, want APPROVED/unused", state, used)
	}
}

func TestRefundOpsExecuteRejectsOrdinaryMissingAfterSaleNo(t *testing.T) {
	// An ordinary refund id is neither tcc: nor legacy: and has no batch; the
	// missing after_sale_no must be rejected, not silently treated as Order-only.
	db := orderTestDB(t)
	svc := settlementService(db)
	svc.EnableSettlementClients(&fakePaymentPort{}, &fakeFulfillmentPort{})
	svc.EnableRefundOpsCommand(&fakeRefundTaskClient{precheckStatus: taskPendingStatus}, "secret", "")
	seedSettlementOrder(t, db, "ORD-OPS-ORDINARY", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`UPDATE orders SET settlement_payment_no = 'PAY-ORDINARY' WHERE order_no = 'ORD-OPS-ORDINARY'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_refund_admissions (refund_id, order_no, group_no, result, state) VALUES ('AS-ORDINARY', 'ORD-OPS-ORDINARY', 'G1', 'REVIEW_REQUIRED', 'PENDING_REMOTE')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO refund_ops_authorizations
		(authorization_id, op_id, action, refund_id, order_no, group_no, after_sale_no, batch_id,
		 amount_cent, state, operator_id, reason_code, evidence_ref, ticket, expires_at, version, created_at, updated_at)
		VALUES ('AUTH-ORDINARY','OP-ORDINARY','REARM','AS-ORDINARY','ORD-OPS-ORDINARY','G1','','',1000,'APPROVED',77,'RC','EV','RVW:AS-ORDINARY',DATE_ADD(NOW(3), INTERVAL 1 HOUR),1,NOW(3),NOW(3))`); err != nil {
		t.Fatal(err)
	}
	svc.refundOpsTokens = &fakeRefundOpsTokenParser{claims: RefundOpsClaims{UserID: 77, Roles: []string{"ops"}, TokenID: "tok:test"}}
	if _, err := svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{Token: "ops-token", AuthorizationId: "AUTH-ORDINARY"}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("Execute = %v, want conflict", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM refund_ops_commands WHERE op_id = 'OP-ORDINARY'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("ordinary missing after_sale_no enqueued %d commands", count)
	}
}

// TestRefundOpsADR44NegativeMatrix covers ADR-0015 §4.4 at the Order worker
// boundary. Each case starts from an approved authorization/queued command,
// injects the external fact, runs one worker pass, and asserts either a
// fail-closed rejection (zero business write) or the one explicitly allowed
// expired-lease takeover.
func refundOpsBusinessSnapshot(t *testing.T, db *sql.DB, orderNo, groupNo, refundID string) map[string]string {
	t.Helper()
	snap := map[string]string{}
	var orderStatus string
	if err := db.QueryRow(`SELECT status FROM orders WHERE order_no = ?`, orderNo).Scan(&orderStatus); err != nil {
		t.Fatal(err)
	}
	snap["order_status"] = orderStatus
	var groupStatus, groupRefund string
	if err := db.QueryRow(`SELECT status, refund_state FROM order_fulfillment_groups
		WHERE order_no = ? AND group_no = ?`, orderNo, groupNo).Scan(&groupStatus, &groupRefund); err != nil {
		t.Fatal(err)
	}
	snap["group_status"] = groupStatus
	snap["group_refund_state"] = groupRefund
	var permit string
	if err := db.QueryRow(`SELECT state FROM order_shipping_permits
		WHERE order_no = ? AND fulfillment_group_no = ?`, orderNo, groupNo).Scan(&permit); err != nil {
		t.Fatal(err)
	}
	snap["permit_state"] = permit
	var commitmentState string
	var commitmentVersion int64
	if err := db.QueryRow(`SELECT state, version FROM order_refund_commitments
		WHERE refund_id = ?`, refundID).Scan(&commitmentState, &commitmentVersion); err != nil {
		t.Fatal(err)
	}
	snap["commitment_state"] = commitmentState
	snap["commitment_version"] = strconv.FormatInt(commitmentVersion, 10)
	return snap
}

func TestRefundOpsADR44NegativeMatrix(t *testing.T) {
	cases := []struct {
		name          string
		action        string
		taskStatus    string
		leaseOwner    string
		leaseUntil    time.Time
		paymentStatus string
		allow         bool
	}{
		{name: "rearm-done", action: refundOpsActionRearm, taskStatus: "DONE"},
		{name: "rearm-failed-permanent", action: refundOpsActionRearm, taskStatus: "FAILED_PERMANENT"},
		{name: "rearm-processing-active-lease", action: refundOpsActionRearm, taskStatus: "PROCESSING", leaseOwner: "other", leaseUntil: time.Now().Add(time.Minute)},
		{name: "rearm-processing-expired-lease", action: refundOpsActionRearm, taskStatus: "PROCESSING", leaseOwner: "other", leaseUntil: time.Now().Add(-time.Minute), allow: true},
		{name: "abandon-done", action: refundOpsActionAbandon, taskStatus: "DONE"},
		{name: "abandon-rejected", action: refundOpsActionAbandon, taskStatus: "REJECTED"},
		{name: "abandon-cancelled", action: refundOpsActionAbandon, taskStatus: "CANCELLED"},
		{name: "abandon-active-lease", action: refundOpsActionAbandon, taskStatus: "PENDING", leaseOwner: "other", leaseUntil: time.Now().Add(time.Minute)},
		{name: "abandon-processing-expired-lease-payment-succeeded", action: refundOpsActionAbandon, taskStatus: "PROCESSING", leaseOwner: "other", leaseUntil: time.Now().Add(-time.Minute), paymentStatus: tccRefundStatusSucceeded},
		{name: "abandon-payment-succeeded", action: refundOpsActionAbandon, taskStatus: "PENDING", paymentStatus: tccRefundStatusSucceeded},
		{name: "abandon-payment-refunded", action: refundOpsActionAbandon, taskStatus: "PENDING", paymentStatus: tccRefundStatusRefunded},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newRefundOpsScenario(t, "ORD-ADR44-"+strconv.Itoa(i), "PAY-ADR44-"+strconv.Itoa(i), tc.action, refundOpsApproved)
			baseAdmResult, baseAdmState, baseAdmVersion := refundOpsAdmission(t, sc.db, sc.refundID)
			baseBatchState, _, baseBatchVersion := refundOpsBatch(t, sc.db, sc.batchID)
			baseAppState := refundOpsApplicationState(t, sc.db, sc.refundID)
			baseBusiness := refundOpsBusinessSnapshot(t, sc.db, sc.orderNo, "G1", sc.refundID)
			sc.execute(t)
			sc.tasks.precheckStatus = tc.taskStatus
			sc.tasks.precheckOwner = tc.leaseOwner
			if !tc.leaseUntil.IsZero() {
				sc.tasks.precheckLeaseUntil = tc.leaseUntil.Unix()
			}
			if tc.paymentStatus != "" {
				sc.payments.refundFacts = map[string]*pb.Refund{
					sc.refundID: {RefundId: sc.refundID, Status: tc.paymentStatus, AmountCent: 10000},
				}
			}
			sc.runWorker(t)
			status, lastError, _ := sc.commandStatus(t)
			if tc.allow {
				if status != refundOpsCommandDone {
					t.Fatalf("command = %s last_error=%q, want DONE for allowed takeover", status, lastError)
				}
				if state, _, _ := sc.authState(t); state != refundOpsExecuted {
					t.Fatalf("authorization = %s, want EXECUTED", state)
				}
				if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultOK {
					t.Fatalf("ORDER_APPLY action = %q ok=%v, want OK", result, ok)
				}
				if result, state, version := refundOpsAdmission(t, sc.db, sc.refundID); result != refundPending ||
					state != refundPending || version != baseAdmVersion+1 {
					t.Fatalf("admission = %s/%s v%d, want PENDING_REMOTE/PENDING_REMOTE v%d", result, state, version, baseAdmVersion+1)
				}
				if state, _, version := refundOpsBatch(t, sc.db, sc.batchID); state != refundBatchAdmitting || version != baseBatchVersion+1 {
					t.Fatalf("batch = %s v%d, want ADMITTING v%d", state, version, baseBatchVersion+1)
				}
				if appState := refundOpsApplicationState(t, sc.db, sc.refundID); appState != baseAppState {
					t.Fatalf("application = %s, want unchanged %s", appState, baseAppState)
				}
				if sc.tasks.applyCount() != 1 {
					t.Fatalf("ApplyCommand calls = %d, want 1", sc.tasks.applyCount())
				}
				if got := refundOpsBusinessSnapshot(t, sc.db, sc.orderNo, "G1", sc.refundID); !reflect.DeepEqual(got, baseBusiness) {
					t.Fatalf("allowed re-arm changed lifecycle/group/permit/commitment: got %v want %v", got, baseBusiness)
				}
				return
			}
			if status != refundOpsCommandFailed || lastError == "" {
				t.Fatalf("command = %s last_error=%q, want FAILED with reason", status, lastError)
			}
			if state, _, _ := sc.authState(t); state != refundOpsUnknown {
				t.Fatalf("authorization = %s, want UNKNOWN", state)
			}
			if sc.tasks.applyCount() != 0 {
				t.Fatalf("ApplyCommand calls = %d, want 0", sc.tasks.applyCount())
			}
			if result, ok := refundOpsActionResult(t, sc.db, sc.opID, refundOpsBranchOrderApply); !ok || result != refundOpsResultRejected {
				t.Fatalf("ORDER_APPLY action = %q ok=%v, want REJECTED", result, ok)
			}
			if result, state, version := refundOpsAdmission(t, sc.db, sc.refundID); result != baseAdmResult ||
				state != baseAdmState || version != baseAdmVersion {
				t.Fatalf("admission changed on rejection: %s/%s v%d, want %s/%s v%d",
					result, state, version, baseAdmResult, baseAdmState, baseAdmVersion)
			}
			if state, _, version := refundOpsBatch(t, sc.db, sc.batchID); state != baseBatchState || version != baseBatchVersion {
				t.Fatalf("batch changed on rejection: %s v%d, want %s v%d", state, version, baseBatchState, baseBatchVersion)
			}
			if appState := refundOpsApplicationState(t, sc.db, sc.refundID); appState != baseAppState {
				t.Fatalf("application changed on rejection: %s, want %s", appState, baseAppState)
			}
			if tc.paymentStatus != "" && !strings.Contains(lastError, "payment refund") {
				t.Fatalf("last_error = %q, want a payment-refund rejection", lastError)
			}
			if got := refundOpsBusinessSnapshot(t, sc.db, sc.orderNo, "G1", sc.refundID); !reflect.DeepEqual(got, baseBusiness) {
				t.Fatalf("rejection changed lifecycle/group/permit/commitment: got %v want %v", got, baseBusiness)
			}
		})
	}
}

func TestRefundOpsRearmStillUnclassifiableKeepsReview(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-STILL-REVIEW", "PAY-OPS-STILL-REVIEW", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	sc.runWorker(t)
	if result, state, _ := refundOpsAdmission(t, sc.db, sc.refundID); result != refundPending || state != refundPending {
		t.Fatalf("after re-arm admission = %s/%s, want PENDING_REMOTE/PENDING_REMOTE", result, state)
	}
	_, err := sc.svc.AdmitRefund(context.Background(), &pb.AdmitRefundRequest{
		RefundId: sc.refundID, OrderNo: sc.orderNo, GroupNo: "G1", AmountCent: 10000,
		Source: refundApplicationSourceTCC, BatchId: sc.batchID,
	})
	if err == nil {
		t.Fatal("still-unclassifiable refund must return REVIEW_REQUIRED, not a result")
	}
	ae := apperr.From(err)
	if ae == nil || ae.Details["result"] != refundReviewRequired {
		t.Fatalf("re-admission error = %v details=%v, want REVIEW_REQUIRED", err, ae)
	}
	if result, state, _ := refundOpsAdmission(t, sc.db, sc.refundID); result != refundReviewRequired || state != refundPending {
		t.Fatalf("admission after re-admission = %s/%s, want REVIEW_REQUIRED/PENDING_REMOTE", result, state)
	}
}

func TestRefundOpsStructuredLogs(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-LOG", "PAY-OPS-LOG", refundOpsActionRearm, refundOpsApproved)
	var logs bytes.Buffer
	sc.svc.log = slog.New(slog.NewTextHandler(&logs, nil))
	sc.execute(t)
	sc.runWorker(t)
	text := logs.String()
	if !strings.Contains(text, "refund-ops command enqueued") {
		t.Fatalf("missing enqueue log: %s", text)
	}
	if !strings.Contains(text, "refund-ops command applied") {
		t.Fatalf("missing applied log: %s", text)
	}
}

func TestRefundOpsExecuteRejectsSameOperatorAuthorizer(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-SAME-AUTH", "PAY-OPS-SAME-AUTH", refundOpsActionRearm, refundOpsApproved)
	if _, err := sc.db.Exec(`UPDATE refund_ops_approvals SET user_id = 77 WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	sc.executeExpectConflict(t)
}

func TestRefundOpsExecuteRejectsSameOperatorReviewer(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-SAME-REV", "PAY-OPS-SAME-REV", refundOpsActionRearm, refundOpsApproved)
	if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations
		SET amount_cent = 100000, state = 'SECOND_APPROVED' WHERE authorization_id = ?`, sc.authID); err != nil {
		t.Fatal(err)
	}
	if _, err := sc.db.Exec(`INSERT INTO refund_ops_approvals
		(authorization_id, role, user_id, token_id, approved_at)
		VALUES (?, 'reviewer', 77, 'tok:reviewer', NOW(3))`, sc.authID); err != nil {
		t.Fatal(err)
	}
	sc.executeExpectConflict(t)
}

func TestRefundOpsStructuredLogsAbandon(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-OPS-LOG-ABANDON", "PAY-OPS-LOG-ABANDON", refundOpsActionAbandon, refundOpsApproved)
	var logs bytes.Buffer
	sc.svc.log = slog.New(slog.NewTextHandler(&logs, nil))
	sc.execute(t)
	sc.runWorker(t)
	text := logs.String()
	if !strings.Contains(text, "refund-ops command enqueued") || !strings.Contains(text, "refund-ops command applied") {
		t.Fatalf("missing abandon enqueue/applied logs: %s", text)
	}
}

func TestRefundOpsRearmEvidenceAndShipmentGate(t *testing.T) {
	cases := []struct {
		name     string
		status   string
		evidence string
	}{
		{"non-s6-evidence", "SHIPPED", "EV-NOT-S6"},
		{"live-created", "CREATED", "S6:NO_WAYBILL:ORD-S6/G1"},
		{"shipped-with-no-waybill", "SHIPPED", "S6:NO_WAYBILL:ORD-S6/G1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newRefundOpsScenario(t, "ORD-S6-"+tc.name, "PAY-S6-"+tc.name, refundOpsActionRearm, refundOpsApproved)
			if _, err := sc.db.Exec(`UPDATE refund_ops_authorizations SET evidence_ref = ? WHERE authorization_id = ?`, tc.evidence, sc.authID); err != nil {
				t.Fatal(err)
			}
			sc.ff.shipments = []*pb.Shipment{{
				ShipmentNo: "SHIP-S6", OrderNo: sc.orderNo,
				FulfillmentGroupNo: "G1", Status: tc.status,
			}}
			// Execute performs the S6 precheck before consuming the auth.
			sc.executeExpectConflict(t)
			if state, used, _ := sc.authState(t); state != refundOpsApproved || used {
				t.Fatalf("authorization = %s used=%v, want APPROVED/unused", state, used)
			}
			if sc.tasks.applyCount() != 0 {
				t.Fatalf("ApplyCommand calls = %d, want 0", sc.tasks.applyCount())
			}
		})
	}
}

func TestTCCReviewOpsRearmResumesBatch(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-TCC-OPS-REARM", "PAY-TCC-OPS-REARM", refundOpsActionRearm, refundOpsApproved)
	sc.ff.setStatus("CANCELLED")
	sc.execute(t)
	sc.runWorker(t)
	if result, state, _ := refundOpsAdmission(t, sc.db, sc.refundID); result != refundPending || state != refundPending {
		t.Fatalf("after ops re-arm admission = %s/%s, want PENDING_REMOTE/PENDING_REMOTE", result, state)
	}
	if batchState, _, _ := refundOpsBatch(t, sc.db, sc.batchID); batchState != refundBatchAdmitting {
		t.Fatalf("after ops re-arm batch = %s, want ADMITTING", batchState)
	}
	if _, err := sc.svc.TccCancelMarkPaid(context.Background(), &pb.TccPaymentRequest{
		OrderNo: sc.orderNo, PaymentNo: "PAY-TCC-OPS-REARM", PaidCent: 10000,
	}); err != nil {
		t.Fatalf("resume after ops re-arm: %v", err)
	}
	if result, _, _ := refundOpsAdmission(t, sc.db, sc.refundID); result != refundResultPre {
		t.Fatalf("resumed admission = %s, want PRE", result)
	}
	if got := len(sc.payments.batchCalls); got != 1 {
		t.Fatalf("Payment.RefundBatch calls = %d, want 1", got)
	}
}

func TestTCCReviewOpsRearmStillUnclassifiableReturnsManualHold(t *testing.T) {
	sc := newRefundOpsScenario(t, "ORD-TCC-OPS-STILL", "PAY-TCC-OPS-STILL", refundOpsActionRearm, refundOpsApproved)
	sc.execute(t)
	sc.runWorker(t)
	_, err := sc.svc.TccCancelMarkPaid(context.Background(), &pb.TccPaymentRequest{
		OrderNo: sc.orderNo, PaymentNo: "PAY-TCC-OPS-STILL", PaidCent: 10000,
	})
	if err == nil {
		t.Fatal("still-unclassifiable after ops re-arm must return MANUAL_HOLD")
	}
	if got, _ := apperr.From(err).Details["tcc_error"].(string); got != tccErrBatchManual {
		t.Fatalf("tcc_error = %q (details=%v)", got, apperr.From(err).Details)
	}
	if batchState, _, _ := refundOpsBatch(t, sc.db, sc.batchID); batchState != refundBatchManualHold {
		t.Fatalf("batch = %s, want MANUAL_HOLD", batchState)
	}
	if len(sc.payments.batchCalls) != 0 {
		t.Fatalf("Payment.RefundBatch calls = %d, want 0", len(sc.payments.batchCalls))
	}
}

func TestPrecheckRefundOpsReplayRequiresAutomaticFailure(t *testing.T) {
	auth := &RefundOpsAuthorization{
		RefundID: "AS-REPLAY", AfterSaleNo: "AS-REPLAY", OrderNo: "ORD-REPLAY", GroupNo: "G1",
		Action: refundOpsActionReplay, AmountCent: 100,
	}
	cases := []struct {
		name        string
		status      string
		amountState string
		want        string
	}{
		{"abandon-created", "FAILED_PERMANENT", "CONSUMED", "RELEASED"},
		{"not-terminal", "PENDING", "RELEASED", "FAILED_PERMANENT"},
		{"tcc", "FAILED_PERMANENT", "RELEASED", "ordinary"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeRefundTaskClient{precheckStatus: tc.status, precheckAmountState: tc.amountState,
				precheckAfterStatus: "REFUNDING", precheckEffective: 100}
			svc := &Service{refundTasks: fake, now: time.Now}
			a := *auth
			if tc.name == "tcc" {
				a.RefundID = "tcc:AS-REPLAY"
			}
			reason, err := svc.precheckRefundOpsReplay(context.Background(), &a)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" && reason != "" {
				t.Fatalf("reason = %q, want empty", reason)
			}
			if tc.want != "" && !strings.Contains(reason, tc.want) {
				t.Fatalf("reason = %q, want contains %q", reason, tc.want)
			}
		})
	}
}

func TestPrecheckRefundOpsReplayPositive(t *testing.T) {
	db := orderTestDB(t)
	seedReconOrder(t, db, "ORD-REPLAY-OK", 100, 0, 100, 100, 0)
	if _, err := db.Exec(`UPDATE orders SET settlement_payment_no='PAY-REPLAY-OK' WHERE order_no='ORD-REPLAY-OK'`); err != nil {
		t.Fatal(err)
	}
	fakeTasks := &fakeRefundTaskClient{
		precheckStatus: "FAILED_PERMANENT", precheckAmountState: "RELEASED",
		precheckAfterStatus: "REFUNDING", precheckEffective: 100,
	}
	pay := &fakePaymentPort{}
	svc := &Service{db: db, refundTasks: fakeTasks, payments: pay, now: time.Now}
	auth := &RefundOpsAuthorization{
		RefundID: "AS-REPLAY-OK", AfterSaleNo: "AS-REPLAY-OK", OrderNo: "ORD-REPLAY-OK", GroupNo: "G1",
		Action: refundOpsActionReplay, AmountCent: 100,
	}
	reason, err := svc.precheckRefundOpsReplay(context.Background(), auth)
	if err != nil || reason != "" {
		t.Fatalf("precheck = %q / %v", reason, err)
	}
}
