# Refund Orchestrator — 统一退款领域契约（v0.3）

| 项 | 值 |
|---|---|
| status | **approved 1.1（REFUND-API-01 amendment accepted 2026-12-13 human；AC 仍 有引用/historical，无已验证）** |
| owner | lead |
| version/base | v1.1 / design base `8e491f0`；amendment approved 2026-12-13 |
| ADR | ADR-0026 v0.3 + ADR-0028（API/planner/cutover） |
| supersedes | ADR-0007 D-07/D-08/A-02/A-04/A-07/A-08/A-13 的退款分类/退款申请账本；ADR-0015/0025、SPEC-0012；0013–15 refund/settlement 部分。**admission/commitment 仍由 Order 的 `order_refund_admissions/order_refund_commitments` 权威。** |
| non-goals | 不改 admission/permit/commitment 语义；不设计真实渠道 SDK；不做 BFF/UI |

## 1. 核心链路覆盖

1. 组级退款（售后/TCC/缺货/legacy）提交 → Order case。
2. 支付级纠正（mismatch/dup/cancel）由 Order 消费 `payment.succeeded` 后建 case；Payment 不再直接退款。
3. 准入 PRE/POST/REVIEW；REVIEW 不执行。
4. 复核队列/认领/re-arm/abandon；两阶段授权；不自动执行。
5. 执行：Order CAS → outbox → Payment `ExecuteRefundCase` → 单 case 多 allocation 单 tx all-or-none → `refund.executed`。
6. 结果回写：Order CAS；发起方镜像收敛。
7. 零元/缺货：amount=0 → `DONE_ZERO`；**正金额缺货走正常退款**。
8. 释放：AC-62 只释放 commitment，不退款；已执行拒绝。
9. 历史解析：LEGACY case 先解析 payment_no/allocations，再执行。
10. 恢复：RETRYABLE/TERMINAL/UNKNOWN；ack/DLQ/reconcile；无自动补偿。

## 2. 领域模型

### 2.1 `refund_cases`

| 字段 | 说明 |
|---|---|
| `case_id` PK | 售后=after_sale_no；TCC 父=batch_id，子=`<batch_id>:<group_no>`；legacy=refund_id；纠正=`pay:<payment_no>:<reason>` |
| `parent_case_id` | TCC 子指向 batch 父；其他空 |
| `kind` | AFTERSALE/TCC_BATCH/TCC_GROUP/LEGACY/PAYMENT_CORRECTION/ZERO/SHORTAGE |
| `order_no` | 归属 |
| `source` | aftersale/tcc/system_shortage/system_zero/payment/legacy_expired |
| `amount_cent` | ≥0；父=子之和 |
| `state` | leaf §3.1；父 §3.2 |
| `version` | CAS |
| `admission_result` | PRE/POST/REVIEW_REQUIRED/NONE（父空）；**materialized projection**：唯一刷新者=Order Admission writer，与 `AdmitRefund`/`AdmissionResult` 同 tx 写；权威仍是 `order_refund_admissions`；不一致时以权威为准并由 reconcile 修复 |
| `commitment_state` | RESERVED/RELEASED/SETTLED/NONE（父 NONE）；**只读投影**，权威在 `order_refund_commitments` |
| `payment_no` | 子/leaf；LEGACY 可空 |
| `command_id` | 当前执行命令；重试不变 |
| `attempts/last_error` | 重试/告警 |
| authorization 字段 | §6 |

### 2.2 `refund_items` / `refund_allocations`

- `refund_items(item_id PK, case_id, refund_id, group_no, amount, state)`，`UNIQUE(case_id,refund_id)`；leaf 至少 1 个；TCC 子 1 个 group。
- `refund_allocations(case_id,payment_no PK, amount, state)`，`UNIQUE(case_id,payment_no)`；sum=case amount；leaf 多 payment all-or-none。
- 父 case 不写 items/allocations，只聚合子。

### 2.3 Payment 执行事实

- `payment_refund_executions(execution_id PK, case_id, command_id, state, attempts, last_error)`，`UNIQUE(case_id,command_id)`；一 leaf case 一次执行。
- `payment_refunds(refund_no PK, case_id, command_id, payment_no, amount_cent, created_at)`，`UNIQUE(case_id,payment_no)`；成功才写。
- Payment 不写 `refund_cases`；不提供 `Refund/RefundOrder/RefundBatch` 公共写 API。

## 3. 状态机

### 3.1 Leaf case

