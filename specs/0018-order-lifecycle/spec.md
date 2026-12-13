---
id: SPEC-0018
title: order lifecycle（下单 saga / 过期 / action policy）
status: approved
version: 1.1.0
updated_at: 2026-12-13
owner: lead
change_id: SPEC-BACKFILL-ORDER-01
approved_by: human（2026-12-13 batch backfill apply）
approved_at: 2026-12-13
base: a5a6715
backfill: true
adr: []                   # 无新 ADR；决策沿用 ADR-0005/0007/0027
domain: order
---

# SPEC-0018 — order lifecycle（as-is module contract，backfilled）

> 本 Spec 只回填 **SPEC-0001/0002/0016 未覆盖的 order 切片**：下单 DTM saga、过期扫描触发、服务端 action 列表。不复制原 Spec 的 AC/状态；冲突以原 Spec/ADR 为准。不是 Release PASS，不声称 AC-VERIFIED。

## 1. 目标/非目标

**目标**：定义 order 模块当前必须为真的「下单 saga 编排、过期 worker 触发、action 列表推导」行为，作为后续 change 基线。

**非目标**：
- 不重定义支付/结算/退款准入（SPEC-0002）、拆量/选仓/金额/组规则（SPEC-0001）、退款执行（SPEC-0016）、quote/价格（SPEC-0017/ADR-0027）。
- 不定义 gateway/admin BFF/前端义务；不覆盖 pricing 确认 worker（`pricing_confirmation_tasks`）、after-sale created 投影、`GetOrderStats`/admin 聚合。
- 不改变 proto/schema/开关/DTM 参数。

**引用边界（只引用，不改正文）**：
- 付款前重校验 `stock_changed`/BFF 同响应 `next_preview`：SPEC-0001 §6.6/E5/P-17 + ADR-0005 §5.3；本 Spec 不复制。
- 取消 CAS/唯一胜者：SPEC-0002 AC-46；过期 worker 只调用该取消路径。
- 组数 1–3/一仓一组、金额/运费/优惠以 quote 为准：SPEC-0001 INV-19/§6.1–6.4 + SPEC-0017/ADR-0027；本 Spec 不复制。

## 2. 边界/所有权

| 事实 | 唯一 writer | 说明 |
|---|---|---|
| `orders`、`order_items`、`order_fulfillment_groups`、`order_allocation_snapshots/decisions` | Order | 下单/取消/状态/组 |
| 库存预留/释放 | Inventory | DTM reserve/release branch；Order 只发起 |
| quote/价格/优惠/coupon/promotion | Pricing | Order 只读并绑定 quote |
| `orders.status` | Order | 六个值：PENDING_PAYMENT/PAID/ALLOCATED/SHIPPED/COMPLETED/CANCELLED；**Order 从不写 CLOSED**（`CLOSED` 仅 ListOrders 过滤/历史守卫） |
| `available_actions`/`group_actions` | Order | 服务端只读推导；BFF/前端不得自行重推 |
| 过期扫描 | Order | 只触发 AC-46 的 CancelOrder；不直接改库存/coupon |

## 3. 行为

### A. 下单 saga

- **A1 请求校验**：`user_id/quote_id/receiver_name/phone/address` 必填；receiver 长度上限 64/32/255；`client_request_id` 空白时生成 `auto-<id>`，≤64 且仅 printable ASCII（作为 DTM branch header）。
- **A2 幂等**：以 `(user_id, client_request_id)` 唯一；重复请求返回首次订单，不新建/不重复扣库存。并发下唯一赢家；输家返回赢家订单。
- **A3 DTM saga**：按 `(sku,warehouse)` 合并 lines 后逐条 `Inventory.Reserve`（TTL 900s），最后 `Order.CreateOrderInner`；gid 由 order_no 确定；`WaitResult=true`、`TimeoutToFail=30`、`RetryLimit=3`；branch header 带 client_request_id。
- **A4 失败/补偿**：saga submit 失败 → 释放 coupon/promotion（best effort + 幂等）；若并发同键已成功则返回赢家，否则 `UNAVAILABLE`。DTM 回滚 `Inventory.Release` + `Order.CancelOrderInner`：仅对仍 `PENDING_PAYMENT` 的订单 CAS 取消；已 CANCELLED 幂等 no-op；已 PAID 等非 PENDING_PAYMENT 返回失败、不反向改。
- **A5 Inner 分支**：仅 DTM branch 内可调用；按 `order_no` 幂等；同 tx 写 `orders`、items、groups、allocation snapshot、status log、`order.created` outbox；重复返回既有订单。
- **A6 `expire_at` 来源**：优先 quote 的未来 `expires_at_unix`；否则 now+15m；Inner 请求带 `expire_at_unix` 时以该值为准（当前 build 总是带）。

