package order

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func seedReleaseCommitment(t *testing.T, db *sql.DB, orderNo, groupNo, refundID string, amount int64, state string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO order_refund_commitments
		(order_no, group_no, refund_id, amount_cent, state, version)
		VALUES (?, ?, ?, ?, ?, 1)`, orderNo, groupNo, refundID, amount, state); err != nil {
		t.Fatal(err)
	}
}

func releaseRequest(refundID string, amount int64) RefundCommitmentReleaseRequest {
	now := time.Now().UTC()
	return RefundCommitmentReleaseRequest{
		ReleaseID: "REL-" + refundID, RefundID: refundID, OrderNo: "ORD-REL", GroupNo: "G1",
		AmountCent: amount, AuthorizationID: "AUTH-" + refundID,
		Operator: "ops", AuthorizedBy: "lead", ReasonCode: "MANUAL_ABANDON",
		EvidenceRef: "OPS-TICKET-1", AuthorizedAt: now.Add(-time.Hour), ExpiresAt: now.Add(time.Hour),
	}
}

// assertReleaseRejectedNoStateChange proves a rejected release changed nothing:
// the commitment keeps its state and version, no release row was written, and
// the order/permit tables (not seeded by these rejection cases) stay empty.
func assertReleaseRejectedNoStateChange(t *testing.T, db *sql.DB, refundID, wantState string) {
	t.Helper()
	state, _ := loadCommitmentState(t, db, refundID)
	if state != wantState {
		t.Fatalf("%s state = %q, want %q", refundID, state, wantState)
	}
	var version int64
	if err := db.QueryRow(`SELECT version FROM order_refund_commitments WHERE refund_id = ?`, refundID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 1 {
		t.Fatalf("%s version = %d, want 1", refundID, version)
	}
	if n := countRows(t, db, "SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = '"+refundID+"'"); n != 0 {
		t.Fatalf("%s release rows = %d, want 0", refundID, n)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM orders WHERE order_no = 'ORD-REL'`); n != 0 {
		t.Fatalf("rejected release created %d order rows", n)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM order_shipping_permits WHERE order_no = 'ORD-REL'`); n != 0 {
		t.Fatalf("rejected release created %d permit rows", n)
	}
}

func TestReleaseCommitmentSuccessAndIdempotent(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-REL", 1000, commitmentReserved)

	req := releaseRequest("R-REL", 1000)
	res, err := svc.ReleaseRefundCommitment(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if res.State != commitmentReleased || res.Version != 2 || res.AlreadyReleased {
		t.Fatalf("release result = %+v", res)
	}
	var state string
	var version int64
	if err := db.QueryRow(`SELECT state, version FROM order_refund_commitments WHERE refund_id = 'R-REL'`).
		Scan(&state, &version); err != nil {
		t.Fatal(err)
	}
	if state != commitmentReleased || version != 2 {
		t.Fatalf("commitment = %s/%d", state, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-REL'`); got != 1 {
		t.Fatalf("release rows = %d", got)
	}

	again, err := svc.ReleaseRefundCommitment(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !again.AlreadyReleased || again.Version != 2 {
		t.Fatalf("idempotent result = %+v", again)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-REL'`); got != 1 {
		t.Fatalf("idempotent release rows = %d", got)
	}
	changed := req
	changed.ExpiresAt = req.ExpiresAt.Add(time.Hour)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), changed); err == nil {
		t.Fatal("release_id with different authorization was accepted")
	}
	changed = req
	changed.ReviewedAt = time.Now().UTC()
	if _, err := svc.ReleaseRefundCommitment(context.Background(), changed); err == nil {
		t.Fatal("release_id with a different reviewed_at was accepted")
	}
	// AC-62/INV-45: only quota is released; the order, permit and group stay.
	if got := orderStatus(t, db, "ORD-REL"); got != statusPaid {
		t.Fatalf("order status = %q, want PAID", got)
	}
	if got := orderSettlementNo(t, db, "ORD-REL"); got != "PAY-REL" {
		t.Fatalf("settlement = %q", got)
	}
	assertPermitState(t, db, "ORD-REL", "G1", permitRevoked)
	var groupStatus string
	if err := db.QueryRow(`SELECT status FROM order_fulfillment_groups WHERE order_no = 'ORD-REL' AND group_no = 'G1'`).
		Scan(&groupStatus); err != nil {
		t.Fatal(err)
	}
	if groupStatus != "SHIPPED" {
		t.Fatalf("group status = %q, want SHIPPED", groupStatus)
	}
	var refunded int64
	if err := db.QueryRow(`SELECT refunded_cent FROM orders WHERE order_no = 'ORD-REL'`).Scan(&refunded); err != nil {
		t.Fatal(err)
	}
	if refunded != 0 {
		t.Fatalf("order refunded_cent = %d, want 0", refunded)
	}
}