```
REQUESTED
  -> REVIEW_REQUIRED | PENDING_ADMISSION | ADMITTED | CANCELLED | DONE_ZERO
REVIEW_REQUIRED
  -> PENDING_ADMISSION (rearm) | FAILED_PERMANENT (abandon) | CANCELLED (user/reject)
PENDING_ADMISSION
  -> REVIEW_REQUIRED | ADMITTED | FAILED_PERMANENT | CANCELLED
ADMITTED
  -> EXECUTING | CANCELLED
EXECUTING
  -> SUCCEEDED | FAILED_PERMANENT | UNKNOWN
UNKNOWN
  -> EXECUTING (same command) | SUCCEEDED | FAILED_PERMANENT
终态：SUCCEEDED / FAILED_PERMANENT / CANCELLED / DONE_ZERO
```

触发命令：`ConfirmZero`（→DONE_ZERO）、`AdmissionFailed`（→FAILED_PERMANENT）、`MarkUnknown`（EXECUTING→UNKNOWN）、`MarkExecutionFailed`（refund.failed→FAILED_PERMANENT/UNKNOWN）、`CancelCase`（REQUESTED/REVIEW_REQUIRED/PENDING_ADMISSION/ADMITTED→CANCELLED）、`AutoAdmit`（correction/legacy resolved→ADMITTED，admission_result=NONE）。
- 所有迁移 Order 命令 + version CAS；0 行读回拒绝。
- EXECUTING 后 re-arm/abandon/cancel 拒绝；SUCCEEDED 后 release 拒绝；FAILED_PERMANENT 重试必须新 case_id。
- `commitment_state` 独立；release 不改 case state。

### 3.2 TCC 父 case

- state：`OPEN`（有子非终态）、`DONE`（全部 SUCCEEDED/DONE_ZERO）、`PARTIAL`（部分成功、部分 FAILED/CANCELLED）、`FAILED`（全部失败/取消）。
- 父不执行、不写 admission/commitment；每个子独立 admission/commitment/执行，保留 AC-65 逐组部分成功。
- **父级门禁**：只有父下所有活动子均为 `ADMITTED` 时，才允许任一子 `ExecuteCase`；任一子 `REVIEW_REQUIRED`/`PENDING_ADMISSION` 时，父保持 OPEN，任何子不得执行（MANUAL_HOLD 不得打款）；门禁失败返回 `TCC_BATCH_NOT_READY`，零 Payment。
- 父状态由子状态聚合，只读派生；父不作为 Payment 命令目标。

## 4. 命令/事件

| 命令 | 发起 | 条件/后置 |
|---|---|---|
| `SubmitCase` | AfterSales/TCC/legacy/OPS | 创建 REQUESTED；case_id 幂等；同 case 异 source/order/amount → Conflict |
| `CreateBatch` | TCC | 创建父+子；batch_id 幂等 |
| `AdmissionDecided` | Order | REVIEW_REQUIRED/PENDING_ADMISSION/ADMITTED |
| `AutoAdmit` | Order | correction/legacy resolved；ADMITTED |
| `CancelCase` | 用户/发起方/ops | REQUESTED/REVIEW_REQUIRED/PENDING_ADMISSION/ADMITTED→CANCELLED；0 Payment |
| `AdmissionFailed` | Order | PENDING_ADMISSION→FAILED_PERMANENT（永久拒绝） |
| `MarkExecutionFailed` | Order worker | 消费 `refund.failed`；retryable→保持 EXECUTING/重试，terminal→FAILED_PERMANENT，unknown→UNKNOWN |
| `RearmReview` | OPS | REVIEW_REQUIRED→PENDING_ADMISSION；S6/授权/CAS |
| `AbandonReview` | OPS | REVIEW_REQUIRED→FAILED_PERMANENT；owner approval；0 Payment |
| `ConfirmZero` | Order | 零元 case→DONE_ZERO |
| `ExecuteCase` | Order worker | ADMITTED→EXECUTING；allocations+outbox 同 tx |
| `RefundExecuted` | Payment | EXECUTING→SUCCEEDED/FAILED_PERMANENT |
| `MarkUnknown` | Order worker | EXECUTING→UNKNOWN |
| `ReleaseCommitment` | OPS | 只改 commitment；不改 case |
| `ResolveLegacy` | legacy/OPS | 写 payment_no/allocations；未解析不执行 |
| `Reconcile` | worker/OPS | UNKNOWN→EXECUTING/SUCCEEDED/FAILED_PERMANENT |

