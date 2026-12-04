package order

import (
	"context"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
)

func TestSubmitCaseIdentityConflict(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "IDC", Kind: refundKindAfterSale, OrderNo: "O1", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "I", RefundID: "R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*RefundCase{
		{CaseID: "IDC", Kind: refundKindAfterSale, OrderNo: "O2", Source: "aftersale", AmountCent: 10},
		{CaseID: "IDC", Kind: refundKindAfterSale, OrderNo: "O1", Source: "tcc", AmountCent: 10},
		{CaseID: "IDC", Kind: refundKindAfterSale, OrderNo: "O1", Source: "aftersale", AmountCent: 20},
	} {
		if _, err := svc.SubmitRefundCase(ctx, bad, []RefundItem{{ItemID: "I2", RefundID: "R2", AmountCent: bad.AmountCent}}, []RefundAllocation{{PaymentNo: "P", AmountCent: bad.AmountCent}}); !apperr.IsCode(err, apperr.CodeConflict) {
			t.Fatalf("identity conflict = %v", err)
		}
	}
}

func TestReviewCaseCannotExecute(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "REV", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "I", RefundID: "R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "REV", "REVIEW_REQUIRED"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteRefundCase(ctx, "REV"); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("review execute = %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id='REV' AND event_type='refund.execute'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("review execute outbox = %d", n)
	}
}

func TestExecutedCaseCancelRejected(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "CANX", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "I", RefundID: "R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "CANX", "PRE"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteRefundCase(ctx, "CANX"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CancelRefundCase(ctx, "CANX"); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("executed cancel = %v", err)
	}
}
