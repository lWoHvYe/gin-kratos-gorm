package seckill

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type orderCancelledEvent struct {
	OrderNo string `json:"order_no"`
	UserID  int64  `json:"user_id"`
	Reason  string `json:"reason"`
}

type orderPaidEvent struct {
	OrderNo   string `json:"order_no"`
	UserID    int64  `json:"user_id"`
	PaymentNo string `json:"payment_no"`
}

// RunOrderCancelledConsumer projects an order cancellation onto the
// qualification. Inventory release is owned by the inventory consumer; this
// consumer only fixes the customer-visible qualification state and restores
// the token-specific Redis admission mirror before recording CANCELLED.
func RunOrderCancelledConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject: "shop.order.cancelled.v1",
		Durable: "seckill-order-cancelled",
	}, func(hctx context.Context, msg *nats.Msg) error {
		var event orderCancelledEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return consumer.Permanent(err)
		}
		if event.OrderNo == "" {
			logger.Warn("order.cancelled event has empty order_no; ignoring")
			return consumer.Permanent(errMissingOrderNo)
		}
		return svc.handleOrderCancelled(hctx, event)
	})
	if err != nil {
		logger.Error("subscribe seckill order cancellation", "error", err)
	}
}

// RunOrderPaidConsumer projects a paid order onto a qualification that already
// has a persisted matching order_no. It is a true no-op for an already
// ORDERED qualification and never writes Inventory/Order state.
func RunOrderPaidConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject: "shop.order.paid.v1",
		Durable: "seckill-order-paid",
	}, func(hctx context.Context, msg *nats.Msg) error {
		var event orderPaidEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return consumer.Permanent(err)
		}
		if event.OrderNo == "" {
			logger.Warn("order.paid event has empty order_no; ignoring")
			return consumer.Permanent(errMissingPaidOrderNo)
		}
		return svc.handleOrderPaid(hctx, event)
	})
	if err != nil {
		logger.Error("subscribe seckill order paid", "error", err)
	}
}

func (s *Service) handleOrderCancelled(ctx context.Context, event orderCancelledEvent) error {
	rows, err := s.db.QueryContext(ctx, `SELECT activity_id, user_id, token_hash, status
		FROM seckill_qualifications WHERE order_no=? ORDER BY id`, event.OrderNo)
	if err != nil {
		return err
	}
	type cancelTarget struct {
		activityID int64
		userID     int64
		tokenHash  string
		status     string
	}
	var targets []cancelTarget
	for rows.Next() {
		var target cancelTarget
		if err := rows.Scan(&target.activityID, &target.userID, &target.tokenHash, &target.status); err != nil {
			_ = rows.Close()
			return err
		}
		targets = append(targets, target)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, target := range targets {
		switch target.status {
		case "EXPIRED", "EXPIRING":
			// EXPIRING is owned by the expiry worker; never overwrite it here.
			continue
		case "CANCELLED":
			// Redelivery still retries token-idempotent compensation, but must
			// not rewrite status/payment/version/updated_at.
			if err := s.compensateProjection(ctx, target.activityID, target.userID, target.tokenHash); err != nil {
				s.log.Warn("retry seckill cancel compensation", "order_no", event.OrderNo,
					"token_hash", target.tokenHash, "error", err)
				return err
			}
		case "ISSUED", "ORDERING", "ORDERED", "FAILED":
			// Restore the Redis admission mirror first; a failure returns the
			// message to the durable consumer with the state still retryable.
			if err := s.compensateProjection(ctx, target.activityID, target.userID, target.tokenHash); err != nil {
				s.log.Warn("compensate seckill cancellation", "order_no", event.OrderNo,
					"token_hash", target.tokenHash, "error", err)
				return err
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
				SET status='CANCELLED', version=version+1
				WHERE token_hash=? AND order_no=? AND status IN ('ISSUED','ORDERING','ORDERED','FAILED')`,
				target.tokenHash, event.OrderNo); err != nil {
				s.log.Warn("project seckill order cancellation", "order_no", event.OrderNo,
					"token_hash", target.tokenHash, "error", err)
				return err
			}
		default:
			s.log.Warn("skip seckill order cancellation for unknown qualification status",
				"order_no", event.OrderNo, "token_hash", target.tokenHash, "status", target.status)
		}
	}
	return nil
}

func (s *Service) handleOrderPaid(ctx context.Context, event orderPaidEvent) error {
	// Only persisted order_no matches; already-ORDERED rows match no status
	// predicate and are therefore a true no-op (including updated_at/version).
	if _, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status='ORDERED',
			payment_no=CASE WHEN payment_no='' THEN ? ELSE payment_no END,
			version=version+1
		WHERE order_no=? AND status IN ('ISSUED','ORDERING','FAILED')`,
		event.PaymentNo, event.OrderNo); err != nil {
		return err
	}
	if event.PaymentNo == "" {
		return nil
	}
	// Non-empty stored payment evidence is never overwritten; a different
	// non-empty value is alert-only.
	rows, err := s.db.QueryContext(ctx, `SELECT id, status, payment_no FROM seckill_qualifications
		WHERE order_no=? AND payment_no<>'' AND payment_no<>?`, event.OrderNo, event.PaymentNo)
	if err != nil {
		s.log.Warn("query seckill order paid payment_no conflict", "order_no", event.OrderNo, "error", err)
		return nil
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id        int64
			status    string
			paymentNo string
		)
		if err := rows.Scan(&id, &status, &paymentNo); err != nil {
			s.log.Warn("scan seckill order paid payment_no conflict", "order_no", event.OrderNo, "error", err)
			return nil
		}
		s.log.Warn("seckill order paid payment_no conflict", "order_no", event.OrderNo,
			"qualification_id", id, "status", status, "stored_payment_no", paymentNo,
			"event_payment_no", event.PaymentNo)
	}
	if err := rows.Err(); err != nil {
		s.log.Warn("iterate seckill order paid payment_no conflict", "order_no", event.OrderNo, "error", err)
	}
	return nil
}

// compensateProjection runs the existing token-specific Redis mirror
// compensation and reports failure so durable consumers can retry.
func (s *Service) compensateProjection(ctx context.Context, activityID, userID int64, tokenHash string) error {
	if s.cache == nil {
		return fmt.Errorf("seckill redis is not configured")
	}
	return s.compensateErr(ctx, activityID, userID, tokenHash)
}

type missingOrderNoError struct{}

func (missingOrderNoError) Error() string { return "order.cancelled missing order_no" }

var errMissingOrderNo = missingOrderNoError{}

type missingPaidOrderNoError struct{}

func (missingPaidOrderNoError) Error() string { return "order.paid missing order_no" }

var errMissingPaidOrderNo = missingPaidOrderNoError{}
