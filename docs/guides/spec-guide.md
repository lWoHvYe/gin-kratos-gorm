# Spec / Spec Kit Guide

> 非规范；操作入口是 [AGENTS.md](../../AGENTS.md)，原则以[宪法](../../.specify/memory/constitution.md)为准。Spec Kit 是默认作者工作台，不是可选的草稿工具。

## 1. 入口

| 场景 | 怎么走 |
|---|---|
| 纯文档/错字/索引，不改权威行为 | 直接改 |
| 缺陷，不改变已批 AC/契约 | 官方 bug extension：`/speckit-bug-assess → /speckit-bug-fix → /speckit-bug-test` |
| 行为/契约变更 | 原生 SDD：`/speckit-specify → [clarify] → /speckit-plan → [checklist] → /speckit-tasks → /speckit-analyze → /speckit-implement → /speckit-converge` |
| 高风险 | 完整原生 SDD + [high-risk-review.md](high-risk-review.md) 的两次独立审查与测试要求 |

“方括号”是按需质量门：有实质歧义就用原生 clarify；需求复杂或高风险就用 checklist。**tasks、analyze、converge 是正式 SDD 的默认组成**，小 feature 用更短的 plan/tasks，但不要省掉闭环。

## 2. 默认步骤

1. **specify**：新 feature 用 `/speckit-specify` 创建 `specs/<id>/spec.md`，写 what/why、行为、AC、状态所有权、异常/恢复、兼容/回滚和未决。设计机制留给 plan/ADR。
2. **clarify（按需）**：用 `/speckit-clarify` 针对会影响实现/验收的歧义提问；最多 5 个问题，答案直接回写 spec。clarify 不是 AC 审批，不另建状态表/摘要/二次文本确认门。
3. **plan**：用 `/speckit-plan` 写设计、技术约束、风险、验证与改动范围；项目追加内容只有 ADR/领域不变量约束、测试要求和必要的契约链接。不要写 WIP、时间盒或 `allowed_paths` 交付合同。
4. **checklist（按需）**：用 `/speckit-checklist`，其自定义 checklist 是**需求质量**清单，由 reviewer/human 判断并勾选。`[x]` 不代表实现完成，也不能改 AC 状态。不要自批 checklist，不要把未勾选改造成另一套审批状态。
   - 区分内置的 `checklists/requirements.md`：它由 `/speckit-specify` 创建、`/speckit-clarify` 重评，是 spec 质量检查；与 `/speckit-checklist` 生成的自定义 reviewer checklist 生命周期分开。两者都不是 AC 验收表。
5. **tasks**：用 `/speckit-tasks` 生成依赖有序的 `tasks.md`。行为变更必须有测试/验证任务；任务映射 AC/check 和 ADR 约束；未实现的 AC 不放行。
6. **analyze（implement 前）**：用 `/speckit-analyze`，它是只读的跨 spec/plan/tasks 一致性检查。发现问题回 specify/clarify/plan/tasks 的源头修，再重跑；不把报告当 lint 丢在一边。
7. **implement**：用 `/speckit-implement` 按 tasks 实施，按阶段跑以控制上下文；不做无关重构、不扩 ignore/目录，不伪报完成。停止在作者交接，不自行写 AC 状态或 Release。
8. **converge（implement 后）**：用 `/speckit-converge` 对照代码与 spec/plan/tasks。它只追加缺口任务，不改代码或既有契约；有追加就再 implement，重复直到 `Converged`。
9. **交接**：作者提交可审计的 Spec Kit 产物和代码/测试，交人类/审查者；高风险先走 [high-risk-review.md](high-risk-review.md)。

## 3. 产物与提交

