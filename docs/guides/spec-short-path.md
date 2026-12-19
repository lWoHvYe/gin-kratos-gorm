# Spec Kit 作者工作台规则（规范性引用）

> 由 AGENTS §7 引入；覆盖 skill 默认；冲突以 AGENTS/宪法为准。

- 标准布局：`specs/<id>/` 是唯一作者工作区；`spec/plan/tasks/research/data-model/contracts/quickstart/checklists` 可生成、可提交。checklists 是 author self-check，不是 gate；evidence/review 仍放 `.tmp/review/<change_id>/`。
- 历史/进行中的 change-level plan/tasks 迁入所属 Spec 或归档；`docs/implementation/` 不再承载当前 plan/tasks，不留双份或永久例外。
- R2 用一页 plan profile：`outcome/done_when/scope/verification/deadline/blockers/follow_ups`、ADR Constraints、最小 Technical Context、改动路径/顺序/负例；通常不生成 research/data-model/contracts/quickstart。需要完整设计才说得清时按 R3。R3 用标准模板按需展开，高风险追加 `baseline_impact/stop_conditions/AC→check` 等。
- `speckit-tasks` 的 “tests optional” 不适用本仓：行为变更必须有测试/验证任务；核心 seam 先红后绿，unit/precheck-only 不能代替 E2E outcome。
- `speckit-implement` 只在 plan 允许的路径和 outcome 内执行；不创建/扩展 ignore、不整理目录、不做无关重构；结束停在作者交接，不自标 PASS/AC/Release。
- Clarify 可使用上游 `## Clarifications`；决定写 `clarify_decisions`（question/decision/owner/status/approved_by/date），author 清、human 确认；open 不进契约 B；正式 Clarify 只对 R3 高风险，非正式追问不限。
- 每次用 `SPECIFY_FEATURE_DIRECTORY` 指定目标；不得沿用旧 `feature.json` 把 plan 写进旧 Spec。
- `gov-speckit`（v0.3.0）起点是已存在的 `specs/<id>/spec.md`，入口 `spec_dir` 必填；它不调用 specify、不读 feature.json。新 feature 由作者先用 `/speckit-specify` 在显式目录创建；已批准 Spec 只人工更新 delta。plan/tasks/implement 用同一个 `spec_dir`。
- `gov-speckit` v0.3.0 的 R3 高风险门：Clarify 经 human 最终文本确认后记录 `CLARIFY-APPROVED.json` 摘要并在 contract B/plan 前重验；contract B 前必须有按模板填写的 `AUTHOR-PRECHECK.md`；实现后、A-Preflight 前检查 diff 是否在 plan `allowed_paths` 内（`scripts/check_allowed_paths.py`）。
- 走 `gov-speckit` 时，契约/代码 B 前分别准备 `.tmp/review/<change_id>/B-CONTRACT-TASK.md` 与 `B-CODE-TASK.md`（review-task §0）；缺 taskbook 或缺必需输入时 B 应 FAIL（B_INPUT_MISSING），不得猜测。R3 高风险 author-clarify 写 `CLARIFY.md`/Spec Clarifications，人类确认后 `check_clarify_closed.py` 必须无 open。
- `analyze` 只作 lint；`converge` 可选且不得自动扩范围；B 为独立上下文（同模型可），不改代码/正文、不给补丁，记 `reviewer_model/human_spot_check`。
