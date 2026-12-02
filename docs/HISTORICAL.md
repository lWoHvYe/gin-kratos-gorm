# Historical process materials

2026-12-02 `GOV-THIN-CORE-01`（constitution v6.0.0）后，过程材料默认不提交；同日删除 140 个未被 Spec/ADR 引用的历史过程目录/文件（展开 264 个文件）；其中 31 个 `plan.md/tasks.md` 已恢复：plan/tasks 不默认删除，可保留为执行记录。
以下目录/文件是**历史过程材料**，不再更新；保留是因为 Spec/ADR 仍引用它们，直接删除会断链：

- `docs/implementation/**`（evidence/review/plan/tasks/selfcheck）
- `docs/lead/**`（历史 plan/tasks/review 包）
- `docs/collab/**`（QC reports/threads/CONVENTIONS）
- `docs/review-tracking.md`（旧 ledger）
- `specs/*/evidence/**`（旧 AC evidence）
- `docs/architect/**`、`docs/po/**`（历史角色材料；MEMORY 已删）

访问历史内容：`git show 3a4de6e:<path>`（清理前最后一个治理提交；更早的在父提交）。
新工作不要写入这些目录；evidence/review/plan/tasks 放 `.tmp/review/<change_id>/` 或 PR/CI。
契约（Spec/ADR/AC/接口/schema/migration/runbook/代码/测试）不在本清单。

剩余约 159 个过程文件（implementation 88、lead 41、qc 15、specs evidence 15）仍被 Spec/ADR 或 in-flight 引用；它们标为 historical，不新增/不改写，待引用迁移后再删。
