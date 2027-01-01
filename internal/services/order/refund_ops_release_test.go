package order

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// ordinaryReleaseScenario wires an ordinary after-sale release: no TCC batch and
// no Order-side refund_applications row, so the AfterSales task mirror is the
// only AC-62 evidence. The fake client's Precheck status drives the outcome.
func newRefundOpsReleaseService(t *testing.T, taskStatus string, tasks *fakeRefundTaskClient) (*Service, *sql.DB) {
	t.Helper()
	db := orderTestDB(t)
	svc := settlementService(db)
	if tasks == nil && taskStatus != "" {
		tasks = &fakeRefundTaskClient{precheckStatus: taskStatus}
	}
	svc.EnableRefundOpsCommand(tasks, "secret", "")
	svc.refundOpsTokens = &fakeRefundOpsTokenParser{claims: RefundOpsClaims{
		UserID: 77, Roles: []string{"ops"}, TokenID: "tok:release",
	}}
	return svc, db
}

func seedRefundOpsReleaseAuthorization(t *testing.T, db *sql.DB, authID, opID, refundID, orderNo, batchID, reason, state string, amount int64, authorizedAt, reviewedAt time.Time) {
	t.Helper()
	var reviewed any
	if !reviewedAt.IsZero() {
		reviewed = reviewedAt.UTC()
	}
	expires := time.Now().UTC().Add(time.Hour)
	if _, err := db.Exec(`INSERT INTO refund_ops_authorizations
		(authorization_id, op_id, action, refund_id, order_no, group_no, after_sale_no, batch_id,
		 amount_cent, state, operator_id, reason_code, evidence_ref, ticket, owner_approval_ref,
		 authorized_at, reviewed_at, expires_at, version, created_at, updated_at)
		VALUES (?,?,'RELEASE',?,?,'G1','',?,?,?,77,?,'EV-OPS-RELEASE',?,'',?,?,?,1,NOW(3),NOW(3))`,
		authID, opID, refundID, orderNo, batchID, amount, state, reason, "RVW:"+refundID,
		authorizedAt.UTC(), reviewed, expires); err != nil {
		t.Fatalf("seed refund-ops release authorization: %v", err)
	}
}

func seedRefundOpsReleaseApproval(t *testing.T, db *sql.DB, authID, role string, userID int64, approvedAt time.Time) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO refund_ops_approvals
		(authorization_id, role, user_id, token_id, approved_at) VALUES (?,?,?,?,?)`,
		authID, role, userID, role+"-token", approvedAt.UTC()); err != nil {
		t.Fatalf("seed refund-ops release approval: %v", err)
	}
}

func seedTccReleaseApplication(t *testing.T, db *sql.DB, refundID, batchID, orderNo, state string, amount int64) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO refund_applications
		(refund_id, batch_id, source, order_no, group_no, amount_cent, goods_cent, freight_cent, state)
		VALUES (?,?,'tcc',?,'G1',?,?,0,?)`,
		refundID, batchID, orderNo, amount, amount, state); err != nil {
		t.Fatalf("seed TCC refund application: %v", err)
	}
}

func executeRefundOpsRelease(t *testing.T, svc *Service, authID string) (*pb.RefundOpsActionReply, error) {
	t.Helper()
	return svc.Execute(context.Background(), &pb.RefundOpsExecuteRequest{
		Token: "ops-token", AuthorizationId: authID,
	})
}

func loadReleaseCommitment(t *testing.T, db *sql.DB, refundID string) (state string, version int64) {
	t.Helper()
	if err := db.QueryRow(`SELECT state, version FROM order_refund_commitments WHERE refund_id = ?`, refundID).
		Scan(&state, &version); err != nil {
		t.Fatalf("load refund commitment: %v", err)
	}
	return state, version
}

func refundOpsReleaseAuthState(t *testing.T, db *sql.DB, authID string) (state string, used bool, version int64) {
	t.Helper()
	var usedAt sql.NullTime
	if err := db.QueryRow(`SELECT state, used_at, version FROM refund_ops_authorizations
		WHERE authorization_id = ?`, authID).Scan(&state, &usedAt, &version); err != nil {
		t.Fatalf("load refund-ops release authorization: %v", err)
	}
	return state, usedAt.Valid, version
}

