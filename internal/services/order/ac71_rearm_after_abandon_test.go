package order

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// TestAC71TccNoRearmAfterAbandon covers AC-69/AC-71: after NOWB abandon the
// same refund_id must not be reopened. The runbook's guarded re-arm CAS
// returns 0 rows, and even a forced batch ADMITTING is rejected by the TCC
// driver (ensureTccApplicationTx) with 0 Payment.
func TestAC71TccNoRearmAfterAbandon(t *testing.T) {
	ctx := context.Background()
	svc, payments, _, refundID := tccReviewFixture(t, "ORD-AC71-1", "PAY-AC71-1")
	db := svc.db
	if _, err := svc.TccCancelMarkPaid(ctx, &pb.TccPaymentRequest{
		OrderNo: "ORD-AC71-1", PaymentNo: "PAY-AC71-1", PaidCent: 10000,
	}); err == nil {
		t.Fatal("expected TCC MANUAL_HOLD first")
	}
	batch := loadTccBatchRow(t, db, "ORD-AC71-1", "PAY-AC71-1")
	if batch.State != refundBatchManualHold {
		t.Fatalf("batch = %s, want MANUAL_HOLD", batch.State)
	}
	// Step 1 abandon: application is FAILED_PERMANENT; batch stays MANUAL_HOLD,
	// admission stays REVIEW_REQUIRED/PENDING_REMOTE.
	if _, err := db.Exec(`UPDATE refund_applications
		SET state = 'FAILED_PERMANENT', version = version + 1, updated_at = NOW(3)
		WHERE refund_id = ?`, refundID); err != nil {
		t.Fatalf("abandon application: %v", err)
	}

	// The runbook re-arm CAS must be a no-op once the application is abandoned.
	res, err := db.Exec(`UPDATE order_refund_admissions
		SET result = 'PENDING_REMOTE', version = version + 1, updated_at = NOW(3)
		WHERE refund_id = ? AND result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE'
		  AND NOT EXISTS (SELECT 1 FROM refund_applications
		                   WHERE refund_id = ? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`, refundID, refundID)
	if err != nil {
		t.Fatalf("guarded admission re-arm: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 0 {
		t.Fatalf("admission re-arm rows = %d, want 0", n)
	}
	res, err = db.Exec(`UPDATE refund_batches
		SET state = 'ADMITTING', version = version + 1, updated_at = NOW(3)
		WHERE batch_id = ? AND state = 'MANUAL_HOLD'
		  AND NOT EXISTS (SELECT 1 FROM refund_applications
		                   WHERE refund_id = ? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`, batch.BatchID, refundID)
	if err != nil {
		t.Fatalf("guarded batch re-arm: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 0 {
		t.Fatalf("batch re-arm rows = %d, want 0", n)
	}

	var appState, admResult, admState, batchState, commitmentState string
	if err := db.QueryRow(`SELECT state FROM refund_applications WHERE refund_id = ?`, refundID).Scan(&appState); err != nil {
		t.Fatal(err)
	}
	if appState != "FAILED_PERMANENT" {
		t.Fatalf("application = %s, want FAILED_PERMANENT", appState)
	}
	if err := db.QueryRow(`SELECT result, state FROM order_refund_admissions WHERE refund_id = ?`, refundID).
		Scan(&admResult, &admState); err != nil {
		t.Fatal(err)
	}
	if admResult != refundReviewRequired || admState != refundPending {
		t.Fatalf("admission = %s/%s, want REVIEW_REQUIRED/PENDING_REMOTE", admResult, admState)
	}
	if err := db.QueryRow(`SELECT state FROM refund_batches WHERE batch_id = ?`, batch.BatchID).Scan(&batchState); err != nil {
		t.Fatal(err)
	}
	if batchState != refundBatchManualHold {
		t.Fatalf("batch = %s, want MANUAL_HOLD", batchState)
	}
	if err := db.QueryRow(`SELECT state FROM order_refund_commitments WHERE refund_id = ?`, refundID).Scan(&commitmentState); err != nil {
		t.Fatal(err)
	}
	if commitmentState != commitmentReserved {
		t.Fatalf("commitment = %s, want RESERVED", commitmentState)
	}

	// Bypass the runbook guard: even a forced ADMITTING batch must not produce
	// a refund; the driver rejects the FAILED_PERMANENT application.
	if _, err := db.Exec(`UPDATE refund_batches
		SET state = 'ADMITTING', version = version + 1, updated_at = NOW(3)
		WHERE batch_id = ? AND state = 'MANUAL_HOLD'`, batch.BatchID); err != nil {
		t.Fatalf("force batch ADMITTING: %v", err)
	}
	before := len(payments.batchCalls)
	if _, err := svc.TccCancelMarkPaid(ctx, &pb.TccPaymentRequest{
		OrderNo: "ORD-AC71-1", PaymentNo: "PAY-AC71-1", PaidCent: 10000,
	}); err == nil {
		t.Fatal("forced re-arm after abandon was accepted")
	}
	if got := len(payments.batchCalls); got != before {
		t.Fatalf("Payment.RefundBatch calls = %d, want %d", got, before)
	}
	if err := db.QueryRow(`SELECT state FROM refund_applications WHERE refund_id = ?`, refundID).Scan(&appState); err != nil {
		t.Fatal(err)
	}
	if appState != "FAILED_PERMANENT" {
		t.Fatalf("application after forced re-arm = %s, want FAILED_PERMANENT", appState)
	}
	if err := db.QueryRow(`SELECT state FROM order_refund_commitments WHERE refund_id = ?`, refundID).Scan(&commitmentState); err != nil {
		t.Fatal(err)
	}
	if commitmentState != commitmentReserved {
		t.Fatalf("commitment after forced re-arm = %s, want RESERVED", commitmentState)
	}
}
