package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-C7: both succeeded and failed outbox events carry the full field set the
// Spec/registry consume, not just the subset the old test checked.
func TestAC_C7OutboxFields(t *testing.T) {
	in := &intent{
		PaymentNo: "PAY-C7", OrderNo: "ORD-C7", UserID: 7,
		AmountCent: 100, Channel: "mock",
	}
	cases := []struct {
		status    string
		topic     string
		eventType string
	}{
		{statusSucceeded, topicPaymentSucceeded, eventSucceeded},
		{statusFailed, topicPaymentFailed, eventFailed},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			ev := paymentEvent(in, tc.status)
			if ev.Topic != tc.topic || ev.EventType != tc.eventType || ev.AggregateID != in.PaymentNo {
				t.Fatalf("event = %+v, want topic=%s type=%s aggregate=%s", ev, tc.topic, tc.eventType, in.PaymentNo)
			}
			payload, ok := ev.Payload.(map[string]any)
			if !ok {
				t.Fatalf("payload type = %T", ev.Payload)
			}
			want := map[string]any{
				"payment_no":  in.PaymentNo,
				"order_no":    in.OrderNo,
				"user_id":     in.UserID,
				"amount_cent": in.AmountCent,
				"channel":     in.Channel,
				"status":      tc.status,
			}
			if len(payload) != len(want) {
				t.Fatalf("payload has %d fields, want %d: %+v", len(payload), len(want), payload)
			}
			for key, value := range want {
				if payload[key] != value {
					t.Fatalf("payload[%s] = %v, want %v", key, payload[key], value)
				}
			}
		})
	}
}

// AC-C8: GetIntent and VerifyPayment are read-only. The test snapshots the
// intent row and the write-side tables before/after both calls; VerifyPayment
// uses the Order fake for its TCC query and no inventory/pricing client.
func TestAC_C8GetIntentAndVerifyPaymentReadOnly(t *testing.T) {
	db := paymentTestDB(t)
	seedPaymentIntent(t, db, "PAY-C8", "ORD-C8", statusSucceeded, 1000, 1000, 0)
	port := &ac43OrderPort{order: &pb.Order{OrderNo: "ORD-C8", QuoteId: "Q-C8"}}
	svc := New(db, port, "", nil)
	ctx := context.Background()

	before := c8Snapshot(t, db)
	got, err := svc.GetIntent(ctx, &pb.GetIntentRequest{PaymentNo: "PAY-C8"})
	if err != nil {
		t.Fatalf("GetIntent: %v", err)
	}
	if got.GetPaymentNo() != "PAY-C8" || got.GetOrderNo() != "ORD-C8" ||
		got.GetStatus() != statusSucceeded || got.GetCapturedCent() != 1000 {
		t.Fatalf("GetIntent = %+v", got)
	}

	verify, err := svc.VerifyPayment(ctx, &pb.VerifyPaymentRequest{PaymentNo: "PAY-C8"})
	if err != nil {
		t.Fatalf("VerifyPayment: %v", err)
	}
	if verify.GetIntentStatus() != statusSucceeded {
		t.Fatalf("VerifyPayment intent status = %s, want %s", verify.GetIntentStatus(), statusSucceeded)
	}
	if port.markPaidCalls != 0 {
		t.Fatalf("VerifyPayment called MarkPaid %d times, want 0", port.markPaidCalls)
	}
	if port.tccQueryCalls != 1 {
		t.Fatalf("VerifyPayment TCC queries = %d, want 1", port.tccQueryCalls)
	}
	after := c8Snapshot(t, db)
	if after != before {
		t.Fatalf("read APIs mutated state: before=%+v after=%+v", before, after)
	}
}

type c8SnapshotRow struct {
	intents, callbacks, outbox, refunds int
	status                              string
	captured, refunded                  int64
	version                             int64
}

func c8Snapshot(t *testing.T, db *sql.DB) c8SnapshotRow {
	t.Helper()
	var s c8SnapshotRow
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_intents`).Scan(&s.intents); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_callbacks`).Scan(&s.callbacks); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events`).Scan(&s.outbox); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM refunds`).Scan(&s.refunds); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT status, captured_cent, refunded_cent, version
		FROM payment_intents WHERE payment_no = 'PAY-C8'`).Scan(&s.status, &s.captured, &s.refunded, &s.version); err != nil {
		t.Fatal(err)
	}
	return s
}

// AC-C7 through the real Callback -> outbox path: the persisted
// outbox_events.payload, not just the builder return value, carries the six
// Spec fields for both succeeded and failed.
func TestAC_C7OutboxRowFields(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	cases := []struct {
		paymentNo, orderNo, eventID, status, eventType string
	}{
		{"PAY-C7I", "ORD-C7I", "EV-C7I", statusSucceeded, eventSucceeded},
		{"PAY-C7F", "ORD-C7F", "EV-C7F", statusFailed, eventFailed},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			seedPaymentIntent(t, db, tc.paymentNo, tc.orderNo, statusPending, 1000, 0, 0)
			port := &ac43OrderPort{order: &pb.Order{
				OrderNo: tc.orderNo, Status: "PENDING_PAYMENT", PayCent: 1000,
			}}
			svc := New(db, port, "", nil)
			if _, err := svc.Callback(ctx, &pb.CallbackRequest{
				PaymentNo: tc.paymentNo, Channel: "mock", EventId: tc.eventID,
				AmountCent: 1000, Status: tc.status,
			}); err != nil {
				t.Fatalf("Callback: %v", err)
			}
			var raw string
			if err := db.QueryRow(`SELECT payload FROM outbox_events
				WHERE aggregate_id = ? AND event_type = ?`, tc.paymentNo, tc.eventType).Scan(&raw); err != nil {
				t.Fatal(err)
			}
			var payload map[string]any
			if err := json.Unmarshal([]byte(raw), &payload); err != nil {
				t.Fatalf("payload JSON: %v (%s)", err, raw)
			}
			want := map[string]any{
				"payment_no": tc.paymentNo, "order_no": tc.orderNo,
				"user_id": float64(1), "amount_cent": float64(1000),
				"channel": "mock", "status": tc.status,
			}
			if len(payload) != len(want) {
				t.Fatalf("payload has %d fields, want %d: %s", len(payload), len(want), raw)
			}
			for key, value := range want {
				if payload[key] != value {
					t.Fatalf("payload[%s] = %v, want %v (%s)", key, payload[key], value, raw)
				}
			}
		})
	}
}
