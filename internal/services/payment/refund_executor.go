package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/outbox"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

const topicRefundExecuted = "shop.refund.executed.v1"

// RefundCaseCommand is the Order→Payment executor command (SPEC-0016).
type RefundCaseCommand struct {
	CaseID      string
	OrderNo     string
	CommandID   string
	Reason      string
	Allocations []RefundCaseAllocation
}

type RefundCaseAllocation struct {
	PaymentNo  string
	AmountCent int64
}

// ExecuteRefundCase executes all allocations in one Payment transaction. It is
// all-or-none and idempotent by (case_id, command_id); it never touches the
// Order case lifecycle.
func (s *Service) ExecuteRefundCase(ctx context.Context, cmd RefundCaseCommand) error {
	if strings.TrimSpace(cmd.CaseID) == "" || strings.TrimSpace(cmd.OrderNo) == "" || strings.TrimSpace(cmd.CommandID) == "" {
		return apperr.Invalid("case_id, order_no and command_id are required")
	}
	if len(cmd.Allocations) == 0 {
		return apperr.Invalid("allocations are required")
	}
	var total int64
	for _, a := range cmd.Allocations {
		if strings.TrimSpace(a.PaymentNo) == "" || a.AmountCent <= 0 {
			return apperr.Invalid("allocation requires payment_no and positive amount")
		}
		total += a.AmountCent
	}
	r := newRepo(s.db)
	now := s.now()
	refundNos := make([]string, 0, len(cmd.Allocations))
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var state string
		err := tx.QueryRowContext(ctx, `SELECT state FROM payment_refund_executions
			WHERE case_id = ? AND command_id = ?`, cmd.CaseID, cmd.CommandID).Scan(&state)
		if err == nil {
			if state == "SUCCEEDED" {
				return nil
			}
			return apperr.Conflict("REFUND_EXECUTION_NOT_RETRYABLE: " + state)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return apperr.Internal("load refund execution", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO payment_refund_executions
			(execution_id, case_id, command_id, state, attempts) VALUES (?,?,?,?,1)`,
			id.New("RFX"), cmd.CaseID, cmd.CommandID, "PENDING"); err != nil {
			return apperr.Internal("create refund execution", err)
		}
		for _, a := range cmd.Allocations {
			in, err := r.intentByNo(ctx, tx, a.PaymentNo, true)
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.NotFound("payment intent not found: " + a.PaymentNo)
			}
			if err != nil {
				return err
			}
			if in.Status != statusSucceeded && in.Status != statusPartiallyRefunded {
				return apperr.Failed(fmt.Sprintf("payment intent %s is %s; only captured payments can be refunded", a.PaymentNo, in.Status))
			}
			captured := capturedCent(in)
			if in.RefundedCent+a.AmountCent > captured {
				return apperr.Invalid("%s", fmt.Sprintf("refund amount %d exceeds remaining %d for %s", a.AmountCent, captured-in.RefundedCent, a.PaymentNo))
			}
			refundNo := id.New("RFD")
			if _, err := tx.ExecContext(ctx, `INSERT INTO payment_refunds
				(refund_no, case_id, command_id, payment_no, amount_cent)
				VALUES (?,?,?,?,?)`, refundNo, cmd.CaseID, cmd.CommandID, a.PaymentNo, a.AmountCent); err != nil {
				return apperr.Internal("insert payment refund fact", err)
			}
			refundNos = append(refundNos, refundNo)
			totalRefunded := in.RefundedCent + a.AmountCent
			if err := r.updateIntentRefund(ctx, tx, a.PaymentNo, totalRefunded,
				refundedIntentStatus(totalRefunded, captured), now); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE payment_refund_executions
			SET state = 'SUCCEEDED', updated_at = NOW(3) WHERE case_id = ? AND command_id = ?`,
			cmd.CaseID, cmd.CommandID); err != nil {
			return apperr.Internal("complete refund execution", err)
		}
		payload, err := json.Marshal(events.RefundCaseEvent{
			CaseID: cmd.CaseID, OrderNo: cmd.OrderNo, CommandID: cmd.CommandID, State: "SUCCEEDED",
			RefundNos: refundNos,
		})
		if err != nil {
			return apperr.Internal("encode refund executed", err)
		}
		return outbox.Append(ctx, tx, outbox.Event{
			Topic: topicRefundExecuted, AggregateType: "refund_case", AggregateID: cmd.CaseID,
			EventType: "refund.executed", Payload: payload,
		})
	})
	if err != nil && terminalRefundError(err) {
		_ = s.recordRefundFailure(ctx, cmd, err)
	}
	return err
}

