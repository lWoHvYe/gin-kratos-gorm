-- SPEC-0016: unified refund case ledger. Order is the only writer.
CREATE TABLE IF NOT EXISTS refund_cases (
  case_id VARCHAR(160) NOT NULL,
  refund_id VARCHAR(128) NOT NULL DEFAULT '',
  parent_case_id VARCHAR(160) NOT NULL DEFAULT '',
  kind VARCHAR(32) NOT NULL,
  order_no VARCHAR(64) NOT NULL,
  source VARCHAR(32) NOT NULL,
  amount_cent BIGINT NOT NULL,
  state VARCHAR(24) NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  admission_result VARCHAR(24) NOT NULL DEFAULT 'NONE',
  commitment_state VARCHAR(16) NOT NULL DEFAULT 'NONE',
  payment_no VARCHAR(128) NOT NULL DEFAULT '',
  command_id VARCHAR(128) NOT NULL DEFAULT '',
  attempts INT NOT NULL DEFAULT 0,
  last_error VARCHAR(1024) NOT NULL DEFAULT '',
  authorization_id VARCHAR(64) NOT NULL DEFAULT '',
  reason_code VARCHAR(64) NOT NULL DEFAULT '',
  evidence_ref VARCHAR(256) NOT NULL DEFAULT '',
  ticket VARCHAR(128) NOT NULL DEFAULT '',
  owner_approval_ref VARCHAR(128) NOT NULL DEFAULT '',
  expires_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (case_id),
  UNIQUE KEY uk_refund_case_refund_id (refund_id),
  KEY idx_refund_cases_parent (parent_case_id),
  KEY idx_refund_cases_order (order_no),
  KEY idx_refund_cases_state (state),
  CONSTRAINT chk_refund_case_amount CHECK (amount_cent >= 0),
  CONSTRAINT chk_refund_case_kind CHECK (kind IN ('AFTERSALE','TCC_BATCH','TCC_GROUP','LEGACY','PAYMENT_CORRECTION','ZERO','SHORTAGE')),
  CONSTRAINT chk_refund_case_state CHECK (state IN ('REQUESTED','REVIEW_REQUIRED','PENDING_ADMISSION','ADMITTED','EXECUTING','SUCCEEDED','FAILED_PERMANENT','CANCELLED','DONE_ZERO','UNKNOWN','OPEN','DONE','PARTIAL','FAILED')),
  CONSTRAINT chk_refund_case_admission CHECK (admission_result IN ('NONE','PRE','POST','REVIEW_REQUIRED')),
  CONSTRAINT chk_refund_case_commitment CHECK (commitment_state IN ('NONE','RESERVED','RELEASED','SETTLED'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_items (
  item_id VARCHAR(160) NOT NULL,
  case_id VARCHAR(160) NOT NULL,
  refund_id VARCHAR(128) NOT NULL,
  group_no VARCHAR(64) NOT NULL DEFAULT '',
  amount_cent BIGINT NOT NULL,
  state VARCHAR(16) NOT NULL DEFAULT 'PLANNED',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (item_id),
  UNIQUE KEY uk_refund_item (case_id, refund_id),
  CONSTRAINT chk_refund_item_amount CHECK (amount_cent >= 0),
  CONSTRAINT chk_refund_item_state CHECK (state IN ('PLANNED','SUCCEEDED','FAILED'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_allocations (
  case_id VARCHAR(160) NOT NULL,
  payment_no VARCHAR(128) NOT NULL,
  amount_cent BIGINT NOT NULL,
  state VARCHAR(16) NOT NULL DEFAULT 'PLANNED',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (case_id, payment_no),
  CONSTRAINT chk_refund_alloc_amount CHECK (amount_cent > 0),
  CONSTRAINT chk_refund_alloc_state CHECK (state IN ('PLANNED','EXECUTING','SUCCEEDED','FAILED'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_review_commands (
  command_id VARCHAR(64) NOT NULL,
  case_id VARCHAR(160) NOT NULL,
  action VARCHAR(16) NOT NULL,
  amount_cent BIGINT NOT NULL DEFAULT 0,
  state VARCHAR(24) NOT NULL,
  operator_id BIGINT NOT NULL,
  authorizer_id BIGINT NOT NULL DEFAULT 0,
  reviewer_id BIGINT NOT NULL DEFAULT 0,
  ticket VARCHAR(128) NOT NULL,
  owner_approval_ref VARCHAR(128) NOT NULL DEFAULT '',
  evidence_ref VARCHAR(256) NOT NULL DEFAULT '',
  reason_code VARCHAR(64) NOT NULL DEFAULT '',
  authorized_at DATETIME(3) NULL,
  reviewed_at DATETIME(3) NULL,
  expires_at DATETIME(3) NULL,
  used_at DATETIME(3) NULL,
  version BIGINT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (command_id),
  KEY idx_refund_cmd_case (case_id),
  CONSTRAINT chk_refund_cmd_action CHECK (action IN ('CLAIM','REARM','ABANDON','RELEASE','RETRY')),
  CONSTRAINT chk_refund_cmd_state CHECK (state IN ('DRAFT','APPROVED','SECOND_APPROVED','EXECUTING','EXECUTED','REVOKED','EXPIRED','UNKNOWN'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS refund_case_claims (
  case_id VARCHAR(160) NOT NULL,
  owner_id BIGINT NOT NULL,
  ticket VARCHAR(128) NOT NULL,
  claimed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  version BIGINT NOT NULL DEFAULT 1,
  PRIMARY KEY (case_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
