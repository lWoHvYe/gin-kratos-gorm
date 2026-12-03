# REFUND-IMPLEMENT-01 plan（R3；统一退款实现 batch）

| 项 | 值 |
|---|---|
| change_id | `REFUND-IMPLEMENT-01` |
| 级别 / 风险层 | 实现变更 / **R3** |
| base | `8248723`（GOV-V7-01 安装后） |
| Spec/ADR | SPEC-0016 + ADR-0026/0028；SPEC-0013/0015 |
| 目标 | AfterSales/TCC/legacy 切到统一 RefundCase；停旧 Payment 直退；端到端可切换 |

## Author Check

### Model

| 对象 | 状态/字段 | 所有者 | 迁移 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|---|
| refund_cases | REQUESTED/REVIEW/PENDING/ADMITTED/EXECUTING/SUCCEEDED/FAILED/CANCELLED/DONE_ZERO/UNKNOWN | Order | 0027/0028 | Submit/Admission/Rearm/Abandon/Execute/Executed | version CAS；终态不可重开 | Order | F1-F6,F9-F14 |
| refund_items | PLANNED/SUCCEEDED/FAILED | Order | 0027 | Submit/Execute | sum=case amount | Order | F7,F9 |
| refund_allocations | PLANNED/EXECUTING/SUCCEEDED/FAILED | Order | 0027 | planner/Execute | sum=case amount；Payment 只执行 | Order | F7,F8 |
| refund_review_commands | DRAFT/APPROVED/SECOND/EXECUTED/REVOKED/EXPIRED/UNKNOWN | Order | 0027 | Create/Approve/Second/Execute | 两阶段；used_at CAS | Order | F18 |
| refund_case_claims | owner/ticket/version | Order | 0027 | Claim | 认领 | Order | F18 |
| payment_refund_executions | PENDING/SUCCEEDED/FAILED/UNKNOWN | Payment | 0013 | refund.execute | 同 case+command 唯一 | Payment | F10-F11 |
| payment_refunds | execution facts | Payment | 0013 | ExecuteRefundCase | 成功才写 | Payment | F10 |
| after_sale_refund_tasks | PENDING/PROCESSING/DONE/FAILED | AfterSales | 既有 | case_updated | 镜像 | AfterSales | F2 |
| refund_batches/applications | 旧账本，迁移后只读 | Order | 旧 | cutover/backfill | 不双写 | Order | F20 |
| outbox | refund.execute/executed/case_updated | Order/Payment | 既有 | 命令/结果 | 至少一次 | 写入方 | F21 |

### Contradictions

1. **旧 Payment 直退 vs 单写者**：AfterSales `RefundOrder`、TCC `RefundBatch`、legacy `Refund`、Payment `refundNonEffective`/consumer 仍可写；必须同 batch 退役。
2. **AfterSales 同步完成 vs 异步 case**：worker 现在同 tx 标 REFUNDED；新路径必须等 `refund.case_updated`，否则卡 REFUNDING/双退。
3. **TCC 逐组部分成功 vs all-or-none**：父+子 case；父级门禁全部子 ADMITTED 后才允许执行；子内 allocations all-or-none。
4. **零元/正金额缺货**：仅 amount=0 DONE_ZERO；正金额走执行。
5. **legacy 未解析**：payment_no 为空不得执行；Resolve 后 AutoAdmit。
6. **事件权威**：`refund.case_updated` 驱动发起方镜像；`payment.refunded` 只做资金投影。
7. **旧 consumer**：`RunRefundConsumer` 与 `order.refund_requested` 直退必须退役。
8. **迁移**：0027 已应用不可改；0028 ALTER 已存在；不得再原地改。

### Citations

- AfterSales 直退：`internal/services/aftersales/workers.go:615`、`internal/services/aftersales/responsibility.go:173`
- TCC 直退：`internal/services/order/tcc_payment.go:314`
- legacy 直退：`internal/services/order/legacy_resolution.go:308`、`internal/services/order/legacy_resolution_worker.go:387`
- Payment 直退/consumer：`internal/services/payment/service.go:360`（Refund）、`:603`（RefundOrder）、`internal/services/payment/refund_batch.go:99`、`internal/services/payment/consumer.go:54`、`:146`、`internal/services/payment/settlement.go:228`、`internal/services/payment/tcc.go:45`
- 旧账本：`migrations/order/0017_refund_batch_ledger.sql:14`（refund_batches）、`:45`（refund_applications）
- 新 Order：`internal/services/order/refund_case.go`、`refund_case_repo.go`、`refund_case_executor.go`、`refund_case_worker.go`、`refund_case_service.go`、`refund_review.go`
- 新 Payment：`internal/services/payment/refund_executor.go`、`refund_execute_consumer.go`、`migrations/payment/0013_refund_executions.sql`
- 事件：`internal/platform/events/events.go`（RefundCaseEvent）、`registry.go`

### Migration

- 新增：`migrations/order/0027_refund_cases.sql`、`0028_refund_case_refund_id.sql`、`migrations/payment/0013_refund_executions.sql`；编号唯一（0027/0028/0013 对照目录）。
- 已应用 migration 0 修改；0028 为 upgrade-safe ALTER/backfill。
- 回滚：forward-only；停 worker/consumer、代码回退、数据保留/人工回填；无 down migration。

### Old Paths

| 旧路径 | 调用方 | 退役动作 | flag/回退 |
|---|---|---|---|
| Payment.RefundOrder | AfterSales workers/responsibility | SubmitCase→Admit→等 case_updated；不再调 | `REFUND_ORCHESTRATOR_ENABLED` |
| Payment.RefundBatch | Order TCC | CreateTCCBatch→组子；不再调 | 同上 |
| Payment.Refund | Order legacy/consumer/settlement | LEGACY case/Resolve/correction；不再直退 | 同上 |
| RunRefundConsumer | Payment | cutover 后停订阅 | 同上 |
| refundNonEffective | Payment settlement/tcc | 只发 fact，Order 建 correction | 同上 |
| 旧表写 | Order | 只读/回填 | 回填脚本 |

### E2E

- 命令（实现后）：
  - `go test -p 1 ./internal/services/order ./internal/services/payment ./internal/services/aftersales -run 'Refund|AC41|AC44|AC47' -count=1`
  - `make test-integration`（MySQL+NATS）
  - 手工：AfterSales 退款 → case ADMITTED → executor → Payment → case SUCCEEDED → AfterSales REFUNDED；TCC 父+子；legacy resolve。
- 预期：旧直退调用为 0（flag on）；case 终态与 Payment facts 对平；无重复退款。

### Author Sign-off

- 作者：lead；日期：待实现/证据完成后填写。
- 未覆盖：见 SPEC-0016 AC-F1..F31；未完成前不送代码 B。

## 允许/禁止

- 允许：`migrations/order/0027/0028`、`migrations/payment/0013`、Order/Payment/AfterSales refund 相关、proto/events、cmd wiring、tests。
- 禁止：改已应用 migration；保留旧直退（cutover 后）；双写；自动补偿；改 AC 状态/Release。

## 停止条件

- 旧 in-flight 无法 drain/映射；TCC 门禁无法满足 AC-65；Payment 单 tx 无法覆盖 allocations；E2E 未通过；fact blocker 未清。
