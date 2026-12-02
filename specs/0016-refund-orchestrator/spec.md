# Refund Orchestrator — 统一退款领域契约（v0.2）

| 项 | 值 |
|---|---|
| status | **Proposed 0.2（Spec-first 重设计；待契约 B + 人类批准）** |
| owner | lead |
| version/base | v0.2 / design base `38cda59`（代码重新生成） |
| ADR | ADR-0026 v0.2（Order 单一写者；Payment 纯执行器；统一所有退款） |
| supersedes | ADR-0007 D-08/A-02/A-07/§4.2/§5.9 退款分类与账本；ADR-0015/0025、SPEC-0012；0013–0015 refund/settlement 部分 |
| non-goals | 不设计真实渠道 SDK；不改 admission/permit/commitment 的既有不变量（只重新映射执行）；不做 BFF/UI |

## 1. 核心链路覆盖（不得遗漏）

1. 组级退款（售后/TCC/缺货/legacy）提交 → Order case。
2. 支付级纠正（非生效/重复捕获/取消）由 Order 消费 `payment.succeeded` 后建 case（Payment 不再直接退款）。
3. 准入 PRE/POST/REVIEW；REVIEW 不执行。
4. 复核队列/认领/re-arm/abandon；两阶段授权；不自动执行。
5. 执行：Order CAS → outbox → Payment `ExecuteRefundCase` → 多 payment 单 tx all-or-none → `refund.executed`。
6. 结果回写：Order CAS 终态；发起方 task/batch 收敛。
7. 零元/缺货：Order 本地 `DONE_ZERO`，不调 Payment。
8. 释放：AC-62 只释放 commitment，不退款；已执行拒绝。
9. 历史解析：LEGACY case 先解析 payment_no/allocations，再执行。
10. 恢复：RETRYABLE/TERMINAL/UNKNOWN；ack/DLQ；无自动补偿。

## 2. 领域模型（Order）

### 2.1 `refund_cases`

| 字段 | 说明 |
|---|---|
| `case_id` | PK；售后=after_sale_no，TCC=batch_id，legacy=refund_id，纠正=`pay:<payment_no>:<reason>` |
| `kind` | AFTERSALE/TCC_BATCH/LEGACY/PAYMENT_CORRECTION/ZERO/SHORTAGE |
| `order_no` | 归属 |
| `source` | aftersale/tcc/system_shortage/system_zero/payment/legacy_expired |
| `amount_cent` | ≥0；0 仅 ZERO/SHORTAGE |
| `state` | §3 |
| `version` | CAS |
| `admission_result` | PRE/POST/REVIEW_REQUIRED/NONE |
| `payment_no` | nullable（LEGACY 未解析） |
| `command_id` | 当前执行命令，重试不变 |
| `attempts/last_error` | 重试/告警 |
| `commitment_state` | RESERVED/RELEASED/SETTLED（独立） |
| `authorization_id` 等 | OPS 字段（见 §6） |

### 2.2 `refund_items`

`item_id` PK、`case_id`、`refund_id`（case 内唯一）、`group_no`、`amount_cent`、`state`（PLANNED/SUCCEEDED/FAILED）。
- 普通售后：1 个 item；TCC：N 个 group items；纠正：1 个；零元：1 个 0 元。

### 2.3 `refund_allocations`

`(case_id, payment_no)` 唯一、`amount_cent`、`state`（PLANNED/EXECUTING/SUCCEEDED/FAILED）。
- `sum(allocations)=case.amount`；`sum(items)=case.amount`（零元除外）。
- 多 payment/多 item 由 Payment 单 tx 全部执行；all-or-none。

### 2.4 Payment 执行事实

`payment_refund_executions`：`(case_id, command_id)` 唯一，state PENDING/SUCCEEDED/FAILED_PERMANENT/UNKNOWN，attempts/last_error。
`payment_refunds`：执行成功后一笔 allocation/item 一条；Payment 只写执行事实，不写 `refund_cases`。

## 3. 状态机（case）

