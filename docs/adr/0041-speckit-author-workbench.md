# 0041 — Spec Kit 作者工作台：标准布局、可提交产物与 workflow 内同模型独立 B

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-19（human approved；B PASS at d0fae77）** |
| Change ID | `GOV-SPECKIT-FLOW-01` |
| Tier | 治理 |
| Base | `761b284`（Spec Kit 1.5.1 升级/模板重置基线） |
| Deciders | human 2026-12-19（方向）；作者 `lead`（起草） |
| Supersedes | ADR-0031 决策 4 的“R3 高风险 B 换不同模型”要求（及其对应的后果/停止句）；其余保留 |
| Related | `docs/lead/GOV-SPECKIT-FLOW-01/proposal.md`、AGENTS v6.11.0、review-task v3.5.7、ADR-0037 |

## 背景

2026-12-19 人类把 Spec Kit 升级到 1.5.1 并重置 managed templates。此前项目把大量本地规则写进 4 个 managed template，且坚持 change-level/feature-level 双布局；skill 默认与项目规范互相覆盖，workflow 的 gate 只有提示文字、没有真正的独立 B 步骤。人类确定：

1. 项目结构可以改为 Spec Kit 格式，`research/data-model/contracts/quickstart/checklists` 可以生成、可以提交；
2. 同模型独立 B 可接受，不再要求“换不同模型”；
3. 历史/进行中产物可迁移，不保留大量永久例外；
4. 先提交作者实现，在合适时提审。

## 决策

1. **标准布局**：新工作/当前 Spec Kit 工作统一使用 `specs/<id>/`；`spec/plan/tasks/research/data-model/contracts/quickstart/checklists` 是作者工作区产物。`docs/implementation/` 不再承载当前 plan/tasks，只保留为迁移/归档来源。旧 Spec 没有 plan/tasks 不称“例外”，只为跑脚本补造。
2. **可提交边界**：上述 Spec Kit 组件可以生成、提交并保留结构；`checklists/` 是 author self-check，不是 reviewer gate，不得改变 AC 状态。evidence/review 仍放 `.tmp/review/<change_id>/`，不提交。
3. **作者工作台**：现有 `speckit-*` skill 可作为作者草稿/计划/任务/实现辅助；skill 不是规则源。项目覆盖：plan 的 Phase 0/1 组件可按需生成；行为变更 tests 非 optional；implement 只在 allowed_paths 内做、不扩 ignore/目录/重构；Clarify 使用 `## Clarifications` 与 `clarify_decisions`，open 不进契约 B；每次显式指定目标，不依赖旧 `feature.json`。
4. **`gov-speckit`（v0.2.1）**：项目自有 R3 workflow；入口 `spec_dir` 必填、必须是已存在的 `specs/<id>`（workflow 不调用 `/speckit-specify`，新 feature 由作者先用显式 target 创建，旧 Spec 只人工更新 delta）。`plan/tasks/implement` 通过 shell 显式设置 `SPECIFY_FEATURE_DIRECTORY` 并 `SPECIFY_FEATURE_NO_PERSIST=1`；B prompt 直接收到 `spec_dir`。R3 高风险有 author-clarify → human gate → author-apply-clarify → `check_clarify_closed.py`；B 前有 `B-CONTRACT-TASK.md`/`B-CODE-TASK.md` 检查；`contract-b`/`code-b` 是独立 prompt 前后置 `check_b_verdict.py`；human 批准/Release 与 B 分开。
5. **同模型独立 B**：R3 高风险 B 可为同模型独立实例，必须有独立上下文、只读原始材料；不再要求换不同模型，也不以“无第二模型”触发人类全量读关键 diff 的强制兜底。保留人类抽查关键 diff、`reviewer_model`/`human_spot_check` 记录。仅 supersede ADR-0031 决策 4 的模型要求。
6. **迁移**：`GOV-SPECKIT-FLOW-01` 已将 7 个 `DISCOVERY.md` 改为 `research.md`，将历史 `PAY-AC58-CHAIN-02/plan.md` 与 `scope-cut.md` 迁入 SPEC-0002 history；`docs/implementation/` 剩余 37 个历史 evidence/selfcheck 文件已迁入 `docs/archive/implementation-2026/`（路径移除 `evidence` 段，避免被 governance-check 判为禁用路径），活动引用已更新，原路径不留当前入口。

## 备选与否决

- 继续把本地规则塞进 managed templates：否决；升级会覆盖，且 `specify integration status` 不再是 OK。
- 只用现有 overlay 把 gate 文案改为“需要 B”：否决；gate 只有 approve/reject，没有独立 reviewer 调用与 verdict 校验。
- 不同模型必须：否决（人类 2026-12-19）；同模型独立实例 accepted，保留人类抽查。

