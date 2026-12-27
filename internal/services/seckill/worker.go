package seckill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/metrics"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// seckillWorkerMaxDeliver bounds redelivery; after it the command goes to
	// the DLQ and the qualification is marked FAILED.
	seckillWorkerMaxDeliver = 5
	seckillWorkerAckWait    = 30 * time.Second
	// The normal handler budget plus the DLQ budget stays inside AckWait so a
	// stalled DB/RPC/DLQ write cannot trigger a concurrent redelivery of a
	// live command (15s + 5s < 30s).
	seckillWorkerHandlerTimeout    = 15 * time.Second
	seckillWorkerDeadLetterTimeout = 5 * time.Second
)

// seckillWorkerRetryDelay is a variable so package tests can shorten the
// MaxDeliver retry loop.
var seckillWorkerRetryDelay = 5 * time.Second

// RunOrderWorker consumes the durable seckill order queue. The command is
// acknowledged only after the order exists and the qualification is ORDERED.
// RunOrderWorker consumes the durable seckill order queue. The command is
// acknowledged only after the order exists and the qualification is ORDERED.
// It uses the same JetStream push/durable pattern as the other services in this
// repository; MaxAckPending bounds in-flight work.
func (s *Service) RunOrderWorker(ctx context.Context, concurrency int) {
	if s.mq == nil || s.mq.JS == nil {
		s.log.Error("seckill worker has no jetstream client")
		return
	}
	if concurrency <= 0 {
		concurrency = 4
	}
	handler := func(msg *nats.Msg) {
		s.handleCommand(ctx, msg)
	}
	_, err := s.mq.QueueSubscribe("seckill.order.requested.>", "seckill-order-worker", handler,
		nats.Durable("seckill-order-worker"), nats.ManualAck(), nats.AckExplicit(),
		nats.MaxAckPending(concurrency*8), nats.AckWait(seckillWorkerAckWait), nats.MaxDeliver(seckillWorkerMaxDeliver))
	if err != nil {
		s.log.Error("subscribe seckill order queue", "error", err)
	}
}

func (s *Service) handleCommand(ctx context.Context, msg *nats.Msg) {
	ctx, cancel := context.WithTimeout(ctx, seckillWorkerHandlerTimeout)
	defer cancel()

	var cmd orderCommand
	if err := json.Unmarshal(msg.Data, &cmd); err != nil {
		s.log.Error("decode seckill command", "error", err)
		_ = msg.Term()
		return
	}
	if cmd.TokenHash == "" || cmd.ActivityID <= 0 || cmd.UserID <= 0 {
		s.log.Error("invalid seckill command", "subject", msg.Subject)
		_ = msg.Term()
		return
	}
	order, err := s.orders.CreateSeckillOrder(ctx, &pb.CreateSeckillOrderRequest{
		ActivityId: cmd.ActivityID, UserId: cmd.UserID, SkuId: cmd.SKU, PriceCent: cmd.PriceCent,
		Quantity: cmd.Quantity, TokenHash: cmd.TokenHash, AddressId: cmd.AddressID,
		ReceiverName: cmd.ReceiverName, ReceiverPhone: cmd.ReceiverPhone, ReceiverAddress: cmd.ReceiverAddress,
		ExpireAtUnix: cmd.ExpiresAtUnix,
	})
	if err != nil {
		if transient(err) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		s.deadLetter(ctx, msg, cmd, err)
		return
	}
	paymentNo, payErr := s.ensurePayment(ctx, cmd, order)
	if payErr != nil {
		if transient(payErr) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		// Without a payment intent the qualification must not become ORDERED:
		// that left an order that could never be paid and no signal beyond a
		// log line. Fail it into the same DLQ path as an order failure.
		s.deadLetter(ctx, msg, cmd, payErr)
		return
	}
	if err := s.markOrdered(ctx, cmd, order.GetOrderNo(), paymentNo); err != nil {
		if transient(err) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		s.deadLetter(ctx, msg, cmd, err)
		return
	}
	metrics.SeckillOrderCommands.WithLabelValues("succeeded").Inc()
	_ = msg.Ack()
}

// deadLetter publishes the command to the DLQ before terminating the source
// message. A failed DLQ write must not lose the command: below MaxDeliver the
// source message is redelivered by NakWithDelay; on the last allowed delivery
// JetStream will not redeliver the exhausted message, so a fresh copy of the
// request is queued and only then is the original Termed. The write runs on a
// context detached from the handler deadline, which may already have fired.
func (s *Service) deadLetter(ctx context.Context, msg *nats.Msg, cmd orderCommand, cause error) {
	dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), seckillWorkerDeadLetterTimeout)
	defer cancel()
	if err := s.publishDLQ(dctx, cmd, cause); err != nil {
		s.log.Error("publish seckill DLQ", "activity_id", cmd.ActivityID, "error", err)
		s.retryAfterDLQFailure(dctx, msg, cmd)
		return
	}
	metrics.SeckillOrderCommands.WithLabelValues("dlq").Inc()
	s.failQualification(dctx, cmd, cause)
	_ = msg.Term()
}

