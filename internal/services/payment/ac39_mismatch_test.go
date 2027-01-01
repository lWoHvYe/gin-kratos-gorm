package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// ac39Tables creates the two payment tables the callback and the non-effective
// refund path write but the shared test schema does not seed.
func ac39Tables(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, ddl := range []string{
		`CREATE TABLE IF NOT EXISTS payment_callbacks (
			id BIGINT NOT NULL AUTO_INCREMENT, channel VARCHAR(32) NOT NULL,
			event_id VARCHAR(128) NOT NULL, payment_no VARCHAR(64) NOT NULL,
			amount_cent BIGINT NOT NULL, status VARCHAR(16) NOT NULL,
			processed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
			PRIMARY KEY (id), UNIQUE KEY uk_payment_callbacks_event (channel, event_id))`,
		`CREATE TABLE IF NOT EXISTS payment_duplicate_captures (
			payment_no VARCHAR(64) NOT NULL, order_no VARCHAR(64) NOT NULL,
			amount_cent BIGINT NOT NULL, refund_id VARCHAR(128) NOT NULL,
			state VARCHAR(16) NOT NULL DEFAULT 'PENDING', version BIGINT NOT NULL DEFAULT 1,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
			PRIMARY KEY (payment_no), UNIQUE KEY uk_payment_duplicate_refund (refund_id))`,
	} {
		if _, err := db.Exec(ddl); err != nil {
			t.Fatalf("create AC-39 table: %v", err)
		}
	}
}

