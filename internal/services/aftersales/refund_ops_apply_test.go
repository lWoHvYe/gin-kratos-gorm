package aftersales

import (
	"context"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/refundops"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func applyToken(t *testing.T, secret, opID, refundID, action string) string {
	t.Helper()
	token, err := refundops.Sign(secret, refundops.Claims{
		OpID: opID, AuthorizationID: "AUTH-" + opID, RefundID: refundID,
		Action: action, Branch: "APPLY", ExpiresAtUnix: time.Now().Add(time.Minute).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestApplyCommandRearmAndIdempotency(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-APPLY-REARM", taskPending, "", time.Time{}, 4)
	svc := &Service{db: db, refundOpsSecret: "secret"}
	ctx := context.Background()
	req := &pb.RefundTaskApplyCommandRequest{
		Token: applyToken(t, "secret", "OP-APPLY-1", "AS-APPLY-REARM", "REARM"),
		OpId:  "OP-APPLY-1", RefundId: "AS-APPLY-REARM", Action: "REARM",
	}
	reply, err := svc.ApplyCommand(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if !reply.GetApplied() || reply.GetStatus() != taskPending || reply.GetLeaseOwner() != "" {
		t.Fatalf("apply reply = %+v", reply)
	}
	var attempts int
	if err := db.QueryRow(`SELECT attempts FROM after_sale_refund_tasks WHERE after_sale_no = 'AS-APPLY-REARM'`).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if attempts != 0 {
		t.Fatalf("attempts = %d, want 0", attempts)
	}
	var branch string
	if err := db.QueryRow(`SELECT branch FROM refund_ops_task_commands WHERE op_id = 'OP-APPLY-1'`).Scan(&branch); err != nil {
		t.Fatal(err)
	}
	if branch != "APPLY" {
		t.Fatalf("branch = %q, want APPLY", branch)
	}
	again, err := svc.ApplyCommand(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if again.GetApplied() {
		t.Fatal("repeated apply was not idempotent")
	}
}

func TestApplyCommandAbandonClearsLease(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-APPLY-ABANDON", taskPending, "", time.Time{}, 2)
	svc := &Service{db: db, refundOpsSecret: "secret"}
	reply, err := svc.ApplyCommand(context.Background(), &pb.RefundTaskApplyCommandRequest{
		Token: applyToken(t, "secret", "OP-APPLY-2", "AS-APPLY-ABANDON", "ABANDON"),
		OpId:  "OP-APPLY-2", RefundId: "AS-APPLY-ABANDON", Action: "ABANDON",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reply.GetApplied() || reply.GetStatus() != taskFailed || reply.GetLeaseOwner() != "" {
		t.Fatalf("abandon reply = %+v", reply)
	}
}

func TestApplyCommandRejectsBadTokenAndState(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-APPLY-DONE", taskDone, "", time.Time{}, 0)
	seedRefundTask(t, db, "AS-APPLY-LEASE", taskPending, "OTHER", time.Now().Add(time.Minute), 1)
	seedRefundTask(t, db, "AS-APPLY-SELFLEASE", taskPending, "OP-SELFLEASE", time.Now().Add(time.Minute), 1)
	svc := &Service{db: db, refundOpsSecret: "secret"}
	ctx := context.Background()

	if _, err := svc.ApplyCommand(ctx, &pb.RefundTaskApplyCommandRequest{
		Token: "bad", OpId: "OP-BAD", RefundId: "AS-APPLY-DONE", Action: "REARM",
	}); !apperr.IsCode(err, apperr.CodeUnauthenticated) {
		t.Fatalf("bad token = %v, want unauthenticated", err)
	}
	// A token for another refund/action must not be accepted.
	if _, err := svc.ApplyCommand(ctx, &pb.RefundTaskApplyCommandRequest{
		Token: applyToken(t, "secret", "OP-MISMATCH", "AS-APPLY-DONE", "REARM"),
		OpId:  "OP-MISMATCH", RefundId: "AS-APPLY-DONE", Action: "ABANDON",
	}); !apperr.IsCode(err, apperr.CodePermissionDenied) {
		t.Fatalf("claim mismatch = %v, want forbidden", err)
	}
	for _, tc := range []struct {
		id  string
		op  string
		err apperr.Code
	}{
		{"AS-APPLY-DONE", "OP-DONE", apperr.CodeConflict},
		{"AS-APPLY-LEASE", "OP-LEASE", apperr.CodeConflict},
		{"AS-APPLY-SELFLEASE", "OP-SELFLEASE", apperr.CodeConflict},
	} {
		_, err := svc.ApplyCommand(ctx, &pb.RefundTaskApplyCommandRequest{
			Token: applyToken(t, "secret", tc.op, tc.id, "REARM"),
			OpId:  tc.op, RefundId: tc.id, Action: "REARM",
		})
		if !apperr.IsCode(err, tc.err) {
			t.Fatalf("%s apply = %v, want %v", tc.id, err, tc.err)
		}
	}
}

func TestApplyCommandFailsClosedWithoutSecret(t *testing.T) {
	db := refundOpsCommandDB(t)
	seedRefundTask(t, db, "AS-APPLY-NOSECRET", taskPending, "", time.Time{}, 0)
	svc := &Service{db: db}
	if _, err := svc.ApplyCommand(context.Background(), &pb.RefundTaskApplyCommandRequest{
		Token: applyToken(t, "secret", "OP-NOSECRET", "AS-APPLY-NOSECRET", "REARM"),
		OpId:  "OP-NOSECRET", RefundId: "AS-APPLY-NOSECRET", Action: "REARM",
	}); !apperr.IsCode(err, apperr.CodeUnauthenticated) {
		t.Fatalf("missing secret = %v, want unauthenticated", err)
	}
}
