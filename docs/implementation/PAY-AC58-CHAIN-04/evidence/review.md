# PAY-AC58-CHAIN-04 — 独立 R3 审查（Order 投影接缝 + 断言加强）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-04` |
| 级别 / 阶段 / 风险层 | 实现变更（test-only harness + 已审 JSON seam）/ **代码** / **R3** |
| 任务书 base..head | `1bc69ce..e282673`（代码 `6401056`；`6401056..e282673` docs） |
| 审查时仓库 HEAD | `e282673` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只新增本报告并更新台账/AC-58 验收表） |
| 裁决 | **SCOPED-PASS（0 blocker；Order 投影与 after-sale 断言通过；SCOPED：POST 无 application 行、Payment 金额/状态、NATS/DTM、多组/并发）** |
| 未覆盖 | POST 准入不建 `refund_applications` 行（`DONE` 不适用）；Payment refund 金额/状态未断言；dispute 终态未断言；NATS/DTM；多组；并发；运营审批直调；aftersales 2 个 base 既有失败非本 change |
| release_status | **NOT RELEASE**；AC-58 仍 `有引用` |

## 0. 结论摘要

- **Order 投影接缝成立**：harness 在 worker 完成后读 Payment outbox `payment.refunded` → `order.HandlePaymentRefundedJSON` → 真实 `applyPaymentRefunded`；断言 `orders.refunded_cent=1000`、`refund_status=REFUNDED`、`refund_state=FULL`。订单初始为 `0/''/NONE`，由 seam 写入，不是测试直接改。
- **after-sale 断言补全**：`type=REFUND_ONLY`、`amount_cent=1000`、`client_request_id` 前缀 `DISPUTE:`、`after_sale_items.group_no=G1` 恰 1 行，均来自真实服务链路。
- **seam 与消费者原行为一致**：`RunRefundConsumer` 与 `HandlePaymentRefundedJSON` 都是 `json.Unmarshal` → `OrderNo=="" || RefundedCent<0 → nil` → `applyPaymentRefunded`；非 JSON 返回 `consumer.Permanent`；空 order/负值静默跳过。没有新业务逻辑（两处为同构复制，见 §2 注记）。
- **POST 不建 application 行的事实成立**：正数 POST 走 `writeAdmissionTx2`（`refund_admission.go`），`refund_applications` 的 INSERT 只在零元 `admitZeroRefund`（`:871`）、legacy/TCC 路径；因此 `refund_applications=DONE` 对本 harness 不适用，evidence 已改断言订单投影并 SCOPED，声明诚实。
- 独立复跑 **1/1 PASS（8.03s）**；作者证据 `./internal/integration` **2/2 PASS**（7.85s + 4.60s）。

## 1. 独立复跑

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_chain4_rev?parseTime=true' \
  go test -race ./internal/integration -run 'TestAC58FourServiceDisputeToRefund' -count=1 -v
# PASS TestAC58FourServiceDisputeToRefund (8.03s)
```

- 4 个 disposable DB + 真实 migrations；真实 services；`RunRefundWorker` 由 `context.WithCancel` + 15s 超时 + 100ms 轮询驱动；`-race` 通过。
- after-sale 由 `HandleDisputeResolvedJSON` 创建；订单投影由 `HandlePaymentRefundedJSON` 写入；测试没有直接 UPDATE `orders`/`after_sales` 的业务字段，未发现假绿。

## 2. seam 行为核验

`internal/services/order/refund_consumer.go`：

```go
// RunRefundConsumer handler
var event paymentRefundedEvent
if err := json.Unmarshal(msg.Data, &event); err != nil { return consumer.Permanent(err) }
if event.OrderNo == "" || event.RefundedCent < 0 { return nil }
return applyPaymentRefunded(hctx, svc, event)

