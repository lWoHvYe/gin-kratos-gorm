# GOV-SPECKIT-FLOW-01 — Spec Kit 标准布局 + workflow 内同模型独立 B（草案）

| 项 | 值 |
|---|---|
| change_id | `GOV-SPECKIT-FLOW-01` |
| 状态 | human 2026-12-19 批准；ADR-0041 ACCEPTED；B PASS at `d0fae77`（R2）；Release `GOV-SPECKIT-FLOW-01-R1`；后续宪法同步 v7.3.0（ADR-0041 Addendum） |
| 级别 | 治理语义变更 |
| 日期 | 2026-12-19 |
| 基线 | `62e17ab`（含 `761b284` Spec Kit 1.5.1 升级/模板重置）；D6 迁移提交后重新 pin |
| 人类方向 | 2026-12-19：结构可改 Spec Kit 格式；组件可生成、可提交；接受同模型 B；之后升级 Spec Kit 并重置模板 |
| 范围 | Spec Kit 标准布局、可提交产物、workflow 中 B 节点、同模型独立性、历史/进行中产物迁移、配套规则/模板重置后的重放 |
| 非范围 | 不新增或手改 `.dsh/skills/**`；不新增 skill/安装插件；不要求不同模型；不改产品 AC/Release；不改高风险业务不变量；初版不改宪法（2026-12-19 后续人类指示同步 v7.3.0，见 ADR-0041 Addendum） |

> 2026-12-19：Spec Kit 1.5.1 升级与模板重置已由人类完成。作者侧实现已提交（`761b284`、`62e17ab`），D6 首轮迁移已开始（`720f84f`）；B 初审 `d915048` FAIL（B1–B6），修复后 R2 复审 `682b63f` FAIL（prompt default integration），`d8f8aa8` 修复；R2 复审 **`d0fae77` PASS**。human 2026-12-19 批准 ADR-0041 / GOV-SPECKIT-FLOW-01；Release record `GOV-SPECKIT-FLOW-01-R1` 已写入 ADR-0041；随后人类要求同步宪法，宪法 v7.3.0 已修（ADR-0041 Addendum）。`human_spot_check` 仍 `not_run`。

## 0. 已经由人类确定的方向

1. 新工作可以采用 Spec Kit 标准格式的 `specs/<id>/` 布局，不再被 change-level 双布局绑住。
2. `research.md`、`data-model.md`、`contracts/`、`quickstart.md`、`checklists/` 等 Spec Kit 组件**可以生成、可以提交**。
3. R3 高风险 B **接受同模型**独立实例；不再以“换不同模型”为硬性要求。
4. 人类稍后升级 Spec Kit 并重置项目模板；本提案以重置后的模板为起点，不把当前 4 个 managed template delta 当作永久基线。
5. 历史或正在进行中的 plan/tasks 等也纳入迁移；不保留大量永久 legacy 例外。

## 1. 问题

当前冲突不是安装或版本问题：

- 官方 `plan/tasks/implement` 只有一个 `FEATURE_DIR`，而本仓允许 feature-level 与 change-level 两套 canonical；change-level 不在官方脚本路径里。
- `speckit-specify`/`plan`/`tasks`/`checklist` 的默认产物与 AGENTS 的“checklists 不提交”“默认不生成 Phase 0/1”“tests optional”等规则相反；模板 append 只是 prompt 级覆盖。
- 现行 `speckit` workflow 只有 `specify → gate → plan → tasks → implement → gate`；gate 只是人工选择 approve/reject，没有真正调用独立 B 步骤，也没有把 Clarify、契约 B、A-Preflight、代码 B 放进同一流程。
- R3 高风险还要求“换不同模型”；这与当前 DSH 单模型环境、以及 workflow 的 `prompt` step 模型能力不匹配。

根因是：Spec Kit 被放进了一个比它默认假设更强的治理上下文，但项目仍按上游的单目录、作者工具模型使用它。

