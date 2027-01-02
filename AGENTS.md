# AGENTS.md v7.3.2

> 2026-12-31 v7.1.0（AC-VERIFICATION-GOV-01，human 2026-12-31 批准）：AC 回归行为契约，验证工作进入 Tasks/Review；旧 Spec 的 AC 验证表已清理。冲突以宪法 v9.0.0 为准。
>
> 2026-12-31 v7.2.0（human 2026-12-31 指示）：明确 repo-local 缓存与 `.tmp` 的统一使用规则；不改变 SDD gate。
>
> 2027-01-01 v7.3.0（human 2027-01-01 指示）：移除 `.tmp` 顶层白名单校验与 pre-commit 钩子——`.tmp/` 是 gitignored 的本地状态，CI 无法验证，本地散落文件也不应阻断提交；保留 repo-local 缓存路径约定，不改变 SDD gate。
>
> 2027-01-01 v7.3.1（human 指示，阶段 2 试点准备）：明确 AI 域/C-A/C-B 权威在 mall-ai、本仓只负责 C-C/BFF/frontend 消费与指针；默认 lead 直接工作、subagent 选择性使用，不设常驻多角色流水线。
>
> 2027-01-01 v7.3.2（human 指示，阶段 2 试点准备）：工作区协作规则权威移至 mall-governance `governance/ai-2a-workspace-collaboration.md`（pilot）；本仓 §0.1 为派生摘要。

## 0. 先读

- 必读：[AGENTS.md](AGENTS.md)、[constitution](.specify/memory/constitution.md)、目标 Spec/ADR。
- SDD 默认流程：[spec-guide.md](docs/guides/spec-guide.md)。
- 高风险补充：[high-risk-review.md](docs/guides/high-risk-review.md)（仅高风险加载）。
- 本地 build/test：[development.md](docs/development.md) §1；ops 基线：[ops.md](docs/ops.md)；按任务选读运行手册：[runbook index](docs/runbooks/README.md)（Docker/K8s、UAT、支付/退款、可观测性）。
- 契约/DTM：[contracts.md](docs/contracts.md)、[dtm.md](docs/dtm.md)；ADR 索引：[docs/adr/README.md](docs/adr/README.md)。
- Spec Kit 升级：[spec-kit-upgrade.md](docs/guides/spec-kit-upgrade.md)。
- 团队交付节奏（非 SDD gate）：[delivery-contract.md](docs/guides/delivery-contract.md)。

## 0.1 AI 域与跨仓协作

- **协作规则权威**：工作区协作规则以 mall-governance `governance/ai-2a-workspace-collaboration.md`（pilot）为准；本节为最小摘要。
- **权威边界**：AI 域 canonical（SPEC-0006..0011/0032/0038/0040）与 C-A/C-B 契约的权威在 **mall-ai**；本仓相关 AI specs/ADR 只保留历史或指针。不要在 gin 修改 AI canonical 或 C-A/C-B；需要变更时转 mall-ai 工作区/根工作区，按 human 决定和 cross-repo brief 执行。
- **本仓责任**：C-C/`api/`、gateway/admin BFF、frontend 及其契约/测试。阶段 2（C-B/SSE v2）中 gin 是消费/BFF/frontend 适配方；SSE 行为涉及 mall-ai SPEC-0007 + `contracts/ai/` + 本仓 SPEC-0021/0022 多权威点，brief 须列全同步清单与合入顺序（契约 tag 先行、消费方锁版重测在后），并按其在本仓执行；不得假设未冻结的跨仓接口。
- **协作方式**：默认 lead 直接连续实现/调试/验证；subagent 仅用于独立审查、只读高输出调查或边界冻结、低耦合、自包含的任务；不设常驻多角色/六角色流水线。并发协调：同一时刻一个仓至多一个写会话，交接声明所有权；写前查 `git status`；别仓状态现查远端；跨仓 brief 必须持久化（本仓 change packet/PR，不接受仅会话内文本）。
- **机制优先与分级**：L-A 跨仓兼容安全主要由机制承接（mall-ai `contracts/ai/` C-B schema/scenarios、Draft SHA 绑定登记、本仓对 `contracts/ai` 的锁版 `cross-check`）；brief 承重 = 冻结版本 + 合入顺序 + 同步清单。L-B（指针/文档同步）走本仓纯文档通道，不进控制面、不需要 brief。
- **G1–G5 本地摘要（派生自 live §3/§5/§7；冲突以 live 为准）**：G1 宣称-证据绑定（"已完成/已验证/已修"须附命令+exit/工件路径/测试名；commit message 前核 `git show --stat`，脚本失败同批中止）；G2a 触及传输/框架/代理/认证边界的 change 在 packet/RUNBOOK 记层间默认值清单；G2b 排障连续两个修复假设失败即停转表计取证（排障止损阈值，不是普通任务的机械次数）；G3 fix 后检查同一事实定义点，>1 即收敛；G4 运维/联调开工先盘点权威信息源与权限足迹，跨界动作工作区化；G5 闸内修复的产品缺陷出闸前须在 Release record 定性 addendum 并在接收仓入账，缺一不得记 DONE。

