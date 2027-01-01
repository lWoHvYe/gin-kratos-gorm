package seckill

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strconv"
	"time"

	"gin-kratos-gorm/internal/platform/metrics"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	"github.com/redis/go-redis/v9"
)

const (
	reconcileLockName = "seckill:reconcile"

	reconcileActionCASLower    = "CAS_LOWER"
	reconcileActionCreateStock = "CREATE_STOCK"

	reconcileReasonRedisGt     = "redis_gt_available"
	reconcileReasonRedisLt     = "redis_lt_available"
	reconcileReasonMissingKey  = "missing_stock_key"
	reconcileStatusPending     = "PENDING"
	reconcileStatusSucceeded   = "SUCCEEDED"
	reconcileStatusAbandoned   = "ABANDONED"
	reconcileStatusFailed      = "FAILED"
	reconcileResultCasApplied  = "cas_applied"
	reconcileResultCasRejected = "cas_not_applied"
	reconcileResultNxCreated   = "nx_created"
	reconcileResultNxExists    = "nx_key_exists"
	reconcileResultTTLInvalid  = "ttl_invalid"
	reconcileResultRedisError  = "redis_error"
)

// reconcileAttempt is one durable repair attempt row. ObservedRedis is nil
// only for CREATE_STOCK (an explicitly missing key), never 0 for missing.
type reconcileAttempt struct {
	ActivityID      int64
	ObservedRedis   *int64
	TargetAvailable int64
	Action          string
	Reason          string
}

// reconcileAttemptStore is the durable two-phase attempt seam. insertPending
// commits a single auto-committed row before any Redis write; finish only
// updates the same row while it is still PENDING.
type reconcileAttemptStore interface {
	insertPending(ctx context.Context, attempt reconcileAttempt) (int64, error)
	finish(ctx context.Context, id int64, status, resultReason string) error
}

type sqlReconcileAttemptStore struct {
	db *sql.DB
}

func (st *sqlReconcileAttemptStore) insertPending(ctx context.Context, attempt reconcileAttempt) (int64, error) {
	var observed any
	if attempt.ObservedRedis != nil {
		observed = *attempt.ObservedRedis
	}
	res, err := st.db.ExecContext(ctx, `INSERT INTO seckill_reconcile_attempts
		(activity_id, observed_redis, target_available, action, reason, status)
		VALUES (?, ?, ?, ?, ?, 'PENDING')`,
		attempt.ActivityID, observed, attempt.TargetAvailable, attempt.Action, attempt.Reason)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (st *sqlReconcileAttemptStore) finish(ctx context.Context, id int64, status, resultReason string) error {
	res, err := st.db.ExecContext(ctx, `UPDATE seckill_reconcile_attempts
		SET status=?, result_reason=?, finished_at=NOW(3)
		WHERE id=? AND status='PENDING'`, status, resultReason, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("seckill reconcile attempt %d is no longer pending", id)
	}
	return nil
}

func (s *Service) attempts() reconcileAttemptStore {
	if s.attemptStore != nil {
		return s.attemptStore
	}
	return &sqlReconcileAttemptStore{db: s.db}
}

func releaseReconcileLock(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
	var released sql.NullInt64
	err := conn.QueryRowContext(ctx, "SELECT RELEASE_LOCK(?)", reconcileLockName).Scan(&released)
	return released, err
}

func (s *Service) doReleaseLock(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
	if s.releaseLock != nil {
		return s.releaseLock(ctx, conn)
	}
	return releaseReconcileLock(ctx, conn)
}

func (s *Service) doAcquireLock(ctx context.Context, conn *sql.Conn) (sql.NullInt64, error) {
	if s.acquireLock != nil {
		return s.acquireLock(ctx, conn)
	}
	var acquired sql.NullInt64
	err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 0)", reconcileLockName).Scan(&acquired)
	return acquired, err
}

func discardReconcileConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

const reconcileCASScript = `
local current = redis.call('GET', KEYS[1])
if current == false then
  return 0
end
if current ~= ARGV[1] then
  return 0
end
local ttl = redis.call('PTTL', KEYS[1])
if ttl <= 0 then
  return -1
end
redis.call('SET', KEYS[1], ARGV[2], 'KEEPTTL')
return 1
`

