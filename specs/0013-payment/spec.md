# Payment — as-is module contract（thin）

| 项 | 值 |
|---|---|
| status | **backfilled (draft)**；契约 B 待审 |
| owner | lead |
| version/base | v0.2 / `e2cda9a` |
| scope | Payment 服务自有状态：intent、callback、refund、payment refund batch、settlement task、refund consumer、TCC MarkPaid、outbox |
| non-goals | 不拥有 Order status/refund projection/admission；不复制 SPEC-0002 的跨模块 AC；不实现真实渠道 |
| cross-module | **跨模块结算/准入 AC 只以 SPEC-0002 为准**（AC-39/41/43/44/45/47 等）；本 Spec 只写 Payment 所有权与模块内不变量 |

## 1. 行为（Payment-owned）

- 金额整数分；无浮点。
- `CreateIntent` 以 `(order_no, amount_cent, channel)` 幂等；生产校验 Order 身份/`PENDING_PAYMENT`/`amount_cent==pay_cent`；重复返回首个。
- `Callback` 以 `(channel,event_id)` 至多一次；重复 no-op 且仍重试 Order 对账；同 event_id 异 payment → Conflict。状态迁移以 `advance` 为准：`PENDING→SUCCEEDED/FAILED`，**允许 `FAILED→SUCCEEDED`（late success）**，终态 `SUCCEEDED/REFUNDED` 不再变。成功记录 `captured_cent`、建 settlement task、写 `payment.succeeded`，返回前尝试 MarkPaid（失败保留 task）。
- MarkPaid 永久失败/订单已取消/已被另一 payment 结算：Payment 走 `refundNonEffective`（dup/cancel/mismatch）退款；mismatch 由 `payment_duplicate_captures` 记录。
- `Refund` 仅 `SUCCEEDED/PARTIALLY_REFUNDED`；金额 ≤ captured-refunded；`idempotency_key` 显式或 `payment_no:amount:reason`；写 refund（当前 `SUCCEEDED`）、聚合 intent 状态、`payment.refunded` outbox。
- `RefundOrder` **必须带 `idempotency_key`**（`PAY-REFUND-ORDER-FIX-01`）；按 intent 顺序分配，order-level key 重试 resume；返回首个 refund；无 key → Invalid/零写。
- `RefundBatch` 以 `(payment_no,batch_id)` 幂等；锁 intent；指纹（items+expected_total）不一致 → `IDEMPOTENCY_CONFLICT`；同 refund_id 异金额冲突；新老 item 混合一次聚合更新；任一失败整批回滚；已有 item `ALREADY_REFUNDED`；错误 reason 枚举见 `refund_batch.go`。
- `GetRefundByKey` 按 `(payment_no,refund_id)` 读 refund；`ListRefunds` 分页只读（无测试）。
- Settlement task：lease claim；非 SUCCEEDED 释放；MarkPaid 可重试；D11 超时且库存失败 → Order CancelOrder + cancel 退款；attempts 上限 → FAILED_PERMANENT。
- Consumer 只执行 payment-level cancel 命令；其他 observe-only；金额用事件净额，legacy 用 captured-refunded，绝不用 paid_cent；可重试保留，确定性拒绝 ack+告警。
- TCC MarkPaid：默认启用；seckill 订单跳过 Pricing 消费；失败映射并保留 task；未启用直调 Order MarkPaid。
- Outbox：`payment.succeeded/failed` 只含 payment_no/order_no/amount/status；`payment.refunded` 另含 refunded/captured/refund_id；以 registry 为准。

## 2. AC（Payment-owned；跨模块见 SPEC-0002）

| AC | behavior | check type | check ref | status |
|---|---|---|---|---|
| AC-P1 | intent 幂等/Order 校验 | test | `create_intent_test.go`；`service_test.go` | — |
| AC-P2 | callback event 去重/异 payment 冲突 | test | `service_test.go`；`ac44_test.go` | — |
| AC-P3 | callback 迁移含 FAILED→SUCCEEDED | test | `service_test.go`（TestAdvance/TestNormalizeStatus） | — |
| AC-P4 | refund 资格/上限/幂等 | test | `ac39_mismatch_test.go`；`ac41_dup_test.go` | — |
| AC-P5 | refund 聚合状态 | test | `service_test.go`；`refund_batch_test.go` | — |
| AC-P6 | RefundBatch all-or-none/指纹 | test | `refund_batch_test.go`；`refund_batch_integration_test.go` | — |
| AC-P7 | RefundOrder 必须 key + 多 intent 分配 | test | `service_test.go`（TestRefundOrderRequiresIdempotencyKey）；`settlement_integration_test.go` | — |
| AC-P8 | GetRefundByKey 只读；ListRefunds 未验证 | test | `refund_lookup_test.go`；`refund_lookup_integration_test.go` | — |
| AC-P9 | settlement lease/重试/D11/永久失败 | test | `settlement_task_integration_test.go`；`ac47_d11_test.go` | — |
| AC-P10 | consumer cancel 命令/重试/拒绝 | test | `consumer_test.go` | — |
| AC-P11 | TCC MarkPaid/seckill skip/fallback | test | `tcc.go`（无直接行为测试，`TestTCCConfiguration` 仅配置） | — |
| AC-P12 | outbox 事件字段 | test | `internal/platform/events/events_test.go` + payment 事件测试 | — |
| AC-P13 | GetIntent/GetPaymentByOrder/ListOrderIntents/VerifyPayment 只读 | test | `list_order_intents_integration_test.go`；`settlement_integration_test.go` | — |
| AC-P14 | MarkPaid 失败退款链（mismatch/cancel/dup） | test | `ac39_mismatch_test.go`；`ac47_d11_test.go` | — |