事件：
- `refund.execute`：case_id/order_no/items/allocations/command_id/attempt。
- `refund.executed`：case_id/command_id/state/refund_nos。
- `refund.failed`：case_id/command_id/retryable/code；由 `MarkExecutionFailed` handler 消费。
- `refund.case_updated`：发起方镜像权威（AfterSales/TCC/legacy）。
- `payment.succeeded/failed`：驱动 correction case。
- `payment.refunded`：仅资金投影（BI/Order 只读），不驱动镜像。
- 全部 registry/schema_version；消费幂等；ADMITTED→EXECUTING+allocations+outbox 同 Order tx。

## 5. 失败/ack

| 类别 | 判定 | 动作 | ack |
|---|---|---|---|
| RETRYABLE | 网络/超时/5xx/暂时冲突 | 同 command 有界退避；max attempts 后 DLQ | 不 ack |
| TERMINAL | 校验/余额/不可退/终态冲突 | FAILED_PERMANENT + 告警 + 人工；新 case 才重试 | 持久化后 ack |
| UNKNOWN | 结果不可判定 | UNKNOWN + reconcile（case/command 查 execution） | 持久化后 ack |
| REVIEW | 准入不可判 | REVIEW_REQUIRED + 队列；不执行 | n/a |

- 无自动补偿/无二次退款/无 release+退款并存；`refund.executed` 丢失按 case_id 查 execution；`refund.failed` 丢失由 Order 定时 reconcile。
- 临时错误不得 ack；DLQ 有 owner/告警/重放。

## 6. OPS/授权

- `refund_review_commands`：command_id PK、case_id、action（CLAIM/REARM/ABANDON/RELEASE/RETRY）、amount_cent、state（DRAFT/APPROVED/SECOND_APPROVED/EXECUTING/EXECUTED/REVOKED/EXPIRED/UNKNOWN）、operator/authorizer/reviewer、ticket=RVW:<case_id>、owner_approval_ref、evidence_ref、authorized/reviewed/expires/used、version。
- `refund_case_claims`：case_id PK、owner、ticket、claimed_at、version（不复用旧 `refund_review_claims`；旧表迁移后只读）。
- 两阶段：operator 提交 → authorizer → ≥100000 reviewer；used_at CAS；重复返回首次；越权/过期/金额不符拒绝零变更。
- re-arm：REVIEW_REQUIRED、S6 精确 order_no+group_no；SHIPPED/RECEIVED→POST（D6）；非 FAILED。
- abandon：REVIEW_REQUIRED、owner approval；task/子 case 镜像 FAILED_PERMANENT；admission/commitment/permit 不变；0 Payment。
- release：仅 AC-62 触发（打款前 REJECTED/CANCELLED，或 FAILED_PERMANENT/人工放弃+授权）；只 commitment；SUCCEEDED/EXECUTING/UNKNOWN/ADMITTED 拒绝；TCC 按子 case 的 commitment 逐组释放；幂等/CAS。

## 7. 零元/缺货/纠正/历史

- ZERO：amount=0，`ConfirmZero` 同事务 DONE_ZERO；执行 permit/取消运单/INV-44；不调 Payment；不产生 payment.refunded；AfterSales 收敛 REFUNDED/0。
- SHORTAGE：金额>0 走正常 case/执行（支付后退款）；仅 amount=0 走 DONE_ZERO；不得把正金额缺货当零元。
- PAYMENT_CORRECTION：Order 消费 `payment.succeeded` 后识别 mismatch/dup/cancel，建 case（source=payment，kind=PAYMENT_CORRECTION），`AutoAdmit`（NONE），Payment 执行；不进 review，除非事实冲突。
- LEGACY：case 可先 payment_no=NULL；`ResolveLegacy` 处理 0/多候选/24h；解析后 AutoAdmit；`legacy_payment_resolution` 的 OPEN/RESOLVING/COMPENSATING/EXPIRED_* 映射到 case state/review；未解析不得退款。

## 8. 发起方回写

- `refund.case_updated` 由 AfterSales/TCC/legacy consumer 消费，更新 task/batch 镜像（PENDING/PROCESSING/DONE/FAILED_PERMANENT/CANCELLED）；只镜像。
- UNKNOWN/TERMINAL 回写人工队列；超时告警；旧 `payment.refunded` 不再驱动镜像。
- 发起方不得直接调 Payment 退款；cutover 后旧调用拒绝。

