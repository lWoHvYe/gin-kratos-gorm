# Spec / Spec Kit Guide（非规范）

> 冲突以宪法/AGENTS 为准。Spec Kit 可选；不是所有 change 都走全套。

## 1. 入口

| 场景 | 用法 |
|---|---|
| 行为/契约变更 | `specify → clarify（R3 高风险/未决必做；decisions 写 Spec/ADR）→ plan → tasks → implement` |
| 已有 Spec 覆盖的实现 | 现有 Spec + 代码/测试；不重新 specify |
| bugfix | 已批 Spec 覆盖且无契约主题 → 实现；否则契约变更 |
| 探索/评估 | spike/assessment；不进入 implement |

## 2. Spec 写什么

- 目标/非目标、行为、AC、状态所有权、异常/恢复、兼容/回滚、未决。
- 不写实现机制；机制写 ADR；代码是实现。
- AC 可判定；每条 check type + check ref；不链接 evidence 文件。
- 高风险 AC 有负例/并发/oracle；没有则“未验证/有引用”。

## 3. Spec Kit 主体

- 主体：`specs/<id>/spec.md`；feature-level plan/tasks 在 `specs/<id>/`，change-level plan/tasks 在 `docs/implementation/<change_id>/`；一套 canonical，不双写。
- `plan` 是交付合同（`outcome/done_when/scope/verification`），不是设计文档；R2 一页即可。R3 高风险必须有 `tasks`（AC→check/依赖/红 seam/负例/退出条件）；R2 可无 tasks。
- `tasks` 每条带 ADR/AC 引用；Clarify decisions 写 Spec/ADR（无 ADR 时 Spec 的 Clarify 记录）；行为变更测试不是 optional；核心 seam 先红后绿，unit/precheck-only 不能代替 E2E outcome。
- `/speckit-plan` 默认不生成 Phase 0/1；`/speckit-implement` 不做 ignore/目录整理/无关重构。
- `analyze` 只作 lint；`converge` 可选；`implement` 按阶段中止。
- A-B 交接、B 输入包/审查顺序见 [`ai-coding-handoff.md`](ai-coding-handoff.md)；规范以 `AGENTS.md`/`review-task.md` 为准。

## 4. 只提交契约

- 提交 Spec/ADR/AC、接口/schema/migration、runbook、Release record、代码/测试、Spec Kit 主体。
- evidence/review/active board 放 `.tmp/review/<change_id>/` 或 PR/CI，不提交。
- plan/tasks 可保留；只有明确废弃/重复才删。

## 5. 回填

- 模块 Spec 用 `spec-backfill.md`；AI 模块见其 AI 节。
- 不要全仓一次性反推；一个模块一个 Spec；标 `backfilled`。

## 6. Short path（覆盖 skill 默认）

- R2 只写一页 plan；R3 高风险必须有 tasks；不生成 Phase 0/1 的 research/data-model/contracts/quickstart（R3 按需）。
- `speckit-tasks` 的 “tests optional” 不适用本仓：行为变更必须有测试/验证任务。
- `speckit-implement` 不得顺手创建/扩展 ignore 文件、整理目录或做无关重构；这些记 follow-up。