> 跨模块：SPEC-0002 AC-39（mismatch）、AC-41（dup）、AC-43（cancel identity）、AC-44（callback idempotency）、AC-45（settlement）、AC-47（D11）保持权威；本 Spec 不复制其 AC 文本。

## 3. 状态所有权

| 状态/表 | 唯一写者 |
|---|---|
| `payment_intents` | Payment |
| `refunds` / `payment_refund_batches` / `payment_callbacks` / `payment_duplicate_captures` | Payment |
| `payment_settlement_tasks` | Payment worker |
| `payment.*` outbox | Payment |
| `refund_batches` / `refund_applications`（TCC 批次账本） | Order（TCC 发起方） |
| `orders.status` / refund projection / admissions | Order |
| TCC `prepared/confirm/cancel` | Order/Inventory/Pricing 各自 |

## 4. 接口/schema

- RPC：CreateIntent/GetIntent/GetPaymentByOrder/ListOrderIntents/Callback/Refund/RefundOrder/RefundBatch/VerifyPayment/ListRefunds/GetRefundByKey。
- 表：`payment_intents`、`payment_callbacks`、`refunds`、`payment_refund_batches`、`payment_duplicate_captures`、`payment_settlement_tasks`、outbox；迁移 0001–0012。
- 事件 registry：`internal/platform/events/registry.go`。

## 5. 异常/恢复

- callback 重复/异 payment；refund 超退/并发；batch 整批回滚；settlement lease/D11/FAILED_PERMANENT；consumer 重试/拒绝/observe-only；TCC DTM 失败映射。
- 本地持久化失败不 ack：由 consumer/task 机制保证；本 Spec 标记为待补证据（AC-P9/P10）。

## 6. 兼容/回滚

- 迁移 0001–0012 含历史破坏性变更（0002/0012 删除/重建 refunds 唯一键、0004 DROP `dtm_barrier`）；不是纯增量；回滚不能仅靠停 worker。
- 当前分支不回滚这些迁移；新 change 必须显式评估。

## 7. 冲突/已知缺口

| # | 事实/缺口 | 影响 | 处理 |
|---|---|---|---|
| C1 | Payment refund 行创建即 `SUCCEEDED`，无 PENDING/FAILED/CANCELLED；真实渠道失败未建模 | 与真实渠道/人工重放不同 | `PAY-REFUND-MODEL-01`（R3，未启动）；owner lead/2026-12-31 |
| C2 | RefundOrder 无 key 曾可超退 | 资金 | **已修** `PAY-REFUND-ORDER-FIX-01`（强制 key）；跨 payment all-or-none 仍缺 |
| C3 | Payment 无 refund-ops lock；OPS-TOOL-01 W4 未关闭 | OPS 工具暂停 | `PAY-OPS-LOCK-01`（SPEC-0012/ADR-0025 2/2 FAIL，待重设计）；owner lead/2026-12-31 |
| C4 | SPEC-0002 与本模块交叉 | 双权威 | 本 Spec 仅 Payment-owned；跨模块 AC 链接 SPEC-0002；无独立 delta |
| C5 | dev/mock 下 callback secret 可空；非 dev 配置已强制 | 仅 dev 可伪造 | `PAY-CALLBACK-HARDENING-01` 仅收敛 dev/test 路径；owner lead/2026-12-31 |
| C6 | RefundOrder key 必填；RefundBatch all-or-none；直接 Refund 逐笔 | 调用方语义差异 | 已在行为中写明；无 delta |
| C7 | `REFUND_OPS_LOCKED` 未实现 | 未来锁 | SPEC-0012 已定义 Unavailable+reason；随 C3 |
| C8 | `orders==nil` 测试跳过 Order 校验 | 测试/生产差异 | 测试模式；生产 cmd 必注入；`PAY-CALLBACK-HARDENING-01` 收敛 |

- 逐项 owner/expiry：C1/C3/C5/C7 lead/2026-12-31；C2 已修；C4/C6/C8 已收敛。

## 8. ADR

- **无新 ADR**：本 change 是 as-is 回填，不引入不可逆/跨服务/迁移决策。已修 C2 的行为由 `PAY-REFUND-ORDER-FIX-01` 记录；C1/C3 另立时再写 ADR。

## 9. Backfill 置信度

- 高：intent/callback/refund/batch/settlement/consumer 代码+测试已核对。
- 中：TCC MarkPaid（无直接行为测试）、ListRefunds（无测试）、MarkPaid 失败退款链的完整负例。
- 未知：真实渠道失败生命周期（C1）、refund-ops lock 方向（C3）。
