# PAY-AC58-CHAIN-03 plan（R3；四服务 AC-58 端到端 harness）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-03` |
| 级别 | 实现变更（test-only harness；无生产逻辑） |
| 风险层 | R3 code-only（跨服务；无新契约） |
| base | `0ca9f76` |
| 依据 | SPEC-0002 AC-58；ADR-0014；`PAY-AC58-CHAIN-01/02` |
| 前置 | CHAIN-02 SCOPED-PASS（按组售后）；CHAIN-01 半段 harness |

## 目标

在 `internal/integration` 扩展为四服务（Fulfillment/AfterSales/Order/Payment）真实 DB + 真实服务：

1. Fulfillment：`ConfirmReceipt → OpenReceiptDispute → ResolveReceiptDispute(UPHELD)`，读 outbox 的 `shipment.dispute_resolved`。
2. AfterSales：用事件 JSON 调 `HandleDisputeResolvedJSON` → 建 `REFUND_ONLY/REQUESTED`（按组）。
3. AfterSales：`Approve` + `Refund` → 调 Order `AdmitRefund`（POST，组已发货）→ Payment `Refund`。
4. 断言：`refund_applications` POST/DONE、Payment 退款行、订单 refunded 投影、receipt/shipment 不回滚。

## 接线

| 组件 | 方式 |
|---|---|
| DB | 4 个 disposable DB，各跑真实 `migrations/{order,fulfillment,aftersales,payment}` |
| Order 服务 | 现有；注入 Payment/Fulfillment 端口（in-process adapter） |
| Payment 服务 | 真实；需 Order 客户端 adapter（GetOrder/MarkPaid/CancelOrder） |
| AfterSales 服务 | 真实；需 Order/Payment 客户端 adapter |
| Fulfillment 服务 | 现有；需 Order 客户端 adapter（确认收货） |
| 事件 | 从 fulfillment `outbox_events` 取 payload；`HandleDisputeResolvedJSON`（需在 aftersales 导出） |

## AC→检查

| 检查 | 期望 |
|---|---|
| 售后单 | 1 张 REFUND_ONLY/REQUESTED，组/金额按 ADR-0014 |
| 准入 | Order `AdmitRefund` = POST_SHIP_ALLOWED；`refund_applications` 行存在（DONE 投影需 Order `payment.refunded` 消费者，见未覆盖） |
| 退款 | Payment `refunds` 行 + `payment.refunded` outbox；订单 refunded 投影 |
| 不回滚 | receipt 1 行、shipment RECEIVED、dispute RESOLVED_UPHELD |

## 停止条件

- 需要改生产逻辑（除导出 JSON handler）→ 停，回人类。
- 适配器无法在不复制业务逻辑下接线 → 停，记录缺口。
- 端到端失败无法区分夹具 vs 实现 → 停。

## 允许/禁止路径

- 允许：`internal/integration/**`、`internal/services/aftersales/dispute_consumer.go`（仅导出 JSON handler）、`docs/**`。
- 禁止：其他生产代码、`migrations/**`、`api/**`、Spec/ADR。

## 已知限制（owner/expiry）

- 单组/单 shipment 路径；多组由 CHAIN-02 单测覆盖。owner `lead`；2026-12-31。
- 不接 NATS/DTM；用 outbox JSON + in-process adapter。owner `lead`；2026-12-31。
- 运营审批用服务调用直接驱动，不测 UI。owner `lead`；2026-12-31。
- `payment.refunded` → Order 投影（`refund_applications=DONE`/订单 refunded）未接入 harness（需 NATS 或导出消费者）；AC-58 的"退款完成"投影仍由 AC-55/消费者证据另行覆盖。owner `lead`；2026-12-31。
