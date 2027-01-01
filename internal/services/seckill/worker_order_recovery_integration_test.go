package seckill

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const workerRecoveryUserID int64 = 7

func newWorkerRecoveryGRPCHarness(t *testing.T) (*workerHarness, *grpcWorkerOrderServer, *grpcWorkerPaymentServer) {
	t.Helper()
	h := newWorkerHarness(t)
	orders := &grpcWorkerOrderServer{}
	payments := &grpcWorkerPaymentServer{}
	h.svc.orders, h.svc.payment = startWorkerGRPCBoundary(t, orders, payments)
	return h, orders, payments
}

func workerRecoveryOrder(orderNo, orderStatus string) *pb.Order {
	return &pb.Order{OrderNo: orderNo, UserId: workerRecoveryUserID, Status: orderStatus, PayCent: 100}
}

func workerRecoveryPublish(t *testing.T, h *workerHarness, cmd orderCommand) (*nats.Subscription, *nats.Msg) {
	t.Helper()
	sub := pullWorkerSubscriptionLongAck(t, h, fmt.Sprintf("seckill.order.requested.%d", cmd.ActivityID))
	h.publish(t, cmd)
	return sub, fetchWorkerMsg(t, sub, 5*time.Second)
}

func workerRecoveryDeliveries(t *testing.T, h *workerHarness, sub *nats.Subscription, deliveries int) {
	t.Helper()
	for delivery := 1; delivery <= deliveries; delivery++ {
		msg := fetchWorkerMsg(t, sub, 5*time.Second)
		meta, err := msg.Metadata()
		if err != nil {
			t.Fatalf("delivery %d metadata: %v", delivery, err)
		}
		if meta.NumDelivered != uint64(delivery) {
			t.Fatalf("NumDelivered = %d, want %d", meta.NumDelivered, delivery)
		}
		h.svc.handleCommand(context.Background(), msg)
	}
}

func shortenWorkerRecoveryRetryDelay(t *testing.T) {
	t.Helper()
	old := seckillWorkerRetryDelay
	seckillWorkerRetryDelay = 5 * time.Millisecond
	t.Cleanup(func() { seckillWorkerRetryDelay = old })
}

func assertWorkerRecoveryNoDLQ(t *testing.T, h *workerHarness, activityID int64) {
	t.Helper()
	if _, ok := dlqPayloadFor(t, h, activityID); ok {
		t.Fatal("unexpected seckill DLQ record")
	}
}

func assertWorkerRecoveryFailedState(t *testing.T, h *workerHarness, activityID int64, tokenHash string,
	wantStatus, wantOrderNo, wantPaymentNo string, wantVersion int64, wantDLQ bool) {
	t.Helper()
	status, orderNo, paymentNo, version := qualificationState(t, h, tokenHash)
	if status != wantStatus || orderNo != wantOrderNo || paymentNo != wantPaymentNo || version != wantVersion {
		t.Fatalf("qualification = status:%q order:%q payment:%q version:%d, want %q/%q/%q version %d",
			status, orderNo, paymentNo, version, wantStatus, wantOrderNo, wantPaymentNo, wantVersion)
	}
	if _, ok := dlqPayloadFor(t, h, activityID); ok != wantDLQ {
		t.Fatalf("DLQ present = %v, want %v", ok, wantDLQ)
	}
}

func assertWorkerRecoveryMirrorCompensated(t *testing.T, h *workerHarness, activityID int64, tokenHash string) {
	t.Helper()
	state := h.mirrorState(t, activityID, workerRecoveryUserID, tokenHash)
	if !state.MetaPresent || state.UserPresent || state.TokenPresent || state.Stock != "1" {
		t.Fatalf("admission mirror after compensation = %+v, want meta present, user/token absent and stock 1", state)
	}
}

func assertWorkerRecoveryMirrorUntouched(t *testing.T, h *workerHarness, activityID int64, tokenHash string) {
	t.Helper()
	state := h.mirrorState(t, activityID, workerRecoveryUserID, tokenHash)
	if !state.MetaPresent || !state.UserPresent || !state.TokenPresent || state.Stock != "0" {
		t.Fatalf("admission mirror = %+v, want meta/user/token present and stock 0", state)
	}
}

