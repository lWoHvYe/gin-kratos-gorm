# AI-BACKFILL-01 — AI 模块回填队列

| 项 | 值 |
|---|---|
| 状态 | 完成并批准（6 份 Spec v1.0.0、ADR Accepted，2026-12-03） |
| 级别 | R2（治理/文档；不改 AI 代码） |
| 顺序 | ai-tools-hitl → ai-chat → ai-rag → ai-provider → ai-knowledge → ai-ops-brief |
| 产物 | 每个模块 `specs/<id>/spec.md` + 命中 ADR + 契约 B |
| 依据 | `docs/guides/ai-module-backfill.md`；宪法 C4；AGENTS v5.1.0.0.0 |
| 不做 | 不启动 AI 实现；不把 `internal/services/ai` 当一个模块；不提交 evidence/review |

## 启动条件

- 现行 SPEC-0002 Release；或人类明确“并行回填”。
- 先确认 `ai-tools-hitl` 写工具/HITL 边界、`ai-chat` 依赖关系。
- 回填只写 Spec/ADR/discovery。

## 模块

1. **ai-tools-hitl**（高）：工具注册、cart draft、写确认、HITL 状态机。
2. **ai-chat**（高）：Chat/SSE、会话/上下文、token budget、agent 选择。
3. **ai-rag**（中高）：索引/检索/RRF、consumer、lease、reconcile。
4. **ai-provider**（中）：DeepSeek adapter、breaker、limiter、usage。
5. **ai-knowledge**（中）：quality/policy/preferences/feedback。
6. **ai-ops-brief**（低）：ops brief、scheduler、webhook 签名。

## 估算

| 模块 | 合计 |
|---|---:|
| ai-tools-hitl | 0.5–1.5 人日 |
| ai-chat | 1–1.5 人日 |
| ai-rag | 0.5–1.5 人日 |
| ai-provider | 0.5–1 人日 |
| ai-knowledge | 0.5–1 人日 |
| ai-ops-brief | 0.5 人日 |

## 退出/停止

- 退出：每模块 Spec 契约 B PASS，AC 有 check ref 或 `未验证`，unknown 有 owner/expiry。
- 停止：写操作边界不清；`ai-chat` 依赖过深；Spec 变代码 walkthrough；现行 Release 未完成且未授权并行。
