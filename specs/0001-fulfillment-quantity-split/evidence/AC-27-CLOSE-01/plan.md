# AC-27 整体收口 plan（R3，证据/审查，无代码）

| 项 | 值 |
|---|---|
| change_id | `AC-27-CLOSE-01` |
| 级别 | 证据/审查（无生产代码、无 schema/迁移） |
| 风险层 | R3（AC-27/27A 收口判定） |
| base | `68ddf42`；head `ca8fe2b`（证据/plan；代码同 `68ddf42`） |
| Spec/ADR | SPEC-0001 v1.7（approved，historical）AC-27/27A/§16.2/§16.3；SPEC-0002 v1.13 AC-50/61/69/71；ADR-0005 Rev 1.3、ADR-0007 Rev 2.3 + errata 1.1 |

## 1. 四前置（不把 SCOPED-PASS 写成 closed）

| 前置 | 状态 | 证据 |
|---|---|---|
| `AC-50-FIX-01` | **实质 closed**（正式台账记录见 §7） | SPEC-0002 AC-50 已验证；`TestAC50*`（正金额/TCC/`system_zero`/legacy）；`TestOpsReplayNowbRearmConvergesToPre`；`AC-27-OPS-CONV-01` |
| `AC-27-NOWB-01` | **SCOPED-PASS（not closed）** | ① T5 `reviewer-ac27-ops-conv-01`（KL-1）；② `PAY-OPS-MANUAL-02` `reviewer-pay-ops-impl-01` |
| `AC-27-LIVE-01` | **SCOPED-PASS（not closed）** | `reviewer-ac27-live-01`（lease/DLQ；KL-1；test-only） |
| `AC-27A-STATE-01` | **SCOPED-PASS（not closed）** | `TestAC27A*`；`state=result` 谓词；AC-27A IF 告警未新增 |

**结论**：§16.3 的“四项未关闭前不得 AC-VERIFIED”**未被满足**；AC-27 不得标 AC-VERIFIED。

## 2. R3 模型表（变更 + 相邻）

| 状态/事实 | 所有者 | 允许迁移/后置 | 触发 | 权威 | AC | 可达/测试 |
|---|---|---|---|---|---|---|
| S1 `orders.status` | Order | 既有值保持；组关闭/退款完成不写 | 支付/运单/发货/收货/取消 | SPEC-0001 §7.1 | AC-27 EARS-2 | `TestAC27AClosedGroupKeepsCancelledLifecycle` |
| S3 组 `status` | Order | `PENDING→ALLOCATED→SHIPPED→RECEIVED`；持久化 `CANCELLED` 仅整单取消 | 发货/收货/取消 | §4.1 S3 | AC-27 | `settlement.go:413-459`；`TestAC27A*` |
| S4/S9 `refund_state` | Order | `NONE→REFUNDING→REFUNDED`；不参与关闭 | 退款投影 | §7.3 | AC-27A | `TestAC27AClosureIgnoresRefundStateAndReservationState` |
| S5 permit | Order | `NONE→CONSUMED`（发货）/`NONE→REVOKED`（退款）；`CONSUMED` 终态 | 发货/退款 | AC-27A 第4/5条 | AC-27A | `settlement.go:82-99` |
| S20 admission | Order | `PENDING_REMOTE→PRE/POST`；`state=result`；`REVIEW_REQUIRED` 永不参与 | `AdmitRefund` | SPEC-0002 S20/AC-69 | AC-27A | `fulfillment_groups.go:94-111` |
| S2 `shipment_status` | Order 读模型 | 排除已关闭组；2 组 G1 已发→`SHIPPED`；3 组仍未关闭→`PARTIALLY_SHIPPED` | 读投影 | §7.5 | AC-27 EARS-1 | `TestAC27RefundedGroupProjectionFromRows`、`TestAC27AThreeGroupBoundary` |
| S6 运单 | Fulfillment | 迟到 `SHIPPED/RECEIVED` 优先于 PRE；Order 不写/不反推 | shipment 事件 | AC-27A 第3/迟到条 | AC-27A | `TestAC27ALateShippedStatusWinsOverPreAdmission`（读模型） |
| AC-27A IF 告警 | ops/Order | **未实现**：只“保持未关闭”，无告警路径 | 读模型 | AC-27A IF | AC-27A | **open** |
| AC-61 人工入口/对账 | ops/AfterSales | **未交付**：runbook 文本，无入口/30min/每日对账 | DLQ/租约 | AC-61 | AC-61 | **open** |

