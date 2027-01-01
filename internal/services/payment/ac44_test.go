package payment

import (
	"context"
	"database/sql"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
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
	// AC-44 event dedup: the duplicate (channel,event_id) is not inserted
	// again, while the same payment under a new event is a distinct callback.
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_callbacks
		WHERE payment_no = 'PAY-AC44'`); got != 2 {
		t.Fatalf("payment_callbacks = %d, want 2 (duplicate event deduped)", got)
	}
	// The order reconciliation is replayed for every accepted callback (the
	// duplicate event is a no-op in the local ledger, but still re-runs the
	// idempotent MarkPaid); exactly three calls prove no extra fan-out.
	if port.markPaidCalls != 3 {
		t.Fatalf("MarkPaid calls = %d, want 3", port.markPaidCalls)
	}
}

func countPaymentRows(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
