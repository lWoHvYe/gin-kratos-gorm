# Historical process materials

2026-12-02 `GOV-THIN-CORE-01`（constitution v6.0.0）后，过程材料默认不提交；同日删除 140 个未被 Spec/ADR 引用的历史过程目录/文件（展开 264 个文件）；其中 31 个 `plan.md/tasks.md` 已恢复：plan/tasks 不默认删除，可保留为执行记录。
以下目录/文件**并非全部 historical**：已 Release 的部分是历史；`LINT-BASELINE-01`、`OPS-TOOL-01`、`PAY-AC58-LEDGER-02` 及 active SPEC-0002 evidence 仍是 in-flight/active，保留至 Release/迁移。历史部分保留是因为 Spec/ADR 仍引用它们，直接删除会断链：

- `docs/implementation/**`（evidence/review/plan/tasks/selfcheck）
- `docs/lead/**`（历史 plan/tasks/review 包）
- `docs/collab/**`（QC reports/threads/CONVENTIONS）
- `docs/review-tracking.md`（旧 ledger）
- `specs/*/evidence/**`（旧 AC evidence）
- `docs/architect/**`、`docs/po/**`（历史角色材料；MEMORY 已删）

访问历史内容：`git show 3a4de6e:<path>`（清理前最后一个治理提交；更早的在父提交）。
新工作不要写入这些目录；evidence/review 放 `.tmp/review/<change_id>/` 或 PR/CI；plan/tasks 按 AGENTS §6（Spec Kit 主体提交；ad-hoc 可保留）。
契约（Spec/ADR/AC/接口/schema/migration/runbook/代码/测试）不在本清单。

剩余约 190 个过程文件（implementation 119 = 88 historical + 31 恢复的 plan/tasks；lead 41；qc 15；specs evidence 15）；其中 31 个 plan/tasks 不是待删 historical（所以 historical 约 159）。已 Release 的部分标 historical；in-flight 部分保留为 active process，待 Release/迁移后再删。
