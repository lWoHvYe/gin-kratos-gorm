# AC-F1..F27 coverage matrix（T8；状态仍由 reviewer 写）

| AC | 现有证据 | 状态 |
|---|---|---|
| F1 Submit 幂等/冲突 | `TestSubmitAdmissionCancelRefundCase`（部分：未覆盖同 case 异 source/order） | **partial** |
| F2 admission 映射 | `TestBindRefundCaseAdmissionTx`；T1/T3 admission tests | covered |
| F3 REVIEW 不执行 | `TestReviewCommandRequiresTwoPhase...`；REVIEW 分支 | **partial**（未断言 Payment 0） |
| F4 rearm 仅 REVIEW/S6/CAS | 无独立 rearm 测试 | **gap** |
| F5 abandon owner/CAS | `TestReviewCommandAbandonRequiresOwner` | covered |
| F6 cancel 执行前/0 Payment | `TestSubmitAdmissionCancelRefundCase` | **partial**（未断言执行后禁止） |
| F7 零元 DONE_ZERO/不调 Payment | `TestRefundOrchestratorRealOrderZeroCase`、`TestRefundCaseServiceConfirmZero` | covered |
| F8 正金额缺货正常执行 | `TestRefundOrchestratorRealOrderPositiveShortage` | covered |
| F9 Execute allocations/items/outbox | `TestExecuteAndResultRefundCase`、`TestRunRefundCaseOnce` | **partial**（和/幂等/同 tx 未全断言） |
| F10 Payment 单 case 多 payment all-or-none | `TestExecuteRefundCase`（需补多 payment 失败回滚） | **partial** |
| F11 executed CAS | `TestHandleRefundExecuted` | covered |
| F12 RETRYABLE/TERMINAL/UNKNOWN + ack/DLQ | `TestRefundExecutePermanentFailureGoesToDLQ`（permanent DLQ）；retry/terminal 未覆盖 | **partial** |
| F13 UNKNOWN reconcile/refund.failed | `RunRefundCaseReconciler` + `GetRefundExecutions` + `TestReconcileUnknownRefundCase` | covered（refund.failed handler 仍缺） |
| F14 无补偿/无二次退款 | `TestFailedRefundCaseDoesNotCompensateOrRetryPayment` | covered（无 release+退款并存仍 partial） |
| F15 TCC 父+子/部分成功 | `TestTccOrchestrator*` 7 个 | covered |
| F16 correction 经 Order/无直退 | `TestLegacyDuplicateCaptureUsesCorrectionCase`、Payment guard tests | covered |
| F17 legacy 0/多候选/24h | `TestLegacyWorker*`、`TestLegacyExpiryUsesRefundCase` | **partial**（0/多候选 admission 未覆盖） |
| F18 两阶段/阈值/过期/claim | `TestReviewCommand*`、`TestClaim...` | **partial**（claim/expiry 未单测） |
| F19 并发一赢家 | `TestConcurrentExecuteRefundCaseSingleWinner`（仅 execute） | **partial**（rearm/abandon/cancel/release 未覆盖） |
| F20 迁移映射/旧表只读 | 人类 2026-12-04：无历史数据，backfill/只读取消 | **historical/N/A** |
| F21 事件 schema/丢失/case_updated | `TestHandleRefundExecutedSuccessEmitsCaseUpdated`、NATS tests | **partial**（丢失/重放未覆盖） |
| F22 单一写者静态检查 | `scripts/check-refund-writers.sh` | covered（legacy fallback allowlist） |
| F23 SLO/backlog/DLQ/告警 | 无 refund case metrics/alert | **gap（代码+测试）** |
| F24 SPEC-0002 AC 映射 | SPEC §12 映射表；未逐条核对 | **partial** |
| F25 release 只改 commitment/AC-62 | `ReleaseRefundCommitment` + `TestReleaseCommitment*` + active case-state reject | **partial**（TCC 子逐组 release 未单独覆盖） |
| F26 TCC 父门禁 | `TestTccOrchestratorCreatesChildCases...` AC-65 | covered |
| F27 admission/commitment 投影/旧 refund_ops | `TestBindRefundCaseAdmissionTx`；旧 ops 迁移未覆盖 | **partial** |

## 结论

- 可进入 T9 code B 的 AC：F2/F5/F7/F8/F11/F13/F15/F16/F26。
- 代码缺口（不是补测试）：F23；F12/F19/F25 partial。
- T8 不能标完成；AC 状态保持“未验证/有引用”，由 reviewer 写。
