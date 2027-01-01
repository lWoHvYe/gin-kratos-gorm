package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/services/inventory"
	"gin-kratos-gorm/internal/services/order"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// INV-44-MULTI-01 seam: the real Order producer writes the outbox payload and
// the real Inventory consumer applies it against real migrations/MySQL. Each
// group has its own warehouse, so only the triggering group is released.
func TestINV44MultiGroupRefundReleaseSeam(t *testing.T) {
	baseDSN := os.Getenv("TEST_MYSQL_DSN")
	if baseDSN == "" {
		t.Skip("set TEST_MYSQL_DSN to run the INV-44 cross-service seam")
	}
	orderDB := chainDB(t, baseDSN, "mall_inv44_order_t", filepath.Join("..", "..", "migrations", "order"))
	inventoryDB := chainDB(t, baseDSN, "mall_inv44_inventory_t", filepath.Join("..", "..", "migrations", "inventory"))
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	const orderNo = "ORD-INV44-MULTI"
	const paymentNo = "PAY-INV44-MULTI"
	if _, err := orderDB.Exec(`INSERT INTO orders
		(order_no, user_id, status, total_cent, discount_cent, promotion_discount_cent,
		 applied_promotions_json, freight_cent, pay_cent, paid_cent, settlement_payment_no,
		 refunded_cent, refund_status, refund_state, receiver_name, receiver_phone,
		 receiver_address, quote_id, client_request_id, expire_at, version)
		VALUES (?, 9, 'PAID', 1000, 0, 0, '[]', 0, 1000, 1000, ?,
		 0, '', 'NONE', 'A', '1', 'R', '', '', DATE_ADD(NOW(3), INTERVAL 1 HOUR), 1)`, orderNo, paymentNo); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	if _, err := orderDB.Exec(`INSERT INTO order_items
		(order_no, line_no, sku_id, name, quantity, warehouse_id, fulfillment_group_no,
		 line_paid_cent, unit_paid_cent)
		VALUES (?, 1, 1, 'x', 2, 1, 'G1', 600, 300), (?, 2, 2, 'x', 1, 2, 'G2', 400, 400)`, orderNo, orderNo); err != nil {
		t.Fatalf("seed items: %v", err)
	}
	if _, err := orderDB.Exec(`INSERT INTO order_fulfillment_groups
		(group_no, order_no, seq, warehouse_id, status, refund_state, reservation_state,
		 freight_cent, freight_share_cent, version)
		VALUES ('G1', ?, 1, 1, 'ALLOCATED', 'NONE', 'HELD', 0, 0, 1),
		       ('G2', ?, 2, 2, 'ALLOCATED', 'NONE', 'HELD', 0, 0, 1)`, orderNo, orderNo); err != nil {
		t.Fatalf("seed groups: %v", err)
	}
	if _, err := inventoryDB.Exec(`INSERT INTO inventory_stocks
		(sku_id, warehouse_id, on_hand, reserved, version) VALUES (1, 1, 5, 2, 1), (2, 2, 5, 1, 1)`); err != nil {
		t.Fatalf("seed stocks: %v", err)
	}
	if _, err := inventoryDB.Exec(`INSERT INTO stock_reservations
		(reservation_no, order_no, sku_id, warehouse_id, quantity, status, expires_at)
		VALUES ('RSV-INV44-G1', ?, 1, 1, 2, 'HELD', DATE_ADD(NOW(3), INTERVAL 1 HOUR)),
		       ('RSV-INV44-G2', ?, 2, 2, 1, 'HELD', DATE_ADD(NOW(3), INTERVAL 1 HOUR))`, orderNo, orderNo); err != nil {
		t.Fatalf("seed reservations: %v", err)
	}

	orderSvc := order.New(orderDB, nil, logger, nil, nil, nil, nil)
	orderSvc.EnableSettlementClients(chainPayment{}, chainFulfillment{})
	inventorySvc := inventory.New(inventoryDB, logger)

	reply, err := orderSvc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-INV44-G1", OrderNo: orderNo, GroupNo: "G1", AmountCent: 600, Source: "aftersale",
	})
	if err != nil {
		t.Fatalf("G1 admission: %v", err)
	}
	if reply.GetResult() != "PRE_SHIP_REVOKED" {
		t.Fatalf("G1 admission result=%q, want PRE_SHIP_REVOKED", reply.GetResult())
	}
	g1Payload := inv44ReleasePayload(t, orderDB, orderNo, 1)
	var g1 events.RefundReleaseRequested
	if err := json.Unmarshal(g1Payload, &g1); err != nil {
		t.Fatal(err)
	}
	if g1.ReleaseScope != events.RefundReleaseScopeGroupReservationFull || g1.GroupNo != "G1" ||
		len(g1.CoveredGroupNos) != 1 || g1.CoveredGroupNos[0] != "G1" ||
		len(g1.Items) != 1 || g1.Items[0] != (events.RefundReleaseItem{SkuID: 1, Quantity: 2, WarehouseID: 1}) {
		t.Fatalf("G1 outbox payload = %+v", g1)
	}
	if err := inventory.HandleRefundReleaseEvent(ctx, inventorySvc, g1Payload); err != nil {
		t.Fatalf("inventory apply G1: %v", err)
	}
	inv44RequireReservationStatus(t, inventoryDB, orderNo, 1, 1, "RELEASED")
	inv44RequireReservationStatus(t, inventoryDB, orderNo, 2, 2, "HELD")

	// Replaying the same group-scope event is an idempotent no-op.
	if err := inventory.HandleRefundReleaseEvent(ctx, inventorySvc, g1Payload); err != nil {
		t.Fatalf("inventory replay G1: %v", err)
	}

	reply2, err := orderSvc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-INV44-G2", OrderNo: orderNo, GroupNo: "G2", AmountCent: 400, Source: "aftersale",
	})
	if err != nil || reply2.GetResult() != "PRE_SHIP_REVOKED" {
		t.Fatalf("G2 admission result=%q err=%v", reply2.GetResult(), err)
	}
	g2Payload := inv44ReleasePayload(t, orderDB, orderNo, 2)
	if err := inventory.HandleRefundReleaseEvent(ctx, inventorySvc, g2Payload); err != nil {
		t.Fatalf("inventory apply G2: %v", err)
	}
	inv44RequireReservationStatus(t, inventoryDB, orderNo, 2, 2, "RELEASED")

	var reserved1, reserved2 int64
	if err := inventoryDB.QueryRow(`SELECT reserved FROM inventory_stocks WHERE sku_id=1 AND warehouse_id=1`).Scan(&reserved1); err != nil {
		t.Fatal(err)
	}
	if err := inventoryDB.QueryRow(`SELECT reserved FROM inventory_stocks WHERE sku_id=2 AND warehouse_id=2`).Scan(&reserved2); err != nil {
		t.Fatal(err)
	}
	if reserved1 != 0 || reserved2 != 0 {
		t.Fatalf("remaining reserved = %d/%d, want 0/0 after both groups released", reserved1, reserved2)
	}
}

func inv44ReleasePayload(t *testing.T, orderDB *sql.DB, orderNo string, ordinal int) []byte {
	t.Helper()
	var raw []byte
	if err := orderDB.QueryRow(`SELECT payload FROM outbox_events
		WHERE event_type = ? AND aggregate_id = ? ORDER BY id LIMIT 1 OFFSET ?`,
		events.RefundReleaseEventType, orderNo, ordinal-1).Scan(&raw); err != nil {
		t.Fatalf("load release payload %d: %v", ordinal, err)
	}
	return raw
}

func inv44RequireReservationStatus(t *testing.T, inventoryDB *sql.DB, orderNo string, skuID, warehouseID int64, want string) {
	t.Helper()
	var got string
	if err := inventoryDB.QueryRow(`SELECT status FROM stock_reservations
		WHERE order_no = ? AND sku_id = ? AND warehouse_id = ?`,
		orderNo, skuID, warehouseID).Scan(&got); err != nil {
		t.Fatalf("load reservation sku %d warehouse %d: %v", skuID, warehouseID, err)
	}
	if got != want {
		t.Fatalf("reservation sku %d warehouse %d status=%q, want %q", skuID, warehouseID, got, want)
	}
}
