package seckill

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	platformredis "gin-kratos-gorm/internal/platform/redis"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ---------------------------------------------------------------------------
// Test harness: real MySQL (migrations applied) + real Redis + seams.
// ---------------------------------------------------------------------------

type reconcileTestEnv struct {
	db     *sql.DB
	admin  *sql.DB
	redis  redis.UniversalClient
	baseID int64
	mu     sync.Mutex
	offset int64
}

func newReconcileEnv(t *testing.T) *reconcileTestEnv {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	addr := os.Getenv("TEST_REDIS_ADDR")
	if dsn == "" || addr == "" {
		t.Skip("set TEST_MYSQL_DSN and TEST_REDIS_ADDR to run seckill reconcile integration tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	cfg.MultiStatements = true
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`"); err != nil {
		t.Fatalf("drop test database: %v", err)
	}
	if _, err := admin.Exec("CREATE DATABASE `" + cfg.DBName + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	t.Cleanup(func() {
		_ = db.Close()
		_ = admin.Close()
	})
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "seckill", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatal("no seckill migrations found")
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply %s: %v", file, err)
		}
	}
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS seckill_stocks (
			activity_id BIGINT NOT NULL PRIMARY KEY, sku_id BIGINT NOT NULL, warehouse_id BIGINT NOT NULL,
			total BIGINT NOT NULL, available BIGINT NOT NULL, held BIGINT NOT NULL, sold BIGINT NOT NULL,
			status VARCHAR(16) NOT NULL, version BIGINT NOT NULL DEFAULT 1)`,
		`CREATE TABLE IF NOT EXISTS seckill_stock_ledger (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, activity_id BIGINT NOT NULL,
			delta BIGINT NOT NULL, balance_after BIGINT NOT NULL, reason VARCHAR(32) NOT NULL,
			ref_no VARCHAR(64) NOT NULL, created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3))`,
		`CREATE TABLE IF NOT EXISTS inventory_stocks (
			sku_id BIGINT NOT NULL, warehouse_id BIGINT NOT NULL, on_hand BIGINT NOT NULL DEFAULT 0,
			reserved BIGINT NOT NULL DEFAULT 0, version BIGINT NOT NULL DEFAULT 1,
			PRIMARY KEY (sku_id, warehouse_id))`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("create inventory fixture table: %v", err)
		}
	}
	if _, err := db.Exec(`INSERT INTO inventory_stocks (sku_id, warehouse_id, on_hand, reserved, version)
		VALUES (1, 1, 100, 5, 1)`); err != nil {
		t.Fatalf("seed inventory fixture: %v", err)
	}
	client, err := platformredis.Open(platformredis.Config{
		Mode: "standalone", Addrs: []string{addr}, Password: os.Getenv("TEST_REDIS_PASSWORD"),
	})
	if err != nil {
		t.Fatalf("connect redis: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &reconcileTestEnv{
		db: db, admin: admin, redis: client,
		baseID: time.Now().UnixMicro(),
	}
}

func (e *reconcileTestEnv) newID() int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.offset++
	return e.baseID + e.offset
}

func reconcileRedisKeys(activityID int64) (meta, stock, users, tokens string) {
	meta, stock = warmupKeys(activityID)
	users = fmt.Sprintf("seckill:{%d}:users", activityID)
	tokens = fmt.Sprintf("seckill:{%d}:tokens", activityID)
	return meta, stock, users, tokens
}

func (e *reconcileTestEnv) trackKeys(t *testing.T, activityID int64) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		meta, stock, users, tokens := reconcileRedisKeys(activityID)
		_ = e.redis.Del(ctx, meta, stock, users, tokens).Err()
	})
}

func (e *reconcileTestEnv) seedActivity(t *testing.T, id int64, status string, endAt time.Time) {
	t.Helper()
	e.trackKeys(t, id)
	startAt := endAt.Add(-2 * time.Hour)
	if _, err := e.db.Exec(`INSERT INTO seckill_activities
		(id, campaign_id, sku_id, warehouse_id, name, price_cent, stock_total, per_user_limit, start_at, end_at, status, version)
		VALUES (?, ?, 1, 1, ?, 100, 100, 1, ?, ?, ?, 1)`,
		id, id, fmt.Sprintf("reconcile-%d", id), startAt, endAt, status); err != nil {
		t.Fatalf("seed seckill activity %d: %v", id, err)
	}
}

func (e *reconcileTestEnv) seedBucket(t *testing.T, id, total, available, held, sold int64) {
	t.Helper()
	if _, err := e.db.Exec(`INSERT INTO seckill_stocks
		(activity_id, sku_id, warehouse_id, total, available, held, sold, status, version)
		VALUES (?, 1, 1, ?, ?, ?, ?, 'ALLOCATED', 1)`,
		id, total, available, held, sold); err != nil {
		t.Fatalf("seed seckill bucket %d: %v", id, err)
	}
}

func (e *reconcileTestEnv) seedLedger(t *testing.T, id int64) {
	t.Helper()
	if _, err := e.db.Exec(`INSERT INTO seckill_stock_ledger
		(activity_id, delta, balance_after, reason, ref_no) VALUES (?, 10, 10, 'ALLOCATE', ?)`,
		id, fmt.Sprintf("ref-%d", id)); err != nil {
		t.Fatalf("seed seckill ledger %d: %v", id, err)
	}
}

type dbSnapshot struct {
	Total             int64
	Available         int64
	Held              int64
	Sold              int64
	Version           int64
	Status            string
	LedgerCount       int
	LedgerDeltaSum    int64
	InventoryOnHand   int64
	InventoryReserved int64
}

func (e *reconcileTestEnv) snapshot(t *testing.T, id int64) dbSnapshot {
	t.Helper()
	var s dbSnapshot
	if err := e.db.QueryRow(`SELECT total, available, held, sold, version, status
		FROM seckill_stocks WHERE activity_id=?`, id).
		Scan(&s.Total, &s.Available, &s.Held, &s.Sold, &s.Version, &s.Status); err != nil {
		t.Fatalf("snapshot bucket %d: %v", id, err)
	}
	if err := e.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(delta), 0)
		FROM seckill_stock_ledger WHERE activity_id=?`, id).
		Scan(&s.LedgerCount, &s.LedgerDeltaSum); err != nil {
		t.Fatalf("snapshot ledger %d: %v", id, err)
	}
	if err := e.db.QueryRow(`SELECT on_hand, reserved FROM inventory_stocks
		WHERE sku_id=1 AND warehouse_id=1`).
		Scan(&s.InventoryOnHand, &s.InventoryReserved); err != nil {
		t.Fatalf("snapshot inventory: %v", err)
	}
	return s
}

