# SPEC0002-AC-COVERAGE-RETIRE-01 R2 审查报告

- change_id: `SPEC0002-AC-COVERAGE-RETIRE-01`
- 级别 / 阶段 / 风险层: 契约变更 / Spec / R2（round 1/2）
- base: `d511ea9`; head: 工作树
- 审查对象: `specs/0002-payment-settlement-admission/spec.md`、`specs/README.md`、`docs/collab/ac-coverage.tsv` 存根、`docs/review-tracking.md` 顶部人类决定；另核对 SPEC-0001 / ADR / 历史
- **裁决: PASS（in-review 文本；最终 approved 仍待人类批准）**

## 前次 R1 blocker 复核

1. **§9 与 §15 状态陈述（已关闭）**：`spec.md:833` 已改为“状态以 `Spec §15` 当前值为准”，不再声称 AC-50/70/72 未验证；`spec.md:1071` 已把“仍为 DEFERRED/AC-REF”标为旧措辞并说明本次改为 §15 当前值。
2. **R2 / 冻结例外（已关闭）**：`docs/review-tracking.md:1-9` 有 `SPEC0002-AC-COVERAGE-RETIRE-01` 人类决定（2026-11-30 选项1、冻结例外、来源 human）；`specs/README.md:11` 有例外注记；diff 无 AC/INV/addendum/行为语义变更。
3. **change_id（已关闭）**：`spec.md:8` 为 `SPEC0002-AC-COVERAGE-RETIRE-01`，`spec.md:9` `parent_change_id: PAY-OPS-MANUAL-02`；正文 `:24` 一致，更早父仅作历史注记。
4. **正文版本/日期/状态（已关闭）**：`spec.md:4-6,22-25` 均为 `1.13.1` / `2026-11-30` / `in-review`，与 frontmatter 一致。
5. **批准元数据（已关闭）**：`approved_at` 仍为 `2026-11-29`（`:11`），无 v1.13.1 提前批准；`approved_by`（`:10`）仅注“v1.13.1 审查中”，属状态/批准元数据注记。
6. **line 997（已关闭）**：`spec.md:997` 已改为“只更新已停用 tsv 的说明并新增台账记录”，不再声称不修改 tsv。

## 核对通过

- `git diff` SPEC-0002 仅引用/版本/状态/change_id/标题/证据路径单元格；AC-72 注（`:492`）、§9（`:829`）、D-33/D-34（`:863-864`）的 MUST 目标改为 `Spec §15 验收表`，无 AC/INV/addendum/行为/状态值变化。
- §15.1 的 9 行（AC-39/41/42/47/49/56/59/64/66，`:1079,1081-1082,1087,1089,1096,1099,1104,1106`）仅去掉 `ac-coverage.tsv:<n>` 证据路径；状态/检查类型/审查者未变。
- §15 前言（`:1069`）、§15.3 前言（`:1137`）及标题/版本行中的 `ac-coverage` 均为历史/迁移来源，无 MUST/current-authority 引用。
- `SPEC-0001`、ADR、历史 tsv 归档未被本 change 修改；`docs/review-tracking.md` 中 ADR-0014 的改动属另一 change。
- `specs/README.md:8` 为 `in-review` / `1.13.1`，`:11` 写明冻结例外。
- `git diff --check` 干净；改动仅 `.md` / `.tsv`，无代码/测试。

## 冻结例外

- `docs/review-tracking.md:1-9` 单独登记 change_id，写明人类 2026-11-30 选择选项1 及“作为 v1.13 冻结基线的引用修正例外”；`specs/README.md:11` 同步。满足 `scope-cut.md` §2 例外的“单独登记 + 来源”要求；最终 `approved` 仍待人类。

## 未覆盖

- Spec 阶段不要求执行证据；未运行测试，不声称测试通过。
- 未审 `docs/review-tracking.md` 中 ADR-0014 另一 change 的实质内容。