func assertRefundOpsReleaseRejected(t *testing.T, db *sql.DB, authID, refundID string, wantErr string) {
	t.Helper()
	state, used, version := refundOpsReleaseAuthState(t, db, authID)
	if state != refundOpsApproved || used || version != 1 {
		t.Fatalf("authorization = %s used=%v v%d, want APPROVED/unused/v1", state, used, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = ?`, refundID); got != 0 {
		t.Fatalf("release rows = %d, want 0", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_actions WHERE authorization_id = ?`, authID); got != 0 {
		t.Fatalf("action rows = %d, want 0", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_commands WHERE authorization_id = ?`, authID); got != 0 {
		t.Fatalf("command rows = %d, want 0", got)
	}
	_ = wantErr
}

func TestRefundOpsExecuteReleaseOrdinarySuccess(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID, opID := "AUTH-R-OPS-ORD", "OP-R-OPS-ORD"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-ORD", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, opID, "R-OPS-ORD", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	reply, err := executeRefundOpsRelease(t, svc, authID)
	if err != nil {
		t.Fatalf("Execute RELEASE: %v", err)
	}
	if reply.GetState() != refundOpsExecuted || reply.GetVersion() != 3 {
		t.Fatalf("Execute reply = %s v%d, want EXECUTED v3", reply.GetState(), reply.GetVersion())
	}
	state, used, version := refundOpsReleaseAuthState(t, db, authID)
	if state != refundOpsExecuted || !used || version != 3 {
		t.Fatalf("authorization = %s used=%v v%d, want EXECUTED/used/v3", state, used, version)
	}
	commitState, commitVersion := loadReleaseCommitment(t, db, "R-OPS-ORD")
	if commitState != commitmentReleased || commitVersion != 2 {
		t.Fatalf("commitment = %s v%d, want RELEASED v2", commitState, commitVersion)
	}
	var releaseID, authorizationID, operator, authorizedBy, reviewedBy, reason string
	if err := db.QueryRow(`SELECT release_id, authorization_id, operator, authorized_by, reviewed_by, reason_code
		FROM refund_commitment_releases WHERE refund_id = 'R-OPS-ORD'`).
		Scan(&releaseID, &authorizationID, &operator, &authorizedBy, &reviewedBy, &reason); err != nil {
		t.Fatal(err)
	}
	if releaseID != authID || authorizationID != authID || operator != "77" || authorizedBy != "11" ||
		reviewedBy != "" || reason != "MANUAL_ABANDON" {
		t.Fatalf("release row = %s/%s operator=%s authorized_by=%s reviewed_by=%s reason=%s",
			releaseID, authorizationID, operator, authorizedBy, reviewedBy, reason)
	}
	result, ok := refundOpsActionResult(t, db, opID, refundOpsBranchRelease)
	if !ok || result != refundOpsResultOK {
		t.Fatalf("RELEASE action = %q ok=%v, want OK", result, ok)
	}
	var beforeVersion, afterVersion int64
	var beforeState, afterState string
	if err := db.QueryRow(`SELECT before_version, after_version, before_state, after_state
		FROM refund_ops_actions WHERE op_id = ? AND branch = ?`, opID, refundOpsBranchRelease).
		Scan(&beforeVersion, &afterVersion, &beforeState, &afterState); err != nil {
		t.Fatal(err)
	}
	if beforeVersion != 1 || afterVersion != 3 || beforeState != refundOpsApproved || afterState != refundOpsExecuted {
		t.Fatalf("RELEASE action = v%d/%s -> v%d/%s", beforeVersion, beforeState, afterVersion, afterState)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_commands WHERE authorization_id = ?`, authID); got != 0 {
		t.Fatalf("RELEASE enqueued %d commands", got)
	}
	prechecks := 0
	svc.refundTasks.(*fakeRefundTaskClient).mu.Lock()
	prechecks = len(svc.refundTasks.(*fakeRefundTaskClient).precheckCalls)
	lastPrecheck := svc.refundTasks.(*fakeRefundTaskClient).precheckCalls[len(svc.refundTasks.(*fakeRefundTaskClient).precheckCalls)-1]
	svc.refundTasks.(*fakeRefundTaskClient).mu.Unlock()
	if prechecks != 1 || lastPrecheck.GetRefundId() != "R-OPS-ORD" {
		t.Fatalf("Precheck calls = %d, want one for R-OPS-ORD", prechecks)
	}
}

func TestRefundOpsExecuteReleaseRepeatedRejected(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-REPEAT"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-REPEAT", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-REPEAT", "R-OPS-REPEAT", "ORD-REL", "", "FAILED_PERMANENT", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))
	if _, err := executeRefundOpsRelease(t, svc, authID); err != nil {
		t.Fatalf("first Execute RELEASE: %v", err)
	}
	if _, err := executeRefundOpsRelease(t, svc, authID); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("second Execute RELEASE = %v, want CONFLICT", err)
	}
	if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsExecuted || !used || version != 3 {
		t.Fatalf("authorization after repeat = %s used=%v v%d", state, used, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-OPS-REPEAT'`); got != 1 {
		t.Fatalf("release rows after repeat = %d, want 1", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_actions WHERE authorization_id = ?`, authID); got != 1 {
		t.Fatalf("action rows after repeat = %d, want 1", got)
	}
}

func TestRefundOpsExecuteReleaseAmountMismatchRollsBack(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-AMOUNT"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-AMOUNT", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-AMOUNT", "R-OPS-AMOUNT", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 999, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	_, err := executeRefundOpsRelease(t, svc, authID)
	if err == nil || !strings.Contains(err.Error(), "REFUND_COMMITMENT_CONFLICT") {
		t.Fatalf("amount mismatch error = %v", err)
	}
	assertRefundOpsReleaseRejected(t, db, authID, "R-OPS-AMOUNT", "REFUND_COMMITMENT_CONFLICT")
	if state, version := loadReleaseCommitment(t, db, "R-OPS-AMOUNT"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment after rollback = %s v%d, want RESERVED v1", state, version)
	}
}

func TestRefundOpsExecuteReleaseRejectsSettled(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-SETTLED"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-SETTLED", 1000, commitmentSettled)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-SETTLED", "R-OPS-SETTLED", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	_, err := executeRefundOpsRelease(t, svc, authID)
	if err == nil || !strings.Contains(err.Error(), "SETTLED") {
		t.Fatalf("SETTLED release error = %v", err)
	}
	assertRefundOpsReleaseRejected(t, db, authID, "R-OPS-SETTLED", "SETTLED")
	if state, version := loadReleaseCommitment(t, db, "R-OPS-SETTLED"); state != commitmentSettled || version != 1 {
		t.Fatalf("commitment after rejected SETTLED = %s v%d", state, version)
	}
}

func TestRefundOpsExecuteReleaseTccRequiresTerminalApplication(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-TCC"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "tcc:R-OPS-TCC", 1000, commitmentReserved)
	seedTccReleaseApplication(t, db, "tcc:R-OPS-TCC", "BATCH-TCC-1", "ORD-REL", "PENDING", 1000)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-TCC", "tcc:R-OPS-TCC", "ORD-REL", "BATCH-TCC-1", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	_, err := executeRefundOpsRelease(t, svc, authID)
	if err == nil || !strings.Contains(err.Error(), "REFUND_RELEASE_NOT_AUTHORIZED") {
		t.Fatalf("TCC PENDING release error = %v", err)
	}
	assertRefundOpsReleaseRejected(t, db, authID, "tcc:R-OPS-TCC", "REFUND_RELEASE_NOT_AUTHORIZED")
	if state, version := loadReleaseCommitment(t, db, "tcc:R-OPS-TCC"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment after TCC rejection = %s v%d", state, version)
	}

	// Once the TCC application is FAILED_PERMANENT the release succeeds without
	// an AfterSales task client (TCC is Order-only, ADR-0015 §12.1).
	if _, err := db.Exec(`UPDATE refund_applications SET state = 'FAILED_PERMANENT' WHERE refund_id = 'tcc:R-OPS-TCC'`); err != nil {
		t.Fatal(err)
	}
	if _, err := executeRefundOpsRelease(t, svc, authID); err != nil {
		t.Fatalf("TCC terminal Execute RELEASE: %v", err)
	}
	if state, version := loadReleaseCommitment(t, db, "tcc:R-OPS-TCC"); state != commitmentReleased || version != 2 {
		t.Fatalf("TCC commitment = %s v%d, want RELEASED v2", state, version)
	}
}

func TestRefundOpsExecuteReleaseOrdinaryRequiresTerminalTask(t *testing.T) {
	cases := []struct {
		name       string
		taskStatus string
		nilClient  bool
	}{
		{"pending", "PENDING", false},
		{"done", "DONE", false},
		{"no-client", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, db := newRefundOpsReleaseService(t, tc.taskStatus, nil)
			if tc.nilClient {
				svc.EnableRefundOpsCommand(nil, "secret", "")
			}
			now := time.Now().UTC()
			authID := "AUTH-R-OPS-ORD-" + tc.name
			refundID := "R-OPS-ORD-" + tc.name
			seedReleaseCommitment(t, db, "ORD-REL", "G1", refundID, 1000, commitmentReserved)
			seedRefundOpsReleaseAuthorization(t, db, authID, "OP-"+refundID, refundID, "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
			seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

			if _, err := executeRefundOpsRelease(t, svc, authID); !apperr.IsCode(err, apperr.CodeConflict) {
				t.Fatalf("ordinary release with %s task = %v, want CONFLICT", tc.name, err)
			}
			assertRefundOpsReleaseRejected(t, db, authID, refundID, "REFUND_OPS_PRECHECK")
			if state, version := loadReleaseCommitment(t, db, refundID); state != commitmentReserved || version != 1 {
				t.Fatalf("commitment = %s v%d, want RESERVED v1", state, version)
			}
		})
	}
}

func TestRefundOpsExecuteReleaseFailsClosedWithoutSecret(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	svc.EnableRefundOpsCommand(&fakeRefundTaskClient{precheckStatus: "FAILED_PERMANENT"}, "", "")
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-NOSECRET"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-NOSECRET", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-NOSECRET", "R-OPS-NOSECRET", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	if _, err := executeRefundOpsRelease(t, svc, authID); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("release without REFUND_OPS_SECRET = %v, want UNAVAILABLE", err)
	}
	assertRefundOpsReleaseRejected(t, db, authID, "R-OPS-NOSECRET", "UNAVAILABLE")
	if state, version := loadReleaseCommitment(t, db, "R-OPS-NOSECRET"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment without secret = %s v%d", state, version)
	}
}

func TestRefundOpsExecuteReleaseOrdinaryPrepaymentTriggers(t *testing.T) {
	cases := []struct {
		status string
		reason string
	}{
		{"REJECTED", "BUSINESS_REJECT"},
		{"CANCELLED", "USER_WITHDRAW"},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			svc, db := newRefundOpsReleaseService(t, tc.status, nil)
			now := time.Now().UTC()
			authID := "AUTH-R-OPS-" + tc.status
			refundID := "R-OPS-" + tc.status
			seedReleaseCommitment(t, db, "ORD-REL", "G1", refundID, 1000, commitmentReserved)
			seedRefundOpsReleaseAuthorization(t, db, authID, "OP-"+refundID, refundID, "ORD-REL", "", tc.reason, refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
			seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))
			if _, err := executeRefundOpsRelease(t, svc, authID); err != nil {
				t.Fatalf("Execute RELEASE with %s task: %v", tc.status, err)
			}
			if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsExecuted || !used || version != 3 {
				t.Fatalf("authorization = %s used=%v v%d", state, used, version)
			}
			if state, version := loadReleaseCommitment(t, db, refundID); state != commitmentReleased || version != 2 {
				t.Fatalf("commitment = %s v%d, want RELEASED v2", state, version)
			}
			if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = ?`, refundID); got != 1 {
				t.Fatalf("release rows = %d, want 1", got)
			}
		})
	}
}

