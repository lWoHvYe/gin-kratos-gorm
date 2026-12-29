---
id: SPEC-0035
title: 客户订单与售后上下文助手
status: approved
version: 1.0.0
updated_at: 2026-12-30
owner: lead
approved_by: human
approved_at: 2026-12-29
change_id: AI-CONTEXT-ASSIST-01
domain: ai
supersedes: []
superseded_by: null
adr: [0001, 0020]
---

# Feature Specification: 客户订单与售后上下文助手

**Feature Branch**: `0035-order-context-assistant`
**Created**: 2026-12-29
**Status**: Approved 1.0.0（human 2026-12-29）
**Input**: 2026-12-29 人类同意把“客户订单/售后上下文助手”作为 pilot sample 3。目标是把现有客户助手从独立聊天入口扩展为订单详情页、售后详情页中的只读办事助手：客户打开页面上的“问 AI”入口时自动带入当前订单/售后上下文，助手基于当前用户有权查看的记录回答状态、下一步和适用政策，并提供已有页面的跳转入口。复用现有订单、售后和政策只读能力；不新增业务写入、后台能力或长期记忆。现有客户 AI 位于 [SPEC-0007](../0007-ai-chat/spec.md)，工具与所有权约束位于 [SPEC-0006](../0006-ai-tools-hitl/spec.md)，公开 BFF 入口位于 [SPEC-0021](../0021-gateway/spec.md)。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0007](../0007-ai-chat/spec.md) §3.1 | 客户 Chat 请求可携带可选的当前记录上下文（订单/售后引用）；没有上下文时保持现行行为。上下文不是身份或授权来源 | merged `AI-CONTEXT-ASSIST-01-R1`；SPEC-0007 v1.2.0 §3.1/§3.4 |
| ADDED | SPEC-0007 §3（上下文助手行为） | 订单/售后详情页入口、当前上下文的可见与可移除、跨记录不静默复用、回答 grounding、失败与兼容边界 | merged `AI-CONTEXT-ASSIST-01-R1`；SPEC-0007 v1.2.0 §3.4；storefront UI 保留在本 change record |
| ADDED | SPEC-0007 §4 | 新增 `AC-AIC-15..22`（订单/售后上下文、所有权、生命周期、grounding、只读/兼容、失败隔离、可复跑验证）与上下文不变量 | merged `AI-CONTEXT-ASSIST-01-R1`；SPEC-0007 v1.2.0 §4.3（AC-AIC-18/20 已验证，其余有引用） |
| MODIFIED | [SPEC-0021](../0021-gateway/spec.md) §4 | `/api/v1/ai/chat` 接受可选的上下文引用并原样传给 AI；`user_id` 仍只来自访问令牌，上下文不得覆盖身份或扩大权限；旧请求兼容 | merged `AI-CONTEXT-ASSIST-01-R1`；SPEC-0021 v1.1.0 §4 |
| ADDED | 客户 storefront 订单/售后详情页（无独立 storefront UI canonical） | 订单详情页和售后详情页提供“问 AI”入口，自动带入当前记录并显示/移除上下文；保存为 SPEC-0035 change record，遵循 SPEC-0007 的 AI 行为边界 | 无独立 storefront UI canonical；保留在 SPEC-0035 change record；AC-AIC-15/16/18 覆盖 |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 从订单详情页直接询问当前订单 (Priority: P1)

客户在订单详情页看到订单状态、物流、售后入口等信息时，可以直接点击“问 AI”询问当前订单，不必再次复制或输入订单号。助手应基于该客户有权查看的当前订单记录，回答当前状态、下一步可以做什么、适用的政策或入口；不得把上下文引用当作授权，也不得执行取消、退款、确认收货等业务动作。

**Why this priority**: 订单详情是售后咨询最集中的页面；把当前订单作为上下文能直接减少用户重复描述，且只复用现有只读订单能力，风险可控。

**Independent Test**: 以拥有订单的客户身份打开订单详情页，点击“问 AI”，确认上下文标识显示为当前订单；询问“这个订单现在到哪了/下一步做什么”，核对回答使用该订单当前状态和可用动作，且订单状态没有变化。

**Acceptance Scenarios**:

