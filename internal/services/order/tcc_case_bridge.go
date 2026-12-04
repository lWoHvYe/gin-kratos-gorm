package order

import (
	"context"
	"database/sql"

	"gin-kratos-gorm/internal/platform/apperr"
)

// applyTccChildCaseTx projects a TCC child case result onto the legacy
// refund_applications/refund_batches ledger and aggregates the authoritative
// TCC parent case (OPEN -> DONE/PARTIAL/FAILED).
func (s *Service) applyTccChildCaseTx(ctx context.Context, tx *sql.Tx, c *RefundCase, success bool) error {
	if c.Kind != refundKindTCCGroup || c.ParentCaseID == "" {
		return nil
	}
	locked, err := findOrderForUpdate(ctx, tx, c.OrderNo)
	if err != nil {
		return err
	}
	if locked == nil {
		return apperr.NotFound("order not found for tcc case bridge")
	}
	batch, err := findActiveTccBatch(ctx, tx, c.OrderNo, c.PaymentNo)
	if err != nil {
		return err
	}
	if success {
		if _, err := s.settleTccRefundFactTx(ctx, tx, c.OrderNo, c.RefundID, c.AmountCent); err != nil {
			return err
		}
		if _, err := s.markTccApplicationDoneTx(ctx, tx, c.RefundID); err != nil {
			return err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE refund_applications
			SET state = ?, last_error = ?, version = version + 1, updated_at = NOW(3)
			WHERE refund_id = ? AND state IN (?, ?)`,
			"FAILED_PERMANENT", "TCC child refund failed", c.RefundID,
			refundApplicationPending, refundApplicationProcessing); err != nil {
			return apperr.Internal("mark tcc application failed", err)
		}
		if batch != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE refund_batches
				SET state = ?, version = version + 1, updated_at = NOW(3)
				WHERE batch_id = ? AND state = ?`, refundBatchManualHold, batch.BatchID, refundBatchPaying); err != nil {
				return apperr.Internal("park tcc batch after child failure", err)
			}
		}
	}
	if batch != nil {
		if _, err := s.convergeTccBatchTx(ctx, tx, batch); err != nil {
			return err
		}
		if err := s.projectTccReconcileOrderTx(ctx, tx, locked, batch); err != nil {
			return err
		}
	}
	return s.recomputeTccParentTx(ctx, tx, c.ParentCaseID)
}

func (s *Service) recomputeTccParentTx(ctx context.Context, tx *sql.Tx, parentCaseID string) error {
	rows, err := tx.QueryContext(ctx, `SELECT state FROM refund_cases WHERE parent_case_id = ?`, parentCaseID)
	if err != nil {
		return apperr.Internal("load tcc child states", err)
	}
	defer func() { _ = rows.Close() }()
	var children, open, succeeded, failed int
	for rows.Next() {
		var state string
		if err := rows.Scan(&state); err != nil {
			return apperr.Internal("scan tcc child state", err)
		}
		children++
		switch state {
		case refundCaseSucceeded, refundCaseDoneZero:
			succeeded++
		case refundCaseFailed, refundCaseCancelled:
			failed++
		default:
			open++
		}
	}
	if err := rows.Err(); err != nil {
		return apperr.Internal("iterate tcc child states", err)
	}
	if children == 0 {
		return nil
	}
	next := refundCaseOpen
	switch {
	case open > 0:
		next = refundCaseOpen
	case succeeded == children:
		next = refundCaseDone
	case failed == children:
		next = refundCaseFailedParent
	default:
		next = refundCasePartial
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_cases
		SET state = ?, version = version + 1, updated_at = NOW(3)
		WHERE case_id = ? AND state IN (?, ?, ?)`,
		next, parentCaseID, refundCaseOpen, refundCasePartial, refundCaseFailedParent); err != nil {
		return apperr.Internal("update tcc parent case", err)
	}
	return nil
}
