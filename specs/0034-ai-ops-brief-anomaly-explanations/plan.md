# Implementation Plan: AI Ops Brief 的取消与退款异常解释

**Branch**: `0034-ai-ops-brief-anomaly-explanations` | **Date**: 2026-12-29 | **Spec**: [spec.md](./spec.md)
**ADR**: 无新增；沿用 [ADR-0023](../../docs/adr/0023-ai-ops-brief.md)（确定性、只读、失败隔离）

## Summary

在既有 admin-only、确定性的 `OpsBrief` 中补充取消与售后/退款的可观察解释：沿用 `summary` 与 `exception_links`，不新增响应字段、RPC、事件或持久化。触发为窗口内出现取消订单或售后活动（不设阈值）：取消数量进入订单摘要并追加 `/admin/orders?status=CANCELLED`；售后活动进入售后摘要（总笔数、已退款笔数、退款金额）并追加通用及按非零 `REQUESTED/APPROVED/REFUNDED` 状态的 `/admin/aftersales?...` 链接。admin-web 订单/售后列表在打开时读取 `status` 查询参数以支持预筛选。所有数字仍来自同一窗口的既有聚合；AI 不生成数字、不进入写链路。

## Technical Context

**Language/Version**: Go 1.27.5（仓库 toolchain）；Vue 3 + TypeScript 5.9；pnpm 12.16.x。
**Primary Dependencies**: `internal/services/ai` 的现有 `orderClient` / `afterSalesClient` / `inventoryClient` 聚合接口、`apperr`、现有 Redis latest；admin-web 现有 `vue-router`、`@tanstack/vue-query`、`@mall/api`。不新增依赖。
**Storage**: 不新增表/列/持久化 key。仅复用现有 `ai:ops:latest` JSON 存储；不执行迁移。
**Testing**: Go 单元/表驱动测试（fake clients，无需 MySQL/NATS/Redis）；admin-web Vitest + `@vue/test-utils`（mock 路由和 API）；`pnpm --filter @mall/admin-web build` 做类型/构建检查。真实浏览器 quickstart 为可选人工验证。
**Target Platform**: Linux 服务 + admin-web 浏览器；管理员只读视图。
**Project Type**: 多服务 Go 后端（gRPC/BFF）+ Vue admin SPA。
**Performance Goals**: 不增加下游聚合调用（仍是同一窗口的 3 个现有聚合）；新增仅为常量级字符串/链接格式化，不改变 OpsBrief 的延迟级别。
**Constraints**: 数字确定性；admin-only；只读；不新增 proto/OpenAPI/schema/事件；不改 scheduler/webhook/feedback；不增加阈值配置；既有低库存链接按 AC-AIO-13 保持原样；后台链接必须带 `/admin` 前缀才能到达 admin SPA。
**Scale/Scope**: 管理员按需生成/读取 OpsBrief；窗口仍为默认 1 天、最长 30 天；改动集中在一个 AI 服务文件和两个 admin 列表视图。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Spec 是行为契约**：SPEC-0034 为 approved change packet（human 2026-12-29）；canonical 是 SPEC-0010；Change delta 已列出 MODIFIED §3.1、ADDED AC-AIO-09..13 与 admin-web 支持切片。未在实现中新增 spec 外行为。
- **人类决定与审查**：作者不写 AC 状态/Release；Implement 前完成 analyze；普通风险走正常 code review，不新增独立审查 gate。人类在 handoff 后决定合入/Release。
- **状态所有权**：订单、售后、库存聚合仍由各 domain 拥有；AI 只读同一窗口并格式化；admin-web 只读现有列表 API；无新写入、事件、审批或权限。
- **接口/数据版本化**：不改 `OpsBriefReply` / BFF API / proto / OpenAPI / schema；只使用既有字段。不新增 ADR（确定性格式化属于既有 ADR-0023 边界）。
- **工程不变量**：C1–C5 不受影响；不新增资金/库存/权限/跨服务写路径；AI 失败仍只在自身请求返回既有错误，不影响主链路。
- **测试真实性**：新增行为有 Go + 前端测试；本轮为普通风险，按 spec-guide 不强制 high-risk 的 red seam/两次真实 E2E；仍对关键触发表逐项断言，不用仅 `err != nil` 或未命中的检查代替。
- **范围**：仅改 AI OpsBrief、admin 列表查询初始化和相应测试/文档；不做无关重构、目录整理或扩 ignore。