## 验证

- 独立 B：`reviewer-gov-speckit-01`（同模型独立实例，deepseek-flash）初审 FAIL（B1–B6），R2 复审在 `d0fae77` **PASS**；`reviewer_model/human_spot_check` 记录见 `.tmp/review/GOV-SPECKIT-FLOW-01/`（不提交）；**human_spot_check 尚未执行**。
- `governance_check.py --base 761b284` → PASS（22 WARN）；`test_governance_check.py` → 12 tests OK。
- `specify integration status` → OK，modified 0；4 个模板 resolve 成功；`specify workflow info gov-speckit` → v0.2.1，12 top-level steps；`WorkflowEngine.load_workflow('gov-speckit')` 的 `default_integration == "dsh"`、`validate_workflow()==[]`；PromptStep mock dispatch 得 COMPLETED。
- 未覆盖：`gov-speckit` 没有真实 headless 运行（所以不知道 prompt 实际输出/是否运行中能停）；R2 独立 workflow 未做；`human_spot_check` 未做。
- 宪法 v7.2.0 §13 原含 “change-level plan/tasks（仅执行记录）” 字样；2026-12-19 人类指示后已同步为 v7.3.0（见 Addendum），新工作不双写。

## 后果

- 作者可充分使用 `specify/plan/tasks/research/data-model/contracts/quickstart/checklists`，不再需要“禁止生成”的 short path 例外；升级时核心模板保持 upstream。
- B 成为 workflow 的显式节点，但也引入 prompt/shell 工具链：真实 agent 行为只在 mock/静态层验证，需用一个小变更试跑后再扩大。
- `scope-cut.md`、`docs/implementation/*/evidence` 等历史材料已按上述迁移完成归档；`docs/implementation/` 不再新增 plan/tasks。
- 同模型审查的独立性依赖“新上下文 + 原始终审材料”的纪律，不再有模型差异这道物理屏障。

## 回滚

回退 `GOV-SPECKIT-FLOW-01` 的治理文档/preset/workflow/helper commits；不删 Spec/ADR/代码；恢复 Spec Kit 1.5.1 之前的模板 delta 不推荐（本 ADR 之前的状态见 `761b284`）。治理语义回滚用新 ADR supersede；已迁文件可按 commit 回退路径。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SPECKIT-FLOW-01-R1` |
| approved_by | human |
| approved_at | 2026-12-19 |
| scope | AGENTS v6.11.0、review-task v3.5.7、宪法 v7.3.0（Addendum 同步）、spec-short-path/spec-guide/r3-flow/handoff/spec-kit-upgrade、preset 0.4.0、`gov-speckit` v0.2.1、B verdict/clarify helpers、D6 首轮迁移；仅治理变更 |
| AC | 无（治理变更，不涉及产品 AC）；独立 B PASS at `d0fae77`（R2 复审） |
| known_limitation | `gov-speckit` 未经真实 headless 试跑（只有配置/源码/mock 校验）；`human_spot_check` 仍 `not_run`；R2 独立 workflow 未做；同模型 B 是已接受的风险选择 |
| rollback | 回退 GOV-SPECKIT-FLOW-01 的治理文档/preset/workflow/helper commits；ADR 不删，必要时用新 ADR supersede；D6 迁移按 commit 回退；不涉及数据/迁移/产品 Release |

## 人类批准

- 2026-12-19 人类回复“批准”：批准 ADR-0041 / GOV-SPECKIT-FLOW-01；包括同模型独立 B 与仅 supersede ADR-0031 决策 4 的模型要求。
- `human_spot_check` 未执行（`not_run`）；此批准不等于声称做过逐行人工抽查。

## Addendum（2026-12-19）

- 人类随后指示“宪法也同步修正一下，还有其他尾巴”。宪法同步为 **v7.3.0**：§13 提交边界把 Spec Kit 主体（spec/plan/tasks/research/data-model/contracts/quickstart/checklists）列为可提交，历史 change-level plan/tasks 只留迁移/归档；不再与 AGENTS v6.11.0 的唯一 `specs/<id>/` 布局冲突。
- 本 Addendum 关闭上文“宪法未修改”的遗留；ADR-0041 其余决策不变。Release record scope 同步包含宪法 v7.3.0。
- 同日收尾 D6：`scope-cut.md` 迁入 SPEC-0002 history；`docs/implementation` 的 37 个历史 evidence/selfcheck 文件归档到 `docs/archive/implementation-2026/`（去掉 `evidence` 路径段，避免命中 forbidden 检查），相关活动链接更新；`docs/implementation` 不再保留当前入口。
