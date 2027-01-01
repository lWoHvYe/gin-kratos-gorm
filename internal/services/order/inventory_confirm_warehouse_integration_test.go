package order

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// G3 producer seam: the durable inventory confirm retry event must carry each
// order item's warehouse_id so Inventory can target the exact reservation.
func TestQueueInventoryConfirmPersistsWarehouseID(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	const orderNo = "ORD-CONFIRM-WH-EVENT"
	svc.queueInventoryConfirm(context.Background(), orderNo, []*pb.OrderItem{
		{SkuId: 7, WarehouseId: 2, Quantity: 1},
		{SkuId: 7, WarehouseId: 3, Quantity: 2},
	})
	var raw []byte
	if err := db.QueryRow(`SELECT payload FROM outbox_events
		WHERE event_type = ? AND aggregate_id = ?`,
		"inventory.confirm_requested", orderNo).Scan(&raw); err != nil {
		t.Fatalf("load inventory.confirm_requested event: %v", err)
	}
	var event struct {
		OrderNo string `json:"order_no"`
		Items   []struct {
			SkuID       int64 `json:"sku_id"`
			WarehouseID int64 `json:"warehouse_id"`
			Quantity    int32 `json:"quantity"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &event); err != nil {
		t.Fatalf("decode confirm event: %v", err)
	}
	if event.OrderNo != orderNo || len(event.Items) != 2 {
		t.Fatalf("event = %+v", event)
	}
	if event.Items[0].SkuID != 7 || event.Items[0].WarehouseID != 2 || event.Items[0].Quantity != 1 {
		t.Fatalf("item[0] = %+v", event.Items[0])
	}
	if event.Items[1].SkuID != 7 || event.Items[1].WarehouseID != 3 || event.Items[1].Quantity != 2 {
		t.Fatalf("item[1] = %+v", event.Items[1])
	}
}
