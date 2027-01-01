package order

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// TestAC71TccTerminalSetNoRearm covers B-2: FAILED_PERMANENT, REJECTED and
// CANCELLED are all terminal; the runbook's guarded re-arm must return 0 rows
// for each and leave the admission/batch/commitment untouched.
func TestAC71TccTerminalSetNoRearm(t *testing.T) {
	ctx := context.Background()
	for _, terminal := range []string{"FAILED_PERMANENT", "REJECTED", "CANCELLED"} {
		t.Run(terminal, func(t *testing.T) {
			orderNo := "ORD-AC71-" + terminal[:3]
			paymentNo := "PAY-AC71-" + terminal[:3]
			svc, _, _, refundID := tccReviewFixture(t, orderNo, paymentNo)
			db := svc.db
			if _, err := svc.TccCancelMarkPaid(ctx, &pb.TccPaymentRequest{
				OrderNo: orderNo, PaymentNo: paymentNo, PaidCent: 10000,
			}); err == nil {
				t.Fatal("expected TCC MANUAL_HOLD first")
			}
			if _, err := db.Exec(`UPDATE refund_applications
				SET state = ?, version = version + 1, updated_at = NOW(3)
				WHERE refund_id = ?`, terminal, refundID); err != nil {
				t.Fatalf("set application terminal: %v", err)
			}
			batch := loadTccBatchRow(t, db, orderNo, paymentNo)

			res, err := db.Exec(`UPDATE order_refund_admissions
				SET result = 'PENDING_REMOTE', version = version + 1, updated_at = NOW(3)
				WHERE refund_id = ? AND result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE'
				  AND NOT EXISTS (SELECT 1 FROM refund_applications
				                   WHERE refund_id = ? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`,
				refundID, refundID)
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
				                   WHERE batch_id = ? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`,
				batch.BatchID, batch.BatchID)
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
			if appState != terminal {
				t.Fatalf("application = %s, want %s", appState, terminal)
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
		})
	}
}

// TestAC71TccMultiGroupBatchNoRearm covers B-3: a batch whose other group is
// terminal must not be re-armed by using the healthy group's refund_id.
func TestAC71TccMultiGroupBatchNoRearm(t *testing.T) {
	ctx := context.Background()
	svc, _, _, refundID := tccReviewFixture(t, "ORD-AC71-M", "PAY-AC71-M")
	db := svc.db
	if _, err := svc.TccCancelMarkPaid(ctx, &pb.TccPaymentRequest{
		OrderNo: "ORD-AC71-M", PaymentNo: "PAY-AC71-M", PaidCent: 10000,
	}); err == nil {
		t.Fatal("expected TCC MANUAL_HOLD first")
	}
	batch := loadTccBatchRow(t, db, "ORD-AC71-M", "PAY-AC71-M")
	if _, err := db.Exec(`UPDATE refund_applications
		SET state = 'FAILED_PERMANENT', version = version + 1, updated_at = NOW(3)
		WHERE refund_id = ?`, refundID); err != nil {
		t.Fatalf("abandon G1: %v", err)
	}
	g2 := tccGroupRefundID("PAY-AC71-M", "G2")
	if _, err := db.Exec(`INSERT INTO refund_applications
		(refund_id, batch_id, source, order_no, group_no, non_effective_capture,
		 amount_cent, goods_cent, freight_cent, state, admission_result, version)
		VALUES (?, ?, 'tcc', 'ORD-AC71-M', 'G2', 0, 10000, 10000, 0, 'PENDING', 'REVIEW_REQUIRED', 1)`,
		g2, batch.BatchID); err != nil {
		t.Fatalf("insert G2 application: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent, version)
		VALUES (?, 'ORD-AC71-M', 'G2', 'REVIEW_REQUIRED', 'PENDING_REMOTE', 10000, 1)`, g2); err != nil {
		t.Fatalf("insert G2 admission: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO order_refund_commitments
		(order_no, group_no, refund_id, amount_cent, state, version)
		VALUES ('ORD-AC71-M', 'G2', ?, 10000, 'RESERVED', 1)`, g2); err != nil {
		t.Fatalf("insert G2 commitment: %v", err)
	}

	res, err := db.Exec(`UPDATE refund_batches
		SET state = 'ADMITTING', version = version + 1, updated_at = NOW(3)
		WHERE batch_id = ? AND state = 'MANUAL_HOLD'
		  AND NOT EXISTS (SELECT 1 FROM refund_applications
		                   WHERE batch_id = ? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`,
		batch.BatchID, batch.BatchID)
	if err != nil {
		t.Fatalf("multi-group batch re-arm: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 0 {
		t.Fatalf("multi-group batch re-arm rows = %d, want 0", n)
	}
	var batchState, admResult, admState, commitmentState string
	if err := db.QueryRow(`SELECT state FROM refund_batches WHERE batch_id = ?`, batch.BatchID).Scan(&batchState); err != nil {
		t.Fatal(err)
	}
	if batchState != refundBatchManualHold {
		t.Fatalf("batch = %s, want MANUAL_HOLD", batchState)
	}
	if err := db.QueryRow(`SELECT result, state FROM order_refund_admissions WHERE refund_id = ?`, g2).
		Scan(&admResult, &admState); err != nil {
		t.Fatal(err)
	}
	if admResult != refundReviewRequired || admState != refundPending {
		t.Fatalf("G2 admission = %s/%s, want REVIEW_REQUIRED/PENDING_REMOTE", admResult, admState)
	}
	if err := db.QueryRow(`SELECT state FROM order_refund_commitments WHERE refund_id = ?`, g2).Scan(&commitmentState); err != nil {
		t.Fatal(err)
	}
	if commitmentState != commitmentReserved {
		t.Fatalf("G2 commitment = %s, want RESERVED", commitmentState)
	}
}