## 9. 迁移/兼容（no-history cutover）

- 新表：`refund_cases/refund_items/refund_allocations/refund_review_commands/refund_case_claims`（Order）；`payment_refund_executions/payment_refunds`（Payment）。
- **人类 2026-12-04 决定**：旧表无历史/非正式数据；**不做 backfill/parity/旧表只读**。
- 旧表（`refund_applications/refund_batches/refunds`）在 cutover 时由 split 脚本清空；之后仅作为新路径 projection 写入目标，不是 authority。
- 不映射旧状态、不迁移旧 in-flight；旧 `refund_ops_*` 只保留历史读取，不双写。
- cutover 顺序：flag on → drain 旧 caller → Order/Payment split TRUNCATE → 新路径 E2E → 观察。
- 回滚：不恢复旧 authority；flag off + 维护窗口，新 cases 保留（旧表为空，无历史数据可恢复）。

## 10. 运行契约

- Order 退款 command p99 ≤2s；case 创建 p99 ≤300ms；outbox backlog >100/5min 告警；DLQ >0 立即告警。
- 人工队列 24h 首响/7d 处置；owner lead/ops；runbook 路径 `docs/ops.md`（批准后更新）。
- Payment executor all-or-none 失败率、锁竞争、事务时延 metric；每日 case/execution/refund fact 对账，差异告警。
- Order 单点：故障时停止新执行，保留只读/人工队列；不自动降级为 Payment 直退。

## 11. AC（Spec-first planned；代码已实现，AC 状态由 reviewer 写）

| AC | behavior | check type | planned ref | status | 审查者/日期 |
|---|---|---|---|---|---|
| AC-F1 | Submit 幂等/同 case 异 source/order/amount 冲突 | test | `order/refund_case_submit_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F2 | admission PRE/POST/REVIEW 映射 | test | `order/refund_case_admission_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F3 | REVIEW 不执行/不退款/不释放 | test | `order/refund_case_review_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F4 | rearm 仅 REVIEW/S6/CAS | test | `order/refund_case_rearm_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F5 | abandon 0 Payment/owner approval/CAS | test | `order/refund_case_abandon_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F6 | cancel 仅执行前/0 Payment | test | `order/refund_case_cancel_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F7 | 零元 DONE_ZERO/不调 Payment | test | `order/refund_case_zero_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F8 | 正金额缺货正常执行 | test | `order/refund_case_shortage_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F9 | Execute allocations/items 和/幂等/同 tx outbox | test | `order/refund_case_execute_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F10 | Payment 单 case 多 payment all-or-none | test | `payment/refund_executor_atomic_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F11 | executed CAS SUCCEEDED/FAILED | test | `order/refund_case_result_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F12 | RETRYABLE/TERMINAL/UNKNOWN + ack/DLQ | test | `order/refund_case_failure_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F13 | UNKNOWN reconcile/refund.failed handler | test | `order/refund_case_reconcile_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F14 | 无补偿/无二次退款/FAILED 需新 case | test | `order/refund_case_no_compensation_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F15 | TCC 父+子/逐组部分成功/AC-65 | test | `order/refund_case_tcc_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F16 | 纠正经 Order/无 Payment 直退 | test | `order/refund_case_correction_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F17 | legacy 0/多候选/24h/解析后执行 | test | `order/refund_case_legacy_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F18 | 两阶段授权/阈值/过期/撤销/claim | test | `order/refund_case_auth_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F19 | 并发 rearm/abandon/cancel/execute/release 一赢家 | test+race | `order/refund_case_race_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F20 | 迁移映射（含 PROCESSING→ADMITTED）/旧表只读/rollback | test | `order/refund_case_migration_test.go` | historical | reviewer-refund-domain 2026-12-04 |
| AC-F21 | 事件 schema/丢失 reconcile/case_updated 权威 | test | `order/refund_case_event_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F22 | 单一写者静态检查（无 Payment 直退调用） | arch | `scripts/check-refund-writers.sh` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F23 | 运行时 SLO/backlog/DLQ/人工队列告警 | metric+test | `order/refund_case_metrics_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F24 | SPEC-0002 AC-39/41/43/44/45/47/52/55/56/62/63/65/67/68/69/71 映射保留 | contract | `specs/0016` §12 映射表 | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F25 | release 只改 commitment/AC-62 触发/TCC 子逐组/SUCCEEDED/EXECUTING/UNKNOWN/ADMITTED 拒绝 | test | `order/refund_case_release_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F26 | TCC 父级门禁：全部活动子 ADMITTED 后才执行；任一 REVIEW/PENDING 零子执行、MANUAL_HOLD 不打款 | test | `order/refund_case_tcc_gate_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F27 | admission/commitment 只读投影、旧 refund_ops_* 迁移、无新双写 | test | `order/refund_case_projection_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |

