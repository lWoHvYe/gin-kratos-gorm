package seckill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
)

// ---------------------------------------------------------------------------
// Helpers: real NATS durable consumers, MySQL qualification rows and the Redis
// admission mirror.
// ---------------------------------------------------------------------------

func (h *recoveryTestHarness) waitDurable(t *testing.T, stream, durable string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if _, err := h.client.JS.ConsumerInfo(stream, durable); err == nil {
			return
		} else {
			lastErr = err
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("durable consumer %s/%s not ready: %v", stream, durable, lastErr)
}

func (h *recoveryTestHarness) startCancelledConsumer(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go RunOrderCancelledConsumer(ctx, h.client, h.svc, h.logger)
	h.waitDurable(t, "MALL", "seckill-order-cancelled", 5*time.Second)
}

func (h *recoveryTestHarness) startPaidConsumer(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go RunOrderPaidConsumer(ctx, h.client, h.svc, h.logger)
	h.waitDurable(t, "MALL", "seckill-order-paid", 5*time.Second)
}

func (h *recoveryTestHarness) publishJSON(t *testing.T, subject string, payload any) {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal %s payload: %v", subject, err)
	}
	h.publishRaw(t, subject, data)
}

func (h *recoveryTestHarness) publishRaw(t *testing.T, subject string, data []byte) {
	t.Helper()
	if err := h.client.Publish(context.Background(), subject, data); err != nil {
		t.Fatalf("publish %s: %v", subject, err)
	}
}

func seedRecoveryMirror(t *testing.T, env *reconcileTestEnv, activityID, userID int64, tokenHash string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	meta, stock := warmupKeys(activityID)
	usersKey := fmt.Sprintf("seckill:{%d}:users", activityID)
	tokensKey := fmt.Sprintf("seckill:{%d}:tokens", activityID)
	pipe := env.redis.TxPipeline()
	pipe.HSet(ctx, meta, "status", "ACTIVE")
	pipe.Set(ctx, stock, int64(10), time.Hour)
	pipe.HSet(ctx, usersKey, fmt.Sprintf("%d", userID), tokenHash)
	pipe.HSet(ctx, tokensKey, tokenHash, "ORDERING")
	if _, err := pipe.Exec(ctx); err != nil {
		t.Fatalf("seed Redis admission mirror for activity %d: %v", activityID, err)
	}
	env.trackKeys(t, activityID)
}

type recoveryMirrorState struct {
	UserPresent  bool
	TokenPresent bool
	Stock        int64
}

func readRecoveryMirror(t *testing.T, env *reconcileTestEnv, activityID, userID int64, tokenHash string) recoveryMirrorState {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	usersKey := fmt.Sprintf("seckill:{%d}:users", activityID)
	tokensKey := fmt.Sprintf("seckill:{%d}:tokens", activityID)
	_, stockKey := warmupKeys(activityID)
	var s recoveryMirrorState
	var err error
	if s.UserPresent, err = env.redis.HExists(ctx, usersKey, fmt.Sprintf("%d", userID)).Result(); err != nil {
		t.Fatalf("read Redis user mirror: %v", err)
	}
	if s.TokenPresent, err = env.redis.HExists(ctx, tokensKey, tokenHash).Result(); err != nil {
		t.Fatalf("read Redis token mirror: %v", err)
	}
	if s.Stock, err = env.redis.Get(ctx, stockKey).Int64(); err != nil {
		t.Fatalf("read Redis stock mirror: %v", err)
	}
	return s
}