## 2. 目标 / 非目标

**目标**

- 统一新工作的目录/产物模型：`specs/<id>/` 是 Spec Kit author workspace；标准组件可生成、可提交。
- 让 `specify / plan / tasks / analyze / checklist / implement` 在作者阶段可用，不再与项目默认规则打架。
- 在 workflow 中显式放两个独立 B 节点：`contract-b`、`code-b`；B 的独立性由独立上下文和输入边界保证，不靠“换模型”。
- 保持以下既有边界：独立 B、人类批准、AC 状态只由审查者写、Release 只由人类。

**非目标**

- 不新增 skill、不修改 `.dsh/skills/**` 生成物、不引入 Superpowers；grill-me 的安装/试点另案。
- 不把 B 变成 `gate` 的 approve/reject 选项，不用作者自评代替 B。
- 不改变 R3 高风险的定义、红 seam、A-Preflight、两次/负例/race 等业务高风险要求。
- 不修改产品 Spec/AC/代码；不产生产品 Release。
- 本提案不依赖当前 `feature.json` 指向；不得把当前 0002 指针当目标目录。

## 3. 决策

### D1 — `specs/<id>/` 是唯一工作布局（含迁移）

- 新 feature 在 `specs/<NNN-short-name>/` 内使用：
  `spec.md`、`plan.md`、`tasks.md`、`research.md`、`data-model.md`、`contracts/`、`quickstart.md`、`checklists/`。
- `docs/implementation/<change_id>/` 不再作为长期的并行 canonical；其中的 plan/tasks（含历史与进行中）迁往所属 Spec，迁移完成后不保留新的 change-level plan/tasks 入口。
- `change_id`、风险层等写进 Spec/plan 元数据，不要求目录 id 等于 change_id。
- 旧 Spec（0001–0023 等）仍是正式 `specs/<id>/spec.md`；没有 plan/tasks 不是“legacy 例外”，只是该历史 Spec 没有这份可选记录，不为了跑脚本补造。若在别处已有对应 plan/tasks、DISCOVERY 等，按 D6 迁入。
- 模板重置后，以重置后的上游模板为 base；项目字段通过项目 preset/append（或 `.specify/templates/overrides/`）重新挂接，禁止整文件重写 managed core。`research/data-model/contracts/quickstart` 按 R2/R3 需要生成，不再默认禁止。

### D2 — 生成产物可提交，但不升级为审批/证据

- `spec/plan/tasks/research/data-model/contracts/quickstart/checklists` 可以生成、可以提交、保留结构。
- **权威顺序**：宪法/AGENTS/review-task → Spec/ADR/AC/Release → plan/tasks → 其它 Spec Kit 辅助件（research/data-model/contracts/quickstart/checklists）。辅助件不能推翻 Spec/ADR；checklist 勾选不能把 AC 变成“已验证”。
- 仍不提交：`evidence/`、`review/`、active board、QC/MEMORY/threads。B 报告放 `.tmp/review/<change_id>/`。
- `checklists/` 是 author self-check，不是 reviewer gate；可以提交，但从现在起不再因为“checklist 未勾”阻止 implement。

### D3 — Spec Kit 是作者工作台；默认覆盖写进项目规范

- 作者可以使用现有 `speckit-*` skill 作草稿、计划、任务和实现辅助；skill 不是规则源，不能写 PASS/AC/Release。
- 覆盖规则（写进 `spec-short-path`，而非修改上游 skill）：
  - `plan` 可以生成 research/data-model/contracts/quickstart；R2 仍可只保留一页 plan，R3 按需要生成。
  - tasks 中行为变更的测试任务必须存在（项目的必须测试规则保留）。
  - implement 的 ignore/目录初始化只在 plan 允许的路径内并且服务于本 outcome；不做无关重构、不把 polish 扩成新范围。
  - Clarify 可使用上游 `## Clarifications` 结构；作者把答案整理进本仓 `clarify_decisions`（`question/decision/owner/status/approved_by/date`），human 确认前不算决定；正式 Clarify 仍只对 R3 高风险要求，**非正式追问不受此限制**。
  - 每次显式给出目标 `SPECIFY_FEATURE_DIRECTORY`；清理/忽略遗留 `feature.json`，不得让 plan 落到旧 Spec。

