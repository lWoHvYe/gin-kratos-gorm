-- ADR-0033: AfterSales accepts the REPLAY task command.
ALTER TABLE refund_ops_task_commands DROP CHECK chk_task_action;
ALTER TABLE refund_ops_task_commands ADD CONSTRAINT chk_task_action
  CHECK (action IN ('REARM','ABANDON','REPLAY'));
