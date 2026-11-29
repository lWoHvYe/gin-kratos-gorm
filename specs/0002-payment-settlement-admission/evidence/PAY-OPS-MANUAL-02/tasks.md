# PAY-OPS-MANUAL-02 tasks（R3）

- [x] gap 分析：release 触发未校验 app；TCC re-arm 未校验 abandon；D7b 未尝试 re-arm
- [x] plan/模型表：`plan.md`（AC-62/69/71、状态/所有者/迁移/后置/权威）
- [x] release guard：`validateReleaseTrigger` 对 `FAILED_PERMANENT`/`MANUAL_ABANDON` 要求 app `FAILED_PERMANENT`（无 app 的普通售后保持）
- [x] `TestAC62ReleaseRequiresAppTermination`：PENDING→拒；FAILED_PERMANENT→放；REJECTED/USER_WITHDRAW→放；FAILED_PERMANENT/USER_WITHDRAW→拒；app 记录/ admission 不变
- [x] runbook TCC re-arm guard：`NOT EXISTS ... FAILED_PERMANENT`（`docs/ops.md`）
- [x] `TestAC71TccNoRearmAfterAbandon`：guarded CAS 0 rows；强制 ADMITTING 时 driver 拒绝、0 Payment
- [x] drill D7b：ordinary carrier-first（admission 不变）；TCC 真实 id；① REJECTED；多组 batch；0 rows/状态不变
- [x] ADR errata 1.1：carrier-first、终态集合、batch 按 `batch_id` 全组
- [x] `TestAC71TccTerminalSetNoRearm` / `TestAC71TccMultiGroupBatchNoRearm`；`TestAC62` 错误码
- [ ] drill D1-D11 完整复跑（后台）
- [ ] order 包 `-race -p 1` 完整回归（后台）
- [ ] `evidence.md`：AC→检查、命令/结果、HEAD、未覆盖
- [ ] R3 代码审查（模型表 + diff + 复跑）
- [ ] 人类批准/提交
