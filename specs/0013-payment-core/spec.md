# Payment Core — intent / callback / read APIs

> **Active draft：Payment core（intent/callback/read/outbox）仍为当前基线；refund 执行由 SPEC-0016 取代，settlement 生命周期见 SPEC-0015。**

| 项 | 值 |
|---|---|
| status | **approved 1.1（2026-12-13 human batch apply；backfill addendum；C1–C8 AC 状态仍以本表/reviewer 为准）** |
| owner | lead |
| version/base | v1.1.0 / v0.2（backfill addendum 2026-12-13） / code `e5a0de0`；Spec HEAD `e5a0de0`；2026-12-04 refund executor delta |
| scope | Payment 的 intent、channel callback、read APIs、succeeded/failed outbox；settlement task 只创建，生命周期见 0015；退款见 0016 |
| non-goals | 不执行退款（SPEC-0016）；不写 settlement 生命周期/consumer/TCC（SPEC-0015）；callback 只创建 settlement task；不复制 SPEC-0002 跨模块 AC |

## 1. 核心链路覆盖（不得遗漏）

- 创建 intent：Order 校验 → 幂等键 `(order_no, amount_cent, channel)` → 插入/PENDING → pay_url。
- channel callback：签名（配置 secret 时）→ `(channel,event_id)` 去重 → 状态迁移 → captured_cent → settlement task → outbox → 返回前 MarkPaid（失败保留 task）。
- 读：GetIntent / GetPaymentByOrder（聚合 captured/refunded，排除 non-effective）/ ListOrderIntents / VerifyPayment（TCC 三方 prepared）。
- outbox：`payment.succeeded/failed` 字段以 registry 为准；`payment.refunded` 归 SPEC-0016 executor。

### 1.1 Refund execution delta（2026-12-04）

- Payment 只执行 SPEC-0016 的 `refund.execute`：写 `payment_refund_executions` + `payment_refunds`，更新 `payment_intents.refunded_cent`，发 `refund.executed`/`refund.failed`。
- flag `REFUND_ORCHESTRATOR_ENABLED=true` 时旧 `Refund`/`RefundOrder`/`RefundBatch` fail-closed；`RunRefundConsumer` 不订阅；`refundNonEffective` 只发 `payment.correction_requested`，不移动资金。
- cutover 后 `GetPaymentByOrder` 的 refunded 事实以 `payment_refunds`/intent 投影为准；旧 `refunds` 表只作历史，不再被新路径写。

## 2. 行为

- 金额整数分；无浮点。
- `CreateIntent` 以 `(order_no,amount_cent,channel)` 幂等；生产校验 Order 用户、`PENDING_PAYMENT`、`amount_cent==pay_cent`；重复返回首个 intent。
- `Callback` 以 `(channel,event_id)` 至多一次；重复为成功 no-op 且仍重试 Order 对账；同 event_id 异 payment → Conflict。迁移以 `advance` 为准：`PENDING→SUCCEEDED/FAILED`，**允许 `FAILED→SUCCEEDED`（late success）**；`SUCCEEDED/REFUNDED` 不再变。
- 成功 callback：`captured_cent` 记录、`payment_settlement_tasks` 建/复用、写 `payment.succeeded` outbox；返回前尝试 MarkPaid，失败保留 task 由 worker 重试。
- `GetPaymentByOrder` 聚合非 non-effective 的 intents（captured/refunded），返回聚合状态；`ListOrderIntents` 返回全部 intent 不改变状态；`VerifyPayment` 只读。
- outbox 字段：succeeded/failed 含 `payment_no/order_no/amount_cent/status/user_id/channel`（以 registry 为准）；`payment.refunded` 由 SPEC-0016 executor 拥有。

## 3. AC

