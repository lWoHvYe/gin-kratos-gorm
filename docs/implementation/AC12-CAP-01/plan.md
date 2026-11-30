# AC12-CAP-01 plan（R3；AC-12 captured 上限下的准入行组成）

| 项 | 值 |
|---|---|
| change_id | `AC12-CAP-01` |
| 级别 / 风险层 | 实现变更 / **R3**（退款金额/行组成） |
| base | `5f043ff`（LINT-DEBT-01 最终记录；代码 base `bb7e55c^`） |
| 目标 | 修复 `TestAC12RefundCappedByCapturedRemaining`：订单级 captured 余量封顶后，`AdmitRefund` 的行组成按封顶额收敛，不再触发 `after-sale refund lines exceed the effective amount` |
| 依据 | AC-12（captured 余量封顶计算额）；`TestAC12...` 在 base 既有失败；CI `make test-integration` 的 aftersales `TestAC` 会跑到该用例 |

## 现状（base 失败）

- `lineAfterSaleService`：line paid 1000、captured 300 → `effectiveAmountCent=300`。
- `refundAdmissionRequest` 用 `effectiveAmountCent=300` 作为 `AdmitRefund.amount`，但 `loadRefundLines` 返回 line pending goods=1000。
- `buildRefundAdmissionRequest` 计算 `freight = amount - goods = -700` → `Failed("after-sale refund lines exceed the effective amount")`；退款任务重试，退款不发生。
- 期望：实际可退=300；行组成按行序封顶到 300；Payment 退 300；line ledger 记 300。

## 规则 / 变更模型

| # | 对象 | 所有者 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| R1 | `AdmitRefundRequest.Lines` | AfterSales | 构建准入请求 | 若 Σline.goods > amount，按 line 顺序封顶各行 goods 到 amount，Σ=amount；freight=0；未封顶路径原样；amount<0 或 amount=0 且有正行 → 拒绝 | AC-12；`effectiveAmountCent` | AC-12 |
| R2 | 行账本/Payment/读模型 | AfterSales | `processRefundTask` / `ListLineRefunds` | 后续 `computeLineRefunds` 仍按行序封顶；Payment/ledger 与实际一致；行 quantity 耗尽时读模型 `remaining_quantity=0` 且 `remaining_amount=0`（不展示不可退的未捕获部分） | line ledger | AC-12/AC-14 |
| R3 | Order 准入 | Order | `AdmitRefund` | 收到 Σgoods=amount、freight=0 的合法组成；不新增 Order 逻辑 | ADR-0007 §5.2 | AC-50/55 |

**取舍**：按行序封顶（与 `processRefundTask` 的 `refunds` 封顶循环一致），不做比例分摊；不改变未封顶路径。

## 非目标

- 不改 Order 准入/commitment/账本逻辑；不改 AC/INV 正文。
- 不改 captured/effective 的计算；不新增退款来源。
- 不处理运费责任/补退语义（既有）。

## AC → 检查

| 检查 | 期望 |
|---|---|
| `TestAC12RefundCappedByCapturedRemaining` | PASS：Payment 300、line ledger 300 |
| `TestBuildRefundAdmissionRequest*`（恢复 base 5 个） | 未封顶 freight>0、legacy amount-only、UNDETERMINED 拒绝、责任归一化；`CapsOverAmount` 改为封顶语义 |
| 既有 AC-10/11/13 | 不回归 |
| `TestBuildRefundAdmissionRequestCapsLines` | 未封顶/单行/多行/后行归零；Σ+freight=amount |
| `TestRemainingLineFacts` | qty 耗尽 → 0/0；部分 → 2/700；未退 → 1/1000；负值 clamp |
| `go test -p 1 ./internal/services/aftersales` | PASS |
| `make lint` / `go vet ./...` / `go build ./...` | 0 |

## 停止条件

- 封顶后与 Payment 实退额/line ledger 不一致 → 停，回 Spec/ADR。
- 未封顶路径被改动 → 回退。
- Order 拒绝合法组成 → 停，检查请求字段。

## 已知限制（owner/expiry）

- 行序封顶不按比例分摊；超封顶行的剩余 goods 不在本次退款（与既有 ledger 封顶一致）。owner `lead`；2026-12-31。
- 读模型已修：`remainingLineFacts` 在 quantity 耗尽时把 `remaining_amount` 归零（未捕获部分不可退）；不再作为 known limitation。
