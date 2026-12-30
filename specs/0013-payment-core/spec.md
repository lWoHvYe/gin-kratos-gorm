# Payment Core — intent / callback / read APIs

> **Active draft：Payment core（intent/callback/read/outbox）仍为当前基线；refund 执行由 SPEC-0016 取代，settlement 生命周期见 SPEC-0015。**

| 项 | 值 |
|---|---|
| status | **approved 1.2（2026-12-30 SPEC-0037 Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`；C1–C8 AC 状态仍以本表/reviewer 为准；PAYCHAN-01..05 见 §3.1）** |
| owner | lead |
| version/base | v1.2.0 / v0.2（backfill addendum 2026-12-13） / code `e5a0de0`；Spec HEAD `e5a0de0`；2026-12-04 refund executor delta；2026-12-30 SPEC-0037 production gate |
| release | `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`（human 2026-12-30；SPEC-0037 partial merge；production payment unavailable until a real-provider change） |
| scope | Payment 的 intent、channel callback、read APIs、succeeded/failed outbox；settlement task 只创建，生命周期见 0015；退款见 0016 |
| non-goals | 不执行退款（SPEC-0016）；不写 settlement 生命周期/consumer/TCC（SPEC-0015）；callback 只创建 settlement task；不复制 SPEC-0002 跨模块 AC |

> **2026-12-30 v1.2.0 partial merge（SPEC-0037 / Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`）**：合入生产支付启动门禁。本 build 无真实 payment provider；非 `dev` 的 `payment`、`gateway`、`seckill` 在 `config.Load` fail-fast，不监听、不创建 mock intent；`dev` 保留 mock。启动服务身份固定为不可变命令入口/`Load(service)` 实参，etcd/配置 `service` 标签不能绕过门禁或既有 payment/seckill secret 检查；既有 `PAYMENT_MOCK_ENABLED`/`PAYMENT_SECRET`/`SECKILL_TOKEN_SECRET` 校验保持语义与优先级。既有非 dev 旧实例不被启动门禁停止，必须由运维在发布前/随发布停止、排空并移除；无真实 provider 时生产支付明确不可用，真实 provider 需新 Spec/ADR。PAYCHAN-01..05 见 §3.1；完整 Release record 见 §11；gateway/seckill canonical 的 partial merge 见各自 Spec。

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
- 生产启动门禁（2026-12-30 SPEC-0037）：本 build 无真实 payment provider。非 `dev` 的 `payment`、`gateway`、`seckill` 启动在 `config.Load` fail-fast，错误必须含不可变入口服务名、`APP_ENV`、`no production payment provider` 和 mock 仅 dev 的说明，并发生在监听/服务资源/DB/Redis/NATS/worker/payment intent 前；`dev` 保留 mock。启动身份只来自不可变入口/`Load(service)` 实参，etcd/配置 `service` 标签仅作日志/展示，不能绕过门禁或既有 payment/seckill secret 范围检查。既有 `PAYMENT_MOCK_ENABLED`/`PAYMENT_SECRET`/`SECKILL_TOKEN_SECRET` 校验保持语义与优先级。启动门禁只阻止新进程，不停止旧的非 dev 实例；运维必须在发布前/随发布 stop/drain/remove 旧实例。真实 provider 接入需新 Spec/ADR；在此之前生产支付明确不可用。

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

### 3.1 生产支付启动门禁 AC（current，2026-12-30 从 SPEC-0037 合入）

