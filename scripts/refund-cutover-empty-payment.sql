-- REFUND-IMPLEMENT-01 no-history cutover: Payment DB only.
-- Run after REFUND_ORCHESTRATOR_ENABLED=true and old callers drained.
TRUNCATE TABLE refunds;
