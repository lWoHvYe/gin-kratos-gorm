# Change flow（规范性引用）

> 本文件由 `AGENTS.md` §0 引入，是 AGENTS §2 的执行细则；与宪法/AGENTS 冲突时以二者为准。`docs/guides/spec-guide.md` 负责 Spec/plan/tasks 的写法，`author-verification.md` 负责自检，`review-task.md` 负责 B。

## R3 流程

```text
Spec+ADR
  → Clarify（仅 R3 高风险）
  → 人类确认
  → 契约 B
  → 人类批准 Spec+ADR
  → plan + tasks
  → 核心 seam 红测试
  → 实现
  → A-Preflight + 自检（R3 高风险）
  → 代码 B
  → AC/Release
```

- `Clarify` 只强制 R3 高风险；普通 R3 由契约 B 处理。`clarify_decisions` 每条：`question/decision/owner/status(open|closed)/approved_by/date`；`open` 不得进入契约 B；作者清、人类确认。
- 契约 B 检查 AC、状态所有权、兼容/回滚、未决、`clarify_decisions`，以及 Spec/ADR 的 outcome 是否可被调用方/AC 观察。
- `plan` 含 `outcome/done_when/scope/verification/deadline/blockers/follow_ups`；`tasks` 每条 AC→check/依赖/红 seam/负例/退出条件。R3 高风险必须有 tasks，R2 一页 plan 可无。
- 核心 seam 测试先写红再实现；**R3 高风险** A-Preflight 在送代码 B 前做，普通 R3 按需；A-Preflight 不是 PASS。
- 人类合入/Release；AC 只由审查者写。

## design FAIL 冻结

代码 B 首个 `design` blocker：

- 停代码；
- `tasks/plan-only` 修正可在同一代码 B 轮验证；
- 改 ADR/AC/状态所有权 → 回契约 B + 人类批准（按 2-FAIL/重开）；
- 拆 change 需非作者批准，且不 reset FAIL；
- 不得把 B1–B8 当逐条补丁清单。

## 链接

- Spec/plan/tasks：`docs/guides/spec-guide.md`
- 自检/A-Preflight：`docs/guides/author-verification.md`
- A-B 输入包：`docs/guides/ai-coding-handoff.md`
- 审查：`.specify/memory/review-task.md`
- 交付合同：`docs/guides/delivery-contract.md`
