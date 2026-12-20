-- Seckill-owned durable audit of reconciler repair attempts. Additive table;
-- old code ignores it. No backfill, no down migration (ADR-0044).
CREATE TABLE IF NOT EXISTS seckill_reconcile_attempts (
  id BIGINT NOT NULL AUTO_INCREMENT,
  activity_id BIGINT NOT NULL,
  observed_redis BIGINT NULL,
  target_available BIGINT NOT NULL,
  action VARCHAR(16) NOT NULL,
  reason VARCHAR(32) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  result_reason VARCHAR(64) NOT NULL DEFAULT '',
  started_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  finished_at DATETIME(3) NULL,
  PRIMARY KEY (id),
  KEY idx_seckill_reconcile_attempt_activity (activity_id, started_at),
  KEY idx_seckill_reconcile_attempt_status (status, started_at),
  CONSTRAINT chk_seckill_reconcile_attempt_status CHECK (status IN ('PENDING','SUCCEEDED','ABANDONED','FAILED')),
  CONSTRAINT chk_seckill_reconcile_attempt_action CHECK (action IN ('CAS_LOWER','CREATE_STOCK')),
  CONSTRAINT chk_seckill_reconcile_attempt_target CHECK (target_available >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
