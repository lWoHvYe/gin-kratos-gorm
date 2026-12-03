---
id: SPEC-0007
title: ai-chat
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.0.0
updated_at: 2026-12-03
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
domain: ai
backfill: true
adr: [0020]
---

# SPEC-0007 — ai-chat（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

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

### 3.2 熔断/流

- breaker open -> Unavailable；stream failure -> error event；success reset。
- 事件：delta/tool/error；空答案 -> error；客户端断开 -> canceled。
- 完成后 append user/assistant 到 session；append 失败只 warn。
- 非 admin 偏好 prompt + attribution；空偏好不发送；admin 不加载偏好。
- draft：tool sink 或 `PopRecent`；drafts=nil 时转发 tool JSON。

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
| AC-AIC-10 | draft 事件：sink/recent；drafts=nil 转发 tool JSON | 测试 | `service_test.go:TestChatEmitsDraftEventFromDraftCartTool` | 有引用 |
| AC-AIC-11 | usage 记录 prompt/completion/cost；失败只 warn | 契约检查 | **无 chat 直接测试**（仅 usage store 测试） | 未验证 |
| AC-AIC-12 | AI 失败不影响浏览/下单/支付主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |
| AC-AIC-13 | session_id 默认/截断 64 | 契约检查 | `service.go:sessionID`；**无直接测试** | 未验证 |
| AC-AIC-14 | session key 稳定且按 user 隔离 | 测试 | `chat_validation_test.go:TestSessionKeyIsScopedAndStable` | 有引用 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| session `ai:sess:*` | ai-chat | 30m/20 msgs |
| rate limit | ai-chat | per user |
| usage/budget | ai-chat | per user/global |
| breaker | ai-chat | provider failure state |
| preferences/attribution | ai-chat | 非 admin |
| draft | ai-tools-hitl | chat 只转发 |

## 6. 接口/事件/错误

- gRPC：`Chat`（server stream）。
- 事件：`delta` / `tool` / `error` / `attribution` / `draft` / `done`。
- 错误：Unavailable（disabled/breaker/usage load）、Invalid（user/message/length）、ResourceExhausted（rate/budget）、Internal。
- 依赖：agent runner、session store、limiter、usage store、breaker、RAG/tools（通过 agent）。

## 7. 异常/恢复

- disabled/breaker：Unavailable，不调用模型。
- stream 失败：error event，不 append 不完整答案。
- session load 失败：Unavailable；append 失败：warn，答案已交付。
- 偏好加载失败：静默忽略（当前行为，待确认）。
- 客户端断开：canceled，不继续发送。
- AI 故障：不影响主链路。

## 8. 兼容/回滚

- 事件类型 additive；新增事件需客户端兼容。
- session key hash；client session_id 变化即新会话。
- 回滚：关闭 AI/停止 chat；不写业务状态；session 自然过期。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | timeout/长度/session TTL/20 边界仍未覆盖；长度与 key 已有测试 | lead / 2026-12-31 |
| 2 | 偏好加载失败静默忽略是否契约未定 | lead / 2026-12-31 |
| 3 | usage 日切/全局并发口径未定义 | lead / 2026-12-31 |
| 4 | 失败隔离无故障注入测试 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md)：入口校验/配额/熔断/会话/偏好/事件/失败隔离。
- provider 适配/模型选择归 ai-provider；不在此重复。

## 11. Backfill

- 来源：`internal/services/ai/{service,session,context,tool_stream,agent}.go`、`service_test.go`、`breaker_test.go`、`preferences_test.go`、`usage_test.go`。
- 置信度：中高；AC-AIC-03/07/11/12/13 未验证。
- 未知项按 §9 处理。
