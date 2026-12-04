package payment

import (
	"context"
	"encoding/json"
	"log/slog"

	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type refundExecuteEvent struct {
	CaseID      string `json:"case_id"`
	OrderNo     string `json:"order_no"`
	CommandID   string `json:"command_id"`
	Allocations []struct {
		PaymentNo  string `json:"payment_no"`
		AmountCent int64  `json:"amount_cent"`
	} `json:"allocations"`
}

// RunRefundExecuteConsumer consumes Order's refund.execute command and calls
// the idempotent Payment executor. It is the only runtime wiring for the new
// refund path; the old order.refund_requested consumer is retired at cutover.
func RunRefundExecuteConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.refund.execute.v1",
		Durable:    "payment-refund-execute",
		Queue:      "payment-refund-execute",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handleRefundExecute(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe refund.execute", "error", err)
	}
}

func handleRefundExecute(ctx context.Context, svc *Service, data []byte) error {
	var ev refundExecuteEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return consumer.Permanent(err)
	}
	cmd := RefundCaseCommand{CaseID: ev.CaseID, OrderNo: ev.OrderNo, CommandID: ev.CommandID}
	for _, a := range ev.Allocations {
		cmd.Allocations = append(cmd.Allocations, RefundCaseAllocation{PaymentNo: a.PaymentNo, AmountCent: a.AmountCent})
	}
	err := svc.ExecuteRefundCase(ctx, cmd)
	if err != nil && terminalRefundError(err) {
		return nil // terminal failure fact is emitted by the executor
	}
	return err
}
