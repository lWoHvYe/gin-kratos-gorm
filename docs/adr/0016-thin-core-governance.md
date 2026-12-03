# 0016 — Thin-core governance

> **Superseded by ADR-0029（GOV-V7-01）for version/process only；ADR-0029 was later superseded by GOV-AB-MIN-01 (v6.2). Gate record/§5.9.1 continues.**


| 项 | 值 |
|---|---|
| Status | Accepted 2026-12-02 |
| Deciders | Human；作者 `lead` |
| Related | GOV-THIN-CORE-01；constitution v6.0.0；AGENTS v5.0.0；review-task v2.0.0 |
| Supersedes | `docs/archive/2026-11-30-governance/review-protocol.md`；旧 QC/MEMORY/thread 流程 |

## 背景

2026-12-02 盘点：239 条 ledger / 2946 行、25 个标准 evidence、36 个 review 文件、67 个 plan/tasks 相关文件；多数过程材料没有改变决策，且与 Spec/ADR/AC 重复。R3 2/2 FAIL 后，人类指示继续完成修订并清理。

## Decision

1. 只提交契约和状态：Spec/ADR/AC、接口/schema/migration、运行契约、Release 记录、代码/测试。
2. Evidence/review/plan/tasks/active board 默认不提交；放 `.tmp/review/<change_id>/` 或 PR/CI；误提交同 change 删，不等 Release。
3. AC 不链接 evidence；只写 check type + check ref（test/contract/metric/oracle）。
4. R0–R2 最多 1 次 B；R3 最多 2 次 B（契约、代码）；2-FAIL 停。
5. 新增 G0/G1/G2；G0 仅非生产、1–2 周、一次 B；G1 补 Spec/AC/ADR/高风险 evidence。
6. Release record 写 Spec/ADR（release_id/批准人/日期/scope/AC/known limitation）；不维护历史 ledger。
7. 旧 QC/MEMORY/threads/checklists/mode prompts 退役；ADR addendum 不删，用新 ADR supersede。
8. `Spec §5.9.1 Gate record` 是允许的状态源（仅 SHADOW→ON）；审查者写当前行、Director/人类批准、作者不写；与 Release record 分开；SPEC-0002 v1.13.2 记录。

## 后果

- 仓库只保留契约/代码/运行文档；过程材料在 review 后消失。
- AC 的 provenance 靠 test/check ref；test 改名/删除时 AC 必须降级。
- 审计依赖 git history + Release record；不再有逐条 ledger/evidence 归档。
- 迁移未完成前，旧过程材料保留或移 `.tmp`；不盲删契约引用。

## 验证

- 宪法/AGENTS/review-task 行数 78/114/90；≤100/120/90。
- 新版 guides：evidence/ledger/metrics/modes/greenfield。
- 迁移计划：过程材料，后续移 `.tmp`；本 ADR 不依赖其路径。
- Post-apply review：B1–B5 已修；B1 采用 SPEC-0002 v1.13.2 §5.9.1 Gate record，并纳入宪法 19 允许状态源；最终复验 PASS 4/4。

## Release record

| 项 | 值 |
|---|---|
| release_id | GOV-THIN-CORE-01-R1 |
| approved_by | human |
| approved_at | 2026-12-02 |
| scope | 宪法 v6.0.0、AGENTS v5.0.0、review-task v2.0.0、guides |
| AC | 无（治理变更） |
| release_status | NOT RELEASE（governance live；post-apply R3 review PASS 4/4；产品 Release 未声称） |
| known_limitation | 旧 ledger/evidence/review 迁移未完成；ADR-0007 addenda 15 个未合并为 Rev 2.0（保留 historical，不删除，用新 ADR supersede）；B6 的 MIGRATION in-flight 删除风险已用 `in_flight=no`/显式路径修正，未执行 |
| rollback | 恢复 v5.0.0/v4.4.1/v1.6.1；保留 git history |
