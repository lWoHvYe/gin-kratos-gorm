# PAY-AC44-01 plan（R2；回调幂等与 AC-45 结算冲突证据）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC44-01` |
| 级别 | 实现变更（test-only） |
| 风险层 | R2（Plan → Implement；无生产代码） |
| base | `994e40a` |
| 依据 | SPEC-0002 AC-44（回调幂等/身份冲突）、AC-45（结算冲突）；`PAY-AC41-01` 已修重复支付 |
| 模式 | Plan → Implement |

## 目标

1. 补 AC-44 的自动化证据：同一 `(channel,event_id)` 重复回调只产生一次结算副作用（intent/task/outbox 各一次，无退款）；同一 `payment_no` 不同 event 的重放幂等。
2. 绑定 AC-45：现有 `TestAC45TccConfirmRejectsSecondPayment` + `PAY-AC41-01` 的 `TestAC41SecondPaymentOnAllocatedCarriesDuplicateCode` / `TestAC41ConcurrentMarkPaidLoserGetsDuplicateCode` 覆盖"结算冲突重读 + 唯一胜者"。

## 非目标

- 不改生产代码；不改 AC-39/41 已收口的逻辑。
- 不覆盖"本地持久化失败 → 不 ack"（需故障注入，单列）。

## AC→检查

| 检查 | 期望 |
|---|---|
| 重复 event_id | 第二次 Callback 返回 ok；intent 一次 SUCCEEDED；task 1 行；payment.succeeded 1 行；refunds 0 |
| 同 payment 不同 event | 幂等；无第二次任务/副作用 |
| AC-45 | 第二支付拒绝 + 同支付幂等（既有测试） |

## baseline_impact

- 仅新增 `internal/services/payment/ac44_test.go` 与 docs；无生产代码/迁移/Spec/ADR。

## stop_conditions

- 需要改生产代码才能构造场景 → 停，回人类。
- 测试暴露真实幂等缺陷 → 停，转 R3。

## 允许/禁止路径

- 允许：`internal/services/payment/*_test.go`、`docs/**`。
- 禁止：生产代码、`migrations/**`、`api/**`、Spec/ADR。

## 已知限制（owner/expiry）

- 只覆盖回调幂等；"持久化失败不 ack"需故障注入，未覆盖。owner `lead`；expiry 2026-12-31。
- AC-45 的 TCC 端到端（DTM）未覆盖。owner `lead`；expiry 2026-12-31。