func TestRefundOpsExecuteReleaseRequiresSecondApproval(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-BIG"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-BIG", 100000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-BIG", "R-OPS-BIG", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 100000, now.Add(-2*time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-2*time.Hour))

	if _, err := executeRefundOpsRelease(t, svc, authID); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("APPROVED big release = %v, want CONFLICT", err)
	}
	assertRefundOpsReleaseRejected(t, db, authID, "R-OPS-BIG", "SECOND_APPROVED")

	if _, err := db.Exec(`UPDATE refund_ops_authorizations SET state = 'SECOND_APPROVED',
		reviewed_at = ? WHERE authorization_id = ?`, now.Add(-time.Hour), authID); err != nil {
		t.Fatal(err)
	}
	seedRefundOpsReleaseApproval(t, db, authID, "reviewer", 22, now.Add(-time.Hour))
	if _, err := executeRefundOpsRelease(t, svc, authID); err != nil {
		t.Fatalf("SECOND_APPROVED big release: %v", err)
	}
	var reviewedBy string
	if err := db.QueryRow(`SELECT reviewed_by FROM refund_commitment_releases WHERE refund_id = 'R-OPS-BIG'`).
		Scan(&reviewedBy); err != nil {
		t.Fatal(err)
	}
	if reviewedBy != "22" {
		t.Fatalf("reviewed_by = %q, want 22", reviewedBy)
	}
}

