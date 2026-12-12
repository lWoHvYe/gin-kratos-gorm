package payment

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
)

// GetSettlementTask is the read-only Admin view used to obtain the task
// version before a manual replay (ADR-0032). It never mutates state.
func (s *Service) GetSettlementTask(ctx context.Context, req *pb.GetSettlementTaskRequest) (*pb.SettlementTask, error) {
	paymentNo := strings.TrimSpace(req.GetPaymentNo())
	if paymentNo == "" {
		return nil, apperr.Invalid("payment_no is required")
	}
	return s.loadSettlementTask(ctx, paymentNo)
}

// ReplaySettlementTask resets only FAILED_PERMANENT to PENDING with a
// payment_no+state+version CAS. It never auto-retries, refunds or changes the
// order; the existing worker/TCC path decides what happens next.
func (s *Service) ReplaySettlementTask(ctx context.Context, req *pb.ReplaySettlementTaskRequest) (*pb.SettlementTask, error) {
	paymentNo := strings.TrimSpace(req.GetPaymentNo())
	operator := strings.TrimSpace(req.GetOperator())
	reason := strings.TrimSpace(req.GetReason())
	ticket := strings.TrimSpace(req.GetTicket())
	if paymentNo == "" || req.GetExpectedVersion() <= 0 || operator == "" || reason == "" || ticket == "" {
		return nil, apperr.Invalid("payment_no, expected_version, operator, reason and ticket are required")
	}
	if len(reason) > 512 || len(ticket) > 512 || len(operator) > 128 {
		return nil, apperr.Invalid("operator/reason/ticket too long")
	}
	res, err := s.db.ExecContext(ctx, `UPDATE payment_settlement_tasks
		SET state = ?, attempts = 0, lease_owner = '', lease_until = NULL,
		    last_error = LEFT(CONCAT('manual_replay operator=', ?, ' ticket=', ?, ' reason=', ?,
		        ' previous=', last_error), 1024),
		    version = version + 1, updated_at = NOW(3)
		WHERE payment_no = ? AND state = ? AND version = ?`,
		settlementPending, operator, ticket, reason, paymentNo, settlementFailed, req.GetExpectedVersion())
	if err != nil {
		return nil, apperr.Internal("replay settlement task", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		current, loadErr := s.loadSettlementTask(ctx, paymentNo)
		if apperr.IsCode(loadErr, apperr.CodeNotFound) {
			return nil, apperr.NotFound("settlement task not found")
		}
		if loadErr != nil {
			return nil, loadErr
		}
		return nil, apperr.Conflict("settlement task state or version changed").
			WithDetails(map[string]any{"state": current.GetState(), "version": current.GetVersion()})
	}
	s.log.Info("settlement task replayed",
		"payment_no", paymentNo, "operator", operator, "ticket", ticket, "reason", reason,
		"expected_version", req.GetExpectedVersion())
	return s.loadSettlementTask(ctx, paymentNo)
}

func (s *Service) loadSettlementTask(ctx context.Context, paymentNo string) (*pb.SettlementTask, error) {
	var (
		orderNo, state, lastError string
		attempts                  int32
		version                   int64
		createdAt                 sql.NullTime
	)
	err := s.db.QueryRowContext(ctx, `SELECT order_no, state, attempts, version, created_at, last_error
		FROM payment_settlement_tasks WHERE payment_no = ?`, paymentNo).
		Scan(&orderNo, &state, &attempts, &version, &createdAt, &lastError)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("settlement task not found")
	}
	if err != nil {
		return nil, apperr.Internal("load settlement task", err)
	}
	out := &pb.SettlementTask{
		PaymentNo: paymentNo, OrderNo: orderNo, State: state, Attempts: attempts,
		Version: version, LastError: lastError,
	}
	if createdAt.Valid {
		out.CreatedAtUnix = createdAt.Time.Unix()
	}
	return out, nil
}