// RunReconciler is the opt-in S4 reconciliation loop. Without opt-in it only
// reports; with opt-in it may lower Redis>available (CAS) or rebuild a
// missing stock key (NX), always after a durable pending attempt row.
func (s *Service) RunReconciler(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.reconcileOnce(ctx)
		}
	}
}

// reconcileOnce runs one leader-locked round. A GET_LOCK query error is not a
// confirmed "not held" result, so that connection is discarded rather than
// returned to the pool.
func (s *Service) reconcileOnce(ctx context.Context) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		s.log.Warn("acquire seckill reconcile connection", "error", err)
		return
	}
	acquired, err := s.doAcquireLock(ctx, conn)
	if err != nil {
		s.log.Warn("acquire seckill reconcile lock", "error", err)
		discardReconcileConn(conn)
		_ = conn.Close()
		return
	}
	if !acquired.Valid || acquired.Int64 != 1 {
		_ = conn.Close()
		return
	}
	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		released, err := s.doReleaseLock(releaseCtx, conn)
		if err != nil || !released.Valid || released.Int64 != 1 {
			s.log.Warn("release seckill reconcile lock", "error", err, "released", released)
			discardReconcileConn(conn)
		}
		_ = conn.Close()
	}()

	rows, err := conn.QueryContext(ctx, `SELECT id FROM seckill_activities
		WHERE status IN ('READY','ACTIVE') ORDER BY id LIMIT 100`)
	if err != nil {
		s.log.Warn("query seckill reconciliation activities", "error", err)
		return
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		s.log.Warn("iterate seckill reconciliation activities", "error", err)
		return
	}
	_ = rows.Close()
	for _, id := range ids {
		s.reconcileActivity(ctx, id)
	}
}

