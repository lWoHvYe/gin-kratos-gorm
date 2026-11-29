# SPEC0002-AC-COVERAGE-RETIRE-01 R1 审查报告

- change_id: `SPEC0002-AC-COVERAGE-RETIRE-01`
- 级别 / 阶段 / 风险层: 契约变更 / Spec / R1
- base: `d511ea9178735c0c022307c917fcf80593b5fd6f`; head: 工作树
- 审查对象: `specs/0002-payment-settlement-admission/spec.md`、`specs/README.md`、`docs/collab/ac-coverage.tsv`；另核对 `SPEC-0001`、ADR-0006、台账
- **裁决: FAIL**

## Blockers

1. **`spec.md:833`（事实/状态）**：§9 T5 句改写为“AC-69…72 与修订后的 AC-50/51/61/62/65/67 在 `Spec §15` 仍为 `未验证/有引用`”，与 §15.1 当前值矛盾：AC-50 为 `已验证`（`:1090`）、AC-70 为 `已验证`（`:1110`）、AC-72（后端段）为 `已验证`（`:1112`）；且未改的 §15 前言 `:1071` 仍引用旧措辞“仍为 DEFERRED/AC-REF”，该措辞已不在 §9。违反 R1 DoD“事实/引用错误阻断”与任务书“不改状态”约束。
2. **`spec.md:492,863-864` + `scope-cut.md:18-19` + `README.md:11`（冻结例外）**：diff 修改 AC-72 注记及 D-33/D-34 中的规范 MUST 目标（`ac-coverage.tsv MUST` → `Spec §15 验收表 MUST`），并非纯非规范文本；`README.md:11` 自称“不改 AC/INV/addendum/行为”并主张“引用修正例外”，但 `scope-cut.md:18-19` 只允许 **live 缺陷**或**人类产品决定**，且例外须单独登记 change_id 并写明来源；仓内无该人类决定/台账记录。作为 R1 提交亦不满足 `review-task.md:33`“规范措辞一律 R2”。
3. **`spec.md:8,24` + `AGENTS.md:101`（change_id）**：本 change 为 `SPEC0002-AC-COVERAGE-RETIRE-01`（`README.md:11`），但规范 frontmatter 与正文表仍为 `PAY-OPS-MANUAL-02`；违反“一次变更一个 / 登记后不改、不复用”，并与 v1.12 引用同步另设 `SPEC-0002-REF-SYNC-01` 的先例不一致。
4. **`spec.md:22-25`（版本）**：正文“版本/日期/change_id/状态”行仍为 `v1.13`、`2026-11-29`、`PAY-OPS-MANUAL-02`、`已批准（approved v1.13）`，与 frontmatter `1.13.1`/`2026-11-30` 及 `README.md:8` 的 1.13.1 不一致；违反宪法 5（已批准 Spec 版本以 README 为准，YAML/正文为副本应一致）。
5. **`spec.md:10-11`（批准元数据）**：`approved_at: 2026-11-30` 与 `approved_by` 的“2026-11-30 PATCH 引用修正”声称 PATCH 已获批准，但台账顶部仍是 ADR-0014、无本 change 批准记录；批准状态只在台账（宪法 5），且人类批准点在审查之后（宪法 16 / `AGENTS.md:42`）。未审先标 approved 不可核。
6. **`spec.md:997`（事实）**：改写后称“不修改……台账（`ac-coverage.tsv` 已归档，不再修改）”，但本 diff 修改了 `docs/collab/ac-coverage.tsv` 存根，且把 tsv 与台账混同；与变更实际范围矛盾。

## 核对通过

- §15.1 的 9 行（AC-39/41/42/47/49/56/59/64/66）仅证据路径由 `-（无证据；ac-coverage.tsv:<n>）` 改为 `-（无证据）`；状态、检查类型、审查者均未变。
- SPEC-0002 剩余 `ac-coverage` 提及（`:18` 标题、`:1069` §15 前言、`:1137` §15.3 前言）为历史/迁移来源，无 `MUST`/current-authority 引用（`:997` 为上述事实缺陷）。
- `SPEC-0001`（含历史引用行）、ADR-0006、台账历史未被本 change 修改；`docs/review-tracking.md` 的改动属 ADR-0014 WIP（另一 agent），不计入本 change。
- `git diff --check` 干净；改动仅 `.md`/`.tsv`，无代码/测试。

## 未覆盖

- 未对 ADR-0014 的 WIP 台账/未跟踪审查文件作实质审查。
- R1 不要求执行证据；未运行测试，不声称测试通过。
