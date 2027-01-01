package integration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/mq"
	"gin-kratos-gorm/internal/platform/outbox"
	platformredis "gin-kratos-gorm/internal/platform/redis"
	"gin-kratos-gorm/internal/services/inventory"
	"gin-kratos-gorm/internal/services/order"
	"gin-kratos-gorm/internal/services/payment"
	"gin-kratos-gorm/internal/services/seckill"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
	goredis "github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// ---------------------------------------------------------------------------
// SPEC-0033 T031 cross-service harness.
//
// Every dependency is real: disposable MySQL databases built by the production
// migrations, Redis, JetStream, the real Inventory/Order/Payment/Seckill
// services, and real gRPC between them. Payment is wrapped only at its gRPC
// server so a permanent CreateIntent failure can be injected; everything else
// (including the paid path) delegates to the real Payment service.
// ---------------------------------------------------------------------------

const (
	recSeckillStream = "SECKILL"
	recMallStream    = "MALL"
	recTokenSecret   = "seckill-cross-service-e2e-secret"

	recSeckillWorkerDurable      = "seckill-order-worker"
	recSeckillCancelledDurable   = "seckill-order-cancelled"
	recSeckillPaidDurable        = "seckill-order-paid"
	recInventoryCancelledDurable = "inventory-order-cancelled"
)

var recHarnessCounter atomic.Int64

// recOrderCommand mirrors the unexported seckill order command JSON contract.
type recOrderCommand struct {
	ActivityID      int64  `json:"activity_id"`
	UserID          int64  `json:"user_id"`
	SKU             int64  `json:"sku_id"`
	PriceCent       int64  `json:"price_cent"`
	Quantity        int32  `json:"quantity"`
	TokenHash       string `json:"token_hash"`
	AddressID       int64  `json:"address_id"`
	ReceiverName    string `json:"receiver_name"`
	ReceiverPhone   string `json:"receiver_phone"`
	ReceiverAddress string `json:"receiver_address"`
	ExpiresAtUnix   int64  `json:"expires_at_unix"`
}

type recDLQRecord struct {
	Seq     uint64
	Command recOrderCommand
	Error   string
}

type recQualification struct {
	Status    string
	OrderNo   string
	PaymentNo string
	Version   int64
	UpdatedAt time.Time
}

type recMirrorState struct {
	Stock        int64
	UserPresent  bool
	TokenPresent bool
}

// recGate lets the test hold both concurrent Payment CreateIntent calls at the
// real gRPC boundary until the test has observed that both handlers arrived.
type recGate struct {
	target      int
	mu          sync.Mutex
	arrived     int
	reached     chan struct{}
	release     chan struct{}
	reachedOnce sync.Once
	releaseOnce sync.Once
}

func newRecGate(target int) *recGate {
	return &recGate{
		target:  target,
		reached: make(chan struct{}),
		release: make(chan struct{}),
	}
}

func (g *recGate) wait(ctx context.Context) error {
	g.mu.Lock()
	g.arrived++
	if g.arrived >= g.target {
		g.reachedOnce.Do(func() { close(g.reached) })
	}
	g.mu.Unlock()
	select {
	case <-g.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g *recGate) open() {
	g.releaseOnce.Do(func() { close(g.release) })
}

func (g *recGate) arrivedCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.arrived
}

func (g *recGate) waitReached(t *testing.T, timeout time.Duration) {
	t.Helper()
	select {
	case <-g.reached:
	case <-time.After(timeout):
		t.Fatalf("only %d of %d Worker handlers reached the real Payment CreateIntent boundary within %s",
			g.arrivedCount(), g.target, timeout)
	}
}

// recPaymentServer is the real gRPC Payment server decision point. It embeds
// the real Payment service and only overrides CreateIntent for fault injection
// or the concurrency gate. ListOrderIntents/Callback/etc still use real Payment.
type recPaymentServer struct {
	*payment.Service

	mu          sync.Mutex
	createCalls int
	failCreate  bool
	gate        *recGate
}

func (s *recPaymentServer) CreateIntent(ctx context.Context, in *pb.CreateIntentRequest) (*pb.Intent, error) {
	s.mu.Lock()
	s.createCalls++
	failCreate := s.failCreate
	gate := s.gate
	s.mu.Unlock()
	if gate != nil {
		if err := gate.wait(ctx); err != nil {
			return nil, status.Error(codes.Unavailable, "cross-service payment gate: "+err.Error())
		}
	}
	if failCreate {
		return nil, status.Error(codes.FailedPrecondition, "injected permanent CreateIntent failure")
	}
	return s.Service.CreateIntent(ctx, in)
}

