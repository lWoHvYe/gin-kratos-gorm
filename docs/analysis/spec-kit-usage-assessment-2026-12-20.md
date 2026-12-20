# Spec Kit 使用方式评估与调整建议

> 日期：2026-12-20  
> 范围：本仓当前 SDD/Spec Kit 使用方式；官方文档与社区实践（截至 2026-12-20）；本地 `specify 1.5.1`  
> 性质：非规范性分析，不改变现行流程；供人类决定是否进入治理变更。  
> 执行状态：已由 GOV-SPECKIT-REALIGN-01（SPEC-0026 / ADR-0045）实施；以下描述的是调整前状态。
> 结论先说：**问题不是 Spec Kit 不够成熟，而是本仓只把它当“可选的作者草稿工具”，正式质量闭环仍由自建审批/脚本承担。调整方向应是回到 Spec Kit 原生主流程，把自建层收缩到它不提供、且本项目确实需要的部分。**

## 1. 结论摘要

1. **能力已经装好，但没有进入主流程。** 本仓安装了 12 个 `speckit-*` skill、官方 bug extension、preset 和 workflow 机制；但正式流程中，Spec Kit 主要承担 `spec/plan/tasks/implement` 的产物生成。原生 `clarify` 被自建 prompt/审批摘要替代，`checklist` 的官方语义被反过来定义，`analyze` 被降为 lint，`converge` 被标为可选且不在 workflow 中，bug extension 没有被使用。
2. **自建层已经从“补缺口”长成一套平行 SDD。** `gov-speckit` 有 17 个顶层步骤、整份定义中 30 个带 id 的节点（4 个 human gate、5 个 prompt、15 个 shell、6 个 if）；仅 Clarify、allowed_paths、Author Precheck、B verdict 四个校验器连同测试就有 767 行。它是在 INV-44 一次试点暴露问题后继续“硬化”出来的。对高风险资金/库存变更，独立审查和领域不变量验证值得保留；但把 Clarify、需求质量、跨产物一致性和完成度检查都重做一遍，是重复建设。
3. **Spec Kit 成熟不等于“所有命令每次都用”。** 官方本身给出短路径和完整路径，clarify/checklist/analyze 是按需质量门，bugfix 与 idea assessment 是独立入口。社区也确实有人用精简四步，有人用完整流程；共同点是按问题大小选择流程，而不是自建一套替代品。对本仓，更合适的做法是：**原生短/全路径作为默认，原生质量门在默认路径中用起来；只有高风险变更保留一层薄薄的独立审查。**
4. **不要走向“全部删掉自建流程”的另一极端。** Spec Kit 不提供独立的审查者/批准记录、领域不变量、AC 状态和 Release 记录，也不保证 agent 一定遵守指令。保留一个小的项目增量层是合理的：独立审查、领域标准与高风险验证、AC/Release 记录。关键是它只做 Spec Kit 的减法，不做第二套 SDD。

## 2. 现状：用了什么，没用什么

### 2.1 对照官方能力