| AC | behavior | check type | check ref | status | 审查者/日期 |
|---|---|---|---|---|---|
| AC-C1 | intent 必填/Order 金额校验 | test | `create_intent_test.go`；`service_test.go`（必填校验）；`payment_idempotency_test.go`（幂等/并发/channel 区分） | 有引用 | reviewer-refund-domain 2026-12-04；reviewer-pay-idem-01 2026-12-05 |
| AC-C2 | callback 去重/重复 no-op/异 payment 冲突 | test | `internal/services/payment/ac44_test.go`；`service_test.go`；`payment_idempotency_test.go`（异 payment 冲突/0 副作用） | 有引用 | reviewer-refund-domain 2026-12-04；reviewer-pay-idem-01 2026-12-05 |
| AC-C3 | callback 迁移含 FAILED→SUCCEEDED | test | `service_test.go`（TestAdvance/TestNormalizeStatus） | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-C4 | 成功 callback 建 settlement task + outbox | test | `ac44_test.go`；`settlement_task_integration_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-C5 | GetPaymentByOrder 聚合/排除 non-effective；cutover 后 refunded 以 `payment_refunds` 为准，旧 intent 投影只读 | test | `settlement_integration_test.go`；`refund_executor_test.go`；`ac39_mismatch_test.go`（旧直退 refs，cutover 后需重验） | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-C6 | ListOrderIntents 返回全部状态 | test | `list_order_intents_integration_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-C7 | succeeded/failed outbox 字段集 | test | `ac_c7c8_test.go`（TestAC_C7OutboxFields + TestAC_C7OutboxRowFields，succeeded/failed 全字段与持久化 outbox row） | 已验证 | reviewer-c7c8 2026-12-06 |
| AC-C8 | GetIntent/VerifyPayment 只读 | test | `ac_c7c8_test.go`（TestAC_C8GetIntentAndVerifyPaymentReadOnly，DB 快照 + Order 写端口断言） | 已验证 | reviewer-c7c8 2026-12-06 |

## 4. 所有权

| 状态/表 | 唯一写者 |
|---|---|
| `payment_intents` | Payment |
| `payment_callbacks` | Payment |
| `payment.succeeded/failed` outbox | Payment |
| `payment_settlement_tasks`（创建） | Payment callback（后续 lease/finish 归 0015） |
| Order status / 对账 | Order |
| TCC prepared | Order/Inventory/Pricing |

## 5. 异常/恢复

- callback 重复：no-op + 重试 MarkPaid；异 payment 冲突。
- callback 持久化失败：RPC 返回错误，由渠道重试；不 ack。
- MarkPaid 失败：保留 settlement task；worker 重试（0015）。
- 读 API 无写。

## 6. 兼容/回滚

- 迁移 0001–0012 非纯增量（0002/0012 删/重建 refunds 唯一键、0004 DROP dtm_barrier）；本 Spec 不回滚这些。
- 不改变 proto 字段语义。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| C1 | ~~`CreateIntent` 幂等/并发无直接测试；AC-C1 仅覆盖必填/金额~~ **已关闭 2026-12-05（`PAY-IDEM-EVIDENCE-01`）**：`payment_idempotency_test.go` 覆盖幂等/并发/channel 区分 | — |
| C2 | ~~异 payment event_id 冲突无测试（AC-C2 部分）~~ **已关闭 2026-12-05（`PAY-IDEM-EVIDENCE-01`）**：`payment_idempotency_test.go` 覆盖冲突且 0 settle/outbox 副作用 | — |
| C3 | ~~GetIntent/VerifyPayment 行为测试仍缺（AC-C8）；AC-C7 全字段仍缺~~ **已关闭 2026-12-06（PAY-C7C8-01）**：`ac_c7c8_test.go` 覆盖 C7 unit + 持久化 outbox row、C8 GetIntent/VerifyPayment DB 只读（真实 MySQL PASS） | — |
| C4 | `orders==nil` 测试模式跳过 Order 校验；生产 cmd 必注入 | lead/2026-12-31 |
| C5 | dev/mock secret 可空；非 dev 已强制 | lead/2026-12-31 |

## 8. ADR

- 无新 ADR：as-is 回填，不引入不可逆/跨服务/迁移决策。

## 9. 引用

- 跨模块：SPEC-0002 AC-39/41/43/44/45/47（不复制）。
- Refund execution：SPEC-0016；Settlement：SPEC-0015。
- cutover 后 GetPaymentByOrder 的 refunded 读路径以 `payment_refunds` 为准。

