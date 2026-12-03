-- REFUND-API-01: add refund_id binding to refund_cases without mutating the
-- already-applied 0027 migration. Backfill existing rows, then enforce unique.
ALTER TABLE refund_cases ADD COLUMN refund_id VARCHAR(128) NOT NULL DEFAULT '' AFTER case_id;
UPDATE refund_cases SET refund_id = case_id WHERE refund_id = '';
ALTER TABLE refund_cases ADD UNIQUE KEY uk_refund_case_refund_id (refund_id);
