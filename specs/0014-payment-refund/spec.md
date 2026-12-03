# Payment Refund — Refund / RefundOrder / RefundBatch

> **Historical：被 SPEC-0016/ADR-0026 取代（2026-12-03 批准）；本文件保留为历史回填。**

| 项 | 值 |
|---|---|
| status | historical（refund 生命周期由 SPEC-0016 取代，2026-12-03） |
| owner | lead |
| version/base | v0.1 / code `5652f83`；Spec HEAD `f41e5ff` |
| scope | Payment 退款事实与批量退款：Refund、RefundOrder、RefundBatch、退款读取、退款 outbox |
| non-goals | 不写 intent/callback 生命周期（0013）；但 Refund 更新 `payment_intents.refunded_cent/status`；不写 settlement/consumer（0015）；不拥有 Order 的 refund_batches/applications |

## 1. 核心链路覆盖

- 单笔 Refund：资格 → 上限 → 幂等键 → 插入 refund → intent 聚合状态 → `payment.refunded` outbox。
- RefundOrder：必须 key → 按 intent 顺序分配 → 部分已退 resume → 返回首 refund。
- RefundBatch：锁 intent → 指纹/expected_total → 老 item 复用 → 新 item 整批写 → 一次聚合更新 → 整批回滚或成功。
- 非生效/dup/mismatch/cancel 退款：`refundNonEffective` 写 `pay:<payment_no>:<reason>`。
- 读取：GetRefundByKey、ListRefunds。

## 2. 行为

- 金额整数分。
- `Refund` 仅 `SUCCEEDED/PARTIALLY_REFUNDED`；amount ≤ captured-refunded；key 显式或 `payment_no:amount:reason`；refund 行当前 `SUCCEEDED`；更新 intent `PARTIALLY_REFUNDED/REFUNDED`；写 refunded outbox（含 refunded/captured/order_refunded/refund_id）。
- `RefundOrder` **必须带 `idempotency_key`**（无 key Invalid/零写，`PAY-REFUND-ORDER-FIX-01`）；按 intents 顺序分配；order-level key 用于 resume；部分已退继续；金额超过 captured → Failed；返回首个 refund。接受但忽略 `goods_cent/freight_cent/rule_id`（当前事实）。
- `RefundBatch` `(payment_no,batch_id)` 幂等；锁 intent；items 指纹不含 expected_total；`expected_total_cent` 与 items 和不一致 → `BATCH_SUM_MISMATCH`；同 refund_id 异金额 → Conflict；已有 item `ALREADY_REFUNDED`；新老混合一次聚合更新；任一失败整批回滚；错误 reason 枚举以 Spec §2.1 为准（不指向源码）。
- `GetRefundByKey` 按 `(payment_no,refund_id)`；`ListRefunds` 分页只读（无测试）。

## 2.1 RefundBatch reason 枚举

`INVALID_BATCH`、`BATCH_SUM_MISMATCH`、`INSUFFICIENT_REMAINING`、`IDEMPOTENCY_CONFLICT`、`ITEM_CONFLICT`、`BATCH_UNAVAILABLE`、`PAYMENT_NOT_REFUNDABLE`、`BATCH_STATE_INVALID`。

## 3. AC

| AC | behavior | check type | check ref | status |
|---|---|---|---|---|
| AC-R1 | Refund 资格/上限/幂等 | test | 直接 Refund 无测试；`ac39_mismatch_test.go`/`ac41_dup_test.go` 仅 non-effective 路径（未验证） | — |
| AC-R2 | intent 聚合 PARTIALLY/REFUNDED | test | 无 PARTIALLY 直接断言；`refund_batch_test.go` 仅全额 REFUNDED（未验证） | — |
| AC-R3 | refunded outbox 字段/order_refunded | test | `ac39_mismatch_test.go`；`ac41_dup_test.go` | — |
| AC-R4 | RefundOrder key 必填/零写 | test | `service_test.go`（TestRefundOrderRequiresIdempotencyKey） | — |
| AC-R5 | RefundOrder 多 intent 分配/部分续退 | test | `settlement_integration_test.go`（分配+同 key 全量重试；部分续退未验证） | — |
| AC-R6 | RefundBatch all-or-none/指纹/expected_total | test | `refund_batch_test.go`；`refund_batch_integration_test.go` | — |
| AC-R7 | GetRefundByKey 只读 | test | `refund_lookup_test.go`；`refund_lookup_integration_test.go` | — |
| AC-R8 | ListRefunds 分页 | test | 无测试（未验证） | — |

## 4. 所有权

| 状态/表 | 唯一写者 |
|---|---|
| `refunds` | Payment |
| `payment_intents.refunded_cent/status`（退款更新） | Payment（Refund） |
| `payment_duplicate_captures` | Payment（refundNonEffective） |
| `payment_refund_batches` | Payment |
| `refund_batches`/`refund_applications` | Order（TCC 批次账本） |
| `payment.refunded` outbox | Payment（本 Spec） |

## 5. 异常/恢复

- 超退：Invalid/`INSUFFICIENT`；并发：intent 行锁 + 唯一键。
- batch 部分失败：整批回滚；并发同 batch：唯一键/指纹冲突。
- RefundOrder 部分失败：已退 payment 保留；重试带同 key resume；跨 payment all-or-none 未实现（gap）。
- 本地持久化失败：RPC 错误，调用方重试；不 ack（Refund 是 RPC）。

## 6. 兼容/回滚

- 无新迁移；`PAY-REFUND-ORDER-FIX-01` 为 API 行为收紧（无 key 拒绝），生产调用方已带 key。
- 回滚停调用方；已写 refund 不可回滚。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| R1 | refund 行创建即 SUCCEEDED；真实渠道失败未建模 | `PAY-REFUND-MODEL-01`（R3，未启动）/2026-12-31 |
| R2 | RefundOrder 跨 payment all-or-none 未实现；部分失败保留已退 | lead/2026-12-31 |
| R3 | `goods_cent/freight_cent/rule_id` 被接受但忽略，新 refund 列保持 0 | lead/2026-12-31 |
| R4 | ListRefunds 无测试 | lead/2026-12-31 |
| R5 | RefundOrder key 收紧先于契约 B；需独立 code B | lead/2026-12-31 |

## 8. ADR

- 无新 ADR：as-is + 已记录的 key 收紧；C1 真实生命周期另立 ADR。

## 9. 引用

- 跨模块：SPEC-0002 AC-39/41/43；Core：0013；Settlement：0015。
