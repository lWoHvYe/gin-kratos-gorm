# OPS-TOOL-S3B plan（R3 code；S3b-2 AfterSales ApplyCommand）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-S3B` |
| 级别 / 风险层 / 阶段 | 实现 / R3（资金/状态机/跨服务/权限）/ 代码 |
| base | `944e3e0` |
| Spec/ADR | ADR-0015 v0.5.1 §11；SPEC-0002 AC-62/69/71 |
| outcome | AfterSales 提供 `ApplyCommand`：校验 Order 签署的短时 token（HMAC、constant-time、过期/轮换/fail-closed），按 `(op_id,APPLY)` 幂等执行 task REARM/ABANDON（仅 PENDING/PROCESSING、lease 空闲/过期）；不读写 admission/commitment |
| done_when | token/状态/lease/幂等/负例测试通过；`-race`、build、lint 0；独立代码 B；AC 不升级 |
| scope | `api/proto/mall/v1/refund_ops.proto` + gen；`migrations/aftersales/0015`（branch 加 APPLY）；`internal/platform/refundops`；`aftersales/{service,refund_ops_commands,apply tests}`；`cmd/aftersales` secret wiring |
| non-goals | Order 侧 Execute/enqueue/worker（S3b-1）；CLI/release（S4）；不改 admission/commitment/permit；不升级 AC |
| verification | `go test ./internal/platform/refundops`；`go test ./internal/services/aftersales -run TestApplyCommand`；`go build ./...`；`make lint-new BASE_SHA=944e3e0` |
| deadline | 2026-12-15 |
| blockers | 无 |
| follow_ups | S3b-1 Order command/worker；token 缺 `operator_id`（ADR 未要求） |

## 已知限制

- 只有 AfterSales 半段；Order 尚未签发 token/执行 command，因此 AC-62/69/71 仍 `有引用`。
- 0015 为 in-flight 迁移（未发布），按 ADR §11.5 直接改；发布前需确认无持久环境已应用，否则新增 ALTER。
- 旧 S3a `Prepare/Commit` 已删除（ADR §11.1 取代 DTM 分支）；0015 branch CHECK 仅 `APPLY`，只保留只读 `Precheck`。
