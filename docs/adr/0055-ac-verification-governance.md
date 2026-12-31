# 0055 — AC 回归行为契约，验证责任回到 Tasks 与 Review

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-31（human 批准 ADR，并同时批准清理旧 Spec 的 AC 验证台账；Release 待人类）** |
| Change ID | `AC-VERIFICATION-GOV-01` |
| Tier | 治理语义变更（AC 语义、流程指南、模板与检查；不改产品行为） |
| Base | `3663ade63eeca2fa4a2d6e00e143e024a52e7b07` |
| Deciders | human（最终批准）；作者 `lead`（起草/实现） |
| Supersedes | ADR-0031 决策 1，以及决策 2 中 Release record 仍需 AC 的部分；ADR-0045 决策 5 中“Spec 模板只追加 AC 验证状态表 / spec 只保留 AC 状态”的部分，以及决策 7 的 AC check-ref 部分；ADR-0046 决策 3 中“旧 AC 必须在当前 AC 表内带 historical 状态”的读法；ADR-0047 决策 2/3 中“当前 AC 表必须有状态列、映射表必须有状态/审查者列”的部分；ADR-0051 决策 3 |
| Related | [治理提案](../proposals/ac-verification-governance-proposal.md)、[影响分析](../analysis/ac-verification-governance-impact-2026-12-31.md)、[宪法 v9.0.0](../../.specify/memory/constitution.md)、[spec-guide](../guides/spec-guide.md) |

## 背景

本仓从 2026-12-11 起在 Spec 中维护 5 列 AC 验证表（AC、状态、检查类型、检查引用、审查者/日期），并在高风险复审 PASS 时要求审查者补齐 AC 终态。它曾帮助暴露测试缺口，但逐步把测试路径、运行结果、commit 和审查日期带进长期行为契约，导致：

- 测试重构与 AC 行为修改耦合，状态/引用容易过期；
- Tasks 的执行结果、CI 和 Review 同时被复制成另一本台账；
- “已验证”未天然绑定范围、版本、环境，状态和真实验证质量可能脱节；
- 新 Spec 需要维护当前并不承担验收判断的字段。

2026-12-31 的治理提案要求 AC 只定义行为；Tasks 承担实现和必要验证，Review 判断是否满足。实施前分析先确认旧 Canonical Spec 的验证元数据不能静默丢失、supersession 结构必须保留；human 随后批准本 ADR 时明确要求一并清理旧 Spec，接受行为文本和已知缺口保留、旧验证明细退到 Git 历史。

## 决策

1. **当前 AC 只写行为。** 新 Spec 使用 `| AC | 验收标准 |`，不再强制 `状态 | 检查类型 | 检查引用 | 审查者/日期`。测试函数/路径、命令、commit SHA、CI 和运行结果留在测试、CI、PR 或 Review；需要时可链接证据，但不为了建矩阵而复制进 Spec。
2. **Plan 不承担逐条验证矩阵。** 复杂、高风险或跨服务变更可以按需说明验证层级、真实依赖和限制；简单变更不为填表增加验证策略行。
3. **Tasks 承担实现与必要验证。** 行为变更的 Tasks 必须包含测试、集成、真实环境或人工验证工作，并写清动作和预期结果；任务完成意味着工作已执行且达到预期，不是仅写完代码。一条 AC 不要求对应一条独立测试任务。
4. **Review 承担验收判断。** Reviewer 检查受影响 AC 是否满足、测试是否覆盖关键路径、证据是否真实充分、是否存在未解决风险或已知缺陷；结论包括满足情况、验证限制、未覆盖和经授权接受的例外。普通变更走正常 code review，高风险保持两次独立审查；不再维护逐条 AC 状态表。Tasks 勾选、checklist `[x]`、CI 绿灯或源码 oracle 都不单独构成验证结论。
5. **清理旧 AC 台账。** 2026-12-31 human 在批准本 ADR 时同时批准清理旧 Spec：所有 Spec 的行为 AC 表统一为 `| AC | 验收标准 |`；纯验证状态/证据表和 `AC→check` 映射从 Spec 移除；相关旧字段不再兼容或维护。行为文本、known gap、授权/Release/决策记录作为历史保留；被清理的验证明细只在 Git 历史。
6. **保留 supersession 结构并统一映射。** change packet 的 `## Change delta` 与 `supersedes` 仍是 Release 合入的必需要素。所有 `### AC supersession history` 统一为 `| 被替代 AC | superseded_by | release |`；不再支持旧 5 列映射。旧 AC 编号与行为归属由映射保留；行为原文已存在于行为表的仍保留，历史验证明细只在 Git。
7. **检查只做结构。** `governance_check.py` 删除 AC check-ref/类型/状态解析与路径检查；保留链接、禁用路径、`supersedes`、AC history、canonical inventory 与 pending owner/expiry 检查。历史映射只接受 3 列；旧 AC 表即使出现也不再读取其验证字段。仓库测试禁止旧 5 列 AC/映射回归；检查不做语义验证。
8. **Release 只记录真实发布决定。** Release record 保留 release_id、批准、日期、scope、必要的风险/限制/回滚等最终结果，不再要求逐条 AC 状态；旧 Release record 中的 AC 状态行已随本次清理移除，其余发布事实保留，历史见 Git。
9. **不新增流程节点、状态机、验证文档或重复台账。** 使用现有 Spec Kit 原生命令、测试、CI 和 Review；高风险独立审查及领域测试要求不变。Docs CI 通过只证明结构与链接检查通过，不证明验证真实发生或流程有效。