1. **Given** 客户已登录并打开自己的订单详情页，**When** 点击页面上的“问 AI”，**Then** 助手打开并显示当前订单为活动上下文，客户无需再次输入订单号。
2. **Given** 当前订单上下文已生效，**When** 客户询问当前订单的状态或下一步，**Then** 回答来自该订单当前可读取的数据，不编造未返回的状态、金额、时间或可用动作。
3. **Given** 客户询问与当前订单无关的商品或政策，**When** 助手回答，**Then** 不因存在订单上下文而伪造订单相关信息；通用助手能力仍可使用。

### User Story 2 - 从售后详情页询问当前售后进度 (Priority: P1)

客户在售后详情页可以直接询问当前售后单的状态、退款/退货进度和下一步，不必重复输入售后单号。助手以当前售后单为主要上下文；在需要了解关联订单时，只能通过当前用户有权访问的现有订单能力获取，不得越权或读取其他售后单。

**Why this priority**: 售后进度和退款是客户最需要解释的环节；与订单详情相同的上下文机制可复用，但必须明确售后单与关联订单两类记录的主次和所有权。

**Independent Test**: 以拥有售后单的客户身份打开售后详情页，点击“问 AI”，确认活动上下文为当前售后单；询问售后状态、退款进度或下一步，核对回答与售后详情数据一致，且不会展示其他客户的售后或订单。

**Acceptance Scenarios**:

1. **Given** 客户已登录并打开自己的售后详情页，**When** 点击“问 AI”，**Then** 助手打开并显示当前售后单为活动上下文，客户无需再次输入售后单号。
2. **Given** 当前售后单存在关联订单，**When** 回答需要订单信息，**Then** 助手只通过当前用户有权访问的现有读取路径获取该订单信息，并区分售后单和关联订单。
3. **Given** 客户在售后页上下文助手中询问其他售后单，**When** 助手没有该其他记录的访问权限，**Then** 不泄露其存在或内容。

### User Story 3 - 上下文可控、失败不阻断业务 (Priority: P2)

上下文助手必须让客户知道当前正在针对哪一笔记录提问，并允许移除上下文或回到通用助手。当 AI 被关闭、模型不可用、上下文无效或当前记录读取失败时，订单/售后页面本身、页面上的业务操作和其他已有 AI 入口必须继续可用；助手不得用猜测填补失败结果。上下文的引入不得增加订单/售后写入、工具权限或长期记忆。

**Why this priority**: 这是 AI 可选性和所有权边界的保护条件；如果失败会阻断订单/售后页面或泄露其他客户记录，整个能力不可上线。

**Independent Test**: 分别以无上下文、伪造/不存在的上下文、其他客户记录、AI 关闭、模型失败和工具失败的请求打开/调用上下文助手，核对页面业务操作不受影响、没有越权数据、没有业务写入、没有静默复用上一记录。

**Acceptance Scenarios**:

1. **Given** 当前记录不存在、不属于当前客户或上下文格式错误，**When** 请求上下文助手，**Then** 不读取或展示该记录的任何数据，不泄露其是否存在；必要时只显示通用的上下文不可用提示。
2. **Given** AI 已关闭或模型/依赖失败，**When** 客户访问订单/售后页面，**Then** 页面和业务操作保持正常；上下文入口按现有 AI 可用性隐藏或不可用，不产生错误业务状态。
3. **Given** 客户从订单 A 的上下文助手切换到订单 B 或通用入口，**When** 继续对话，**Then** 订单 A 不会被静默当作订单 B 的上下文，通用入口不自动绑定上下文。
4. **Given** 旧客户端不带上下文字段，**When** 调用现有 AI Chat，**Then** 行为与当前版本一致。

### Edge Cases

