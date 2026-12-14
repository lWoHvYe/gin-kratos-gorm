# GOV-HEALTH-02 — 引用文件治理：有效行数、拆分与必要性

> **IMPLEMENTED / ADR-0036 ACCEPTED (2026-12-14)**；B PASS at 73320a7；GOV-SDD ADR-0038；skill policy ADR-0037 accepted。冲突以宪法、AGENTS.md、review-task.md 为准。
> 人类 2026-12-14 指示：**引用文件也属于治理行数；很多引用文件需要进一步拆分；重新评估哪些是必要的。**
> 基线：`main` `70d5f5b`；**实施分支 `gov-health-02`**：拆分/裁剪已落，context A 118 / R3 author 160 / R3 B 210；B PASS at 73320a7（B1–B3 关闭）；ADR-0036 accepted（Release `GOV-HEALTH-02-R1`）；GOV-SDD ADR-0038；skill policy ADR-0037 accepted（`GOV-SKILL-01-R1`）。

## 0. 事实基线

- **上界**：AGENTS 64/70、宪法 50/75、review-task 58/65。
- **当前声明为规范性的引用**：`change-flow.md` 34、`delivery-contract.md` 13，合计 47 非空行。
- **其他被 AGENTS 引用的 guide**：`spec-guide.md` 32、`author-verification.md` 135、`ai-coding-handoff.md` 84、`greenfield.md` 34、`spec-backfill.md` 125、`spec-kit-upgrade.md` 102、`guides/README.md` 16。
- **操作类引用**（按节读，不按整文件读）：`development.md` 181、`ops.md` 1225、`contracts.md` 268、`uat-environment.md` 209、`dtm.md` 55；整文件合计约 1938 行（不含 k3s）。
- **当前治理预算只算 3 个文件**（宪法/AGENTS/review-task）；**引用文件不进入预算**。
- 当前有效治理阅读量（非空行，不含操作类）：
  - 常驻 A = 宪法 50 + AGENTS 64 = **114**。
  - R3 作者 = A 114 + change-flow 34 + delivery-contract 13 + spec-guide 32 + author-verification 135 + ai-coding-handoff 84 = **412**。
  - R3 审查者 = 上述 412 + review-task 58 = **470**。
  - 若把 dorm/任务类 guide（greenfield 34 + spec-backfill 125 + spec-kit-upgrade 102）全部算入 = **673**；再加 README 16 = **689**。
- 这个口径暴露了问题：AGENTS 从 70 降到 64，但 `AGENTS + 规范/被引用 guide` 从 70 变成 412；“预算达标”不是“治理上下文下降”。

## 1. 问题

1. **预算只算 3 个文件**：`governance-check` 只卡宪法/AGENTS/review-task；规范性 guide、被引用 guide、操作类引用都不入账，导致“引用=免费”。
2. **文档混合了不同读者/阶段**：`author-verification.md` 135 行里有 R3 高风险最小 A-Preflight，也有大量非必需的完整四层指南；`change-flow.md` 混合普通 R3 与高风险流程；`spec-guide` 混合写 Spec 的通用指导与 short path 规范。
3. **“规范性引用”边界漂移**：当前只承认 `change-flow`/`delivery-contract` 为规范性，但 `spec-guide §6` 的 short path、`author-verification` 的 A-Preflight 最小版、`ai-coding-handoff` 的 B 输入包也在改变行为；它们不是纯解释。
4. **存在可删/可合并的重复**：`ai-coding-handoff.md` 的 B 输入包/角色/风险矩阵与 AGENTS、review-task 重复；`greenfield.md` 已 dormant；完整 `author-verification` 不应是每个 R3 高风险的必读。
5. **任务书位置反了**：AGENTS §3 指向 review-task §0，但 review-task 是审查者文档；作者写任务书要读 reviewer-only 文档。
6. **相邻定义缺失**：R3 高风险定义、 “两次” 的定义、Clarify 记录模板、change-level plan/tasks 的提交路径仍需收口（见 §4）。

## 2. 治理账本（引用也计数）

建议把“治理行数”拆成四类，所有引用必须登记到 `docs/lead/GOV-HEALTH-02/ownership-matrix.md` 的 manifest：