### B. 过期扫描

- **B1 扫描**：每分钟 tick；`status=PENDING_PAYMENT AND expire_at <= NOW(3)`，`ORDER BY expire_at LIMIT 100`。
- **B2 取消触发**：逐单调用 `CancelOrder(admin=true, reason="payment timeout")`，取消语义完全由 AC-46 裁决；已 PAID/已取消不反向。
- **B3 失败/副作用**：单次失败记 warn，整批不中断，下一 tick 重试；取消只走 AC-46 路径（订单/组/status log/`order.cancelled` outbox），库存释放/coupon 由事件消费者驱动，promotion release 幂等 best effort。

### C. Action policy（服务端只读推导）

- **C1 `available_actions`**：
  - `PENDING_PAYMENT`：`pay`、`cancel`；`refund_state` 为 REFUNDING/FULL 时两者都去掉。
  - `PAID/ALLOCATED`：`ship`、`apply_after_sale`；REFUNDING/FULL 时**两者都去掉**。
  - `SHIPPED`：`receive`；`apply_after_sale` 仅在非 REFUNDING/FULL 时给。
  - `COMPLETED`：`apply_after_sale` 仅在非 REFUNDING/FULL 时给。
  - `CANCELLED`：空；`CLOSED` 不是 Order 写入值，不产生 action。
- **C2 `group_actions`**：`PENDING/ALLOCATED` 组在 permit 开放（NONE/GRANTED/空）且订单 PAID/ALLOCATED 且**非全退**时给 `ship`；`SHIPPED` 组给 `receive`，非全退再给 `apply_after_sale`；`RECEIVED` 组非全退给 `apply_after_sale`；permit `REVOKED/CONSUMED` 不出现发货/收货动作；其它组状态无动作。
- **C3 兼容投影**：`available_actions` 字段名不变；单组订单无后缀；多组订单的组级动作使用 `*_group:<group_no>` 兼容形式，且 typed `group_actions` 提供 `(group_no, action)`；订单级 `pay/cancel` 始终无后缀；不得把组级动作泄漏成订单级。

## 4. AC

> 状态为回填提议；由审查者独立确认。`未验证` 表示当前仓库无可复跑 check ref。

