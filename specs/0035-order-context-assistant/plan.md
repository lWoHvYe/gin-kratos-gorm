# Implementation Plan: 客户订单与售后上下文助手

**Branch**: `0035-order-context-assistant` | **Date**: 2026-12-29 | **Spec**: [spec.md](./spec.md)

**Note**: Spec 已获 human 2026-12-29 批准（1.0.0）；实现已随 Release `AI-CONTEXT-ASSIST-01-R1`（2026-12-30，human 按当前证据批准）交付 canonical。真实模型 live 结果仍未运行，作为 known limitation/follow-up 保留。

## Summary

在客户订单详情页和售后详情页增加页面级“问 AI”入口，把当前订单/售后记录作为一次 Chat 请求的可选上下文。后端通过 additive 的 `AIChatContext` 字段接收引用，在 AI 服务中用现有订单/售后只读客户端验证归属并生成安全快照，注入本次模型输入但不写入会话历史；模型继续走现有 ADK/Tool/Turn/Action/偏好/失败隔离链路。失败时 fail-closed，不静默退回通用助手。前端为每个 context episode 隔离会话，显示/移除活动上下文，并使用页面数据生成已有页面链接；不新增业务写入、工具、RPC 或长期状态。

## Technical Context

**Language/Version**: Go 1.27（仓库 `go.mod`）；TypeScript + Vue 3 + Nuxt 3.21.11（storefront）；protobuf/gRPC；YAML eval 工具。

**Primary Dependencies**: Eino ADK、gin BFF、现有 `OrderService.GetOrder` / `AfterSalesService.GetAfterSale` 客户端、Pinia、现有 `cmd/ai-eval`。

**Storage**: 无新增存储。沿用现有 Redis session/turn/preferences；上下文及其快照不持久化；订单/售后读取只读。

**Testing**: Go unit/service/gateway tests（含 fake clients、fake agent、BFF fake stream）；Vitest 纯逻辑测试；Playwright route-stub SSE 测试；真实模型 live eval `cmd/ai-eval -cases deploy/eval/context-cases.yaml`。

**Target Platform**: Linux 后端服务 + 移动端 storefront（customer only）。

**Project Type**: Go 多服务 monorepo + Nuxt storefront。

**Performance Goals**: 不新增硬 p95 目标；每次带上下文请求增加一次有界（5s）订单/售后只读读取，并包含在既有 AI 120s stream budget 内；读取失败快速返回，不进入模型。

**Constraints**: 上下文不是身份/授权；不得泄露其他用户记录或存在性；只读、无新 RPC/tool/业务状态；不注入收货 PII/自由文本；旧请求和 admin 行为兼容。

**Scale/Scope**: 2 个客户详情页面、2 种上下文类型（order/after_sale）；不包含 admin、列表/其他页面、长期记忆和主动通知。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Spec 是行为契约**：本 change 以 SPEC-0035 change packet 修改 SPEC-0007/SPEC-0021；无新的 canonical 权威，spec 不写实现步骤；AC 状态均为“未验证”。PASS。
- **II. 人类决定与审查**：Spec/ADR/Release 仍需 human gate；当前仅 author draft。风险分类为普通风险（不改变资金、库存、权限/审批模型、跨服务状态机或迁移；AI 仍只读），但上下文入口涉及跨用户读取边界，必须按安全敏感负例加强测试并走独立 code review。若 reviewer/human 将其视为高风险安全入口，则按高风险流程补实施前预审，不自行豁免。PASS（带审查注意项）。
- **III. 工程不变量**：C4 AI/安全：身份只来自服务端、AI 只读、失败不影响浏览/下单/支付、工具所有权不变；不新增 Mesh/写路径。PASS。
- **IV. 验证与流程**：行为测试、负例、错误分类、既有回归和 live eval 计划已列；实现前还需 tasks/analyze/checklist（按原生流程），真实 live 结果不能由 fake 替代。PASS（实现前待补 tasks/analyze）。
- **V. 提交边界**：本阶段只提交 spec/plan/research/data-model/contracts/quickstart/checklists；不提交 evidence/review；没有代码变更。PASS。
- **无 Constitution violation 需要 Complexity Tracking**；不新增 ADR（沿用 ADR-0001、ADR-0020；若实现出现新工具/RPC/持久化再停止回 ADR）。

## Project Structure

### Documentation (this feature)

```text
specs/0035-order-context-assistant/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/ai-chat-context.md
└── checklists/requirements.md
```

`tasks.md` 由后续 `/speckit-tasks` 生成；本阶段不创建。

### Source Code (repository root)

