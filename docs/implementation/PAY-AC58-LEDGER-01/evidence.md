# PAY-AC58-LEDGER-01 — 尝试记录与停止决策（未实现）

| 项 | 值 |
|---|---|
| 状态 | **停止（设计决策缺失），代码已回退** |
| 目标 | 让 `AdmitRefund` 写 `refund_applications`，使 `payment.refunded` 能统一结算 `DONE` |
| 结论 | 撞上既有不变量 O19 与账本/金额/来源约束，不能机械修；需 Review/Architect + 人类定义账本所有权 |

## 已尝试（已回退）

在 `AdmitRefund` 的 Tx1/Tx2 upsert `refund_applications`（state=PENDING、admission_result=结果、goods=amount/freight=0）。

## 撞到的三个硬约束

1. **O19 既有不变量**（`ac50_review_integration_test.go:750`、`:757`）：普通售后 **REVIEW_REQUIRED** 明确"不写 `refund_applications` 行"（AfterSales 任务是镜像，Order 不得双写）。upsert 若在 Tx1 先写、Tx2 判 REVIEW，就会破坏该不变量。
2. **金额约束** `chk_refund_app_amount`：`goods_cent + freight_cent = amount_cent`；广告只带 `amount_cent`，没有 goods/freight 拆分（运费在执行器算），按 goods-only 记账改变了账本语义。
3. **来源约束** `chk_refund_app_non_effective_source`：`payment/legacy_expired` 必须 `non_effective_capture=1`；`AdmitRefund` 对这些来源本应被 release-source 守卫拒绝，upsert 不能在守卫之前写。

## 结论：这是设计问题，不是实现遗漏

ADR-0007 §5.1 说 `refund_applications` 统一记录组级/支付级；但 O19/AC-69 又规定普通售后 REVIEW 不写该行。两条已批准文本在"普通售后执行账本归谁"上没有一致结论：

- 若 `refund_applications` 是唯一执行账本 → 必须修订 O19（至少 REVIEW 例外），并定义 goods/freight 在准入时的记账口径；
- 若 `order_refund_admissions` 是组退款执行账本、`refund_applications` 只服务 TCC/零元/legacy → 应修订 ADR §5.1 的表述，并明确 `payment.refunded` 对组退款只做订单投影、不做 application DONE。

## 建议

交 Review/Architect 判定账本所有权，再决定是否重开该 change。**不得**用改测试或放宽约束的方式绕过。

## 回退验证

- `go test ./internal/integration -run TestAC58FourService` PASS（回到 CHAIN-04 的 SCOPED 口径）；
- `go test ./internal/services/order -run 'TestAC50ReviewOrdinaryAfterSaleNoApplicationRow|TestAC50ReviewMapping|TestAdmitRefundUnsupportedReleaseSourceRejects'` PASS。
