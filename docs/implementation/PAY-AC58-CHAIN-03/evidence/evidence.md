# evidence — PAY-AC58-CHAIN-03（R3；四服务 harness）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-03` |
| 级别 | 实现变更（test-only harness；仅导出 JSON handler） |
| 风险层 | R3 code-only |
| 依据 | SPEC-0002 AC-58；ADR-0014；CHAIN-01/02 |
| base | `0ca9f76` |
| head | `4867b4b` |
| 结论 | 端到端通过（SCOPED：Order 投影未接）；待独立 R3 |

## 实现

`internal/integration/ac58_chain3_test.go`：

- 4 个 disposable DB，各跑真实 migrations（order/fulfillment/aftersales/payment）；
- in-process adapters：Order 作为 AfterSales/Fulfillment 的客户端（真实服务转发）；**Payment 的 order port 用空 adapter**（RefundOrder 路径未调用 Order）、**Order 的 fulfillment port 用 stub**（`chainFulfillment{}`，ListShipments 空）——不是全部真实接线；
- 流程：Fulfillment `ConfirmReceipt → OpenReceiptDispute → Resolve(UPHELD)` → 读 outbox `shipment.dispute_resolved` → `aftersales.HandleDisputeResolvedJSON` → `Approve` → `Refund`（建任务）→ 启动 `RunRefundWorker` → 断言。

## AC-58 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 争议成立 → 售后 | 1 张 `REFUND_ONLY` 售后单（按组） | PASS |
| 审批 + 退款任务 | `Refund` → REFUNDING；worker 执行 | PASS |
| 准入 | `order_refund_admissions.result = POST_SHIP_ALLOWED` | PASS |
| 退款 | Payment `refunds` 行存在（`RefundOrder`） | PASS |
| 不接受回滚 | receipt 1 行、shipment `RECEIVED` | PASS |
| 售后终态 | after-sale `REFUNDED`、`refunded_cent=1000` | PASS |
| 订单投影 `refund_applications=DONE` | **未覆盖**（未跑 `payment.refunded` 消费者） | SCOPED |

## 命令与证据

```bash
TEST_MYSQL_DSN='.../mall_chain3?parseTime=true' go test -race ./internal/integration -count=1
# 2/2 PASS（本 harness + CHAIN-01）
```

证据：`integration-race.txt`。

## 已知限制（owner/expiry）

- 单组/单 shipment；不接 NATS/DTM；运营审批直接调用服务。owner `lead`；2026-12-31。
- Order 的 `payment.refunded` 投影（`refund_applications=DONE`/订单 refunded）未接；需消费者或导出 handler。owner `lead`；2026-12-31。
- aftersales 2 个 base 既有失败（AC12/Concurrent）与本 change 无关。
