# 0042 — INV-44 多组订单组级库存释放（PROPOSED）

| 项 | 值 |
|---|---|
| Status | **PROPOSED 2026-12-19（Clarify 已由 human 确认；待 contract B/人类批准）** |
| Change ID | `INV-44-MULTI-01` |
| Tier | 契约 / 实现（R3 高风险：退款、库存、跨服务） |
| Base | `88cb34a` |
| Deciders | human（待定） |
| Related | [SPEC-0024](../../specs/0024-inv44-multi-group-release/spec.md)、SPEC-0002 INV-44、ADR-0007 §5.7、ADR-0007 Amendment 1 addendum `INV-44-MULTI-01` |

## 背景

`appendRefundReleaseTx` 对多组订单直接 `return nil`（只 `log.Warn("multi-group refund keeps inventory reservations (P1/manual)")`），因此 INV-44 在多组订单上不成立：组退款后预留永久保留，无 outbox、重试或告警路径。SPEC-0002 INV-44 和 ADR-0007 §5.7 已确定 owner：**Order 负责持久 release request，Inventory 执行 Release/TccCancelConfirm**；本 ADR 只补多组场景的契约和设计。

## 决策（2026-12-19 Clarify 已由 human 确认；待 contract B/人类批准）

1. **组边界沿用现有 warehouse 唯一性**：`insertFulfillmentGroups` 拒绝同一订单重复 warehouse，因此仓库可作为 Inventory 侧 group 的天然边界：
   - `loadOrderReleaseItems` 读取 `order_items WHERE order_no=? AND fulfillment_group_no=?` 的该组 items（聚合/校验同现有）；
   - 不新增 `stock_reservations.group_no` 列、不做迁移；若发现历史数据不满足该不变量，fail-closed 并另立 schema 方案。
2. **新增 group-scoped 事件语义**：`RefundReleaseRequested` 接受新的 `release_scope=group_reservation_full`；该 scope 必须有：
   - `group_count=1`（本请求覆盖的组数，不是订单总组数）；
   - `group_no=触发退款的组`，`covered_group_nos=[group_no]`；
   - items 仅来自该组，且同一 warehouse；`release_id=rr:<refund_id>`。
   旧的 `order_reservation_full` 继续用于既有的单组/legacy 路径，不改变其语义。消费者/validator 对两种 scope 分别校验并 fail-closed 拒绝非法组合。
3. **Order producer**：`appendRefundReleaseTx` 不再因 `group_count>1` 直接 no-op；PRE 准入（含 after-sale/system-zero/system-shortage/TCC）为触发组写一条 group-scoped 请求。POST/已离仓组仍不写。`hasOrderReleaseEventTx(order)` 改为按 `release_id` 的去重检查，允许同订单不同组多条 release。
4. **Inventory consumer**：接受 `group_reservation_full`，只释放该 group's warehouse 的 reservation；对 HELD 走 Release，对 CONFIRMED 走 TccCancelConfirm；对缺失/不一致保持现有 no-op 或 permanent/DLQ 语义。重放幂等由 release_id + reservation 状态机保证。
5. **发布兼容**：必须先部署能接受新 scope 的 Inventory consumer，再部署 Order producer；旧的 `order_reservation_full` 仍工作。Clarify Q5 已确认不加 feature flag。

## 状态所有权（不变）

| 事实/动作 | 唯一 owner |
|---|---|
| refund admission / release request outbox | Order |
| 库存预留释放/补偿确认 | Inventory |
| Payment/许可/运单/退货回库 | 各自原 owner（本 change 不改） |

## 备选与否决

- **复用 `order_reservation_full` 并只把 items 缩小到 G1**：字面“整单 full release”与实际语义不符，validator/consumer 的契约检查会被绕过；拒绝（除非 human 在 Clarify 明确要求最小改动）。
- **给 `stock_reservations` 增加 `group_no` 列并回填**：需要数据迁移/拆分聚合 quantity，成本大；若 warehouse 唯一不变量成立则无必要；如该不变量不成立，必须改走此方案。
- **任一单组退款就释放整单预留**：会释放仍在履约的其他组的库存，造成超卖；否决。
- **仅在所有组退款后整单释放**：不能解决部分组退款后预留长期保留（INV-44），否决。

## 验证

- 现有 `refund_release`/Inventory consumer 测试保持；新增测试至少覆盖 SPEC-0024 AC-1..5（多组 PRE 请求、仅释放触发组、重放幂等、并发、POST no-release、单组兼容）。
- 需要独立 B：本 change 为 R3 高风险，contract B + code B，另需 A-Preflight、真实 seam E2E/负例/并发；不得以单测/doctor 代替 outcome。
- 主要风险：同一订单多组共享 warehouse（若可能）、CONFIRMED 预留的组级取消确认、旧 scope/consumer 升级顺序、`hasOrderReleaseEventTx` 历史数据、零元/legacy 覆盖。

## 后果

- 多组订单的 PRE 退款不再 silent no-op；每个符合条件组的库存被精确释放，且可重试、可审计。
- 需改 `internal/platform/events` 的 scope/validator、Order producer、Inventory consumer 及测试；不改退款/许可/运单/支付的状态所有权。
- Clarify 已确认沿用 warehouse 唯一不变量；若实现前发现历史数据违反，则停并另案，不得自行加迁移方案。

## Clarify 结论（2026-12-19 human 已确认）

1. 组↔仓库：沿用“同一订单 warehouse 唯一”的现有 invariant；不加 group 列/迁移。
2. 新 scope：`group_reservation_full`；旧 `order_reservation_full` 保持整单语义。
3. 幂等：按 `release_id`（`rr:<refund_id>`）去重，同订单不同组可各一条。
4. 来源：TCC/system_zero/system_shortage/aftersale 都走 group scope；legacy_24h 暂保持单组并登记缺口。
5. 发布：Inventory consumer 先行，不加 feature flag。
