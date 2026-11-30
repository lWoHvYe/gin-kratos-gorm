# AC12-CAP-01 evidence

| 项 | 值 |
|---|---|
| change_id | `AC12-CAP-01` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R3**（退款金额/行组成）/ 代码 |
| base | `5f043ff`（LINT-DEBT-01 最终记录；代码 base `bb7e55c^`） |
| code HEAD | `d279a44`（round 2：恢复 base 测试/边界负例/读模型） |
| 依据 | AC-12（SPEC-0001，captured 余量封顶）；SPEC-0002 AC-50/55；`TestAC12...` 在 base `ae5e330`/`5f043ff` 既有失败 |
| 裁决 | pending（独立 R3） |

## 1. 变更

`buildRefundAdmissionRequest` 在 Σline.goods > amount 时，按 **line 顺序** 把各行 `goods_cent` 封顶到 amount（与 `processRefundTask` 既有 line-order 封顶一致），再算 `freight = amount - goods`（封顶后为 0）。未封顶路径原样；不改 Order/账本/Payment。

## 2. 模型

| # | 对象 | 所有者 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| R1 | `AdmitRefundRequest.Lines` | AfterSales | 构建准入请求 | Σgoods=amount、freight=0；未封顶不变 | AC-12；effectiveAmountCent | AC-12 |
| R2 | Payment/line ledger | AfterSales | `processRefundTask` | 实际退 300、ledger 记 300（既有封顶循环） | line ledger | AC-12/14 |
| R3 | Order 准入 | Order | `AdmitRefund` | 合法组成 Σ+freight=amount；无新逻辑 | ADR-0007 §5.2 | AC-50/55 |

## 3. 测试范围（【测试范围】，绑定 `d279a44`）

| 命令 | 结果 | 日志 |
|---|---|---|
| `go test -p 1 ./internal/services/aftersales -count=1` | **PASS（31.739s）**，含 AC12；HEAD `d279a44` | `checks.txt` |
| 聚焦 `TestAC10/11/12/13` + `TestBuildRefundAdmissionRequest*`（恢复 base 5 个 + CapsLines 4 子例 + 3 负例）+ `TestRemainingLineFacts` | PASS | 会话日志（见下） |
| `make lint` | 0 issues（HEAD `d279a44`） | `checks.txt` |
| `go vet ./...` / `go build ./...` | PASS | `checks.txt` |

聚焦结果：

```text
--- PASS: TestBuildRefundAdmissionRequest (0.00s)            # 未封顶 freight=200
--- PASS: TestBuildRefundAdmissionRequestLegacyAmountOnly
--- PASS: TestBuildRefundAdmissionRequestCapsOverAmount
--- PASS: TestBuildRefundAdmissionRequestHoldsUndeterminedFreight
--- PASS: TestBuildRefundAdmissionRequestNormalizesResponsibility
--- PASS: TestBuildRefundAdmissionRequestCapsLines (4 subtests)
--- PASS: TestBuildRefundAdmissionRequestRejectsZeroAmountWithLines
--- PASS: TestBuildRefundAdmissionRequestRejectsNegativeAmount
--- PASS: TestBuildRefundAdmissionRequestRejectsNegativeLine
--- PASS: TestRemainingLineFacts (0.00s)
--- PASS: TestAC10LineRefundCalculation (1.11s)
--- PASS: TestAC12RefundCappedByCapturedRemaining (0.84s)
--- PASS: TestAC11ExpectedAmountDoesNotAffectRefund (0.61s)
--- PASS: TestAC13CrossWarehouseLineIsolation (0.51s)
```

## 4. 未覆盖范围

- base `5f043ff` 单跑 AC12 为既有失败（`after-sale refund lines exceed the effective amount`），审查者已复现；本 change 后 PASS。
- 未做 Order 侧真实集成（测试用 fake Order client）；Order 对 Σ+freight 的校验由既有 `validateRefundComposition` 保证。
- 读模型 `remainingLineFacts` 已修并有单测；未新增订单详情页/BFF 展示断言。
- 多组/多行部分 captured 上限的组合未新增端到端；纯函数测试覆盖单/多行封顶。
- 比例分摊不做（行序封顶，与既有 ledger 一致）。
- 运费 hold/补退语义未改。

## 5. 取舍

- 行序封顶而非比例分摊：与 `processRefundTask` 现有 `refunds` 封顶循环一致，避免双重口径。
- 只改准入请求的组成，不改 captured/effective/账本计算；封顶后的金额与实际 Payment/ledger 一致（AC12 断言）。
- 未封顶路径零变化，AC10/11/13 回归通过。

## 6. 独立 oracle

- 测试读 `payment.refundAmount[0] == 300` 与 `after_sale_line_ledger.refunded_amount_cent == 300`（DB 事实），不依赖实现自述。
- `TestBuildRefundAdmissionRequestCapsLines` 断言 `Σlines+freight == amount` 与逐行封顶值。
- base `5f043ff` 单跑 AC12 FAIL（既有失败，非本 change 回归）。

## 6.1 注记去向（reviewer-ac12-cap-01 N1–N4）

| # | 去向 |
|---|---|
| N1 base 失败日志未入库 | **本 change 修**：§4 记录 base `5f043ff` 单跑 AC12 的既有失败；reviewer 复跑同结果。 |
| N2 plan base 不一致 | **本 change 修**：plan 已改为 `5f043ff`。 |
| N3 读模型 remaining_quantity=0/remaining_amount>0 | **本 change 修**（人类 2026-12-01 选择“要求修读模型”）：`remainingLineFacts` 归零 + `TestRemainingLineFacts`；`computeLineRefunds` 同步归一化。 |
| N4 纯函数改写入参 | **本 change 声明**：`buildRefundAdmissionRequest` 会原地封顶传入 lines；调用方 `loadRefundLines` 每次新建，不复用；plan/evidence 已记。 |

## 7. 已知限制（owner/expiry）

- 行序封顶不按比例；超封顶行的剩余 goods 不在本次退款（与既有 ledger 封顶一致）。owner `lead`；2026-12-31。
- 读模型已修：quantity 耗尽时 `remaining_amount=0`（未捕获部分不可退）；不再作为 known limitation。
- 纯函数会原地修改传入的 `lines`（调用方 `loadRefundLines` 每次新建，未复用）。
