# 0036 — Governance health: referenced context budget, flow split, task book/Clarify

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-14（human approved；GOV-HEALTH-02 B PASS at 73320a7；ADR 记录经 GOV-SKILL-01 B 复核 PASS at 6910594）** |
| Change ID | `GOV-HEALTH-02` |
| Tier | 治理 |
| Base | `70d5f5b` |
| Deciders | human 2026-12-14；lead（起草） |
| Supersedes | 无 |
| Related | 宪法 v7.2.0、AGENTS v6.8.0、review-task v3.5.4、`docs/lead/GOV-HEALTH-02/proposal.md`、`ownership-matrix.md` |

## 背景

GOV-HEALTH-01 之后，AGENTS 从 70 行压到 64 行，但 R3 实际引用 `change-flow`、`delivery-contract`、`spec-guide`、`author-verification`、`ai-coding-handoff` 等文件，当前 checker 只卡宪法/AGENTS/review-task 三个文件。引用文件不计预算会隐藏上下文成本；同时 `author-verification` 混合最小 A-Preflight 与完整四层方法，`ai-coding-handoff` 与 review-task 重复，任务书又回到 reviewer-only 文档。人类 2026-12-14 指示：引用文件也属于治理行数；进一步拆分；评估哪些必要；按建议值执行并送 B。

## 决策

1. **D-1 引用的规范行计入治理预算**：checker 新增 A/R3 作者/R3 B context budget；A=宪法+AGENTS ≤130（当前 118）；R3 作者必读 ≤200（当前 160）；R3 B 必读 ≤250（当前 210）。C 类任务参考按触发/章节测量；操作类不冒充治理规则。
2. **D-2 拆分**：`change-flow` → `r3-flow` + `r3-high-risk`（旧文件 redirect）；`author-verification` 拆出 `preflight-r3-high-risk`（最小规范版），全文降为可选；`spec-guide` 拆出 `spec-short-path`；`ai-coding-handoff` 裁剪到 12 行；`delivery-contract` 13 行**不拆**；`greenfield` 标 dormant。
3. **D-3 任务书/记录**：任务书格式回 AGENTS §3；review-task §0 只留 B 输入包；Clarify 字段进 Spec/ADR 模板；R3 高风险 canonical 定义与“两次”定义进 `r3-high-risk.md`；change-level plan/tasks 作为执行记录可提交（宪法 v7.2.0 §13、AGENTS §6、spec-guide §4、HISTORICAL 同步）。
4. **D-4 skills**：本 ADR 不安装任何 skill；Superpowers 不整包引入，grill-me 仅作为候选另行治理（见 ADR-0037）。
5. **D-5 审查/记录**：B 初判 57cfc5c 为 SCOPED-PASS，B1–B3（R3-author 误含 spec-guide；AGENTS 预算入口；change-level tasks 提交边界）在 73320a7 关闭；B 复验 PASS。

## 后果

- AGENTS 68/70、review-task 55/65、宪法 50/75；A 118、R3 作者 160、R3 B 210。
- 旧 `change-flow.md` 链接仍有效（redirect）；`delivery-contract` 13 行不拆（其链接已更新为 `r3-high-risk.md`）；`greenfield` 不进入活跃预算。
- 完整 `author-verification` 仍是可选方法；R3 高风险必须做最小 preflight，不等于 PASS。
- C 类仍未自动求和；`GOV-SDD-01/02/03` 的 ADR/Release 仍未补；skill 政策见 ADR-0037。

## 指标 / 停止 / 回滚

- 指标：A ≤130、R3 作者 ≤200、R3 B ≤250；拆分后必读 160，可选全量 338（旧基线 412）；checker 10 fixtures。
- 停止：拆分导致检索/阅读成本上升或规则丢失 → 合并回原文件；C 类未被测量且引用漂移 → 先补 manifest 再继续。
- 回滚：revert GOV-HEALTH-02 commits（e1993fe、57cfc5c、73320a7、ae2039a）；ADR 不删，用新 ADR supersede。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-HEALTH-02-R1` |
| approved_by | human |
| approved_at | 2026-12-14 |
| scope | AGENTS v6.8.0、宪法 v7.2.0、review-task v3.5.4、context budget、拆分/裁剪/dormant、任务书/Clarify/plan-tasks 路径 |
| AC | 无（治理变更） |
| known_limitation | C 自动测量未做；GOV-SDD-01/02/03 的 ADR/Release 未补；skill policy 仅 ADR-0037（proposed）；B 同模型独立实例；human_spot_check not_run（R2）；GitHub CI 未实跑；B 复验非阻断残余（k3s 未入 manifest、context fixture 只测硬限、checker 不校验锚点/planned ref、199 历史断链 out-of-scope）；不是产品 Release |
| rollback | revert 治理 commits；ADR 不删；用新 ADR supersede |

## Addendum（2026-12-14）

- GOV-SDD-01/02/03 的 ADR/Release 已补：ADR-0038（`GOV-SDD-01-R1`/`02-R1`/`03-R1`）。
- ADR-0037 skill policy 已获人类批准（`GOV-SKILL-01-R1`）；no skill installed；grill-me 试点未批准。
- 原 KL 中“GOV-SDD ADR/Release 未补”“skill policy 仅 ADR-0037（proposed）”已关闭；C/S 自动测量后由 GOV-HEALTH-03 的 `context-report` 报告（C 12/2626、S 12/2341/12），仍不是硬预算；S 类进入 ownership-matrix §7；R3 作者/R3 B 当前 161/212（GOV-HEALTH-04 后；上限不变）。
- GOV-HEALTH-04：`r3-high-risk.md` 并入 `r3-flow.md`；角色 context budget 降级为告警；ADR/Release 合入前规则见 ADR-0039。