// TestSeckillWorkerClaimsOrderingBeforeOrderRPCAndPersistsOrderNoBeforePayment
// pins the ordering of the worker's first state writes around the remote
// calls: ORDERING before CreateSeckillOrder, order_no before CreateIntent.
func TestSeckillWorkerClaimsOrderingBeforeOrderRPCAndPersistsOrderNoBeforePayment(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	wantOrderNo := id.OrderForSeckill(tokenHash)
	cmd := h.command(activityID, tokenHash)

	orders.setCreateHook(func(_ context.Context, in *pb.CreateSeckillOrderRequest) (*pb.Order, error) {
		var gotStatus, gotOrderNo string
		var gotVersion int64
		if err := h.env.db.QueryRow(`SELECT status, order_no, version FROM seckill_qualifications WHERE token_hash=?`,
			in.GetTokenHash()).Scan(&gotStatus, &gotOrderNo, &gotVersion); err != nil {
			t.Errorf("read qualification inside order RPC: %v", err)
			return nil, err
		}
		if gotStatus != "ORDERING" || gotOrderNo != "" || gotVersion != 2 {
			t.Errorf("qualification at first order RPC = status:%q order_no:%q version:%d, want ORDERING/empty/2",
				gotStatus, gotOrderNo, gotVersion)
		}
		return workerRecoveryOrder(wantOrderNo, "PENDING_PAYMENT"), nil
	})
	payments.setCreateHook(func(_ context.Context, in *pb.CreateIntentRequest) (*pb.Intent, error) {
		var gotStatus, gotOrderNo string
		var gotVersion int64
		if err := h.env.db.QueryRow(`SELECT status, order_no, version FROM seckill_qualifications WHERE token_hash=?`,
			tokenHash).Scan(&gotStatus, &gotOrderNo, &gotVersion); err != nil {
			t.Errorf("read qualification inside payment RPC: %v", err)
			return nil, err
		}
		if gotStatus != "ORDERING" || gotOrderNo != wantOrderNo || gotVersion != 3 {
			t.Errorf("qualification at payment RPC = status:%q order_no:%q version:%d, want ORDERING/%q/3",
				gotStatus, gotOrderNo, gotVersion, wantOrderNo)
		}
		return &pb.Intent{PaymentNo: "PAY-" + wantOrderNo, OrderNo: in.GetOrderNo(), AmountCent: in.GetAmountCent()}, nil
	})

	succeededBefore := seckillOrderSucceededCount(t)
	sub, msg := workerRecoveryPublish(t, h, cmd)
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERED", wantOrderNo, "PAY-"+wantOrderNo, 4, false)
	if orders.getCallCount() != 0 {
		t.Fatalf("order read calls = %d, want 0 on the normal success path", orders.getCallCount())
	}
	if orders.callCount() != 1 || payments.callCount() != 1 {
		t.Fatalf("RPC calls order=%d payment=%d, want 1/1", orders.callCount(), payments.callCount())
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
		t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
	}
}

// TestSeckillWorkerCreateFailureClassification pins the deterministic create
// failure matrix: only a gRPC InvalidArgument plus a successful GetOrder
// NotFound with unchanged evidence may set FAILED; every other code stays
// ORDERING and is dead-lettered after its retry budget.
func TestSeckillWorkerCreateFailureClassification(t *testing.T) {
	cases := []struct {
		name             string
		err              error
		deliveries       int
		wantStatus       string
		wantVersionDelta int64
	}{
		{name: "invalid_argument_not_found", err: status.Error(codes.InvalidArgument, "injected invalid order request"), deliveries: 1, wantStatus: "FAILED", wantVersionDelta: 2},
		{name: "not_found", err: status.Error(codes.NotFound, "injected not found"), deliveries: 1, wantStatus: "ORDERING", wantVersionDelta: 1},
		{name: "failed_precondition", err: status.Error(codes.FailedPrecondition, "injected failed precondition"), deliveries: 1, wantStatus: "ORDERING", wantVersionDelta: 1},
		{name: "already_exists", err: status.Error(codes.AlreadyExists, "injected already exists"), deliveries: 1, wantStatus: "ORDERING", wantVersionDelta: 1},
		{name: "unknown", err: status.Error(codes.Unknown, "injected unknown"), deliveries: 1, wantStatus: "ORDERING", wantVersionDelta: 1},
		{name: "unavailable_exhausted", err: status.Error(codes.Unavailable, "injected unavailable"), deliveries: seckillWorkerMaxDeliver, wantStatus: "ORDERING", wantVersionDelta: 1},
		{name: "internal_exhausted", err: status.Error(codes.Internal, "injected internal"), deliveries: seckillWorkerMaxDeliver, wantStatus: "ORDERING", wantVersionDelta: 1},
		{name: "deadline_exhausted", err: status.Error(codes.DeadlineExceeded, "injected deadline"), deliveries: seckillWorkerMaxDeliver, wantStatus: "ORDERING", wantVersionDelta: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			shortenWorkerRecoveryRetryDelay(t)
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualification(t, "ISSUED")
			orders.setError(tc.err)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, first := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), first)
			for delivery := 2; delivery <= tc.deliveries; delivery++ {
				msg := fetchWorkerMsg(t, sub, 5*time.Second)
				h.svc.handleCommand(context.Background(), msg)
			}
			waitNumAckPendingZero(t, sub)

			assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, tc.wantStatus, "", "", versionBefore+tc.wantVersionDelta, true)
			_, errText, ok := dlqRecordFor(t, h, activityID)
			if !ok || errText == "" {
				t.Fatalf("DLQ record present=%v error=%q, want a diagnostic record", ok, errText)
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore {
				t.Fatalf("succeeded counter changed from %v to %v after create failure", succeededBefore, got)
			}
			if calls := orders.callCount(); calls != tc.deliveries {
				t.Fatalf("order create calls = %d, want %d", calls, tc.deliveries)
			}
			if calls := orders.getCallCount(); calls != 1 {
				t.Fatalf("order read calls = %d, want 1", calls)
			}
			if calls := payments.callCount(); calls != 0 {
				t.Fatalf("payment calls = %d, want 0", calls)
			}
		})
	}
}

