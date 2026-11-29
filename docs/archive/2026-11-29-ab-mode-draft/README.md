# A-B 模式草案（2026-11-29）

> **DRAFT / NOT EFFECTIVE。** 不改 `AGENTS.md`、`.specify/memory/constitution.md`、`.specify/memory/review-task.md`；不新增角色/状态。
> 本包把 **A-B** 定义为：A = 作者单上下文切 mode；B = 独立审查者；Human = 批准/合入/Release。
> 如果你指的是“单个 A 演所有角色”，本草案仍建议保留 B：没有独立上下文，就没有独立验证。

## 运行时前提

- 若运行时可切换 system prompt：优先用 system-level mode prompt。
- 若只能在同一会话追加指令：mode prompt 作为 phase instruction 注入；每次切换重述边界。
- 不要求平台支持多 agent；A-B 是编排约定，不是新框架。
- 同一模型仍有共同盲点；B 独立 + 人类批准仍是必要约束。

## 为什么做这个草案

现有 v4.1 已经是"A 作者 + B 独立审查者 + Human"，但 A 的角色切换仍是临时的：
- 没有 mode card/切换协议，容易出现 role bleed；
- 交接仍偏聊天，没有 context packet；
- B 的独立上下文是优点，不能为了"连续"合并。

社区经验支持"单上下文多角色 + 独立验证"的混合：
- `cursor-agent-team`：multi-role, single-conversation，Minimal Handoff；
- Anthropic：先用最简单方案；多 agent 适合并行研究，不适合强依赖 coding；
- MAST：多 agent 失败集中在 system design / inter-agent misalignment / verification；
- Meta-Prompting：单模型做 conductor，按需调用专家实例；
- LangGraph supervisor：显式 handoff 与 context 控制。

详见 `REFERENCES.md`。

## 文件

| 文件 | 用途 |
|---|---|
| `MODE-MATRIX.md` | R0–R3 × 变更类型 × mode 顺序；gate/card 分层 |
| `PHASE-GATES.md` | G1–G6 阶段出口 checklist；试点建议 |
| `MODE-CARDS.md` | A 的轻量/完整 modes + B 的 reviewer mode |
| `MODE-PROMPTS.md` | 可直接粘贴的 mode prompts（按 v4.1/v4.2-draft 改写） |
| `HANDOFF.md` | context packet、切换协议、compact 规则、B 的隔离 |
| `MAPPING.md` | 与归档 v3 prompts 的对应关系；哪些废弃 |
| `PILOT.md` | R0/R1/R2/R3 各 1 个 change 的观察指标、停止/回滚 |
| `REFERENCES.md` | 社区来源、借什么/不借什么 |
| `AGENTS.v4.2-draft.md` | v4.1 + §2.5 按 R0–R3 选模式 |
| `review-task.v1.4-draft.md` | v1.3 + 模式预期（非阻断） |
| `CORE-DIFF.md` | 核心上下文改动与行数 |
| `CONSTITUTION-NOTE.md` | 为什么不改宪法；可选补丁 |

## 边界

- 不新增角色：A 仍是作者，B 仍是审查者，Human 仍是批准者。
- 不新增状态：mode 不是 Spec/AC/运行状态；只记试点观察，不进台账状态字段。
- 不替代 v4.1：R0–R3、2-FAIL、独立 oracle、known limitation 全部保留。
- B 永远不共享 A 的上下文；只读 artifacts/diff。
- 试点成功后再决定是否提升为 `docs/guides/modes.md`（非规范）或更小的规则。

## 使用顺序

1. 先读 `MODE-MATRIX.md` + `PHASE-GATES.md` + `HANDOFF.md`；
2. 按 `PILOT.md` 选 R0/R1/R2/R3 各一个变更；
3. 按矩阵过该层 gate；mode cards 只在需要的层用；按 `MODE-PROMPTS.md` 在 A 内切换；
4. B 按 `review-task.md` 独立审；
5. 按 `PILOT.md` 记录；不达标回退到 v4.1 当前做法。
