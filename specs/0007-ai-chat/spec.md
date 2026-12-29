---
id: SPEC-0007
title: ai-chat
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.2.0
updated_at: 2026-12-30
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-30
partial_merged_from: SPEC-0035
release: AI-CONTEXT-ASSIST-01-R1
domain: ai
backfill: true
adr: [0001, 0020, 0050]
---

# SPEC-0007 — ai-chat（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

> **2026-12-20 delta merge**：已将 [SPEC-0032](../0032-ai-turn-action-protocol/spec.md)（Release `AI-TURN-ACTION-01-R1`，ADR-0050）的 AI Turn / turn-scoped Action v1 合入本 canonical 的 §3、§4.1–§4.2、§5–§8。旧 `AC-AIC-10` 标 `historical` 并由 `AI-TA-11` 承接；新增 `AI-TA-01..12`（reviewer `ai-turn-action-code-reviewer`，2026-12-20，已验证）。其余既有 AC 状态不变。

> **2026-12-30 v1.2.0 delta merge（human 按当前证据 Release `AI-CONTEXT-ASSIST-01-R1`）**：已将 [SPEC-0035](../0035-order-context-assistant/spec.md) 的可选客户订单/售后上下文、BFF 形状校验、AI 服务所有权校验/安全快照与失败语义合入 §3.1、§3.4、§4.3、§5–§9、§11；新增 `AC-AIC-15..22`（AC-AIC-18/20 已验证，其余有引用；真实模型 live/UAT/第二客户 live NOT RUN）。旧 AC 未 supersede。storefront UI 行为无独立 canonical，保留在 SPEC-0035 change record。F3 eval 断言与 session-reuse residual 由 human 2026-12-30 接受为 follow-up。

## 1. 目标/非目标

**目标**：定义 AI Chat 的入口校验、限流/预算/熔断、会话、偏好、admin 选择、流事件、失败隔离；作为后续 AI change 的基线。

**非目标**：不定义工具/HITL（SPEC-0006）、RAG（后续）、provider 适配（后续）；不定义前端 UI；不允许 AI 直接写业务状态。

## 2. 边界/角色

- 入口：`Chat` gRPC/SSE；校验/限流/预算/熔断/会话/偏好。
- Agent：普通/ admin；工具由 SPEC-0006 定义。
- 事件：delta/tool/error/attribution/draft/done。
- 身份：user_id 只来自请求；admin 请求不加载用户偏好。

## 3. 关键行为

### 3.1 入口

- `Enabled=false` -> Unavailable；user_id<=0/message 空 -> Invalid；message>2000 runes -> Invalid。
- session_id 空 -> `default`；>64 截断。
- 客户 Chat 可携带可选 `AIChatContext {kind, ref}`（`order`/`after_sale`，公开单号）；BFF 只校验形状并转发，`user_id` 仍只来自访问令牌。无 context 请求保持不变；admin 请求中的 context 被忽略。上下文不是身份/授权来源；服务端验证/快照/错误语义见 §3.4。
- 请求 context timeout 120s。
- rate limit 超限 -> ResourceExhausted。
- daily/global token budget 超限 -> ResourceExhausted；usage load 失败 -> Unavailable。
- 每个已接受 Chat 由服务器生成 opaque `turn_id`，不可由客户端/模型指定；在 breaker/usage/limiter/model 前按 `(user_id, session_id)` 获取 Redis active lease (`ai:turn:{<user>}:active:<session-hash>`，TTL=`configured Chat timeout + 5s`，`SET NX`)；同会话冲突立即 gRPC `ABORTED`，不排队、不改历史/lease/业务；不同 user 或不同 session 独立。释放使用 fresh short-timeout context 的 compare-and-delete；崩溃/超时残留由 TTL 回收。
- 成功 turn 的线性化点是原子 terminal commit：active lease 仍等于本 turn_id 才设置 `ai:turn:{<user>}:done:<turn_id>`（TTL ≥30m）；失去 lease 的迟到 turn 不得 append/done/action。commit 后才 append 既有 history（append 失败只 warn），再发送 draft/done；commit 前 cancel/timeout/stream error/空答案不 append。done 写失败→`UNAVAILABLE` 且无 history/action。v1 不自动恢复/重放。
- active/done 两个 key 使用同一个 `{<user>}` hash tag，使 terminal-commit 脚本在 Redis Cluster 单 slot 合法。