type attemptRow struct {
	ID              int64
	ActivityID      int64
	ObservedRedis   sql.NullInt64
	TargetAvailable int64
	Action          string
	Reason          string
	Status          string
	ResultReason    string
	StartedAt       sql.NullTime
	FinishedAt      sql.NullTime
}

func (e *reconcileTestEnv) attempts(t *testing.T, activityID int64) []attemptRow {
	t.Helper()
	rows, err := e.db.QueryContext(context.Background(), `SELECT id, activity_id, observed_redis, target_available,
		action, reason, status, result_reason, started_at, finished_at
		FROM seckill_reconcile_attempts WHERE activity_id=? ORDER BY id`, activityID)
	if err != nil {
		t.Fatalf("query attempts: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []attemptRow
	for rows.Next() {
		var row attemptRow
		if err := rows.Scan(&row.ID, &row.ActivityID, &row.ObservedRedis, &row.TargetAvailable,
			&row.Action, &row.Reason, &row.Status, &row.ResultReason, &row.StartedAt, &row.FinishedAt); err != nil {
			t.Fatalf("scan attempt: %v", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate attempts: %v", err)
	}
	return out
}

func (e *reconcileTestEnv) setRedisStock(t *testing.T, id, value int64, ttl time.Duration) {
	t.Helper()
	_, stockKey := warmupKeys(id)
	if err := e.redis.Set(context.Background(), stockKey, value, ttl).Err(); err != nil {
		t.Fatalf("seed redis stock %d: %v", id, err)
	}
}

func (e *reconcileTestEnv) redisStockRaw(t *testing.T, id int64) (string, error) {
	t.Helper()
	_, stockKey := warmupKeys(id)
	return e.redis.Get(context.Background(), stockKey).Result()
}

func (e *reconcileTestEnv) redisExists(t *testing.T, key string) bool {
	t.Helper()
	n, err := e.redis.Exists(context.Background(), key).Result()
	if err != nil {
		t.Fatalf("exists %s: %v", key, err)
	}
	return n > 0
}

func (e *reconcileTestEnv) assertNoAuxKeys(t *testing.T, activityID int64) {
	t.Helper()
	meta, _, users, tokens := reconcileRedisKeys(activityID)
	for _, key := range []string{meta, users, tokens} {
		if e.redisExists(t, key) {
			t.Fatalf("reconciler must not create/modify auxiliary key %s", key)
		}
	}
}

// eventRecorder is a thread-safe shared event sequence for ordering assertions.
type eventRecorder struct {
	mu     sync.Mutex
	events []string
}

func (r *eventRecorder) add(event string) {
	r.mu.Lock()
	r.events = append(r.events, event)
	r.mu.Unlock()
}

func (r *eventRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.events...)
}

func (r *eventRecorder) reset() {
	r.mu.Lock()
	r.events = nil
	r.mu.Unlock()
}

func (r *eventRecorder) index(event string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, e := range r.events {
		if e == event {
			return i
		}
	}
	return -1
}

func (r *eventRecorder) contains(event string) bool {
	return r.index(event) >= 0
}

// logCapture captures structured slog records for field assertions.
type capturedLog struct {
	msg   string
	attrs map[string]any
}

type logCapture struct {
	mu      sync.Mutex
	rec     *eventRecorder
	records []capturedLog
}

func (c *logCapture) handler() slog.Handler {
	return &captureLogHandler{capture: c}
}

type captureLogHandler struct {
	capture *logCapture
	attrs   []slog.Attr
}

func (h *captureLogHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *captureLogHandler) Handle(_ context.Context, r slog.Record) error {
	attrs := map[string]any{}
	for _, a := range h.attrs {
		attrs[a.Key] = a.Value.Any()
	}
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.Any()
		return true
	})
	c := h.capture
	c.mu.Lock()
	c.records = append(c.records, capturedLog{msg: r.Message, attrs: attrs})
	c.mu.Unlock()
	if c.rec != nil {
		if reason, ok := attrs["reason"].(string); ok {
			c.rec.add("log:" + reason)
		} else {
			c.rec.add("log:" + r.Message)
		}
	}
	return nil
}

func (h *captureLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	merged := append([]slog.Attr{}, h.attrs...)
	merged = append(merged, attrs...)
	return &captureLogHandler{capture: h.capture, attrs: merged}
}

func (h *captureLogHandler) WithGroup(string) slog.Handler { return h }

func (c *logCapture) byReason(reason string) (capturedLog, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range c.records {
		if got, ok := r.attrs["reason"].(string); ok && got == reason {
			return r, true
		}
	}
	return capturedLog{}, false
}

func (c *logCapture) all() []capturedLog {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]capturedLog(nil), c.records...)
}

func logAttrInt(t *testing.T, rec capturedLog, key string) int64 {
	t.Helper()
	v, ok := rec.attrs[key]
	if !ok {
		t.Fatalf("log %q missing attr %s: %+v", rec.msg, key, rec.attrs)
	}
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case int32:
		return int64(n)
	default:
		t.Fatalf("log attr %s = %T(%v), want integer", key, v, v)
		return 0
	}
}