| 能力 | 官方定位 | 本仓实际 | 判断 |
|---|---|---|---|
| constitution | 项目原则，被后续各阶段检查 | 已用，但包含角色、R0–R3、WIP/时间盒、流程细则 | 用对了入口；内容混入流程管理，应瘦身 |
| specify | 把 what/why 写成 spec | 新 feature 使用 | 保留 |
| clarify | 任何有实质歧义的 spec 都可用；最多 5 个针对性问题，答案直接回写 spec | 自建 prompt + 自定义 Clarifications 表 + 两次 human gate + 摘要文件；正式 Clarify 仅 R3 高风险 | **重造且scope过窄**；改用原生 skill |
| plan | 把 what 变成 how | `gov-speckit` 调用 `/speckit-plan` | 保留；但 plan 被塞入大量交付管理字段 |
| checklist | “给需求写的单元测试”；自定义 checklist 由 reviewer 拥有，`[x]` 只表示需求质量通过；implement 会读取未勾选项 | 已安装，`checklists/` 产物为 0；项目规则将其改为 author self-check，并禁止 implement 将其当 gate | **方向相反**；恢复官方语义 |
| tasks | 依赖有序的实现任务；短路径也包含 | 只对 R3 高风险必需；R2 一页 plan 可不生成 | 应该成为正式 SDD 改动的默认产物；不然 implement/converge 没有闭环 |
| analyze | 实施前只读的跨 spec/plan/tasks 一致性分析 | 未进入 `gov-speckit`；规范性文件称“只作 lint” | **被明显低估**；实施前默认运行 |
| implement | 按 tasks 实施实现 | workflow 中调用 | 保留；大 feature 按阶段运行 |
| converge | 实施后对照代码与 spec/plan/tasks；只追加缺口任务，直到 `Converged` | 未进入 workflow；规则称“可选” | **完全没有发挥作用**；实施后默认运行 |
| bug extension | 独立入口：assess → fix → test；不必先走 SDD | 已安装；仓库无 `.specify/bugs` 产物，历史中也无使用记录 | 典型缺陷应直接使用；避免所有 bug 都被 R0–R3/SDD 化 |
| preset / overlay / workflow / bundle | 适配模板、命令、流程的官方可组合机制 | preset、bugfix bundle、项目自有 workflow 已用 | 方向正确；但 workflow 维护量过大，preset 覆盖了上游语义 |

关键不是“有没有安装”。本地 `.dsh/skills/` 中这些 skill 都在，版本也是 1.5.1；问题是正式入口没有把它们串起来。

### 2.2 可核对的事实

- `AGENTS.md` §7 明确写“**Spec Kit 为作者工作台（可选）**”。当它被定义成可选的写作工具时，正式的质量保证必然回到自建 prompt/B/脚本上。
- 本仓规范性文件称 `analyze` 只作 lint、`converge` 可选；`docs/guides/spec-guide.md`、`docs/guides/spec-short-path.md` 都如此。`gov-speckit` workflow 里也没有 `analyze`、`converge`、`checklist` 节点。
- `.specify/presets/gin-kratos-spec/checklist-template.append.md` 把 checklist 定义为“author self-check、不是 gate”；这与 1.5.1 已安装的 `speckit-checklist` skill 明确写的 “reviewer-owned requirements-quality review artifacts” 正好相反。这不只是旧文档，而是项目 preset 主动覆盖了原生语义。
- 本仓有 26 份 `spec.md`，只有 2 个目录有顶层 `plan.md`/`tasks.md`（`0024-inv44-multi-group-release` 和历史的 `sdd-struct-align-01`）；`checklists/` 为 0。绝大多数是回填/历史 Spec，缺 plan/tasks **不是缺陷**；但这也说明：除 0024 外，本仓几乎没有真实运行过完整的 Spec Kit 工作流，不能据此判断“原生能力不够用”。
- 0024 是唯一完整业务产物集：6 个核心/辅助文件共 612 行、6 条 AC；该 spec 路径下相关提交有 13 次。INV-44 的流程确实抓到了真实问题（见 `docs/lead/GOV-SPECKIT-FLOW-02/proposal.md` 的复盘），但后续把这些发现直接转化为更多节点、更细的字段和脚本。例如 Clarify 文本摘要由 human gate 重验、Author Precheck 先按章检查、allowed_paths 脚本检查。
- `gov-speckit` 文件声明 v0.3.0，但 `specify workflow list` 仍显示 registry 中登记的是 v0.2.1；`workflow info` 读文件则显示 0.3.0。这个不一致本身不是大事，却说明自建 workflow/registry 会形成额外的维护面。
- 7 份规范性文件（AGENTS、宪法、review-task、r3-flow、delivery-contract、preflight、spec-short-path）共 288 行；规则还散落在非规范 guide、preset append、workflow prompt 和多个脚本中。**同一规则有多个落点，修改一次要同步多处**。