func (s *recPaymentServer) setFailCreate(fail bool) {
	s.mu.Lock()
	s.failCreate = fail
	s.mu.Unlock()
}

func (s *recPaymentServer) setGate(gate *recGate) {
	s.mu.Lock()
	s.gate = gate
	s.mu.Unlock()
}

func (s *recPaymentServer) paymentCreateCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createCalls
}

// recMapAppErr mirrors grpcx's production error mapper: domain apperr values
// become their gRPC codes, while already-classified status errors (for example
// the injected Payment failure) pass through unchanged.
func recMapAppErr(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	if err == nil {
		return resp, nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return resp, apperr.GRPC(err)
	}
	return resp, err
}

func recGRPCServer(t *testing.T, register func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for cross-service gRPC boundary: %v", err)
	}
	server := grpc.NewServer(grpc.UnaryInterceptor(recMapAppErr))
	register(server)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(func() {
		server.Stop()
		_ = lis.Close()
	})
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial cross-service gRPC boundary: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

type recHarness struct {
	t      *testing.T
	logger *slog.Logger
	nats   string

	orderDB     *sql.DB
	inventoryDB *sql.DB
	paymentDB   *sql.DB
	seckillDB   *sql.DB
	redis       goredis.UniversalClient

	inventorySvc  *inventory.Service
	orderSvc      *order.Service
	paymentSvc    *payment.Service
	paymentServer *recPaymentServer
	seckillSvc    *seckill.Service

	inventoryClient pb.InventoryServiceClient
	orderClient     pb.OrderServiceClient
	paymentClient   pb.PaymentServiceClient

	controlMQ *mq.Client

	mu    sync.Mutex
	base  string
	idSeq int64
}

func recRequireEnv(t *testing.T) (dsn, redisAddr, natsURL string) {
	t.Helper()
	missing := make([]string, 0, 3)
	for _, name := range []string{"TEST_MYSQL_DSN", "TEST_REDIS_ADDR", "TEST_NATS_URL"} {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		if os.Getenv("TEST_REQUIRE_INTEGRATION") == "1" {
			t.Fatalf("%s required when TEST_REQUIRE_INTEGRATION=1 (missing: %s)",
				strings.Join(missing, ", "), strings.Join(missing, ", "))
		}
		t.Skipf("set %s to run the SPEC-0033 cross-service convergence test",
			strings.Join(missing, ", "))
	}
	return os.Getenv("TEST_MYSQL_DSN"), os.Getenv("TEST_REDIS_ADDR"), os.Getenv("TEST_NATS_URL")
}