### 3.2 熔断/流

- breaker open -> Unavailable；stream failure -> error event；success reset。
- 事件：delta/tool/draft/attribution/error/done；空答案 -> error；客户端断开 -> canceled。每个已接受 turn 的事件都带同一 server-issued `turn_id`；`draft` 还带同 turn 的 `action_id`/`action_type`；BFF 本地合成的 mid-stream error 复用最后已知 turn_id。
- 完成后 append user/assistant 到 session；append 失败只 warn。
- 非 admin 偏好 prompt + attribution；空偏好不发送；admin 不加载偏好。
- draft 只来自当前 turn action sink，且 1 个 turn 至多 1 个 action-bearing proposal；多于 1 个则整个 turn 失败（无 done/history/draft，不是 last-wins）。旧 per-user `PopRecent` 跨 turn/session 重放退役；无当前 turn sink 不发 draft，也不转发 tool JSON。

### 3.3 会话/用量

- Redis `ai:sess:<uid>:<hash>`；30m TTL；最多 20 条。
- usage 记录 prompt/completion/cost；失败只 warn。
- AI 失败不影响浏览/下单/支付/结算主链路。

### 3.4 客户记录上下文（合入自 SPEC-0035）

- `AIChatContext` 只用于客户 Chat；BFF 对 `kind`/`ref` 做形状校验后转发。AI 服务使用现有 `orders.GetOrder`/`afterSales.GetAfterSale` 读路径按请求 `user_id` 校验归属（5s read budget），在模型输入前生成安全快照；不新增工具/RPC/事件或数据源。
- 订单快照只含当前记录的状态、金额/退款、履约/发货、可用动作、商品名称/数量（有界）、履约分组与组级动作；售后快照只含类型、状态、金额/退款、退款单号、金额/回库状态。排除收货人姓名/电话/地址、售后自由文本 `reason`、用户填写的退货物流文本、`responsibility_*` 与售后 items；条数与单项字符串长度有上限。
- 快照只作为本次请求的 system message 注入，不追加到 session 历史；上下文不是长期记忆/偏好/业务状态。模型仍走既有 Turn/Action/偏好/预算/熔断/SSE 路径，AI 只读，不新增业务写入。
- 上下文读取失败在模型/session 前 fail-closed：非法形状 `InvalidArgument`；记录不存在或非当前用户统一 `NotFound`；`Unavailable`/`DeadlineExceeded`/`ResourceExhausted`/`Internal`/`Unknown`/`DataLoss`/`Unimplemented` 等依赖失败 `Unavailable`；错误不回显 ref，不泄露存在性，defer 释放 turn。admin context 不读取客户记录、不改变 admin agent。
- storefront 订单/售后详情页入口、活动上下文显示/移除、episode session 隔离、旧流 abort/fence 与确定性页面链接保留在 SPEC-0035 change record（无独立 storefront UI canonical），由 AC-AIC-15/16/18 覆盖。服务端不强制第三方客户端按 context 重键 session；历史消息仍会进入模型输入，属 human 2026-12-30 接受的 follow-up residual。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-AIC-01 | disabled/user/message/rate limit 拒绝 | 测试 | `service_test.go:TestChatRejectsDisabledRateLimitedAndInvalid` | 有引用 |
| AC-AIC-02 | message >2000 runes 拒绝 | 测试 | `chat_validation_test.go:TestChatRejectsTooLongMessage` | 有引用 |
| AC-AIC-03 | 请求超时 120s | 契约检查 | `service.go:streamTimeout`；**无直接测试** | 未验证 |
| AC-AIC-04 | daily/global budget 拒绝；usage load 失败 Unavailable | 测试 | `service_test.go:TestChatRejectsExhaustedTokenBudget`；`usage_test.go` | 有引用 |
| AC-AIC-05 | breaker open/stream failure/success reset | 测试 | `breaker_test.go:TestCircuitBreakerOpensAndRecovers`；`service_test.go:TestChatSendsErrorEventWhenModelFails` | 有引用 |
| AC-AIC-06 | delta/tool/error/done；空答案 error | 测试 | `service_test.go:TestChatStreamsDeltasAndPersistsTurn`/`TestChatSendsErrorEventWhenModelFails` | 有引用 |
| AC-AIC-07 | session load/append；20 msgs/30m；append 失败不影响答案 | 契约检查 | `session.go`；**无直接测试** | 未验证 |
| AC-AIC-08 | admin 选 admin agent；不加载用户偏好 | 测试 | `service_test.go:TestChatSelectsAdminAgent` | 有引用 |
| AC-AIC-09 | 非 admin 偏好 prompt/attribution；空偏好不发 | 测试 | `preferences_test.go`；`preferences_integration_test.go` | 有引用 |
| AC-AIC-10 | draft 事件：sink/recent；drafts=nil 转发 tool JSON | 测试 | `service_test.go:TestChatEmitsDraftEventFromDraftCartTool` | historical（superseded by AI-TA-11） |
| AC-AIC-11 | usage 记录 prompt/completion/cost；失败只 warn | 契约检查 | **无 chat 直接测试**（仅 usage store 测试） | 未验证 |
| AC-AIC-12 | AI 失败不影响浏览/下单/支付主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |
| AC-AIC-13 | session_id 默认/截断 64 | 契约检查 | `service.go:sessionID`；**无直接测试** | 未验证 |
| AC-AIC-14 | session key 稳定且按 user 隔离 | 测试 | `chat_validation_test.go:TestSessionKeyIsScopedAndStable` | 有引用 |

