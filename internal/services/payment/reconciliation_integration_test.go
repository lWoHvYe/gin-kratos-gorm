package payment

import (
	"context"
	"database/sql"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// reconciliationTestDB applies the real payment/0010 migration (runs/diffs)
// on top of the minimal payment test schema.
func reconciliationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := paymentTestDB(t)
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "payment", "0010_refund_breakdown.sql"))
	if err != nil {
		t.Fatal(err)
	}
	var cleaned strings.Builder
	for _, line := range strings.Split(string(body), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			cleaned.WriteString(line + "\n")
		}
	}
	for _, stmt := range strings.Split(cleaned.String(), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("apply payment 0010 migration: %v", err)
		}
	}
	for _, table := range []string{"payment_reconciliation_diffs", "payment_reconciliation_runs",
		"payment_duplicate_captures", "payment_settlement_tasks"} {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

type paymentReconDiffRow struct {
	Equation string
	OrderNo  string
	Expected int64
	Actual   int64
	Diff     int64
}

func paymentReconDiffs(t *testing.T, db *sql.DB, runDate string) []paymentReconDiffRow {
	t.Helper()
	rows, err := db.Query(`SELECT equation, order_no, expected_cent, actual_cent, diff_cent
		FROM payment_reconciliation_diffs WHERE run_date = ? ORDER BY equation, order_no`, runDate)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []paymentReconDiffRow
	for rows.Next() {
		var d paymentReconDiffRow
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

// TestReconcileDayPaymentEquationTwo covers order-level over-refund, an
// intent-level over-refund hidden by a sibling, idempotent reruns, stale-diff
// replacement and the read-only contract.
func TestReconcileDayPaymentEquationTwo(t *testing.T) {
	db := reconciliationTestDB(t)
	ctx := context.Background()
	runAt := time.Date(2026, 12, 5, 0, 10, 0, 0, paymentReconciliationTZ)
	runDate := runAt.Format("2006-01-02")

	// Order-level over-refund: captured 1000, refunded 1200.
	seedPaymentIntent(t, db, "PAY-R2-BAD", "ORD-R2-BAD", statusSucceeded, 1000, 1000, 1200)
	// Healthy order.
	seedPaymentIntent(t, db, "PAY-R2-OK", "ORD-R2-OK", statusSucceeded, 1000, 1000, 300)
	// Multi-intent order: captured 600+400=1000, refunded 700+300=1000. The
	// order aggregate is healthy, but intent A is over-refunded by 100 and
	// intent B is under-refunded by 100; the order-level equation alone would
	// hide that sibling offset, so only 2_intent_over_refund may fire.
	seedPaymentIntent(t, db, "PAY-R2-MULTI-A", "ORD-R2-MULTI", statusSucceeded, 600, 600, 700)
	seedPaymentIntent(t, db, "PAY-R2-MULTI-B", "ORD-R2-MULTI", statusSucceeded, 400, 400, 300)

	checked, diffs, err := ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("ReconcileDay: %v", err)
	}
	if checked != 7 {
		t.Fatalf("checked = %d, want 7 (3 orders + 4 intents)", checked)
	}
	if diffs != 3 {
		t.Fatalf("diffs = %d, want 3: %+v", diffs, paymentReconDiffs(t, db, runDate))
	}
	if got := paymentGaugeValue(t, "payment", "2_order_refund_le_captured"); got != 1 {
		t.Fatalf("order-level metric = %v, want 1", got)
	}
	if got := paymentGaugeValue(t, "payment", "2_intent_over_refund"); got != 2 {
		t.Fatalf("intent-level metric = %v, want 2", got)
	}
	want := map[string]paymentReconDiffRow{
		"2_order_refund_le_captured|ORD-R2-BAD": {Equation: "2_order_refund_le_captured", OrderNo: "ORD-R2-BAD", Expected: 1000, Actual: 1200, Diff: 200},
		"2_intent_over_refund|ORD-R2-BAD":       {Equation: "2_intent_over_refund", OrderNo: "ORD-R2-BAD", Expected: 0, Actual: 200, Diff: 200},
		"2_intent_over_refund|ORD-R2-MULTI":     {Equation: "2_intent_over_refund", OrderNo: "ORD-R2-MULTI", Expected: 0, Actual: 100, Diff: 100},
	}
	got := paymentReconDiffs(t, db, runDate)
	if len(got) != len(want) {
		t.Fatalf("diff rows = %+v, want 3 rows", got)
	}
	for _, row := range got {
		key := row.Equation + "|" + row.OrderNo
		if row != want[key] {
			t.Fatalf("diff %s = %+v, want %+v", key, row, want[key])
		}
	}
	var runChecked, runDiffs int64
	if err := db.QueryRow(`SELECT checked, diffs FROM payment_reconciliation_runs
		WHERE service = 'payment' AND run_date = ?`, runDate).Scan(&runChecked, &runDiffs); err != nil {
		t.Fatal(err)
	}
	if runChecked != 7 || runDiffs != 3 {
		t.Fatalf("run row = (%d,%d), want (7,3)", runChecked, runDiffs)
	}
	svc := New(db, nil, "", nil)
	view, err := svc.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: runDate})
	if err != nil {
		t.Fatalf("GetReconciliation: %v", err)
	}
	if len(view.GetRuns()) != 1 || view.GetRuns()[0].GetChecked() != 7 || len(view.GetDiffs()) != 3 {
		t.Fatalf("reconciliation view = %+v", view)
	}
	if _, err := svc.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: ""}); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("empty run_date error = %v, want INVALID_ARGUMENT", err)
	}
	empty, err := svc.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: "2026-01-01"})
	if err != nil || len(empty.GetRuns()) != 0 || len(empty.GetDiffs()) != 0 {
		t.Fatalf("empty view = %+v, err=%v", empty, err)
	}

	// Rerun replaces the snapshot and does not duplicate rows.
	if _, _, err := ReconcileDay(ctx, db, runAt); err != nil {
		t.Fatalf("rerun: %v", err)
	}
	if n := len(paymentReconDiffs(t, db, runDate)); n != 3 {
		t.Fatalf("diff rows after rerun = %d, want 3", n)
	}
	var runs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_reconciliation_runs
		WHERE service = 'payment' AND run_date = ?`, runDate).Scan(&runs); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Fatalf("run rows = %d, want 1", runs)
	}

	// Read-only: intent projections and outbox are untouched.
	var refunded int64
	if err := db.QueryRow(`SELECT refunded_cent FROM payment_intents WHERE payment_no = 'PAY-R2-BAD'`).Scan(&refunded); err != nil {
		t.Fatal(err)
	}
	if refunded != 1200 {
		t.Fatalf("refunded_cent changed: %d, want 1200", refunded)
	}
	var outbox int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events`).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if outbox != 0 {
		t.Fatalf("outbox rows = %d, want 0", outbox)
	}

	// Fix the projections, rerun: stale diffs disappear.
	if _, err := db.Exec(`UPDATE payment_intents SET refunded_cent = 1000 WHERE payment_no = 'PAY-R2-BAD'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE payment_intents SET refunded_cent = 600 WHERE payment_no = 'PAY-R2-MULTI-A'`); err != nil {
		t.Fatal(err)
	}
	_, diffs, err = ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("fixed rerun: %v", err)
	}
	if diffs != 0 {
		t.Fatalf("diffs after fix = %d, want 0: %+v", diffs, paymentReconDiffs(t, db, runDate))
	}
	if n := len(paymentReconDiffs(t, db, runDate)); n != 0 {
		t.Fatalf("stale diff rows after fix = %d, want 0", n)
	}
	if got := paymentGaugeValue(t, "payment", "2_order_refund_le_captured"); got != 0 {
		t.Fatalf("order-level metric after fix = %v, want 0", got)
	}
	if got := paymentGaugeValue(t, "payment", "2_intent_over_refund"); got != 0 {
		t.Fatalf("intent-level metric after fix = %v, want 0", got)
	}
	if err := db.QueryRow(`SELECT diffs FROM payment_reconciliation_runs
		WHERE service = 'payment' AND run_date = ?`, runDate).Scan(&runDiffs); err != nil {
		t.Fatal(err)
	}
	if runDiffs != 0 {
		t.Fatalf("run diffs after fix = %d, want 0", runDiffs)
	}
}