func newRecHarness(t *testing.T) *recHarness {
	t.Helper()
	dsn, redisAddr, natsURL := recRequireEnv(t)
	baseMicros := time.Now().UnixMicro() + recHarnessCounter.Add(1)*1_000_000
	base := fmt.Sprintf("mall_rec33_%d", baseMicros)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := &recHarness{
		t:      t,
		logger: logger,
		nats:   natsURL,
		base:   base,
		idSeq:  baseMicros + 1_000_000,
	}
	h.orderDB = chainDB(t, dsn, base+"_order", filepath.Join("..", "..", "migrations", "order"))
	h.inventoryDB = chainDB(t, dsn, base+"_inventory", filepath.Join("..", "..", "migrations", "inventory"))
	h.paymentDB = chainDB(t, dsn, base+"_payment", filepath.Join("..", "..", "migrations", "payment"))
	h.seckillDB = chainDB(t, dsn, base+"_seckill", filepath.Join("..", "..", "migrations", "seckill"))
	// 0014 removes the old smoke seed; the real Inventory service requires a
	// normal stock row for the activity allocation path.
	if _, err := h.inventoryDB.Exec(`INSERT INTO inventory_stocks
		(sku_id, warehouse_id, on_hand, reserved, version) VALUES (1, 1, 100, 0, 1)`); err != nil {
		t.Fatalf("seed Inventory stock for cross-service convergence: %v", err)
	}
	// Keep qualification activity IDs unique across tests and across repeated
	// runs on a shared JetStream server; otherwise old test messages could
	// target a new qualification and make the run non-deterministic.
	if _, err := h.seckillDB.Exec(fmt.Sprintf("ALTER TABLE seckill_activities AUTO_INCREMENT = %d", baseMicros)); err != nil {
		t.Fatalf("set unique seckill activity id base: %v", err)
	}

	cache, err := platformredis.Open(platformredis.Config{
		Mode: "standalone", Addrs: []string{redisAddr}, Password: os.Getenv("TEST_REDIS_PASSWORD"),
	})
	if err != nil {
		t.Fatalf("open redis for cross-service convergence: %v", err)
	}
	h.redis = cache
	t.Cleanup(func() { _ = cache.Close() })

	h.inventorySvc = inventory.New(h.inventoryDB, logger)
	h.inventoryClient = pb.NewInventoryServiceClient(recGRPCServer(t, func(s *grpc.Server) {
		pb.RegisterInventoryServiceServer(s, h.inventorySvc)
	}))

	h.orderSvc = order.New(h.orderDB, nil, logger, nil, nil, h.inventoryClient, nil)
	h.orderClient = pb.NewOrderServiceClient(recGRPCServer(t, func(s *grpc.Server) {
		pb.RegisterOrderServiceServer(s, h.orderSvc)
	}))

	h.paymentSvc = payment.New(h.paymentDB, h.orderClient, "", logger)
	h.paymentServer = &recPaymentServer{Service: h.paymentSvc}
	h.paymentClient = pb.NewPaymentServiceClient(recGRPCServer(t, func(s *grpc.Server) {
		pb.RegisterPaymentServiceServer(s, h.paymentServer)
	}))

	h.controlMQ = h.connectMQ(t)
	if err := seckill.EnsureStream(h.controlMQ); err != nil {
		t.Fatalf("ensure seckill stream: %v", err)
	}
	h.seckillSvc = seckill.New(h.seckillDB, h.inventoryClient, h.orderClient, h.paymentClient,
		h.controlMQ, h.redis, logger, recTokenSecret)
	h.deleteTestDurables(t)
	// The production durable names are intentionally shared with the service
	// tests. Always remove them on teardown: leaving the broad
	// seckill-order-worker consumer behind blocks per-activity filtered
	// consumers on the WorkQueue stream for subsequent suites.
	t.Cleanup(func() { h.deleteTestDurables(t) })
	return h
}

func (h *recHarness) connectMQ(t *testing.T) *mq.Client {
	t.Helper()
	client, err := mq.Connect(h.nats)
	if err != nil {
		t.Fatalf("connect NATS %s: %v", h.nats, err)
	}
	t.Cleanup(client.Close)
	return client
}

// deleteTestDurables drops the production durable names before a scenario so
// state from a previous run on the shared JetStream server cannot leak into
// this test. The assertions use unique activity/order identifiers.
func (h *recHarness) deleteTestDurables(t *testing.T) {
	t.Helper()
	for _, d := range []struct{ stream, durable string }{
		{recMallStream, recInventoryCancelledDurable},
		{recMallStream, recSeckillCancelledDurable},
		{recMallStream, recSeckillPaidDurable},
		{recSeckillStream, recSeckillWorkerDurable},
	} {
		if err := h.controlMQ.JS.DeleteConsumer(d.stream, d.durable); err != nil && !errors.Is(err, nats.ErrConsumerNotFound) {
			t.Logf("delete durable %s/%s: %v", d.stream, d.durable, err)
		}
	}
}

