# PAY-AC58-CHAIN-04 plan（R3；Order 投影接缝）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-04` |
| 级别 | 实现变更（test-only harness + 导出 JSON seam） |
| 风险层 | R3 code-only |
| base | `1bc69ce` |
| 依据 | AC-58；AC-55（投影）；CHAIN-03 的 SCOPED 边界 |
| 目标 | 把 Payment 的 `payment.refunded` 事实投影到 Order，断言 `refund_applications=DONE` 与订单 refunded；补 after-sale 断言 |

## 非目标

- 不改消费者逻辑；只导出 JSON seam（与 AfterSales 同模式）。
- 不接 NATS/DTM；不覆盖多组/并发。

## 步骤

1. Order `HandlePaymentRefundedJSON`（解码 → 校验 → `applyPaymentRefunded`）。
2. harness：worker 完成后读 payment outbox `payment.refunded`，调用该 seam；断言：
   - **（修正）** POST 准入路径不建 `refund_applications` 行，`DONE` 不适用；改为断言订单投影 `refunded_cent/refund_status/refund_state`；
   - `orders.refunded_cent=1000`、`refund_status=REFUNDED`、`refund_state=FULL`；
   - after-sale `type=REFUND_ONLY`、`amount_cent=1000`、item group=G1、key `DISPUTE:<id>`；
   - receipt/shipment 不变。
3. `-race` 回归；证据 + 独立 R3。

## 停止条件

- 需要改消费者/投影逻辑 → 停（本 change 只接缝）。
- 投影失败无法区分夹具 vs 实现 → 停。

## 允许/禁止

- 允许：`internal/integration/**`、`internal/services/order/refund_consumer.go`（仅导出 seam）、`docs/**`。
- 禁止：其他生产逻辑、迁移、proto、Spec/ADR。

## 已知限制（owner/expiry）

- 只覆盖单组/单 shipment；NATS/DTM、多组、并发未覆盖。owner `lead`；2026-12-31。
