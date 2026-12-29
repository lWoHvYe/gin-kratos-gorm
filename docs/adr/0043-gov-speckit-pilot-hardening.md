# 0043 — GOV-SPECKIT-FLOW-02：pilot 后的 Clarify 确认、前置自查与范围检查

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20（B 重开轮 SCOPED-PASS at a37861e；human 接受）** |
| Change ID | `GOV-SPECKIT-FLOW-02` |
| Tier | 治理语义变更（流程/模板/脚本；不改产品行为） |
| Base | `8a7652b` |
| Deciders | human（2026-12-20 已接受 B SCOPED-PASS 并批准 Release） |
| B | R1 FAIL（688a459）→ human 重开 → **SCOPED-PASS 2026-12-19**（`reviewer-gov-flow02-01`，head `a37861e`，无 blocker） |
| Release | **GOV-SPECKIT-FLOW-02-R1 — human approved 2026-12-20** |
| Related | [ADR-0041](0041-speckit-author-workbench.md)、GOV-SPECKIT-FLOW-02 proposal（历史记录已移出当前树，git history） |

## 目标 / 指标 / 停止

- 目标：把 INV-44 pilot 的可预防失分（已确认 Clarify 文本被改写、contract B 前缺少作者自查、错误分类和假绿测试、越 scope 修改）变成可机械检查或规范约束。
- 指标（下一次 R3 高风险 pilot）：0 次因为已确认 Clarify 文本悄改而造成的 contract B 记录不一致；contract B 前 author precheck 与 Clarify 摘要检查均有真实运行记录；code B 不再发现可预防的测试假绿/边界越界（真实设计缺陷例外）；allowed_paths 检查不出现“0 changed files 即通过”。
- 停止：若新 gate 在下一轮导致误停或明显延迟，先停扩展、回看流程设计；若连续两个 pilot 没有减少 `author_preventable` blocker，按 GOV-AUTHOR-QUALITY-03 停止扩容。

## 背景

`INV-44-MULTI-01` pilot 走通到 code-level Release，但两次契约 B FAIL、一次 code B FAIL 暴露了四类可预防问题：Clarify 文本改写后沿用旧 human 确认；contract B 前没有强制性的作者自查；多 item 负例只测首项、部分负例是前置 quota 造成的假绿；实现中改了 `allowed_paths` 之外的看板。详见 proposal 与 `docs/open-work.md` 当前的 INV-44 记录。

## 决策

1. **Clarify 最终文本要被确认，而不是只确认原问题答复。** `gov-speckit` 在 `author-apply-clarify` 后新增 `human-clarify-text-confirm` gate；gate 后 `check_clarify_closed.py --record-approval` 将整个 Clarifications 节（表全部列和节内文字）的摘要写 `.tmp/review/<change_id>/CLARIFY-APPROVED.json`。在 contract B 前与 plan 前重验 `--approval`，不匹配则停。后续若节内文本实质改动，必须重新过 gate/新记录，不得沿用旧 `approved_by/date`；摘要不覆盖 Spec 其他章节。
2. **R3 高风险 contract B 前必须有 Author Pre-Contract Check。** `.tmp/review/<change_id>/AUTHOR-PRECHECK.md` 按 `docs/guides/author-precheck-template.md` 填写；`scripts/check_author_precheck.py` 检查必需章节存在，workflow 作为 contract B 前硬检查。它是作者自检输入，不是 B，不能写 AC。
3. **测试真实性规则上移为规范。** 负例必须断言错误分类（如 permanent/DLQ）、状态不变、执行器/副作用调用数为 0；多 item/batch 必须覆盖非首项；测试必须命中目标分支，不能只靠 `err != nil` 或更早 quota/guard 的拒绝。核心 seam 先红；反向变异只能补充，不能冒充红先行。
4. **实现范围由 plan 机械检查。** `scripts/check_allowed_paths.py` 解析 plan 的 `scope.allowed_paths/forbidden_paths`；workflow 在 implement 之后、A-Preflight 之前检查。看板/索引若在允许路径外，不得顺手改。

## 不变项

- 不改 `INV-44-MULTI-01` 的 Spec/AC/ADR/Release，不否定已完成的 code-level Release。
- 不改三owner/AC 状态权限；不改人工门与 B 分离；不把 checklist 当 gate；不新增角色/状态。
- `gov-speckit` 仍要求已有 `specs/<id>/spec.md`，仍不调用 specify、不读 feature.json。
- 不改变产品行为、无 migration/proto。

## 验证

- `python3 scripts/test_check_clarify_closed.py`、`test_check_author_precheck.py`、`test_check_allowed_paths.py`（本变更新增的负例/摘要 roundtrip）。
- `specify workflow info gov-speckit` → v0.3.0、17 top-level steps；python `WorkflowEngine().load_workflow('gov-speckit')` 后 `WorkflowEngine().validate(wf)==[]`。
- 尚未真实 headless 运行 v0.3.0（需下一次 pilot；本变更不声称 workflow 自动化通过）。

## B / human 记录

- R1（head 688a459）FAIL：allowed_paths 以 B 审查 base/head 空跑；preset plan 标题被解析器拒绝；另有非阻断 N1–N8。作者修复 B1/B2 与 N1/N3/N4/N6/N7；N2/N5 作为已声明局限。
- human 裁决重开一次；R2（head a37861e）**SCOPED-PASS**（`reviewer-gov-flow02-01`，无 blocker）。残余非阻断：capture HEAD 不含未提交 plan/tasks；ADR/gate 文案曾写“表摘要”（已对齐整节）；precheck 仅查标题；allowed_paths 读工作树 plan。
- 2026-12-20 human 接受 SCOPED-PASS 并批准 Release：本次只落地治理流程/模板/脚本，不改产品。

## 后果 / 回滚

- 高风险流程多一个 human 文本确认 gate 与两个摘要 recheck；作者需在 contract B 前维护 `AUTHOR-PRECHECK.md`。
- 回滚方式：撤回本 change 的 workflow/preset/scripts/docs commit；已生成的历史 `.tmp` 记录不属于产品证据。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SPECKIT-FLOW-02-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | GOV-SPECKIT-FLOW-02 治理调整（Clarify 文本确认/摘要、Author Pre-Contract Check、测试真实性规则、allowed_paths 检查；workflow v0.3.0 / preset 0.4.1） |
| AC | 无（治理变更，无产品 AC）；B 重开轮 SCOPED-PASS at a37861e |
| known_limitation | precheck 只查必需章存在；allowed_paths 读工作树 plan（可被 implement 改宽）；Clarify 摘要只覆盖第一个 Clarifications 节；capture 是 HEAD 不含未提交 plan/tasks（需提交或把 specs/<id>/ 列入 allowed_paths）；gov-speckit v0.3.0 未真实 headless 运行；human_spot_check not_run |
| rollback | 回退本 change 的 workflow/preset/scripts/docs commit；无需迁移；ADR 不删，必要时 supersede |

## Addendum（2026-12-29）

- 人类 2026-12-29 确认：本 ADR 的 `author_preventable` 停止条件及其引用的 `GOV-AUTHOR-QUALITY-03` 随决策 1/2/4 的过程控制被 ADR-0045 移除，属于**有意退役**，不恢复；上方停止条件仅作历史记录，不再作为现行判据。
- `author_preventable` / `prevention_mechanism` 诊断字段不再要求新增；既有本地审查报告中的标注保留为历史记录。ADR-0043 决策 3 的测试真实性规则仍保留。