**可达性**：`findOrder`/`loadFulfillmentGroups`/`toProto`；`fulfillment_groups.go:94-111`（`a.result=? AND a.state=a.result`）；`refund_admission.go:378-390`（REVIEW 幂等）；`cancel_if_created.go:17-19`（`NO_WAYBILL`）；`settlement.go:82-99/413-459`。

## 3. AC-27 EARS-1/2（用正确测试）

| 条款 | 测试 | 断言 |
|---|---|---|
| EARS-1（S2 投影） | `TestAC27RefundedGroupProjectionFromRows`、`TestAC27AThreeGroupBoundary`、`TestAC27AConsumedPreAdmissionClosesFromRealRows` | 排除已关闭组；2/3 组边界；PRE 关闭 |
| EARS-2（不写生命周期） | `TestAC27AClosedGroupKeepsCancelledLifecycle`、`TestAC27RefundedGroupProjectionFromRows`、`TestAC27PostShipRefundedGroupStillCountsAsShipped`、`TestAC27PostShipRefundingGroupStaysShipped` | `orders.status` 保持；post-ship 守卫 |
| AC-27A 谓词 | `TestAC27AAdmissionResultDerivation`、`TestAC27AConsumedPreAdmissionClosesFromRealRows` | `state=result`；REVIEW 不关闭；post-ship 优先 |

> `TestGroupRefundStateProjection`/`TestMultiGroupShadowAllocatedTogether` 只断言 `refund_state`/TCC 组状态，**不**作为 EARS-1/2 证据（reviewer 修正 1）。

## 4. 开放缺口

- AC-27A IF 告警（无代码/测试）；AC-61 人工入口/30min/每日对账（DEFERRED）；部署式 LIVE（test-only）；explicit `Refund` RPC 重开（ADR §4.1；B-2）；KL-1；AC-27A 迟到 shipment 的告警/端到端（读模型用例存在）；存量 `result=PRE,state≠result` 审计。
- 受影响不变量：INV-38/42/43/44/45/51/52。

## 5. 提议状态

**AC-27 整体 SCOPED-PASS（不是 AC-VERIFIED）**；AC-27 仍 有引用；不声称 Release PASS/merge。四前置中 `AC-50-FIX-01` 实质 closed，其余三项 SCOPED-PASS（not closed）；EARS-1/2 已测子集支持“有引用”，不写“已验证”。

## 6. 测试

| 命令 | 结果 |
|---|---|
| focused（`TestOpsReplay|TestAC27A|TestAC50|TestGroupRefundStateProjection|TestMultiGroupShadow|TestAC62|TestAC71`） | 作者 44.089s；reviewer 32.927s |
| `-race -p 1 ./internal/services/order` | 作者 175.751s；reviewer 277.039s |
| aftersales `-race` lease | 作者 3.816s；reviewer 3.599s |
| AC-27 projection 专项（reviewer） | PASS 1.567s |

## 7. stop / 正式记录

- 若 reviewer 要求 AC-VERIFIED 但四前置未全 closed → 拒绝虚标，保持 SCOPED-PASS。
- `AC-50-FIX-01` 正式关闭记录：本 change 的台账条目（实质 closed；SPEC-0002 AC-50 已验证 + tests）。
- plan 无代码；不改 schema/迁移/生产代码。