// reconcileRedis wraps the real Redis client to count write commands and inject
// concurrent changes/errors without changing production code.
type reconcileRedis struct {
	redis.UniversalClient
	mu     sync.Mutex
	rec    *eventRecorder
	writes int
	evals  int
	setNXs int
	sets   int
	dels   int
	pttls  int
	gets   int

	getErr       error
	pttlErr      error
	pttlOverride *time.Duration
	evalErr      error
	setNXErr     error
	beforeEval   func(ctx context.Context, key string)
	beforeSetNX  func(ctx context.Context, key string)
	beforePTTL   func(ctx context.Context, key string)
}

type redisStats struct {
	Writes int
	Evals  int
	SetNXs int
	Sets   int
	Dels   int
	PTTLs  int
	Gets   int
}

func (r *reconcileRedis) stats() redisStats {
	r.mu.Lock()
	defer r.mu.Unlock()
	return redisStats{Writes: r.writes, Evals: r.evals, SetNXs: r.setNXs, Sets: r.sets,
		Dels: r.dels, PTTLs: r.pttls, Gets: r.gets}
}

func (r *reconcileRedis) Get(ctx context.Context, key string) *redis.StringCmd {
	r.mu.Lock()
	r.gets++
	err := r.getErr
	r.mu.Unlock()
	if err != nil {
		cmd := redis.NewStringCmd(ctx)
		cmd.SetErr(err)
		return cmd
	}
	return r.UniversalClient.Get(ctx, key)
}

func (r *reconcileRedis) PTTL(ctx context.Context, key string) *redis.DurationCmd {
	r.mu.Lock()
	r.pttls++
	err := r.pttlErr
	override := r.pttlOverride
	hook := r.beforePTTL
	r.mu.Unlock()
	if hook != nil {
		hook(ctx, key)
	}
	if err != nil {
		cmd := redis.NewDurationCmd(ctx, time.Millisecond)
		cmd.SetErr(err)
		return cmd
	}
	if override != nil {
		cmd := redis.NewDurationCmd(ctx, time.Millisecond)
		cmd.SetVal(*override)
		return cmd
	}
	return r.UniversalClient.PTTL(ctx, key)
}

func (r *reconcileRedis) Eval(ctx context.Context, script string, keys []string, args ...any) *redis.Cmd {
	r.mu.Lock()
	r.writes++
	r.evals++
	err := r.evalErr
	hook := r.beforeEval
	rec := r.rec
	r.mu.Unlock()
	if rec != nil {
		rec.add("redis_eval")
	}
	if err != nil {
		cmd := redis.NewCmd(ctx)
		cmd.SetErr(err)
		return cmd
	}
	if hook != nil && len(keys) > 0 {
		hook(ctx, keys[0])
	}
	return r.UniversalClient.Eval(ctx, script, keys, args...)
}

func (r *reconcileRedis) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.BoolCmd {
	r.mu.Lock()
	r.writes++
	r.setNXs++
	err := r.setNXErr
	hook := r.beforeSetNX
	rec := r.rec
	r.mu.Unlock()
	if rec != nil {
		rec.add("redis_setnx")
	}
	if err != nil {
		cmd := redis.NewBoolCmd(ctx)
		cmd.SetErr(err)
		return cmd
	}
	if hook != nil {
		hook(ctx, key)
	}
	return r.UniversalClient.SetNX(ctx, key, value, expiration)
}

func (r *reconcileRedis) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	r.mu.Lock()
	r.writes++
	r.sets++
	rec := r.rec
	r.mu.Unlock()
	if rec != nil {
		rec.add("redis_set")
	}
	return r.UniversalClient.Set(ctx, key, value, expiration)
}

func (r *reconcileRedis) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	r.mu.Lock()
	r.writes++
	r.dels++
	rec := r.rec
	r.mu.Unlock()
	if rec != nil {
		rec.add("redis_del")
	}
	return r.UniversalClient.Del(ctx, keys...)
}

// recordingAttemptStore wraps the default SQL store to observe order and inject
// insert/finish failures.
type recordingAttemptStore struct {
	inner reconcileAttemptStore
	rec   *eventRecorder
	mu    sync.Mutex

	insertErr error
	finishErr error
	inserts   []reconcileAttempt
	finishes  []attemptFinish
}

type attemptFinish struct {
	id           int64
	status       string
	resultReason string
}

func (s *recordingAttemptStore) setInsertErr(err error) {
	s.mu.Lock()
	s.insertErr = err
	s.mu.Unlock()
}

func (s *recordingAttemptStore) setFinishErr(err error) {
	s.mu.Lock()
	s.finishErr = err
	s.mu.Unlock()
}

func (s *recordingAttemptStore) insertPending(ctx context.Context, attempt reconcileAttempt) (int64, error) {
	if s.rec != nil {
		s.rec.add("attempt_insert")
	}
	s.mu.Lock()
	err := s.insertErr
	s.mu.Unlock()
	if err != nil {
		if s.rec != nil {
			s.rec.add("attempt_insert_failed")
		}
		return 0, err
	}
	id, err := s.inner.insertPending(ctx, attempt)
	if err != nil {
		if s.rec != nil {
			s.rec.add("attempt_insert_failed")
		}
		return 0, err
	}
	s.mu.Lock()
	s.inserts = append(s.inserts, attempt)
	s.mu.Unlock()
	if s.rec != nil {
		s.rec.add("attempt_insert_committed")
	}
	return id, nil
}