| AC | behavior | check type | check ref（拟） | status |
|---|---|---|---|---|
| AC-A1 | 下单请求校验/自动 client_request_id/ASCII/长度 | test | `order/service_test.go` `TestNormalizeCreateOrder`（含 receiver 65/33/256 负例）、`TestValidateCreateOrderInner` | 有引用 |
| AC-A2 | `(user_id, client_request_id)` 幂等；重复/并发返回同一订单 | test | `order/create_idempotency_test.go` `TestCreateOrderReturnsExistingByClientRequest`、`TestClientRequestIdIsUniqueAtRepo`；`order/create_idempotency_race_test.go` `TestCreateOrderConcurrentSameClientRequestCreatesOneOrder` | 有引用 |
| AC-A3 | DTM saga branch 顺序/header/TTL；submit 失败返回 `UNAVAILABLE` 并释放 coupon/promotion | test | `order/create_saga_test.go` `TestCreateOrderSagaSubmitsBranchesAndReleasesOnFailure`（fake DTM Submit；不执行 DTM 调度） | 有引用 |
| AC-A4 | 失败补偿只取消 `PENDING_PAYMENT`；已 PAID/CANCELLED 不反向 | test | `order/dtm_branch_test.go` `TestCancelOrderInnerCompensatesOnlyPendingPayment`（真实 barrier context；PAID 守卫引 AC-46） | 有引用 |
| AC-A5 | Inner 分支仅 branch 内、按 order_no 幂等、同 tx 写 order/items/groups/snapshot/status/outbox | test | `order/dtm_branch_test.go` `TestCreateOrderInnerIsBranchOnlyAndIdempotent` | 有引用 |
| AC-A6 | `expire_at` 来源顺序（quote 未来到期 → now+15m → Inner 覆盖） | test | `order/service_test.go` `TestQuoteExpireAt`、`TestRecordFromInnerExpireAt` | 有引用 |
| AC-B1 | 过期扫描条件/排序/LIMIT 100/每分钟 | test | `order/expiry_worker_test.go` `TestRunExpiryCancelsOnlyExpiredPendingOrders`（排序/LIMIT/每分钟未断言，gap #4） | 有引用 |
| AC-B2 | 过期取消走 AC-46；单次失败 warn/下一 tick 重试、整批不阻塞 | test | `order/expiry_worker_test.go` `TestRunExpiryCancelsOnlyExpiredPendingOrders`（失败单排序在前、warn/同批不阻塞已断言；瞬时失败/下一 tick 成功仍缺，gap #4） | 有引用 |
| AC-C1 | `available_actions` 按 status/refund_state 推导（含 REFUNDING/FULL 去 after-sale） | test | `settlement_integration_test.go` `TestAvailableActionsUseRefundState`；`action_policy_test.go` `TestAvailableActionsRefundStateMatrix` | 有引用 |
| AC-C2 | `group_actions` 按组 status/permit/refund 推导；revoked 不出动作 | test | `warehouse_quote_test.go` `TestMultiGroupActionsExposeTypedGroupActions`；`ac27_projection_negative_test.go`；`action_policy_test.go` `TestGroupActionsRequireOpenPermitAndNoFullRefund` | 有引用 |
| AC-C3 | 单组无后缀；多组组级 `*_group:<no>`、订单级 pay/cancel 无后缀 | test | `warehouse_quote_test.go`；`action_policy_test.go` `TestActionCompatibilityProjection` | 有引用 |

## 5. 接口/事件

- RPC：`CreateOrder`、`CreateOrderInner`、`CancelOrder`、`CancelOrderInner`；`GetOrder/ListOrders` 返回 `available_actions`/`group_actions`。
- DTM branches：`Inventory.Reserve/Release`、`Order.CreateOrderInner/CancelOrderInner`；header `x-client-request-id`。
- 事件：`shop.order.created.v1`、`shop.order.cancelled.v1`（outbox 与业务同 tx）；库存/优惠释放由消费者驱动。
- 表：`orders`、`order_items`、`order_fulfillment_groups`、`order_allocation_snapshots`、`order_allocation_decisions`、`order_status_logs`。

## 6. 异常/恢复

- saga submit 失败/超时：释放本地锁定的 coupon/promotion；DTM 回滚分支；返回 `UNAVAILABLE`（或赢家订单）。
- branch 崩溃：DTM barrier 保证 branch 幂等；Inner/CancelInner 重放不重复写。
- 并发同 client_request_id：唯一索引 + 赢家查询；输家返回赢家。
- 过期扫描失败：逐单 warn，整批不中断；下一 tick 重试。
- action 推导只读；数据库不可用返回错误，不得回退到 BFF/UI 推导。

## 7. 兼容/回滚

- 无 schema/proto 变更；回填不改变行为。
- 兼容投影：单组 `available_actions` 无后缀；多组组级动作为 `*_group:<no>`，typed `group_actions` 同时提供；订单级 pay/cancel 无后缀。
- DTM 参数（30s/3 retry/900s TTL）为现状；改变需新 ADR。
- 回滚：本 Spec 只是文档；无运行时开关。

## 8. 已知缺口（owner/expiry）

