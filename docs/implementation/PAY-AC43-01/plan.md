# PAY-AC43-01 plan（R3 code-only；CANCELLED 捕获修正的支付级身份）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC43-01` |
| 级别 | 实现变更（生产代码：payment 退款身份；测试） |
| 风险层 | **R3**（资金/退款身份；已有批准 ADR，无新契约） |
| base | `a7d517a` |
| 依据 | ADR-0007 Amd1 §4.5（支付级退款）/§4.8（`PENDING_PAYMENT+已捕获` 取消分支）；SPEC-0002 AC-43；`PAY-T5-01` evidence §3.1（该分支为 FEATURE-GAP） |
| 模式 | Implement → Review-fix（跳过 PO/Architect） |

## 目标

把**同步结算路径**发现订单 `CANCELLED/CLOSED` 时的捕获修正，从 `refundUnpayable`（`auto-not-payable:<payment_no>`、`non_effective_capture=false`）改为 `refundNonEffective(..., "cancel")`（`pay:<payment_no>:cancel`、`non_effective_capture=true`），与 Payment consumer 的取消补偿身份一致。

## 非目标

- 不改 AC/ADR 正文；不改 Amount/额度判定；不改 consumer 路径（已合规）。
- 不覆盖 AC-43 的 HELD/CONFIRMED+INV-44 收敛（仍为独立缺口）。

## 模型表

| 事实 | 所有者 | 迁移/后置 | 触发 | 权威 |
|---|---|---|---|---|
| `refunds.idempotency_key` | Payment | `pay:<payment_no>:cancel` | 结算发现 CANCELLED | ADR §4.5/§4.8 |
| `refunds.reason` | Payment | `payment cancel` | 同上 | 同上 |
| outbox `payment.refunded` | Payment | `non_effective_capture=true`、`refund_id`=cancel key | 同上 | 同上 |
| intent refunded | Payment | `refunded_cent`/status | 同上 | 同上 |
| 结算任务 | Payment | `DONE` | 同上 | — |

## AC→检查

| 检查 | 期望 |
|---|---|
| AC-43 取消分支 | 结算发现 CANCELLED → 退款行 key/identity 为 `pay:<payment_no>:cancel`、`non_effective_capture=true`；intent 退款；任务 DONE |
| 回归 | 既有 payment 测试全绿；consumer 取消路径不变 |

## baseline_impact

- 仅 `internal/services/payment/tcc.go`（3 个调用点合并）+ 新增测试；无迁移/Spec/ADR/proto。

## stop_conditions

- consumer 路径或既有测试因身份变化失败 → 停，区分预期变化 vs 回归。
- 需要改 ADR/Spec → 停，回人类。

## 允许/禁止路径

- 允许：`internal/services/payment/tcc.go`、`internal/services/payment/*_test.go`、`docs/**`。
- 禁止：其他服务代码、`migrations/**`、`api/**`、Spec/ADR 正文。

## 已知限制（owner/expiry）

- 只修同步结算路径；AC-43 的 HELD/CONFIRMED+INV-44 收敛仍缺。owner `lead`；expiry 2026-12-31。
- 已有旧 key（`auto-not-payable`）的数据兼容：UAT 无存量，未做迁移。owner `lead`；expiry 2026-12-31。