## 3. 根因：为什么会走到“重度自建”

### 3.1 把 Spec Kit 当“生成器”，而不是“流程”

本仓实际信任的是自己的契约 B、代码 B、A-Preflight 和检查脚本；Spec Kit 主要提供模板和 plan/tasks/implement 的生成入口。这样当然能运行，但等于只买了“前半段生成”，又手写了“后半段验证”。原生流程中本来可以用较低成本得到的 `clarify → checklist → analyze → converge` 质量反馈，就被 B 的人工/模型审查替代了；B 只能看到已经成型的 spec 和代码，发现问题时返工更贵。

### 3.2 把一次试点的发现永久化为通用流程

INV-44 复盘暴露了 scope 矩阵、幂等权威、负例假绿、澄清文本被改写等问题。GOV-SPECKIT-FLOW-02 的应对是加 gate、加摘要、加 precheck、加脚本。这些措施能防住同类事故，但也带来几个副作用：

- 每个 B 发现都可能沉淀成一个永久规则；规则只增不减，复杂度只升不降。
- 结构检查能确认“有这一章”，不能确认“这一章写对了”。`check_author_precheck.py` 之类的检查通过，不等于语义风险消失；真正的质量仍靠内容审查与测试。
- 高风险规则被外溢到普通变更。对资金/库存值得做的“双跑两次、race、负例”，不应该成为每项改动的默认成本。

### 3.3 三层东西混在一起

当前文件同时承担三件不同的事：

1. **Spec Kit 生命周期**：spec → plan → tasks → implement → converge；
2. **工程标准**：领域不变量、状态所有权、测试真实性、兼容性；
3. **交付管理**：WIP=1、时间盒、2-FAIL、dark launch、design FAIL 冻结、follow-up。

结果就是宪法里有流程，plan 里有 deadline/timebox/allowed_paths，spec 里有 Contract B record/Human approval/Code B record，workflow 里同时调度模型、shell、gate 和审批文件。它们各自可能有价值，但**不应该都活在 Spec Kit 产物和 workflow 里**。前两层可以让 Spec Kit 的 constitution/preset 处理；第三层是团队工作协议，不该由每个 plan/任务模板重复表达。

### 3.4 没有使用“上游升级后的语义”

本仓已经做得好的地方是：不手改 managed template，而是通过 preset 追加；有升级笔记；把项目定制收进 preset。但 preset 也固化了旧的本仓解释。例如官方 checklist 的 reviewer-owned 语义已经明确，本仓 append 仍写成 author self-check 并禁止 gate。每次 Spec Kit 升级都只检查文件漂移，不检查“项目覆盖是否还符合上游意图”，就会把上游最有价值的能力主动关掉。

## 4. 官方文档与社区实践说明了什么

### 4.1 官方：质量门是按需的，但原生闭环是完整的

