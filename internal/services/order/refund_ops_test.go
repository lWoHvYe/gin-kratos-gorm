package order

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
)

func refundOpsTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := orderTestDB(t)
	applyOrderTestMigration(t, db, "0026_refund_ops.sql")
	for _, table := range []string{"refund_ops_actions", "refund_ops_approvals", "refund_ops_authorizations", "refund_review_claims"} {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func newRefundOpsService(db *sql.DB) *Service {
	return New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
}

func baseAuthorization(t *testing.T, action string, amount int64) *RefundOpsAuthorization {
	t.Helper()
	return &RefundOpsAuthorization{
		AuthorizationID:  "AUTH-" + action,
		OpID:             "OP-" + action,
		Action:           action,
		RefundID:         "RFD-1",
		OrderNo:          "ORD-1",
		GroupNo:          "G1",
		AmountCent:       amount,
		OperatorID:       10,
		ReasonCode:       "FAILED_PERMANENT",
		EvidenceRef:      "S6:NO_WAYBILL:ORD-1/G1",
		Ticket:           "RVW:RFD-1",
		OwnerApprovalRef: "OWNER-1",
		ExpiresAt:        time.Now().Add(time.Hour).UTC(),
	}
}

func TestRefundOpsAuthorizationTwoPhase(t *testing.T) {
	db := refundOpsTestDB(t)
	svc := newRefundOpsService(db)
	ctx := context.Background()

	a := baseAuthorization(t, refundOpsActionRearm, 50000)
	if err := svc.createRefundOpsAuthorization(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}
	// A reviewer cannot skip the authorizer.
	if err := svc.approveRefundOpsAuthorization(ctx, a.AuthorizationID, "reviewer", 30, "tok-r"); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("reviewer before authorizer = %v, want conflict", err)
	}
	if err := svc.approveRefundOpsAuthorization(ctx, a.AuthorizationID, "authorizer", 20, "tok-a"); err != nil {
		t.Fatalf("authorizer: %v", err)
	}
	// Below 100000 the second review is not allowed.
	if err := svc.approveRefundOpsAuthorization(ctx, a.AuthorizationID, "reviewer", 30, "tok-r"); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("reviewer below threshold = %v, want invalid", err)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM refund_ops_authorizations WHERE authorization_id = ?`, a.AuthorizationID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != refundOpsApproved {
		t.Fatalf("state = %s, want APPROVED", state)
	}
}

func TestRefundOpsHighAmountRequiresSecondApprovalAndConsumesOnce(t *testing.T) {
	db := refundOpsTestDB(t)
	svc := newRefundOpsService(db)
	ctx := context.Background()

	a := baseAuthorization(t, refundOpsActionRelease, 150000)
	if err := svc.createRefundOpsAuthorization(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.approveRefundOpsAuthorization(ctx, a.AuthorizationID, "authorizer", 20, "tok-a"); err != nil {
		t.Fatalf("authorizer: %v", err)
	}
	// The first approve cannot execute a >=100000 action.
	tx, _ := db.BeginTx(ctx, nil)
	if err := consumeRefundOpsAuthorization(ctx, tx, a.AuthorizationID, time.Now()); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("consume before second review = %v, want conflict", err)
	}
	_ = tx.Rollback()
	if err := svc.approveRefundOpsAuthorization(ctx, a.AuthorizationID, "reviewer", 30, "tok-r"); err != nil {
		t.Fatalf("reviewer: %v", err)
	}
	tx, _ = db.BeginTx(ctx, nil)
	if err := consumeRefundOpsAuthorization(ctx, tx, a.AuthorizationID, time.Now()); err != nil {
		t.Fatalf("consume: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx, _ = db.BeginTx(ctx, nil)
	defer func() { _ = tx.Rollback() }()
	if err := consumeRefundOpsAuthorization(ctx, tx, a.AuthorizationID, time.Now()); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("double consume = %v, want conflict", err)
	}
}

func TestRefundOpsAbandonRequiresOwnerApproval(t *testing.T) {
	db := refundOpsTestDB(t)
	svc := newRefundOpsService(db)
	a := baseAuthorization(t, refundOpsActionAbandon, 1000)
	a.OwnerApprovalRef = ""
	if err := svc.createRefundOpsAuthorization(context.Background(), a); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("abandon without owner approval = %v, want invalid", err)
	}
}

func TestRefundOpsClaimAndQueue(t *testing.T) {
	db := refundOpsTestDB(t)
	svc := newRefundOpsService(db)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent, version)
		VALUES ('RFD-1','ORD-1','G1','REVIEW_REQUIRED','PENDING_REMOTE',5000,1)`); err != nil {
		t.Fatal(err)
	}
	if err := svc.claimRefundReview(ctx, "RFD-1", 77, "RVW:RFD-1"); err != nil {
		t.Fatalf("claim: %v", err)
	}
	items, err := svc.refundOpsQueue(ctx, 10)
	if err != nil {
		t.Fatalf("queue: %v", err)
	}
	if len(items) != 1 || items[0].OwnerID != 77 || items[0].Ticket != "RVW:RFD-1" {
		t.Fatalf("queue = %+v", items)
	}
}

func TestRefundOpsAuthorizationRequiresReasonAndEvidence(t *testing.T) {
	db := refundOpsTestDB(t)
	svc := &Service{db: db, now: time.Now}
	for _, tc := range []struct {
		name   string
		mutate func(*RefundOpsAuthorization)
	}{
		{"missing-reason", func(a *RefundOpsAuthorization) { a.ReasonCode = "" }},
		{"missing-evidence", func(a *RefundOpsAuthorization) { a.EvidenceRef = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := baseAuthorization(t, refundOpsActionRearm, 1000)
			a.AuthorizationID += "-" + tc.name
			a.OpID += "-" + tc.name
			tc.mutate(a)
			if err := svc.createRefundOpsAuthorization(context.Background(), a); err == nil {
				t.Fatal("authorization without reason/evidence must be rejected")
			}
		})
	}
}
