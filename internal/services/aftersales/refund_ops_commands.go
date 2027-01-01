package aftersales

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/refundops"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// Precheck is read-only and used by Order before starting the saga.
func (s *Service) Precheck(ctx context.Context, req *pb.RefundTaskPrecheckRequest) (*pb.RefundTaskCommandReply, error) {
	refundID := strings.TrimSpace(req.GetRefundId())
	if refundID == "" {
		return nil, apperr.Invalid("refund_id is required")
	}
	var status, owner, amountState, afterStatus string
	var effective int64
	var lease sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT t.status, COALESCE(t.lease_owner,''), t.lease_until,
		COALESCE(a.amount_state,''), COALESCE(a.status,''), COALESCE(a.effective_amount_cent,0)
		FROM after_sale_refund_tasks t
		LEFT JOIN after_sales a ON a.after_sale_no = t.after_sale_no
		WHERE t.after_sale_no = ?`, refundID).Scan(&status, &owner, &lease, &amountState, &afterStatus, &effective)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("refund task not found")
	}
	if err != nil {
		return nil, apperr.Internal("load refund task", err)
	}
	out := &pb.RefundTaskCommandReply{RefundId: refundID, Status: status, LeaseOwner: owner,
		AmountState: amountState, AfterSaleStatus: afterStatus, EffectiveAmountCent: effective}
	if lease.Valid {
		out.LeaseUntilUnix = lease.Time.Unix()
	}
	return out, nil
}

func loadRefundTaskReply(ctx context.Context, tx *sql.Tx, refundID string) (*pb.RefundTaskCommandReply, error) {
	var status, owner, amountState, afterStatus string
	var effective int64
	var lease sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT t.status, COALESCE(t.lease_owner,''), t.lease_until,
		COALESCE(a.amount_state,''), COALESCE(a.status,''), COALESCE(a.effective_amount_cent,0)
		FROM after_sale_refund_tasks t
		LEFT JOIN after_sales a ON a.after_sale_no = t.after_sale_no
		WHERE t.after_sale_no = ?`, refundID).Scan(&status, &owner, &lease, &amountState, &afterStatus, &effective); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund task not found")
		}
		return nil, apperr.Internal("load refund task", err)
	}
	out := &pb.RefundTaskCommandReply{RefundId: refundID, Status: status, LeaseOwner: owner,
		AmountState: amountState, AfterSaleStatus: afterStatus, EffectiveAmountCent: effective}
	if lease.Valid {
		out.LeaseUntilUnix = lease.Time.Unix()
	}
	return out, nil
}

// ApplyCommand is the durable-command replacement for the DTM AfterSales
// branch (ADR-0015 §11.2). The signed token proves that Order committed its
// authoritative APPLY; AfterSales only changes its own task row and appends
// the (op_id, APPLY) idempotency command.
func (s *Service) ApplyCommand(ctx context.Context, req *pb.RefundTaskApplyCommandRequest) (*pb.RefundTaskCommandReply, error) {
	claims, err := refundops.Verify(s.refundOpsSecret, s.refundOpsSecretPrev, req.GetToken(), time.Now())
	if err != nil {
		return nil, apperr.Unauthenticated("REFUND_OPS_TOKEN: " + err.Error())
	}
	if claims.OpID != strings.TrimSpace(req.GetOpId()) ||
		claims.RefundID != strings.TrimSpace(req.GetRefundId()) ||
		claims.Action != strings.TrimSpace(req.GetAction()) ||
		claims.Branch != "APPLY" {
		return nil, apperr.Forbidden("REFUND_OPS_TOKEN: claims do not match the command")
	}
	return s.applyRefundTaskCommand(ctx, strings.TrimSpace(req.GetOpId()), strings.TrimSpace(req.GetRefundId()), strings.TrimSpace(req.GetAction()))
}