- 当前订单/售后存在关联的另一类记录（订单关联多个售后，或售后关联订单）；只使用当前用户有权读取的记录。
- 记录不存在、已被删除、属于其他客户、上下文缺失、类型未知或引用了错误类型。
- 当前记录在对话过程中状态发生变化；助手必须基于最新可读取数据回答，不得沿用会话历史中的旧状态作为事实。
- 同一会话历史中出现过其他订单/售后；历史不得使旧记录成为当前上下文。
- AI 关闭、breaker 打开、预算/限流、模型失败、工具超时或返回空数据。
- 只有订单、没有售后；退款尚未发生；售后只有申请中、退货中或已完成等非终态。
- 客户从页面离开后重新进入另一记录；上下文不跨页面静默继承。
- 旧客户端、缺少上下文字段的请求、无效上下文请求、以及上下文与当前用户不匹配的并发请求。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 订单详情页 MUST 提供明确的“问 AI”入口；从该入口打开助手时，当前订单 MUST 成为活动上下文，客户无需再次输入订单号。
- **FR-002**: 售后详情页 MUST 提供明确的“问 AI”入口；从该入口打开助手时，当前售后单 MUST 成为主要活动上下文。需要关联订单信息时，MUST 只通过当前用户有权访问的现有读取路径获取，并区分售后单与关联订单。
- **FR-003**: 上下文助手 MUST 显示当前活动的记录标识，并允许客户移除上下文或回到通用助手。通用入口、无上下文请求和旧客户端 MUST 保持无上下文的现行行为；切换记录 MUST NOT 静默复用上一笔记录。
- **FR-004**: 上下文引用 MUST NOT 成为身份或授权来源。用户身份 MUST 继续只来自服务端；非本人、不存在、格式错误或类型不匹配的记录 MUST NOT 被读取或展示，也不得泄露其是否存在。上下文能力 MUST NOT 扩大客户原本可访问的数据范围。
- **FR-005**: 上下文回答 MUST 基于当前权威记录或既有只读工具的结果；对当前记录的问题 MUST 使用当前状态，并在数据支持时说明下一步和适用政策。回答 MUST NOT 编造状态、金额、时间、退款/发货结果或可用动作；数据不足或读取失败时 MUST 明确表示无法确认或建议人工处理。
- **FR-006**: 当当前记录数据提供已有页面可承载的下一步（例如查看关联售后、申请售后或查看物流），上下文助手 SHOULD 提供对应已有页面的入口；MUST NOT 生成不存在的页面路径或把链接解释为已执行动作。
- **FR-007**: 上下文助手 MUST NOT 新增订单/售后写入 RPC、写入工具、业务状态或审批能力；不得执行取消、退款、确认收货、修改退货物流等业务动作。既有 `draft_cart`、Turn/Action、偏好、会话与错误语义 MUST 保持不变。
- **FR-008**: AI 被关闭、模型/工具失败或无可用上下文时，订单/售后页面及其业务操作 MUST 继续可用；AI 故障 MUST 不影响浏览、下单、支付、售后等主链路。页面入口 MUST 遵守现有 AI 可用性状态。
- **FR-009**: Chat 请求/响应契约对上下文的支持 MUST 是 additive 的；没有上下文的旧请求 MUST 兼容。上下文 MUST NOT 被建模为新的长期记忆、偏好或业务状态；不新增跨用户共享上下文。
- **FR-010**: 本 change MUST 提供可重复运行的测试/评测，覆盖订单与售后两个上下文、无上下文/通用回退、非本人/不存在/错误上下文、工具或模型失败以及无业务写入。真实模型 live 结果未实际运行前 MUST NOT 声称上下文回答质量已验证。

### Key Entities

- **页面上下文**：从订单或售后详情页发起的、对当前记录的引用；描述记录类型、客户可见的公开标识和来源页面。它不是身份凭证，也不是业务状态。
- **订单记录**：由现有订单服务拥有的状态、金额、物流、可用动作及关联售后信息；本 change 只读取。
- **售后记录**：由现有售后服务拥有的类型、状态、金额、退货/退款进度及关联订单信息；本 change 只读取。
- **助手会话**：既有 AI Chat 的 `session_id`/turn 生命周期；上下文不改变会话、turn 和用户归属规则。
- **上下文评测用例**：订单/售后表面上的正例与越权、缺失、失败负例；用于判断回答是否 grounding、是否没有写入。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 客户在订单详情页或售后详情页点击“问 AI”后，无需再次输入记录编号即可开始咨询；界面明确显示当前订单/售后上下文。
- **SC-002**: 在订单与售后两类上下文中，至少有独立的可重复评测用例覆盖状态、下一步、政策/数据不足和拒绝类问题；每个用例的断言均能对应到当前记录的真实数据或明确的能力/权限边界。
- **SC-003**: 对非本人、不存在的记录或伪造上下文的负例，0 个返回其他客户的数据或泄露记录存在性；现有会话、turn 和偏好隔离回归保持通过。
- **SC-004**: 引入上下文后，AI 关闭或故障不会阻断订单/售后页面或主业务链路；不带上下文的旧客户端和现有通用助手行为保持兼容。
- **SC-005**: 本 change 不新增订单/售后写入、业务状态、写入工具或跨用户上下文；现有 AI Turn/Action、`draft_cart`、偏好和会话行为回归无变化。

