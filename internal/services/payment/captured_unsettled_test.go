package payment

import (
	"context"
	"testing"
)

func TestCapturedUnsettledGauge(t *testing.T) {
	db := paymentTestDB(t)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS payment_settlement_tasks (
		payment_no VARCHAR(64) NOT NULL PRIMARY KEY, order_no VARCHAR(64) NOT NULL,
		state VARCHAR(16) NOT NULL DEFAULT 'PENDING', attempts INT NOT NULL DEFAULT 0,
		lease_owner VARCHAR(64) NOT NULL DEFAULT '', lease_until DATETIME(3) NULL,
		dtm_gid VARCHAR(128) NOT NULL DEFAULT '', dtm_status VARCHAR(32) NOT NULL DEFAULT '',
		last_error VARCHAR(1024) NOT NULL DEFAULT '', version BIGINT NOT NULL DEFAULT 1,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3))`); err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`DELETE FROM payment_settlement_tasks`)
	for _, row := range []struct {
		no    string
		state string
		age   string
	}{
		{"PAY-OLD", settlementPending, "31 MINUTE"},
		{"PAY-OLD-PROCESSING", settlementProcessing, "31 MINUTE"},
		{"PAY-RECENT", settlementPending, "1 MINUTE"},
		{"PAY-DONE", settlementDone, "31 MINUTE"},
		{"PAY-FAILED", settlementFailed, "1 MINUTE"},
	} {
		if _, err := db.Exec(`INSERT INTO payment_settlement_tasks
			(payment_no, order_no, state, created_at) VALUES (?, 'ORD-SLA', ?, NOW(3) - INTERVAL `+row.age+`)`,
			row.no, row.state); err != nil {
			t.Fatal(err)
		}
	}
	count, err := refreshCapturedUnsettled(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("captured unsettled = %d, want 2", count)
	}
	failed, err := refreshSettlementFailed(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if failed != 1 {
		t.Fatalf("settlement failed = %d, want 1", failed)
	}
}
