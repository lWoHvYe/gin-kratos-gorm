package seckill

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

const perUserLimitTestSecret = "per-user-limit-test-secret"

// requirePerUserLimitIntegrationEnv checks dependencies before calling the
// shared harness. newReconcileEnv skips on a missing dependency; with
// TEST_REQUIRE_INTEGRATION=1 this suite must fail instead of reporting green.
func requirePerUserLimitIntegrationEnv(t *testing.T) *reconcileTestEnv {
	t.Helper()
	missing := make([]string, 0, 2)
	for _, name := range []string{"TEST_MYSQL_DSN", "TEST_REDIS_ADDR"} {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) != 0 {
		if os.Getenv("TEST_REQUIRE_INTEGRATION") == "1" {
			t.Fatalf("TEST_REQUIRE_INTEGRATION=1 requires %s", strings.Join(missing, ", "))
		}
		t.Skipf("set %s to run seckill per_user_limit integration tests", strings.Join(missing, ", "))
	}
	return newReconcileEnv(t)
}

type perUserLimitInventory struct {
	pb.InventoryServiceClient

	mu             sync.Mutex
	allocateCalls  int
	releaseCalls   int
	holdCalls      int
	availableStock int64
}

func (s *perUserLimitInventory) AllocateSeckillStock(_ context.Context, in *pb.AllocateSeckillStockRequest, _ ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.allocateCalls++
	available := s.availableStock
	if available == 0 {
		available = in.GetQuantity()
	}
	return &pb.SeckillStock{
		ActivityId: in.GetActivityId(), SkuId: in.GetSkuId(), WarehouseId: in.GetWarehouseId(),
		Total: available, Available: available, Status: "ALLOCATED", Version: 1,
	}, nil
}

func (s *perUserLimitInventory) ReleaseSeckillStock(_ context.Context, in *pb.ReleaseSeckillStockRequest, _ ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releaseCalls++
	return &pb.SeckillStock{ActivityId: in.GetActivityId()}, nil
}

func (s *perUserLimitInventory) HoldSeckillStock(_ context.Context, in *pb.HoldSeckillStockRequest, _ ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.holdCalls++
	return &pb.SeckillStock{ActivityId: in.GetActivityId()}, nil
}

func (s *perUserLimitInventory) ReleaseSeckillHold(_ context.Context, in *pb.ReleaseSeckillHoldRequest, _ ...grpc.CallOption) (*pb.SeckillStock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &pb.SeckillStock{ActivityId: in.GetActivityId()}, nil
}

func (s *perUserLimitInventory) callCounts() (allocate, release, hold int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.allocateCalls, s.releaseCalls, s.holdCalls
}

func newPerUserLimitService(env *reconcileTestEnv, inventory pb.InventoryServiceClient, cache redis.UniversalClient, now time.Time) *Service {
	svc := New(env.db, inventory, nil, nil, nil, cache, nil, perUserLimitTestSecret)
	svc.now = func() time.Time { return now }
	return svc
}

func requirePerUserLimitInvalid(t *testing.T, err error) {
	t.Helper()
	if !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("error = %v, want InvalidArgument", err)
	}
	if !strings.Contains(err.Error(), "per_user_limit must be 1") {
		t.Fatalf("error = %q, want explicit per_user_limit must-be-1 message", err)
	}
}

func seedPerUserLimitActivity(t *testing.T, env *reconcileTestEnv, id int64, status string, limit int32, start, end time.Time) {
	t.Helper()
	env.trackKeys(t, id)
	if _, err := env.db.Exec(`INSERT INTO seckill_activities
		(id, campaign_id, sku_id, warehouse_id, name, price_cent, stock_total, per_user_limit, start_at, end_at, status, version)
		VALUES (?, ?, 1, 1, ?, 100, 100, ?, ?, ?, ?, 1)`,
		id, id, fmt.Sprintf("per-user-limit-%d", id), limit, start, end, status); err != nil {
		t.Fatalf("seed seckill activity %d (limit=%d, status=%s): %v", id, limit, status, err)
	}
}

