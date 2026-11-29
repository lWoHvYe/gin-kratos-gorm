# AC-27 整体收口 evidence

| 项 | 值 |
|---|---|
| change_id | `AC-27-CLOSE-01` |
| 级别 | 证据/审查（无代码） |
| base | `68ddf42` |
| head | 本 change 提交（审查者绑定） |
| 结论 | **待 R3 审查**；提议 **SCOPED-PASS（不是 AC-VERIFIED）**；AC-27 仍 有引用；不声称 Release |

## 1. 四前置

| 前置 | 状态 | 关键证据 |
|---|---|---|
| `AC-50-FIX-01` | closed | SPEC-0002 AC-50 已验证；`TestAC50*`；`TestOpsReplayNowbRearmConvergesToPre`；`AC-27-OPS-CONV-01` |
| `AC-27-NOWB-01` | SCOPED-PASS | ① T5（`reviewer-ac27-ops-conv-01`；KL-1）；② `PAY-OPS-MANUAL-02`（`reviewer-pay-ops-impl-01`；AC-62/69/71） |
| `AC-27-LIVE-01` | SCOPED-PASS | `reviewer-ac27-live-01`；lease/DLQ；KL-1 |
| `AC-27A-STATE-01` | SCOPED-PASS | `TestAC27A*`；`state=result` 谓词；AC-27A 告警未新增 |

## 2. AC-27 EARS-1/2

- **EARS-1**：`TestGroupRefundStateProjection`、`TestMultiGroupShadowAllocatedTogether`、`TestAC27AConsumedPreAdmissionClosesFromRealRows` —— 关闭组不计入剩余组；S2 `shipment_status` 派生；不写持久化 `orders.status`。
- **EARS-2**：`TestOpsReplayNowbRearmConvergesToPre`、`TestAC27AAdmissionResultDerivation`、`TestGroupRefundStateProjection` —— 组关闭后 `orders.status` 保持原值；`shipment_status` 派生关闭。
- **AC-27A 谓词**：`state=result` 且 `result∈{PRE_SHIP_REVOKED,POST_SHIP_ALLOWED}`；`REVIEW_REQUIRED/PENDING_REMOTE` 永不参与；post-ship 守卫优先。

## 3. 开放缺口（known limitations / deferred）

| 缺口 | 状态 | owner / expiry |
|---|---|---|
| AC-27A IF 告警 | open（`AC-27A-STATE-01` 不新增告警） | `ops` / 2026-12-31 |
| AC-61 人工入口/30min 可见性/对账 | DEFERRED（`REVIEW-REQUIRED-ENTRY-01`/`ALERTS-01`/`AUDIT-01`） | `ops`/`PO` / 2026-12-31 |
| 部署式多服务 LIVE | test-only；非部署验证 | `lead` / 2026-12-31 |
| explicit `Refund` RPC 重开 `FAILED_PERMANENT` | ADR §4.1 无代码 guard；B-2 | `lead` / 2026-12-31 |
| KL-1（pre-abandon admission re-arm） | `AC-27-OPS-CONV-01` | `lead`/`ops` / 2026-12-31 |
| AC-27A 迟到 `SHIPPED/RECEIVED` | spec N-1 已定义；无专项用例 | `lead` / 2026-12-31 |
| 存量 `result=PRE,state≠result` 审计 | 未做 | `Developer` / 2026-12-31 |

## 4. 复跑

| 命令 | 结果 |
|---|---|
| `go test ./internal/services/order -run 'TestOpsReplay|TestAC27A|TestAC50|TestGroupRefundStateProjection|TestMultiGroupShadow|TestAC62|TestAC71' -count=1` | **PASS 44.089s** |
| `go test -race -p 1 ./internal/services/order -count=1` | **PASS 175.751s** |
| `go test -race ./internal/services/aftersales -run 'TestOpsReplayAfterSale' -count=1` | **PASS 3.816s** |

独立 oracle：生产 `AdmitRefund`/`TccCancelMarkPaid`/`runRefundBatch` + DB 事实 + 读模型派生；不依赖作者自述。

## 5. 结论（待 reviewer）

- 四前置均已关闭/接受；AC-27 EARS-1/2 有测试；但 AC-27A 告警、AC-61、部署 LIVE、explicit Refund RPC 开放。
- 提议 **AC-27 整体 SCOPED-PASS**（不是 AC-VERIFIED）；AC-27 仍 **有引用**；不声称 Release PASS/merge。
- 若 reviewer 认为 AC-27A 告警/AC-61 属独立 AC、不影响 EARS-1/2，裁决中明确；“已验证”仅指 EARS-1/2，仍不得覆盖开放项。