// retryAfterDLQFailure keeps a command whose DLQ record could not be written.
// NakWithDelay only works while JetStream still has deliveries left for this
// message; at MaxDeliver the exhausted message is never delivered again, so a
// new request message is published instead. If that requeue also fails the
// original is left un-terminated in the stream for operator recovery.
func (s *Service) retryAfterDLQFailure(ctx context.Context, msg *nats.Msg, cmd orderCommand) {
	if delivery(msg) < seckillWorkerMaxDeliver {
		_ = msg.NakWithDelay(seckillWorkerRetryDelay)
		return
	}
	if err := s.requeueCommand(ctx, cmd); err != nil {
		s.log.Error("requeue seckill command after DLQ failure", "activity_id", cmd.ActivityID, "error", err)
		return
	}
	_ = msg.Term()
}

// requeueCommand publishes a fresh request copy after the source message has
// exhausted MaxDeliver. It deliberately sets no Nats-Msg-Id: reusing the
// qualification token id could be deduplicated and silently drop the retry.
func (s *Service) requeueCommand(ctx context.Context, cmd orderCommand) error {
	if s.mq == nil || s.mq.JS == nil {
		return errors.New("seckill requeue: jetstream is not configured")
	}
	payload, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("encode seckill requeue: %w", err)
	}
	msg := nats.NewMsg(fmt.Sprintf("seckill.order.requested.%d", cmd.ActivityID))
	msg.Data = payload
	if err := s.mq.PublishMsg(ctx, msg); err != nil {
		return fmt.Errorf("requeue seckill request: %w", err)
	}
	return nil
}

func (s *Service) ensurePayment(ctx context.Context, cmd orderCommand, order *pb.Order) (string, error) {
	if s.payment == nil {
		return "", apperr.Unavailable("payment client is not configured", nil)
	}
	amount := order.GetPayCent()
	if amount <= 0 {
		amount = cmd.PriceCent * int64(cmd.Quantity)
	}
	intent, err := s.payment.CreateIntent(ctx, &pb.CreateIntentRequest{
		OrderNo: order.GetOrderNo(), UserId: cmd.UserID, AmountCent: amount, Channel: "MOCK",
	})
	if err != nil {
		return "", err
	}
	return intent.GetPaymentNo(), nil
}

func (s *Service) markOrdered(ctx context.Context, cmd orderCommand, orderNo, paymentNo string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status='ORDERED', order_no=?, payment_no=?, version=version+1 WHERE token_hash=? AND status IN ('ISSUED','ORDERING')`, orderNo, paymentNo, cmd.TokenHash)
	if err != nil {
		return apperr.Internal("mark qualification ordered", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return apperr.Internal("read qualification update result", err)
	} else if n == 0 {
		// A redelivered command whose qualification is already ORDERED for
		// this same order is the idempotent success case. Any other state
		// (EXPIRED/CANCELLED/another order) is a conflict the caller must
		// not acknowledge as success.
		q, qerr := s.getQualification(ctx, cmd.TokenHash, cmd.UserID)
		if qerr != nil {
			return qerr
		}
		if q.status != "ORDERED" || q.orderNo != orderNo {
			return apperr.Conflict(fmt.Sprintf("qualification %s is not ORDERED for order %s", q.status, orderNo))
		}
	}
	if s.cache != nil {
		key := fmt.Sprintf("seckill:{%d}:tokens", cmd.ActivityID)
		if err := s.cache.HSet(ctx, key, cmd.TokenHash, "ORDERED").Err(); err != nil {
			s.log.Warn("mark redis qualification ordered", "activity_id", cmd.ActivityID, "error", err)
		}
	}
	return nil
}

func (s *Service) failQualification(ctx context.Context, cmd orderCommand, cause error) {
	s.log.Error("seckill order command failed", "activity_id", cmd.ActivityID, "token_hash", cmd.TokenHash, "error", cause)
	if _, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status='FAILED', version=version+1 WHERE token_hash=? AND status IN ('ISSUED','ORDERING')`, cmd.TokenHash); err != nil {
		s.log.Error("mark qualification failed", "error", err)
	}
	// Keep the inventory hold and Redis unit until the qualification expiry
	// worker runs. This lets an operator replay a DLQ command without
	// re-acquiring stock; a permanent failure is released by expiry.

}

func transient(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return ae.Code == apperr.CodeUnavailable || ae.Code == apperr.CodeInternal
		}
		return false
	}
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted:
		return true
	default:
		return false
	}
}

func delivery(msg *nats.Msg) uint64 {
	if meta, err := msg.Metadata(); err == nil {
		return meta.NumDelivered
	}
	return 1
}

func (s *Service) publishDLQ(ctx context.Context, cmd orderCommand, cause error) error {
	if s.mq == nil || s.mq.JS == nil {
		return errors.New("seckill DLQ: jetstream is not configured")
	}
	payload, err := json.Marshal(map[string]any{
		"command": cmd, "error": cause.Error(), "failed_at": time.Now().Unix(),
	})
	if err != nil {
		return fmt.Errorf("encode seckill DLQ: %w", err)
	}
	msg := nats.NewMsg(fmt.Sprintf("seckill.order.dlq.%d", cmd.ActivityID))
	msg.Data = payload
	// Deliberately no fixed Nats-Msg-Id here: a stable dlq-<token> id is
	// deduplicated against an earlier DLQ record for the same qualification
	// (e.g. after an operator replay) and the publish becomes a silent
	// success. A duplicate DLQ record is preferable to a dropped dead letter;
	// ReplayDLQ skips terminal qualifications already.
	if err := s.mq.PublishMsg(ctx, msg); err != nil {
		return fmt.Errorf("publish seckill DLQ: %w", err)
	}
	return nil
}
