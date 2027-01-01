package payment

import (
	"context"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/inventoryfail"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-47/D-11: once the inventory confirmation exceeds the wait limit, the
// worker cancels the order and refunds the capture through the cancel path
// instead of retrying forever.
func TestAC47D11EscalationCancelsAndRefunds(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC47-D11", "ORD-AC47-D11", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-AC47-D11", "ORD-AC47-D11", time.Now().Add(-3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{
		order:       &pb.Order{OrderNo: "ORD-AC47-D11", Status: "PENDING_PAYMENT", PayCent: 1000},
		markPaidErr: status.Error(codes.Unavailable, "INVENTORY_NOT_READY: inventory confirmation temporarily failed"),
	}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatalf("D-11 escalation must absorb the task: %v", err)
	}
	if port.order.GetStatus() != "CANCELLED" {
		t.Fatalf("order status after D-11 = %q, want CANCELLED", port.order.GetStatus())
	}
	var key string
	if err := db.QueryRow(`SELECT idempotency_key FROM refunds WHERE payment_no = 'PAY-AC47-D11'`).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if key != "pay:PAY-AC47-D11:cancel" {
		t.Fatalf("refund key = %q, want pay:PAY-AC47-D11:cancel", key)
	}
	var taskState string
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-AC47-D11'`).Scan(&taskState); err != nil {
		t.Fatal(err)
	}
	if taskState != settlementDone {
		t.Fatalf("task = %q, want DONE", taskState)
	}
}

// AC-47: before the wait limit a transient failure keeps retrying (task not
// DONE, no refund, order not cancelled).
func TestAC47BeforeD11RetriesWithoutRefund(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC47-WAIT", "ORD-AC47-WAIT", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-AC47-WAIT", "ORD-AC47-WAIT", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC47-WAIT", Status: "PENDING_PAYMENT", PayCent: 1000},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err == nil {
		t.Fatal("before D-11 the worker must surface the retryable error")
	}
	var refunds int
	if err := db.QueryRow(`SELECT COUNT(*) FROM refunds WHERE payment_no = 'PAY-AC47-WAIT'`).Scan(&refunds); err != nil {
		t.Fatal(err)
	}
	if refunds != 0 {
		t.Fatalf("refunds before D-11 = %d, want 0", refunds)
	}
	if port.order.GetStatus() != "PENDING_PAYMENT" {
		t.Fatalf("order status = %q, want PENDING_PAYMENT", port.order.GetStatus())
	}
}

// AC-47: D-11 only escalates inventory failures; an Order/TCC outage must keep
// retrying instead of cancelling the order.
func TestAC47D11NonInventoryFailureDoesNotCancel(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()
	seedPaymentIntent(t, db, "PAY-AC47-OUT", "ORD-AC47-OUT", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-AC47-OUT", "ORD-AC47-OUT", time.Now().Add(-3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	port := &ac43OrderPort{
		order:        &pb.Order{OrderNo: "ORD-AC47-OUT", Status: "PENDING_PAYMENT", PayCent: 1000},
		failMarkPaid: true,
	}
	svc := New(db, port, "", nil)
	if err := runSettlementOnce(ctx, db, svc, nil); err == nil {
		t.Fatal("non-inventory failure must still surface as retryable")
	}
	if port.order.GetStatus() != "PENDING_PAYMENT" {
		t.Fatalf("order status = %q, want PENDING_PAYMENT (must not cancel)", port.order.GetStatus())
	}
	var refunds int
	if err := db.QueryRow(`SELECT COUNT(*) FROM refunds WHERE payment_no = 'PAY-AC47-OUT'`).Scan(&refunds); err != nil {
		t.Fatal(err)
	}
	if refunds != 0 {
		t.Fatalf("non-inventory failure refunded %d row(s)", refunds)
	}
}

type blockingOrderPort struct {
	pb.OrderServiceClient
}

func (blockingOrderPort) GetOrder(ctx context.Context, _ *pb.GetOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (blockingOrderPort) MarkPaid(context.Context, *pb.MarkPaidRequest, ...grpc.CallOption) (*pb.Order, error) {
	return nil, status.Error(codes.Unavailable, inventoryfail.Mark("inventory confirmation temporarily failed"))
}

func (blockingOrderPort) TccQueryMarkPaid(context.Context, *pb.TccPaymentRequest, ...grpc.CallOption) (*pb.TccQueryReply, error) {
	return &pb.TccQueryReply{}, nil
}

func (blockingOrderPort) CancelOrder(context.Context, *pb.CancelOrderRequest, ...grpc.CallOption) (*pb.Order, error) {
	return &pb.Order{}, nil
}

// AC-47/D-11: every worker Order call is bounded; a hung Order must not block
// the settlement loop (orderCallTimeout = 3s).
func TestAC47D11GetOrderHasDeadline(t *testing.T) {
	db := paymentTestDB(t)
	svc := New(db, blockingOrderPort{}, "", nil)
	start := time.Now()
	_, err := svc.handleSettlementFailure(context.Background(), &intent{PaymentNo: "PAY-DEADLINE", OrderNo: "ORD-DEADLINE"})
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("hung Order must surface an error")
	}
	if elapsed > orderCallTimeout+2*time.Second {
		t.Fatalf("GetOrder blocked for %v, want <= %v", elapsed, orderCallTimeout+2*time.Second)
	}
}
