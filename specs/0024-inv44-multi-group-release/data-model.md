# Data Model — INV-44-MULTI-01

**Date**: 2026-12-19 | **Spec**: [spec.md](./spec.md) | **ADR**: [0042](../../docs/adr/0042-inv44-multi-group-release.md)

本 change 不新增表、不迁移。只使用既有模型；列出 group scope 所需字段与不变量。

## Existing entities

| Entity | Owner | Fields relevant | Rules |
|---|---|---|---|
| `order_fulfillment_groups` | Order | `order_no`, `group_no`, `seq`, `warehouse_id`, `status`, `reservation_state`, `refund_state`, `version` | 创建校验拒绝同订单重复 warehouse；每组一个 warehouse；DB 无唯一键 → producer 读取时验证 |
| `order_items` | Order | `order_no`, `line_no`, `sku_id`, `quantity`, `warehouse_id`, `fulfillment_group_no` | group scope 的 items 必须过滤 `fulfillment_group_no=Gx` 且聚合后覆盖该组全部 items；同一 sku+warehouse 合计 quantity；warehouse 必须等于 group.warehouse_id |
| `stock_reservations` | Inventory | `reservation_no`, `order_no`, `sku_id`, `warehouse_id`, `quantity`, `status` (HELD/CONFIRMED/RELEASED), `expires_at` | 查询键 `(order_no, sku_id, warehouse_id)`；group scope 的 warehouse 即 group 边界；不新增 group_no |
| `order_refund_admissions` | Order | `refund_id` PK, `order_no`, `group_no`, `result`, `state`, `amount_cent`, `version` | 同 refund_id 的 terminal replay 是 group scope 幂等权威；terminal PRE 才可 append release |
| `outbox_events` | Order | `event_id`, `aggregate_id`, `event_type`, `payload` | durable 投递，不是幂等账本；7 天 prune；group scope event 的 `release_id=rr:<refund_id>` |
| `refund_release_receipts`（既有） | Order | `release_id` PK, `refund_id`, `state` | 仅既有 legacy_24h ack 路径使用；本 change 不把它扩成 group scope ledger |

## Event / scope invariants

- `RefundReleaseScopeOrderReservationFull = "order_reservation_full"`：旧单组整单 scope；`group_count=1`，可多 warehouse items；release_id=`rr:<refund_id>`；quantity 只 audit。
- `RefundReleaseScopeGroupReservationFull = "group_reservation_full"`（新）：
  - `group_count=1`（本请求覆盖的组数）
  - `group_no=Gx`，`covered_group_nos=[Gx]`（或按 validator 允许的等价空/精确形式，实现时以 ADR/validator 为准）
  - `release_id=rr:<refund_id>`；refund_id/order_no 非空
  - items 非空、无重复 `(sku_id, warehouse_id)`、同一 warehouse（= Gx.warehouse_id）
  - quantity 与 `stock_reservations` 的该 (order, sku, warehouse) 数量严格相等
  - Produce: group_count>1 且四类 PRE 来源；POST/REVIEW 不发。
- `legacy_24h` multi-group：不写 release（既有 worker blocked）；follow-up `LEGACY-24H-MULTI-01`。
- 单组路径（order scope）：旧 `hasOrderReleaseEventTx(order)` guard 保留；缺 reservation 仍 no-op、quantity audit-only（旧 known gap 不关闭）。
- Inventory consumer：group scope 缺 reservation / quantity 不符 / 多 warehouse / covered/group/count 不符 → permanent→DLQ；`RELEASED` no-op；`HELD`→Release；`CONFIRMED`→TccCancelConfirm。

## State / transition

No new state. Order admission state machine and Inventory reservation states unchanged. Group scope only affects which durable release request is produced/consumed.

## Migration

**None.** No enum/constraint/schema changes. If any multi-group order violates the group↔warehouse precondition, do not guess; stop and re-design (see plan stop_conditions).
