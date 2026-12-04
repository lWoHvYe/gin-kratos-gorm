package payment

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func refundExecutorTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := paymentTestDB(t)
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "payment", "0013_refund_executions.sql"))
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
			t.Fatalf("apply refund execution migration: %v", err)
		}
	}
	for _, table := range []string{"payment_refunds", "payment_refund_executions"} {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func seedCapturedIntent(t *testing.T, db *sql.DB, paymentNo string, amount int64) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO payment_intents
		(payment_no, order_no, user_id, amount_cent, captured_cent, refunded_cent, status, expires_at)
		VALUES (?, 'O1', 1, ?, ?, 0, 'SUCCEEDED', NOW(3))`, paymentNo, amount, amount); err != nil {
		t.Fatal(err)
	}
}

func TestExecuteRefundCaseAtomic(t *testing.T) {
	db := refundExecutorTestDB(t)
	seedCapturedIntent(t, db, "P1", 600)
	seedCapturedIntent(t, db, "P2", 400)
	svc := New(db, nil, "", nil)
	err := svc.ExecuteRefundCase(context.Background(), RefundCaseCommand{
		CaseID: "C1", OrderNo: "O1", CommandID: "cmd-1",
		Allocations: []RefundCaseAllocation{{PaymentNo: "P1", AmountCent: 600}, {PaymentNo: "P2", AmountCent: 400}},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	var refunds, execs, outbox int
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_refunds WHERE case_id='C1'`).Scan(&refunds); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_refund_executions WHERE case_id='C1' AND state='SUCCEEDED'`).Scan(&execs); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='refund.executed'`).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if refunds != 2 || execs != 1 || outbox != 1 {
		t.Fatalf("refunds=%d execs=%d outbox=%d", refunds, execs, outbox)
	}
	var refunded int64
	if err := db.QueryRow(`SELECT refunded_cent FROM payment_intents WHERE payment_no='P1'`).Scan(&refunded); err != nil {
		t.Fatal(err)
	}
	if refunded != 600 {
		t.Fatalf("P1 refunded = %d", refunded)
	}
	// Idempotent replay.
	if err := svc.ExecuteRefundCase(context.Background(), RefundCaseCommand{
		CaseID: "C1", OrderNo: "O1", CommandID: "cmd-1",
		Allocations: []RefundCaseAllocation{{PaymentNo: "P1", AmountCent: 600}, {PaymentNo: "P2", AmountCent: 400}},
	}); err != nil {
		t.Fatalf("replay: %v", err)
	}
}

func TestExecuteRefundCaseRollsBackAllOnOneFailure(t *testing.T) {
	db := refundExecutorTestDB(t)
	seedCapturedIntent(t, db, "P1", 600)
	seedCapturedIntent(t, db, "P2", 100)
	svc := New(db, nil, "", nil)
	err := svc.ExecuteRefundCase(context.Background(), RefundCaseCommand{
		CaseID: "C2", OrderNo: "O1", CommandID: "cmd-2",
		Allocations: []RefundCaseAllocation{{PaymentNo: "P1", AmountCent: 600}, {PaymentNo: "P2", AmountCent: 400}},
	})
	if err == nil {
		t.Fatal("over-refund unexpectedly succeeded")
	}
	var refunds, execs, failedEvents int
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_refunds WHERE case_id='C2'`).Scan(&refunds); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_refund_executions WHERE case_id='C2' AND state='FAILED_PERMANENT'`).Scan(&execs); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id='C2' AND event_type='refund.failed'`).Scan(&failedEvents); err != nil {
		t.Fatal(err)
	}
	if refunds != 0 || execs != 1 || failedEvents != 1 {
		t.Fatalf("refunds=%d failed_execs=%d failed_events=%d", refunds, execs, failedEvents)
	}
}
