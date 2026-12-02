---
id: SPEC-0009
title: ai-provider
status: draft              # backfill；待契约 B/人类批准
version: 0.1.0
updated_at: 2026-12-02
owner: lead
change_id: AI-BACKFILL-01
approved_by: null
approved_at: null
domain: ai
backfill: true
adr: [0022]
---

# SPEC-0009 — ai-provider（as-is module contract，backfilled）

> 模块回填草案；不是 Release PASS，不声称 AC-VERIFIED。AC 状态由审查者在契约 B 更新；作者只填 `有引用/未验证`。

## 1. 目标/非目标

**目标**：定义 AI provider 选择、breaker、limiter、usage、quality、policy、preferences、feedback 的当前契约；作为后续 AI change 的基线。

**非目标**：不定义 chat 编排/工具/HITL/RAG；不定义模型质量/训练；不定义 policy 迁 RAG/DB；不采集未授权 PII。

## 2. 边界/角色

- provider：mock/deepseek adapter；配置校验；模型创建。
- breaker：失败阈值/冷却/成功复位。
- limiter：per-user rate window。
- usage：per-user/global token/cost。
- quality：admin `SearchKnowledge`。
- policy：curated FAQ 检索/格式化。
- preferences：显式偏好校验/存储/prompt/attribution。
- feedback：rating/comment/汇总。

## 3. 关键行为

### 3.1 Provider

- `mock` -> mock model（无网络，工具循环）。
- `deepseek`：API key 必填；base URL 默认 `https://api.deepseek.com`；max tokens/timeout 可配。
- unsupported -> error；缺 key -> error。
- mock model 调一次 tool 并用 tool 结果回答。

### 3.2 Breaker/Limiter/Usage

- breaker：连续失败达阈值 open；cooldown 后 half-open；success reset；open 时 chat Unavailable。
- limiter：per-user `ai:rl:<uid>` INCR+EXPIRE；超限拒绝；Redis nil -> noop；Redis error fail-closed。
- usage：UTC 日 key；tokens/cost；48h TTL；per-user/global；失败只 warn（chat）。

### 3.3 Quality/Policy/Preferences/Feedback

- quality：rag nil -> Unavailable；空 query -> Invalid；limit 默认 5/上限 8；返回 docs。
- policy：curated FAQ 关键词检索/格式化；无匹配 -> 转人工提示。
- preferences：最多 10/类、值≤40、单行、budget 合法；180d TTL；prompt/attribution；admin 不加载。
- feedback：rating ±1；comment≤500；日 list；90d；summary 上限。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-AIP-01 | provider mock/deepseek；缺 key/unsupported 失败；base URL/maxTokens/timeout | 测试 | `provider_test.go:TestDeepSeekAdapterContract`/`TestDeepSeekAdapterMissingKey` | 有引用 |
| AC-AIP-02 | mock model tool-call/answer | 测试 | `agent_test.go:TestMockAgentCallsCatalogTool` | 有引用 |
| AC-AIP-03 | breaker threshold/cooldown/success | 测试 | `breaker_test.go:TestCircuitBreakerOpensAndRecovers` | 有引用 |
| AC-AIP-04 | limiter per-user/window；Redis nil noop；Redis error fail-closed | 契约检查 | `limiter.go`；**无直接测试** | 未验证 |
| AC-AIP-05 | usage per-user/global；日 key/48h TTL | 测试 | `usage_test.go:TestRedisUsageStore`（需 Redis） | 有引用 |
| AC-AIP-06 | quality：rag nil/空 query/limit 5/上限8 | 测试 | `quality_test.go:TestSearchKnowledgeValidatesAndCapsLimit` | 有引用 |
| AC-AIP-07 | policy curated FAQ 检索/格式化 | 测试 | `tools_test.go:TestPolicyToolAnswersFromCuratedText` | 有引用 |
| AC-AIP-08 | preferences 校验/180d/prompt/attribution | 测试 | `preferences_test.go`；`preferences_integration_test.go` | 有引用 |
| AC-AIP-09 | feedback rating±1/comment≤500/日汇总 | 测试 | `feedback_test.go:TestFeedbackValidatesWithoutStorage` | 有引用 |
| AC-AIP-10 | provider/limits/usage 失败不影响 chat/主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| provider config | ai-provider | 进程配置 |
| breaker | ai-provider | in-process |
| rate limit `ai:rl:*` | ai-provider | Redis window |
| usage `ai:usage:*` | ai-provider | 日 key/48h |
| preferences `ai:prefs:*` | ai-provider | 180d |
| feedback `ai:feedback:*` | ai-provider | 90d |
| policy | ai-provider | code corpus |

## 6. 接口/事件/错误

- Go：`newChatModel`、`newCircuitBreaker`、`newLimiter`、`newUsageStore`、`SearchKnowledge`、`searchPolicy`、`preferencePrompt`、`SubmitFeedback`/`FeedbackSummary`。
- 错误：Invalid/Unavailable/Internal；provider unsupported/missing key。
- 依赖：DeepSeek/mock、Redis、RAG（quality）。

## 7. 异常/恢复

- deepseek 缺 key/unsupported：启动/构建失败；不静默 mock。
- breaker open：chat Unavailable；cooldown 后探测。
- limiter/usage Redis error：chat fail-closed；不影响主链路。
- preferences 损坏：返回空偏好（load 静默）。
- feedback Redis error：Unavailable。
- policy 无匹配：转人工提示。

## 8. 兼容/回滚

- provider/model 配置变化需重启；promptVersion 记录。
- usage/preferences/feedback key/保留期是运维契约；变化需迁移。
- breaker/limit 默认值可配置；调整不改变接口。
- policy 代码 corpus 变更需评审。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | limiter 仅 noop 测试；Redis window 无直接测试 | lead / 2026-12-31 |
| 2 | quality 已有测试；真实 RAG limit 边界仍需集成 | lead / 2026-12-31 |
| 3 | feedback 已有验证测试；Redis 汇总路径无直接测试 | lead / 2026-12-31 |
| 4 | usage 测试依赖 Redis | lead / 2026-12-31 |
| 5 | 失败隔离无故障注入 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0022](../../docs/adr/0022-ai-provider-runtime.md)：provider/breaker/limiter/usage/preferences/feedback。
- policy 迁 RAG/DB、多 provider 路由需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{provider,breaker,limiter,usage,quality,policy,preferences,feedback}.go`、`provider_test.go`/`breaker_test.go`/`usage_test.go`/`preferences_*test.go`。
- 置信度：中高；AC-AIP-04/06/09/10 未验证。
- 未知项按 §9 处理。
