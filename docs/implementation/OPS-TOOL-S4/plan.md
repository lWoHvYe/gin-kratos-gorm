# OPS-TOOL-S4 plan（R3 code；refund-ops CLI）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-S4` |
| 级别 / 风险层 / 阶段 | 实现 / R3（权限/资金/跨服务）/ 代码 |
| base | `9abbeaf`（S3b-1） |
| Spec/ADR | ADR-0015 §11；SPEC-0002 AC-62/69/71（不升级） |
| outcome | `cmd/refund-ops` 提供 queue/claim/request/approve/review/execute/retry 子命令，调用 Order RefundOpsService；REARM/ABANDON 走 S3b durable command；不直写 DB |
| done_when | CLI 参数/JSON/错误路径测试通过；build/lint 0；独立代码 B |
| scope | `cmd/refund-ops/{main.go,main_test.go}`；不改 Order 服务/迁移/AC |
| non-goals | S4-2 release 外部 tx + `ReleaseRefundCommitment` 重构（下一 change）；S5 全量负例/E2E；不改 AC |
| verification | `go test ./cmd/refund-ops`；`go build ./...`；`make lint-new BASE_SHA=9abbeaf` |
| deadline | 2026-12-15 |
| blockers | 无 |
| follow_ups | S4-2 `Execute RELEASE`（auth used_at + RESERVED→RELEASED 同 tx）；deploy secret/CLI image；AC-62 仍不升级 |

## 说明

- CLI 只传 `-token`（短时身份 token），不生成 token、不读 DB。
- `execute`/`retry` 直接映射 S3b RPC；`release` 尚未暴露（待 S4-2）。
