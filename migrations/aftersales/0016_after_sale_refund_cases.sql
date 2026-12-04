-- REFUND-IMPLEMENT-01: pending breakdown for the async unified refund case.
-- Rows are written by the AfterSales worker before it waits for
-- shop.refund.case_updated.v1; the completion consumer applies them atomically.
CREATE TABLE IF NOT EXISTS after_sale_refund_cases (
  after_sale_no VARCHAR(64) NOT NULL,
  case_id VARCHAR(160) NOT NULL,
  state VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  refund_cent BIGINT NOT NULL,
  goods_cent BIGINT NOT NULL,
  freight_cent BIGINT NOT NULL,
  rule_id VARCHAR(64) NOT NULL DEFAULT '',
  refunds_json JSON NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (after_sale_no),
  KEY idx_refund_case_pending (state, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
