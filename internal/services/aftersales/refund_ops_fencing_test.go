package aftersales

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/refundops"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// TestOldRefundWorkerCannotWriteAfterOpsTakeover covers the ADR-0015 §4.4
// fencing row: after a refund-ops REARM takes over an expired PROCESSING
// lease, the previous worker must not be able to release or complete the task.
func TestOldRefundWorkerCannotWriteAfterOpsTakeover(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-FENCE", "PROCESSING", "old-worker", time.Now().Add(-time.Minute), 2)
	svc := &Service{db: db, refundOpsSecret: "secret"}
	token, err := refundops.Sign("secret", refundops.Claims{
		OpID: "OP-FENCE", AuthorizationID: "AUTH-FENCE", RefundID: "AS-FENCE",
		Action: "REARM", Branch: "APPLY", ExpiresAtUnix: time.Now().Add(time.Minute).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyCommand(context.Background(), &pb.RefundTaskApplyCommandRequest{
		Token: token, OpId: "OP-FENCE", RefundId: "AS-FENCE", Action: "REARM",
	}); err != nil {
		t.Fatal(err)
	}
	var status, owner string
	var lease sql.NullTime
	if err := db.QueryRow(`SELECT status, lease_owner, lease_until FROM after_sale_refund_tasks
		WHERE after_sale_no = 'AS-FENCE'`).Scan(&status, &owner, &lease); err != nil {
		t.Fatal(err)
	}
	if status != taskPending || owner != "" || lease.Valid {
		t.Fatalf("task after ops takeover = %s/%q/%v, want PENDING/empty/NULL", status, owner, lease)
	}

	// The old worker's release is a no-op after losing the lease.
	svc.releaseRefundTask(context.Background(), "AS-FENCE", "old-worker", errors.New("old failure"))
	if err := db.QueryRow(`SELECT status, lease_owner FROM after_sale_refund_tasks
		WHERE after_sale_no = 'AS-FENCE'`).Scan(&status, &owner); err != nil {
		t.Fatal(err)
	}
	if status != taskPending || owner != "" {
		t.Fatalf("old worker release changed task to %s/%q", status, owner)
	}
	// The old worker's completion is fenced with an explicit conflict.
	if err := svc.completeRefundTask(context.Background(), "AS-FENCE", "old-worker"); err == nil {
		t.Fatal("old worker completion must fail after ops takeover")
	}
	if err := db.QueryRow(`SELECT status, lease_owner FROM after_sale_refund_tasks
		WHERE after_sale_no = 'AS-FENCE'`).Scan(&status, &owner); err != nil {
		t.Fatal(err)
	}
	if status != taskPending || owner != "" {
		t.Fatalf("old worker completion changed task to %s/%q", status, owner)
	}
}
