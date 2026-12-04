# AC-F1..F27 coverage matrix（T8；状态仍由 reviewer 写）

| AC | 现有证据 | 状态 |
|---|---|---|
| F1 Submit 幂等/冲突 | `TestSubmitAdmissionCancelRefundCase` + `TestSubmitCaseIdentityConflict` | covered |
| F2 admission 映射 | `TestBindRefundCaseAdmissionTx`；T1/T3 admission tests | covered |
| F3 REVIEW 不执行 | `TestReviewCaseCannotExecute`（无 execute outbox） | covered |
| F4 rearm 仅 REVIEW/S6/CAS | 无独立 rearm 测试 | **gap** |
| F5 abandon owner/CAS | `TestReviewCommandAbandonRequiresOwner` | covered |
| F6 cancel 执行前/0 Payment | `TestExecutedCaseCancelRejected` | covered |
| F7 零元 DONE_ZERO/不调 Payment | `TestRefundOrchestratorRealOrderZeroCase`、`TestRefundCaseServiceConfirmZero` | covered |
| F8 正金额缺货正常执行 | `TestRefundOrchestratorRealOrderPositiveShortage` | covered |
| F9 Execute allocations/items/outbox | `TestExecuteAndResultRefundCase`、`TestRunRefundCaseOnce` | covered |
| F10 Payment 单 case 多 payment all-or-none | `TestExecuteRefundCaseAtomic`、`TestExecuteRefundCaseRollsBackAllOnOneFailure` | covered |
| F11 executed CAS | `TestHandleRefundExecuted` | covered |
| F12 RETRYABLE/TERMINAL/UNKNOWN + ack/DLQ | DLQ + retry metric + terminal failure tests | covered |
| F13 UNKNOWN reconcile/refund.failed | `RunRefundCaseReconciler` + `GetRefundExecutions` + `TestReconcileUnknownRefundCase` | covered（refund.failed handler 仍缺） |
| F14 无补偿/无二次退款 | `TestFailedRefundCaseDoesNotCompensateOrRetryPayment` | covered（无 release+退款并存仍 partial） |
| F15 TCC 父+子/部分成功 | `TestTccOrchestrator*` 7 个 | covered |
| F16 correction 经 Order/无直退 | `TestLegacyDuplicateCaptureUsesCorrectionCase`、Payment guard tests | covered |
| F17 legacy 0/多候选/24h | legacy resolution/worker/expiry tests + zero/multi queue tests | covered |
| F18 两阶段/阈值/过期/claim | `TestReviewCommand*`、`TestClaimRefundCase`、`TestReviewCommandExpiredRejected` | covered |
| F19 并发一赢家 | execute/rearm/abandon/cancel race + release concurrent | covered |
| F20 迁移映射/旧表只读 | 人类 2026-12-04：无历史数据，backfill/只读取消 | **historical/N/A** |
| F21 事件 schema/丢失/case_updated | `TestHandleRefundExecuted*` + NATS consumer tests | covered（lost-event reconcile F13） |
| F22 单一写者静态检查 | `scripts/check-refund-writers.sh` | covered（legacy fallback allowlist） |
| F23 SLO/backlog/DLQ/告警 | 无 refund case metrics/alert | **gap（代码+测试）** |
| F24 SPEC-0002 AC 映射 | SPEC §12 映射表 | contract（reviewer 核对） |
| F25 release 只改 commitment/AC-62 | `ReleaseRefundCommitment` + active case-state reject + `TestReleaseCommitmentTCCChildPerGroup` | covered |
| F26 TCC 父门禁 | `TestTccOrchestratorCreatesChildCases...` AC-65 | covered |
| F27 admission/commitment 投影/旧 refund_ops | `TestBindRefundCaseAdmissionTx` | covered（reviewer 核对旧 ops） |

## 结论

- 可进入 T9 code B 的 AC：F2/F5/F7/F8/F11/F13/F15/F16/F26。
- 剩余：F23 SLO/alerts 运行证据；F24 contract reviewer 核对；其余 AC 已映射。
- T8 不能标完成；AC 状态保持“未验证/有引用”，由 reviewer 写。
