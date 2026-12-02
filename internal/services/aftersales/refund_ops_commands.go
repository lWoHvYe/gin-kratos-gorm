package aftersales

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
)

const refundOpsLease = 5 * time.Minute

// Prepare claims the task lease for an op and applies the "prepare" half of a
// re-arm/abandon command. It is idempotent by op_id.
func (s *Service) Prepare(ctx context.Context, req *pb.RefundTaskCommandRequest) (*pb.RefundTaskCommandReply, error) {
	return s.refundTaskCommand(ctx, req, "PREPARE")
}

// Commit releases the lease after Order committed its branch; it is idempotent.
func (s *Service) Commit(ctx context.Context, req *pb.RefundTaskCommandRequest) (*pb.RefundTaskCommandReply, error) {
	return s.refundTaskCommand(ctx, req, "COMMIT")
}

// Precheck is read-only and used by Order before starting the saga.
func (s *Service) Precheck(ctx context.Context, req *pb.RefundTaskPrecheckRequest) (*pb.RefundTaskCommandReply, error) {
	refundID := strings.TrimSpace(req.GetRefundId())
	if refundID == "" {
		return nil, apperr.Invalid("refund_id is required")
	}
	var status, owner string
	var lease sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT status, COALESCE(lease_owner,''), lease_until
		FROM after_sale_refund_tasks WHERE after_sale_no = ?`, refundID).Scan(&status, &owner, &lease)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("refund task not found")
	}
	if err != nil {
		return nil, apperr.Internal("load refund task", err)
	}
	out := &pb.RefundTaskCommandReply{RefundId: refundID, Status: status, LeaseOwner: owner}
	if lease.Valid {
		out.LeaseUntilUnix = lease.Time.Unix()
	}
	return out, nil
}

func (s *Service) refundTaskCommand(ctx context.Context, req *pb.RefundTaskCommandRequest, phase string) (*pb.RefundTaskCommandReply, error) {
	opID := strings.TrimSpace(req.GetOpId())
	refundID := strings.TrimSpace(req.GetRefundId())
	action := strings.TrimSpace(req.GetAction())
	if opID == "" || refundID == "" {
		return nil, apperr.Invalid("op_id and refund_id are required")
	}
	if action != "REARM" && action != "ABANDON" {
		return nil, apperr.Invalid("action must be REARM|ABANDON")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund task command", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Idempotency: a repeated phase returns the current task state. The same
	// op_id must not switch action.
	var existingAction string
	err = tx.QueryRowContext(ctx, `SELECT action FROM refund_ops_task_commands
		WHERE op_id = ? LIMIT 1`, opID).Scan(&existingAction)
	if err == nil {
		if existingAction != action {
			return nil, apperr.Conflict("REFUND_OPS_COMMAND_CONFLICT: op_id used for another action")
		}
		var phaseCount int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM refund_ops_task_commands
			WHERE op_id = ? AND branch = ?`, opID, phase).Scan(&phaseCount); err != nil {
			return nil, apperr.Internal("load refund task command phase", err)
		}
		if phaseCount > 0 {
			reply, qerr := loadRefundTaskReply(ctx, tx, refundID)
			if qerr != nil {
				return nil, qerr
			}
			reply.Applied = false
			return reply, tx.Commit()
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Internal("load refund task command", err)
	}

	var status, owner string
	var lease sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT status, COALESCE(lease_owner,''), lease_until
		FROM after_sale_refund_tasks WHERE after_sale_no = ? FOR UPDATE`, refundID).
		Scan(&status, &owner, &lease); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund task not found")
		}
		return nil, apperr.Internal("lock refund task", err)
	}
	now := time.Now().UTC()
	if phase == "PREPARE" {
		if status != taskPending && status != "PROCESSING" {
			return nil, apperr.Conflict("REFUND_OPS_TASK_STATE: task is " + status)
		}
		if lease.Valid && lease.Time.After(now) && owner != "" && owner != opID {
			return nil, apperr.Conflict("REFUND_OPS_TASK_LEASED: task has an active lease")
		}
		if action == "ABANDON" {
			if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
				SET status = ?, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
				WHERE after_sale_no = ? AND status IN (?, 'PROCESSING')`, taskFailed, refundID, taskPending); err != nil {
				return nil, apperr.Internal("abandon refund task", err)
			}
		} else {
			if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
				SET status = ?, attempts = 0, lease_owner = ?, lease_until = ?, updated_at = NOW(3)
				WHERE after_sale_no = ?`, taskPending, opID, now.Add(refundOpsLease), refundID); err != nil {
				return nil, apperr.Internal("prepare refund task rearm", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_ops_task_commands
			(op_id, refund_id, action, branch) VALUES (?,?,?,?)`, opID, refundID, action, phase); err != nil {
			return nil, apperr.Internal("record refund task command", err)
		}
	} else { // COMMIT
		if action == "REARM" {
			if owner != opID {
				return nil, apperr.Conflict("REFUND_OPS_TASK_FENCING: lease is not owned by op_id")
			}
			if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
				SET lease_owner = '', lease_until = NULL, updated_at = NOW(3)
				WHERE after_sale_no = ? AND lease_owner = ?`, refundID, opID); err != nil {
				return nil, apperr.Internal("commit refund task rearm", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_ops_task_commands
			(op_id, refund_id, action, branch) VALUES (?,?,?,?)`, opID, refundID, action, phase); err != nil {
			return nil, apperr.Internal("record refund task command", err)
		}
	}
	reply, err := loadRefundTaskReply(ctx, tx, refundID)
	if err != nil {
		return nil, err
	}
	reply.Applied = true
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund task command", err)
	}
	return reply, nil
}

func loadRefundTaskReply(ctx context.Context, tx *sql.Tx, refundID string) (*pb.RefundTaskCommandReply, error) {
	var status, owner string
	var lease sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT status, COALESCE(lease_owner,''), lease_until
		FROM after_sale_refund_tasks WHERE after_sale_no = ?`, refundID).Scan(&status, &owner, &lease); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund task not found")
		}
		return nil, apperr.Internal("load refund task", err)
	}
	out := &pb.RefundTaskCommandReply{RefundId: refundID, Status: status, LeaseOwner: owner}
	if lease.Valid {
		out.LeaseUntilUnix = lease.Time.Unix()
	}
	return out, nil
}
