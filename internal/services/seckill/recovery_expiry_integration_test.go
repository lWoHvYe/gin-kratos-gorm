package seckill

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/id"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// ---------------------------------------------------------------------------
// Controlled gRPC boundaries for the expiry worker. MySQL, Redis and the
// qualification state are real; Order/Inventory/Payment are real gRPC servers
// whose responses are controlled so the expiry state machine sees the exact
// failure classes the protocol requires.
// ---------------------------------------------------------------------------

type expiryOrderServer struct {
	pb.UnimplementedOrderServiceServer

	mu             sync.Mutex
	order          *pb.Order
	orderByOrderNo map[string]*pb.Order
	err            error
	errByOrderNo   map[string]error
	blockOrderNo   string
	calls          int
	requests       []*pb.GetOrderRequest
}

func (s *expiryOrderServer) GetOrder(ctx context.Context, in *pb.GetOrderRequest) (*pb.Order, error) {
	s.mu.Lock()
	s.calls++
	s.requests = append(s.requests, in)
	order := s.order
	if o, ok := s.orderByOrderNo[in.GetOrderNo()]; ok {
		order = o
	}
	err := s.err
	if e, ok := s.errByOrderNo[in.GetOrderNo()]; ok {
		err = e
	}
	blockOrderNo := s.blockOrderNo
	s.mu.Unlock()

	if blockOrderNo != "" && in.GetOrderNo() == blockOrderNo {
		<-ctx.Done()
		return nil, status.Error(codes.DeadlineExceeded, ctx.Err().Error())
	}
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	return order, nil
}

func (s *expiryOrderServer) setOrder(order *pb.Order) {
	s.mu.Lock()
	s.order = order
	s.err = nil
	s.mu.Unlock()
}

func (s *expiryOrderServer) setOrderFor(orderNo string, order *pb.Order) {
	s.mu.Lock()
	if s.orderByOrderNo == nil {
		s.orderByOrderNo = make(map[string]*pb.Order)
	}
	s.orderByOrderNo[orderNo] = order
	s.mu.Unlock()
}

func (s *expiryOrderServer) setError(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *expiryOrderServer) setErrorForOrder(orderNo string, err error) {
	s.mu.Lock()
	if s.errByOrderNo == nil {
		s.errByOrderNo = make(map[string]error)
	}
	s.errByOrderNo[orderNo] = err
	s.mu.Unlock()
}

func (s *expiryOrderServer) setBlockOrderNo(orderNo string) {
	s.mu.Lock()
	s.blockOrderNo = orderNo
	s.mu.Unlock()
}

func (s *expiryOrderServer) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *expiryOrderServer) lastRequest() *pb.GetOrderRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) == 0 {
		return nil
	}
	return proto.Clone(s.requests[len(s.requests)-1]).(*pb.GetOrderRequest)
}

type expiryInventoryServer struct {
	pb.UnimplementedInventoryServiceServer

	mu                    sync.Mutex
	reservationErr        error
	holdErr               error
	reservationErrByOrder map[string]error
	holdErrByRef          map[string]error
	reservationCalls      []*pb.ReleaseSeckillReservationRequest
	holdCalls             []*pb.ReleaseSeckillHoldRequest
	events                []string
}

func (s *expiryInventoryServer) ReleaseSeckillReservation(_ context.Context, in *pb.ReleaseSeckillReservationRequest) (*pb.Empty, error) {
	s.mu.Lock()
	s.reservationCalls = append(s.reservationCalls, in)
	s.events = append(s.events, "reservation")
	err := s.reservationErr
	if e, ok := s.reservationErrByOrder[in.GetOrderNo()]; ok {
		err = e
	}
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

func (s *expiryInventoryServer) ReleaseSeckillHold(_ context.Context, in *pb.ReleaseSeckillHoldRequest) (*pb.SeckillStock, error) {
	s.mu.Lock()
	s.holdCalls = append(s.holdCalls, in)
	s.events = append(s.events, "hold")
	err := s.holdErr
	if e, ok := s.holdErrByRef[in.GetRefNo()]; ok {
		err = e
	}
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &pb.SeckillStock{ActivityId: in.GetActivityId()}, nil
}

func (s *expiryInventoryServer) setReservationErr(err error) {
	s.mu.Lock()
	s.reservationErr = err
	s.mu.Unlock()
}

func (s *expiryInventoryServer) setHoldErr(err error) {
	s.mu.Lock()
	s.holdErr = err
	s.mu.Unlock()
}

func (s *expiryInventoryServer) setHoldErrForRef(refNo string, err error) {
	s.mu.Lock()
	if s.holdErrByRef == nil {
		s.holdErrByRef = make(map[string]error)
	}
	s.holdErrByRef[refNo] = err
	s.mu.Unlock()
}

func (s *expiryInventoryServer) reservationCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.reservationCalls)
}

func (s *expiryInventoryServer) holdCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.holdCalls)
}

func (s *expiryInventoryServer) eventSnapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.events...)
}

func (s *expiryInventoryServer) lastReservation() *pb.ReleaseSeckillReservationRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.reservationCalls) == 0 {
		return nil
	}
	return proto.Clone(s.reservationCalls[len(s.reservationCalls)-1]).(*pb.ReleaseSeckillReservationRequest)
}

func (s *expiryInventoryServer) lastHold() *pb.ReleaseSeckillHoldRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.holdCalls) == 0 {
		return nil
	}
	return proto.Clone(s.holdCalls[len(s.holdCalls)-1]).(*pb.ReleaseSeckillHoldRequest)
}

type expiryPaymentServer struct {
	pb.UnimplementedPaymentServiceServer

	mu      sync.Mutex
	intents []*pb.Intent
	err     error
	calls   int
}

