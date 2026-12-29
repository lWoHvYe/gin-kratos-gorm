package seckill

import (
	"context"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/mq"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// The InvalidArgument failure transition is published-then-conditionally-
// failed: while the DLQ publish fails the qualification stays ORDERING with no
// FAILED, and only the successful DLQ record permits the conditional FAILED.
func TestSeckillWorkerInvalidArgumentFailsOnlyAfterDLQPublish(t *testing.T) {
	shortenWorkerRecoveryRetryDelay(t)
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orders.setError(status.Error(codes.InvalidArgument, "injected invalid order request"))

	failing := &failingDLQJetStream{JetStreamContext: h.client.JS}
	original := h.svc.mq
	h.svc.mq = &mq.Client{Conn: original.Conn, JS: failing}
	t.Cleanup(func() { h.svc.mq = original })

	succeededBefore := seckillOrderSucceededCount(t)
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))

	h.svc.handleCommand(context.Background(), msg)
	assertNumAckPendingStays(t, sub, 1)
	if failing.failures() == 0 {
		t.Fatal("test did not reach the failing DLQ publish")
	}
	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "", "", versionBefore+1, false)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed while the DLQ record was not written")
	}

	h.svc.mq = original
	retry := fetchWorkerMsg(t, sub, 5*time.Second)
	h.svc.handleCommand(context.Background(), retry)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "FAILED", "", "", versionBefore+2, true)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after an InvalidArgument failure")
	}
	if calls := orders.callCount(); calls != 2 {
		t.Fatalf("order create calls = %d, want 2", calls)
	}
	if calls := orders.getCallCount(); calls != 2 {
		t.Fatalf("order read calls = %d, want 2", calls)
	}
	if calls := payments.callCount(); calls != 0 {
		t.Fatalf("payment calls = %d, want 0", calls)
	}
}

// A healthy DLQ write for a non-InvalidArgument create error leaves the
// qualification ORDERING: DLQ success alone never sets FAILED.
func TestSeckillWorkerNonInvalidArgumentDLQLeavesOrdering(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orders.setError(status.Error(codes.FailedPrecondition, "injected failed precondition"))
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "", "", versionBefore+1, true)
	_, errText, ok := dlqRecordFor(t, h, activityID)
	if !ok || errText == "" {
		t.Fatalf("DLQ record present=%v error=%q, want a diagnostic record", ok, errText)
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after a dead-lettered create failure")
	}
	if orders.callCount() != 1 || orders.getCallCount() != 1 || payments.callCount() != 0 {
		t.Fatalf("RPC calls order_create=%d order_read=%d payment=%d, want 1/1/0",
			orders.callCount(), orders.getCallCount(), payments.callCount())
	}
}

// The conditional FAILED transition also requires empty order_no: a stored
// deterministic order number plus Order NotFound cannot be turned into FAILED.
func TestSeckillWorkerFailedTransitionRequiresEmptyOrderNo(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ORDERING")
	orderNo := id.OrderForSeckill(tokenHash)
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications SET order_no=? WHERE token_hash=?`, orderNo, tokenHash); err != nil {
		t.Fatalf("seed deterministic order_no: %v", err)
	}
	orders.setError(status.Error(codes.InvalidArgument, "injected invalid order request"))
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore, true)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after a blocked FAILED transition")
	}
	if orders.callCount() != 1 || orders.getCallCount() != 1 || payments.callCount() != 0 {
		t.Fatalf("RPC calls order_create=%d order_read=%d payment=%d, want 1/1/0",
			orders.callCount(), orders.getCallCount(), payments.callCount())
	}
}