## Project Structure

### Documentation (this feature)

```text
specs/0034-ai-ops-brief-anomaly-explanations/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/ops-brief-exceptions.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md                  # /speckit-tasks (not created by this command)
```

### Source Code (repository root)

```text
internal/services/ai/ops_brief.go                  # deterministic summary + exception_links rendering
internal/services/ai/ops_brief_test.go             # trigger/format/failure/latest_read tests
frontend/apps/admin-web/src/views/orders/OrdersView.vue
frontend/apps/admin-web/src/views/aftersales/AfterSalesView.vue
frontend/apps/admin-web/src/__tests__/adminListStatusQuery.spec.ts
docs/ai-hardening-review.md                        # remaining-item status after implementation
docs/ai-roadmap.md                                 # Phase 9 current status after implementation
specs/0010-ai-ops-brief/spec.md                    # Release-time canonical merge: AC-AIO-09..13 / §3.1
specs/README.md                                    # Release-time change record/index entry
```

**Structure Decision**: 保持现有 Go 包和 Vue 视图布局，不新增目录或依赖。`AiQualityView.vue` 无需修改——它已经渲染 `summary` 和 `exception_links`；只修改 admin 订单/售后列表的初始查询参数处理。

## Design

### 1. OpsBrief 确定性格式化

- 继续从同一窗口读取现有 `OrderStats`、`AfterSaleStats`、`ListLowStock`；不新增调用、不调整 `days` 语义。
- 将 summary 拼接与 links 生成提取为可单测的纯逻辑（具体函数名由实现决定），但保持 `OpsBrief` 的外部行为不变。
- 摘要规则（保留原中文句子结构与小数字格式）：
  1. 两类都未触发：与基线完全一致；不出现“取消”“已退款”这类新片段。
  2. `CancelledOrders > 0` 时，在订单段加入取消数量（如 `订单 N（已支付 P，取消 C，GMV X 元）`）。
  3. `AfterSaleStats.Total > 0` 时，在售后段加入已退款笔数（如 `售后 A（已退款 R 笔，退款 X 元）`）；始终保留售后总笔数与退款金额。
  4. 两个条件可同时成立；不得在条件未成立时输出对应片段。
- `exception_links` 顺序：现有低库存 links → 取消 link（若触发）→ `/admin/aftersales` → 非零状态的 `REQUESTED`、`APPROVED`、`REFUNDED` links；新增 admin links 不重复。既有低库存 links 保持原样，可能因同一 SKU 多仓而重复（AC-AIO-13）。
- 路径必须带 admin 基路径：`/admin/orders?status=CANCELLED`、`/admin/aftersales?...`。不修改既有 `/inventory?sku_id=...`。
- `LatestOpsBrief` 不修改：新生成并由既有 scheduler 保存的 brief 自然包含新 summary/links；读取旧 JSON 时不重算、不推断“没有异常”。

### 2. Admin 列表查询初始化

- `OrdersView.vue` 与 `AfterSalesView.vue` 使用 `useRoute()` 在初始化时读取 `route.query.status`；仅接受字符串，缺省为空（全部）。
- 保持现有 `status` 下拉、`useQuery` key、API 参数与分页行为；查询初始值会被现有列表请求带上。
- 不改变 `AiQualityView.vue` 的链接渲染；前台 `exception_links` 的 href 直接指向已带 `/admin` 前缀的目标。
- 不增加新的路由或 BFF API；admin BFF 已有 `status` 过滤。

