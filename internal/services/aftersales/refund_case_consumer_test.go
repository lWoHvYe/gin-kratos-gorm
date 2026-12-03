package aftersales

import (
	"context"
	"testing"
)

func TestApplyRefundCaseResultSucceeded(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-CASE", typeRefundOnly, statusRefunding, restockNone, true)
	if _, err := db.Exec(`UPDATE after_sales SET effective_amount_cent = 100 WHERE after_sale_no = 'AS-CASE'`); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	if err := svc.applyRefundCaseResult(context.Background(), "AS-CASE", "SUCCEEDED", []string{"RFD-1"}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var afterStatus, taskStatus, refundNo string
	var refunded int64
	if err := db.QueryRow(`SELECT status, refund_no, refunded_cent FROM after_sales WHERE after_sale_no='AS-CASE'`).
		Scan(&afterStatus, &refundNo, &refunded); err != nil {
		t.Fatal(err)
	}
	if afterStatus != statusRefunded || refundNo != "RFD-1" || refunded != 100 {
		t.Fatalf("after = %s/%s/%d", afterStatus, refundNo, refunded)
	}
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no='AS-CASE'`).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if taskStatus != taskDone {
		t.Fatalf("task = %s", taskStatus)
	}
	// Idempotent replay.
	if err := svc.applyRefundCaseResult(context.Background(), "AS-CASE", "SUCCEEDED", []string{"RFD-1"}); err != nil {
		t.Fatalf("replay: %v", err)
	}
}

func TestApplyRefundCaseResultFailed(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-CASE-F", typeRefundOnly, statusRefunding, restockNone, true)
	svc := &Service{db: db}
	if err := svc.applyRefundCaseResult(context.Background(), "AS-CASE-F", "FAILED_PERMANENT", nil); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var taskStatus string
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no='AS-CASE-F'`).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if taskStatus != taskFailed {
		t.Fatalf("task = %s", taskStatus)
	}
}
