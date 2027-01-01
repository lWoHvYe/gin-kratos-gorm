package seckill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/metrics"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// seckillWorkerMaxDeliver bounds redelivery; after it the command goes to
	// the DLQ. Only the deterministic Order-creation InvalidArgument path may
	// additionally mark the qualification FAILED; other failures keep ORDERING.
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
	deterministicOrderNo := id.OrderForSeckill(cmd.TokenHash)
	claim, err := s.claimQualificationOrdering(ctx, cmd.TokenHash, cmd.UserID, deterministicOrderNo)
	if err != nil {
		s.retryOrDeadLetter(ctx, msg, cmd, err, false)
		return
	}
	switch claim.action {
	case recoveryOrderingIdempotentOrdered:
		s.ackSeckillCommand(msg)
		return
	case recoveryOrderingConflict:
		s.deadLetter(ctx, msg, cmd, claim.err)
		return
	case recoveryOrderingLegacyFailed:
		s.processLegacyFailedQualification(ctx, msg, cmd, deterministicOrderNo, claim.qualification)
		return
	default:
		s.processOrderingQualification(ctx, msg, cmd, deterministicOrderNo, claim.qualification)
	}
}

func (s *Service) ackSeckillCommand(msg *nats.Msg) {
	metrics.SeckillOrderCommands.WithLabelValues("succeeded").Inc()
	_ = msg.Ack()
}

// retryOrDeadLetter preserves the existing transient retry semantics. forceRetry
// is used for failures whose absence of a state transition must never be
// mistaken for a deterministic terminal outcome (for example Redis
// compensation).
func (s *Service) retryOrDeadLetter(ctx context.Context, msg *nats.Msg, cmd orderCommand, cause error, forceRetry bool) {
	if cause == nil {
		cause = errors.New("seckill worker: unresolved failure")
	}
	if (forceRetry || transient(cause)) && delivery(msg) < seckillWorkerMaxDeliver {
		_ = msg.NakWithDelay(seckillWorkerRetryDelay)
		return
	}
	s.deadLetter(ctx, msg, cmd, cause)
}

// processOrderingQualification drives the order/payment path for a claimed or
// resumed ORDERING qualification. If the stored order_no conflicts with the
// deterministic number it is resolved from Order evidence before creating an
// Order; an untrusted conflicting value is never accepted as-is.
func (s *Service) processOrderingQualification(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification) {
	if q.orderNo != "" && q.orderNo != deterministicOrderNo {
		order, found, err := s.lookupRecoveryOrder(ctx, deterministicOrderNo, cmd.UserID)
		if err != nil {
			s.retryOrDeadLetter(ctx, msg, cmd, err, false)
			return
		}
		if found {
			s.processExistingOrder(ctx, msg, cmd, deterministicOrderNo, q, order, true)
			return
		}
		// A stale stored order number is not evidence that no Order exists.
		// The deterministic read being NotFound does not resolve the conflict;
		// fail closed and require operator auditing instead of clearing the
		// stored evidence and creating a new Order.
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"seckill qualification order_no %q conflicts with deterministic order %s and the deterministic Order is absent",
			q.orderNo, deterministicOrderNo)))
		return
	}

	order, err := s.orders.CreateSeckillOrder(ctx, &pb.CreateSeckillOrderRequest{
		ActivityId: cmd.ActivityID, UserId: cmd.UserID, SkuId: cmd.SKU, PriceCent: cmd.PriceCent,
		Quantity: cmd.Quantity, TokenHash: cmd.TokenHash, AddressId: cmd.AddressID,
		ReceiverName: cmd.ReceiverName, ReceiverPhone: cmd.ReceiverPhone, ReceiverAddress: cmd.ReceiverAddress,
		ExpireAtUnix: cmd.ExpiresAtUnix,
	})
	if err != nil {
		s.handleCreateOrderError(ctx, msg, cmd, deterministicOrderNo, q, err)
		return
	}
	if order == nil {
		s.deadLetter(ctx, msg, cmd, apperr.Internal("seckill order create returned no order", errors.New("empty order response")))
		return
	}
	if got := order.GetOrderNo(); got != "" && got != deterministicOrderNo {
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"seckill order create returned order %q, want deterministic order %q", got, deterministicOrderNo)))
		return
	}
	s.processExistingOrder(ctx, msg, cmd, deterministicOrderNo, q, order, true)
}

