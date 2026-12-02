# Refund Orchestrator — 单一写者的退款领域契约

| 项 | 值 |
|---|---|
| status | **Proposed（Spec-first 重设计；待契约 B + 人类批准）** |
| owner | lead |
| version/base | v0.1 / design base `08b8c05`（代码后续重新生成） |
| ADR | ADR-0026（Order 单一写者 + Payment 幂等执行器） |
| scope | Order 的 RefundOperation/Allocation/Review/Ops 命令；Payment 的 Refund Executor；跨服务命令/事件/失败恢复 |
| supersedes | ADR-0015/0025、SPEC-0012、0013–0015 的 refund/settlement 部分（批准后） |
| non-goals | 不重写 Payment intent/callback 基础（后续模块 Spec）；不设计真实渠道 SDK；不改 SPEC-0002 的准入/履约不变量，只重新映射退款执行 |

## 1. 核心链路覆盖（不得遗漏）

1. 提交退款申请（AfterSales/TCC/legacy/OPS）→ Order 幂等创建 `refund_operation`。
2. 准入：Order 写 admission（PRE/POST/REVIEW_REQUIRED）；REVIEW 不执行退款。
3. 复核：队列/认领/re-arm/abandon；两阶段授权 + 审计；不自动执行。
4. 执行：Order CAS `ADMITTED→EXECUTING`，写 outbox `refund.execute`（含 allocations）。
5. Payment Executor：按 `command_id` 幂等，在一个 Payment tx 内执行全部 allocations（多 payment all-or-none），写 execution/refund facts/outbox。
6. 回写：Order 消费 `refund.executed`，CAS `EXECUTING→SUCCEEDED/FAILED_PERMANENT`。
7. 释放：AC-62 授权只释放 commitment，不触发退款；已 SUCCEEDED 拒绝。
8. 恢复：RETRYABLE 重试同 command；TERMINAL 进人工；UNKNOWN 用 command_id 查询/对账，不自动补偿。

## 2. 领域模型

### 2.1 RefundOperation（Order 所有）

| 字段 | 说明 |
|---|---|
| `refund_id` | 业务退款标识（after_sale_no/tcc/legacy），唯一 |
| `order_no/group_no` | 归属 |
| `source` | AFTERSALES/TCC/LEGACY/OPS |
| `amount_cent` | 申请金额，>0；零元走 AC-67 短路，不进本聚合 |
| `state` | 见 §3 |
| `version` | CAS |
| `admission_result` | PRE/POST/REVIEW_REQUIRED/NONE |
| `payment_no` | 生效支付（可空，历史解析） |
| `command_id` | 当前执行命令；重试不变 |
| `attempts/last_error` | 重试/告警 |
| `authorization_id/operator/authorizer/reviewer/ticket/owner_approval_ref/expires_at` | OPS 授权 |
| `created_at/updated_at` | 审计 |

### 2.2 RefundAllocation（Order 所有）

`(refund_id, payment_no)` 唯一；`amount_cent`；`state`（PLANNED/EXECUTING/SUCCEEDED/FAILED）；所有 allocation 之和必须等于 operation amount；执行前一次性写入。

### 2.3 Payment RefundExecution（Payment 所有）

`(payment_no, command_id)` 唯一；`state` PENDING/SUCCEEDED/FAILED_PERMANENT/UNKNOWN；`attempts/last_error`；成功后写 `payment_refunds`（execution fact）+ `payment.refunded` outbox。**不拥有** refund_operation 生命周期。

## 3. 状态机（Order RefundOperation）

