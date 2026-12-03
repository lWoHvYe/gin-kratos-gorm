---
id: SPEC-0011
title: ai-knowledge
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.0.0
updated_at: 2026-12-03
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
domain: ai
backfill: true
adr: [0024]
---

# SPEC-0011 — ai-knowledge（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

## 1. 目标/非目标

**目标**：定义 AI 知识面的 quality（admin SearchKnowledge）、policy（curated FAQ）、preferences（显式偏好）、feedback（评分/汇总）当前契约。

**非目标**：不定义 chat 编排/工具/HITL/RAG 索引/provider；不定义模型训练；不采集未授权 PII。

## 2. 边界/角色

- quality：admin `SearchKnowledge`；RAG limit/default/cap；无 RAG -> Unavailable。
- policy：curated FAQ 关键词检索/格式化；无匹配转人工提示。
- preferences：显式偏好校验/存储/prompt/attribution；非 admin。
- feedback：rating±1/comment≤500/日 list/汇总。
- 不负责：chat 编排、工具/HITL、RAG 构建、provider。

## 3. 关键行为

### 3.1 Quality/Policy

- quality：rag nil -> Unavailable；空 query -> Invalid；limit 默认 5/上限 8；返回 docs。
- policy：关键词检索；格式化；无匹配 -> 转人工提示。

### 3.2 Preferences

- 最多 10/类；值≤40；单行；budget 合法；180d TTL；prompt/attribution；admin 不加载。

### 3.3 Feedback

- rating ±1；comment≤500；日 list；90d；summary 上限；Redis 不可用 -> Unavailable。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-AIK-01 | quality：rag nil/空 query/limit 5/上限8 | 测试 | `quality_test.go:TestSearchKnowledgeValidatesAndCapsLimit` | 有引用 |
| AC-AIK-02 | policy curated FAQ 检索/格式化 | 测试 | `tools_test.go:TestPolicyToolAnswersFromCuratedText` | 有引用 |
| AC-AIK-03 | preferences 校验/180d/prompt/attribution | 测试 | `preferences_test.go`；`preferences_integration_test.go` | 有引用 |
| AC-AIK-04 | feedback rating±1/comment≤500 校验 | 测试 | `feedback_test.go:TestFeedbackValidatesWithoutStorage` | 有引用 |
| AC-AIK-05 | 知识面失败不影响 chat/主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |
| AC-AIK-06 | feedback Redis 日 list/90d/summary 上限 | 契约检查 | `feedback.go`；**无直接测试** | 未验证 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| quality | ai-knowledge | RAG search admin |
| policy | ai-knowledge | code corpus |
| preferences `ai:prefs:*` | ai-knowledge | 180d |
| feedback `ai:feedback:*` | ai-knowledge | 90d |

## 6. 接口/事件/错误

- Go/gRPC：`SearchKnowledge`、`searchPolicy`、`preferencePrompt`、`SubmitFeedback`/`FeedbackSummary`。
- 错误：Invalid/Unavailable/Internal；无 RAG/Redis。
- 依赖：RAG、Redis。

## 7. 异常/恢复

- rag nil/不可用：Unavailable；不阻断 chat 主链路。
- preferences 损坏：返回空偏好。
- feedback Redis error：Unavailable。
- policy 无匹配：转人工提示。

## 8. 兼容/回滚

- preference/feedback key/保留期是运维契约；变化需迁移。
- policy 代码 corpus 变更需评审。
- quality limit 上限 8；变化需兼容客户端。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | feedback Redis 汇总路径无直接测试 | lead / 2026-12-31 |
| 2 | preferences 真实 Redis 集成仅条件跑 | lead / 2026-12-31 |
| 3 | 知识面失败隔离无故障注入 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0024](../../docs/adr/0024-ai-knowledge-surfaces.md)：quality/policy/preferences/feedback。
- policy 迁 RAG/DB、多 provider 路由需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{quality,policy,preferences,feedback}.go`、`quality_test.go`/`feedback_test.go`/`preferences_*test.go`。
- 置信度：中高；AC-AIK-05/06 未验证。
