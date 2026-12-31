# AC 验证治理影响分析

**状态：** 实施前评估（2026-12-31）
**基线：** `origin/main` `3663ade63eeca2fa4a2d6e00e143e024a52e7b07`，已包含治理提案
**依据：** [AC 验证治理提案](../proposals/ac-verification-governance-proposal.md)

> **实施后补充（2026-12-31）：** human 批准 ADR-0055 时同时批准清理旧 Spec。下文的“先保留旧表/不批量迁移”是实施前分析记录；最终实施已将全部 Spec 的行为 AC 表迁移为两列，移除纯验证台账和 `AC→check` 表，删除旧格式兼容解析，并统一历史映射为三列。行为文本、known gaps、Release/决策记录保留（旧 Release 记录中的逐条 AC 状态行已移除）；被清理的验证明细可从 Git 历史恢复。本补充优先于下文的兼容计划。

## 结论

提案方向成立，但需要先澄清三点再实施：

1. **取消的是当前 AC 的验证台账，不是历史记录。** 旧 Canonical Spec 的验证状态、检查引用和 supersession 映射是既有事实；不能批量删除或自动改写。新 AC 表只表达行为，旧表保留为遗留格式。
2. **保留 ADR-0047 的历史映射能力。** 新 AC 表没有 `状态` 列时，`historical` 由现有 `### AC supersession history` 映射表达；旧 AC 行仍保留，不为了加标记恢复验证状态列。`governance_check` 继续检查旧 AC 是否存在、映射行是否存在、change packet 的 `supersedes` 是否有效；不再要求当前 AC 表带有验证字段。
3. **验证责任必须显式转移。** 取消 AC 状态后，Tasks 必须包含必要的验证工作，任务完成意味着工作已执行；Review 必须判断实现、测试和证据是否充分。勾选 Tasks、`[x]` checklist、绿色 CI 或有一个源码 oracle 都不单独构成验证结论。高风险独立审查和测试真实性要求不变。

## 现有依赖与影响

| 位置 | 当前依赖 | 影响与处理 |
|---|---|---|
| [宪法](../../.specify/memory/constitution.md) I.3、II.9、IV.10 | AC 必须有检查类型/引用和审查者状态；Reviewer 写 AC 状态；check ref 必须可追踪 | 改为 AC 定义行为，Tasks 承载验证工作，Review 判断覆盖与充分性；删除 AC 状态写入权和 check-ref 强制要求 |
| [AGENTS](../../AGENTS.md) §1、§2、§3、§4 | 作者维护 check refs；审查者写 AC 状态；复审 PASS 同轮补 AC 终态；代码审查输出 AC 位移 | 作者不再维护 AC 验证字段；审查者给 verdict、受影响 AC 的满足情况、验证限制和已接受例外；不再逐条写状态 |
| [spec-guide](../guides/spec-guide.md) §1、§2、§3、§6 | 模板/产物要求 AC 状态、类型、引用和审查者；§2 tasks 映射 AC/check；§3 复审 AC 收尾；§6 依赖状态标 `historical` | 只保留行为 AC；补任务验证责任、Review 判断责任、历史表兼容和旧表策略；保留 supersession 结构 |
| [high-risk-review](../guides/high-risk-review.md) §2、§4 | 预审/代码审查输出 AC 位移和终态；只提交 AC 最终状态 | 保留两次独立审查与测试真实性；输出改为受影响 AC 的满足/未满足判断、未覆盖和例外，不再维护 AC 状态 |
| [spec-backfill](../guides/spec-backfill.md) §3–§6 | 回填要求 AC check ref/状态 | 保留为历史回填计划视图，但注明其 AC 台账要求已被新规则取代；不重写历史记录 |
| [delivery-contract](../guides/delivery-contract.md) | 提醒不改变 AC 状态 | 改为不改变 Tasks/Review 的验证责任，避免保留失效术语 |
| [spec-kit-upgrade](../guides/spec-kit-upgrade.md) | 模板检查项仍写“验收状态表” | 改为行为 AC 表，其他 Spec Kit 原生约束不变 |
| [development](../development.md) §7–§9、[open-work](../open-work.md)、支付 runbooks | 仍把 AC 状态/check refs 当当前检查或运行手册要求 | 更新活跃读取/验证说明；旧状态只作历史；不重写历史快照，保留操作安全要求 |
| Spec preset / templates | `spec-template.append.md` 追加 5 列 AC 表（及 AC 历史/Release 的验证元数据）；tasks 追加只提验证但不明确 task 完成语义；plan 追加要求测试 | spec 追加改为 2 列行为表；tasks 明确验证任务和完成语义；plan 明确不要求逐 AC 验证矩阵；不放宽测试要求 |
| [governance_check.py](../../scripts/governance_check.py) | 解析 `检查引用/检查类型/状态`，检查路径；`supersedes` 检查要求旧 AC 状态为 `historical` | 删除 AC check-ref 结构检查及其解析函数；链接、禁用路径、supersession、inventory 检查保留；supersession 检查兼容无状态列的 2 列 AC 表，旧表仍检查 `historical` |
| [test_governance_check.py](../../scripts/test_governance_check.py) | 单测固定旧 5 列表头、check-ref 行为 | 删除 check-ref 单测，保留链接/禁用路径/结构测试；增加新格式 supersession 正反例和旧格式兼容测试 |
| Docs CI | 运行上述单测和 governance check | 不新增 workflow/gate；CI 通过只证明机械结构检查通过，不证明验证充分 |
| Spec Kit Skills / Workflow | 已安装 skill 和 `speckit`/`bugfix` workflow 不解析项目 AC 表；workflow 仍是官方 `specify → plan → tasks → implement`（另含人工 gate） | 无需改 Skills 或 Workflow；不新增自定义节点 |
| README / guides index | 入口仍指向同一套宪法、AGENTS、指南和 ADR | 除 ADR 索引外无需改入口；不把本次分析纳入日常必读 |