## 1. 角色

| 角色 | 做 | 不做 |
|---|---|---|
| 作者 | Spec/ADR/plan/tasks/代码/测试；交人类决定 | 自审；改审查裁决；Release |
| 审查者 | 独立审 Spec/ADR/代码/测试；判断 AC 覆盖与验证充分性，给审查裁决 | 改代码/正文；给补丁 |
| 人类 | 批准 Spec/ADR、合入、Release；业务取舍/豁免 | 逐条核对文字 |

- `lead` 是职责帽，由人类或人类书面指定的非作者承担；未指定即人类。

## 2. 按变更类型进入

| 变更 | 默认入口 |
|---|---|
| 纯文档/错字/索引，不改权威行为 | 直接改；不进入 SDD |
| 缺陷，且不改变既有 AC/契约 | 官方 bug extension：`/speckit-bug-assess → /speckit-bug-fix → /speckit-bug-test` |
| 行为/契约变更 | Spec Kit 原生路径：`/speckit-specify → [clarify] → /speckit-plan → [checklist] → /speckit-tasks → /speckit-analyze → /speckit-implement → /speckit-converge` |
| 高风险（见 §4） | 行为/契约变更：走完整原生路径；已批契约内缺陷：bug extension + 实施前独立预审 + 实施后独立审查 |

- **Spec Kit 是默认作者工作台，不是可选草稿工具。** 不再用自建 prompt/脚本替代原生 `clarify`、`checklist`、`analyze`、`converge` 或 bug 入口。
- 所有正式 SDD 改动必须有 `tasks`、`analyze`、`converge`；小变更用最小 plan/tasks，不要把短流程变成继续堆模板字段的理由。
- 有实质歧义就用原生 `/speckit-clarify`（不再限定高风险）；答案直接回写 spec，最终以一次 human Spec/ADR 批准为准。不另建 Clarify 状态表、摘要或二次文本确认门。
- `checklists/` 可生成、可提交；自定义 checklist 由 reviewer/human 判断并勾选，`[x]` 只表示需求质量，不等于实现或验证完成。
- `analyze` 是 implement 前默认的只读一致性检查；发现问题回上游修。`converge` 是 implement 后默认的 append-only 完成度闭环，直到 `Converged`。二者都不叫 lint，也不是可选装饰。
- Spec Kit 主体统一在 `specs/<id>/`：`spec/plan/tasks/research/data-model/contracts/quickstart/checklists` 可生成/提交；不需要的辅助件不要硬造。每次显式指定目标，避免旧 `feature.json` 误导。
- Spec 的长期权威与演进按 [spec-guide §6](docs/guides/spec-guide.md)：一个 domain/capability 一份 canonical spec；`specs/<id>/` 的 feature spec 是 change packet，Release 时必须合回 canonical 并标 superseded，不能成为第二份长期权威。
- 行为变更测试不是 optional；高风险测试真实性见 [high-risk-review.md](docs/guides/high-risk-review.md)。实现不做无关重构、不扩大 ignore/目录，结束停在作者交接。

## 3. 审查、AC 与记录

