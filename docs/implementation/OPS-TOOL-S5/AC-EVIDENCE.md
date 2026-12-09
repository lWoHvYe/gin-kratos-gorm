# OPS-TOOL-S5 AC evidence map（非规范；AC 状态仍由审查者写）

| AC | 关键子句 | check ref | 已证明 | 未证明 |
|---|---|---|---|---|
| AC-62 | ①/② release 触发；`RESERVED→RELEASED` 同 tx；D-24 三角；SETTLED/重复拒绝 | `TestReleaseCommitment*`；`TestRefundOpsExecuteRelease*`；`TestRefundOpsExecuteReleaseLateFailureRollsBackWholeTx`；`TestRefundOpsCLIE2EQueueAndRelease`；`TestReleaseCommitmentOrdinaryTaskMustBeTerminalWhenConfigured`；`TestReleaseCommitmentUnconfiguredTaskClientFailsClosed`；`TestReleaseCommitmentPaymentFactSettlesCommitment`；`TestAdmitRefundRejectsDuplicateQuota`；`TestReleaseReturnsQuotaForNewRefund` | release row/commitment CAS/auth used_at/RELEASE action/EXECUTED 同 tx；D-24 operator/authorizer/reviewer；SETTLED/重复/晚失败回滚；CLI→gRPC→MySQL；Payment 成功事实→SETTLED 拒绝；同额度重复承诺拒绝；释放后额度可重新准入 | CLI E2E 的 AfterSales/token 为 fake；真实 Payment 通道/窗口；生产 secret/deploy；AC-62 全量人工矩阵；非人工入口释放的告警断言 |
| AC-69 | REVIEW_REQUIRED 的 re-arm/abandon；task 终态/lease/负例；admission 不变 | `TestRefundOpsADR44NegativeMatrix`；`TestRefundOpsE2ERealAfterSalesApplyCommand`；`TestRefundOpsWorkerOrdinaryAbandonAdmissionOnly`；`TestRefundOpsExecuteReleaseOrdinaryRequiresTerminalTask`；`TestOldRefundWorkerCannotWriteAfterOpsTakeover`；`TestRefundOpsAuthorizationRequiresReasonAndEvidence`；`TestRefundOpsRearmStillUnclassifiableKeepsReview`；`TestRefundOpsStructuredLogs` | re-arm/abandon 的 task/lease/终态；ordinary admission-only；真实 AfterSales gRPC；旧 worker fencing；S6 evidence/reason 必填；re-arm 后仍不可判定保持 REVIEW；结构化 enqueue/applied 日志；负例零业务写 | 真实 Payment/Shipment facts（S6 evidence 已用 fake shipment 验证） |
| AC-71 | TCC batch MANUAL_HOLD→ADMITTING；全组非终态；abandon batch 保持 MANUAL_HOLD | `TestRefundOpsWorkerRearmCompletesOrderAndAfterSales`；`TestRefundOpsADR44NegativeMatrix`（admission/batch version）；`TestAC71*`；`TestTCCReviewManualHold`（batch_id detail） | batch CAS、admission version、abandon 不改 admission、group conflict details 带 batch_id | 真实 TCC batch 多组并发；Payment 真实回调；同订单多组/Σ/SLA |

## 结论

- 证据支持 S5 范围内的 AC-62/69/71 子句，但**不声称 AC 已验证**；AC 状态仍由独立审查者/人类决定。
- 未覆盖项见上表；S5 不改变自动路径/AC 正文/Release。
