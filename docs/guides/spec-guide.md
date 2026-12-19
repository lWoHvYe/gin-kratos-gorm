# Spec / Spec Kit Guide（非规范）

> 冲突以宪法/AGENTS 为准。Spec Kit 为作者工作台；不是所有 change 都走全套。

## 1. 入口

| 场景 | 用法 |
|---|---|
| 行为/契约变更 | `specify → clarify（仅 R3 高风险必做；decisions 写 Spec/ADR）→ plan → tasks → implement` |
| 已有 Spec 覆盖的实现 | 现有 Spec + 代码/测试；不重新 specify |
| bugfix | 已批 Spec 覆盖且无契约主题 → 实现；否则契约变更 |
| 探索/评估 | spike/assessment；不进入 implement |

## 2. Spec 写什么

- 目标/非目标、行为、AC、状态所有权、异常/恢复、兼容/回滚、未决。
- 不写实现机制；机制写 ADR；代码是实现。
- AC 可判定；每条 check type + check ref；不链接 evidence 文件。
- 高风险 AC 有负例/并发/oracle；没有则“未验证/有引用”。

## 3. Spec Kit 主体

- 主体：`specs/<id>/`；`spec/plan/tasks/research/data-model/contracts/quickstart/checklists` 可生成、可提交、保留结构；checklist 是 author self-check 非 gate。历史/进行中的 change-level plan/tasks 迁入所属 Spec 或归档；`docs/implementation/` 不再承载当前 plan/tasks。
- `plan` 是设计 + 交付合同（`outcome/done_when/scope/verification`）；R2 用一页 profile（最小 Technical Context，通常不生成 research/data-model/contracts/quickstart）；R3 按标准模板展开，R3 高风险必须有 `tasks`（AC→check/依赖/红 seam/负例/退出条件）。R2 可无 tasks；需完整设计才讲清应升 R3。
- `tasks` 每条带 ADR/AC 引用；Clarify 使用上游 `## Clarifications` 并把决定落到 `clarify_decisions`（human 确认后有效）；行为变更测试不是 optional；核心 seam 先红后绿，unit/precheck-only 不能代替 E2E outcome。
- `/speckit-plan` 可按需生成 Phase 0/1 组件；R2 profile 跳过它们。`/speckit-implement` 只在 plan 允许路径内做，不创建/扩展 ignore、不做无关重构；结束停在作者交接，不自标 PASS/AC/Release。
- `analyze` 只作 lint；`converge` 可选且不自动扩范围；B 为独立上下文（同模型可），不改代码/正文、不给补丁；`reviewer_model/human_spot_check` 保留。
- A-B 交接、B 输入包/审查顺序见 [`ai-coding-handoff.md`](ai-coding-handoff.md)；规范以 `AGENTS.md`/`review-task.md` 为准。

## 4. 只提交契约

- 提交 Spec/ADR/AC、接口/schema/migration、runbook、Release record、代码/测试、Spec Kit 主体（含 `spec/plan/tasks/research/data-model/contracts/quickstart/checklists`）。
- evidence/review/active board 放 `.tmp/review/<change_id>/` 或 PR/CI，不提交。
- plan/tasks 可保留；只有明确废弃/重复才删。

## 5. 回填

- 模块 Spec 用 `spec-backfill.md`；AI 模块见其 AI 节。
- 不要全仓一次性反推；一个模块一个 Spec；标 `backfilled`。

## 6. Short path

- 规范 short path 见 [`spec-short-path.md`](spec-short-path.md)；本文只写 Spec/plan/tasks 的写法。
