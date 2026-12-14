# 0037 — Agent skill policy：先治理、再试点；不整包引入 Superpowers

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-14（human approved；B PASS at 6910594；未安装任何 skill）** |
| Change ID | `GOV-SKILL-01` |
| Tier | 治理 |
| Base | `ae2039a` |
| Deciders | human 2026-12-14；lead（起草） |
| Supersedes | 无 |
| Related | 宪法 v7.2.0、AGENTS v6.8.0、ADR-0036、`docs/lead/GOV-HEALTH-02/proposal.md` |

## 背景

当前项目 `.dsh/skills` 有 12 个 `speckit-*` skill；DSH 的 skill 目录向模型展示 name/description，正文按需加载。AGENTS/guides 已有 Spec/plan/tasks、Clarify、r3-flow/r3-high-risk、review-task、A-Preflight 等流程。外部候选：

- **Superpowers**：面向 coding agent 的完整方法论（brainstorming/spec/plan/TDD/subagent review），主要来自 Claude Code 插件生态。
- **grill-me**：Socratic 追问 skill（一次一问、优先查代码、给推荐答案），用于挖隐含假设/未决分支。

两者与本仓现有 `speckit-*`/Clarify/r3-flow/r3-high-risk/review-task 有重叠；skill 会增加 catalog 上下文和行为分叉。本 ADR 只定政策，不安装 skill。

**基线（S 类，当前未安装新 skill）**：`.dsh/skills` 12 个 `speckit-*`：analyze、bug-assess、bug-fix、bug-test、checklist、clarify、constitution、converge、implement、plan、specify、tasks；description/正文尚未逐行计数，试点前补登记。

## 决策

1. **默认不新增 skill**：任何新 skill（项目 `.dsh/skills` 或 profile）必须有 owner、来源/版本/许可证 pin、允许角色、与现有 skill/流程重叠说明、上下文体量、试点指标、停止/回滚；需 ADR/人类批准。现有 12 个 speckit skill 为基线（catalog name/description 常驻可见，单列 S 类；不因本政策重新审批，但需登记/计量）。
2. **skill 不是规则源**：skill 不能覆盖宪法/AGENTS/review-task，不能新增角色/状态，不能替代独立 B、A-Preflight、Clarify 记录或 Release；其输出必须落回 Spec/ADR/AC/check。
3. **不自动调用**：R0/R1/R2 不以新 skill 为必需；R3 高风险/治理 proposal 使用新 skill 必须显式 opt-in，记录 `skill_name/version/invoked_by`；作者不得用 skill 自判 PASS。
4. **先查重叠**：新增前对照 `.dsh/skills`、AGENTS §2/§5/§8、review-task、Clarify/r3-flow；重叠且不增加可验证价值的，不装。优先引用/现有流程，不新增第二套方法。
5. **上下文要计数**：skill 的 name/description 进入 catalog，每会话常驻可见，单列 S 类（不冒充 C 按需）；现有 12 个 speckit 基线登记；新 skill 必须声明 description/正文行数及触发；不得预算外；试点后 measuring 结果写 proposal/ADR。
6. **小试点**：一次只试 1 个 skill，范围限定 1–2 个 R3 高风险或治理 proposal；记录（试点 proposal/ADR + `.tmp/review/<change_id>/SKILLS.md`，不提交）：`skill_name/version/invoked_by`、发现真实未决/隐含假设、额外 turn/时间、与 Clarify 重复、B/人类负担、误报；go/no-go：每 change 至少 1 个新的人类确认未决/blocker 才继续；连续 2 个 change 0 个、或与 Clarify 重复 >50%、或额外 >2 turn → 停/回滚。
7. **具体裁决（本 ADR）**：
   - **不引入 Superpowers 整包**：与现有 Spec Kit/Clarify/r3-flow/r3-high-risk/review-task 的完整方法论重叠，且需从 Claude Code 生态移植；不新增第二套 methodology。
   - **grill-me 只作为候选**：预 Clarify 阶段只能由人类侧使用；审查者（B）只能在其独立审查窗口（Clarify/人类确认后的契约 B，或治理 proposal 的正式 B 审查阶段）使用；输出只是问题/质询，由 author 处理、human 决定，不给补丁、不代替设计。若同一 B 实例在 Clarify/人类确认前对同一 Spec/ADR 提供实质输入，则不得再担任该 change 的独立契约 B（R3 高风险沿用换模型/独立实例规则）；治理 proposal 同理。grill-me 发现由 author 写入 `clarify_decisions`（question/decision/owner/status/approved_by/date），author 清、human 确认，open 不得进契约 B；skill 输出不是人类决定、不是第二 Clarify 通道。必须移植为 DSH skill、pin 版本、另立试点提案并记录指标；**本 ADR 不安装**。
8. **安全/合规**：skill 不得要求 secrets/外传代码；不得改写未批准目录；安装/启用走人类；脚本/依赖需审。

## 后果

- 当前 skill 目录保持 12 个 speckit；无新 skill、无 Superpowers、无 grill-me 安装。
- 未来新增skill需要 ADR + 人类批准；试点失败可回滚，不改变现有治理流程。
- S 类（skill catalog）仍未自动求和；新 skill 的 description/正文需手工登记到 context 预算，后续可扩展 checker。
- S 类尚未进入 AGENTS §0/ownership-matrix 的 A/B/C/D 分类；批准或试点时同步。

## 指标 / 停止 / 回滚

- 指标：试点期间额外 turn/时间、发现的真实未决数、与 Clarify 重复率、B/人类负担、是否改变 AC/裁决质量；skill catalog 行数。
- 停止：与 Clarify/r3-flow 双通道、增加无价值提问、B/人类负担显著上升 → 停用；不得以 skill 替代 B。
- 回滚：移除 skill/恢复目录；已有 Spec/ADR 决策保留；不改历史 ADR/ledger；policy 自身失效用新 ADR supersede。

## 人类批准（2026-12-14）

- 人类在 GOV-SDD-01/02/03 的 ADR/Release（ADR-0038）补完后批准本 policy。
- 本批准**不包含安装任何 skill**；grill-me 试点需另立 proposal；Superpowers 整包不批准。
- 若人类要求直接试点 grill-me，需先补 DSH 移植任务书、source/version pin、范围和停止条件。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SKILL-01-R1` |
| approved_by | human |
| approved_at | 2026-12-14 |
| scope | ADR-0037 skill policy only；no skill installed |
| AC | 无（治理政策） |
| known_limitation | 不包含 skill 安装；grill-me 试点未批准；S 类/catalog 行数未测；B 同模型；GitHub CI 未实跑；不是产品 Release |
| rollback | 新 ADR supersede；当前无可移除 skill |

## Addendum（2026-12-14）

- GOV-HEALTH-03：S 类由 `make context-report` 测量（12 skills/body 2341/descriptions 12）；ownership-matrix §7 记录；仍无新 skill、无试点。S 类尚未进入 AGENTS §0（仅矩阵/报告），不作预算硬上限。