// An InvalidArgument whose GetOrder read fails cannot prove absence: the
// qualification stays ORDERING and is retried/dead-lettered without FAILED.
func TestSeckillWorkerInvalidArgumentOrderReadFailureStaysOrdering(t *testing.T) {
	shortenWorkerRecoveryRetryDelay(t)
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orders.setError(status.Error(codes.InvalidArgument, "injected invalid order request"))
	orders.setGetError(status.Error(codes.Internal, "injected order read internal failure"))
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	assertNumAckPendingStays(t, sub, 1)
	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "", "", versionBefore+1, false)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after an unresolved order read")
	}

	// A deterministic read error still cannot prove absence; it now reaches the
	// DLQ but leaves the qualification ORDERING.
	orders.setGetError(status.Error(codes.PermissionDenied, "injected order read denied"))
	retry := fetchWorkerMsg(t, sub, 5*time.Second)
	h.svc.handleCommand(context.Background(), retry)
	waitNumAckPendingZero(t, sub)
	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "", "", versionBefore+1, true)
	if calls := orders.getCallCount(); calls != 2 {
		t.Fatalf("order read calls = %d, want 2", calls)
	}
	if calls := payments.callCount(); calls != 0 {
		t.Fatalf("payment calls = %d, want 0", calls)
	}
}

// A create-stage error whose GetOrder proves the Order actually committed must
// reuse that Order: persist its deterministic order_no, project its status and
// never set FAILED or create a second order/payment. Transient errors first
// exhaust their retry budget; non-transient errors resolve immediately.
func TestSeckillWorkerCreateErrorWithCommittedOrderReusesOrder(t *testing.T) {
	cases := []struct {
		name            string
		err             error
		deliveries      int
		orderStatus     string
		paidIntent      bool
		wantStatus      string
		wantCompensated bool
		wantPaymentNo   string
		wantPaymentCall int
		wantListCalls   int
	}{
		{name: "internal_exhausted_pending", err: status.Error(codes.Internal, "injected order internal failure"), deliveries: seckillWorkerMaxDeliver, orderStatus: "PENDING_PAYMENT", wantStatus: "ORDERED", wantPaymentCall: 1},
		{name: "failed_precondition_pending", err: status.Error(codes.FailedPrecondition, "injected failed precondition"), deliveries: 1, orderStatus: "PENDING_PAYMENT", wantStatus: "ORDERED", wantPaymentCall: 1},
		{name: "internal_exhausted_cancelled", err: status.Error(codes.Internal, "injected order internal failure"), deliveries: seckillWorkerMaxDeliver, orderStatus: "CANCELLED", wantStatus: "CANCELLED", wantCompensated: true},
		{name: "failed_precondition_paid", err: status.Error(codes.FailedPrecondition, "injected failed precondition"), deliveries: 1, orderStatus: "PAID", paidIntent: true, wantStatus: "ORDERED", wantListCalls: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			shortenWorkerRecoveryRetryDelay(t)
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualification(t, "ISSUED")
			orderNo := id.OrderForSeckill(tokenHash)
			orders.setError(tc.err)
			orders.setGetOrder(workerRecoveryOrder(orderNo, tc.orderStatus))
			wantPaymentNo := ""
			if tc.orderStatus == "PENDING_PAYMENT" {
				wantPaymentNo = "PAY-" + orderNo
			}
			if tc.paidIntent {
				payments.setIntents([]*pb.Intent{{PaymentNo: "PAY-PAID-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100}})
				wantPaymentNo = "PAY-PAID-" + orderNo
			}
			h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, first := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), first)
			for delivery := 2; delivery <= tc.deliveries; delivery++ {
				msg := fetchWorkerMsg(t, sub, 5*time.Second)
				h.svc.handleCommand(context.Background(), msg)
			}
			waitNumAckPendingZero(t, sub)

			assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, tc.wantStatus, orderNo, wantPaymentNo, versionBefore+3, false)
			if tc.wantCompensated {
				assertWorkerRecoveryMirrorCompensated(t, h, activityID, tokenHash)
			} else {
				assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
				t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
			}
			if calls := orders.callCount(); calls != tc.deliveries {
				t.Fatalf("order create calls = %d, want %d", calls, tc.deliveries)
			}
			if calls := orders.getCallCount(); calls != 1 {
				t.Fatalf("order read calls = %d, want 1", calls)
			}
			if calls := payments.callCount(); calls != tc.wantPaymentCall {
				t.Fatalf("payment calls = %d, want %d", calls, tc.wantPaymentCall)
			}
			if calls := payments.listCallCount(); calls != tc.wantListCalls {
				t.Fatalf("payment list calls = %d, want %d", calls, tc.wantListCalls)
			}
		})
	}
}