| # | 缺口 | owner/expiry |
|---|---|---|
| 1 | ~~A2 全链路并发仍缺~~ **已关闭 2026-12-08（ORDER-SPEC-018-T4；两并发同键、一单/输家赢家）** | closed |
| 2 | ~~A3/A4 saga 补偿/超时无测试~~ **已关闭 2026-12-07（ORDER-SPEC-018-T3；branch-level harness）**；真实 DTM 调度（happy path）由 `scripts/e2e-phase15.sh` 覆盖；失败补偿/超时调度未覆盖 | closed |
| 3 | ~~A5 Inner barrier/幂等无直接测试~~ **已关闭 2026-12-07（ORDER-SPEC-018-T3；真实 barrier context）** | closed |
| 4 | B1 `ORDER BY expire_at`/LIMIT 100/每分钟、B2 瞬时失败与下一 tick 成功仍缺；扫描触发、持久失败不阻塞已测（ORDER-SPEC-018-T2） | lead/2026-12-31 |
| 5 | ~~A1 receiver 64/32/255 上限未断言~~ **已关闭 2026-12-07（ORDER-SPEC-018-T1）** | closed |
| 6 | ~~C1 未断言 REFUNDING/FULL 去 after-sale~~ **已关闭 2026-12-07（ORDER-SPEC-018-T1）** | closed |
| 7 | ~~C2 ship 正例（开放 permit）未覆盖~~ **已关闭 2026-12-07（ORDER-SPEC-018-T1）** | closed |
| 8 | ~~C3 单/多组兼容矩阵不完整~~ **已关闭 2026-12-07（ORDER-SPEC-018-T1）** | closed |
| 9 | pricing 确认 worker、after-sale created 投影、`GetOrderStats`/admin 聚合不在本 Spec（另 Spec/后续） | lead/2026-12-31 |

## 9. ADR

- **无新 ADR**：A 由 ADR-0005（下单 Saga）与 ADR-0027（quote 权威）已决定；B 沿用 AC-46；C 是现有 BFF 读契约，无新技术选型。回填只把已实现行为写成契约。

## 10. 回填置信度/未决

- 高：A1、A6、C1/C2/C3 主干从代码+测试直接还原，批次 1 已补断言。
- 高：A3/A4/A5 已用 fake DTM Submit + 真实 branch barrier 测试（T3）；happy path 的真实 DTM 调度由 e2e 覆盖，失败补偿/超时调度未覆盖。中：A2 已全链路并发（T4）；B1/B2 部分测试（T2），剩余见 gap #4。
- 事实：没有专用 admin 过期扫描入口；admin 可走 `CancelOrder`。`GetOrderStats` 归 admin/统计后续，不在本 Spec。
- 未决：CLOSED 仅作为 legacy ListOrders 过滤值、不由 Order 写入（已按此写）；如未来要写入需人类裁决/新 ADR。

## 11. 受影响的其他 Spec（只引用）

- SPEC-0001 §6.6/E5/P-17 + ADR-0005 §5.3：付款前重校验/`next_preview`。
- SPEC-0002 AC-46：取消 CAS/唯一胜者；本 Spec 的过期 worker 只调用该路径。
- SPEC-0001 INV-19/§6.1–6.4、SPEC-0017/ADR-0027：组数/金额/quote 权威。

## 12. Module contract addendum（backfill 2026-12-13）

> 仅补横切 as-is 契约；0001/0002/0016 的 AC 仍是权威，不复制。AC 状态由审查者确认。

### 12.1 Ownership

| 事实 | 唯一 writer | 只读消费者 | authority |
|---|---|---|---|
| `orders.status`（六值，不含退款态） | Order create/MarkPaid/Cancel/shipment event | BFF/Fulfillment/AfterSales | 0018 §2；0002 AC-46/47 |
| `orders.refund_status`（`PARTIALLY_REFUNDED/REFUNDED`） | Order refund projection consumer | BFF/AfterSales | 0018 §12.1；0002 AC-47 |
| `order_fulfillment_groups.status/refund_state` | Order shipment/refund admission | BFF/Inventory | 0001/0002 |
| `order_shipping_permits.state` | Order `AuthorizeShipment`/`BlockShipmentForRefund` | Fulfillment | 0002 AC-46/50 |
| `order_refund_admissions` | Order `AdmitRefund`/re-arm | Payment/AfterSales/ops | 0002 AC-50/69/72 |
| `order_refund_commitments/lines/releases` | Order admission/AC-62 | Payment/ops | 0002 AC-62 |
| `refund_cases/items/allocations/ops/review` | Order refund case service | Payment/BFF | 0016 |
| `order_shortage_cases` | Order shortage | AfterSales/BFF | 0001/0018 |
| `order_allocation_snapshots/decisions` | Order allocation | Fulfillment/BFF | 0001/0018 |
| `order_refund_sequences` | Order admission | internal | 0002 |
| `refund_release_receipts` | Order release ack consumer | Inventory/ops | 0002 AC-62 |
| `order_status_logs` | Order write tx | audit/BFF | 0018 |
| `order_reconciliation_runs/diffs` | Order recon worker | Admin BFF | 0018/0002 AC-61 |
| `pricing_confirmation_tasks` | Order settlement tx + `RunPricingConfirmationWorker` | Order worker（调用 Pricing） | non-goal/infra；0018 |
| `dtm_barrier` | DTM | DTM internal | non-goal/infra；0018 |
| `outbox_events/dead_letters` | each business tx writer | consumers | 0018 |

