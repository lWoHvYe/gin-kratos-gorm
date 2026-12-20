---
id: SPEC-0026
title: Spec Kit 原生流程回归
status: approved
version: 1.0.0
updated_at: 2026-12-20
owner: lead
supersedes: []
superseded_by: null
adr: [0045]
change_id: GOV-SPECKIT-REALIGN-01
approved_by: human
approved_at: 2026-12-20
---

# Feature Specification: Spec Kit 原生流程回归

> **权威分类（2026-12-20，ADR-0046）**：这是治理 change record（ADR-0045/0046），不是产品 capability canonical。

**Feature Branch**: `0026-gov-speckit-realign`
**Created**: 2026-12-20
**Status**: Approved for implementation
**Input**: 人类 2026-12-20 指示：“下一步以 Senior Agent 的角度先完成整个调整”；依据 [Spec Kit 使用方式评估与调整建议](../../docs/analysis/spec-kit-usage-assessment-2026-12-20.md)

## 0. 目标 / 非目标

**目标**

- 把正式 SDD 主流程切回 Spec Kit 原生能力：short path / full path、clarify、checklist、analyze、converge 和 bug extension 都进入默认工作方式。
- 把项目自建层收缩到 Spec Kit 不提供且本仓确实需要的部分：高风险独立审查、领域不变量/测试要求、AC 状态和 Release 记录。
- 删除与原生能力重复的 Clarify 双确认/摘要、Author Precheck、allowed_paths、B verdict 校验器，以及对应的重型 workflow 分支。
- 消除规范性规则的多处复制和语义冲突；让项目定制保留在小型 preset 中，并恢复上游 checklist 的 reviewer-owned 语义。

**非目标**

- 不改产品行为、产品 AC、代码、迁移、proto、运行契约或 Release。
- 不改仓库中已有的历史 Spec/ADR/Release/AC 结论；历史文档只做重定向或补充说明。
- 不安装新的扩展，不引入新角色/状态，不改变高风险领域不变量。
- 不修改正在进行的 SPEC-0025（SECKILL-S4-RECONCILE-01）的产品决策、AC 或任务内容。

## 1. 背景与当前缺口

本仓已经安装 Spec Kit 1.5.1、12 个 `speckit-*` skill、bug extension、preset 和 workflow 机制，但 `AGENTS.md` 把 Spec Kit 定义为“可选的作者工作台”。正式流程因此只在 `gov-speckit` 中使用 `plan/tasks/implement`，没有把原生 `clarify/checklist/analyze/converge` 接入闭环，并用自建 Clarify 双确认、Author Precheck、allowed_paths、B verdict 等规则接替了原生质量门。

`gov-speckit` v0.3.0 含 17 个顶层步骤、30 个带 id 的节点，相关 Clarify/allowed_paths/Author Precheck/B verdict 校验器连同测试共 767 行。它是在 INV-44 一次试点的发现后持续硬化的；高风险独立审查值得保留，但把 Clarify、需求质量、跨产物一致性、完成度检查和缺陷入口都重新实现一遍，成本高于收益。

官方 Spec Kit 与社区实践表明：原生短/全路径、按需质量门、bugfix 独立入口和“先最小改动再定制”是可组合且成熟的；社区既不要求每次全量，也不支持用自建流程替代原生质量闭环。详见分析报告的来源索引。

## 2. 决策

1. **Spec Kit 原生流程是默认，不再是可选工作台。** 文档/错字直接改；不改 AC/契约的缺陷走 `/speckit-bug-assess → /speckit-bug-fix → /speckit-bug-test`；行为/契约变更走 `/speckit-specify → [clarify] → plan → [checklist] → tasks → analyze → implement → converge`。
2. **tasks/analyze/converge 是正式 SDD 的默认组成。** Regular 变更可使用短 plan/tasks；高风险使用完整原生路径。clarify 在有任何实质歧义时使用，不再只限高风险。
3. **checklist 恢复上游语义。** 新增项目 checklist 由 reviewer/human 判断并勾选，`[x]` 只表示需求质量；不等于 AC 状态，也不表示实现完成。项目 preset 不再全局覆盖上游 checklist 规则。
4. **高风险独立审查保留、但变薄。** 高风险在实施前做一次独立审查（spec/ADR/plan/tasks/analyze 结果），实现后做一次独立代码审查；同模型独立上下文可用。保留领域测试真实性要求、负例/并发/race、核心 seam 先红后绿。
5. **自建流程校验器与自定义 workflow 退场。** 停止并删除 Clarify 摘要/文本确认、Author Precheck、allowed_paths、B verdict 脚本及其测试；删除 `gov-speckit`、两个项目 overlay 和对应 registry 条目。自动化只保留官方 `speckit`/`bugfix` workflow；默认仍用原生命令逐步执行。
6. **项目增量只保留高信号内容。** Spec Kit 产物保留 AC 状态表、状态所有权/ADR 链接和最小测试要求；plan 不再承担 WIP/timebox/allowed_paths 交付合同；spec 不再嵌入审查轮次/中间批准记录。
7. **规则单一来源。** 宪法只保留原则与领域不变量；AGENTS 是操作入口；`spec-guide.md` 写默认流程；`high-risk-review.md` 写高风险审查。旧规范文件改为重定向，不再各写一套规则。