| 类 | 内容 | 是否治理预算 | 说明 |
|---|---|---|---|
| A 常驻 | 宪法 + AGENTS | 是（上限 130；当前 114） | 每轮必读 |
| B 角色/阶段规范 | review-task（B）、change-flow 包、delivery-contract、R3 高风险最小 A-Preflight、spec short path | 是（按角色/阶段） | 只读当前角色/阶段需要的 |
| C 任务参考 | spec-guide 全文、author-verification 全文、ai-coding-handoff、spec-backfill、spec-kit-upgrade、development/ops/UAT/contracts/dtm | 否，但**必须测量**并标触发/章节 | 操作/展开说明；“按需”不等于“不算上下文” |
| D 休眠 | greenfield | 否（仅人类宣布 greenfield 时启用） | 移出活跃预算；不删原则 |

**建议目标（待 G-4 批准）：**

- A ≤130（当前 114）。
- R3 作者必读 = A + change-flow 包 ≤40 + 高风险 preflight ≤20 + spec short path ≤10 = **≤200**（当前按全引用是 412；拆出最小版后目标）。
- R3 B 必读 = A + review-task ≤65 + change-flow 包 + 高风险 preflight = **≤250**。
- C 类全部**按角色/触发列出实际行数**；C 类不是“免费”，不默认全读。操作类按章节 pin，不按整文件算。
- 任何新增/删除引用必须更新矩阵和预算；`AGENTS`/review-task/guide 的引用不得绕过这个账本。

## 3. 拆分与必要性

完整矩阵见 [`ownership-matrix.md`](ownership-matrix.md)。核心决定：

| 文件 | 现在 | 建议 | 目标 | 理由 |
|---|---:|---|---:|---|
| `author-verification.md` | 135 | 拆出 `preflight-r3-high-risk.md`（规范性最小版）+ 全文留作非规范/可选 | 最小 ≤20；全文 135 可选 | R3 高风险只需最小三项；完整四层不是必读 |
| `change-flow.md` | 34 | 拆 `r3-flow.md`（流程/人类门）+ `r3-high-risk.md`（Clarify/tasks/红 seam/design FAIL） | 合计 ≤40 | 普通 R3 与高风险流程读者/触发不同 |
| `spec-guide.md` | 32 | 拆 `spec-short-path.md`（规范 short path）+ `spec-writing.md`（写法，非规范） | 合计 ≤35 | short path 覆盖 skill 默认，必须单列计数 |
| `ai-coding-handoff.md` | 84 | 删除/并入 review-task、AGENTS 的 B 包/角色/风险重复；只留 A-B 实操 ≤30 或归档 | ≤30 或删除 | 当前大部分是重复；不是独立规则源 |
| `delivery-contract.md` | 13 | **不拆** | 13 | 13 行拆了只增头/链接，不值得 |
| `greenfield.md` | 34 | dormant/归档；人类宣布 greenfield 时再启用 | 0 活跃 | 宪法/AGENTS 已 dormant；不需要常驻 |
| `spec-backfill.md` | 125 | 保留，任务触发；不入治理预算 | 按任务 | brownfield 专用 |
| `spec-kit-upgrade.md` | 102 | 保留，工具升级触发；不入治理预算 | 按任务 | 操作/升级手册 |
| `development.md` / `ops.md` / `UAT` / `contracts` / `dtm` | 1938 | 按章节 pin，按任务读；不入治理预算但单独测量 | 按任务 | 操作上下文，不是治理规则 |

**必要性结论**：

- **必须保留在治理层**：宪法、AGENTS、review-task、change-flow（拆分后）、delivery-contract、R3 高风险最小 preflight、spec short path。
- **应合并/裁剪**：`ai-coding-handoff` 的 B 包/角色/风险；`greenfield` 休眠；完整 `author-verification` 降为可选。
- **操作类**：development/ops/UAT/contracts/dtm/spec-backfill/spec-kit-upgrade 保留，但只按节/任务读，并计入 C 类总测量。
- **任务书**：移回 AGENTS §3 或 author-facing 短文档；review-task §0 只留 B 输入包，不再让作者依赖 reviewer 文档。
- **不为行数删规则**：只做拆分/合并/休眠/降级；规则语义丢失即回退。

## 4. 相邻但必须一起收口的治理债

这些不是“引用行数”问题，但会破坏上面的分类：

