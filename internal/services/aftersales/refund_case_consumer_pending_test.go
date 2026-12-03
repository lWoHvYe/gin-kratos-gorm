package aftersales

import (
	"context"
	"encoding/json"
	"testing"
)

func TestApplyRefundCaseResultAppliesPendingBreakdown(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-PEND", typeRefundOnly, statusRefunding, restockNone, true)
	refunds, _ := json.Marshal([]lineRefund{{LineNo: 1, SkuID: 1, Quantity: 1, AmountCent: 100, RefundedCent: 100}})
	if _, err := db.Exec(`INSERT INTO after_sale_refund_cases
		(after_sale_no, case_id, state, refund_cent, goods_cent, freight_cent, rule_id, refunds_json)
		VALUES ('AS-PEND','AS-PEND','PENDING',100,100,0,'RULE',?)`, refunds); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE after_sale_refund_tasks SET status=? WHERE after_sale_no='AS-PEND'`, taskProcessing); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	if err := svc.applyRefundCaseResult(context.Background(), "AS-PEND", "SUCCEEDED", []string{"RFD-P"}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var refunded, pending int64
	if err := db.QueryRow(`SELECT refunded_amount_cent, pending_quantity FROM after_sale_line_ledger WHERE order_no='ORD-ZERO' AND line_no=1`).
		Scan(&refunded, &pending); err != nil {
		t.Fatal(err)
	}
	if refunded != 100 || pending != 0 {
		t.Fatalf("ledger = %d/%d", refunded, pending)
	}
	var total int64
	if err := db.QueryRow(`SELECT total_cent FROM after_sale_refund_breakdowns WHERE after_sale_no='AS-PEND'`).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != 100 {
		t.Fatalf("breakdown = %d", total)
	}
	var state, taskStatus string
	if err := db.QueryRow(`SELECT state FROM after_sale_refund_cases WHERE after_sale_no='AS-PEND'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no='AS-PEND'`).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if state != "APPLIED" || taskStatus != taskDone {
		t.Fatalf("state/task = %s/%s", state, taskStatus)
	}
}
