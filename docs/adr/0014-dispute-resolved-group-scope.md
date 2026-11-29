# ADR-0014：`shipment.dispute_resolved` 增加组范围（争议退款按组归属）

- 状态：**Proposed（待独立契约审查 + 人类批准）**
- 日期：2026-11-29
- 取代/修订：ADR-0005 §18.8 的 `shipment.dispute_resolved` 字段表（增补，不删既有字段）
- 触发：`PAY-AC58-CHAIN-02` R3 2-FAIL——同组多 shipment 的第二笔争议无法确定退款金额，第一张售后单占满整单 captured

## 背景

AC-58 要求"收货后争议成立 → 进入售后/退款流程"。AfterSales 消费 `shipment.dispute_resolved` 时：
- 事件只有 `shipment_no/order_no/dispute_id/status/resolved_at_unix`（ADR-0005 §18.8），**没有组或金额**；
- AfterSales 只能按整单 `paid_cent` 建 REFUND_ONLY；同一订单第二笔争议会因 `after-sale amount exceeds remaining refundable` 被拒 → DLQ，第二笔无售后单；
- 当前 shipment 模型 `UNIQUE(order_no, fulfillment_group_no)`：**一个组一个 shipment**，组是自然的退款归属。

## 决策

1. `shipment.dispute_resolved` 事件增加 **`fulfillment_group_no`（必填）**；既有 ADR §18.8 字段（`shipment_no/order_no/dispute_id/status/resolved_at_unix`）全部保留并成为 registry 必填。
2. AfterSales 消费时按 `fulfillment_group_no` 取该组订单行（line_no/sku/warehouse/quantity/group_no），创建 **REFUND_ONLY、待审** 售后单；金额由 AfterSales 依据组行计算，不取整单。
3. 一个 (order, group) 至多一个 shipment，因此同一订单多组 = 多张售后单；不存在整单 captured 被第一笔占满的问题。
4. 仍是"待审不自动打款"（人类 2026-11-29 决策）；receipt/shipment 事实不回滚。

## 不变量

- INV-34/AC-58：receipt 保留；争议只进入售后流程。
- 退款额度：每张售后单只占其组的行金额；组间互不侵占。
- 幂等：`client_request_id=DISPUTE:<dispute_id>`（reopen 新争议 = 新单）。
- 事件：缺 `fulfillment_group_no`/`dispute_id`/`status`/`resolved_at_unix` 的 `shipment.dispute_resolved` 视为契约违规（registry 拒绝），不再静默 no-op。

## 备选与否决

| 方案 | 否决理由 |
|---|---|
| 事件带 `amount_cent` | 金额权威在 Order/AfterSales；Fulfillment 不掌握优惠/运费分摊，易漂移 |
| 事件带 `items[]` | shipment_items 无 line_no（只有 sku/quantity），无法稳定映射到订单行；组粒度已足够 |
| AfterSales 按"剩余可退"拆 | 第一笔仍占满整单，第二笔为 0；语义错误 |

## 影响

- ADR-0005 §18.8 字段表增补一行（本 ADR 覆盖）；
- `internal/platform/events/registry.go`：`shipmentEvent` 增 `dispute_id`/`resolved_at_unix`；`shipment.dispute_resolved` 必填 `fulfillment_group_no`；
- Fulfillment producer：resolve 时带 `fulfillment_group_no`；
- AfterSales consumer：按组建单/算金额；
- SPEC-0002 AC-58 语义不变，证据补"按组"分支。

## 未决/假设

- 多组订单的争议事件是否总是带组：producer 从 `shipments.fulfillment_group_no` 读取，唯一非空。
- 历史事件（无组）回退：consumer 暂按整单处理并记告警；历史量由 UAT 观察。
