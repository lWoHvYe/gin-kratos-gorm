package seckill

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func seedReconcileCase(t *testing.T, env *reconcileTestEnv, now time.Time, total, available, held, sold int64) int64 {
	t.Helper()
	id := env.newID()
	env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
	env.seedBucket(t, id, total, available, held, sold)
	env.seedLedger(t, id)
	return id
}

func seedHealthyReconcileLead(t *testing.T, env *reconcileTestEnv, now time.Time) int64 {
	t.Helper()
	id := env.newID()
	env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
	env.seedBucket(t, id, 10, 5, 2, 3)
	env.seedLedger(t, id)
	env.setRedisStock(t, id, 5, 20*time.Minute)
	return id
}

type qualificationRow struct {
	ID         int64
	ActivityID int64
	UserID     int64
	TokenHash  string
	Status     string
	OrderNo    string
	PaymentNo  string
	ExpiresAt  time.Time
	Version    int64
}

func seedReconcileQualification(t *testing.T, env *reconcileTestEnv, activityID int64, now time.Time) {
	t.Helper()
	if _, err := env.db.Exec(`INSERT INTO seckill_qualifications
		(activity_id, user_id, token_hash, status, expires_at, version)
		VALUES (?, 42, ?, 'ISSUED', ?, 1)`,
		activityID, fmt.Sprintf("%064d", activityID), now.Add(5*time.Minute)); err != nil {
		t.Fatalf("seed seckill qualification %d: %v", activityID, err)
	}
}