```text
api/proto/mall/v1/mall.proto                 # additive AIChatContext + AIChatRequest.context
api/gen/mall/v1/                             # 由 make proto 生成，不手改
internal/services/ai/
├── chat_context.go                          # 新：kind/ref 校验、所有权读取、安全快照、错误分类
├── service.go                               # Chat 注入上下文（模型前，不写 session）
├── service_test.go / 新 context tests        # fake agent + fake order/after-sale clients
internal/services/gateway/
├── ai_handlers.go                           # 解析/校验/转发 context；user_id 仍来自 token
└── ai_handlers_test.go                      # BFF 合同/负例
docs/openapi/gateway.yaml                    # 公开 Chat 请求 schema
frontend/packages/api/src/generated/         # 由 pnpm generate:api 生成
frontend/apps/storefront-web/
├── stores/aiAssistant.ts                    # 可用状态/open/context/links/episode 会话
├── components/AiAssistant.vue               # 上下文显示/移除、请求体、SSE 呈现
├── pages/orders/[orderNo].vue               # 页面级“问 AI”与上下文入口
├── pages/after-sales/[no].vue               # 页面级“问 AI”与上下文入口
├── utils/ai-context.ts (+ test)             # payload/session/链接等纯函数
frontend/e2e/storefront-ai-context.spec.ts   # Playwright route-stub 验证
cmd/ai-eval/main.go (+ test)                 # 支持 context_kind、发现记录、context 请求
deploy/eval/context-cases.yaml               # live 上下文正例
docs/ai-design.md                            # 设计文档补充（如需要）
```

**Structure Decision**: 后端只改 AI 服务与 gateway 的现有 Chat 边界及 proto/OpenAPI；不改 Order/AfterSales 服务、工具 allowlist、admin BFF、Redis/数据库。前端复用现有全局 `AiAssistant.vue`，新增 Pinia store 作为页面入口与上下文 episode 的单一状态源；页面只负责提供当前记录与确定性链接。评测复用现有 `cmd/ai-eval`，不新建独立服务。

## Implementation Outline（设计边界，不是 tasks 列表）

1. **契约**：给 `AIChatRequest` 增加字段 5 `AIChatContext`；BFF 请求增加可选 `context`（kind/ref），校验形状后转发；OpenAPI 声明嵌套字段；运行 `make proto` / `make proto-guard` / 前端 API 生成。
2. **AI 管道**：新增 `chat_context.go`，在请求身份绑定后、模型输入构造前执行：
   - `kind`/`ref` 防御性校验；
   - 订单用 `GetOrder`（request user_id），售后用 `GetAfterSale` + 返回 `user_id` 校验；5s read budget；
   - 格式化安全快照（字段见 data-model；不含 PII/自由文本）；
   - 注入本次 `turns` 的 system message，绝不追加到 session；admin 携带 context 时忽略且不读取客户记录；无 context 不触发；
   - 错误映射（Invalid/NotFound/Unavailable）且不调用模型；不改变 Turn/Action/偏好/预算/熔断顺序。
3. **Storefront**：Pinia store 管理 `available/open/context/links/sessionId`；`AiAssistant.vue` 从 store 读取，活动上下文可见、可移除；页面“问 AI”设置记录；通用悬浮入口清空 context；变更/移除/离开时 abort 在途请求、清空消息、生成新会话；请求体在 context 激活时带 `context`；页面数据决定已有页面链接，不由模型生成 URL。
4. **评测**：`cmd/ai-eval` 支持可选 `context_kind`，从登录用户列表 API 发现一笔 owned order/after-sale（缺失 fail-fast），把 context 放入请求，并支持对当前记录字段的变量断言；新增 `deploy/eval/context-cases.yaml`。负例（越权/不存在/非法/依赖失败）留在 Go 测试。
5. **验证与文档**：Go/Vitest/Playwright、`make proto-guard`、`git diff --check`；更新 `docs/ai-design.md` / OpenAPI 生成物（如实现需要）；不更新 Release/canonical 索引，直到 human Release。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：沿用 [ADR-0001](../../docs/adr/0001-internal-trust.md)（BFF 信任与身份）和 [ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md)（AI Chat 入口/失败隔离）。本 spec 定义 `INV-AIC-CTX-01..04`：上下文永不授权、只读/失败隔离、回答以权威数据为依据、不静默继承/跨用户复用。不新增 ADR；新增工具/RPC/持久化必须停下回 ADR。
- **状态所有权 / 异常恢复**：订单/售后仍由各自服务唯一拥有；session/turn/preferences/工具权限仍归 ai-chat/ai-tools；上下文与快照不持久化。上下文读取失败 fail-closed，不写历史/动作/业务状态；AI 失败不阻断页面。回滚为移除新增 UI/字段/快照注入，无迁移/清理。
- **测试**：行为变更必须有测试；本 change 需要 Go fake clients/agent 负例（错误分类、0 模型调用、0 session/业务副作用）、Gate/OpenAPI 兼容、Vitest 纯逻辑、Playwright route-stub UI 和真实模型 live eval。现有 Turn/Action/Tool/偏好/session 回归必须通过；若实现触及高风险边界，按 [high-risk-review.md](../../docs/guides/high-risk-review.md) 补预审/代码审查，不用 unit 代替真实 seam。
- **范围**：只实现 customer order/after-sale detail 两个页面与现有 Chat 的可选上下文；不重构其他 AI 页面、不加 Admin Case Copilot、不改工具 allowlist、不做长期记忆/主动通知/多模态。
- **任务生成前注意**：本 plan 的 source/测试路径是设计边界，后续 `/speckit-tasks` 需映射 AC-AIC-15..22；真实模型 live 运行必须作为独立未完成项保留，不能用 fake gateway/route-stub 替代。

## Complexity Tracking

无 Constitution violation；本次不新增项目、服务、存储或权限模型。常规复杂度是新增一条请求级上下文解析路径和前端 episode 状态，均在同一 change 内收口。