func (s *recordingAttemptStore) finish(ctx context.Context, id int64, statusValue, resultReason string) error {
	if s.rec != nil {
		s.rec.add("attempt_finish_" + statusValue)
	}
	s.mu.Lock()
	err := s.finishErr
	s.mu.Unlock()
	if err != nil {
		if s.rec != nil {
			s.rec.add("attempt_finish_failed")
		}
		return err
	}
	if err := s.inner.finish(ctx, id, statusValue, resultReason); err != nil {
		if s.rec != nil {
			s.rec.add("attempt_finish_failed")
		}
		return err
	}
	s.mu.Lock()
	s.finishes = append(s.finishes, attemptFinish{id: id, status: statusValue, resultReason: resultReason})
	s.mu.Unlock()
	return nil
}

// stubInventoryClient serves GetSeckillStock from the fixture table and counts
// any forbidden Inventory RPC calls (must stay 0).
type stubInventoryClient struct {
	pb.InventoryServiceClient
	db *sql.DB
	mu sync.Mutex

	globalErr     error
	errByActivity map[int64]error
	onGet         func(ctx context.Context, activityID int64)
	getCalls      int
	forbidden     map[string]int
}

func newStubInventory(db *sql.DB) *stubInventoryClient {
	return &stubInventoryClient{
		db:            db,
		errByActivity: map[int64]error{},
		forbidden:     map[string]int{},
	}
}

func (s *stubInventoryClient) setGlobalErr(err error) {
	s.mu.Lock()
	s.globalErr = err
	s.mu.Unlock()
}

func (s *stubInventoryClient) setErr(activityID int64, err error) {
	s.mu.Lock()
	s.errByActivity[activityID] = err
	s.mu.Unlock()
}

func (s *stubInventoryClient) setOnGet(fn func(ctx context.Context, activityID int64)) {
	s.mu.Lock()
	s.onGet = fn
	s.mu.Unlock()
}

func (s *stubInventoryClient) getCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getCalls
}

func (s *stubInventoryClient) forbiddenCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, n := range s.forbidden {
		total += n
	}
	return total
}

func (s *stubInventoryClient) forbiddenSummary() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int{}
	for k, v := range s.forbidden {
		out[k] = v
	}
	return out
}

func (s *stubInventoryClient) recordForbidden(name string) {
	s.mu.Lock()
	s.forbidden[name]++
	s.mu.Unlock()
}

func (s *stubInventoryClient) GetSeckillStock(ctx context.Context, in *pb.GetSeckillStockRequest, opts ...grpc.CallOption) (*pb.SeckillStock, error) {
	activityID := in.GetActivityId()
	s.mu.Lock()
	s.getCalls++
	hook := s.onGet
	err := s.errByActivity[activityID]
	if err == nil {
		err = s.globalErr
	}
	s.mu.Unlock()
	if hook != nil {
		hook(ctx, activityID)
	}
	if err != nil {
		return nil, err
	}
	var total, available, held, sold, version int64
	var statusValue string
	err = s.db.QueryRowContext(ctx, `SELECT total, available, held, sold, status, version
		FROM seckill_stocks WHERE activity_id=?`, activityID).
		Scan(&total, &available, &held, &sold, &statusValue, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "seckill stock bucket not found")
	}
	if err != nil {
		return nil, err
	}
	return &pb.SeckillStock{
		ActivityId: activityID, SkuId: 1, WarehouseId: 1,
		Total: total, Available: available, Held: held, Sold: sold,
		Status: statusValue, Version: version,
	}, nil
}

func (s *stubInventoryClient) AllocateSeckillStock(ctx context.Context, in *pb.AllocateSeckillStockRequest, opts ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.recordForbidden("AllocateSeckillStock")
	return nil, status.Error(codes.Internal, "unexpected AllocateSeckillStock call")
}

func (s *stubInventoryClient) ReleaseSeckillStock(ctx context.Context, in *pb.ReleaseSeckillStockRequest, opts ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.recordForbidden("ReleaseSeckillStock")
	return nil, status.Error(codes.Internal, "unexpected ReleaseSeckillStock call")
}

func (s *stubInventoryClient) HoldSeckillStock(ctx context.Context, in *pb.HoldSeckillStockRequest, opts ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.recordForbidden("HoldSeckillStock")
	return nil, status.Error(codes.Internal, "unexpected HoldSeckillStock call")
}

func (s *stubInventoryClient) ReleaseSeckillHold(ctx context.Context, in *pb.ReleaseSeckillHoldRequest, opts ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.recordForbidden("ReleaseSeckillHold")
	return nil, status.Error(codes.Internal, "unexpected ReleaseSeckillHold call")
}

func (s *stubInventoryClient) CreateSeckillReservation(ctx context.Context, in *pb.CreateSeckillReservationRequest, opts ...grpc.CallOption) (*pb.ReserveReply, error) {
	s.recordForbidden("CreateSeckillReservation")
	return nil, status.Error(codes.Internal, "unexpected CreateSeckillReservation call")
}

func (s *stubInventoryClient) ReleaseSeckillReservation(ctx context.Context, in *pb.ReleaseSeckillReservationRequest, opts ...grpc.CallOption) (*pb.Empty, error) {
	s.recordForbidden("ReleaseSeckillReservation")
	return nil, status.Error(codes.Internal, "unexpected ReleaseSeckillReservation call")
}

type reconcileTestService struct {
	svc   *Service
	redis *reconcileRedis
	store *recordingAttemptStore
	logs  *logCapture
	rec   *eventRecorder
}

func newReconcileTestService(t *testing.T, env *reconcileTestEnv, stub *stubInventoryClient, flag bool, now time.Time) *reconcileTestService {
	t.Helper()
	rec := &eventRecorder{}
	logs := &logCapture{rec: rec}
	wrapped := &reconcileRedis{UniversalClient: env.redis, rec: rec}
	store := &recordingAttemptStore{inner: &sqlReconcileAttemptStore{db: env.db}, rec: rec}
	svc := &Service{
		db:           env.db,
		inventory:    stub,
		cache:        wrapped,
		log:          slog.New(logs.handler()),
		now:          func() time.Time { return now },
		attemptStore: store,
	}
	svc.EnableReconcileRepair(flag)
	return &reconcileTestService{svc: svc, redis: wrapped, store: store, logs: logs, rec: rec}
}