#### D3.1 — “R2 一页 plan”是 content profile，不是第二套模板

- 所有 plan 使用重置后的同一份标准 Spec Kit `plan-template` + 项目 append；不再维护项目私有整页模板。
- R2 profile（已批 Spec 的实现，未改 AC/状态所有权/兼容回滚）必填：
  `outcome/done_when/scope/verification/deadline/blockers/follow_ups`、风险与 ADR 约束、
  最小 Technical Context（通常几行）、改动路径、实施顺序、验证/负例。
- R2 可选/通常 N/A：完整项目结构、Complexity Tracking、Phase 0/1、`research.md`、`data-model.md`、`contracts/`、`quickstart.md`；不是 R2 的必交物。如果必须靠这些才能讲清设计，应按 R3 处理，而不是硬塞进一页。
- “一页”是内容预算（避免把 plan 写成设计书/重抄 Spec），不是字面页数门槛；不能为了压页数漏掉必填交付合同、范围或验证。
- R3 按标准模板用够设计内容，并按风险追加 `baseline_impact/stop_conditions/AC→check` 等；R2 不附加这些高风险字段。

### D4 — Workflow 内放真正的 B 节点

Workflow 中必须区分三类节点：

- **author command**：`specify/plan/tasks/implement` 等作者产物；
- **reviewer prompt**：`contract-b`、`code-b`，送独立 agent 上下文，输出 B 结论；
- **human gate**：Clarify 确认、Spec/ADR 批准、合并/Release，只由人类选择。

不能在 B 节点把 `gate` 的 approve/reject 冒充“B 已审”。

### D5 — 同模型独立 B 被接受

- R3 高风险 B 不再要求“换不同模型”；同一个模型的新独立上下文/新进程可以担任 B。
- 仍要求：独立上下文（不继承作者聊天/推理链/自评）、只读原始 Spec/ADR/diff/checks、不给补丁、不改代码/Spec 正文；输出来自 B 的独立审查，不是作者代为总结。
- 保留 `human_spot_check`；**人类抽查关键 diff**不因同模型接受而自动取消（如要取消，需人类另行书面豁免）。`reviewer_model` 继续记录，同模型也如实记录。
- 删除/修订 AGENTS §5、review-task §3、ai-coding-handoff 中“不同模型/无第二模型则人类全量读关键 diff”的硬要求；`author-verification` 的不同模型建议可保留为非规范建议（可标注 optional）。

### D6 — 历史/进行中迁移，不保留永久例外

- 做一次**迁移盘点**：列出 `docs/implementation/<change_id>/` 下的 plan/tasks、`specs/*/DISCOVERY.md`、`scope-cut` 等非标准 sidecar、以及散布的 Spec Kit 组件；由 Spec owner/人类确认归属。
- 有明确所属 Spec 的 plan/tasks：
  - 进行中变更：迁入该 `specs/<id>/` 的当前工作位；迁完才继续实现，旧路径停止使用。
  - 历史变更：放入所属 Spec 下的归档位置（如 `specs/<id>/history/<change_id>/`）或 `docs/archive/`，以**不覆盖当前 `plan.md/tasks.md`** 为准；归档本身不再作为 canonical。