### 12.2 Event matrix

| Event | Producer | Consumer | same-tx/durable | authority |
|---|---|---|---|---|
| `shop.order.created.v1` | Order create | none in repo（external not evidenced） | outbox | 0018 |
| `shop.order.paid.v1` | Order MarkPaid/TCC | Fulfillment, Pricing | outbox | 0018 |
| `shop.order.cancelled.v1` | Order cancel | Inventory, Pricing, Seckill | outbox | 0018 |
| `shop.order.allocated.v1` | Order allocation | none in repo | outbox | 0018 |
| `shop.order.shipped.v1` | Order shipment event | none in repo | outbox | 0018 |
| `shop.order.completed.v1` | Order completion | none in repo | outbox | 0018 |
| `shop.order.allocation_frozen.v1` | Order allocation | none in repo | outbox | 0018 |
| `shop.order.settled.v1` | Order settlement | Fulfillment | outbox | 0018 |
| `shop.order.refund_admitted.v1` | Order admission | Fulfillment | outbox | 0018/0002 |
| `shop.order.refund_requested.v1` | Order cancel | Payment（legacy flag-off） | outbox | 0018/0002 |
| `shop.order.refund_projected.v1` | Order refund projection | none in repo | outbox | 0018 |
| `shop.order.shortage.reported.v1` | Order shortage | none in repo | outbox | 0018 |
| `shop.order.shortage.resolved.v1` | Order shortage | AfterSales | outbox | 0018 |
| `shop.refund.execute.v1` | Order refund executor | Payment | outbox | 0016 |
| `shop.refund.case_updated.v1` | Order refund case | AfterSales, Payment | outbox | 0016 |
| `shop.aftersale.created/completed.v1` | AfterSales | Order | durable | 0002/0016 |
| `shop.shipment.created/shipped/received.v1` | Fulfillment | Order | durable | 0001 |
| `shop.payment.refunded.v1` | Payment | Order | durable | 0002 |
| `shop.refund.executed/failed.v1` | Payment | Order | durable | 0016 |
| `shop.refund.correction_requested.v1` | Payment | Order | durable | 0016 |
| `shop.inventory.refund_release_completed.v1` | Inventory | Order | durable | 0002 |

### 12.3 Idempotency/concurrency

| Operation | Key/guard |
|---|---|
| CreateOrder | `(user_id, client_request_id)` unique + DTM barrier |
| CreateOrderInner | order_no + DTM branch |
| MarkPaid/TCC | payment_no + status; dtm gid |
| Cancel | status CAS PENDING_PAYMENT |
| AdmitRefund | refund_id unique/CAS |
| AC-62 release | release_id/refund_id unique |
| refund execute | `(case_id, command_id)` |
| outbox | same tx + event id |

### 12.4 Interface/read model

- OrderService: CreateOrder/CreateSeckillOrder/CreateOrderInner/CancelOrder/CancelOrderInner/MarkPaid/SettleZero/GetOrder/ListOrders/GetOrderStats/TCC/AuthorizeShipment/BlockShipmentForRefund/AdmitRefund/legacy/shortage/GetReconciliation。
- `GetOrder` group fields: `refund_review_required`, `refund_review_ticket`（authority 0002 AC-72）。
- RefundCaseService/RefundOpsService: case/claim/rearm/abandon/release/replay。

### 12.5 Exception/recovery

