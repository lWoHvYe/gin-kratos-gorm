# AC-27 整体收口 plan（R3，证据/审查，无代码）

| 项 | 值 |
|---|---|
| change_id | `AC-27-CLOSE-01` |
| 级别 | 证据/审查（无生产代码、无 schema/迁移） |
| 风险层 | R3（AC-27/27A 收口判定） |
| base | `68ddf42` |
| Spec/ADR | SPEC-0001 v1.7（approved，historical）AC-27/27A/§16.2/§16.3；SPEC-0002 v1.13 AC-50/61/69/71；ADR-0005 Rev 1.3、ADR-0007 Rev 2.3 + errata 1.1 |
| 目标 | 审计四个前置（`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01`/`AC-27A-STATE-01`）+ AC-27 EARS-1/2 + AC-27A；给 AC-27 整体状态；**不为了收口虚标** |

## 1. 四前置审计

| 前置 | 状态 | 证据 | 说明 |
|---|---|---|---|
| `AC-50-FIX-01` | **closed** | SPEC-0002 AC-50 **已验证**；`TestAC50*`；`TestOpsReplayNowbRearmConvergesToPre`；`AC-27-OPS-CONV-01` | `CONSUMED+无运单` → `REFUND_ADMISSION_CONFLICT`/REVIEW，不写 PRE；写路径修复覆盖正金额/TCC/`system_zero`/legacy |
| `AC-27-NOWB-01` | **SCOPED-PASS** | ① T5 `reviewer-ac27-ops-conv-01`（KL-1）；② `PAY-OPS-MANUAL-02` `reviewer-pay-ops-impl-01`（carrier-first/AC-62/69/71） | ① pre-abandon admission re-arm；② abandon/release 两步、不释放；explicit Refund RPC known limitation（ADR §4.1） |
| `AC-27-LIVE-01` | **SCOPED-PASS** | `reviewer-ac27-live-01`（lease/DLQ；KL-1） | test-only + in-process worker/consumer + live MySQL/NATS；非部署式 LIVE |
| `AC-27A-STATE-01` | **SCOPED-PASS** | `TestAC27AConsumedPreAdmissionClosesFromRealRows`/`TestAC27AAdmissionResultDerivation`；`reviewer-ac27a` 2026-11-28 | `state=result` 谓词；**AC-27A IF 告警未新增**（open gap） |

## 2. AC-27 EARS-1/2

| 条款 | 检查 | 期望 |
|---|---|---|
| AC-27 EARS-1（组关闭/S2 投影） | `TestGroupRefundStateProjection`、`TestMultiGroupShadowAllocatedTogether`、`TestAC27A*` | 关闭组不计入剩余组；`shipment_status` 派生；不写持久化 `orders.status` |
| AC-27 EARS-2（组关闭不写生命周期） | `TestOpsReplayNowbRearmConvergesToPre`、`TestAC27A*`、`TestGroupRefundStateProjection` | `orders.status` 保持原值；组关闭只派生 |
| AC-27A 关闭谓词 | `TestAC27A*` | `state=result` 且 `result∈{PRE,POST}`；`REVIEW_REQUIRED` 永不参与；post-ship 守卫 |

## 3. 开放缺口（不掩盖）

- **AC-27A IF 告警**：`AC-27A-STATE-01` 自述“不新增告警路径”；`REVIEW-REQUIRED-ALERTS-01` 为 DEFERRED；AC-27A 仍 有引用。
- **AC-61** 人工重放入口/30 分钟可见性/每日对账：DEFERRED；`REVIEW-REQUIRED-ENTRY-01`/`ALERTS-01`/`AUDIT-01` 未交付。
- **部署式多服务 LIVE**：`AC-27-LIVE-01` 为 test-only；非生产部署验证。
- **explicit `Refund` RPC 重开 `FAILED_PERMANENT`**：ADR §4.1 无代码 guard（B-2 known limitation）；收紧需另立 R3 代码 change。
- **KL-1**：`AC-27-OPS-CONV-01` 的 re-arm 是 pre-abandon admission re-arm，非 carrier-first runbook/真实 S6。
- **AC-27A 迟到 `SHIPPED/RECEIVED`**：spec N-1 已定义；本收口未新增专项用例。
- **AC-27-NOWB-01 存量 `result=PRE,state≠result` 一次性审计**：未做。

## 4. 提议状态（交 reviewer 裁决）

- **AC-27 整体：SCOPED-PASS（不是 AC-VERIFIED）**——四前置均已关闭/接受（其中 3 个为 SCOPED-PASS + known limitation），AC-27 EARS-1/2 有测试；但 AC-27A 告警、AC-61、部署 LIVE、explicit Refund RPC 仍开放，不能标 AC-VERIFIED。
- **AC-27 仍 有引用**；不声称 Release PASS/merge；known limitation 由人类接受后注记。
- 若 reviewer 认为 AC-27A 告警/AC-61 属**独立 AC**、不影响 AC-27 EARS-1/2，可在裁决中明确 AC-27 的“已验证”仅指 EARS-1/2；作者不自行升级。

## 5. 测试

| 命令 | 结果 |
|---|---|
| `TEST_MYSQL_DSN=…/mall_integration_test TEST_NATS_URL=… go test ./internal/services/order -run 'TestOpsReplay|TestAC27A|TestAC50|TestGroupRefundStateProjection|TestMultiGroupShadow|TestAC62|TestAC71' -count=1` | **PASS 44.089s** |
| `… go test -race -p 1 ./internal/services/order -count=1` | **PASS 175.751s** |
| `TEST_MYSQL_DSN=…/mall_integration_aftersales go test -race ./internal/services/aftersales -run 'TestOpsReplayAfterSale' -count=1` | **PASS 3.816s** |

## 6. stop_conditions

- 发现任一前置未关闭且无法以 SCOPED-PASS + known limitation 表达 → 停，回对应 change。
- AC-27A 告警/AC-61 需本 change 新增代码 → 停，另立 change（本 change 无代码）。
- reviewer 要求 AC-VERIFIED 但 AC-27A 告警/AC-61 未闭 → 拒绝虚标，保持 SCOPED-PASS。