### 3. Tests

- **Go 表驱动**：分别覆盖无活动、仅取消、仅售后（无退款）、售后（有退款）、两类同时、售后存在其他状态（`Total>0` 但 REQUESTED/APPROVED/REFUNDED 均 0）；断言 summary 中新增字段/缺失条件、完整 links 顺序与内容，并核对数字来自不同统计值（非硬编码常量）。
- **Go 失败语义**：使用嵌入 `fakeOrders` / `fakeAfterSales` 的包装注入 `GetOrderStats` / `GetAfterSaleStats` 错误，断言 `Unavailable`，不返回编造的 summary/links。
- **Go latest**：用嵌入 `redis.UniversalClient` 的 fake cache 覆盖有效 JSON、`redis.Nil`、损坏 JSON，断言 `LatestOpsBrief` 读取/既有 NotFound/Internal 语义与保存内容一致。
- **admin-web**：新增 `adminListStatusQuery.spec.ts`，使用 Vue Test Utils + mock `adminApi`/`useRoute`；分别以 `status=CANCELLED` 和 `status=REFUNDED` 挂载订单/售后视图，断言初始列表请求携带对应 `status`；再覆盖无 query/非字符串时不传 status。
- 运行 `go test ./internal/services/ai -run 'TestOpsBrief|TestLatestOpsBrief' -count=1`、`go vet ./internal/services/ai`、`cd frontend && pnpm --filter @mall/admin-web test && pnpm --filter @mall/admin-web build`、`git diff --check`。
- 真实浏览器路径按 [quickstart.md](./quickstart.md) 在可用环境验证；若未运行，在交接证据的 residual 中明确列出，不声称已验证。

### 4. Documentation and Release

- 实现/审查完成后更新 `docs/ai-hardening-review.md` 的 Ops brief 行与 Remaining #4，以及 `docs/ai-roadmap.md` Phase 9 当前切片状态（只写实际完成；不把 AC 状态提前写成已验证）。
- Release 时按 ADR-0046/0047 把 SPEC-0034 合入 SPEC-0010：更新 §3.1 行为并把 AC-AIO-09..13、INV 归属加入 canonical；旧 AC-AIO-01 不 replaced（其 summary/links 语义仍成立）；更新 `specs/README.md` change record/index 与 Change delta 结果。
- 无新 ADR；若后续要求模型叙事或新聚合数据源，需另立 ADR，不在本 plan 内。

### 5. Compatibility / rollback / residual

- 旧客户端继续读取相同响应结构；旧 latest JSON 仍可读取。回滚只需移除新 summary 片段、links 和 admin 查询初始化；无数据迁移、无状态回滚。
- 既有低库存链接 `/inventory?sku_id=...` 缺少 admin 前缀，是本次前的既有问题；按 AC-AIO-13 不修改，列入 residual/follow-up，不在本 change 顺手扩 scope。

## Complexity Tracking

无 Constitution Check 违规；无需填写 violation 表。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：遵循 ADR-0023 的确定性/只读/失败隔离；INV-AIO-EX-01（同一窗口聚合数字，无模型数字）与 INV-AIO-02（只读，无新写入/权限）见 [spec.md](./spec.md)。无新 ADR。
- **状态所有权 / 异常恢复**：订单/售后/库存聚合仍由各 domain owner 写入；AI 不写业务状态；aggregate 失败仍 Unavailable 且不写 latest；无幂等/重试/并发路径变化。
- **测试**：Go 表驱动 + admin-view 查询参数测试；不适用高风险 red seam/E2E 的原因已写明；不得用未命中的 oracle 或仅 `err != nil` 代替新行为断言。
- **范围**：见 Project Structure；不修改 proto、OpenAPI、数据库、scheduler/webhook/feedback，不修既有低库存链接前缀。
