package order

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

// ADR-0005 §11: the order-side daily reconciliation runs read-only equations
// ①/①a/③/④ and exposes differences without ever repairing data.
const reconciliationService = "order"

const (
	reconciliationHour   = 0
	reconciliationMinute = 10
)

// China Standard Time is a fixed +08:00 offset (no DST), so a FixedZone avoids
// depending on the host tzdata for the 00:10 Asia/Shanghai schedule.
var reconciliationTZ = time.FixedZone("CST", 8*60*60)

type reconciliationDiff struct {
	equation string
	orderNo  string
	expected int64
	actual   int64
}

// ReconcileDay recomputes every order-side equation for the business day of
// `day` and replaces that day's diff snapshot. The business tables are read
// only; a rerun upserts the run row and deletes/reinserts the diffs so stale
// rows from an earlier run do not survive.
func ReconcileDay(ctx context.Context, db *sql.DB, day time.Time) (checked int64, diffs int64, err error) {
	cst := day.In(reconciliationTZ)
	runAt := time.Date(cst.Year(), cst.Month(), cst.Day(), reconciliationHour, reconciliationMinute, 0, 0, reconciliationTZ)
	date := runAt.Format("2006-01-02")
	cutoff := runAt.Add(-24 * time.Hour)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// The unique (service, run_date) row doubles as a cross-replica lock: a
	// concurrent runner blocks on this row until the first transaction ends.
	if _, err := tx.ExecContext(ctx, `INSERT INTO order_reconciliation_runs
		(service, run_date, checked, diffs) VALUES (?, ?, 0, 0)
		ON DUPLICATE KEY UPDATE service = VALUES(service)`, reconciliationService, date); err != nil {
		return 0, 0, err
	}
	var runID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM order_reconciliation_runs
		WHERE service = ? AND run_date = ? FOR UPDATE`, reconciliationService, date).Scan(&runID); err != nil {
		return 0, 0, err
	}

	var all []reconciliationDiff
	var checkedTotal int64
	for _, q := range []struct {
		equation string
		diffSQL  string
		countSQL string
		args     []any
	}{
		{
			// ① Σ line_paid + freight = pay.
			equation: "1_order_pay",
			diffSQL: `SELECT o.order_no, o.pay_cent,
					COALESCE(SUM(i.line_paid_cent), 0) + o.freight_cent
				FROM orders o
				LEFT JOIN order_items i ON i.order_no = o.order_no
				GROUP BY o.order_no, o.pay_cent, o.freight_cent
				HAVING COALESCE(SUM(i.line_paid_cent), 0) + o.freight_cent <> o.pay_cent`,
			countSQL: `SELECT COUNT(*) FROM orders`,
		},
		{
			// ①a paid_cent - Σ line_paid = freight_cent (paid orders only).
			equation: "1a_freight",
			diffSQL: `SELECT o.order_no, o.freight_cent,
					o.paid_cent - COALESCE(SUM(i.line_paid_cent), 0)
				FROM orders o
				LEFT JOIN order_items i ON i.order_no = o.order_no
				WHERE o.paid_cent > 0
				GROUP BY o.order_no, o.freight_cent, o.paid_cent
				HAVING o.paid_cent - COALESCE(SUM(i.line_paid_cent), 0) <> o.freight_cent`,
			countSQL: `SELECT COUNT(*) FROM orders WHERE paid_cent > 0`,
		},
		{
			// ③ Σ group.freight_share = order.freight.
			equation: "3_group_freight",
			diffSQL: `SELECT o.order_no, o.freight_cent, COALESCE(SUM(g.freight_share_cent), 0)
				FROM orders o
				JOIN order_fulfillment_groups g ON g.order_no = o.order_no
				GROUP BY o.order_no, o.freight_cent
				HAVING COALESCE(SUM(g.freight_share_cent), 0) <> o.freight_cent`,
			countSQL: `SELECT COUNT(DISTINCT order_no) FROM order_fulfillment_groups`,
		},
		{
			// ⑤ REVIEW_REQUIRED items older than 24h are a manual backlog; the
			// diff is a count per order (expected 0).
			equation: "5_review_required_backlog",
			diffSQL: `SELECT order_no, 0, COUNT(*) FROM order_refund_admissions
				WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE' AND updated_at < ?
				GROUP BY order_no`,
			countSQL: `SELECT COUNT(*) FROM order_refund_admissions
				WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE' AND updated_at < ?`,
			args: []any{cutoff},
		},
		{
			// ⑤a REVIEW_REQUIRED amounts older than 24h (expected 0 per order).
			equation: "5a_review_required_amount",
			diffSQL: `SELECT order_no, 0, SUM(amount_cent) FROM order_refund_admissions
				WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE' AND updated_at < ?
				GROUP BY order_no HAVING SUM(amount_cent) > 0`,
			countSQL: `SELECT COUNT(*) FROM order_refund_admissions
				WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE' AND updated_at < ?`,
			args: []any{cutoff},
		},
		{
			// ⑤b zero-amount REVIEW_REQUIRED items, kept separate from ⑤a.
			equation: "5b_review_required_zero",
			diffSQL: `SELECT order_no, 0, COUNT(*) FROM order_refund_admissions
				WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE' AND amount_cent = 0 AND updated_at < ?
				GROUP BY order_no`,
			countSQL: `SELECT COUNT(*) FROM order_refund_admissions
				WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE' AND amount_cent = 0 AND updated_at < ?`,
			args: []any{cutoff},
		},
		{
			// ⑥ Refund applications still PENDING after 24h are an unfinished
			// refund-task backlog; the diff is a count per order (expected 0).
			equation: "6_unfinished_refund_application",
			diffSQL: `SELECT order_no, 0, COUNT(*) FROM refund_applications
				WHERE state = 'PENDING' AND updated_at < ? GROUP BY order_no`,
			countSQL: `SELECT COUNT(*) FROM refund_applications
				WHERE state = 'PENDING' AND updated_at < ?`,
			args: []any{cutoff},
		},
		{
			// ④ RESOLVED_REFUND shortage cases older than 24h must have an
			// after-sale projection. expected/actual are case counts.
			equation: "4_shortage_after_sale",
			diffSQL: `SELECT order_no, COUNT(*),
					COUNT(*) - SUM(CASE WHEN refund_after_sale_no = '' THEN 1 ELSE 0 END)
				FROM order_shortage_cases
				WHERE status = 'RESOLVED_REFUND' AND updated_at < ?
				GROUP BY order_no
				HAVING SUM(CASE WHEN refund_after_sale_no = '' THEN 1 ELSE 0 END) > 0`,
			countSQL: `SELECT COUNT(*) FROM order_shortage_cases
				WHERE status = 'RESOLVED_REFUND' AND updated_at < ?`,
			args: []any{cutoff},
		},
	} {
		var scanned int64
		if err := tx.QueryRowContext(ctx, q.countSQL, q.args...).Scan(&scanned); err != nil {
			return 0, 0, err
		}
		checkedTotal += scanned
		found, err := collectReconciliationDiffs(ctx, tx, q.equation, q.diffSQL, q.args...)
		if err != nil {
			return 0, 0, err
		}
		all = append(all, found...)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM order_reconciliation_diffs WHERE run_date = ?`, date); err != nil {
		return 0, 0, err
	}
	if err := insertReconciliationDiffs(ctx, tx, date, all); err != nil {
		return 0, 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE order_reconciliation_runs
		SET checked = ?, diffs = ? WHERE id = ?`, checkedTotal, int64(len(all)), runID); err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	setReconciliationDiffMetrics("order", all)
	return checkedTotal, int64(len(all)), nil
}

