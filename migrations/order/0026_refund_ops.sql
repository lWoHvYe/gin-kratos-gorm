-- AC-62/69/71: controlled refund-ops tool authorization, approvals, actions
-- and review claims. Append-only audit; only authorization state/timestamps
-- and version may be updated.
CREATE TABLE IF NOT EXISTS refund_ops_authorizations (
  authorization_id VARCHAR(64) NOT NULL,
  op_id VARCHAR(64) NOT NULL,
  action VARCHAR(16) NOT NULL,
  refund_id VARCHAR(128) NOT NULL,
  order_no VARCHAR(64) NOT NULL,
  group_no VARCHAR(64) NOT NULL DEFAULT '',
  after_sale_no VARCHAR(64) NOT NULL DEFAULT '',
  batch_id VARCHAR(64) NOT NULL DEFAULT '',
  amount_cent BIGINT NOT NULL,
  state VARCHAR(16) NOT NULL,
  operator_id BIGINT NOT NULL,
  reason_code VARCHAR(64) NOT NULL,
  evidence_ref VARCHAR(256) NOT NULL,
  ticket VARCHAR(128) NOT NULL,
  owner_approval_ref VARCHAR(128) NOT NULL DEFAULT '',
  authorized_at DATETIME(3) NULL,
  reviewed_at DATETIME(3) NULL,
  expires_at DATETIME(3) NOT NULL,
  revoked_at DATETIME(3) NULL,
  used_at DATETIME(3) NULL,
  version BIGINT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (authorization_id),
  UNIQUE KEY uk_refund_ops_op (op_id),
  KEY idx_refund_ops_refund (refund_id),
  CONSTRAINT chk_ops_amount CHECK (amount_cent > 0),
  CONSTRAINT chk_ops_action CHECK (action IN ('CLAIM','REARM','ABANDON','RELEASE')),
  CONSTRAINT chk_ops_state CHECK (state IN ('DRAFT','APPROVED','SECOND_APPROVED','EXECUTING','EXECUTED','REVOKED','EXPIRED','UNKNOWN')),
  CONSTRAINT chk_ops_ticket CHECK (ticket LIKE 'RVW:%'),
  CONSTRAINT chk_ops_abandon_owner CHECK (action <> 'ABANDON' OR owner_approval_ref <> ''),
  CONSTRAINT chk_ops_expiry CHECK (expires_at > created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_ops_approvals (
  id BIGINT NOT NULL AUTO_INCREMENT,
  authorization_id VARCHAR(64) NOT NULL,
  role VARCHAR(16) NOT NULL,
  user_id BIGINT NOT NULL,
  token_id VARCHAR(64) NOT NULL,
  approved_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_ops_approval (authorization_id, role),
  CONSTRAINT chk_ops_role CHECK (role IN ('authorizer','reviewer'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_ops_actions (
  id BIGINT NOT NULL AUTO_INCREMENT,
  op_id VARCHAR(64) NOT NULL,
  authorization_id VARCHAR(64) NOT NULL,
  action VARCHAR(16) NOT NULL,
  branch VARCHAR(32) NOT NULL,
  refund_id VARCHAR(128) NOT NULL,
  before_version BIGINT NOT NULL,
  after_version BIGINT NOT NULL,
  before_state VARCHAR(32) NOT NULL,
  after_state VARCHAR(32) NOT NULL,
  operator_id BIGINT NOT NULL,
  result VARCHAR(16) NOT NULL,
  detail VARCHAR(1024) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_ops_action_branch (op_id, branch),
  CONSTRAINT chk_ops_branch CHECK (branch IN ('ENQUEUE','ORDER_APPLY','AFTERSALES_APPLY','AFTERSALES_APPLY_RETRY','RELEASE','RETRY')),
  CONSTRAINT chk_ops_result CHECK (result IN ('OK','UNKNOWN','REJECTED','SKIPPED'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ADR-0015 §11.2: durable command queue for REARM/ABANDON. Execute only
-- enqueues (PENDING); the Order refund-ops worker claims with a 30s lease,
-- applies the Order-side CAS first (ORDER_APPLY), then calls the AfterSales
-- ApplyCommand. Rows are never deleted (W5).
CREATE TABLE IF NOT EXISTS refund_ops_commands (
  op_id VARCHAR(64) NOT NULL,
  authorization_id VARCHAR(64) NOT NULL,
  action VARCHAR(16) NOT NULL,
  payload JSON NOT NULL,
  status VARCHAR(16) NOT NULL,
  attempts INT NOT NULL DEFAULT 0,
  next_at DATETIME(3) NOT NULL,
  lease_owner VARCHAR(64) NOT NULL DEFAULT '',
  lease_until DATETIME(3) NULL,
  last_error VARCHAR(1024) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (op_id),
  KEY idx_cmd_claim (status, next_at),
  CONSTRAINT chk_cmd_action CHECK (action IN ('REARM','ABANDON')),
  CONSTRAINT chk_cmd_status CHECK (status IN ('PENDING','PROCESSING','DONE','FAILED'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_review_claims (
  refund_id VARCHAR(128) NOT NULL,
  owner_id BIGINT NOT NULL,
  ticket VARCHAR(128) NOT NULL,
  claimed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  version BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (refund_id),
  CONSTRAINT chk_claim_ticket CHECK (ticket LIKE 'RVW:%')
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
