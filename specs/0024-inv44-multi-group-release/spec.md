---
id: SPEC-0024
title: INV-44 多组订单组级库存释放
status: in-review
version: 0.2.0
updated_at: 2026-12-19
owner: lead
supersedes: []
superseded_by: null
adr: [0042]
change_id: INV-44-MULTI-01
---

# Feature Specification: INV-44 多组订单组级库存释放

**Feature Branch**: `0024-inv44-multi-group-release`  
**Created**: 2026-12-19  
**Status**: Draft  
**Input**: open-work P2-10 / SPEC-0001 §16.2 `INV-44-MULTI-01`；继承 [SPEC-0002 INV-44](../0002-payment-settlement-admission/spec.md) 与 [ADR-0007 §5.7](../../docs/adr/0007-payment-settlement-admission.md)，不修改 SPEC-0002 的既有 AC/INV。

## 0. 目标 / 非目标

**目标**

- 多组履约订单中，一个**未离仓**组退款准入成功（`PRE_SHIP_REVOKED`）后，Order 产生该组的持久释放请求，Inventory 只释放该组的预留；不得因为订单还有别的组而永久保留。
- 保留现有所有权：Order 是释放请求的持久 producer，Inventory 是释放/补偿确认的唯一执行者；不把库存状态回写责任移回 Order。
- 保持单组行为、零元、TCC、缺货、售后来源的现有语义不退化，且请求/重试/重放在组粒度幂等，排除超卖、重复释放和跨组泄漏。

**非目标**

- 不在任一单组退款时释放整张多组订单的所有预留。
- 不改变已离仓组的回库/restock 流程，不改变 `AC-27/AC-27A` 的关闭谓词。
- 不做生产数据回填/scan worker；不处理生产 cutover；不新增公开 RPC。
- 不改变退款金额、许可、运单或 Payment 执行路径。

## 1. 背景与当前缺口

`SPEC-0002` INV-44 要求未离仓组的预留由 Inventory 释放，订单负责先产生 durable release request。当前 `internal/services/order/refund_release.go` 的 `appendRefundReleaseTx` 在 `groupCount != 1` 时只记录 `log.Warn("multi-group refund keeps inventory reservations (P1/manual)")` 后返回：**不发 outbox、无重试、无人工队列**。这使多组订单在退款后预留永久滞留，属于已知行为缺口，不是实现细节。

当前数据模型：

- 组由 `order_fulfillment_groups` + `order_items.fulfillment_group_no` 表达；插入时同一个订单不允许重复 warehouse。
- Inventory `stock_reservations` 的唯一键/查询键是 `(order_no, sku_id, warehouse_id)`，当前没有 group 列；单组 release 事件带 order 的 items。
- 事件 `events.RefundReleaseRequested` 目前只接受 `release_scope=order_reservation_full`，validator/consumer 拒绝 `group_count != 1`；`hasOrderReleaseEventTx` 按 order 维度去重。

## 2. 行为要求

1. 对于多组订单的任意未离仓组 `Gx`，当该组的 `PRE_SHIP_REVOKED` 退款准入在 Order 事务内成功时，Order 必须为该组写且只写一条 durable release 请求；请求的 items/数量必须仅来自 `Gx` 的 order items，不能包含同订单其他组的商品，也不能退化成整单 full release。
2. Inventory 消费该请求时只处理该组所属 warehouse 的预留；同一订单的其他组预留、其他订单预留、已离仓组的履约事实均不受影响。
3. 已离仓组（POST 准入）继续不产生 release；其库存处置仍按既有退货/回库路径。
4. 幂等与并发：同一个组的同一退款/释放 ID 重放或重复投递不得造成第二次释放；不同组并发退款必须各自独立产生请求、各自精确释放一次，不能因订单级“已有事件”而互相吞掉。
5. 释放失败继续走既有 durable outbox / consumer retry / DLQ / 告警；不得重新引入“只 log 后静默成功”的多组路径。
6. 现有单组订单的 `order_reservation_full` 行为、事件兼容性与消费者拒绝非法事件的 fail-closed 语义不得回归。