- DTM branch crash: barrier idempotency；no duplicate order/outbox。
- MarkPaid timeout: task remains; worker retry/manual replay（0002 AC-61）。
- Admission conflict/REVIEW: no money; REVIEW_REQUIRED persists; manual re-arm（0002 AC-69/72）。
- Refund execute UNKNOWN: 0016 reconciler；no auto double-pay。
- Outbox dead letter: relay + DLQ；no silent drop。
- Recon diff: alert + replayable record；no auto repair。

### 12.6 AC（状态由审查者写）

| AC | behavior | type | check ref | status | authority |
|---|---|---|---|---|---|
| O1 | ownership/permit/admission/commitment/release/refund-case idempotency | test/contract | `order/t5_ac48_test.go` `TestAC48ShippingPermitGates`；`order/settlement_integration_test.go` `TestShippingPermitAndRefundRace`/`TestBlockShipmentRevokesUnusedPermit`；`order/refund_admission_integration_test.go` `TestAdmitRefundPreShipAndIdempotent`；`order/refund_commitment_release_integration_test.go` `TestReleaseCommitmentSuccessAndIdempotent`/`TestReleaseCommitmentConcurrentOnlyOne`；`scripts/check-refund-writers.sh` | 有引用 | 0002 AC-46/50/62/69/72 |
| O2 | produced event matrix (all subjects) | test/contract | 无单点 oracle；producer in `order/service.go`/registry | 未验证（Order/2026-12-31） | 0018 §12.2 |
| O3 | consumed event matrix | test | `order/consumer_test.go`、`aftersale_created_consumer_test.go`、`refund_case_result_consumer_test.go`、`refund_correction_nats_test.go`、`refund_release_ack_consumer_test.go`、`refund_consumer_integration_test.go` | 有引用 | 0018 §12.2 |
| O4 | review marker fields | test | `order/refund_review_projection_integration_test.go` `TestGetOrderExposesRefundReviewMarker` | 有引用 | 0002 AC-72 |
| O5 | `orders.status` six-value set; refund status lives in `refund_status`, not lifecycle | test | `order/refund_consumer_integration_test.go`；`order/ac27_projection_cancelled_test.go` | 有引用 | 0018 §2/§12.1；0002 AC-46/47 |

### 12.7 Known gaps

| Gap | owner/expiry |
|---|---|
| O2 produced event matrix no single oracle; add contract test | Order, 2026-12-31 |
| O5 negative for PARTIALLY_REFUNDED/REFUNDED | Order, 2026-12-31 |
| 0016 planned ref files missing (do not inherit) | lead/Payment, 2026-12-31 |
| `SPEC-0016:55` payment_refunds item_id drift | lead/Payment, 2026-12-31 |

### 12.8 State transitions（as-is）

| State | Event/trigger | Guard | Next | Writer | Error |
|---|---|---|---|---|---|
| `orders.status=PENDING_PAYMENT` | MarkPaid/TCC confirm | payment idempotent, amount matches | `PAID` | Order | `DUPLICATE_PAYMENT` if another settlement |
| `orders.status=PENDING_PAYMENT` | Cancel/expiry | no REFUNDING/FULL | `CANCELLED` | Order | `order cannot be cancelled in status ...` for PAID+ |
| `orders.status=PAID` | first shipment | group shipped | `ALLOCATED` | Order shipment consumer | late/duplicate idempotent |
| `orders.status=ALLOCATED` | all groups shipped | all non-cancelled groups shipped | `SHIPPED` | Order | no-op if already |
| `orders.status=SHIPPED` | all groups received | all received | `COMPLETED` | Order | no-op if already |
| `orders.refund_status` | `payment.refunded` | monotonic amount | `PARTIALLY_REFUNDED`/`REFUNDED` | Order refund projection | never writes `orders.status` |
| group `status` | paid/ship/receive/cancel | AC-27A/closure predicate | `ALLOCATED/SHIPPED/RECEIVED/CANCELLED` | Order | late event must not reopen |
| `order_shipping_permits.state` | Authorize/Block/Cancel | permit CAS | `NONE→GRANTED→CONSUMED/REVOKED` | Order | `REVOKED/CONSUMED` never grants again |
| `order_refund_admissions.result/state` | AdmitRefund/re-arm | refund_id idempotent | `PENDING_REMOTE` / `PRE_SHIP_REVOKED` / `POST_SHIP_ALLOWED` / `REVIEW_REQUIRED` | Order | only `state=result` PRE/POST closes; REVIEW stays open |
| `order_fulfillment_groups.refund_state` | refund projection | orthogonal to status | `NONE/REFUNDING/PARTIAL/FULL` | Order | never a lifecycle state |

