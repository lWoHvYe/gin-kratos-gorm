# 0024 — AI knowledge, policy, preferences, and feedback surfaces

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0011；SPEC-0007；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

quality/policy/preferences/feedback 是 AI 知识面，不属于 provider 运行时；回填需固定 limit/偏好/反馈边界。

## Decision

1. **Quality**：admin `SearchKnowledge` 走 RAG；无 RAG -> Unavailable；空 query -> Invalid；limit 默认 5/上限 8。
2. **Policy**：curated FAQ 代码语料；关键词检索/格式化；无匹配转人工；不调用模型。
3. **Preferences**：显式偏好，最多 10/类、值≤40、单行、budget 合法；180d TTL；非 admin prompt/attribution；admin 不加载。
4. **Feedback**：rating±1、comment≤500、日 list、90d、summary 上限；Redis 不可用 -> Unavailable；不采集未授权 PII。
5. **Failure isolation**：知识面失败不影响 chat/主链路。

## Alternatives

- quality/policy 放 provider：否决，边界混淆；单列 ai-knowledge。
- preferences 永久保留：否决，180d TTL + 清除。
- feedback 无上限：否决，滥用；日 list/汇总上限。

## Consequences

- quality 依赖 RAG；RAG 不可用时 admin 搜索报错。
- preferences/feedback 有保留期；需合规确认。
- policy 代码语料变更需评审。

## Verification

- SPEC-0011 AC-AIK-01/02/03/04（有引用）。
- AC-AIK-05/06 未验证/known gap。