func (e *reconcileTestEnv) qualificationRows(t *testing.T, activityID int64) []qualificationRow {
	t.Helper()
	rows, err := e.db.Query(`SELECT id, activity_id, user_id, token_hash, status, order_no, payment_no, expires_at, version
		FROM seckill_qualifications WHERE activity_id=? ORDER BY id`, activityID)
	if err != nil {
		t.Fatalf("query seckill qualifications: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []qualificationRow
	for rows.Next() {
		var row qualificationRow
		if err := rows.Scan(&row.ID, &row.ActivityID, &row.UserID, &row.TokenHash, &row.Status,
			&row.OrderNo, &row.PaymentNo, &row.ExpiresAt, &row.Version); err != nil {
			t.Fatalf("scan seckill qualification: %v", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate seckill qualifications: %v", err)
	}
	return out
}

type ledgerInventorySnapshot struct {
	BucketRows        int
	LedgerCount       int
	LedgerDeltaSum    int64
	InventoryOnHand   int64
	InventoryReserved int64
}

func (e *reconcileTestEnv) ledgerInventoryState(t *testing.T, activityID int64) ledgerInventorySnapshot {
	t.Helper()
	var s ledgerInventorySnapshot
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM seckill_stocks WHERE activity_id=?`, activityID).
		Scan(&s.BucketRows); err != nil {
		t.Fatalf("snapshot bucket row count: %v", err)
	}
	if err := e.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(delta), 0)
		FROM seckill_stock_ledger WHERE activity_id=?`, activityID).
		Scan(&s.LedgerCount, &s.LedgerDeltaSum); err != nil {
		t.Fatalf("snapshot ledger: %v", err)
	}
	if err := e.db.QueryRow(`SELECT on_hand, reserved FROM inventory_stocks
		WHERE sku_id=1 AND warehouse_id=1`).
		Scan(&s.InventoryOnHand, &s.InventoryReserved); err != nil {
		t.Fatalf("snapshot inventory: %v", err)
	}
	return s
}

func findLogByMessage(logs *logCapture, msg string) (capturedLog, bool) {
	for _, rec := range logs.all() {
		if rec.msg == msg {
			return rec, true
		}
	}
	return capturedLog{}, false
}

func findLogForActivityMessage(logs *logCapture, msg string, activityID int64) (capturedLog, bool) {
	for _, rec := range logs.all() {
		if rec.msg != msg {
			continue
		}
		switch v := rec.attrs["activity_id"].(type) {
		case int64:
			if v == activityID {
				return rec, true
			}
		case int:
			if int64(v) == activityID {
				return rec, true
			}
		case int32:
			if int64(v) == activityID {
				return rec, true
			}
		}
	}
	return capturedLog{}, false
}

func assertStockPTTLNear(t *testing.T, env *reconcileTestEnv, activityID int64, want time.Duration) {
	t.Helper()
	_, stockKey := warmupKeys(activityID)
	got, err := env.redis.PTTL(context.Background(), stockKey).Result()
	if err != nil {
		t.Fatalf("read stock PTTL: %v", err)
	}
	if got > want || got < want-10*time.Second {
		t.Fatalf("stock PTTL = %s, want %s (as warmupTTLFor)", got, want)
	}
}

func TestReconcileMissingKeyStockOnlyNX(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("missing key creates only stock key after pending attempt", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		before := env.snapshot(t, id)
		missingBefore := counterValue(t, "redis_missing")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		if counterValue(t, "redis_missing") <= missingBefore {
			t.Fatal("redis_missing metric did not increase")
		}
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sql.NullInt64{}, TargetAvailable: 4,
			Action: reconcileActionCreateStock, Reason: reconcileReasonMissingKey,
			Status: reconcileStatusSucceeded, ResultReason: reconcileResultNxCreated,
		}})
		env.assertNoAuxKeys(t, id)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		if st := ts.redis.stats(); st.SetNXs != 1 || st.Evals != 0 {
			t.Fatalf("unexpected write stats: %+v", st)
		}
		missingLog, ok := ts.logs.byReason(reconcileReasonMissingKey)
		if !ok {
			t.Fatalf("missing missing_stock_key log: %+v", ts.logs.all())
		}
		if got := logAttrInt(t, missingLog, "activity_id"); got != id {
			t.Fatalf("missing log activity_id = %d, want %d", got, id)
		}
		if v, ok := missingLog.attrs["observed"]; !ok || v != nil {
			t.Fatalf("missing log observed must be null/missing, not 0: %+v", missingLog.attrs)
		}
		if got := logAttrInt(t, missingLog, "target"); got != 4 {
			t.Fatalf("missing log target = %d, want 4", got)
		}
		logIdx := ts.rec.index("log:" + reconcileReasonMissingKey)
		insertIdx := ts.rec.index("attempt_insert")
		commitIdx := ts.rec.index("attempt_insert_committed")
		setNXIdx := ts.rec.index("redis_setnx")
		if logIdx < 0 || insertIdx < 0 || commitIdx < 0 || setNXIdx < 0 ||
			!(logIdx < insertIdx && insertIdx < commitIdx && commitIdx < setNXIdx) {
			t.Fatalf("event order wrong (log=%d insert=%d commit=%d setnx=%d): %v",
				logIdx, insertIdx, commitIdx, setNXIdx, ts.rec.snapshot())
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("insert failure leaves missing key and writes nothing", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		before := env.snapshot(t, id)
		missingBefore := counterValue(t, "redis_missing")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.store.setInsertErr(errors.New("attempt store unavailable"))

		ts.svc.reconcileOnce(context.Background())

		_, stockKey := warmupKeys(id)
		if env.redisExists(t, stockKey) {
			t.Fatal("insert failure must not create the stock key")
		}
		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
		if counterValue(t, "redis_missing") <= missingBefore {
			t.Fatal("redis_missing metric not emitted on insert failure")
		}
		logRec, ok := ts.logs.byReason(reconcileReasonMissingKey)
		if !ok {
			t.Fatalf("missing missing_stock_key log: %+v", ts.logs.all())
		}
		if v, ok := logRec.attrs["observed"]; !ok || v != nil {
			t.Fatalf("missing log observed must be null/missing, not 0: %+v", logRec.attrs)
		}
		if got := logAttrInt(t, logRec, "activity_id"); got != id {
			t.Fatalf("missing log activity_id = %d, want %d", got, id)
		}
		logIdx := ts.rec.index("log:" + reconcileReasonMissingKey)
		failedIdx := ts.rec.index("attempt_insert_failed")
		if logIdx < 0 || failedIdx < 0 || !(logIdx < failedIdx) {
			t.Fatalf("expected report before failed insert: %v", ts.rec.snapshot())
		}
		if ts.rec.contains("redis_setnx") || ts.rec.contains("redis_eval") {
			t.Fatalf("Redis write attempted after insert failure: %v", ts.rec.snapshot())
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("missing target after a consistent activity takes missing branch", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		if leadID >= id {
			t.Fatalf("fixture order: lead=%d target=%d, target must be non-first", leadID, id)
		}
		before := env.snapshot(t, id)
		missingBefore := counterValue(t, "redis_missing")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sql.NullInt64{}, TargetAvailable: 4,
			Action: reconcileActionCreateStock, Reason: reconcileReasonMissingKey,
			Status: reconcileStatusSucceeded, ResultReason: reconcileResultNxCreated,
		}})
		if counterValue(t, "redis_missing") <= missingBefore {
			t.Fatal("redis_missing metric did not increase")
		}
		if _, ok := findLogForActivityMessage(ts.logs, "seckill redis stock key missing", id); !ok {
			t.Fatalf("missing target log not emitted: %+v", ts.logs.all())
		}
		if st := ts.redis.stats(); st.SetNXs != 1 || st.Evals != 0 {
			t.Fatalf("unexpected write stats: %+v", st)
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("nx stock key ttl follows shared warmup rule with clamp", func(t *testing.T) {
		cases := []struct {
			name  string
			endAt time.Time
			want  time.Duration
		}{
			{name: "future end adds safety window", endAt: now.Add(3 * time.Hour), want: 5 * time.Hour},
			{name: "positive window is not clamped", endAt: now.Add(-30 * time.Minute), want: 90 * time.Minute},
			{name: "past end clamps to warmup ttl", endAt: now.Add(-3 * time.Hour), want: warmupTTL},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := warmupTTLFor(tc.endAt, now); got != tc.want {
					t.Fatalf("warmupTTLFor fixture = %s, want %s", got, tc.want)
				}
				env := newReconcileEnv(t)
				id := env.newID()
				env.seedActivity(t, id, statusActive, tc.endAt)
				env.seedBucket(t, id, 10, 4, 1, 5)
				env.seedLedger(t, id)
				before := env.snapshot(t, id)
				stub := newStubInventory(env.db)
				ts := newReconcileTestService(t, env, stub, true, now)

				ts.svc.reconcileOnce(context.Background())

				if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
					t.Fatalf("redis stock = %q/%v, want 4", raw, err)
				}
				assertStockPTTLNear(t, env, id, tc.want)
				assertAttempt(t, env, id, []attemptRow{{
					ActivityID: id, ObservedRedis: sql.NullInt64{}, TargetAvailable: 4,
					Action: reconcileActionCreateStock, Reason: reconcileReasonMissingKey,
					Status: reconcileStatusSucceeded, ResultReason: reconcileResultNxCreated,
				}})
				if st := ts.redis.stats(); st.SetNXs != 1 || st.Evals != 0 {
					t.Fatalf("unexpected write stats: %+v", st)
				}
				if after := env.snapshot(t, id); !reflectEqual(before, after) {
					t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
				}
				assertNoForbiddenCalls(t, stub)
			})
		}
	})

	t.Run("post-create lower redis value is report only and keeps succeeded attempt", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		seedReconcileQualification(t, env, id, now)
		qualsBefore := env.qualificationRows(t, id)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
			t.Fatalf("redis stock after create = %q/%v, want 4", raw, err)
		}
		rowsBefore := env.attempts(t, id)
		if len(rowsBefore) != 1 || rowsBefore[0].Status != reconcileStatusSucceeded ||
			rowsBefore[0].ResultReason != reconcileResultNxCreated {
			t.Fatalf("attempt after create = %+v, want one SUCCEEDED/nx_created row", rowsBefore)
		}

		// A legitimate admission consumes one unit in Redis after the rebuild.
		env.setRedisStock(t, id, 2, 20*time.Minute)
		writesBefore := ts.redis.stats().Writes
		dbMetricBefore := counterValue(t, "redis_db")

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "2" {
			t.Fatalf("redis stock after lower report = %q/%v, want unchanged 2", raw, err)
		}
		if st := ts.redis.stats(); st.Writes != writesBefore || st.Evals != 0 ||
			st.SetNXs != 1 || st.PTTLs != 0 {
			t.Fatalf("lower report wrote Redis or read PTTL: %+v", st)
		}
		if rowsAfter := env.attempts(t, id); !reflect.DeepEqual(rowsBefore, rowsAfter) {
			t.Fatalf("succeeded attempt was flipped or a new attempt created: before=%+v after=%+v", rowsBefore, rowsAfter)
		}
		if counterValue(t, "redis_db") <= dbMetricBefore {
			t.Fatal("redis_db metric did not increase on redis_lt_available report")
		}
		ltLog, ok := ts.logs.byReason(reconcileReasonRedisLt)
		if !ok {
			t.Fatalf("missing redis_lt_available log: %+v", ts.logs.all())
		}
		if got := logAttrInt(t, ltLog, "activity_id"); got != id {
			t.Fatalf("redis_lt log activity_id = %d, want %d", got, id)
		}
		if got := logAttrInt(t, ltLog, "observed"); got != 2 {
			t.Fatalf("redis_lt log observed = %d, want 2", got)
		}
		if got := logAttrInt(t, ltLog, "target"); got != 4 {
			t.Fatalf("redis_lt log target = %d, want 4", got)
		}
		if after := env.qualificationRows(t, id); !reflect.DeepEqual(qualsBefore, after) {
			t.Fatalf("qualification rows changed: before=%+v after=%+v", qualsBefore, after)
		}
		env.assertNoAuxKeys(t, id)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("setNX error fails attempt and leaves key missing", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.setNXErr = context.DeadlineExceeded

		ts.svc.reconcileOnce(context.Background())

		_, stockKey := warmupKeys(id)
		if env.redisExists(t, stockKey) {
			t.Fatal("setNX error must leave the stock key missing")
		}
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sql.NullInt64{}, TargetAvailable: 4,
			Action: reconcileActionCreateStock, Reason: reconcileReasonMissingKey,
			Status: reconcileStatusFailed, ResultReason: reconcileResultRedisError,
		}})
		if st := ts.redis.stats(); st.SetNXs != 1 || st.Evals != 0 || st.Sets != 0 ||
			st.Dels != 0 || st.Writes != 1 {
			t.Fatalf("setNX error stats = %+v, want exactly one SetNX attempt and no other write", st)
		}
		env.assertNoAuxKeys(t, id)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("concurrent creator wins and attempt is abandoned", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.beforeSetNX = func(ctx context.Context, key string) {
			env.setRedisStock(t, id, 7, 20*time.Minute)
		}

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "7" {
			t.Fatalf("redis stock = %q/%v, want concurrent value 7", raw, err)
		}
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sql.NullInt64{}, TargetAvailable: 4,
			Action: reconcileActionCreateStock, Reason: reconcileReasonMissingKey,
			Status: reconcileStatusAbandoned, ResultReason: reconcileResultNxExists,
		}})
	})

	t.Run("missing key with absent meta still stays fail-closed", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		meta, stock, users, tokens := reconcileRedisKeys(id)
		for _, key := range []string{meta, users, tokens} {
			if env.redisExists(t, key) {
				t.Fatalf("unexpected auxiliary key created: %s", key)
			}
		}
		if !env.redisExists(t, stock) {
			t.Fatal("stock key was not created")
		}
		code, err := reserveScript.Run(context.Background(), env.redis,
			[]string{meta, stock, users, tokens}, int64(1), "missing-meta-test", 60).Int64()
		if err != nil || code != reserveNotWarm {
			t.Fatalf("reserve with missing meta = %d/%v, want %d", code, err, reserveNotWarm)
		}
	})

	t.Run("redis read error never takes missing-key path", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.getErr = errors.New("redis read failed")

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
		if env.redisExists(t, func() string { _, k := warmupKeys(id); return k }()) {
			t.Fatal("read error must not create a stock key")
		}
	})
}