```
REQUESTED
  -> REVIEW_REQUIRED | PENDING_ADMISSION | CANCELLED
REVIEW_REQUIRED
  -> PENDING_ADMISSION   (re-arm, 有 S6/授权, 未 abandon)
  -> FAILED_PERMANENT    (abandon, 有 owner_approval)
PENDING_ADMISSION
  -> REVIEW_REQUIRED | ADMITTED | FAILED_PERMANENT
ADMITTED
  -> EXECUTING | CANCELLED
EXECUTING
  -> SUCCEEDED | FAILED_PERMANENT | UNKNOWN
UNKNOWN
  -> EXECUTING (同 command_id 重试/对账) | SUCCEEDED | FAILED_PERMANENT
FAILED_PERMANENT
  -> (AC-62 只释放 commitment，状态不变；重试必须新 refund_id)
SUCCEEDED
  -> 终态（不可重开）
CANCELLED
  -> 终态（可 AC-62 释放）
```

- 所有迁移经 Order 命令 + `version` CAS；0 行读回并拒绝。
- `EXECUTING` 后 re-arm/abandon 拒绝；`SUCCEEDED` 后 release 拒绝。
- `REVIEW_REQUIRED` 不写 Payment、不退款、不释放、不关组。

## 4. 命令/事件

| 命令 | 发起 | 后置 |
|---|---|---|
| `SubmitRefund` | AfterSales/TCC/legacy | 创建 REQUESTED，幂等 by refund_id |
| `AdmissionResult` | Order admission | PENDING_ADMISSION/REVIEW_REQUIRED/ADMITTED |
| `RearmReview` | OPS | REVIEW_REQUIRED→PENDING_ADMISSION，CAS |
| `AbandonReview` | OPS | REVIEW_REQUIRED→FAILED_PERMANENT，CAS，0 Payment |
| `ExecuteRefund` | Order worker | ADMITTED→EXECUTING，写 allocations/outbox |
| `RefundExecuted` | Payment | EXECUTING→SUCCEEDED/FAILED_PERMANENT |
| `ReleaseCommitment` | OPS | 只改 commitment RESERVED→RELEASED，CAS |
| `ReconcileExecution` | worker/OPS | UNKNOWN→SUCCEEDED/FAILED_PERMANENT/EXECUTING |

- 事件：`refund.execute`、`refund.executed`、`refund.review_required`、`refund.failed`；outbox 至少一次，消费幂等。
- 禁止 Payment 自行创建/推进 refund_operation；禁止 AfterSales 直接调 Payment.Refund 决定生命周期。

## 5. 失败/fallback 策略（统一）

| 类别 | 判定 | 动作 | ack |
|---|---|---|---|
| RETRYABLE | 网络/超时/5xx/锁冲突 | 同 command_id 有界退避重试；不改终态 | 不 ack，直到成功/终态 |
| TERMINAL | 校验失败/余额不足/不可退/终态冲突 | `FAILED_PERMANENT` + 告警 + 人工队列 | 持久化后 ack |
| UNKNOWN | 执行结果不可判定 | `UNKNOWN` + `ReconcileExecution`；按 command_id 查询 Payment | 持久化后 ack |
| REVIEW | 准入不可判 | `REVIEW_REQUIRED` + 队列；不执行 | n/a |

- **不自动补偿、不回滚已提交的 Payment 退款**；失败处理只有“重试/终态/人工新 refund_id”。
- `refund.executed` 丢失时，Order 用 `command_id` 查 Payment execution；查到 SUCCEEDED 则补 SUCCEEDED；查不到且 Payment 可重试则重发同 command；仍不可判定则 UNKNOWN。
- 任何路径不得把临时错误 ack；不得把 UNKNOWN 当成功。

## 6. 授权/ops

- `RearmReview/AbandonReview/ReleaseCommitment` 必须两阶段审批：operator 提交、authorizer 批准、金额 ≥100000 reviewer 第二复核；`ticket=RVW:<refund_id>`、`owner_approval_ref`（abandon）、≤24h 过期。
- 执行时 `used_at` CAS；replay 返回首次结果；越权/过期/金额不符 → 拒绝零变更。
- re-arm 需要精确 `order_no+group_no` 的 S6 运单取消证据；SHIPPED/RECEIVED 走 POST（D6）。
- release 只按 AC-62 两类触发；只改 commitment，不改 permit/组/admission，不调 Payment。

## 7. 幂等/并发