## Assumptions

- v1 只覆盖客户 storefront 的订单详情页和售后详情页；订单列表、售后列表、其他页面以及 admin Case Copilot 不在本 change 中。
- 客户上下文只用于客户 Chat；admin Chat 即使请求携带 context 也 MUST 忽略，不读取客户记录、不进入 admin agent、不改变 admin 行为。
- 现有客户 AI 已经提供用户归属的订单/售后只读工具与政策查询；本 change 优先复用这些能力，不新增数据源或跨服务依赖。若 plan 发现必须新增工具或 RPC，应先补 ADR 并重新评审范围。
- 上下文是页面/会话中的临时参考，不是长期记忆；本 change 不根据上下文推断敏感属性、不建立新的用户画像。
- 身份仍只来自服务端访问令牌；前端传入的订单/售后引用只是候选上下文，不能作为授权。
- 真实模型 live run 需要非 mock provider、gateway/admin 端口转发和 seed 数据；缺少环境时，评测/测试可以证明 harness 和失败语义，但不能替代 live 质量结论。
- 现有 AI Chat 的 Turn/Action、SSE 事件、错误映射、会话/预算/熔断语义保持；本 change 只增加可选上下文及其交互行为。
- 没有独立 storefront UI canonical；页面入口与显示行为随 SPEC-0035 change record 保留，后端行为在 Release 时合入 SPEC-0007/SPEC-0021。预计不新增 ADR；若新增持久化、新写工具或跨服务协议，需另立 ADR。

## 项目验收与契约约定

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-AIC-15 订单详情页入口：打开订单详情页的“问 AI”后，当前订单自动成为活动上下文，客户无需重新输入订单号；回答使用当前订单可读取的数据，不编造状态/金额/动作 | 有引用 | test | `internal/services/ai/chat_context_test.go::TestChatInjectsOrderContextWithoutPersistingSnapshot`；`frontend/e2e/storefront-ai-context.spec.ts` order case；真实模型 live/UAT NOT RUN | reviewer-ai-context / 2026-12-29 |
| AC-AIC-16 售后详情页入口：打开售后详情页的“问 AI”后，当前售后单自动成为主要上下文；关联订单只经当前用户有权访问的现有读取路径获取，并区分两类记录 | 有引用 | test | `internal/services/ai/chat_context_test.go::TestChatInjectsAfterSaleContext`；`frontend/e2e/storefront-ai-context.spec.ts` after-sale case；真实模型 live/UAT NOT RUN | reviewer-ai-context / 2026-12-29 |
| AC-AIC-17 所有权与安全：上下文不构成授权；user_id 只来自服务端；非本人、不存在、格式错误或类型不匹配的上下文不读取/不展示、不泄露存在性；会话/turn/偏好隔离保持 | 有引用 | test | `internal/services/ai/chat_context_test.go::TestResolveChatContextOwnershipAndErrors`/`TestChatRejectsBadContextBeforeModel`/`TestChatAdminIgnoresContextAndMissingContextUnchanged`；`internal/services/gateway/ai_handlers_test.go::TestAIChatForwardsOptionalContextAndUsesTokenUserID`；`internal/services/order/service.go:GetOrder`；第二客户 live 越权 NOT RUN | reviewer-ai-context / 2026-12-29 |
| AC-AIC-18 上下文生命周期与兼容：活动上下文可见且可移除；通用入口无上下文；切换记录不静默复用上一记录；旧客户端无上下文字段行为不变 | 已验证 | test | `frontend/apps/storefront-web/stores/aiAssistant.test.ts`；`frontend/apps/storefront-web/utils/ai-context.test.ts`；`frontend/e2e/storefront-ai-context.spec.ts` order removal/general case 与 delayed old-episode stream case；`internal/services/gateway/ai_handlers_test.go::TestAIChatOldRequestHasNoContext` | reviewer-ai-context / 2026-12-29 (re-review bcfdd97) |
| AC-AIC-19 上下文回答：基于当前权威记录/只读工具结果；在数据支持时给出当前状态、下一步和适用政策/已有页面入口；不编造或承诺结果；失败时明确无法确认 | 有引用 | test | `internal/services/ai/chat_context_test.go::TestContextSnapshotExcludesPIIAndFreeText`/`TestChatInjectsOrderContextWithoutPersistingSnapshot`/`TestChatInjectsAfterSaleContext`；`deploy/eval/context-cases.yaml`；真实模型 live 回答质量 NOT RUN | reviewer-ai-context / 2026-12-29 |
| AC-AIC-20 只读与回归：不新增订单/售后写入 RPC、写入工具、业务状态；不执行取消/退款/确认收货等动作；现有 draft/Turn/Action/偏好/会话行为不变 | 已验证 | test; contract | `internal/services/ai/turn_action_integration_test.go::TestAIDependenciesStayReadOnly`；`internal/services/ai/preferences_test.go`；目标包 `go test`/`go test -race` PASS；diff 无新工具/RPC/写路径/持久化/ADR | reviewer-ai-context / 2026-12-29 |
| AC-AIC-21 失败隔离：AI 关闭/模型/工具失败不阻断订单/售后页面和主链路；上下文入口遵守 AI 可用性；失败不产生伪造回答或业务状态 | 有引用 | test; contract | `internal/services/ai/chat_context_test.go::TestChatRejectsBadContextBeforeModel`；`internal/services/gateway/ai_handlers_test.go::TestAIChatRejectsInvalidContextBeforeCallingAI`/`TestAIChatMapsAIStreamUnavailable`/`TestAIChatMapsFirstStreamRecvContextErrors`；`frontend/e2e/storefront-ai-context.spec.ts` disabled/failure cases；真实 provider 失败/手工 UAT NOT RUN | reviewer-ai-context / 2026-12-29 (re-review bcfdd97) |
| AC-AIC-22 可复跑验证：提供覆盖订单/售后上下文、无上下文/通用回退、越权/不存在/格式错误及工具失败的评测/测试；真实模型 live 结果未跑前不得声称已验证 | 有引用 | test; contract | `cmd/ai-eval/main_test.go`；`deploy/eval/context-cases.yaml`；真实模型 live eval NOT RUN（UAT `AI_PROVIDER=mock`） | reviewer-ai-context / 2026-12-29 |

