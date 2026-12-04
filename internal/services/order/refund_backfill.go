package order

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
)

// RefundBackfillReport is the dry-run/apply result for the legacy order ledger.
type RefundBackfillReport struct {
	Applications int      `json:"applications"`
	Batches      int      `json:"batches"`
	Cases        int      `json:"cases"`
	Mismatches   []string `json:"mismatches,omitempty"`
}

// BackfillRefundLedger copies old refund_applications/refund_batches into the
// unified refund_cases aggregate. It is idempotent and never changes old rows.
// Historical Payment "refunds" rows stay as Payment-owned history; they are not
// execution commands and are not rewritten into payment_refunds.
func BackfillRefundLedger(ctx context.Context, db *sql.DB, dryRun bool) (RefundBackfillReport, error) {
	var rep RefundBackfillReport
	batches, err := db.QueryContext(ctx, `SELECT batch_id, order_no, payment_no, state FROM refund_batches`)
	if err != nil {
		return rep, apperr.Internal("load old refund batches", err)
	}
	defer func() { _ = batches.Close() }()
	type oldBatch struct{ id, orderNo, paymentNo, state string }
	var bs []oldBatch
	for batches.Next() {
		var b oldBatch
		if err := batches.Scan(&b.id, &b.orderNo, &b.paymentNo, &b.state); err != nil {
			return rep, apperr.Internal("scan old batch", err)
		}
		bs = append(bs, b)
	}
	rep.Batches = len(bs)
	apps, err := db.QueryContext(ctx, `SELECT refund_id, batch_id, source, order_no, group_no, amount_cent, state, admission_result
		FROM refund_applications ORDER BY refund_id`)
	if err != nil {
		return rep, apperr.Internal("load old refund applications", err)
	}
	defer func() { _ = apps.Close() }()
	type oldApp struct {
		refundID, batchID, source, orderNo, groupNo, state, admission string
		amount                                                        int64
	}
	var as []oldApp
	for apps.Next() {
		var a oldApp
		var batch, group sql.NullString
		if err := apps.Scan(&a.refundID, &batch, &a.source, &a.orderNo, &group, &a.amount, &a.state, &a.admission); err != nil {
			return rep, apperr.Internal("scan old application", err)
		}
		a.batchID, a.groupNo = batch.String, group.String
		as = append(as, a)
	}
	rep.Applications = len(as)
	if dryRun {
		rep.Cases = len(as) + len(bs)
		return rep, nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return rep, apperr.Internal("begin refund backfill", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, b := range bs {
		state := refundCaseOpen
		switch b.state {
		case refundBatchDone:
			state = refundCaseDone
		case refundBatchFailedPermanent, refundBatchFailedPre:
			state = refundCaseFailedParent
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_cases
			(case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version)
			VALUES (?,?,?,?,?,?,0,?,1)
			ON DUPLICATE KEY UPDATE case_id=case_id`, b.id, b.id, "", refundKindTCCBatch, b.orderNo, "tcc", state); err != nil {
			return rep, apperr.Internal("insert backfill batch case", err)
		}
	}
	for _, a := range as {
		kind := refundKindAfterSale
		switch a.source {
		case "tcc":
			kind = refundKindTCCGroup
		case "system_zero":
			kind = refundKindZero
		case "system_shortage":
			kind = refundKindShortage
		case "payment":
			kind = refundKindCorrection
		case "legacy_expired":
			kind = refundKindLegacy
		}
		state := refundCaseRequested
		switch a.state {
		case "DONE":
			if kind == refundKindZero {
				state = refundCaseDoneZero
			} else {
				state = refundCaseSucceeded
			}
		case "FAILED_PERMANENT", "REJECTED":
			state = refundCaseFailed
		case "CANCELLED":
			state = refundCaseCancelled
		case "PROCESSING", "PENDING":
			if a.admission == refundResultPre || a.admission == refundResultPost || a.admission == "PRE" || a.admission == "POST" {
				state = refundCaseAdmitted
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_cases
			(case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version, admission_result)
			VALUES (?,?,?,?,?,?,?,?,1,?)
			ON DUPLICATE KEY UPDATE case_id=case_id`, a.refundID, a.refundID, a.batchID, kind, a.orderNo, a.source, a.amount, state, refundCaseAdmissionResult(a.admission)); err != nil {
			return rep, apperr.Internal("insert backfill case", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_items (item_id, case_id, refund_id, group_no, amount_cent, state)
			VALUES (?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE item_id=item_id`, a.refundID+":item", a.refundID, a.refundID, a.groupNo, a.amount, itemStateForBackfill(state)); err != nil {
			return rep, apperr.Internal("insert backfill item", err)
		}
	}
	for _, b := range bs {
		var children, open, succeeded, failed int
		rows, err := tx.QueryContext(ctx, `SELECT state FROM refund_cases WHERE parent_case_id=?`, b.id)
		if err != nil {
			return rep, apperr.Internal("load backfill children", err)
		}
		for rows.Next() {
			var st string
			if err := rows.Scan(&st); err != nil {
				_ = rows.Close()
				return rep, apperr.Internal("scan backfill child", err)
			}
			children++
			switch st {
			case refundCaseSucceeded, refundCaseDoneZero:
				succeeded++
			case refundCaseFailed, refundCaseCancelled:
				failed++
			default:
				open++
			}
		}
		_ = rows.Close()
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
		if _, err := tx.ExecContext(ctx, `UPDATE refund_cases SET state=?, version=version+1 WHERE case_id=?`, next, b.id); err != nil {
			return rep, apperr.Internal("aggregate backfill parent", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return rep, apperr.Internal("commit refund backfill", err)
	}
	rep.Cases = len(as) + len(bs)
	rep.Mismatches, err = RefundBackfillParity(ctx, db)
	return rep, err
}

func itemStateForBackfill(state string) string {
	switch state {
	case refundCaseSucceeded, refundCaseDoneZero:
		return "SUCCEEDED"
	case refundCaseFailed:
		return "FAILED"
	default:
		return "PLANNED"
	}
}

// RefundBackfillParity compares old application sums/states with the new cases.
func RefundBackfillParity(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT a.order_no,
		COALESCE(SUM(a.amount_cent),0),
		COALESCE(SUM(CASE WHEN a.state='DONE' THEN a.amount_cent ELSE 0 END),0)
		FROM refund_applications a GROUP BY a.order_no`)
	if err != nil {
		return nil, apperr.Internal("load old parity", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var orderNo string
		var oldTotal, oldDone int64
		if err := rows.Scan(&orderNo, &oldTotal, &oldDone); err != nil {
			return nil, err
		}
		var newTotal, newDone int64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_cent),0),
			COALESCE(SUM(CASE WHEN state IN (?,?,?) THEN amount_cent ELSE 0 END),0)
			FROM refund_cases WHERE order_no=?`,
			refundCaseSucceeded, refundCaseDoneZero, refundCaseDone, orderNo).Scan(&newTotal, &newDone); err != nil {
			return nil, err
		}
		if oldTotal != newTotal || oldDone != newDone {
			out = append(out, fmt.Sprintf("%s old=%d/%d new=%d/%d", orderNo, oldTotal, oldDone, newTotal, newDone))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		return out, apperr.Failed("refund backfill parity mismatch: " + strings.Join(out, "; "))
	}
	return nil, nil
}
