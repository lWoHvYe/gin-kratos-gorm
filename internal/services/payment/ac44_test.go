package payment

import (
	"context"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

// AC-44: repeated callback delivery for the same (channel,event_id), and a
// replay of the same payment_no under a new event id, must produce exactly one
// settlement side effect.
func TestAC44DuplicateCallbackSingleEffect(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC44", "ORD-AC44", statusPending, 1000, 0, 0)
	port := &ac43OrderPort{order: &pb.Order{OrderNo: "ORD-AC44", Status: "PENDING_PAYMENT", PayCent: 1000}}
	svc := New(db, port, "", nil)

	cb := &pb.CallbackRequest{
		PaymentNo: "PAY-AC44", Channel: "mock", EventId: "EV-AC44-1", AmountCent: 1000, Status: "SUCCEEDED",
	}
	if _, err := svc.Callback(ctx, cb); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Callback(ctx, cb); err != nil {
		t.Fatalf("duplicate event must be idempotent: %v", err)
	}
	replay := &pb.CallbackRequest{
		PaymentNo: cb.GetPaymentNo(), Channel: cb.GetChannel(), EventId: "EV-AC44-2",
		AmountCent: cb.GetAmountCent(), Status: cb.GetStatus(),
	}
	if _, err := svc.Callback(ctx, replay); err != nil {
		t.Fatalf("same payment under a new event must be idempotent: %v", err)
	}

	var intents, tasks, succeeded, refunds int
	for query, target := range map[string]*int{
		`SELECT COUNT(*) FROM payment_intents WHERE payment_no = 'PAY-AC44' AND status = 'SUCCEEDED'`:             &intents,
		`SELECT COUNT(*) FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC44'`:                             &tasks,
		`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'PAY-AC44' AND event_type = 'payment.succeeded'`: &succeeded,
		`SELECT COUNT(*) FROM refunds WHERE payment_no = 'PAY-AC44'`:                                              &refunds,
	} {
		if err := db.QueryRow(query).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	if intents != 1 || tasks != 1 || succeeded != 1 || refunds != 0 {
		t.Fatalf("effects after replays = intents %d / tasks %d / succeeded %d / refunds %d, want 1/1/1/0",
			intents, tasks, succeeded, refunds)
	}
}
