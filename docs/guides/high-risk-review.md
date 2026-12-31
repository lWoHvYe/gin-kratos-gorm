# 高风险独立审查

> 由 [AGENTS.md](../../AGENTS.md) §4 引入；只对高风险变更加载。

## 1. 适用与入口

**高风险** = 资金、库存、权限/审批、跨服务状态机、迁移，以及其安全入口。行为/契约变更先走完整 Spec Kit 原生路径：`specify → [clarify] → plan → [checklist] → tasks → analyze → implement → converge`。clarify 对实质歧义必须用；不能以“高风险”为由跳过原生质量门，也不能用更多字段替代它们。已批契约内的缺陷走官方 bug extension（`assess → fix → test`）：不补 plan/tasks/analyze/converge，但 assessment + remediation 视为设计稿，仍须 §2 的实施前独立预审，fix 后做实施后代码/测试审查；缺陷若改 AC/契约，回完整原生路径。

## 2. 两次独立审查

**实施前审查**（plan/tasks/analyze 之后、implement 之前）：

- 输入：最终 Spec/ADR、plan/tasks、analyze 报告及它们指向的原始文件。审查者先自己读，不把作者自评/聊天当证据或边界。
- 看：outcome 是否调用方可见，AC 是否可判定，状态所有权是否唯一，错误/恢复/幂等/并发/兼容回滚是否完整，未决是否清零，ADR 是否覆盖不可逆决策，测试是否真的能证明行为。
- 输出：`.tmp/review/<change_id>/PRE-REVIEW.md`；给 PASS/FAIL、blocker（文件:行号 + 关闭判据）、范围、未覆盖。不给补丁、不改正文；设计缺口回 Spec/ADR。

**实现后审查**（implement + converge 之后、人类合入/Release 之前）：

- 输入：Spec/ADR、plan/tasks、analyze 报告、精确 base/head diff、测试与运行结果；审查者独立读代码和原始材料。
- 看：outcome 是否在 diff 中，受影响 AC 是否由实现与有效测试覆盖，Tasks 是否包含必要的验证工作并实际执行，状态/错误/重试/回滚是否一致，是否越出计划范围或半接线，测试是否命中目标分支，负例是否断言错误分类/状态不变/0 副作用，是否存在假绿或静默降级。
- 输出：`.tmp/review/<change_id>/CODE-REVIEW.md`；给 PASS/FAIL、blocker、受影响 AC 是否满足、验证限制与未覆盖。作者不得自标 PASS、Review 结论或 Release；复审 PASS 时同轮明确未覆盖、剩余风险和经授权接受的例外，不维护 AC 状态表。

两次审查都必须是**独立上下文**，不审自己；同模型新上下文可以。审查者尽量只读原始文件，可运行只读检查/测试；不改代码或 Spec 正文，不给补丁。记 `reviewer_model`、`human_spot_check`（若人类抽查了关键 diff）在报告里即可；不要求 B 任务书或专用机器校验文件。审查看的是实现、测试和实际验证能否支持对 AC 的判断，不要求逐条 AC 验证记录。

## 3. 测试真实性（高风险不变量）

- 核心 seam 测试先红后绿；不能用实现后补写的测试冒充红先行。反向变异可以补充证明，不能替代红先行。
- 负例必须断言错误分类（如 permanent/DLQ）、状态未变和执行器/副作用调用数为 0，不能只断言 `err != nil`；多 item/batch 的负例覆盖非首项，并确认命中目标分支（不是被更早 quota/guard 拒绝的假绿）。
- 实现后在同一环境、同一 head 连续运行真实 seam E2E 两次均 PASS（不改代码），再加负例、并发/race；unit/precheck-only 不能单独充当 outcome 证明，除非人类书面豁免。
- 不适用项写 `N/A + 理由`，不能省略。把实际命令/退出码/未覆盖/残留放 `.tmp/review/<change_id>/`，不提交；不需要逐 AC evidence 矩阵。没有自动化测试或源码 oracle 不等于验证完成。
- 真实 seam 优先；测试通过但调用方可见结果缺失仍是 FAIL。不得静默吞异常、用 fallback 掩盖缺陷或为完成砍掉复杂逻辑。

## 4. 人类 gate、失败与记录

- 人类批准最终 Spec/ADR（一次）、合入和 Release；独立审查不等于 Release。人类不需要做 Clarify 的两次文字确认，也不需要机械核对摘要/任务书。
- FAIL 时作者按 blocker 回源头修复；复审只验失败项、diff 和相邻状态。设计缺口不能靠补丁或缩范围绕过。
- 保留精简的失败/裁决流程：人类对失败作一次决定（继续/缩范围/放弃）；不自动 reset。记录最终裁决与简单原因，不把它做成状态机。
- 审查/证据默认不提交；只提交 Spec/ADR、代码/测试和 Release record；AC 行为由 Spec 表达，不提交逐条 AC 状态。历史文档中的旧审查名称按本节的两次独立审查与领域测试要求理解。
