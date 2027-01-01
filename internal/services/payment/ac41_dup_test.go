package payment

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-41: when another payment already settled the order, the non-effective
// capture is refunded with the ADR §5.1 identity pay:<payment_no>:dup, recorded
// in the non-effective ledger, and the settlement task finishes (no retry loop).
func TestAC41DuplicateCaptureIsRefundedAsDup(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC41-B", "ORD-AC41", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-AC41-B", "ORD-AC41", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{order: &pb.Order{
		OrderNo: "ORD-AC41", Status: "PAID", PayCent: 1000, SettlementPaymentNo: "PAY-AC41-A",
	}}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatal(err)
	}

	var key, reason string
	if err := db.QueryRow(`SELECT idempotency_key, reason FROM refunds WHERE payment_no = 'PAY-AC41-B'`).
		Scan(&key, &reason); err != nil {
		t.Fatal(err)
	}
	if key != "pay:PAY-AC41-B:dup" || reason != "payment dup" {
		t.Fatalf("refund identity = (%q, %q), want (pay:PAY-AC41-B:dup, payment dup)", key, reason)
	}
	var payload string
	if err := db.QueryRow(`SELECT payload FROM outbox_events
		WHERE aggregate_id = 'PAY-AC41-B' AND event_type = 'payment.refunded'
		ORDER BY id DESC LIMIT 1`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var fact struct {
		NonEffectiveCapture bool `json:"non_effective_capture"`
	}
	if err := json.Unmarshal([]byte(payload), &fact); err != nil {
		t.Fatal(err)
	}
	if !fact.NonEffectiveCapture {
		t.Fatalf("refunded fact without non_effective_capture: %s", payload)
	}
	var ledgerState string
	if err := db.QueryRow(`SELECT state FROM payment_duplicate_captures WHERE payment_no = 'PAY-AC41-B'`).Scan(&ledgerState); err != nil {
		t.Fatal(err)
	}
	if ledgerState != "REFUNDED" {
		t.Fatalf("ledger state = %q, want REFUNDED", ledgerState)
	}
	var taskState string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC41-B'`).Scan(&taskState); err != nil {
		t.Fatal(err)
	}
	if taskState != settlementDone {
		t.Fatalf("task state = %q, want DONE", taskState)
	}
	// The non-effective capture is excluded from the order-level aggregate.
	got, err := svc.GetPaymentByOrder(ctx, &pb.GetPaymentByOrderRequest{OrderNo: "ORD-AC41"})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetCapturedCent() != 0 || got.GetRefundedCent() != 0 {
		t.Fatalf("order aggregate = %d/%d, want 0/0 (only a non-effective capture)", got.GetCapturedCent(), got.GetRefundedCent())
	}
}

// AC-41 second clause: a replay of the same payment_no against a legacy PAID
// row with an empty settlement_payment_no must not be refunded as a duplicate
// (ADR §4.1/§4.4 resolution owns that row).
func TestAC41LegacyPaidEmptySettlementReplayNotRefunded(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC41-LEG", "ORD-AC41-LEG", statusSucceeded, 1000, 1000, 0)
	port := &ac43OrderPort{order: &pb.Order{
		OrderNo: "ORD-AC41-LEG", Status: "PAID", PayCent: 1000, SettlementPaymentNo: "",
	}}
	svc := New(db, port, "", nil)
	_ = runSettlementOnce(ctx, db, svc, nil)
	var refunds int
	if err := db.QueryRow(`SELECT COUNT(*) FROM refunds WHERE payment_no = 'PAY-AC41-LEG'`).Scan(&refunds); err != nil {
		t.Fatal(err)
	}
	if refunds != 0 {
		t.Fatalf("legacy PAID replay refunded %d row(s)", refunds)
	}
}

// AC-41 first clause on the direct fallback path: an ALLOCATED order already
// settled by another payment refunds the second capture as dup.
func TestAC41AllocatedDuplicateRefunded(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC41-ALLOC", "ORD-AC41-ALLOC", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-AC41-ALLOC", "ORD-AC41-ALLOC", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{order: &pb.Order{
		OrderNo: "ORD-AC41-ALLOC", Status: "ALLOCATED", PayCent: 1000, SettlementPaymentNo: "PAY-AC41-FIRST",
	}}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatal(err)
	}
	var key string
	if err := db.QueryRow(`SELECT idempotency_key FROM refunds WHERE payment_no = 'PAY-AC41-ALLOC'`).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if key != "pay:PAY-AC41-ALLOC:dup" {
		t.Fatalf("refund key = %q, want pay:PAY-AC41-ALLOC:dup", key)
	}
	var taskState string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC41-ALLOC'`).Scan(&taskState); err != nil {
		t.Fatal(err)
	}
	if taskState != settlementDone {
		t.Fatalf("task = %q, want DONE", taskState)
	}
}
