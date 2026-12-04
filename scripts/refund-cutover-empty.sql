-- REFUND-IMPLEMENT-01 cutover with NO historical data (human 2026-12-04).
-- Run only after REFUND_ORCHESTRATOR_ENABLED=true and old callers are drained.
-- Old tables are non-authoritative; empty them so no stale row can be read.
TRUNCATE TABLE refund_applications;
TRUNCATE TABLE refund_batches;
TRUNCATE TABLE refunds;
