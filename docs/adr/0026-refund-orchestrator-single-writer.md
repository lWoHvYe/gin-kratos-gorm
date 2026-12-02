# ADR-0026 — Refund Orchestrator：Order 单一写者 + Payment 幂等执行器

| 项 | 值 |
|---|---|
| Status | **Proposed（R3 设计；待契约 B + 人类批准）** |
| Change ID | `REFUND-DOMAIN-01` |
| Tier | L2（资金/状态机/跨服务恢复/权限） |
| Base | `e84db56`（Payment backfill 之后） |
| Supersedes | ADR-0015 / ADR-0025 / SPEC-0012（refund-ops lock 与 DTM/outbox 的混合设计）；0013–0015 的 refund/settlement 部分在新 Spec 批准后降为历史 |
| Related | SPEC-0001（履约拆分）、SPEC-0002（结算/准入）；新 Spec `0016-refund-orchestrator` |

## 0. 问题（为什么反复 fallback）

过去把退款拆成 Order/Payment/AfterSales 三个写者，再试图用 DTM Saga、跨服务锁、重读/fence 拼一致性。结果是：
- 终态动作不可补偿，Saga 只能“假回滚”或留部分提交；
- Payment↔AfterSales 锁顺序反向，fence 无法跨服务原子；
- 同一退款事实被多张表/多个 worker 写，失败语义（ack/retry/UNKNOWN）各写各的；
- 每次补丁修一个窗口，另一个窗口出现。

根因不是某个锁，而是**没有单一写者**。

## 1. 决策

### 1.1 单一写者

- **Order 是退款操作（RefundOperation）的唯一写者**：`refund_operations` + `refund_allocations` 聚合；所有状态迁移只经 Order 命令 + version CAS。
- **Payment 是幂等执行器**：只执行 `ExecuteRefund(command_id, ...)`，写自己的 execution fact（`payment_refunds`/attempts），**不拥有退款业务生命周期**，不决定 abandon/release/review。
- **AfterSales/TCC/Legacy/OPS 只提交命令**给 Order；不直接调用 `Payment.Refund` 决定退款生命周期。
- Payment 的非生效捕获纠正（dup/mismatch/cancel correction）仍由 Payment 拥有，因为它们不是“退款申请”，而是捕获纠正；但必须通过 Order 的 correction 命令或明确的只读事实接口，避免双写。

### 1.2 一致性

- Order 命令 + outbox（`refund.execute`/`refund.cancel`）投递到 Payment；Payment 以 `command_id` 幂等执行并回写 `refund.executed` 事件。
- **不使用 DTM Saga**、不使用跨服务锁/fence；不做自动补偿。
- 失败分类：
  - `RETRYABLE`：同 command_id 有界重试；不改变终态。
  - `TERMINAL`：Order 置 `FAILED_PERMANENT`；ack + 告警 + 人工队列。
  - `UNKNOWN`：结果事件丢失/执行器不可达；Order 以 command_id 查询 Payment 事实，仍不可判定则 `UNKNOWN` + 人工，不自动退款/释放。
- `ack` 规则：只有业务状态已持久化为终态/人工队列后才 ack；不得把“临时错误”ack 掉。

### 1.3 生命周期（Order 聚合）

```
REQUESTED -> REVIEW_REQUIRED -> (re-arm) -> PENDING_ADMISSION -> ADMITTED -> EXECUTING
          -> SUCCEEDED | FAILED_PERMANENT | CANCELLED | UNKNOWN
ADMITTED/EXECUTING --abandon--> CANCELLED（仅执行前/未成功）
REVIEW_REQUIRED/FAILED_PERMANENT --AC-62 授权--> RELEASED（只释放额度，不退款）
```

- 状态迁移只经 Order 命令 + `version` CAS；不允许 worker 直接改。
- `EXECUTING` 后 abandon/re-arm 拒绝；`SUCCEEDED` 终态不可重开；release 不改 admission/permit/group。
- 部分成功：`refund_allocations` 逐 payment 记录；操作级 all-or-none 由 Order 判定；batch 同一 `refund_operation_id`。

### 1.4 OPS 动作

- re-arm/abandon/release 是 Order 命令（`ReviewCommand`），与自动路径同一聚合、同一 version CAS；不需要 Payment 锁。
- 授权/审批/审计：`refund_operations` 上的 `authorization_id/operator/authorizer/reviewer/ticket/owner_approval_ref/expires_at`；两阶段审批，金额 ≥100000 第二复核。
- Payment 执行前 Order 已 CAS 到 `EXECUTING`；并发的 abandon/re-arm 会 CAS 失败，因此不存在“退款成功后又 abandon”的窗口。
- release 只做额度 `RESERVED→RELEASED`，不触发 Payment；Payment 若已退款成功，Order 依据 execution fact 拒绝 release。

### 1.5 幂等

- 所有命令有 `command_id`（= refund_operation_id + action + attempt）；Payment `(payment_no, command_id)` 唯一。
- Order `refund_operations` 以 `refund_id` 唯一；`refund_allocations` 以 `(refund_id, payment_no)` 唯一。
- 重试同 command_id；不同 command_id 不得重复扣款。

## 2. 备选与否决

- **DTM Saga**：终态不可补偿，否决（ADR-0015/0025 已 2/2 FAIL）。
- **Payment 拥有退款生命周期**：Order 仍拥 admission/commitment，双写；否决。
- **跨服务锁/fence**：无法原子、锁序成环；否决。
- **仅重读/接受窗口**：不能防资金竞态；否决。

## 3. 后果

- 需要重写 Payment 的 `Refund/RefundOrder/RefundBatch` 为执行器接口；Order 新增 `refund_operations/refund_allocations` 与命令 handler；AfterSales/TCC/legacy 改为提交命令。
- 现有 SPEC-0002 的 AC-39/41/43/44/45/47 需要映射/重写；ADR-0015/0025/SPEC-0012 撤回或标 superseded。
- 迁移：新表/命令表/outbox；旧 `refunds` 保留为 execution facts，历史回填。
- 代码可重新生成；先 Spec/ADR 批准，再实现/迁移。

## 4. 未决

0（本 ADR 只定架构方向；RefundOperation 字段/AC 在新 Spec 定义）。
