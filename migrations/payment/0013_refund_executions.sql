-- SPEC-0016: Payment refund executor facts. Payment owns execution only; the
-- refund case lifecycle stays in Order.
CREATE TABLE IF NOT EXISTS payment_refund_executions (
  execution_id VARCHAR(64) NOT NULL,
  case_id VARCHAR(160) NOT NULL,
  command_id VARCHAR(128) NOT NULL,
  state VARCHAR(24) NOT NULL,
  attempts INT NOT NULL DEFAULT 0,
  last_error VARCHAR(1024) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (execution_id),
  UNIQUE KEY uk_refund_exec_case_command (case_id, command_id),
  CONSTRAINT chk_refund_exec_state CHECK (state IN ('PENDING','SUCCEEDED','FAILED_PERMANENT','UNKNOWN'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS payment_refunds (
  refund_no VARCHAR(64) NOT NULL,
  case_id VARCHAR(160) NOT NULL,
  command_id VARCHAR(128) NOT NULL,
  payment_no VARCHAR(128) NOT NULL,
  amount_cent BIGINT NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (refund_no),
  UNIQUE KEY uk_payment_refund_case_payment (case_id, payment_no),
  KEY idx_payment_refund_case (case_id),
  CONSTRAINT chk_payment_refund_amount CHECK (amount_cent > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