func waitRecoveryStatus(t *testing.T, env *reconcileTestEnv, tokenHash, want string, timeout time.Duration) recoveryQualificationState {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last recoveryQualificationState
	for {
		last = readRecoveryQualification(t, env, tokenHash)
		if last.Status == want {
			return last
		}
		if time.Now().After(deadline) {
			t.Fatalf("qualification %s status = %q, want %q within %s", tokenHash, last.Status, want, timeout)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func waitRecoveryLog(t *testing.T, logs *recoveryLogBuffer, contains string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if strings.Contains(logs.String(), contains) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("log %q not observed within %s; logs:\n%s", contains, timeout, logs.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// ---------------------------------------------------------------------------
// T023/T025: order.cancelled projection against real NATS + MySQL + Redis.
// ---------------------------------------------------------------------------

// A matching cancel event runs token-idempotent Redis compensation before it
// records CANCELLED for each order-owned non-terminal state.
func TestRecoveryCancelledCompensatesBeforeSettingCancelled(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startCancelledConsumer(t)

	type cancelTarget struct {
		activityID int64
		tokenHash  string
		orderNo    string
	}
	var targets []cancelTarget
	for i, status := range []string{"ISSUED", "ORDERING", "ORDERED", "FAILED"} {
		activityID := h.env.newID()
		tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-cancel-%s-%d", status, activityID))
		orderNo := fmt.Sprintf("ORD-CANCEL-%s-%d", status, activityID)
		seedRecoveryQualification(t, h.env, activityID, int64(7+i), tokenHash, status, orderNo, "", 3)
		seedRecoveryMirror(t, h.env, activityID, int64(7+i), tokenHash)
		targets = append(targets, cancelTarget{activityID: activityID, tokenHash: tokenHash, orderNo: orderNo})
	}
	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-cancel-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-CANCEL-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	for _, target := range targets {
		h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": target.orderNo, "user_id": 7})
	}
	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": sentinelOrder, "user_id": 7})
	waitRecoveryStatus(t, h.env, sentinelToken, "CANCELLED", 10*time.Second)

	for i, target := range targets {
		after := readRecoveryQualification(t, h.env, target.tokenHash)
		if after.Status != "CANCELLED" || after.Version != 4 {
			t.Fatalf("target %d after cancel = %+v, want CANCELLED version 4", i, after)
		}
		mirror := readRecoveryMirror(t, h.env, target.activityID, int64(7+i), target.tokenHash)
		if mirror.UserPresent || mirror.TokenPresent || mirror.Stock != 11 {
			t.Fatalf("target %d Redis mirror after cancel = %+v, want token/user removed and stock 11", i, mirror)
		}
	}
}

// An already-CANCELLED row still retries token-idempotent compensation on
// redelivery, but its status, payment_no, version and updated_at are frozen.
func TestRecoveryCancelledAlreadyCancelledRetriesCompensationWithoutRewrite(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startCancelledConsumer(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-cancel-already-%d", activityID))
	orderNo := fmt.Sprintf("ORD-CANCEL-ALREADY-%d", activityID)
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "CANCELLED", orderNo, "PAY-OLD", 9)
	seedRecoveryMirror(t, h.env, activityID, 7, tokenHash)
	before := readRecoveryQualification(t, h.env, tokenHash)

	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-cancel-already-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-CANCEL-ALREADY-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": orderNo})
	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": sentinelOrder})
	waitRecoveryStatus(t, h.env, sentinelToken, "CANCELLED", 10*time.Second)

	after := readRecoveryQualification(t, h.env, tokenHash)
	assertRecoveryQualificationUnchanged(t, before, after)
	mirror := readRecoveryMirror(t, h.env, activityID, 7, tokenHash)
	if mirror.UserPresent || mirror.TokenPresent || mirror.Stock != 11 {
		t.Fatalf("already-CANCELLED Redis mirror after redelivery = %+v, want token/user removed and stock 11", mirror)
	}
}

// EXPIRED/EXPIRING (and unknown) rows are never rewritten or compensated.
func TestRecoveryCancelledSkipsExpiredExpiringAndUnknown(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startCancelledConsumer(t)

	type skipTarget struct {
		activityID int64
		tokenHash  string
		orderNo    string
		before     recoveryQualificationState
	}
	var targets []skipTarget
	for i, status := range []string{"EXPIRED", "EXPIRING", "ARCHIVED"} {
		activityID := h.env.newID()
		userID := int64(7 + i)
		tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-cancel-skip-%s-%d", status, activityID))
		orderNo := fmt.Sprintf("ORD-CANCEL-SKIP-%s-%d", status, activityID)
		seedRecoveryQualification(t, h.env, activityID, userID, tokenHash, status, orderNo, "PAY-OLD", 6)
		seedRecoveryMirror(t, h.env, activityID, userID, tokenHash)
		targets = append(targets, skipTarget{
			activityID: activityID, tokenHash: tokenHash, orderNo: orderNo,
			before: readRecoveryQualification(t, h.env, tokenHash),
		})
	}
	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-cancel-skip-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-CANCEL-SKIP-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	for _, target := range targets {
		h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": target.orderNo})
	}
	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": sentinelOrder})
	waitRecoveryStatus(t, h.env, sentinelToken, "CANCELLED", 10*time.Second)

	for i, target := range targets {
		after := readRecoveryQualification(t, h.env, target.tokenHash)
		assertRecoveryQualificationUnchanged(t, target.before, after)
		mirror := readRecoveryMirror(t, h.env, target.activityID, int64(7+i), target.tokenHash)
		if !mirror.UserPresent || !mirror.TokenPresent || mirror.Stock != 10 {
			t.Fatalf("skipped target %d Redis mirror = %+v, want untouched keys/stock", i, mirror)
		}
	}
}

// Empty or unknown order_no never guesses a qualification and never compensates.
func TestRecoveryCancelledEmptyAndUnknownOrderNoNoOp(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startCancelledConsumer(t)

	emptyActivity := h.env.newID()
	emptyToken := recoveryTokenHash(fmt.Sprintf("recovery-cancel-empty-%d", emptyActivity))
	seedRecoveryQualification(t, h.env, emptyActivity, 7, emptyToken, "ORDERING", "", "PAY-OLD", 4)
	seedRecoveryMirror(t, h.env, emptyActivity, 7, emptyToken)
	emptyBefore := readRecoveryQualification(t, h.env, emptyToken)

	otherActivity := h.env.newID()
	otherToken := recoveryTokenHash(fmt.Sprintf("recovery-cancel-other-%d", otherActivity))
	otherOrderNo := fmt.Sprintf("ORD-CANCEL-OTHER-%d", otherActivity)
	seedRecoveryQualification(t, h.env, otherActivity, 8, otherToken, "ORDERING", otherOrderNo, "PAY-OLD", 4)
	seedRecoveryMirror(t, h.env, otherActivity, 8, otherToken)
	otherBefore := readRecoveryQualification(t, h.env, otherToken)

	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-cancel-empty-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-CANCEL-EMPTY-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": "", "user_id": 7})
	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": fmt.Sprintf("ORD-UNKNOWN-%d", sentinelActivity), "user_id": 8})
	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": sentinelOrder})
	waitRecoveryStatus(t, h.env, sentinelToken, "CANCELLED", 10*time.Second)

	assertRecoveryQualificationUnchanged(t, emptyBefore, readRecoveryQualification(t, h.env, emptyToken))
	assertRecoveryQualificationUnchanged(t, otherBefore, readRecoveryQualification(t, h.env, otherToken))
	emptyMirror := readRecoveryMirror(t, h.env, emptyActivity, 7, emptyToken)
	if !emptyMirror.UserPresent || !emptyMirror.TokenPresent || emptyMirror.Stock != 10 {
		t.Fatalf("empty-order_no target Redis mirror = %+v, want untouched keys/stock", emptyMirror)
	}
	otherMirror := readRecoveryMirror(t, h.env, otherActivity, 8, otherToken)
	if !otherMirror.UserPresent || !otherMirror.TokenPresent || otherMirror.Stock != 10 {
		t.Fatalf("unknown-order_no target Redis mirror = %+v, want untouched keys/stock", otherMirror)
	}
}

type recoveryToggleDialer struct {
	fail atomic.Bool
}

func (d *recoveryToggleDialer) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	return &recoveryToggleConn{Conn: conn, fail: &d.fail}, nil
}

type recoveryToggleConn struct {
	net.Conn
	fail *atomic.Bool
}

func (c *recoveryToggleConn) Read(p []byte) (int, error) {
	if c.fail.Load() {
		return 0, errors.New("injected Redis read failure")
	}
	return c.Conn.Read(p)
}

func (c *recoveryToggleConn) Write(p []byte) (int, error) {
	if c.fail.Load() {
		return 0, errors.New("injected Redis write failure")
	}
	return c.Conn.Write(p)
}

// Compensation failure returns an error for durable retry, keeps ORDERING (no
// state write yet) and leaves the Redis mirror untouched. After Redis recovers
// the delayed redelivery compensates and records CANCELLED.
func TestRecoveryCancelledCompensationFailureRetriesAndKeepsRetryableState(t *testing.T) {
	h := newRecoveryTestHarness(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-cancel-comp-fail-%d", activityID))
	orderNo := fmt.Sprintf("ORD-CANCEL-COMP-FAIL-%d", activityID)
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "ORDERING", orderNo, "", 3)
	seedRecoveryMirror(t, h.env, activityID, 7, tokenHash)
	before := readRecoveryQualification(t, h.env, tokenHash)

	dialer := &recoveryToggleDialer{}
	dialer.fail.Store(true)
	// Assign the toggleable cache before starting the consumer so the service
	// field itself is never mutated concurrently with a handler.
	cache := redis.NewClient(&redis.Options{
		Addr:         os.Getenv("TEST_REDIS_ADDR"),
		Password:     os.Getenv("TEST_REDIS_PASSWORD"),
		Dialer:       dialer.Dial,
		MaxRetries:   -1,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})
	t.Cleanup(func() { _ = cache.Close() })
	h.svc.cache = cache
	h.startCancelledConsumer(t)

	h.publishJSON(t, "shop.order.cancelled.v1", map[string]any{"order_no": orderNo})
	waitRecoveryLog(t, h.logs, "consumer message failed, retrying", 5*time.Second)

	mid := readRecoveryQualification(t, h.env, tokenHash)
	assertRecoveryQualificationUnchanged(t, before, mid)
	midMirror := readRecoveryMirror(t, h.env, activityID, 7, tokenHash)
	if !midMirror.UserPresent || !midMirror.TokenPresent || midMirror.Stock != 10 {
		t.Fatalf("Redis mirror after failed compensation = %+v, want untouched keys/stock", midMirror)
	}

	dialer.fail.Store(false)
	after := waitRecoveryStatus(t, h.env, tokenHash, "CANCELLED", 15*time.Second)
	if after.Version != before.Version+1 {
		t.Fatalf("qualification version after retry = %d, want %d", after.Version, before.Version+1)
	}
	mirror := readRecoveryMirror(t, h.env, activityID, 7, tokenHash)
	if mirror.UserPresent || mirror.TokenPresent || mirror.Stock != 11 {
		t.Fatalf("Redis mirror after retried compensation = %+v, want token/user removed and stock 11", mirror)
	}
}

// ---------------------------------------------------------------------------
// T023/T024: shop.order.paid.v1 projection against real NATS + MySQL.
// ---------------------------------------------------------------------------

// Matching persisted order_no rows in ISSUED/ORDERING/FAILED become ORDERED and
// record the event payment_no when their stored payment_no is empty.
func TestRecoveryPaidConsumerProjectsMatchingStatuses(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startPaidConsumer(t)

	type paidTarget struct {
		activityID int64
		tokenHash  string
		orderNo    string
		paymentNo  string
	}
	var targets []paidTarget
	for _, status := range []string{"ISSUED", "ORDERING", "FAILED"} {
		activityID := h.env.newID()
		tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-paid-%s-%d", status, activityID))
		orderNo := fmt.Sprintf("ORD-PAID-%s-%d", status, activityID)
		paymentNo := fmt.Sprintf("PAY-%s-%d", status, activityID)
		seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, status, orderNo, "", 3)
		targets = append(targets, paidTarget{activityID: activityID, tokenHash: tokenHash, orderNo: orderNo, paymentNo: paymentNo})
	}
	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-PAID-SENTINEL-%d", sentinelActivity)
	sentinelPayment := fmt.Sprintf("PAY-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	for _, target := range targets {
		h.publishJSON(t, "shop.order.paid.v1", map[string]any{
			"order_no": target.orderNo, "user_id": 7, "payment_no": target.paymentNo,
		})
	}
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": sentinelOrder, "user_id": 7, "payment_no": sentinelPayment,
	})
	sentinelAfter := waitRecoveryStatus(t, h.env, sentinelToken, "ORDERED", 15*time.Second)
	if sentinelAfter.PaymentNo != sentinelPayment {
		t.Fatalf("sentinel payment_no = %q, want %q", sentinelAfter.PaymentNo, sentinelPayment)
	}

	for i, target := range targets {
		after := readRecoveryQualification(t, h.env, target.tokenHash)
		if after.Status != "ORDERED" || after.PaymentNo != target.paymentNo || after.Version != 4 {
			t.Fatalf("paid target %d = %+v, want ORDERED payment_no %q version 4", i, after, target.paymentNo)
		}
	}
}

// An already-ORDERED row is a true no-op for any paid event: no status,
// payment_no, version or updated_at write; conflicting non-empty evidence is
// alert-only, and an empty stored payment_no is not backfilled.
func TestRecoveryPaidAlreadyOrderedIsTrueNoOp(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startPaidConsumer(t)

	storedActivity := h.env.newID()
	storedToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-ordered-stored-%d", storedActivity))
	storedOrder := fmt.Sprintf("ORD-PAID-ORDERED-STORED-%d", storedActivity)
	seedRecoveryQualification(t, h.env, storedActivity, 7, storedToken, "ORDERED", storedOrder, "PAY-STORED", 7)
	storedBefore := readRecoveryQualification(t, h.env, storedToken)

	emptyActivity := h.env.newID()
	emptyToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-ordered-empty-%d", emptyActivity))
	emptyOrder := fmt.Sprintf("ORD-PAID-ORDERED-EMPTY-%d", emptyActivity)
	seedRecoveryQualification(t, h.env, emptyActivity, 8, emptyToken, "ORDERED", emptyOrder, "", 8)
	emptyBefore := readRecoveryQualification(t, h.env, emptyToken)

	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-ordered-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-PAID-ORDERED-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": storedOrder, "user_id": 7, "payment_no": "PAY-CONFLICT",
	})
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": emptyOrder, "user_id": 8, "payment_no": "PAY-NEW",
	})
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": sentinelOrder, "user_id": 7, "payment_no": "PAY-SENTINEL",
	})
	waitRecoveryStatus(t, h.env, sentinelToken, "ORDERED", 15*time.Second)

	assertRecoveryQualificationUnchanged(t, storedBefore, readRecoveryQualification(t, h.env, storedToken))
	assertRecoveryQualificationUnchanged(t, emptyBefore, readRecoveryQualification(t, h.env, emptyToken))
	waitRecoveryLog(t, h.logs, "seckill order paid payment_no conflict", 5*time.Second)
}

