# OPS-TOOL-S3B1 plan（R3 code；Order durable command）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-S3B1` |
| 级别 / 风险层 / 阶段 | 实现 / R3（资金/状态机/跨服务/权限）/ 代码 |
| base | `a1bd03a`（S3b-2 AfterSales ApplyCommand 已提交） |
| Spec/ADR | ADR-0015 §11（durable command/token/W1–W5）；SPEC-0002 AC-62/69/71（不升级） |
| outcome | Order 侧 REARM/ABANDON 端到端：`Execute` 预检+消费授权并入队、worker 预检+Order CAS+签 token 调 AfterSales `ApplyCommand`（TCC/legacy 无 task 时 Order-only + `AFTERSALES_APPLY SKIPPED`）、成功/UNKNOWN/Retry/lease/负例可验证 |
| done_when | Execute/Retry/worker 测试（含 W1/W2/W3/W4、D6 shipped re-arm、abandon shipped 拒绝）通过；`-race`、build、lint 0；独立代码 B；AC 不升级 |
| scope | `migrations/order/0026`（commands 表/action branch）；proto Execute/Retry+gen；`order/refund_ops_command.go`、rpc/service/ports、cmd/order 注入/worker；测试 |
| non-goals | S4 CLI/release 外部 tx；S5 全量负例/证据；不改 admission/commitment/permit 自动路径；不升级 AC |
| verification | `go test -race ./internal/services/order -run 'TestRefundOps'`；`go build ./...`；`make lint-new BASE_SHA=a1bd03a`；S3b-2 ApplyCommand 回归 |
| deadline | 2026-12-15 |
| blockers | 无 |
| follow_ups | S4 CLI/release；S5 e2e/负例；Payment 预检比“成功/SETTLED”更严（fail-closed，需人类确认是否接受）；真实跨进程 E2E 未做；0015/0026 为 in-flight，发布前确认无持久环境已应用 |
| decisions | 2026-12-09 人类接受 ADR-0015 §12 errata：TCC/legacy Order-only + SKIPPED；ordinary abandon admission-only；Retry 用 AFTERSALES_APPLY_RETRY；target 交叉校验；Execute 预检；aftersales:9009 |

## 执行模型

- `Execute`：auth FOR UPDATE；仅 REARM/ABANDON、APPROVED/SECOND_APPROVED、未过期/未 used；used_at CAS→EXECUTING + action ENQUEUE + command PENDING（同 tx）。
- Execute：target（admission order/group、app/batch）交叉校验 + Payment/Ship/AfterSales 预检，不安全 CONFLICT 零写入；tx 内重验 expiry。
- worker：SKIP LOCKED + 30s lease；重做预检与 target 复核；Order CAS（REARM admission PENDING_REMOTE + TCC batch MANUAL_HOLD→ADMITTING；ABANDON app PENDING→FAILED_PERMANENT 或 ordinary admission-only、batch 保持 MANUAL_HOLD）；action ORDER_APPLY OK；TCC/legacy 无 task 时 `AFTERSALES_APPLY SKIPPED`，否则签 token 调 ApplyCommand；成功 `AFTERSALES_APPLY OK`（Retry 后为 `AFTERSALES_APPLY_RETRY OK`）+ EXECUTED + DONE；永久失败 UNKNOWN/FAILED + 告警；可重试 PENDING+backoff。
- W2：ORDER_APPLY 已 OK 时重取不重做 Order CAS，只补 AfterSales。
- D6：re-arm 允许 SHIPPED/RECEIVED（后续按 POST 收敛）；abandon 拒绝。

## 已知限制

- 测试用伪 AfterSales/Payment/Fulfillment + 真实 MySQL；未做跨进程 E2E。
- Payment 预检对任何残留 refund fact 都 fail-closed（比 ADR 的“成功/SETTLED”更严），需人类/ops 确认是否接受。
- `0015`/`0026` 为 in-flight 迁移；发布前确认无持久环境已应用，否则新增 ALTER。
- follow-up：legacy `pay:`/NULL-batch app 的 target 读取（当前 S20 队列外，需 `sql.NullString` + source 分类）；TCC/legacy 非空 after_sale_no 对称拒绝；B6 读侧 helper；deploy 注入 `REFUND_OPS_SECRET`；S4 CLI/release、S5 全量负例/E2E。
