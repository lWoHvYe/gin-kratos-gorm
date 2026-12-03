# AI 模块回填计划（下一批）

> 非规范；冲突以宪法/AGENTS 为准。当前 SPEC-0002 仍是 approved/未 Release；本计划**不启动 AI 代码/实现**，只做模块拆分/回填准备。现行 Spec Release 后再执行。

## 1. 为什么拆

`internal/services/ai` 有 41 个 Go 文件、17 个测试，不能作为一个模块回填。按**变更边界**拆成 5 个模块；每个模块一份 `specs/<id>/spec.md`。

| 模块 | 文件 | 测试 | 风险 | 边界 |
|---|---|---:|---|---|
| **ai-tools-hitl** | tools/cart_draft_tool/cart_draft_store/adk_hitl/adk_agent | 3 | **高** | 工具注册、购物车 draft、写操作确认、HITL 状态机；不负责 chat/stream/RAG |
| **ai-chat** | service/session/context/tool_stream/agent | 3（service/agent/eval） | **高** | Chat RPC/SSE、会话/上下文、token budget、admin agent 选择；调用 tools/RAG/provider |
| **ai-rag** | rag/rag_consumer/rag_reconcile/lazy_rag | 4 | 中高 | 索引/检索/RRF/消费者/租约/对账；不写 catalog 主数据 |
| **ai-provider** | provider/breaker/limiter/usage | 4 | 中 | DeepSeek adapter、熔断、限流、用量；不做 chat 编排 |
| **ai-knowledge** | quality/policy/preferences/feedback | 4 | 中 | quality/policy/preferences/feedback；不碰 provider/chat 编排 |
| **ai-ops-brief** | ops_brief/ops_brief_scheduler | 1 | 低 | 运营简报/调度/webhook 签名；不碰对话主链路 |

## 2. 顺序

1. **ai-tools-hitl**：写操作安全最高；先定“只读默认 / draft→人工确认→RPC / 身份只来自服务端 / 幂等”。
2. **ai-chat**：对话主链路；依赖 tools/rag/provider，必须在 tools 契约后。
3. **ai-rag**：索引/检索/消费者；依赖 catalog 事件，边界清晰。
4. **ai-provider**：模型适配/熔断/限流/用量；横向能力。
5. **ai-knowledge**：quality/policy/preferences/feedback；依赖 RAG/chat 边界。
6. **ai-ops-brief**：低风险，可最后。

## 3. 每个模块的非目标

- **ai-tools-hitl**：不定义 chat SSE/模型；不定义 RAG；不直接写 order/payment；写操作只通过 draft + 人工确认 + 既有 RPC。
- **ai-chat**：不定义工具实现；不定义 RAG 索引；不定义模型供应商协议。
- **ai-rag**：不定义 catalog 主数据写入；不定义 checkout；不把投影当权威。
- **ai-provider**：不定义业务工具/对话；不定义 quality/policy/preferences/feedback（归 ai-knowledge）。
- **ai-knowledge**：不定义 provider/chat 编排；只做知识面/偏好/反馈。
- **ai-ops-brief**：不定义对话/工具；只做简报/调度/签名。

## 4. 必须延续的 AI 不变量（宪法 C4）

- AI 故障不影响浏览/下单/支付/结算主链路。
- 写操作：draft → 人工确认 → RPC；AI 不得直接写。
- 身份只来自服务端；AI 工具默认只读。
- Mesh 显式 ALLOW；RAG 索引版本化。
- 模型/工具失败 fail-closed 或降级，不静默成功。

## 5. 回填步骤（每个模块）

1. discovery：边界/行为/状态所有权/接口/测试/未知项。
2. 写 `specs/<id>/spec.md`：as-is + AC + known gaps；标 `backfilled`。
3. ADR：写操作/HITL/索引版本/供应商选择等不可逆决策；否则“无 ADR + 理由”。
4. 契约 B：审 Spec/ADR；不审实现。
5. 通过后作为 baseline；后续 change 用 Spec Kit `specify/plan/tasks/implement` 做 delta。

## 6. 启动条件

- 现行 SPEC-0002 Release（或人类明确并行）。
- 先确认 `ai-tools-hitl` 的写工具/HITL 边界和 `ai-chat` 的依赖关系。
- 不先动 AI 代码；回填只写 Spec/ADR/discovery。

## 7. 估算（初估）

| 模块 | discovery | spec | 契约 B | 合计 |
|---|---:|---:|---:|---:|
| ai-tools-hitl | 2–3h | 2–4h | 1–2h | 0.5–1.5 人日 |
| ai-chat | 2–3h | 3–4h | 1–2h | 1–1.5 人日 |
| ai-rag | 2–3h | 2–3h | 1–2h | 0.5–1.5 人日 |
| ai-provider | 1–2h | 1–2h | 1h | 0.5–1 人日 |
| ai-knowledge | 1–2h | 1–2h | 1h | 0.5–1 人日 |
| ai-ops-brief | 1h | 1h | 1h | 0.5 人日 |

## 8. 停止/调整

- 如果 `ai-tools-hitl` 发现写操作边界不清，先停，补 ADR/人类裁决。
- 如果 `ai-chat` 依赖 tools/rag 过深，先拆依赖 Spec，不强行一个大 Spec。
- 如果回填变成代码 walkthrough，停，回到行为/AC。