func counterValue(t *testing.T, reason string) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	for _, mf := range families {
		if mf.GetName() != "mall_seckill_reconcile_mismatch_total" {
			continue
		}
		for _, m := range mf.GetMetric() {
			for _, lp := range m.GetLabel() {
				if lp.GetName() == "reason" && lp.GetValue() == reason {
					return m.GetCounter().GetValue()
				}
			}
		}
	}
	return 0
}

func assertAttempt(t *testing.T, env *reconcileTestEnv, activityID int64, want []attemptRow) {
	t.Helper()
	got := env.attempts(t, activityID)
	if len(got) != len(want) {
		t.Fatalf("attempts for activity %d = %d (%+v), want %d (%+v)", activityID, len(got), got, len(want), want)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.ActivityID != w.ActivityID || g.ObservedRedis != w.ObservedRedis ||
			g.TargetAvailable != w.TargetAvailable || g.Action != w.Action ||
			g.Reason != w.Reason || g.Status != w.Status || g.ResultReason != w.ResultReason {
			t.Fatalf("attempt[%d] = %+v, want %+v", i, g, w)
		}
	}
}

func assertNoRedisWrites(t *testing.T, r *reconcileRedis) {
	t.Helper()
	st := r.stats()
	if st.Writes != 0 || st.Evals != 0 || st.SetNXs != 0 || st.Sets != 0 || st.Dels != 0 {
		t.Fatalf("expected 0 Redis writes, got stats %+v", st)
	}
}

func assertNoForbiddenCalls(t *testing.T, stub *stubInventoryClient) {
	t.Helper()
	if n := stub.forbiddenCalls(); n != 0 {
		t.Fatalf("Inventory Hold/Release/Allocate calls = %d (%v), want 0", n, stub.forbiddenSummary())
	}
}

func int64Ptr(v int64) *int64 { return &v }

func sqlNullInt64(v int64) sql.NullInt64 {
	return sql.NullInt64{Int64: v, Valid: true}
}

// ---------------------------------------------------------------------------
// US1 / AC-1: report-first + pending-before-Redis-write.
// ---------------------------------------------------------------------------

