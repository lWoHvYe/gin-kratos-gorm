package seckill

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// grpcWorkerOrderServer is a real gRPC Order boundary for the worker tests.
// It returns mapped status errors (not raw apperr values) so the worker's
// status.Code branch is exercised over the generated client.
type grpcWorkerOrderServer struct {
	pb.UnimplementedOrderServiceServer
	mu         sync.Mutex
	err        error
	orderNo    string
	status     string
	calls      int
	getOrder   *pb.Order
	getErr     error
	getCalls   int
	createHook func(context.Context, *pb.CreateSeckillOrderRequest) (*pb.Order, error)
	getHook    func(context.Context, *pb.GetOrderRequest)
}

func (s *grpcWorkerOrderServer) CreateSeckillOrder(ctx context.Context, in *pb.CreateSeckillOrderRequest) (*pb.Order, error) {
	s.mu.Lock()
	s.calls++
	hook := s.createHook
	err := s.err
	orderNo := s.orderNo
	status := s.status
	s.mu.Unlock()
	if hook != nil {
		return hook(ctx, in)
	}
	if err != nil {
		return nil, err
	}
	if status == "" {
		status = "PENDING_PAYMENT"
	}
	if orderNo == "" {
		orderNo = id.OrderForSeckill(in.GetTokenHash())
	}
	return &pb.Order{OrderNo: orderNo, UserId: in.GetUserId(), PayCent: 100, Status: status}, nil
}

func (s *grpcWorkerOrderServer) GetOrder(ctx context.Context, in *pb.GetOrderRequest) (*pb.Order, error) {
	s.mu.Lock()
	s.getCalls++
	hook := s.getHook
	err := s.getErr
	order := s.getOrder
	s.mu.Unlock()
	if hook != nil {
		hook(ctx, in)
	}
	if err != nil {
		return nil, err
	}
	if order != nil {
		return order, nil
	}
	return nil, apperr.GRPC(apperr.NotFound("order not found"))
}

func (s *grpcWorkerOrderServer) setError(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *grpcWorkerOrderServer) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *grpcWorkerOrderServer) getCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getCalls
}

func (s *grpcWorkerOrderServer) setStatus(status string) {
	s.mu.Lock()
	s.status = status
	s.mu.Unlock()
}

func (s *grpcWorkerOrderServer) setGetOrder(order *pb.Order) {
	s.mu.Lock()
	s.getOrder = order
	s.mu.Unlock()
}

func (s *grpcWorkerOrderServer) setGetError(err error) {
	s.mu.Lock()
	s.getErr = err
	s.mu.Unlock()
}

func (s *grpcWorkerOrderServer) setCreateHook(hook func(context.Context, *pb.CreateSeckillOrderRequest) (*pb.Order, error)) {
	s.mu.Lock()
	s.createHook = hook
	s.mu.Unlock()
}

func (s *grpcWorkerOrderServer) setGetHook(hook func(context.Context, *pb.GetOrderRequest)) {
	s.mu.Lock()
	s.getHook = hook
	s.mu.Unlock()
}

type grpcWorkerPaymentServer struct {
	pb.UnimplementedPaymentServiceServer
	mu         sync.Mutex
	err        error
	paymentNo  string
	calls      int
	intents    []*pb.Intent
	listErr    error
	listCalls  int
	createHook func(context.Context, *pb.CreateIntentRequest) (*pb.Intent, error)
}

func (s *grpcWorkerPaymentServer) CreateIntent(ctx context.Context, in *pb.CreateIntentRequest) (*pb.Intent, error) {
	s.mu.Lock()
	s.calls++
	hook := s.createHook
	err := s.err
	paymentNo := s.paymentNo
	s.mu.Unlock()
	if hook != nil {
		return hook(ctx, in)
	}
	if err != nil {
		return nil, err
	}
	if paymentNo == "" {
		paymentNo = "PAY-" + in.GetOrderNo()
	}
	return &pb.Intent{PaymentNo: paymentNo, OrderNo: in.GetOrderNo(), AmountCent: in.GetAmountCent()}, nil
}

func (s *grpcWorkerPaymentServer) ListOrderIntents(_ context.Context, in *pb.ListOrderIntentsRequest) (*pb.IntentList, error) {
	s.mu.Lock()
	s.listCalls++
	err := s.listErr
	intents := s.intents
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &pb.IntentList{Intents: intents}, nil
}

func (s *grpcWorkerPaymentServer) setError(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *grpcWorkerPaymentServer) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *grpcWorkerPaymentServer) listCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listCalls
}