以下为当前生产支付启动门禁的 canonical AC；状态/check refs/审查者来自 SPEC-0037 的独立 CODE-REVIEW R2（`reviewer-payment-codereview`，2026-12-30；PRE-REVIEW R1 FAIL 由 R2 PASS 关闭，CODE-REVIEW R1 FAIL 文档 B1 由 R2 PASS 关闭）。Release = `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`。PAYCHAN-01..04 由 CODE-REVIEW R2 记为已验证；PAYCHAN-05 在本 Release record/canonical merge 写入后经同一独立审查者 post-Release 确认，最终为已验证。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| PAYCHAN-01 非 dev 的 payment/gateway/seckill 在既有 mock/secret 校验通过、otherwise-valid 配置下因无真实 provider 启动 fail-fast；在监听/服务/创建 mock intent 前退出；错误明确说明 mock 仅 dev、无真实 production provider | 已验证 | test | `internal/platform/config/payment_production_test.go:TestPaymentProductionNonDevFailsClosed`；`internal/platform/config/config_ha_test.go` 的 production tests；`scripts/payment-production-guard-smoke.sh`（`make test-payment-production-guard`） | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-02 非 dev 不暴露 mock-pay/unsigned mock callback；PAYMENT_MOCK_ENABLED=true 拒绝、PAYMENT_SECRET 既有要求及优先级保持；任何环境变量组合或 etcd/配置 service 标签覆盖都不能绕过 provider 门禁 | 已验证 | test; contract | `internal/platform/config/payment_production_test.go:TestPaymentProductionGatePreservesExistingSecurityErrors/TestPaymentProductionGateIgnoresProviderChannelBypass/TestPaymentProductionGateIgnoresEtcdServiceLabel/TestPaymentProductionEtcdLabelDoesNotBypassExistingSecretScopes`；`internal/platform/config/config.go:validateStartup/validateSecrets/validatePaymentProduction`；`internal/services/gateway/router_test.go:TestMockPayRouteIsOptIn` | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-03 dev mock 支付路径、mock-pay opt-in、seckill worker 与 payment/refund/settlement/recovery 回归保持通过 | 已验证 | test | `internal/platform/config/payment_production_test.go:TestPaymentProductionDevKeepsMock`；`internal/services/gateway` full PASS；`internal/services/payment` full `-race`（真实 MySQL+NATS）；`internal/services/seckill` full `-race`（真实 MySQL+Redis+NATS）；`internal/services/gateway/router_test.go:TestMockPayRouteIsOptIn` | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-04 门禁表达真实 provider 能力；本 change 不新增真实 provider/SDK、非 mock channel、schema/proto/event/migration；未来真实 provider 须新 Spec/ADR | 已验证 | test; contract | `internal/platform/config/payment_production_test.go` matrix/etcd/override negatives；diff audit 无 SDK/provider/channel/schema/proto/event/migration；`docs/adr/0054-payment-production-provider-gate.md`；`docs/runbooks/payment-production-validation.md` | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-05 runbook/部署文档/Release 记录明确生产支付不可用、fail-fast、旧非 dev 实例必须停止/排空、回滚和后续 provider 接入边界；不宣称生产可支付 | 已验证 | contract | `docs/runbooks/payment-production-validation.md`；`docs/production-ha.md`；`docs/ops.md`；`docs/etcd-config.md`；`docs/services/{payment,gateway,seckill}.md`；`specs/0013-payment-core/spec.md` §11；`specs/0004-seckill/spec.md` §14 | reviewer-payment-codereview / 2026-12-30；Release record/canonical merge 已写入并经 post-Release 确认 |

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
| C6 | 本 build 无真实 payment provider；非 dev `payment`/`gateway`/`seckill` 启动 fail-fast，生产支付不可用直至独立真实 provider change。启动门禁不停止旧的非 dev 实例，运维必须停止/排空；在旧实例移除前不能声称 mock intent 为零（SPEC-0037 / Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`） | human/operator / future provider change |

## 8. ADR

- as-is 回填不引入额外不可逆/跨服务/迁移决策；2026-12-30 SPEC-0037 新增 [ADR-0054](../../docs/adr/0054-payment-production-provider-gate.md)（ACCEPTED 2026-12-30）：本 build 无真实 production payment provider，非 dev payment/gateway/seckill 启动 fail-fast；启动身份不可被 etcd/service 标签覆盖；dev mock 保留；旧实例需运维停止/排空；未来真实 provider 需新 Spec/ADR 修订。

## 9. 引用

- 跨模块：SPEC-0002 AC-39/41/43/44/45/47（不复制）。
- Refund execution：SPEC-0016；Settlement：SPEC-0015。
- cutover 后 GetPaymentByOrder 的 refunded 读路径以 `payment_refunds` 为准。
- 生产支付启动门禁：SPEC-0037；[ADR-0054](../../docs/adr/0054-payment-production-provider-gate.md)；[runbook](../../docs/runbooks/payment-production-validation.md)。

## 10. Module contract addendum（backfill 2026-12-13）

> 仅补 payment core/refund-executor 横切 as-is 契约；0016 已于 2026-12-13 批准 REFUND-API-01，是本 addendum 的 refund executor authority；settlement/TCC replay 归 0015。

### 10.1 Ownership

| 事实 | 唯一 writer | 只读消费者 | authority |
|---|---|---|---|
| `payment_intents.status/captured/refunded` | Payment callback/refund executor/legacy `Refund` | Order/AfterSales | 0013 C1/C2/C4 |
| `payment_callbacks` | Payment Callback | Payment | 0013 C2 |
| `payment_refunds/executions` | Payment ExecuteRefundCase | Order/AfterSales | 0016（accepted 2026-12-13）；P1/P3 |
| `payment_refund_batches` | legacy `RefundBatch` (flag-off) | Order/Admin | 0016（accepted）；legacy path |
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
| `SPEC-0016` F1–F31 planned refs missing/AC 有引用 | lead/Payment, 2026-12-31 |
| 0016 F1–F31 仍 有引用；无独立 oracle | lead/Payment, 2026-12-31 |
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
| `payment.correction_requested`（topic `shop.refund.correction_requested.v1`） | order_no,payment_no,amount_cent,reason | payment_no/correction id |

**Error taxonomy**

| Code/message | Condition | Caller action |
|---|---|---|
| `IDEMPOTENCY_CONFLICT` | same `(payment_no,batch_id)` with a different item set | reject; no write |
| `ITEM_CONFLICT` | same `refund_id` with a different amount | reject whole batch |
| `BATCH_UNAVAILABLE` | payment DB unavailable | retry/read-only; no money |
| `PAYMENT_REFUND_DISABLED` | legacy refund flag off/cutover | no money; use new path |
| `INSUFFICIENT_REMAINING` | refund > remaining captured | reject; no partial write |
| `REFUND_EXECUTION_NOT_RETRYABLE` | execution succeeded/non-retryable state | read/reconcile |
| `DUPLICATE_PAYMENT` | order settled by another payment | no second settlement |

## 11. Release record — PAYMENT-CHANNEL-PROD-VALIDATION-01-R1

| 项 | 值 |
|---|---|
| release_id | `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1` |
| approved_by | human |
| approved_at | 2026-12-30（human 批准 SPEC-0037/ADR-0054/高风险及生产阻断/旧实例后果；后续同轮 Release 决策授权 canonical merge 与 scoped commit，不 push） |
| scope | SPEC-0037：本 build 无真实 payment provider；非 `dev` 的 payment/gateway/seckill 在 `config.Load` 因无真实 provider fail-fast，发生在监听/服务/DB/Redis/NATS/worker/payment intent 前；`dev` 保留 mock。启动身份固定为不可变入口/`Load(service)` 实参，etcd/配置 `service` 标签不能绕过；既有 PAYMENT_MOCK_ENABLED/PAYMENT_SECRET/SECKILL_TOKEN_SECRET 校验与优先级保持。仅改共享 config 启动门禁、测试、smoke、Makefile、runbook/文档；无真实 provider/SDK、PAYMENT_PROVIDER/PAYMENT_CHANNEL、非 mock channel、schema/proto/event/migration。 |
| merged canonical | SPEC-0013 v1.2.0 §2/§3.1/§7/§8/§9/§11；SPEC-0021 v1.2.0 §2/§3/§5/§6（partial merge note）；SPEC-0004 v1.5.0 §3.3/§8/§9/§10/§11/§14。新 AC PAYCHAN-01..05 由 SPEC-0013 §3.1 拥有；gateway/seckill canonical 只交叉引用，不复制。change packet SPEC-0037 保留为记录；admin/order/payment 业务状态机、退款、结算、outbox、seckill 恢复协议不变。 |
| independent review | PRE-REVIEW R1 FAIL（2 blockers：startup identity/etcd label、旧实例滚动发布处置）由 R2 PASS 关闭；CODE-REVIEW R1 FAIL（documentation-only B1：ops/quickstart 的 APP_ENV 绕过措辞）由 R2 PASS 关闭；reviewer-payment-codereview，2026-12-30。R1 报告保留为历史证据；R1/R2 code/test blob hashes 相同（B1 仅文档修正）。 |
| tests | config matrix（production/staging × payment/gateway/seckill；错误优先级；dev mock；provider/channel override；applyEtcd service-label negative）；真实二进制 smoke 两次（三服务均 exit 2 + provider error，etcd 清空、依赖端点不可达）；config/gateway full PASS；payment full `-race`（真实 MySQL+NATS）PASS；seckill full `-race`（真实 MySQL+Redis+NATS）PASS；`gofmt`/`go vet`/`git diff --check`/governance PASS；scope audit 无 schema/proto/generated/dependency 变化。 |
| AC | `PAYCHAN-01..05` 均已验证（PAYCHAN-05 的 Release record/canonical merge 于本 Release 写入后经独立审查者 post-Release 确认） |
| known_limitation | 本 build 无真实 payment provider；非 dev payment/gateway/seckill 不可启动，production/HA 支付不可用，直到独立真实 provider change（需新批准 Spec/ADR）。启动门禁只阻止新进程：旧非 dev 实例不会被停止/排空，标准滚动更新可能留下旧实例继续服务；运维必须在发布前/随发布停止、排空并移除，并在旧实例移除前不声称 mock intent 为零。etcd/config `service` 标签不是启动身份；`APP_ENV` 是可信部署配置，未设置/为空默认 `dev`，错标/误配是运营错误，不是生产授权。无运行时非 dev bypass/占位 channel；无数据/schema 迁移。 |
| rollback | 回滚代码会恢复旧代码的非 dev mock-capable 启动；仅允许在经批准的运维控制下进行，不得借此在非 dev 重新暴露 mock 支付；须停止/排空受影响实例并按运营流程记录。无数据/schema 回滚；启动门禁不提供旧实例运行时关闭开关。真实 provider 接入须另开 Spec/ADR 并显式修订/替换 ADR-0054 与门禁。 |