> `orders.status` is six-value lifecycle; `refund_status` is separate. `CANCELLED` group persisted only by whole-order cancel; AC-27A closure is read-model derived and must not write S3.

### 12.9 Event/error contract

**Delivery semantics**: all order events are appended to `outbox_events` in the same tx as the state change; relay is at-least-once, no global ordering guarantee; consumers are idempotent by event id/domain key and must tolerate out-of-order (`EVENT_OUT_OF_ORDER`). Retries use consumer policy; exhausted events go to DLQ and alert; no silent drop. Topic suffix is `.v1`; payload changes are additive only.

| Event | Required payload (at least) | Idempotency/consumer |
|---|---|---|
| `order.created` | order_no,user_id,quote_id,pay_cent,status,expire_at,items,created_at | event id; consumer no-op on duplicate |
| `order.paid` | order_no,user_id,payment_no,paid_cent,pay_cent,status,paid_at,items | payment_no/event id |
| `order.cancelled` | order_no,user_id,quote_id,reason,status,cancelled_at,items | order_no/event id |
| `order.refund_admitted` | refund_id,order_no,group_no,result,amount_cent,version,state | refund_id |
| `refund.execute` | case_id,order_no,command_id,amount_cent,items,allocations | (case_id,command_id) |
| `refund.executed/failed` | case_id,order_no,command_id,state,refund_nos/reason | (case_id,command_id) |
| `order.refund_projected` | order_no,payment_no,refunded_cent,captured_cent,refund_status,refund_state,order_status | event id; amount monotonic |

**Error taxonomy**

| Code/message | Condition | Caller action |
|---|---|---|
| `DUPLICATE_PAYMENT` | MarkPaid/TCC with another settlement | do not retry with same payment; reconcile |
| `REFUND_ADMISSION_CONFLICT` | REVIEW_REQUIRED / zero conflict | no money; manual queue |
| `REFUND_COMMITMENT_CONFLICT` | quota/commitment conflict | no release/refund; ops |
| `REFUND_RELEASE_NOT_AUTHORIZED` | missing/expired/self authorization | reject; no release |
| `REFUND_CASE_CAS` | concurrent execute | retry read/reconcile |
| `EVENT_OUT_OF_ORDER` | projection before prerequisite | retry/durable; no state overwrite |
| `CANCEL_CAS_LOST` | cancel lost to paid/other | read current; no retry |
| `BATCH_STATE_INVALID` / `BATCH_SUM_MISMATCH` | refund batch invalid | reject whole batch |

### 12.10 Behavior AC（状态由审查者写）

| AC | behavior (pre/post/error) | check ref | status | authority |
|---|---|---|---|---|
| O6 | Cancel only `PENDING_PAYMENT` and no REFUNDING/FULL; `PAID+` returns failed; `CANCELLED` is idempotent no-op; CAS loser does not write side effects | `order/service_test.go` Cancel tests；`order/create_idempotency_race_test.go` | — | 0018 §12.8；0002 AC-46 |
| O7 | MarkPaid/TCC: same payment idempotent; another settlement returns `DUPLICATE_PAYMENT`; no duplicate `order.paid`/outbox | `order/duplicate_payment_integration_test.go`；`order/tcc_precheck_integration_test.go` | — | 0018 §12.8；0002 AC-47 |
| O8 | Permit transitions only `NONE→GRANTED→CONSUMED/REVOKED`; refund admission `refund_id` idempotent; REVIEW never closes group | `order/settlement_integration_test.go`；`order/refund_admission_integration_test.go`；`order/ac27a_closure_integration_test.go` | — | 0018 §12.8；0002 AC-50/69/72 |
| O9 | Outbox event and state change same tx; duplicate/out-of-order consumer no state overwrite | `order/refund_consumer_integration_test.go`；`order/refund_correction_nats_test.go` | — | 0018 §12.9 |
