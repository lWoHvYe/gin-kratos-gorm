# Payment — as-is module contract

| 项 | 值 |
|---|---|
| status | **backfilled (draft)**；契约 B 待审 |
| owner | lead |
| version/base | v0.1 / `dff885d` |
| scope | Payment 服务：intent、callback、refund、refund batch、settlement task、refund consumer、TCC MarkPaid、outbox |
| non-goals | 不改 Order/Voice/AfterSales 状态机；不实现真实支付渠道；不把 SPEC-0002 的跨模块 AC 复制成第二权威 |
| related | SPEC-0002（payment-settlement-admission，跨模块结算/准入）；SPEC-0012/ADR-0025（refund-ops lock，pending）；ADR-0007、ADR-0013 |

## 1. 行为（must be true）

- 金额全部为整数分；不出现浮点金额。
- `CreateIntent` 以 `(order_no, amount_cent, channel)` 幂等；生产环境必须校验 Order 身份/`PENDING_PAYMENT`/`amount_cent == pay_cent`；重复创建返回首个 intent。
- `Callback` 以 `(channel, event_id)` 至多一次；重复回调是成功 no-op 且仍重试 Order 对账；同一 event_id 用于另一 payment 返回 Conflict。签名在配置 secret 时校验；secret 为空是 mock 容忍。
- Callback 状态只允许 `PENDING→SUCCEEDED/FAILED`；终态不再改变（`advance`）；成功回调记录 `captured_cent`、创建 settlement task、写 `payment.succeeded` outbox，并在返回前尝试 TCC MarkPaid（失败保留 task 供 worker 重试）。
- `Refund` 仅对 `SUCCEEDED/PARTIALLY_REFUNDED` 的 intent；金额 ≤ captured-refunded；以 `idempotency_key`（显式或 `payment_no:amount:reason`）幂等；写 refund（当前状态 `SUCCEEDED`）、更新 intent 聚合状态、写 `payment.refunded` outbox；`NonEffectiveCapture` 透传。
- `RefundOrder` 按 intent 顺序分配退款，order-level `idempotency_key` 用于重试 resume；已退部分可续；金额超过 captured 总量返回 Failed；返回首个 refund 的 refund_no/payment_no。
- `RefundBatch` 以 `(payment_no, batch_id)` 幂等；先锁 intent；items 指纹必须一致，否则 `IDEMPOTENCY_CONFLICT`；同一 `refund_id` 不同金额冲突；新老 item 混合时只对新 item 汇总更新一次 intent；任何 item 失败整批回滚（all-or-none）；已有 item 返回 `ALREADY_REFUNDED`。
- `GetRefundByKey` 以 `(payment_no, refund_id)` 读取 refund 事实；不存在返回 NotFound；`ListRefunds` 分页只读。
- Settlement worker：按 lease claim `settlement_tasks`，非 SUCCEEDED 释放；MarkPaid 失败可重试；D11 超时且库存失败时调用 Order CancelOrder 后走 cancel 退款；永久失败/重试上限进 FAILED_PERMANENT。
- Refund consumer 只执行 payment-level cancel 命令（`pay:<payment_no>:cancel` 及 legacy 映射）；其他 observe-only；金额优先用事件净额，legacy 用 Payment captured-refunded 解析，绝不使用 paid_cent；可重试错误保留消息，确定性拒绝 ack+告警。
- TCC MarkPaid：启用时通过 DTM 调 Order/Inventory/Pricing；失败映射并保留 settlement task；未启用时直调 Order MarkPaid。
- Outbox topic：`shop.payment.succeeded.v1`/`failed.v1`/`refunded.v1`；事件包含 payment_no/order_no/amount/refunded/captured/refund_id。

## 2. AC

| AC | behavior | check type | check ref | status |
|---|---|---|---|---|
| AC-P1 | intent 幂等与 Order 校验 | test | `internal/services/payment/create_intent_test.go`；`service_test.go` | 未验证 |
| AC-P2 | callback 签名/事件去重/异 payment 冲突 | test | `service_test.go`；`ac44_test.go` | 未验证 |
| AC-P3 | callback 终态不可变 | test | `service_test.go`（TestAdvance/TestNormalizeStatus） | 未验证 |
| AC-P4 | 成功 callback 建 task/outbox + MarkPaid 重试 | test | `ac44_test.go`；`settlement_task_integration_test.go` | 未验证 |
| AC-P5 | refund 资格/上限/幂等 | test | `ac39_mismatch_test.go`；`ac41_dup_test.go` | 未验证 |
| AC-P6 | refund 聚合状态 PARTIALLY/REFUNDED | test | `service_test.go`；`refund_batch_test.go` | 未验证 |
| AC-P7 | refunded 事件字段/order_refunded | test | `ac39_mismatch_test.go`；`ac41_dup_test.go` | 未验证 |
| AC-P8 | RefundOrder 多 intent 分配/续退 | test | `settlement_integration_test.go`（TestRefundOrderAllocatesAcrossCapturedIntents） | 未验证 |
| AC-P9 | RefundBatch all-or-none/指纹/并发 | test | `refund_batch_test.go`；`refund_batch_integration_test.go` | 未验证 |
| AC-P10 | GetRefundByKey/ListRefunds 只读 | test | `refund_lookup_test.go`；`refund_lookup_integration_test.go` | 未验证 |
| AC-P11 | settlement lease/重试/D11/永久失败 | test | `settlement_task_integration_test.go`；`ac47_d11_test.go` | 未验证 |
| AC-P12 | consumer cancel 命令/重试/拒绝 | test | `consumer_test.go` | 未验证 |
| AC-P13 | TCC MarkPaid/fallback | test | `tcc.go` 相关测试；`settlement_integration_test.go` | 未验证 |
| AC-P14 | 整数分/无浮点 | code+test | `internal/services/payment/**` + 金额测试 | 未验证 |
| AC-P15 | outbox 事件契约 | test | `internal/platform/events` + payment 事件测试 | 未验证 |
| AC-P16 | refund-ops lock（pending） | none | SPEC-0012/ADR-0025（未批准/未实现） | 未验证 |

