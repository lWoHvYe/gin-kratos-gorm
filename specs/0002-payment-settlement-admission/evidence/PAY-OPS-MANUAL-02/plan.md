# PAY-OPS-MANUAL-02 实现/证据 plan（R3）

- change_id: PAY-OPS-MANUAL-02; 级别: 实现变更; 风险层: R3（资金/状态机）
- base: a73f240; Spec: SPEC-0002 v1.13（approved）; ADR: 0007-amd1 1.0（ACCEPTED）
- 目标: 关闭 AC-62/69/71 的“有引用”证据缺口；release 触发校验；abandon 后禁止 re-arm；drill D7b 负例。
- 本阶段不改 AC/契约/INV；不改 schema；只改 release guard、re-arm 守卫、测试/drill/runbook 证据。

## baseline_impact

- `validateReleaseTrigger` 的 `FAILED_PERMANENT`/`MANUAL_ABANDON` 分支新增：若存在 `refund_applications` 行，必须 `state=FAILED_PERMANENT`；无行（普通售后/legacy）保持原行为（D-24 人工证据为控制）。**阻止 TCC app PENDING 被 `MANUAL_ABANDON` 释放**。
- TCC re-arm（runbook SQL）新增：`refund_applications.state=FAILED_PERMANENT` 时拒绝（0 rows）；普通售后依赖 task `PENDING/PROCESSING` 既有检查（`FAILED_PERMANENT` 已拒绝）。
- 不改变 ① 路径（`REJECTED/CANCELLED` + `USER_WITHDRAW/BUSINESS_REJECT`）；不改变无 app 的普通售后释放；不改变 Payment/ledger/库存。

## 模型表

| 状态 | 所有者 | 允许迁移 | 触发 | 后置条件 | 权威 | AC/INV | 代码/检查 |
|---|---|---|---|---|---|---|---|
| `refund_applications.state`（TCC） | Order | `PENDING→PROCESSING→DONE`；`PENDING→FAILED_PERMANENT`（abandon，仅 PENDING；ADR §4.1）；`PENDING→REJECTED/CANCELLED`（打款前终止） | 准入/打款；人工 abandon；① 终止 | abandon 后保持 `FAILED_PERMANENT`；release 不改 | Spec §5.7/§5.10、AC-62 | AC-62/69/71、INV-51 | `tcc_settlement.go`/tests |
| `order_refund_commitments.state` | Order | `RESERVED→RELEASED`；`RESERVED→SETTLED` | D-24 释放；Payment 已退 | 只释放额度；permit/组/订单/申请记录不变 | AC-62/INV-45 | AC-62 | `refund_commitment_release.go` |
| `order_refund_admissions`（S20） | Order | `REVIEW_REQUIRED/PENDING_REMOTE→PRE/POST`（re-arm）；**保持 REVIEW**（abandon/release） | 准入/re-arm | abandon/release 不改 admission | Spec §2 S20、AC-69 | AC-69/71、INV-51 | `refund_admission.go` |
| `refund_batches.state`（TCC） | Order | `MANUAL_HOLD→ADMITTING`（re-arm，仅 abandon 前）；`MANUAL_HOLD` 保持（abandon） | 准入/manual hold/re-arm | abandon 后不得 re-arm；batch 保持 MANUAL_HOLD | AC-71 | AC-71 | runbook/drill |
| `after_sale_refund_tasks.status`（普通） | AfterSales | `PENDING/PROCESSING→FAILED_PERMANENT`（ordinary task；ADR §4.1）；re-arm 仅 `PENDING/PROCESSING` | 自动重试/人工 abandon | abandon 后 task 保持 FAILED_PERMANENT；re-arm CAS 0 rows | AC-69 | AC-69 | drill D7b |
| `order_shipping_permits`/`groups` | Order | 不变（abandon/release） | — | permit 原值；组不关闭；不写 DONE | AC-62 | AC-62 | release/drill |

