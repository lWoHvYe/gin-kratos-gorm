# evidence — PAY-AC39-01（R3 code-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC39-01` |
| 级别 | 实现变更（Order 金额校验 + Payment 回调/worker） |
| 风险层 | R3 code-only（已有批准 Spec/ADR） |
| 依据 | SPEC-0002 AC-39；ADR-0007 §2.1–§2.4、§3.2、§5.4、§4.1 |
| base | `1ed66df`（plan；代码基线 `8a738aa`） |
| head | `PENDING`（round 3；round 1 `5b243a1`，round 2 `9da9e25`） |
| 结论 | 实现完成，**待独立 R3 审查**；SPEC-0002 §15.1 的 AC-39 仍为 `未验证`（Review 未升级），本 change 不声称升级 |

## 变更

| 文件 | 变更 |
|---|---|
| `internal/services/order/service.go` | `paidAmount` 要求 `paid_cent == pay_cent`（少付/多付都拒绝，message 含 `PAYMENT_AMOUNT_MISMATCH`） |
| `internal/services/payment/service.go` | Callback 金额不符不再硬拒：`captured_cent` 记录渠道实际金额并建任务 |
| `internal/services/payment/tcc.go` | 3 处 MarkPaid/TCC 失败路径：`captured != pay_cent` → `refundNonEffective(..., "mismatch")`；CANCELLED/CLOSED 仍走 cancel |
| `internal/services/payment/settlement.go` | `refundNonEffective` 对 `mismatch` 也写 `payment_duplicate_captures`（PENDING→REFUNDED） |
| `internal/services/payment/{t5_ac43_test.go,ac43_cancel_identity_test.go}` | 既有假订单补 `PayCent: 1000`（新校验读取 pay_cent） |

## AC-39 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| Order 少付 | `MarkPaid(paid=800, pay=1000)` 拒绝；订单仍 `PENDING_PAYMENT`、`paid_cent=0` | PASS（`TestAC39MarkPaidRequiresExactAmount`） |
| Order 多付 | 同拒绝 | PASS（同上） |
| 回调金额不符 | 回调 ack；intent `SUCCEEDED`、`captured_cent=800`；任务 `PENDING`→`DONE` | PASS（`TestAC39MismatchedCaptureIsRefundedPaymentLevel`） |
| 支付级退款 | `refunds.idempotency_key=pay:<no>:mismatch`、reason `payment mismatch`；outbox `non_effective_capture=true`、`refund_id` 同 key | PASS（同上） |
| 非生效记账 | `payment_duplicate_captures` 行 `REFUNDED`、refund_id=`pay:<no>:mismatch` | PASS（同上） |
| 回归 | payment 全包 `-race` **73/73 PASS**；order 全包 `-race` PASS | PASS（`payment-race.txt`、`order-race.txt`） |

## Round 2（B1–B3 修复）

| Blocker | 修复 | 测试 |
|---|---|---|
| B1 直接回退路径用 intent 金额 | `markPaidDirect`/TCC 分支改传 `capturedAmount(in)`（渠道实际捕获）；fake MarkPaid 按 `paid_cent != pay_cent` 拒绝，测试断言 `lastPaidCent=800`（非 1000） | `TestAC39MismatchedCaptureIsRefundedPaymentLevel` |
| B2 默认 TCC 写路径仍少付 | `TccTryMarkPaid`/`TccConfirmMarkPaid` 改用 `paidAmount`（精确相等） | `TestAC39TccMarkPaidRequiresExactAmount` |
| B3 非生效捕获进入订单聚合 | `GetPaymentByOrder` 跳过 `payment_duplicate_captures` 中的 payment_no；`Refund` 的 `order_refunded_cent` 用 `NOT EXISTS` 排除 | `TestAC39NonEffectiveCaptureExcludedFromOrderAggregates`（captured 1000/refunded 0，退款后 order_refunded_cent=200） |

## Round 3（B4：RefundBatch 结构化修复）

- 抽出 `repo.orderRefundedCent`（`NOT EXISTS payment_duplicate_captures`），`Refund` 与 `RefundBatch` 共用；`GetPaymentByOrder` 继续用 `nonEffectivePaymentNos` 跳过。
- 测试扩展：同一混合订单先 `RefundBatch(200)` → `order_refunded_cent=200`，再 `Refund(200)` → `400`；非生效 800 始终不计入。
- 全量读路径盘点：`grep 'SUM(refunded_cent)'` 仅剩 helper 内一处。

## 已知限制（owner/expiry）

- 回调 ack 后异步退款（ADR §2.4）；渠道同步返回码仍 message 承载（`ERRCODE-CLOSE-01`）。owner `lead`；expiry 2026-12-31。
- 测试覆盖 TCC 关闭的 `markPaidDirect` 路径；TCC 启用的两个触发点未覆盖（同 AC-43 SCOPED 边界）。owner `lead`；expiry 2026-12-31。
- 少付拒绝可能影响历史 `paid_cent < pay_cent` 数据；UAT 无存量，未做迁移。owner `lead`；expiry 2026-12-31。