// resolveObservedQualificationWithoutOrder handles a state observed while
// repairing a conflicting order_no before any new Order RPC. Terminal states
// are never resurrected and EXPIRING is never worker-processed.
func (s *Service) resolveObservedQualificationWithoutOrder(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification) {
	switch q.status {
	case recoveryStatusOrdered:
		if q.orderNo == deterministicOrderNo {
			s.ackSeckillCommand(msg)
			return
		}
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"seckill qualification is ORDERED for order %q, not deterministic order %q", q.orderNo, deterministicOrderNo)))
	case recoveryStatusFailed:
		s.processLegacyFailedQualification(ctx, msg, cmd, deterministicOrderNo, q)
	default:
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf("seckill qualification status %q is not worker-processable", q.status)))
	}
}

// handleCreateOrderError classifies a failed CreateSeckillOrder call. Order
// authority is consulted before any failure decision: if an Order exists it is
// persisted/projected and never FAILED. Only the create-stage gRPC
// InvalidArgument with a successful GetOrder NotFound may enter deadLetter with
// the conditional FAILED transition.
func (s *Service) handleCreateOrderError(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification, cause error) {
	if transient(cause) && delivery(msg) < seckillWorkerMaxDeliver {
		_ = msg.NakWithDelay(seckillWorkerRetryDelay)
		return
	}
	order, found, err := s.lookupRecoveryOrder(ctx, deterministicOrderNo, cmd.UserID)
	if err != nil {
		s.log.Warn("resolve seckill order after create failure", "order_no", deterministicOrderNo, "error", err)
		if transient(err) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		s.deadLetter(ctx, msg, cmd, cause)
		return
	}
	if found {
		// Existing Order (including legacy/external attempts): persist the
		// deterministic order_no and project from Order authority; never FAILED.
		s.processExistingOrder(ctx, msg, cmd, deterministicOrderNo, q, order, true)
		return
	}
	if recoveryCreateInvalidArgument(cause) {
		s.deadLetterInvalidArgument(ctx, msg, cmd, cause, q.version)
		return
	}
	// Every other create error stays ORDERING even when GetOrder is NotFound.
	s.deadLetter(ctx, msg, cmd, cause)
}

func (s *Service) deadLetterInvalidArgument(ctx context.Context, msg *nats.Msg, cmd orderCommand, cause error, evidenceVersion int64) {
	s.deadLetterWithTransition(ctx, msg, cmd, cause, func(dctx context.Context) {
		applied, err := s.failOrderingConditional(dctx, cmd.TokenHash, cmd.UserID, evidenceVersion)
		if err != nil {
			s.log.Error("mark seckill qualification failed after DLQ", "activity_id", cmd.ActivityID, "error", err)
			return
		}
		if !applied {
			s.log.Warn("seckill FAILED transition fenced by changed qualification evidence",
				"activity_id", cmd.ActivityID, "token_hash", cmd.TokenHash)
		}
	})
}

// deadLetter publishes the command to the DLQ before terminating the source
// message. A failed DLQ write must not lose the command: below MaxDeliver the
// source message is redelivered by NakWithDelay; on the last allowed delivery
// JetStream will not redeliver the exhausted message, so a fresh copy of the
// request is queued and only then is the original Termed. The write runs on a
// context detached from the handler deadline, which may already have fired.
// The qualification state is left unchanged unless the caller supplies a
// conditional transition (the InvalidArgument evidence path).
func (s *Service) deadLetter(ctx context.Context, msg *nats.Msg, cmd orderCommand, cause error) {
	s.deadLetterWithTransition(ctx, msg, cmd, cause, nil)
}

func (s *Service) deadLetterWithTransition(ctx context.Context, msg *nats.Msg, cmd orderCommand, cause error, transition func(context.Context)) {
	if cause == nil {
		cause = errors.New("seckill worker failure")
	}
	dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), seckillWorkerDeadLetterTimeout)
	defer cancel()
	if err := s.publishDLQ(dctx, cmd, cause); err != nil {
		s.log.Error("publish seckill DLQ", "activity_id", cmd.ActivityID, "error", err)
		s.retryAfterDLQFailure(dctx, msg, cmd)
		return
	}
	metrics.SeckillOrderCommands.WithLabelValues("dlq").Inc()
	if transition != nil {
		transition(dctx)
	}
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