func TestReconcileReportAndPendingBeforeRedisWrite(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("reports then commits pending then CAS lowers Redis", func(t *testing.T) {
		env := newReconcileEnv(t)
		consistentID := env.newID()
		targetID := env.newID()
		env.seedActivity(t, consistentID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, consistentID, 10, 5, 2, 3)
		env.seedLedger(t, consistentID)
		env.setRedisStock(t, consistentID, 5, 30*time.Minute)

		env.seedActivity(t, targetID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, targetID, 10, 4, 1, 5)
		env.seedLedger(t, targetID)
		env.setRedisStock(t, targetID, 9, 30*time.Minute)
		// Target is intentionally not the first scanned activity.
		before := env.snapshot(t, targetID)
		metricBefore := counterValue(t, "redis_db")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		raw, err := env.redisStockRaw(t, targetID)
		if err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		assertAttempt(t, env, targetID, []attemptRow{{
			ActivityID: targetID, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
			Status: reconcileStatusSucceeded, ResultReason: reconcileResultCasApplied,
		}})
		assertAttempt(t, env, consistentID, nil)
		if got := counterValue(t, "redis_db"); got <= metricBefore {
			t.Fatalf("redis_db metric did not increase: before=%v after=%v", metricBefore, got)
		}
		rec, ok := ts.logs.byReason(reconcileReasonRedisGt)
		if !ok {
			t.Fatalf("missing log with reason %s: %+v", reconcileReasonRedisGt, ts.logs.all())
		}
		if got := logAttrInt(t, rec, "activity_id"); got != targetID {
			t.Fatalf("log activity_id = %d, want %d", got, targetID)
		}
		if got := logAttrInt(t, rec, "observed"); got != 9 {
			t.Fatalf("log observed = %d, want 9", got)
		}
		if got := logAttrInt(t, rec, "target"); got != 4 {
			t.Fatalf("log target = %d, want 4", got)
		}
		logIdx := ts.rec.index("log:" + reconcileReasonRedisGt)
		insertIdx := ts.rec.index("attempt_insert")
		commitIdx := ts.rec.index("attempt_insert_committed")
		evalIdx := ts.rec.index("redis_eval")
		if logIdx < 0 || insertIdx < 0 || commitIdx < 0 || evalIdx < 0 ||
			!(logIdx < insertIdx && insertIdx < commitIdx && commitIdx < evalIdx) {
			t.Fatalf("event order wrong (log=%d insert=%d commit=%d redis=%d): %v",
				logIdx, insertIdx, commitIdx, evalIdx, ts.rec.snapshot())
		}
		if st := ts.redis.stats(); st.Evals != 1 || st.SetNXs != 0 || st.Sets != 0 || st.Dels != 0 {
			t.Fatalf("unexpected Redis write stats: %+v", st)
		}
		if after := env.snapshot(t, targetID); !reflect.DeepEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("insert failure emits report but does not write Redis", func(t *testing.T) {
		env := newReconcileEnv(t)
		consistentID := env.newID()
		targetID := env.newID()
		env.seedActivity(t, consistentID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, consistentID, 10, 5, 2, 3)
		env.setRedisStock(t, consistentID, 5, 30*time.Minute)

		env.seedActivity(t, targetID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, targetID, 10, 4, 1, 5)
		env.seedLedger(t, targetID)
		env.setRedisStock(t, targetID, 9, 30*time.Minute)
		before := env.snapshot(t, targetID)
		metricBefore := counterValue(t, "redis_db")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.store.setInsertErr(errors.New("attempt store unavailable"))

		ts.svc.reconcileOnce(context.Background())

		raw, err := env.redisStockRaw(t, targetID)
		if err != nil || raw != "9" {
			t.Fatalf("redis stock = %q/%v, want unchanged 9", raw, err)
		}
		assertAttempt(t, env, targetID, nil)
		assertNoRedisWrites(t, ts.redis)
		if got := counterValue(t, "redis_db"); got <= metricBefore {
			t.Fatalf("report metric not emitted on insert failure: before=%v after=%v", metricBefore, got)
		}
		if _, ok := ts.logs.byReason(reconcileReasonRedisGt); !ok {
			t.Fatalf("report log not emitted on insert failure: %+v", ts.logs.all())
		}
		logIdx := ts.rec.index("log:" + reconcileReasonRedisGt)
		failedIdx := ts.rec.index("attempt_insert_failed")
		if logIdx < 0 || failedIdx < 0 || !(logIdx < failedIdx) {
			t.Fatalf("expected report before failed insert: %v", ts.rec.snapshot())
		}
		if ts.rec.contains("redis_eval") || ts.rec.contains("redis_setnx") {
			t.Fatalf("Redis write attempted after insert failure: %v", ts.rec.snapshot())
		}
		if after := env.snapshot(t, targetID); !reflect.DeepEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})
}

// ---------------------------------------------------------------------------
// US1 / AC-2: downward CAS preserves TTL; invalid TTL fails closed.
// ---------------------------------------------------------------------------

func TestReconcileLowerRedisKeepsTTL(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("valid TTL is preserved and attempt succeeds", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := env.newID()
		env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		raw, err := env.redisStockRaw(t, id)
		if err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		_, stockKey := warmupKeys(id)
		pttl, err := env.redis.PTTL(context.Background(), stockKey).Result()
		if err != nil {
			t.Fatalf("read pttl: %v", err)
		}
		if pttl <= 0 || pttl > 20*time.Minute || pttl < 19*time.Minute {
			t.Fatalf("pttl = %s, want preserved near 20m", pttl)
		}
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
			Status: reconcileStatusSucceeded, ResultReason: reconcileResultCasApplied,
		}})
		if st := ts.redis.stats(); st.Evals != 1 || st.SetNXs != 0 {
			t.Fatalf("unexpected write stats: %+v", st)
		}
		if after := env.snapshot(t, id); !reflect.DeepEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("invalid TTL fails closed without Redis write", func(t *testing.T) {
		zeroOverride := time.Duration(0)
		cases := []struct {
			name  string
			setup func(t *testing.T, env *reconcileTestEnv, ts *reconcileTestService, id int64)
		}{
			{
				name: "persistent key pttl -1",
				setup: func(t *testing.T, env *reconcileTestEnv, ts *reconcileTestService, id int64) {
					env.setRedisStock(t, id, 9, 0)
				},
			},
			{
				name: "key disappears before pttl -2",
				setup: func(t *testing.T, env *reconcileTestEnv, ts *reconcileTestService, id int64) {
					env.setRedisStock(t, id, 9, 20*time.Minute)
					_, stockKey := warmupKeys(id)
					ts.redis.beforePTTL = func(ctx context.Context, key string) {
						_ = env.redis.Del(ctx, stockKey).Err()
					}
				},
			},
			{
				name: "pttl zero",
				setup: func(t *testing.T, env *reconcileTestEnv, ts *reconcileTestService, id int64) {
					env.setRedisStock(t, id, 9, 20*time.Minute)
					ts.redis.pttlOverride = &zeroOverride
				},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				env := newReconcileEnv(t)
				id := env.newID()
				env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
				env.seedBucket(t, id, 10, 4, 1, 5)
				env.seedLedger(t, id)
				before := env.snapshot(t, id)
				stub := newStubInventory(env.db)
				ts := newReconcileTestService(t, env, stub, true, now)
				tc.setup(t, env, ts, id)

				ts.svc.reconcileOnce(context.Background())

				if tc.name != "key disappears before pttl -2" {
					raw, err := env.redisStockRaw(t, id)
					if err != nil || raw != "9" {
						t.Fatalf("redis stock = %q/%v, want unchanged 9", raw, err)
					}
				} else {
					_, stockKey := warmupKeys(id)
					if env.redisExists(t, stockKey) {
						t.Fatalf("stock key must stay deleted (no write/rewrite)")
					}
				}
				assertNoRedisWrites(t, ts.redis)
				if st := ts.redis.stats(); st.Evals != 0 {
					t.Fatalf("Eval called on invalid TTL: %+v", st)
				}
				wantStatus, wantReason := reconcileStatusFailed, reconcileResultTTLInvalid
				if tc.name == "key disappears before pttl -2" {
					wantStatus, wantReason = reconcileStatusAbandoned, reconcileResultCasRejected
				}
				assertAttempt(t, env, id, []attemptRow{{
					ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
					Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
					Status: wantStatus, ResultReason: wantReason,
				}})
				if tc.name == "key disappears before pttl -2" {
					rec, ok := findLogByMessage(ts.logs, "seckill reconcile stock key disappeared before CAS")
					if !ok {
						t.Fatalf("missing key-disappeared warn log: %+v", ts.logs.all())
					}
					if got := logAttrInt(t, rec, "activity_id"); got != id {
						t.Fatalf("key-disappeared log activity_id = %d, want %d", got, id)
					}
					if reason, ok := rec.attrs["reason"].(string); !ok || reason != "key_disappeared" {
						t.Fatalf("key-disappeared log reason = %v, want key_disappeared", rec.attrs["reason"])
					}
				} else {
					rec, ok := findLogByMessage(ts.logs, "seckill reconcile stock PTTL invalid")
					if !ok {
						t.Fatalf("missing PTTL invalid error log: %+v", ts.logs.all())
					}
					if got := logAttrInt(t, rec, "activity_id"); got != id {
						t.Fatalf("PTTL invalid log activity_id = %d, want %d", got, id)
					}
					if reason, ok := rec.attrs["reason"].(string); !ok || reason != reconcileResultTTLInvalid {
						t.Fatalf("PTTL invalid log reason = %v, want %s", rec.attrs["reason"], reconcileResultTTLInvalid)
					}
				}
				if after := env.snapshot(t, id); !reflect.DeepEqual(before, after) {
					t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
				}
				assertNoForbiddenCalls(t, stub)
			})
		}
	})
}

