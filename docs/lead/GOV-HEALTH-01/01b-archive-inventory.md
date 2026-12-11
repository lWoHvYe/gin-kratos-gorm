# 01b 归档 inventory（只读）

> 2026-12-11；**本文件是删除前快照**，基于 HEAD `6839f2b` + 工作树（01a、01b 检查器）。
> **2026-12-11 更新（C 档已执行）**：已删除 199 个历史文件；下列路径多数已不存在；明细见 `01b-delete-manifest.tsv`。剩余：implementation 51、lead 40、collab 18、archive 2、specs evidence 1、docs 根 29 个 md。
> owner 除路径已写明者外为 **TBD**（默认 lead），需 B/人类确认；引用数来自 `specs/**/*.md` + `docs/adr/**/*.md` 的文本包含，不等于完整反链。

## 1. 总量

| 区域 | 顶层项 | 文件 | 被引用文件 | 说明 |
|---|---:|---:|---:|---|
| `docs/implementation` | 53 | 145 | 8 | 6 个 active/in-flight；68 个 plan/tasks；其余 historical 候选 |
| `docs/lead` | 13（含 `.DS_Store`） | 60 | 12 | 治理记录/plan；5 个现行、4 个被引用、3 个历史 |
| `docs/collab` | 7 | 24 | 8 | QC/threads/coverage；3 个 threads 目录无引用 |
| `docs/architect` | 1 | 1 | 1 | 仅 README；历史角色材料 |
| `docs/po` | 2（backlog + drafts） | 5 | 1 | 历史角色材料；backlog 待确认 |
| `specs/*/evidence` | 3 个 Spec | 15 | 0 | SPEC-0001/0002/0003；历史 evidence，按 AGENTS §6 不再新增 |
| `docs/*.md` | 33 | 33 | — | 23 现行、7 历史候选、3 已退役/归档 |

## 2. `docs/implementation`（53 项 / 145 文件）

**active/in-flight（6 项 / 45 文件；owner 确认前不移动）**

| 路径 | 文件 | 引用 | 依据 | 动作 |
|---|---:|---:|---|---|
| `LINT-BASELINE-01` | 9 | 0 | HISTORICAL 列为 in-flight | keep |
| `OPS-TOOL-01` | 3 | 0 | HISTORICAL 列为 in-flight | keep |
| `PAY-AC58-LEDGER-02` | 8 | 0 | HISTORICAL 列为 in-flight | keep |
| `PAY-T5-01` | 19 | 0 | T5 证据；open-work 仍为 active 证据 | keep |
| `OPS-TOOL-S5` | 2 | 1 | open-work：AC 已验证、生产 Release 未做 | keep |
| `REFUND-IMPLEMENT-01` | 4 | 0 | UAT RELEASED；生产 cutover 未执行 | keep |

**被引用、移动前需 redirect（5 项）**

| 路径 | 引用 | 引用方（示例） |
|---|---:|---|
| `PAY-AC50-REVIEW-01-selfcheck.md` | 1 | ADR-0007 addendum ac50-nowaybill |
| `PAY-AC58-CHAIN-02` | 1 | ADR-0014 review |
| `PAY-SETTLE-01-R0.3-selfcheck.md` | 2 | ADR-0007 r03-ac27、SPEC-0001 |
| `PAY-SETTLE-01-T2-selfcheck.md` | 1 | ADR-0007 legacy-release |
| `adr-0005-deviation-register.md` | 2 | ADR-0006、SPEC-0001 |

**historical 候选（其余 47 项 / 100 文件）**

- 68 个 `plan.md/tasks.md`：按 HISTORICAL 保留为执行记录，**不归档**；其中 9 个在 active 目录，59 个在 historical 目录。
- 其余 41 个过程文件（evidence/review/selfcheck/QC）是归档候选；移动前检查上表引用。
- 注意：HISTORICAL 写“31 个 plan/tasks 已恢复”，当前实际 68 个；移动前先对账，不要把恢复的 31 个误当 historical。

## 3. `docs/lead`（12 项内容 / 60 文件，含本文件与预算表）

| 路径 | 状态 | 引用 | 动作 |
|---|---|---:|---|
| `GOV-AUTHOR-QUALITY-03` | 现行（AGENTS §5 来源） | 0 | keep |
| `GOV-DELIVERY-01` | 现行（宪法 v7 / ADR-0030） | 0 | keep |
| `GOV-DEV-READ-01` | 现行 | 0 | keep |
| `GOV-EXEC-BINDING-01` | 现行 | 0 | keep |
| `GOV-HEALTH-01` | 本提案草案 | 0 | keep（draft） |
| `OPS-TOOL-S5` | 被 SPEC-0002 引用 | 1 | keep/redirect |
| `PAY-AC50-REVIEW-01` | 被 ADR-0007/SPEC-0002 引用 | 3 | keep/redirect |
| `PAY-OPS-REPLAY-01` | 被 ADR-0007 addenda 引用 | 2 | keep/redirect |
| `PAY-SETTLE-01` | 被 ADR-0007/SPEC-0002 引用 | 7 | keep/redirect |
| `GOV-A-PREFLIGHT-01` | 历史试点 | 0 | historical 候选 |
| `GOV-AB-BALANCE-01` | 历史草案 | 0 | historical 候选 |
| `GOV-AUTHOR-QUALITY-01` | 历史设计 | 0 | historical 候选 |