func (s *Service) applyRefundTaskCommand(ctx context.Context, opID, refundID, action string) (*pb.RefundTaskCommandReply, error) {
	if opID == "" || refundID == "" {
		return nil, apperr.Invalid("op_id and refund_id are required")
	}
	if action != "REARM" && action != "ABANDON" && action != "REPLAY" {
		return nil, apperr.Invalid("action must be REARM|ABANDON|REPLAY")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund task apply", err)
	}
	defer func() { _ = tx.Rollback() }()

	var existingAction, existingRefund string
	err = tx.QueryRowContext(ctx, `SELECT action, refund_id FROM refund_ops_task_commands WHERE op_id = ? AND branch = 'APPLY' LIMIT 1`, opID).Scan(&existingAction, &existingRefund)
	if err == nil {
		if existingAction != action || existingRefund != refundID {
			return nil, apperr.Conflict("REFUND_OPS_COMMAND_CONFLICT: op_id used for another command")
		}
		reply, qerr := loadRefundTaskReply(ctx, tx, refundID)
		if qerr != nil {
			return nil, qerr
		}
		reply.Applied = false
		return reply, tx.Commit()
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Internal("load refund task apply", err)
	}

	var status, leaseOwner string
	var lease sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT status, COALESCE(lease_owner,''), lease_until
		FROM after_sale_refund_tasks WHERE after_sale_no = ? FOR UPDATE`, refundID).
		Scan(&status, &leaseOwner, &lease); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund task not found")
		}
		return nil, apperr.Internal("lock refund task", err)
	}
	now := time.Now().UTC()
	if action == "REPLAY" {
		if status != taskFailed {
			return nil, apperr.Conflict("REFUND_OPS_TASK_STATE: REPLAY requires FAILED_PERMANENT, task is " + status)
		}
		if lease.Valid && lease.Time.After(now) {
			return nil, apperr.Conflict("REFUND_OPS_TASK_LEASED: task has an active lease")
		}
		var orderNo, amountState, afterStatus string
		var effective int64
		if err := tx.QueryRowContext(ctx, `SELECT order_no, effective_amount_cent, amount_state, status
			FROM after_sales WHERE after_sale_no = ? FOR UPDATE`, refundID).
			Scan(&orderNo, &effective, &amountState, &afterStatus); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, apperr.Conflict("REFUND_OPS_REPLAY: after-sale not found")
			}
			return nil, apperr.Internal("load replay after-sale", err)
		}
		if amountState != amountReleased || effective <= 0 || afterStatus != statusRefunding {
			return nil, apperr.Conflict("REFUND_OPS_REPLAY: only automatic RELEASED/REFUNDING after-sales can replay")
		}
		var ledger amountLedger
		if err := tx.QueryRowContext(ctx, `SELECT order_no, captured_cent, consumed_cent, source, version
			FROM after_sale_amount_ledger WHERE order_no = ? FOR UPDATE`, orderNo).
			Scan(&ledger.orderNo, &ledger.captured, &ledger.consumed, &ledger.source, &ledger.version); err != nil {
			return nil, apperr.Internal("lock replay ledger", err)
		}
		if err := reserveAmountTx(ctx, tx, &ledger, effective); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sales
			SET amount_state = ?, version = version + 1 WHERE after_sale_no = ? AND amount_state = ?`,
			amountConsumed, refundID, amountReleased); err != nil {
			return nil, apperr.Internal("restore replay amount state", err)
		}
		res, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET status = ?, attempts = 0, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
			WHERE after_sale_no = ? AND status = ?`, taskPending, refundID, taskFailed)
		if err != nil {
			return nil, apperr.Internal("replay refund task", err)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return nil, apperr.Conflict("REFUND_OPS_TASK_STATE: replay lost the task CAS")
		}
	} else {
		if status != taskPending && status != "PROCESSING" {
			return nil, apperr.Conflict("REFUND_OPS_TASK_STATE: task is " + status)
		}
		if lease.Valid && lease.Time.After(now) {
			return nil, apperr.Conflict("REFUND_OPS_TASK_LEASED: task has an active lease")
		}
		_ = leaseOwner
	}
	if action == "REPLAY" {
		// handled above
	} else if action == "ABANDON" {
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET status = ?, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
			WHERE after_sale_no = ? AND status IN (?, 'PROCESSING')`, taskFailed, refundID, taskPending); err != nil {
			return nil, apperr.Internal("abandon refund task", err)
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET status = ?, attempts = 0, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
			WHERE after_sale_no = ? AND status IN (?, 'PROCESSING')`, taskPending, refundID, taskPending); err != nil {
			return nil, apperr.Internal("rearm refund task", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_ops_task_commands
		(op_id, refund_id, action, branch) VALUES (?,?,?, 'APPLY')`, opID, refundID, action); err != nil {
		return nil, apperr.Internal("record refund task apply", err)
	}
	reply, err := loadRefundTaskReply(ctx, tx, refundID)
	if err != nil {
		return nil, err
	}
	reply.Applied = true
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund task apply", err)
	}
	return reply, nil
}