// ---------------------------------------------------------------------------
// US1 / AC-4: single leader lock and release-failure discard.
// ---------------------------------------------------------------------------

func TestReconcileLeaderLock(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("concurrent reconcilers elect exactly one leader", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := env.newID()
		env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)

		entered := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		stub := newStubInventory(env.db)
		stub.setOnGet(func(ctx context.Context, activityID int64) {
			once.Do(func() {
				close(entered)
				<-release
			})
		})
		first := newReconcileTestService(t, env, stub, true, now)
		second := newReconcileTestService(t, env, stub, true, now)

		done := make(chan struct{})
		go func() {
			defer close(done)
			first.svc.reconcileOnce(context.Background())
		}()
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("leader round never reached inventory barrier")
		}

		second.svc.reconcileOnce(context.Background())
		if got := stub.getCallCount(); got != 1 {
			t.Fatalf("non-leader scanned inventory: getCalls = %d, want 1", got)
		}
		assertNoRedisWrites(t, second.redis)
		assertAttempt(t, env, id, nil)

		close(release)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("leader round did not finish")
		}

		raw, err := env.redisStockRaw(t, id)
		if err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		if st := first.redis.stats(); st.Evals != 1 || st.Writes != 1 {
			t.Fatalf("leader stats = %+v, want one Eval", st)
		}
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
			Status: reconcileStatusSucceeded, ResultReason: reconcileResultCasApplied,
		}})
		// A follow-up round observes consistency and does nothing.
		first.svc.reconcileOnce(context.Background())
		if st := first.redis.stats(); st.Evals != 1 || st.Writes != 1 {
			t.Fatalf("consistent follow-up wrote Redis: %+v", st)
		}
		if after := env.snapshot(t, id); !reflect.DeepEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("release failure discards connection and next cycle can repair", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := env.newID()
		env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)

		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		var releaseAttempts int
		ts.svc.releaseLock = func(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
			releaseAttempts++
			if releaseAttempts == 1 {
				var cid int64
				if err := conn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&cid); err != nil {
					return sql.NullInt64{}, err
				}
				if _, err := env.admin.Exec(fmt.Sprintf("KILL CONNECTION %d", cid)); err != nil {
					t.Fatalf("kill lock connection %d: %v", cid, err)
				}
			}
			released, err := releaseReconcileLock(ctx, conn)
			if err != nil || !released.Valid || released.Int64 != 1 {
				ts.rec.add("release_failed")
			}
			return released, err
		}

		ts.svc.reconcileOnce(context.Background())

		raw, err := env.redisStockRaw(t, id)
		if err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		var used sql.NullInt64
		if err := env.admin.QueryRow(`SELECT IS_USED_LOCK('seckill:reconcile')`).Scan(&used); err != nil {
			t.Fatalf("check named lock: %v", err)
		}
		if used.Valid {
			t.Fatalf("named lock still held by connection %d after failed release", used.Int64)
		}
		if !ts.rec.contains("release_failed") {
			t.Fatalf("release failure path not hit: %v", ts.rec.snapshot())
		}
		events := ts.rec.snapshot()
		releaseIdx := ts.rec.index("release_failed")
		for i := releaseIdx + 1; i < len(events); i++ {
			if strings.HasPrefix(events[i], "redis_") {
				t.Fatalf("Redis write after release failure: %v", events)
			}
		}

		// Next cycle: new mismatch, new connection acquires the lock and repairs.
		env.setRedisStock(t, id, 11, 20*time.Minute)
		ts.redis.beforeEval = nil
		ts.svc.reconcileOnce(context.Background())

		raw, err = env.redisStockRaw(t, id)
		if err != nil || raw != "4" {
			t.Fatalf("redis stock after next cycle = %q/%v, want 4", raw, err)
		}
		if got := len(env.attempts(t, id)); got != 2 {
			t.Fatalf("attempts after next cycle = %d, want 2", got)
		}
		if err := env.admin.QueryRow(`SELECT IS_USED_LOCK('seckill:reconcile')`).Scan(&used); err != nil {
			t.Fatalf("check named lock after next cycle: %v", err)
		}
		if used.Valid {
			t.Fatalf("named lock leaked after next cycle to connection %d", used.Int64)
		}
		if st := ts.redis.stats(); st.Evals != 2 {
			t.Fatalf("eval count = %d, want 2", st.Evals)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("release non-one result discards lock-holding connection", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := env.newID()
		env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)

		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		calls := 0
		ts.svc.releaseLock = func(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
			calls++
			if calls == 1 {
				ts.rec.add("release_failed")
				// Simulate RELEASE_LOCK returning 0 while the session still holds it.
				return sql.NullInt64{Int64: 0, Valid: true}, nil
			}
			return releaseReconcileLock(ctx, conn)
		}

		ts.svc.reconcileOnce(context.Background())
		// MySQL closes the discarded connection asynchronously.
		time.Sleep(25 * time.Millisecond)

		var used sql.NullInt64
		if err := env.admin.QueryRow(`SELECT IS_USED_LOCK('seckill:reconcile')`).Scan(&used); err != nil {
			t.Fatalf("check named lock: %v", err)
		}
		if used.Valid {
			t.Fatalf("lock-holding connection %d was returned to the pool", used.Int64)
		}

		env.setRedisStock(t, id, 11, 20*time.Minute)
		ts.svc.reconcileOnce(context.Background())
		raw, err := env.redisStockRaw(t, id)
		if err != nil || raw != "4" {
			t.Fatalf("redis stock after next cycle = %q/%v, want 4", raw, err)
		}
		if got := len(env.attempts(t, id)); got != 2 {
			t.Fatalf("attempts = %d, want 2", got)
		}
		if !ts.rec.contains("release_failed") {
			t.Fatalf("release failure path not hit: %v", ts.rec.snapshot())
		}
		assertNoForbiddenCalls(t, stub)
	})
}