func (s *grpcWorkerPaymentServer) setIntents(intents []*pb.Intent) {
	s.mu.Lock()
	s.intents = intents
	s.mu.Unlock()
}

func (s *grpcWorkerPaymentServer) setListError(err error) {
	s.mu.Lock()
	s.listErr = err
	s.mu.Unlock()
}

func (s *grpcWorkerPaymentServer) setCreateHook(hook func(context.Context, *pb.CreateIntentRequest) (*pb.Intent, error)) {
	s.mu.Lock()
	s.createHook = hook
	s.mu.Unlock()
}

func startWorkerGRPCBoundary(t *testing.T, orders *grpcWorkerOrderServer, payments *grpcWorkerPaymentServer) (pb.OrderServiceClient, pb.PaymentServiceClient) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for worker gRPC boundary: %v", err)
	}
	server := grpc.NewServer()
	pb.RegisterOrderServiceServer(server, orders)
	pb.RegisterPaymentServiceServer(server, payments)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = server.Serve(lis)
	}()
	t.Cleanup(func() {
		server.Stop()
		_ = lis.Close()
		<-done
	})
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("create worker gRPC client: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewOrderServiceClient(conn), pb.NewPaymentServiceClient(conn)
}

// pullWorkerSubscriptionLongAck mirrors the production 30s AckWait so a test
// can distinguish an explicit NAK from an AckWait-triggered broker redelivery.
func pullWorkerSubscriptionLongAck(t *testing.T, h *workerHarness, subject string) *nats.Subscription {
	t.Helper()
	durable := fmt.Sprintf("seckill-worker-grpc-test-%d", time.Now().UnixNano())
	sub, err := h.client.JS.PullSubscribe(subject, durable,
		nats.ManualAck(), nats.AckExplicit(), nats.AckWait(30*time.Second), nats.MaxDeliver(seckillWorkerMaxDeliver))
	if err != nil {
		t.Fatalf("pull subscribe %s: %v", subject, err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })
	return sub
}

func expectNoWorkerDelivery(t *testing.T, sub *nats.Subscription, window time.Duration) {
	t.Helper()
	msgs, err := sub.Fetch(1, nats.MaxWait(window))
	if err == nil {
		t.Fatalf("unexpected extra seckill worker delivery (%d messages)", len(msgs))
	}
	if !errors.Is(err, nats.ErrTimeout) {
		t.Fatalf("fetch after terminal delivery: %v", err)
	}
}

func remoteInternalError(message string) error {
	return apperr.GRPC(apperr.Internal(message, errors.New("injected downstream database failure")))
}