- 无明确所属 Spec 的孤立历史记录：归档到 `docs/archive/`，不为了保留路径而保留一套并行的 `docs/implementation` 规范。
- `DISCOVERY.md` 等研究性材料：内容相符的改名为 `research.md`；不相符或已过期的归档，不硬塞进标准角色。
- `scope-cut.md` 等 sidecar：内容并入 Spec/ADR/research 或归档，不单独保留为长期例外。
- 历史 evidence/review 不属于可提交的 Spec Kit 契约组件：按“历史归档或删除”处理；迁移不能把当前“不提交 evidence/review”边界重新打开。
- 迁移需要更新跨文档引用（Spec/ADR/README/guides）；不得通过复制保留双份来源（一份搬走、一份留旧）。

## 4. gov-speckit R3 workflow（已实现 v0.2.0）

入口输入：`spec_dir`（**必填**，已存在的 `specs/<id>` 相对路径；workflow 不调用 `/speckit-specify`，作者必须先准备好 Spec+ADR）、`change_id`、`high_risk`、`contract_b_required`、`base`、`head`。本 workflow 只用于 R3；不再有任意 `risk`/integration 输入。新 feature 的 `specify` 和已有 Spec 的 delta 更新都是**作者前置步骤**：前者用 `SPECIFY_FEATURE_DIRECTORY` 显式指定新目录，后者人工更新 Spec/ADR 并留 diff，**不得用 specify 覆盖旧 Spec**。

`plan`/`tasks`/`implement` 由 shell step 显式设置 `SPECIFY_FEATURE_DIRECTORY="$SPEC_DIR" SPECIFY_FEATURE_NO_PERSIST=1 dsh --profile headless '/speckit-...'`；B prompt 也直接收到 `spec_dir`，不读取 `.specify/feature.json`。入口先 `validate-spec-dir` 校验 `specs/<id>/spec.md` 存在。

| 顺序 | 节点 | 条件 | 类型 | 输出/要求 |
|---|---|---|---|---|
| 0 | validate-spec-dir | 全部 | shell | 必须是相对 `specs/<id>` 且 `spec.md` 存在；不依赖旧 feature.json |
| 1 | author-clarify → human-clarify-confirm → author-apply-clarify → clarify-check | `high_risk=true` | author prompt + human gate + shell | author 生成 `.tmp/review/<change_id>/CLARIFY.md` 与 Clarifications；human 回答/确认；author 将确认写入 Spec；脚本拒绝任何 open/缺 approved_by |
| 2 | contract-b-taskbook-check → contract-b → contract-b-verdict | `contract_b_required=true` | shell + reviewer prompt（新上下文）+ shell | taskbook 是 `.tmp/review/<change_id>/B-CONTRACT-TASK.md`；报告 `B-contract.md`；verdict 由 helper 判 |
| 3 | human-approve-spec | 全部 | human gate | 若 contract_b_required=true 必须在契约 B 之后；非作者人类 |
| 4 | plan → tasks → implement | 全部 | shell（dsh headless，显式 spec_dir） | 标准 `specs/<id>/plan.md`、`tasks.md`；不依赖 feature.json |
| 5 | a-preflight | `high_risk=true` | author prompt | 写 `.tmp/review/<change_id>/A-VERIFY.md`；不写 PASS/AC |
| 6 | code-b-taskbook-check → code-b → code-b-verdict | 全部 | shell + reviewer prompt（新上下文）+ shell | taskbook 是 `.tmp/review/<change_id>/B-CODE-TASK.md`；报告 `B-code.md`；verdict 可判 |
| 7 | human-release | 全部 | human gate | Release record 写 Spec/ADR；B 与人类分别留痕 |

### 4.1 B step 的输入、输出与独立性

