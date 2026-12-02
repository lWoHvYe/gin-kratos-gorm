# PAY-AC39-01 plan（R3 code-only；金额维度足额校验）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC39-01` |
| 级别 | 实现变更（生产代码：Order 金额校验 + Payment 回调/worker） |
| 风险层 | **R3**（资金/金额；已有批准 Spec/ADR，无新契约） |
| base | `8a738aa` |
| 依据 | SPEC-0002 AC-39；ADR-0007 §2.1/§2.2/§2.3/§2.4/§5.4、§3.2（`paid_cent == pay_cent`）；`PAY-T5-01` evidence（AC-39 FEATURE-GAP） |
| 模式 | Implement → Review-fix（跳过 PO/Architect） |

## 目标

1. **Order**：`MarkPaid` 的 `paid_cent` 必须**严格等于** `pay_cent`（零元 0）；少付/多付都拒绝，不写 PAID（当前只拒绝多付）。
2. **Payment**：渠道捕获 ≠ `pay_cent` 时，按 ADR §2.2/§2.3 记录捕获（`captured_cent`=实际渠道金额）并建结算任务；worker 在 `MarkPaid` 被拒后判定金额不符 → **支付级退款** `pay:<payment_no>:mismatch`（`non_effective_capture=true`）→ 任务 `DONE`，不重试。
3. 非生效捕获记账：`payment_duplicate_captures` 增加 mismatch 记录（与 dup 同一账本，确保订单级 captured/refunded 不含它）。

## 非目标

- 不改 `CreateIntent` 的 `amount_cent == pay_cent` 校验（已存在；错误码 message 化按 `ERRCODE-CLOSE-01`）。
- 不改 AC-41/44/45 的重复捕获/渠道金额不符回调（各自独立 change）。
- 不做历史 `paid_cent < pay_cent` 数据迁移（UAT 无存量；如有需单独裁决）。

## 模型表

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 |
|---|---|---|---|---|
| `orders.status` | Order | `PENDING_PAYMENT` 保持（不写 PAID） | MarkPaid 金额不符 | AC-39 |
| `orders.paid_cent` | Order | 不写 | 同上 | 同上 |
| `payment_intents.captured_cent` | Payment | = 渠道实际捕获 | Callback | ADR §2.2 |
| `payment_settlement_tasks` | Payment | `PENDING → DONE`（不重试） | worker 判 mismatch | ADR §2.4 |
| `refunds`（支付级） | Payment | `pay:<payment_no>:mismatch`，`non_effective_capture=true` | worker | ADR §5.4 |
| `payment_duplicate_captures` | Payment | mismatch 行 `PENDING → REFUNDED` | worker | ADR §4.1/§5.4 |
| 订单级 captured/refunded | Order | 不计非生效捕获 | — | ADR §4.1 |

## AC→检查

| 检查 | 期望 |
|---|---|
| Order 少付 | `MarkPaid(paid=800, pay=1000)` → 拒绝；订单仍 `PENDING_PAYMENT`；无 PAID/库存副作用 |
| Order 多付 | 同拒绝（既有行为保持） |
| Payment 回调金额不符 | 回调 ack；intent `SUCCEEDED`、`captured_cent=800`；任务 `PENDING` |
| worker | 退款行 `pay:<no>:mismatch`、`payment mismatch`、`non_effective_capture=true`；intent `REFUNDED`；任务 `DONE`；duplicate 行 `REFUNDED` |
| 不生效 | 订单不 PAID；订单级 captured 不聚合该笔（由 `payment_duplicate_captures` 隔离） |

## baseline_impact

- `internal/services/order/service.go`（`paidAmount`）；
- `internal/services/payment/{service.go,tcc.go,settlement.go}`；
- 对应 `_test.go`；无迁移/Spec/ADR/proto。

## stop_conditions

- 少付校验收紧导致既有非 AC-39 语义测试失败且无法区分 → 停，回人类。
- 回调行为改变与渠道重试语义冲突（需 ack vs 返回错误）→ 停，按 ADR §2.4 与人类确认。
- 需要新增迁移/字段 → 停，按契约变更重走。

## 允许/禁止路径

- 允许：`internal/services/order/service.go`、`internal/services/payment/*.go`、对应 `_test.go`、`docs/**`。
- 禁止：其他服务、`migrations/**`、`api/**`、Spec/ADR 正文。

## 已知限制（owner/expiry）

- 回调 ack 后异步退款；渠道侧同步返回码语义未变（`ERRCODE-CLOSE-01` message 承载）。owner `lead`；expiry 2026-12-31。
- 仅单笔 mismatch；多渠道/部分捕获不在本 change。owner `lead`；expiry 2026-12-31。