- 治理记录（GOV-*）不要按“目录 historical”一刀切；先看 ADR/Release record 是否还引用。
- `PAY-*` 被 ADR-0007 多处引用，移动前必须 redirect 或改引用。

## 4. `docs/collab`、`docs/architect`、`docs/po`

| 区域 | 项 | 引用 | 动作 |
|---|---|---:|---|
| `docs/collab/CONVENTIONS.md` | 历史协作约定 | 5 | keep/redirect |
| `docs/collab/ac-baseline.txt` | 历史基线 | 1 | keep/redirect |
| `docs/collab/ac-coverage.tsv` | 历史 AC 覆盖 | 3 | keep/redirect |
| `docs/collab/qc-reports/` | QC 报告 | 6 | keep/redirect |
| `docs/collab/{architect-developer,developer-reviewer,po-architect}/` | threads | 0 | 归档候选（无引用） |
| `docs/architect/README.md` | 历史角色 | 1 | keep/redirect（ADR-0006） |
| `docs/po/backlog.md` + `drafts/` | 历史角色 | 1 | 先确认是否仍 active；否则归档 + redirect |

## 5. `specs/*/evidence`（15 文件）

- SPEC-0001（AC-27 系列）、SPEC-0002（PAY-OPS-MANUAL-02）、SPEC-0003（errcode-01）。
- 均为历史 evidence；AGENTS §6 明确 evidence 不再提交，**不要**搬进 `docs/archive/` 造成“归档即提交”的错觉；保留现状，待 B/人类决定是否删或转 `.tmp`。
- 任何移动都会破坏旧 AC 的证据引用；先确认无 Spec/ADR 引用。

## 6. `docs/` 根（33 个 md）

**现行 keep（23）**：`access`、`ai-design`、`ai-eval`、`ai-hardening-review`、`ai-rag-rollback`、`ai-roadmap`、`architecture-baseline`、`architecture`、`contracts`、`demo-data`、`development`、`dtm`、`etcd-config`、`frontend-plan`、`istio-ambient`、`kratos-v3`、`open-work`、`ops`、`ownership`、`production-ha`、`roadmap-status`、`seckill-design`、`HISTORICAL`。

**历史候选（7）**：`ext-review.md`、`ext-review-1123.md`、`ext-review-1123-triage.md`、`c-warehouse-review.md`、`cost-reduction-proposal.md`、`phase-legacy-cleanup-and-optimization-plan.md`、`architecture-review.md`。

**已退役/归档（3）**：`review-tracking.md`（456KB / 2468 非空行，历史 ledger，保留 redirect，不删）、`review-tracking-archive.md`、`handoff.md`（已停用 stub）。

- 引用最多的根文档：`ops.md`（17）、`review-tracking.md`（10）、`contracts.md`（5）、`architecture-baseline.md`（2）、`development.md`（1）、`ext-review.md`（1）。移动这些必须先 redirect。
- `open-work.md`、`roadmap-status.md` 是视图，不是历史过程材料；保留。

## 7. 建议批次（只读计划，不是执行）

1. **B0（无引用、低风险）**：`docs/collab/*/threads` → archive；确认无 Spec/ADR 引用。
2. **B1（implementation 历史过程）**：47 个 historical 项中，排除 59 个 plan/tasks 和 5 个被引用项；只移 41 个 evidence/review/selfcheck 类文件；active 6 项不动。
3. **B2（lead 历史）**：`GOV-A-PREFLIGHT-01`、`GOV-AB-BALANCE-01`、`GOV-AUTHOR-QUALITY-01`；`PAY-*` 先 redirect。
4. **B3（docs 根）**：7 个历史候选；`review-tracking`/`handoff` 保留 redirect。
5. **B4（specs evidence）**：暂不动；等 B/人类决定，避免“归档 evidence”。

## 8. 阻塞与待确认

- 16 个 Spec/ADR 文件引用 `docs/implementation|lead|collab|architect|po`；任何移动都要 redirect 或改引用。
- active 6 项需 owner 确认；`REFUND-IMPLEMENT-01` 的“生产 cutover 未执行”是否仍算 active。
- HISTORICAL 的 31 个恢复 plan/tasks 与当前 68 个不一致，先对账。
- 本 inventory 的引用是文本包含，可能漏反链；移动前用 `make governance-check` + 人工复核。
- 本文件本身在 `docs/lead/GOV-HEALTH-01/`，不参与归档。