func (h *recHarness) startOrderOutboxRelay(t *testing.T, interval time.Duration) {
	t.Helper()
	client := h.connectMQ(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go outbox.Relay(ctx, h.orderDB, client, h.logger, interval)
}

func (h *recHarness) startInventoryCancelledConsumer(t *testing.T) {
	t.Helper()
	client := h.connectMQ(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go inventory.RunOrderCancelledConsumer(ctx, client, h.inventorySvc, h.logger)
	h.waitConsumer(t, recMallStream, recInventoryCancelledDurable, 5*time.Second)
}

func (h *recHarness) startSeckillOrderConsumers(t *testing.T) {
	t.Helper()
	client := h.connectMQ(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go seckill.RunOrderCancelledConsumer(ctx, client, h.seckillSvc, h.logger)
	go seckill.RunOrderPaidConsumer(ctx, client, h.seckillSvc, h.logger)
	h.waitConsumer(t, recMallStream, recSeckillCancelledDurable, 5*time.Second)
	h.waitConsumer(t, recMallStream, recSeckillPaidDurable, 5*time.Second)
}

func (h *recHarness) startSeckillExpiry(t *testing.T, interval time.Duration) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go h.seckillSvc.RunQualificationExpiry(ctx, interval)
	time.Sleep(interval)
}

func (h *recHarness) startOrderExpiry(t *testing.T, interval time.Duration) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go order.RunExpiry(ctx, h.orderDB, h.orderSvc, h.logger, interval)
	time.Sleep(interval)
}

type recWorker struct {
	cancel   context.CancelFunc
	client   *mq.Client
	stopOnce sync.Once
}

func (w *recWorker) stop() {
	w.stopOnce.Do(func() {
		w.cancel()
		// RunOrderWorker ignores the context for the subscription itself, so
		// closing the real NATS connection is what removes this worker.
		w.client.Close()
	})
}

func (h *recHarness) startWorker(t *testing.T, concurrency int) *recWorker {
	t.Helper()
	client := h.connectMQ(t)
	svc := seckill.New(h.seckillDB, h.inventoryClient, h.orderClient, h.paymentClient,
		client, h.redis, h.logger, recTokenSecret)
	ctx, cancel := context.WithCancel(context.Background())
	go svc.RunOrderWorker(ctx, concurrency)
	worker := &recWorker{cancel: cancel, client: client}
	t.Cleanup(worker.stop)
	h.waitConsumer(t, recSeckillStream, recSeckillWorkerDurable, 5*time.Second)
	_ = client.Conn.FlushTimeout(time.Second)
	time.Sleep(100 * time.Millisecond)
	return worker
}

func (h *recHarness) waitConsumer(t *testing.T, stream, durable string, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("durable consumer %s/%s", stream, durable), func() (bool, error) {
		if _, err := h.controlMQ.JS.ConsumerInfo(stream, durable); err != nil {
			return false, nil
		}
		return true, nil
	})
}

func recWaitFor(t *testing.T, timeout time.Duration, desc string, fn func() (bool, error)) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for {
		ok, err := fn()
		if err == nil && ok {
			return
		}
		if err != nil {
			lastErr = err
		}
		if time.Now().After(deadline) {
			if lastErr != nil {
				t.Fatalf("timed out waiting for %s: %v", desc, lastErr)
			}
			t.Fatalf("timed out waiting for %s", desc)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func recQueryInt(db *sql.DB, query string, args ...any) (int64, error) {
	var n int64
	err := db.QueryRow(query, args...).Scan(&n)
	return n, err
}

func recCount(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()
	n, err := recQueryInt(db, query, args...)
	if err != nil {
		t.Fatalf("query count: %v\n%s", err, query)
	}
	return n
}

func recHashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func recRedisKeys(activityID int64) (meta, stock, users, tokens string) {
	meta = fmt.Sprintf("seckill:{%d}:meta", activityID)
	stock = fmt.Sprintf("seckill:{%d}:stock", activityID)
	users = fmt.Sprintf("seckill:{%d}:users", activityID)
	tokens = fmt.Sprintf("seckill:{%d}:tokens", activityID)
	return meta, stock, users, tokens
}

func (h *recHarness) nextID() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.idSeq++
	return h.idSeq
}

func (h *recHarness) newTokenHash(label string) string {
	seq := h.nextID()
	return recHashToken(fmt.Sprintf("%s-%d-%s", h.base, seq, label))
}

func (h *recHarness) trackActivityKeys(t *testing.T, activityID int64) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		meta, stock, users, tokens := recRedisKeys(activityID)
		_ = h.redis.Del(ctx, meta, stock, users, tokens).Err()
	})
}

// createActiveActivity uses the real Seckill + Inventory services to create,
// publish, allocate and warm an activity.
func (h *recHarness) createActiveActivity(t *testing.T, stockTotal int64) (activityID, skuID, priceCent int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	now := time.Now()
	skuID, priceCent = 1, 100
	created, err := h.seckillSvc.CreateActivity(ctx, &pb.CreateSeckillActivityRequest{
		CampaignId: h.nextID(), SkuId: skuID, WarehouseId: 1,
		Name: fmt.Sprintf("rec-%s", h.base), PriceCent: priceCent, StockTotal: stockTotal,
		PerUserLimit: 1, StartAtUnix: now.Add(-time.Hour).Unix(), EndAtUnix: now.Add(2 * time.Hour).Unix(),
	})
	if err != nil {
		t.Fatalf("create seckill activity: %v", err)
	}
	activityID = created.GetId()
	h.trackActivityKeys(t, activityID)
	if _, err := h.seckillSvc.PublishActivity(ctx, &pb.SeckillActivityCommand{Id: activityID}); err != nil {
		t.Fatalf("publish seckill activity %d: %v", activityID, err)
	}
	return activityID, skuID, priceCent
}