// AC-39: a channel capture that differs from pay_cent is recorded but never
// becomes an effective payment; the worker refunds it at the payment level
// (pay:<payment_no>:mismatch, non_effective_capture=true) and finishes the task.
func TestAC39MismatchedCaptureIsRefundedPaymentLevel(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ac39Tables(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC39-M", "ORD-AC39-M", statusPending, 1000, 0, 0)
	port := &ac43OrderPort{
		order: &pb.Order{OrderNo: "ORD-AC39-M", Status: "PENDING_PAYMENT", PayCent: 1000},
	}
	svc := New(db, port, "", nil)
	reply, err := svc.Callback(ctx, &pb.CallbackRequest{
		PaymentNo: "PAY-AC39-M", Channel: "mock", EventId: "EV-AC39-1",
		AmountCent: 800, Status: statusSucceeded,
	})
	if err != nil {
		t.Fatalf("mismatched callback must be recorded, not rejected: %v", err)
	}
	if !reply.GetOk() {
		t.Fatal("callback reply not ok")
	}
	if port.lastPaidCent != 800 {
		t.Fatalf("MarkPaid got paid_cent %d, want the captured 800 (not the intent 1000)", port.lastPaidCent)
	}

	var captured, refunded int64
	var intentStatus string
	if err := db.QueryRow(`SELECT captured_cent, refunded_cent, status FROM payment_intents WHERE payment_no = 'PAY-AC39-M'`).
		Scan(&captured, &refunded, &intentStatus); err != nil {
		t.Fatal(err)
	}
	if captured != 800 || refunded != 800 || intentStatus != statusRefunded {
		t.Fatalf("intent = %d/%d/%s, want 800/800/REFUNDED", captured, refunded, intentStatus)
	}

	var key, reason string
	if err := db.QueryRow(`SELECT idempotency_key, reason FROM refunds WHERE payment_no = 'PAY-AC39-M'`).
		Scan(&key, &reason); err != nil {
		t.Fatal(err)
	}
	if key != "pay:PAY-AC39-M:mismatch" || reason != "payment mismatch" {
		t.Fatalf("refund identity = (%q, %q), want (pay:PAY-AC39-M:mismatch, payment mismatch)", key, reason)
	}

	var payload string
	if err := db.QueryRow(`SELECT payload FROM outbox_events
		WHERE aggregate_id = 'PAY-AC39-M' AND event_type = 'payment.refunded'
		ORDER BY id DESC LIMIT 1`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var fact struct {
		NonEffectiveCapture bool   `json:"non_effective_capture"`
		RefundID            string `json:"refund_id"`
	}
	if err := json.Unmarshal([]byte(payload), &fact); err != nil {
		t.Fatalf("refunded fact is not JSON: %v", err)
	}
	if !fact.NonEffectiveCapture || fact.RefundID != "pay:PAY-AC39-M:mismatch" {
		t.Fatalf("refunded fact = %+v, want non-effective mismatch", fact)
	}

	var ledgerState, ledgerRefundID string
	if err := db.QueryRow(`SELECT state, refund_id FROM payment_duplicate_captures WHERE payment_no = 'PAY-AC39-M'`).
		Scan(&ledgerState, &ledgerRefundID); err != nil {
		t.Fatal(err)
	}
	if ledgerState != "REFUNDED" || ledgerRefundID != "pay:PAY-AC39-M:mismatch" {
		t.Fatalf("non-effective ledger = %s/%s, want REFUNDED/pay:PAY-AC39-M:mismatch", ledgerState, ledgerRefundID)
	}
	var taskState string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC39-M'`).Scan(&taskState); err != nil {
		t.Fatal(err)
	}
	if taskState != settlementDone {
		t.Fatalf("settlement task = %q, want DONE", taskState)
	}
}

func lastOrderRefundedCent(t *testing.T, db *sql.DB, paymentNo string) int64 {
	t.Helper()
	var payload string
	if err := db.QueryRow(`SELECT payload FROM outbox_events
		WHERE aggregate_id = ? AND event_type = 'payment.refunded'
		ORDER BY id DESC LIMIT 1`, paymentNo).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var fact struct {
		OrderRefundedCent int64 `json:"order_refunded_cent"`
	}
	if err := json.Unmarshal([]byte(payload), &fact); err != nil {
		t.Fatal(err)
	}
	return fact.OrderRefundedCent
}

// AC-39/ADR §4.1: a non-effective (mismatch) capture never enters the
// order-level captured/refunded aggregates.
func TestAC39NonEffectiveCaptureExcludedFromOrderAggregates(t *testing.T) {
	db := paymentTestDB(t)
	ac39Tables(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC39-E", "ORD-AC39-E", statusSucceeded, 1000, 1000, 0)
	seedPaymentIntent(t, db, "PAY-AC39-NE", "ORD-AC39-E", statusRefunded, 800, 800, 800)
	if _, err := db.Exec(`INSERT INTO payment_duplicate_captures
		(payment_no, order_no, amount_cent, refund_id, state)
		VALUES ('PAY-AC39-NE','ORD-AC39-E',800,'pay:PAY-AC39-NE:mismatch','REFUNDED')`); err != nil {
		t.Fatal(err)
	}
	svc := New(db, nil, "", nil)
	got, err := svc.GetPaymentByOrder(ctx, &pb.GetPaymentByOrderRequest{OrderNo: "ORD-AC39-E"})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetCapturedCent() != 1000 || got.GetRefundedCent() != 0 {
		t.Fatalf("order aggregate = captured %d / refunded %d, want 1000 / 0 (non-effective excluded)",
			got.GetCapturedCent(), got.GetRefundedCent())
	}
	if _, err := svc.RefundBatch(ctx, &pb.RefundBatchRequest{
		PaymentNo: "PAY-AC39-E", BatchId: "B-AC39-1", ExpectedTotalCent: 200, Reason: "aftersale",
		Items: []*pb.RefundBatchItem{{RefundId: "R-AC39-B1", AmountCent: 200}},
	}); err != nil {
		t.Fatal(err)
	}
	if got := lastOrderRefundedCent(t, db, "PAY-AC39-E"); got != 200 {
		t.Fatalf("RefundBatch order_refunded_cent = %d, want 200 (non-effective 800 excluded)", got)
	}
	if _, err := svc.Refund(ctx, &pb.RefundRequest{
		PaymentNo: "PAY-AC39-E", AmountCent: 200, Reason: "aftersale", IdempotencyKey: "R-AC39-E1",
	}); err != nil {
		t.Fatal(err)
	}
	if got := lastOrderRefundedCent(t, db, "PAY-AC39-E"); got != 400 {
		t.Fatalf("Refund order_refunded_cent = %d, want 400 after two 200 refunds", got)
	}
}
