# evidence — PAY-AC58-LEDGER-01（R3；A1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-01` |
| 级别 | 实现变更（Order 准入写 application） |
| 风险层 | R3 code-only |
| 决策 | 人类 2026-11-30：A1（applications 为唯一执行账本） |
| base | `c0f6449` |
| head | `98dc630` |
| 结论 | 实现完成，**待独立 R3** |

## 变更

`internal/services/order/refund_admission.go`：新增 `upsertRefundApplicationTx` + `groupRefundSource`；Tx1（终态、非两阶段）与 Tx2（探针 PRE/POST）写入 application；REVIEW/非组级来源不写。

## 规则落实

| 规则 | 实现 |
|---|---|
| PRE/POST 写 PENDING + admission_result | upsert，`state=refundApplicationPending` |
| REVIEW 不写（O19） | helper 对非 PRE/POST 直接返回；两阶段 REVIEW 不写 |
| 金额约束 | `goods=amount, freight=0` |
| 来源约束 | 仅 `aftersale`/`system_shortage`；TCC/零元由各自 writer 写（避免抢插导致 batch/goods/freight 为空） |
| TCC 行不被覆盖 | `ON DUPLICATE` 只改 admission_result/version |
| 两阶段 | `needsProbe` 时 Tx1 不写，Tx2 写 |

## 验证

| 套件 | 结果 |
|---|---|
| integration（含 `refund_applications=DONE` 断言） | 2/2 PASS |
| order 全包 `-race` | PASS（见 `order-full-race.txt`） |
| AC-50 REVIEW 无行 / unsupported source | PASS |

证据：`order-full-race.txt`、`integration-race.txt`。

## 已知限制（owner/expiry）

- application.amount = 准入 goods 上限；运费由执行器另计，application 不表达运费。owner `lead`；2026-12-31。
- 历史无 application 的存量不迁移（UAT 无）。owner `lead`；2026-12-31。