func (h *recHarness) seedMirror(t *testing.T, activityID, userID int64, tokenHash string, stock int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	meta, stockKey, users, tokens := recRedisKeys(activityID)
	pipe := h.redis.TxPipeline()
	pipe.HSet(ctx, meta, "status", "ACTIVE")
	pipe.Set(ctx, stockKey, stock, time.Hour)
	pipe.HSet(ctx, users, fmt.Sprintf("%d", userID), tokenHash)
	pipe.HSet(ctx, tokens, tokenHash, "ISSUED")
	if _, err := pipe.Exec(ctx); err != nil {
		t.Fatalf("seed Redis admission mirror for activity %d: %v", activityID, err)
	}
}

func (h *recHarness) redisStock(t *testing.T, activityID int64) int64 {
	t.Helper()
	_, stockKey, _, _ := recRedisKeys(activityID)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	value, err := h.redis.Get(ctx, stockKey).Int64()
	if err != nil {
		t.Fatalf("read Redis stock mirror for activity %d: %v", activityID, err)
	}
	return value
}

func (h *recHarness) waitRedisStock(t *testing.T, activityID, want int64, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("Redis stock mirror %d = %d", activityID, want), func() (bool, error) {
		_, stockKey, _, _ := recRedisKeys(activityID)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		value, err := h.redis.Get(ctx, stockKey).Int64()
		if err != nil {
			return false, nil
		}
		return value == want, nil
	})
}

func (h *recHarness) mirrorState(activityID, userID int64, tokenHash string) recMirrorState {
	h.t.Helper()
	_, stockKey, users, tokens := recRedisKeys(activityID)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var state recMirrorState
	var err error
	state.Stock, err = h.redis.Get(ctx, stockKey).Int64()
	if err != nil {
		h.t.Fatalf("read Redis stock mirror: %v", err)
	}
	state.UserPresent, err = h.redis.HExists(ctx, users, fmt.Sprintf("%d", userID)).Result()
	if err != nil {
		h.t.Fatalf("read Redis user mirror: %v", err)
	}
	state.TokenPresent, err = h.redis.HExists(ctx, tokens, tokenHash).Result()
	if err != nil {
		h.t.Fatalf("read Redis token mirror: %v", err)
	}
	return state
}

func (h *recHarness) holdQualification(t *testing.T, activityID int64, tokenHash string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := h.inventoryClient.HoldSeckillStock(ctx, &pb.HoldSeckillStockRequest{
		ActivityId: activityID, Quantity: 1, RefNo: tokenHash,
	}); err != nil {
		t.Fatalf("hold seckill stock for activity %d: %v", activityID, err)
	}
}

func (h *recHarness) createSeckillOrder(t *testing.T, activityID, userID, skuID, priceCent int64, tokenHash string) *pb.Order {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	o, err := h.orderClient.CreateSeckillOrder(ctx, &pb.CreateSeckillOrderRequest{
		ActivityId: activityID, UserId: userID, SkuId: skuID, PriceCent: priceCent, Quantity: 1,
		TokenHash: tokenHash, AddressId: 1, ReceiverName: "Rec", ReceiverPhone: "1", ReceiverAddress: "R",
		ExpireAtUnix: time.Now().Add(30 * time.Minute).Unix(),
	})
	if err != nil {
		t.Fatalf("real Order.CreateSeckillOrder for activity %d: %v", activityID, err)
	}
	if o.GetOrderNo() == "" {
		t.Fatalf("Order.CreateSeckillOrder returned an empty order number")
	}
	return o
}

