# 0007 ai-chat — discovery（不是契约）

> 状态：discovery；未批准。边界：`internal/services/ai/{service,session,context,tool_stream,agent}.go`；不覆盖 tools/HITL、RAG、provider 适配实现。

## 1. 边界/角色

- Chat gRPC/SSE：校验、限流、预算、熔断、会话、偏好、agent 选择、流事件。
- 工具调用由 agent 执行；本模块定义 chat 如何把 tool/delta/error/attribution/draft/done 事件写给客户端。
- 身份只来自请求 context；admin 请求选 admin agent，不加载用户偏好。
- 不负责：工具实现/HITL、RAG 索引、provider/breaker 实现细节（只消费接口）。

## 2. 状态/所有权

| 数据 | 所有者 | 说明 |
|---|---|---|
| session `ai:sess:<uid>:<hash>` | ai-chat | 30m TTL，最多 20 msgs |
| rate limit | ai-chat/limiter | per user |
| usage/budget | ai-chat/usageStore | per user/global |
| breaker | ai-chat | provider failure cooldown |
| preferences | ai-chat/preferences | 非 admin；attribution |
| draft event | ai-tools-hitl | chat 只转发 |

## 3. 候选 AC

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| AIC-01 | disabled -> Unavailable；user/message 空 -> Invalid；rate limit -> ResourceExhausted | `service_test.go:TestChatRejectsDisabledRateLimitedAndInvalid` | 有引用 |
| AIC-02 | message >2000 runes -> Invalid；session_id 默认/截断 64 | `service.go:maxMessageRunes/64`；**无直接测试** | 未验证 |
| AIC-03 | 请求超时 120s | `service.go:streamTimeout`；**无直接测试** | 未验证 |
| AIC-04 | daily/global token budget -> ResourceExhausted；usage load 失败 -> Unavailable | `service_test.go:TestChatRejectsExhaustedTokenBudget`；`usage_test.go` | 有引用 |
| AIC-05 | breaker open -> Unavailable；stream failure -> error event；success reset | `breaker_test.go:TestCircuitBreakerOpensAndRecovers`；`service_test.go:TestChatSendsErrorEventWhenModelFails` | 有引用 |
| AIC-06 | 流事件 delta/tool/error/done；empty answer -> error | `service_test.go:TestChatStreamsDeltasAndPersistsTurn`/`TestChatSendsErrorEventWhenModelFails` | 有引用 |
| AIC-07 | 会话 load/append；20 msgs/30m；append 失败不影响已交付答案 | `session.go`；**无直接测试** | 未验证 |
| AIC-08 | admin 请求选 admin agent；不加载用户偏好 | `service_test.go:TestChatSelectsAdminAgent` | 有引用 |
| AIC-09 | 非 admin 偏好 prompt/attribution；空偏好不发送 | `preferences_test.go`；`preferences_integration_test.go` | 有引用 |
| AIC-10 | draft 事件：tool sink 或 recent draft；drafts=nil 时 tool JSON | `service_test.go:TestChatEmitsDraftEventFromDraftCartTool` | 有引用 |
| AIC-11 | usage 记录 prompt/completion/cost；失败只 warn | `usage_test.go`；**无 chat 直接测试** | 未验证 |
| AIC-12 | AI 失败不影响浏览/下单/支付主链路 | 架构不变量；**无测试** | 未验证 |

## 4. 未知/待裁决

- session store 的 Redis 故障是 fail-closed 还是降级为空历史？当前 load 失败 -> Unavailable。
- 偏好加载失败当前静默忽略；是否作为契约？
- breaker failure/success 的计数窗口/冷却时间；provider 章节。
- usage 预算的日切/全局并发口径。
- stream 取消/客户端断开的 metric 语义。

## 5. ADR 触发

- chat 编排/失败隔离/预算/熔断/会话/偏好；是否需要新 ADR。
- provider 适配/模型选择归 ai-provider；不在此重复。

## 6. 下一步

1. 确认 unknown。
2. 写 `specs/0007-ai-chat/spec.md`；契约 B。