func (s *expiryPaymentServer) ListOrderIntents(_ context.Context, _ *pb.ListOrderIntentsRequest) (*pb.IntentList, error) {
	s.mu.Lock()
	s.calls++
	intents := append([]*pb.Intent(nil), s.intents...)
	err := s.err
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return &pb.IntentList{Intents: intents}, nil
}

func (s *expiryPaymentServer) setIntents(intents ...*pb.Intent) {
	s.mu.Lock()
	s.intents = intents
	s.mu.Unlock()
}

func (s *expiryPaymentServer) setError(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *expiryPaymentServer) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func startExpiryGRPCBoundary(t *testing.T, orders *expiryOrderServer, inventory *expiryInventoryServer, payment *expiryPaymentServer) (pb.OrderServiceClient, pb.InventoryServiceClient, pb.PaymentServiceClient) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for expiry gRPC boundary: %v", err)
	}
	server := grpc.NewServer()
	pb.RegisterOrderServiceServer(server, orders)
	pb.RegisterInventoryServiceServer(server, inventory)
	pb.RegisterPaymentServiceServer(server, payment)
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
		t.Fatalf("create expiry gRPC client: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewOrderServiceClient(conn), pb.NewInventoryServiceClient(conn), pb.NewPaymentServiceClient(conn)
}

type expiryHarness struct {
	env       *reconcileTestEnv
	svc       *Service
	orders    *expiryOrderServer
	inventory *expiryInventoryServer
	payment   *expiryPaymentServer
}

func newExpiryHarness(t *testing.T) *expiryHarness {
	t.Helper()
	env := newReconcileEnv(t)
	orders := &expiryOrderServer{}
	inventory := &expiryInventoryServer{}
	payment := &expiryPaymentServer{}
	orderClient, inventoryClient, paymentClient := startExpiryGRPCBoundary(t, orders, inventory, payment)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := New(env.db, inventoryClient, orderClient, paymentClient, nil, env.redis, logger, "seckill-expiry-test-secret")
	return &expiryHarness{env: env, svc: svc, orders: orders, inventory: inventory, payment: payment}
}

func expiryTokenHash(activityID int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("expiry-token-%d", activityID)))
	return hex.EncodeToString(sum[:])
}

func (h *expiryHarness) insertQualification(t *testing.T, activityID, userID int64, tokenHash, status, orderNo, paymentNo string) {
	t.Helper()
	if _, err := h.env.db.Exec(`INSERT INTO seckill_qualifications
		(activity_id, user_id, token_hash, status, order_no, payment_no, expires_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, DATE_SUB(NOW(3), INTERVAL 1 MINUTE), NOW(3), 1)`,
		activityID, userID, tokenHash, status, orderNo, paymentNo); err != nil {
		t.Fatalf("seed qualification %s: %v", tokenHash, err)
	}
}

func (h *expiryHarness) seedQualification(t *testing.T, status, orderNo string) (activityID int64, tokenHash string) {
	t.Helper()
	activityID = h.env.newID()
	h.env.seedActivity(t, activityID, "ACTIVE", time.Now().Add(time.Hour))
	tokenHash = expiryTokenHash(activityID)
	h.insertQualification(t, activityID, 7, tokenHash, status, orderNo, "")
	return activityID, tokenHash
}

func (h *expiryHarness) setUpdatedAtSecondsAgo(t *testing.T, tokenHash string, seconds int) {
	t.Helper()
	if _, err := h.env.db.Exec(fmt.Sprintf(`UPDATE seckill_qualifications
		SET updated_at = DATE_SUB(NOW(3), INTERVAL %d SECOND) WHERE token_hash=?`, seconds), tokenHash); err != nil {
		t.Fatalf("age qualification %s by %ds: %v", tokenHash, seconds, err)
	}
}

func (h *expiryHarness) setExpiresAtSecondsFromNow(t *testing.T, tokenHash string, seconds int) {
	t.Helper()
	if _, err := h.env.db.Exec(fmt.Sprintf(`UPDATE seckill_qualifications
		SET expires_at = DATE_ADD(NOW(3), INTERVAL %d SECOND) WHERE token_hash=?`, seconds), tokenHash); err != nil {
		t.Fatalf("set expiry of %s to +%ds: %v", tokenHash, seconds, err)
	}
}

func (h *expiryHarness) setVersion(t *testing.T, tokenHash string, version int64) {
	t.Helper()
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications SET version=? WHERE token_hash=?`, version, tokenHash); err != nil {
		t.Fatalf("set version of %s: %v", tokenHash, err)
	}
}

func (h *expiryHarness) setPaymentNo(t *testing.T, tokenHash, paymentNo string) {
	t.Helper()
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications SET payment_no=? WHERE token_hash=?`, paymentNo, tokenHash); err != nil {
		t.Fatalf("set payment_no of %s: %v", tokenHash, err)
	}
}

type expiryQualificationState struct {
	status    string
	orderNo   string
	paymentNo string
	version   int64
}

func (h *expiryHarness) state(t *testing.T, tokenHash string) expiryQualificationState {
	t.Helper()
	var st expiryQualificationState
	if err := h.env.db.QueryRow(`SELECT status, order_no, payment_no, version
		FROM seckill_qualifications WHERE token_hash=?`, tokenHash).
		Scan(&st.status, &st.orderNo, &st.paymentNo, &st.version); err != nil {
		t.Fatalf("read qualification %s: %v", tokenHash, err)
	}
	return st
}

