# AC-27 整体收口 evidence

| 项 | 值 |
|---|---|
| change_id | `AC-27-CLOSE-01` |
| 级别 | 证据/审查（无代码） |
| base | `68ddf42` |
| head | `ca8fe2b`（证据/plan；代码同 `68ddf42`；reviewer 绑定） |
| 结论 | **SCOPED-PASS（不是 AC-VERIFIED）**；AC-27 仍 **有引用**；不声称 Release PASS/merge |

## 1. 四前置（不把 SCOPED-PASS 写成 closed）

| 前置 | 状态 | 证据 |
|---|---|---|
| `AC-50-FIX-01` | **实质 closed**（正式台账记录见 §6） | SPEC-0002 AC-50 已验证；`TestAC50*`（正金额/TCC/`system_zero`/legacy）；`TestOpsReplayNowbRearmConvergesToPre`；`AC-27-OPS-CONV-01` |
| `AC-27-NOWB-01` | **SCOPED-PASS（not closed）** | ① T5（KL-1）；② `PAY-OPS-MANUAL-02`（carrier-first/AC-62/69/71） |
| `AC-27-LIVE-01` | **SCOPED-PASS（not closed）** | lease/DLQ；KL-1；test-only |
| `AC-27A-STATE-01` | **SCOPED-PASS（not closed）** | `state=result` 谓词；AC-27A IF 告警未新增 |

**§16.3 的“四项未关闭前不得 AC-VERIFIED”未被满足。**

## 2. AC-27 EARS-1/2（正确测试）

- **EARS-1（S2 投影）**：`TestAC27RefundedGroupProjectionFromRows`、`TestAC27AThreeGroupBoundary`、`TestAC27AConsumedPreAdmissionClosesFromRealRows` —— 已关闭组不计入剩余组；2/3 组边界；PRE 关闭。
- **EARS-2（不写生命周期）**：`TestAC27AClosedGroupKeepsCancelledLifecycle`、`TestAC27RefundedGroupProjectionFromRows`、`TestAC27PostShipRefundedGroupStillCountsAsShipped`、`TestAC27PostShipRefundingGroupStaysShipped` —— `orders.status` 保持；post-ship 守卫。
- **AC-27A 谓词**：`TestAC27AAdmissionResultDerivation`、`TestAC27AConsumedPreAdmissionClosesFromRealRows` —— `state=result`；REVIEW 不关闭。
- **不作为 EARS-1/2 证据**：`TestGroupRefundStateProjection`/`TestMultiGroupShadowAllocatedTogether` 只断言 `refund_state`/TCC 组状态（reviewer 修正 1）。

## 3. 开放缺口（SCOPED-PASS 未覆盖）

| 缺口 | 状态 | owner/expiry |
|---|---|---|
| AC-27A IF 告警 | open（无代码/测试） | `ops` / 2026-12-31 |
| AC-61 人工入口/30min/每日对账 | DEFERRED | `ops`/`PO` / 2026-12-31 |
| 部署式多服务 LIVE | test-only | `lead` / 2026-12-31 |
| explicit `Refund` RPC 重开 `FAILED_PERMANENT` | ADR §4.1 无代码 guard；B-2 | `lead` / 2026-12-31 |
| KL-1（pre-abandon admission re-arm） | `AC-27-OPS-CONV-01` | `lead`/`ops` / 2026-12-31 |
| AC-27A 迟到 `SHIPPED/RECEIVED` | **读模型用例存在**（`TestAC27ALateShippedStatusWinsOverPreAdmission`）；告警/端到端未覆盖 | `lead` / 2026-12-31 |
| 存量 `result=PRE,state≠result` 审计 | 未做 | `Developer` / 2026-12-31 |

受影响不变量：INV-38/42/43/44/45/51/52。

## 4. 复跑（HEAD `ca8fe2b`；reviewer + author）

| 命令 | reviewer | author |
|---|---|---|
| focused（`TestOpsReplay|TestAC27A|TestAC50|TestGroupRefundStateProjection|TestMultiGroupShadow|TestAC62|TestAC71`） | **PASS 32.927s** | 44.089s |
| `-race -p 1 ./internal/services/order` | **PASS 277.039s** | 175.751s |
| aftersales `-race` lease | **PASS 3.599s** | 3.816s |
| AC-27 projection 专项 | **PASS 1.567s** | — |

独立 oracle：生产 `AdmitRefund`/`TccCancelMarkPaid`/`runRefundBatch` + DB 行事实 + 读模型派生；`git diff --check` 0；diff 仅 evidence/plan。

## 5. 结论

- **AC-27 整体 SCOPED-PASS（不是 AC-VERIFIED）**；AC-27 仍 **有引用**；不声称 Release PASS/merge。
- 四前置中仅 `AC-50-FIX-01` 实质 closed；其余三项 SCOPED-PASS（not closed）。
- EARS-1/2 的已测子集支持“有引用”，不写“已验证”，不覆盖任何开放项。

## 6. AC-50-FIX-01 正式记录

```text
### 2026-11-29 状态变化: AC-50-FIX-01 - 实质关闭（代码/测试确认；SPEC-0002 AC-50 已验证）
- Actor / Reviewed-by: lead / reviewer-ac27-close-01（AC-27-CLOSE-01 SCOPED-PASS）
- 结论: 实质 closed；本台账作为 §16.2 正式记录；不影响 AC-27 整体（仍 有引用；其他三前置 SCOPED-PASS）
- 证据: SPEC-0002 AC-50 已验证；TestAC50*；TestOpsReplayNowbRearmConvergesToPre；AC-27-OPS-CONV-01；HEAD ca8fe2b
- 待办: AC-27 整体 SCOPED-PASS；其他三前置 SCOPED-PASS；开放项按 §16.2 owner/expiry
```
