package order

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

// AC-48: the shipping permit is the single gate between refund admission and
// shipping. These tests cover the branches the existing suite left implicit:
// non-PAID orders, a consumed permit held by another shipment, a revoked permit,
// an open shortage case, and a group that is already refunding.
func TestAC48ShippingPermitGates(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()

	// 1. An order that is not PAID/ALLOCATED cannot consume a permit.
	seedSettlementOrder(t, db, "ORD-AC48-PENDING", statusPendingPayment, 0, 0, refundStateNone)
	if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-PENDING", ShipmentNo: "SHIP-PENDING",
	}); err == nil || !strings.Contains(err.Error(), "cannot ship in status") {
		t.Fatalf("pending order authorize = %v", err)
	}
	if got := permitState(t, db, "ORD-AC48-PENDING", "G1"); got != permitNone {
		t.Fatalf("permit after rejected authorize = %q, want NONE", got)
	}

	// 2. A permit consumed by shipment A cannot be taken by shipment B.
	seedSettlementOrder(t, db, "ORD-AC48-CONSUMED", statusPaid, 1000, 0, refundStateNone)
	if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-CONSUMED", ShipmentNo: "SHIP-A",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-CONSUMED", ShipmentNo: "SHIP-B",
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("second shipment authorize = %v, want conflict", err)
	}
	var shipNo string
	if err := db.QueryRow(`SELECT shipment_no FROM order_shipping_permits WHERE order_no = 'ORD-AC48-CONSUMED'`).Scan(&shipNo); err != nil {
		t.Fatal(err)
	}
	if shipNo != "SHIP-A" {
		t.Fatalf("permit shipment overwritten: %q", shipNo)
	}

	// 3. A refund request revokes the unused permit; shipping is then refused.
	seedSettlementOrder(t, db, "ORD-AC48-REVOKED", statusPaid, 1000, 0, refundStateNone)
	if _, err := svc.BlockShipmentForRefund(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-REVOKED", AfterSaleNo: "AS-AC48",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-REVOKED", ShipmentNo: "SHIP-REVOKED",
	}); err == nil || !strings.Contains(err.Error(), "revoked") {
		t.Fatalf("revoked permit authorize = %v", err)
	}
	if got := permitState(t, db, "ORD-AC48-REVOKED", "G1"); got != permitRevoked {
		t.Fatalf("permit after revoked authorize = %q", got)
	}

	// 4. An open shortage case blocks shipping for that group.
	seedSettlementOrder(t, db, "ORD-AC48-SHORTAGE", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`INSERT INTO order_shortage_cases (order_no, group_no, status, notified_at)
		VALUES ('ORD-AC48-SHORTAGE', 'G1', 'NOTIFIED', NOW(3))`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-SHORTAGE", ShipmentNo: "SHIP-SHORTAGE",
	}); err == nil || !strings.Contains(err.Error(), "open shortage case") {
		t.Fatalf("shortage authorize = %v", err)
	}

	// 5. A group that is already refunding blocks shipping.
	seedSettlementOrder(t, db, "ORD-AC48-REFUNDING", statusPaid, 1000, 0, refundStateNone)
	if _, err := db.Exec(`INSERT INTO order_fulfillment_groups
		(order_no, group_no, seq, status, refund_state, reservation_state)
		VALUES ('ORD-AC48-REFUNDING', 'G1', 1, 'PENDING', 'REFUNDING', 'HELD')`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: "ORD-AC48-REFUNDING", ShipmentNo: "SHIP-REFUNDING",
	}); err == nil || !strings.Contains(err.Error(), "group refund is in progress") {
		t.Fatalf("refunding group authorize = %v", err)
	}
}

func permitState(t *testing.T, db *sql.DB, orderNo, groupNo string) string {
	t.Helper()
	var state string
	if err := db.QueryRow(`SELECT state FROM order_shipping_permits WHERE order_no = ? AND fulfillment_group_no = ?`,
		orderNo, groupNo).Scan(&state); err != nil {
		if err == sql.ErrNoRows {
			return permitNone
		}
		t.Fatal(err)
	}
	return state
}

// ac48Inventory serves the line-readiness reply that the order service confirms
// before consuming a shipping permit.
type ac48Inventory struct {
	pb.InventoryServiceClient
	lines      []*pb.CheckOrderReadyLineStatus
	confirmErr error
	confirmed  int
}