func terminalRefundError(err error) bool {
	return apperr.IsCode(err, apperr.CodeInvalidArgument) ||
		apperr.IsCode(err, apperr.CodeNotFound) ||
		apperr.IsCode(err, apperr.CodeFailedPrecondition)
}

func (s *Service) recordRefundFailure(ctx context.Context, cmd RefundCaseCommand, cause error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO payment_refund_executions
		(execution_id, case_id, command_id, state, attempts, last_error)
		VALUES (?,?,?,?,1,?)
		ON DUPLICATE KEY UPDATE state='FAILED_PERMANENT', last_error=VALUES(last_error), updated_at=NOW(3)`,
		id.New("RFX"), cmd.CaseID, cmd.CommandID, "FAILED_PERMANENT", cause.Error()); err != nil {
		return err
	}
	payload, err := json.Marshal(events.RefundCaseEvent{CaseID: cmd.CaseID, OrderNo: cmd.OrderNo,
		CommandID: cmd.CommandID, State: "FAILED_PERMANENT", Reason: cause.Error()})
	if err != nil {
		return err
	}
	if err := outbox.Append(ctx, tx, outbox.Event{
		Topic: "shop.refund.failed.v1", AggregateType: "refund_case", AggregateID: cmd.CaseID,
		EventType: "refund.failed", Payload: payload,
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// GetRefundExecutions is the read-only fact surface for Order's UNKNOWN
// reconcile. It returns execution state plus the refund_nos already committed.
func (s *Service) GetRefundExecutions(ctx context.Context, req *pb.GetRefundExecutionsRequest) (*pb.RefundExecutionList, error) {
	caseID := strings.TrimSpace(req.GetCaseId())
	if caseID == "" {
		return nil, apperr.Invalid("case_id is required")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT execution_id, command_id, state, attempts, last_error
		FROM payment_refund_executions WHERE case_id = ? ORDER BY created_at`, caseID)
	if err != nil {
		return nil, apperr.Internal("load refund executions", err)
	}
	defer func() { _ = rows.Close() }()
	out := &pb.RefundExecutionList{}
	for rows.Next() {
		e := &pb.RefundExecution{CaseId: caseID}
		if err := rows.Scan(&e.ExecutionId, &e.CommandId, &e.State, &e.Attempts, &e.LastError); err != nil {
			return nil, apperr.Internal("scan refund execution", err)
		}
		nos, err := s.executionRefundNos(ctx, caseID, e.CommandId)
		if err != nil {
			return nil, err
		}
		e.RefundNos = nos
		out.Executions = append(out.Executions, e)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate refund executions", err)
	}
	return out, nil
}

func (s *Service) executionRefundNos(ctx context.Context, caseID, commandID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT refund_no FROM payment_refunds
		WHERE case_id = ? AND command_id = ? ORDER BY refund_no`, caseID, commandID)
	if err != nil {
		return nil, apperr.Internal("load refund execution refunds", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var no string
		if err := rows.Scan(&no); err != nil {
			return nil, apperr.Internal("scan execution refund", err)
		}
		out = append(out, no)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate execution refunds", err)
	}
	return out, nil
}
