package order

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ac47Inventory struct {
	pb.InventoryServiceClient
	confirmErr   error
	confirmCalls int
	cancelCalls  int
	readyLines   []*pb.CheckOrderReadyLineStatus
}

func (f *ac47Inventory) Confirm(context.Context, *pb.ReserveRequest, ...grpc.CallOption) (*pb.Empty, error) {
	f.confirmCalls++
	if f.confirmErr != nil {
		return nil, f.confirmErr
	}
	return &pb.Empty{}, nil
}

func (f *ac47Inventory) TccCancelConfirm(context.Context, *pb.TccPaymentRequest, ...grpc.CallOption) (*pb.Empty, error) {
	f.cancelCalls++
	return &pb.Empty{}, nil
}

func (f *ac47Inventory) CheckOrderReady(context.Context, *pb.CheckOrderReadyRequest, ...grpc.CallOption) (*pb.CheckOrderReadyReply, error) {
	return &pb.CheckOrderReadyReply{Ready: true, Lines: f.readyLines}, nil
}

func TestAC47MarkPaidConfirmFailureCompensates(t *testing.T) {
	db := orderTestDB(t)
	inventory := &ac47Inventory{confirmErr: errors.New("inventory confirm failed")}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.inventory = inventory
	seedTccPendingOrder(t, db, "ORD-AC47", 10000, 0, 0)
	seedLegacyItem(t, db, "ORD-AC47", 10000)
	_, err := svc.MarkPaid(context.Background(), &pb.MarkPaidRequest{
		OrderNo: "ORD-AC47", PaymentNo: "PAY-AC47", PaidCent: 10000,
	})
	if err == nil || !strings.Contains(err.Error(), "confirm inventory before payment") {
		t.Fatalf("MarkPaid error = %v", err)
	}
	if got := orderStatus(t, db, "ORD-AC47"); got != statusPendingPayment {
		t.Fatalf("status = %s, want PENDING_PAYMENT", got)
	}
	if inventory.confirmCalls != 1 || inventory.cancelCalls != 1 {
		t.Fatalf("inventory calls = confirm:%d cancel:%d", inventory.confirmCalls, inventory.cancelCalls)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-AC47' AND event_type = 'order.paid'`); got != 0 {
		t.Fatalf("paid events = %d, want 0", got)
	}
}

// AC-47: an inventory error that proves the order can never be fulfilled
// cancels the order (so Payment refunds) and surfaces INVENTORY_NOT_READY.
func TestAC47DefiniteInventoryFailureCancelsOrder(t *testing.T) {
	db := orderTestDB(t)
	inventory := &ac47Inventory{confirmErr: status.Error(codes.NotFound, "reservation missing")}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.inventory = inventory
	seedTccPendingOrder(t, db, "ORD-AC47-DEF", 10000, 0, 0)
	seedLegacyItem(t, db, "ORD-AC47-DEF", 10000)
	_, err := svc.MarkPaid(context.Background(), &pb.MarkPaidRequest{
		OrderNo: "ORD-AC47-DEF", PaymentNo: "PAY-AC47-DEF", PaidCent: 10000,
	})
	if err == nil || !strings.Contains(err.Error(), "INVENTORY_NOT_READY") {
		t.Fatalf("MarkPaid error = %v, want INVENTORY_NOT_READY", err)
	}
	if got := orderStatus(t, db, "ORD-AC47-DEF"); got != statusCancelled {
		t.Fatalf("order status = %q, want CANCELLED", got)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-AC47-DEF' AND event_type = 'order.paid'`); got != 0 {
		t.Fatalf("paid events = %d, want 0", got)
	}
	var reason string
	if err := db.QueryRow(`SELECT reason FROM order_status_logs WHERE order_no = 'ORD-AC47-DEF' AND to_status = 'CANCELLED' ORDER BY id DESC LIMIT 1`).Scan(&reason); err != nil {
		t.Fatal(err)
	}
	if reason != "INVENTORY_NOT_READY" {
		t.Fatalf("cancel reason = %q, want INVENTORY_NOT_READY", reason)
	}
}

// AC-47: a technical inventory failure keeps the order PENDING for retry and
// does not cancel or refund.
func TestAC47TransientInventoryFailureStaysPending(t *testing.T) {
	db := orderTestDB(t)
	inventory := &ac47Inventory{confirmErr: status.Error(codes.Unavailable, "inventory unavailable")}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.inventory = inventory
	seedTccPendingOrder(t, db, "ORD-AC47-TRA", 10000, 0, 0)
	seedLegacyItem(t, db, "ORD-AC47-TRA", 10000)
	_, err := svc.MarkPaid(context.Background(), &pb.MarkPaidRequest{
		OrderNo: "ORD-AC47-TRA", PaymentNo: "PAY-AC47-TRA", PaidCent: 10000,
	})
	if err == nil {
		t.Fatal("transient inventory failure must surface as retryable")
	}
	if got := orderStatus(t, db, "ORD-AC47-TRA"); got != statusPendingPayment {
		t.Fatalf("order status = %q, want PENDING_PAYMENT", got)
	}
	if !strings.Contains(err.Error(), "INVENTORY_NOT_READY") {
		t.Fatalf("transient inventory failure must carry the shared marker for D-11: %v", err)
	}
}

// AC-47: a transient Confirm failure on a HELD line during readiness must stay
// retryable, not be classified as a definite shortage.
func TestAC47HeldConfirmTransientStaysPending(t *testing.T) {
	db := orderTestDB(t)
	inventory := &ac47Inventory{
		confirmErr: status.Error(codes.Unavailable, "inventory unavailable"),
		readyLines: []*pb.CheckOrderReadyLineStatus{{SkuId: 1, WarehouseId: 1, Quantity: 1, Status: "HELD"}},
	}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.inventory = inventory
	seedTccPendingOrder(t, db, "ORD-AC47-HELD", 10000, 0, 0)
	_, err := svc.MarkPaid(context.Background(), &pb.MarkPaidRequest{
		OrderNo: "ORD-AC47-HELD", PaymentNo: "PAY-AC47-HELD", PaidCent: 10000,
	})
	if err == nil {
		t.Fatal("transient HELD confirm failure must surface")
	}
	if got := orderStatus(t, db, "ORD-AC47-HELD"); got != statusPendingPayment {
		t.Fatalf("order status = %q, want PENDING_PAYMENT", got)
	}
	if strings.Contains(err.Error(), "INVENTORY_NOT_READY: inventory cannot") {
		t.Fatalf("transient failure misclassified as definite: %v", err)
	}
}
