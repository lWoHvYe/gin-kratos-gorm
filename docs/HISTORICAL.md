# Historical process materials

2026-12-02 `GOV-THIN-CORE-01`（constitution v6.0.0）后，过程材料默认不提交；同日删除 140 个未被 Spec/ADR 引用的历史过程目录/文件（展开 264 个文件）；其中 31 个 `plan.md/tasks.md` 已恢复。

**2026-12-11 `GOV-HEALTH-01` 01b（人类裁决 C）**：再删除 199 个历史过程文件：60 archive + 58 历史 plan/tasks + 36 implementation 其他 + 6 threads + 21 lead 历史 + 3 docs 根历史 + 14 旧 evidence + 1 旧 ledger archive。**历史只保留在 git history（`git show 6839f2b:<path>`）**；不再按“目录 historical”默认保留。明细见 `docs/lead/GOV-HEALTH-01/01b-delete-manifest.tsv`。

**2026-12-15 `GOV-HYGIENE-02`**：删除 17 个历史/过程文件：`docs/ai-eval.md`、`docs/demo-data.md`、`docs/convert/{README.md,proposal_20261130_gov.md}`、`docs/collab/qc-reports/{README.md,QC-PAY-OPS-REPLAY-01-DESIGN.md,REV-PAY-SETTLE-01-T5-P3B.md,REV-PAY-SETTLE-01-T5-AC60.md,REV-PAY-SETTLE-01-T3.2.md,REV-PAY-SETTLE-01-R0.2-R2.md}`、`docs/spec-backfill/{SPEC-BACKFILL-01,AI-BACKFILL-01}`（6 文件）、根 `Spec.md`。历史正文在 `git show 565c8ec:<path>`。`docs/review-tracking.md` 保留路径但正文替换为 RETIRED stub（历史正文 `git show 565c8ec:docs/review-tracking.md`）；保留 `docs/ai-roadmap.md`/`docs/ai-hardening-review.md`（仍被 `docs/open-work.md` 链接）。

**2026-12-15 `GOV-HYGIENE-03`**：删除 `docs/architect/README.md` 与 `docs/po/{backlog.md,drafts/*.md}`（6 文件，历史角色材料）；历史正文在 `git show 565c8ec:<path>`。`docs/collab/`、`docs/ext-review*.md` 仍被 Active Spec/ADR/基线引用，保留。

保留的 process/active 例外：

- `docs/implementation/`：2026-12-19 已按 GOV-SPECKIT-FLOW-01 迁空；剩余 37 个历史 evidence/selfcheck 文件归档在 `docs/archive/implementation-2026/`（去掉 `evidence` 路径段），不再有 active/in-flight。
- `docs/lead/`：现行治理记录（`GOV-AUTHOR-QUALITY-03`、`GOV-DELIVERY-01`、`GOV-DEV-READ-01`、`GOV-EXEC-BINDING-01`、`GOV-HEALTH-01`）+ 4 个被引用的 `PAY-*`/`OPS-TOOL-S5` + `GOV-AB-BALANCE-01` 的 2 个被 active evidence 引用的文件。
- `docs/collab/`：`CONVENTIONS.md`、`ac-baseline.txt`、`ac-coverage.tsv`、`qc-reports/`（被引用）；threads 已删。
- `docs/review-tracking.md`（仅 RETIRED stub；历史正文在 `git show 565c8ec:docs/review-tracking.md`）与 `docs/handoff.md`（retired stub）保留；`docs/review-tracking-archive.md` 已删。
- `specs/0003-business-error-codes/evidence/errcode-01/review.md`（被 SPEC-0003 引用）；其余 specs evidence 已删。
- `docs/architect/**`、`docs/po/**`：历史角色材料；2026-12-15 GOV-HYGIENE-03 已删除（6 文件）。
- 被 ADR/active evidence 引用的 4 个历史文件保留：`docs/c-warehouse-review.md`、`docs/ext-review-1123-triage.md`、`docs/lead/GOV-AB-BALANCE-01/{C5-LINT-PLAN,HUMAN-DECISION}.md`。