// A matching non-ORDERED row with non-empty payment_no becomes ORDERED but
// keeps the stored payment evidence; the conflicting event value is alert-only.
func TestRecoveryPaidPreservesNonEmptyPaymentNo(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startPaidConsumer(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-paid-preserve-%d", activityID))
	orderNo := fmt.Sprintf("ORD-PAID-PRESERVE-%d", activityID)
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "ORDERING", orderNo, "PAY-STORED", 3)
	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-preserve-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-PAID-PRESERVE-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": orderNo, "user_id": 7, "payment_no": "PAY-EVENT",
	})
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": sentinelOrder, "user_id": 7, "payment_no": "PAY-SENTINEL",
	})
	waitRecoveryStatus(t, h.env, sentinelToken, "ORDERED", 15*time.Second)

	after := readRecoveryQualification(t, h.env, tokenHash)
	if after.Status != "ORDERED" || after.PaymentNo != "PAY-STORED" || after.Version != 4 {
		t.Fatalf("preserved row = %+v, want ORDERED payment_no PAY-STORED version 4", after)
	}
	waitRecoveryLog(t, h.logs, "seckill order paid payment_no conflict", 5*time.Second)
}

// CANCELLED/EXPIRED/EXPIRING/unknown rows are never rewritten by paid events.
func TestRecoveryPaidSkipsTerminalAndExpiring(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startPaidConsumer(t)

	type skipTarget struct {
		tokenHash string
		orderNo   string
		before    recoveryQualificationState
	}
	var targets []skipTarget
	for i, status := range []string{"CANCELLED", "EXPIRED", "EXPIRING", "ARCHIVED"} {
		activityID := h.env.newID()
		userID := int64(7 + i)
		tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-paid-skip-%s-%d", status, activityID))
		orderNo := fmt.Sprintf("ORD-PAID-SKIP-%s-%d", status, activityID)
		seedRecoveryQualification(t, h.env, activityID, userID, tokenHash, status, orderNo, "PAY-OLD", 5)
		targets = append(targets, skipTarget{
			tokenHash: tokenHash, orderNo: orderNo,
			before: readRecoveryQualification(t, h.env, tokenHash),
		})
	}
	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-skip-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-PAID-SKIP-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	for _, target := range targets {
		h.publishJSON(t, "shop.order.paid.v1", map[string]any{
			"order_no": target.orderNo, "user_id": 7, "payment_no": "PAY-NEW",
		})
	}
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": sentinelOrder, "user_id": 7, "payment_no": "PAY-SENTINEL",
	})
	waitRecoveryStatus(t, h.env, sentinelToken, "ORDERED", 15*time.Second)

	for _, target := range targets {
		after := readRecoveryQualification(t, h.env, target.tokenHash)
		assertRecoveryQualificationUnchanged(t, target.before, after)
	}
}

