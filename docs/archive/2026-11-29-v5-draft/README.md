# v5.0.0-draft — 核心文件修改草案

> **DRAFT / NOT EFFECTIVE。** 本目录只放提案；未修改 `.specify/memory/constitution.md`、`AGENTS.md`、`.specify/memory/review-task.md`。
> 批准后按 `REFERENCE-MAP.md` 的路径提升；在此之前任何文件都不得引用本草案为 current authority。

## 文件

| 文件 | 用途 |
|---|---|
| `constitution.v5.md` | 宪法 v5.0.0-draft：原则 + 附录；新增目标/非目标、未决标记、硬化、结构收益、上下文预算 |
| `AGENTS.v5.md` | AGENTS v5.0.0-draft：角色、流程、R0–R3、指标、引用；目标 ≤125 行 |
| `review-task.v5.md` | review-task v1.3-draft：任务书字段、R0–R3 模板、硬化检查；仅审查者加载 |
| `DIFF.md` | 与 v4.0.0 的差异、理由、风险、未决问题 |
| `REFERENCE-MAP.md` | 哪些内容从核心移到哪个引用文件 |
| `PILOT.md` | 观察期指标、停止/回滚 |
| `references/` | 草案引用文件：ledger / evidence / metrics / spec-writing / author-checklist |

## 评审顺序

1. `DIFF.md`：先看改了什么、为什么、风险。
2. `constitution.v5.md`：原则是否成立、是否有新歧义。
3. `AGENTS.v5.md`：流程是否可执行、是否仍自洽。
4. `review-task.v5.md`：审查者是否仍能独立判断。
5. `REFERENCE-MAP.md` + `references/*`：引用是否完整、是否形成第二权威。

## 提升步骤（先审后改）

1. 对草案跑独立 R2/R3 治理审查；
2. 人类批准（版本号、指标 baseline/owner、停止条件）；
3. 批准后才把 `constitution.v5.md`、`AGENTS.v5.md`、`review-task.v5.md` 替换 live；
4. 把 `references/ledger.md`、`evidence.md`、`metrics.md` 放到 `docs/guides/`；
5. 更新 `docs/checklists/author.md` 与 `docs/guides/spec-writing.md`；`spec-kit.md` 的 ADR 桥接不变；
6. 按 `PILOT.md` 观察 2 个 change（不设日历期限）。

## 未决问题

- 版本号：v5.0.0（MAJOR）还是 v4.1.0（MINOR）？本草案按 MAJOR 写，因为新增原则 21/22 与 Spec 必备项。
- 指标目标值：`PILOT.md` 只给口径，不给硬目标；目标值由人类在批准时定。
- 是否保留 `docs/guides/review-protocol.md` 作为非规范试点：本草案不引用它，避免第二套审查协议。