func (h *recHarness) seedQualification(t *testing.T, activityID, userID int64, tokenHash, status, orderNo, paymentNo string, expiresAt time.Time, version int64) int64 {
	t.Helper()
	res, err := h.seckillDB.Exec(`INSERT INTO seckill_qualifications
		(activity_id, user_id, token_hash, status, order_no, payment_no, expires_at, published_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?)`,
		activityID, userID, tokenHash, status, orderNo, paymentNo, expiresAt, version)
	if err != nil {
		t.Fatalf("seed qualification %s (%s): %v", tokenHash, status, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (h *recHarness) loadQualification(tokenHash string) (recQualification, error) {
	var q recQualification
	err := h.seckillDB.QueryRow(`SELECT status, order_no, payment_no, version, updated_at
		FROM seckill_qualifications WHERE token_hash=?`, tokenHash).
		Scan(&q.Status, &q.OrderNo, &q.PaymentNo, &q.Version, &q.UpdatedAt)
	return q, err
}

func (h *recHarness) qualification(t *testing.T, tokenHash string) recQualification {
	t.Helper()
	q, err := h.loadQualification(tokenHash)
	if err != nil {
		t.Fatalf("read qualification %s: %v", tokenHash, err)
	}
	return q
}

func (h *recHarness) waitQualification(t *testing.T, tokenHash, desc string, timeout time.Duration, pred func(recQualification) bool) recQualification {
	t.Helper()
	var out recQualification
	recWaitFor(t, timeout, "qualification "+desc, func() (bool, error) {
		q, err := h.loadQualification(tokenHash)
		if err != nil {
			return false, nil
		}
		if pred(q) {
			out = q
			return true, nil
		}
		return false, nil
	})
	return out
}

func (h *recHarness) waitQualificationStatus(t *testing.T, tokenHash, want string, timeout time.Duration) recQualification {
	t.Helper()
	return h.waitQualification(t, tokenHash, fmt.Sprintf("%s status %s", tokenHash, want), timeout, func(q recQualification) bool {
		return q.Status == want
	})
}

func (h *recHarness) orderStatus(t *testing.T, orderNo string) string {
	t.Helper()
	var status string
	if err := h.orderDB.QueryRow(`SELECT status FROM orders WHERE order_no=?`, orderNo).Scan(&status); err != nil {
		t.Fatalf("read order %s status: %v", orderNo, err)
	}
	return status
}

func (h *recHarness) waitOrderStatus(t *testing.T, orderNo, want string, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("order %s status %s", orderNo, want), func() (bool, error) {
		var status string
		err := h.orderDB.QueryRow(`SELECT status FROM orders WHERE order_no=?`, orderNo).Scan(&status)
		if err != nil {
			return false, nil
		}
		return status == want, nil
	})
}

func (h *recHarness) waitReservationStatus(t *testing.T, orderNo string, skuID int64, want string, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("inventory reservation %s sku %d status %s", orderNo, skuID, want), func() (bool, error) {
		var status string
		err := h.inventoryDB.QueryRow(`SELECT status FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderNo, skuID).Scan(&status)
		if err != nil {
			return false, nil
		}
		return status == want, nil
	})
}

func (h *recHarness) waitMappingStatus(t *testing.T, orderNo string, skuID int64, want string, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("seckill mapping %s sku %d status %s", orderNo, skuID, want), func() (bool, error) {
		var status string
		err := h.inventoryDB.QueryRow(`SELECT status FROM seckill_order_stock WHERE order_no=? AND sku_id=?`, orderNo, skuID).Scan(&status)
		if err != nil {
			return false, nil
		}
		return status == want, nil
	})
}

func (h *recHarness) reservationStatus(t *testing.T, orderNo string, skuID int64) string {
	t.Helper()
	var status string
	if err := h.inventoryDB.QueryRow(`SELECT status FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderNo, skuID).Scan(&status); err != nil {
		t.Fatalf("read reservation status for %s: %v", orderNo, err)
	}
	return status
}

func (h *recHarness) mappingStatus(t *testing.T, orderNo string, skuID int64) string {
	t.Helper()
	var status string
	if err := h.inventoryDB.QueryRow(`SELECT status FROM seckill_order_stock WHERE order_no=? AND sku_id=?`, orderNo, skuID).Scan(&status); err != nil {
		t.Fatalf("read mapping status for %s: %v", orderNo, err)
	}
	return status
}

func (h *recHarness) mappingStatusesByRef(t *testing.T, activityID int64, refNo string) []string {
	t.Helper()
	rows, err := h.inventoryDB.Query(`SELECT status FROM seckill_order_stock
		WHERE activity_id=? AND ref_no=? ORDER BY id`, activityID, refNo)
	if err != nil {
		t.Fatalf("read mapping statuses for activity %d ref %s: %v", activityID, refNo, err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			t.Fatalf("scan mapping status: %v", err)
		}
		out = append(out, status)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate mapping statuses: %v", err)
	}
	return out
}

func (h *recHarness) bucketState(t *testing.T, activityID int64) (available, held int64) {
	t.Helper()
	if err := h.inventoryDB.QueryRow(`SELECT available, held FROM seckill_stocks WHERE activity_id=?`, activityID).
		Scan(&available, &held); err != nil {
		t.Fatalf("read seckill bucket %d: %v", activityID, err)
	}
	return available, held
}

func (h *recHarness) ledgerCount(t *testing.T, activityID int64, reason, refNo string) int64 {
	t.Helper()
	return recCount(t, h.inventoryDB,
		`SELECT COUNT(*) FROM seckill_stock_ledger WHERE activity_id=? AND reason=? AND ref_no=?`,
		activityID, reason, refNo)
}

func (h *recHarness) orderRowsForToken(t *testing.T, tokenHash string) int64 {
	t.Helper()
	return recCount(t, h.orderDB, `SELECT COUNT(*) FROM orders WHERE client_request_id=?`, tokenHash)
}

func (h *recHarness) paymentIntentRows(t *testing.T, orderNo string) int64 {
	t.Helper()
	return recCount(t, h.paymentDB, `SELECT COUNT(*) FROM payment_intents WHERE order_no=?`, orderNo)
}

func (h *recHarness) holdLedgerRows(t *testing.T, activityID int64, tokenHash string) (hold, release int64) {
	t.Helper()
	hold = h.ledgerCount(t, activityID, "HOLD", tokenHash)
	release = h.ledgerCount(t, activityID, "RELEASE_HOLD", tokenHash)
	return hold, release
}

func (h *recHarness) outboxPayload(t *testing.T, eventType, aggregateID string) []byte {
	t.Helper()
	var payload []byte
	if err := h.orderDB.QueryRow(`SELECT payload FROM outbox_events
		WHERE event_type=? AND aggregate_id=? ORDER BY id DESC LIMIT 1`, eventType, aggregateID).Scan(&payload); err != nil {
		t.Fatalf("read outbox payload %s/%s: %v", eventType, aggregateID, err)
	}
	return payload
}

func (h *recHarness) publishCommand(t *testing.T, cmd recOrderCommand) {
	t.Helper()
	payload, err := json.Marshal(cmd)
	if err != nil {
		t.Fatalf("marshal seckill command: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.controlMQ.Publish(ctx, fmt.Sprintf("seckill.order.requested.%d", cmd.ActivityID), payload); err != nil {
		t.Fatalf("publish seckill command for activity %d: %v", cmd.ActivityID, err)
	}
}

func (h *recHarness) publishRaw(t *testing.T, subject string, payload []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.controlMQ.Publish(ctx, subject, payload); err != nil {
		t.Fatalf("publish %s: %v", subject, err)
	}
}

func (h *recHarness) seedDLQ(t *testing.T, cmd recOrderCommand, cause string) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"command": cmd, "error": cause, "failed_at": time.Now().Unix(),
	})
	if err != nil {
		t.Fatalf("marshal seeded DLQ: %v", err)
	}
	h.publishRaw(t, fmt.Sprintf("seckill.order.dlq.%d", cmd.ActivityID), payload)
}

func (h *recHarness) dlqRecord(activityID int64, afterSeq uint64) (recDLQRecord, bool, error) {
	raw, err := h.controlMQ.JS.GetLastMsg(recSeckillStream, fmt.Sprintf("seckill.order.dlq.%d", activityID))
	if errors.Is(err, nats.ErrMsgNotFound) {
		return recDLQRecord{}, false, nil
	}
	if err != nil {
		return recDLQRecord{}, false, err
	}
	if raw.Sequence <= afterSeq {
		return recDLQRecord{}, false, nil
	}
	var envelope struct {
		Command recOrderCommand `json:"command"`
		Error   string          `json:"error"`
	}
	if err := json.Unmarshal(raw.Data, &envelope); err != nil {
		return recDLQRecord{}, false, err
	}
	return recDLQRecord{Seq: raw.Sequence, Command: envelope.Command, Error: envelope.Error}, true, nil
}

func (h *recHarness) waitDLQRecord(t *testing.T, activityID int64, afterSeq uint64, timeout time.Duration) recDLQRecord {
	t.Helper()
	var out recDLQRecord
	recWaitFor(t, timeout, fmt.Sprintf("seckill DLQ record for activity %d", activityID), func() (bool, error) {
		record, found, err := h.dlqRecord(activityID, afterSeq)
		if err != nil {
			return false, err
		}
		if found {
			out = record
			return true, nil
		}
		return false, nil
	})
	return out
}

func (h *recHarness) waitDLQGone(t *testing.T, activityID int64, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("seckill DLQ record for activity %d to be gone", activityID), func() (bool, error) {
		_, err := h.controlMQ.JS.GetLastMsg(recSeckillStream, fmt.Sprintf("seckill.order.dlq.%d", activityID))
		if errors.Is(err, nats.ErrMsgNotFound) {
			return true, nil
		}
		return false, nil
	})
}

