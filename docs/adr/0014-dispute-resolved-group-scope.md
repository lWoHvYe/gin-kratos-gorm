# ADR-0014：`shipment.dispute_resolved` 增加组范围（争议退款按组归属）

- 状态：**Accepted（2026-11-30 人类批准；契约审查 round 4 PASS）**
- 日期：2026-11-29
- 修订对象：ADR-0005 §18.8 第 1404 行 `shipment.dispute_resolved` 字段行（原地增补，不删既有字段）
- 触发：多组订单的争议事件不带组，AfterSales 以 `items==0` 被 `validateAgainstOrder` 拒绝（`split orders require after-sale items`）→ Permanent/DLQ，另一组无售后单。

## 1. 目标 / 非目标

**目标**
1. 事件携带 `fulfillment_group_no`；AfterSales 按**组**建待审 REFUND_ONLY 售后单；同单多组 = 多张单，额度互不侵占。
2. 金额/数量严格沿用 **INV-47 / AC-64**（行剩余、封顶、运费 hold），不在本 ADR 重定义资金公式。
3. reopen/重复/并发/兼容的终态与不变量明确。

**非目标**
- 不自动审批/不自动打款（人类 2026-11-29 决策）。
- 不改 receipt/shipment 事实；不改组级退款准入（AC-50/AC-36）。
- 不新增金额/运费公式；沿用既有账本与责任规则。

## 2. 事实与约束

- `shipments.UNIQUE(order_no, fulfillment_group_no)`（`migrations/fulfillment/0003_group_shipments.sql:6`），`CreateShipment` 按 `(order_no, group)` 幂等 → **一组一 shipment**。
- 多组订单 `validateAgainstOrder` 要求 items（`aftersales/service.go:129-131`）。
- `shipment_items` 无 `line_no`，事件不能可靠携带订单行；组是唯一稳定归属。
- INV-41（receipt 守卫）、INV-38（组隔离）、INV-37（资金口径）、INV-42（申请不丢失）、INV-43（先准入后打款）、**INV-47（行剩余）**、**AC-64（剩余封顶/运费）**。

## 3. 决策

1. `shipment.dispute_resolved` 增加 **`fulfillment_group_no`**（新 producer 必填；registry 暂可选，见 §7）。
2. AfterSales 消费：按 `fulfillment_group_no` 取订单行，**按 INV-47/AC-64 计算每行剩余可退数量与金额**，创建 REFUND_ONLY items（`quantity = 行剩余可退`，不取订单行全量）；状态 `REQUESTED`。
3. 幂等键 `client_request_id = DISPUTE:<dispute_id>`（reopen = 新单）。**旧 producer 无 `dispute_id` 时回退 `DISPUTE:S:<shipment_no>`**（不同 shipment 不碰撞）；回退键按 shipment 归并同一 shipment 的重复事件，属兼容窗口行为。
4. 缺组：单组订单按整单行剩余处理（兼容）；多组缺组 → **fail-closed**（Permanent + 告警，不猜组）。
5. `dispute_id/status/resolved_at_unix` 按 ADR-0005 §18.8；`status` 为准，`source` 仅旧 producer 回退。

## 4. 数量与金额口径（严格引用 INV-47/AC-64）

| 项 | 定义 |
|---|---|
| items 来源 | 订单行按 `group_no = event.fulfillment_group_no` 过滤 |
| `quantity` | **该行剩余可退数量** = 订单行数量 − 已售后数量（AfterSales 账本/`after_sale_items` 汇总，`service.go:204-215` 的同一口径） |
| 剩余为 0 | 不建单；返回成功并告警（不进入 DLQ 循环） |
| `amount_cent` | 按 AC-64 行剩余金额，**以既有 `computeLineRefunds`（`refund_lines.go`）为准**（分数式仅说明口径；不得另写一套舍入，避免差 1 分） |
| `effective_amount_cent` | AfterSales 依 `after_sale_amount_ledger` 计算，不取事件值 |
| 运费 | 按 **INV-47/AC-64** 的组运费 hold/168h 补退与责任规则（`responsibility.go`/`workers.go` 既有实现，受 `freightResponsibilityEnabled` 开关）；**不引用 AC-52（SYSTEM 缺货）** |
| 组间隔离 | 每张单只占其组行剩余；组间不共享（INV-38） |

## 5. 状态与终态（AC-58）

| 场景 | 结果 |
|---|---|
| `status=RESOLVED_UPHELD` | 建 1 张 `REFUND_ONLY`/`REQUESTED`（按组剩余） |
| `status=RESOLVED_REJECTED` | no-op |
| 重复投递（同 `dispute_id`） | 幂等成功，仍 1 张 |
| 旧事件无 `dispute_id` | 回退 `DISPUTE:S:<shipment_no>`；同一 shipment 重复事件仍 1 张 |
| 同 shipment 新 `dispute_id`（reopen） | 新单；若该组行剩余为 0 → 不建单+告警；若部分剩余 → 按剩余建单（不重复退） |
| 多组订单缺组 | fail-closed（Permanent+告警） |
| 零元单 | 跳过（AC-67 所有） |