## 12. SPEC-0002 映射

| 旧 AC | 新契约 |
|---|---|
| AC-39/41/43（mismatch/dup/cancel） | PAYMENT_CORRECTION case，Order 编排 |
| AC-44（callback idempotency） | 0013 Payment core（保留） |
| AC-45（settlement） | 0015 保留；执行结果驱动 case |
| AC-47（D11） | settlement 保留；cancel correction 走 case |
| AC-52/56（shortage/responsibility） | SHORTAGE 正金额 case；责任/运费仍按 SPEC-0002 |
| AC-55/62/69/71（review/release） | case REVIEW/abandon/release |
| AC-63（legacy） | LEGACY case + ResolveLegacy |
| AC-65（TCC batch） | 父+子 case，逐组部分成功 |
| AC-67/68（zero） | ZERO case DONE_ZERO |
| AC-72（SLA） | 0015/ops 保留 |

## 13. 未决

0（人类 2026-12-03 已定：统一 Order、新账本、单一 executor、TCC 父子、纠正全经 Order、cutover）。

## 14. REFUND-API-01 amendment（2026-12-03 人类选择；2026-12-13 人类批准）

### 14.1 Allocation planner

- **Order 是唯一 allocation planner**：caller 只提交 case/金额/items，不提交 allocations。
- Order 通过 Payment `ListOrderIntents` 的 **per-intent `non_effective` 字段**（dup/mismatch；cancel 走独立 correction case，不靠该标记）获取 captured/refunded；planner 只纳入 `SUCCEEDED/PARTIALLY_REFUNDED` 且 `captured>0`、非 non-effective、未满额的 intent；`GetPaymentByOrder` 只做聚合校验；`sum=case.amount`，不足拒绝。
- TCC：batch 父不规划；每个 TCC_GROUP 子按该 group 的 payment_no/金额规划；batch 父只聚合。
- Payment 不再规划/决定退款；`ExecuteRefundCase` 只执行 Order 传来的 allocations。
- 规划结果与 case 一起写入/校验；重试复用同一 allocations（按 case_id 幂等）。

### 14.2 Order `RefundCaseService`（内部 gRPC）

| RPC | 用途 |
|---|---|
| `SubmitCase` | caller 提交 leaf case（case_id/kind/order/source/amount/items/refund_id）；Order 规划 allocations；幂等 |
| `CreateTCCBatch` | 一次提交 batch_id/order_no + `repeated groups{group_no,payment_no,refund_id,amount}`；Order 创建父+全部子并逐子规划；幂等 |
| `GetCase` | 只读 case/items/allocations/version |
| `CancelCase` | 执行前取消 |
| `ClaimCase` | 认领 |
| `CreateReviewCommand/ApproveReviewCommand/SecondApproveReviewCommand/ExecuteReviewCommand` | OPS |
| `ResolveLegacyPayment` | legacy 解析后只提交 payment_no；Order planner 规划 allocations（caller 不传 allocations） |

- 仅内部网络/服务身份；请求带 caller/actor；Order 校验 order 归属/case identity。
- `SubmitCase` 同步返回 case/state；caller 再调 `AdmitRefund`，Order 以 refund_id 把 admission 结果写回 case（REVIEW_REQUIRED/ADMITTED）。
- `refund_cases` 增 `refund_id` 唯一索引；SubmitCase 写 refund_id；AdmitRefund 按 refund_id 找 case。`REFUND_CASE_BINDING=strict` 拒绝缺失（cutover 后默认）；`transitional` 创建兼容 case+告警（退出条件：旧 caller 0）。Submit 后崩溃：case 停在 REQUESTED，由 Admission 超时 scanner 取消/告警，caller 可重试 Submit。
- TCC batch：`CreateTCCBatch` 一次创建父+全部子；子 case_id=`<batch_id>:<group_no>`，每子带 group_no/payment_no/refund_id/amount；组子各自 Allocate/Admit；父只聚合。

### 14.3 迁移/cutover 顺序

