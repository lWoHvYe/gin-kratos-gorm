# REFERENCES — 社区经验与我们借什么

> 外部内容按“证据/观点”使用，不当作规则；本仓 v4.1 仍是最终依据。

## 1. 单上下文多角色（A-B 的直接依据）

**cursor-agent-team: A Multi-Role, Single-Conversation Framework**（Hu, 2026, Zenodo preprint）
- 主张：传统 MAS 在 agent handoff 时出现 **context loss / identity fragmentation**；用**单 conversation 内切换角色**降低 handoff，设计目标叫 **Minimal Handoff**；用 AOP 管理 persona 一致性，用 Spec-Script loop 保证确定性。
- 借：A 单上下文切 mode；artifact/规则驱动；不拆 chat。
- 不借/注意：preprint，未同行评审；没有独立 reviewer，不能替代 B；单上下文有膨胀/串味风险。
- URL: https://zenodo.org/records/18605311

## 2. 多 Agent 的边界（为什么不全量 MAS）

**Anthropic, Building effective agents**
- 主张：先用最简单方案；workflow vs agent；prompt chaining/routing/orchestrator-workers/evaluator-optimizer；复杂度只在可证明收益时增加。
- 借：A-B 是更简单的 hybrid；B 是 evaluator，不是新角色。
- URL: https://www.anthropic.com/research/building-effective-agents

**Anthropic, How we built our multi-agent research system**
- 主张：research 多 agent 在内部 eval 比单 agent 高 90.2%，但 token 约 15×；**大多数 coding 任务没有那么多可并行子任务**，且 agent 间实时协调/委派不成熟；共享 context/强依赖任务不适合多 agent。
- 借：不把 coding/治理拆成多 chat；subagent 只做隔离/并行。
- URL: https://www.anthropic.com/research/multi-agent-research-system

**Why Do Multi-Agent LLM Systems Fail? (MAST)**
- 主张：1600+ traces，14 种失败模式，3 类：system design / inter-agent misalignment / task verification。
- 借：A-B 失败检查表（handoff loss、role bleed、验证不足）。
- URL: https://arxiv.org/abs/2503.13657

## 3. 上下文工程（A 怎么不爆）

**Anthropic, Effective context engineering for AI agents**
- 主张：context 是有限注意力预算；context rot；长任务用 compaction、structured note-taking、sub-agent；子 agent 输出写文件系统，避免“game of telephone”。
- 借：context packet、compact、artifact handoff；B 只拿原文/指针。
- 注意：压缩会丢细节；契约仍以 Spec/ADR 原文为准。
- URL: https://www.anthropic.com/research/effective-context-engineering-for-ai-agents

## 4. 单模型多角色/编排

**Meta-Prompting**（Suzgun & Kalai, 2024）
- 主张：一个 LM 当 conductor，按需调用同一 LM 的“expert”实例；报告比 standard prompting +17.1%、dynamic expert +17.3%、multipersona +15.2%。
- 借：mode 编排、conductor 汇总；角色是脚手架，不是知识来源。
- 注意：任务特定；同一模型仍有共同盲点；不能替代 B。
- URL: https://arxiv.org/abs/2401.12954

## 5. 框架层：handoff 是上下文决策

**LangGraph Supervisor**
- 主张：中心 supervisor + 专业 agent；handoff tools；默认传 full message history，可用 `output_mode` 控制；建议用 tools 直接实现 supervisor 以控制 context。
- 借：handoff 要显式设计；不能默认全量历史。
- 注意：框架复杂度；我们不引入新依赖。
- URL: https://pypi.org/project/langgraph-supervisor/

**OpenAI Agents SDK — orchestration/handoffs**
- 主张：manager pattern vs handoffs；交接什么 context 是核心设计。
- 借：handoff 是 context 决策，不是“换个 agent 名字”。
- URL: https://developers.openai.com/api/docs/guides/agents/orchestration

## 6. 结论

社区证据更支持：
- **A 单上下文多角色**（连续性、Minimal Handoff）；
- **B 独立上下文**（避免自审）；
- **handoff 走 artifact/指针**（避免 telephone）；
- **不要为角色齐全拆多 chat**（coding 不适合 MAS）。

这些是**外部证据/观点**，不是本仓规则；R0–R3 的 mode 矩阵是**我们的综合设计**，没有单一来源规定它；是否采纳由 `PILOT.md` 的 4 个 change（R0/R1/R2/R3）决定。