func reflectEqual(a, b dbSnapshot) bool { return a == b }

func TestReconcileCASConflictAbandons(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	env := newReconcileEnv(t)
	id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
	env.setRedisStock(t, id, 9, 20*time.Minute)
	stub := newStubInventory(env.db)
	ts := newReconcileTestService(t, env, stub, true, now)
	ts.redis.beforeEval = func(ctx context.Context, key string) {
		_ = env.redis.Set(ctx, key, "8", 20*time.Minute).Err()
	}

	ts.svc.reconcileOnce(context.Background())

	if raw, err := env.redisStockRaw(t, id); err != nil || raw != "8" {
		t.Fatalf("redis stock after CAS conflict = %q/%v, want unchanged concurrent value 8", raw, err)
	}
	assertAttempt(t, env, id, []attemptRow{{
		ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
		Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
		Status: reconcileStatusAbandoned, ResultReason: reconcileResultCasRejected,
	}})

	ts.redis.beforeEval = nil
	ts.svc.reconcileOnce(context.Background())
	if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
		t.Fatalf("next cycle redis stock = %q/%v, want 4", raw, err)
	}
	if got := len(env.attempts(t, id)); got != 2 {
		t.Fatalf("attempts after retry = %d, want 2", got)
	}
}

func TestReconcileCASKeyDisappearsAbandons(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	env := newReconcileEnv(t)
	id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
	env.setRedisStock(t, id, 9, 20*time.Minute)
	before := env.snapshot(t, id)
	stub := newStubInventory(env.db)
	ts := newReconcileTestService(t, env, stub, true, now)
	_, stockKey := warmupKeys(id)
	ts.redis.beforeEval = func(ctx context.Context, key string) {
		_ = env.redis.Del(ctx, stockKey).Err()
	}

	ts.svc.reconcileOnce(context.Background())

	if env.redisExists(t, stockKey) {
		t.Fatal("key deleted before Eval must not be overwritten or recreated")
	}
	assertAttempt(t, env, id, []attemptRow{{
		ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
		Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
		Status: reconcileStatusAbandoned, ResultReason: reconcileResultCasRejected,
	}})
	if st := ts.redis.stats(); st.Evals != 1 || st.SetNXs != 0 || st.Sets != 0 || st.Dels != 0 {
		t.Fatalf("key disappearance wrote Redis: %+v", st)
	}
	if after := env.snapshot(t, id); !reflectEqual(before, after) {
		t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
	}
	assertNoForbiddenCalls(t, stub)
}

