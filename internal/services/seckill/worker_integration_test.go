package seckill

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/metrics"
	"gin-kratos-gorm/internal/platform/mq"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
	dto "github.com/prometheus/client_model/go"
	"google.golang.org/grpc"
)

// ---------------------------------------------------------------------------
// Harness: the real worker seam is MySQL (qualification) + JetStream (ack /
// nak / term, DLQ record). Order and payment are stubbed RPC clients because
// this bug is about what the worker does after those RPCs return.
// ---------------------------------------------------------------------------

type workerOrderStub struct {
	pb.OrderServiceClient
	mu          sync.Mutex
	orderNo     string
	status      string
	err         error
	calls       int
	hasDeadline bool
	deadline    time.Time
	getOrder    *pb.Order
	getErr      error
	getCalls    int
	createHook  func(context.Context, *pb.CreateSeckillOrderRequest) (*pb.Order, error)
	getHook     func(context.Context, *pb.GetOrderRequest)
}

func (s *workerOrderStub) CreateSeckillOrder(ctx context.Context, in *pb.CreateSeckillOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	s.mu.Lock()
	s.calls++
	s.hasDeadline = false
	if dl, ok := ctx.Deadline(); ok {
		s.hasDeadline = true
		s.deadline = dl
	}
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
	return &pb.Order{OrderNo: orderNo, UserId: in.GetUserId(), PayCent: 100, Status: status}, nil
}

func (s *workerOrderStub) GetOrder(ctx context.Context, in *pb.GetOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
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

func (s *workerOrderStub) setError(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *workerOrderStub) setStatus(status string) {
	s.mu.Lock()
	s.status = status
	s.mu.Unlock()
}

func (s *workerOrderStub) setGetOrder(order *pb.Order) {
	s.mu.Lock()
	s.getOrder = order
	s.mu.Unlock()
}

func (s *workerOrderStub) setGetError(err error) {
	s.mu.Lock()
	s.getErr = err
	s.mu.Unlock()
}

func (s *workerOrderStub) createCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *workerOrderStub) getOrderCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getCalls
}

type workerPaymentStub struct {
	pb.PaymentServiceClient
	mu         sync.Mutex
	paymentNo  string
	err        error
	calls      int
	intents    []*pb.Intent
	listErr    error
	listCalls  int
	createHook func(context.Context, *pb.CreateIntentRequest) (*pb.Intent, error)
}

func (s *workerPaymentStub) CreateIntent(ctx context.Context, in *pb.CreateIntentRequest, _ ...grpc.CallOption) (*pb.Intent, error) {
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
	return &pb.Intent{PaymentNo: paymentNo, OrderNo: in.GetOrderNo(), AmountCent: in.GetAmountCent()}, nil
}

func (s *workerPaymentStub) ListOrderIntents(ctx context.Context, in *pb.ListOrderIntentsRequest, _ ...grpc.CallOption) (*pb.IntentList, error) {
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

func (s *workerPaymentStub) setError(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *workerPaymentStub) setCreateHook(hook func(context.Context, *pb.CreateIntentRequest) (*pb.Intent, error)) {
	s.mu.Lock()
	s.createHook = hook
	s.mu.Unlock()
}

func (s *workerPaymentStub) setIntents(intents []*pb.Intent) {
	s.mu.Lock()
	s.intents = intents
	s.mu.Unlock()
}

func (s *workerPaymentStub) setListError(err error) {
	s.mu.Lock()
	s.listErr = err
	s.mu.Unlock()
}

func (s *workerPaymentStub) createCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *workerPaymentStub) listCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listCalls
}

type workerHarness struct {
	env     *reconcileTestEnv
	svc     *Service
	orders  *workerOrderStub
	payment *workerPaymentStub
	client  *mq.Client
}

