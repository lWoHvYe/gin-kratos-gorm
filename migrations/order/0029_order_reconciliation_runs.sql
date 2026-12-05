-- ADR-0005 §11.2: daily reconciliation run ledger for the order-side equations.
-- Diffs live in order_reconciliation_diffs (0014); this table makes a run
-- idempotent per business date and records the scanned/diff counts.
CREATE TABLE IF NOT EXISTS order_reconciliation_runs (
  id BIGINT NOT NULL AUTO_INCREMENT,
  service VARCHAR(32) NOT NULL,
  run_date DATE NOT NULL,
  checked BIGINT NOT NULL DEFAULT 0,
  diffs BIGINT NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_order_reconciliation_run (service, run_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
