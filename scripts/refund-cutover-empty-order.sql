-- REFUND-IMPLEMENT-01 no-history cutover: Order DB only.
-- Run after REFUND_ORCHESTRATOR_ENABLED=true and old callers drained.
TRUNCATE TABLE refund_applications;
TRUNCATE TABLE refund_batches;