var orderReconciliationEquations = []string{"1_order_pay", "1a_freight", "3_group_freight", "4_shortage_after_sale",
	"5_review_required_backlog", "5a_review_required_amount", "5b_review_required_zero", "6_unfinished_refund_application"}

func setReconciliationDiffMetrics(service string, diffs []reconciliationDiff) {
	counts := make(map[string]int, len(orderReconciliationEquations))
	for _, d := range diffs {
		counts[d.equation]++
	}
	for _, equation := range orderReconciliationEquations {
		metrics.ReconciliationDiffs.WithLabelValues(service, equation).Set(float64(counts[equation]))
	}
}

func collectReconciliationDiffs(ctx context.Context, tx *sql.Tx, equation, diffSQL string, args ...any) ([]reconciliationDiff, error) {
	rows, err := tx.QueryContext(ctx, diffSQL, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []reconciliationDiff
	for rows.Next() {
		var d reconciliationDiff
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

func insertReconciliationDiffs(ctx context.Context, tx *sql.Tx, date string, diffs []reconciliationDiff) error {
	if len(diffs) == 0 {
		return nil
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO order_reconciliation_diffs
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

// reconciliationWindowOpen reports whether the daily 00:10 Asia/Shanghai slot
// has passed for the current local day.
func reconciliationWindowOpen(now time.Time) bool {
	cst := now.In(reconciliationTZ)
	runAt := time.Date(cst.Year(), cst.Month(), cst.Day(), reconciliationHour, reconciliationMinute, 0, 0, reconciliationTZ)
	return !cst.Before(runAt)
}

// RunReconciliation registers the daily order-side reconciliation loop. A
// failed run writes no run row, so the next minute retries; a successful run
// is skipped for the rest of the day.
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
			if !reconciliationWindowOpen(now) {
				continue
			}
			date := now.In(reconciliationTZ).Format("2006-01-02")
			var one int
			err := db.QueryRowContext(ctx, `SELECT 1 FROM order_reconciliation_runs
				WHERE service = ? AND run_date = ?`, reconciliationService, date).Scan(&one)
			switch {
			case err == nil:
				continue
			case !errors.Is(err, sql.ErrNoRows):
				logger.Warn("order reconciliation check failed", "run_date", date, "error", err)
				continue
			}
			checked, diffs, err := ReconcileDay(ctx, db, now)
			if err != nil {
				logger.Error("order reconciliation failed", "run_date", date, "error", err)
				continue
			}
			logger.Info("order reconciliation done", "run_date", date, "checked", checked, "diffs", diffs)
		}
	}
}

// GetReconciliation is the read-only daily reconciliation view for the admin
// BFF (ADR-0005 §11.2). It never repairs data and never writes.
func (s *Service) GetReconciliation(ctx context.Context, req *pb.ReconciliationRequest) (*pb.ReconciliationReply, error) {
	date, err := reconciliationRunDate(req.GetRunDate())
	if err != nil {
		return nil, err
	}
	reply := &pb.ReconciliationReply{}
	rows, err := s.db.QueryContext(ctx, `SELECT service, DATE_FORMAT(run_date, '%Y-%m-%d'), checked, diffs
		FROM order_reconciliation_runs WHERE run_date = ?`, date)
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
		expected_cent, actual_cent, diff_cent FROM order_reconciliation_diffs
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

func reconciliationRunDate(raw string) (string, error) {
	date := strings.TrimSpace(raw)
	if date == "" {
		return "", apperr.Invalid("run_date is required")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", apperr.Invalid("run_date must be YYYY-MM-DD")
	}
	return date, nil
}