func (s *Service) processLegacyFailedQualification(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification) {
	order, found, err := s.lookupRecoveryOrder(ctx, deterministicOrderNo, cmd.UserID)
	if err != nil {
		s.retryOrDeadLetter(ctx, msg, cmd, err, false)
		return
	}
	if !found {
		// Without Order evidence a legacy FAILED row is not repaired and no
		// Order is created from it.
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"legacy FAILED seckill qualification has no order %s", deterministicOrderNo)))
		return
	}
	s.processExistingOrder(ctx, msg, cmd, deterministicOrderNo, q, order, true)
}

// ensureOrderNumberFromOrder persists the deterministic order number while the
// qualification is ORDERING using Order evidence. A conflicting stored number
// is repaired only from that evidence; a pre-existing FAILED row with Order
// evidence is defensively repaired to ORDERING.
func (s *Service) ensureOrderNumberFromOrder(ctx context.Context, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification) (*recoveryQualification, error) {
	for attempt := 0; attempt < recoveryMaxConditionalAttempts; attempt++ {
		switch q.status {
		case recoveryStatusOrdering:
			if q.orderNo == deterministicOrderNo {
				return q, nil
			}
			applied, err := s.persistOrderNoConditional(ctx, q.tokenHash, q.userID, deterministicOrderNo, q.version)
			if err != nil {
				return nil, err
			}
			if applied {
				q.orderNo = deterministicOrderNo
				q.version++
				return q, nil
			}
		case recoveryStatusOrdered:
			if q.orderNo == deterministicOrderNo {
				return q, nil
			}
			return nil, apperr.Conflict(fmt.Sprintf(
				"seckill qualification is ORDERED for order %q, not deterministic order %q", q.orderNo, deterministicOrderNo))
		case recoveryStatusFailed:
			applied, err := s.repairFailedToOrderingConditional(ctx, q.tokenHash, q.userID, deterministicOrderNo, q.version)
			if err != nil {
				return nil, err
			}
			if applied {
				q.status = recoveryStatusOrdering
				q.orderNo = deterministicOrderNo
				q.version++
				return q, nil
			}
		case recoveryStatusCancelled:
			if q.orderNo == deterministicOrderNo {
				return q, nil
			}
			return nil, apperr.Conflict(fmt.Sprintf(
				"seckill qualification is CANCELLED for order %q, not deterministic order %q", q.orderNo, deterministicOrderNo))
		default:
			return nil, apperr.Conflict(fmt.Sprintf(
				"seckill qualification status %q cannot accept order evidence for %s", q.status, deterministicOrderNo))
		}
		reloaded, err := s.loadRecoveryQualification(ctx, q.tokenHash, q.userID)
		if err != nil {
			return nil, err
		}
		q = reloaded
	}
	return nil, apperr.Conflict("seckill qualification changed while persisting order evidence")
}

func (s *Service) handleResolutionError(ctx context.Context, msg *nats.Msg, cmd orderCommand, err error) {
	if apperr.IsCode(err, apperr.CodeConflict) || apperr.IsCode(err, apperr.CodeNotFound) {
		s.deadLetter(ctx, msg, cmd, err)
		return
	}
	s.retryOrDeadLetter(ctx, msg, cmd, err, false)
}

// processExistingOrder projects a known existing Order. Pending Orders may
// continue into payment preparation when allowPayment is true; terminal Order
// states project to ORDERED/CANCELLED and never release Inventory.
func (s *Service) processExistingOrder(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification, order *pb.Order, allowPayment bool) {
	current, err := s.ensureOrderNumberFromOrder(ctx, cmd, deterministicOrderNo, q)
	if err != nil {
		s.handleResolutionError(ctx, msg, cmd, err)
		return
	}
	switch recoveryClassifyOrder(order) {
	case recoveryOrderStatePending:
		switch current.status {
		case recoveryStatusOrdered:
			s.ackSeckillCommand(msg)
		case recoveryStatusOrdering:
			if allowPayment {
				s.preparePaymentAndMarkOrdered(ctx, msg, cmd, current, deterministicOrderNo, order)
			} else {
				s.deadLetter(ctx, msg, cmd, apperr.Failed(fmt.Sprintf("seckill order %s is still PENDING_PAYMENT", deterministicOrderNo)))
			}
		case recoveryStatusCancelled:
			s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
				"seckill qualification is CANCELLED but order %s is PENDING_PAYMENT", deterministicOrderNo)))
		default:
			s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
				"seckill qualification status %q cannot project pending order %s", current.status, deterministicOrderNo)))
		}
	case recoveryOrderStateCancelled:
		s.resolveCancelledOrder(ctx, msg, cmd, deterministicOrderNo, current)
	case recoveryOrderStatePaidLike:
		s.resolvePaidOrder(ctx, msg, cmd, deterministicOrderNo, current, order)
	default:
		s.deadLetter(ctx, msg, cmd, apperr.Failed(fmt.Sprintf(
			"seckill order %s has unknown status %q", deterministicOrderNo, order.GetStatus())))
	}
}

