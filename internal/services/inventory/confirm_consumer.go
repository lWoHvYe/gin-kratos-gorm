package inventory

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
)

type confirmService interface {
	applyInventoryOperation(ctx context.Context, typ, orderNo string, items []*pb.OrderItem) (operationSummary, error)
}

type confirmEvent struct {
	OrderNo string `json:"order_no"`
	Items   []struct {
		SkuID       int64 `json:"sku_id"`
		WarehouseID int64 `json:"warehouse_id"`
		Quantity    int32 `json:"quantity"`
	} `json:"items"`
}

// RunConfirmConsumer retries confirmation for an already-paid order whose
// direct Confirm failed. It must never release stock, unlike compensation.
func RunConfirmConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject: "shop.inventory.confirm.requested.v1",
		Durable: "inventory-confirm",
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handleConfirmRequest(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe inventory confirm", "error", err)
	}
}

func handleConfirmRequest(ctx context.Context, svc confirmService, data []byte) error {
	var event confirmEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return consumer.Permanent(err)
	}
	if event.OrderNo == "" || len(event.Items) == 0 {
		return nil
	}
	items := make([]*pb.OrderItem, 0, len(event.Items))
	for i, item := range event.Items {
		if item.SkuID <= 0 || item.Quantity <= 0 {
			continue
		}
		// No implicit W1: a confirm retry must target the exact warehouse of
		// the reservation. Legacy payloads without warehouse_id are rejected
		// (permanent, no retry loop) instead of guessed as W1.
		if item.WarehouseID <= 0 {
			return consumer.Permanent(fmt.Errorf("inventory.confirm_requested item[%d] for order %s is missing warehouse_id",
				i, event.OrderNo))
		}
		items = append(items, &pb.OrderItem{
			SkuId: item.SkuID, WarehouseId: item.WarehouseID, Quantity: item.Quantity,
		})
	}
	if len(items) == 0 {
		return nil
	}
	summary, err := svc.applyInventoryOperation(ctx, opTypeConfirm, event.OrderNo, items)
	if err != nil {
		return err
	}
	if summary.Retryable > 0 {
		return fmt.Errorf("inventory confirm has %d retryable item(s)", summary.Retryable)
	}
	// Terminal PARTIAL is Acked: per-item failures are durable records and
	// events, so retrying the whole batch would starve the other items.
	return nil
}
