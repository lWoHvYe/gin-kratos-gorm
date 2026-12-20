---
id: SPEC-0018
title: order lifecycle（下单 saga / 过期 / action policy）
status: approved
version: 1.2.0
updated_at: 2026-12-20
owner: lead
change_id: SPEC-BACKFILL-ORDER-01
approved_by: human（2026-12-13 batch backfill apply）
approved_at: 2026-12-13
base: a5a6715
backfill: true
adr: [0042, 0046]         # backfill 沿用 ADR-0005/0007/0027；2026-12-20 merge 沿用 ADR-0042/0046
partial_merged_from: SPEC-0024
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-20
release: INV-44-MULTI-01-R1
domain: order
---

# SPEC-0018 — order lifecycle（as-is module contract，backfilled）

> 本 Spec 回填 **SPEC-0001/0002/0016 未覆盖的 order 切片**：下单 DTM saga、过期扫描触发、服务端 action 列表；2026-12-20 起另含从 SPEC-0024 合入的 §13 refund-release producer（`INV44-AC-1/2/4/5` 已验证）。冲突以原 Spec/ADR 为准；不声称所有 AC-VERIFIED。

> **2026-12-20 delta merge**：已将 [SPEC-0024](../0024-inv44-multi-group-release/spec.md)（Release `INV-44-MULTI-01-R1`，ADR-0042）的 Order 侧多组 group-scope 行为与 `INV44-AC-1/2/4/5` 合入 §13（状态转录自 reviewer-inv44-code-01 2026-12-19）；Inventory 侧见 SPEC-0028。旧单组语义不变；其他 AC 状态未改。2026-12-20 human 已批准该 partial merge。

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
- [SPEC-0024](../0024-inv44-multi-group-release/spec.md)（2026-12-20 merged，ADR-0042）：INV-44 多组 release request 的 Order producer 契约见 §13；Inventory 侧见 SPEC-0028 §3.4/§4。

## 12. Module contract addendum（backfill 2026-12-13）

> 仅补横切 as-is 契约；0001/0002/0016 的 AC 仍是权威，不复制。AC 状态由审查者确认。
> fulfillment 运单/事件的具体行为以 [SPEC-0030](../0030-fulfillment/spec.md) 为准（其已 supersede 0002 的 fulfillment-specific AC；SPEC-0001 仅 historical）。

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
| refund release request（`shop.inventory.refund_release_requested.v1` outbox） | Order `AdmitRefund`（同 tx） | Inventory/ops | 0018 §13；0002 INV-44 |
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
| `shop.shipment.created/shipped/received.v1` | Fulfillment | Order | durable | SPEC-0030 §5.2（SPEC-0001 historical） |
| `shop.shipment.dispute.resolved.v1` | Fulfillment | AfterSales | durable | SPEC-0030 §5.2 |
| `shop.shipment.tracked/delivered/exception.v1`, `shop.shipment.dispute.opened.v1` | Fulfillment | none in repo | outbox | SPEC-0030 §5.2 |
| `shop.payment.refunded.v1` | Payment | Order | durable | 0002 |
| `shop.refund.executed/failed.v1` | Payment | Order | durable | 0016 |
| `shop.refund.correction_requested.v1` | Payment | Order | durable | 0016 |
| `shop.inventory.refund_release_completed.v1` | Inventory | Order | durable | 0002 |
| `shop.inventory.refund_release_requested.v1` | Order `AdmitRefund`（同 tx outbox） | Inventory refund-release consumer | outbox | 0018 §13 / 0028 §3.4 |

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
| multi-group refund release request | `order_refund_admissions` PK(`refund_id`) + 订单锁 + terminal replay；`release_id=rr:<refund_id>` correlation；outbox 不是幂等账本 |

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
| 0016 F1–F31 planned refs missing / AC 有引用 | lead/Payment, 2026-12-31 |

### 12.8 State transitions（as-is）

| State | Event/trigger | Guard | Next | Writer | Error |
|---|---|---|---|---|---|
| `orders.status=PENDING_PAYMENT` | MarkPaid/TCC confirm | payment idempotent, amount matches | `PAID` | Order | `DUPLICATE_PAYMENT` if another settlement |
| `orders.status=PENDING_PAYMENT` | Cancel/expiry | no REFUNDING/FULL | `CANCELLED` | Order | `order cannot be cancelled in status ...` for PAID+ |
| `orders.status=PAID` | `shipment.created` | group not already ALLOCATED/SHIPPED/RECEIVED/CANCELLED | `ALLOCATED` | Order shipment consumer | late/duplicate idempotent |
| `orders.status=ALLOCATED` | all groups shipped | all non-cancelled groups shipped | `SHIPPED` | Order | no-op if already |
| `orders.status=SHIPPED` | all groups received | all received | `COMPLETED` | Order | no-op if already |
| `orders.refund_status` | `payment.refunded` | monotonic amount | `PARTIALLY_REFUNDED`/`REFUNDED` | Order refund projection | never writes `orders.status` |
| group `status` | paid/ship/receive/cancel/late shipment | AC-27A/closure predicate | `ALLOCATED/SHIPPED/RECEIVED/CANCELLED` | Order | late SHIPPED/RECEIVED follows AC-27A; cannot rewrite PRE admission |
| `order_shipping_permits.state` | Authorize/Block/Cancel | permit CAS | `NONE→CONSUMED` or `NONE→REVOKED` | Order | `GRANTED` is not persisted (0020 constraint); terminal never grants again |
| `order_refund_admissions.result/state` | AdmitRefund/re-arm | refund_id idempotent | `PENDING_REMOTE` / `PRE_SHIP_REVOKED` / `POST_SHIP_ALLOWED` / `REVIEW_REQUIRED` | Order | only `state=result` PRE/POST closes; REVIEW stays open |
| `order_fulfillment_groups.refund_state` | refund projection | orthogonal to status | `NONE/REFUNDING/PARTIAL/FULL` | Order | never a lifecycle state |