func newWorkerHarness(t *testing.T) *workerHarness {
	t.Helper()
	for _, name := range []string{"TEST_MYSQL_DSN", "TEST_REDIS_ADDR", "TEST_NATS_URL"} {
		if os.Getenv(name) != "" {
			continue
		}
		if os.Getenv("TEST_REQUIRE_INTEGRATION") == "1" {
			t.Fatalf("%s is required when TEST_REQUIRE_INTEGRATION=1", name)
		}
		t.Skip("set TEST_MYSQL_DSN, TEST_REDIS_ADDR and TEST_NATS_URL to run seckill worker integration tests")
	}
	env := newReconcileEnv(t)
	client, err := mq.Connect(os.Getenv("TEST_NATS_URL"))
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	t.Cleanup(client.Close)
	if err := EnsureStream(client); err != nil {
		t.Fatalf("ensure seckill stream: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	orders := &workerOrderStub{}
	payment := &workerPaymentStub{}
	svc := New(env.db, nil, orders, payment, client, env.redis, logger, "seckill-worker-test-secret")
	return &workerHarness{env: env, svc: svc, orders: orders, payment: payment, client: client}
}

func (h *workerHarness) newQualification(t *testing.T, status string) (int64, string) {
	t.Helper()
	return h.newQualificationWithState(t, status, "", "")
}

func (h *workerHarness) newQualificationWithState(t *testing.T, status, orderNo, paymentNo string) (int64, string) {
	t.Helper()
	activityID := h.env.newID()
	h.env.seedActivity(t, activityID, "ACTIVE", time.Now().Add(time.Hour))
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("worker-token-%d", activityID))))
	if _, err := h.env.db.Exec(`INSERT INTO seckill_qualifications
		(activity_id, user_id, token_hash, status, order_no, payment_no, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		activityID, int64(7), tokenHash, status, orderNo, paymentNo, time.Now().Add(10*time.Minute)); err != nil {
		t.Fatalf("seed qualification: %v", err)
	}
	return activityID, tokenHash
}

func (h *workerHarness) command(activityID int64, tokenHash string) orderCommand {
	return orderCommand{
		ActivityID: activityID, UserID: 7, SKU: 1, PriceCent: 100, Quantity: 1,
		TokenHash: tokenHash, ExpiresAtUnix: time.Now().Add(10 * time.Minute).Unix(),
	}
}

func (h *workerHarness) pullSubscribe(t *testing.T, subject string) *nats.Subscription {
	t.Helper()
	durable := fmt.Sprintf("seckill-worker-test-%d", time.Now().UnixNano())
	sub, err := h.client.JS.PullSubscribe(subject, durable,
		nats.ManualAck(), nats.AckExplicit(), nats.AckWait(time.Second), nats.MaxDeliver(5))
	if err != nil {
		t.Fatalf("pull subscribe %s: %v", subject, err)
	}
	t.Cleanup(func() { _ = sub.Unsubscribe() })
	return sub
}

func (h *workerHarness) publish(t *testing.T, cmd orderCommand) {
	t.Helper()
	payload, err := json.Marshal(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.client.Publish(context.Background(), fmt.Sprintf("seckill.order.requested.%d", cmd.ActivityID), payload); err != nil {
		t.Fatalf("publish seckill command: %v", err)
	}
}

// seedAdmissionMirror seeds the Redis admission mirror for the qualification
// token so the worker's token-specific compensation is observable.
func (h *workerHarness) seedAdmissionMirror(t *testing.T, activityID, userID int64, tokenHash string) {
	t.Helper()
	ctx := context.Background()
	meta, stock, users, tokens := reconcileRedisKeys(activityID)
	if err := h.env.redis.HSet(ctx, meta, "status", "ACTIVE").Err(); err != nil {
		t.Fatalf("seed seckill meta: %v", err)
	}
	if err := h.env.redis.Set(ctx, stock, "0", time.Hour).Err(); err != nil {
		t.Fatalf("seed seckill stock: %v", err)
	}
	if err := h.env.redis.HSet(ctx, users, userID, tokenHash).Err(); err != nil {
		t.Fatalf("seed seckill users: %v", err)
	}
	if err := h.env.redis.HSet(ctx, tokens, tokenHash, "ORDERING").Err(); err != nil {
		t.Fatalf("seed seckill tokens: %v", err)
	}
}

type workerMirrorState struct {
	Stock        string
	MetaPresent  bool
	UserPresent  bool
	TokenPresent bool
}

func (h *workerHarness) mirrorState(t *testing.T, activityID, userID int64, tokenHash string) workerMirrorState {
	t.Helper()
	ctx := context.Background()
	meta, stock, users, tokens := reconcileRedisKeys(activityID)
	var state workerMirrorState
	metaExists, err := h.env.redis.Exists(ctx, meta).Result()
	if err != nil {
		t.Fatalf("read seckill meta: %v", err)
	}
	state.MetaPresent = metaExists == 1
	state.Stock, err = h.env.redis.Get(ctx, stock).Result()
	if err != nil {
		t.Fatalf("read seckill stock: %v", err)
	}
	userExists, err := h.env.redis.HExists(ctx, users, fmt.Sprint(userID)).Result()
	if err != nil {
		t.Fatalf("read seckill users: %v", err)
	}
	state.UserPresent = userExists
	tokenExists, err := h.env.redis.HExists(ctx, tokens, tokenHash).Result()
	if err != nil {
		t.Fatalf("read seckill tokens: %v", err)
	}
	state.TokenPresent = tokenExists
	return state
}

func installWorkerOrderedUpdateFailureTrigger(t *testing.T, h *workerHarness) {
	t.Helper()
	if _, err := h.env.db.Exec(`CREATE TRIGGER seckill_worker_mark_fail BEFORE UPDATE ON seckill_qualifications
		FOR EACH ROW BEGIN
			IF NEW.status = 'ORDERED' THEN
				SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'injected mark ordered failure';
			END IF;
		END`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
}

func dropWorkerOrderedUpdateFailureTrigger(t *testing.T, h *workerHarness) {
	t.Helper()
	if _, err := h.env.db.Exec(`DROP TRIGGER IF EXISTS seckill_worker_mark_fail`); err != nil {
		t.Fatalf("drop failure trigger: %v", err)
	}
}

func fetchWorkerMsg(t *testing.T, sub *nats.Subscription, timeout time.Duration) *nats.Msg {
	t.Helper()
	msgs, err := sub.Fetch(1, nats.MaxWait(timeout))
	if err != nil {
		t.Fatalf("fetch seckill command: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("fetched %d seckill commands, want 1", len(msgs))
	}
	return msgs[0]
}

// waitNumAckPendingZero polls the real consumer state until there is no
// unacknowledged delivery. An ACK or Term removes the pending delivery.
func waitNumAckPendingZero(t *testing.T, sub *nats.Subscription) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	var last int
	var lastErr error
	for time.Now().Before(deadline) {
		info, err := sub.ConsumerInfo()
		if err == nil {
			last = info.NumAckPending
			if last == 0 {
				return
			}
		} else {
			lastErr = err
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("NumAckPending = %d (err=%v), want 0", last, lastErr)
}

// assertNumAckPendingStays observes the real consumer state for a settle
// window. A returned NakWithDelay leaves the delivery pending; an ACK or Term
// sent in the background drops NumAckPending to 0 and fails the assertion.
func assertNumAckPendingStays(t *testing.T, sub *nats.Subscription, want int) {
	t.Helper()
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		info, err := sub.ConsumerInfo()
		if err != nil {
			t.Fatalf("consumer info: %v", err)
		}
		if info.NumAckPending != want {
			t.Fatalf("NumAckPending = %d, want it to stay %d (message was ACKed or Termed)", info.NumAckPending, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func qualificationState(t *testing.T, h *workerHarness, tokenHash string) (status, orderNo, paymentNo string, version int64) {
	t.Helper()
	if err := h.env.db.QueryRow(`SELECT status, order_no, payment_no, version
		FROM seckill_qualifications WHERE token_hash=?`, tokenHash).Scan(&status, &orderNo, &paymentNo, &version); err != nil {
		t.Fatalf("read qualification: %v", err)
	}
	return status, orderNo, paymentNo, version
}

func dlqRecordFor(t *testing.T, h *workerHarness, activityID int64) (orderCommand, string, bool) {
	t.Helper()
	msg, err := h.client.JS.GetLastMsg(seckillStream, fmt.Sprintf("seckill.order.dlq.%d", activityID))
	if errors.Is(err, nats.ErrMsgNotFound) {
		return orderCommand{}, "", false
	}
	if err != nil {
		t.Fatalf("read seckill DLQ: %v", err)
	}
	var envelope struct {
		Command orderCommand `json:"command"`
		Error   string       `json:"error"`
	}
	if err := json.Unmarshal(msg.Data, &envelope); err != nil {
		t.Fatalf("decode seckill DLQ: %v", err)
	}
	return envelope.Command, envelope.Error, true
}

func dlqPayloadFor(t *testing.T, h *workerHarness, activityID int64) (orderCommand, bool) {
	t.Helper()
	cmd, _, ok := dlqRecordFor(t, h, activityID)
	return cmd, ok
}

func seckillOrderSucceededCount(t *testing.T) float64 {
	t.Helper()
	var m dto.Metric
	if err := metrics.SeckillOrderCommands.WithLabelValues("succeeded").Write(&m); err != nil {
		t.Fatalf("read succeeded counter: %v", err)
	}
	return m.GetCounter().GetValue()
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// A transient qualification UPDATE failure must leave the message retryable
// and must not report success. The qualification was already claimed as
// ORDERING and its order_no persisted; only markOrdered fails.
func TestSeckillWorkerMarkOrderedFailureRetriesInsteadOfAck(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	h.orders.orderNo = id.OrderForSeckill(tokenHash)
	h.payment.paymentNo = fmt.Sprintf("PAY-%d", activityID)
	orderNo := id.OrderForSeckill(tokenHash)
	cmd := h.command(activityID, tokenHash)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, cmd)
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	installWorkerOrderedUpdateFailureTrigger(t, h)
	succeededBefore := seckillOrderSucceededCount(t)
	h.svc.handleCommand(context.Background(), msg)

	assertNumAckPendingStays(t, sub, 1)
	status, gotOrderNo, gotPaymentNo, gotVersion := qualificationState(t, h, tokenHash)
	if status != "ORDERING" || gotOrderNo != orderNo || gotPaymentNo != "" || gotVersion != 3 {
		t.Fatalf("qualification after failed markOrdered = status:%q order:%q payment:%q version:%d, want ORDERING/%q/empty/3",
			status, gotOrderNo, gotPaymentNo, gotVersion, orderNo)
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed from %v to %v after a failed markOrdered", succeededBefore, got)
	}

	dropWorkerOrderedUpdateFailureTrigger(t, h)
	retry := fetchWorkerMsg(t, sub, 10*time.Second)
	h.svc.handleCommand(context.Background(), retry)

	waitNumAckPendingZero(t, sub)
	status, orderNo, paymentNo, _ := qualificationState(t, h, tokenHash)
	if status != "ORDERED" || orderNo != h.orders.orderNo || paymentNo != h.payment.paymentNo {
		t.Fatalf("qualification after retry = status:%q order:%q payment:%q, want ORDERED/%q/%q",
			status, orderNo, paymentNo, h.orders.orderNo, h.payment.paymentNo)
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
		t.Fatalf("succeeded counter = %v after retry, want %v", got, succeededBefore+1)
	}
}

// A pre-existing terminal CANCELLED qualification is a conflict: it reaches the
// DLQ, is not counted as success, is not repaired to FAILED and keeps its state
// and version. The worker must not create an order for it.
func TestSeckillWorkerMarkOrderedConflictDeadLetters(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "CANCELLED")
	h.orders.orderNo = id.OrderForSeckill(tokenHash)
	h.payment.paymentNo = fmt.Sprintf("PAY-%d", activityID)
	_, _, _, beforeVersion := qualificationState(t, h, tokenHash)
	succeededBefore := seckillOrderSucceededCount(t)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	h.svc.handleCommand(context.Background(), msg)

	waitNumAckPendingZero(t, sub)
	got, gotErr, ok := dlqRecordFor(t, h, activityID)
	if !ok {
		t.Fatal("no seckill DLQ record after a zero-row qualification transition")
	}
	if got.TokenHash != tokenHash {
		t.Fatalf("DLQ command token_hash = %q, want %q", got.TokenHash, tokenHash)
	}
	if gotErr == "" {
		t.Fatal("DLQ record has no original failure text")
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed from %v to %v after a conflict", succeededBefore, got)
	}
	status, _, _, afterVersion := qualificationState(t, h, tokenHash)
	if status != "CANCELLED" || afterVersion != beforeVersion {
		t.Fatalf("qualification changed to %q version %d (was CANCELLED version %d)", status, afterVersion, beforeVersion)
	}
	if calls := h.orders.createCalls(); calls != 0 {
		t.Fatalf("order RPC calls = %d, want 0 for a pre-existing CANCELLED qualification", calls)
	}
	if calls := h.orders.getOrderCalls(); calls != 0 {
		t.Fatalf("order read calls = %d, want 0 for a pre-existing CANCELLED qualification", calls)
	}
}

// If the DLQ publish fails, the original command must stay retryable and the
// qualification must not be marked FAILED until the DLQ write succeeded. A
// deterministic non-InvalidArgument create error never sets FAILED, even after
// the DLQ record is eventually written.
func TestSeckillWorkerDLQPublishFailureDoesNotTerm(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	h.orders.err = apperr.Failed("injected permanent seckill order failure")
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	failing := &failingDLQJetStream{JetStreamContext: h.client.JS}
	original := h.svc.mq
	h.svc.mq = &mq.Client{Conn: original.Conn, JS: failing}
	t.Cleanup(func() { h.svc.mq = original })

	h.svc.handleCommand(context.Background(), msg)

	assertNumAckPendingStays(t, sub, 1)
	if failing.failures() == 0 {
		t.Fatal("test did not reach the failing DLQ publish")
	}
	if status, orderNo, paymentNo, version := qualificationState(t, h, tokenHash); status != "ORDERING" || orderNo != "" || paymentNo != "" || version != 2 {
		t.Fatalf("qualification while the DLQ record was not written = status:%q order:%q payment:%q version:%d, want ORDERING with empty numbers and version 2",
			status, orderNo, paymentNo, version)
	}

	// Restore a healthy publish path and process the delayed redelivery.
	h.svc.mq = original
	retry := fetchWorkerMsg(t, sub, 10*time.Second)
	h.svc.handleCommand(context.Background(), retry)
	waitNumAckPendingZero(t, sub)
	if _, ok := dlqPayloadFor(t, h, activityID); !ok {
		t.Fatal("no DLQ record after the retry's DLQ publish succeeded")
	}
	if status, orderNo, paymentNo, version := qualificationState(t, h, tokenHash); status != "ORDERING" || orderNo != "" || paymentNo != "" || version != 2 {
		t.Fatalf("qualification after the DLQ write succeeded = status:%q order:%q payment:%q version:%d, want ORDERING with empty numbers and version 2",
			status, orderNo, paymentNo, version)
	}
}

type failingDLQJetStream struct {
	nats.JetStreamContext
	mu        sync.Mutex
	failCount int
}

func (f *failingDLQJetStream) PublishMsg(m *nats.Msg, opts ...nats.PubOpt) (*nats.PubAck, error) {
	if strings.HasPrefix(m.Subject, "seckill.order.dlq.") {
		f.mu.Lock()
		f.failCount++
		f.mu.Unlock()
		return nil, errors.New("injected seckill DLQ publish failure")
	}
	return f.JetStreamContext.PublishMsg(m, opts...)
}

func (f *failingDLQJetStream) failures() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failCount
}

// Redelivery of a command whose qualification is already ORDERED for this very
// order must be an idempotent success (ACK, no DLQ, no state change).
func TestSeckillWorkerAlreadyOrderedRedeliveryAcks(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	orderNo := id.OrderForSeckill(tokenHash)
	h.orders.orderNo = orderNo
	h.payment.paymentNo = fmt.Sprintf("PAY-%d", activityID)
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications SET status='ORDERED', order_no=?, payment_no=? WHERE token_hash=?`,
		orderNo, h.payment.paymentNo, tokenHash); err != nil {
		t.Fatalf("seed ORDERED qualification: %v", err)
	}
	_, _, _, beforeVersion := qualificationState(t, h, tokenHash)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	msg := fetchWorkerMsg(t, sub, 5*time.Second)
	succeededBefore := seckillOrderSucceededCount(t)

	h.svc.handleCommand(context.Background(), msg)

	waitNumAckPendingZero(t, sub)
	status, gotOrderNo, _, afterVersion := qualificationState(t, h, tokenHash)
	if status != "ORDERED" || gotOrderNo != orderNo || afterVersion != beforeVersion {
		t.Fatalf("idempotent redelivery changed qualification: %q %q version %d (was ORDERED %q version %d)",
			status, gotOrderNo, afterVersion, orderNo, beforeVersion)
	}
	if _, ok := dlqPayloadFor(t, h, activityID); ok {
		t.Fatal("idempotent redelivery must not produce a DLQ record")
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore+1 {
		t.Fatalf("succeeded counter = %v on idempotent redelivery, want %v", got, succeededBefore+1)
	}
	if calls := h.orders.createCalls(); calls != 0 {
		t.Fatalf("order RPC calls = %d, want 0 for an already ORDERED qualification", calls)
	}
	if calls := h.orders.getOrderCalls(); calls != 0 {
		t.Fatalf("order read calls = %d, want 0 for an already ORDERED qualification", calls)
	}
}