func (s *Service) preparePaymentAndMarkOrdered(ctx context.Context, msg *nats.Msg, cmd orderCommand, q *recoveryQualification, deterministicOrderNo string, order *pb.Order) {
	paymentNo, payErr := s.ensurePayment(ctx, cmd, order, deterministicOrderNo)
	if payErr != nil {
		if transient(payErr) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		s.resolvePaymentStageFailure(ctx, msg, cmd, deterministicOrderNo, q, payErr)
		return
	}
	if err := s.markOrdered(ctx, cmd, deterministicOrderNo, paymentNo); err != nil {
		if transient(err) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		s.resolvePaymentStageFailure(ctx, msg, cmd, deterministicOrderNo, q, err)
		return
	}
	s.ackSeckillCommand(msg)
}

// resolvePaymentStageFailure resolves CreateIntent/markOrdered failures after
// the Order exists. It never sets FAILED: Order authority decides between
// ORDERING+DLQ, CANCELLED (after Redis compensation), ORDERED, or retry.
func (s *Service) resolvePaymentStageFailure(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification, cause error) {
	order, found, err := s.lookupRecoveryOrder(ctx, deterministicOrderNo, cmd.UserID)
	if err != nil {
		s.log.Warn("resolve seckill order after payment failure", "order_no", deterministicOrderNo, "error", err)
		if transient(err) && delivery(msg) < seckillWorkerMaxDeliver {
			_ = msg.NakWithDelay(seckillWorkerRetryDelay)
			return
		}
		s.deadLetter(ctx, msg, cmd, cause)
		return
	}
	if !found {
		s.deadLetter(ctx, msg, cmd, cause)
		return
	}
	current, err := s.ensureOrderNumberFromOrder(ctx, cmd, deterministicOrderNo, q)
	if err != nil {
		if apperr.IsCode(err, apperr.CodeConflict) || apperr.IsCode(err, apperr.CodeNotFound) {
			s.deadLetter(ctx, msg, cmd, err)
		} else {
			s.retryOrDeadLetter(ctx, msg, cmd, err, true)
		}
		return
	}
	switch recoveryClassifyOrder(order) {
	case recoveryOrderStatePending:
		switch current.status {
		case recoveryStatusOrdered:
			s.ackSeckillCommand(msg)
		case recoveryStatusOrdering:
			s.deadLetter(ctx, msg, cmd, cause)
		default:
			s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
				"seckill qualification status %q has pending order %s after payment failure", current.status, deterministicOrderNo)))
		}
	case recoveryOrderStateCancelled:
		s.resolveCancelledOrder(ctx, msg, cmd, deterministicOrderNo, current)
	case recoveryOrderStatePaidLike:
		s.resolvePaidOrder(ctx, msg, cmd, deterministicOrderNo, current, order)
	default:
		s.deadLetter(ctx, msg, cmd, cause)
	}
}

