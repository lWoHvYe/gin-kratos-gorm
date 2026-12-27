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

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/metrics"
	"gin-kratos-gorm/internal/platform/mq"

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
	err         error
	calls       int
	hasDeadline bool
	deadline    time.Time
}

func (s *workerOrderStub) CreateSeckillOrder(ctx context.Context, in *pb.CreateSeckillOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	s.mu.Lock()
	s.calls++
	s.hasDeadline = false
	if dl, ok := ctx.Deadline(); ok {
		s.hasDeadline = true
		s.deadline = dl
	}
	err := s.err
	orderNo := s.orderNo
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &pb.Order{OrderNo: orderNo, UserId: in.GetUserId(), PayCent: 100, Status: "PENDING_PAYMENT"}, nil
}

type workerPaymentStub struct {
	pb.PaymentServiceClient
	mu        sync.Mutex
	paymentNo string
	err       error
	calls     int
}

func (s *workerPaymentStub) CreateIntent(ctx context.Context, in *pb.CreateIntentRequest, _ ...grpc.CallOption) (*pb.Intent, error) {
	s.mu.Lock()
	s.calls++
	err := s.err
	paymentNo := s.paymentNo
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &pb.Intent{PaymentNo: paymentNo, OrderNo: in.GetOrderNo(), AmountCent: in.GetAmountCent()}, nil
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
	if os.Getenv("TEST_NATS_URL") == "" {
		t.Skip("set TEST_NATS_URL to run seckill worker integration tests")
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
	activityID := h.env.newID()
	h.env.seedActivity(t, activityID, "ACTIVE", time.Now().Add(time.Hour))
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("worker-token-%d", activityID))))
	if _, err := h.env.db.Exec(`INSERT INTO seckill_qualifications
		(activity_id, user_id, token_hash, status, expires_at) VALUES (?, ?, ?, ?, ?)`,
		activityID, int64(7), tokenHash, status, time.Now().Add(10*time.Minute)); err != nil {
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
// and must not report success. Red before the fix: the worker logs the error
// and still ACKs (NumAckPending drops to 0).
func TestSeckillWorkerMarkOrderedFailureRetriesInsteadOfAck(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	h.orders.orderNo = id.OrderForSeckill(tokenHash)
	h.payment.paymentNo = fmt.Sprintf("PAY-%d", activityID)
	cmd := h.command(activityID, tokenHash)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, cmd)
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	if _, err := h.env.db.Exec(`CREATE TRIGGER seckill_worker_mark_fail BEFORE UPDATE ON seckill_qualifications
		FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'injected mark ordered failure'`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
	succeededBefore := seckillOrderSucceededCount(t)
	h.svc.handleCommand(context.Background(), msg)

	assertNumAckPendingStays(t, sub, 1)
	if status, _, _, _ := qualificationState(t, h, tokenHash); status != "ISSUED" {
		t.Fatalf("qualification status = %q, want ISSUED after failed markOrdered", status)
	}
	if got := seckillOrderSucceededCount(t); got != succeededBefore {
		t.Fatalf("succeeded counter changed from %v to %v after a failed markOrdered", succeededBefore, got)
	}

	if _, err := h.env.db.Exec(`DROP TRIGGER seckill_worker_mark_fail`); err != nil {
		t.Fatalf("drop failure trigger: %v", err)
	}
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

// An UPDATE that matches zero rows because the qualification moved to an
// incompatible state must not be counted as success: after the fix it reaches
// the DLQ and marks the qualification FAILED (CANCELLED stays CANCELLED).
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
}

// If the DLQ publish fails, the original command must stay retryable and the
// qualification must not be marked FAILED until the DLQ write succeeded.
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
	if status, _, _, _ := qualificationState(t, h, tokenHash); status != "ISSUED" {
		t.Fatalf("qualification status = %q, want ISSUED while the DLQ record was not written", status)
	}

	// Restore a healthy publish path and process the delayed redelivery.
	h.svc.mq = original
	retry := fetchWorkerMsg(t, sub, 10*time.Second)
	h.svc.handleCommand(context.Background(), retry)
	waitNumAckPendingZero(t, sub)
	if _, ok := dlqPayloadFor(t, h, activityID); !ok {
		t.Fatal("no DLQ record after the retry's DLQ publish succeeded")
	}
	if status, _, _, _ := qualificationState(t, h, tokenHash); status != "FAILED" {
		t.Fatalf("qualification status = %q, want FAILED after the DLQ write succeeded", status)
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
}

// The existing operator ReplayDLQ envelope ({"command": ...}) must still work
// after the DLQ error-path changes: FAILED -> ISSUED -> republished request ->
// ORDERED on the replayed command.
func TestSeckillWorkerDLQReplayRoundTrip(t *testing.T) {
	h := newWorkerHarness(t)
	activityID, tokenHash := h.newQualification(t, "ISSUED")
	h.orders.orderNo = id.OrderForSeckill(tokenHash)
	h.orders.err = apperr.Failed("injected permanent failure before replay")
	h.payment.paymentNo = fmt.Sprintf("PAY-%d", activityID)
	sub := h.pullSubscribe(t, fmt.Sprintf("seckill.order.requested.%d", activityID))
	h.publish(t, h.command(activityID, tokenHash))
	msg := fetchWorkerMsg(t, sub, 5*time.Second)

	h.svc.handleCommand(context.Background(), msg)
	waitNumAckPendingZero(t, sub)
	if _, ok := dlqPayloadFor(t, h, activityID); !ok {
		t.Fatal("no DLQ record before replay")
	}
	if status, _, _, _ := qualificationState(t, h, tokenHash); status != "FAILED" {
		t.Fatalf("qualification status = %q, want FAILED after the DLQ record was written", status)
	}

	h.orders.err = nil
	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ: %v", err)
	}
	if reply.GetReplayed() != 1 {
		t.Fatalf("ReplayDLQ replayed=%d skipped=%d errors=%q, want replayed=1", reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	replayed := fetchWorkerMsg(t, sub, 5*time.Second)
	h.svc.handleCommand(context.Background(), replayed)
	waitNumAckPendingZero(t, sub)
	status, orderNo, paymentNo, _ := qualificationState(t, h, tokenHash)
	if status != "ORDERED" || orderNo != h.orders.orderNo || paymentNo != h.payment.paymentNo {
		t.Fatalf("qualification after replay = status:%q order:%q payment:%q, want ORDERED/%q/%q",
			status, orderNo, paymentNo, h.orders.orderNo, h.payment.paymentNo)
	}
}

// At the last allowed delivery JetStream will not redeliver the exhausted
// message after a NakWithDelay. A failed DLQ publish there must still keep the
// command automatically recoverable: a fresh copy is queued (delivery 1) and
// the exhausted original is Termed. The qualification stays ISSUED (no DLQ, no
// FAILED) while the DLQ is unavailable.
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
	if status, _, _, _ := qualificationState(t, h, tokenHash); status != "ISSUED" {
		t.Fatalf("qualification status = %q, want ISSUED while the DLQ record was not written", status)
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
