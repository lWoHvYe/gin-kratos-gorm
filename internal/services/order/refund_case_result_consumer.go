package order

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type refundExecutedEvent struct {
	CaseID    string   `json:"case_id"`
	OrderNo   string   `json:"order_no"`
	CommandID string   `json:"command_id"`
	State     string   `json:"state"`
	RefundNos []string `json:"refund_nos"`
}

// RunRefundCaseResultConsumer applies Payment's refund.executed result to the
// Order case. It replaces the legacy payment.refunded projection for the new
// refund path (legacy projection stays read-only during cutover).
func RunRefundCaseResultConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.refund.executed.v1",
		Durable:    "order-refund-executed",
		Queue:      "order-refund-executed",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handleRefundExecuted(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe refund.executed", "error", err)
	}
}

func handleRefundExecuted(ctx context.Context, svc *Service, data []byte) error {
	var ev refundExecutedEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return consumer.Permanent(err)
	}
	switch strings.ToUpper(strings.TrimSpace(ev.State)) {
	case "SUCCEEDED":
		_, err := svc.RefundCaseExecuted(ctx, ev.CaseID, ev.CommandID, true, false, ev.RefundNos...)
		return err
	case "FAILED_PERMANENT", "FAILED":
		_, err := svc.RefundCaseExecuted(ctx, ev.CaseID, ev.CommandID, false, true, ev.RefundNos...)
		return err
	default:
		_, err := svc.MarkRefundUnknown(ctx, ev.CaseID)
		return err
	}
}