// InvalidArgument followed by GetOrder finding an existing Order must never
// set FAILED. The deterministic order_no is repaired from Order evidence and
// the qualification projects from the Order status.
func TestSeckillWorkerInvalidArgumentWithExistingOrderProjectsNotFails(t *testing.T) {
	cases := []struct {
		name             string
		orderStatus      string
		paymentErr       error
		wantStatus       string
		wantPaymentNo    string
		wantCompensated  bool
		wantDLQ          bool
		wantPaymentCalls int
		wantGetCalls     int
		wantSucceeded    bool
		wantVersionDelta int64
		wantListCalls    int
	}{
		{name: "pending_payment_permanent_error", orderStatus: "PENDING_PAYMENT", paymentErr: status.Error(codes.FailedPrecondition, "injected payment failure"), wantStatus: "ORDERING", wantCompensated: false, wantDLQ: true, wantPaymentCalls: 1, wantGetCalls: 2, wantSucceeded: false, wantVersionDelta: 2},
		{name: "pending_payment_success", orderStatus: "PENDING_PAYMENT", wantStatus: "ORDERED", wantCompensated: false, wantDLQ: false, wantPaymentCalls: 1, wantGetCalls: 1, wantSucceeded: true, wantVersionDelta: 3},
		{name: "cancelled", orderStatus: "CANCELLED", wantStatus: "CANCELLED", wantCompensated: true, wantDLQ: false, wantPaymentCalls: 0, wantGetCalls: 1, wantSucceeded: true, wantVersionDelta: 3},
		{name: "paid", orderStatus: "PAID", wantStatus: "ORDERED", wantCompensated: false, wantDLQ: false, wantPaymentCalls: 0, wantGetCalls: 1, wantSucceeded: true, wantVersionDelta: 3, wantListCalls: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualification(t, "ISSUED")
			orderNo := id.OrderForSeckill(tokenHash)
			orders.setError(status.Error(codes.InvalidArgument, "injected invalid order request"))
			orders.setGetOrder(workerRecoveryOrder(orderNo, tc.orderStatus))
			wantPaymentNo := ""
			switch tc.orderStatus {
			case "PENDING_PAYMENT":
				if tc.paymentErr != nil {
					payments.setError(tc.paymentErr)
				} else {
					wantPaymentNo = "PAY-" + orderNo
				}
			case "PAID":
				payments.setIntents([]*pb.Intent{{PaymentNo: "PAY-PAID-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100}})
				wantPaymentNo = "PAY-PAID-" + orderNo
			}
			h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), msg)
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
			if calls := orders.callCount(); calls != 1 {
				t.Fatalf("order create calls = %d, want 1", calls)
			}
			if calls := orders.getCallCount(); calls != tc.wantGetCalls {
				t.Fatalf("order read calls = %d, want %d", calls, tc.wantGetCalls)
			}
			if calls := payments.callCount(); calls != tc.wantPaymentCalls {
				t.Fatalf("payment calls = %d, want %d", calls, tc.wantPaymentCalls)
			}
			if calls := payments.listCallCount(); calls != tc.wantListCalls {
				t.Fatalf("payment list calls = %d, want %d", calls, tc.wantListCalls)
			}
			if tc.wantDLQ {
				_, errText, ok := dlqRecordFor(t, h, activityID)
				if !ok || errText == "" {
					t.Fatalf("DLQ record present=%v error=%q, want a diagnostic record", ok, errText)
				}
			}
		})
	}
}