- 输入只用任务书/原始材料：`change_id/risk/stage/base/head/Spec/ADR/AC/INV/clarify_decisions`、diff、checks/退出码、uncovered、human_decisions。B prompt 明确指向 `.tmp/review/<change_id>/B-CONTRACT-TASK.md` / `B-CODE-TASK.md`；taskbook 缺失/缺 review-task §0 字段 → B 必须 FAIL（B_INPUT_MISSING），不得猜测。**不得传作者聊天记录、推理链、自评**（见 review-task §0）。
- 输出遵循 review-task §6：`PASS|SCOPED-PASS|FAIL`、轮次、review_scope、outcome、blocker、未覆盖、`reviewer_model/human_spot_check`。
- 契约 B 在人类批准 Spec+ADR 之前；代码 B 在实现之后、A-Preflight（仅高风险）之后；两者不合并。
- `prompt` step 正常退出只代表“B 已运行”，**不等于 PASS**：后接 shell/if 校验 verdict；FAIL 停止；2-FAIL 由人类裁决；不得无限重试。
- B 不改代码/Spec 正文、不给补丁；输出只写 review 报告和规则允许的 AC 状态。建议在 B 步骤后检查工作区，确认 B 未改越界文件。
- 当前 DSH integration 是 `dsh --profile headless <prompt>`，每次调用是新的 headless 会话（独立上下文）；当前实现忽略 workflow 的 `model` 参数。以“同模型独立实例”满足本提案的 B 独立性要求；如以后需要不同模型，另案加模型适配，不属于本 change。

### 4.2 其它流程语义不变

- R0/R1 不进入本 workflow；R2/R3 的 B 轮次、WIP=1、时间盒、2-FAIL、design FAIL 冻结、A-Preflight 都不变。
- code-only 且不改 AC/状态所有权/兼容回滚时，可只保留 code B，不要求重复契约 B。
- 本提案把 B 放进 workflow，**不把 workflow 变成审批人或 Release 权威**。

## 5. 实施时要改的文件（模板重置后）

| 文件 | 改动（沿现有规则做替换/合并，避免新增第二套） |
|---|---|
| `AGENTS.md` §5 | 删除 R3 高风险“B 换不同模型/无第二模型人类全量读”的硬要求；保留 `human_spot_check`；写明同模型独立实例接受 |
| `AGENTS.md` §6 | checklists（以及 research/data-model/contracts/quickstart）纳入可提交的 Spec Kit 主体；从“不提交”列表移除 checklists；evidence/review 仍不提交 |
| `AGENTS.md` §7 | `specs/<id>/` 为唯一工作 canonical；`docs/implementation/` 迁移后不再承载当前 plan/tasks；无长期 legacy 例外 |
| `.specify/memory/review-task.md` §3/§6 | 同步 D5：同模型独立实例 accepted；`reviewer_model/human_spot_check` 保留；删除不同模型强制项 |
| `docs/guides/r3-flow.md` | 删除“不生成 Phase 0/1…”的旧句（或改为按需）；保留红 seam、A-Preflight、高风险验证、design FAIL、B 节点顺序 |
| `docs/guides/spec-short-path.md` | 改成“作者工作台使用约定”：标准布局、可提交产物、plan 按需、测试非 optional、implement 范围守卫、Clarify/human 确认、B 节点、同模型、显式 target；删除禁止 checklists/Phase0/1 的旧默认 |
| `docs/guides/spec-guide.md` | 更新 canonical（只 `specs/<id>/`）、plan 是设计+交付合同（不再“不是设计文档”）、提交 Spec Kit 组件包括 checklists/辅助件 |
| `specs/README.md` | 对齐 AGENTS：允许提交 Spec Kit 组件；新工作完整标准结构；旧 Spec 无 plan/tasks 不称例外、不补造；给出 0001–0023 的迁移/归档说明；明确 index 更新步骤 |
| `docs/guides/ai-coding-handoff.md` | 同步同模型 B 接受/人类抽查保留；去掉“无第二模型时人类全量读关键 diff” |
| `docs/guides/spec-kit-upgrade.md` | 更新模板重置后的预期：项目规则用 preset append/overrides，不恢复被 reset 的 managed delta；不再写 “checklists 已退役”；核验 New baseline |
| `.specify/workflows/gov-speckit/workflow.yml` | **已实现** 项目自有 R3 workflow：prompt `contract-b`/`code-b`、verdict helper、独立 human gates；`specify workflow info gov-speckit` 可见 |
| `.specify/workflows/overlays/speckit/gov-exec-binding-speckit.yml` | **已禁用** (`enabled: false`)：旧 overlay 只有文案 gate；受治理 R3 改用 `gov-speckit` |
| `scripts/check_b_verdict.py` | **已新增**：要求 B 报告最后一行显式 `B_VERDICT: PASS|SCOPED-PASS|FAIL`；prompt 正常退出不等于 PASS |
| 项目 preset / `templates/overrides` | 重置后重挂必要项目字段（Spec 元数据、AC 状态表、Clarify 表、plan 交付合同、tasks AC→check 等）；**不改上游 managed core** |
| `docs/implementation/**`、`specs/*/DISCOVERY.md`、`scope-cut.md` 等 | 按 D6 做一次迁移：plan/tasks 归入所属 Spec（历史用归档位），research 类改名，sidecar 归档/并入；更新引用，不留双份 |