> `orders.status` is six-value lifecycle; `refund_status` is separate. `CANCELLED` group persisted only by whole-order cancel; AC-27A closure is read-model derived and must not write S3.

### 12.9 Event/error contract

**Delivery semantics**: all order events are appended to `outbox_events` in the same tx as the state change; relay is at-least-once, no global ordering guarantee; consumers are idempotent by event id/domain key and must tolerate out-of-order (`EVENT_OUT_OF_ORDER`). Retries use consumer policy; exhausted events go to DLQ and alert; no silent drop. Topic suffix is `.v1`; payload changes are additive only.

| Event | Required payload (at least) | Idempotency/consumer |
|---|---|---|
| `order.created` | order_no,user_id,quote_id,pay_cent,status,expire_at,items；`created_at` optional (seckill omits) | event id; consumer no-op on duplicate |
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
| `BATCH_STATE_INVALID` / `BATCH_SUM_MISMATCH` | refund batch invalid | reject whole batch |

## 13. Refund release request producer（INV-44 多组，merged from SPEC-0024 2026-12-20）

> **delta merge（2026-12-20，ADR-0046）**：本节承接已批准并已验收的 [SPEC-0024](../0024-inv44-multi-group-release/spec.md)（Release `INV-44-MULTI-01-R1`，ADR-0042）的 Order 侧现行行为与 `INV44-AC-1/2/4/5`；Inventory 侧见 [SPEC-0028 §3.4/§4](../0028-inventory/spec.md)。来源 AC 的 `已验证` 状态转录自 `reviewer-inv44-code-01`（2026-12-19），并非本 canonical 新增验收；其他 AC 状态未改。

### 13.1 边界与所有权

- Order 是 release request 的持久 producer：在 `AdmitRefund` 事务内写 `shop.inventory.refund_release_requested.v1` outbox（`release_id=rr:<refund_id>`）；Inventory 是释放/补偿确认的唯一执行者，Order 不写 `stock_reservations`。
- [SPEC-0002 §3 INV-44](../0002-payment-settlement-admission/spec.md) 的高层不变量保持不变（未离仓组的预留由 Inventory 释放，失败重试并告警）；本节只补多组 group-scope 的 Order producer 契约。

### 13.2 行为

**scope 选择矩阵（`group_count` × 来源）**

| `group_count` | 来源 | PRE 准入结果 | Order 行为 |
|---|---|---|---|
| 1 | tcc / system_zero / system_shortage / aftersale | `PRE_SHIP_REVOKED` | 保持 `order_reservation_full`，可覆盖该单组订单的全部 warehouse items；不改 scope |
| 1 | legacy_24h | 既有 legacy 路径 | 保持既有单组 order-scope/worker 行为，不改 |
| >1 | tcc / system_zero / system_shortage / aftersale | `PRE_SHIP_REVOKED` | 新增 `group_reservation_full`，仅触发组 Gx；一次 refund admission 至多一条 |
| >1 | legacy_24h | — | 不在本轮：`legacy_resolution_worker.go` 的 `errLegacyCompensationBlocked` 保持，不写 release；follow-up `LEGACY-24H-MULTI-01` |
| 任意 | 任意 | POST / REVIEW_REQUIRED / 非终态 | 不发 release（现有规则不变） |
| 任意 | unsupported | — | `refundReleaseSource` 拒绝并使 admission 事务回滚，不写 |

**多组 group-scope 前置条件（同时满足；不满足 fail-closed，不得退回 order scope 或猜测释放）**：

- `group_count > 1`，触发组 Gx 存在且其 order items 非空、完整（覆盖该组全部 items，不得只取部分）；
- Gx items 全部同 warehouse，且该 warehouse 等于 Gx.warehouse_id；
- `refund_id` 对应的 `order_refund_admissions` 是本次持锁准入写入的 `PRE_SHIP_REVOKED` 终态；
- 不释放 POST/已离仓组，不释放同订单其他组的预留。

**事件字段与作用域**：`release_scope=group_reservation_full`、`group_count=1`（请求覆盖组数，不是订单总组数）、`group_no=Gx`、`covered_group_nos=[Gx]`、`release_id=rr:<refund_id>`；items 仅来自 Gx、非空、全部同 warehouse。Producer 在事务内验证组存在、items 完整且 warehouse=Gx.warehouse_id、admission 为 PRE 终态；Inventory 不跨库校验 group→warehouse，只校验事件自洽（见 SPEC-0028 §3.4）。