// TestReconcileDayPaymentExcludesNonEffectiveCaptures proves the order-level
// aggregate ignores a duplicate capture: including it would mask the effective
// intent's over-refund (1800 captured vs 1200 refunded would look healthy).
func TestReconcileDayPaymentExcludesNonEffectiveCaptures(t *testing.T) {
	db := reconciliationTestDB(t)
	ctx := context.Background()
	runAt := time.Date(2026, 12, 5, 0, 10, 0, 0, paymentReconciliationTZ)
	runDate := runAt.Format("2006-01-02")

	seedPaymentIntent(t, db, "PAY-R3-EFF", "ORD-R3-NONEFF", statusSucceeded, 1000, 1000, 1200)
	seedPaymentIntent(t, db, "PAY-R3-DUP", "ORD-R3-NONEFF", statusSucceeded, 800, 800, 0)
	if _, err := db.Exec(`INSERT INTO payment_duplicate_captures
		(payment_no, order_no, amount_cent, refund_id) VALUES ('PAY-R3-DUP', 'ORD-R3-NONEFF', 800, 'dup:PAY-R3-DUP')`); err != nil {
		t.Fatal(err)
	}

	checked, diffs, err := ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("ReconcileDay: %v", err)
	}
	// 1 effective order + 2 intents (empty order-level rows for the duplicate
	// do not add another distinct order).
	if checked != 3 {
		t.Fatalf("checked = %d, want 3", checked)
	}
	if diffs != 2 {
		t.Fatalf("diffs = %d, want 2: %+v", diffs, paymentReconDiffs(t, db, runDate))
	}
	want := map[string]paymentReconDiffRow{
		"2_order_refund_le_captured|ORD-R3-NONEFF": {Equation: "2_order_refund_le_captured", OrderNo: "ORD-R3-NONEFF", Expected: 1000, Actual: 1200, Diff: 200},
		"2_intent_over_refund|ORD-R3-NONEFF":       {Equation: "2_intent_over_refund", OrderNo: "ORD-R3-NONEFF", Expected: 0, Actual: 200, Diff: 200},
	}
	for _, row := range paymentReconDiffs(t, db, runDate) {
		key := row.Equation + "|" + row.OrderNo
		if row != want[key] {
			t.Fatalf("diff %s = %+v, want %+v", key, row, want[key])
		}
	}
}