func (h *expiryHarness) seedRedisMirror(t *testing.T, activityID, userID int64, tokenHash string, stock int64) {
	t.Helper()
	ctx := context.Background()
	meta, stockKey, users, tokens := reconcileRedisKeys(activityID)
	pipe := h.env.redis.TxPipeline()
	pipe.HSet(ctx, meta, "status", "ACTIVE")
	pipe.Set(ctx, stockKey, stock, 0)
	pipe.HSet(ctx, users, fmt.Sprintf("%d", userID), tokenHash)
	pipe.HSet(ctx, tokens, tokenHash, "ISSUED")
	if _, err := pipe.Exec(ctx); err != nil {
		t.Fatalf("seed redis admission mirror for activity %d: %v", activityID, err)
	}
}

type expiryRedisState struct {
	stock        int64
	userPresent  bool
	tokenPresent bool
	metaPresent  bool
}

func (h *expiryHarness) redisState(t *testing.T, activityID, userID int64, tokenHash string) expiryRedisState {
	t.Helper()
	ctx := context.Background()
	meta, stockKey, users, tokens := reconcileRedisKeys(activityID)
	var st expiryRedisState
	stock, err := h.env.redis.Get(ctx, stockKey).Int64()
	if err != nil {
		t.Fatalf("read redis stock for activity %d: %v", activityID, err)
	}
	st.stock = stock
	if st.userPresent, err = h.env.redis.HExists(ctx, users, fmt.Sprintf("%d", userID)).Result(); err != nil {
		t.Fatalf("read redis user mirror for activity %d: %v", activityID, err)
	}
	if st.tokenPresent, err = h.env.redis.HExists(ctx, tokens, tokenHash).Result(); err != nil {
		t.Fatalf("read redis token mirror for activity %d: %v", activityID, err)
	}
	metaCount, err := h.env.redis.Exists(ctx, meta).Result()
	if err != nil {
		t.Fatalf("read redis meta for activity %d: %v", activityID, err)
	}
	st.metaPresent = metaCount == 1
	return st
}

func (h *expiryHarness) runExpiry() {
	h.svc.expireQualifications(context.Background())
}

func unavailableRedisClient(t *testing.T) redis.UniversalClient {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		DialTimeout:  50 * time.Millisecond,
		ReadTimeout:  50 * time.Millisecond,
		WriteTimeout: 50 * time.Millisecond,
		MaxRetries:   -1,
	})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func (h *expiryHarness) forceLeaseExpired(t *testing.T, tokenHash string) {
	t.Helper()
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications
		SET updated_at = DATE_SUB(NOW(3), INTERVAL 61 SECOND) WHERE token_hash=?`, tokenHash); err != nil {
		t.Fatalf("expire lease of %s: %v", tokenHash, err)
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// Candidates are expired ISSUED/FAILED plus EXPIRING rows whose updated_at
// lease is older than 60s. ORDERING, non-expired ISSUED, fresh EXPIRING and
// terminal rows are never claimed.
func TestSeckillExpiryClaimsCandidatesWithLeaseAndVersion(t *testing.T) {
	h := newExpiryHarness(t)

	expiredIssued, expiredIssuedToken := h.seedQualification(t, "ISSUED", "")
	expiredFailed, expiredFailedToken := h.seedQualification(t, "FAILED", "")
	expiredOrdering, expiredOrderingToken := h.seedQualification(t, "ORDERING", "")
	freshExpiring, freshExpiringToken := h.seedQualification(t, "EXPIRING", "")
	staleExpiring, staleExpiringToken := h.seedQualification(t, "EXPIRING", "")
	_, nonexpiredIssuedToken := h.seedQualification(t, "ISSUED", "")
	terminalExpired, terminalExpiredToken := h.seedQualification(t, "EXPIRED", "")
	terminalCancelled, terminalCancelledToken := h.seedQualification(t, "CANCELLED", "")
	_ = expiredIssued
	_ = expiredFailed
	_ = expiredOrdering
	_ = freshExpiring
	_ = staleExpiring
	_ = terminalExpired
	_ = terminalCancelled

	h.setUpdatedAtSecondsAgo(t, staleExpiringToken, 90)
	h.setExpiresAtSecondsFromNow(t, nonexpiredIssuedToken, 3600)

	h.runExpiry()

	for _, tc := range []struct {
		name    string
		token   string
		want    string
		wantVer int64
	}{
		{name: "expired ISSUED", token: expiredIssuedToken, want: "EXPIRED", wantVer: 3},
		{name: "expired FAILED", token: expiredFailedToken, want: "EXPIRED", wantVer: 3},
		{name: "ORDERING never scanned", token: expiredOrderingToken, want: "ORDERING", wantVer: 1},
		{name: "fresh EXPIRING lease", token: freshExpiringToken, want: "EXPIRING", wantVer: 1},
		{name: "stale EXPIRING takeover", token: staleExpiringToken, want: "EXPIRED", wantVer: 3},
		{name: "non-expired ISSUED", token: nonexpiredIssuedToken, want: "ISSUED", wantVer: 1},
		{name: "terminal EXPIRED", token: terminalExpiredToken, want: "EXPIRED", wantVer: 1},
		{name: "terminal CANCELLED", token: terminalCancelledToken, want: "CANCELLED", wantVer: 1},
	} {
		got := h.state(t, tc.token)
		if got.status != tc.want || got.version != tc.wantVer {
			t.Fatalf("%s: state=%s version=%d, want %s version=%d", tc.name, got.status, got.version, tc.want, tc.wantVer)
		}
	}
	if got := h.inventory.reservationCount(); got != 3 {
		t.Fatalf("reservation releases = %d, want 3 (expired ISSUED, FAILED and stale EXPIRING only)", got)
	}
	if got := h.inventory.holdCount(); got != 3 {
		t.Fatalf("hold releases = %d, want 3", got)
	}
	if got := h.orders.callCount(); got != 3 {
		t.Fatalf("GetOrder calls = %d, want 3", got)
	}
}

// A stale EXPIRING row is taken over after the lease, increments version on
// claim and again on the final transition.
func TestSeckillExpiryLeaseTakeoverIncrementsVersion(t *testing.T) {
	h := newExpiryHarness(t)
	_, tokenHash := h.seedQualification(t, "EXPIRING", "")
	h.setVersion(t, tokenHash, 5)
	h.setUpdatedAtSecondsAgo(t, tokenHash, 90)
	deterministic := id.OrderForSeckill(tokenHash)
	h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "PENDING_PAYMENT"})

	h.runExpiry()

	got := h.state(t, tokenHash)
	if got.status != "ORDERING" || got.orderNo != deterministic || got.version != 7 {
		t.Fatalf("takeover result = status:%s order_no:%s version:%d, want ORDERING/%s/7", got.status, got.orderNo, got.version, deterministic)
	}
}

// The captured claim version is the final-write fence: after another owner
// takes over (version increments), a stale owner's transition updates 0 rows
// and leaves the newer owner's state untouched.
func TestSeckillExpiryVersionFenceRejectsStaleOwner(t *testing.T) {
	h := newExpiryHarness(t)
	_, tokenHash := h.seedQualification(t, "ISSUED", "")

	claim, claimed, err := h.svc.claimExpiringQualification(context.Background(), tokenHash)
	if err != nil || !claimed {
		t.Fatalf("claim = claimed:%v err:%v, want a claim", claimed, err)
	}
	if claim.version != 2 {
		t.Fatalf("captured claim version = %d, want 2", claim.version)
	}
	row, err := h.svc.loadExpiringQualification(context.Background(), tokenHash, claim.version)
	if err != nil {
		t.Fatalf("load claimed row: %v", err)
	}

	// Another owner takes over the expired lease and increments version.
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications
		SET version=version+1 WHERE token_hash=? AND status='EXPIRING'`, tokenHash); err != nil {
		t.Fatalf("simulate takeover: %v", err)
	}

	if ok := h.svc.finalizeExpiringQualification(context.Background(), row, "EXPIRED", "", ""); ok {
		t.Fatal("stale owner's final transition succeeded after takeover, want fence rejection")
	}
	got := h.state(t, tokenHash)
	if got.status != "EXPIRING" || got.version != 3 {
		t.Fatalf("state after stale fence = %s version %d, want EXPIRING version 3", got.status, got.version)
	}
}