func boolFloat(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

// A create-stage failure classification must not turn a successful order with
// an unknown response status into FAILED: it stays ORDERING and dead-letters.
func TestSeckillWorkerCreateSuccessUnknownOrderStatusStaysOrdering(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orderNo := id.OrderForSeckill(tokenHash)
	orders.setStatus("MYSTERY")
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", orderNo, "", versionBefore+2, true)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after an unknown order status")
	}
	if calls := orders.callCount(); calls != 1 {
		t.Fatalf("order create calls = %d, want 1", calls)
	}
	if calls := orders.getCallCount(); calls != 0 {
		t.Fatalf("order read calls = %d, want 0", calls)
	}
	if calls := payments.callCount(); calls != 0 {
		t.Fatalf("payment calls = %d, want 0", calls)
	}
}

// A successful order whose status is already terminal projects immediately,
// without creating a payment intent (cancelled) or by reading the effective
// payment number (paid).
func TestSeckillWorkerCreateSuccessTerminalOrderProjects(t *testing.T) {
	t.Run("cancelled", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualification(t, "ISSUED")
		orderNo := id.OrderForSeckill(tokenHash)
		orders.setStatus("CANCELLED")
		h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)
		succeededBefore := seckillOrderSucceededCount(t)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "CANCELLED", orderNo, "", versionBefore+3, false)
		assertWorkerRecoveryMirrorCompensated(t, h, activityID, tokenHash)
		if orders.getCallCount() != 0 || payments.callCount() != 0 {
			t.Fatalf("RPC calls order_read=%d payment=%d, want 0/0", orders.getCallCount(), payments.callCount())
		}
		if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
			t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
		}
	})
	t.Run("paid", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualification(t, "ISSUED")
		orderNo := id.OrderForSeckill(tokenHash)
		orders.setStatus("PAID")
		payments.setIntents([]*pb.Intent{{PaymentNo: "PAY-PAID-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100}})
		h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)
		succeededBefore := seckillOrderSucceededCount(t)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERED", orderNo, "PAY-PAID-"+orderNo, versionBefore+3, false)
		assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
		if orders.getCallCount() != 0 || payments.callCount() != 0 {
			t.Fatalf("RPC calls order_read=%d payment=%d, want 0/0", orders.getCallCount(), payments.callCount())
		}
		if payments.listCallCount() != 1 {
			t.Fatalf("payment list calls = %d, want 1", payments.listCallCount())
		}
		if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
			t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
		}
	})
}

