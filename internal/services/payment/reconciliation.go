package payment

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/metrics"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// ADR-0005 §11: the payment-side daily reconciliation runs read-only equation
// ② and exposes differences without repairing data.
const paymentReconciliationService = "payment"

const (
	paymentReconciliationHour   = 0
	paymentReconciliationMinute = 10
)

var paymentReconciliationTZ = time.FixedZone("CST", 8*60*60)

type paymentReconciliationDiff struct {
	equation string
	orderNo  string
	expected int64
	actual   int64
}

// ReconcileDay recomputes equation ② for the business day of `day` and replaces
// that day's diff snapshot. payment_intents is read only.
func ReconcileDay(ctx context.Context, db *sql.DB, day time.Time) (checked int64, diffs int64, err error) {
	cst := day.In(paymentReconciliationTZ)
	runAt := time.Date(cst.Year(), cst.Month(), cst.Day(), paymentReconciliationHour, paymentReconciliationMinute, 0, 0, paymentReconciliationTZ)
	date := runAt.Format("2006-01-02")
	captureCutoff := runAt.Add(-30 * time.Minute)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// The unique (service, run_date) row doubles as a cross-replica lock.
	if _, err := tx.ExecContext(ctx, `INSERT INTO payment_reconciliation_runs
		(service, run_date, checked, diffs) VALUES (?, ?, 0, 0)
		ON DUPLICATE KEY UPDATE service = VALUES(service)`, paymentReconciliationService, date); err != nil {
		return 0, 0, err
	}
	var runID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM payment_reconciliation_runs
		WHERE service = ? AND run_date = ? FOR UPDATE`, paymentReconciliationService, date).Scan(&runID); err != nil {
		return 0, 0, err
	}

	var all []paymentReconciliationDiff
	var checkedTotal int64
	for _, q := range []struct {
		equation string
		diffSQL  string
		countSQL string
		args     []any
	}{
		{
			// ② order level: Σ refunded <= Σ captured. Non-effective captures
			// (duplicate/mismatch, tracked in payment_duplicate_captures) never
			// enter the order-level aggregate (ADR-0007 §4.1 / SPEC-0002 S1-S2).
			equation: "2_order_refund_le_captured",
			diffSQL: `SELECT i.order_no, SUM(i.captured_cent), SUM(i.refunded_cent)
				FROM payment_intents i
				WHERE NOT EXISTS (
					SELECT 1 FROM payment_duplicate_captures c WHERE c.payment_no = i.payment_no)
				GROUP BY i.order_no
				HAVING SUM(i.refunded_cent) > SUM(i.captured_cent)`,
			countSQL: `SELECT COUNT(DISTINCT i.order_no) FROM payment_intents i
				WHERE NOT EXISTS (
					SELECT 1 FROM payment_duplicate_captures c WHERE c.payment_no = i.payment_no)`,
		},
		{
			// ② intent level: an over-refunded intent must not be hidden by an
			// under-refunded sibling in the same order.
			equation: "2_intent_over_refund",
			diffSQL: `SELECT order_no, 0, SUM(GREATEST(refunded_cent - captured_cent, 0))
				FROM payment_intents
				GROUP BY order_no
				HAVING SUM(GREATEST(refunded_cent - captured_cent, 0)) > 0`,
			countSQL: `SELECT COUNT(*) FROM payment_intents`,
		},
		{
			// ③ Non-effective captures still PENDING after 30m are an
			// unfinished refund backlog (expected 0 per order).
			equation: "3_non_effective_capture_backlog",
			diffSQL: `SELECT order_no, 0, COUNT(*) FROM payment_duplicate_captures
				WHERE state IN ('PENDING','FAILED') AND created_at < ? GROUP BY order_no`,
			countSQL: `SELECT COUNT(*) FROM payment_duplicate_captures
				WHERE state IN ('PENDING','FAILED') AND created_at < ?`,
			args: []any{captureCutoff},
		},
		{
			// ⑤ A captured intent whose settlement task is still PENDING or
			// PROCESSING after 30m is the "captured but not PAID" window.
			equation: "5_captured_unsettled",
			diffSQL: `SELECT order_no, 0, COUNT(*) FROM payment_settlement_tasks
				WHERE state IN (?, ?) AND created_at < ? GROUP BY order_no`,
			countSQL: `SELECT COUNT(*) FROM payment_settlement_tasks
				WHERE state IN (?, ?) AND created_at < ?`,
			args: []any{settlementPending, settlementProcessing, captureCutoff},
		},
		{
			// ④ A permanently failed settlement task is a capture that never
			// settled; it must be visible in the daily diff.
			equation: "4_settlement_failed_permanent",
			diffSQL: `SELECT order_no, 0, COUNT(*) FROM payment_settlement_tasks
				WHERE state = 'FAILED_PERMANENT' GROUP BY order_no`,
			countSQL: `SELECT COUNT(*) FROM payment_settlement_tasks
				WHERE state = 'FAILED_PERMANENT'`,
		},
	} {
		var scanned int64
		if err := tx.QueryRowContext(ctx, q.countSQL, q.args...).Scan(&scanned); err != nil {
			return 0, 0, err
		}
		checkedTotal += scanned
		found, err := collectPaymentReconciliationDiffs(ctx, tx, q.equation, q.diffSQL, q.args...)
		if err != nil {
			return 0, 0, err
		}
		all = append(all, found...)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM payment_reconciliation_diffs WHERE run_date = ?`, date); err != nil {
		return 0, 0, err
	}
	if err := insertPaymentReconciliationDiffs(ctx, tx, date, all); err != nil {
		return 0, 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE payment_reconciliation_runs
		SET checked = ?, diffs = ? WHERE id = ?`, checkedTotal, int64(len(all)), runID); err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	setPaymentReconciliationDiffMetrics(all)
	return checkedTotal, int64(len(all)), nil
}

var paymentReconciliationEquations = []string{"2_order_refund_le_captured", "2_intent_over_refund",
	"3_non_effective_capture_backlog", "4_settlement_failed_permanent", "5_captured_unsettled"}

func setPaymentReconciliationDiffMetrics(diffs []paymentReconciliationDiff) {
	counts := make(map[string]int, len(paymentReconciliationEquations))
	for _, d := range diffs {
		counts[d.equation]++
	}
	for _, equation := range paymentReconciliationEquations {
		metrics.ReconciliationDiffs.WithLabelValues("payment", equation).Set(float64(counts[equation]))
	}
}

func collectPaymentReconciliationDiffs(ctx context.Context, tx *sql.Tx, equation, diffSQL string, args ...any) ([]paymentReconciliationDiff, error) {
	rows, err := tx.QueryContext(ctx, diffSQL, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []paymentReconciliationDiff
	for rows.Next() {
		var d paymentReconciliationDiff
		d.equation = equation
		if err := rows.Scan(&d.orderNo, &d.expected, &d.actual); err != nil {
			return nil, err
		}
		if d.actual != d.expected {
			out = append(out, d)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func insertPaymentReconciliationDiffs(ctx context.Context, tx *sql.Tx, date string, diffs []paymentReconciliationDiff) error {
	if len(diffs) == 0 {
		return nil
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO payment_reconciliation_diffs
		(run_date, equation, order_no, expected_cent, actual_cent, diff_cent)
		VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()
	for _, d := range diffs {
		if _, err := stmt.ExecContext(ctx, date, d.equation, d.orderNo, d.expected, d.actual, d.actual-d.expected); err != nil {
			return err
		}
	}
	return nil
}

// paymentReconciliationWindowOpen reports whether the daily 00:10 Asia/Shanghai
// slot has passed for the current local day.
func paymentReconciliationWindowOpen(now time.Time) bool {
	cst := now.In(paymentReconciliationTZ)
	runAt := time.Date(cst.Year(), cst.Month(), cst.Day(), paymentReconciliationHour, paymentReconciliationMinute, 0, 0, paymentReconciliationTZ)
	return !cst.Before(runAt)
}

// RunReconciliation registers the daily payment-side reconciliation loop. A
// failed run writes no run row, so the next minute retries.
func RunReconciliation(ctx context.Context, db *sql.DB, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if !paymentReconciliationWindowOpen(now) {
				continue
			}
			date := now.In(paymentReconciliationTZ).Format("2006-01-02")
			var one int
			err := db.QueryRowContext(ctx, `SELECT 1 FROM payment_reconciliation_runs
				WHERE service = ? AND run_date = ?`, paymentReconciliationService, date).Scan(&one)
			switch {
			case err == nil:
				continue
			case !errors.Is(err, sql.ErrNoRows):
				logger.Warn("payment reconciliation check failed", "run_date", date, "error", err)
				continue
			}
			checked, diffs, err := ReconcileDay(ctx, db, now)
			if err != nil {
				logger.Error("payment reconciliation failed", "run_date", date, "error", err)
				continue
			}
			logger.Info("payment reconciliation done", "run_date", date, "checked", checked, "diffs", diffs)
		}
	}
}

// GetReconciliation is the read-only daily reconciliation view for the admin
// BFF (ADR-0005 §11.2). It never repairs data and never writes.
func (s *Service) GetReconciliation(ctx context.Context, req *pb.ReconciliationRequest) (*pb.ReconciliationReply, error) {
	date, err := paymentReconciliationRunDate(req.GetRunDate())
	if err != nil {
		return nil, err
	}
	reply := &pb.ReconciliationReply{}
	rows, err := s.db.QueryContext(ctx, `SELECT service, DATE_FORMAT(run_date, '%Y-%m-%d'), checked, diffs
		FROM payment_reconciliation_runs WHERE run_date = ?`, date)
	if err != nil {
		return nil, apperr.Internal("load reconciliation runs", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var run pb.ReconciliationRun
		if err := rows.Scan(&run.Service, &run.RunDate, &run.Checked, &run.Diffs); err != nil {
			return nil, apperr.Internal("scan reconciliation run", err)
		}
		reply.Runs = append(reply.Runs, &run)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("read reconciliation runs", err)
	}
	diffs, err := s.db.QueryContext(ctx, `SELECT DATE_FORMAT(run_date, '%Y-%m-%d'), equation, order_no,
		expected_cent, actual_cent, diff_cent FROM payment_reconciliation_diffs
		WHERE run_date = ? ORDER BY equation, order_no`, date)
	if err != nil {
		return nil, apperr.Internal("load reconciliation diffs", err)
	}
	defer func() { _ = diffs.Close() }()
	for diffs.Next() {
		var d pb.ReconciliationDiff
		if err := diffs.Scan(&d.RunDate, &d.Equation, &d.OrderNo, &d.ExpectedCent, &d.ActualCent, &d.DiffCent); err != nil {
			return nil, apperr.Internal("scan reconciliation diff", err)
		}
		reply.Diffs = append(reply.Diffs, &d)
	}
	if err := diffs.Err(); err != nil {
		return nil, apperr.Internal("read reconciliation diffs", err)
	}
	return reply, nil
}

func paymentReconciliationRunDate(raw string) (string, error) {
	date := strings.TrimSpace(raw)
	if date == "" {
		return "", apperr.Invalid("run_date is required")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", apperr.Invalid("run_date must be YYYY-MM-DD")
	}
	return date, nil
}
