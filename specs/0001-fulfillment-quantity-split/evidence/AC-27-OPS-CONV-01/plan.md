# plan — AC-27-OPS-CONV-01（test-only 收敛断言）

| 项 | 值 |
|---|---|
| change_id | `AC-27-OPS-CONV-01` |
| 级别 | **实现变更（test-only，无生产代码）** |
| 授权 Spec | `specs/0001-fulfillment-quantity-split/spec.md` **v1.7** AC-27A IF / §16.2 `AC-27-NOWB-01`、`AC-27-LIVE-01`；`specs/0002-payment-settlement-admission/spec.md` **v1.13** AC-50/AC-69/AC-71 |
| 关联 ADR | `docs/adr/0005-…` Rev 1.3；`docs/adr/0007-…` Rev 2.3 + ops-manual errata 1.1（仅用于收窄声明） |
| 人类豁免 | 2026-11-27：`PAY-OPS-REPLAY-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01` 以 **manual runbook + disposable drill** 代替 `cmd/ops` 工具入口 |
| base | `cd34f70` |
| head | `8040776`（T5 补审 2026-11-29 SCOPED-PASS） |
| 阶段 | 代码（test-only） |

## 1. 目标

补齐“minimal remaining: test-only convergence with existing consumer/worker (no production code)”，使 `AC-27-NOWB-01` 终态 ① 与 DLQ/TCC 重放有**真实断言**，而不是 runbook 文字或合成 wrapper。

**声明收窄（KL-1）**：`TestOpsReplayNowbRearmConvergesToPre` 实际是 **pre-abandon admission re-arm**（只清 `REVIEW_REQUIRED` 标记、同 `refund_id`、`version+1`；无 carrier 预检/审计/`version=?` CAS/task reset），S6 是 `fakeFulfillmentPort` 返回 `CANCELLED`，**不是**当前 `docs/ops.md` D5 的 carrier-first runbook，也不是真实 `shipments` 证据。当前 carrier-first 由 `PAY-OPS-MANUAL-02`（R3 2/2 SCOPED-PASS）覆盖。

## 2. 改动面

| 项 | 影响 |
|---|---|
| 测试 | `internal/services/order/ops_replay_convergence_test.go` 新增 `TestOpsReplayNowbRearmConvergesToPre` |
| 生产代码 | **无** |
| schema/迁移 | 无 |
| 依赖 | 需要 `TEST_MYSQL_DSN` + `TEST_NATS_URL`；缺任一则 SKIP（不是 PASS） |

## 3. AC → 检查

| 条款 | 检查 |
|---|---|
| AC-27A IF / `AC-27-NOWB-01` 终态 ① | 新用例：CONSUMED+无运单 → REVIEW_REQUIRED；**pre-abandon admission re-arm**（只清复核标记）；`fakeFulfillmentPort` 返回 `CANCELLED`；`AdmitRefund` → PRE/PRE；`groupIsClosed`=true、`effectiveGroupStatus`=CANCELLED；`orders.status` 不变；无 Payment 调用。**不声称**真实 S6/runbook carrier-first |
| DLQ/TCC 重放 | `TestOpsReplayAfterSaleCompletedConsumerConvergence`（真 consumer + DLQ）、`TestOpsReplayTCCRearmReDriveConvergence`（PRE）、`TestOpsReplayTCCRearmPostConvergence`（POST） |
| `AC-27-LIVE-01` | 由独立 change `AC-27-LIVE-01`（lease；R3 2/2 SCOPED-PASS）覆盖；本 change 只作 DLQ/re-arm 非回归 |
| AC-62 人工放弃 / 终态② | 不在本 change；由 `PAY-OPS-MANUAL-02`（R3 2/2 SCOPED-PASS）覆盖 |

## 4. stop_conditions

1. 需要改生产代码（例如新增 AC-61 replay 入口）→ 停止，回 Spec/ADR + 人类批准。
2. 测试需要放宽断言/fixture 冒充（如用 `RELEASED` fixture 冒充释放，或用 fake S6 冒充真实证据）→ 停止。
3. 无 MySQL/NATS 时 → 记录 SKIP/未覆盖，不得 PASS。

## 5. 交付

- 证据：`evidence.md`（HEAD `8040776`、命令、结果、未覆盖、KL-1）。
- 提交尾注：`change_id: AC-27-OPS-CONV-01` / `Actor: lead` / `Reviewed-by: reviewer-ac27-ops-conv-01`。
- T5 补审：SCOPED-PASS；AC-27-NOWB-01 ①/AC-27-LIVE-01 是否可关闭由审查者/人类裁决，不由作者自标；AC-27 整体仍 **有引用**。