// A pre-existing legacy/external FAILED qualification with Order evidence is
// defensively repaired to ORDERING/ORDERED/CANCELLED; Order NotFound leaves it
// FAILED. It never creates a new Order.
func TestSeckillWorkerLegacyFailedWithOrderEvidenceRepairs(t *testing.T) {
	cases := []struct {
		name             string
		orderStatus      string
		getErr           error
		paymentErr       error
		paidIntent       bool
		wantStatus       string
		wantOrderNo      string
		wantPaymentNo    string
		wantCompensated  bool
		wantDLQ          bool
		wantSucceeded    bool
		wantPaymentCalls int
		wantGetCalls     int
		wantVersionDelta int64
		wantListCalls    int
	}{
		{name: "pending_payment_success", orderStatus: "PENDING_PAYMENT", wantStatus: "ORDERED", wantCompensated: false, wantDLQ: false, wantSucceeded: true, wantPaymentCalls: 1, wantGetCalls: 1, wantVersionDelta: 2},
		{name: "pending_payment_failure", orderStatus: "PENDING_PAYMENT", paymentErr: status.Error(codes.FailedPrecondition, "injected payment failure"), wantStatus: "ORDERING", wantCompensated: false, wantDLQ: true, wantSucceeded: false, wantPaymentCalls: 1, wantGetCalls: 2, wantVersionDelta: 1},
		{name: "cancelled", orderStatus: "CANCELLED", wantStatus: "CANCELLED", wantCompensated: true, wantDLQ: false, wantSucceeded: true, wantPaymentCalls: 0, wantGetCalls: 1, wantVersionDelta: 2},
		{name: "paid", orderStatus: "PAID", paidIntent: true, wantStatus: "ORDERED", wantCompensated: false, wantDLQ: false, wantSucceeded: true, wantPaymentCalls: 0, wantGetCalls: 1, wantVersionDelta: 2, wantListCalls: 1},
		{name: "order_not_found", wantStatus: "FAILED", wantCompensated: false, wantDLQ: true, wantSucceeded: false, wantPaymentCalls: 0, wantGetCalls: 1, wantVersionDelta: 0},
		{name: "order_read_error", getErr: status.Error(codes.PermissionDenied, "injected order read denied"), wantStatus: "FAILED", wantCompensated: false, wantDLQ: true, wantSucceeded: false, wantPaymentCalls: 0, wantGetCalls: 1, wantVersionDelta: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualification(t, "FAILED")
			orderNo := id.OrderForSeckill(tokenHash)
			if tc.orderStatus != "" {
				orders.setGetOrder(workerRecoveryOrder(orderNo, tc.orderStatus))
			}
			if tc.getErr != nil {
				orders.setGetError(tc.getErr)
			}
			if tc.paymentErr != nil {
				payments.setError(tc.paymentErr)
			}
			wantPaymentNo := ""
			if tc.paidIntent {
				payments.setIntents([]*pb.Intent{{PaymentNo: "PAY-PAID-" + orderNo, OrderNo: orderNo, Status: "SUCCEEDED", CapturedCent: 100}})
				wantPaymentNo = "PAY-PAID-" + orderNo
			} else if tc.orderStatus == "PENDING_PAYMENT" && tc.paymentErr == nil {
				wantPaymentNo = "PAY-" + orderNo
			}
			wantOrderNo := ""
			if tc.orderStatus != "" {
				wantOrderNo = orderNo
			}
			h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), msg)
			waitNumAckPendingZero(t, sub)

			assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, tc.wantStatus, wantOrderNo, wantPaymentNo, versionBefore+tc.wantVersionDelta, tc.wantDLQ)
			if tc.wantCompensated {
				assertWorkerRecoveryMirrorCompensated(t, h, activityID, tokenHash)
			} else {
				assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore+boolFloat(tc.wantSucceeded) {
				t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+boolFloat(tc.wantSucceeded))
			}
			if calls := orders.callCount(); calls != 0 {
				t.Fatalf("order create calls = %d, want 0 for defensive repair", calls)
			}
			if calls := orders.getCallCount(); calls != tc.wantGetCalls {
				t.Fatalf("order read calls = %d, want %d", calls, tc.wantGetCalls)
			}
			if calls := payments.callCount(); calls != tc.wantPaymentCalls {
				t.Fatalf("payment calls = %d, want %d", calls, tc.wantPaymentCalls)
			}
			if calls := payments.listCallCount(); calls != tc.wantListCalls {
				t.Fatalf("payment list calls = %d, want %d", calls, tc.wantListCalls)
			}
		})
	}
}

// EXPIRED is terminal and audit-only: even with Order evidence the worker must
// not repair it. EXPIRING is expiry-owned and ORDERED for a different order is
// a conflict; none of them may create an Order.
func TestSeckillWorkerTerminalAndExpiringStatesAreNotProcessed(t *testing.T) {
	cases := []struct {
		name    string
		status  string
		orderNo string
	}{
		{name: "expired_with_order", status: "EXPIRED"},
		{name: "expiring", status: "EXPIRING"},
		{name: "ordered_other_order", status: "ORDERED", orderNo: "ORDER-FOR-ANOTHER-TOKEN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, orders, payments := newWorkerRecoveryGRPCHarness(t)
			activityID, tokenHash := h.newQualificationWithState(t, tc.status, tc.orderNo, "")
			orderNo := id.OrderForSeckill(tokenHash)
			orders.setGetOrder(workerRecoveryOrder(orderNo, "PENDING_PAYMENT"))
			h.seedAdmissionMirror(t, activityID, workerRecoveryUserID, tokenHash)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
			h.svc.handleCommand(context.Background(), msg)
			waitNumAckPendingZero(t, sub)

			assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, tc.status, tc.orderNo, "", versionBefore, true)
			assertWorkerRecoveryMirrorUntouched(t, h, activityID, tokenHash)
			if orders.callCount() != 0 || orders.getCallCount() != 0 || payments.callCount() != 0 {
				t.Fatalf("RPC calls order_create=%d order_read=%d payment=%d, want 0/0/0",
					orders.callCount(), orders.getCallCount(), payments.callCount())
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore {
				t.Fatalf("succeeded counter changed for a skipped state")
			}
		})
	}
}

