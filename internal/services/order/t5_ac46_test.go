package order

import (
	"context"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
)

// AC-46: when payment has already won, cancelling is refused; the order stays
// PAID and no cancellation side effect is written. The AC names
// ORDER_ALREADY_PAID, but the current implementation only uses a message (the
// code taxonomy was withdrawn under ERRCODE-CLOSE-01), so this test asserts the
// behavioural contract.
func TestAC46PaidOrderCannotBeCancelled(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()
	seedSettlementOrder(t, db, "ORD-AC46", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`UPDATE orders SET settlement_payment_no = 'PAY-AC46' WHERE order_no = 'ORD-AC46'`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CancelOrder(ctx, &pb.CancelOrderRequest{OrderNo: "ORD-AC46", UserId: 1}); err == nil {
		t.Fatal("a PAID order must not be cancellable")
	}
	var status, refundState string
	var refunded int64
	if err := db.QueryRow(`SELECT status, refund_state, refunded_cent FROM orders WHERE order_no = 'ORD-AC46'`).
		Scan(&status, &refundState, &refunded); err != nil {
		t.Fatal(err)
	}
	if status != statusPaid || refundState != refundStateNone || refunded != 0 {
		t.Fatalf("order after rejected cancel = (%s, %s, refunded %d)", status, refundState, refunded)
	}
	var cancelled int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-AC46' AND to_status = ?`, statusCancelled).Scan(&cancelled); err != nil {
		t.Fatal(err)
	}
	if cancelled != 0 {
		t.Fatalf("rejected cancel wrote %d CANCELLED status rows", cancelled)
	}
}

// AC-46: the same payment is idempotent; a different payment must not overwrite
// the settlement identity.
func TestAC46MarkPaidSamePaymentIdempotentOtherPaymentConflicts(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()
	seedSettlementOrder(t, db, "ORD-AC46-IDEM", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`UPDATE orders SET settlement_payment_no = 'PAY-SAME' WHERE order_no = 'ORD-AC46-IDEM'`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC46-IDEM", PaymentNo: "PAY-SAME", PaidCent: 1000}); err != nil {
		t.Fatalf("same payment must be idempotent: %v", err)
	}
	if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC46-IDEM", PaymentNo: "PAY-OTHER", PaidCent: 1000}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("different payment err = %v, want conflict", err)
	}
	var paymentNo string
	if err := db.QueryRow(`SELECT settlement_payment_no FROM orders WHERE order_no = 'ORD-AC46-IDEM'`).Scan(&paymentNo); err != nil {
		t.Fatal(err)
	}
	if paymentNo != "PAY-SAME" {
		t.Fatalf("settlement identity overwritten: %q", paymentNo)
	}
}
