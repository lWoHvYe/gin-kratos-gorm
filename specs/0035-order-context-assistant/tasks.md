# Tasks: 客户订单与售后上下文助手

**Input**: Design documents from `/specs/0035-order-context-assistant/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md), [research.md](./research.md), [data-model.md](./data-model.md), [contracts/ai-chat-context.md](./contracts/ai-chat-context.md), [quickstart.md](./quickstart.md)

**Tests**: 本仓要求行为变更必须有测试/验证任务；下列测试不是可选装饰。先写测试并确认失败，再实现对应行为。

**Organization**: 按用户故事分阶段；共享契约/解析/前端 episode 基础放在 Foundational，随后交付 US1、US2、US3。

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 不同文件、无未完成依赖时才可并行；单作者按依赖和文件冲突决定
- **[Story]**: `[US1]` 订单详情页；`[US2]` 售后详情页；`[US3]` 所有权/生命周期/失败隔离
- 路径均相对仓库根目录；任务描述中的 AC 和 data-model 引用是本任务的验收/约束来源

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: 先固定 additive 协议和公开契约，供后端/前端/评测并行使用。

- [X] T001 在 `api/proto/mall/v1/mall.proto` 增加 `AIChatContext { kind, ref }` 与 `AIChatRequest.context = 5`；运行 `make proto`；不手改 `api/gen`；运行 `make proto-guard`，确认 additive 兼容。字段约束见 `data-model.md` 的 `ChatRecordContext.kind` 与 `ChatRecordContext.ref`，协议见 `contracts/ai-chat-context.md` §2。(AC-AIC-17/18)
- [X] T002 [P] 在 `docs/openapi/gateway.yaml` 为 `POST /api/v1/ai/chat` 增加可选 `context` 对象及嵌套约束；运行 `pnpm --dir frontend generate:api` 更新 `frontend/packages/api/src/generated/gateway.ts`，并保持 `additionalProperties: false`。（AC-AIC-18）

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 任何页面入口之前，后端必须完成上下文协议、所有权校验、安全快照和前端 episode 基础；不允许页面先接线后再补安全。

**⚠️ CRITICAL**: 本阶段未完成前不进入用户故事页面接入。

- [X] T003 [P] 在 `internal/services/gateway/ai_handlers.go` 增加可选 `context` DTO、trim/kind/长度/控制字符校验并转发到 `AIChatRequest`；`user_id` 继续只从访问令牌派生；新增 `internal/services/gateway/ai_handlers_test.go` 覆盖合法/缺省/非法/伪造身份。字段约束见 `data-model.md` `ChatRecordContext.kind`/`ChatRecordContext.ref`。（AC-AIC-17/18/21）
- [X] T004 [P] 先写红测试 `internal/services/ai/chat_context_test.go`：订单/售后读取与归属、非法 kind/ref、记录不存在/非本人、下游不可用、admin 携带 context 被忽略且不读客户记录（admin 自身仍按正常路径）、快照排除 PII/自由文本；断言错误分类、失败时 0 模型调用、无 session/action/业务变更。依据 `data-model.md` `ContextSnapshot`（Order snapshot / AfterSale snapshot）和错误矩阵。（AC-AIC-16/17/19/21）
- [X] T005 实现 `internal/services/ai/chat_context.go`：用现有 `orders.GetOrder`/`afterSales.GetAfterSale` 读取当前用户记录（5s 有界），生成 `data-model.md` `ContextSnapshot` 的安全投影。逐项字段：`ContextSnapshot.order_no`、`.status`、`.pay_cent`、`.paid_cent`、`.refunded_cent`、`.refund_status`、`.refund_state`、`.shipment_status`、`.package_count`、`.warehouse_count`、`.available_actions`、商品 `name`/`quantity`、履约分组及 `ContextSnapshot.group_actions`；售后 `ContextSnapshot.after_sale_no`、`.order_no`、`.type`、`.status`、`.amount_cent`、`.effective_amount_cent`、`.refunded_cent`、`.refund_no`、`.amount_state`、`.restock_state`；明确排除 `ContextSnapshot` 的 `receiver_name`/`receiver_phone`/`receiver_address`/`reason`/`return_tracking_no`/`responsibility_*` 字段。按契约做错误映射；不新增工具/RPC/写路径。（AC-AIC-16/17/19/20/21）
- [X] T006 将上下文接入 `internal/services/ai/service.go` 的 `Chat`：在身份绑定后、模型输入前解析；admin 携带 context 时忽略且不读客户记录、不改变 admin agent；将安全快照作为本次 system message 前置，绝不追加到 session；无 context/旧客户端路径保持。新增 `internal/services/ai/service_context_test.go` 用 fake agent 捕获 message，覆盖有效订单/售后、admin 忽略、无 context、失败不调用模型、失败不 append 历史并释放 turn。（AC-AIC-17/18/19/20/21）
- [X] T007 [P] 先写并实现前端纯逻辑测试 `frontend/apps/storefront-web/utils/ai-context.test.ts` 与 `utils/ai-context.ts`：请求体仅在上下文激活时带 context；context/通用 episode 的 session 隔离；标签/页面链接由页面数据确定性生成。状态字段按 `data-model.md` `ConversationEpisode.context`、`.links`、`.sessionId`、`.messages`、`.available` 实现与测试。（AC-AIC-15/16/18）
- [X] T008 实现 `frontend/apps/storefront-web/stores/aiAssistant.ts` 并改造 `components/AiAssistant.vue`：availability/open/context/links/episode；页面入口打开上下文，通用悬浮入口清空上下文；显示活动记录和已有页面入口、可移除；上下文变更/移除中止在途请求并重置消息/会话；发送时在 context episode 中附带 `context`；失败显示通用不可用提示。状态约束见 `data-model.md` `ConversationEpisode`。（AC-AIC-17/18/19/21）

**Checkpoint**: 后端所有权/快照/错误语义和前端 episode 基础完成；此时可独立测试 AI 服务与纯逻辑，但页面入口尚未交付。

## Phase 3: User Story 1 - 订单详情页直接询问当前订单 (Priority: P1) 🎯 MVP

**Goal**: 客户打开自己的订单详情页，点击“问 AI”后无需重输订单号，助手基于当前订单给出状态/下一步/政策/已有入口。

**Independent Test**: 以 demo 用户打开订单详情，点击“问 AI”，用 route-stub SSE 或真实 gateway 验证活动上下文、请求体 `kind: order`、当前订单号、移除后无 context；同时由 T004-T006 的服务测试证明真实所有权和快照行为。

- [X] T009 [US1] 在 `frontend/apps/storefront-web/pages/orders/[orderNo].vue` 增加页面级“问 AI”入口：仅在订单已加载且 AI available 时显示；点击设置当前订单上下文并打开助手；使用 `utils/ai-context.ts` 生成“查看订单/查看售后/可用申请售后”等确定性已有页面链接；页面卸载清理本页上下文。（AC-AIC-15/18/19）
- [X] T010 [US1] 新增 `frontend/e2e/storefront-ai-context.spec.ts` 的订单用例：route-stub `/api/v1/ai/status` 与 `/api/v1/ai/chat` SSE；登录 demo 后从订单进入详情，点击“问 AI”，断言上下文显示、请求 JSON 带当前订单 context、可收到假流式回答；点击移除后下一请求不带 context。不得依赖真实模型。用例/断言引用 AC-AIC-15/18/19。
- [X] T011 [US1] 在 `internal/services/ai/service_context_test.go` 增加订单端到端服务用例：fake order client 返回当前用户订单，fake agent 捕获上下文 system message，断言包含状态/可用动作、不含收货 PII，回答完成后 session 只追加 user/assistant 而不追加上下文快照。（AC-AIC-15/19/20）

**Checkpoint**: 订单详情页上下文助手可独立演示和验证；US2 复用已完成的协议与 episode 基础。

## Phase 4: User Story 2 - 售后详情页询问当前售后进度 (Priority: P1)

**Goal**: 客户在售后详情页直接询问当前售后单的状态、退款/退货进度和下一步；关联订单只经当前用户有权访问的读取路径获取。

**Independent Test**: 打开自己的售后详情，点击“问 AI”，断言活动上下文为售后单、请求体 `kind: after_sale`、关联订单经授权路径；非本人售后不读不展示。

- [X] T012 [US2] 在 `frontend/apps/storefront-web/pages/after-sales/[no].vue` 增加页面级“问 AI”入口和关联订单入口；设置当前售后上下文并打开助手；页面卸载清理本页上下文；不把关联订单误设为售后主上下文。（AC-AIC-16/18/19）
- [X] T013 [US2] 在 `frontend/e2e/storefront-ai-context.spec.ts` 增加售后用例：route-stub 后进入售后详情，点击“问 AI”，断言请求 `kind: after_sale`、当前售后单号和关联订单链接；验证泛化失败/移除后无 context，不依赖真实模型。（AC-AIC-16/17/18）
- [X] T014 [US2] 在 `internal/services/ai/service_context_test.go` 增加售后上下文服务用例：fake after-sale client 返回归属记录与关联订单号，fake agent 捕获安全快照（不含售后原因、用户物流文本、内部责任字段），断言关联订单信息可被识别但不混同主上下文。（AC-AIC-16/17/19/20）

**Checkpoint**: 订单和售后两个 P1 页面都可独立提供上下文助手；所有记录读取仍走当前用户边界。

## Phase 5: User Story 3 - 上下文可控、失败不阻断业务 (Priority: P2)

**Goal**: 上下文可见、可移除、切换不静默复用；无效/越权/失败 fail-closed；AI 故障不影响页面和业务操作。

**Independent Test**: 对无效/非本人/不存在/下游失败/admin/无 context 请求做服务与 BFF 负例；对切换/移除/禁用/失败做 UI 测试；对现有 Turn/Action/工具只读回归做验证。

- [X] T015 [US3] 补齐 `internal/services/ai/chat_context_test.go` 与 `service_context_test.go` 负例：未知 kind、空/超长/含换行 ref、非本人订单/售后、不存在记录、下游 Unavailable；断言准确 gRPC 分类、模型调用次数 0、session/action/业务状态 0 变更、错误消息不回显 ref。（AC-AIC-17/20/21）
- [X] T016 [US3] 补齐 `internal/services/gateway/ai_handlers_test.go`：context 非法返回 400；请求体伪造 user_id 被忽略；无 context 旧请求兼容；admin BFF/路径不接收客户上下文；OpenAPI 字段与路由测试通过。（AC-AIC-17/18/21）
- [X] T017 [US3] 补齐/实现 `frontend/apps/storefront-web` 的 `stores/aiAssistant.ts`、`AiAssistant.vue` 与页面切换行为：context 变更/移除时 abort/reset；通用入口始终无 context；AI disabled 隐藏页面入口；上下文失败显示无法确认且可移除后继续通用；旧 episode 的延迟响应不得写入新 episode。相关 Vitest/Playwright 用例引用 AC-AIC-17/18/21。
- [X] T018 [US3] 运行并确认只读/Turn/Action/偏好/会话回归：`internal/services/ai/turn_action_integration_test.go::TestAIDependenciesStayReadOnly` 及相关测试；确认没有新增工具、写 RPC、业务状态或上下文 Redis key；记录实际命令/结果，不把既有测试存在当作新行为已验证。（AC-AIC-20）

**Checkpoint**: 所有权负例、失败隔离、上下文生命周期和既有 AI 回归都通过；没有为页面体验牺牲安全边界。

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: 可复跑评测、真实模型证据门槛、文档、全量验证和手工 UAT。

- [X] T019 [P] 扩展 `cmd/ai-eval/main.go`：`caseSpec` 支持可选 `context_kind`；从登录用户 `/api/v1/orders`、`/api/v1/after-sales` 发现当前拥有者记录（无记录 fail-fast）；把 context 放入请求；支持当前记录字段的变量断言；新增 `cmd/ai-eval/main_test.go` 覆盖解析、请求体、变量替换、缺失记录失败。不得把 mock 结果当 live。引用 AC-AIC-22。
- [ ] T020 新增 `deploy/eval/context-cases.yaml`：订单/售后各覆盖状态、下一步、退款/数据不足等正例；在非 mock provider 环境运行 `go run ./cmd/ai-eval -cases deploy/eval/context-cases.yaml`；若环境没有真实模型/数据，记录 NOT RUN + 原因，不伪造 PASS。（AC-AIC-19/22）
- [X] T021 [P] 更新 `docs/ai-design.md`（上下文请求/安全投影/无新工具与状态的设计说明）和必要的 `plan.md`/`quickstart.md` 实现差异；运行 `make proto-guard`、`git diff --check`。不创建 ADR，除非 plan 的红线被触发。（AC-AIC-20/22）
- [X] T022 运行完整本地验证：Go 目标测试 + `go vet` + `-race`、`make proto-guard`、`python3 scripts/governance_check.py --base <base>`、storefront `test`/`typecheck`/`build`、Playwright route-stub、`git diff --check`；修复失败并在作者证据中记录真实结果/未运行项。（AC-AIC-15..22）
- [ ] T023 按 `quickstart.md` 做手工 UAT：订单/售后上下文、移除/通用回退、AI disabled/模型失败、旧客户端无 context；有第二客户/非本人记录时执行越权检查，否则记录环境原因。真实模型 live 未跑时不得把本任务标为已完成的质量证据。（AC-AIC-15..22）

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: T001 必须先完成，T002 可在 T001 后并行；不依赖其他业务代码。
- **Foundational (Phase 2)**: T003/T004 在 T001 后；T005 依赖 T004 的红测试；T006 依赖 T005/T003；T007/T008 可在 T002 完成后推进，T008 依赖 T007；T006 不阻塞前端纯逻辑但页面接入前应完成所有权/失败语义。
- **User Stories (Phase 3+)**:
  - 所有故事依赖 Phase 2 完成；无上下文页面不得先绕过后端安全边界。
  - US1 和 US2 共享 T005/T006/T008，可并行做页面（不同页面文件），但两者各自测试必须独立。
  - US3 依赖 US1/US2 已接线；其负例应收口成共享安全/生命周期行为。
- **Polish (Phase 6)**: T019 可在 T001/T002 后并行；T020 依赖 T019 且依赖真实环境；T021 依赖实现稳定；T022/T023 依赖所有故事和测试；真实模型 live 是独立未完成项。

### Within Each User Story

- 先写/确认红测试，再实现；错误/负例应命中目标分支，不只断言 `err != nil`。
- 后端先所有权/快照/错误分类，再页面接线；前端先纯逻辑/状态，再接页面。
- 每个故事结束后独立验证；任何测试失败或未跑 live 都在后续证据中如实记录。

### Parallel Opportunities

- T002 与 T001 后续文件独立；T003/T004 可并行写不同包；T007 与 T005/T006 可并行；T009/T012 在 T008 后不同页面可并行；T019 评测工具可与后端/前端实现并行（按契约）。
- 单作者按文件冲突和依赖决定，不把 `[P]` 当并行义务。

---

## Parallel Example: User Story 1

```bash
# 基础完成后，订单页面和纯逻辑/评测可并行：
Task: "T009 订单详情页问 AI 入口与页面链接"
Task: "T010 Playwright 订单上下文 route-stub 用例"
Task: "T019 ai-eval context 支持"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. 完成 Phase 1 + Phase 2（协议、BFF、AI 所有权/快照、前端 episode 基础）。
2. 完成 US1 的订单页面、服务用例和 Playwright；独立验证当前订单上下文。
3. 不先接售后页面再补安全；页面接入前上下文核心必须已通过负例。
4. 真实模型 live run 不属于 MVP 代码完成门槛，但属于 AC-AIC-22/P2-3 的剩余证据，必须明确显示 NOT RUN。