func perUserLimitCreateRequest(campaignID int64, limit int32, start, end time.Time) *pb.CreateSeckillActivityRequest {
	return &pb.CreateSeckillActivityRequest{
		CampaignId: campaignID, SkuId: 1, WarehouseId: 1, Name: fmt.Sprintf("per-user-limit-%d", campaignID),
		PriceCent: 100, StockTotal: 100, PerUserLimit: limit, StartAtUnix: start.Unix(), EndAtUnix: end.Unix(),
	}
}

func perUserLimitUpdateRequest(id int64, limit int32, version int64, start, end time.Time) *pb.UpdateSeckillActivityRequest {
	return &pb.UpdateSeckillActivityRequest{
		Id: id, CampaignId: id, SkuId: 1, WarehouseId: 1, Name: fmt.Sprintf("per-user-limit-%d", id),
		PriceCent: 100, StockTotal: 100, PerUserLimit: limit, StartAtUnix: start.Unix(), EndAtUnix: end.Unix(),
		Version: version,
	}
}

func reservePerUserLimitRequest(activityID, userID int64) *pb.ReserveSeckillRequest {
	return &pb.ReserveSeckillRequest{
		ActivityId: activityID, UserId: userID, AddressId: 1, ReceiverName: "test", ReceiverPhone: "13800000000",
		ReceiverAddress: "test address",
	}
}

func perUserLimitDBCounts(t *testing.T, db *sql.DB) (activities, qualifications, stocks, ledgers int) {
	t.Helper()
	for _, item := range []struct {
		query string
		dest  *int
	}{
		{`SELECT COUNT(*) FROM seckill_activities`, &activities},
		{`SELECT COUNT(*) FROM seckill_qualifications`, &qualifications},
		{`SELECT COUNT(*) FROM seckill_stocks`, &stocks},
		{`SELECT COUNT(*) FROM seckill_stock_ledger`, &ledgers},
	} {
		if err := db.QueryRow(item.query).Scan(item.dest); err != nil {
			t.Fatalf("%s: %v", item.query, err)
		}
	}
	return
}

type perUserLimitActivityState struct {
	campaignID, skuID, priceCent, stockTotal, version int64
	perUserLimit                                      int32
	name, status                                      string
}

func readPerUserLimitActivity(t *testing.T, db *sql.DB, id int64) perUserLimitActivityState {
	t.Helper()
	var state perUserLimitActivityState
	if err := db.QueryRow(`SELECT campaign_id, sku_id, name, price_cent, stock_total, per_user_limit, status, version
		FROM seckill_activities WHERE id=?`, id).
		Scan(&state.campaignID, &state.skuID, &state.name, &state.priceCent, &state.stockTotal,
			&state.perUserLimit, &state.status, &state.version); err != nil {
		t.Fatalf("read seckill activity %d: %v", id, err)
	}
	return state
}

func assertNoPerUserLimitRedisCalls(t *testing.T, cache *reconcileRedis) {
	t.Helper()
	if st := cache.stats(); st.Writes != 0 || st.Evals != 0 || st.SetNXs != 0 || st.Sets != 0 ||
		st.Dels != 0 || st.PTTLs != 0 || st.Gets != 0 {
		t.Fatalf("invalid per-user-limit write touched Redis: %+v", st)
	}
}

func TestSeckillPerUserLimitCreateRejectsNonOne(t *testing.T) {
	env := requirePerUserLimitIntegrationEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	start, end := now.Add(time.Hour), now.Add(2*time.Hour)
	inventory := &perUserLimitInventory{}
	cache := &reconcileRedis{UniversalClient: env.redis, rec: &eventRecorder{}}
	svc := newPerUserLimitService(env, inventory, cache, now)

	for i, limit := range []int32{0, -1, 2, math.MaxInt32} {
		_, err := svc.CreateActivity(ctx, perUserLimitCreateRequest(int64(1000+i), limit, start, end))
		requirePerUserLimitInvalid(t, err)
		if activities, qualifications, stocks, ledgers := perUserLimitDBCounts(t, env.db); activities != 0 ||
			qualifications != 0 || stocks != 0 || ledgers != 0 {
			t.Fatalf("invalid create limit=%d left state activities=%d qualifications=%d stocks=%d ledgers=%d",
				limit, activities, qualifications, stocks, ledgers)
		}
	}
	assertNoPerUserLimitRedisCalls(t, cache)
	if allocate, release, hold := inventory.callCounts(); allocate != 0 || release != 0 || hold != 0 {
		t.Fatalf("invalid create called Inventory: allocate=%d release=%d hold=%d", allocate, release, hold)
	}

	// An invalid limit must be rejected by the exact-1 predicate, not by the
	// later duplicate campaign+sku constraint.
	duplicateID := env.newID()
	seedPerUserLimitActivity(t, env, duplicateID, statusDraft, 1, start, end)
	_, err := svc.CreateActivity(ctx, perUserLimitCreateRequest(duplicateID, 2, start, end))
	requirePerUserLimitInvalid(t, err)
	if activities, _, _, _ := perUserLimitDBCounts(t, env.db); activities != 1 {
		t.Fatalf("duplicate invalid create changed activity count to %d, want 1", activities)
	}
	assertNoPerUserLimitRedisCalls(t, cache)
}