```
REQUESTED
  -> REVIEW_REQUIRED | PENDING_ADMISSION | ADMITTED | CANCELLED | DONE_ZERO
REVIEW_REQUIRED
  -> PENDING_ADMISSION (rearm) | FAILED_PERMANENT (abandon)
PENDING_ADMISSION
  -> REVIEW_REQUIRED | ADMITTED | FAILED_PERMANENT | CANCELLED
ADMITTED
  -> EXECUTING | CANCELLED
EXECUTING
  -> SUCCEEDED | FAILED_PERMANENT | UNKNOWN
UNKNOWN
  -> EXECUTING (同 command_id) | SUCCEEDED | FAILED_PERMANENT
终态：SUCCEEDED / FAILED_PERMANENT / CANCELLED / DONE_ZERO
```

- 所有迁移 Order 命令 + `version` CAS；0 行读回拒绝。
- `EXECUTING` 后 re-arm/abandon/cancel 拒绝；SUCCEEDED 后 release 拒绝。
- `FAILED_PERMANENT` 重试必须新 case_id（新 refund_id），旧 case 只读。
- `commitment_state` 独立；release 不改 case state。
- `CANCELLED` 触发：用户取消/打款前 REJECTED/未执行的人工取消；abandon 是 `FAILED_PERMANENT`（AC-62 两步），不是 CANCELLED。

## 4. 命令/事件

| 命令 | 发起 | 后置/条件 |
|---|---|---|
| `SubmitRefundCase` | AfterSales/TCC/legacy/OPS | 创建 REQUESTED；case_id 幂等；同 case 异 source/order/amount → Conflict |
| `AdmissionDecided` | Order admission | REVIEW_REQUIRED/PENDING_ADMISSION/ADMITTED |
| `CancelRefundCase` | 用户/发起方/ops | 仅 REQUESTED/PENDING_ADMISSION/ADMITTED；→CANCELLED；0 Payment |
| `RearmReview` | OPS | REVIEW_REQUIRED→PENDING_ADMISSION；S6/授权/CAS |
| `AbandonReview` | OPS | REVIEW_REQUIRED→FAILED_PERMANENT；owner approval；0 Payment |
| `ExecuteRefundCase` | Order worker | ADMITTED→EXECUTING；allocations/outbox |
| `RefundExecuted` | Payment | EXECUTING→SUCCEEDED/FAILED_PERMANENT |
| `ReleaseCommitment` | OPS | 仅合法触发；commitment RESERVED→RELEASED；不改 case |
| `ReconcileExecution` | worker/OPS | UNKNOWN→EXECUTING/SUCCEEDED/FAILED_PERMANENT |
| `ResolveLegacyPayment` | legacy worker/OPS | LEGACY payment_no/allocations 解析；未解析不执行 |

事件/registry：
- `refund.execute`（Order→Payment）：case_id/order_no/items/allocations/command_id/reason/attempt。
- `refund.executed`（Payment→Order）：case_id/command_id/state/refund_nos。
- `refund.failed`（Payment→Order）：case_id/command_id/code/retryable。
- `refund.case_updated`（Order→发起方）：case_id/state/admission/review。
- `payment.succeeded/failed`（Payment→Order）：驱动纠正 case。
- `payment.refunded` 保留为执行投影（Payment 执行成功后发），下游只读。
- 所有事件带 schema_version/registry；消费幂等。

## 5. 失败/fallback/ack

| 类别 | 判定 | 动作 | ack |
|---|---|---|---|
| RETRYABLE | 网络/超时/5xx/暂时冲突 | 同 command_id 有界退避（最大 attempts+DLQ）；不改终态 | 不 ack |
| TERMINAL | 校验/余额/不可退/终态冲突 | FAILED_PERMANENT + 告警 + 人工；新 case 才可重试 | 持久化后 ack |
| UNKNOWN | 执行结果未知 | UNKNOWN + reconcile；按 case_id/command_id 查 execution；仍未知人工 | 持久化后 ack |
| REVIEW | 准入不可判 | REVIEW_REQUIRED + 队列；不执行 | n/a |

