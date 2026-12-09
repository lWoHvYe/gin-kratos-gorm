# OPS-TOOL-S5 plan（R3 evidence；full negatives/E2E/AC）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-S5` |
| 级别 / 风险层 / 阶段 | 证据（test-only）/ R3 / 代码 |
| base | `7b25f4a`（治理） |
| Spec/ADR | ADR-0015 §4.4/§11；SPEC-0002 AC-62/69/71（不升级） |
| outcome | 补齐 ADR §4.4 负例矩阵；真实 AfterSales gRPC + Order durable command E2E；CLI/Release E2E；AC-62/69/71 证据映射（AC 状态仍由审查者写） |
| 本片（S5-1） | ADR §4.4 10 类负例/允许项矩阵（Order worker 边界，真实 MySQL，fake external）；11 子例 PASS，2026-12-09 |
| S5-2（done） | 真实 AfterSales gRPC + 独立 DB E2E：PROCESSING+expired lease 接管，REARM→PENDING/attempts=0/lease NULL，ABANDON→FAILED_PERMANENT/lease NULL，last_error 保留；2026-12-09 PASS |
| S5-3（done） | CLI→Order gRPC→MySQL 的 queue/release E2E；AC-62/69/71 证据映射；2026-12-09 PASS |
| S5-4（done） | 分片独立代码 B：S5-1/S5-2/S5-3 各 PASS；完整 AC/Release 仍由人类决定 |
| 剩余 | AC-62 Payment fact/重复额度/非人工入口/额度归还；AC-69 S6/新 refund_id/日志；AC-71 同订单多组/Σ/SLA；真实 Payment/Fulfillment、生产 secret/deploy |
| verification | `go test -race ./internal/services/order -run 'TestRefundOpsADR44NegativeMatrix|TestRefundOps'`；build/lint |
| deadline | 2026-12-20 |
| blockers | 无 |
| follow_ups | AC-62/69/71 仍 有引用；真实 Payment/AfterSales 跨进程；deploy secret |

## S5-1 覆盖

| ADR §4.4 | 测试 |
|---|---|
| re-arm DONE / FAILED_PERMANENT | matrix |
| re-arm PROCESSING active lease | matrix |
| re-arm PROCESSING expired lease | matrix（允许接管） |
| abandon DONE/REJECTED/CANCELLED | matrix |
| abandon active lease | matrix |
| abandon PROCESSING expired + Payment success | matrix |
| abandon Payment success | matrix |
| release SETTLED | `TestRefundOpsExecuteReleaseRejectsSettled` |
| repeat/revoked execute | `TestRefundOpsExecuteReleaseRepeatedRejected` + state tests |
