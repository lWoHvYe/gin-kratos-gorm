# OPS-TOOL-S4-2 plan（R3 code；Execute RELEASE + release 外部 tx）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-S4-2` |
| 级别 / 风险层 / 阶段 | 实现 / R3（资金终态/权限/审计）/ 代码 |
| base | `5b1b4af`（S4 CLI） |
| Spec/ADR | ADR-0015 §11/§12；SPEC-0002 AC-62/69/71（不升级） |
| outcome | `Execute RELEASE` 在同 tx 完成 auth used_at CAS + release row + `RESERVED→RELEASED` + action RELEASE + auth EXECUTED；ordinary 无 app 时以 AfterSales task 终态作为 AC-62 触发证据；CLI `release`/`execute` 可用 |
| done_when | public release 回归全绿；RELEASE 成功/重复/SETTLED/金额不符/未 abandon/并发/回滚测试；`-race`、build、lint 0；独立 R3 B |
| scope | `refund_commitment_release.go`（抽 tx）、`refund_ops_release.go`、`refund_ops_command.go`（action 分流）、`cmd/refund-ops`、测试 |
| non-goals | 不改 AC/迁移/自动路径；S5 全量负例/E2E；旧 `cmd/refund-commitment-release` 暂保留（deprecation follow-up） |
| verification | `go test -race ./internal/services/order -run 'TestRefundOps|TestReleaseCommitment|TestAC62|TestAC71'`；`go test ./cmd/refund-ops`；`go build ./...`；lint |
| deadline | 2026-12-15 |
| blockers | 无 |
| follow_ups | ordinary reason↔task state 一一映射；Precheck 与 tx 的外部快照窗口；旧 CLI deprecation；S5 E2E/AC-62 证据 |

## 语义

- public `ReleaseRefundCommitment` 行为不变；新增 `releaseRefundCommitmentTx` 不 commit。
- Execute RELEASE：auth/approvals 校验 → ordinary task Precheck（FAILED_PERMANENT/REJECTED/CANCELLED）或 TCC app trigger → 单 tx auth `EXECUTING`+used_at CAS → release tx → action `RELEASE OK` → auth `EXECUTED`；失败整体回滚。
- 重复 Execute 返回 CONFLICT（不做幂等成功）；已存在外部 release row 回滚 auth。
- CLI `release` 是 `Execute` 的别名，按 auth action 分流。