// The existing operator ReplayDLQ envelope ({"command": ...}) must still work
// after the recovery changes. The worker fails the command only for a real gRPC
// InvalidArgument with a successful NotFound; replay moves FAILED to ORDERING
// (never ISSUED) and the republished command converges to ORDERED.
func TestSeckillWorkerDLQReplayRoundTrip(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	wantOrderNo := id.OrderForSeckill(tokenHash)
	orders := &grpcWorkerOrderServer{orderNo: wantOrderNo}
	payments := &grpcWorkerPaymentServer{paymentNo: fmt.Sprintf("PAY-%d", activityID)}
	orders.setError(apperr.GRPC(apperr.Invalid("injected invalid order request before replay")))
	h.svc.orders, h.svc.payment = startWorkerGRPCBoundary(t, orders, payments)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)
	if _, ok := dlqPayloadFor(t, h, activityID); !ok {
		t.Fatal("no DLQ record before replay")
	}
	if status, orderNo, _, version := qualificationState(t, h, tokenHash); status != "FAILED" || orderNo != "" || version != 3 {
		t.Fatalf("qualification after the DLQ record was written = status:%q order:%q version:%d, want FAILED with empty order_no and version 3",
			status, orderNo, version)
	}

	orders.setError(nil)
	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ: %v", err)
	}
	if reply.GetReplayed() != 1 {
		t.Fatalf("ReplayDLQ replayed=%d skipped=%d errors=%q, want replayed=1", reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	if status, _, _, _ := qualificationState(t, h, tokenHash); status != "ORDERING" {
		t.Fatalf("qualification status after ReplayDLQ = %q, want ORDERING (never ISSUED)", status)
	}
	replayed := fetchWorkerMsg(t, sub, 5*time.Second)
	h.svc.handleCommand(context.Background(), replayed)
	waitNumAckPendingZero(t, sub)
	status, orderNo, paymentNo, _ := qualificationState(t, h, tokenHash)
	if status != "ORDERED" || orderNo != wantOrderNo || paymentNo != payments.paymentNo {
		t.Fatalf("qualification after replay = status:%q order:%q payment:%q, want ORDERED/%q/%q",
			status, orderNo, paymentNo, wantOrderNo, payments.paymentNo)
	}
}

// At the last allowed delivery JetStream will not redeliver the exhausted
// message after a NakWithDelay. A failed DLQ publish there must still keep the
// command automatically recoverable: a fresh copy is queued (delivery 1) and
// the exhausted original is Termed. The qualification stays ORDERING (no DLQ,
// no FAILED) while the DLQ is unavailable.
func TestSeckillWorkerLastDeliveryDLQFailureRequeues(t *testing.T) {
	h := newWorkerHarness(t)
	oldDelay := seckillWorkerRetryDelay
	seckillWorkerRetryDelay = 10 * time.Millisecond
	t.Cleanup(func() { seckillWorkerRetryDelay = oldDelay })

	activityID, tokenHash := h.newQualification(t, "ISSUED")
	h.orders.err = apperr.Failed("injected permanent seckill order failure")
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))

	failing := &failingDLQJetStream{JetStreamContext: h.client.JS}
	original := h.svc.mq
	h.svc.mq = &mq.Client{Conn: original.Conn, JS: failing}
	t.Cleanup(func() { h.svc.mq = original })

	for delivery := uint64(1); delivery <= seckillWorkerMaxDeliver; delivery++ {
		msg := fetchWorkerMsg(t, sub, 5*time.Second)
		meta, err := msg.Metadata()
		if err != nil {
			t.Fatalf("delivery %d metadata: %v", delivery, err)
		}
		if meta.NumDelivered != delivery {
			t.Fatalf("delivery NumDelivered = %d, want %d", meta.NumDelivered, delivery)
		}
		h.svc.handleCommand(context.Background(), msg)
	}

	next := fetchWorkerMsg(t, sub, 5*time.Second)
	meta, err := next.Metadata()
	if err != nil {
		t.Fatalf("requeued message metadata: %v", err)
	}
	if meta.NumDelivered != 1 {
		t.Fatalf("after a last-delivery DLQ failure expected a fresh requeued request (NumDelivered=1), got %d", meta.NumDelivered)
	}
	if _, ok := dlqPayloadFor(t, h, activityID); ok {
		t.Fatal("DLQ record exists although every DLQ publish failed")
	}
	if status, orderNo, paymentNo, version := qualificationState(t, h, tokenHash); status != "ORDERING" || orderNo != "" || paymentNo != "" || version != 2 {
		t.Fatalf("qualification while the DLQ record was not written = status:%q order:%q payment:%q version:%d, want ORDERING with empty numbers and version 2",
			status, orderNo, paymentNo, version)
	}
}

