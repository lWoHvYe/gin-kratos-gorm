# Spec / Spec Kit Guide

> 非规范；操作入口是 [AGENTS.md](../../AGENTS.md)，原则以[宪法](../../.specify/memory/constitution.md)为准。Spec Kit 是默认作者工作台，不是可选的草稿工具。

## 1. 入口

| 场景 | 怎么走 |
|---|---|
| 纯文档/错字/索引，不改权威行为 | 直接改 |
| 缺陷，不改变已批 AC/契约 | 官方 bug extension：`/speckit-bug-assess → /speckit-bug-fix → /speckit-bug-test` |
| 行为/契约变更 | 原生 SDD：`/speckit-specify → [clarify] → /speckit-plan → [checklist] → /speckit-tasks → /speckit-analyze → /speckit-implement → /speckit-converge` |
| 高风险 | 行为/契约变更：完整原生 SDD；已批契约内缺陷：bug extension + 实施前独立预审。两者都走 [high-risk-review.md](high-risk-review.md) 的两次独立审查与测试要求 |

“方括号”是按需质量门：有实质歧义就用原生 clarify；需求复杂或高风险就用 checklist。**tasks、analyze、converge 是正式 SDD 的默认组成**，小 feature 用更短的 plan/tasks，但不要省掉闭环。

## 2. 默认步骤

1. **specify**：用 `/speckit-specify` 创建本次 change 的 `specs/<id>/spec.md`，写 what/why、行为、AC、状态所有权、异常/恢复、兼容/回滚和未决。设计机制留给 plan/ADR。**若改动已有 domain/capability 行为，先读该 domain 的 canonical spec，并在 change spec 写明受影响的 canonical spec 与被替代的条款/AC；新目录是 change packet，不是第二份长期权威（§6）。**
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
- **Spec 要短而可执行**：一个 change/outcome 一个 change packet；一个 domain/capability 一份 canonical spec。普通 change 的 spec 以 1–2 页为目标，只写行为、边界、AC 和关键约束，不写代码 walkthrough、不把 plan/ADR 原文复制进来。生成内容有冗余时先删，再 review；不要把超长 spec 当质量信号。
- `spec.md` 的项目追加部分只有 AC 验收表（含状态/检查类型/check ref/审查者）、状态所有权/ADR/INV 链接和最小测试要求；审查报告、逐轮批准记录和澄清摘要不写进 spec。
- AC 状态：`未验证 / 有引用 / 已验证 / historical`；只有审查者写。check ref 失效必须降级；无 ref 不能“已验证”。检查类型用 test/contract/metric/oracle。
- `plan.md` 是设计文档，不是交付管理表。Spec Kit 原生的 Summary / Technical Context / Constitution Check / Project Structure / tests / complexity 等按需使用。
- `tasks.md` 保持官方依赖/阶段/并行标记；每条任务引用相关 AC/check 和 ADR 约束。测试不可省，但不要把所有高风险测试细节复制到每条任务。
- 历史/证据/审查报告放 `.tmp/review/<change_id>/` 或 PR，不提交；不要建逐 AC evidence 矩阵。已批准 spec 是行为契约，代码/测试是实现证据。
- **复审 PASS 的 AC 收尾**：审查者在 PASS 的同轮给出受影响 AC 的最终状态（可仍为“有引用”，须说明原因/下一步）；作者只提交，不改 AC 状态。PASS 后作者只更新 check refs 的，仍由审查者补签最终状态，不要停在“有引用”无人收尾。

### 3.1 AC 内容规范（2026-12-30 human 批准；2026-12-31 增补引用粒度）

本规则延续 author verification pilot 的部分采纳：只规范 AC 内容与引用粒度，不新增 AC 表字段、Gate、workflow 或全量证据矩阵；本次同步更新现有项目 preset，不改 AGENTS、宪法或 Spec Kit 上游模板。

- AC 的行为单元格只写人类已决定的目标行为：关键场景、条件、可观察结果、对外错误码/事件/状态语义。不要把当前实现事实、“已经完成”或内部机制写进行为。
- 没有人类决定的目标行为，写 `[NEEDS CLARIFICATION]` 或 Known Gap；作者不擅自推导目标。
- 当前代码实际行为按需放入 `Observed / Baseline` 或 plan；当前事实与目标的差异、未解决问题放 `Known Gaps`。`Observed / Baseline` 不是每个 Spec 都必须新增的固定字段。
- **检查引用只负责稳定定位，不负责证明运行成功**。优先引用测试文件/测试 suite、契约文件、指标查询或 oracle 源文件；引用粒度以 reviewer 能找到对应验证材料为准。
  - `test` 引用到测试文件或稳定 suite 路径（例如 `internal/services/foo/service_test.go`），不要在长期 Spec 中写 `::TestXxx`、类/方法名或行号。测试函数重命名、拆分、合并不应迫使 canonical Spec 跟着频繁改写。
  - `contract` / `metric` / `oracle` 引用到对应契约、指标定义/查询、源码、schema、migration 或 ADR 文件。`oracle` 仅用于定位当前事实/实现，不等于测试，也不能单独支撑 AC 标为“已验证”。
  - 同一文件有多个测试用例时，在 Spec 中保留一次文件级引用即可；需要精确到测试函数、测试命令、参数、退出码、HEAD 和运行结果时，放 `tasks.md`（执行任务）或 `.tmp/review/<change_id>/` / PR（审查证据），不要复制进 canonical AC。
