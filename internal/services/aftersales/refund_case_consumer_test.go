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
	if _, err := db.Exec(`INSERT INTO after_sale_amount_ledger
		(order_no, captured_cent, consumed_cent, source, version) VALUES ('ORD-ZERO', 100, 100, 'payment', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO after_sale_refund_cases
		(after_sale_no, case_id, state, refund_cent, goods_cent, freight_cent, rule_id, refunds_json)
		VALUES ('AS-CASE','AS-CASE','PENDING',100,100,0,'RULE','[]')`); err != nil {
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

func TestApplyRefundCaseResultRequiresPending(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-NOPEND", typeRefundOnly, statusRefunding, restockNone, true)
	if _, err := db.Exec(`UPDATE after_sales SET effective_amount_cent = 100 WHERE after_sale_no = 'AS-NOPEND'`); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	if err := svc.applyRefundCaseResult(context.Background(), "AS-NOPEND", "SUCCEEDED", []string{"RFD-X"}); err == nil {
		t.Fatal("missing pending breakdown must be rejected")
	}
}

func TestApplyRefundCaseResultFailedReleasesReservation(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-CASE-F2", typeRefundOnly, statusRefunding, restockNone, true)
	if _, err := db.Exec(`UPDATE after_sales SET effective_amount_cent = 100 WHERE after_sale_no = 'AS-CASE-F2'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO after_sale_amount_ledger
		(order_no, captured_cent, consumed_cent, source, version) VALUES ('ORD-ZERO', 100, 100, 'payment', 1)`); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	if err := svc.applyRefundCaseResult(context.Background(), "AS-CASE-F2", "FAILED_PERMANENT", nil); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var state string
	var consumed int64
	if err := db.QueryRow(`SELECT amount_state FROM after_sales WHERE after_sale_no='AS-CASE-F2'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT consumed_cent FROM after_sale_amount_ledger WHERE order_no='ORD-ZERO'`).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if state != amountReleased || consumed != 0 {
		t.Fatalf("failed failure release = %s/%d", state, consumed)
	}
	// At-least-once duplicate delivery is a no-op.
	if err := svc.applyRefundCaseResult(context.Background(), "AS-CASE-F2", "FAILED_PERMANENT", nil); err != nil {
		t.Fatalf("duplicate failure delivery: %v", err)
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

func TestApplyRefundCaseResultRejectsNonRefunding(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-REJECTED", typeRefundOnly, statusRejected, restockNone, true)
	svc := &Service{db: db}
	if err := svc.applyRefundCaseResult(context.Background(), "AS-REJECTED", "SUCCEEDED", []string{"RFD-R"}); err == nil {
		t.Fatal("non-REFUNDING after-sale must not be completed by a refund case")
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM after_sales WHERE after_sale_no='AS-REJECTED'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != statusRejected {
		t.Fatalf("terminal state overwritten: %s", status)
	}
}