func (f *ac48Inventory) CheckOrderReady(context.Context, *pb.CheckOrderReadyRequest, ...grpc.CallOption) (*pb.CheckOrderReadyReply, error) {
	return &pb.CheckOrderReadyReply{Ready: false, Lines: f.lines}, nil
}

func (f *ac48Inventory) Confirm(_ context.Context, _ *pb.ReserveRequest, _ ...grpc.CallOption) (*pb.Empty, error) {
	f.confirmed++
	if f.confirmErr != nil {
		return nil, f.confirmErr
	}
	return &pb.Empty{}, nil
}

// AC-48: every line of the group must be CONFIRMED (or HELD and confirmable)
// before the permit is consumed; MISSING/other states and a failed Confirm must
// block shipping instead of silently passing.
func TestAC48LineReadinessGate(t *testing.T) {
	ctx := context.Background()
	line := func(status string) []*pb.CheckOrderReadyLineStatus {
		return []*pb.CheckOrderReadyLineStatus{{LineNo: 1, SkuId: 1, WarehouseId: 1, Quantity: 1, Status: status}}
	}

	t.Run("HELD is confirmed before the permit", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		inventory := &ac48Inventory{lines: line("HELD")}
		svc.inventory = inventory
		seedSettlementOrder(t, db, "ORD-AC48-HELD", statusPaid, 1000, 0, refundStateNone)
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC48-HELD", ShipmentNo: "SHIP-HELD",
		}); err != nil {
			t.Fatalf("HELD authorize: %v", err)
		}
		if inventory.confirmed != 1 {
			t.Fatalf("Confirm calls = %d, want 1", inventory.confirmed)
		}
		if got := permitState(t, db, "ORD-AC48-HELD", "G1"); got != permitConsumed {
			t.Fatalf("permit = %q, want CONSUMED", got)
		}
	})

	t.Run("CONFIRMED consumes without a second Confirm", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		inventory := &ac48Inventory{lines: line("CONFIRMED")}
		svc.inventory = inventory
		seedSettlementOrder(t, db, "ORD-AC48-CONFIRMED", statusPaid, 1000, 0, refundStateNone)
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC48-CONFIRMED", ShipmentNo: "SHIP-CONFIRMED",
		}); err != nil {
			t.Fatalf("CONFIRMED authorize: %v", err)
		}
		if inventory.confirmed != 0 {
			t.Fatalf("Confirm calls = %d, want 0", inventory.confirmed)
		}
		if got := permitState(t, db, "ORD-AC48-CONFIRMED", "G1"); got != permitConsumed {
			t.Fatalf("permit = %q, want CONSUMED", got)
		}
	})

	t.Run("MISSING blocks before the permit", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		inventory := &ac48Inventory{lines: line("MISSING")}
		svc.inventory = inventory
		seedSettlementOrder(t, db, "ORD-AC48-MISSING", statusPaid, 1000, 0, refundStateNone)
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC48-MISSING", ShipmentNo: "SHIP-MISSING",
		}); err == nil || !strings.Contains(err.Error(), "inventory cannot be confirmed") {
			t.Fatalf("MISSING authorize = %v", err)
		}
		if inventory.confirmed != 0 {
			t.Fatalf("Confirm calls = %d, want 0", inventory.confirmed)
		}
		if got := permitState(t, db, "ORD-AC48-MISSING", "G1"); got != permitNone {
			t.Fatalf("permit = %q, want NONE", got)
		}
	})

	t.Run("Confirm failure blocks", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		inventory := &ac48Inventory{lines: line("HELD"), confirmErr: apperr.Failed("inventory unavailable")}
		svc.inventory = inventory
		seedSettlementOrder(t, db, "ORD-AC48-CONFIRMERR", statusPaid, 1000, 0, refundStateNone)
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC48-CONFIRMERR", ShipmentNo: "SHIP-CONFIRMERR",
		}); err == nil || !strings.Contains(err.Error(), "inventory confirmation failed") {
			t.Fatalf("Confirm failure authorize = %v", err)
		}
		if got := permitState(t, db, "ORD-AC48-CONFIRMERR", "G1"); got != permitNone {
			t.Fatalf("permit = %q, want NONE", got)
		}
	})
}
