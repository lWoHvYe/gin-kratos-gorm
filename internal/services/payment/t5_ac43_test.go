package payment

import (
	"context"
	"database/sql"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ac43OrderPort fails MarkPaid while failMarkPaid is set, and always reports
// the configured order. It counts MarkPaid calls so the test can prove the
// settlement worker does not re-mark a paid order.
type ac43OrderPort struct {
	order         *pb.Order
	failMarkPaid  bool
	markPaidCalls int
}

func (f *ac43OrderPort) GetOrder(context.Context, *pb.GetOrderRequest, ...grpc.CallOption) (*pb.Order, error) {
	return f.order, nil
}

func (f *ac43OrderPort) MarkPaid(context.Context, *pb.MarkPaidRequest, ...grpc.CallOption) (*pb.Order, error) {
	f.markPaidCalls++
	if f.failMarkPaid {
		return nil, status.Error(codes.Unavailable, "order unavailable")
	}
	return f.order, nil
}

func (f *ac43OrderPort) TccQueryMarkPaid(context.Context, *pb.TccPaymentRequest, ...grpc.CallOption) (*pb.TccQueryReply, error) {
	return &pb.TccQueryReply{}, nil
}

func ac43SeedTask(t *testing.T, database *sql.DB, paymentNo, orderNo string) {
	t.Helper()
	tx, err := database.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(database).ensureSettlementTask(context.Background(), tx, paymentNo, orderNo, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// AC-43: the capture fact survives a crashed settlement attempt. A transient
// MarkPaid failure keeps the durable task pending (not DONE, no lost capture),
// and a second worker attempt settles it exactly once.
func TestAC43CaptureSurvivesSettlementCrash(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC43", "ORD-AC43", statusSucceeded, 1000, 1000, 0)
	ac43SeedTask(t, db, "PAY-AC43", "ORD-AC43")

	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC43", Status: "PENDING_PAYMENT"},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)

	if err := runSettlementOnce(ctx, db, svc, nil); err == nil {
		t.Fatal("a transient order failure must be reported by the worker")
	}
	var state string
	var attempts int
	if err := db.QueryRow(`SELECT state, attempts FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC43'`).
		Scan(&state, &attempts); err != nil {
		t.Fatal(err)
	}
	if state == settlementDone {
		t.Fatalf("state = DONE after a failed attempt")
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
	var captured int64
	if err := db.QueryRow(`SELECT captured_cent FROM payment_intents WHERE payment_no = 'PAY-AC43'`).Scan(&captured); err != nil {
		t.Fatal(err)
	}
	if captured != 1000 {
		t.Fatalf("capture fact lost: captured_cent = %d", captured)
	}

	port.failMarkPaid = false
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC43'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != settlementDone {
		t.Fatalf("state = %q, want DONE after resume", state)
	}
	if port.markPaidCalls != 2 {
		t.Fatalf("MarkPaid calls = %d, want 2 (one failed + one resumed)", port.markPaidCalls)
	}
	// A completed task must not be settled again.
	if task, err := claimSettlementTask(ctx, db, "again", time.Minute); err != nil || task != nil {
		t.Fatalf("completed task reclaimed: (%+v, %v)", task, err)
	}
}

// AC-43: when the order was cancelled while the capture was in flight, the
// settlement worker refunds the capture instead of marking the order paid.
func TestAC43CancelledOrderRefundsInsteadOfMarkingPaid(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC43-C", "ORD-AC43-C", statusSucceeded, 1000, 1000, 0)
	ac43SeedTask(t, db, "PAY-AC43-C", "ORD-AC43-C")

	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC43-C", Status: "CANCELLED"},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatalf("cancelled order must converge, got %v", err)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC43-C'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != settlementDone {
		t.Fatalf("state = %q, want DONE", state)
	}
	var refunds int
	var reason string
	if err := db.QueryRow(`SELECT COUNT(*), COALESCE(MAX(reason), '') FROM refunds WHERE payment_no = 'PAY-AC43-C'`).
		Scan(&refunds, &reason); err != nil {
		t.Fatal(err)
	}
	if refunds != 1 {
		t.Fatalf("refunds = %d, want 1 (capture correction, not fulfillment refund)", refunds)
	}
	if reason != "order not payable" {
		t.Fatalf("refund reason = %q", reason)
	}
	var refunded int64
	var intentStatus string
	if err := db.QueryRow(`SELECT refunded_cent, status FROM payment_intents WHERE payment_no = 'PAY-AC43-C'`).
		Scan(&refunded, &intentStatus); err != nil {
		t.Fatal(err)
	}
	if refunded != 1000 || intentStatus != statusRefunded {
		t.Fatalf("intent after correction = (refunded %d, status %s)", refunded, intentStatus)
	}
	if port.markPaidCalls != 1 {
		t.Fatalf("MarkPaid calls = %d, want 1 (the failed attempt only)", port.markPaidCalls)
	}
}
