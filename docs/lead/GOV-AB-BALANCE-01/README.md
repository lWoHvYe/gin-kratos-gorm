# GOV-AB-BALANCE-01 — 审查包

| 项 | 值 |
|---|---|
| 状态 | draft 完成，待独立审查；Live 未动 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（本目录；`MANIFEST.sha256`） |
| 送审方式 | 一次送审，三个 artifact 分开裁决（人类 2026-11-30 决定，不按条拆轮次） |

## 审查对象

| # | change_id | 级别/层 | 文件 |
|---|---|---|---|
| A | GOV-AB-BALANCE-01 | 治理 / R3 | `draft/constitution.v5.0.0.md`、`draft/AGENTS.v4.4.0.md`、`draft/review-task.v1.6.0.md` |
| B | LINT-BASELINE-01 | 实现 / R2（plan） | `C5-LINT-PLAN.md`（人类已批准工具变更） |
| C | GOV-AB-SYNC-01 | 非规范同步 / R0 | `C6-SYNC.md` |

## 支撑材料

- `proposal.md`：目标/非目标、C1–C8、冲突裁决、指标/停止/回滚、invariant map。
- `MODEL.md`：治理模型表、invariant map、矛盾清单、可达性。
- `BASELINE.md`：预落地 baseline 与数据缺口。
- `DIFF.md`：live vs draft 改动位置。
- `DRAFT.patch`：live -> draft 的 unified diff（只读审阅用，不作为 `git apply` 补丁）。
- `SELF-CHECK.md`：作者自检（不是独立审查）。
- `REVIEW-TASK.md`：给审查者的任务书与输出要求。
- `MANIFEST.sha256`：artifact 哈希。

## 审查顺序

1. 先独立读 live 宪法/AGENTS/review-task、台账顶部；再读草案与 proposal。
2. 按 `REVIEW-TASK.md` 的三个任务书分开裁决。
3. 报告写到 `REVIEW.md`；不改 live 文件/台账/代码。
4. 作者按关闭判据修；人类批准后才落到 live。

## 不做什么

- 不在本目录改 live 规范文件。
- 不把 C5/C6 混进 R3 治理裁决；分开给结论。
- 不把作者自检当证据。