func (h *recHarness) consumerDelivered(t *testing.T, stream, durable string) (uint64, error) {
	t.Helper()
	info, err := h.controlMQ.JS.ConsumerInfo(stream, durable)
	if err != nil {
		return 0, err
	}
	return info.Delivered.Consumer, nil
}

func (h *recHarness) waitConsumerDelivered(t *testing.T, stream, durable string, after uint64, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("consumer %s/%s to deliver beyond %d", stream, durable, after), func() (bool, error) {
		info, err := h.controlMQ.JS.ConsumerInfo(stream, durable)
		if err != nil {
			return false, err
		}
		return info.Delivered.Consumer > after && info.NumAckPending == 0, nil
	})
}

func (h *recHarness) waitWorkerIdle(t *testing.T, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, "seckill worker consumer to drain", func() (bool, error) {
		info, err := h.controlMQ.JS.ConsumerInfo(recSeckillStream, recSeckillWorkerDurable)
		if err != nil {
			return false, err
		}
		return info.NumPending == 0 && info.NumAckPending == 0, nil
	})
}

func (h *recHarness) waitPaymentCalls(t *testing.T, want int, timeout time.Duration) {
	t.Helper()
	recWaitFor(t, timeout, fmt.Sprintf("Payment CreateIntent calls >= %d", want), func() (bool, error) {
		return h.paymentServer.paymentCreateCalls() >= want, nil
	})
}