// Empty or unknown order_no never guesses a qualification by user/activity.
func TestRecoveryPaidEmptyAndUnknownOrderNoNoOp(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startPaidConsumer(t)

	emptyActivity := h.env.newID()
	emptyToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-empty-%d", emptyActivity))
	seedRecoveryQualification(t, h.env, emptyActivity, 7, emptyToken, "ORDERING", "", "PAY-OLD", 4)
	emptyBefore := readRecoveryQualification(t, h.env, emptyToken)

	otherActivity := h.env.newID()
	otherToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-other-%d", otherActivity))
	otherOrderNo := fmt.Sprintf("ORD-PAID-OTHER-%d", otherActivity)
	seedRecoveryQualification(t, h.env, otherActivity, 8, otherToken, "ORDERING", otherOrderNo, "PAY-OLD", 4)
	otherBefore := readRecoveryQualification(t, h.env, otherToken)

	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-empty-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-PAID-EMPTY-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	h.publishJSON(t, "shop.order.paid.v1", map[string]any{"order_no": "", "user_id": 7, "payment_no": "PAY-NEW"})
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": fmt.Sprintf("ORD-PAID-UNKNOWN-%d", sentinelActivity), "user_id": 8, "payment_no": "PAY-NEW",
	})
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": sentinelOrder, "user_id": 7, "payment_no": "PAY-SENTINEL",
	})
	waitRecoveryStatus(t, h.env, sentinelToken, "ORDERED", 15*time.Second)

	assertRecoveryQualificationUnchanged(t, emptyBefore, readRecoveryQualification(t, h.env, emptyToken))
	assertRecoveryQualificationUnchanged(t, otherBefore, readRecoveryQualification(t, h.env, otherToken))
	if _, err := h.client.JS.GetLastMsg("MALL", "shop.order.paid.v1.dlq"); err != nil {
		if !errors.Is(err, nats.ErrMsgNotFound) {
			t.Fatalf("read paid consumer DLQ: %v", err)
		}
		t.Fatal("empty order_no paid event did not produce an alert/DLQ record")
	}
}