**单组是旧语义保护区**：单组订单（包括单组内多 warehouse 的 fixtures/历史数据）永远不进入 group scope；`order_reservation_full` 的整单语义与既有校验保持。

**幂等/并发/所有权**：

1. `release_id=rr:<refund_id>` 是确定性 correlation key；outbox 不是幂等账本。group scope 同 refund 幂等由 `order_refund_admissions.refund_id` PK、订单锁与 terminal replay 保证：`AdmitRefund` 在同一事务只在该 refund 从 PENDING→terminal PRE 的路径调用 append；重放/并发同 refund 返回已有 terminal admission，不重新 append；outbox 清理后同 refund 重放也不得再 append。
2. 单组 `order_reservation_full` 保留现有 `hasOrderReleaseEventTx(order)` 订单级 guard；**多组 group scope 不使用 order-level guard**，同订单不同组各自按 refund_id 独立请求。
3. 同组不同 refund_id 的新 PRE admission 允许产生新的 group-scope 请求（Inventory 对已 `RELEASED` 的组是 no-op）；承诺为同 refund_id 至多一次、真实释放次数至多一次，不以“跨 refund_id 最多一次”作为承诺。
4. 多组并发退款：G1/G2 各自请求互不吞、互不误释放；Inventory 串行化每个 (order,sku,warehouse) 的释放（见 SPEC-0028 §3.4）。

**上线/回滚（Order 侧责任）**：先全量部署能识别并正确执行 `group_reservation_full` 的 Inventory consumer 并确认旧实例退出，再部署会写 group scope 的 Order producer；无 feature flag。一旦 Order producer 可能写出 group scope，不得先把 Inventory consumer 回滚到不识别 group scope 的版本；正确顺序是先停/回滚 Order producer 并确认无新 group-scope、outbox 无未发布/在途/DLQ 未处理，才能回滚 consumer。group-scope outbox 是已提交 admission 的 durable 请求，不得 purge。完整回滚/停止条件见 SPEC-0028 §7 与 SPEC-0024 §6。

**非目标/保留 follow-up**：不改变退款金额/许可/运单/Payment 路径；不改 `AC-27/AC-27A` 关闭谓词；不做生产回填/scan worker；`legacy_24h` 多组不释放（`LEGACY-24H-MULTI-01`，owner lead，expiry 2026-12-31）。

### 13.3 AC（merged from SPEC-0024；状态转录自 reviewer，不由作者重写）

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| INV44-AC-1 多组 PRE：Order 为触发组产生唯一 `group_reservation_full`，仅含该组 items；不产生 order-scope 请求 | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestMultiGroupRefundWritesGroupScopedRelease`、`TestMultiGroupOtherPRESourcesEmitGroupScope` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-2 单组（含多 warehouse fixtures）/legacy 单组保持 `order_reservation_full` 与旧行为，不回归 | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestAdmitRefundSingleGroupEmitsImmediately`、`TestAdmitRefundSystemZeroWritesOrderLevelRelease`、`TestAdmitRefundRemoteAdmissionPreWritesOrderLevelRelease` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-4（Order 段）同 refund_id 重放（含 terminal replay/outbox 清理后）不重复 append；不同组并发退款各产生至多一条 group-scope 请求 | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestMultiGroupConcurrentRefundsWriteGroupScopedReleases`、`TestMultiGroupRefundReplayAfterOutboxCleanupDoesNotAppend` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-5 POST/REVIEW 组不发 release；多组的四个 PRE 来源走同一条 group-scope 路径；legacy_24h 多组不写 release 并保留 follow-up | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestMultiGroupZeroRefundWritesGroupScopedRelease`、`TestMultiGroupOtherPRESourcesEmitGroupScope`、`TestMultiGroupPostDoesNotWriteReleaseOutbox`、`TestMultiGroupReviewRequiredDoesNotWriteReleaseOutbox`；`internal/services/order/legacy_resolution_worker_test.go`：`TestLegacy24hMultiGroupStaysBlockedWithoutRelease` | reviewer-inv44-code-01 2026-12-19 |

> 来源：SPEC-0024 §3 的 `INV44-AC-1/2/4/5`（Order 相关部分）；Inventory 相关 `INV44-AC-3/4/6` 见 SPEC-0028 §4。未改变其他 AC 状态。

### 13.4 Known gaps / follow-up

- `LEGACY-24H-MULTI-01`：legacy_24h 多组释放仍不处理（owner lead，expiry 2026-12-31）；不得把本 merge 当作已解决。
- Reviewer 非阻断 N1：`group has no items` fail-closed 子例实际先在 quota 检查被拒，未命中 `loadGroupReleaseItems` 空 items 分支，保留 follow-up；不改变 AC 判定。
- Old `order_reservation_full` missing-reservation metric gap（owner Developer，expiry 2026-12-31）不在本次 merge 关闭；不得声称已解决。
