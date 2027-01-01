package payment

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-43: when settlement discovers the order was cancelled, the capture
// correction must use the payment-level cancel identity (ADR-0007 Amd1
// §4.5/§4.8): idempotency key pay:<payment_no>:cancel, reason "payment cancel"
// and non_effective_capture=true on the emitted fact. The old sync path used
// auto-not-payable:<payment_no> with the flag unset.
func TestAC43CancelledOrderUsesPaymentLevelCancelIdentity(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC43-CID", "ORD-AC43-CID", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-AC43-CID", "ORD-AC43-CID", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC43-CID", Status: "CANCELLED", PayCent: 1000},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatalf("settlement must absorb the cancelled order: %v", err)
	}

	var key, reason string
	var amount int64
	if err := db.QueryRow(`SELECT idempotency_key, reason, amount_cent FROM refunds WHERE payment_no = 'PAY-AC43-CID'`).
		Scan(&key, &reason, &amount); err != nil {
		t.Fatal(err)
	}
	if key != "pay:PAY-AC43-CID:cancel" || reason != "payment cancel" || amount != 1000 {
		t.Fatalf("refund identity = (%q, %q, %d), want (pay:PAY-AC43-CID:cancel, payment cancel, 1000)", key, reason, amount)
	}

	var payload string
	if err := db.QueryRow(`SELECT payload FROM outbox_events
		WHERE aggregate_id = 'PAY-AC43-CID' AND event_type = 'payment.refunded'
		ORDER BY id DESC LIMIT 1`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var fact struct {
		NonEffectiveCapture bool   `json:"non_effective_capture"`
		RefundID            string `json:"refund_id"`
	}
	if err := json.Unmarshal([]byte(payload), &fact); err != nil {
		t.Fatalf("refunded fact is not JSON: %v (%s)", err, payload)
	}
	if !fact.NonEffectiveCapture {
		t.Fatalf("refunded fact without non_effective_capture=true: %s", payload)
	}
	if fact.RefundID != "pay:PAY-AC43-CID:cancel" {
		t.Fatalf("refunded fact refund_id = %q, want the payment-level cancel key (%s)", fact.RefundID, payload)
	}

	var refunded int64
	var intentStatus string
	if err := db.QueryRow(`SELECT refunded_cent, status FROM payment_intents WHERE payment_no = 'PAY-AC43-CID'`).
		Scan(&refunded, &intentStatus); err != nil {
		t.Fatal(err)
	}
	if refunded != 1000 || intentStatus != statusRefunded {
		t.Fatalf("intent after correction = (%d, %s)", refunded, intentStatus)
	}
	var taskState string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC43-CID'`).Scan(&taskState); err != nil {
		t.Fatal(err)
	}
	if taskState != settlementDone {
		t.Fatalf("settlement task = %q, want DONE", taskState)
	}
}