## 对历史 ADR 的处理

- ADR-0031、ADR-0045、ADR-0046、ADR-0047、ADR-0051 原文不删除、不改写；本 ADR 只替代其 AC 验证台账/收尾的指定部分，其他决策（Spec Kit 原生流程、高风险审查、delta merge、检查框架）继续有效。
- ADR-0045 的高风险两次独立审查、ADR-0047 的 history 检查和 ADR-0051 的 bug extension 预审/不提交规则保留。
- 历史产品 ADR（如 ADR-0007 增补、ADR-0027、ADR-0053、ADR-0054）中“AC 状态由 Reviewer 写”等流程性表述保留为历史记录；现行 AC 治理以本 ADR 和宪法 v9.0.0 为准，不回改历史审批记录。
- 本 ADR 已于 2026-12-31 获 human 批准；旧 Spec 清理是同一批准的一部分。Release 仍由人类另行决定，本变更不写 Release record。

## 既有问题与替代方案

- **保留状态列但改为可选。** 否决：可选字段仍会诱发维护两套真相，且与“AC 不承担验证职责”冲突；历史由 Git 和三列映射保留。
- **删除历史 AC 本身或替代映射。** 否决：会丢失行为归属和历史事实。可以清理验证字段与旧台账，但旧 AC 原文、行为归属和已知缺口保留。
- **新增 Verification Plan/Evidence 矩阵或状态机。** 否决：重复 Tasks/Review/测试，增加维护面，违背本次目标。
- **只靠 Tasks 勾选或 Docs CI 验收。** 否决：Tasks 是作者执行清单，CI 不运行真实行为验证；必须保留 Review 的独立判断和对未覆盖/例外的明确处理。

## 清理结果、验证与回滚

- 清理结果：所有 Spec 的行为 AC 表为 2 列；AC 历史映射为 3 列；旧验证表与 `AC→check` 表已移除，历史细节可从 Git 恢复；仓库内 AC 表形态唯一，检查器历史映射只接受 3 列。
- 验证：检查器单测覆盖新格式的 supersession 正反例，仓库测试校验旧 5 列 AC/映射不存在；实跑 10 tests OK、`governance_check --base` PASS、`git diff --check` clean、Spec Kit preset v0.6.0 resolve；38 个 `spec.md` 均已迁移，现存 45 张行为 AC 表和 5 张三列历史映射，旧 AC 验证表/状态行与 `AC→check` 表已移除。该验证只证明结构和模板解析，不证明流程在真实变更中有效。
- 回滚：回退本治理 change 的提交；ADR 不删，用后续 ADR supersede；不涉及数据迁移和产品行为。提案 §9 的真实行为变更试点是独立后续，不在本 ADR 声称完成。