// A stored order_no that conflicts with the deterministic order number is not
// trusted: the worker resolves it from deterministic Order evidence, and if
// that Order is absent the evidence is unresolved, so it fails closed to the
// DLQ instead of clearing the stored value and creating another Order.
func TestSeckillWorkerStoredOrderNoConflictUsesOrderEvidence(t *testing.T) {
	t.Run("order_found_repairs_and_projects", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualificationWithState(t, "ORDERING", "STALE-OTHER-ORDER", "")
		orderNo := id.OrderForSeckill(tokenHash)
		orders.setGetOrder(workerRecoveryOrder(orderNo, "PENDING_PAYMENT"))
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)
		succeededBefore := seckillOrderSucceededCount(t)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERED", orderNo, "PAY-"+orderNo, versionBefore+2, false)
		if orders.callCount() != 0 {
			t.Fatalf("order create calls = %d, want 0 after resolving conflict from Order evidence", orders.callCount())
		}
		if orders.getCallCount() != 1 || payments.callCount() != 1 {
			t.Fatalf("RPC calls order_read=%d payment=%d, want 1/1", orders.getCallCount(), payments.callCount())
		}
		if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
			t.Fatalf("succeeded counter = %v, want %v", got, succeededBefore+1)
		}
	})
	t.Run("order_not_found_keeps_ordering_evidence_and_dead_letters", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualificationWithState(t, "ORDERING", "STALE-OTHER-ORDER", "")
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "STALE-OTHER-ORDER", "", versionBefore, true)
		if orders.callCount() != 0 {
			t.Fatalf("order create calls = %d, want 0 while stored order_no conflict is unresolved", orders.callCount())
		}
		if orders.getCallCount() != 1 || payments.callCount() != 0 {
			t.Fatalf("RPC calls order_read=%d payment=%d, want 1/0", orders.getCallCount(), payments.callCount())
		}
	})
	t.Run("order_read_error_stays_ordering", func(t *testing.T) {
		h, orders, payments := newWorkerRecoveryGRPCHarness(t)
		activityID, tokenHash := h.newQualificationWithState(t, "ORDERING", "STALE-OTHER-ORDER", "")
		orders.setGetError(status.Error(codes.PermissionDenied, "injected order read denied"))
		_, _, _, versionBefore := qualificationState(t, h, tokenHash)

		sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
		h.svc.handleCommand(context.Background(), msg)
		waitNumAckPendingZero(t, sub)

		assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "STALE-OTHER-ORDER", "", versionBefore, true)
		if orders.callCount() != 0 || payments.callCount() != 0 {
			t.Fatalf("RPC calls order_create=%d payment=%d, want 0/0 while order evidence is unresolved",
				orders.callCount(), payments.callCount())
		}
	})
}

// The in-system immutability proof for the deterministic-only failure rule:
// an admitted activity cannot change SKU/price, and the admission, replay and
// requeue publishers carry the same original command fields. Direct NATS/DB
// payload mutation is outside this test and outside the trusted-operator
// boundary documented in the runbook.
func TestSeckillWorkerPostAdmissionActivityAndCommandImmutability(t *testing.T) {
	h := newWorkerHarness(t)
	ctx := context.Background()
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	q, err := h.svc.getQualification(ctx, tokenHash, workerRecoveryUserID)
	if err != nil {
		t.Fatalf("load qualification for immutability test: %v", err)
	}
	a, err := h.svc.getActivity(ctx, activityID, false)
	if err != nil {
		t.Fatalf("load activity for immutability test: %v", err)
	}

	cmd := orderCommand{
		ActivityID: q.activityID, UserID: q.userID, SKU: a.skuID, PriceCent: a.priceCent,
		Quantity: 1, TokenHash: q.tokenHash, AddressID: q.addressID,
		ReceiverName: q.receiverName, ReceiverPhone: q.receiverPhone, ReceiverAddress: q.receiverAddr,
		ExpiresAtUnix: q.expiresAt.Unix(),
	}
	subject := fmt.Sprintf("seckill.order.requested.%d", activityID)
	sub := h.pullSubscribe(t, subject)
	nextCommand := func(label string) orderCommand {
		t.Helper()
		msg := fetchWorkerMsg(t, sub, 5*time.Second)
		var got orderCommand
		if err := json.Unmarshal(msg.Data, &got); err != nil {
			t.Fatalf("%s command decode: %v", label, err)
		}
		_ = msg.Ack()
		return got
	}

	if err := h.svc.publishQualification(ctx, q, a); err != nil {
		t.Fatalf("admission publish: %v", err)
	}
	if got := nextCommand("admission"); got != cmd {
		t.Fatalf("admission command = %+v, want %+v", got, cmd)
	}
	if err := h.svc.publishReplayOrderCommand(ctx, cmd); err != nil {
		t.Fatalf("replay publish: %v", err)
	}
	if got := nextCommand("replay"); got != cmd {
		t.Fatalf("replay command = %+v, want %+v", got, cmd)
	}
	if err := h.svc.requeueCommand(ctx, cmd); err != nil {
		t.Fatalf("requeue publish: %v", err)
	}
	if got := nextCommand("requeue"); got != cmd {
		t.Fatalf("requeue command = %+v, want %+v", got, cmd)
	}

	var version, campaignID, stockTotal int64
	var skuID, priceCent int64
	var perUser int32
	var startAt, endAt time.Time
	if err := h.env.db.QueryRow(`SELECT campaign_id, sku_id, price_cent, stock_total, per_user_limit,
		start_at, end_at, version FROM seckill_activities WHERE id=?`, activityID).
		Scan(&campaignID, &skuID, &priceCent, &stockTotal, &perUser, &startAt, &endAt, &version); err != nil {
		t.Fatalf("read activity before post-admission update: %v", err)
	}
	_, err = h.svc.UpdateActivity(ctx, &pb.UpdateSeckillActivityRequest{
		Id: activityID, CampaignId: campaignID, SkuId: skuID + 1, PriceCent: priceCent + 1,
		Name: a.name, StockTotal: stockTotal, PerUserLimit: perUser,
		StartAtUnix: startAt.Unix(), EndAtUnix: endAt.Unix(), Version: version,
	})
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("post-admission UpdateActivity error = %v, want CONFLICT", err)
	}
	var gotSKU, gotPrice int64
	if err := h.env.db.QueryRow(`SELECT sku_id, price_cent FROM seckill_activities WHERE id=?`, activityID).
		Scan(&gotSKU, &gotPrice); err != nil {
		t.Fatalf("read activity after post-admission update: %v", err)
	}
	if gotSKU != skuID || gotPrice != priceCent {
		t.Fatalf("post-admission activity fields changed: sku=%d price=%d, want unchanged %d/%d",
			gotSKU, gotPrice, skuID, priceCent)
	}
}

