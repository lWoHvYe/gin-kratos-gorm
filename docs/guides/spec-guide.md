# Spec / Spec Kit Guide（非规范）

> 冲突以宪法/AGENTS 为准。Spec Kit 可选；不是所有 change 都走全套。

## 1. 入口

| 场景 | 用法 |
|---|---|
| 行为/契约变更 | `specify → clarify（必要时）→ plan → tasks → implement` |
| 已有 Spec 覆盖的实现 | 现有 Spec + 代码/测试；不重新 specify |
| bugfix | 已批 Spec 覆盖且无契约主题 → 实现；否则契约变更 |
| 探索/评估 | spike/assessment；不进入 implement |

## 2. Spec 写什么

- 目标/非目标、行为、AC、状态所有权、异常/恢复、兼容/回滚、未决。
- 不写实现机制；机制写 ADR；代码是实现。
- AC 可判定；每条 check type + check ref；不链接 evidence 文件。
- 高风险 AC 有负例/并发/oracle；没有则“未验证/有引用”。

## 3. Spec Kit 主体

- `specs/<id>/spec.md`、`plan.md`、`tasks.md` 提交；`research.md/data-model.md/contracts/quickstart.md/checklists/` 如生成则保留。
- 一套 canonical；不双写 `docs/lead` 与 `specs/`。
- `plan` 输出 ADR Constraints；`tasks` 每条带 ADR 引用。
- `analyze` 只作 lint；`converge` 可选；`implement` 按阶段中止。

## 4. 只提交契约

- 提交 Spec/ADR/AC、接口/schema/migration、runbook、Release record、代码/测试、Spec Kit 主体。
- evidence/review/active board 放 `.tmp/review/<change_id>/` 或 PR/CI，不提交。
- plan/tasks 可保留；只有明确废弃/重复才删。

## 5. 回填

- 模块 Spec 用 `spec-backfill.md`；AI 模块见其 AI 节。
- 不要全仓一次性反推；一个模块一个 Spec；标 `backfilled`。