- 官方 Quickstart 给出两条路径：小功能的 **specify → plan → tasks → implement → converge**；生产功能的完整路径再加 **clarify、checklist、analyze**。clarify/checklist/analyze 被称为 quality gates，但可按歧义和风险选用。[Quickstart](https://github.com/github/spec-kit/blob/main/docs/quickstart.md)
- 官方命令参考明确：`analyze` 是只读的一致性检查；`converge` 是 append-only 的完成度检查，缺口会写回 tasks 并要求再次 implement，直到 `Converged`；自定义 checklist 是 reviewer 拥有的需求质量检查，`[x]` 不代表实现完成；`implement` 会读取 checklist 未勾选状态，但不能自己改标记。[Agentic SDD reference](https://github.com/github/spec-kit/blob/main/docs/reference/agentic-sdd.md)
- 官方把 SDD、bug fixing、idea assessment 定义为独立入口，不要求每个问题先走 SDD。[README](https://github.com/github/spec-kit#choose-your-process)
- 官方建议在既有项目中从有界变更开始，不要一开始回填整个系统；并明确 Spec Kit 把“交付后 Spec 如何保留/演进”交给团队选择，没有唯一默认。[Existing projects](https://github.com/github/spec-kit/blob/main/docs/how-to/existing-projects.md)、[Persisting specifications](https://github.com/github/spec-kit/blob/main/docs/how-to/persisting-specs.md)
- 官方定制指南的原则是“**从满足需求的最小改动开始**”：模板变化用 preset，项目级一次性覆盖用 `.specify/templates/overrides/`，多步自动化才用 workflow，组合角色才用 bundle。[Customization](https://github.com/github/spec-kit/blob/main/docs/how-to/customization.md)

有一个容易忽略的点：官方自带的 `speckit` workflow 只覆盖 specify → gate → plan → gate → tasks → implement，并不自动包含全部原生质量门。[Workflows](https://github.com/github/spec-kit/blob/main/docs/workflows/overview.md) 因此“用官方 workflow”不等于“用尽官方能力”。本仓如果继续以 workflow 为默认，应该在官方定义上加 analyze/converge 的小 overlay；或者更简单，普通功能先用交互式 skill，逐个看结果。

### 4.2 社区：成熟的用法是“按大小选流程”，不是“每次都全量”

- Thoughtworks 的 Birgitta Böckeler 对 Kiro、Spec Kit、Tessl 的实践评估指出：对 3–5 point 的中等 feature，Spec Kit 的步骤和 Markdown 产物偏重；问题包括产物重复、审查 Markdown 比审查代码更累、以及“有 checklist/模板并不保证 agent 遵守”。她明确主张工具应该为不同规模提供不同工作流。[Understanding Spec-Driven-Development](https://martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)
- Spec Kit 官方 2026-03 newsletter 记录了一位实践者的精简四步 `specify → plan → tasks → implement`，也记录了另一位实践者认为 clarify 最有价值。两种反馈并存，说明社区并不存在“必须启用所有 gate”的统一做法；成熟的是**可组合和按风险取舍**。[March 2026 newsletter](https://github.com/github/spec-kit/blob/main/newsletters/2026-March.md)
- 官方社区目录本身也声明：社区扩展/流程不是审核过的推荐，按需评估。[Community](https://github.com/github/spec-kit/blob/main/docs/community/overview.md)

因此，对本仓的正确推论不是“卸掉重门，改用最轻流程”，也不是“Spec Kit 会替我审代码”，而是：**原生质量门负责它们擅长的高频一致性检查；高风险独立审查继续存在；自建规则只保留无法由原生能力替代的部分。**

## 5. 建议的目标工作方式

### 5.1 入口按问题类型分，不再按 R0–R3 叠流程

```text
文档/错字/纯索引
  └─ 直接改，不进入 SDD

缺陷，且不改变既有 AC/契约
  └─ /speckit-bug-assess → /speckit-bug-fix → /speckit-bug-test
        └─ 发现契约/AC 变化 → 回到下面的 SDD

普通行为/契约变更
  └─ /speckit-specify → /speckit-plan → /speckit-tasks
       → /speckit-analyze → /speckit-implement → /speckit-converge
     （有实质歧义时加 /speckit-clarify；需求质量风险高时加 /speckit-checklist）

高风险（资金/库存/权限/跨服务状态机/迁移）
  └─ 走完整原生路径（含 clarify/checklist/analyze/converge）
       + 一次实施前独立审查（spec/plan/tasks/analyze 结果）
       + 一次实现后独立代码审查
       + 负例/并发/race、核心 seam 红先行、两次运行等原有领域要求
```

与当前做法相比，有三个明确变化：

- **tasks/analyze/converge 是正式 SDD 的默认组成**，不是 R3 高风险专属或可选项。R2 可以是短 plan 和短 tasks，但不应该没有 tasks 然后只剩人肉 B。
- **clarify 只要是实质歧义就用**，不再只限 R3 高风险。clarify 输出直接回写 spec；最后 human 批准最终 Spec/ADR 文本即可。不要在 clarify 之后再设置两次“文本确认 + 摘要重验”的 procedural gate。
- **独立 B 从“所有 R3 的默认双门”收缩为“高风险额外审查”**。普通变更依靠原生质量门、测试和正常 code review；高风险保留独立上下文审查（同模型可以），因为这一项确实不是 Spec Kit 提供的。

### 5.2 各质量门的归属

| 质量门 | 谁来做 | 何时做 | 说明 |
|---|---|---|---|
| clarify | 作者提问，人类/业务 owner 回答，skill 回写 spec | 有影响行为、错误矩阵、状态所有权、兼容性的歧义 | 不是 AC 审批，不生成第二份 Clarification 状态表 |
| checklist | 作者生成，reviewer/human 判断并勾选 | 需求复杂或高风险时 | `[x]` 只表示需求质量；不是 AC 状态、不是实现完成 |
| analyze | 作者执行，只读报告，问题回上游修 | 每次 tasks 之后、implement 之前 | 不再叫“lint”；报告发现问题回到 specify/clarify/plan/tasks |
| converge | 作者执行，append-only | 每次 implement 之后；有追加任务就再 implement | 直到 `Converged`；不让代码反向篡改 spec |
| 独立代码审查 B | 独立上下文；高风险另加一次实施前审查 | 普通变更按正常 code review；高风险必需 | 保留 reviewer 不写代码、只读原始材料的规则；不重做原生一致性分析 |
| human | 最终 Spec/ADR 批准、合入/Release、业务取舍/豁免 | 业务决策与最终发布 | 去掉 clarify 两次文字确认、每阶段重复确认等纯手续门 |

### 5.3 保留的自建层（应当很薄）

1. **高风险独立审查**：一个独立 prompt 节点 + 人类 gate 已足够；不需要为此拥有一个新的 workflow 平台。B 的任务书/输入包可以留在 `.tmp/review/`，但不应变成每轮都要机器验证的格式体系。
2. **领域不变量和高风险测试要求**：C1–C5、状态所有权、幂等/恢复、负例/并发/race、核心 seam 先红后绿。这些写在 constitution/ADR/tasks 中即可；不需要改变 Spec Kit 的 Checklist 语义。
3. **AC 状态与 Release 记录**：Spec Kit 原生不管理这些，保留为最小的项目扩展（AC 表、检查引用、最终 Release record）。
4. **项目 preset**：只追加 AC/检查引用、状态所有权/ADR 链接；可保留“行为变更测试必须”的真实项目标准。不要把项目全部流程写进每个模板。
5. **Spec Kit 升级说明**：现有 `docs/guides/spec-kit-upgrade.md` 的方向是好的，保留并进一步审计“本地覆盖与上游语义冲突”。

### 5.4 应当删除/合并的自建部分

| 现有资产 | 调整 | 理由 |
|---|---|---|
| `gov-speckit` 中 author-clarify / author-apply-clarify / 两次 human-clarify 文本门 / 摘要重验 | 删除，改用原生 `/speckit-clarify` + 最终 Spec 批准 | 原生 clarify 已回写 spec；最终批准前看 diff 即可。摘要/重验只解决自己造成的双确认流程 |
| `scripts/check_clarify_closed.py`、`check_allowed_paths.py`、`check_author_precheck.py`、`check_b_verdict.py` 及对应测试 | 先停止作为必经门，试点后删除或移出主线 | 结构检查不能保证语义；allowed_paths 可由 diff review/PR 范围检查；precheck 与 analyze/checklist 重叠 |
| `.specify/presets/gin-kratos-spec/checklist-template.append.md` | 删除 | 官方 checklist 是 reviewer-owned 需求质量检查；本仓 append 把它反向改成 author self-check |
| plan 的 `outcome/done_when/scope/allowed_paths/deadline/blockers/follow_ups` 交付合同块 | 从 plan 模板删除或至少移出 Spec Kit 主线 | outcome/成功标准属于 Spec；WIP/时间盒是团队管理；allowed_paths 不是 Spec Kit 计划内容 |
| spec 中 Contract B / Human approval / Code B / Release 的过程记录章节 | 只保留最终 AC 状态和简短 Release record；审查轮次放 PR/`.tmp` | 防止 spec 在每轮审查中被当台账改写，也避免“已批准文本又变”的循环 |
| `review-task.md` 的大量审查手册与每轮 taskbook 格式 | 压成一页高风险审查说明 | 高风险仍要独立审查，但不需要一套第二方法学与 Spec Kit 并存 |
| `governance_check.py` 及其治理文档检查 | 与本次 SDD 调整分开评估；不要顺手删除 | 它可能还承担其他文档约束；先识别哪些是 SDD 专属 |

不建议现在删除所有领域 check（如契约检查、迁移检查、DTM、架构检查）。它们验证真实不变量，和“用脚本检查流程字段是否存在”不是一类东西。

## 6. 建议的实施顺序

### 第 0 步：把方向写成最小提案并获批准

- 本文件是非规范分析。真正修改 AGENTS/宪法/preset/workflow 应按现行治理流程批准；建议将其作为一次治理变更，写清目标、试点范围、指标、停止条件和回滚。
- 记录当前基线：最近一个普通变更和一个高风险变更的人工审批次数、turn 数、从 spec 到 merge 的时间、B 复审轮次、analyze/checklist 本应早发现但由 B 发现的问题数、AC 覆盖率、变更后的缺陷。不要只以文档行数作为 KPI。

### 第 1 步：下一次普通变更走原生完整路径

- 不运行 `gov-speckit`，按 `/speckit-specify → clarify（如需）→ plan → checklist（如需）→ tasks → analyze → implement → converge`。
- 继续使用现有测试纪律和 AC 记录；不新建自定义审批/摘要文件。
- 用同一个变更对照基线，特别记录 analyze/checklist 在 implement 前发现了什么。

### 第 2 步：下一次缺陷用官方 bug extension

- 不把“已批 Spec 覆盖的 bug”自动变成 R2 SDD；先走 `bug-assess → bug-fix → bug-test`。
- 如果 bug 暴露了行为/契约改变，再升级为 SDD，并把 spec 作为唯一行为来源修正。

### 第 3 步：高风险仍保留独立审查，但把 workflow 压薄

- 可以使用官方命令 + 一个独立审查节点，或者把 `gov-speckit` 缩到只做“高风险预审 → 原生实现 → 独立代码审查 → human Release”。
- 先停止调用被替代的检查脚本，确认一个完整高风险变更后，再删除 workflow 分支、脚本、文档和测试。
- 不并行跑“原生全流程 + 旧 gov 全流程”；那会制造虚假的对比和额外成本。例外是需要审计的高风险变更：保留独立审查，但不再重复原生清晰度检查。

### 第 4 步：整理规则与资产

- 规范性正文收敛为：**AGENTS（操作入口与诚实边界）+ 宪法（原则/领域不变量）+ 一页高风险审查说明（仅高风险加载）**。`r3-flow`、`delivery-contract`、`spec-short-path` 等不再各自维护一份重叠规则。
- 保留 WIP/timebox/2-FAIL/dark launch 等团队工作协议，但放到非 Spec Kit 的团队约定里；不要写进每个 plan/spec 模板。
- 更新 preset、spec-kit-upgrade 指南与仓库索引，删除已失效的机器检查和文档。最后用一份新 Spec 实际跑一遍，验证模板渲染与 workflow 引用。

## 7. 如何判断调整是否成功

建议以 2–3 个真实变更（普通、缺陷、高风险各一）作试点，看结果再扩展，不要一次性重写所有治理文件。

| 指标 | 想回答的问题 |
|---|---|
| 人类 procedural gate 次数、每变更人工交互数 | 是否减少了“确认作者已经确认过的东西”？ |
| 从 clarify 到 implement 的 analyze/checklist 发现数 | 是否把问题左移到了成本更低的阶段？ |
| B 复审轮次、相同问题重复出现率 | 独立审查是否从“替原生流程擦屁股”回到领域判断？ |
| 从 spec 到 merge 的时间、改动/文档规模 | 流程是否变轻，而不是只把成本藏到别处？ |
| AC 覆盖率、CI/测试结果、合并后缺陷 | 是否在减少流程的同时守住了质量？ |
| 自建代码/工作流节点数、规则文件数 | 维护成本是否真实下降？ |

停止/回滚条件要事先写清：例如高风险变更出现原生质量门未提示、而独立审查也漏掉的实质契约问题；或 AC 状态/检查引用不可追溯；或测试通过但调用方可见结果缺失。发生这些情况时先恢复相应的高风险审查/测试，不应该用增加流程字段来掩盖。

## 8. 边界与风险

- **Spec Kit 不是强制器。** 它的 gate、checklist 和指令都是 prompt/agent 行为；官方文档本身要求人逐步 review。不要误以为安装 skill 就获得了硬保证。真正的硬保证仍应来自可执行测试、CI、类型/契约检查和必要的人工审查。
- **Spec Kit 不替本项目做领域安全。** 资金/库存的幂等、状态所有权、并发和回滚仍需项目自己的 constitution/ADR/tests。自建层应保留这些高信号规则，而不是全删。
- **Spec Kit 不替本项目管理 AC 状态和 Release。** 保留精简的项目扩展；不要为了“纯原生”丢掉可审计性。
- **不要追着扩展目录装很多东西。** 本仓已经有 bug extension/preset/workflow 这些官方机制；先把手上的原生能力和一个 bug extension 用起来。扩展越多，维护和上下文成本越高。
- **官方仍在演进。** 本仓已是 1.5.1，但官方 main 文档更新快。preset 追加越小，升级时越不容易出现语义漂移；每次升级都应同时审查“我们覆盖了什么上游语义”。

## 9. 结论

Spec Kit 已经足够成熟，本仓也已经搭好了接入它的基础设施；真正的问题是**没有信任并使用它的质量闭环**，反而在它上面重建了 Clarify、Checklist、Analyze、Converge 和 bug 入口。下一次调整不应再增加一条规则，而应做三件事：

1. 把原生短/全路径设为默认，把 `analyze` 和 `converge` 放进日常闭环；
2. 用官方 bug extension 承担缺陷入口，让 SDD 处理真正的行为/契约变更；
3. 将自建层收缩为高风险独立审查、领域不变量/测试、AC/Release 记录，并删除与原生重复的 workflow、脚本和模板覆盖。

这样才是真正“多用 Spec Kit 的成熟能力”，而不是“把 Spec Kit 也改造成一套自建流程”。

## 参考来源

- [Spec Kit README — Choose your process](https://github.com/github/spec-kit#choose-your-process)
- [Spec Kit Quickstart](https://github.com/github/spec-kit/blob/main/docs/quickstart.md)
- [Agentic SDD command reference](https://github.com/github/spec-kit/blob/main/docs/reference/agentic-sdd.md)
- [Customization guide](https://github.com/github/spec-kit/blob/main/docs/how-to/customization.md)
- [Workflows overview](https://github.com/github/spec-kit/blob/main/docs/workflows/overview.md)
- [Existing projects](https://github.com/github/spec-kit/blob/main/docs/how-to/existing-projects.md)
- [Persisting specifications](https://github.com/github/spec-kit/blob/main/docs/how-to/persisting-specs.md)
- [Community overview](https://github.com/github/spec-kit/blob/main/docs/community/overview.md)
- [Spec Kit March 2026 newsletter](https://github.com/github/spec-kit/blob/main/newsletters/2026-March.md)
- [Birgitta Böckeler, Understanding Spec-Driven-Development: Kiro, spec-kit, and Tessl](https://martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)
