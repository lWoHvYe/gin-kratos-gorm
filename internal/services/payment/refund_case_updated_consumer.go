package payment

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type refundCaseUpdatedEvent struct {
	CaseID string `json:"case_id"`
	State  string `json:"state"`
	Kind   string `json:"kind"`
}

// RunRefundCaseUpdatedConsumer closes the Payment duplicate-capture fact when
// Order's correction case reaches a terminal state. Payment does not refund the
// capture itself; it only reflects the Order-owned result.
func RunRefundCaseUpdatedConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.refund.case_updated.v1",
		Durable:    "payment-refund-case-updated",
		Queue:      "payment-refund-case-updated",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handleRefundCaseUpdated(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe refund.case_updated", "error", err)
	}
}

func handleRefundCaseUpdated(ctx context.Context, svc *Service, data []byte) error {
	var ev refundCaseUpdatedEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return consumer.Permanent(err)
	}
	if ev.Kind != refundKindCorrectionEvent {
		return nil
	}
	parts := strings.SplitN(ev.CaseID, ":", 3)
	if len(parts) < 3 || parts[0] != "pay" || parts[1] == "" {
		return consumer.Permanent(apperr.Invalid("invalid correction case id"))
	}
	state := ""
	switch strings.ToUpper(ev.State) {
	case "SUCCEEDED":
		state = "REFUNDED"
	case "FAILED_PERMANENT", "FAILED":
		state = "FAILED"
	default:
		return nil
	}
	if _, err := svc.db.ExecContext(ctx, `UPDATE payment_duplicate_captures
		SET state = ?, version = version + 1, updated_at = NOW(3)
		WHERE payment_no = ? AND state = 'PENDING'`, state, parts[1]); err != nil {
		return apperr.Internal("close duplicate capture fact", err)
	}
	return nil
}

const refundKindCorrectionEvent = "PAYMENT_CORRECTION"