// Order PENDING_PAYMENT: persist order_no, move to ORDERING, no release and no
// Redis compensation.
func TestSeckillExpiryOrderPendingMovesToOrderingWithoutReleaseOrCompensation(t *testing.T) {
	h := newExpiryHarness(t)
	activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
	deterministic := id.OrderForSeckill(tokenHash)
	h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "PENDING_PAYMENT"})

	h.runExpiry()

	got := h.state(t, tokenHash)
	if got.status != "ORDERING" || got.orderNo != deterministic || got.version != 3 {
		t.Fatalf("pending result = status:%s order_no:%s version:%d, want ORDERING/%s/3", got.status, got.orderNo, got.version, deterministic)
	}
	req := h.orders.lastRequest()
	if req == nil || req.GetOrderNo() != deterministic || req.GetUserId() != 7 {
		t.Fatalf("GetOrder request = %+v, want deterministic order %s for user 7", req, deterministic)
	}
	if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
		t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for an existing order", h.inventory.reservationCount(), h.inventory.holdCount())
	}
	redisState := h.redisState(t, activityID, 7, tokenHash)
	if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
		t.Fatalf("redis mirror after pending = %+v, want stock 4 with user/token still reserved", redisState)
	}
	if h.payment.callCount() != 0 {
		t.Fatalf("payment reads = %d, want 0 for PENDING_PAYMENT", h.payment.callCount())
	}
}

// Order CANCELLED: Redis compensation succeeds before CANCELLED; no Inventory
// release. A failed compensation keeps EXPIRING with order_no already persisted
// and a later lease retry converges exactly once.
func TestSeckillExpiryOrderCancelledCompensatesBeforeState(t *testing.T) {
	t.Run("compensation succeeds before CANCELLED", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		deterministic := id.OrderForSeckill(tokenHash)
		h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "CANCELLED"})

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "CANCELLED" || got.orderNo != deterministic || got.version != 3 {
			t.Fatalf("cancelled result = status:%s order_no:%s version:%d, want CANCELLED/%s/3", got.status, got.orderNo, got.version, deterministic)
		}
		if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for an existing order", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 5 || redisState.userPresent || redisState.tokenPresent {
			t.Fatalf("redis mirror after compensation = %+v, want stock 5 and user/token removed", redisState)
		}
	})

	t.Run("compensation failure retains EXPIRING then retry converges once", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		deterministic := id.OrderForSeckill(tokenHash)
		h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "CANCELLED"})
		originalCache := h.svc.cache
		h.svc.cache = unavailableRedisClient(t)

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRING" || got.orderNo != deterministic || got.version != 2 {
			t.Fatalf("after compensation failure = status:%s order_no:%s version:%d, want EXPIRING/%s/2", got.status, got.orderNo, got.version, deterministic)
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after failed compensation = %+v, want unchanged reservation", redisState)
		}
		if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for an existing order", h.inventory.reservationCount(), h.inventory.holdCount())
		}

		h.svc.cache = originalCache
		h.forceLeaseExpired(t, tokenHash)
		h.runExpiry()

		got = h.state(t, tokenHash)
		if got.status != "CANCELLED" || got.orderNo != deterministic || got.version != 4 {
			t.Fatalf("after retry = status:%s order_no:%s version:%d, want CANCELLED/%s/4", got.status, got.orderNo, got.version, deterministic)
		}
		redisState = h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 5 || redisState.userPresent || redisState.tokenPresent {
			t.Fatalf("redis mirror after retry = %+v, want stock 5 and user/token removed", redisState)
		}
	})
}

