package aftersales

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
)

// TestOpsReplayAfterSaleLeaseRecovery covers AC-27-LIVE-01's durable-task
// lease-loss trigger: a PROCESSING task whose lease expired must be re-claimed
// by the real refund worker batch and converge (DONE/REFUNDED), with one
// Payment call, exactly one admission call, and the canonical last_error
// cleared. It never invents a new refund_id.
func TestOpsReplayAfterSaleLeaseRecovery(t *testing.T) {
	ctx := context.Background()
	db := afterSaleTestDB(t)
	svc, order, payment, _ := newAfterSaleTestService(t, db, "PAID")
	as := createAfterSale(t, svc, typeRefundOnly, 600)
	approveAfterSale(t, svc, as.GetAfterSaleNo(), 600)

	// First attempt fails transiently, leaving the durable task PENDING.
	order.blockErr = apperr.Unavailable("order temporarily unavailable", nil)
	_, _ = svc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: as.GetAfterSaleNo()})
	if order.blockCalls != 1 {
		t.Fatalf("first admission calls = %d, want 1", order.blockCalls)
	}
	if payment.refundCalls != 0 {
		t.Fatalf("payment calls after transient failure = %d, want 0", payment.refundCalls)
	}

	// Simulate the lost lease: PROCESSING with an expired lease.
	if _, err := db.Exec(`UPDATE after_sale_refund_tasks
		SET status = 'PROCESSING', lease_owner = 'dead-worker',
		    lease_until = DATE_SUB(NOW(3), INTERVAL 1 MINUTE), attempts = 1, last_error = 'stale-pre-recovery-error'
		WHERE after_sale_no = ?`, as.GetAfterSaleNo()); err != nil {
		t.Fatalf("simulate lost lease: %v", err)
	}
	order.blockErr = nil
	runRefundBatch(ctx, db, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))

	var status, owner, lastError string
	var attempts int
	var lease sql.NullTime
	if err := db.QueryRow(`SELECT status, attempts, lease_owner, lease_until, last_error
		FROM after_sale_refund_tasks WHERE after_sale_no = ?`, as.GetAfterSaleNo()).
		Scan(&status, &attempts, &owner, &lease, &lastError); err != nil {
		t.Fatal(err)
	}
	if status != taskDone {
		t.Fatalf("task = %s, want DONE after lease recovery", status)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2 (claim increments once)", attempts)
	}
	if owner != "" || lease.Valid {
		t.Fatalf("lease not cleared: owner=%q lease=%v", owner, lease)
	}
	if lastError != "" {
		t.Fatalf("last_error = %q, want cleared on success", lastError)
	}
	if payment.refundCalls != 1 {
		t.Fatalf("payment calls = %d, want exactly 1", payment.refundCalls)
	}
	if order.blockCalls != 2 {
		t.Fatalf("admission calls = %d, want 2 (failed + recovered)", order.blockCalls)
	}
	if len(order.blocked) != 2 || order.blocked[0] != order.blocked[1] || order.blocked[0] != as.GetAfterSaleNo() {
		t.Fatalf("admission refund_ids = %v, want the same %q", order.blocked, as.GetAfterSaleNo())
	}
	var asStatus string
	if err := db.QueryRow(`SELECT status FROM after_sales WHERE after_sale_no = ?`, as.GetAfterSaleNo()).Scan(&asStatus); err != nil {
		t.Fatal(err)
	}
	if asStatus != statusRefunded {
		t.Fatalf("after-sale = %s, want REFUNDED", asStatus)
	}
}

// TestOpsReplayAfterSaleActiveLeaseNotStolen: a live worker must not steal a
// lease that has not expired; the task and money stay untouched.
func TestOpsReplayAfterSaleActiveLeaseNotStolen(t *testing.T) {
	ctx := context.Background()
	db := afterSaleTestDB(t)
	svc, order, payment, _ := newAfterSaleTestService(t, db, "PAID")
	as := createAfterSale(t, svc, typeRefundOnly, 600)
	approveAfterSale(t, svc, as.GetAfterSaleNo(), 600)
	order.blockErr = apperr.Unavailable("order temporarily unavailable", nil)
	_, _ = svc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: as.GetAfterSaleNo()})
	if _, err := db.Exec(`UPDATE after_sale_refund_tasks
		SET status = 'PROCESSING', lease_owner = 'live-worker',
		    lease_until = DATE_ADD(NOW(3), INTERVAL 1 MINUTE), attempts = 1, last_error = 'busy'
		WHERE after_sale_no = ?`, as.GetAfterSaleNo()); err != nil {
		t.Fatalf("set live lease: %v", err)
	}
	order.blockErr = nil
	runRefundBatch(ctx, db, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	var status, owner string
	var attempts int
	if err := db.QueryRow(`SELECT status, attempts, lease_owner FROM after_sale_refund_tasks WHERE after_sale_no = ?`,
		as.GetAfterSaleNo()).Scan(&status, &attempts, &owner); err != nil {
		t.Fatal(err)
	}
	if status != "PROCESSING" || owner != "live-worker" || attempts != 1 {
		t.Fatalf("task = %s/%s/%d, want PROCESSING/live-worker/1", status, owner, attempts)
	}
	if payment.refundCalls != 0 {
		t.Fatalf("payment calls = %d, want 0", payment.refundCalls)
	}
	if order.blockCalls != 1 {
		t.Fatalf("admission calls = %d, want 1", order.blockCalls)
	}
}

// TestOpsReplayAfterSaleScannerSkipsFailedTask: the refund scanner/worker must
// not reopen a FAILED_PERMANENT task. An explicit Refund RPC is a separate path
// (ADR 0007-amd1 §4.1: no code guard; an explicit new request may reopen the
// task; accepted known limitation, owner lead, expiry 2026-12-31; AC-27
// overall remains 有引用 until a separate change tightens it).
func TestOpsReplayAfterSaleScannerSkipsFailedTask(t *testing.T) {
	ctx := context.Background()
	db := afterSaleTestDB(t)
	svc, order, payment, _ := newAfterSaleTestService(t, db, "PAID")
	as := createAfterSale(t, svc, typeRefundOnly, 600)
	approveAfterSale(t, svc, as.GetAfterSaleNo(), 600)
	order.blockErr = apperr.Unavailable("order temporarily unavailable", nil)
	_, _ = svc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: as.GetAfterSaleNo()})
	if _, err := db.Exec(`UPDATE after_sale_refund_tasks
		SET status = 'FAILED_PERMANENT', lease_owner = '', lease_until = NULL, attempts = 8, last_error = 'permanent'
		WHERE after_sale_no = ?`, as.GetAfterSaleNo()); err != nil {
		t.Fatalf("set FAILED_PERMANENT: %v", err)
	}
	order.blockErr = nil
	runRefundBatch(ctx, db, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	var status string
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no = ?`, as.GetAfterSaleNo()).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "FAILED_PERMANENT" {
		t.Fatalf("task = %s, want FAILED_PERMANENT", status)
	}
	if payment.refundCalls != 0 {
		t.Fatalf("payment calls = %d, want 0", payment.refundCalls)
	}
	if order.blockCalls != 1 {
		t.Fatalf("admission calls = %d, want 1", order.blockCalls)
	}
}
