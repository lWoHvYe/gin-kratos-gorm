package aftersales

import (
	"context"
	"database/sql"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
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
		PRIMARY KEY (op_id, branch))`); err != nil {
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