func (s *Service) reconcileActivity(ctx context.Context, id int64) {
	stock, err := s.inventory.GetSeckillStock(ctx, &pb.GetSeckillStockRequest{ActivityId: id})
	if err != nil {
		s.log.Warn("reconcile seckill inventory", "activity_id", id, "error", err)
		return
	}
	// Fresh activity state: the scan can race pause/end/delete. Never repair a
	// non-READY/ACTIVE activity.
	a, err := s.getActivity(ctx, id, false)
	if err != nil || (a.status != statusReady && a.status != statusActive) {
		return
	}
	if stock.GetTotal() != stock.GetAvailable()+stock.GetHeld()+stock.GetSold() ||
		stock.GetTotal() < 0 || stock.GetAvailable() < 0 || stock.GetHeld() < 0 || stock.GetSold() < 0 {
		metrics.SeckillReconcileMismatch.WithLabelValues("invariant").Inc()
		s.log.Error("seckill bucket invariant violated", "activity_id", id,
			"total", stock.GetTotal(), "available", stock.GetAvailable(),
			"held", stock.GetHeld(), "sold", stock.GetSold(), "reason", "invariant")
		return
	}
	if s.cache == nil {
		return
	}
	_, stockKey := warmupKeys(id)
	raw, err := s.cache.Get(ctx, stockKey).Int64()
	if errors.Is(err, redis.Nil) {
		s.reportAndMaybeRebuildMissing(ctx, a, stock, stockKey)
		return
	}
	if err != nil {
		s.log.Warn("reconcile seckill redis stock", "activity_id", id, "error", err)
		return
	}
	switch {
	case raw == stock.GetAvailable():
		return
	case raw < stock.GetAvailable():
		metrics.SeckillReconcileMismatch.WithLabelValues("redis_db").Inc()
		s.log.Error("seckill redis/db stock mismatch", "activity_id", id,
			"observed", raw, "target", stock.GetAvailable(), "reason", reconcileReasonRedisLt)
		return
	default:
		metrics.SeckillReconcileMismatch.WithLabelValues("redis_db").Inc()
		s.log.Error("seckill redis/db stock mismatch", "activity_id", id,
			"observed", raw, "target", stock.GetAvailable(), "reason", reconcileReasonRedisGt)
		if !s.reconcileRepairEnabled {
			return
		}
		observed := raw
		attemptID, err := s.attempts().insertPending(ctx, reconcileAttempt{
			ActivityID: id, ObservedRedis: &observed, TargetAvailable: stock.GetAvailable(),
			Action: reconcileActionCASLower, Reason: reconcileReasonRedisGt,
		})
		if err != nil {
			s.log.Warn("insert seckill reconcile attempt", "activity_id", id, "error", err)
			return
		}
		pttl, pttlErr := s.cache.PTTL(ctx, stockKey).Result()
		switch {
		case pttlErr != nil:
			s.log.Error("seckill reconcile stock PTTL read failed", "activity_id", id,
				"error", pttlErr, "reason", reconcileResultRedisError)
			s.finishAttempt(ctx, attemptID, reconcileStatusFailed, reconcileResultRedisError)
			return
		case pttl == -2:
			s.log.Warn("seckill reconcile stock key disappeared before CAS", "activity_id", id,
				"reason", "key_disappeared")
			s.finishAttempt(ctx, attemptID, reconcileStatusAbandoned, reconcileResultCasRejected)
			return
		case pttl <= 0:
			s.log.Error("seckill reconcile stock PTTL invalid", "activity_id", id,
				"reason", reconcileResultTTLInvalid, "pttl", pttl)
			s.finishAttempt(ctx, attemptID, reconcileStatusFailed, reconcileResultTTLInvalid)
			return
		}
		result, evalErr := s.cache.Eval(ctx, reconcileCASScript, []string{stockKey},
			strconv.FormatInt(raw, 10), strconv.FormatInt(stock.GetAvailable(), 10)).Int64()
		if evalErr != nil {
			s.finishAttempt(ctx, attemptID, reconcileStatusFailed, reconcileResultRedisError)
			return
		}
		switch result {
		case 1:
			s.finishAttempt(ctx, attemptID, reconcileStatusSucceeded, reconcileResultCasApplied)
		case 0:
			s.finishAttempt(ctx, attemptID, reconcileStatusAbandoned, reconcileResultCasRejected)
		case -1:
			s.finishAttempt(ctx, attemptID, reconcileStatusFailed, reconcileResultTTLInvalid)
		default:
			s.finishAttempt(ctx, attemptID, reconcileStatusFailed, reconcileResultRedisError)
		}
	}
}

func (s *Service) reportAndMaybeRebuildMissing(ctx context.Context, a *activity, stock *pb.SeckillStock, stockKey string) {
	metrics.SeckillReconcileMismatch.WithLabelValues("redis_missing").Inc()
	s.log.Error("seckill redis stock key missing", "activity_id", a.id,
		"observed", nil, "target", stock.GetAvailable(), "reason", reconcileReasonMissingKey)
	if !s.reconcileRepairEnabled {
		return
	}
	attemptID, err := s.attempts().insertPending(ctx, reconcileAttempt{
		ActivityID: a.id, ObservedRedis: nil, TargetAvailable: stock.GetAvailable(),
		Action: reconcileActionCreateStock, Reason: reconcileReasonMissingKey,
	})
	if err != nil {
		s.log.Warn("insert seckill reconcile attempt", "activity_id", a.id, "error", err)
		return
	}
	ttl := warmupTTLFor(a.endAt, s.now())
	created, err := s.cache.SetNX(ctx, stockKey, stock.GetAvailable(), ttl).Result()
	if err != nil {
		s.finishAttempt(ctx, attemptID, reconcileStatusFailed, reconcileResultRedisError)
		return
	}
	if created {
		s.finishAttempt(ctx, attemptID, reconcileStatusSucceeded, reconcileResultNxCreated)
	} else {
		s.finishAttempt(ctx, attemptID, reconcileStatusAbandoned, reconcileResultNxExists)
	}
}

func (s *Service) finishAttempt(ctx context.Context, attemptID int64, status, resultReason string) {
	if err := s.attempts().finish(ctx, attemptID, status, resultReason); err != nil {
		s.log.Warn("finish seckill reconcile attempt", "attempt_id", attemptID,
			"status", status, "result_reason", resultReason, "error", err)
	}
}
