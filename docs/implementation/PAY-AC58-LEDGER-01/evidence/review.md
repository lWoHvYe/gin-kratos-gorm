# PAY-AC58-LEDGER-01 — 独立 R3 审查（A1 统一退款执行账本）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order 准入写 `refund_applications`）/ **代码** / **R3** |
| 任务书 base..head | `c0f6449..3fc2aa7`（LEDGER 实现 `98dc630`；`3fc2aa7` docs；range 还含已审 CLEANUP `6b63975/6c9cf1b`） |
| 审查时仓库 HEAD | `3fc2aa7` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只新增本报告并更新台账/AC-58 验收表） |
| 裁决 | **SCOPED-PASS（0 blocker；3 非阻断注记：空 source 默认 aftersale、payment.refunded 未校验 application amount、range 含 CLEANUP；order 全包未独立复跑）** |
| 未覆盖 | 空 source 的来源守卫；`payment.refunded` 金额 vs application amount；`system_shortage` 端到端；order 全包 356s 未独立复跑；range 含 CLEANUP 提交 |
| release_status | **NOT RELEASE**；AC-55/58 仍 `有引用` |

## 0. 结论摘要

- **A1 主路径成立**：`AdmitRefund` 对 `aftersale`/`system_shortage` 的 PRE/POST 终态在 Tx1（非两阶段）或 Tx2（`needsProbe` 探针后）upsert `refund_applications`：`state=PENDING`、`admission_result=result`、`amount=准入额`、`goods=amount`、`freight=0`，满足 `chk_refund_app_amount`（`goods+freight=amount`）。
- **O19/AC-50 例外保持**：REVIEW 不调用 helper；`writeAdmissionTx2` 只在 PRE/POST 调用；`ac50_review` 的“普通售后 REVIEW 0 行”测试通过（未变）。
- **TCC/零元 writer 不被覆盖**：`groupRefundSource` 只放行 `aftersale`/`system_shortage`；TCC/零元由各自 writer 写；`ON DUPLICATE` 以 `refund_id` 为主键，只更新 `admission_result/version`，不覆盖 TCC 的 `source/batch/goods/freight/state`。
- **两阶段**：`needsProbe` 的 Tx1 不写，Tx2 探针出 PRE/POST 才写；CAS 输家 `readBack` 不重复写。permitNone/REVOKED Tx1、partial POST、exitShipped 整组均走写入。
- **`payment.refunded` → DONE**：`markRefundApplicationDoneTx` 将 PENDING/PROCESSING application 置 DONE；integration 已恢复 `refund_applications=DONE` 断言并通过（14.414s，2/2）。
- 独立复跑集成；order 全包 356.134s 采纳作者证据（未独立复跑）。

## 1. schema / ON DUPLICATE 语义

`migrations/order/0017_refund_batch_ledger.sql:45-83`：

- `PRIMARY KEY (refund_id)`；`UNIQUE KEY uk_refund_app_batch_group (batch_id, group_no)`；`chk_refund_app_amount (goods_cent + freight_cent = amount_cent)`。
- helper 的 `INSERT ... ON DUPLICATE KEY UPDATE admission_result = VALUES(admission_result), version = version + 1` 由 **refund_id 主键**触发（TCC/零元已有同 refund_id 行时），不会覆盖其 `source/batch/goods/freight/state`；只改 `admission_result/version`。与“不覆盖 TCC 行”的目标一致。
- `batch_id` 为 NULL 时 MySQL 允许多个 NULL，但 refund_id 主键是真正唯一性 backstop；本 helper 的重复路径由主键兜住。
- `goods=amount, freight=0` 满足 `chk_refund_app_amount`；`chk_refund_app_group_discriminator_v2` 要求 aftersale/system_shortage 的 `group_no` 非空，helper 传入 groupNo，成立。

## 2. O19/AC-50 例外 + TCC/零元 + 两阶段

