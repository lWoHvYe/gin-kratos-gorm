# ADR-0026 — 统一退款编排：Order 单一写者 + Payment 纯执行器

| 项 | 值 |
|---|---|
| Status | **Proposed 0.2（Spec-first 重设计；待契约 B + 人类批准）** |
| Change ID | `REFUND-DOMAIN-01` |
| Tier | L2（资金/状态机/跨服务恢复/权限） |
| Base | `ce2e574`（v0.1 契约 FAIL 后重写） |
| Human decisions | 2026-12-03：**所有退款统一进 Order**（含支付级纠正）；**新建 operations 账本**；**单一 ExecuteRefundCase**；代码可重新生成 |
| Supersedes | **ADR-0007 D-08/A-02/A-07/§4.2/§5.9 的退款分类与账本**；ADR-0015、ADR-0025、SPEC-0012；SPEC-0013–0015 的 refund/settlement 部分 |
| Spec | `specs/0016-refund-orchestrator/spec.md` |

## 0. 决策摘要

- **Order 是唯一退款写者**：`refund_cases`/`refund_items`/`refund_allocations`/review/ops 全部 Order 拥有；Payment 不再有 `Refund/RefundOrder/RefundBatch` 生命周期 API。
- **Payment 是纯执行器**：只执行 `ExecuteRefundCase(command)`；在一个 Payment tx 内按 allocations 更新多个 intent、写 refund facts、outbox；all-or-none；不决定 review/abandon/release。
- **支付级纠正也走 Order**：Payment 只发 `payment.succeeded` 事实；Order 消费后识别 mismatch/dup/cancel，创建 `source=PAYMENT_CORRECTION` case；Payment 执行。D-08 的“Payment 直接幂等退款”被废除。
- **零元/缺货**：Order case `amount=0`，同事务 `DONE_ZERO`，不调 Payment；仍执行 permit/运单/INV-44。
- **无 DTM Saga、无跨服务锁/fence、无自动补偿**；durable command/outbox + idempotent executor + 明确 RETRYABLE/TERMINAL/UNKNOWN。
- 旧 `refund_applications/refund_batches/refunds` 保留为历史/执行事实；新账本迁移后旧表只读，不允许双写。

## 1. 为什么统一

之前按 D-08 分“组级/支付级”两套写者，再叠加 DTM/锁，导致：
- 同一退款事实在 Order/Payment/AfterSales 多处写；
- 支付级纠正绕过 admission/commitment，无法统一审计；
- 锁/fence 无法跨服务原子，终态不可补偿。

统一后只有一个聚合、一个状态机、一个 command/事件通道；代价是 Payment 的捕获纠正也要经 Order，增加一次编排延迟（见 §5）。

## 2. 聚合与所有权

| 对象 | 所有者 | 说明 |
|---|---|---|
| `refund_cases` | Order | case_id 唯一；amount/state/version/admission/authorization |
| `refund_items` | Order | case 内每个 group/refund_id |
| `refund_allocations` | Order | case 内每个 payment_no 的金额 |
| `refund_review_commands`/`refund_review_claims` | Order | OPS 授权/审批/认领/动作 |
| `payment_refund_executions` | Payment | `(case_id,command_id)` 唯一；attempts/state |
| `payment_refunds` | Payment | 执行成功后的资金事实 |
| `payment_intents` | Payment | captured/refunded 只由执行器更新 |
| `payment.succeeded/failed` | Payment | 捕获事实 |
| `refund.executed/failed` | Payment | 执行结果 |
| admission/permit/commitment/group | Order | 不变 |

## 3. 生命周期（case）

```
REQUESTED
  -> REVIEW_REQUIRED | PENDING_ADMISSION | ADMITTED | CANCELLED | DONE_ZERO
REVIEW_REQUIRED
  -> PENDING_ADMISSION (rearm) | FAILED_PERMANENT (abandon)
PENDING_ADMISSION
  -> REVIEW_REQUIRED | ADMITTED | FAILED_PERMANENT
ADMITTED
  -> EXECUTING | CANCELLED | RELEASED? (commitment 另字段)
EXECUTING
  -> SUCCEEDED | FAILED_PERMANENT | UNKNOWN
UNKNOWN
  -> EXECUTING (same command) | SUCCEEDED | FAILED_PERMANENT
终态：SUCCEEDED / FAILED_PERMANENT / CANCELLED / DONE_ZERO
```

- `commitment_state` 独立（RESERVED/RELEASED/SETTLED）；release 不改 case state，只改 commitment；SUCCEEDED/EXECUTING 拒绝 release。
- `EXECUTING` 后 rearm/abandon 拒绝；FAILED_PERMANENT 后重试必须新 case_id/refund_id。
- TCC batch 是一个 case（case_id=batch_id），多个 items/allocations；all-or-none。
- 普通售后/legacy 是一个 case；多 payment 用多个 allocations，仍 all-or-none。

## 4. 单一执行入口

`ExecuteRefundCase(case_id, order_no, items[], allocations[], reason, command_id)`：
- 校验：case 未执行、sum(items)=sum(allocations)=amount、每个 payment 属于 order、captured 上限、无重复 case。
- Payment 单 tx：`payment_refund_executions` 插入（case_id unique）+ 各 intent 行锁 + refund facts + intent refunded/status + `refund.executed` outbox。
- all-or-none：任一 allocation 失败整批回滚；不写部分 refund。
- 幂等：同 case_id/command_id 返回已持久化结果；`FAILED_PERMANENT` 不再执行；不提供 `Refund/RefundOrder/RefundBatch` 公共写 API。
- 执行器不做 admission/review/release；只认 Order 命令。

## 5. 代价与运行契约

- Payment 捕获纠正需 Order 编排，增加一次 command 延迟；Order 故障时纠正积压（SLO/告警/owner 见 Spec）。
- Order 成为退款单点；需要 outbox/worker 容量、积压告警、人工队列、runbook。
- 迁移期双读不双写；旧执行路径在 cutover 后停用。

## 6. 备选与否决

- 保留 D-08 两类：双写者，无法统一审计/幂等；否决（人类选择统一）。
- Payment 拥生命周期：Order 仍拥 admission/commitment，双写；否决。
- DTM Saga/锁/fence：终态不可补偿、跨服务锁序成环；否决。
- 新建 operations 账本迁移旧表：迁移成本高，但避免双账本；接受。

## 7. 未决

0（字段/AC 见 Spec-0016 v0.2）。
