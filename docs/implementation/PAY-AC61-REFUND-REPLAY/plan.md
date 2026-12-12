# PAY-AC61-REFUND-REPLAY plan（AC-61 refund task replay，R3）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC61-REFUND-REPLAY` |
| 级别 | 契约 + 实现（RefundOps action + AfterSales task reset） |
| 风险层 | R3 高风险（退款任务状态机 + 权限 + 跨服务） |
| Spec | SPEC-0002 AC-61 第 2 条（refund_id/after_sale_no/batch_id 人工重放） |
| ADR | [ADR-0033](../../adr/0033-refund-task-manual-replay.md) accepted（人类 2026-12-12 A′） |
| base | `1439d87` |
| deadline | 2026-12-31 |
| outcome | 运营可按 `refund_id/after_sale_no` 对 AfterSales `FAILED_PERMANENT` 退款任务发起一次受控 REPLAY；AfterSales 复位 PENDING、attempts=0；Order 授权/审计；不自动重试/不重复退款 |

## done_when

1. RefundOps `REPLAY` action：Request/Approve/Execute 授权三角；action allowlist；operator/authorizer/reason/ticket/evidence；REFUND_OPS_TOKEN。
2. AfterSales `ApplyCommand` 支持 `REPLAY`：仅普通 task（非 TCC/legacy/batch-only）且 FAILED_PERMANENT + `amount_state=RELEASED` → PENDING；attempts=0、lease 清空、回补 `consumed_cent`/`amount_state=CONSUMED`；op_id 幂等；其他状态/人工 abandon/active lease/已成功退款 → 409。
3. Order execute 只签发 REPLAY 命令，不改 admission/commitment；`refund-ops` CLI 支持 `--action REPLAY`；审计/结构化日志。
4. 测试：REPLAY 成功、FAILED_PERMANENT 之外 409、重复 op_id、并发、已成功退款、REARM 仍拒绝 FAILED_PERMANENT；`-race`；A-Preflight。
5. docs/ops + AC-61 check refs；AC-61 仍 `有引用`（TCC/historical payment_no、capture-time、AC-72 入口另列）。

## 非目标

- 不改 REARM/ABANDON/RELEASE 语义；不做 TCC batch replay；不改 Payment/Order admission。
- 新增 CHECK migration（Order 0030、AfterSales 0017）；`batch_id` 仅证据，AC-61 batch_id 入口仍 residual。
- `REFUND_ORCHESTRATOR_ENABLED=true` 时 REPLAY 409（本批只支持关闭时）。
- 不做 Admin UI；`refund-ops` CLI 为入口。

## baseline_impact / stop_conditions / AC→check

- baseline：AC-62/69/71 的 RefundOps 动作不变；REARM 对 FAILED_PERMANENT 仍 409。
- AC-61→check：`refund_ops_command_test` REPLAY、AfterSales `refund_ops_commands_test`；`refund-ops` CLI e2e。
- stop：orchestrator 开启、Order case 需要重驱、或会影响 AC-62 释放；TCC batch replay 需要新语义 → 回 ADR/人类。

## blockers

- ADR-0033 人类批准；契约 B 通过。
- 需确认 Order refund case `FAILED_PERMANENT` 后的允许路径。