// ---------------------------------------------------------------------------
// US1 / AC-9: default-off switch; report-only including missing keys.
// ---------------------------------------------------------------------------

func TestReconcileRepairFlagDefaultOff(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("default off reports but never writes or inserts attempts", func(t *testing.T) {
		env := newReconcileEnv(t)
		gtID := env.newID()
		missingID := env.newID()
		env.seedActivity(t, gtID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, gtID, 10, 4, 1, 5)
		env.seedLedger(t, gtID)
		env.setRedisStock(t, gtID, 9, 20*time.Minute)

		env.seedActivity(t, missingID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, missingID, 10, 6, 2, 2)
		env.seedLedger(t, missingID)

		beforeGT := env.snapshot(t, gtID)
		beforeMissing := env.snapshot(t, missingID)
		dbBefore := counterValue(t, "redis_db")
		missingBefore := counterValue(t, "redis_missing")
		stub := newStubInventory(env.db)
		// Do not call EnableReconcileRepair: zero value must be off.
		ts := newReconcileTestService(t, env, stub, false, now)

		ts.svc.reconcileOnce(context.Background())

		raw, err := env.redisStockRaw(t, gtID)
		if err != nil || raw != "9" {
			t.Fatalf("gt redis stock = %q/%v, want unchanged 9", raw, err)
		}
		_, missingStockKey := warmupKeys(missingID)
		if env.redisExists(t, missingStockKey) {
			t.Fatalf("flag off must not create missing stock key")
		}
		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, gtID, nil)
		assertAttempt(t, env, missingID, nil)
		if got := counterValue(t, "redis_db"); got <= dbBefore {
			t.Fatalf("redis_db metric not emitted: before=%v after=%v", dbBefore, got)
		}
		if got := counterValue(t, "redis_missing"); got <= missingBefore {
			t.Fatalf("redis_missing metric not emitted: before=%v after=%v", missingBefore, got)
		}
		if _, ok := ts.logs.byReason(reconcileReasonRedisGt); !ok {
			t.Fatalf("missing redis_gt log: %+v", ts.logs.all())
		}
		missingLog, ok := ts.logs.byReason(reconcileReasonMissingKey)
		if !ok {
			t.Fatalf("missing missing_stock_key log: %+v", ts.logs.all())
		}
		if got, ok := missingLog.attrs["observed"]; !ok || got == int64(0) || got == 0 {
			t.Fatalf("missing log observed must be null/missing, not 0: %+v", missingLog.attrs)
		}
		if got := logAttrInt(t, missingLog, "target"); got != 6 {
			t.Fatalf("missing log target = %d, want 6", got)
		}
		if after := env.snapshot(t, gtID); !reflect.DeepEqual(beforeGT, after) {
			t.Fatalf("gt DB snapshot changed: before=%+v after=%+v", beforeGT, after)
		}
		if after := env.snapshot(t, missingID); !reflect.DeepEqual(beforeMissing, after) {
			t.Fatalf("missing DB snapshot changed: before=%+v after=%+v", beforeMissing, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("disabling switch returns to report-only and keeps attempt rows", func(t *testing.T) {
		env := newReconcileEnv(t)
		firstID := env.newID()
		env.seedActivity(t, firstID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, firstID, 10, 4, 1, 5)
		env.seedLedger(t, firstID)
		env.setRedisStock(t, firstID, 9, 20*time.Minute)

		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.svc.reconcileOnce(context.Background())
		raw, err := env.redisStockRaw(t, firstID)
		if err != nil || raw != "4" {
			t.Fatalf("opt-in first cycle stock = %q/%v, want 4", raw, err)
		}
		if got := len(env.attempts(t, firstID)); got != 1 {
			t.Fatalf("attempts after opt-in = %d, want 1", got)
		}
		writesAfterOptIn := ts.redis.stats().Writes

		ts.svc.EnableReconcileRepair(false)
		offID := env.newID()
		env.seedActivity(t, offID, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, offID, 10, 4, 1, 5)
		env.seedLedger(t, offID)
		env.setRedisStock(t, offID, 8, 20*time.Minute)
		beforeOff := env.snapshot(t, offID)

		ts.svc.reconcileOnce(context.Background())

		raw, err = env.redisStockRaw(t, offID)
		if err != nil || raw != "8" {
			t.Fatalf("off cycle changed redis stock = %q/%v, want 8", raw, err)
		}
		if got := ts.redis.stats().Writes; got != writesAfterOptIn {
			t.Fatalf("off cycle wrote Redis: writes %d -> %d", writesAfterOptIn, got)
		}
		assertAttempt(t, env, offID, nil)
		if got := len(env.attempts(t, firstID)); got != 1 {
			t.Fatalf("existing attempt rows not retained: %d", got)
		}
		if after := env.snapshot(t, offID); !reflect.DeepEqual(beforeOff, after) {
			t.Fatalf("off DB snapshot changed: before=%+v after=%+v", beforeOff, after)
		}
		assertNoForbiddenCalls(t, stub)
	})
}
