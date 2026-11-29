package order

import (
	"context"
	"testing"
)

// AC-53: the whole-order refund judgement is driven by the order-level
// captured/refunded aggregate across all intents, not by one intent's amount.
// Two different payments refund 6000 then 4000 of a 10000 capture: the order
// only becomes REFUNDED when the aggregate reaches captured, and a replayed
// older aggregate never downgrades it.
func TestAC53MultiIntentOrderLevelProjection(t *testing.T) {
	db := orderTestDB(t)
	svc := consumerTestService(t, db)
	ctx := context.Background()
	seedTccOrder(t, db, "ORD-AC53", 10000, 10000, 0, 0, "PAY-AC53-A")

	if err := applyPaymentRefunded(ctx, svc, paymentRefundedEvent{
		PaymentNo: "PAY-AC53-A", OrderNo: "ORD-AC53",
		AmountCent: 6000, RefundedCent: 6000, OrderRefundedCent: 6000, CapturedCent: 10000,
	}); err != nil {
		t.Fatal(err)
	}
	refunded, refundStatus, refundState, _ := loadOrderRefundProjection(t, db, "ORD-AC53")
	if refunded != 6000 || refundStatus != statusPartiallyRefunded || refundState != refundStatePartial {
		t.Fatalf("after intent A = %d/%s/%s, want 6000/PARTIALLY_REFUNDED/PARTIAL", refunded, refundStatus, refundState)
	}

	// The second intent alone moved 4000, but the order-level aggregate is
	// 10000 (== captured), so the order is fully refunded.
	if err := applyPaymentRefunded(ctx, svc, paymentRefundedEvent{
		PaymentNo: "PAY-AC53-B", OrderNo: "ORD-AC53",
		AmountCent: 4000, RefundedCent: 4000, OrderRefundedCent: 10000, CapturedCent: 10000,
	}); err != nil {
		t.Fatal(err)
	}
	refunded, refundStatus, refundState, _ = loadOrderRefundProjection(t, db, "ORD-AC53")
	if refunded != 10000 || refundStatus != statusRefunded || refundState != refundStateFull {
		t.Fatalf("after intent B = %d/%s/%s, want 10000/REFUNDED/FULL", refunded, refundStatus, refundState)
	}

	// A replayed older aggregate must not downgrade a fully refunded order.
	if err := applyPaymentRefunded(ctx, svc, paymentRefundedEvent{
		PaymentNo: "PAY-AC53-A", OrderNo: "ORD-AC53",
		AmountCent: 6000, RefundedCent: 6000, OrderRefundedCent: 6000, CapturedCent: 10000,
	}); err != nil {
		t.Fatal(err)
	}
	refunded, refundStatus, refundState, _ = loadOrderRefundProjection(t, db, "ORD-AC53")
	if refunded != 10000 || refundStatus != statusRefunded || refundState != refundStateFull {
		t.Fatalf("replayed aggregate downgraded order to %d/%s/%s", refunded, refundStatus, refundState)
	}
}
