# Historical process materials

过程材料默认不提交；历史正文保留在 git。当前树只保留仍生效的 waiver、UAT Release 记录和仍被跟踪的偏差登记，其他旧提案、QC 报告、评审证据与归档不在当前树。

- **2026-12-02（GOV-THIN-CORE-01）**：删除 140 个未被现行 Spec/ADR 引用的历史过程目录/文件；随后恢复 31 个仍属执行记录的 plan/tasks。
- **2026-12-11（GOV-HEALTH-01）**：再删除 199 个历史过程文件（archive、旧 plan/tasks、旧 threads/lead/evidence 等）。历史只留 git。
- **2026-12-15（GOV-HYGIENE-01..06）**：继续删除旧流程 stub、历史角色材料、过时 ADR/附件与旧归档；ADR 收缩为 current set，历史正文见 git。
- **2026-12-20（GOV-SPECKIT-REALIGN-01 历史收口）**：删除旧流程重定向壳、旧角色 prompt、旧 `docs/specs/` 重定向、上下文测量器、治理基线白名单和旧 workflow run/cache；治理检查改为无 allowlist 的机械检查。
- **2026-12-20（历史记录大清理）**：删除 `docs/lead`、`docs/collab/qc-reports`、`docs/archive` 中 85 个旧提案/评审/证据/归档文件；只保留 3 个 waiver、2 个 UAT Release 记录和 `docs/archive/implementation-2026/adr-0005-deviation-register.md`。
- **2026-12-31（多仓治理权威合并收尾）**：删除 `docs/ai-microservice-governance-baseline-v0.1.md`——该文是 `docs/polyrepo-governance-design-overview.md` 的派生稿，规范内容（Release Authority 澄清、契约权威三分、生产启用最低条件与六类版本事实、Agent 角色边界表、D1–D8 及时点、gin-kratos-gorm 关系）已全部并入后者并从树中收敛为单份；v0.1 原文见 `git show e0473d8:docs/ai-microservice-governance-baseline-v0.1.md`。两文档均为未来备查稿，不改变本仓现行治理。
- **2027-01-01（AI-2A P-0 中心治理仓迁入）**：`docs/polyrepo-governance-design-overview.md`（多仓治理唯一权威稿）与 `docs/proposals/ai-2a-pilot-plan.md`（2A 试点顶层方案，human 批准 D-7a/b/d 后转 Approved）整篇迁往中心治理仓 **mall-governance**（并列目录 `../mall-governance`；权威稿现居其 `governance/`，试点方案现居其 `pilots/ai-2a/`，所有权矩阵/跨仓 ADR/试点记录同仓）。本仓按 L1.8 红线**不留副本**，只留本指针；原文取回：`git show 96c0133:docs/polyrepo-governance-design-overview.md`、`git show 96c0133:docs/proposals/ai-2a-pilot-plan.md`。后续治理修订与试点记录只写 mall-governance（迁入落点 commit `db606fd7`，引用按 SHA 锁定）。本仓现行治理（Constitution v9 / AGENTS v7.2）不因迁移改变。

- **2027-01-01（AI-2A P0 步骤 4 规格迁出）**：SPEC-0006..0011、0032、0038 正文迁入 mall-ai 仓 `specs/`；本仓对应 24 个文件改为指针占位，`specs/README.md` 只登记指针行；ADR 全部留本仓 `docs/adr/`，mall-ai `docs/adr/README.md` 起册回链。原文取回：`git show c95644b:specs/<path>`。

取回历史内容：

```bash
git show <commit>:<path>          # 例如 commit 4150ace 或 565c8ec
git log --diff-filter=D -- <path>
```

现行规则只以 [AGENTS.md](../AGENTS.md)、[constitution](../.specify/memory/constitution.md)、[spec-guide](guides/spec-guide.md) 与 [high-risk-review](guides/high-risk-review.md) 为准。ADR、Spec、Release record 是决策/契约记录，不是过程证据；evidence/review 放 `.tmp/review/<change_id>/` 或 PR/CI，不提交。
