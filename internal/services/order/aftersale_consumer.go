package order

import (
	"context"
	"encoding/json"
	"log/slog"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type afterSaleCompletedEvent = events.AfterSaleCompleted

// RunAfterSaleConsumer projects a completed refund onto the explicit
// per-group refund state. The permit decision remains authoritative; this is
// the read model used by the order/admin UI.
func RunAfterSaleConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.aftersale.completed.v1",
		Durable:    "order-aftersale-completed",
		Queue:      "order-aftersale-completed",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		var event afterSaleCompletedEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return consumer.Permanent(err)
		}
		return applyAfterSaleCompleted(hctx, svc, event)
	})
	if err != nil {
		logger.Error("subscribe aftersale.completed", "error", err)
	}
}

type afterSaleCreatedEvent struct {
	AfterSaleNo string `json:"after_sale_no"`
	OrderNo     string `json:"order_no"`
	GroupNo     string `json:"group_no"`
}

// RunAfterSaleCreatedConsumer projects the after-sale number as soon as the
// after-sale is created. Equation ④ needs the creation fact; projecting only on
// aftersale.completed would flag every still-refunding shortage case as a
// missing after-sale.
func RunAfterSaleCreatedConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.aftersale.created.v1",
		Durable:    "order-aftersale-created",
		Queue:      "order-aftersale-created",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		var event afterSaleCreatedEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return consumer.Permanent(err)
		}
		return applyAfterSaleCreated(hctx, svc, event)
	})
	if err != nil {
		logger.Error("subscribe aftersale.created", "error", err)
	}
}

func applyAfterSaleCreated(ctx context.Context, svc *Service, event afterSaleCreatedEvent) error {
	if event.OrderNo == "" || event.GroupNo == "" || event.AfterSaleNo == "" {
		return nil
	}
	if _, err := svc.db.ExecContext(ctx, `UPDATE order_shortage_cases
		SET refund_after_sale_no = ?, version = version + 1, updated_at = NOW(3)
		WHERE order_no = ? AND group_no = ? AND status = ? AND refund_after_sale_no = ''`,
		event.AfterSaleNo, event.OrderNo, event.GroupNo, shortageResolvedRefund); err != nil {
		return apperr.Internal("project shortage after-sale", err)
	}
	return nil
}

func applyAfterSaleCompleted(ctx context.Context, svc *Service, event afterSaleCompletedEvent) error {
	if event.OrderNo == "" || event.GroupNo == "" {
		return nil
	}
	if _, err := svc.db.ExecContext(ctx, `UPDATE order_fulfillment_groups
		SET refund_state = ?, version = version + 1, updated_at = NOW(3)
		WHERE order_no = ? AND group_no = ? AND refund_state <> ?`,
		groupRefundStateRefunded, event.OrderNo, event.GroupNo, groupRefundStateRefunded); err != nil {
		return apperr.Internal("project group refund state", err)
	}
	if _, err := svc.db.ExecContext(ctx, `UPDATE order_shortage_cases
		SET refund_after_sale_no = ?, refunded_at = NOW(3), refund_state = 'REFUNDED',
		    version = version + 1, updated_at = NOW(3)
		WHERE order_no = ? AND group_no = ? AND status = ?`,
		event.AfterSaleNo, event.OrderNo, event.GroupNo, shortageResolvedRefund); err != nil {
		return apperr.Internal("project shortage refund state", err)
	}
	return nil
}