// Paid-like Order: ORDERED with order_no and best-effort payment_no, no
// release/compensation. Existing non-empty payment_no is never overwritten and
// a failed Payment read still records ORDERED.
func TestSeckillExpiryOrderPaidRecordsOrderedWithoutReleaseOrCompensation(t *testing.T) {
	t.Run("payment number best effort", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		deterministic := id.OrderForSeckill(tokenHash)
		h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "PAID"})
		h.payment.setIntents(
			&pb.Intent{PaymentNo: "PAY-FOREIGN", OrderNo: "ORD-OTHER", Status: "SUCCEEDED", CapturedCent: 100},
			&pb.Intent{PaymentNo: "PAY-PENDING", OrderNo: deterministic, Status: "PENDING"},
			&pb.Intent{PaymentNo: "PAY-PAID", OrderNo: deterministic, Status: "SUCCEEDED", CapturedCent: 100},
		)

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "ORDERED" || got.orderNo != deterministic || got.paymentNo != "PAY-PAID" || got.version != 3 {
			t.Fatalf("paid result = status:%s order_no:%s payment_no:%s version:%d, want ORDERED/%s/PAY-PAID/3",
				got.status, got.orderNo, got.paymentNo, got.version, deterministic)
		}
		if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for an existing order", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after paid = %+v, want no compensation", redisState)
		}
	})

	t.Run("existing payment number is preserved", func(t *testing.T) {
		h := newExpiryHarness(t)
		_, tokenHash := h.seedQualification(t, "EXPIRING", "")
		h.setPaymentNo(t, tokenHash, "PAY-EXISTING")
		h.setUpdatedAtSecondsAgo(t, tokenHash, 90)
		deterministic := id.OrderForSeckill(tokenHash)
		h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "PAID"})
		h.payment.setIntents(&pb.Intent{PaymentNo: "PAY-NEW", OrderNo: deterministic, Status: "SUCCEEDED", CapturedCent: 100})

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "ORDERED" || got.paymentNo != "PAY-EXISTING" || got.version != 3 {
			t.Fatalf("paid preserve result = status:%s payment_no:%s version:%d, want ORDERED/PAY-EXISTING/3", got.status, got.paymentNo, got.version)
		}
	})

	t.Run("payment read failure still records ORDERED", func(t *testing.T) {
		h := newExpiryHarness(t)
		_, tokenHash := h.seedQualification(t, "ISSUED", "")
		deterministic := id.OrderForSeckill(tokenHash)
		h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "PAID"})
		h.payment.setError(status.Error(codes.Unavailable, "payment read unavailable"))

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "ORDERED" || got.orderNo != deterministic || got.paymentNo != "" || got.version != 3 {
			t.Fatalf("paid read failure = status:%s order_no:%s payment_no:%s version:%d, want ORDERED/%s/empty/3",
				got.status, got.orderNo, got.paymentNo, got.version, deterministic)
		}
	})
}