func TestSeckillPerUserLimitUpdateRejectsNonOne(t *testing.T) {
	env := requirePerUserLimitIntegrationEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	start, end := now.Add(time.Hour), now.Add(2*time.Hour)
	id := env.newID()
	seedPerUserLimitActivity(t, env, id, statusDraft, 1, start, end)
	before := readPerUserLimitActivity(t, env.db, id)
	inventory := &perUserLimitInventory{}
	cache := &reconcileRedis{UniversalClient: env.redis, rec: &eventRecorder{}}
	svc := newPerUserLimitService(env, inventory, cache, now)

	// A stale version must not win over the invalid limit: validation runs
	// before the DRAFT/version repository guard.
	_, err := svc.UpdateActivity(ctx, perUserLimitUpdateRequest(id, 2, 999, start, end))
	requirePerUserLimitInvalid(t, err)
	for _, limit := range []int32{0, -1, math.MaxInt32} {
		_, err := svc.UpdateActivity(ctx, perUserLimitUpdateRequest(id, limit, 1, start, end))
		requirePerUserLimitInvalid(t, err)
	}
	if after := readPerUserLimitActivity(t, env.db, id); after != before {
		t.Fatalf("invalid update changed activity: before=%+v after=%+v", before, after)
	}
	if activities, qualifications, stocks, ledgers := perUserLimitDBCounts(t, env.db); activities != 1 ||
		qualifications != 0 || stocks != 0 || ledgers != 0 {
		t.Fatalf("invalid update left state activities=%d qualifications=%d stocks=%d ledgers=%d",
			activities, qualifications, stocks, ledgers)
	}
	assertNoPerUserLimitRedisCalls(t, cache)
	if allocate, release, hold := inventory.callCounts(); allocate != 0 || release != 0 || hold != 0 {
		t.Fatalf("invalid update called Inventory: allocate=%d release=%d hold=%d", allocate, release, hold)
	}
}

func TestSeckillPerUserLimitValidCreateUpdateAndLegacyDraftCorrection(t *testing.T) {
	env := requirePerUserLimitIntegrationEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	start, end := now.Add(time.Hour), now.Add(2*time.Hour)
	inventory := &perUserLimitInventory{}
	cache := &reconcileRedis{UniversalClient: env.redis, rec: &eventRecorder{}}
	svc := newPerUserLimitService(env, inventory, cache, now)

	created, err := svc.CreateActivity(ctx, perUserLimitCreateRequest(3000, 1, start, end))
	if err != nil {
		t.Fatalf("valid create limit=1: %v", err)
	}
	if created.GetPerUserLimit() != 1 || created.GetStatus() != statusDraft || created.GetVersion() != 1 {
		t.Fatalf("valid create = limit %d status %q version %d, want 1 DRAFT 1",
			created.GetPerUserLimit(), created.GetStatus(), created.GetVersion())
	}
	if state := readPerUserLimitActivity(t, env.db, created.GetId()); state.perUserLimit != 1 {
		t.Fatalf("stored per_user_limit = %d, want 1", state.perUserLimit)
	}

	// Existing legacy DRAFT can be corrected through the normal DRAFT/version
	// update. This is before publication/admission, so its version increment
	// does not invalidate an issued admission token.
	legacyID := env.newID()
	seedPerUserLimitActivity(t, env, legacyID, statusDraft, 2, start, end)
	updated, err := svc.UpdateActivity(ctx, perUserLimitUpdateRequest(legacyID, 1, 1, start, end))
	if err != nil {
		t.Fatalf("legacy DRAFT correction: %v", err)
	}
	if updated.GetPerUserLimit() != 1 || updated.GetVersion() != 2 || updated.GetStatus() != statusDraft {
		t.Fatalf("legacy DRAFT correction = limit %d version %d status %q, want 1 2 DRAFT",
			updated.GetPerUserLimit(), updated.GetVersion(), updated.GetStatus())
	}
	if state := readPerUserLimitActivity(t, env.db, legacyID); state.perUserLimit != 1 || state.version != 2 {
		t.Fatalf("legacy DRAFT stored state = limit %d version %d, want 1 2", state.perUserLimit, state.version)
	}

	assertNoPerUserLimitRedisCalls(t, cache)
	if allocate, release, hold := inventory.callCounts(); allocate != 0 || release != 0 || hold != 0 {
		t.Fatalf("create/update called Inventory: allocate=%d release=%d hold=%d", allocate, release, hold)
	}
}

