---
id: SPEC-0007
title: ai-chat
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.1.0
updated_at: 2026-12-20
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-20
partial_merged_from: SPEC-0032
release: AI-TURN-ACTION-01-R1
domain: ai
backfill: true
adr: [0020, 0050]
---

# SPEC-0007 — ai-chat（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

> **2026-12-20 delta merge**：已将 [SPEC-0032](../0032-ai-turn-action-protocol/spec.md)（Release `AI-TURN-ACTION-01-R1`，ADR-0050）的 AI Turn / turn-scoped Action v1 合入本 canonical 的 §3、§4.1–§4.2、§5–§8。旧 `AC-AIC-10` 标 `historical` 并由 `AI-TA-11` 承接；新增 `AI-TA-01..12`（reviewer `ai-turn-action-code-reviewer`，2026-12-20，已验证）。其余既有 AC 状态不变。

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

## 6. 接口/事件/错误

- gRPC：`Chat`（server stream）。
- 事件：`delta` / `tool` / `error` / `attribution` / `draft` / `done`；`AIChatEvent` 新增 additive `turn_id`、`action_id`、`action_type`（draft 才有 action_id/type）。
- 错误：Unavailable（disabled/breaker/usage load/Redis 或 turn/action store 连接/写失败）、Invalid（user/message/length）、ResourceExhausted（rate/budget）、Aborted（同 user/同 session 活跃 turn 冲突）、Internal。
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
- AI 故障：不影响主链路。

## 8. 兼容/回滚

- 事件类型 additive；新增 `turn_id`/action 字段为 additive，旧客户端可忽略；新增字段不能当授权。
- session key hash；client session_id 变化即新会话。
- 升级后旧 unbound `draft_cart`/HITL checkpoint 一律 fail-closed，必须重新生成；已确认旧记录的既有 done 幂等读取可返回原确认，不产生新写入。`PopRecent` 重放不再存在。
- 回滚：关闭 AI/停止 chat；不写业务状态；turn/action/hitl key 自然过期；不得恢复旧无 turn Start/PopRecent 旧路径，不写 DB。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | timeout/长度/session TTL/20 边界仍未覆盖；长度与 key 已有测试 | lead / 2026-12-31 |
| 2 | 偏好加载失败静默忽略是否契约未定 | lead / 2026-12-31 |
| 3 | usage 日切/全局并发口径未定义 | lead / 2026-12-31 |
| 4 | 失败隔离无故障注入测试 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md)：入口校验/配额/熔断/会话/偏好/事件/失败隔离。
- [ADR-0050](../../docs/adr/0050-ai-turn-action-protocol.md)：AI Turn / turn-scoped Action v1（Release `AI-TURN-ACTION-01-R1`，2026-12-20）。
- provider 适配/模型选择归 ai-provider；不在此重复。

## 11. Backfill

- 来源：`internal/services/ai/{service,session,context,tool_stream,agent}.go`、`service_test.go`、`breaker_test.go`、`preferences_test.go`、`usage_test.go`；AI Turn/action delta 来自 `internal/services/ai/{turn,turn_action,context,service,cart_draft_store,cart_draft_tool,adk_hitl}.go`、真实 Redis 测试与 `frontend/e2e/admin-ai-turn-action.spec.ts`。
- 置信度：中高；AC-AIC-03/07/11/12/13 未验证。
- 未知项按 §9 处理。