func paymentGaugeValue(t *testing.T, service, equation string) float64 {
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

func TestPaymentReconciliationWindowOpen(t *testing.T) {
	day := func(hour, minute int) time.Time {
		return time.Date(2026, 12, 5, hour, minute, 0, 0, paymentReconciliationTZ)
	}
	if paymentReconciliationWindowOpen(day(0, 9)) {
		t.Fatal("00:09 must be before the window")
	}
	if !paymentReconciliationWindowOpen(day(0, 10)) {
		t.Fatal("00:10 must be inside the window")
	}
	if !paymentReconciliationWindowOpen(day(23, 59)) {
		t.Fatal("23:59 must be inside the window")
	}
}

// AC-61: the daily payment reconciliation exposes non-effective captures and
// permanently failed settlement tasks.
func TestReconcileDayPaymentBacklogs(t *testing.T) {
	db := reconciliationTestDB(t)
	ctx := context.Background()
	runAt := time.Date(2026, 12, 5, 0, 10, 0, 0, paymentReconciliationTZ)
	runDate := runAt.Format("2006-01-02")
	old := runAt.Add(-31 * time.Minute)
	_, _ = db.Exec(`DELETE FROM payment_duplicate_captures`)
	_, _ = db.Exec(`DELETE FROM payment_settlement_tasks`)

	if _, err := db.Exec(`INSERT INTO payment_duplicate_captures
		(payment_no, order_no, amount_cent, refund_id, state, created_at)
		VALUES ('PAY-DUP', 'ORD-RECON-DUP', 100, 'RF-DUP', 'PENDING', ?),
		       ('PAY-DUP-FAILED', 'ORD-RECON-DUP', 100, 'RF-DUP-FAILED', 'FAILED', ?)`, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payment_settlement_tasks
		(payment_no, order_no, state, created_at) VALUES ('PAY-FAILED', 'ORD-RECON-FAILED', 'FAILED_PERMANENT', ?)`, old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payment_settlement_tasks
		(payment_no, order_no, state, created_at) VALUES ('PAY-UNSETTLED', 'ORD-RECON-UNSETTLED', 'PENDING', ?)`, old); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReconcileDay(ctx, db, runAt); err != nil {
		t.Fatal(err)
	}
	diffs := paymentReconDiffs(t, db, runDate)
	want := map[string]string{
		"3_non_effective_capture_backlog": "ORD-RECON-DUP",
		"4_settlement_failed_permanent":   "ORD-RECON-FAILED",
		"5_captured_unsettled":            "ORD-RECON-UNSETTLED",
	}
	for _, d := range diffs {
		if orderNo, ok := want[d.Equation]; ok && d.OrderNo == orderNo && d.Expected == 0 &&
			(d.Actual == 1 || (d.Equation == "3_non_effective_capture_backlog" && d.Actual == 2)) {
			delete(want, d.Equation)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing diffs: %+v in %+v", want, diffs)
	}
}
