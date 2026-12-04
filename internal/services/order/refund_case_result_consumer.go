package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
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
		c, err := svc.RefundCaseExecuted(ctx, ev.CaseID, ev.CommandID, true, true, ev.RefundNos...)
		if err != nil {
			return err
		}
		if c.Kind == refundKindLegacy {
			return svc.finalizeLegacyCase(ctx, c)
		}
		if c.Kind == refundKindAfterSale {
			if err := projectAfterSaleRefund(ctx, svc, c); err != nil {
				return err
			}
		}
		if c.Kind == refundKindCorrection {
			_, err := svc.db.ExecContext(ctx, `UPDATE refund_applications SET state='DONE' WHERE refund_id=?`, c.CaseID)
			return err
		}
		return nil
	case "FAILED_PERMANENT", "FAILED":
		c, err := svc.RefundCaseExecuted(ctx, ev.CaseID, ev.CommandID, false, true, ev.RefundNos...)
		if err != nil {
			return err
		}
		if c.Kind == refundKindCorrection {
			_, err := svc.db.ExecContext(ctx, `UPDATE refund_applications SET state='FAILED_PERMANENT' WHERE refund_id=?`, c.CaseID)
			return err
		}
		return nil
	default:
		_, err := svc.MarkRefundUnknown(ctx, ev.CaseID)
		return err
	}
}

func (s *Service) finalizeLegacyCase(ctx context.Context, c *RefundCase) error {
	if c.Kind != refundKindLegacy {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE refund_applications SET state='DONE'
		WHERE order_no = ? AND source='legacy_expired' AND state IN ('PENDING','PROCESSING')`, c.OrderNo); err != nil {
		return apperr.Internal("finalize legacy refund applications", err)
	}
	return s.terminalLegacyResolution(ctx, c.OrderNo, "EXPIRED_REFUND", "EXPIRED_REFUND", "UNSHIPPED_GROUPS_AND_REFUND", "")
}

// projectAfterSaleRefund writes the order-level refund projection for the new
// case path. The legacy payment.refunded consumer is retired at cutover, so
// without this the order detail keeps refunded_cent=0 after a case succeeds.
type refundTotalQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// orderSucceededRefundTotal is the single order-level sum for effective refund
// sources. It counts succeeded leaf cases; TCC_BATCH parent and CORRECTION are
// aggregates/payment-level facts, not order refunds.
func orderSucceededRefundTotal(ctx context.Context, q refundTotalQueryer, orderNo string) (int64, error) {
	var total int64
	err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_cent),0) FROM (
		SELECT refund_id, amount_cent FROM refund_cases
		WHERE order_no = ? AND state = ? AND kind IN (?, ?)
		UNION
		SELECT refund_id, amount_cent FROM order_refund_commitments
		WHERE order_no = ? AND state = ?
	) effective`, orderNo, refundCaseSucceeded, refundKindAfterSale, refundKindTCCGroup,
		orderNo, commitmentSettled).Scan(&total)
	return total, err
}

func projectAfterSaleRefund(ctx context.Context, svc *Service, c *RefundCase) error {
	total, err := orderSucceededRefundTotal(ctx, svc.db, c.OrderNo)
	if err != nil {
		return err
	}
	var paid int64
	if err := svc.db.QueryRowContext(ctx, `SELECT paid_cent FROM orders WHERE order_no = ?`, c.OrderNo).Scan(&paid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	var paymentNo string
	_ = svc.db.QueryRowContext(ctx, `SELECT payment_no FROM refund_allocations WHERE case_id = ? LIMIT 1`, c.CaseID).Scan(&paymentNo)
	return applyPaymentRefunded(ctx, svc, paymentRefundedEvent{
		OrderNo: c.OrderNo, PaymentNo: paymentNo, RefundID: c.RefundID,
		AmountCent: c.AmountCent, RefundedCent: c.AmountCent, OrderRefundedCent: total, CapturedCent: paid,
	})
}
