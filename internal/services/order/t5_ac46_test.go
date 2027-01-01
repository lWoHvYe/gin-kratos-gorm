package order

import (
	"context"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-46: when payment has already won, cancelling is refused at the status
// gate; the order stays PAID and no cancellation side effect is written
// (outbox, status log, group, refund admission). The AC names
// ORDER_ALREADY_PAID, but the code taxonomy was withdrawn under
// ERRCODE-CLOSE-01, so this test asserts the behavioural contract and the
// target gate (not any arbitrary error).
func TestAC46PaidOrderCannotBeCancelled(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()
	seedSettlementOrder(t, db, "ORD-AC46", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`UPDATE orders SET settlement_payment_no = 'PAY-AC46' WHERE order_no = 'ORD-AC46'`); err != nil {
		t.Fatal(err)
	}
	_, err := svc.CancelOrder(ctx, &pb.CancelOrderRequest{OrderNo: "ORD-AC46", UserId: 1})
	if err == nil || !strings.Contains(err.Error(), "cannot be cancelled in status") {
		t.Fatalf("PAID cancel err = %v, want the status gate", err)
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
	for _, q := range []struct {
		name  string
		query string
	}{
		{"cancelled status log", `SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-AC46' AND to_status = 'CANCELLED'`},
		{"any status log", `SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-AC46'`},
		{"order.cancelled outbox", `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-AC46'`},
		{"fulfillment groups", `SELECT COUNT(*) FROM order_fulfillment_groups WHERE order_no = 'ORD-AC46'`},
		{"refund admissions", `SELECT COUNT(*) FROM order_refund_admissions WHERE order_no = 'ORD-AC46'`},
	} {
		var n int
		if err := db.QueryRow(q.query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s = %d, want 0", q.name, n)
		}
	}
}

// AC-46: the same payment is idempotent without writing duplicate side effects;
// a different payment must not overwrite the settlement identity, and neither
// path may move the order back to an unpaid state.
func TestAC46MarkPaidSamePaymentIdempotentOtherPaymentConflicts(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()
	seedSettlementOrder(t, db, "ORD-AC46-IDEM", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`UPDATE orders SET settlement_payment_no = 'PAY-SAME' WHERE order_no = 'ORD-AC46-IDEM'`); err != nil {
		t.Fatal(err)
	}
	assertUnpaidSideEffectsAbsent := func(stage string) {
		t.Helper()
		var status, paymentNo string
		var paid int64
		if err := db.QueryRow(`SELECT status, paid_cent, settlement_payment_no FROM orders WHERE order_no = 'ORD-AC46-IDEM'`).
			Scan(&status, &paid, &paymentNo); err != nil {
			t.Fatal(err)
		}
		if status != statusPaid || paid != 1000 || paymentNo != "PAY-SAME" {
			t.Fatalf("%s: order = (%s, paid %d, payment %q)", stage, status, paid, paymentNo)
		}
		var logs, events int
		if err := db.QueryRow(`SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-AC46-IDEM'`).Scan(&logs); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-AC46-IDEM'`).Scan(&events); err != nil {
			t.Fatal(err)
		}
		if logs != 0 || events != 0 {
			t.Fatalf("%s: duplicate side effects (status_logs %d, outbox %d)", stage, logs, events)
		}
	}

	if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC46-IDEM", PaymentNo: "PAY-SAME", PaidCent: 1000}); err != nil {
		t.Fatalf("same payment must be idempotent: %v", err)
	}
	assertUnpaidSideEffectsAbsent("same payment")

	if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC46-IDEM", PaymentNo: "PAY-OTHER", PaidCent: 1000}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("different payment err = %v, want conflict", err)
	}
	assertUnpaidSideEffectsAbsent("different payment")
}
