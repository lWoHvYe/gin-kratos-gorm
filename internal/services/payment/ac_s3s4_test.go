package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/platform/inventoryfail"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AC-S3 settlement-specific negative: when MarkPaid fails because another
// payment already settled the order, the worker must not create a direct
// refund. With the orchestrator enabled it records the duplicate-capture fact
// and payment.correction_requested, then closes the task DONE.
func TestAC_S3DuplicateSettlementWritesCorrectionOnly(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-S3", "ORD-S3", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-S3", "ORD-S3", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{order: &pb.Order{
		OrderNo: "ORD-S3", Status: "PAID", SettlementPaymentNo: "PAY-OTHER", PayCent: 1000,
	}}
	svc := New(db, port, "", nil)
	svc.EnableRefundOrchestrator()
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatalf("runSettlementOnce: %v", err)
	}

	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM refunds WHERE payment_no = 'PAY-S3'`); got != 0 {
		t.Fatalf("direct refunds = %d, want 0", got)
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM outbox_events WHERE event_type = 'payment.refunded'`); got != 0 {
		t.Fatalf("payment.refunded = %d, want 0", got)
	}
	if got := correctionReason(t, db, "PAY-S3"); got != "dup" {
		t.Fatalf("correction reason = %q, want dup", got)
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_duplicate_captures WHERE payment_no = 'PAY-S3' AND state = 'PENDING'`); got != 1 {
		t.Fatalf("duplicate capture PENDING = %d, want 1", got)
	}
	if got := taskState(t, db, "PAY-S3"); got != settlementDone {
		t.Fatalf("task state = %q, want DONE", got)
	}
}

// AC-S4 settlement-specific negative: D11 cancels the order, but Payment must
// not directly refund. With the orchestrator enabled it records the cancel
// correction fact and closes the task DONE; Order owns the cancel case.
func TestAC_S4D11CancelWritesCorrectionOnly(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-S4", "ORD-S4", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-S4", "ORD-S4", time.Now().Add(-3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{
		order:       &pb.Order{OrderNo: "ORD-S4", Status: "PENDING_PAYMENT", PayCent: 1000},
		markPaidErr: status.Error(codes.Unavailable, inventoryfail.Mark("inventory confirmation temporarily failed")),
	}
	svc := New(db, port, "", nil)
	svc.EnableRefundOrchestrator()
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatalf("runSettlementOnce: %v", err)
	}
	if port.order.GetStatus() != "CANCELLED" {
		t.Fatalf("order status = %q, want CANCELLED", port.order.GetStatus())
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM refunds WHERE payment_no = 'PAY-S4'`); got != 0 {
		t.Fatalf("direct refunds = %d, want 0", got)
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM outbox_events WHERE event_type = 'payment.refunded'`); got != 0 {
		t.Fatalf("payment.refunded = %d, want 0", got)
	}
	if got := correctionReason(t, db, "PAY-S4"); got != "cancel" {
		t.Fatalf("correction reason = %q, want cancel", got)
	}
	if got := taskState(t, db, "PAY-S4"); got != settlementDone {
		t.Fatalf("task state = %q, want DONE", got)
	}
}

func correctionReason(t *testing.T, db *sql.DB, paymentNo string) string {
	t.Helper()
	var raw []byte
	if err := db.QueryRow(`SELECT payload FROM outbox_events
		WHERE event_type = 'payment.correction_requested' AND aggregate_id = ?`, paymentNo).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var payload events.PaymentCorrectionEvent
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("correction payload: %v", err)
	}
	return payload.Reason
}

func taskState(t *testing.T, db *sql.DB, paymentNo string) string {
	t.Helper()
	var state string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = ?`, paymentNo).Scan(&state); err != nil {
		t.Fatal(err)
	}
	return state
}