// resolveCancelledOrder records CANCELLED only after the token-idempotent
// Redis admission-mirror compensation succeeds. Compensation failure leaves
// the qualification retryable (ORDERING/ORDERED or an already-CANCELLED row
// whose redelivery retries compensation) and never ACKs.
func (s *Service) resolveCancelledOrder(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification) {
	if q.status == recoveryStatusCancelled {
		if err := s.compensateErr(ctx, q.activityID, q.userID, q.tokenHash); err != nil {
			s.retryOrDeadLetter(ctx, msg, cmd, err, true)
			return
		}
		s.ackSeckillCommand(msg)
		return
	}
	if q.status != recoveryStatusOrdering && q.status != recoveryStatusOrdered {
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"seckill qualification status %q cannot project cancelled order %s", q.status, deterministicOrderNo)))
		return
	}
	if err := s.compensateErr(ctx, q.activityID, q.userID, q.tokenHash); err != nil {
		s.retryOrDeadLetter(ctx, msg, cmd, err, true)
		return
	}
	applied, err := s.markCancelledFromOrderConditional(ctx, q.tokenHash, q.userID, deterministicOrderNo)
	if err != nil {
		s.retryOrDeadLetter(ctx, msg, cmd, err, true)
		return
	}
	if !applied {
		current, err := s.loadRecoveryQualification(ctx, q.tokenHash, q.userID)
		if err != nil {
			s.retryOrDeadLetter(ctx, msg, cmd, err, true)
			return
		}
		if current.status == recoveryStatusCancelled {
			s.ackSeckillCommand(msg)
			return
		}
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"seckill qualification changed to %q while recording cancellation", current.status)))
		return
	}
	s.ackSeckillCommand(msg)
}

// resolvePaidOrder projects ORDERED with the best-effort effective payment
// number. An already ORDERED row is an idempotent success; terminal CANCELLED
// rows are never resurrected.
func (s *Service) resolvePaidOrder(ctx context.Context, msg *nats.Msg, cmd orderCommand, deterministicOrderNo string, q *recoveryQualification, order *pb.Order) {
	if q.status == recoveryStatusOrdered {
		s.ackSeckillCommand(msg)
		return
	}
	if q.status != recoveryStatusOrdering {
		s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
			"seckill qualification status %q cannot project paid order %s", q.status, deterministicOrderNo)))
		return
	}
	paymentNo := s.recoveryPaymentNoForOrder(ctx, order, deterministicOrderNo, q.paymentNo)
	applied, err := s.markOrderedFromOrderConditional(ctx, q.tokenHash, q.userID, deterministicOrderNo, paymentNo)
	if err != nil {
		s.retryOrDeadLetter(ctx, msg, cmd, err, true)
		return
	}
	if applied {
		s.ackSeckillCommand(msg)
		return
	}
	current, err := s.loadRecoveryQualification(ctx, q.tokenHash, q.userID)
	if err != nil {
		s.retryOrDeadLetter(ctx, msg, cmd, err, true)
		return
	}
	if current.status == recoveryStatusOrdered && current.orderNo == deterministicOrderNo {
		s.ackSeckillCommand(msg)
		return
	}
	s.deadLetter(ctx, msg, cmd, apperr.Conflict(fmt.Sprintf(
		"seckill qualification changed to %q while recording paid order %s", current.status, deterministicOrderNo)))
}

func (s *Service) ensurePayment(ctx context.Context, cmd orderCommand, order *pb.Order, orderNo string) (string, error) {
	if s.payment == nil {
		return "", apperr.Unavailable("payment client is not configured", nil)
	}
	amount := order.GetPayCent()
	if amount <= 0 {
		amount = cmd.PriceCent * int64(cmd.Quantity)
	}
	intent, err := s.payment.CreateIntent(ctx, &pb.CreateIntentRequest{
		OrderNo: orderNo, UserId: cmd.UserID, AmountCent: amount, Channel: "MOCK",
	})
	if err != nil {
		return "", err
	}
	return intent.GetPaymentNo(), nil
}

func (s *Service) markOrdered(ctx context.Context, cmd orderCommand, orderNo, paymentNo string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status='ORDERED', order_no=?, payment_no=?, version=version+1
		WHERE token_hash=? AND user_id=? AND status IN ('ISSUED','ORDERING') AND (order_no='' OR order_no=?)`,
		orderNo, paymentNo, cmd.TokenHash, cmd.UserID, orderNo)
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
		q, qerr := s.loadRecoveryQualification(ctx, cmd.TokenHash, cmd.UserID)
		if qerr != nil {
			return qerr
		}
		if q.status != recoveryStatusOrdered || q.orderNo != orderNo {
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
	// Downstream services map apperr.CodeInternal to gRPC Internal. Order and
	// Payment creation are idempotent by token/order, so this is the remote
	// form of the retryable local Internal branch above. Deterministic codes
	// and Unknown stay permanent.
	case codes.Unavailable, codes.Internal, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted:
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