## 10. Module contract addendum（backfill 2026-12-13）

> 仅补 payment core/refund-executor 横切 as-is 契约；0016 仍为 `approved 1.0 + amendment proposed`，不是本 addendum 的 authority；F10/F11/F22/F31 仅 cross-ref。settlement/TCC replay 归 0015。

### 10.1 Ownership

| 事实 | 唯一 writer | 只读消费者 | authority |
|---|---|---|---|
| `payment_intents.status/captured/refunded` | Payment callback/refund executor/legacy `Refund` | Order/AfterSales | 0013 C1/C2/C4 |
| `payment_callbacks` | Payment Callback | Payment | 0013 C2 |
| `payment_refunds/executions` | Payment ExecuteRefundCase | Order/AfterSales | 0016 cross-ref（not authority）；P1/P3 |
| `payment_refund_batches` | legacy `RefundBatch` (flag-off) | Order/Admin | 0016 cross-ref |
| `payment_duplicate_captures` | Payment callback; `refundNonEffective`; `refund_case_updated_consumer` | recon/BFF | 0013 C4 |
| `refunds` (legacy) | legacy Refund/RefundOrder/RefundBatch (flag off) | Admin/BFF | 0013/0015 legacy |
| `outbox_events/dead_letters` | same tx | Order/AfterSales | 0013 C7 |

### 10.2 Event matrix

| Event | Producer | Consumer | same-tx/durable |
|---|---|---|---|
| `shop.payment.succeeded.v1` | Payment callback | none in repo（external/Order not subscribed） | outbox |
| `shop.payment.failed.v1` | Payment callback | none in repo | outbox |
| `shop.payment.refunded.v1` | executor + legacy flag off | Order | outbox |
| `shop.refund.executed.v1` | Payment ExecuteRefundCase | Order | outbox |
| `shop.refund.failed.v1` | Payment ExecuteRefundCase | Order | outbox |
| `shop.refund.correction_requested.v1` | Payment non-effective | Order | outbox |
| `shop.refund.execute.v1` | Order | Payment | durable |
| `shop.refund.case_updated.v1` | Order | Payment, AfterSales | durable |
| `shop.order.refund_requested.v1` (legacy) | Order | Payment legacy consumer（flag off） | durable |

### 10.3 Idempotency

| Operation | Key/guard |
|---|---|
| CreateIntent | `(order_no, amount_cent, channel)` |
| Callback | `(channel,event_id)` unique; intent status CAS |
| Refund execute | `(case_id, command_id)`; `payment_refunds` `(case_id,payment_no)` |
| Legacy refund | `(payment_no, amount_cent, reason)`/order-level idempotency |
| Outbox | same tx + event id |

### 10.4 Interface/exception

- PaymentService methods as proto; settlement replay fields live in 0015.
- Callback duplicate: no double capture/task; refund execute atomic all-or-none; UNKNOWN read-only reconcile; outbox DLQ alert; flag-off legacy path drains on cutover.

### 10.5 AC（状态由审查者写）

| AC | behavior | type | check ref | status | authority |
|---|---|---|---|---|---|
| P1 | intent/callback/refund/outbox ownership + idempotency | test/contract | `payment/payment_idempotency_test.go`; `ac44_test.go`; `ac_c7c8_test.go`; `refund_executor_test.go` `TestExecuteRefundCaseAtomic`; `scripts/check-refund-writers.sh` | 有引用 | 0013 C1/C2/C4/C7 |
| P2 | event matrix (all subjects) | test/contract | `refund_execute_consumer_test.go`、`refund_case_updated_nats_test.go`、`refund_executor_test.go`；`payment.succeeded/failed` no consumer test | 未验证（Payment/2026-12-31） | 0013 |
| P3 | callback/refund execute/legacy idempotency | test | `payment_idempotency_test.go`；`refund_batch_integration_test.go` `TestRefundBatchReplayIsIdempotent`；`refund_consumer_flag_test.go` `TestRunRefundConsumerFlagOnDoesNotSubscribe` | 有引用 | 0013 C2；0016 cross-ref |

### 10.6 Known gaps

