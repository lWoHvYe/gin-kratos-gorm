# ADR-0014：`shipment.dispute_resolved` 增加组范围（争议退款按组归属）

- 状态：**Proposed（待独立契约审查 round 2 + 人类批准）**
- 日期：2026-11-29（round 2 修订）
- 修订对象：ADR-0005 §18.8 第 **1404 行** `shipment.dispute_resolved` 字段行（原地增补，不删既有字段）
- 触发：`PAY-AC58-CHAIN-02` 的 B3——**多组订单**的争议事件不带组，AfterSales 无 items 建 REFUND_ONLY 被 `validateAgainstOrder` 以 `split orders require after-sale items` 拒绝（Permanent/DLQ），第二笔（另一组）无售后单。

## 1. 目标 / 非目标

**目标**
1. 争议事件携带 `fulfillment_group_no`，AfterSales 按**组**创建待审 REFUND_ONLY 售后单；同单多组 = 多张单，互不侵占额度。
2. 明确金额口径：按组订单行计算，`amount_cent` = Σ `line_paid_cent`（不含运费）；`effective_amount_cent` 由 AfterSales 计算，事件不携带金额。
3. 明确 reopen/重复投递/并发/兼容的终态与不变量。

**非目标**
- 不自动审批/不自动打款（人类 2026-11-29 决策）。
- 不改 receipt/shipment 事实；不改组级退款准入（AC-50/AC-36）。
- 不覆盖拆单的运费分摊（争议只退行金额，运费由 AC-52/售后规则另行处理）。

## 2. 事实与约束

- `shipments`：`UNIQUE(order_no, fulfillment_group_no)`（`migrations/fulfillment/0003_group_shipments.sql:6`），`CreateShipment` 按 `(order_no, group)` 幂等（`fulfillment/service.go:82-133`）→ **一组一 shipment**；不存在"同组多 shipment"。
- 一个订单可有多个组；`AFTERSALES.validateAgainstOrder` 对 `FulfillmentGroups > 1` 且 `items == 0` 直接拒绝（`aftersales/service.go:129-131`）。
- `shipment_items` 只有 `sku_id/quantity`（无 `line_no`），因此事件不能可靠携带订单行；组是唯一稳定归属。
- INV-41（receipt 守卫）；INV-38（组级隔离）；INV-37（资金口径）；INV-43（组级先准入后打款）；INV-42（退款申请不丢失）。

## 3. 决策

1. `shipment.dispute_resolved` 增加 **`fulfillment_group_no`**（契约字段；新 producer 必填）。
2. AfterSales 消费：取该组订单行（`line_no/sku_id/warehouse_id/quantity/group_no`）作为 REFUND_ONLY items；`expected_amount_cent` = Σ 该组 `line_paid_cent`；创建后状态 `REQUESTED`（待审）。
3. 幂等键：`client_request_id = DISPUTE:<dispute_id>`（reopen 即新争议 = 新单）；无 `dispute_id` 的旧事件回退 `DISPUTE:S:<shipment_no>`。
4. 缺组的消费行为：订单仅 1 组 → 按整单行处理（兼容）；订单 ≥2 组且事件无组 → **fail-closed**：`Permanent` + 告警日志（不得静默 no-op，也不得猜组）。
5. `dispute_id/status/resolved_at_unix` 按 ADR-0005 §18.8 保留；`status` 为准，`source` 仅旧 producer 回退。

## 4. 金额与行口径

| 项 | 定义 |
|---|---|
| items 来源 | 订单行按 `group_no = event.fulfillment_group_no` 过滤；`quantity` = 订单行数量（不是"剩余可退"） |
| `amount_cent` | 该组行 `line_paid_cent` 之和；事件不携带金额 |
| `effective_amount_cent` | AfterSales 依既有额度账本计算（`captured/consumed`）；不取事件值 |
| 运费 | 争议退款不含运费；运费责任按 AC-52/售后规则另行判定 |
| 额度校验 | `validateAgainstOrder` + `after_sale_amount_ledger`；组间不共享额度 |
| 重复/reopen | 行数量或额度不足 → `InvalidArgument`；consumer 转 `Permanent` 并告警（**不重复退款**），不做无限重试 |

## 5. 状态与终态（AC-58）

