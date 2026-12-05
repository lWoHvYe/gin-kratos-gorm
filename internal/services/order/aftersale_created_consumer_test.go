package order

import (
	"context"
	"testing"
	"time"
)

// TestApplyAfterSaleCreatedProjectsResolvedShortageCase covers equation ④'s
// creation projection: the after-sale number must be written when the case is
// created, not only when the refund completes. The update is idempotent and
// scoped to RESOLVED_REFUND cases of the matching group.
func TestApplyAfterSaleCreatedProjectsResolvedShortageCase(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()

	seedShortage := func(t *testing.T, orderNo, groupNo, status string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO order_shortage_cases
			(order_no, group_no, status, resolution, refund_after_sale_no, updated_at)
			VALUES (?, ?, ?, 'REFUND', '', ?)`, orderNo, groupNo, status, time.Now().Add(-time.Hour)); err != nil {
			t.Fatalf("seed shortage %s/%s: %v", orderNo, groupNo, err)
		}
	}
	seedShortage(t, "ORD-AS-CREATED", "G1", shortageResolvedRefund)
	seedShortage(t, "ORD-AS-WAIT", "G1", "RESOLVED_WAIT")

	if err := applyAfterSaleCreated(ctx, svc, afterSaleCreatedEvent{
		AfterSaleNo: "AS-CREATED-1", OrderNo: "ORD-AS-CREATED", GroupNo: "G1",
	}); err != nil {
		t.Fatalf("project created after-sale: %v", err)
	}
	var afterSaleNo string
	if err := db.QueryRow(`SELECT refund_after_sale_no FROM order_shortage_cases
		WHERE order_no = 'ORD-AS-CREATED' AND group_no = 'G1'`).Scan(&afterSaleNo); err != nil {
		t.Fatal(err)
	}
	if afterSaleNo != "AS-CREATED-1" {
		t.Fatalf("refund_after_sale_no = %q, want AS-CREATED-1", afterSaleNo)
	}

	// A duplicate created event must not overwrite the first projection.
	if err := applyAfterSaleCreated(ctx, svc, afterSaleCreatedEvent{
		AfterSaleNo: "AS-CREATED-2", OrderNo: "ORD-AS-CREATED", GroupNo: "G1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT refund_after_sale_no FROM order_shortage_cases
		WHERE order_no = 'ORD-AS-CREATED' AND group_no = 'G1'`).Scan(&afterSaleNo); err != nil {
		t.Fatal(err)
	}
	if afterSaleNo != "AS-CREATED-1" {
		t.Fatalf("duplicate projection overwrote after_sale_no: %q", afterSaleNo)
	}

	// Wrong group / non-RESOLVED_REFUND / empty group are no-ops.
	if err := applyAfterSaleCreated(ctx, svc, afterSaleCreatedEvent{
		AfterSaleNo: "AS-CREATED-3", OrderNo: "ORD-AS-CREATED", GroupNo: "G2",
	}); err != nil {
		t.Fatal(err)
	}
	if err := applyAfterSaleCreated(ctx, svc, afterSaleCreatedEvent{
		AfterSaleNo: "AS-WAIT", OrderNo: "ORD-AS-WAIT", GroupNo: "G1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := applyAfterSaleCreated(ctx, svc, afterSaleCreatedEvent{
		AfterSaleNo: "AS-NO-GROUP", OrderNo: "ORD-AS-CREATED", GroupNo: "",
	}); err != nil {
		t.Fatal(err)
	}
	var wrongGroup, waitStatus string
	if err := db.QueryRow(`SELECT refund_after_sale_no FROM order_shortage_cases
		WHERE order_no = 'ORD-AS-CREATED' AND group_no = 'G1'`).Scan(&wrongGroup); err != nil {
		t.Fatal(err)
	}
	if wrongGroup != "AS-CREATED-1" {
		t.Fatalf("wrong-group event changed after_sale_no: %q", wrongGroup)
	}
	if err := db.QueryRow(`SELECT refund_after_sale_no FROM order_shortage_cases
		WHERE order_no = 'ORD-AS-WAIT' AND group_no = 'G1'`).Scan(&waitStatus); err != nil {
		t.Fatal(err)
	}
	if waitStatus != "" {
		t.Fatalf("non-RESOLVED_REFUND case got projection: %q", waitStatus)
	}
}

// TestAfterSaleCreatedRemovesEquationFourDiff links the created projection to
// equation ④: a RESOLVED_REFUND case older than 24h is a diff until the
// after-sale creation is projected. updated_at is restored afterwards so the
// assertion cannot pass merely because the projection refreshed the timestamp.
func TestAfterSaleCreatedRemovesEquationFourDiff(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	ctx := context.Background()
	runAt := time.Date(2026, 12, 5, 0, 10, 0, 0, reconciliationTZ)
	resolvedAt := runAt.Add(-25 * time.Hour)
	if _, err := db.Exec(`INSERT INTO order_shortage_cases
		(order_no, group_no, status, resolution, refund_after_sale_no, updated_at)
		VALUES ('ORD-AS-LINK', 'G1', ?, 'REFUND', '', ?)`, shortageResolvedRefund, resolvedAt); err != nil {
		t.Fatal(err)
	}
	_, diffs, err := ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("before projection: %v", err)
	}
	if diffs != 1 {
		t.Fatalf("diffs before projection = %d, want 1 (equation 4)", diffs)
	}
	if err := applyAfterSaleCreated(ctx, svc, afterSaleCreatedEvent{
		AfterSaleNo: "AS-LINK", OrderNo: "ORD-AS-LINK", GroupNo: "G1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_shortage_cases SET updated_at = ? WHERE order_no = 'ORD-AS-LINK'`, resolvedAt); err != nil {
		t.Fatal(err)
	}
	_, diffs, err = ReconcileDay(ctx, db, runAt)
	if err != nil {
		t.Fatalf("after projection: %v", err)
	}
	if diffs != 0 {
		t.Fatalf("diffs after projection = %d, want 0", diffs)
	}
}