// Order absent: resolve the activity SKU, ReleaseSeckillReservation (NotFound =
// no reservation, continue), then ReleaseSeckillHold; only after both succeed
// compensate Redis and write the version-fenced EXPIRED.
func TestSeckillExpiryOrderNotFoundCleansReservationAndHoldThenExpires(t *testing.T) {
	t.Run("reservation and hold succeed then EXPIRED", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		deterministic := id.OrderForSeckill(tokenHash)

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRED" || got.orderNo != "" || got.version != 3 {
			t.Fatalf("not-found result = status:%s order_no:%s version:%d, want EXPIRED/empty/3", got.status, got.orderNo, got.version)
		}
		events := h.inventory.eventSnapshot()
		if len(events) != 2 || events[0] != "reservation" || events[1] != "hold" {
			t.Fatalf("inventory events = %v, want reservation then hold", events)
		}
		reservation := h.inventory.lastReservation()
		if reservation == nil || reservation.GetOrderNo() != deterministic || reservation.GetSkuId() != 1 {
			t.Fatalf("ReleaseSeckillReservation request = %+v, want deterministic order %s sku 1", reservation, deterministic)
		}
		hold := h.inventory.lastHold()
		if hold == nil || hold.GetActivityId() != activityID || hold.GetQuantity() != 1 || hold.GetRefNo() != tokenHash {
			t.Fatalf("ReleaseSeckillHold request = %+v, want activity %d qty 1 ref %s", hold, activityID, tokenHash)
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 5 || redisState.userPresent || redisState.tokenPresent {
			t.Fatalf("redis mirror after EXPIRED = %+v, want stock 5 and user/token removed", redisState)
		}
	})

	t.Run("reservation NotFound means no reservation and continues", func(t *testing.T) {
		h := newExpiryHarness(t)
		_, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.inventory.setReservationErr(status.Error(codes.NotFound, "no reservation"))

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRED" || got.version != 3 {
			t.Fatalf("reservation NotFound result = %s version %d, want EXPIRED version 3", got.status, got.version)
		}
		if h.inventory.reservationCount() != 1 || h.inventory.holdCount() != 1 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 1/1", h.inventory.reservationCount(), h.inventory.holdCount())
		}
	})

	t.Run("reservation conflict fails closed with zero hold or compensation", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		h.inventory.setReservationErr(status.Error(codes.AlreadyExists, "active mapping"))

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRING" || got.orderNo != "" || got.version != 2 {
			t.Fatalf("reservation conflict result = status:%s order_no:%s version:%d, want EXPIRING/empty/2", got.status, got.orderNo, got.version)
		}
		if h.inventory.reservationCount() != 1 || h.inventory.holdCount() != 0 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 1/0", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after reservation conflict = %+v, want unchanged reservation", redisState)
		}
	})

	t.Run("hold conflict (mapping without reservation/duplicate/unknown) retains EXPIRING then retries", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		h.inventory.setHoldErr(status.Error(codes.AlreadyExists, "duplicate or active mapping"))

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRING" || got.orderNo != "" || got.version != 2 {
			t.Fatalf("hold conflict result = status:%s order_no:%s version:%d, want EXPIRING/empty/2", got.status, got.orderNo, got.version)
		}
		if h.inventory.reservationCount() != 1 || h.inventory.holdCount() != 1 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 1/1", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		// Mapping conflict is not proof of release: no Redis compensation.
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after hold conflict = %+v, want unchanged reservation", redisState)
		}

		h.inventory.setHoldErr(nil)
		h.forceLeaseExpired(t, tokenHash)
		h.runExpiry()

		got = h.state(t, tokenHash)
		if got.status != "EXPIRED" || got.version != 4 {
			t.Fatalf("after hold retry = %s version %d, want EXPIRED version 4", got.status, got.version)
		}
		redisState = h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 5 || redisState.userPresent || redisState.tokenPresent {
			t.Fatalf("redis mirror after hold retry = %+v, want stock 5 and user/token removed", redisState)
		}
	})

	t.Run("redis failure after release and hold keeps EXPIRING then retries", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		originalCache := h.svc.cache
		h.svc.cache = unavailableRedisClient(t)

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRING" || got.version != 2 {
			t.Fatalf("after redis failure = %s version %d, want EXPIRING version 2", got.status, got.version)
		}
		if h.inventory.reservationCount() != 1 || h.inventory.holdCount() != 1 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 1/1", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after failed compensation = %+v, want unchanged reservation", redisState)
		}

		h.svc.cache = originalCache
		h.forceLeaseExpired(t, tokenHash)
		h.runExpiry()

		got = h.state(t, tokenHash)
		if got.status != "EXPIRED" || got.version != 4 {
			t.Fatalf("after redis retry = %s version %d, want EXPIRED version 4", got.status, got.version)
		}
		if h.inventory.reservationCount() != 2 || h.inventory.holdCount() != 2 {
			t.Fatalf("inventory calls after retry = reservation:%d hold:%d, want 2/2 (idempotent retry)", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		redisState = h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 5 || redisState.userPresent || redisState.tokenPresent {
			t.Fatalf("redis mirror after redis retry = %+v, want stock 5 and user/token removed", redisState)
		}
	})
}

// Order read errors and unknown statuses fail closed: keep EXPIRING, do not
// release/compensate, and continue the batch to later rows.
func TestSeckillExpiryOrderReadErrorFailsClosedAndContinuesBatch(t *testing.T) {
	h := newExpiryHarness(t)

	type row struct {
		name       string
		activityID int64
		token      string
		err        error
	}
	rows := []row{
		{name: "unavailable", err: status.Error(codes.Unavailable, "order temporarily unavailable")},
		{name: "internal", err: status.Error(codes.Internal, "order read failed")},
		{name: "forbidden", err: status.Error(codes.PermissionDenied, "order belongs to another user")},
	}
	for i := range rows {
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
		rows[i].activityID = activityID
		rows[i].token = tokenHash
		h.orders.setErrorForOrder(id.OrderForSeckill(tokenHash), rows[i].err)
	}
	// A later, non-failing candidate must still be processed after the errors.
	successActivity, successToken := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, successActivity, 7, successToken, 4)

	h.runExpiry()

	for _, tc := range rows {
		got := h.state(t, tc.token)
		if got.status != "EXPIRING" || got.orderNo != "" || got.version != 2 {
			t.Fatalf("%s: state=%s order_no=%q version=%d, want EXPIRING/empty/2", tc.name, got.status, got.orderNo, got.version)
		}
		redisState := h.redisState(t, tc.activityID, 7, tc.token)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("%s: redis mirror = %+v, want unchanged reservation after read failure", tc.name, redisState)
		}
	}
	success := h.state(t, successToken)
	if success.status != "EXPIRED" || success.version != 3 {
		t.Fatalf("later success row = %s version %d, want EXPIRED version 3 (batch must continue)", success.status, success.version)
	}
	successRedis := h.redisState(t, successActivity, 7, successToken)
	if successRedis.stock != 5 || successRedis.userPresent || successRedis.tokenPresent {
		t.Fatalf("success row redis mirror = %+v, want stock 5 and user/token removed", successRedis)
	}
	if h.inventory.reservationCount() != 1 || h.inventory.holdCount() != 1 {
		t.Fatalf("inventory calls = reservation:%d hold:%d, want 1/1 for the single releasable row", h.inventory.reservationCount(), h.inventory.holdCount())
	}
}

// An unknown/future Order status must not release or compensate; retain
// EXPIRING for audit/retry.
func TestSeckillExpiryUnknownOrderStatusFailsClosed(t *testing.T) {
	h := newExpiryHarness(t)
	activityID, tokenHash := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, activityID, 7, tokenHash, 4)
	deterministic := id.OrderForSeckill(tokenHash)
	h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "FUTURE_ORDER_STATE"})

	h.runExpiry()

	got := h.state(t, tokenHash)
	if got.status != "EXPIRING" || got.orderNo != "" || got.version != 2 {
		t.Fatalf("unknown order status result = status:%s order_no:%s version:%d, want EXPIRING/empty/2", got.status, got.orderNo, got.version)
	}
	if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
		t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for unknown order status", h.inventory.reservationCount(), h.inventory.holdCount())
	}
	redisState := h.redisState(t, activityID, 7, tokenHash)
	if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
		t.Fatalf("redis mirror after unknown status = %+v, want unchanged reservation", redisState)
	}
}