func TestReleaseCommitmentRejectsSettled(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-SETTLED", 1000, commitmentSettled)
	before := counterValue(t, "mall_refund_commitment_release_rejected_total", "settled")
	if _, err := svc.ReleaseRefundCommitment(context.Background(), releaseRequest("R-SETTLED", 1000)); err == nil ||
		!strings.Contains(err.Error(), "REFUND_COMMITMENT_CONFLICT") {
		t.Fatalf("settled release error = %v", err)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-SETTLED'`); got != 0 {
		t.Fatalf("settled release rows = %d", got)
	}
	assertReleaseRejectedNoStateChange(t, db, "R-SETTLED", commitmentSettled)
	if after := counterValue(t, "mall_refund_commitment_release_rejected_total", "settled"); after <= before {
		t.Fatalf("settled rejection metric = %v, want > %v", after, before)
	}
}

func TestReleaseCommitmentSecondReview(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-BIG", 100000, commitmentReserved)

	req := releaseRequest("R-BIG", 100000)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil ||
		!strings.Contains(err.Error(), "REFUND_RELEASE_NOT_AUTHORIZED") {
		t.Fatalf("missing reviewer error = %v", err)
	}
	req.ReviewedBy = req.AuthorizedBy
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
		t.Fatal("same-person review was accepted")
	}
	assertReleaseRejectedNoStateChange(t, db, "R-BIG", commitmentReserved)
	req.ReviewedBy = "director"
	req.ReviewedAt = time.Now().UTC().Add(-30 * time.Minute)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseCommitmentExpiredAndMismatch(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-BAD", 1000, commitmentReserved)

	req := releaseRequest("R-BAD", 1000)
	req.ExpiresAt = time.Now().UTC().Add(-time.Minute)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil ||
		!strings.Contains(err.Error(), "REFUND_RELEASE_NOT_AUTHORIZED") {
		t.Fatalf("expired release error = %v", err)
	}

	req = releaseRequest("R-BAD", 1000)
	req.AmountCent = 999
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil ||
		!strings.Contains(err.Error(), "REFUND_COMMITMENT_CONFLICT") {
		t.Fatalf("amount mismatch error = %v", err)
	}
	req = releaseRequest("R-BAD", 1000)
	req.OrderNo = "ORD-OTHER"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
		t.Fatal("order mismatch was accepted")
	}
	req = releaseRequest("R-BAD", 1000)
	req.GroupNo = "G2"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
		t.Fatal("group mismatch was accepted")
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-BAD'`); got != 0 {
		t.Fatalf("mismatch release rows = %d", got)
	}
	assertReleaseRejectedNoStateChange(t, db, "R-BAD", commitmentReserved)
}