func TestRefundOpsExecuteReleaseConcurrentOnlyOne(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-CONC"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-CONC", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-CONC", "R-OPS-CONC", "ORD-REL", "", "FAILED_PERMANENT", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			_, errs[index] = executeRefundOpsRelease(t, svc, authID)
		}(i)
	}
	wg.Wait()
	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent Execute RELEASE successes = %d, errs = %v", successes, errs)
	}
	if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsExecuted || !used || version != 3 {
		t.Fatalf("authorization after concurrency = %s used=%v v%d", state, used, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-OPS-CONC'`); got != 1 {
		t.Fatalf("concurrent release rows = %d, want 1", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_actions WHERE authorization_id = ?`, authID); got != 1 {
		t.Fatalf("concurrent action rows = %d, want 1", got)
	}
}

func TestRefundOpsExecuteReleaseRollsBackOnReleaseConflict(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-RB"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-RB", 1000, commitmentReserved)
	// A release row already exists for this commitment under another
	// authorization; the single transaction must roll the authorization CAS back.
	if _, err := db.Exec(`INSERT INTO refund_commitment_releases
		(release_id, refund_id, amount_cent, authorization_id, operator, authorized_by,
		 reviewed_by, reason_code, evidence_ref, authorized_at, expires_at, version)
		VALUES ('REL-OTHER','R-OPS-RB',1000,'AUTH-OTHER','ops','lead','','MANUAL_ABANDON','EV-OLD',?,?,1)`,
		now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-RB", "R-OPS-RB", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	if _, err := executeRefundOpsRelease(t, svc, authID); err == nil ||
		!strings.Contains(err.Error(), "REFUND_COMMITMENT_CONFLICT") {
		t.Fatalf("release conflict error = %v", err)
	}
	if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsApproved || used || version != 1 {
		t.Fatalf("authorization after rollback = %s used=%v v%d, want APPROVED/unused/v1", state, used, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-OPS-RB'`); got != 1 {
		t.Fatalf("release rows after rollback = %d, want only the pre-existing one", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_actions WHERE authorization_id = ?`, authID); got != 0 {
		t.Fatalf("action rows after rollback = %d, want 0", got)
	}
	if state, version := loadReleaseCommitment(t, db, "R-OPS-RB"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment after rollback = %s v%d, want RESERVED v1", state, version)
	}
}

func TestRefundOpsExecuteReleaseLateFailureRollsBackWholeTx(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID, opID := "AUTH-R-OPS-LATE", "OP-R-OPS-LATE"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-LATE", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, opID, "R-OPS-LATE", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))
	// Fail after releaseRefundCommitmentTx has written the release row and the
	// commitment CAS: the whole Execute transaction must roll back.
	if _, err := db.Exec(`CREATE TRIGGER fail_refund_ops_action BEFORE INSERT ON refund_ops_actions
		FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'injected late failure'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DROP TRIGGER IF EXISTS fail_refund_ops_action`) })

	if _, err := executeRefundOpsRelease(t, svc, authID); err == nil {
		t.Fatal("Execute RELEASE must fail on the injected late action failure")
	}
	if state, version := loadReleaseCommitment(t, db, "R-OPS-LATE"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment after late failure = %s v%d, want RESERVED v1", state, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-OPS-LATE'`); got != 0 {
		t.Fatalf("release rows after late failure = %d, want 0", got)
	}
	if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsApproved || used || version != 1 {
		t.Fatalf("authorization after late failure = %s used=%v v%d, want APPROVED/unused/v1", state, used, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_ops_actions WHERE authorization_id = ?`, authID); got != 0 {
		t.Fatalf("action rows after late failure = %d, want 0", got)
	}
}

func TestRefundOpsExecuteReleaseRejectsOperatorAsAuthorizer(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-SAME-OP"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-SAME-OP", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-SAME-OP", "R-OPS-SAME-OP", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 77, now.Add(-time.Hour))
	if _, err := executeRefundOpsRelease(t, svc, authID); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("Execute RELEASE = %v, want conflict for same operator/authorizer", err)
	}
	assertRefundOpsReleaseRejected(t, db, authID, "R-OPS-SAME-OP", "REFUND_OPS_APPROVAL")
}

func TestRefundOpsExecuteReleaseRejectsOperatorAsReviewer(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-SAME-REVIEWER"
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-SAME-REVIEWER", 100000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-SAME-REVIEWER", "R-OPS-SAME-REVIEWER", "ORD-REL", "", "MANUAL_ABANDON", refundOpsSecondApproved, 100000, now.Add(-time.Hour), now.Add(-30*time.Minute))
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))
	seedRefundOpsReleaseApproval(t, db, authID, "reviewer", 77, now.Add(-30*time.Minute))
	if _, err := executeRefundOpsRelease(t, svc, authID); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("Execute RELEASE = %v, want conflict for same operator/reviewer", err)
	}
	if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsSecondApproved || used || version != 1 {
		t.Fatalf("authorization after rejection = %s used=%v v%d, want SECOND_APPROVED/unused/v1", state, used, version)
	}
	if state, version := loadReleaseCommitment(t, db, "R-OPS-SAME-REVIEWER"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment after rejection = %s v%d, want RESERVED v1", state, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-OPS-SAME-REVIEWER'`); got != 0 {
		t.Fatalf("release rows after rejection = %d, want 0", got)
	}
}

func TestRefundOpsExecuteReleasePaymentFactSettles(t *testing.T) {
	svc, db := newRefundOpsReleaseService(t, "FAILED_PERMANENT", nil)
	svc.EnableSettlementClients(&fakePaymentPort{refundFacts: map[string]*pb.Refund{
		"R-OPS-PAY": {RefundId: "R-OPS-PAY", PaymentNo: "PAY-REL", Status: tccRefundStatusSucceeded, AmountCent: 1000},
	}}, nil)
	now := time.Now().UTC()
	authID := "AUTH-R-OPS-PAY"
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-OPS-PAY", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-R-OPS-PAY", "R-OPS-PAY", "ORD-REL", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	if _, err := executeRefundOpsRelease(t, svc, authID); err == nil {
		t.Fatal("RELEASE must be refused when Payment already refunded")
	}
	state, version := loadReleaseCommitment(t, db, "R-OPS-PAY")
	if state != commitmentSettled || version != 2 {
		t.Fatalf("commitment = %s v%d, want SETTLED v2", state, version)
	}
	authState, used, _ := refundOpsReleaseAuthState(t, db, authID)
	if authState != refundOpsApproved || used {
		t.Fatalf("authorization = %s used=%v, want APPROVED/unused", authState, used)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-OPS-PAY'`); got != 0 {
		t.Fatalf("release rows = %d, want 0", got)
	}
}