// A missing activity row makes the no-order cleanup unresolvable: fail closed
// without calling Inventory or compensating.
func TestSeckillExpiryMissingActivityFailsClosed(t *testing.T) {
	h := newExpiryHarness(t)
	activityID := h.env.newID()
	tokenHash := expiryTokenHash(activityID)
	// Deliberately do not seed seckill_activities for this activity_id.
	h.insertQualification(t, activityID, 7, tokenHash, "ISSUED", "", "")

	h.runExpiry()

	got := h.state(t, tokenHash)
	if got.status != "EXPIRING" || got.version != 2 {
		t.Fatalf("missing activity result = %s version %d, want EXPIRING version 2", got.status, got.version)
	}
	if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
		t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for missing activity", h.inventory.reservationCount(), h.inventory.holdCount())
	}
}

// A stored non-empty order_no that conflicts with the deterministic number is
// not trusted. Absent deterministic evidence fails closed; found Order evidence
// repairs the stored number and projects from Order authority.
func TestSeckillExpiryStoredOrderNoMismatchHandledFromOrderEvidence(t *testing.T) {
	t.Run("deterministic order absent keeps EXPIRING", func(t *testing.T) {
		h := newExpiryHarness(t)
		activityID, tokenHash := h.seedQualification(t, "ISSUED", "ORD-LEGACY")
		h.seedRedisMirror(t, activityID, 7, tokenHash, 4)

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "EXPIRING" || got.orderNo != "ORD-LEGACY" || got.version != 2 {
			t.Fatalf("mismatch absent result = status:%s order_no:%s version:%d, want EXPIRING/ORD-LEGACY/2", got.status, got.orderNo, got.version)
		}
		if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 while order evidence is unresolved", h.inventory.reservationCount(), h.inventory.holdCount())
		}
		redisState := h.redisState(t, activityID, 7, tokenHash)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after mismatch = %+v, want unchanged reservation", redisState)
		}
	})

	t.Run("found deterministic Order repairs stored order_no", func(t *testing.T) {
		h := newExpiryHarness(t)
		_, tokenHash := h.seedQualification(t, "ISSUED", "ORD-LEGACY")
		deterministic := id.OrderForSeckill(tokenHash)
		h.orders.setOrder(&pb.Order{OrderNo: deterministic, UserId: 7, Status: "PENDING_PAYMENT"})

		h.runExpiry()

		got := h.state(t, tokenHash)
		if got.status != "ORDERING" || got.orderNo != deterministic || got.version != 3 {
			t.Fatalf("mismatch repair result = status:%s order_no:%s version:%d, want ORDERING/%s/3", got.status, got.orderNo, got.version, deterministic)
		}
		req := h.orders.lastRequest()
		if req == nil || req.GetOrderNo() != deterministic {
			t.Fatalf("GetOrder request = %+v, want deterministic order %s", req, deterministic)
		}
		if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
			t.Fatalf("inventory calls = reservation:%d hold:%d, want 0/0 for an existing order", h.inventory.reservationCount(), h.inventory.holdCount())
		}
	})
}

// The per-row context budget bounds a blocked Order call. The blocked row stays
// EXPIRING and the next row in the same batch is still processed.
func TestSeckillExpiryPerRowTimeoutKeepsExpiringAndContinuesBatch(t *testing.T) {
	oldTimeout := seckillExpiryRowTimeout
	seckillExpiryRowTimeout = 150 * time.Millisecond
	t.Cleanup(func() { seckillExpiryRowTimeout = oldTimeout })

	h := newExpiryHarness(t)
	blockedActivity, blockedToken := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, blockedActivity, 7, blockedToken, 4)
	h.orders.setBlockOrderNo(id.OrderForSeckill(blockedToken))
	nextActivity, nextToken := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, nextActivity, 7, nextToken, 4)

	started := time.Now()
	h.runExpiry()
	elapsed := time.Since(started)
	if elapsed > 5*time.Second {
		t.Fatalf("expiry batch took %s with a %s per-row budget; the blocked call was not bounded", elapsed, seckillExpiryRowTimeout)
	}

	blocked := h.state(t, blockedToken)
	if blocked.status != "EXPIRING" || blocked.version != 2 {
		t.Fatalf("blocked row = %s version %d, want EXPIRING version 2", blocked.status, blocked.version)
	}
	blockedRedis := h.redisState(t, blockedActivity, 7, blockedToken)
	if blockedRedis.stock != 4 || !blockedRedis.userPresent || !blockedRedis.tokenPresent {
		t.Fatalf("blocked row redis mirror = %+v, want unchanged reservation", blockedRedis)
	}
	next := h.state(t, nextToken)
	if next.status != "EXPIRED" || next.version != 3 {
		t.Fatalf("next row after timeout = %s version %d, want EXPIRED version 3", next.status, next.version)
	}
	if h.inventory.reservationCount() != 1 || h.inventory.holdCount() != 1 {
		t.Fatalf("inventory calls = reservation:%d hold:%d, want 1/1 for the unblocked row only", h.inventory.reservationCount(), h.inventory.holdCount())
	}
}