// The handler must bound each message with a deadline shorter than AckWait so
// a stalled DB/RPC cannot overrun the broker's 30s AckWait and be redelivered
// while the first attempt is still running.
func TestSeckillWorkerHandlerBoundsMessageWithDeadline(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	h.orders.orderNo = id.OrderForSeckill(tokenHash)
	h.payment.paymentNo = fmt.Sprintf("PAY-%d", activityID)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	h.svc.handleCommand(context.Background(), msg)

	h.orders.mu.Lock()
	hasDeadline, deadline := h.orders.hasDeadline, h.orders.deadline
	h.orders.mu.Unlock()
	if !hasDeadline {
		t.Fatal("handler passed a context without a deadline to the order RPC")
	}
	if remaining := time.Until(deadline); remaining <= 0 || remaining > seckillWorkerHandlerTimeout || remaining < seckillWorkerHandlerTimeout-2*time.Second {
		t.Fatalf("handler deadline remaining = %s, want ~%s", remaining, seckillWorkerHandlerTimeout)
	}
	if seckillWorkerHandlerTimeout+seckillWorkerDeadLetterTimeout >= seckillWorkerAckWait {
		t.Fatalf("handler budget %s + DLQ budget %s must stay below AckWait %s",
			seckillWorkerHandlerTimeout, seckillWorkerDeadLetterTimeout, seckillWorkerAckWait)
	}
}