1. 发布 `RefundCaseService` + allocation planner + case admission binding（旧路径仍在线）。
2. AfterSales 改为 SubmitCase → AdmitRefund；旧 `Payment.RefundOrder` 停用。
3. TCC 改为 batch 父+组子；旧 `Payment.RefundBatch` 停用。
4. legacy 改为 LEGACY case + Resolve；旧 `Payment.Refund`/consumer 停用。
5. 人类 no-history：不 backfill/双读/旧表只读；split 脚本清空旧表，旧表仅 projection。
6. `REFUND_ORCHESTRATOR_ENABLED` 控制旧 Payment 直退/consumer/`refundNonEffective`：cutover 前旧 API 不可达；每步 gate（旧 caller=0、新 E2E）与维护窗口回滚（不回旧 authority）。

### 14.4 新增 AC

| AC | behavior | check | planned ref | status | 审查者/日期 |
|---|---|---|---|---|---|
| AC-F28 | planner：intent 顺序；排除 non-effective/zero/FAILED/未捕获/满额；和校验/不足拒绝 | test | `order/refund_allocation_planner_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F29 | RefundCaseService Submit/Get/Cancel/Claim/Review/Resolve 契约 | test | `order/refund_case_service_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F30 | AdmitRefund 绑定 case（投影刷新）；strict/transitional/missing/scanner；CreateTCCBatch 父+子/门禁 | test | `order/refund_case_repo_test.go` + `order/refund_case_executor_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-F31 | 迁移顺序/旧路径退役/无 Payment 规划；no-history cutover（无 backfill） | arch/test | `scripts/check-refund-writers.sh` + `scripts/refund-cutover-empty-order.sql`/`-payment.sql` | 有引用 | reviewer-refund-domain 2026-12-04 |

**2026-12-13 人类批准**：REFUND-API-01 amendment 全部条款（§14.1–14.4）接受；Spec 从 `approved 1.0 + amendment proposed` 升为 `approved 1.1`；AC F1–F31 仍为 `有引用`/F20 `historical`，不因批准升级为已验证；生产 cutover 仍未执行。

## 15. Human acceptance / known limitations（2026-12-04）

人类 2026-12-04 接受 REFUND-IMPLEMENT-01 的 SCOPED-PASS 与以下 known limitations：

- AC F1–F31：`有引用`（F20 `historical`）；**无 `已验证`**，R3 无独立 oracle；Release record 不得写已验证。
- no-history：无 backfill/parity/旧表只读；旧表仅 projection，回滚不回旧 authority。
- 生产 cutover 未执行：flag 默认关；Order/Payment split 脚本需在 flag on/drain 后执行。
- 非阻塞缺口：Payment C1/C2/C7/C8、S3/S4 的 settlement-specific 负例、旧 ac47 断言切换；owner lead/expiry 2026-12-31。
- 指标/告警未在生产验证；`docs/ops.md` 已记录 owner/阈值。
- Release 仍由人类决定；本记录不是 Release record。

## 16. Release record

| 项 | 值 |
|---|---|
| release_id | `REFUND-IMPLEMENT-01-RELEASE-2026-12-05` |
| 批准人 | human（2026-12-05 确认 SCOPED-PASS/KL 并 push） |
| 日期 | 2026-12-05 |
| scope | UAT 退款编排 SCOPED-PASS（AfterSales/TCC/legacy/correction 统一 RefundCase；Payment executor；no-history cutover） |
| commit | `c353acc`（CI success） |
| AC | F1–F19、F21–F31 `有引用`；F20 `historical`；**无 `已验证`**（R3 无独立 oracle） |
| UAT 证据 | 新订单 AfterSale refund：case SUCCEEDED、commitment SETTLED、application DONE、`payment_refunds` 1 行、order 1234/PARTIALLY_REFUNDED、AfterSales REFUNDED；旧 `refunds/refund_batches` 0 |
| KL-1 | UAT 首个旧 case 做过一次人工 projection/ledger 修复；生产需确认无同类旧 case 或保留人工对账 owner |
| KL-2 | no-history：无 backfill/parity/旧表只读；旧表仅 projection；回滚不回旧 authority |
| KL-3 | 生产 cutover 未执行；`REFUND_ORCHESTRATOR_ENABLED` 默认关；UAT only |
| KL-4 | Payment C1/C2/C7/C8、S3/S4 settlement-specific 负例仍为 known gap（owner lead/2026-12-31） |
| 状态 | `RELEASED (UAT SCOPED-PASS)`；生产 Release 仍需单独 cutover 与记录 |