- **REVIEW**：`upsertRefundApplicationTx` 对非 PRE/POST 直接返回；Tx1 只在 `!needsProbe && PRE/POST` 调用；Tx2 只在 PRE/POST 调用；`ac50_review` 的 `R-R50` 仍 0 行，O19 未被破坏。
- **TCC/零元**：`groupRefundSource` 只接受 `aftersale`/`system_shortage`；TCC 的 `tcc_settlement`、零元的 `admitZeroRefund` 各自 writer 保持；`ON DUPLICATE` 不覆盖其 batch/goods/freight。
- **两阶段**：`needsProbe` Tx1 不写；Tx2 `writeAdmissionTx2` 在 CAS 成功后写 application；CAS 失败 `readBackAdmissionTx2` 不重复写。permitNone/REVOKED 的 Tx1、partial POST、exitShipped 整组均命中 `!needsProbe && PRE/POST`，写入路径完整。
- **PRE/POST 路径**：permitNone（PRE/POST）、permitRevoked（PRE）、permitConsumed partial（POST/REVIEW）、permitConsumed whole exitShipped（POST）、needsProbe（Tx2 POST）；未发现终态 PRE/POST 漏写。

## 3. 金额 / payment.refunded

- `amount=准入额`、`goods=amount`、`freight=0`；`chk_refund_app_amount` 通过；application 表达的是**准入 goods 上限**，运费由执行器另计（evidence 已声明）。
- `markRefundApplicationDoneTx` 只按 `refund_id` + `state IN (PENDING,PROCESSING)` 置 DONE，**没有校验 event.AmountCent 与 application.amount**；`settlePaymentRefundLedgerTx` 对 RESERVED commitment 有 `event.AmountCent == commitment.AmountCent` 校验，但对 application 行本身没有 amount 比对。正常单组单次退款两者一致；partial/多组/重放时 application 可能在金额不一致下被置 DONE。**非阻断注记**：建议在 `markRefundApplicationDoneTx` 或 settle 中比对 application.amount 与 event.AmountCent，冲突时记 reconciliation。
- `settle` 对 TCC/Payment-level 已有分支：commitment 缺失时 warn 并只做订单投影；application 缺失 `sql.ErrNoRows` 返回空 batch，不误判。

## 4. 来源 gating

- 显式 `payment`/`legacy_expired`：`groupRefundSource` 返回 false，helper 不写；`refund_applications` 的 `chk_refund_app_group_discriminator_v2` 也要求这些 source 的 group_no 为 NULL，不会误插。
- **空 source**：helper 将 `""` 默认成 `"aftersale"` 并写行。若某个 payment/legacy 调用方未设置 source，会被当成 aftersale 写入 application。**非阻断注记**：建议空 source 直接拒绝或由调用方显式设置，避免默认放行；本 change 的 AfterSales 调用方显式 `aftersale`，主路径不受影响。
- `unsupported source`/release guard 测试通过；`system_shortage` 的显式 source 会走 helper（未端到端覆盖）。

## 5. 范围 / 未覆盖

- LEDGER 实现提交 `98dc630` 只含 `internal/services/order/refund_admission.go` + integration + docs；**task range `c0f6449..3fc2aa7` 还含已审 CLEANUP `6b63975/6c9cf1b`**（`refund_consumer.go`/`dispute_consumer.go` 的 seam/GROUP BY 属于 CLEANUP，不是 LEDGER）。
- 未覆盖：空 source 来源守卫、payment.refunded 金额 vs application amount、system_shortage 端到端、order 全包 356s 未独立复跑；evidence 已列“历史无 application 存量不迁移、amount=goods 上限”。
- 复跑：`internal/integration` 2/2 PASS（14.414s，含 application DONE 断言）；order 全包 `356.134s` 采纳作者证据。

## 6. 结论

**SCOPED-PASS（0 blocker；3 非阻断注记）。** A1 的 PRE/POST application 写入、O19 REVIEW 例外、TCC/零元 writer 保护、两阶段 gating、`payment.refunded` DONE 均成立；`ON DUPLICATE` 由 refund_id 主键兜住且只改 admission_result/version。剩余为已列明的边界/证据项：空 source 默认 aftersale、`payment.refunded` 未比对 application amount、range 含 CLEANUP 提交、order 全包未独立复跑。

**release_status: NOT RELEASE；AC-55/58 仍 `有引用`；合入/Release 由人类决定。**
