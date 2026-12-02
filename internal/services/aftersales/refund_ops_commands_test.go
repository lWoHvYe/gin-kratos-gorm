package aftersales

import (
	"context"
	"database/sql"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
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

func TestRefundTaskCommandRearmLeaseAndCommit(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-1", taskPending, "", time.Time{}, 3)
	svc := &Service{db: db}
	ctx := context.Background()

	prep, err := svc.Prepare(ctx, &pb.RefundTaskCommandRequest{OpId: "OP-1", RefundId: "AS-1", Action: "REARM"})
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if prep.GetStatus() != taskPending || prep.GetLeaseOwner() != "OP-1" || !prep.GetApplied() {
		t.Fatalf("prepare reply = %+v", prep)
	}
	var attempts int
	if err := db.QueryRow(`SELECT attempts FROM after_sale_refund_tasks WHERE after_sale_no='AS-1'`).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if attempts != 0 {
		t.Fatalf("attempts = %d, want 0", attempts)
	}
	// Same op is idempotent and does not re-apply.
	again, err := svc.Prepare(ctx, &pb.RefundTaskCommandRequest{OpId: "OP-1", RefundId: "AS-1", Action: "REARM"})
	if err != nil {
		t.Fatalf("idempotent prepare: %v", err)
	}
	if again.GetApplied() {
		t.Fatal("idempotent prepare re-applied")
	}
	commit, err := svc.Commit(ctx, &pb.RefundTaskCommandRequest{OpId: "OP-1", RefundId: "AS-1", Action: "REARM"})
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if commit.GetLeaseOwner() != "" || commit.GetStatus() != taskPending {
		t.Fatalf("commit reply = %+v", commit)
	}
}

func TestRefundTaskCommandAbandonClearsLease(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-2", taskPending, "", time.Time{}, 1)
	svc := &Service{db: db}
	reply, err := svc.Prepare(context.Background(), &pb.RefundTaskCommandRequest{
		OpId: "OP-2", RefundId: "AS-2", Action: "ABANDON",
	})
	if err != nil {
		t.Fatalf("abandon prepare: %v", err)
	}
	if reply.GetStatus() != taskFailed || reply.GetLeaseOwner() != "" {
		t.Fatalf("abandon reply = %+v", reply)
	}
}

func TestRefundTaskCommandRejectsTerminalAndActiveLease(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-DONE", taskDone, "", time.Time{}, 0)
	seedRefundTask(t, db, "AS-FAIL", taskFailed, "", time.Time{}, 0)
	seedRefundTask(t, db, "AS-LEASED", taskPending, "OTHER", time.Now().Add(time.Minute), 1)
	svc := &Service{db: db}
	for _, id := range []string{"AS-DONE", "AS-FAIL", "AS-LEASED"} {
		_, err := svc.Prepare(context.Background(), &pb.RefundTaskCommandRequest{
			OpId: "OP-" + id, RefundId: id, Action: "REARM",
		})
		if !apperr.IsCode(err, apperr.CodeConflict) {
			t.Fatalf("%s prepare = %v, want conflict", id, err)
		}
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
