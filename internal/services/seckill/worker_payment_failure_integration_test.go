package seckill

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/id"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateIntent failures after the Order exists never set FAILED: the
// qualification stays ORDERING with its persisted order_no and reaches the DLQ
// while the Order is still PENDING_PAYMENT.
func TestSeckillWorkerCreateIntentFailureAfterOrderSuccessStaysOrdering(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{name: "not_found", err: status.Error(codes.NotFound, "injected payment not found")},
		{name: "forbidden", err: status.Error(codes.PermissionDenied, "injected payment forbidden")},
		{name: "invalid_argument", err: status.Error(codes.InvalidArgument, "injected payment invalid")},
		{name: "unknown", err: status.Error(codes.Unknown, "injected payment unknown")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualification(t, "ISSUED")
			orderNo := id.OrderForSeckill(tokenHash)
			orders.setGetOrder(workerRecoveryOrder(orderNo, "PENDING_PAYMENT"))
			paymentErr := tc.err
			payments.setCreateHook(func(_ context.Context, in *pb.CreateIntentRequest) (*pb.Intent, error) {
				var gotStatus, gotOrderNo string
				var gotVersion int64
				if err := h.env.db.QueryRow(`SELECT status, order_no, version FROM seckill_qualifications WHERE token_hash=?`,
					tokenHash).Scan(&gotStatus, &gotOrderNo, &gotVersion); err != nil {
					t.Errorf("read qualification inside payment RPC: %v", err)
					return nil, err
				}
				if gotStatus != "ORDERING" || gotOrderNo != orderNo || gotVersion != 3 {
					t.Errorf("qualification at payment RPC = status:%q order_no:%q version:%d, want ORDERING/%q/3",
						gotStatus, gotOrderNo, gotVersion, orderNo)
				}
				if in.GetOrderNo() != orderNo {
					t.Errorf("payment requested for order %q, want %q", in.GetOrderNo(), orderNo)
				}
				return nil, paymentErr
			})
			h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), msg)
			waitNumAckPendingZero(t, sub)

			assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore+2, true)
			_, errText, ok := dlqRecordFor(t, h, activityID)
			if !ok || !strings.Contains(errText, "injected payment") {
				t.Fatalf("DLQ record present=%v error=%q, want the payment failure text", ok, errText)
			}
			assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
			if got := seckillOrderSucceededCount(t); got != succeededBefore {
				t.Fatalf("succeeded counter changed after a payment failure")
			}
			if orders.callCount() != 1 {
				t.Fatalf("order create calls = %d, want 1", orders.callCount())
			}
			if orders.getCallCount() != 1 {
				t.Fatalf("order read calls = %d, want 1 for payment-stage resolution", orders.getCallCount())
			}
			if payments.callCount() != 1 {
				t.Fatalf("payment calls = %d, want 1", payments.callCount())
			}
			if payments.listCallCount() != 0 {
				t.Fatalf("payment list calls = %d, want 0", payments.listCallCount())
			}
		})
	}
}

// When payment preparation fails but Order authority is CANCELLED, the worker
// compensates the Redis admission mirror first, records CANCELLED only after
// that success, and ACKs without releasing Inventory.
func TestSeckillWorkerCreateIntentFailureOrderCancelledCompensatesThenCancels(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orderNo := id.OrderForSeckill(tokenHash)
	orders.setGetOrder(workerRecoveryOrder(orderNo, "CANCELLED"))
	paymentErr := status.Error(codes.FailedPrecondition, "injected payment failure")
	payments.setCreateHook(func(_ context.Context, in *pb.CreateIntentRequest) (*pb.Intent, error) {
		var gotStatus, gotOrderNo string
		var gotVersion int64
		if err := h.env.db.QueryRow(`SELECT status, order_no, version FROM seckill_qualifications WHERE token_hash=?`,
			tokenHash).Scan(&gotStatus, &gotOrderNo, &gotVersion); err != nil {
			t.Errorf("read qualification inside payment RPC: %v", err)
			return nil, err
		}
		if gotStatus != "ORDERING" || gotOrderNo != orderNo || gotVersion != 3 {
			t.Errorf("qualification at payment RPC = status:%q order_no:%q version:%d, want ORDERING/%q/3",
				gotStatus, gotOrderNo, gotVersion, orderNo)
		}
		return nil, paymentErr
	})
	h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "CANCELLED", orderNo, "", versionBefore+3, false)
	assertWorkerRecoveryMirrorCompensated(t, h, activityID, tokenHash)
	if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
		t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
	}
	if orders.callCount() != 1 {
		t.Fatalf("order create calls = %d, want 1", orders.callCount())
	}
	if orders.getCallCount() != 1 {
		t.Fatalf("order read calls = %d, want 1", orders.getCallCount())
	}
	if payments.callCount() != 1 {
		t.Fatalf("payment calls = %d, want 1", payments.callCount())
	}
}