func TestReconcileAttemptTwoPhaseAndUnknown(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("finish failure leaves pending and does not rewrite Redis", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.store.setFinishErr(errors.New("finish unavailable"))

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
			t.Fatalf("redis stock = %q/%v, want 4", raw, err)
		}
		rows := env.attempts(t, id)
		if len(rows) != 1 || rows[0].Status != reconcileStatusPending || rows[0].ResultReason != "" {
			t.Fatalf("attempt after finish failure = %+v, want one PENDING unknown row", rows)
		}
		// Switching finish back on and running again must not create a new attempt
		// when the Redis/DB stock is already consistent.
		ts.store.setFinishErr(nil)
		ts.svc.reconcileOnce(context.Background())
		if got := len(env.attempts(t, id)); got != 1 {
			t.Fatalf("attempts after consistent follow-up = %d, want 1", got)
		}
	})

	t.Run("finish failure while redis stays divergent keeps pending and next cycle opens a new attempt", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.evalErr = errors.New("redis timeout")
		ts.store.setFinishErr(errors.New("finish unavailable"))

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "9" {
			t.Fatalf("redis stock after unknown attempt = %q/%v, want unchanged 9", raw, err)
		}
		firstRows := env.attempts(t, id)
		if len(firstRows) != 1 || firstRows[0].Status != reconcileStatusPending ||
			firstRows[0].ResultReason != "" {
			t.Fatalf("attempt after unknown result = %+v, want one PENDING row", firstRows)
		}
		oldAttemptID := firstRows[0].ID

		ts.redis.evalErr = nil
		ts.store.setFinishErr(nil)
		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
			t.Fatalf("redis stock after retry cycle = %q/%v, want 4", raw, err)
		}
		rows := env.attempts(t, id)
		if len(rows) != 2 {
			t.Fatalf("attempts after retry cycle = %d (%+v), want 2", len(rows), rows)
		}
		if rows[0].ID != oldAttemptID || rows[0].Status != reconcileStatusPending ||
			rows[0].ResultReason != "" {
			t.Fatalf("old unknown attempt was reused or marked done: %+v", rows[0])
		}
		if rows[1].ID == oldAttemptID || rows[1].Status != reconcileStatusSucceeded ||
			rows[1].ResultReason != reconcileResultCasApplied {
			t.Fatalf("next cycle attempt = %+v, want a new SUCCEEDED/cas_applied row", rows[1])
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("eval timeout records failed and does not succeed", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.evalErr = errors.New("redis timeout")

		ts.svc.reconcileOnce(context.Background())

		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "9" {
			t.Fatalf("redis stock = %q/%v, want unchanged 9", raw, err)
		}
		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
			Status: reconcileStatusFailed, ResultReason: reconcileResultRedisError,
		}})
	})

	t.Run("pTTL read error after pending is failed not zero-attempt", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.pttlErr = errors.New("pttl timeout")

		ts.svc.reconcileOnce(context.Background())

		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
			Status: reconcileStatusFailed, ResultReason: reconcileResultRedisError,
		}})
		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "9" {
			t.Fatalf("redis stock = %q/%v, want unchanged 9", raw, err)
		}
		assertNoRedisWrites(t, ts.redis)
		logRec, ok := findLogByMessage(ts.logs, "seckill reconcile stock PTTL read failed")
		if !ok {
			t.Fatalf("missing PTTL read error log: %+v", ts.logs.all())
		}
		if got := logAttrInt(t, logRec, "activity_id"); got != id {
			t.Fatalf("PTTL read error log activity_id = %d, want %d", got, id)
		}
		if v, ok := logRec.attrs["error"]; !ok || v == nil {
			t.Fatalf("PTTL read error log missing error attr: %+v", logRec.attrs)
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})
}