不修改 `.dsh/skills/**`；不新增 skill；初版不修改宪法；2026-12-19 人类后续指示后宪法已同步 v7.3.0（ADR-0041 Addendum）。

## 6. 验证草案（实施后的 AC，待落入正式 Spec/ADR）

| AC | 检查 | 检查方式 |
|---|---|---|
| AC-01 标准布局 | 新 feature 的 `specs/<id>/{spec,plan,tasks}.md` 由标准 setup 脚本解析成功；历史/进行中迁移后不再有并行的 change-level canonical，也无重复副本 | `check-prerequisites.sh --json --require-tasks --include-tasks` + 独立目录检查 + 迁移路径核对 |
| AC-02 组件可提交 | `research/data-model/contracts/quickstart/checklists` 生成后能进入提交，无文档/checker 反向禁止；checklist 仍非 gate | 规范 diff + governance-check + checklist 模板核验 |
| AC-03 workflow 顺序 | `gov-speckit` 中存在 contract-b、human 确认/批准、code-b、release 节点，且顺序正确 | `specify workflow resolve gov-speckit`/`info` + 结构断言 |
| AC-04 B 独立性 | B 是新的 headless 上下文；输入无作者聊天/自评；B 不写代码/Spec 正文；verdict 不是由 gate approve 冒充 | prompt step 配置 + review 输入/输出检查 + 一次试跑 |
| AC-05 同模型 | AGENTS/review-task/handoff 不再要求换模型；`reviewer_model` 与 `human_spot_check` 保留 | 文档 grep + review 输出样例 |
| AC-06 默认不打架 | 项目规范与升级后 skill 默认的冲突只剩明确的项目覆盖；无“禁止 Phase0/1 / checklists”旧句 | `resolve-template`、文档 diff、B 复核 |
| AC-07 不新增/不改 skill | `.dsh/skills/**` 无修改，未安装新 skill；模板/流程只在 preset/overrides/overlay/docs | `git diff --name-only`、integration status |
| AC-08 旧 Spec 安全 | 直接运行 plan 不会落到 0002 等 legacy Spec；显式 target 生效 | 临时副本执行 setup-plan + 工作区检查 |
| AC-09 无永久例外 | `docs/implementation/` 不再有当前 plan/tasks 入口；`specs/*/DISCOVERY.md`、`scope-cut.md` 等没有作为长期特例悬空；迁移后无重复来源 | 迁移清单 + 路径/引用 grep + 人类抽查 |

## 7. 实施顺序 / 试点 / 停止 / 回滚