### Incremental Delivery

1. Setup + Foundational → 契约/安全/前端基础。
2. US1 → 订单详情上下文助手（MVP）。
3. US2 → 售后详情上下文助手（复用基础）。
4. US3 → 失败隔离、生命周期、所有权负例和回归。
5. Polish → eval/文档/全量验证/手工 UAT；真实模型 live 按环境补齐，不能用 fake 替代。

### Parallel Team Strategy

- Phase 1/2 后：后端作者完成 US1/US2 服务测试与安全收口；前端作者完成页面与 route-stub 测试；评测作者扩展 `cmd/ai-eval`。最终由作者整合验证 `git diff`、测试与 AC 证据。

---

## Notes

- `[P]` 表示不同文件、无依赖；不是并行义务。
- AC 状态只有审查者能写；本 change 目前全部 `未验证`。
- 不新增 ADR/工具/RPC/Redis key/DB migration；发现需要时停止并回到 Spec/ADR。
- 真实模型 live、第二客户 live 越权和环境缺失必须记录为 NOT RUN/未覆盖，不得用 mock/fake 结果冒充。
- 本项目 README/quickstart 中已有的命令和路径以当前仓库为准；`.specify/feature.json` 属另一会话的 0033，后续命令使用显式 `SPECIFY_FEATURE_DIRECTORY=specs/0035-order-context-assistant` 且不要覆盖指针。

---

## Phase 7: Convergence

- [ ] T024 在具备非 mock 真实模型 provider、gateway 可达且当前客户有 demo 订单与售后的环境运行 `go run ./cmd/ai-eval -cases deploy/eval/context-cases.yaml`，并按 quickstart 完成真实模型手工 UAT（订单/售后上下文、移除/通用回退、AI disabled/model failure、非本人/第二客户越权检查）；记录实际结果与 NOT RUN 原因，未运行前不得把 AC-AIC-19/22 或 P2-3 live 记为已验证。（partial；AC-AIC-19/22、T020/T023）
