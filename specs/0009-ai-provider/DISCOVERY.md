# 0009 ai-provider — discovery（不是契约）

> 状态：discovery；未批准。边界：`internal/services/ai/{provider,breaker,limiter,usage,quality,policy,preferences,feedback}.go`；不覆盖 chat/tools/HITL/RAG。

## 1. 边界/角色

- provider：mock/deepseek adapter；缺 key/unsupported 失败；base URL/max tokens/timeout。
- breaker：连续失败阈值/cooldown/success reset。
- limiter：per-user rate window；Redis 不可用 fail-closed（chat 层）。
- usage：per-user/global token/cost；日 key/48h TTL。
- quality：admin `SearchKnowledge`（RAG limit/default/cap）。
- policy：curated FAQ 检索/格式化。
- preferences：用户显式偏好（10/40/单行/budget），180d TTL，prompt/attribution。
- feedback：rating±1/comment≤500/日 list/汇总。
- 不负责：chat 编排、工具/HITL、RAG 索引。

## 2. 状态/所有权

| 数据 | 所有者 | 说明 |
|---|---|---|
| provider config | ai-provider | provider/model/key/base/max/timeout |
| breaker | ai-provider | in-process |
| rate limit `ai:rl:*` | ai-provider | Redis window |
| usage `ai:usage:*` | ai-provider | 日 key/48h |
| preferences `ai:prefs:*` | ai-provider | 180d |
| feedback `ai:feedback:*` | ai-provider | 90d |
| policy | ai-provider | code corpus |

## 3. 候选 AC

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| AIP-01 | provider selection mock/deepseek；缺 key/unsupported 失败；base URL 默认/maxTokens/timeout | `provider_test.go:TestDeepSeekAdapterContract`/`TestDeepSeekAdapterMissingKey` | 有引用 |
| AIP-02 | mock model tool-call/answer | `agent_test.go:TestMockAgentCallsCatalogTool` | 有引用 |
| AIP-03 | breaker threshold/cooldown/success | `breaker_test.go:TestCircuitBreakerOpensAndRecovers` | 有引用 |
| AIP-04 | limiter per-user/window；Redis nil -> noop；Redis error fail-closed | `limiter.go`；**无直接测试** | 未验证 |
| AIP-05 | usage per-user/global；日 key/48h TTL | `usage_test.go:TestRedisUsageStore`（需 Redis） | 有引用（环境依赖） |
| AIP-06 | quality SearchKnowledge：rag nil -> Unavailable；空 query -> Invalid；limit 默认5/上限8 | `quality.go`；**无直接测试** | 未验证 |
| AIP-07 | policy curated FAQ 检索/格式化 | `tools_test.go:TestPolicyToolAnswersFromCuratedText` | 有引用 |
| AIP-08 | preferences 校验/180d/prompt/attribution | `preferences_test.go`/`preferences_integration_test.go` | 有引用 |
| AIP-09 | feedback rating±1/comment≤500/日汇总 | `feedback.go`；**无直接测试** | 未验证 |
| AIP-10 | provider/limits/usage 失败不影响 chat/主链路降级 | 架构不变量；**无测试** | 未验证 |

## 4. 未知/待裁决

- breaker 阈值/cooldown 的正式取值（当前默认 5/60s，chat 另有 5/1m）。
- limiter window/limit 的正式值（默认 20/10m）。
- usage 日切按 UTC；全局并发口径。
- preferences 180d 保留/清除的合规口径。
- feedback 是否只 admin 可读；comment 过滤/PII。
- policy 是否迁 RAG/DB。

## 5. ADR 触发

- provider 选择/无 key fail-closed、breaker/limiter/usage、preferences 保留、feedback PII。
- 若把 policy 迁 RAG/DB，另立 ADR。

## 6. 下一步

1. 确认 unknown。
2. 写 `specs/0009-ai-provider/spec.md`；契约 B。
