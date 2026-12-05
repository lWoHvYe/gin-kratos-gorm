# RECON-06 plan（R3 契约；Admin 只读对账视图）

| 项 | 值 |
|---|---|
| change_id | `RECON-06` |
| 级别 / 风险层 | 契约 + 实现（R3；新增只读 gRPC RPC 与 Admin BFF 路由） |
| base | `3030b11`（RECON-05 之后） |
| outcome | 人类可通过 admin BFF `GET /api/admin/v1/reconciliation/:date` 聚合查看 Order/Payment 当日 runs 与 diffs；服务端只读，不修复、不写业务表 |
| deadline | 2026-12-15（D-02） |
| blockers | 无；人类 2026-12-05 已批准按“最小契约 + BFF 只读”实现 |
| done_when | ① proto 只加只读 RPC/消息，proto-guard 通过；② Order/Payment `GetReconciliation` 只读且校验 `run_date=YYYY-MM-DD`；③ Admin BFF 聚合两服务、加 `service` 标签、OpenAPI/TS 同步；④ 单测/集成测试 PASS，`go build`/`vet`/`lint-new`/`contract-check` 0；⑤ 复核者独立复跑 |

## 契约 brief（最小面）

```proto
service OrderService { rpc GetReconciliation (ReconciliationRequest) returns (ReconciliationReply); }
service PaymentService { rpc GetReconciliation (ReconciliationRequest) returns (ReconciliationReply); }

message ReconciliationRequest { string run_date = 1; }        // YYYY-MM-DD, required
message ReconciliationRun { string service = 1; string run_date = 2; int64 checked = 3; int64 diffs = 4; }
message ReconciliationDiff {
  string run_date = 1; string equation = 2; string order_no = 3;
  int64 expected_cent = 4; int64 actual_cent = 5; int64 diff_cent = 6;
}
message ReconciliationReply { repeated ReconciliationRun runs = 1; repeated ReconciliationDiff diffs = 2; }
```

- 只读；无状态所有权变化；无迁移；无写路径。
- `run_date` 非法/空 → `INVALID_ARGUMENT`；无数据 → 空 `runs/diffs`（不是 NotFound）。
- Admin BFF 聚合：`{run_date, runs:[{service,...}], diffs:[{service,...}]}`；两服务任一失败 → 透传错误。
- 兼容：纯新增 RPC/消息，旧客户端无影响；`checked/diffs` 语义沿用 RECON-01/02/03（Order 4 等式、Payment 2 等式）。

## 非目标

- 不做 Admin UI 页面（BFF/OpenAPI 为 D-02 要求；UI 另立）。
- 不做差异修复/静默/分页；不做 RECON-07 超时注入。
- 不改现有对账 SQL/口径。

## stop_conditions

- 需要跨库读（Admin 直连 Order/Payment DB）→ 停，必须 RPC。
- 需要新增写/修复入口 → 停，回 ADR。
- 人类未批准契约 → 停（已批准，记录于本 plan）。

## 审阅（2026-12-05，reviewer-recon-06：PASS；1 B 兼作契约+代码 B）

- N1：D-02 剩余改为仅 RECON-07（本提交已改）。
- N2：plan 无独立回滚/AC 表；纯新增只读 RPC，revert 即回滚，风险低。
- N3：已补“无数据 → 空 runs/diffs（200）”用例。
- N4：admin 路由 401/403 由 `router.go` 的共享鉴权组保证；路由级测试未加。
- N5：runs 改为 `ProtoToMap`，零值 `checked/diffs` 显式输出（此前 omitempty 省略）。
- N6：admin 测试已加 equation/order_no 字段断言。
- N7：无分页（ADR 只读聚合可接受）。
- N8：本次刷新 `mall.proto.baseline.json`，新增 RPC/消息进入 proto-guard 保护。
- N9：runs 查询未加 service 过滤；两库单表单写者，安全。

## follow_ups

- Admin UI、分页/导出、告警通知渠道；RECON-07。