// A conditional FAILED write must lose when the captured evidence version no
// longer matches: a concurrent evidence write cannot be overwritten by FAILED.
func TestSeckillWorkerInvalidArgumentVersionFencePreventsFailed(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orders.setError(status.Error(codes.InvalidArgument, "injected invalid order request"))
	orders.setGetHook(func(_ context.Context, _ *pb.GetOrderRequest) {
		if _, err := h.env.db.Exec(`UPDATE seckill_qualifications SET version=version+1 WHERE token_hash=?`, tokenHash); err != nil {
			t.Errorf("bump qualification version during order read: %v", err)
		}
	})
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)

	sub, msg := workerRecoveryPublish(t, h, h.command(activityID, tokenHash))
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERING", "", "", versionBefore+2, true)
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed after a fenced FAILED write")
	}
	if calls := orders.getCallCount(); calls != 1 {
		t.Fatalf("order read calls = %d, want 1", calls)
	}
	if calls := payments.callCount(); calls != 0 {
		t.Fatalf("payment calls = %d, want 0", calls)
	}
}

// Two handlers for the same command reuse the idempotent Order/Payment and
// must not produce a raced FAILED. Both deliveries resolve successfully.
func TestSeckillWorkerConcurrentHandlersSameCommand(t *testing.T) {
	h, orders, payments := newWorkerRecoveryGRPCHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orderNo := id.OrderForSeckill(tokenHash)
	sub := pullWorkerSubscriptionLongAck(t, h, fmt.Sprintf("seckill.order.requested.%d", activityID))
	cmd := h.command(activityID, tokenHash)
	h.publish(t, cmd)
	h.publish(t, cmd)
	first := fetchWorkerMsg(t, sub, 5*time.Second)
	second := fetchWorkerMsg(t, sub, 5*time.Second)
	succeededBefore := seckillOrderSucceededCount(t)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		h.svc.handleCommand(context.Background(), first)
	}()
	go func() {
		defer wg.Done()
		h.svc.handleCommand(context.Background(), second)
	}()
	wg.Wait()
	waitNumAckPendingZero(t, sub)

	assertWorkerRecoveryFailedState(t, h, activityID, tokenHash, "ORDERED", orderNo, "PAY-"+orderNo, 4, false)
	if got := seckillOrderSucceededCount(t); got != succeededBefore+2 {
		t.Fatalf("succeeded counter = %v, want %v (both deliveries resolved)", got, succeededBefore+2)
	}
	if calls := orders.callCount(); calls < 1 || calls > 2 {
		t.Fatalf("order create calls = %d, want 1 or 2 idempotent calls", calls)
	}
	if calls := payments.callCount(); calls < 1 || calls > 2 {
		t.Fatalf("payment calls = %d, want 1 or 2 idempotent calls", calls)
	}
}
