-- AC-69/71: idempotency ledger for refund-ops task commands. The task row stays
-- owned by AfterSales; Order never writes it directly.
CREATE TABLE IF NOT EXISTS refund_ops_task_commands (
  op_id VARCHAR(64) NOT NULL,
  refund_id VARCHAR(128) NOT NULL,
  action VARCHAR(16) NOT NULL,
  branch VARCHAR(16) NOT NULL,
  applied_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (op_id, branch),
  KEY idx_refund_ops_command_refund (refund_id),
  CONSTRAINT chk_task_action CHECK (action IN ('REARM','ABANDON')),
  CONSTRAINT chk_task_branch CHECK (branch IN ('PREPARE','COMMIT'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