// Malformed paid payloads are permanent errors and cannot change qualifications.
func TestRecoveryPaidMalformedPayloadDoesNotChangeQualifications(t *testing.T) {
	h := newRecoveryTestHarness(t)
	h.startPaidConsumer(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-paid-malformed-%d", activityID))
	orderNo := fmt.Sprintf("ORD-PAID-MALFORMED-%d", activityID)
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "ORDERING", orderNo, "PAY-OLD", 4)
	before := readRecoveryQualification(t, h.env, tokenHash)

	sentinelActivity := h.env.newID()
	sentinelToken := recoveryTokenHash(fmt.Sprintf("recovery-paid-malformed-sentinel-%d", sentinelActivity))
	sentinelOrder := fmt.Sprintf("ORD-PAID-MALFORMED-SENTINEL-%d", sentinelActivity)
	seedRecoveryQualification(t, h.env, sentinelActivity, 7, sentinelToken, "ORDERING", sentinelOrder, "", 1)

	h.publishRaw(t, "shop.order.paid.v1", []byte("{not-json"))
	h.publishJSON(t, "shop.order.paid.v1", map[string]any{
		"order_no": sentinelOrder, "user_id": 7, "payment_no": "PAY-SENTINEL",
	})
	waitRecoveryStatus(t, h.env, sentinelToken, "ORDERED", 15*time.Second)

	assertRecoveryQualificationUnchanged(t, before, readRecoveryQualification(t, h.env, tokenHash))
	if _, err := h.client.JS.GetLastMsg("MALL", "shop.order.paid.v1.dlq"); err != nil {
		if errors.Is(err, nats.ErrMsgNotFound) {
			t.Fatal("malformed paid payload did not produce a DLQ record")
		}
		t.Fatalf("read paid consumer DLQ: %v", err)
	}
}