func TestSeckillPerUserLimitPublishGate(t *testing.T) {
	env := requirePerUserLimitIntegrationEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()

	t.Run("draft legacy cannot publish", func(t *testing.T) {
		id := env.newID()
		start, end := now.Add(time.Hour), now.Add(2*time.Hour)
		seedPerUserLimitActivity(t, env, id, statusDraft, 2, start, end)
		before := readPerUserLimitActivity(t, env.db, id)
		inventory := &perUserLimitInventory{}
		svc := newPerUserLimitService(env, inventory, env.redis, now)
		_, err := svc.PublishActivity(ctx, &pb.SeckillActivityCommand{Id: id})
		requirePerUserLimitInvalid(t, err)
		if after := readPerUserLimitActivity(t, env.db, id); after != before {
			t.Fatalf("rejected DRAFT publish changed activity: before=%+v after=%+v", before, after)
		}
		if allocate, release, hold := inventory.callCounts(); allocate != 0 || release != 0 || hold != 0 {
			t.Fatalf("rejected DRAFT publish called Inventory: allocate=%d release=%d hold=%d", allocate, release, hold)
		}
		meta, stock := warmupKeys(id)
		if n := env.redis.Exists(ctx, meta, stock).Val(); n != 0 {
			t.Fatalf("rejected DRAFT publish created %d Redis keys", n)
		}
	})

	t.Run("draft with one still publishes", func(t *testing.T) {
		id := env.newID()
		start, end := now.Add(time.Hour), now.Add(2*time.Hour)
		seedPerUserLimitActivity(t, env, id, statusDraft, 1, start, end)
		inventory := &perUserLimitInventory{}
		svc := newPerUserLimitService(env, inventory, env.redis, now)
		published, err := svc.PublishActivity(ctx, &pb.SeckillActivityCommand{Id: id})
		if err != nil {
			t.Fatalf("valid DRAFT publish: %v", err)
		}
		if published.GetStatus() != statusReady {
			t.Fatalf("valid DRAFT publish = status %q, want READY", published.GetStatus())
		}
		if state := readPerUserLimitActivity(t, env.db, id); state.status != statusReady || state.version != 2 {
			t.Fatalf("valid DRAFT publish stored state = status %q version %d, want READY 2", state.status, state.version)
		}
		if allocate, release, hold := inventory.callCounts(); allocate != 1 || release != 0 || hold != 0 {
			t.Fatalf("valid DRAFT publish Inventory calls = allocate=%d release=%d hold=%d, want 1/0/0", allocate, release, hold)
		}
		meta, stock := warmupKeys(id)
		if n := env.redis.Exists(ctx, meta, stock).Val(); n != 2 {
			t.Fatalf("valid DRAFT publish created %d Redis keys, want 2", n)
		}
		if available, err := env.redis.Get(ctx, stock).Int64(); err != nil || available != 100 {
			t.Fatalf("valid DRAFT warmup stock = %d err=%v, want 100", available, err)
		}
	})

	t.Run("ready and active legacy rows keep the existing path", func(t *testing.T) {
		for _, status := range []string{statusReady, statusActive} {
			id := env.newID()
			start, end := now.Add(time.Hour), now.Add(2*time.Hour)
			if status == statusActive {
				start = now.Add(-time.Hour)
			}
			seedPerUserLimitActivity(t, env, id, status, 2, start, end)
			inventory := &perUserLimitInventory{}
			svc := newPerUserLimitService(env, inventory, env.redis, now)
			published, err := svc.PublishActivity(ctx, &pb.SeckillActivityCommand{Id: id})
			if err != nil {
				t.Fatalf("%s legacy=2 publish: %v", status, err)
			}
			if published.GetStatus() != status || published.GetVersion() != 1 {
				t.Fatalf("%s legacy=2 publish = status %q version %d, want unchanged status/version",
					status, published.GetStatus(), published.GetVersion())
			}
			if allocate, release, hold := inventory.callCounts(); allocate != 1 || release != 0 || hold != 0 {
				t.Fatalf("%s legacy=2 publish Inventory calls = allocate=%d release=%d hold=%d, want 1/0/0",
					status, allocate, release, hold)
			}
			meta, stock := warmupKeys(id)
			if n := env.redis.Exists(ctx, meta, stock).Val(); n != 2 {
				t.Fatalf("%s legacy=2 publish created %d Redis keys, want 2", status, n)
			}
		}
	})
}

