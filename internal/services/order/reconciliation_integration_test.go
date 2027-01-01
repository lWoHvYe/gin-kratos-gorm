package order

import (
	"context"
	"database/sql"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func seedReconOrder(t *testing.T, db *sql.DB, orderNo string, payCent, freightCent, paidCent, linePaidCent, freightShareCent int64) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO orders
		(order_no, user_id, status, applied_promotions_json, freight_cent, pay_cent, paid_cent,
		 expire_at, package_count, warehouse_count)
		VALUES (?, 1, 'PAID', '[]', ?, ?, ?, DATE_ADD(NOW(3), INTERVAL 1 DAY), 1, 1)`,
		orderNo, freightCent, payCent, paidCent); err != nil {
		t.Fatalf("seed order %s: %v", orderNo, err)
	}
	if _, err := db.Exec(`INSERT INTO order_items
		(order_no, line_no, sku_id, quantity, fulfillment_group_no, line_paid_cent)
		VALUES (?, 1, 1, 1, 'G1', ?)`, orderNo, linePaidCent); err != nil {
		t.Fatalf("seed item %s: %v", orderNo, err)
	}
	if _, err := db.Exec(`INSERT INTO order_fulfillment_groups
		(order_no, group_no, seq, freight_cent, freight_share_cent)
		VALUES (?, 'G1', 1, ?, ?)`, orderNo, freightCent, freightShareCent); err != nil {
		t.Fatalf("seed group %s: %v", orderNo, err)
	}
}

func seedReconShortage(t *testing.T, db *sql.DB, orderNo, afterSale string, resolvedAt time.Time) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO order_shortage_cases
		(order_no, group_no, status, resolution, refund_after_sale_no, updated_at)
		VALUES (?, 'G1', 'RESOLVED_REFUND', 'REFUND', ?, ?)`, orderNo, afterSale, resolvedAt); err != nil {
		t.Fatalf("seed shortage %s: %v", orderNo, err)
	}
}

type reconDiffRow struct {
	Equation string
	OrderNo  string
	Expected int64
	Actual   int64
	Diff     int64
}