- 实际命令、退出码、HEAD、运行结果放 `.tmp/review/<change_id>/` 或 PR，不写入 AC 行为列；check ref 失效时只修正定位，不因此改变 AC 状态。
- 一条 AC 对应一个可独立判断的对外可观察结果；行锁、CAS、唯一约束、事务边界、同事务 Outbox 等内部约束归 INV/ADR，可在 AC/INV 间相互引用，不重复描述。
- 每条新增/变更 INV 必须有验证归属：AC、check ref，或 `N/A + 理由`。不新增全量/全局映射表。
- 现有 as-is canonical 的旧 AC 在本次未触及时继续按遗留基线理解，不批量重写，也不宣称它们已符合本规范。

## 4. Spec Kit 工作区

- 每次确认目标是 `specs/<id>/`：可用 `.specify/feature.json`，或显式设置 `SPECIFY_FEATURE_DIRECTORY`；不要把未提交/旧 feature 指针当目标。
- 原生 `clarify/checklist/analyze/converge` 的规则以安装的 `.dsh/skills/speckit-*/SKILL.md` 和官方文档为准。项目 preset 只能追加最小契约约定，不得覆盖 checklist 归属、Clarify 行为或 analyze/converge 的语义。
- 普通变更不运行自建 workflow；优先使用 Spec Kit 原生命令逐步执行并 review 结果。项目不再维护 `gov-speckit`；自动编排使用官方 `speckit`/`bugfix` workflow。
- 注意：官方 `speckit` workflow 只含 `specify → gate → plan → gate → tasks → implement`，不自动执行 clarify/checklist/analyze/converge；使用它后仍须按本指南补齐这些质量门，或直接逐步运行原生命令。
- 缺陷入口使用已安装的 bug extension；若 bug 暴露 AC/契约变化，再按 SDD 更新 spec。不要把每个 bug 都升级成计划/流程项目。
- 回填既有模块 Spec 用 [spec-backfill.md](spec-backfill.md)；不要全仓一次性反推。

## 5. 高风险

完整定义、两次独立审查、测试真实性、负例/并发/race、同模型独立上下文和人类 gate 见 [high-risk-review.md](high-risk-review.md)。高风险不是多一层标签，而是更严格的测试与独立判断。

## 6. Spec 的保留与演进

本仓采用 **domain-canonical Living Spec + change packet** 的混合模式（依据官方 Persisting Specifications 的 Living Spec 与 OpenSpec/社区 delta-merge 实践）：

- **每个 domain/capability 只有一个 canonical spec**，是长期行为权威（如 seckill = SPEC-0004；当前权威归属表见 [specs/README.md 的 Canonical inventory](../../specs/README.md)）。`specs/<id>/spec.md` 新建的 feature/change packet 是本次 change 的 delta/历史记录，不是第二份长期权威。
- **修改已有行为的 change 必须从 canonical spec 起步**：在 change spec 明示受影响的 canonical spec 和条款/AC；clarify、plan、implement 都针对该基线，不能只在新建目录写新行为而让旧 canonical spec 继续声称相反规则。
- **Release 时执行 delta merge**：把批准后的行为/AC 合入 canonical spec；被替换的旧条款/AC 标为 `historical` 并写 `superseded by <spec/AC>`，保留旧原文和旧状态为历史。新 change packet 写 `supersedes`，被部分替代的 canonical spec 写明确指针，`specs/README.md` 的当前权威映射同步更新；不能只在 Release record 里声称替代。
- **change packet 的最小 delta 表**（不是普通行为全文的重写，也不是 DSL）：在 change spec 开头写 `## Change delta`，逐行给 `operation ∈ ADDED/MODIFIED/REMOVED | canonical reference | 变化 | 结果`；Release 后把结果标为 `merged <release>` 并指向 canonical 的当前条款。没有 delta 表而只靠 prose/`supersedes` 的 change packet 不满足结构要求。
- **partial AC supersession 必须有历史映射**：在 canonical 的 AC 表后面加 `### AC supersession history` 小表：`被替代 AC | 状态 | superseded_by | release | 审查者/日期`。旧 AC 行本身标 `historical`；`superseded_by` 指向当前 AC/条款，旧原文保留。新的 `supersedes: ["SPEC-0004 AC-SECK-11"]` 必须与这张表互为指针，不能只写在任一侧。`supersedes` 仅支持单行 JSON-ish 列表（如示例），不要用 YAML block list。
- 现有 `scripts/governance_check.py` 做轻量结构检查：`supersedes` 的目标 spec/AC 存在、旧 AC 标 `historical`、存在对应 AC history 映射、change packet 有 `## Change delta` 小节、canonical inventory 链接存在、pending merge 有 owner/expiry。`superseded_by` 只校验非空，不校验语义目标；语义仍由 reviewer/human 判断。检查只认这些表/字段，不解析自然语言。
- **change packet 保留为可审计历史**，plan/tasks 是它的派生品；不要用多个 feature spec 当当前行为真相。partial supersede 也必须显式关联。
- **结构可自动检查，语义仍需 reviewer/human**：ADR-0047 有限修订 ADR-0046 的“不新增自动 gate”仅允许现有 governance_check 对上述结构字段 fail；不新增 workflow/角色/状态，canonical merge 正确性仍由 review/Release 核对。

官方把 flow-forward / flow-back / living spec / constitution-only 的保留选择留给团队并明确 flow-forward 的碎片化风险；本仓明确选择以上模式，不靠默认推定。若未来要改用 flow-forward 等模型，须人类书面决定并更新本指南。参考：[Persisting specifications](https://github.com/github/spec-kit/blob/main/docs/how-to/persisting-specs.md)、[Evolving specifications](https://github.com/github/spec-kit/blob/main/docs/how-to/evolving-specs.md)、[community discussion #152](https://github.com/github/spec-kit/discussions/152)。