- 不自动补偿、不回滚已提交退款；无二次退款；无 release+退款并存。
- `refund.executed` 丢失：Order 按 case_id 查 Payment execution；SUCCEEDED 补终态；FAILED 补失败；查不到且可重试则重发同 command；否则 UNKNOWN。
- 任何临时错误不得 ack；UNKNOWN 不等于成功；DLQ 有 owner/告警/重放。

## 6. OPS/授权

- `refund_review_commands`：command_id PK、case_id、action、state（DRAFT/APPROVED/SECOND_APPROVED/EXECUTING/EXECUTED/REVOKED/EXPIRED）、operator/authorizer/reviewer、ticket=RVW:<case_id>、owner_approval_ref、evidence_ref、authorized/reviewed/expires/used、version。
- `refund_review_claims`：case_id PK、owner、ticket、claimed_at、version。
- 两阶段：operator 提交 → authorizer 批准 → ≥100000 reviewer 第二复核；`used_at` CAS；重复返回首次；越权/过期/金额不符拒绝零变更。
- re-arm：REVIEW_REQUIRED、S6 精确 order_no+group_no；SHIPPED/RECEIVED→POST（D6）；非 FAILED。
- abandon：REVIEW_REQUIRED、owner approval；task/batch 镜像 FAILED_PERMANENT，case FAILED；admission/commitment/permit 不变；0 Payment。
- release：仅 AC-62 触发（打款前 REJECTED/CANCELLED，或 FAILED_PERMANENT/人工放弃+授权）；只 commitment，不写 case SUCCEEDED；SUCCEEDED/EXECUTING/UNKNOWN 拒绝；幂等/CAS。

## 7. 零元/缺货/支付级纠正/历史

- ZERO/SHORTAGE amount=0：同事务 `DONE_ZERO`；执行 permit/取消运单/INV-44；不调 Payment；不产生 payment.refunded；AfterSales 收敛 REFUNDED/0。
- PAYMENT_CORRECTION：Order 消费 `payment.succeeded` 后识别 mismatch/dup/cancel，建 case（source=payment），无 admission/commitment；Payment 执行；不进入 review，除非金额/事实冲突。
- LEGACY：case 可先创建 `payment_no=NULL`；`ResolveLegacyPayment` 写 payment_no/allocations 后才 ADMITTED/EXECUTING；未解析不得退款。
- TCC_BATCH：一个 case（batch_id）+ N items/allocations；all-or-none；MANUAL_HOLD→REVIEW_REQUIRED；abandon 后 batch/task 镜像 FAILED，batch 不释放。

## 8. 发起方回写

- `refund.case_updated` 由 AfterSales/TCC/legacy consumer 消费，更新 task/batch 镜像（PENDING/PROCESSING/DONE/FAILED_PERMANENT/CANCELLED）；只镜像，不写 Order 账本。
- UNKNOWN/TERMINAL 回写发起方人工队列；超时告警；旧 `after_sale_refund_tasks`/`refund_batches` 状态映射见 §10。
- 发起方不得直接调 Payment 退款；旧调用路径 cutover 后拒绝/下线。

## 9. 迁移/兼容/重建

- 新表：`refund_cases/refund_items/refund_allocations/refund_review_commands/refund_review_claims`（Order）；`payment_refund_executions`（Payment）。
- 旧表：`refund_applications/refund_batches/refunds` 迁移后只读；`payment.refunded` 保留投影；旧 Payment `Refund/RefundOrder/RefundBatch` 降为内部/cutover 后拒绝。
- 映射：
  - `refund_applications` PENDING/PROCESSING→REQUESTED/PENDING_ADMISSION；DONE→SUCCEEDED；FAILED_PERMANENT→FAILED_PERMANENT；CANCELLED/REJECTED→CANCELLED；zero DONE→DONE_ZERO。
  - `refund_batches` MANUAL_HOLD→REVIEW_REQUIRED；PAYING→EXECUTING；DONE→SUCCEEDED；FAILED→FAILED_PERMANENT。
  - `after_sale_refund_tasks` PENDING/PROCESSING→case 对应；DONE/FAILED 镜像。
