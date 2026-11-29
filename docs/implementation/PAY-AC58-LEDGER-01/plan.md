# PAY-AC58-LEDGER-01 plan（R3；A1 统一执行账本）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-01` |
| 级别 | 实现变更（Order 准入事务写 `refund_applications`） |
| 风险层 | R3 code-only（ADR §5.1 已批准；无新契约） |
| base | `c0f6449`（A1 决策后重开） |
| 决策 | 人类 2026-11-30：**A1**——`refund_applications` 为唯一执行账本；`order_refund_admissions` 保留为决策账本 |
| 依据 | ADR-0007 §5.1；AC-50/55/58；O19（REVIEW 无 application 行的例外） |

## 规则

1. **PRE/POST** 终态准入在同一事务 upsert `refund_applications`：`state=PENDING`、`admission_result=结果`、`amount=准入金额`、`goods=amount`、`freight=0`（满足 `chk_refund_app_amount`；运费由执行器按 AC-64 另计，不动 application）。
2. **REVIEW** 不写 application（O19/AC-69 例外：AfterSales 任务是镜像）。
3. 仅 `aftersale`/`system_shortage` 写；TCC/零元保持各自 writer（`tcc_settlement`/`admitZeroRefund`）；`payment/legacy_expired` 由 release-source 守卫拒绝。
4. `ON DUPLICATE KEY UPDATE` 只改 `admission_result/version`，不覆盖 TCC 的 batch/goods/freight。
5. 两阶段（`needsProbe`）：Tx1 不写，Tx2 探针出 PRE/POST 才写；REVIEW 两阶段都不写。

## AC→测试

| 检查 | 期望 |
|---|---|
| POST 准入 | application 行 PENDING、admission_result=POST |
| payment.refunded | application DONE；订单投影 REFUNDED/FULL |
| REVIEW | 0 行（O19 保持） |
| TCC | batch/goods/freight 不变 |
| 非组级 source | 被守卫拒绝，不写行 |

## 停止条件

- O19/AC-50 既有测试被破坏 → 回退该项。
- 约束冲突（amount/source）→ 停。

## 已知限制（owner/expiry）

- application.amount = 准入 goods 上限；实际打款含运费时以 Payment 退款事实为准。owner `lead`；2026-12-31。
- 历史无 application 的存量退款不迁移（UAT 无）。owner `lead`；2026-12-31。
