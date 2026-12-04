package order

import (
	"context"
	"encoding/json"
	"log/slog"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type paymentCorrectionRequested struct {
	PaymentNo  string `json:"payment_no"`
	OrderNo    string `json:"order_no"`
	AmountCent int64  `json:"amount_cent"`
	Reason     string `json:"reason"`
}

// RunRefundCorrectionConsumer turns Payment's non-effective capture facts into
// Order-owned correction cases. Payment never refunds those captures directly.
func RunRefundCorrectionConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.refund.correction_requested.v1",
		Durable:    "order-refund-correction",
		Queue:      "order-refund-correction",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handlePaymentCorrection(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe payment.correction_requested", "error", err)
	}
}

func handlePaymentCorrection(ctx context.Context, svc *Service, data []byte) error {
	var ev paymentCorrectionRequested
	if err := json.Unmarshal(data, &ev); err != nil {
		return consumer.Permanent(err)
	}
	if ev.PaymentNo == "" || ev.OrderNo == "" || ev.AmountCent <= 0 {
		return consumer.Permanent(apperr.Invalid("invalid correction event"))
	}
	_, err := svc.CreatePaymentCorrectionCase(ctx, ev.OrderNo, ev.PaymentNo, ev.AmountCent, ev.Reason)
	return err
}