## 状态所有权与不变量

- 订单状态、履约/售后关联及可用动作仍由现有订单/售后服务唯一拥有；售后状态、退款/退货进度仍由现有售后服务唯一拥有；AI 只读。
- 客户会话、turn、预算、偏好和事件所有权仍归 ai-chat；上下文不是新的业务状态。v1 不新增跨用户或长期上下文存储。
- **INV-AIC-CTX-01**：上下文永不作为身份/授权来源；任何记录读取都必须经过当前服务端身份和既有所有权边界。
- **INV-AIC-CTX-02**：上下文助手只读；AI 故障、上下文不可用和模型失败不得改变订单/售后业务状态或阻断主链路。
- **INV-AIC-CTX-03**：涉及当前记录的回答必须以当前权威记录/工具返回值为依据；上下文引用本身不足以成为事实。
- **INV-AIC-CTX-04**：上下文只属于当前页面/会话中的当前记录；不得静默继承其他记录或跨用户复用。

## 接口 / 事件 / 错误

- 现有 `Chat` gRPC/SSE 与 public `POST /api/v1/ai/chat` 继续使用；新增可选的记录上下文输入，字段为 additive。不新增 RPC 或事件类型，不改变既有 `delta/tool/error/attribution/draft/done` 语义。
- 公开 BFF 仍以访问令牌派生 `user_id`；上下文引用不得覆盖身份、权限或 turn/action 绑定。服务端必须按现有所有权路径验证/读取记录，不能仅凭上下文返回值中的标识信任数据。
- 无上下文保持现行行为；无效/越权上下文不得触发记录读取或泄露存在性。已存在错误语义（disabled/breaker/budget/timeout/缺参等）保持；上下文不可用使用明确的不可确认/上下文不可用表现，不伪装成功记录。
- 不新增订单/售后业务 RPC、事件、Outbox、Redis 业务状态或权限。现有工具 allowlist、Cart draft、Turn/Action、偏好与会话键保持不变。

## 异常 / 恢复 / 回滚

- AI 关闭、breaker、预算/限流或模型/工具失败：沿用现有 AI 错误/不可用语义，订单/售后页面不受影响；上下文入口按 AI 可用性隐藏或不可用，不产生业务写入。
- 记录不存在/不属于当前客户/上下文无效：不读取或展示该记录，不说明其存在；客户可移除上下文或使用通用助手。不得用猜测或历史内容填充当前记录。
- 页面数据变更或工具/依赖失败：回答明确无法确认或建议人工处理，不提供虚假的状态、金额、时间或动作。
- 回滚：移除页面入口、上下文输入和上下文相关提示/回答行为；旧 Chat 请求与现有 AI 行为继续可用。无数据库/业务状态迁移；不新增需要清理的长期业务数据。若实现选择了新的持久化，必须先补状态所有权/清理与 ADR，不在本 v1 默认范围。