### 4.1 AC supersession history

| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |
|---|---|---|---|---|
| AC-AIC-10 | historical | AI-TA-11 | AI-TURN-ACTION-01-R1 | ai-turn-action-code-reviewer / 2026-12-20 |

`AC-AIC-10` 的“sink 或 PopRecent、drafts=nil 转发 tool JSON”已被 `AI-TA-11` 的“只发当前 turn sink 产出、无 sink 不发、PopRecent 退役”替代；旧原文保留在上一表。

### 4.2 Turn/Action v1 AC（合入自 SPEC-0032）

状态、检查类型、检查引用与审查者转录自独立 CODE-REVIEW R2 PASS（`ai-turn-action-code-reviewer`，2026-12-20）。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AI-TA-01 已接受 Chat 的每个 AI/SSE 事件（含 BFF 合成 mid-stream error）携带同服务器签发 turn 身份；首个事件前错误无可见 turn；客户端不能指定/覆盖 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnIdentityAndSingleFlight`；`internal/platform/bff/aistream_test.go::TestProxyAIStreamForwardsTurnActionAndKeepsTurnIDOnSynthesizedError` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-02 同一 `(user, session)` 单活跃 turn；并发冲突在模型/工具前拒绝，0 会话/业务改动 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnIdentityAndSingleFlight` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-03 成功/失败/取消/超时释放槽；terminal commit 以 active lease 原子 fencing，失租旧 turn 不能 append/done；崩溃残留有界过期后可再次发起，无自动恢复 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnTerminalCommitFencesLostLease`；`internal/services/ai/turn_integration_test.go::TestTurnCancelReleasesAndNextTurnWorks` ；`internal/services/ai/turn_integration_test.go::TestTurnCommitKeysShareRedisClusterSlot`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-04 失败/取消/超时/空答案不追加 assistant 历史；既有历史保留 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnCancelReleasesAndNextTurnWorks`；`internal/services/ai/turn_integration_test.go::TestTurnCommitFailureFailsClosedWithoutHistory`；`internal/services/ai/service_test.go::TestChatSendsErrorEventWhenModelFails` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-05 `draft_cart` 与 admin campaign HITL 草案绑定 owner+生成 turn；admin HITL Start 还须请求 turn 与 action turn 一致且来自同一 admin Chat；Cart 允许同 owner 后续 turn 确认先前成功草案；跨 owner、生成 turn 未成功/过期、未知/旧 unbound 不写 | 已验证 | test | `internal/services/ai/turn_action_integration_test.go::TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation`；`internal/services/ai/turn_action_integration_test.go::TestAdminCampaignActionStartRequiresSameTurnAndConsumesOnce`；`internal/services/ai/turn_action_integration_test.go::TestAdminCampaignOldUnboundCheckpointCanNotConfirm` ；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCartActionsFailWholeTurn`；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCampaignActionsFailWholeTurn`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-06 成功 turn 的确认保留既有价格/库存/幂等/未关闭草案语义且只写一次 | 已验证 | test | `internal/services/ai/turn_action_integration_test.go::TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation`；`internal/services/gateway/cart_draft_test.go::TestConfirmCartDraftRejectsPriceAndStockChanges`；`internal/services/gateway/cart_draft_test.go::TestConfirmCartDraftReportsUnclosedComplete` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-07 旧 Chat 客户端与既有成功 `draft_cart` 流程兼容（fixture 可迁移、断言不放宽）；新增字段 additive；不再重放 PopRecent 旧草案 | 已验证 | test | `internal/services/ai/service_test.go::TestChatStreamsDeltasAndPersistsTurn`；`internal/services/ai/service_test.go::TestChatDoesNotEmitPreviousTurnRecentDraft`；`internal/services/ai/turn_action_integration_test.go::TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-08 不新增 AI 写工具/写 RPC，只读 allowlist 不变；admin campaign HITL 原有审批权限与 promotion 写入语义保持（Start 新增同一 Chat turn 绑定） | 已验证 | contract | `internal/services/ai/turn_action_integration_test.go::TestAIDependenciesStayReadOnly`；`internal/services/admin/ai_hitl_test.go::TestStartCampaignDraftAdminToGRPCActualSeam` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-09 Redis/Turn 状态连接/写失败→UNAVAILABLE 且在模型/工具前 fail-closed，缺失记录才 NOT_FOUND；含 fault-injection，AI 故障不影响主链路 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnCommitFailureFailsClosedWithoutHistory`；`internal/services/ai/turn_integration_test.go::TestCartDraftTurnStateErrorMapsToUnavailable` ；`internal/services/ai/turn_action_integration_test.go::TestTurnAcquireFailureFailsBeforeAgent`；`internal/services/ai/turn_action_integration_test.go::TestTurnActionSaveFailureFailsClosedBeforeHistory`；`internal/services/ai/turn_action_integration_test.go::TestStartActionLoadClaimAndDoneFailuresFailClosed`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-10 并发/race：同会话并发一胜一冲突、同草案并发确认至多一次 Cart 写入；同 turn >1 action-bearing proposal 时整个 turn 失败（无 done/history/action） | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnMultipleActionProposalsFailWholeTurn`；`internal/services/ai/turn_integration_test.go::TestTurnIdentityAndSingleFlight`；`internal/services/ai/turn_action_integration_test.go::TestAdminCampaignActionStartRequiresSameTurnAndConsumesOnce` ；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCartActionsFailWholeTurn`；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCampaignActionsFailWholeTurn`；`internal/services/cart/cart_integration_test.go::TestConfirmCartDraftConcurrentOnce`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-11 v1 不再通过 PopRecent 跨 turn/跨 session 重放 draft；无本 turn sink 不发 draft；Release 时将 SPEC-0007 AC-AIC-10 标 historical | 已验证 | test | `internal/services/ai/service_test.go::TestChatDoesNotEmitPreviousTurnRecentDraft`；`internal/services/ai/service_test.go::TestChatDoesNotEmitDraftFromToolJSONWithoutActionSink` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-12 admin Chat UI 可流式显示回答/tool/campaign draft action 与 turn/action 身份；发起审核只用同 turn_id/action_id 并接既有 Start/确认/Abort；失败无 fallback；旧 direct Start 按钮禁用，admin-web typecheck/build 及既有 Playwright E2E 同 head 两次通过 | 已验证 | test | `frontend/apps/admin-web/src/__tests__/adminAiStream.spec.ts`；`frontend/e2e/admin-ai-turn-action.spec.ts` | ai-turn-action-code-reviewer / 2026-12-20 |

### 4.3 客户记录上下文 AC（合入自 SPEC-0035）

状态、检查类型、检查引用与审查者转录自独立 CODE-REVIEW（reviewer-ai-context，2026-12-29 首轮 PASS；2026-12-30 复审 PASS）。旧 AC 未 supersede。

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

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| session `ai:sess:*` | ai-chat | 30m/20 msgs |
| rate limit | ai-chat | per user |
| usage/budget | ai-chat | per user/global |
| breaker | ai-chat | provider failure state |
| preferences/attribution | ai-chat | 非 admin |
| draft | ai-tools-hitl | chat 只转发当前 turn sink 的成功 action proposal |
| turn active/done `ai:turn:{<user>}:*` | ai-chat | active lease TTL=timeout+5s；done ≥30m；terminal commit 仅本 turn 可写 |
| campaign action `ai:action:<id>` | ai-tools-hitl | owner/admin/turn/type/draft_hash/payload/state，TTL 30m；PROPOSED→CONSUMED 原子 claim |
| customer record context（request-only `AIChatContext`） | none（不持久化） | 只通过现有用户归属的 Order/AfterSale 读路径解析；admin 忽略；不写 session/Redis/DB/业务状态 |

## 6. 接口/事件/错误

- gRPC：`Chat`（server stream）。
- 客户 `AIChatRequest` additive `AIChatContext context = 5`（`kind`/`ref`）；public `/api/v1/ai/chat` 接受 optional `context`，BFF 校验形状后转发；无 context 旧请求保持不变；admin 请求忽略 context。不新增 route/RPC/event。
- 事件：`delta` / `tool` / `error` / `attribution` / `draft` / `done`；`AIChatEvent` 新增 additive `turn_id`、`action_id`、`action_type`（draft 才有 action_id/type）。
- 错误：Unavailable（disabled/breaker/usage load/Redis 或 turn/action store 连接/写失败）、Invalid（user/message/length）、ResourceExhausted（rate/budget）、Aborted（同 user/同 session 活跃 turn 冲突）、Internal。
- 上下文错误：`InvalidArgument`（形状/类型非法）、泛化 `NotFound`（不存在或非当前用户，不泄露存在性）、`Unavailable`（依赖/Internal/Unknown/DataLoss/Unimplemented 等读取失败）；错误不回显 ref，失败在模型/session 前返回。
- `draft_cart`：存储 turn_id；Get/Complete 在既有 done 幂等后只校验 owner 与生成 turn 的 done（无当前 turn 入参；同 owner 后 turn 可确认先前成功草案）；旧 unbound/无 done fail-closed。
- admin HITL：`StartCampaignDraftRequest` 只接受 `turn_id`+`action_id`；从 `ai:action:<action_id>` 校验 owner/admin/type/turn/done、stored payload hash 与 state，原子 claim 后才创建一个 checkpoint；旧字段不 fallback，旧 unbound checkpoint 不可确认。
- 依赖：agent runner、session store、limiter、usage store、breaker、RAG/tools（通过 agent）。

## 7. 异常/恢复

- disabled/breaker：Unavailable，不调用模型。
- stream 失败：error event，不 append 不完整答案。
- session load 失败：Unavailable；append 失败：warn，答案已交付。
- 偏好加载失败：静默忽略（当前行为，待确认）。
- 客户端断开：canceled；commit 前取消不 append/done，commit 后终止不撤销 success/action。
- Redis 连接/写失败：UNAVAILABLE，fail-closed；缺失记录才 NOT_FOUND；损坏/语义冲突 CONFLICT；不得伪装 NotFound/Internal 继续写。
- 失租/迟到 turn：terminal commit CAS 拒绝，不 append/done/action；release 用 fresh context，失败由 TTL 兜底。
- 上下文读取/校验失败：fail-closed，按 §3.4/§6 错误分类，不调用模型、不读/写 session、不产生 action；defer 释放 turn；admin context 忽略。
- AI 故障：不影响主链路。

## 8. 兼容/回滚

- 事件类型 additive；新增 `turn_id`/action 字段为 additive，旧客户端可忽略；新增字段不能当授权。
- session key hash；client session_id 变化即新会话。
- 升级后旧 unbound `draft_cart`/HITL checkpoint 一律 fail-closed，必须重新生成；已确认旧记录的既有 done 幂等读取可返回原确认，不产生新写入。`PopRecent` 重放不再存在。
- 回滚：关闭 AI/停止 chat；不写业务状态；turn/action/hitl key 自然过期；不得恢复旧无 turn Start/PopRecent 旧路径，不写 DB。
- `AIChatContext`/BFF context additive；旧客户端不设置 field 5 保持原行为。回滚可移除 context 输入/服务端快照注入/storefront 入口/前端 episode，不改既有 chat/session；无数据迁移或业务状态清理。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | timeout/长度/session TTL/20 边界仍未覆盖；长度与 key 已有测试 | lead / 2026-12-31 |
| 2 | 偏好加载失败静默忽略是否契约未定 | lead / 2026-12-31 |
| 3 | usage 日切/全局并发口径未定义 | lead / 2026-12-31 |
| 4 | 失败隔离无故障注入测试 | lead / 2026-12-31 |
| 5 | 真实模型 live context eval、真实模型手工 UAT、第二客户 live 越权未运行（UAT `AI_PROVIDER=mock`；human 2026-12-30 按当前证据 Release，live 保留为 known limitation）；F3 live eval 断言与 session-reuse（sanctioned storefront 独立 episode，但服务端不强制按 context 重键 session）由 human 接受为 follow-up | lead / follow-up |

## 10. ADR

- [ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md)：入口校验/配额/熔断/会话/偏好/事件/失败隔离。
- [ADR-0001](../../docs/adr/0001-internal-trust.md)：BFF 信任边界；可选 context 只是提示，`user_id` 仍只来自访问令牌。
- [ADR-0050](../../docs/adr/0050-ai-turn-action-protocol.md)：AI Turn / turn-scoped Action v1（Release `AI-TURN-ACTION-01-R1`，2026-12-20）。
- provider 适配/模型选择归 ai-provider；不在此重复。

## 11. Backfill

- 来源：`internal/services/ai/{service,session,context,tool_stream,agent}.go`、`service_test.go`、`breaker_test.go`、`preferences_test.go`、`usage_test.go`；AI Turn/action delta 来自 `internal/services/ai/{turn,turn_action,context,service,cart_draft_store,cart_draft_tool,adk_hitl}.go`、真实 Redis 测试与 `frontend/e2e/admin-ai-turn-action.spec.ts`。
- 2026-12-30 Release `AI-CONTEXT-ASSIST-01-R1`（SPEC-0035）：客户订单/售后上下文来自 `internal/services/ai/{chat_context,service}.go`、`internal/services/gateway/ai_handlers.go`、`frontend/apps/storefront-web/{components/AiAssistant.vue,stores/aiAssistant.ts,pages/orders/[orderNo].vue,pages/after-sales/[no].vue}`、`cmd/ai-eval` 与 `deploy/eval/context-cases.yaml`；AC-AIC-15..22 状态见 §4.3。
- 置信度：中高；AC-AIC-03/07/11/12/13 未验证。
- 未知项按 §9 处理。