// A paid-like Order after payment failure projects ORDERED with the best
// effort effective payment number and ACKs; it never compensates Redis/stock.
func TestSeckillWorkerCreateIntentFailureOrderPaidProjectsOrdered(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orderNo := id.OrderForSeckill(tokenHash)
	orders.setGetOrder(workerRecoveryOrder(orderNo, "PAID"))
	paymentErr := status.Error(codes.FailedPrecondition, "injected payment failure")
	payments.setCreateHook(func(_ context.Context, _ *pb.CreateIntentRequest) (*pb.Intent, error) {
		return nil, paymentErr
	})
	payments.setIntents([]*pb.Intent{
		{PaymentNo: "PAY-DUP-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100, NonEffective: true},
		{PaymentNo: "PAY-PAID-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100},
	})
	h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERED", orderNo, "PAY-PAID-"+orderNo, versionBefore+3, false)
	assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
	if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
		t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
	}
	if orders.callCount() != 1 || orders.getCallCount() != 1 {
		t.Fatalf("RPC calls order_create=%d order_read=%d, want 1/1", orders.callCount(), orders.getCallCount())
	}
	if payments.callCount() != 1 || payments.listCallCount() != 1 {
		t.Fatalf("RPC calls payment_create=%d payment_list=%d, want 1/1", payments.callCount(), payments.listCallCount())
	}
}

// Order disappearance and unreadable Order authority after a payment failure
// keep the qualification ORDERING; they never set FAILED and never compensate
// or release stock.
func TestSeckillWorkerPaymentFailureOrderLookupUnresolvedStaysOrdering(t *testing.T) {
	t.Run("lookup_not_found", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualification(t, "ISSUED")
		orderNo := id.OrderForSeckill(tokenHash)
		payments.setError(status.Error(codes.FailedPrecondition, "injected payment failure"))
		h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore+2, true)
		assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
		if orders.getCallCount() != 1 {
			t.Fatalf("order read calls = %d, want 1", orders.getCallCount())
		}
	})
	t.Run("lookup_read_denied", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualification(t, "ISSUED")
		orderNo := id.OrderForSeckill(tokenHash)
		orders.setGetError(status.Error(codes.PermissionDenied, "injected order read denied"))
		payments.setError(status.Error(codes.FailedPrecondition, "injected payment failure"))
		h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore+2, true)
		assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
		if orders.getCallCount() != 1 {
			t.Fatalf("order read calls = %d, want 1", orders.getCallCount())
		}
	})
	t.Run("lookup_transient_exhausts", func(t *testing.T) {
		shortenWorkerRecoveryRetryDelay(t)
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualification(t, "ISSUED")
		orderNo := id.OrderForSeckill(tokenHash)
		orders.setGetError(status.Error(codes.Internal, "injected order read internal failure"))
		payments.setError(status.Error(codes.FailedPrecondition, "injected payment failure"))
		h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)
		succeededBefore := seckillOrderSucceededCount(t)

		sub, first := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), first)
		for delivery := 2; delivery <= seckillWorkerMaxDeliver; delivery++ {
			msg := fetchWorkerMsg(t, sub, 5*time.Second)
			h.svc.handleCommand(context.Background(), msg)
		}
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore+2, true)
		assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
		if got := seckillOrderSucceededCount(t); got != succeededBefore {
			t.Fatalf("succeeded counter changed after unresolved order reads")
		}
		if calls := orders.getCallCount(); calls != int(seckillWorkerMaxDeliver) {
			t.Fatalf("order read calls = %d, want %d", calls, seckillWorkerMaxDeliver)
		}
		if calls := payments.callCount(); calls != int(seckillWorkerMaxDeliver) {
			t.Fatalf("payment calls = %d, want %d", calls, seckillWorkerMaxDeliver)
		}
	})
}