## 3. AC

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| GOV-AC-1 新流程文档把 Spec Kit 原生 full/short 路径设为默认；`clarify/checklist/analyze/converge` 进入默认闭环，旧“可选/lint/非 gate”规则被移除 | 已验证 | contract | `AGENTS.md` §2；`docs/guides/spec-guide.md`；`docs/guides/high-risk-review.md` | reviewer-gov-realign-02 / 2026-12-20 |
| GOV-AC-2 project preset 不再包含 checklist append；模板保留最小 AC/状态/ADR 约定，plan 不含 WIP/timebox/allowed_paths 交付合同 | 已验证 | contract | `.specify/presets/gin-kratos-spec/` | reviewer-gov-realign-02 / 2026-12-20 |
| GOV-AC-3 自建 Clarify/allowed_paths/Author Precheck/B verdict 校验器及测试被移除；`gov-speckit` 与项目 overlay 被移除，仅保留官方 workflow | 已验证 | contract | `.specify/workflows/`；`scripts/` | reviewer-gov-realign-02 / 2026-12-20 |
| GOV-AC-4 引用、AC check ref 与禁用路径检查仍可用；`governance_check` 测试通过 | 已验证 | test | `scripts/test_governance_check.py` | reviewer-gov-realign-02 / 2026-12-20 |
| GOV-AC-5 产品代码、产品 AC、迁移、proto 与现有 Release 不变；无新增产品行为 | 已验证 | contract | `git diff --name-only c313715..c68e9b3`；本 Spec/ADR-0045 | reviewer-gov-realign-02 / 2026-12-20 |

## 4. 状态所有权

| 记录 | 唯一维护者 | 说明 |
|---|---|---|
| SDD 规范/指南/preset | 作者维护，人类批准治理变更 | 本次只改治理文档和辅助工具 |
| AC 状态 | 审查者 | 本 Spec 仅记录 Governance AC；产品 AC 不动 |
| Release record | 人类 | 见本 Spec/ADR-0045 的 Release 记录 |
| 历史审查/证据 | 各自原位置 | 不提交、不迁移、不改写 |

## 5. 验证

- `specify preset resolve spec-template/plan-template/tasks-template`：解析后的模板不含取消的原生规则覆盖。
- `specify preset list`：preset 版本更新，checklist 不再由其提供。
- `specify workflow list`：只列官方 `speckit`/`bugfix`；`gov-speckit` 不存在，registry 无残留条目。
- `python3 scripts/governance_check.py` 与 `python3 scripts/test_governance_check.py`：引用的本仓文档/链接/AC ref 校验通过。
- `git diff --check`；检索确认无活动文档引用已删除的脚本或在“Spec Kit 可选 / analyze lint / checklist author self-check”的旧规则；SPEC-0025 的流程引用已迁移，且不改产品 AC/任务/代码。
- 独立复核：由独立上下文审阅最终 diff 与规则一致性；发现 blocker 先修复。

## 6. 未决与边界

- 本变更不运行产品测试（无产品代码变更）；按治理变更记录文档/工具验证即可。
- SPEC-0025 的流程引用已迁移到新指南（2026-12-20）；它的产品 AC/任务/代码未改。
- 历史 ADR 中对 ADR-0041/0043 的引用仍保留；ADR-0045 supersede 本次被替代的决策。

## 7. Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SPECKIT-REALIGN-01-R1` |
| approved_by | human（2026-12-20 指示：“可以，下一步以 Senior Agent 的角度先完成整个调整”） |
| approved_at | 2026-12-20 |
| scope | 治理流程/指南/preset/workflow/工具清理：AGENTS v7.0.0、宪法 v8.0.0、spec-guide、high-risk-review、review-task 等旧入口重定向、preset 0.5.1、移除 gov-speckit 与旧 helpers、SPEC-0025 流程引用迁移（产品 AC/代码不变） |
| AC | GOV-AC-1..5 已验证（reviewer-gov-realign-02，2026-12-20）；无产品 AC |
| known_limitation | 未运行产品测试；未以真实新变更端到端试跑新的原生流程；未审查 SPEC-0025 产品实现/未提交 seckill 代码；human_spot_check=not_run |
| rollback | 回退本 change 的治理 commits；ADR 不删，如需撤销用新 ADR supersede；无数据/产品迁移 |
