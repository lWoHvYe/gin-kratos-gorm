package payment

import (
	"context"
	"database/sql"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ac43OrderPort fails MarkPaid while failMarkPaid is set, and always reports
// the configured order. It counts MarkPaid calls so the test can prove the
// settlement worker settles an order exactly once.
type ac43OrderPort struct {
	order         *pb.Order
	failMarkPaid  bool
	markPaidCalls int
	tccQueryCalls int
	lastPaidCent  int64
	markPaidErr   error
}

func (f *ac43OrderPort) GetOrder(context.Context, *pb.GetOrderRequest, ...grpc.CallOption) (*pb.Order, error) {
	return f.order, nil
}

func settledStatusForTest(status string) bool {
	switch status {
	case "PAID", "ALLOCATED", "SHIPPED", "COMPLETED", "PARTIALLY_REFUNDED", "REFUNDED":
		return true
	}
	return false
}

func (f *ac43OrderPort) MarkPaid(_ context.Context, req *pb.MarkPaidRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	f.markPaidCalls++
	f.lastPaidCent = req.GetPaidCent()
	if f.markPaidErr != nil {
		return nil, f.markPaidErr
	}
	if f.failMarkPaid {
		return nil, status.Error(codes.Unavailable, "order unavailable")
	}
	if f.order != nil && settledStatusForTest(f.order.GetStatus()) && f.order.GetSettlementPaymentNo() != req.GetPaymentNo() {
		return nil, status.Error(codes.FailedPrecondition, "DUPLICATE_PAYMENT: order was already settled by another payment")
	}
	if f.order != nil && f.order.GetPayCent() > 0 && req.GetPaidCent() != f.order.GetPayCent() {
		return nil, status.Error(codes.InvalidArgument, "paid_cent must equal pay_cent")
	}
	return f.order, nil
}

func (f *ac43OrderPort) CancelOrder(_ context.Context, _ *pb.CancelOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	if f.order != nil {
		f.order.Status = "CANCELLED"
	}
	return f.order, nil
}

func (f *ac43OrderPort) TccQueryMarkPaid(context.Context, *pb.TccPaymentRequest, ...grpc.CallOption) (*pb.TccQueryReply, error) {
	f.tccQueryCalls++
	return &pb.TccQueryReply{}, nil
}

func ac43CallbacksTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS payment_callbacks (
		id BIGINT NOT NULL AUTO_INCREMENT,
		channel VARCHAR(32) NOT NULL,
		event_id VARCHAR(128) NOT NULL,
		payment_no VARCHAR(64) NOT NULL,
		amount_cent BIGINT NOT NULL,
		status VARCHAR(16) NOT NULL,
		processed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
		PRIMARY KEY (id),
		UNIQUE KEY uk_payment_callbacks_event (channel, event_id),
		KEY idx_payment_callbacks_payment (payment_no))`); err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`DELETE FROM payment_callbacks`)
}

// AC-43: the capture fact and the settlement intent are committed together by
// the callback transaction. A process crash between that commit and the
// in-transaction MarkPaid leaves a durable PENDING task; nothing is lost.
func TestAC43CallbackPersistsCaptureAndSettlementTask(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ac43CallbacksTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC43", "ORD-AC43", statusPending, 1000, 0, 0)

	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC43", Status: "PENDING_PAYMENT", PayCent: 1000},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)
	_, err := svc.Callback(ctx, &pb.CallbackRequest{
		PaymentNo: "PAY-AC43", Channel: "mock", EventId: "EVT-AC43",
		AmountCent: 1000, Status: "SUCCEEDED",
	})
	if err == nil {
		t.Fatal("a failed settlement must surface to the channel so it retries")
	}

	// The capture and the task were written by the callback transaction, not by
	// the test: captured_cent is set by updateIntentStatus on SUCCEEDED.
	var intentStatus string
	var captured int64
	if err := db.QueryRow(`SELECT status, captured_cent FROM payment_intents WHERE payment_no = 'PAY-AC43'`).
		Scan(&intentStatus, &captured); err != nil {
		t.Fatal(err)
	}
	if intentStatus != statusSucceeded || captured != 1000 {
		t.Fatalf("intent after callback = (%s, captured %d)", intentStatus, captured)
	}
	var state string
	var attempts int
	if err := db.QueryRow(`SELECT state, attempts FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC43'`).
		Scan(&state, &attempts); err != nil {
		t.Fatalf("durable settlement task missing after callback: %v", err)
	}
	if state != settlementPending || attempts != 0 {
		t.Fatalf("task after crash window = (%s, attempts %d)", state, attempts)
	}

	// A new worker resumes the durable task and settles it exactly once.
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
		t.Fatalf("MarkPaid calls = %d, want 2 (failed in callback + successful resume)", port.markPaidCalls)
	}
	// A completed task is not settled again.
	if task, err := claimSettlementTask(ctx, db, "again", time.Minute); err != nil || task != nil {
		t.Fatalf("completed task reclaimed: (%+v, %v)", task, err)
	}
}

// AC-43 also requires a crashed settlement owner to be recoverable after its
// lease expires (not only under a graceful retry).
func TestAC43SettlementResumesAfterLeaseExpiry(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ac43CallbacksTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC43-L", "ORD-AC43-L", statusPending, 1000, 0, 0)
	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC43-L", Status: "PENDING_PAYMENT", PayCent: 1000},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)
	if _, err := svc.Callback(ctx, &pb.CallbackRequest{
		PaymentNo: "PAY-AC43-L", Channel: "mock", EventId: "EVT-AC43-L",
		AmountCent: 1000, Status: "SUCCEEDED",
	}); err == nil {
		t.Fatal("failed settlement must surface")
	}
	// A crashed owner holds the lease; the lease expires and another worker
	// must be able to resume the same durable task.
	if task, err := claimSettlementTask(ctx, db, "crashed-owner", time.Second); err != nil || task == nil {
		t.Fatalf("crashed owner claim = (%+v, %v)", task, err)
	}
	time.Sleep(1200 * time.Millisecond)
	port.failMarkPaid = false
	if task, err := claimSettlementTask(ctx, db, "resumer", time.Minute); err != nil || task == nil {
		t.Fatalf("resume claim = (%+v, %v)", task, err)
	}
	if err := finishSettlementTask(ctx, db, "PAY-AC43-L", settlementDone, ""); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC43-L'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != settlementDone {
		t.Fatalf("state = %q, want DONE", state)
	}
}

// NOTE (recorded as a FEATURE-GAP, not a test gap): AC-43's CANCELLED branch is
// not verified here. ADR-0007 Amd1 §4.5/§4.8 requires the capture correction to
// carry non_effective_capture=true and refund_id=pay:<payment_no>:cancel via
// refundNonEffective; the reachable cancel path currently uses refundUnpayable
// (auto-not-payable, non_effective_capture absent). See PAY-T5-01 evidence §3.1/§4.
