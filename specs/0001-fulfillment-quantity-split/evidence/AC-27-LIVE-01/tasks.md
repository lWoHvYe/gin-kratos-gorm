# AC-27-LIVE-01 tasks

- [x] gap：既有 `AC-27-OPS-CONV-01` 未覆盖 AfterSales durable task 租约丢失
- [x] plan/模型表（`plan.md`）
- [x] `TestOpsReplayAfterSaleLeaseRecovery`（过期 lease re-claim → DONE/REFUNDED；Payment 1；admission 2）
- [x] `TestOpsReplayAfterSaleActiveLeaseNotStolen`（active lease 不抢）
- [x] `TestOpsReplayAfterSaleScannerSkipsFailedTask`（worker/scanner 不重放；explicit Refund known limitation）
- [x] 重跑 `TestOpsReplay*`（DLQ/re-arm；HEAD `db2fac8`）
- [x] `-race` focused aftersales lease tests
- [x] evidence.md 绑定 HEAD / 命令结果
- [x] R3 审查 SCOPED-PASS（2/2；B-1/B-2 关闭）
- [ ] 人类批准
