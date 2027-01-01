package aftersales

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func refundOpsCommandDB(t *testing.T) *sql.DB {
	t.Helper()
	db := afterSaleTestDB(t)
	if _, err := db.Exec(`DROP TABLE IF EXISTS refund_ops_task_commands`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS refund_ops_task_commands (
		op_id VARCHAR(64) NOT NULL, refund_id VARCHAR(128) NOT NULL,
		action VARCHAR(16) NOT NULL, branch VARCHAR(16) NOT NULL,
		applied_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		PRIMARY KEY (op_id, branch),
		CONSTRAINT chk_task_action CHECK (action IN ('REARM','ABANDON','REPLAY')),
		CONSTRAINT chk_task_branch CHECK (branch IN ('APPLY')))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM refund_ops_task_commands`); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedRefundTask(t *testing.T, db *sql.DB, refundID, status, owner string, lease time.Time, attempts int) {
	t.Helper()
	var leaseArg any
	if !lease.IsZero() {
		leaseArg = lease
	}
	if _, err := db.Exec(`INSERT INTO after_sale_refund_tasks
		(after_sale_no, status, attempts, last_error, lease_owner, lease_until, created_at, updated_at)
		VALUES (?,?,?,'',?,?,NOW(3),NOW(3))`, refundID, status, attempts, owner, leaseArg); err != nil {
		t.Fatal(err)
	}
}

func TestRefundTaskCommandPrecheck(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-PRE", "PROCESSING", "worker", time.Now().Add(time.Minute), 2)
	svc := &Service{db: db}
	reply, err := svc.Precheck(context.Background(), &pb.RefundTaskPrecheckRequest{RefundId: "AS-PRE"})
	if err != nil {
		t.Fatalf("precheck: %v", err)
	}
	if reply.GetStatus() != "PROCESSING" || reply.GetLeaseOwner() != "worker" {
		t.Fatalf("precheck reply = %+v", reply)
	}
}

func TestRefundTaskReplayRestoresAutomaticFailure(t *testing.T) {
	db := refundOpsCommandDB(t)
	ctx := context.Background()
	seedRefundTask(t, db, "AS-REPLAY", taskFailed, "", time.Time{}, 8)
	if _, err := db.Exec(`INSERT INTO after_sales
		(after_sale_no, order_no, user_id, ` + "`type`" + `, status, amount_cent, effective_amount_cent, amount_state)
		VALUES ('AS-REPLAY','ORD-REPLAY',1,'REFUND','REFUNDING',100,100,'RELEASED')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO after_sale_amount_ledger
		(order_no, captured_cent, consumed_cent, source) VALUES ('ORD-REPLAY',100,0,'payment')`); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	reply, err := svc.applyRefundTaskCommand(ctx, "OP-REPLAY", "AS-REPLAY", "REPLAY")
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetStatus() != taskPending || reply.GetAmountState() != amountConsumed {
		t.Fatalf("reply = %+v", reply)
	}
	var status string
	var attempts int
	if err := db.QueryRow(`SELECT status, attempts FROM after_sale_refund_tasks WHERE after_sale_no='AS-REPLAY'`).
		Scan(&status, &attempts); err != nil {
		t.Fatal(err)
	}
	if status != taskPending || attempts != 0 {
		t.Fatalf("task = %s/%d", status, attempts)
	}
	var consumed int64
	var amountState string
	if err := db.QueryRow(`SELECT consumed_cent FROM after_sale_amount_ledger WHERE order_no='ORD-REPLAY'`).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT amount_state FROM after_sales WHERE after_sale_no='AS-REPLAY'`).Scan(&amountState); err != nil {
		t.Fatal(err)
	}
	if consumed != 100 || amountState != amountConsumed {
		t.Fatalf("ledger/state = %d/%s", consumed, amountState)
	}
}

func TestRefundTaskReplayRejectsAbandonCreated(t *testing.T) {
	db := refundOpsCommandDB(t)
	ctx := context.Background()
	seedRefundTask(t, db, "AS-ABANDON", taskFailed, "", time.Time{}, 8)
	if _, err := db.Exec(`INSERT INTO after_sales
		(after_sale_no, order_no, user_id, ` + "`type`" + `, status, amount_cent, effective_amount_cent, amount_state)
		VALUES ('AS-ABANDON','ORD-ABANDON',1,'REFUND','REFUNDING',100,100,'CONSUMED')`); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	if _, err := svc.applyRefundTaskCommand(ctx, "OP-ABANDON", "AS-ABANDON", "REPLAY"); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("abandon replay err = %v, want CONFLICT", err)
	}
}
