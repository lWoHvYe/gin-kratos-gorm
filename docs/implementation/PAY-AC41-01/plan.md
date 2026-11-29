# PAY-AC41-01 plan（R3 code-only；重复支付身份）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC41-01` |
| 级别 | 实现变更（Order 冲突信号 + Payment 退款身份） |
| 风险层 | **R3**（资金/支付身份；已有批准 Spec/ADR） |
| base | `760e3fc` |
| 依据 | SPEC-0002 AC-41；ADR-0007 §2.3/§5.1/§5.4（`pay:<payment_no>:dup`） |
| 模式 | Implement → Review-fix |

## 目标

1. Order：第二个支付对已 PAID 订单调用 `MarkPaid`/`TccConfirmMarkPaid` 时，冲突 message 携带 `DUPLICATE_PAYMENT`（`ERRCODE-CLOSE-01`：message 承载），并保持原 `settlement_payment_no`。
2. Payment：worker 判定“订单已由另一支付结清”后，非生效捕获按 ADR §5.1 以 `pay:<payment_no>:dup` 全额退款（`non_effective_capture=true`），写 `payment_duplicate_captures`，任务 DONE。当前 reason 为 `duplicate`，生成 `pay:<payment_no>:duplicate`，与 ADR 不符。
3. 同一 `payment_no` 回调重复：幂等成功、不退款（既有）。

## 非目标

- 不改 CAS 唯一胜者逻辑（既有 `PENDING_PAYMENT → PAID` CAS）。
- 金额不符走 AC-39（`mismatch`）。
- 不改 `RefundOrder`/组级退款。

## 模型表

| 事实 | 所有者 | 迁移/后置 | 触发 | 权威 |
|---|---|---|---|---|
| `orders.settlement_payment_no` | Order | 保持首个 | 第二支付 MarkPaid | AC-41 |
| 冲突 message | Order | 含 `DUPLICATE_PAYMENT` | 同上 | ERRCODE-CLOSE-01 |
| `refunds`（支付级） | Payment | key `pay:<no>:dup`、flag true | worker | ADR §5.1 |
| `payment_duplicate_captures` | Payment | `PENDING → REFUNDED` | worker | ADR §4.1 |
| 任务 | Payment | `DONE` | worker | ADR §2.4 |

## AC→检查

| 检查 | 期望 |
|---|---|
| 第二支付 | Order 返回含 `DUPLICATE_PAYMENT` 的冲突；`settlement_payment_no` 仍为首个 |
| worker | 退款 key `pay:<B>:dup`、`non_effective_capture=true`；ledger REFUNDED；任务 DONE |
| 同 payment_no 重放 | 幂等，无退款、无重复任务/事件 |
| 聚合 | 非生效 800 不计入订单 captured/refunded（AC-39 helper 复用） |

## baseline_impact

- `internal/services/order/{service.go,tcc.go}`（冲突 message/details）；
- `internal/services/payment/{settlement.go,tcc.go?}`（reason `dup` + ledger 条件）；
- 对应 `_test.go`；无迁移/Spec/ADR/proto。

## stop_conditions

- 冲突 message 变更导致既有测试失败且非预期 → 停。
- 需要改 ADR/Spec → 停。

## 允许/禁止路径

- 允许：`internal/services/order/{service.go,tcc.go}`、`internal/services/payment/*.go`、对应 `_test.go`、`docs/**`。
- 禁止：其他服务、`migrations/**`、`api/**`、Spec/ADR。

## 已知限制（owner/expiry）

- 并发双捕获由 Order CAS 决定胜者；本 change 只验证串行第二支付与 worker 退款。owner `lead`；expiry 2026-12-31。
- 已存在 `pay:...:duplicate` 旧 key 无存量（UAT）。owner `lead`；expiry 2026-12-31。
