package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/platform/outbox"
)

const (
	topicRefundExecute     = "shop.refund.execute.v1"
	topicRefundCaseUpdated = "shop.refund.case_updated.v1"
	eventRefundExecute     = "refund.execute"
	eventRefundExecuted    = "refund.executed"
)

type refundExecuteItem struct {
	RefundID   string `json:"refund_id"`
	GroupNo    string `json:"group_no,omitempty"`
	AmountCent int64  `json:"amount_cent"`
}

type refundExecuteAllocation struct {
	PaymentNo  string `json:"payment_no"`
	AmountCent int64  `json:"amount_cent"`
}

type refundExecutePayload struct {
	CaseID      string                    `json:"case_id"`
	OrderNo     string                    `json:"order_no"`
	CommandID   string                    `json:"command_id"`
	AmountCent  int64                     `json:"amount_cent"`
	Items       []refundExecuteItem       `json:"items"`
	Allocations []refundExecuteAllocation `json:"allocations"`
}

// ExecuteRefundCase moves one leaf case ADMITTED→EXECUTING and appends the
// refund.execute outbox event in the same transaction. It is idempotent by
// case_id/command_id: a replay returns the existing command/state.
func (s *Service) ExecuteRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund execute", err)
	}
	defer func() { _ = tx.Rollback() }()
	c, err := loadRefundCaseTx(ctx, tx, caseID, true)
	if err != nil {
		return nil, err
	}
	if c.State == refundCaseExecuting && c.CommandID != "" {
		if err := tx.Commit(); err != nil {
			return nil, apperr.Internal("commit refund execute replay", err)
		}
		return c, nil
	}
	if c.State != refundCaseAdmitted {
		return nil, apperr.Conflict("REFUND_CASE_STATE: only ADMITTED cases can execute")
	}
	// TCC parent gate: no child may execute while any sibling is still in
	// REQUESTED/REVIEW_REQUIRED/PENDING_ADMISSION (AC-65 all-admission-first).
	if c.ParentCaseID != "" {
		var blocked int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM refund_cases
			WHERE parent_case_id = ? AND state IN (?,?,?)`,
			c.ParentCaseID, refundCaseRequested, refundCaseReviewRequired, refundCasePendingAdmission).Scan(&blocked); err != nil {
			return nil, apperr.Internal("load tcc batch gate", err)
		}
		if blocked > 0 {
			return nil, apperr.Conflict("TCC_BATCH_NOT_READY: all child cases must be admitted before execution")
		}
	}
	items, err := loadRefundItems(ctx, tx, caseID)
	if err != nil {
		return nil, err
	}
	allocs, err := loadRefundAllocations(ctx, tx, caseID)
	if err != nil {
		return nil, err
	}
	if c.AmountCent > 0 && len(allocs) == 0 {
		return nil, apperr.Conflict("REFUND_CASE_NO_ALLOCATION: positive case has no allocation")
	}
	commandID := "rfc:" + caseID
	c.CommandID = commandID
	if err := c.Transition(refundCaseExecuting, "Execute"); err != nil {
		return nil, apperr.Conflict(err.Error())
	}
	res, err := tx.ExecContext(ctx, `UPDATE refund_cases
		SET state = ?, command_id = ?, version = ?, updated_at = NOW(3)
		WHERE case_id = ? AND version = ?`, c.State, commandID, c.Version, caseID, c.Version-1)
	if err != nil {
		return nil, apperr.Internal("update refund execute", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, apperr.Conflict("REFUND_CASE_CAS: concurrent execute")
	}
	payload, err := json.Marshal(refundExecutePayload{
		CaseID: caseID, OrderNo: c.OrderNo, CommandID: commandID, AmountCent: c.AmountCent,
		Items: items, Allocations: allocs,
	})
	if err != nil {
		return nil, apperr.Internal("encode refund execute", err)
	}
	if err := outbox.Append(ctx, tx, outbox.Event{
		Topic: topicRefundExecute, AggregateType: "refund_case", AggregateID: caseID,
		EventType: eventRefundExecute, Payload: payload,
	}); err != nil {
		return nil, apperr.Internal("append refund execute", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund execute", err)
	}
	return c, nil
}

func loadRefundItems(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, caseID string) ([]refundExecuteItem, error) {
	rows, err := q.QueryContext(ctx, `SELECT refund_id, group_no, amount_cent FROM refund_items WHERE case_id = ? ORDER BY item_id`, caseID)
	if err != nil {
		return nil, apperr.Internal("load refund items", err)
	}
	defer func() { _ = rows.Close() }()
	var out []refundExecuteItem
	for rows.Next() {
		var it refundExecuteItem
		if err := rows.Scan(&it.RefundID, &it.GroupNo, &it.AmountCent); err != nil {
			return nil, apperr.Internal("scan refund item", err)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func loadRefundAllocations(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, caseID string) ([]refundExecuteAllocation, error) {
	rows, err := q.QueryContext(ctx, `SELECT payment_no, amount_cent FROM refund_allocations WHERE case_id = ? ORDER BY payment_no`, caseID)
	if err != nil {
		return nil, apperr.Internal("load refund allocations", err)
	}
	defer func() { _ = rows.Close() }()
	var out []refundExecuteAllocation
	for rows.Next() {
		var a refundExecuteAllocation
		if err := rows.Scan(&a.PaymentNo, &a.AmountCent); err != nil {
			return nil, apperr.Internal("scan refund allocation", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// RefundCaseExecuted applies the Payment executor result. success=Succeeded;
// terminal=true marks FAILED_PERMANENT; otherwise UNKNOWN (reconcile pending).
func (s *Service) RefundCaseExecuted(ctx context.Context, caseID, commandID string, success, terminal bool, refundNos ...string) (*RefundCase, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund result", err)
	}
	defer func() { _ = tx.Rollback() }()
	c, err := loadRefundCaseTx(ctx, tx, caseID, true)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(commandID) == "" || c.CommandID != commandID {
		return nil, apperr.Conflict("REFUND_CASE_COMMAND: command_id does not match")
	}
	var target, command string
	switch {
	case success:
		target, command = refundCaseSucceeded, "Executed"
	case terminal:
		target, command = refundCaseFailed, "MarkFailed"
	default:
		target, command = refundCaseUnknown, "MarkUnknown"
	}
	if c.State == target {
		// Idempotent replay: a prior result commit may have succeeded while a
		// downstream projection failed. Return the durable case so the consumer
		// can converge projection/ledger without a duplicate transition/outbox.
		return c, nil
	}
	if err := c.Transition(target, command); err != nil {
		return nil, apperr.Conflict(err.Error())
	}
	res, err := tx.ExecContext(ctx, `UPDATE refund_cases SET state = ?, version = ?, updated_at = NOW(3)
		WHERE case_id = ? AND version = ?`, c.State, c.Version, caseID, c.Version-1)
	if err != nil {
		return nil, apperr.Internal("update refund result", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, apperr.Conflict("REFUND_CASE_CAS: concurrent result")
	}
	itemState := "FAILED"
	allocState := "FAILED"
	if success {
		itemState, allocState = "SUCCEEDED", "SUCCEEDED"
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_items SET state = ? WHERE case_id = ?`, itemState, caseID); err != nil {
		return nil, apperr.Internal("update refund items", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_allocations SET state = ? WHERE case_id = ?`, allocState, caseID); err != nil {
		return nil, apperr.Internal("update refund allocations", err)
	}
	if terminal && c.Kind == refundKindTCCGroup {
		if err := s.applyTccChildCaseTx(ctx, tx, c, success); err != nil {
			return nil, err
		}
	}
	if terminal {
		payload, err := json.Marshal(events.RefundCaseEvent{
			CaseID: caseID, OrderNo: c.OrderNo, CommandID: commandID, State: c.State, RefundNos: refundNos, Kind: c.Kind,
		})
		if err != nil {
			return nil, apperr.Internal("encode refund case updated", err)
		}
		if err := outbox.Append(ctx, tx, outbox.Event{
			Topic: topicRefundCaseUpdated, AggregateType: "refund_case", AggregateID: caseID,
			EventType: "refund.case_updated", Payload: payload,
		}); err != nil {
			return nil, apperr.Internal("append refund case updated", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund result", err)
	}
	return c, nil
}

// MarkRefundUnknown is used by the reconcile worker when the executor result is
// not observable; it never marks success.
func (s *Service) MarkRefundUnknown(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCaseUnknown, "MarkUnknown", nil)
}

var _ = errors.Is