| Gap | owner/expiry |
|---|---|
| `SPEC-0016:55` `payment_refunds` unique includes `item_id`; migration/code use `(case_id,payment_no)` | lead/Payment, 2026-12-31 |
| 0016 planned refs missing / amendment proposed vs code implemented | lead/Payment, 2026-12-31 |
| P2 `payment.succeeded/failed` no consumer test | Payment, 2026-12-31 |

### 10.7 State transitions（as-is）

| State | Trigger | Guard | Next | Writer | Error |
|---|---|---|---|---|---|
| `payment_intents.status=PENDING` | channel success | signature/event unique | `SUCCEEDED` | Payment callback | duplicate event no-op |
| `payment_intents.status=PENDING` | channel fail | signature/event unique | `FAILED` | Payment callback | duplicate event no-op |
| `payment_intents.status=SUCCEEDED` | refund executor/legacy refund | amount ≤ captured | `PARTIALLY_REFUNDED`/`REFUNDED` | Payment | insufficient remaining |
| `payment_intents.status=PARTIALLY_REFUNDED` | further refund | amount ≤ remaining | `PARTIALLY_REFUNDED`/`REFUNDED` | Payment | insufficient remaining |
| `refunds` (legacy) | legacy Refund/RefundOrder/RefundBatch | flag off; idempotency | row terminal | Payment legacy | flag on fail-closed |
| `payment_refund_executions` | ExecuteRefundCase | case/command id unique | `PENDING→SUCCEEDED/FAILED_PERMANENT`；`UNKNOWN` 只读对账 | Payment | atomic all-or-none |

> `payment_intents.status` never moves back to PENDING after SUCCEEDED/FAILED; callback duplicate is idempotent, not a transition.

### 10.8 Event/error contract

**Delivery semantics**: outbox same tx; at-least-once relay; no ordering guarantee; consumers idempotent by event id/domain key; retry then DLQ + alert; `.v1` additive payloads.

| Event | Required payload | Idempotency |
|---|---|---|
| `payment.succeeded/failed` | payment_no,order_no,user_id,amount_cent,channel,status | event id/channel event |
| `payment.refunded` | refund_no,refund_id,payment_no,order_no,user_id,amount_cent,refunded_cent,order_refunded_cent,captured_cent,reason,channel,status,idempotency_key,non_effective_capture | refund_id/idempotency_key |
| `refund.executed/failed` | case_id,order_no,command_id,state,refund_nos/reason | (case_id,command_id) |
| `refund.correction_requested` | order_no,payment_no,amount_cent,reason | payment_no/correction id |

**Error taxonomy**

| Code/message | Condition | Caller action |
|---|---|---|
| `IDEMPOTENCY_CONFLICT` | same key/different items/amount | reject; no write |
| `ITEM_CONFLICT` | batch item set mismatch | reject whole batch |
| `BATCH_UNAVAILABLE` | payment DB unavailable/flag off | retry/read-only; no money |
| `INSUFFICIENT_REMAINING` | refund > remaining captured | reject; no partial write |
| `REFUND_EXECUTION_NOT_RETRYABLE` | execution succeeded/non-retryable state | read/reconcile |
| `DUPLICATE_PAYMENT` | order settled by another payment | no second settlement |

### 10.9 Behavior AC（状态由审查者写）

| AC | behavior (pre/post/error) | check ref | status | authority |
|---|---|---|---|---|
| P5 | Callback `(channel,event_id)` duplicate no-op; same payment status transition only forward; different amount/event conflict | `payment/payment_idempotency_test.go`；`payment/ac_c7c8_test.go` | — | 0013 §10.7 |
| P6 | Refund batch all-or-none; same batch_id same items idempotent; different items `IDEMPOTENCY_CONFLICT`; amount > remaining `INSUFFICIENT_REMAINING` no row | `payment/refund_batch_integration_test.go` | — | 0013 §10.8 |
| P7 | Refund execution `(case_id,command_id)` unique; atomic refund rows/outbox; terminal failure `REFUND_EXECUTION_NOT_RETRYABLE`, no double money | `payment/refund_executor_test.go`；`payment/refund_execute_consumer_test.go` | — | 0013 §10.8 |