1. 人类完成 Spec Kit 升级、模板重置；重新 pin base，核对 workflow schema/step 支持（尤其 prompt/shell/if/gate 与 inputs）。
2. 先做 D6 迁移盘点：将现有/进行中 plan/tasks、DISCOVERY、sidecar 归入 Spec 或归档；更新引用；确认没有重复来源和当前 `docs/implementation` 入口。进行中变更迁完再继续。
3. 重挂项目 preset/overrides（不整文件覆盖 managed core）；清掉当前 `.specify/feature.json` 旧指针。
4. 按 §5 改规则、文档、workflow；按治理语义变更送 1 次 B 和人类批准。拟 ADR 编号在实施时取（当前最高 0040）。
5. 先用**一个普通 feature-level R3** 试跑；记录 B 是否真实发现 blocker、作者耗时、返工、human 负担。高风险/是否扩大覆盖再按人类决定。
6. 停止条件：B 被形式化或无法输出可判定 verdict、workflow 无法区分 FAIL、出现双写/旧 Spec 误写、模板重置后无法复现、作者/人类负担明显上升 → 停用该 workflow，保留原流程。
7. 回滚：回退规则/文档/overlay/preset 变更；不删历史 Spec/ADR；迁移本身保留原路径映射和可逆 commit，不产生数据/迁移影响。模板重置本身由人类备份/回滚。

## 8. 待明确的点

- `human_spot_check` 保留是默认；若人类希望连同“抽查”一起取消，需要另行书面决定（本提案不擅自取消）。
- `reviewer_model` 继续必填并写同模型名称；不需要为了字段好看填 `not_run`。
- R2 只保留必要的 `plan → implement → code-b → human` 路径；是否做单独的 R2 workflow 可在实施时决定，不阻塞本提案。
- 已按升级后 Spec Kit 1.5.1 验证 preset 与 workflow 可加载；最终仍由 B/人类确认。

## 9. 当前实现状态（2026-12-19）

已做（提交 `62e17ab`，加 Spec Kit 升级 `761b284`）：

- 规则/文档：`AGENTS.md` v6.11.0、`review-task.md` v3.5.7、`r3-flow.md`、`spec-short-path.md`、`spec-guide.md`、`specs/README.md`、`ai-coding-handoff.md`、`author-verification.md`、`spec-kit-upgrade.md`。
- preset `gin-kratos-spec` 0.4.0：spec 补验收状态/Clarifications；plan 补交付合同 + R2 profile；tasks/ checklist 规则对齐；模板 core 重置为 1.5.1、integration status OK。
- 新增 `.specify/workflows/gov-speckit/workflow.yml` v0.2.1（显式 `spec_dir`、prompt B 节点、author Clarify 步骤、human gates）；旧 `speckit` overlay 禁用；`scripts/check_b_verdict.py`、`scripts/check_clarify_closed.py`。
- 已做：`specify workflow info gov-speckit` 可读、preset 解析通过、`governance-check` PASS（22 WARN）、governance_check tests 12 OK；`default_integration == "dsh"`、prompt dispatch mock COMPLETED（未启动真实 agent）。

- D6 迁移：`720f84f` 把 `specs/0004–0010/DISCOVERY.md` → `research.md`、`docs/implementation/PAY-AC58-CHAIN-02/plan.md` → `specs/0002.../history/PAY-AC58-CHAIN-02/plan.md`；后续把 `scope-cut.md` 移入 `specs/0002.../history/scope-cut.md`；`docs/implementation` 剩余 37 个历史 evidence/selfcheck 文件迁入 `docs/archive/implementation-2026/`（去掉 `evidence` 路径段），活动链接已更新，`docs/implementation` 不再有当前入口。

未做：

- ADR-0041 已 ACCEPTED（human 2026-12-19）；Release record `GOV-SPECKIT-FLOW-01-R1` 已写入；B 已 PASS at `d0fae77`（R2；同模型独立实例）；`human_spot_check` 仍 not_run，未做人类抽查。
- 未实际运行过 `gov-speckit`（会触发真实 headless 作者/审阅会话），需要人类先用一个小变更试跑。
- R2 独立 workflow、CI 自动断言未做；`gov-speckit` 真实试跑与 human_spot_check 仍未做。
