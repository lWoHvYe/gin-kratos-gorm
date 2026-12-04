package order

import (
	"context"
	"encoding/json"
	"log/slog"

	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type refundFailedEvent struct {
	CaseID    string `json:"case_id"`
	OrderNo   string `json:"order_no"`
	CommandID string `json:"command_id"`
	State     string `json:"state"`
	Reason    string `json:"reason"`
}

// RunRefundFailedConsumer closes an Order case when Payment reports a terminal
// execution failure. It never retries the payment.
func RunRefundFailedConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject: "shop.refund.failed.v1", Durable: "order-refund-failed",
		Queue: "order-refund-failed", MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handleRefundFailed(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe refund.failed", "error", err)
	}
}

func handleRefundFailed(ctx context.Context, svc *Service, data []byte) error {
	var ev refundFailedEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return consumer.Permanent(err)
	}
	_, err := svc.RefundCaseExecuted(ctx, ev.CaseID, ev.CommandID, false, true)
	return err
}
