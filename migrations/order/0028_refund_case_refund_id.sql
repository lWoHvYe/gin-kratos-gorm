-- REFUND-API-01: upgrade-safe refund_id binding. 0027 is immutable; this file
-- works for both the old 0027 (with column/index) and the restored 0027.
SET @has_col := (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'refund_cases' AND column_name = 'refund_id');
SET @sql := IF(@has_col = 0,
  'ALTER TABLE refund_cases ADD COLUMN refund_id VARCHAR(128) NOT NULL DEFAULT '''' AFTER case_id',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

UPDATE refund_cases SET refund_id = case_id WHERE refund_id = '';

SET @has_idx := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema = DATABASE() AND table_name = 'refund_cases' AND index_name = 'uk_refund_case_refund_id');
SET @sql := IF(@has_idx = 0,
  'ALTER TABLE refund_cases ADD UNIQUE KEY uk_refund_case_refund_id (refund_id)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
