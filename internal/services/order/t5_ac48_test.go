package order

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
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
