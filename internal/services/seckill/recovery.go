package seckill

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Qualification lifecycle values used by the worker recovery state machine.
// They are stored as strings in the existing status column; no migration is
// required for EXPIRING.
const (
	recoveryStatusIssued    = "ISSUED"
	recoveryStatusOrdering  = "ORDERING"
	recoveryStatusOrdered   = "ORDERED"
	recoveryStatusFailed    = "FAILED"
	recoveryStatusExpiring  = "EXPIRING"
	recoveryStatusExpired   = "EXPIRED"
	recoveryStatusCancelled = "CANCELLED"
)

const recoveryMaxConditionalAttempts = 3

// recoveryQualification is the worker's view of the qualification row,
// including the version evidence used for conditional transitions.
type recoveryQualification struct {
	activityID int64
	userID     int64
	tokenHash  string
	status     string
	orderNo    string
	paymentNo  string
	version    int64
}

type recoveryOrderingClaimAction int

const (
	recoveryOrderingProceed recoveryOrderingClaimAction = iota
	recoveryOrderingIdempotentOrdered
	recoveryOrderingLegacyFailed
	recoveryOrderingConflict
)

type recoveryOrderingClaim struct {
	action        recoveryOrderingClaimAction
	qualification *recoveryQualification
	err           error
}

func (s *Service) loadRecoveryQualification(ctx context.Context, tokenHash string, userID int64) (*recoveryQualification, error) {
	var q recoveryQualification
	err := s.db.QueryRowContext(ctx, `SELECT activity_id, user_id, token_hash, status, order_no, payment_no, version
		FROM seckill_qualifications WHERE token_hash=? AND user_id=?`, tokenHash, userID).
		Scan(&q.activityID, &q.userID, &q.tokenHash, &q.status, &q.orderNo, &q.paymentNo, &q.version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("seckill qualification not found")
	}
	if err != nil {
		return nil, apperr.Internal("query seckill qualification recovery state", err)
	}
	return &q, nil
}

