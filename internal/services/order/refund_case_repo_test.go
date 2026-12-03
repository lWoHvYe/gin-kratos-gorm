package order

import (
	"context"
	"database/sql"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
)

func refundCaseTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := orderTestDB(t)
	for _, table := range []string{"refund_case_claims", "refund_review_commands", "refund_allocations", "refund_items", "refund_cases"} {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + table); err != nil {
			t.Fatal(err)
		}
	}
	applyOrderTestMigration(t, db, "0027_refund_cases.sql")
	applyOrderTestMigration(t, db, "0028_refund_case_refund_id.sql")
	applyOrderTestMigration(t, db, "0028_refund_case_refund_id.sql")
	for _, table := range []string{"refund_case_claims", "refund_review_commands", "refund_allocations", "refund_items", "refund_cases"} {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestSubmitAdmissionCancelRefundCase(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db, now: nil}
	ctx := context.Background()
	c := &RefundCase{CaseID: "C1", Kind: refundKindAfterSale, OrderNo: "O1", Source: "aftersale", AmountCent: 100}
	items := []RefundItem{{ItemID: "I1", RefundID: "R1", GroupNo: "G1", AmountCent: 100}}
	allocs := []RefundAllocation{{PaymentNo: "P1", AmountCent: 100}}
	got, err := svc.SubmitRefundCase(ctx, c, items, allocs)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if got.State != refundCaseRequested {
		t.Fatalf("state = %s", got.State)
	}
	// Idempotent replay.
	if _, err := svc.SubmitRefundCase(ctx, c, items, allocs); err != nil {
		t.Fatalf("replay: %v", err)
	}
	// Different identity conflicts.
	if _, err := svc.SubmitRefundCase(ctx, &RefundCase{CaseID: "C1", Kind: refundKindAfterSale, OrderNo: "O2", Source: "aftersale", AmountCent: 100}, items, allocs); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("conflict = %v", err)
	}
	if _, err := svc.AdmissionResult(ctx, "C1", "REVIEW_REQUIRED"); err != nil {
		t.Fatalf("review: %v", err)
	}
	if _, err := svc.CancelRefundCase(ctx, "C1"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	got, _ = svc.LoadRefundCase(ctx, "C1")
	if got.State != refundCaseCancelled {
		t.Fatalf("final state = %s", got.State)
	}
}

func TestRefundCaseSumAndZero(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	base := &RefundCase{CaseID: "C2", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 100}
	if _, err := svc.SubmitRefundCase(ctx, base, []RefundItem{{ItemID: "I", RefundID: "R", AmountCent: 50}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 100}}); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("item sum = %v", err)
	}
	zero := &RefundCase{CaseID: "Z1", Kind: refundKindZero, OrderNo: "O", Source: "system_zero", AmountCent: 0}
	if _, err := svc.SubmitRefundCase(ctx, zero, nil, nil); err != nil {
		t.Fatalf("zero submit: %v", err)
	}
	if _, err := svc.ConfirmZeroRefundCase(ctx, "Z1"); err != nil {
		t.Fatalf("confirm zero: %v", err)
	}
	// Positive case cannot DONE_ZERO.
	pos := &RefundCase{CaseID: "P1", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, pos, []RefundItem{{ItemID: "I2", RefundID: "R2", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P2", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ConfirmZeroRefundCase(ctx, "P1"); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("positive zero = %v", err)
	}
}

func TestRearmAbandonRefundCase(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	for _, id := range []string{"A1", "A2"} {
		c := &RefundCase{CaseID: id, Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
		if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: id + "I", RefundID: id + "R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: id + "P", AmountCent: 10}}); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.AdmissionResult(ctx, id, "REVIEW_REQUIRED"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.RearmRefundCase(ctx, "A1"); err != nil {
		t.Fatalf("rearm: %v", err)
	}
	if _, err := svc.AbandonRefundCase(ctx, "A2"); err != nil {
		t.Fatalf("abandon: %v", err)
	}
}

func TestCreatePaymentCorrectionCase(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	got, err := svc.CreatePaymentCorrectionCase(context.Background(), "O1", "P1", 100, "dup")
	if err != nil {
		t.Fatalf("correction: %v", err)
	}
	if got.State != refundCaseAdmitted || got.Kind != refundKindCorrection {
		t.Fatalf("case = %+v", got)
	}
	// Replay is idempotent (same case id/identity).
	if _, err := svc.CreatePaymentCorrectionCase(context.Background(), "O1", "P1", 100, "dup"); err != nil {
		t.Fatalf("replay: %v", err)
	}
}

func TestLegacyResolve(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	if _, err := svc.CreateLegacyRefundCase(ctx, "O", "LEG-1", 100); err != nil {
		t.Fatalf("create legacy: %v", err)
	}
	// Unresolved legacy has no allocations and cannot execute.
	if _, err := svc.ExecuteRefundCase(ctx, "LEG-1"); err == nil {
		t.Fatal("unresolved legacy executed")
	}
	got, err := svc.ResolveLegacyRefundPayment(ctx, "LEG-1", "P1", []RefundAllocation{{PaymentNo: "P1", AmountCent: 100}})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got.State != refundCaseAdmitted || got.PaymentNo != "P1" {
		t.Fatalf("resolved = %+v", got)
	}
	if _, err := svc.ExecuteRefundCase(ctx, "LEG-1"); err != nil {
		t.Fatalf("execute legacy: %v", err)
	}
}

func TestBindRefundCaseAdmissionTx(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "BIND", RefundID: "RID", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "I", RefundID: "RID", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	tx, _ := db.BeginTx(ctx, nil)
	if err := bindRefundCaseAdmissionTx(ctx, tx, "RID", refundReviewRequired); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	got, _ := svc.LoadRefundCase(ctx, "BIND")
	if got.State != refundCaseReviewRequired || got.AdmissionResult != refundReviewRequired {
		t.Fatalf("case = %+v", got)
	}
	tx, _ = db.BeginTx(ctx, nil)
	if err := bindRefundCaseAdmissionTx(ctx, tx, "RID", "PRE"); err != nil {
		t.Fatal(err)
	}
	_ = tx.Commit()
	got, _ = svc.LoadRefundCase(ctx, "BIND")
	if got.AdmissionResult != "PRE" {
		t.Fatalf("admission = %s", got.AdmissionResult)
	}
}