func TestSeckillPerUserLimitLegacyAdmission(t *testing.T) {
	env := requirePerUserLimitIntegrationEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	id := env.newID()
	seedPerUserLimitActivity(t, env, id, statusActive, 2, now.Add(-time.Hour), now.Add(time.Hour))

	inventory := &perUserLimitInventory{}
	svc := newPerUserLimitService(env, inventory, env.redis, now)
	activity, err := svc.getActivity(ctx, id, false)
	if err != nil {
		t.Fatalf("load legacy activity: %v", err)
	}
	if err := svc.warmup(ctx, activity, &pb.SeckillStock{
		ActivityId: id, SkuId: 1, WarehouseId: 1, Total: 10, Available: 10, Status: "ALLOCATED", Version: 1,
	}); err != nil {
		t.Fatalf("warm legacy activity: %v", err)
	}
	_, stockKey := warmupKeys(id)

	userID := env.newID()
	const workers = 5
	results := make(chan *pb.SeckillQualification, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q, reserveErr := svc.Reserve(ctx, reservePerUserLimitRequest(id, userID))
			if reserveErr != nil {
				errs <- reserveErr
				return
			}
			results <- q
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for reserveErr := range errs {
		t.Fatalf("concurrent legacy Reserve: %v", reserveErr)
	}
	var token string
	for q := range results {
		if q.GetToken() == "" {
			t.Fatal("concurrent legacy Reserve returned an empty token")
		}
		if token == "" {
			token = q.GetToken()
		} else if q.GetToken() != token {
			t.Fatalf("concurrent legacy Reserve returned different tokens: %q vs %q", token, q.GetToken())
		}
	}

	var qualifications int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM seckill_qualifications WHERE activity_id=? AND user_id=?`,
		id, userID).Scan(&qualifications); err != nil {
		t.Fatalf("count qualifications: %v", err)
	}
	if qualifications != 1 {
		t.Fatalf("qualifications for legacy ACTIVE limit=2 = %d, want 1", qualifications)
	}
	if stock, err := env.redis.Get(ctx, stockKey).Int64(); err != nil || stock != 9 {
		t.Fatalf("Redis stock after concurrent legacy Reserve = %d err=%v, want 9", stock, err)
	}
	users, tokens := fmt.Sprintf("seckill:{%d}:users", id), fmt.Sprintf("seckill:{%d}:tokens", id)
	if got := env.redis.HLen(ctx, users).Val(); got != 1 {
		t.Fatalf("Redis user markers = %d, want 1", got)
	}
	if got := env.redis.HLen(ctx, tokens).Val(); got != 1 {
		t.Fatalf("Redis token markers = %d, want 1", got)
	}

	replay, err := svc.Reserve(ctx, reservePerUserLimitRequest(id, userID))
	if err != nil {
		t.Fatalf("repeated legacy Reserve: %v", err)
	}
	if replay.GetToken() != token {
		t.Fatalf("repeated legacy Reserve token = %q, want original %q", replay.GetToken(), token)
	}
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM seckill_qualifications WHERE activity_id=? AND user_id=?`,
		id, userID).Scan(&qualifications); err != nil {
		t.Fatalf("count qualifications after replay: %v", err)
	}
	if qualifications != 1 {
		t.Fatalf("qualifications after replay = %d, want 1", qualifications)
	}
	if stock, err := env.redis.Get(ctx, stockKey).Int64(); err != nil || stock != 9 {
		t.Fatalf("Redis stock after replay = %d err=%v, want 9", stock, err)
	}
}