func TestReleaseCommitmentTrigger(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-TRIGGER", 1000, commitmentReserved)

	req := releaseRequest("R-TRIGGER", 1000)
	req.ReasonCode = "BUSINESS_REJECT"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
		t.Fatal("BUSINESS_REJECT without an application was accepted")
	}
	assertReleaseRejectedNoStateChange(t, db, "R-TRIGGER", commitmentReserved)
	if _, err := db.Exec(`INSERT INTO refund_applications (refund_id, source, order_no, state)
		VALUES ('R-TRIGGER','aftersale','ORD-REL','PENDING')`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
		t.Fatal("PENDING application trigger was accepted")
	}
	assertReleaseRejectedNoStateChange(t, db, "R-TRIGGER", commitmentReserved)
	if _, err := db.Exec(`UPDATE refund_applications SET state = 'REJECTED' WHERE refund_id = 'R-TRIGGER'`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseCommitmentDryRunWritesNothing(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-DRY", 1000, commitmentReserved)
	req := releaseRequest("R-DRY", 1000)
	req.DryRun = true
	res, err := svc.ReleaseRefundCommitment(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if res.State != commitmentReserved || res.AlreadyReleased {
		t.Fatalf("dry-run result = %+v", res)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-DRY'`); got != 0 {
		t.Fatalf("dry-run release rows = %d", got)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM order_refund_commitments WHERE refund_id = 'R-DRY'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != commitmentReserved {
		t.Fatalf("dry-run state = %s", state)
	}
}

func TestReleaseCommitmentConcurrentOnlyOne(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-CONC", 1000, commitmentReserved)
	reqA := releaseRequest("R-CONC", 1000)
	reqB := releaseRequest("R-CONC", 1000)
	reqA.ReleaseID = "REL-CONC-A"
	reqA.AuthorizationID = "AUTH-CONC-A"
	reqB.ReleaseID = "REL-CONC-B"
	reqB.AuthorizationID = "AUTH-CONC-B"

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, req := range []RefundCommitmentReleaseRequest{reqA, reqB} {
		wg.Add(1)
		go func(index int, request RefundCommitmentReleaseRequest) {
			defer wg.Done()
			_, errs[index] = svc.ReleaseRefundCommitment(context.Background(), request)
		}(i, req)
	}
	wg.Wait()
	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent successes = %d, errs = %v", successes, errs)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-CONC'`); got != 1 {
		t.Fatalf("concurrent release rows = %d", got)
	}
}

func TestReleaseCommitmentTriggerVariants(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-WITHDRAW", 1000, commitmentReserved)
	if _, err := db.Exec(`INSERT INTO refund_applications (refund_id, source, order_no, state)
		VALUES ('R-WITHDRAW','aftersale','ORD-REL','CANCELLED')`); err != nil {
		t.Fatal(err)
	}
	req := releaseRequest("R-WITHDRAW", 1000)
	req.ReasonCode = "USER_WITHDRAW"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err != nil {
		t.Fatal(err)
	}

	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-FAILED", 1000, commitmentReserved)
	failed := releaseRequest("R-FAILED", 1000)
	failed.ReasonCode = "FAILED_PERMANENT"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), failed); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseCommitmentAuthorizationReuse(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-AUTH1", 1000, commitmentReserved)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-AUTH2", 1000, commitmentReserved)
	first := releaseRequest("R-AUTH1", 1000)
	first.AuthorizationID = "AUTH-SHARED"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	second := releaseRequest("R-AUTH2", 1000)
	second.AuthorizationID = "AUTH-SHARED"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), second); err == nil {
		t.Fatal("authorization_id reuse was accepted")
	}
	assertReleaseRejectedNoStateChange(t, db, "R-AUTH2", commitmentReserved)
}

func TestReleaseCommitmentRejectsActiveCaseStates(t *testing.T) {
	for _, state := range []string{refundCaseAdmitted, refundCaseExecuting, refundCaseUnknown, refundCaseSucceeded} {
		t.Run(state, func(t *testing.T) {
			db := orderTestDB(t)
			refundID := "R-CASE-" + state
			seedReleaseCommitment(t, db, "ORD-REL", "G1", refundID, 1000, commitmentReserved)
			if _, err := db.Exec(`INSERT INTO refund_cases
				(case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version)
				VALUES (?,?,?,?,?,?,?,?,1)`, refundID, refundID, "", refundKindAfterSale, "ORD-REL", "aftersale", 1000, state); err != nil {
				t.Fatal(err)
			}
			svc := legacyService(db)
			req := releaseRequest(refundID, 1000)
			if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
				t.Fatalf("case %s release must be rejected", state)
			}
			assertReleaseRejectedNoStateChange(t, db, refundID, commitmentReserved)
		})
	}
}

func TestReleaseCommitmentTCCChildPerGroup(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	ctx := context.Background()
	for _, tc := range []struct {
		refundID string
		state    string
		allowed  bool
	}{
		{"TCC-CHILD-FAILED", refundCaseFailed, true},
		{"TCC-CHILD-SUCCEEDED", refundCaseSucceeded, false},
	} {
		seedReleaseCommitment(t, db, "ORD-REL", "G1", tc.refundID, 1000, commitmentReserved)
		if _, err := db.Exec(`INSERT INTO refund_cases
			(case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version)
			VALUES (?,?,?,?,?,?,?,?,1)`, tc.refundID, tc.refundID, "TCC-PARENT", refundKindTCCGroup, "ORD-REL", "tcc", 1000, tc.state); err != nil {
			t.Fatal(err)
		}
		_, err := svc.ReleaseRefundCommitment(ctx, releaseRequest(tc.refundID, 1000))
		if tc.allowed && err != nil {
			t.Fatalf("%s release: %v", tc.refundID, err)
		}
		if !tc.allowed && err == nil {
			t.Fatalf("%s release must be rejected", tc.refundID)
		}
	}
}

