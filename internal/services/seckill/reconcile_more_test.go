package seckill

import (
	"context"
	"database/sql"
	"errors"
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
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.pttlErr = errors.New("pttl timeout")

		ts.svc.reconcileOnce(context.Background())

		assertAttempt(t, env, id, []attemptRow{{
			ActivityID: id, ObservedRedis: sqlNullInt64(9), TargetAvailable: 4,
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
			Status: reconcileStatusFailed, ResultReason: reconcileResultRedisError,
		}})
	})
}

func TestReconcileRedisBelowAvailableReportOnly(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	env := newReconcileEnv(t)
	id := seedReconcileCase(t, env, now, 10, 5, 3, 2)
	env.setRedisStock(t, id, 4, 20*time.Minute)
	before := env.snapshot(t, id)
	dbBefore := counterValue(t, "redis_db")
	stub := newStubInventory(env.db)
	ts := newReconcileTestService(t, env, stub, true, now)

	ts.svc.reconcileOnce(context.Background())

	if raw, err := env.redisStockRaw(t, id); err != nil || raw != "4" {
		t.Fatalf("redis stock = %q/%v, want unchanged 4", raw, err)
	}
	if counterValue(t, "redis_db") <= dbBefore {
		t.Fatal("redis_db metric did not increase")
	}
	if _, ok := ts.logs.byReason(reconcileReasonRedisLt); !ok {
		t.Fatalf("missing redis_lt_available log: %+v", ts.logs.all())
	}
	if got := len(env.attempts(t, id)); got != 0 {
		t.Fatalf("attempts = %d, want 0", got)
	}
	assertNoRedisWrites(t, ts.redis)
	if after := env.snapshot(t, id); !reflectEqual(before, after) {
		t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
	}
	assertNoForbiddenCalls(t, stub)
}

func TestReconcileFailClosedReadErrorsAndPreconditions(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)

	t.Run("redis get error", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)
		ts.redis.getErr = errors.New("redis down")

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
	})

	t.Run("inventory error", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 5)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		stub.setErr(id, errors.New("inventory down"))
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
	})

	t.Run("bucket invariant broken", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := seedReconcileCase(t, env, now, 10, 4, 1, 4)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		before := env.snapshot(t, id)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
		if after := env.snapshot(t, id); !reflectEqual(before, after) {
			t.Fatalf("DB snapshot changed: before=%+v after=%+v", before, after)
		}
	})

	t.Run("non-active activity is not repaired", func(t *testing.T) {
		env := newReconcileEnv(t)
		id := env.newID()
		env.seedActivity(t, id, statusPaused, now.Add(3*time.Hour))
		env.seedBucket(t, id, 10, 4, 1, 5)
		env.seedLedger(t, id)
		env.setRedisStock(t, id, 9, 20*time.Minute)
		stub := newStubInventory(env.db)
		ts := newReconcileTestService(t, env, stub, true, now)

		ts.svc.reconcileOnce(context.Background())

		assertNoRedisWrites(t, ts.redis)
		assertAttempt(t, env, id, nil)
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