// HandlePaymentRefundedJSON
var event paymentRefundedEvent
if err := json.Unmarshal(payload, &event); err != nil { return consumer.Permanent(err) }
if event.OrderNo == "" || event.RefundedCent < 0 { return nil }
return applyPaymentRefunded(ctx, svc, event)
```

- 非 JSON → `Permanent`（与消费者一致）；空 order/负值 → `nil`（与消费者一致）；其余 → `applyPaymentRefunded`（同一函数）。**无新逻辑**。
- 注记（非阻断）：两段同构复制，消费者没有复用 seam；未来改校验需同步两处。建议硬化时让消费者调用 seam 或抽公共函数；本 change “不改消费者逻辑”下可接受。

## 3. 订单投影 / after-sale 断言真实性

| 断言 | 机制 | 结果 |
|---|---|---|
| `orders.refunded_cent=1000` | Payment outbox `payment.refunded` → seam → `applyPaymentRefunded` → `orders` UPDATE | PASS |
| `refund_status=REFUNDED` | 同上（`totalRefunded >= CapturedCent`） | PASS |
| `refund_state=FULL` | 同上 | PASS |
| `after_sale.type=REFUND_ONLY` | 真实 `CreateAfterSale` | PASS |
| `amount_cent=1000` | 真实按组 items + `computeLineRefunds` | PASS |
| `client_request_id` 前缀 `DISPUTE:` | 真实幂等键 | PASS |
| `after_sale_items.group_no=G1` 1 行 | 真实按组 items | PASS |

- 订单行初始 `refund_status=''`/`refund_state='NONE'`；投影前未置为 REFUNDED，排除“测试直接改”的假绿。
- 仍未断言：Payment `refunds` 的金额/状态（只 count>0）；dispute 终态 `RESOLVED_UPHELD`。属 SCOPED 边界，不推翻 AC-58 主链路。

## 4. `refund_applications` POST 事实核验

- 正数 POST 路径：`refund_admission.go` 的 `writeAdmissionTx2` 写 `order_refund_admissions`（`result=POST_SHIP_ALLOWED`）与 commitment/permit，不 INSERT `refund_applications`。
- `refund_applications` 写入点：`admitZeroRefund`（`:871`，零元）、`legacy_resolution.go:340`、`legacy_resolution_worker.go:351`、TCC 相关更新；都不是本 POST 正数路径。
- 因此 `refund_applications=DONE` 对本 harness 不适用；evidence/plan 已明确改为断言订单投影并列为 SCOPED。**声明成立且诚实**；若需要 application 行，是另一个 change，不在本审查范围内。
- 注意：`applyPaymentRefunded` 的 `settlePaymentRefundLedgerTx` 会尝试 settle commitment/application（`refund_id` 存在时）；POST 无 application 行时不得伪断 `DONE`，本 harness 没有断，正确。

## 5. 范围 / 未覆盖

- `1bc69ce..e282673` 只含 `internal/services/order/refund_consumer.go`（新增 seam，14 行）、`internal/integration/ac58_chain3_test.go`（+43 行）、docs；无迁移/proto/Spec。
- 已声明：POST 无 application 行（`DONE` 不适用）；NATS/DTM；多组；并发；运营审批直调；owner `lead`/expiry 2026-12-31。
- 未声明但存在：Payment refund 金额/状态、dispute 终态未断言；seam 与消费者同构复制；aftersales 2 个 base 既有失败（AC12/Concurrent）非本 change。均非本 change 的 blocker，但应列入后续硬化。

## 6. 结论

**SCOPED-PASS（0 blocker）。** Order 投影接缝与 after-sale 类型/金额/key/group 断言真实成立；seam 与消费者原行为一致、无新逻辑；POST 不建 `refund_applications` 行的事实成立，`refund_applications=DONE` 不适用于本 harness，SCOPED 声明诚实。剩余为已列明的未覆盖/证据项（Payment 金额/状态、dispute 终态、NATS/DTM、多组、并发、seam 复制、aftersales 2 base）。

**release_status: NOT RELEASE；AC-58 仍 `有引用`；合入/Release 由人类决定。**
