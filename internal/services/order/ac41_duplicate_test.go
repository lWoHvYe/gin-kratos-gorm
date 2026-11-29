package order

import (
	"context"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

// AC-41: a second successful capture for an already-paid order is rejected with
// the DUPLICATE_PAYMENT code (message-carried per ERRCODE-CLOSE-01) and the
// first effective payment is preserved.
func TestAC41SecondPaymentCarriesDuplicateCode(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedTccOrder(t, db, "ORD-AC41", 1000, 1000, 0, 0, "PAY-AC41-A")
	ctx := context.Background()
	_, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC41", PaymentNo: "PAY-AC41-B", PaidCent: 1000})
	if err == nil || !strings.Contains(err.Error(), "DUPLICATE_PAYMENT") {
		t.Fatalf("second payment error = %v, want DUPLICATE_PAYMENT", err)
	}
	var settlementNo string
	if err := db.QueryRow(`SELECT settlement_payment_no FROM orders WHERE order_no = 'ORD-AC41'`).Scan(&settlementNo); err != nil {
		t.Fatal(err)
	}
	if settlementNo != "PAY-AC41-A" {
		t.Fatalf("settlement_payment_no = %q, want the first payment", settlementNo)
	}
	if _, err := svc.TccConfirmMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo: "ORD-AC41", PaymentNo: "PAY-AC41-B", PaidCent: 1000}); err == nil || !strings.Contains(err.Error(), "DUPLICATE_PAYMENT") {
		t.Fatalf("TCC confirm second payment error = %v, want DUPLICATE_PAYMENT", err)
	}
}