1. **R3 高风险定义**：目前只在 AGENTS §5 括号里散落；需一处可判定定义（AGENTS 或 change-flow），Clarify/A-Preflight/B 都引用它。
2. **“两次”**：AGENTS/review-task 要求“运行两次”，没有定义；需写明是同一 seam 连续两次、两个环境还是一次提交前后。
3. **Clarify 记录模板**：`clarify_decisions` 要求写 Spec/ADR，但 Spec 模板没有 Clarify/decisions 段；需补字段，否则 B 找不到。
4. **change-level plan/tasks 路径**：AGENTS §7/spec-guide 说 `docs/implementation/<change_id>/`；AGENTS §6 只提交 Spec Kit 主体，HISTORICAL 又说新工作不要写入这些目录；R3 高风险 tasks 必须有提交路径。需要唯一 canonical。
5. **GOV-SDD-01/02/03 的 ADR/Release**：现有 proposal + `.tmp` B 报告，无 committed ADR/Release record；ADR-0031 scope 只到 AGENTS v6.4.0/review-task v3.4.0。建议补 ADR-0036 + Release record。
6. **任务书归属**：AGENTS §3 → review-task §0；作者需要 reviewer-only 文档。按本轮原则应移回。

## 5. 指标 / 停止 / 回滚

- **指标**：
  - 每个角色/阶段的治理有效行数（A/B 类）和 C 类总测量值；初始基线见 §0。
  - manifest 覆盖 100%：AGENTS/review-task/guide 的每个引用都有 class/触发/owner/行数。
  - 拆分后拆分文件合计 ≤ 原文件 + 10%（不允许用“拆分”增加总量）；规则语义不丢。
  - 连续 2 个 R3 change 没有因“引用未读/未登记”出现漏项。
- **停止**：
  - 拆分导致检索/阅读总成本上升，或 2 个 R3 change 找不到正确入口 → 合并回原文件。
  - 某个引用 guide 连续 2 个 R3 change 未被使用且不在必需路径 → 降为 dormant/删除候选。
  - 减重导致规则语义丢失 → 回退该项。
- **回滚**：revert 拆分/账本 commit；保留旧文件直到合并验证；不删 ADR/历史。

## 6. 需要人类确认

| # | 裁决题 |
|---|---|
| G-1 | 是否把被引用的规范/任务 guide 纳入治理账本；操作类单独测量 |
| G-2 | 是否按 §3 拆分 author-verification/change-flow/spec-guide，并裁/合 ai-coding-handoff |
| G-3 | greenfield 是否 dormant/归档（人类宣布 greenfield 时再启用） |
| G-4 | A ≤130、R3 作者必读 ≤200、R3 B 必读 ≤250 的目标是否接受 |
| G-5 | 任务书格式是否移回 AGENTS §3/author-facing 文档 |
| G-6 | 高风险定义、“两次”、Clarify 模板是否作为同批收口 |
| G-7 | change-level plan/tasks 的 canonical 路径与提交边界 |
| G-8 | 是否先出 skill policy（grill-me 小试点、Superpowers 不整包）单独裁决 |

## 7. 与 skills 的关系

**本 proposal 不安装任何新 skill。** 先完成账本/拆分/定义收口；skill policy 见 [ADR-0037](../../adr/0037-skill-policy.md)（accepted；`GOV-SKILL-01-R1`）：

- `Superpowers` 是完整方法论（brainstorming/spec/plan/TDD/subagent review），与现有 Spec Kit/Clarify/r3-flow/r3-high-risk/review-task 重叠；不建议整包引入。
- `grill-me` 可做窄试点（R3 高风险/治理 proposal 的只读质询），但须另立试点 proposal；Clarify 记录和“两次”定义已由 GOV-HEALTH-02 收口。
- skill 是上下文/行为配置，应纳入 C/S 类测量；不因为有 skills 目录就当作免费。


## 8. 审查记录（2026-12-14）

- B 初判 `57cfc5c`：SCOPED-PASS，B1–B3 follow-up（R3-author 误含 spec-guide；AGENTS 预算入口；change-level tasks 提交边界）。
- B 复验 `73320a7`：PASS；B1–B3 关闭；N1/N3/N6 主要关闭；C 自动测量见 GOV-HEALTH-03 `make context-report`；ADR-0036 accepted；skill policy ADR-0037 accepted（`GOV-SKILL-01-R1`）。
- 证据：`python3 scripts/test_governance_check.py` 10 tests OK；`BASE_SHA=70d5f5b make governance-check` PASS（27 警告）；AGENTS 68/70、review-task 55/65、宪法 50/75。