func TestSeckillPerUserLimitLegacyAuditQuery(t *testing.T) {
	env := requirePerUserLimitIntegrationEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	start, end := now.Add(time.Hour), now.Add(2*time.Hour)
	draftLegacy, activeLegacy := env.newID(), env.newID()
	draftOK, readyOK := env.newID(), env.newID()
	seedPerUserLimitActivity(t, env, draftLegacy, statusDraft, 2, start, end)
	seedPerUserLimitActivity(t, env, activeLegacy, statusActive, 2, now.Add(-time.Hour), end)
	seedPerUserLimitActivity(t, env, draftOK, statusDraft, 1, start, end)
	seedPerUserLimitActivity(t, env, readyOK, statusReady, 1, start, end)

	before := map[int64]perUserLimitActivityState{}
	rows, err := env.db.Query(`SELECT id, campaign_id, sku_id, name, price_cent, stock_total, per_user_limit, status, version FROM seckill_activities ORDER BY id`)
	if err != nil {
		t.Fatalf("read activities before audit: %v", err)
	}
	for rows.Next() {
		var id int64
		var state perUserLimitActivityState
		if err := rows.Scan(&id, &state.campaignID, &state.skuID, &state.name, &state.priceCent, &state.stockTotal,
			&state.perUserLimit, &state.status, &state.version); err != nil {
			t.Fatalf("scan activity before audit: %v", err)
		}
		before[id] = state
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate activities before audit: %v", err)
	}
	_ = rows.Close()

	tx, err := env.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatalf("begin read-only audit: %v", err)
	}
	auditRows, err := tx.QueryContext(ctx, `SELECT id FROM seckill_activities WHERE per_user_limit <> 1 ORDER BY status, id`)
	if err != nil {
		t.Fatalf("run read-only audit query: %v", err)
	}
	got := make([]int64, 0, 2)
	for auditRows.Next() {
		var id int64
		if err := auditRows.Scan(&id); err != nil {
			t.Fatalf("scan audit id: %v", err)
		}
		got = append(got, id)
	}
	if err := auditRows.Err(); err != nil {
		t.Fatalf("iterate audit ids: %v", err)
	}
	_ = auditRows.Close()
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit read-only audit: %v", err)
	}
	want := []int64{activeLegacy, draftLegacy}
	sort.Slice(want, func(i, j int) bool { return want[i] < want[j] })
	sort.Slice(got, func(i, j int) bool { return got[i] < got[j] })
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("audit candidates = %v, want %v", got, want)
	}

	after := map[int64]perUserLimitActivityState{}
	rows, err = env.db.Query(`SELECT id, campaign_id, sku_id, name, price_cent, stock_total, per_user_limit, status, version FROM seckill_activities ORDER BY id`)
	if err != nil {
		t.Fatalf("read activities after audit: %v", err)
	}
	for rows.Next() {
		var id int64
		var state perUserLimitActivityState
		if err := rows.Scan(&id, &state.campaignID, &state.skuID, &state.name, &state.priceCent, &state.stockTotal,
			&state.perUserLimit, &state.status, &state.version); err != nil {
			t.Fatalf("scan activity after audit: %v", err)
		}
		after[id] = state
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate activities after audit: %v", err)
	}
	_ = rows.Close()
	if len(after) != len(before) {
		t.Fatalf("audit changed activity count: before=%d after=%d", len(before), len(after))
	}
	for id, state := range before {
		if after[id] != state {
			t.Fatalf("audit changed activity %d: before=%+v after=%+v", id, state, after[id])
		}
	}
}
