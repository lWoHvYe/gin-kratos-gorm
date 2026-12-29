# 0045 — GOV-SPECKIT-REALIGN-01：回到 Spec Kit 原生流程，收缩自建 SDD 层

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20（human 2026-12-20 指示完成整个调整；独立复核 `reviewer-gov-realign-02` PASS at `c68e9b3`；Release `GOV-SPECKIT-REALIGN-01-R1`）** |
| Change ID | `GOV-SPECKIT-REALIGN-01` |
| Tier | 治理语义变更（流程/模板/辅助工具；不改产品行为） |
| Base | `c313715` |
| Deciders | human 2026-12-20（方向与调整）；作者 `lead`（起草/实现） |
| Independent review | R1 FAIL（`81eb552`，1 blocker：active SPEC-0025 旧流程引用）→ 修复 R2 PASS（`43d7065`）→ 最终确认 PASS（`c68e9b3`）；`reviewer_model=deepseek-flash`、`human_spot_check=not_run` |
| Supersedes | ADR-0041 决策 2 的 checklist 语义与决策 3/4 的 `gov-speckit` 限定；ADR-0043 决策 1/2/4（决策 3 的测试真实性规则保留并移入 high-risk-review）；ADR-0030 的交付合同只在 SDD 模板/workflow 中的部分（团队工作协议本身保留） |
| Related | [Spec Kit 使用方式评估与调整建议](../analysis/spec-kit-usage-assessment-2026-12-20.md)、[SPEC-0026](../../specs/0026-gov-speckit-realign/spec.md) |

## 背景

`GOV-SPECKIT-FLOW-01/02` 把本仓的 Spec Kit 接入扩展成一套项目自有流程：标准目录与可提交产物已经落地，这是有效的基础；但主流程只稳定使用 `plan/tasks/implement`，Clarify 被改写为自建 prompt + 双 human gate + 摘要校验，Author Precheck / allowed_paths / B verdict 由脚本强制，`checklist` 被反向定义成 author self-check，`analyze/converge` 被降为 lint/可选，bug extension 未被使用。`gov-speckit` v0.3.0 有 30 个节点，相关校验器连同测试 767 行。

官方 Spec Kit 1.5.1 已提供 short/full path、clarify、checklist、analyze、converge、bug extension，以及 preset/extension/workflow/overlay/bundle 机制；官方也明确质量门按歧义/风险选用，checklists 为 reviewer-owned 需求质量检查，workflow 不是唯一入口。社区实践显示不同规模有不同流程，但不应重做原生质量闭环。人类 2026-12-20 认可分析并指示“完成整个调整”。

## 决策

1. **Spec Kit 原生流程为默认。** 新 feature 使用标准 `specs/<id>/`；行为/契约变更走 `specify → [clarify] → plan → [checklist] → tasks → analyze → implement → converge`。普通缺陷优先走官方 bug extension，只有改变 AC/契约才回到 SDD。`AGENTS.md` 不再写“Spec Kit 可选工作台”“analyze 只作 lint”“converge 可选”“clarify 仅 R3 高风险”。
2. **原生产物与语义恢复。** `checklists/` 可生成/提交，由 reviewer/human 判断；`[x]` 只表示需求质量，不是 AC 状态/实现完成。preset 不再提供 checklist append，不再把 checklist 改写成 author self-check。`tasks` 是正式 SDD 默认产物；`analyze` 在 implement 前默认执行并回上游修；`converge` 在 implement 后默认执行，直到 `Converged`。
3. **高风险保留独立审查，但变薄。** 高风险定义仍为资金/库存/权限/跨服务状态机/迁移/安全入口等。实施前一次独立审查（spec/ADR/plan/tasks/analyze 结果），实现后一次独立代码审查；同模型独立上下文允许，审查者只读原始材料、不改代码/正文。保留领域不变量、负例/并发/race、核心 seam 先红后绿、真实 seam E2E 两次等测试要求。`review-task`/preflight/R3-flow 细则收敛到一页 `docs/guides/high-risk-review.md`。
4. **自建流程校验器与自定义 workflow 退场。** 删除 `check_clarify_closed.py`、`check_allowed_paths.py`、`check_author_precheck.py`、`check_b_verdict.py` 及其测试。删除 `gov-speckit`、两个项目 overlay 与 registry 条目；不再维护项目自有 workflow。需要自动化时使用官方 `speckit`/`bugfix` workflow；默认用原生命令逐步执行，高风险独立审查按 `high-risk-review.md` 另行执行。
5. **项目模板只保留高信号约定。** Spec template 只追加 AC 验收状态表、状态所有权/ADR 约束、最小测试要求；plan 不再包含 WIP/timebox/allowed_paths 交付合同；tasks 测试必须但保留原生格式。spec 只保留 AC 状态和最终 Release record，不嵌入每一轮审查/批准记录。团队 WIP/timebox/2-FAIL 等工作协议与 Spec Kit SDD 分层，不作为 plan/template 字段。
6. **规则单一来源。** 宪法只保留原则与领域不变量；AGENTS 为操作入口；`spec-guide.md` 为默认流程；`high-risk-review.md` 为高风险补充。旧 r3-flow/delivery-contract/preflight/ai-coding-handoff/author-verification/author-precheck-template/spec-short-path/change-flow 文件改为短重定向，不再承载第二套规范性规则；`.specify/memory/review-task.md` 同样重定向。`docs/guides/README.md` 与 README governance map 更新为新入口。
7. **治理检查简化。** `governance_check.py` 保留链接、AC check ref、禁用路径这些客观校验；移除旧角色上下文预算和过时流程文件清单。删除旧流程 helper 测试；保留其测试覆盖的通用链接/AC 检查测试。