- expand/contract：①建新表/双读；②回填历史 case/allocations；③cutover 写路径（Order only）；④停旧 Payment 写 API；⑤旧表只读/归档。每步有门禁/回滚；不双写。
- 代码重新生成：先 Order 聚合/命令/outbox，再 Payment executor，最后切换发起方；旧 in-flight 必须 drain 或映射。
- 回滚：停 worker/executor，保留新表/审计；旧表不恢复写；需要人工回退计划。

## 10. 运行契约

- Order 是退款单点：outbox/worker 容量、积压/延迟 metric、DLQ、告警、runbook、owner lead/2026-12-31。
- Payment executor：事务时延/锁竞争、all-or-none 失败率、重试上限。
- 对账：每日 case/execution/refund fact 对平；差异告警。
- 容量/SLO：退款 command p99、积压阈值、故障降级（只读/停止新执行）。

## 11. AC（planned；代码未实现）

| AC | behavior | check | planned ref | status |
|---|---|---|---|---|
| AC-F1 | Submit 幂等/同 case 异 source/order/amount 冲突 | test | `order/refund_case_submit_test.go` | — |
| AC-F2 | admission PRE/POST/REVIEW 映射 | test | `order/refund_case_admission_test.go` | — |
| AC-F3 | REVIEW 不执行/不退款/不释放 | test | `order/refund_case_review_test.go` | — |
| AC-F4 | rearm 仅 REVIEW/S6/CAS | test | `order/refund_case_rearm_test.go` | — |
| AC-F5 | abandon 0 Payment/owner approval/CAS | test | `order/refund_case_abandon_test.go` | — |
| AC-F6 | release 仅 AC-62/不退款/SUCCEEDED 拒绝 | test | `order/refund_case_release_test.go` | — |
| AC-F7 | Cancel 仅执行前/0 Payment | test | `order/refund_case_cancel_test.go` | — |
| AC-F8 | 零元/缺货 DONE_ZERO/不调 Payment | test | `order/refund_case_zero_test.go` | — |
| AC-F9 | Execute allocations/items 和/幂等 | test | `order/refund_case_execute_test.go` | — |
| AC-F10 | Payment 多 payment 单 tx all-or-none | test | `payment/refund_executor_atomic_test.go` | — |
| AC-F11 | executed CAS SUCCEEDED/FAILED | test | `order/refund_case_result_test.go` | — |
| AC-F12 | RETRYABLE/TERMINAL/UNKNOWN + ack/DLQ | test | `order/refund_case_failure_test.go` | — |
| AC-F13 | UNKNOWN reconcile by case/command | test | `order/refund_case_reconcile_test.go` | — |
| AC-F14 | 无补偿/无二次退款/FAILED 需新 case | test | `order/refund_case_no_compensation_test.go` | — |
| AC-F15 | TCC batch 多 item all-or-none | test | `order/refund_case_tcc_batch_test.go` | — |
| AC-F16 | 支付级纠正经 Order/无 Payment 直退 | test | `order/refund_case_correction_test.go` | — |
| AC-F17 | legacy 未解析不执行/解析后执行 | test | `order/refund_case_legacy_test.go` | — |
| AC-F18 | 两阶段授权/阈值/过期/撤销 | test | `order/refund_case_auth_test.go` | — |
| AC-F19 | 并发 rearm/abandon/execute/cancel 一赢家 | test+race | `order/refund_case_race_test.go` | — |
| AC-F20 | 迁移映射/旧表只读/rollback | test | `order/refund_case_migration_test.go` | — |
| AC-F21 | 事件 schema/丢失 reconcile | test | `order/refund_case_event_test.go` | — |
| AC-F22 | 单一写者静态检查（无 Payment 直退调用） | arch | `scripts/check-refund-writers.sh` | — |

- 跨模块映射：SPEC-0002 AC-39/41/43/44/45/47/55/62/63/65/67/68/69/71 在实现/AC 中保留，批准时更新状态/引用。
- 无 `已验证`；代码实现后独立审查写状态。

## 12. 未决

0（架构/账本/接口由人类 2026-12-03 定；字段/AC 本 Spec 定）。