func TestReconcileRedisBelowAvailableReportOnly(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	for _, flag := range []bool{true, false} {
		name := "flag off"
		if flag {
			name = "flag on"
		}
		t.Run(name, func(t *testing.T) {
			env := newReconcileEnv(t)
			id := seedReconcileCase(t, env, now, 10, 5, 3, 2)
			env.setRedisStock(t, id, 4, 20*time.Minute)
			before := env.snapshot(t, id)
			dbBefore := counterValue(t, "redis_db")
			stub := newStubInventory(env.db)
			ts := newReconcileTestService(t, env, stub, flag, now)

			ts.svc.reconcileOnce(context.Background())

			if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
				t.Fatalf("redis stock = %q/%v, want unchanged 4", raw, err)
			}
			if counterValue(t, "redis_db") <= dbBefore {
				t.Fatal("redis_db metric did not increase")
			}
			rec, ok := ts.logs.byReason(reconcileReasonRedisLt)
			if !ok {
				t.Fatalf("missing redis_lt_available log: %+v", ts.logs.all())
			}
			if got := logAttrInt(t, rec, "activity_id"); got != id {
				t.Fatalf("redis_lt log activity_id = %d, want %d", got, id)
			}
			if got := logAttrInt(t, rec, "observed"); got != 4 {
				t.Fatalf("redis_lt log observed = %d, want 4", got)
			}
			if got := logAttrInt(t, rec, "target"); got != 5 {
				t.Fatalf("redis_lt log target = %d, want 5", got)
			}
			if got := len(env.attempts(t, id)); got != 0 {
				t.Fatalf("attempts = %d, want 0", got)
			}
			assertNoRedisWrites(t, ts.redis)
			if st := ts.redis.stats(); st.PTTLs != 0 {
				t.Fatalf("redis_lt_available must not read PTTL: %+v", st)
			}
			if after := env.snapshot(t, id); !reflectEqual(before, after) {
				t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
			}
			assertNoForbiddenCalls(t, stub)
		})
	}
}

