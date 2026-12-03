package order

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

func TestRunRefundCaseOnce(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "W1", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "WI", RefundID: "WR", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "W1", "PRE"); err != nil {
		t.Fatal(err)
	}
	if err := runRefundCaseOnce(ctx, db, svc, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	got, _ := svc.LoadRefundCase(ctx, "W1")
	if got.State != refundCaseExecuting {
		t.Fatalf("state = %s", got.State)
	}
}
