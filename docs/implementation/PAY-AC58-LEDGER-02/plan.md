# PAY-AC58-LEDGER-02 plan（R3 code-only；LEDGER-01 两条 fail-closed 注记）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-02` |
| 级别 | 实现变更（Order 准入/退款账本 fail-closed） |
| 风险层 | R3 code-only（无新契约；收紧未定义输入的校验与账本终态判定） |
| base | `faf827b` |
| 决策 | 人类 2026-11-30：先修 LEDGER-01 的两条代码注记，再送 AC-55/58 状态同步 |
| 依据 | ADR-0007 §5.1/§5.2；AC-50/55/58；LEDGER-01 review 注记 1/2 |

## 目标 / 非目标

**目标**

1. `AdmitRefund` 的组级退款必须显式声明 `source`；空 source 在 RPC 入口 fail-closed（`InvalidArgument`），不再默认成 `aftersale`。`upsertRefundApplicationTx` 与 `refundReleaseSource` 不再各自兜底默认。
2. `payment.refunded` 关闭 `refund_applications(PENDING/PROCESSING → DONE)` 前比对 `event.AmountCent` 与 `application.amount_cent`：超过准入额 fail-closed（事务回滚、可重试/最终 DLQ 对账）；低于准入额（运费 hold/部分执行）允许 DONE，但写对账告警日志。
3. 覆盖上述两条路径的负例/正例测试。

**非目标**

- 不改 `refund_applications` schema、不改 AC 正文/状态。
- 不处理 payment-level（无 commitment）application 的 DONE；不由本 change 迁移历史行。
- 不做“金额必须严格相等”：运费 hold 会让合法执行额低于准入额，严格相等会误杀（见模型表 R2）。
- 不新增 metric/告警规则（记 hardening backlog）。

## 变更模型

| # | 状态 | 所有者 | 迁移/触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| R1 | 准入请求 source（无持久态） | Order | `AdmitRefund` 入口 | `trim(source)==""` → `InvalidArgument`，零 admission/commitment/application/outbox | proto `AdmitRefundRequest.source`；ADR-0007 §5.1 四类组级 source | AC-50/58 |
| R2 | `refund_applications` PENDING/PROCESSING | Order | `payment.refunded`（commitment 命中） | `event.AmountCent > amount_cent` → `Failed`，整事务回滚（commitment 仍 RESERVED/SETTLED，application 仍 PENDING/PROCESSING）；`event.AmountCent < amount_cent` → DONE + `log.Error` 对账；`==` → DONE | `refund_applications.amount_cent`；Payment 退款事实 | AC-55 |
| R3 | `refund_applications` CANCELLED/REJECTED/FAILED_PERMANENT | Order（人工） | 重放 `payment.refunded` | 不重写终态；保持 log.Error | 人工裁决 | AC-55/62 |
| R4 | release source 映射（无持久态） | Order | `appendRefundReleaseTx` | 空 source 走既有 `REFUND_RELEASE_SOURCE_UNSUPPORTED`（入口已先拒；双重兜底） | `refund_release.go` 封闭枚举 | AC-50 |

**R2 取舍（为什么不是严格相等）**：普通售后在准入后按 `computeLineRefunds` 计算实际退款；运费 hold（`FREIGHT_HOLD`）或 `effectiveAmountCent` 封顶会让实际打款低于准入额，随后补退使用新的 `refund_id`。Payment 事实优先（AC-55）：低于准入额仍是“该 `refund_id` 的一次已执行退款”，故 DONE + 对账日志；高于准入额是超额执行，必须阻断。

## AC → 检查

| AC | 检查 | 期望 |
|---|---|---|
| AC-50/58 | `TestAdmitRefundEmptySourceRejected` | 空 source 拒绝；admissions/applications/commitments/outbox 零写 |
| AC-50/58 | `TestAdmitRefundUnsupportedReleaseSourceRejects`（既有） | 显式 payment/legacy/unknown 仍拒绝 |
| AC-55 | `TestPaymentRefundedOverAdmittedAmountKeepsApplicationPending` | 超准入额报错；application PENDING、commitment 不变、订单不投影 |
| AC-55 | `TestPaymentRefundedUnderAdmittedAmountClosesApplicationDone` | 低准入额 DONE + 订单投影实际金额 |
| AC-55 | `TestPaymentRefundedSettlesCommitmentApplicationAndBatch`（既有） | 等额路径 DONE 不回归 |
| AC-50 | O19/REVIEW 无 application 行（既有） | 不变 |

## 停止条件

- O19/REVIEW、TCC writer、零元 writer 任一既有测试被破坏 → 停止并回退对应项。
- 低准入额 DONE 与“不得静默放行”冲突且无法用对账日志收口 → 停止，回 Spec/ADR 裁决。
- 空 source 拒绝破坏已批准契约（当前 Spec/ADR 无“空 source=aftersale”条款；该兼容仅存在于已 withdrawn 的 T1.4b2 addendum）→ 停止，交人类。

## 硬化（观察项）

- 已加：空 source/金额超准入负例、低准入额正例（回归保护）。
- backlog：`refund_ledger_amount_mismatch_total` metric + 对账队列；历史 PENDING 行审计（本 change 不迁移）。

## 已知限制（owner/expiry）

- 低准入额 DONE 仅写 `log.Error`（无 metric/告警规则）。owner `lead`；2026-12-31。
- payment-level（无 commitment）application 不由此 consumer 置 DONE（既有行为）。owner `lead`；2026-12-31。
- 历史空 source 的 PENDING admission 不再可 resume（UAT 无此类行）。owner `lead`；2026-12-31。