## 3. 状态所有权

| 状态 | 唯一写者 |
|---|---|
| `payment_intents.status/captured_cent/refunded_cent` | Payment |
| `refunds` / `refund_batches` / `payment_callbacks` / `payment_duplicate_captures` | Payment |
| `settlement_tasks` | Payment worker |
| `payment.succeeded/failed/refunded` outbox | Payment |
| Order status / refund projection / refund admissions | Order |
| Inventory/Pricing TCC prepared | Inventory/Pricing |

## 4. 接口/事件/schema

- RPC：CreateIntent/GetIntent/GetPaymentByOrder/ListOrderIntents/Callback/Refund/RefundOrder/RefundBatch/VerifyPayment/ListRefunds/GetRefundByKey。
- 事件：`payment.succeeded`、`payment.failed`、`payment.refunded`；registry 必填字段见 `internal/platform/events/registry.go`。
- 表：`payment_intents`、`refunds`、`refund_batches`、`payment_callbacks`、`payment_duplicate_captures`、`settlement_tasks`、outbox；迁移 0001–0012。
- 错误：沿用 apperr；退款不可重试/可重试分类见 consumer。

## 5. 异常/恢复

- callback 重复：no-op + 重试 MarkPaid；不同 payment 冲突。
- refund 超退：Invalid；并发 refund：intent 行锁 + 幂等键。
- batch 部分失败：整批回滚；并发同 batch：唯一键/指纹冲突。
- settlement：lease claim、attempts、FAILED_PERMANENT；D11 cancel 后 refund。
- consumer：可重试保留消息；确定性拒绝 ack+告警；observe-only 只记录。

## 6. 兼容/回滚

- 迁移只增表/列；无破坏性变更；回滚停 worker/consumer，保留数据。
- 不改变既有 proto 字段语义；新增字段向后兼容。

## 7. 冲突与重设计（必须跟踪）

| # | 冲突 | 影响 | 重设计/实现 |
|---|---|---|---|
| C1 | refund 行创建即 `SUCCEEDED`，没有 FAILED/PENDING/CANCELLED；无法表达真实渠道失败/人工重放 | 退款状态机与 SPEC-0002 的 FAILED_PERMANENT/重试语义不一致 | `PAY-REFUND-MODEL-01`（R3）：引入 refund 生命周期/失败原因/幂等重放；迁移+worker |
| C2 | `RefundOrder` 把 order-level key 传给每个 payment；部分成功后重试可能返回既有 refund 而不补齐剩余 | 多 payment 退款可能少退/卡住 | 并入 `PAY-REFUND-MODEL-01`：order-level allocation 表/逐 payment 幂等键 |
| C3 | Payment 无 refund-ops lock；OPS-TOOL-01 的 W4 未关闭 | OPS 工具暂停 | `PAY-OPS-LOCK-01`（SPEC-0012/ADR-0025，2/2 FAIL，待重设计） |
| C4 | SPEC-0002 与本模块对 refund/callback 有交叉描述 | 双权威风险 | 本 Spec 只写 Payment 所有权；跨模块 AC 引用 SPEC-0002；`PAY-SPEC-ALIGN-01` 做引用一致性 |
| C5 | callback 签名在 secret 为空时不校验 | mock 默认可被伪造 | `PAY-CALLBACK-HARDENING-01`：生产 fail-closed/secret 必填 |
| C6 | `RefundOrder` 非 all-or-none；`RefundBatch` all-or-none | 调用方语义不一致 | `PAY-REFUND-MODEL-01` 明确两者契约 |
| C7 | `REFUND_OPS_LOCKED` 未定错误码/重试映射 | 未来锁实现会丢退款 | 并入 `PAY-OPS-LOCK-01` 重设计（Unavailable+reason） |
| C8 | `orders == nil` 时 CreateIntent/Callback 跳过 Order 校验（仅测试） | 测试路径与生产不同 | `PAY-CALLBACK-HARDENING-01`：构造函数 fail-closed 或显式 test mode |

## 8. Backfill 置信度/未知

- 高置信：intent/refund/batch/settlement/consumer 的代码+测试已核对。
- 未知（需 owner/人类）：
  - C1/C2 的真实渠道失败语义与退款生命周期；
  - C3 的锁实现方向；
  - refund batch 与 order-level refund 的最终权威（Payment vs Order）；
  - 生产 secret/签名强制。
- owner：lead；expiry 2026-12-31（C1–C8 逐项跟踪）。

## 9. 后续 delta（按优先级）

1. `PAY-REFUND-MODEL-01`（C1/C2/C6）：refund 生命周期 + 多 payment 分配；R3。
2. `PAY-OPS-LOCK-01`（C3/C7）：锁重设计；OPS-TOOL-01 依赖。
3. `PAY-CALLBACK-HARDENING-01`（C5/C8）：签名/测试模式 fail-closed。
4. `PAY-SPEC-ALIGN-01`（C4）：SPEC-0002 引用对齐、去重。

> 本 Spec 不声称 AC 已验证；AC 状态由契约 B 审查者填写。
