---
description: "Task list for SPEC-0034 AI Ops Brief cancellation/refund explanations"
---

# Tasks: AI Ops Brief 的取消与退款异常解释

**Input**: Design documents from `specs/0034-ai-ops-brief-anomaly-explanations/`
**Prerequisites**: [spec.md](./spec.md) approved 1.0.0 (human 2026-12-29), [plan.md](./plan.md), [research.md](./research.md), [data-model.md](./data-model.md), [contracts/ops-brief-exceptions.md](./contracts/ops-brief-exceptions.md)
**Tests**: 行为变更必须有测试；本 change 为普通风险（admin-only 只读格式化 + admin 列表查询），不套用 high-risk 的 red seam/两次真实 E2E；测试仍需对触发条件、数字来源、失败语义做真实断言。
**Format**: `- [ ] [TaskID] [P?] [Story?] Description with file path（AC / depends / exit）`

## Phase 1: Setup

**Goal**: 记录基线并确认只使用现有测试工具；不改产品代码。  
**Independent test**: 基线命令的当前结果已记录，能区分既有行为与待新增行为。

- [X] T001 [P] 运行基线检查并保存到 `.tmp/review/AI-OPS-EXPLAIN-01/BASELINE.log`：`go test ./internal/services/ai -run 'TestOpsBrief' -count=1`、`cd frontend && pnpm --filter @mall/admin-web test`；不新增依赖、不改生产文件（exit: 两项命令实际结果已记录）。

---

## Phase 2: User Story 1 - 管理员能识别并追查取消/退款异常 (Priority: P1) 🎯 MVP

**Goal**: 有取消/售后活动的窗口在 OpsBrief 的 summary 中得到可读数量解释，并在 exception_links 中得到可用的 admin 预筛选下钻。  
**Independent Test**: 分别请求含取消/售后/两者都有的窗口，核对 summary 数字与链接；点击/挂载 admin 列表验证 `status` 查询被应用。

### Tests for User Story 1

- [X] T002 [P] [US1] 在 `internal/services/ai/ops_brief_test.go` 增加表驱动测试：无活动、仅取消、仅售后（无退款）、售后（有退款）、两类同时、售后只有其他状态；用 `data-model.md` 的现有输入字段 `OrderStats.CancelledOrders` 与 `AfterSaleStats.Total/Requested/Approved/Refunded/RefundedCent` 的不同取值，断言 summary 中触发/缺失片段和 exception_links 的固定顺序/完整路径（AC-AIO-09..12；exit: 实现前新增断言先失败，失败原因是缺少新输出）。
- [X] T003 [P] [US1] 新增 `frontend/apps/admin-web/src/__tests__/adminListStatusQuery.spec.ts`，mock `@mall/api` 与 `useRoute`，分别挂载订单/售后视图并断言初始列表请求带 `CANCELLED` / `REFUNDED`，且无 query/非字符串时不传 status（AC-AIO-10/12；exit: 视图未改时测试先失败）。

### Implementation for User Story 1

- [X] T004 [US1] 在 `internal/services/ai/ops_brief.go` 实现确定性的 summary 片段和 exception_links 映射：沿用现有 stats、不新增调用；读取 `data-model.md` 的 `OrderStats.CancelledOrders` 与 `AfterSaleStats.Total/Requested/Approved/Refunded/RefundedCent`；取消/售后条件触发；路径为 `/admin/orders?status=CANCELLED`、`/admin/aftersales` 及非零 `REQUESTED`/`APPROVED`/`REFUNDED` 预筛选路径；不发新 RPC、不改响应字段（AC-AIO-09..12；INV-AIO-EX-01；depends: T002；exit: T002 通过且原有 OpsBrief 断言按新行为更新后通过）。
- [X] T005 [P] [US1] 修改 `frontend/apps/admin-web/src/views/orders/OrdersView.vue`：初始化时读取 `route.query.status` 字符串并作为现有 `status` ref；保留现有筛选项、分页、API 参数和路由（AC-AIO-10；depends: T003；exit: 订单视图测试通过）。
- [X] T006 [P] [US1] 修改 `frontend/apps/admin-web/src/views/aftersales/AfterSalesView.vue`：初始化时读取 `route.query.status` 字符串并作为现有 `status` ref；保留现有状态选项、变更/分页/API 语义（AC-AIO-12；depends: T003；exit: 售后视图测试通过）。
- [X] T007 [US1] 运行并修正 `go test ./internal/services/ai -run 'TestOpsBrief|TestLatestOpsBrief' -count=1`、`cd frontend && pnpm --filter @mall/admin-web test`；记录真实结果到 `.tmp/review/AI-OPS-EXPLAIN-01/US1-CHECKS.log`（AC-AIO-09..12；depends: T004,T005,T006；exit: 目标测试通过，SKIP/NOT RUN 不计 PASS）。

**Checkpoint**: US1 可独立验证；两类活动都能在简报中看到，链接可到达预筛选列表。

---

## Phase 3: User Story 2 - 简报保持只读、确定性和既有失败语义 (Priority: P2)

**Goal**: 证明新增内容没有引入伪造数字、新写入或破坏失败/latest 读取语义。  
**Independent Test**: 注入 stats 失败，读取有效/缺失/损坏 latest JSON，并检查差异中没有新写入或事件。