访问历史内容：`git show 6839f2b:<path>`（删除前 HEAD；更早的在父提交）。
新工作不要写入历史目录；Spec Kit 工作统一用 `specs/<id>/`（plan/tasks/research/data-model/contracts/quickstart/checklists 可提交，见 AGENTS §7）；evidence/review 放 `.tmp/review/<change_id>/` 或 PR/CI；`docs/implementation/` 只作迁移/归档来源。
契约（Spec/ADR/AC/接口/schema/migration/runbook/代码/测试）不在本清单。

2026-12-15 快照：implementation 38、lead 36、collab 14、archive 2、specs evidence 1、docs 根 20 个 md；ADR 35；无 RETIRED stub；`docs/architect`/`docs/po`/`docs/spec-backfill`/`docs/convert` 0。2026-12-19 GOV-SPECKIT-FLOW-01 后 implementation 迁空，archive implementation 37，ADR 36。


**2026-12-15 `GOV-HYGIENE-04`**：把根历史来源降为 RETIRED stub（`architecture-baseline`、`architecture-review`、`ext-review`、`ext-review-1123-triage`、`c-warehouse-review`）；删除 `docs/collab/{ac-baseline.txt,ac-coverage.tsv}`（`CONVENTIONS.md` 留 stub）；删除 42 个 `docs/implementation` 历史 plan/task（保留 evidence 与仍被引用的文件）；删除 14 个 `docs/lead/PAY-*` 历史 plan（保留 GOV-*/UAT/被引用文件）；恢复 5 个仍被 active SPEC-0002/ADR-0007 引用的 QC 证据。历史正文统一 `git show 565c8ec:<path>`。


**2026-12-15 `GOV-HYGIENE-05`**：删除全部 RETIRED stub（`architecture-baseline`、`architecture-review`、`ext-review`、`ext-review-1123-triage`、`c-warehouse-review`、`review-tracking`、`handoff`、`CONVENTIONS`）；并清理了 README、development、SPEC-0001/0002、ADR-0002/0003/0005/0006/0007、services/open-work 中的历史链接（ADR 仅做 link maintenance，不改决策）。历史正文统一 `git show 565c8ec:<path>`；当前树不再保留历史 entry/stub。


**2026-12-15 `GOV-HYGIENE-06`**：删除 25 个 non-current ADR/addendum（16 historical/superseded/withdrawn + 6 draft + 3 unclassified）；ADR 从 60 收缩为 **35 个 current**，其中 ADR-0007 保留 4 个 current set；更新 ADR 索引、ADR-0007 历史 supersede 链接、SPEC-0003 链接（link maintenance，不改决策）；历史正文在 `git show 565c8ec:<path>`。

**2026-12-20 `GOV-SPECKIT-REALIGN-01` 历史收口**：删除旧流程重定向壳（r3-flow、preflight-r3-high-risk、author-verification、author-precheck-template、ai-coding-handoff、spec-short-path、change-flow、`review-task.md`）、6 个旧角色 prompt、`docs/specs/` 重定向、`scripts/context_report.py`、`scripts/governance_baseline.txt` 与旧 workflow run/cache 生成目录；治理检查不再保留历史断链 allowlist。历史正文见 git；ADR/Spec/Release 与 lead 决策记录不作现行流程规则。

**2026-12-20 历史记录大清理**：继续删除 `docs/lead`、`docs/collab/qc-reports`、`docs/archive` 中 86 个旧提案/评审/证据/归档文件；只保留 3 个仍生效 waiver、2 个 UAT Release 记录和 `docs/archive/implementation-2026/adr-0005-deviation-register.md`（仍被 `docs/open-work.md` 跟踪）。现行 ADR/Spec/Release 与留在 `docs/lead` 的 waiver/UAT 记录不在此次删除范围。