## 3. AC（候选，待 Clarify 后定稿）

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| INV44-AC-1 多组单组 PRE：Order 产生仅含 G1 的释放请求，不包含 G2 | 未验证 | test | 待新增 | — |
| INV44-AC-2 Inventory 仅释放 G1 的预留；G2 的预留保持，后续 G2 退款可独立释放 | 未验证 | test | 待新增 | — |
| INV44-AC-3 同组重放幂等；G1/G2 并发释放各自一次、无跨组影响 | 未验证 | test | 待新增 | — |
| INV44-AC-4 POST/已离仓组不发 release；单组与各 PRE 来源（含零元）不回归 | 未验证 | test | 待现有测试 + 新增 | — |
| INV44-AC-5 释放请求/执行失败可重试、可观测；不出现多组静默 no-op | 未验证 | test / metric | 待新增 | — |

## 4. 状态所有权与边界

| 状态/动作 | 唯一写入方 | 约束 |
|---|---|---|
| release request（outbox） | Order | 与 `AdmitRefund` 同事务；多组按组产生，不丢弃 |
| 库存预留 `stock_reservations` | Inventory | 按组/仓释放；Order 不直接写库存 |
| refund admission / 组退款状态 | Order | 不因释放请求改变 |
| Payment / 许可 / 运单 | 各自原所有者 | 本 change 不改语义 |

**已确认（Clarify Q1）的组/仓身份假设**：现有订单组插入拒绝同一订单重复 `warehouse_id`，而 reservation key 已含 `order_no + sku + warehouse`；因此 warehouse 作为库存侧 group 的天然边界，不给 reservations 增加 group 列、不做迁移。读取时仍校验该不变量；若历史数据违反，fail-closed 并另案，不猜测释放。

## 5. 异常 / 恢复 / 兼容

- 订单没有组、组无 warehouse、组 items 为空、同订单出现重复 warehouse/未知组：fail-closed，不得猜测释放；按现有 outbox/事务回滚策略处理。
- 消费者遇非法 scope/group 组合、数量/仓库不一致、找不到预留：沿用永久失败/DLQ 或重试分类，不得静默成功。
- 新 group-scoped 事件与旧单组 `order_reservation_full` 并存需要有顺序的发布/回滚策略（Clarify Q5）；不得让旧消费者把新 scope 误当整单释放。
- 无 schema 迁移仅在“warehouse 唯一标识 group”的假设成立且人类确认时成立；否则走新 ADR 的 schema 方案。

## 6. Clarify decisions（2026-12-19 human 已确认）

| question | decision (proposal) | owner | status(open/closed) | approved_by | date |
|---|---|---|---|---|---|
| Q1 组与库存预留如何对上：沿用“同订单 warehouse 唯一=组” invariant，还是给 reservation 加 group_no/迁移？ | 沿用 warehouse 唯一不变量；不新增 group_no、不做迁移；读取时校验，历史数据违反则 fail-closed | human | closed | human | 2026-12-19 |
| Q2 新事件语义：新增 `release_scope=group_reservation_full`，还是复用 `order_reservation_full` 并仅缩小 items？ | 新增 `group_reservation_full`；旧 `order_reservation_full` 的整单语义不变 | human | closed | human | 2026-12-19 |
| Q3 幂等去重：`hasOrderReleaseEventTx(order)` 改为按 `release_id`（`rr:<refund_id>`）检查；是否每个 group 退款一个 release_id？ | 按 `release_id` 去重，允许同订单不同组各一条 | human | closed | human | 2026-12-19 |
| Q4 覆盖范围：TCC/system_zero/system_shortage/aftersale 都走多组 group scope；legacy_24h 是否也扩展到多组？ | TCC/system_zero/system_shortage/aftersale 走 group scope；legacy_24h 暂保持单组并登记剩余缺口 | human | closed | human | 2026-12-19 |
| Q5 上线顺序/回滚：是否先上可接受新 scope 的 Inventory consumer，再上 Order producer；要不要 flag？ | Inventory consumer 先行；不加 feature flag | human | closed | human | 2026-12-19 |

## 7. 未决与非目标提醒

- 本 Spec 是 draft；未修改 SPEC-0002 的 AC/INV 状态，未新增 ADR 批准，未声称 AC 已验证。
- `SPEC-0002` 是现行 active 契约；本 change 只承接其 INV-44 的多组缺口并引用它，不重写 0002。
- 任何实现改动前必须先按 R3 高风险完成 Clarify（human 确认）、契约 B、人类批准、plan/tasks 与红测试。
