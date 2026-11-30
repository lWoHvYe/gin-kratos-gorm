# PAY-AC58-LEDGER-02 plan（R3 code-only；LEDGER-01 两条 fail-closed 注记）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-02` |
| 级别 | 实现变更（Order 准入/退款账本 fail-closed） |
| 风险层 | R3 code-only（无新契约；收紧未定义输入的校验与账本终态判定） |
| base | `faf827b` |
| 决策 | 人类 2026-11-30：先修 LEDGER-01 两条代码注记；Round 2 追加人类裁决：**B1 严格 fail-closed**、**B2 保持 approved 兼容并显式归一** |
| 依据 | ADR-0007 §5.1/§5.2；AC-50/55/58；`docs/lead/PAY-SETTLE-01/t1.4b2-design.md` Rev 1.3 §4.1（accepted）；LEDGER-01 review 注记 1/2；LEDGER-02 round 1 FAIL 的 B1/B2 |

## 目标 / 非目标

**目标**

1. 空 `source` 的兼容行为集中在 `AdmitRefund` 入口显式处理：`source=""` → `aftersale` + `log.Warn`（T1.4b2 design Rev 1.3 §4.1 的已接受兼容）；`upsertRefundApplicationTx`/`refundReleaseSource` 不再各自静默默认，非空 source 由内部兜底。
2. `payment.refunded` 关闭 `refund_applications(PENDING/PROCESSING → DONE)` 前要求 `event.AmountCent == application.amount_cent`：任何不一致（高于或低于）都 `Failed` 回滚，交重试/DLQ 对账；终态 `CANCELLED/REJECTED/FAILED_PERMANENT` 不重写。
3. 覆盖空 source 兼容、金额不一致（低于/高于/账本行与 commitment 分歧）的测试。

**非目标**

- 不支持“低准入额 → DONE”（运费 hold/封顶的实际打款低于准入额）：该路径当前在 commitment 等额校验处 fail-closed，本 change 不改该语义，列为已知缺口（见 §已知限制）。
- 不改 `refund_applications` schema、不改 AC 正文/状态、不迁移历史行。
- 不新增 metric/告警规则（记 hardening backlog）。

## 变更模型

| # | 状态 | 所有者 | 迁移/触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| R1 | 准入请求 source（无持久态） | Order | `AdmitRefund` 入口 | `trim(source)==""` → 显式置 `aftersale` + `log.Warn`；行为与 T1.4b2 design §4.1 一致；helper/release 收到非空 source | t1.4b2 design Rev 1.3 §4.1；proto `source` | AC-50/58 |
| R2 | `refund_applications` PENDING/PROCESSING | Order | `payment.refunded`（commitment 命中） | `event.AmountCent != amount_cent` → `Failed`，整事务回滚（commitment/application/order 均不变）；`==` → DONE | `refund_applications.amount_cent`；Payment 退款事实 | AC-55 |
| R3 | `refund_applications` CANCELLED/REJECTED/FAILED_PERMANENT | Order（人工） | 重放 `payment.refunded` | 不重写终态；保持 log.Error | 人工裁决 | AC-55/62 |
| R4 | release source 映射（无持久态） | Order | `appendRefundReleaseTx` | 空 source 走既有 `REFUND_RELEASE_SOURCE_UNSUPPORTED`；入口已归一，故实际不可达（内部兜底） | `refund_release.go` 封闭枚举 | AC-50 |

**R2 取舍（为什么是严格相等）**：一次 `AdmitRefund` 对应一个 `refund_id`、一个 commitment 和一个 application，金额在准入时固定；commitment 的首笔事实校验本就要求等额（`refund_consumer.go:180-187`）。低额不是合法状态；部分执行/补退必须用新的 `refund_id`。因此 application 层同样要求等额，任何不一致都 fail-closed，不做“低额 DONE”推断。运费 hold 导致的“首笔低额”在本 change 之前就失败于 commitment 校验，无回归；列为已知缺口。

## AC → 检查

| AC | 检查 | 期望 |
|---|---|---|
| AC-50/58 | `TestAdmitRefundEmptySourceDefaultsToAfterSale` | 空 source 准入成功（PRE）；release source=aftersale；application.source=aftersale |
| AC-50/58 | `TestRefundReleaseSourceMapping`（既有，更新） | helper 层空/空白/payment/legacy/unknown 拒绝；四类合法 source 映射不变 |
| AC-50/58 | `TestAdmitRefundUnsupportedReleaseSourceRejects`（既有） | 显式非法 source 仍零写拒绝 |
| AC-55 | `TestPaymentRefundedAmountMismatchFailsClosed`（3 子例） | 低于/高于准入额、application 与 commitment 分歧 → 报错；application PENDING、commitment RESERVED、订单 `refunded_cent=0` |
| AC-55 | `TestPaymentRefundedSettlesCommitmentApplicationAndBatch`（既有） | 等额路径 DONE、batch DONE、投影 1 次、重放无第二次副作用 |
| AC-50 | O19/REVIEW 无 application 行（既有） | 不变 |

## 停止条件

- O19/REVIEW、TCC writer、零元 writer、AfterSales 主线任一既有测试被破坏 → 停止并回退对应项。
- 严格等额破坏合法执行路径 → 停止，回 Spec/ADR 裁决（不得在实现内放宽）。
- 空 source 归一行为与 T1.4b2 design §4.1 不一致 → 停止。

## 硬化（观察项）

- 已加：空 source 兼容/helper 拒绝、金额三分支负例回归。
- backlog：`refund_ledger_amount_mismatch_total` metric + 对账队列；历史 PENDING 行审计（本 change 不迁移）。

## 已知限制（owner/expiry）

- **运费 hold/封顶的低准入额首笔 Payment 事实**：仍失败于 commitment 等额校验，application 不 DONE、订单不投影；属既有缺口（本 change 前同样失败），未在本 change 修复。owner `lead`；2026-12-31。
- 金额不一致仅 `log`/错误回滚，无 metric/告警规则（hardening backlog）。owner `lead`；2026-12-31。
- payment-level（无 commitment）application 不由此 consumer 置 DONE（既有行为）。owner `lead`；2026-12-31。