- [X] T008 [P] [US2] 在 `internal/services/ai/ops_brief_test.go` 增加：用包装 stub 注入 OrderStats/AfterSaleStats 错误，断言 `apperr.Unavailable` 且无部分 summary；用嵌入 `redis.UniversalClient` 的 fake cache 覆盖 latest 有效 JSON、`redis.Nil`、损坏 JSON，断言既有 NotFound/Internal/读取结果（AC-AIO-13；INV-AIO-02；exit: 失败/latest 断言可从当前实现复现风险并最终通过）。
- [X] T009 [US2] 检查/调整 `internal/services/ai/ops_brief.go`：新增格式化不得改变三个聚合的调用条件、窗口、错误包装、latest 存储；不得新增写入、事件、key、scheduler/webhook/feedback 代码（AC-AIO-13；INV-AIO-02；depends: T008；exit: 失败/latest 测试通过，diff 无新增写路径）。
- [X] T010 [US2] 运行 `go test ./internal/services/ai -run 'TestOpsBrief|TestLatestOpsBrief' -count=1` 与 `go vet ./internal/services/ai`；记录到 `.tmp/review/AI-OPS-EXPLAIN-01/US2-CHECKS.log`（AC-AIO-13；depends: T009；exit: 两命令实际 PASS/无错误）。

---

## Phase 4: Polish & Cross-Cutting Concerns

**Goal**: 文档和 AC 检查引用与实际实现同步；准备作者自查证据，不代替审查者。  
**Independent test**: diff 只包含范围文件；AC 状态仍未验证；检查/残留可复跑。

- [X] T011 [P] 在实现与目标测试通过后更新 `docs/ai-hardening-review.md` 的 Ops brief 行和 Remaining #4、`docs/ai-roadmap.md` Phase 9 当前切片：只写实际完成状态，不写 AC 已验证或 Release（evidence: 文件 diff；exit: 文档不再声称该项仍未完成或声称 verified）。
- [X] T012 更新 `specs/0034-ai-ops-brief-anomaly-explanations/spec.md` 的 AC 检查引用为实际测试路径/名称及 `.tmp` 证据位置；**状态保持 `未验证`，审查者/日期保持 `待审查`**（exit: refs 可追踪，作者未写 AC 状态）。
- [X] T013 运行最终检查：`go test ./internal/services/ai -count=1`、`go vet ./internal/services/ai`、`cd frontend && pnpm --filter @mall/admin-web test && pnpm --filter @mall/admin-web build`、`git diff --check`；确认 diff 未触碰 proto/OpenAPI/schema/BFF/scheduler/webhook/feedback；记录命令/退出码/HEAD 与未覆盖项（AC-AIO-09..13；exit: 结果按实际记录，未跑/跳过写原因）。
- [X] T014 在最终 converge 后按 `.tmp/review/AUTHOR-VERIFICATION-PILOT/PR-EVIDENCE-TEMPLATE.md` 写作者交接证据到 `.tmp/review/AI-OPS-EXPLAIN-01/AUTHOR-EVIDENCE.md`：仅本次新增/变更 AC 到实现入口、受影响 INV、最终 HEAD、实际检查、residual；不写审查裁决或 AC 状态（pilot protocol；exit: 证据包含作者自检事实，不声称 verified/PASS）。
- [ ] T015 **仅人类 Release 时**把 SPEC-0034 合入 `specs/0010-ai-ops-brief/spec.md` §3.1/§4（AC-AIO-09..13 与 INV 归属）并把 Change delta 结果标为 merged；同步 `specs/README.md` 索引与 change record；不提前把 `有引用` 改为 `已验证`（canonical merge；depends: 人类批准/Release；exit: canonical 与 change record 一致）。

---

## Dependencies & Execution Order

- T001 → T002/T003（先写行为测试；T002/T003 可并行，不同文件）。
- T002/T003 → T004 → T007；T003 → T005/T006（可并行）→ T007。
- T007 → T008 → T009 → T010 → T013。
- T011 可在 T007/T010 后并行；T012 在测试稳定后；T014 必须在最终 converge 之后；T015 仅在人类 Release 时。
- 若 T004 无法在不改变原 stats 调用/错误语义的情况下完成，必须回 Spec/Plan，不用补丁绕过；若 T002/T003 需要改 spec 才能通过，停并请人类更新契约。

## Parallel opportunities

- T002 与 T003：Go 测试与 admin-web 测试互不依赖。
- T005 与 T006：两个 admin view 文件不同。
- T011 与 T012/T013：文档更新可与最终测试记录并行，但不得提前声称结果。

## Independent Test Criteria

| Story | AC | Independent check |
|---|---|---|
| US1 | AC-AIO-09..12 | `ops_brief_test.go` 的触发表 + `adminListStatusQuery.spec.ts` 的路由参数断言 |
| US2 | AC-AIO-13 | 注入聚合失败、fake-cache latest 读取/损坏 JSON、diff 无新写入/事件 |

## Implementation Strategy

先完成 T001 基线和 T002/T003 失败测试，再做 T004–T006 的实现并跑 T007；然后补 T008–T010 的只读/失败/latest 证据，最后做文档、AC refs、最终检查和作者证据。MVP 是 US1；US2 是交付前必须完成的安全/兼容性证明。**作者不得写 AC 状态或审查裁决；本任务列表不替代 Review/Release。**
