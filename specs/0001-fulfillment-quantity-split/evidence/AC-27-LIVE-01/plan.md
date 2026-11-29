# AC-27-LIVE-01 plan（R3，test-only evidence）

- change_id: `AC-27-LIVE-01`; 级别: 实现变更（test-only，无生产代码）; 风险层: R3（AC-27A/AC-69 状态）
- base: `c163204`; Spec: SPEC-0001 v1.7（approved）AC-27A IF、§16.2；SPEC-0002 v1.13 AC-61/69/71
- 目标: 关闭 `AC-27-LIVE-01` 的“DLQ / AfterSales durable task 租约丢失 → 不收敛”证据缺口；用真实 consumer/worker + live MySQL/NATS 复跑。
- 不新增 `cmd/ops`（2026-11-27 人类决策：manual runbook + disposable drill 代替）；不改生产代码/schema。

## 模型表（变更 + 相邻）

| 状态/字段 | 所有者 | 允许迁移 | 触发 | 后置条件 | 权威 | AC/INV |
|---|---|---|---|---|---|---|
| `after_sale_refund_tasks` | AfterSales | `PENDING→PROCESSING→DONE`；`PENDING/PROCESSING→FAILED_PERMANENT`（8 次/永久）；REVIEW 任务保持 PENDING | 首次 Refund/worker/lease | 租约过期可被 re-claim；active lease 不抢；**worker/scanner 不重放 FAILED**（explicit Refund RPC 另路；ADR §4.1 known limitation）；成功清 `last_error` | AC-69/72、runbook D3 | AC-27-LIVE-01/AC-69 |
| `after_sales` | AfterSales | `REFUNDING→REFUNDED` | worker 成功 | 只一次 Payment；不重复退款 | AC-27/AC-60 | AC-27-LIVE-01 |
| `order_refund_admissions` | Order | `REVIEW_REQUIRED/PENDING_REMOTE→PRE/POST`（re-arm）；保持 REVIEW（abandon/release） | re-arm/准入 | 重放不写 PRE；租约恢复经生产准入；组关闭按 AC-27A | AC-27A、AC-69 | AC-27A/INV-51 |
| `aftersale.completed.v1` / DLQ | Order consumer | 正常消费/DLQ→手动 replay | 事件/DLQ | 同 `Nats-Msg-Id` 幂等；不重做退款；仍冲突转 NOWB | AC-61、runbook D1/D2 | AC-27-LIVE-01/AC-61 |
| `refund_batches`（TCC） | Order | `MANUAL_HOLD→ADMITTING`（re-arm） | re-arm | 只一次 Payment；POST/PRE 正确 | AC-71/AC-27 | AC-27-LIVE-01 |

## 矛盾/缺口

- 既有 `AC-27-OPS-CONV-01` 只覆盖 DLQ 消费 + TCC re-arm + NOWB 终态①；**未覆盖 AfterSales durable task 租约丢失**（其 evidence 自述）。本 change 补 `TestOpsReplayAfterSaleLeaseRecovery`、active-lease、scanner-skips-FAILED 三个负例。
- **B-2（人类 2026-11-29 收窄接受）**：显式 `Refund` RPC 经 `ensureRefundTaskTx` 可重开 `FAILED_PERMANENT` task（ADR §4.1 已写“无代码 guard；显式新请求可能重开”）；本 change 只声称 **worker/scanner** 不重放，explicit RPC 重开为 known limitation（owner lead，expiry 2026-12-31；AC-27 整体仍有引用）；收紧需另立代码 change。
- 终态②/AC-62 的 ops 路径已由 `PAY-OPS-MANUAL-02` drill D7/D11 覆盖（独立 change）；本 change 不重复，只交叉引用。
- `AC-27-OPS-CONV-01` 的 T5 审查仍待（其 tasks `[ ]`）；本 change 重跑其 4 个 replay 用例，但**不代替**其自身审查；若审查者要求先审，停并交人类。

## AC→检查

| 条款 | 检查 | 期望 |
|---|---|---|
| `AC-27-LIVE-01` 租约丢失 | `TestOpsReplayAfterSaleLeaseRecovery` | 过期 lease re-claim → DONE/REFUNDED；attempts 2；Payment 1；admission 2；`last_error` 清 |
| `AC-27-LIVE-01` active lease | `TestOpsReplayAfterSaleActiveLeaseNotStolen` | PROCESSING/future lease 不被抢；0 Payment |
| `AC-27-LIVE-01` FAILED_PERMANENT | `TestOpsReplayAfterSaleScannerSkipsFailedTask` | worker/scanner 不选 FAILED；0 Payment；explicit Refund RPC 不在本证据（ADR §4.1 known limitation） |
| `AC-27-LIVE-01` DLQ/replay | `TestOpsReplayAfterSaleCompletedConsumerConvergence` 等 4 用例 | 真 consumer + DLQ；幂等；不改 admission |
| 终态②/AC-62 | `PAY-OPS-MANUAL-02` drill D7/D11（交叉引用） | carrier-first；0 release |

## 已知限制（owner/expiry）

- test-only + in-process true worker/consumer + live MySQL/NATS；**不是部署的多服务 LIVE**；Order/Payment 在 AfterSales 租约测试中是测试 double。owner `lead`；expiry **2026-12-31**；影响：不能声称生产部署验证。
- **显式 `Refund` RPC 可重开 `FAILED_PERMANENT` task**（ADR §4.1 无代码 guard）；人类 2026-11-29 接受为 known limitation；owner `lead`；expiry **2026-12-31**；影响 AC-27-NOWB-01 的“abandon 后禁止 re-arm”只覆盖 ops re-arm/worker，不覆盖显式新 Refund；收紧需另立 change。
- `AC-27-OPS-CONV-01` 自身 T5 未审；本 change 只重跑其用例。owner `lead`；expiry 2026-12-31。
- AC-27 整体仍 **有引用**：`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27A-STATE-01` 未全部关闭前不 AC-VERIFIED；本 change 不取代它们。

## allowed_paths

- `internal/services/aftersales/ac27_live_lease_test.go`
- `specs/0001-fulfillment-quantity-split/evidence/AC-27-LIVE-01/**`

## stop_conditions

- 租约测试无法在 live MySQL 复现 → 停，标未覆盖，不得 PASS。
- 审查者要求先审 `AC-27-OPS-CONV-01` → 停，交人类。
- 需要部署 `cmd/ops`/新工具 → 停，回人类（2026-11-27 已拒绝）。