## 6. 5 个崩溃窗口（宪法附录 B）

| # | 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 |
|---|---|---|---|---|
| 1 | 本地提交后崩溃（outbox 已写、未投递） | 事件可重投；无售后单先于事件 | Fulfillment outbox relay | outbox 事件唯一；consumer 幂等 |
| 2 | consumer 本地提交后崩溃（建单已提交、ack 前） | NATS 重投；`client_request_id` 唯一 | AfterSales consumer | `uk_after_sales_client_request` |
| 3 | 重复/乱序/延迟（含 order 投影滞后） | 同 `dispute_id` 幂等；乱序 REJECTED → no-op；行剩余以 AfterSales 账本为准，不读滞后的 Order 投影 | AfterSales consumer | 每事件幂等键；状态过滤；账本唯一 |
| 4 | 取消/确认竞态 | 争议只读 shipment/receipt 事实；取消/确认由 Fulfillment 行 CAS/状态机决定，消费者不写 Fulfillment | Fulfillment（既有 CAS/状态机） | 争议不修改 shipment 状态 |
| 5 | 外部重放缺失（事件丢失） | 无事件则无售后单；由 Fulfillment 查询争议状态/人工重放补齐 | Fulfillment operator | 重放事件同 `dispute_id` 幂等 |

## 7. 兼容 / 滚动发布 / 回滚

- registry 对 `fulfillment_group_no/dispute_id/resolved_at_unix` **不新增必填**（避免滚动期旧 producer 写失败）；契约必填由 consumer fail-closed 判定（多组缺组）。
- 新 producer 首发带组；旧事件单组可消费；旧事件无 `dispute_id` 走 `DISPUTE:S:<shipment>` 回退（不碰撞、同 shipment 归并）。
- 回滚：consumer 可退回整单逻辑（仅单组）；多组缺组保持 fail-closed。
- 收口：UAT 全量新 producer 后另评估 registry 必填（owner `lead`，expiry 2026-12-31）。

## 8. 影响清单

| 文件 | 变更 |
|---|---|
| `docs/adr/0005-fulfillment-quantity-split.md:1404` | 字段行增补 `fulfillment_group_no`（原地修改） |
| `docs/contracts.md:193-194` | `.resolved` 加 `fulfillment_group_no` |
| `internal/platform/events/registry.go` | `shipmentEvent` 增 `dispute_id`/`resolved_at_unix`（`GroupNo` 已有）；不新增必填 |
| `internal/services/fulfillment/delivery.go` | resolve payload 带 `fulfillment_group_no` |
| `internal/services/aftersales/dispute_consumer.go` | 按组取行、按 INV-47 剩余建 items；缺组 fail-closed |
| `specs/0002-.../spec.md` AC-58 | 语义不变；证据补按组/剩余分支，状态仍 `有引用` |
| 测试 | `TestAC58MultiGroupCreatesPerGroupAfterSale`、`TestAC58MissingGroupFailsClosed`、`TestAC58ReopenUsesRemaining`、`TestAC58KeyIsBounded`（见 CHAIN-02 tasks） |
| `PAY-AC58-CHAIN-02` plan/tasks/evidence/台账 | 完全重置到 ADR-0014（组/剩余口径） |

## 9. 备选与否决

| 方案 | 否决理由 |
|---|---|
| 事件带 `amount_cent` | 金额权威在 Order/AfterSales；Fulfillment 不掌握优惠/运费 |
| 事件带 `items[]` | `shipment_items` 无 `line_no` |
| 按"剩余可退"由事件预判 | 剩余由 AfterSales 账本裁决（INV-47/AC-64） |
| 整单退 | 违反组隔离/INV-38 |

## 10. 决策 → AC/INV/测试映射

| 决策 | AC/INV | 检查 |
|---|---|---|
| 组字段 | AC-58；INV-38/INV-41 | 多组两组各一张单；receipt 不变 |
| 剩余口径 | INV-47；AC-64 | 有历史部分售后时第二张单按剩余；为 0 不建单 |
| 金额封顶 | AC-64 | 两张单金额合计 ≤ 组行已付 |
| 幂等/reopen | INV-42 | 重复 1 张；reopen 不重复退 |
| 缺组 fail-closed | INV-38 | 多组缺组 → Permanent+告警 |
| 兼容 | — | 单组旧事件可消费 |

## 11. 未决/假设

- 历史无组事件：单组按整单剩余；多组 fail-closed（UAT 观察，owner `lead`，2026-12-31）。
- 无 `dispute_id` 的旧事件回退键 `DISPUTE:S:<shipment>`；同一 shipment 的 reopen 在旧事件下会归并（兼容窗口，owner `lead`，expiry 2026-12-31）；新 producer 齐全后不再产生。
- registry 必填收口时点：全量新 producer 后评估。
