---
id: SPEC-0009
title: ai-provider
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.0.0
updated_at: 2026-12-03
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
domain: ai
backfill: true
adr: [0022]
---

# SPEC-0009 — ai-provider（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

## 1. 目标/非目标

**目标**：定义 AI provider 选择、breaker、limiter、usage 的当前契约；作为后续 AI change 的基线。

**非目标**：不定义 chat 编排/工具/HITL/RAG 索引；不定义 quality/policy/preferences/feedback（见 SPEC-0011）；不定义模型训练/质量。

## 2. 边界/角色

- provider：mock/deepseek adapter；配置校验；模型创建。
- breaker：失败阈值/冷却/成功复位。
- limiter：per-user rate window。
- usage：per-user/global token/cost。
- 不负责：chat 编排、工具/HITL、RAG 索引、quality/policy/preferences/feedback。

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

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-AIP-01 | provider mock/deepseek；缺 key/unsupported 失败；base URL/maxTokens/timeout | 测试 | `provider_test.go:TestDeepSeekAdapterContract`/`TestDeepSeekAdapterMissingKey` | 有引用 |
| AC-AIP-02 | mock model tool-call/answer | 测试 | `agent_test.go:TestMockAgentCallsCatalogTool` | 有引用 |
| AC-AIP-03 | breaker threshold/cooldown/success | 测试 | `breaker_test.go:TestCircuitBreakerOpensAndRecovers` | 有引用 |
| AC-AIP-04 | limiter per-user/window；Redis nil noop；Redis error fail-closed | 契约检查 | `limiter_test.go:TestLimiterWithoutRedisIsNoop`（仅 noop）；Redis window 无测试 | 未验证 |
| AC-AIP-05 | usage per-user/global；日 key/48h TTL | 测试 | `usage_test.go:TestRedisUsageStore`（需 Redis） | 有引用 |
| AC-AIP-06 | provider/limits/usage 失败不影响 chat/主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| provider config | ai-provider | 进程配置 |
| breaker | ai-provider | in-process |
| rate limit `ai:rl:*` | ai-provider | Redis window |
| usage `ai:usage:*` | ai-provider | 日 key/48h |

## 6. 接口/事件/错误

- Go：`newChatModel`、`newCircuitBreaker`、`newLimiter`、`newUsageStore`。
- 错误：Invalid/Unavailable/Internal；provider unsupported/missing key。
- 依赖：DeepSeek/mock、Redis。

## 7. 异常/恢复

- deepseek 缺 key/unsupported：启动/构建失败；不静默 mock。
- breaker open：chat Unavailable；cooldown 后探测。
- limiter/usage Redis error：chat fail-closed；不影响主链路。
- usage 失败只 warn；不阻断已交付答案。

## 8. 兼容/回滚

- provider/model 配置变化需重启；promptVersion 记录。
- usage key/保留期是运维契约；变化需迁移。
- breaker/limit 默认值可配置；调整不改变接口。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | limiter 仅 noop 测试；Redis window 无直接测试 | lead / 2026-12-31 |
| 2 | usage 测试依赖 Redis | lead / 2026-12-31 |
| 3 | 失败隔离无故障注入 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0022](../../docs/adr/0022-ai-provider-runtime.md)：provider/breaker/limiter/usage。
- quality/policy/preferences/feedback 见 SPEC-0011/ADR-0024；多 provider 路由需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{provider,breaker,limiter,usage}.go`、`provider_test.go`/`breaker_test.go`/`usage_test.go`。
- 置信度：中高；AC-AIP-04/06 未验证。
