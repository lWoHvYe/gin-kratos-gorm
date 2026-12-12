-- ADR-0033: RefundOps REPLAY action for automatic FAILED_PERMANENT refund tasks.
ALTER TABLE refund_ops_authorizations DROP CHECK chk_ops_action;
ALTER TABLE refund_ops_authorizations ADD CONSTRAINT chk_ops_action
  CHECK (action IN ('CLAIM','REARM','ABANDON','RELEASE','REPLAY'));
ALTER TABLE refund_ops_commands DROP CHECK chk_cmd_action;
ALTER TABLE refund_ops_commands ADD CONSTRAINT chk_cmd_action
  CHECK (action IN ('REARM','ABANDON','REPLAY'));
