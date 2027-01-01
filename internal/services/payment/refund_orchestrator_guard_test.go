package payment

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestPaymentOldRefundAPIsDisabled(t *testing.T) {
	db := paymentTestDB(t)
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.EnableRefundOrchestrator()
	ctx := context.Background()
	if _, err := svc.Refund(ctx, &pb.RefundRequest{PaymentNo: "PAY-G", AmountCent: 10, Reason: "x"}); !apperr.IsCode(err, apperr.CodeFailedPrecondition) {
		t.Fatalf("Refund = %v", err)
	}
	if _, err := svc.RefundOrder(ctx, &pb.RefundOrderRequest{OrderNo: "ORD-G", AmountCent: 10}); !apperr.IsCode(err, apperr.CodeFailedPrecondition) {
		t.Fatalf("RefundOrder = %v", err)
	}
	if _, err := svc.RefundBatch(ctx, &pb.RefundBatchRequest{PaymentNo: "PAY-G", BatchId: "B", ExpectedTotalCent: 10}); !apperr.IsCode(err, apperr.CodeFailedPrecondition) {
		t.Fatalf("RefundBatch = %v", err)
	}
}

func TestPaymentNonEffectiveEmitsCorrectionFact(t *testing.T) {
	db := paymentTestDB(t)
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.EnableRefundOrchestrator()
	ctx := context.Background()
	in := &intent{PaymentNo: "PAY-COR", OrderNo: "ORD-COR", CapturedCent: 100, AmountCent: 100}
	if err := svc.refundNonEffective(ctx, in, "dup"); err != nil {
		t.Fatalf("non-effective: %v", err)
	}
	var refunded int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='payment.refunded'`).Scan(&refunded); err != nil {
		t.Fatal(err)
	}
	if refunded != 0 {
		t.Fatalf("payment.refunded = %d", refunded)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM payment_duplicate_captures WHERE payment_no='PAY-COR'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "PENDING" {
		t.Fatalf("capture state = %s", state)
	}
	var payload []byte
	if err := db.QueryRow(`SELECT payload FROM outbox_events WHERE event_type='payment.correction_requested' AND aggregate_id='PAY-COR'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if len(payload) == 0 {
		t.Fatal("missing correction fact")
	}
}

func TestRefundCaseUpdatedClosesDuplicateFact(t *testing.T) {
	db := paymentTestDB(t)
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := db.Exec(`INSERT INTO payment_duplicate_captures
		(payment_no, order_no, amount_cent, refund_id, state) VALUES ('PAY-UPD','ORD-UPD',100,'pay:PAY-UPD:dup','PENDING')`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := handleRefundCaseUpdated(ctx, svc, []byte(`{"case_id":"pay:PAY-UPD:dup","state":"SUCCEEDED","kind":"PAYMENT_CORRECTION"}`)); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM payment_duplicate_captures WHERE payment_no='PAY-UPD'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "REFUNDED" {
		t.Fatalf("state = %s", state)
	}
	// Idempotent replay.
	if err := handleRefundCaseUpdated(ctx, svc, []byte(`{"case_id":"pay:PAY-UPD:dup","state":"SUCCEEDED","kind":"PAYMENT_CORRECTION"}`)); err != nil {
		t.Fatal(err)
	}
}

func TestPaymentNonEffectiveCancelMismatchFacts(t *testing.T) {
	db := paymentTestDB(t)
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.EnableRefundOrchestrator()
	ctx := context.Background()
	for _, reason := range []string{"cancel", "mismatch"} {
		in := &intent{PaymentNo: "PAY-" + reason, OrderNo: "ORD-" + reason, CapturedCent: 100, AmountCent: 100}
		if err := svc.refundNonEffective(ctx, in, reason); err != nil {
			t.Fatalf("%s: %v", reason, err)
		}
		var payload []byte
		if err := db.QueryRow(`SELECT payload FROM outbox_events WHERE event_type='payment.correction_requested' AND aggregate_id=?`, in.PaymentNo).Scan(&payload); err != nil {
			t.Fatal(err)
		}
		if len(payload) == 0 {
			t.Fatalf("%s missing payload", reason)
		}
	}
	var refunded int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='payment.refunded'`).Scan(&refunded); err != nil {
		t.Fatal(err)
	}
	if refunded != 0 {
		t.Fatalf("payment.refunded = %d", refunded)
	}
}
