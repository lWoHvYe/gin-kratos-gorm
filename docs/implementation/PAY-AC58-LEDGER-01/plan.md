# PAY-AC58-LEDGER-01 plan（R3；统一退款执行账本）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-01` |
| 级别 | 实现变更（Order 准入事务写 `refund_applications`） |
| 风险层 | R3 code-only（已有批准 ADR §5.1；无新契约） |
| base | `bfd4fad` |
| 依据 | ADR-0007 §5.1（`refund_applications` 统一记录组级/支付级）；AC-50/55/58；CHAIN-04 的 POST 无 application 行发现 |

## 问题（代码层）

`AdmitRefund` 的 Tx1/Tx2 只写 `order_refund_admissions`；`refund_applications` 仅由 TCC（`tcc_settlement.go`）、零元（`refund_admission.go:871`）、legacy 写入。结果：

1. `payment.refunded` 的 `markRefundApplicationDoneTx` 按 `refund_id` 找不到普通售后的 application → 永远到不了 `DONE`；
2. 对账/BI 按 `refund_applications` 统计漏掉普通售后组退款；
3. AC-55/58 的退款完成投影不闭环（CHAIN-04 只能用订单级投影绕过）。

## 决策

`AdmitRefund` 在**同一事务** upsert `refund_applications`：

- Tx1（新建准入）：`state=PENDING`、`admission_result=result`、`source=req.Source`（空则 `aftersale`）、`amount_cent=AmountCent`、`goods_cent=AmountCent`、`freight_cent=0`（满足 `chk_refund_app_amount`）；
- Tx2（探针/结果更新）：`ON DUPLICATE KEY UPDATE admission_result=..., version+1`，**不覆盖** TCC 的 batch/goods/freight；
- TCC/零元/legacy 既有写入保持；零元仍直接 DONE。

## 不变量

- `chk_refund_app_amount`：`goods+freight=amount`；
- `refund_id` 唯一幂等；重复准入只更新 `admission_result`；
- TCC 行不被普通准入覆盖（`ON DUPLICATE` 只改 admission_result/version）；
- `state` 只在 `payment.refunded` 时由 PENDING→DONE；REVIEW 保持 PENDING + admission_result=REVIEW_REQUIRED。

## AC→测试

| 检查 | 期望 |
|---|---|
| POST 准入 | application 行存在、`state=PENDING`、`admission_result=POST_SHIP_ALLOWED` |
| payment.refunded | application `DONE`；订单投影 REFUNDED/FULL |
| PRE/REVIEW | admission_result 对应；state 仍 PENDING |
| TCC | 既有 batch/goods/freight 不变 |

## 停止条件

- TCC/legacy 行被覆盖或约束冲突 → 停。
- 既有测试因 application 行新增失败且无法区分预期 → 停。

## 允许/禁止

- 允许：`internal/services/order/refund_admission.go`、对应测试、harness、docs。
- 禁止：其他服务、迁移、proto、Spec/ADR。

## 已知限制（owner/expiry）

- 准入时 goods/freight 按 goods-only 记账；运费在 TCC/执行器单独处理。owner `lead`；2026-12-31。
- 历史无 application 行的存量退款不迁移（UAT 无存量）。owner `lead`；2026-12-31。