- 普通变更靠原生质量门、测试和正常 code review；高风险另做两次独立审查（实施前与代码后），见 §4。
- 独立审查者必须是另一个上下文，不审自己；尽量只读原始 Spec/ADR/plan/tasks/diff/checks。同模型的新上下文可以。审查不改代码/正文，不给补丁。
- AC 表只写 `AC | 验收标准`：定义可判定的目标行为、条件和结果；不写验证状态、检查类型、检查引用、审查者或日期。测试代码、命令、SHA、CI/运行结果留在测试、CI、PR 或 Review，不复制进 AC。
- Tasks 必须包含行为变更所需的测试、集成、真实环境或人工验证工作；任务完成意味着工作已执行并达到预期，不是仅改完代码。一条 AC 不要求对应一条独立测试任务，验证方式由行为、风险和条件决定。
- Review 必须判断受影响 AC 是否满足、测试和证据是否存在且有效、是否仍有未解决风险或已知缺陷。结论写审查结论、未覆盖和经授权接受的例外，不写逐条 AC 状态；不得以 Tasks 已勾选、CI 通过或仅有源码 oracle 代替判断。不能自动化验证的 AC 仍须在 Tasks 和 Review 中明确安排及确认。
- Release record 由人类写，放 Spec/ADR；只写最终发布决定、范围、风险和未解决问题，不要求重复逐条 AC 状态，也不把每一轮审查、批准过程塞进 Spec。历史审查/证据放 `.tmp/review/<change_id>/` 或 PR，不提交。
- 只提交 Spec/ADR（含行为 AC）、接口/schema/migration、运行契约、Release record、代码/测试和 Spec Kit 主体。不得提交 evidence/review/board/QC/MEMORY/threads。

## 4. 高风险

定义：资金、库存、权限/审批、跨服务状态机、迁移，以及其安全入口。

- 行为/契约变更走完整原生路径；clarify 对任何影响契约/状态/错误矩阵的歧义必须用；`checklist`、`tasks`、`analyze`、`converge` 不能跳过。已批契约内的缺陷走 bug extension（assess → fix → test），不补 plan/tasks/analyze/converge，但 assessment + remediation 视为设计稿：仍须实施前独立预审，fix 后做独立代码/测试审查；缺陷若改 AC/契约，回完整原生路径。
- 实施前做一次独立契约/设计审查（契约/行为变更用终稿 Spec/ADR、plan/tasks、analyze 报告及其指向的原始材料；高风险缺陷用 bug assessment + remediation）；实现后做一次独立代码/测试审查（缺陷为 fix + test）。审查报告写 `.tmp/review/<change_id>/PRE-REVIEW.md` / `CODE-REVIEW.md`，不提交；无 blocker 才进入下一 human gate。高风险预审默认不能跳过；人类书面豁免须记录。
- 保留领域要求：核心 seam 红测试先于实现；负例断言错误分类、状态不变和 0 副作用；多 item/batch 覆盖非首项；必须命中目标分支，不以更早 guard 的拒绝假装绿；真实 seam E2E 在实现后的同一 head 连跑两次，另加负例/并发/race。核心不能靠 unit/precheck 代替；不适用写 `N/A + 理由`。
- human 批准 Spec/ADR、合入和 Release；独立审查报告不等于 Release。人类可抽查关键 diff，记录 `reviewer_model`/`human_spot_check` 于审查报告。

## 5. 团队交付节奏（保留但不进入 Spec Kit gate）

- WIP=1、一个 change 一个 outcome；只做 outcome/blocker，follow-up 只记录。
- 时间盒、2-FAIL、dark launch、design FAIL 等团队约定见 [delivery-contract.md](docs/guides/delivery-contract.md)；它们不新增角色、状态、AC 或审查门。
- 治理语义变更仍由人类批准；不要用拆 change、缩范围或新增豁免绕过失败。

## 6. 本地缓存与 `.tmp`

- Go 命令统一先 `source scripts/dev-env.sh`，使用 [development.md §1](docs/development.md) 定义的 repo-local 缓存路径；本地 `make` 目标也会自动注入并创建同一组路径，不依赖 agent 先读文档。`.tmp/` 已被 gitignore，缓存只在本地。
- 脚本/测试不得依赖 `.tmp` 里的源码或手工文件；需要长期保留的 helper 提交到 `scripts/`（如 `scripts/ops-drill-nats/`），只有运行输出可以写 `.tmp`。
- 审查/证据/脚本输出放 `.tmp/review/<change_id>/`；change 合入或放弃后清理该目录，需要长期保留的内容写进 PR/CI 或正式记录。
- 提交的文档不得把 `.tmp/` 下的本地文件当作可解析链接目标（GitHub/CI 没有该目录）；引用本地证据用行内代码路径。清理方式见 [development.md §1.3](docs/development.md)。