// Batch coverage with a non-first candidate rejected by the target guard
// (Inventory hold disposition). The first row succeeds, the later guarded row
// has zero Redis/final side effects, and other later rows converge correctly.
func TestSeckillExpiryBatchNonFirstGuardRejectsWithoutSideEffects(t *testing.T) {
	h := newExpiryHarness(t)

	firstActivity, firstToken := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, firstActivity, 7, firstToken, 4)

	guardedActivity, guardedToken := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, guardedActivity, 7, guardedToken, 4)
	h.inventory.setHoldErrForRef(guardedToken, status.Error(codes.AlreadyExists, "mapping without reservation or duplicate mapping"))

	pendingActivity, pendingToken := h.seedQualification(t, "ISSUED", "")
	h.seedRedisMirror(t, pendingActivity, 7, pendingToken, 4)
	pendingDeterministic := id.OrderForSeckill(pendingToken)
	h.orders.setOrderFor(pendingDeterministic, &pb.Order{OrderNo: pendingDeterministic, UserId: 7, Status: "PENDING_PAYMENT"})

	orderingActivity, orderingToken := h.seedQualification(t, "ORDERING", "")
	h.seedRedisMirror(t, orderingActivity, 7, orderingToken, 4)

	lastActivity, lastToken := h.seedQualification(t, "FAILED", "")
	h.seedRedisMirror(t, lastActivity, 7, lastToken, 4)

	h.runExpiry()

	first := h.state(t, firstToken)
	if first.status != "EXPIRED" || first.version != 3 {
		t.Fatalf("first row = %s version %d, want EXPIRED version 3", first.status, first.version)
	}
	firstRedis := h.redisState(t, firstActivity, 7, firstToken)
	if firstRedis.stock != 5 || firstRedis.userPresent || firstRedis.tokenPresent {
		t.Fatalf("first row redis mirror = %+v, want compensation", firstRedis)
	}

	guarded := h.state(t, guardedToken)
	if guarded.status != "EXPIRING" || guarded.version != 2 || guarded.orderNo != "" {
		t.Fatalf("guarded non-first row = status:%s order_no:%q version:%d, want EXPIRING/empty/2", guarded.status, guarded.orderNo, guarded.version)
	}
	guardedRedis := h.redisState(t, guardedActivity, 7, guardedToken)
	if guardedRedis.stock != 4 || !guardedRedis.userPresent || !guardedRedis.tokenPresent {
		t.Fatalf("guarded row redis mirror = %+v, want zero compensation side effects", guardedRedis)
	}

	pending := h.state(t, pendingToken)
	if pending.status != "ORDERING" || pending.orderNo != pendingDeterministic || pending.version != 3 {
		t.Fatalf("pending non-first row = status:%s order_no:%s version:%d, want ORDERING/%s/3", pending.status, pending.orderNo, pending.version, pendingDeterministic)
	}
	pendingRedis := h.redisState(t, pendingActivity, 7, pendingToken)
	if pendingRedis.stock != 4 || !pendingRedis.userPresent || !pendingRedis.tokenPresent {
		t.Fatalf("pending row redis mirror = %+v, want no compensation", pendingRedis)
	}

	ordering := h.state(t, orderingToken)
	if ordering.status != "ORDERING" || ordering.version != 1 {
		t.Fatalf("ORDERING row = %s version %d, want ORDERING version 1 (never scanned)", ordering.status, ordering.version)
	}
	orderingRedis := h.redisState(t, orderingActivity, 7, orderingToken)
	if orderingRedis.stock != 4 || !orderingRedis.userPresent || !orderingRedis.tokenPresent {
		t.Fatalf("ORDERING row redis mirror = %+v, want untouched", orderingRedis)
	}

	last := h.state(t, lastToken)
	if last.status != "EXPIRED" || last.version != 3 {
		t.Fatalf("last row after guarded non-first row = %s version %d, want EXPIRED version 3", last.status, last.version)
	}
	lastRedis := h.redisState(t, lastActivity, 7, lastToken)
	if lastRedis.stock != 5 || lastRedis.userPresent || lastRedis.tokenPresent {
		t.Fatalf("last row redis mirror = %+v, want compensation", lastRedis)
	}
}

// An expired ISSUED qualification read through GetQualification returns the
// stored ISSUED; no read path synthesizes EXPIRED from expires_at.
func TestSeckillExpiryReadPathReturnsStoredIssued(t *testing.T) {
	h := newExpiryHarness(t)
	activityID := h.env.newID()
	h.env.seedActivity(t, activityID, "ACTIVE", time.Now().Add(time.Hour))
	const rawToken = "expiry-read-token"
	tokenHash := hashToken(rawToken)
	h.insertQualification(t, activityID, 7, tokenHash, "ISSUED", "", "")
	h.setExpiresAtSecondsFromNow(t, tokenHash, -60)

	q, err := h.svc.GetQualification(context.Background(), &pb.GetSeckillQualificationRequest{UserId: 7, Token: rawToken})
	if err != nil {
		t.Fatalf("GetQualification: %v", err)
	}
	if q.GetStatus() != "ISSUED" {
		t.Fatalf("GetQualification status = %q, want stored ISSUED (no read-time EXPIRED synthesis)", q.GetStatus())
	}
}

// The production per-row budget is 20s and strictly below the 60s EXPIRING
// lease; the lease itself is the fixed 60s protocol value.
func TestSeckillExpiryBudgetStaysBelowLease(t *testing.T) {
	if seckillExpiryRowTimeout != 20*time.Second {
		t.Fatalf("seckillExpiryRowTimeout = %s, want 20s", seckillExpiryRowTimeout)
	}
	if seckillExpiryLeaseSeconds != 60 {
		t.Fatalf("seckillExpiryLeaseSeconds = %d, want 60", seckillExpiryLeaseSeconds)
	}
	if seckillExpiryRowTimeout >= time.Duration(seckillExpiryLeaseSeconds)*time.Second {
		t.Fatalf("per-row budget %s is not below the %ds lease", seckillExpiryRowTimeout, seckillExpiryLeaseSeconds)
	}
}
