# PAY-AC58-CHAIN-03 — 独立 R3 审查（四服务端到端 harness）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-03` |
| 级别 / 阶段 / 风险层 | 实现变更（test-only harness + 已审 JSON handler 导出）/ **代码** / **R3** |
| 任务书 base..head | `0ca9f76..2865b7e`（代码 `4867b4b`；`4867b4b..2865b7e` docs） |
| 审查时仓库 HEAD | `2865b7e` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只新增本报告并更新台账/AC-58 验收表） |
| 裁决 | **SCOPED-PASS（AC-58 核心链路通过；0 blocker；未覆盖 Order 投影/adapter 边界/售后类型金额等已列）** |
| 未覆盖 | Order `payment.refunded` 投影（`refund_applications=DONE`/订单 refunded）；Payment→Order 空 adapter、Order→Fulfillment `chainFulfillment{}` stub；after-sale `type/amount_cent/items/key`、dispute 终态、Payment refund 金额/状态；多组/并发；NATS/DTM；运营审批直调；aftersales 2 个 base 既有失败 |
| release_status | **NOT RELEASE**；AC-58 仍 `有引用` |

## 0. 结论摘要

- **核心 AC-58 链路通过**：4 个 disposable DB + 真实 `migrations/{order,fulfillment,aftersales,payment}`；Fulfillment `ConfirmReceipt→OpenReceiptDispute→Resolve(UPHELD)` 写 outbox；AfterSales `HandleDisputeResolvedJSON` 建单；`Approve`→`Refund`（建任务）→`RunRefundWorker`；断言 after-sale `REFUNDED/1000`、Order `order_refund_admissions.result=POST_SHIP_ALLOWED`、Payment `refunds` 行、receipt 1/shipment `RECEIVED`。独立复跑 **1/1 PASS（4.60s）**；作者证据 `./internal/integration` **2/2 PASS**（7.01s + 4.08s）。
- **0 blocker**，但证据边界需列明：Order 的 `payment.refunded` 投影未接；harness 的 **Payment→Order 为空 adapter**（`payment.New(paymentDB, orderClientAdapter{}, ...)`）与 **Order→Fulfillment 为 `chainFulfillment{}` stub**（`ListShipments` 返回空），不是“只转发”的真实适配器；售后单 `type/amount_cent/items/client_request_id`、dispute 终态、Payment 退款金额/状态未断言。

## 1. 独立复跑

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_chain3_rev?parseTime=true' \
  go test -race ./internal/integration -run 'TestAC58FourServiceDisputeToRefund' -count=1 -v
# PASS TestAC58FourServiceDisputeToRefund (4.60s)
```

- `chainDB`（`ac58_chain_test.go:74-124`）每库 DROP/CREATE + 真实 migrations；4 个 DB 各自独立。
- 服务均 `New` 真实实现；`ConfirmReceipt/OpenReceiptDispute/ResolveReceiptDispute`、`Approve/Refund`、`RunRefundWorker`、`AdmitRefund`、`RefundOrder` 都是服务方法，不是测试直接改 after-sales 状态。
- `runRefundWorkerUntil`（`ac58_chain3_test.go:189-207`）在 goroutine 启动真实 worker，`context.WithCancel` + `defer cancel` + 15s 超时 + 100ms 轮询；`-race` 通过；没有“after-sale 由测试直接改”的假绿。

## 2. 断言核验

| 断言 | 结果 | 说明 |
|---|---|---|
| 争议 UPHELD → 售后单 | PASS | 通过 outbox payload + `HandleDisputeResolvedJSON`，不是测试直接 INSERT |
| after-sale `REFUNDED/1000` | PASS | `after_sales.status/refunded_cent` |
| Order 准入 `POST_SHIP_ALLOWED` | PASS | `order_refund_admissions.result`，`refund_id=after_sale_no` |
| Payment `refunds` 行 | PASS | count > 0 |
| receipt 不回滚 | PASS | `shipment_receipts` 1 行、`shipments.status=RECEIVED` |

**不足**：未断言 after-sale `type=REFUND_ONLY`、`amount_cent=1000`、items/group、`client_request_id`；未断言 dispute 终态 `RESOLVED_UPHELD`；Payment refund 金额/状态；`payment.refunded` outbox；Order `refund_applications=DONE`/订单 refunded（已在 evidence/plan 声明 **SCOPED**）。

## 3. 四服务/适配器边界

- **真实**：AfterSales→Order/Payment、Fulfillment→Order、Order→Payment（`paymentPortAdapter`）都指向真实服务实例。
- **不真实**：`payment.New(paymentDB, orderClientAdapter{}, ...)` 的 Order 客户端是空 `orderClientAdapter{}`（`svc=nil`）；`orderSvc.EnableSettlementClients(paymentPortAdapter{...}, chainFulfillment{})` 的 Fulfillment 端口是 CHAIN-01 的 `chainFulfillment{}` stub（`ac58_chain_test.go:53-61`，`ListShipments` 返回空）。因此“4 服务 + 所有 adapter 只转发”的表述不成立；本 change 只能声明 **AC-58 主路径**（AfterSales/Order admission/Payment refund/Receipt）的真实链路，Payment→Order 与 Order→Fulfillment 未端到端。
- 这不会使 AC-58 主断言假绿（Order admission 使用的是 Order DB 的 group 状态；Fulfillment receipt 由真实 Fulfillment DB 断言），但属于 **SCOPED 边界**，需在台账/验收表列明。

## 4. 范围与未覆盖

- `0ca9f76..2865b7e` 只含 `internal/integration/ac58_chain3_test.go`、`internal/services/aftersales/dispute_consumer.go`（新增 `HandleDisputeResolvedJSON`，T1 已审）、docs；无迁移/proto/Spec；生产变更仅导出 JSON handler。
- **已声明**：Order 投影 `refund_applications=DONE`/订单 refunded 未接；NATS/DTM；多组/并发；运营审批直调；单组/单 shipment；aftersales 2 个 base 既有失败非本 change。
- **未声明但存在**：Payment→Order/Order→Fulfillment stub；after-sale `type/amount/items/key`、dispute 终态、Payment 金额/状态未断言。这些不推翻 AC-58 主链路，但应列入 SCOPED 边界/后续硬化。

## 5. 结论

**SCOPED-PASS（0 blocker；AC-58 主链路通过；未覆盖已列）。** 四 DB/真实迁移/真实服务与 worker 已独立复跑；争议→售后→审批→准入→退款→after-sale REFUNDED 的核心链路成立，receipt/shipment 未回滚；Order 的 `payment.refunded` 投影未接、Payment→Order/Order→Fulfillment 为 stub、售后单类型/金额与 Payment 退款金额/状态未断言，构成本文的 SCOPED 边界。

**release_status: NOT RELEASE；AC-58 仍 `有引用`；合入/Release 由人类决定。**