## 后果

- 普通变更不再由自建 workflow 强制；作者按官方 skill 逐步 review，原生质量门在默认路径可用。高风险仍有独立审查和人类 gate。
- 删除自建校验器减少了维护面，但不再机械验证 Clarify 文本摘要、allowed_paths 或 author precheck 章节；这些保障回到最终 human Spec 批准、diff review、测试与独立审查。`check_*` 的存在性检查本来不能保证语义。
- active SPEC-0025 的计划/tasks 已在 `43d7065`/`c68e9b3` 仅迁移流程引用到新指南；它的产品契约/AC/任务范围/代码未改。
- 历史 ADR 保留原文；本 ADR supersede 其中被替代的决策。回滚可用新 ADR supersede 并回退本次治理 commit；不涉及数据迁移。

## 验证

- `python3 scripts/test_governance_check.py` → 9 tests OK；`python3 scripts/governance_check.py --base c313715` → PASS（20 个已知歧义警告）；`git diff --check c313715..c68e9b3` → exit 0；`git diff --name-only c313715..c68e9b3` 无产品/迁移路径。
- `specify integration status` → OK（modified/missing 0）；`specify preset list` → `gin-kratos-spec v0.5.1`、3 个模板；checklist template 仅解析到 core；`specify workflow list` → 仅官方 `speckit`/`bugfix`，`gov-speckit` not found，overlay 为空。
- 独立复核：`reviewer-gov-realign-02`（独立上下文，`deepseek-flash`）R1 `81eb552` FAIL（1 blocker）→ `43d7065` PASS → `c68e9b3` 最终确认 PASS；详细报告在 `.tmp/review/GOV-SPECKIT-REALIGN-01/`（不提交）。
- 未运行产品测试、未对真实新 feature 端到端试跑原生流程；这是治理变更，无产品代码/行为。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SPECKIT-REALIGN-01-R1` |
| approved_by | human（2026-12-20 指示完成整个调整） |
| approved_at | 2026-12-20 |
| scope | AGENTS v7.0.0、宪法 v8.0.0、spec-guide/high-risk-review、旧指南重定向、spec guide upgrade、preset 0.5.1、移除 gov-speckit/旧 helpers、SPEC-0025 流程引用迁移（产品不变） |
| AC | GOV-AC-1..5 已验证（`reviewer-gov-realign-02`，2026-12-20）；无产品 AC |
| known_limitation | 未运行产品测试；未以真实新 feature 端到端试跑；未审查 SPEC-0025 产品实现/未提交 seckill 代码；human_spot_check=not_run |
| rollback | 回退本 change 的治理 commits；ADR 不删，用新 ADR supersede；无数据/产品迁移 |

## Addendum（2026-12-29）

- 人类 2026-12-29 确认：`GOV-SPECKIT-REALIGN-01` 随 `81eb552`（AGENTS v7.0.0）对 AGENTS 的以下两处删除属于**有意简化治理、减少元规则叠加**，不恢复：
  1. ADR-0040 决策 3 的规则准入/退场条款（事故/不变量、owner、gate、review-by、每季度清理 unused/dormant）；
  2. ADR-0039 决策 3 的“治理语义变更的 ADR/Release 须合入前落地，不得先合后补”。
- 这两项条款自 2026-12-20 起已不在现行 AGENTS 中。原 Supersedes 清单未单独列明这两条；本 Addendum 仅补齐记录与索引，不修改现行 AGENTS/宪法，不另设专门替代机制。治理语义变更仍按现行宪法/AGENTS 由人类批准。
- 仅上述两项决策移除；ADR-0039 与 ADR-0040 的其余决策继续有效。
- 同一确认还覆盖：ADR-0043 的 `author_preventable` 停止条件（引用 `GOV-AUTHOR-QUALITY-03`，该 change 未形成现行机制）以及 `author_preventable` / `prevention_mechanism` 诊断字段；它们随本 ADR 收缩过程控制而**有意退役**，不恢复，不再作为现行判据或新增要求。既有本地审查报告中的标注保留为历史记录；ADR-0043 决策 3 的测试真实性规则仍保留。
