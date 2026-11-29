# AC-27-LIVE-01 tasks

- [x] gap：既有 `AC-27-OPS-CONV-01` 未覆盖 AfterSales durable task 租约丢失
- [x] plan/模型表（`plan.md`）
- [x] `TestOpsReplayAfterSaleLeaseRecovery`（过期 lease re-claim → DONE/REFUNDED；Payment 1；admission 2）
- [x] `TestOpsReplayAfterSaleActiveLeaseNotStolen`（active lease 不抢）
- [x] `TestOpsReplayAfterSaleFailedTaskNotReplayed`（FAILED 不重放）
- [x] 重跑 `TestOpsReplay*`（DLQ/re-arm；HEAD `c163204`）
- [x] `-race` focused aftersales lease tests
- [ ] evidence.md 绑定 HEAD / 命令结果
- [ ] R3 审查；人类批准
