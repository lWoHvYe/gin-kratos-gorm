package order

import (
	"context"
	"testing"
)

func TestBackfillRefundLedgerTCCAndAfterSale(t *testing.T) {
	db := orderTestDB(t)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO refund_batches (batch_id, source, order_no, payment_no, attempt_seq, state)
		VALUES ('tcc:PAY-BF:1','tcc','ORD-BF','PAY-BF',1,'DONE')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO refund_applications
		(refund_id,batch_id,source,order_no,group_no,amount_cent,goods_cent,state,admission_result)
		VALUES ('tcc:PAY-BF:G1','tcc:PAY-BF:1','tcc','ORD-BF','G1',6000,6000,'DONE','PRE_SHIP_REVOKED'),
		       ('tcc:PAY-BF:G2','tcc:PAY-BF:1','tcc','ORD-BF','G2',4000,4000,'DONE','PRE_SHIP_REVOKED')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO refund_applications
		(refund_id,source,order_no,amount_cent,goods_cent,state,admission_result)
		VALUES ('AS-BF','aftersale','ORD-BF',1000,1000,'DONE','PRE_SHIP_REVOKED')`); err != nil {
		t.Fatal(err)
	}
	rep, err := BackfillRefundLedger(ctx, db, true)
	if err != nil {
		t.Fatalf("dry: %v", err)
	}
	if rep.Applications != 3 || rep.Batches != 1 || rep.Cases != 4 {
		t.Fatalf("dry report = %+v", rep)
	}
	rep, err = BackfillRefundLedger(ctx, db, false)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(rep.Mismatches) != 0 {
		t.Fatalf("parity = %v", rep.Mismatches)
	}
	var parent, child string
	if err := db.QueryRow(`SELECT state FROM refund_cases WHERE case_id='tcc:PAY-BF:1'`).Scan(&parent); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT state FROM refund_cases WHERE case_id='tcc:PAY-BF:G1'`).Scan(&child); err != nil {
		t.Fatal(err)
	}
	if parent != refundCaseDone || child != refundCaseSucceeded {
		t.Fatalf("parent/child = %s/%s", parent, child)
	}
	var as string
	if err := db.QueryRow(`SELECT state FROM refund_cases WHERE case_id='AS-BF'`).Scan(&as); err != nil {
		t.Fatal(err)
	}
	if as != refundCaseSucceeded {
		t.Fatalf("after-sale = %s", as)
	}
	// Idempotent replay.
	if _, err := BackfillRefundLedger(ctx, db, false); err != nil {
		t.Fatalf("replay: %v", err)
	}
}