func reconDiffs(t *testing.T, db *sql.DB, runDate string) []reconDiffRow {
	t.Helper()
	rows, err := db.Query(`SELECT equation, order_no, expected_cent, actual_cent, diff_cent
		FROM order_reconciliation_diffs WHERE run_date = ? ORDER BY equation, order_no`, runDate)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []reconDiffRow
	for rows.Next() {
		var d reconDiffRow
		if err := rows.Scan(&d.Equation, &d.OrderNo, &d.Expected, &d.Actual, &d.Diff); err != nil {
			t.Fatal(err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestReconcileDayWritesReplacesAndIsReadOnly covers the four order-side
// equations, idempotent reruns, stale-diff replacement and the read-only
// contract (no business rows, status logs or outbox writes).
func TestReconcileDayWritesReplacesAndIsReadOnly(t *testing.T) {
	db := orderTestDB(t)
	ctx := context.Background()
	runAt := time.Date(2026, 12, 5, 0, 10, 0, 0, reconciliationTZ)
	runDate := runAt.Format("2006-01-02")

	// Bad order: every money equation is off by 100.
	seedReconOrder(t, db, "ORD-RECON-BAD", 1000, 300, 1000, 600, 200)
	// Good order: 700 + 300 = 1000, paid - 700 = 300, share = 300.
	seedReconOrder(t, db, "ORD-RECON-OK", 1000, 300, 1000, 700, 300)
	// ④ one resolved-refund case without after-sale and one with it.
	seedReconShortage(t, db, "ORD-RECON-BAD", "", runAt.Add(-25*time.Hour))
	seedReconShortage(t, db, "ORD-RECON-OK", "AS-RECON-1", runAt.Add(-25*time.Hour))

	checked, diffs, err := ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("ReconcileDay: %v", err)
	}
	if checked != 8 {
		t.Fatalf("checked = %d, want 8 (2 orders + 2 paid orders + 2 order groups + 2 cases)", checked)
	}
	if diffs != 4 {
		t.Fatalf("diffs = %d, want 4: %v", diffs, reconDiffs(t, db, runDate))
	}
	for equation, want := range map[string]float64{
		"1_order_pay": 1, "1a_freight": 1, "3_group_freight": 1, "4_shortage_after_sale": 1,
	} {
		if got := reconGaugeValue(t, "order", equation); got != want {
			t.Fatalf("metric %s = %v, want %v", equation, got, want)
		}
	}
	got := reconDiffs(t, db, runDate)
	want := map[string]reconDiffRow{
		"1_order_pay":           {Equation: "1_order_pay", OrderNo: "ORD-RECON-BAD", Expected: 1000, Actual: 900, Diff: -100},
		"1a_freight":            {Equation: "1a_freight", OrderNo: "ORD-RECON-BAD", Expected: 300, Actual: 400, Diff: 100},
		"3_group_freight":       {Equation: "3_group_freight", OrderNo: "ORD-RECON-BAD", Expected: 300, Actual: 200, Diff: -100},
		"4_shortage_after_sale": {Equation: "4_shortage_after_sale", OrderNo: "ORD-RECON-BAD", Expected: 1, Actual: 0, Diff: -1},
	}
	if len(got) != len(want) {
		t.Fatalf("diff rows = %+v, want 4 rows", got)
	}
	for _, row := range got {
		if row != want[row.Equation] {
			t.Fatalf("diff %s = %+v, want %+v", row.Equation, row, want[row.Equation])
		}
	}
	var runChecked, runDiffs int64
	if err := db.QueryRow(`SELECT checked, diffs FROM order_reconciliation_runs
		WHERE service = 'order' AND run_date = ?`, runDate).Scan(&runChecked, &runDiffs); err != nil {
		t.Fatal(err)
	}
	if runChecked != 8 || runDiffs != 4 {
		t.Fatalf("run row = (%d,%d), want (8,4)", runChecked, runDiffs)
	}
	svc := settlementService(db)
	view, err := svc.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: runDate})
	if err != nil {
		t.Fatalf("GetReconciliation: %v", err)
	}
	if len(view.GetRuns()) != 1 || view.GetRuns()[0].GetChecked() != 8 || len(view.GetDiffs()) != 4 {
		t.Fatalf("reconciliation view = %+v", view)
	}
	if _, err := svc.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: "2026/12/05"}); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("invalid run_date error = %v, want INVALID_ARGUMENT", err)
	}
	empty, err := svc.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: "2026-01-01"})
	if err != nil || len(empty.GetRuns()) != 0 || len(empty.GetDiffs()) != 0 {
		t.Fatalf("empty view = %+v, err=%v", empty, err)
	}

	// Rerun: the snapshot is replaced, not appended, and still 4 rows.
	if _, _, err := ReconcileDay(ctx, db, runAt); err != nil {
		t.Fatalf("rerun: %v", err)
	}
	if n := len(reconDiffs(t, db, runDate)); n != 4 {
		t.Fatalf("diff rows after rerun = %d, want 4", n)
	}
	var runs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_reconciliation_runs
		WHERE service = 'order' AND run_date = ?`, runDate).Scan(&runs); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Fatalf("run rows = %d, want 1", runs)
	}

	// Read-only: the job must not write status logs/outbox or change money.
	var logs, outbox int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_status_logs`).Scan(&logs); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events`).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if logs != 0 || outbox != 0 {
		t.Fatalf("status logs = %d, outbox = %d, want 0/0", logs, outbox)
	}
	var pay, paid int64
	if err := db.QueryRow(`SELECT pay_cent, paid_cent FROM orders WHERE order_no = 'ORD-RECON-BAD'`).Scan(&pay, &paid); err != nil {
		t.Fatal(err)
	}
	if pay != 1000 || paid != 1000 {
		t.Fatalf("order money changed: pay=%d paid=%d", pay, paid)
	}

	// Fix the facts, rerun: stale diffs disappear.
	if _, err := db.Exec(`UPDATE order_items SET line_paid_cent = 700 WHERE order_no = 'ORD-RECON-BAD'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_fulfillment_groups SET freight_share_cent = 300 WHERE order_no = 'ORD-RECON-BAD'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_shortage_cases SET refund_after_sale_no = 'AS-RECON-2'
		WHERE order_no = 'ORD-RECON-BAD'`); err != nil {
		t.Fatal(err)
	}
	_, diffs, err = ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("fixed rerun: %v", err)
	}
	if diffs != 0 {
		t.Fatalf("diffs after fix = %d, want 0: %v", diffs, reconDiffs(t, db, runDate))
	}
	if n := len(reconDiffs(t, db, runDate)); n != 0 {
		t.Fatalf("stale diff rows after fix = %d, want 0", n)
	}
	if err := db.QueryRow(`SELECT diffs FROM order_reconciliation_runs
		WHERE service = 'order' AND run_date = ?`, runDate).Scan(&runDiffs); err != nil {
		t.Fatal(err)
	}
	if runDiffs != 0 {
		t.Fatalf("run diffs after fix = %d, want 0", runDiffs)
	}
	for _, equation := range orderReconciliationEquations {
		if got := reconGaugeValue(t, "order", equation); got != 0 {
			t.Fatalf("metric %s after fix = %v, want 0", equation, got)
		}
	}
}

func reconGaugeValue(t *testing.T, service, equation string) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	for _, family := range families {
		if family.GetName() != "mall_reconciliation_diffs_total" {
			continue
		}
		for _, metric := range family.GetMetric() {
			labels := map[string]string{}
			for _, pair := range metric.GetLabel() {
				labels[pair.GetName()] = pair.GetValue()
			}
			if labels["service"] == service && labels["equation"] == equation {
				return metric.GetGauge().GetValue()
			}
		}
	}
	t.Fatalf("metric mall_reconciliation_diffs_total{service=%q,equation=%q} not found", service, equation)
	return 0
}

func TestReconciliationWindowOpen(t *testing.T) {
	day := func(hour, minute int) time.Time {
		return time.Date(2026, 12, 5, hour, minute, 0, 0, reconciliationTZ)
	}
	if reconciliationWindowOpen(day(0, 9)) {
		t.Fatal("00:09 must be before the window")
	}
	if !reconciliationWindowOpen(day(0, 10)) {
		t.Fatal("00:10 must be inside the window")
	}
	if !reconciliationWindowOpen(day(23, 59)) {
		t.Fatal("23:59 must be inside the window")
	}
}

// AC-61: the daily reconciliation must expose REVIEW_REQUIRED items and
// unfinished refund applications older than 24h.
func TestReconcileDayReviewAndRefundBacklog(t *testing.T) {
	db := orderTestDB(t)
	ctx := context.Background()
	runAt := time.Date(2026, 12, 5, 0, 10, 0, 0, reconciliationTZ)
	runDate := runAt.Format("2006-01-02")
	old := runAt.Add(-25 * time.Hour)

	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent, updated_at)
		VALUES ('RF-REVIEW', 'ORD-RECON-REVIEW', 'G1', 'REVIEW_REQUIRED', 'PENDING_REMOTE', 100, ?)`, old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent, updated_at)
		VALUES ('RF-REVIEW-ZERO', 'ORD-RECON-REVIEW-ZERO', 'G1', 'REVIEW_REQUIRED', 'PENDING_REMOTE', 0, ?)`, old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO refund_applications
		(refund_id, source, order_no, amount_cent, goods_cent, freight_cent, state, updated_at)
		VALUES ('RF-UNFINISHED', 'aftersale', 'ORD-RECON-UNFINISHED', 100, 100, 0, 'PENDING', ?)`, old); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReconcileDay(ctx, db, runAt); err != nil {
		t.Fatal(err)
	}
	diffs := reconDiffs(t, db, runDate)
	want := map[string]string{
		"5_review_required_backlog":       "ORD-RECON-REVIEW",
		"5a_review_required_amount":       "ORD-RECON-REVIEW",
		"5b_review_required_zero":         "ORD-RECON-REVIEW-ZERO",
		"6_unfinished_refund_application": "ORD-RECON-UNFINISHED",
	}
	for _, d := range diffs {
		if orderNo, ok := want[d.Equation]; ok && d.OrderNo == orderNo && d.Expected == 0 && d.Actual > 0 {
			delete(want, d.Equation)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing diffs: %+v in %+v", want, diffs)
	}
}