- `SubmitRefund` by refund_id；`ExecuteRefund` command_id 不变；Payment `(payment_no,command_id)` 唯一；`payment_refunds` 由 execution 唯一生成。
- 并发 re-arm/abandon/release/execute：同一 operation 行锁 + version CAS，仅一个赢家；败者读回。
- 多 payment：Payment 在一个 tx 内执行全部 allocations，all-or-none；任一失败整批回滚。
- 不允许“同一 refund_id 两次退款”或“release 与退款成功并存”。

## 8. 所有权

| 状态 | 唯一写者 |
|---|---|
| `refund_operations/refund_allocations` | Order |
| admission/permit/commitment/group | Order |
| `payment_refund_executions`/`payment_refunds`/intent refunded | Payment |
| after_sale_refund_tasks/last_error | AfterSales |
| TCC prepared/confirm/cancel | Order/Inventory/Pricing |
| outbox `refund.execute/executed` | Order / Payment 各自 |

## 9. 兼容/迁移/重建

- 新表：Order `refund_operations/refund_allocations/refund_review_commands`；Payment `payment_refund_executions`。
- 旧 `refund_applications/refunds` 保留为历史/execution facts；双写期只允许一个 writer（Order），Payment 不再接受生命周期调用。
- 迁移可重入、expand/contract；回滚停 Order worker/Payment executor，保留行；不删除审计。
- 代码可重新生成；本 Spec 批准后先实现 Order 聚合/命令，再接 Payment executor，最后切换调用方。

## 10. AC（planned checks；代码未实现）

| AC | behavior | check type | planned check | status |
|---|---|---|---|---|
| AC-F1 | Submit 幂等/字段/零元短路 | test | `order/refund_orchestrator_submit_test.go` | — |
| AC-F2 | admission PRE/POST/REVIEW 映射 | test | `order/refund_orchestrator_admission_test.go` | — |
| AC-F3 | REVIEW 不执行/不退款/不释放 | test | `order/refund_orchestrator_review_test.go` | — |
| AC-F4 | re-arm CAS/仅 REVIEW/需 S6 | test | `order/refund_orchestrator_rearm_test.go` | — |
| AC-F5 | abandon CAS/0 Payment/owner approval | test | `order/refund_orchestrator_abandon_test.go` | — |
| AC-F6 | release 只 release/不退款/已成功拒绝 | test | `order/refund_orchestrator_release_test.go` | — |
| AC-F7 | Execute command 幂等/allocations 和 | test | `order/refund_orchestrator_execute_test.go` | — |
| AC-F8 | Payment executor 多 payment all-or-none | test | `payment/refund_executor_atomic_test.go` | — |
| AC-F9 | executed 事件 CAS 到 SUCCEEDED | test | `order/refund_orchestrator_result_test.go` | — |
| AC-F10 | RETRYABLE/TERMINAL/UNKNOWN + ack | test | `order/refund_orchestrator_failure_test.go` | — |
| AC-F11 | UNKNOWN reconcile by command_id | test | `order/refund_orchestrator_reconcile_test.go` | — |
| AC-F12 | 无自动补偿/无二次退款 | test | `order/refund_orchestrator_no_compensation_test.go` | — |
| AC-F13 | 单一写者：AfterSales 不直调 Payment | arch/test | `scripts/check-refund-writers.sh` + call-site test | — |
| AC-F14 | 两阶段授权/金额阈值/过期 | test | `order/refund_orchestrator_auth_test.go` | — |
| AC-F15 | 并发 re-arm/abandon/execute 仅一赢家 | test+race | `order/refund_orchestrator_race_test.go` | — |
| AC-F16 | 迁移/重建/旧事实只读 | test | `order/refund_orchestrator_migration_test.go` | — |

- 跨模块映射：SPEC-0002 AC-39/41/43/45/47 的语义必须在实现/AC 中保留；批准时更新其状态/引用。
- 无 `已验证`；代码实现后再由独立审查者写状态。

## 11. 未决

0（架构由 ADR-0026 定；字段/AC 本 Spec 定）。