func TestReconcileFailClosedReadErrorsAndPreconditions(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("redis get error", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.getErr = errors.New("redis down")

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		rec, ok := findLogForActivityMessage(ts.logs, "reconcile seckill redis stock", id)
		if !ok {
			t.Fatalf("target redis get error not logged: %+v", ts.logs.all())
		}
		if v, ok := rec.attrs["error"]; !ok || v == nil {
			t.Fatalf("redis get error log missing error attr: %+v", rec.attrs)
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("inventory error", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		stub.setErr(id, errors.New("inventory down"))
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		rec, ok := findLogForActivityMessage(ts.logs, "reconcile seckill inventory", id)
		if !ok {
			t.Fatalf("target inventory error not logged: %+v", ts.logs.all())
		}
		if v, ok := rec.attrs["error"]; !ok || v == nil {
			t.Fatalf("inventory error log missing error attr: %+v", rec.attrs)
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("bucket invariant broken", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 4)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		invariantBefore := counterValue(t, "invariant")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if counterValue(t, "invariant") <= invariantBefore {
			t.Fatal("invariant metric did not increase")
		}
		rec, ok := ts.logs.byReason("invariant")
		if !ok {
			t.Fatalf("missing invariant error log: %+v", ts.logs.all())
		}
		if rec.msg != "seckill bucket invariant violated" {
			t.Fatalf("invariant log message = %q", rec.msg)
		}
		for key, want := range map[string]int64{
			"activity_id": id, "total": 10, "available": 4, "held": 1, "sold": 4,
		} {
			if got := logAttrInt(t, rec, key); got != want {
				t.Fatalf("invariant log %s = %d, want %d", key, got, want)
			}
		}
		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("bucket negative value with equal sum", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := seedReconcileCase(t, env, now, 8, -1, 4, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		invariantBefore := counterValue(t, "invariant")
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if counterValue(t, "invariant") <= invariantBefore {
			t.Fatal("invariant metric did not increase for negative bucket value")
		}
		rec, ok := ts.logs.byReason("invariant")
		if !ok {
			t.Fatalf("missing invariant error log: %+v", ts.logs.all())
		}
		for key, want := range map[string]int64{
			"activity_id": id, "total": 8, "available": -1, "held": 4, "sold": 5,
		} {
			if got := logAttrInt(t, rec, key); got != want {
				t.Fatalf("invariant log %s = %d, want %d", key, got, want)
			}
		}
		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		if raw, err := env.redisStockRaw(t, id); err != nil || raw != "9" {
			t.Fatalf("redis stock = %q/%v, want unchanged 9", raw, err)
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("inventory bucket not found", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := env.newID()
		env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.ledgerInventoryState(t, id)
		if before.BucketRows != 0 {
			t.Fatalf("fixture bucket rows = %d, want 0", before.BucketRows)
		}
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		rec, ok := findLogForActivityMessage(ts.logs, "reconcile seckill inventory", id)
		if !ok {
			t.Fatalf("inventory NotFound not logged: %+v", ts.logs.all())
		}
		if v, ok := rec.attrs["error"]; !ok || v == nil {
			t.Fatalf("inventory NotFound log missing error attr: %+v", rec.attrs)
		}
		if after := env.ledgerInventoryState(t, id); before != after {
			t.Fatalf("ledger/inventory snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("redis get non-integer", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		_, stockKey := warmupKeys(id)
		if err := env.redis.Set(context.Background(), stockKey, "not-an-integer", 20*time.Minute).Err(); err != nil {
			t.Fatalf("seed non-integer redis stock: %v", err)
		}
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		rec, ok := findLogForActivityMessage(ts.logs, "reconcile seckill redis stock", id)
		if !ok {
			t.Fatalf("non-integer redis stock not logged: %+v", ts.logs.all())
		}
		if v, ok := rec.attrs["error"]; !ok || v == nil {
			t.Fatalf("non-integer log missing error attr: %+v", rec.attrs)
		}
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	runFreshGuard := func(t *testing.T, mutate func(context.Context, *reconcileTestEnv, int64) error) {
		t.Helper()
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := env.newID()
		env.seedActivity(t, id, statusActive, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		var hookErr error
		stub.setOnGet(func(ctx context.Context, activityID int64) {
			if activityID != id || hookErr != nil {
				return
			}
			hookErr = mutate(ctx, env, id)
		})
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if hookErr != nil {
			t.Fatalf("mutate activity after scan: %v", hookErr)
		}
		if st := ts.redis.stats(); st.Gets != 1 || st.Writes != 0 {
			t.Fatalf("fresh reread did not stop before Redis GET/write: %+v", st)
		}
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	}
	for _, status := range []string{statusPaused, statusEnded} {
		t.Run("activity becomes "+status+" after inventory read", func(t *testing.T) {
			runFreshGuard(t, func(ctx context.Context, env *reconcileTestEnv, id int64) error {
				_, err := env.db.ExecContext(ctx, `UPDATE seckill_activities SET status=? WHERE id=?`, status, id)
				return err
			})
		})
	}
	t.Run("activity deleted after inventory read", func(t *testing.T) {
		runFreshGuard(t, func(ctx context.Context, env *reconcileTestEnv, id int64) error {
			_, err := env.db.ExecContext(ctx, `DELETE FROM seckill_activities WHERE id=?`, id)
			return err
		})
	})

	t.Run("paused activity is not scanned", func(t *testing.T) {
		env := newReconcileEnv(t)
		leadID := seedHealthyReconcileLead(t, env, now)
		id := env.newID()
		env.seedActivity(t, id, statusPaused, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		if got := stub.getCallCount(); got != 1 {
			t.Fatalf("inventory calls = %d, want 1 (paused activity not scanned)", got)
		}
		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, leadID, nil)
		assertAttempt(t, env, id, nil)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
		assertNoForbiddenCalls(t, stub)
	})

	t.Run("db connection error", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		closed, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC")
		if err != nil {
			t.Fatal(err)
		}
		_ = closed.Close()
		ts.svc.db = closed

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
		assertNoForbiddenCalls(t, stub)
	})
}

func TestReconcileLuaTTLInvalidAfterPrecheck(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	env := newReconcileEnv(t)
	id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
	env.setRedisStock(t, id, 9, 20*time.Minute)
	stub := newStubInventory(env.db)
	ts := newReconcileTestService(t, env, stub, true, now)
	ts.redis.beforeEval = func(ctx context.Context, key string) {
		_ = env.redis.Persist(ctx, key).Err()
	}

	ts.svc.reconcileOnce(context.Background())

	if raw, err := env.redisStockRaw(t, id); err != nil || raw != "9" {
		t.Fatalf("redis stock = %q/%v, want unchanged 9", raw, err)
	}
	assertAttempt(t, env, id, []attemptRow{{
		ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
		Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
		Status: reconcileStatusFailed, ResultReason: reconcileResultTTLInvalid,
	}})
}

func TestReconcileLeaderLockAcquireFailures(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("GET_LOCK query error discards the possibly locked connection", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.svc.acquireLock = func(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
			var got sql.NullInt64
			if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 0)", reconcileLockName).Scan(&got); err != nil {
				return got, err
			}
			return sql.NullInt64{}, errors.New("injected lock query error after grant")
		}

		ts.svc.reconcileOnce(context.Background())
		time.Sleep(25 * time.Millisecond)

		var used sql.NullInt64
		if err := env.admin.QueryRow(`SELECT IS_USED_LOCK('seckill:reconcile')`).Scan(&used); err != nil {
			t.Fatalf("check named lock: %v", err)
		}
		if used.Valid {
			t.Fatalf("lock-holding connection %d was returned to the pool after query error", used.Int64)
		}
		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
	})

	t.Run("GET_LOCK null result performs no write", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.svc.acquireLock = func(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
			return sql.NullInt64{}, nil
		}

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
	})
}