**关键迁移（负例）**：abandon 后对同一 `refund_id` re-arm（admission/batch/task）必须被拒绝：TCC app `FAILED_PERMANENT` → admission/batch CAS 0 rows；普通 task `FAILED_PERMANENT` → task CAS 0 rows；不得产生 PRE/POST、Payment、release、组关闭。

## 矛盾清单（本轮已定位）

- **C-1**：release 的 `FAILED_PERMANENT`/`MANUAL_ABANDON` 分支只信 reason，不校验 app；TCC app `PENDING` 可被释放 → 违反 AC-62 ②“仅申请已 FAILED_PERMANENT”。
- **C-2**：runbook TCC re-arm 的 admission/batch CAS 不校验 app `FAILED_PERMANENT`；abandon 后可 CAS 成功（driver 再拒，batch 卡 ADMITTING）→ 违反 AC-69/71“abandon 后禁止 re-arm”。
- **C-3**：drill D7b 只断言 task 不变，未**尝试** re-arm 并断言拒绝；无负例证据。
- **C-4**：D11 只断言 app `FAILED_PERMANENT`/batch `MANUAL_HOLD`，未断言 re-arm 拒绝。

## 可达性

- release：`ReleaseRefundCommitment` → `validateReleaseTrigger` → app 查询（TCC 行存在）→ 拒绝/放行。
- TCC re-arm：runbook SQL → admission/batch CAS（加 `NOT EXISTS app FAILED_PERMANENT`）→ 0 rows；若绕过，`ensureTccApplicationTx` 仍拒 `FAILED_PERMANENT`（代码兜底，0 Payment）。
- 普通 re-arm：runbook task CAS `WHERE status IN ('PENDING','PROCESSING')` → `FAILED_PERMANENT` 0 rows。
- 证据：`TestAC62`（release）、`TestAC71`（TCC 无 re-arm）、drill D7b（普通/ TCC re-arm 0 rows）。

## AC→检查

- **AC-62**：`TestAC62ReleaseRequiresAppTermination`（PENDING→拒；FAILED_PERMANENT→释放并保记录；REJECTED/USER_WITHDRAW→释放；FAILED_PERMANENT/USER_WITHDRAW→拒；无 app→原行为）。
- **AC-69**：drill D7b 普通 task re-arm 0 rows + `TestTCCReviewManualHold` 的 replay 幂等（已存在）。
- **AC-71**：`TestAC71TccNoRearmAfterAbandon` + drill D7b/D11 TCC re-arm 0 rows。
- **INV-51**：abandon/release 不改 admission；re-arm 后仍 REVIEW；0 Payment。

## allowed_paths

- `internal/services/order/refund_commitment_release.go`
- `internal/services/order/refund_commitment_release_integration_test.go`
- `internal/services/order/tcc_review_integration_test.go`（或新增 AC-71 测试）
- `scripts/drill-ops-replay.sh`
- `docs/ops.md`（TCC re-arm SQL 守卫）
- `specs/0002-payment-settlement-admission/evidence/PAY-OPS-MANUAL-02/**`

## stop_conditions

- release guard 改变 ① 路径/无 app 行为，或需要跨服务查 AfterSales task → 停，回 Spec/ADR。
- TCC fixture 无法稳定模拟 abandon（app `FAILED_PERMANENT` + batch `MANUAL_HOLD`）→ 停，补 fixture 前先问。
- drill 在 disposable MySQL/NATS 上不能复跑 → 停，证据标未覆盖，不得 PASS。

## 已知限制（owner/expiry/影响）

- 普通售后的 task 在 AfterSales，Order release 无法跨服务校验；控制是 D-24 owner approval + 工单证据 + drill task 状态。owner: lead; expiry: 2026-12-31；影响：普通售后 release 的 app 状态不可由 Order 单库证明。
- 手工 SQL 可绕过 runbook 守卫；代码兜底只在 TCC driver（`ensureTccApplicationTx`）拒绝，不能拦截任意 SQL。owner: lead; expiry: 2026-12-31；影响：绕过 runbook 的 re-arm 会留下 ADMITTING batch（0 Payment），需人工修复。