| 场景 | 结果 |
|---|---|
| `status=RESOLVED_UPHELD` | 建 1 张 `REFUND_ONLY`/`REQUESTED`；不自动打款 |
| `status=RESOLVED_REJECTED` | no-op |
| 重复投递（同 `dispute_id`） | 幂等成功，仍 1 张 |
| 同 shipment 新 `dispute_id`（reopen） | 新单；若前单占用同一组行/额度 → 拒绝并告警，不重复退款 |
| 多组订单缺组 | fail-closed（Permanent+告警） |
| 零元单 | 跳过（AC-67 所有） |

## 6. 崩溃窗口与恢复所有者（5 窗口）

| # | 窗口 | 结果 | 恢复所有者 |
|---|---|---|---|
| 1 | producer 写 outbox 前崩溃 | 无事件；争议事实仍在 fulfillment | Fulfillment operator 重试（不重复扣款） |
| 2 | outbox 已提交、NATS 未投递 | 事件可重投；consumer 幂等 | Fulfillment outbox relay |
| 3 | consumer 收到、建单事务未提交 | 无售后单；NATS 重投 | AfterSales consumer（at-least-once） |
| 4 | 售后单已建、worker 未审批/退款 | 单保持 `REQUESTED`；无资金动作 | AfterSales worker/运营 |
| 5 | 退款执行中崩溃 | 由既有 `after_sale_refund_tasks` + Payment 幂等恢复 | AfterSales worker |

## 7. 兼容 / 滚动发布 / 回滚

- **registry 不收紧**：`fulfillment_group_no`/`dispute_id`/`resolved_at_unix` 在 registry schema 中为**可选字段**（避免旧 producer 在滚动期写事件失败）；契约必填由 **consumer fail-closed** 判定（多组缺组 → Permanent+告警）。
- 新 producer 首发：Fulfillment 带组/`dispute_id`/`status`/`resolved_at_unix`；旧 producer 事件仍可消费（单组）。
- 回滚：consumer 可回退到"整单"逻辑（仅单组）；多组缺组仍 fail-closed，避免错退。
- 收口：待 UAT 全量新 producer 后，另行评估 registry 必填（owner `lead`，expiry 2026-12-31），不在本 ADR 内强制。

## 8. 影响清单

| 文件 | 变更 |
|---|---|
| `docs/adr/0005-fulfillment-quantity-split.md:1404` | 字段行增补 `fulfillment_group_no`（本 ADR 覆盖该行） |
| `docs/contracts.md:193-194` | `.resolved` 字段加 `fulfillment_group_no` |
| `internal/platform/events/registry.go` | `shipmentEvent` 增 `dispute_id`/`resolved_at_unix`（`fulfillment_group_no` 已有 `GroupNo`）；**不新增必填** |
| `internal/services/fulfillment/delivery.go` | resolve payload 带 `fulfillment_group_no`（读 shipments 行） |
| `internal/services/aftersales/dispute_consumer.go` | 按组建 items/金额；缺组 fail-closed；幂等键 |
| `specs/0002-.../spec.md` AC-58 | 语义不变；证据补"按组"分支，AC 状态仍 `有引用` |
| `PAY-AC58-CHAIN-02` plan/evidence/台账 | 按本 ADR 重置，声明金额/组口径 |

## 9. 备选与否决

| 方案 | 否决理由 |
|---|---|
| 事件带 `amount_cent` | 金额权威在 Order/AfterSales；Fulfillment 不掌握优惠/运费分摊 |
| 事件带 `items[]` | `shipment_items` 无 `line_no`，无法稳定映射订单行 |
| 按"剩余可退"拆 | 组内行数量/额度由 AfterSales 账本裁决；事件不应预判 |
| 不扩展契约、整单退 | 多组订单缺 items 被拒；整单退违反组级隔离 |

## 10. 决策 → AC/INV/测试映射

| 决策 | AC/INV | 检查 |
|---|---|---|
| 组字段 | AC-58；INV-38/INV-41 | 多组订单两组各一张单；receipt 不变 |
| 金额=组行 | INV-37/INV-43 | 两张单金额分别=各自组行和；额度不侵占 |
| 幂等/reopen | INV-42 | 重复投递 1 张；reopen 不重复退 |
| 缺组 fail-closed | INV-38 | 多组缺组 → Permanent+告警 |
| 兼容 | — | 单组旧事件仍可消费 |

## 11. 未决/假设

- 历史无组事件：单组按整单处理；多组 fail-closed（UAT 观察，owner `lead`，2026-12-31）。
- registry 必填的收口时点：待全量新 producer 后另行评估。
