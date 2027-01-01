package order

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func seedSettlementGroup(t *testing.T, db *sql.DB, orderNo, groupNo string, seq int, refundState string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO order_fulfillment_groups
		(order_no, group_no, seq, warehouse_id, status, refund_state, reservation_state, freight_cent, freight_share_cent)
		VALUES (?, ?, ?, 1, 'PENDING', ?, 'HELD', 800, 400)`,
		orderNo, groupNo, seq, refundState); err != nil {
		t.Fatalf("seed group %s: %v", groupNo, err)
	}
}

// AC-54: a whole-order full refund blocks every unshipped group; a single
// group's refund state only blocks that group. A consumed (shipped) permit is
// never cancelled by a refund — it becomes refund-only.
func TestAC54FullRefundBlocksAllGroupsSingleGroupIsolated(t *testing.T) {
	ctx := context.Background()

	t.Run("whole-order full refund blocks every group", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		seedSettlementOrder(t, db, "ORD-AC54-FULL", statusPaid, 1000, 0, refundStateFull)
		seedSettlementGroup(t, db, "ORD-AC54-FULL", "G1", 1, refundStateNone)
		seedSettlementGroup(t, db, "ORD-AC54-FULL", "G2", 2, refundStateNone)
		for _, group := range []string{"G1", "G2"} {
			if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
				OrderNo: "ORD-AC54-FULL", FulfillmentGroupNo: group, ShipmentNo: "SHIP-FULL-" + group,
			}); err == nil || !strings.Contains(err.Error(), "fully refunded") {
				t.Fatalf("%s authorize = %v, want fully-refunded block", group, err)
			}
			if got := permitState(t, db, "ORD-AC54-FULL", group); got != permitNone {
				t.Fatalf("%s permit = %q, want NONE", group, got)
			}
		}
	})

	t.Run("one refunding group does not block another group", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		seedSettlementOrder(t, db, "ORD-AC54-ONE", statusPaid, 1000, 0, refundStateNone)
		seedSettlementGroup(t, db, "ORD-AC54-ONE", "G1", 1, refundStateRefunding)
		seedSettlementGroup(t, db, "ORD-AC54-ONE", "G2", 2, refundStateNone)
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC54-ONE", FulfillmentGroupNo: "G1", ShipmentNo: "SHIP-ONE-G1",
		}); err == nil || !strings.Contains(err.Error(), "group refund is in progress") {
			t.Fatalf("G1 authorize = %v, want group block", err)
		}
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC54-ONE", FulfillmentGroupNo: "G2", ShipmentNo: "SHIP-ONE-G2",
		}); err != nil {
			t.Fatalf("G2 authorize must succeed: %v", err)
		}
		if got := permitState(t, db, "ORD-AC54-ONE", "G2"); got != permitConsumed {
			t.Fatalf("G2 permit = %q, want CONSUMED", got)
		}
	})

	t.Run("a shipped permit is refund-only, never cancelled", func(t *testing.T) {
		db := orderTestDB(t)
		svc := settlementService(db)
		seedSettlementOrder(t, db, "ORD-AC54-SHIPPED", statusPaid, 1000, 0, refundStateNone)
		seedSettlementGroup(t, db, "ORD-AC54-SHIPPED", "G1", 1, refundStateNone)
		if _, err := svc.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC54-SHIPPED", ShipmentNo: "SHIP-SHIPPED",
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.BlockShipmentForRefund(ctx, &pb.ShipmentPermitRequest{
			OrderNo: "ORD-AC54-SHIPPED", AfterSaleNo: "AS-AC54",
		}); err != nil {
			t.Fatal(err)
		}
		if got := permitState(t, db, "ORD-AC54-SHIPPED", "G1"); got != permitConsumed {
			t.Fatalf("shipped permit = %q, want CONSUMED (refund-only)", got)
		}
		var refundState, orderStatus string
		if err := db.QueryRow(`SELECT g.refund_state, o.status FROM order_fulfillment_groups g
			JOIN orders o ON o.order_no = g.order_no WHERE g.order_no = 'ORD-AC54-SHIPPED' AND g.group_no = 'G1'`).
			Scan(&refundState, &orderStatus); err != nil {
			t.Fatal(err)
		}
		if refundState != refundStateRefunding {
			t.Fatalf("group refund_state = %q, want REFUNDING", refundState)
		}
		if orderStatus != statusPaid {
			t.Fatalf("order status = %q, want PAID (refund must not cancel a shipped order)", orderStatus)
		}
	})
}
