# PAY-AC61-ENTRY-01 plan（AC-61 人工重放入口，R3）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC61-ENTRY-01` |
| 级别 | 契约 + 实现（新增 proto RPC + Admin 路由；状态写回） |
| 风险层 | R3 高风险（资金结算状态 + 权限 + 跨服务；人工重放） |
| Spec | SPEC-0002 AC-61 第 2 条（按 `payment_no` 的人工重放入口） |
| ADR | [ADR-0032](../../adr/0032-settlement-manual-replay.md) Proposed（人类批准后 Accepted） |
| base | `8e082a4` |
| deadline | 2026-12-31 |
| human_decision | 2026-12-12 人类批准进入本片（R3 高风险；A-Preflight 必做，代码 B 人类抽查） |
| outcome | 运营/管理员可按 `payment_no` 对 `FAILED_PERMANENT` settlement task 发起一次受控重放；服务端 CAS 校验状态/版本、记录 operator/ticket/reason 审计；不自动重试、不改订单 PAID/退款 |

## done_when

1. proto：Payment `ReplaySettlementTask`（`payment_no/expected_version/operator/reason/ticket`）与只读 `GetSettlementTask`；生成物/OpenAPI/TS 同步；只由 Admin BFF 调用。
2. Payment：只允许 `FAILED_PERMANENT → PENDING`，`payment_no+state+version` CAS；成功清 lease、`attempts=0`、`last_error=manual_replay ...`、version+1；PENDING/PROCESSING/DONE/版本不符 → 409；缺失/空字段 → 400；不存在 → 404；重复 replay → 409。
3. Worker 安全：claim 携带 version/lease；worker finish/release 用 `payment_no+PROCESSING+lease_owner+version` CAS；Callback 的 finish 只用 `state IN (PENDING,PROCESSING)` 条件（不要求 lease），不覆盖 FAILED/DONE；重置只重新给现有 10 次预算。
4. Admin BFF：`GET /admin/payments/settlement-tasks/:paymentNo`（只读 state/version/attempts/last_error）与 `POST .../replay`；operator 由 Admin session 派生；replay body 只收 `expected_version/reason/ticket`；`RequireRole(admin)+requireActiveStrict`；用户路径不可达。
5. 测试：Payment 状态矩阵（FAILED→PENDING、PENDING/PROCESSING/DONE 拒绝、版本冲突、重复 replay、worker CAS、stale worker）、Callback finish 不覆盖 FAILED、worker 关闭、reason/ticket 边界、Admin GET/replay（operator 派生/400/404/409/非 Admin 中间件）、OpenAPI route check、`-race`；A-Preflight 底稿。
6. `docs/ops.md` 明确入口/权限/审计/不自动退款/worker 开关前置；AC-61 仍 `有引用`（capture-time 文案等残余另列）。

## Scope / 非目标

- 做：上述 1–6；ADR-0032；Payment RPC + Admin route + worker CAS。
- 不做：其他 AC-61 触发（permit conflict/reservation release）的独立入口；**TCC settlement replay（`dtm_gid != ''` 一律 409，另立）**；迁移 0014 标记的 `legacy-unknown` 历史失败任务；Admin UI 按钮（API+runbook）；新表/其他迁移（0014 除外）；自动重试/自动退款；`cmd/refund-ops` 改造。
- 残余（记录）：capture-time 用户文案、permit conflict/reservation release 入口、**退款任务永久失败（refund_id/after_sale_no/batch_id）**、REVIEW_REQUIRED abandoned 双计、AfterSales task 日切、非生效 `FAILED`；这些不并入本片，AC-61 保持 `有引用`。

## baseline_impact / stop_conditions / AC→check

- baseline：AC-43/AC-47 的 settlement 状态机不变（只加人工复位）；AC-61 第一片 gauge/文案不变；`payment_intents`/`refunds`/Order 状态零写。
- AC→check：Payment replay 状态矩阵 → `internal/services/payment/settlement_replay_test.go`；worker CAS → `settlement_task_integration_test.go`；Admin operator/错误 → `admin/settlement_replay_handlers_test.go`; route → OpenAPI tests；审计 → 结构化日志断言。
- stop：需要新状态/新表/新权限模型；或 TCC replay 需要新 gid；或 worker CAS 无法在不改自动路径的情况下安全实现 → 回 ADR/人类。
- A-Preflight（必做）：public 入口（非 admin/缺字段/非 FAILED）、核心不变量反向变异（PENDING/DONE 不得复位）、授权三角（admin/operator/worker）。

## blockers

- ADR-0032 人类批准；契约 B 通过。
- 测试需 `TEST_MYSQL_DSN`；worker 默认关闭，replay 后需 operator 确认开启。
- 迁移 0014 标记历史 FAILED_PERMANENT 空 gid 行；这些任务不自动 replay。