// A remote Order or Payment Internal status is transient: the worker must NAK
// with a real redelivery, not dead-letter on the first attempt.
func TestSeckillWorkerRemoteInternalErrorRetries(t *testing.T) {
	for _, tc := range []struct {
		name        string
		failPayment bool
	}{
		{name: "order"},
		{name: "payment", failPayment: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newWorkerHarness(t)
			activityID, tokenHash := h.newQualification(t, "ISSUED")
			orders := &grpcWorkerOrderServer{orderNo: id.OrderForSeckill(tokenHash)}
			payments := &grpcWorkerPaymentServer{paymentNo: fmt.Sprintf("PAY-%d", activityID)}
			if tc.failPayment {
				payments.setError(remoteInternalError("injected payment internal failure"))
			} else {
				orders.setError(remoteInternalError("injected order internal failure"))
			}
			h.svc.orders, h.svc.payment = startWorkerGRPCBoundary(t, orders, payments)

			oldDelay := seckillWorkerRetryDelay
			seckillWorkerRetryDelay = 10 * time.Millisecond
			t.Cleanup(func() { seckillWorkerRetryDelay = oldDelay })

			sub := pullWorkerSubscriptionLongAck(t, h, fmt.Sprintf("seckill.order.requested.%d", activityID))
			h.publish(t, h.command(activityID, tokenHash))
			msg := fetchWorkerMsg(t, sub, 5*time.Second)
			_, _, _, versionBefore := qualificationState(t, h, tokenHash)
			succeededBefore := seckillOrderSucceededCount(t)

			h.svc.handleCommand(context.Background(), msg)

			assertNumAckPendingStays(t, sub, 1)
			gotStatus, gotOrderNo, gotPaymentNo, gotVersion := qualificationState(t, h, tokenHash)
			wantOrderNo := ""
			wantVersion := versionBefore + 1
			if tc.failPayment {
				wantOrderNo = orders.orderNo
				wantVersion = versionBefore + 2
			}
			if gotStatus != "ORDERING" || gotOrderNo != wantOrderNo || gotPaymentNo != "" || gotVersion != wantVersion {
				t.Fatalf("qualification after remote Internal = status:%q order:%q payment:%q version:%d, want ORDERING order_no:%q empty payment_no version %d",
					gotStatus, gotOrderNo, gotPaymentNo, gotVersion, wantOrderNo, wantVersion)
			}
			if _, ok := dlqPayloadFor(t, h, activityID); ok {
				t.Fatal("remote Internal failure was dead-lettered instead of retried")
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore {
				t.Fatalf("succeeded counter changed from %v to %v after remote Internal failure", succeededBefore, got)
			}
			if tc.failPayment {
				if orders.callCount() != 1 || payments.callCount() != 1 {
					t.Fatalf("first attempt RPC calls order=%d payment=%d, want 1/1", orders.callCount(), payments.callCount())
				}
			} else if orders.callCount() != 1 || payments.callCount() != 0 {
				t.Fatalf("first attempt RPC calls order=%d payment=%d, want 1/0", orders.callCount(), payments.callCount())
			}

			orders.setError(nil)
			payments.setError(nil)
			retry := fetchWorkerMsg(t, sub, 10*time.Second)
			meta, err := retry.Metadata()
			if err != nil {
				t.Fatalf("read redelivery metadata: %v", err)
			}
			if meta.NumDelivered != 2 {
				t.Fatalf("NumDelivered = %d after the retry, want 2", meta.NumDelivered)
			}
			h.svc.handleCommand(context.Background(), retry)
			waitNumAckPendingZero(t, sub)

			gotStatus, gotOrderNo, gotPaymentNo, _ = qualificationState(t, h, tokenHash)
			if gotStatus != "ORDERED" || gotOrderNo != orders.orderNo || gotPaymentNo != payments.paymentNo {
				t.Fatalf("qualification after retry = status:%q order:%q payment:%q, want ORDERED/%q/%q",
					gotStatus, gotOrderNo, gotPaymentNo, orders.orderNo, payments.paymentNo)
			}
			if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
				t.Fatalf("succeeded counter = %v after retry, want %v", got, succeededBefore+1)
			}
			if tc.failPayment {
				if orders.callCount() != 2 || payments.callCount() != 2 {
					t.Fatalf("retry RPC calls order=%d payment=%d, want 2/2", orders.callCount(), payments.callCount())
				}
			} else if orders.callCount() != 2 || payments.callCount() != 1 {
				t.Fatalf("retry RPC calls order=%d payment=%d, want 2/1", orders.callCount(), payments.callCount())
			}
		})
	}
}