## 建议修改清单

1. **宪法**升级为行为契约模型：移除 AC 状态、检查类型/引用、Reviewer 写 AC 状态的要求；保留行为测试、真实性和高风险独立审查；明确 Review 结论与 Release 决策分离。
2. **AGENTS 与 spec-guide**：删除 AC 状态收尾规则；明确 Tasks 提供实现与必要验证，Review 判断 AC 覆盖、测试有效性和剩余风险；说明状态取消不等于验证取消。
3. **高风险指南**：保持两次独立审查、red seam、负例、race、真实 E2E 两次等要求；删除 AC 状态收尾和“只提交 AC 最终状态”的措辞。
4. **Preset/templates**：新 Spec 的 AC 表改为 `AC | 验收标准`；Tasks 模板要求验证任务并写明完成语义；Plan 明确不强制逐 AC 验证矩阵；Release record 不再要求 AC 状态。
5. **governance_check 及其测试**：删除已无治理依据的 AC check-ref 检查，保留并适配结构检查；不新增语义验证或证据台账。
6. **相关指南与运行入口**：更新仍把旧 AC 台账作为当前要求的非历史段落（spec-backfill、spec-kit-upgrade、development、open-work、支付 runbooks）；保留历史快照、回填记录和 Canonical Spec 原文，不把旧标签转成新的验证结论。
7. **ADR**：新增 ADR-0055（待 human 批准）记录新的 AC 治理决策，并部分替代 ADR-0031、ADR-0045、ADR-0046、ADR-0047、ADR-0051 中被改变的具体条款；不改写这些历史 ADR。

## 新旧 AC 表

旧表（只作为遗留格式保留）：

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-01 | 未验证 / 有引用 / 已验证 / historical | test / contract / metric / oracle | `[path:line]` | `[reviewer/date]` |

新表：

| AC | 验收标准 |
|---|---|
| AC-01 | 创建运单时，订单校验失败必须失败关闭，不得产生运单记录。 |

说明：