func (h *recHarness) dropSeckillRefUniqueIndex(t *testing.T) {
	t.Helper()
	idx := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME='seckill_order_stock' AND INDEX_NAME='uk_seckill_order_ref'`)
	if idx == 0 {
		t.Fatalf("real Inventory migration chain did not create uk_seckill_order_ref")
	}
	if _, err := h.inventoryDB.Exec(`ALTER TABLE seckill_order_stock DROP INDEX uk_seckill_order_ref`); err != nil {
		t.Fatalf("drop uk_seckill_order_ref for historical duplicate fixture: %v", err)
	}
	remaining := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME='seckill_order_stock' AND INDEX_NAME='uk_seckill_order_ref'`)
	if remaining != 0 {
		t.Fatalf("uk_seckill_order_ref still present after fixture drop")
	}
}

// recQualificationMonitor polls a qualification while Workers run and records
// any protocol-forbidden FAILED/EXPIRED state that appears even transiently.
type recQualificationMonitor struct {
	harness   *recHarness
	tokenHash string
	mu        sync.Mutex
	seen      map[string]bool
	bad       map[string]int
	stop      chan struct{}
	done      chan struct{}
	once      sync.Once
}

func (h *recHarness) monitorQualification(t *testing.T, tokenHash string) *recQualificationMonitor {
	t.Helper()
	m := &recQualificationMonitor{
		harness: h, tokenHash: tokenHash, seen: map[string]bool{}, bad: map[string]int{},
		stop: make(chan struct{}), done: make(chan struct{}),
	}
	go func() {
		defer close(m.done)
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-m.stop:
				return
			case <-ticker.C:
				q, err := h.loadQualification(tokenHash)
				if err != nil {
					continue
				}
				m.mu.Lock()
				m.seen[q.Status] = true
				if q.Status == "FAILED" || q.Status == "EXPIRED" {
					m.bad[q.Status]++
				}
				m.mu.Unlock()
			}
		}
	}()
	t.Cleanup(m.stopMonitor)
	return m
}

func (m *recQualificationMonitor) stopMonitor() {
	m.once.Do(func() {
		close(m.stop)
		<-m.done
	})
}

func (m *recQualificationMonitor) requireNoForbiddenStates(t *testing.T, context string) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.bad["FAILED"] > 0 || m.bad["EXPIRED"] > 0 {
		t.Fatalf("%s: qualification %s was observed in forbidden state(s) FAILED=%d EXPIRED=%d (seen=%v)",
			context, m.tokenHash, m.bad["FAILED"], m.bad["EXPIRED"], m.seen)
	}
}