// A persistent remote Internal failure consumes all five deliveries, then goes
// to DLQ while the qualification stays ORDERING (Internal is not the
// pre-write InvalidArgument proof) and is not redelivered again.
func TestSeckillWorkerRemoteInternalExhaustsRetries(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orders := &grpcWorkerOrderServer{orderNo: id.OrderForSeckill(tokenHash)}
	payments := &grpcWorkerPaymentServer{paymentNo: fmt.Sprintf("PAY-%d", activityID)}
	orders.setError(remoteInternalError("injected persistent order internal failure"))
	h.svc.orders, h.svc.payment = startWorkerGRPCBoundary(t, orders, payments)

	oldDelay := seckillWorkerRetryDelay
	seckillWorkerRetryDelay = 10 * time.Millisecond
	t.Cleanup(func() { seckillWorkerRetryDelay = oldDelay })

	sub := pullWorkerSubscriptionLongAck(t, h, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	succeededBefore := seckillOrderSucceededCount(t)
	_, _, _, versionBefore := qualificationState(t, h, tokenHash)
	for delivery := uint64(1); delivery <= seckillWorkerMaxDeliver; delivery++ {
		msg := fetchWorkerMsg(t, sub, 5*time.Second)
		meta, err := msg.Metadata()
		if err != nil {
			t.Fatalf("delivery %d metadata: %v", delivery, err)
		}
		if meta.NumDelivered != delivery {
			t.Fatalf("NumDelivered = %d, want %d", meta.NumDelivered, delivery)
		}
		h.svc.handleCommand(context.Background(), msg)
	}
	waitNumAckPendingZero(t, sub)

	_, errText, ok := dlqRecordFor(t, h, activityID)
	if !ok {
		t.Fatal("no DLQ record after exhausting remote Internal deliveries")
	}
	if !strings.Contains(errText, "injected persistent order internal failure") {
		t.Fatalf("DLQ error = %q, want the injected Internal failure", errText)
	}
	status, orderNo, paymentNo, gotVersion := qualificationState(t, h, tokenHash)
	if status != "ORDERING" || orderNo != "" || paymentNo != "" || gotVersion != versionBefore+1 {
		t.Fatalf("qualification after the fifth Internal delivery = status:%q order:%q payment:%q version:%d, want ORDERING with empty numbers and version %d",
			status, orderNo, paymentNo, gotVersion, versionBefore+1)
	}
	if calls := orders.callCount(); calls != int(seckillWorkerMaxDeliver) {
		t.Fatalf("order RPC calls = %d, want %d", calls, seckillWorkerMaxDeliver)
	}
	if calls := orders.getCallCount(); calls != 1 {
		t.Fatalf("order read calls = %d, want 1 at the terminal delivery", calls)
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed from %v to %v after exhausted retries", succeededBefore, got)
	}
	expectNoWorkerDelivery(t, sub, 500*time.Millisecond)
}

// A deterministic remote gRPC InvalidArgument followed by a successful
// GetOrder NotFound is the only create failure that may set FAILED: one call,
// DLQ, FAILED, no retry.
func TestSeckillWorkerRemotePermanentErrorDoesNotRetry(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orders := &grpcWorkerOrderServer{orderNo: id.OrderForSeckill(tokenHash)}
	payments := &grpcWorkerPaymentServer{paymentNo: fmt.Sprintf("PAY-%d", activityID)}
	orders.setError(apperr.GRPC(apperr.Invalid("injected invalid order request")))
	h.svc.orders, h.svc.payment = startWorkerGRPCBoundary(t, orders, payments)

	sub := pullWorkerSubscriptionLongAck(t, h, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	succeededBefore := seckillOrderSucceededCount(t)
	msg := fetchWorkerMsg(t, sub, 5*time.Second)
	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)

	_, errText, ok := dlqRecordFor(t, h, activityID)
	if !ok {
		t.Fatal("no DLQ record after a deterministic remote failure")
	}
	if !strings.Contains(errText, "injected invalid order request") {
		t.Fatalf("DLQ error = %q, want the deterministic failure text", errText)
	}
	status, _, _, _ := qualificationState(t, h, tokenHash)
	if status != "FAILED" {
		t.Fatalf("qualification status = %q, want FAILED", status)
	}
	if calls := orders.callCount(); calls != 1 {
		t.Fatalf("order RPC calls = %d, want 1", calls)
	}
	if calls := orders.getCallCount(); calls != 1 {
		t.Fatalf("order read calls = %d, want 1", calls)
	}
	if status, orderNo, paymentNo, version := qualificationState(t, h, tokenHash); status != "FAILED" || orderNo != "" || paymentNo != "" || version != 3 {
		t.Fatalf("qualification after InvalidArgument+NotFound = status:%q order:%q payment:%q version:%d, want FAILED with empty numbers and version 3",
			status, orderNo, paymentNo, version)
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed from %v to %v after a permanent failure", succeededBefore, got)
	}
	expectNoWorkerDelivery(t, sub, 500*time.Millisecond)
}

func TestSeckillWorkerTransientClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "apperr unavailable", err: apperr.Unavailable("x", errors.New("x")), want: true},
		{name: "apperr internal", err: apperr.Internal("x", errors.New("x")), want: true},
		{name: "apperr failed", err: apperr.Failed("x"), want: false},
		{name: "grpc unavailable", err: status.Error(codes.Unavailable, "x"), want: true},
		{name: "grpc internal", err: status.Error(codes.Internal, "x"), want: true},
		{name: "grpc deadline exceeded", err: status.Error(codes.DeadlineExceeded, "x"), want: true},
		{name: "grpc resource exhausted", err: status.Error(codes.ResourceExhausted, "x"), want: true},
		{name: "grpc aborted", err: status.Error(codes.Aborted, "x"), want: true},
		{name: "grpc invalid argument", err: status.Error(codes.InvalidArgument, "x"), want: false},
		{name: "grpc failed precondition", err: status.Error(codes.FailedPrecondition, "x"), want: false},
		{name: "grpc unknown", err: status.Error(codes.Unknown, "x"), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := transient(tc.err); got != tc.want {
				t.Fatalf("transient(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
