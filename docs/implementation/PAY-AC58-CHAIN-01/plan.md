# PAY-AC58-CHAIN-01 plan（R3 code-only；跨界 harness）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-01` |
| 级别 | 实现变更（test-only；新增跨服务测试 harness，无生产代码） |
| 风险层 | **R3 code-only**（跨服务 + 资金链路；已批准 SPEC-0002 AC-58，不改 Spec/ADR） |
| base | `31ef2b9`（`PAY-T5-01` 收口后） |
| 依据 | SPEC-0002 v1.13 AC-58；`docs/implementation/PAY-T5-01/evidence/pay-t5-01/evidence.md` §3e（AC-58 因果链未覆盖）；ADR-0007 §4.1（生效支付与订单级金额） |
| 模式 | Implement → Review-fix（G2+G3；跳过 PO/Architect；不新建 Spec/ADR） |

## 目标

补 AC-58 的**最小跨服务边界测试**：在**两个真实 DB**（各自跑真实 `migrations/`）上，
1. Fulfillment 侧：`ConfirmReceipt` 写 receipt → `OpenReceiptDispute` → `ResolveReceiptDispute(UPHELD)`；
2. Order 侧：对同 order/group 以 `source=aftersale` 调用 `AdmitRefund`，断言 `POST_SHIP_ALLOWED`、admission/commitment 写入、订单仍 `PAID`、许可仍 `CONSUMED`；
3. 回查 Fulfillment：receipt 仍 1 行、shipment 仍 `RECEIVED`、dispute 仍 `RESOLVED_UPHELD`（不回滚）。

## 非目标

- 不接 AfterSales 服务（用 `source=aftersale` 模拟其边界），不做部署式 E2E。
- 不改生产代码、迁移、Spec/ADR、现有测试。
- 不覆盖 AC-62 的跨服务 task 校验（既有 known limitation）。

## 模型表

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 |
|---|---|---|---|---|
| `shipment_receipts` 行 | Fulfillment | 1 行；`UPHELD` 后不删除 | ConfirmReceipt / Resolve | SPEC-0002 AC-58 |
| `shipments.status` | Fulfillment | `SHIPPED → RECEIVED`；争议不回退 | ConfirmReceipt | 同上 |
| `delivery_disputes.status` | Fulfillment | `OPEN → RESOLVED_UPHELD` | Resolve | 同上 |
| `order_refund_admissions` | Order | `POST` 一行 | AdmitRefund | SPEC-0002 AC-50/58 |
| `order_refund_commitments` | Order | `RESERVED` | AdmitRefund | 同上 |
| `orders.status` | Order | 仍 `PAID`（AdmitRefund 不改生命周期） | AdmitRefund | 同上 |
| `orders.refund_state` | `BlockShipmentForRefund` | **本测试不置位**：`AdmitRefund` 不写该列，写入者是 `BlockShipmentForRefund`（`settlement.go:449-457`），本测试不调用 | 本测试不触发 | 同上 |
| `order_shipping_permits.state` | Order | 仍 `CONSUMED` | AdmitRefund | 同上 |

## AC→检查

| 检查 | 期望 |
|---|---|
| 争议成立 | `delivery_disputes.status=RESOLVED_UPHELD`，reason/operator 记录 |
| receipt 保留 | `shipment_receipts` 仍 1 行；`shipments.status=RECEIVED` |
| 退款准入 | `AdmitRefund` 返回 `POST_SHIP_ALLOWED`；admission `result=POST_SHIP_ALLOWED`；commitment `RESERVED` |
| 不取消/不回滚 | 订单 `PAID`、许可 `CONSUMED`、无 `CANCELLED` 状态日志；receipt/shipment 不变 |

## baseline_impact

- 无生产代码/迁移/Spec/ADR 变更；仅新增 `internal/integration/` 测试与 docs。
- 测试创建两个 disposable DB（`mall_chain_order_*`、`mall_chain_fulfillment_*`），跑真实迁移；不触碰运行库。

## stop_conditions

- 真实迁移无法在 disposable DB 跑通 → 停，记录（不退回内联 DDL）。
- 需要改生产代码/迁移才能构造事实 → 停，回人类。
- Fulfillment/Order 任一侧断言失败 → 停，区分实现缺陷 vs 测试夹具。
- 任何 `browse/checkout` 相关代码被触碰 → 停。

## 允许/禁止路径

- 允许：`internal/integration/**`、`docs/**`。
- 禁止：生产代码（`internal/services/**` 非 `_test.go`）、`migrations/**`、`api/**`、Spec/ADR 正文。

## 已知限制（owner/expiry）

- 不接 AfterSales；`source=aftersale` 只模拟其边界。owner `lead`；expiry 2026-12-31。
- 两 DB 同 MySQL 实例；跨实例/网络分区不在本测试。owner `lead`；expiry 2026-12-31。
- 仅覆盖 AC-58 的单组路径；多组/承运商签收不在本 change。owner `lead`；expiry 2026-12-31。
- 首单并发与退款 vs 发货竞态未覆盖（测试中的“并发”仅为 terminal 后的幂等重放）。owner `lead`；expiry 2026-12-31。