## Known Gaps

- 代码/UI/eval harness 已实现并由 Release `AI-CONTEXT-ASSIST-01-R1` 交付；真实模型 live context eval、手工 UAT、第二客户 live 越权仍未运行（human 2026-12-30 按当前证据 Release，live 作为 known limitation）；模型回答质量和“状态/下一步/政策”断言稳定性仍需后续 live 证据。
- 只覆盖客户订单详情页和售后详情页；admin Case Copilot、订单/售后列表、其他页面、主动通知和长期记忆不在本 change。
- 上下文不替代所有权校验，也不限制客户在通用助手中询问自己拥有的其他记录；安全边界仍是既有所有权和会话隔离。
- 若现有工具/服务无法提供“下一步/政策/已有页面入口”的可靠数据，需在 plan 中确认实现方式或降级为 unable-to-confirm；不得用模型猜测补足。
- reviewer F3（live eval 断言进一步记录特定化）和 session-reuse residual（sanctioned storefront 使用独立 episode/session，但服务端不强制第三方客户端按 context 重键 session）已由 human 2026-12-30 接受为 follow-up；不阻塞本次 human Release，不得把 F3 写成已验证。

## ADR

- [ADR-0001](../../docs/adr/0001-internal-trust.md)：BFF 信任边界、身份与下游调用；本 change 不改变信任模型。
- [ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md)：AI Chat 入口、配额、熔断、会话、偏好、事件与失败隔离；本 change 沿用并扩展可选上下文输入。
- 预计不新增 ADR。若 plan 需要新增领域工具/RPC、持久化上下文或改变权限模型，必须先立 ADR，不得作为本 change 默认实现。

## Release record — AI-CONTEXT-ASSIST-01-R1

| 项 | 值 |
|---|---|
| release_id | `AI-CONTEXT-ASSIST-01-R1` |
| approved_by | human |
| approved_at | 2026-12-30 |
| source | SPEC-0035 / 沿用 ADR-0001、ADR-0020；human 2026-12-29 批准 Spec 1.0.0；human 2026-12-30 明确指示按当前证据 Release |
| scope | 客户订单/售后详情页上下文助手；optional `AIChatContext`（order/after_sale + ref）、BFF 形状校验、AI 服务所有权校验/安全快照、storefront context episode/入口/移除、`cmd/ai-eval` context 评测与 7 个 case；无新工具/RPC/写入/业务状态/DB migration |
| merged canonical | SPEC-0007 v1.2.0 §3.1/§3.4/§4.3/§5–§9/§11；SPEC-0021 v1.1.0 §3/§4；`specs/README.md`；storefront UI 无独立 canonical，保留在本 change record；AC-AIC-15..22；旧 AC 未 supersede |
| AC | AC-AIC-18/20 已验证；AC-AIC-15/16/17/19/21/22 有引用（真实模型 live eval、真实模型手工 UAT、第二客户 live 越权 NOT RUN）；reviewer-ai-context 首轮/复审 PASS，F1/F2/F4/F5 关闭、F3 部分关闭 |
| test evidence | Go 目标包 test、`-race`、`vet`、`proto-guard`、`governance_check`、`git diff --check` PASS；storefront Vitest 19、typecheck/build PASS；Playwright 5 用例 PASS（route-stub AI/business API）； reviewer 独立重跑同结果；真实模型 live 与手工 UAT NOT RUN |
| known_limitation | human 2026-12-30 明确按当前证据 Release，live 验证保留为 known limitation；UAT `AI_PROVIDER=mock` 且新 BFF/AI 未部署到 UAT；真实模型 live context eval/手工 UAT/第二客户 live 越权未运行；F3 eval 断言与 session-reuse residual 由 human 接受为 follow-up；human_spot_check 未做；Playwright 使用 route-stub，不替代真实后端/模型 seam |
| rollback | 移除可选 context 的消费、AI 快照注入与 storefront 入口/episode；旧客户端不传 field 5、既有 Chat 行为保留；无数据迁移/业务状态清理/新 Redis key；如回滚须另立 human 批准 change |