func TestReleaseCommitmentDryRunDoesNotCommitOrLog(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-DRY", 1000, commitmentReserved)
	var logs bytes.Buffer
	svc.log = slog.New(slog.NewTextHandler(&logs, nil))
	req := releaseRequest("R-DRY", 1000)
	req.DryRun = true
	res, err := svc.ReleaseRefundCommitment(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if res.State != commitmentReserved || res.AlreadyReleased {
		t.Fatalf("dry-run result = %+v", res)
	}
	if strings.Contains(logs.String(), "refund commitment released") {
		t.Fatalf("dry run emitted the success log: %s", logs.String())
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-DRY'`); got != 0 {
		t.Fatalf("dry-run release rows = %d, want 0", got)
	}
}

func TestReleaseCommitmentIdempotentReplayDoesNotLogAgain(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-REPLAY", 1000, commitmentReserved)
	var logs bytes.Buffer
	svc.log = slog.New(slog.NewTextHandler(&logs, nil))
	req := releaseRequest("R-REPLAY", 1000)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	logs.Reset()
	res, err := svc.ReleaseRefundCommitment(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !res.AlreadyReleased {
		t.Fatalf("replay result = %+v, want AlreadyReleased", res)
	}
	if strings.Contains(logs.String(), "refund commitment released") {
		t.Fatalf("idempotent replay emitted the success log: %s", logs.String())
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-REPLAY'`); got != 1 {
		t.Fatalf("release rows after replay = %d, want 1", got)
	}
}

func TestReleaseCommitmentOrdinaryTaskMustBeTerminalWhenConfigured(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	tasks := &fakeRefundTaskClient{precheckStatus: "PENDING"}
	svc.EnableRefundOpsCommand(tasks, "secret", "")
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-TASK", 1000, commitmentReserved)
	req := releaseRequest("R-TASK", 1000)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
		t.Fatal("ordinary release with a PENDING task must be rejected")
	}
	if state, version := loadReleaseCommitment(t, db, "R-TASK"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment after rejection = %s v%d, want RESERVED v1", state, version)
	}
	tasks.precheckStatus = "FAILED_PERMANENT"
	if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err != nil {
		t.Fatalf("ordinary release with a terminal task: %v", err)
	}
}

func TestReleaseCommitmentUnconfiguredTaskClientFailsClosed(t *testing.T) {
	db := orderTestDB(t)
	svc := &Service{db: db, log: slog.New(slog.NewTextHandler(io.Discard, nil)), now: time.Now}
	svc.EnableManualRefundRelease()
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-NOCLIENT", 1000, commitmentReserved)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), releaseRequest("R-NOCLIENT", 1000)); err == nil {
		t.Fatal("ordinary release without a task client must fail closed")
	}
	if state, version := loadReleaseCommitment(t, db, "R-NOCLIENT"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment = %s v%d, want RESERVED v1", state, version)
	}
}

func TestReleaseCommitmentPaymentFactSettlesCommitment(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	payments := &fakePaymentPort{refundFacts: map[string]*pb.Refund{
		"R-PAY": {RefundId: "R-PAY", PaymentNo: "PAY-REL", Status: tccRefundStatusSucceeded, AmountCent: 1000},
	}}
	svc.EnableSettlementClients(payments, &fakeFulfillmentPort{})
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-PAY", 1000, commitmentReserved)
	if _, err := svc.ReleaseRefundCommitment(context.Background(), releaseRequest("R-PAY", 1000)); err == nil {
		t.Fatal("release must be refused when Payment already refunded")
	}
	state, version := loadReleaseCommitment(t, db, "R-PAY")
	if state != commitmentSettled || version != 2 {
		t.Fatalf("commitment = %s v%d, want SETTLED v2", state, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-PAY'`); got != 0 {
		t.Fatalf("release rows = %d, want 0", got)
	}
}

func TestReleaseCommitmentRejectsNonManualEntry(t *testing.T) {
	db := orderTestDB(t)
	var logs bytes.Buffer
	svc := &Service{
		db: db, log: slog.New(slog.NewTextHandler(&logs, nil)), now: time.Now,
		refundTasks: &fakeRefundTaskClient{precheckStatus: "FAILED_PERMANENT"},
	}
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-NONMANUAL", 1000, commitmentReserved)
	_, err := svc.ReleaseRefundCommitment(context.Background(), releaseRequest("R-NONMANUAL", 1000))
	if !apperr.IsCode(err, apperr.CodePermissionDenied) {
		t.Fatalf("non-manual release error = %v, want PERMISSION_DENIED", err)
	}
	if state, version := loadReleaseCommitment(t, db, "R-NONMANUAL"); state != commitmentReserved || version != 1 {
		t.Fatalf("commitment = %s v%d, want RESERVED v1", state, version)
	}
	if !strings.Contains(logs.String(), "manual release is not enabled") {
		t.Fatalf("missing non-manual rejection log: %s", logs.String())
	}
}