- `specs/<id>/` 是唯一作者工作区。`spec.md`、`plan.md`、`tasks.md` 是正式 SDD 产物；`research.md`、`data-model.md`、`contracts/`、`quickstart.md`、`checklists/` 按需要生成，可提交并保留结构。不要为了目录整齐硬造空文件。
- **Spec 要短而可执行**：一个 feature/outcome 一份 spec；普通 feature 以 1–2 页为目标，只写行为、边界、AC 和关键约束，不写代码 walkthrough、不把 plan/ADR 原文复制进来。生成内容有冗余时先删，再 review；不要把超长 spec 当质量信号。
- `spec.md` 的项目追加部分只有 AC 验收表（含状态/检查类型/check ref/审查者）、状态所有权/ADR/INV 链接和最小测试要求；审查报告、逐轮批准记录和澄清摘要不写进 spec。
- AC 状态：`未验证 / 有引用 / 已验证 / historical`；只有审查者写。check ref 失效必须降级；无 ref 不能“已验证”。检查类型用 test/contract/metric/oracle。
- `plan.md` 是设计文档，不是交付管理表。Spec Kit 原生的 Summary / Technical Context / Constitution Check / Project Structure / tests / complexity 等按需使用。
- `tasks.md` 保持官方依赖/阶段/并行标记；每条任务引用相关 AC/check 和 ADR 约束。测试不可省，但不要把所有高风险测试细节复制到每条任务。
- 历史/证据/审查报告放 `.tmp/review/<change_id>/` 或 PR，不提交；不要建逐 AC evidence 矩阵。已批准 spec 是行为契约，代码/测试是实现证据。
- 旧 `R0–R3`、`contract B/code B`、A-Preflight、Clarify 摘要、allowed_paths 脚本是历史约定，不再作为新流程入口。高风险现在只叫高风险，按 [high-risk-review.md](high-risk-review.md) 做。

## 4. Spec Kit 工作区

- 每次确认目标是 `specs/<id>/`：可用 `.specify/feature.json`，或显式设置 `SPECIFY_FEATURE_DIRECTORY`；不要把未提交/旧 feature 指针当目标。
- 原生 `clarify/checklist/analyze/converge` 的规则以安装的 `.dsh/skills/speckit-*/SKILL.md` 和官方文档为准。项目 preset 只能追加最小契约约定，不得覆盖 checklist 归属、Clarify 行为或 analyze/converge 的语义。
- 普通变更不运行自建 workflow；优先使用 Spec Kit 原生命令逐步执行并 review 结果。项目不再维护 `gov-speckit`；自动编排使用官方 `speckit`/`bugfix` workflow。
- 注意：官方 `speckit` workflow 只含 `specify → gate → plan → gate → tasks → implement`，不自动执行 clarify/checklist/analyze/converge；使用它后仍须按本指南补齐这些质量门，或直接逐步运行原生命令。
- 缺陷入口使用已安装的 bug extension；若 bug 暴露 AC/契约变化，再按 SDD 更新 spec。不要把每个 bug 都升级成计划/流程项目。
- 回填既有模块 Spec 用 [spec-backfill.md](spec-backfill.md)；不要全仓一次性反推。

## 5. 高风险

完整定义、两次独立审查、测试真实性、负例/并发/race、同模型独立上下文和人类 gate 见 [high-risk-review.md](high-risk-review.md)。高风险不是多一层 R3 标签，而是更严格的测试与独立判断。

## 6. Spec 的保留与演进

本仓明确选择官方 Persisting Specifications 中的 **Living Spec** 方式：`spec.md` 是长期行为契约，plan/tasks 是按需重生成的派生工作；同时采用 flow-back 纪律——实现或评审发现的意图变化，先通过 clarify/specify 更新回流到 `spec.md`（必要时 ADR），再更新 plan/tasks 并继续 SDD。代码、plan 和 tasks 是实现证据/派生工作，不得反向覆盖尚未变更的 spec。spec 的最终 AC 状态与 Release record 留在 Spec/ADR；中间审查和证据不进入长期契约。

官方文档明确保留策略是团队选择，不是 CLI 设置；若未来改变模型（例如 flow-forward 或按月归档），应由人类明确决定并写入本项目约定，不能靠默认推定。
