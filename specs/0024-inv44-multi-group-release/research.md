# Research — INV-44 多组订单组级库存释放

**Date**: 2026-12-19 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

## 已确认的现状事实（只读）

- `internal/services/order/refund_release.go` 的 `appendRefundReleaseTx` 在 `groupCount != 1` 时只 `log.Warn("multi-group refund keeps inventory reservations (P1/manual)")` 并 `return nil`；无 outbox、无重试。
- `order_fulfillment_groups` 的创建校验（`internal/services/order/service.go:1261-1271`）要求同订单各组 warehouse 不重复、order item warehouse 必须等于其组 warehouse；`migrations/order/0011_fulfillment_groups.sql` 没有 `(order_no, warehouse_id)` 唯一键，故读取仍需验证。
- 单组 fixtures（`refund_release_integration_test.go:242`、`:339` 等）有 G1 同组 W1+W3，且断言 `order_reservation_full`；单组不是 group scope。
- `stock_reservations` 以 `(order_no, sku_id, warehouse_id)` 为查询键，没有 group 列；Inventory 本地看不到 group/order items。
- `events.RefundReleaseRequested` 当前只接受 `order_reservation_full`；`validateRefundRelease` 要求 release_id=`rr:<refund_id>`、group_count 为正等；consumer 在 `group_count != 1` 时 permanent，并且旧 scope 对 missing reservation 是 no-op、quantity 不比较。
- `outbox_events` 7 天后 prune；`release_id` 不是 outbox 的持久唯一键。`order_refund_admissions` 的 PK 是 `refund_id`，AdmitRefund 在订单锁/terminal replay 下对同一 refund 不重跑 append 路径。
- `legacy_resolution_worker.go` 多组路径 `errLegacyCompensationBlocked`，本 change 不扩展它；`docs/open-work.md` P3-16 已登记 `LEGACY-24H-MULTI-01`。

## 决策（对应 SPEC-0024 v1.0.0 / ADR-0042）

1. **组边界**：只有多组订单的 group scope 依赖“每组单 warehouse、item warehouse 与组一致”；单组（含多 warehouse 旧 fixtures/历史数据）保持 `order_reservation_full`。不加 `stock_reservations.group_no`，不做迁移。
2. **Scope 矩阵**：见 SPEC §2.1；多组四个 PRE 来源 → `group_reservation_full`；单组四来源 → `order_reservation_full`；legacy_24h 多组不释放。
3. **幂等**：`release_id=rr:<refund_id>` 只作 correlation；durable authority 是 `order_refund_admissions.refund_id` PK + 订单锁 + terminal replay。单组 order scope 保留 `hasOrderReleaseEventTx(order)` guard；多组 group scope 不按 order guard，同 refund_id 至多一次。
4. **错误矩阵**：见 SPEC §5；group scope 缺 reservation、quantity 不符、多 warehouse、covered/group/count 不符 → permanent→DLQ；旧 order scope no-op/audit-only 保留（旧 missing metric gap 不关闭）。
5. **发布/回滚**：consumer-first、无 flag；producer 先行回滚，consumer 不得在 producer 仍可能写时回滚；outbox/DLQ 不 purge，producer 停止且无在途后才可回滚 consumer。

## 备选（未采用）

- 复用 `order_reservation_full` 只缩 items：字面整单语义与 validator 冲突，可能误导消费者；未采用。
- 把单组也改成 group scope：单组多 warehouse fixtures/历史行为回归；未采用。
- 给 `stock_reservations` 加 group_no/迁移：Q1 已确认无需，且有历史数据拆分/回填成本；仅若多组 warehouse 不变量不成立才另案。
- 用 outbox 的 release_id 查询做幂等：7 天 prune、无索引/唯一约束；未采用。
- 任一单组退款释放整单/仅全部退款后整单释放：跨组超卖或不能解决部分组长期滞留；未采用。

## Unknowns

- 未在生产数据上实查 group↔warehouse 不变量；已列入 stop condition，实现时以读取校验和集成 fixtures 验证。当前无 NEEDS CLARIFICATION；Spec 已批准。