- 测试文件、函数、命令、CI 记录和运行结果留在测试代码、CI、PR 或 Review 记录中，不复制进 AC。
- 新 Spec 不再强制逐条 AC 状态、检查类型/引用或审查者。旧 Spec 不必为了删字段而重写。
- 非自动化 AC（人工操作、真实环境、外部系统）必须在 Tasks 中安排验证动作，在 Review 中确认结果或明确未完成；不能因为没有自动化测试就默认通过。
- 新格式需要 partial supersession 时，保留旧 AC 行和原有行为文本，在 `### AC supersession history` 中建立映射；映射是生命周期/历史记录，不是当前验证状态。旧格式的状态列继续保留其历史含义。
- 新格式映射为 `| 被替代 AC | superseded_by | release |`；旧 5 列映射表（含状态/审查者/日期）原样保留，不迁移、不生成新的验证结论。

## 历史 Spec 兼容策略

1. 本次不改任何既有 Canonical Spec 的 AC 行、历史状态、检查引用、已知缺陷或验收结论。
2. 既有 5 列 AC 表和旧 `AC supersession history` 保持可读；其中的验证元数据只作历史信息，不再被当作当前验证结论。
3. 新 Spec 使用 2 列 AC 表。只在确有行为变更时，由该变更按范围处理对应旧表；不为了格式统一做全仓迁移。旧表新增/修改 AC 时不补写新的验证状态或 check ref，已有历史信息不得伪装成新验证结果。
4. 旧表或新表被 supersede 时，旧 AC 行为文本保留并维持 history 映射；不因删除验证字段而删除历史记录。
5. 不把旧的“未验证”自动视为已验证，也不把旧检查引用删除后解释为检查仍然有效。

## ADR 评估

- **ADR-0031 D1/D2**：D1 引入 5 列 AC 验证状态表；D2 要求 Release record 仍写 AC。两项的验证元数据/逐条 AC 强制部分由 ADR-0055 替代，D2 的 release_status 移除与 Release 记录本身保留。
- **ADR-0045 D5/D7**：D5 要求 Spec 模板只追加 AC 验证状态表、spec 只保留 AC 状态；D7 让 governance_check 保留 AC check ref。由 ADR-0055 替代这两项 AC 台账部分。高风险审查、Spec Kit 原生流程与其余检查保留。
- **ADR-0046 D3**：delta merge 和旧行为保留仍有效；新格式不再要求通过当前 AC 表的 `状态` 列表达 historical，但 history 映射仍是必需。
- **ADR-0047 D2/D3**：change delta、supersession history、结构检查保留；允许 2 列 AC 表以 history 映射表达替代，新映射为 3 列，不再要求当前 AC 表的状态列或新映射的审查者列。旧表检查兼容。
- **ADR-0051 D3**：Reviewer 在复审 PASS 时写 AC 最终状态；改为 Reviewer 给出受影响 AC 的满足情况、验证限制与未完成/例外，不维护 AC 状态。
- 历史产品 ADR（如 ADR-0027/0053/0054）中的流程性 AC 状态表述保留为历史记录；现行规则由新 ADR 统一说明，不回改。
- ADR-0045、ADR-0047 原文不删除、不重写；ADR-0055 以新决策明确部分替代关系，状态为 Proposed，等待 human 批准。

## 验证与边界

- 结构测试：governance checker 单测、对新旧 AC 表与 supersession 的正反例；`governance_check --base origin/main`；`git diff --check`。
- 原生工具验证：`specify preset resolve spec-template/tasks-template/plan-template` 应解析到新内容；只运行 Spec Kit 原生 preset/模板能力，不创建自定义 workflow。
- 不把上述结构检查或 Docs CI 当作流程有效性的证明。本变更没有产品行为变更，也不声称验证了 Tasks/Review 在真实变更中的效果。
- 提案 §9 第二步（真实行为变更试点）单独立项；本次只在规则和模板层面完成调整并记录该未完成项。

## 未解决问题

1. ADR-0055、宪法 v9.0.0 和规则变更需 human 批准/合入；本分支不写 Release record、不标记 Accepted。
2. 旧 Canonical Spec 的验证元数据保留为历史；何时按变更迁移由真实变更决定，不做全仓清洗。
3. Review 判断有效性依赖 reviewer 的独立审查；自动化只能检查结构和链接，不能验证“验证是否真实发生”。高风险仍由独立审查和人类 gate 承担。
4. 需要一次真实行为变更来观察 Tasks/Review 是否自然覆盖验证并形成盲区；本次不伪造该试点结果。