// A cancellation whose Redis compensation fails keeps ORDERING retryable; only
// a later successful compensation may record CANCELLED and ACK.
func TestSeckillWorkerCompensationFailureKeepsOrderingRetryable(t *testing.T) {
	shortenWorkerRecoveryRetryDelay(t)
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orderNo := id.OrderForSeckill(tokenHash)
	orders.setGetOrder(workerRecoveryOrder(orderNo, "CANCELLED"))
	payments.setError(status.Error(codes.FailedPrecondition, "injected payment failure"))
	h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	originalCache := h.svc.cache
	badCache := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:1", DialTimeout: 50 * time.Millisecond, ReadTimeout: 50 * time.Millisecond,
		WriteTimeout: 50 * time.Millisecond, MaxRetries: -1,
	})
	t.Cleanup(func() { _ = badCache.Close() })
	h.svc.cache = badCache
	t.Cleanup(func() { h.svc.cache = originalCache })

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	assertNumAckPendingStays(t, sub, 1)
	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore+2, false)
	assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after a failed compensation")
	}

	h.svc.cache = originalCache
	retry := fetchWorkerMsg(t, sub, 5*time.Second)
	h.svc.handleCommand(context.Background(), retry)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "CANCELLED", orderNo, "", versionBefore+3, false)
	assertWorkerRecoveryMirrorCompensated(t, h, activityID, tokenHash)
	if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
		t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
	}
	if calls := orders.getCallCount(); calls != 2 {
		t.Fatalf("order read calls = %d, want 2", calls)
	}
	if calls := payments.callCount(); calls != 2 {
		t.Fatalf("payment calls = %d, want 2", calls)
	}
}

func installWorkerOrderedPaymentFailureTrigger(t *testing.T, h *workerHarness, paymentNo string) {
	t.Helper()
	stmt := fmt.Sprintf(`CREATE TRIGGER seckill_worker_mark_fail BEFORE UPDATE ON seckill_qualifications
		FOR EACH ROW BEGIN
			IF NEW.status = 'ORDERED' AND NEW.payment_no = '%s' THEN
				SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'injected mark ordered failure';
			END IF;
		END`, paymentNo)
	if _, err := h.env.db.Exec(stmt); err != nil {
		t.Fatalf("create payment-specific failure trigger: %v", err)
	}
}

// A markOrdered failure that survives all deliveries resolves the Order
// authority: pending stays ORDERING+DLQ; cancelled compensates then CANCELLED;
// paid-like projects ORDERED. None of these ever sets FAILED.
func TestSeckillWorkerMarkOrderedTerminalFailureResolvesFromOrder(t *testing.T) {
	cases := []struct {
		name             string
		orderStatus      string
		paidIntent       bool
		wantStatus       string
		wantPaymentNo    string
		wantCompensated  bool
		wantDLQ          bool
		wantSucceeded    bool
		wantVersionDelta int64
		wantListCalls    int
	}{
		{name: "pending", orderStatus: "PENDING_PAYMENT", wantStatus: "ORDERING", wantDLQ: true, wantVersionDelta: 2},
		{name: "cancelled", orderStatus: "CANCELLED", wantStatus: "CANCELLED", wantCompensated: true, wantSucceeded: true, wantVersionDelta: 3},
		{name: "paid", orderStatus: "PAID", paidIntent: true, wantStatus: "ORDERED", wantSucceeded: true, wantVersionDelta: 3, wantListCalls: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			shortenWorkerRecoveryRetryDelay(t)
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualification(t, "ISSUED")
			orderNo := id.OrderForSeckill(tokenHash)
			payments.paymentNo = "PAY-CREATE"
			installWorkerOrderedPaymentFailureTrigger(t, h, "PAY-CREATE")
			orders.setGetOrder(workerRecoveryOrder(orderNo, tc.orderStatus))
			wantPaymentNo := ""
			if tc.paidIntent {
				payments.setIntents([]*pb.Intent{{PaymentNo: "PAY-PAID-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100}})
				wantPaymentNo = "PAY-PAID-" + orderNo
			}
			h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, first := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), first)
			for delivery := 2; delivery <= seckillWorkerMaxDeliver; delivery++ {
				msg := fetchWorkerMsg(t, sub, 5*time.Second)
				h.svc.handleCommand(context.Background(), msg)
			}
			waitNumAckPendingZero(t, sub)

			assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, tc.wantStatus, orderNo, wantPaymentNo, versionBefore+tc.wantVersionDelta, tc.wantDLQ)
			if tc.wantCompensated {
				assertWorkerRecoveryMirrorCompensated(t, h, activityID, tokenHash)
			} else {
				assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore+boolFloat(tc.wantSucceeded) {
				t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+boolFloat(tc.wantSucceeded))
			}
			if calls := orders.callCount(); calls != int(seckillWorkerMaxDeliver) {
				t.Fatalf("order create calls = %d, want %d", calls, seckillWorkerMaxDeliver)
			}
			if calls := orders.getCallCount(); calls != 1 {
				t.Fatalf("order read calls = %d, want 1 at the terminal delivery", calls)
			}
			if calls := payments.callCount(); calls != int(seckillWorkerMaxDeliver) {
				t.Fatalf("payment calls = %d, want %d", calls, seckillWorkerMaxDeliver)
			}
			if calls := payments.listCallCount(); calls != tc.wantListCalls {
				t.Fatalf("payment list calls = %d, want %d", calls, tc.wantListCalls)
			}
		})
	}
}