// claimQualificationOrdering moves ISSUED to ORDERING before the first Order
// RPC. A redelivered ORDERING row resumes; an existing ORDERED row for the same
// deterministic order is an idempotent success; other terminal/conflict states
// (including EXPIRING) are not worker-processable.
func (s *Service) claimQualificationOrdering(ctx context.Context, tokenHash string, userID int64, deterministicOrderNo string) (*recoveryOrderingClaim, error) {
	for attempt := 0; attempt < 2; attempt++ {
		res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
			SET status=?, version=version+1
			WHERE token_hash=? AND user_id=? AND status=?`,
			recoveryStatusOrdering, tokenHash, userID, recoveryStatusIssued)
		if err != nil {
			return nil, apperr.Internal("claim seckill qualification ordering", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return nil, apperr.Internal("read seckill qualification claim result", err)
		}
		if affected == 1 {
			q, err := s.loadRecoveryQualification(ctx, tokenHash, userID)
			if err != nil {
				return nil, err
			}
			return &recoveryOrderingClaim{action: recoveryOrderingProceed, qualification: q}, nil
		}
		q, err := s.loadRecoveryQualification(ctx, tokenHash, userID)
		if err != nil {
			if apperr.IsCode(err, apperr.CodeNotFound) {
				return &recoveryOrderingClaim{action: recoveryOrderingConflict, err: apperr.NotFound("seckill qualification not found")}, nil
			}
			return nil, err
		}
		switch q.status {
		case recoveryStatusOrdering:
			return &recoveryOrderingClaim{action: recoveryOrderingProceed, qualification: q}, nil
		case recoveryStatusOrdered:
			if q.orderNo == deterministicOrderNo {
				return &recoveryOrderingClaim{action: recoveryOrderingIdempotentOrdered, qualification: q}, nil
			}
			return &recoveryOrderingClaim{
				action: recoveryOrderingConflict,
				err:    apperr.Conflict(fmt.Sprintf("seckill qualification is ORDERED for order %q, not deterministic order %q", q.orderNo, deterministicOrderNo)),
			}, nil
		case recoveryStatusFailed:
			return &recoveryOrderingClaim{action: recoveryOrderingLegacyFailed, qualification: q}, nil
		case recoveryStatusIssued:
			// The conditional claim lost a race or did not match; retry once.
			continue
		default:
			return &recoveryOrderingClaim{
				action: recoveryOrderingConflict,
				err:    apperr.Conflict(fmt.Sprintf("seckill qualification status %q is not worker-processable", q.status)),
			}, nil
		}
	}
	return &recoveryOrderingClaim{action: recoveryOrderingConflict, err: apperr.Conflict("seckill qualification could not be claimed as ORDERING")}, nil
}

func recoveryOrderNotFound(err error) bool {
	if err == nil {
		return false
	}
	if apperr.IsCode(err, apperr.CodeNotFound) {
		return true
	}
	if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
		return true
	}
	return false
}

// recoveryCreateInvalidArgument is true only for the gRPC InvalidArgument code
// from the Order creation RPC. The Order contract guarantees it is emitted
// before any Inventory reservation or Order write.
func recoveryCreateInvalidArgument(err error) bool {
	if err == nil {
		return false
	}
	st, ok := status.FromError(err)
	return ok && st.Code() == codes.InvalidArgument
}

// lookupRecoveryOrder reads Order authority by the deterministic order number.
// Only a successful committed-primary NotFound returns found=false; every other
// read error is unresolved and must be treated as fail-closed by callers.
func (s *Service) lookupRecoveryOrder(ctx context.Context, orderNo string, userID int64) (*pb.Order, bool, error) {
	if s.orders == nil {
		return nil, false, apperr.Unavailable("seckill order client is not configured", errors.New("order client is nil"))
	}
	order, err := s.orders.GetOrder(ctx, &pb.GetOrderRequest{OrderNo: orderNo, UserId: userID})
	if err != nil {
		if recoveryOrderNotFound(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if order == nil {
		return nil, false, apperr.Internal("seckill order read returned no order", errors.New("empty order"))
	}
	if got := order.GetOrderNo(); got != "" && got != orderNo {
		return nil, false, apperr.Conflict(fmt.Sprintf("seckill order read for %q returned order %q", orderNo, got))
	}
	return order, true, nil
}

type recoveryOrderState int

const (
	recoveryOrderStatePending recoveryOrderState = iota
	recoveryOrderStateCancelled
	recoveryOrderStatePaidLike
	recoveryOrderStateUnknown
)

func recoveryClassifyOrder(order *pb.Order) recoveryOrderState {
	if order == nil {
		return recoveryOrderStateUnknown
	}
	switch strings.ToUpper(strings.TrimSpace(order.GetStatus())) {
	case "PENDING_PAYMENT":
		return recoveryOrderStatePending
	case "CANCELLED":
		return recoveryOrderStateCancelled
	case "PAID", "ALLOCATED", "SHIPPED", "COMPLETED", "REFUNDING", "PARTIALLY_REFUNDED", "REFUNDED", "CLOSED":
		return recoveryOrderStatePaidLike
	default:
		return recoveryOrderStateUnknown
	}
}

// recoveryPaymentNoForOrder reads the effective payment number best effort for
// a paid-like Order. A non-empty existing evidence value is never overwritten.
func (s *Service) recoveryPaymentNoForOrder(ctx context.Context, order *pb.Order, orderNo, existing string) string {
	if existing != "" {
		return existing
	}
	if order == nil {
		return ""
	}
	if paymentNo := strings.TrimSpace(order.GetSettlementPaymentNo()); paymentNo != "" {
		return paymentNo
	}
	if s.payment == nil {
		return ""
	}
	intents, err := s.payment.ListOrderIntents(ctx, &pb.ListOrderIntentsRequest{OrderNo: orderNo})
	if err != nil {
		s.log.Warn("read order payment intents for qualification recovery", "order_no", orderNo, "error", err)
		return ""
	}
	fallback := ""
	for _, intent := range intents.GetIntents() {
		if intent == nil || intent.GetNonEffective() || intent.GetPaymentNo() == "" {
			continue
		}
		if intentOrderNo := intent.GetOrderNo(); intentOrderNo != "" && intentOrderNo != orderNo {
			continue
		}
		if intent.GetStatus() == "SUCCEEDED" {
			return intent.GetPaymentNo()
		}
		if fallback == "" {
			fallback = intent.GetPaymentNo()
		}
	}
	return fallback
}

func (s *Service) persistOrderNoConditional(ctx context.Context, tokenHash string, userID int64, orderNo string, expectedVersion int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET order_no=?, version=version+1
		WHERE token_hash=? AND user_id=? AND status=? AND version=? AND order_no<>?`,
		orderNo, tokenHash, userID, recoveryStatusOrdering, expectedVersion, orderNo)
	if err != nil {
		return false, apperr.Internal("persist seckill qualification order number", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, apperr.Internal("read seckill qualification order number result", err)
	}
	return affected == 1, nil
}

func (s *Service) repairFailedToOrderingConditional(ctx context.Context, tokenHash string, userID int64, orderNo string, expectedVersion int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status=?, order_no=?, version=version+1
		WHERE token_hash=? AND user_id=? AND status=? AND version=?`,
		recoveryStatusOrdering, orderNo, tokenHash, userID, recoveryStatusFailed, expectedVersion)
	if err != nil {
		return false, apperr.Internal("repair seckill qualification FAILED to ORDERING", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, apperr.Internal("read seckill qualification repair result", err)
	}
	return affected == 1, nil
}

func (s *Service) failOrderingConditional(ctx context.Context, tokenHash string, userID int64, expectedVersion int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status=?, version=version+1
		WHERE token_hash=? AND user_id=? AND status=? AND order_no='' AND version=?`,
		recoveryStatusFailed, tokenHash, userID, recoveryStatusOrdering, expectedVersion)
	if err != nil {
		return false, apperr.Internal("mark seckill qualification failed", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, apperr.Internal("read seckill qualification failed result", err)
	}
	return affected == 1, nil
}

func (s *Service) markCancelledFromOrderConditional(ctx context.Context, tokenHash string, userID int64, orderNo string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status=?, order_no=?, version=version+1
		WHERE token_hash=? AND user_id=? AND order_no=? AND status IN (?,?)`,
		recoveryStatusCancelled, orderNo, tokenHash, userID, orderNo, recoveryStatusOrdering, recoveryStatusOrdered)
	if err != nil {
		return false, apperr.Internal("mark seckill qualification cancelled", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, apperr.Internal("read seckill qualification cancelled result", err)
	}
	return affected == 1, nil
}

func (s *Service) markOrderedFromOrderConditional(ctx context.Context, tokenHash string, userID int64, orderNo, paymentNo string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
		SET status=?, order_no=?, payment_no=CASE WHEN payment_no='' THEN ? ELSE payment_no END, version=version+1
		WHERE token_hash=? AND user_id=? AND status=? AND order_no=?`,
		recoveryStatusOrdered, orderNo, paymentNo, tokenHash, userID, recoveryStatusOrdering, orderNo)
	if err != nil {
		return false, apperr.Internal("mark seckill qualification ordered from order evidence", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, apperr.Internal("read seckill qualification ordered result", err)
	}
	return affected == 1, nil
}
