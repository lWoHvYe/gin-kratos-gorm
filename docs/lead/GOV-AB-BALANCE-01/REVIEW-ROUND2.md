# REVIEW-ROUND2 — GOV-AB-BALANCE-01 / LINT-BASELINE-01 / GOV-AB-SYNC-01

> Round 2 独立审查（只写本文件，未覆盖 `REVIEW.md`）。依据：新 `MANIFEST.sha256`、live 规范、精确 diff、worktree 草案。作者自述（proposal/MODEL/BASELINE/SELF-CHECK/HUMAN-DECISION）只作待核实声明。
>
> 共同事实：base `f91d6666e8a1e8fae18838e689dca2e116af27f8`；head WORKTREE；`shasum -a 256 -c MANIFEST.sha256` **14/14 OK**；live `.specify/memory`、`AGENTS.md`、`docs/guides`、`docs/checklists`、`docs/review-tracking.md` 无改动。行数：live 宪法 99、AGENTS 116、review-task 101；draft v5.0.0 99、v4.4.0 125、v1.6.0 101；预算 100/125/105。**未合入、未 Release。**

## A. GOV-AB-BALANCE-01（治理，R3，round 2）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-BALANCE-01 |
| 级别 | 治理变更 |
| 阶段 | Spec |
| 风险层 | R3 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（round 2 manifest） |
| 审查者 | `reviewer-gov-balance-01`（独立；未参与写作） |
| 裁决 | **FAIL（1 blocker；A-B4 同一根因未完全关闭；9/10 已关闭）** |
| 轮次 | 2/2（R3；本轮为修复验证） |
| 未覆盖 | 人类对最终 v5.0.0/v4.4.0/v1.6.0 的批准；落地前台账（baseline/口径/owner/停止/回滚）；C7 MAJOR 的人类版本批准；C6 执行；C5 已撤回；人类决定真实性仅见作者记录的引语；未审代码/CI（非本 change）；未审 mode/gate 存在性 |
| release_status | NOT RELEASE |
| AC 位移 | **无（治理变更）** |

### A.1 修复验证（A-B1…A-B10）

| 项 | 状态 | 关键证据 |
|---|---|---|
| A-B1 缺陷类四去向唯一答案 | **关闭** | `draft/review-task.v1.6.0.md:96` 明确“缺陷类不得用 hardening 结案，实际缺陷不得转 known limitation”；`proposal.md:83` 同步；`review-task:85` 也禁止把缺陷降为 hardening。 |
| A-B2 blocker 范围/“未弱化” | **关闭** | `review-task.v1.6.0.md:85` 只阻断 diff 新增/改写行，以及“由本 change 引入或加重”的可复现错误；未改文本既有缺陷只走注记；“未弱化”不再是免阻断理由。与 live `review-task.md:53`“不得要求修改未改文本”的边界已可读（见 A.4 注 1）。 |
| A-B3 复审下限含“失败项” | **关闭** | `review-task.v1.6.0.md:70` 写“失败项（原 blocker 的复跑）”，与 `draft/constitution.v5.0.0.md:23` 的“失败项、diff、受影响状态及其相邻迁移/后置条件”逐项对应。 |
| A-B4 known limitation 选项 | **未完全关闭** | 规范文本 `review-task.v1.6.0.md:70` 已删除“接受 known limitation”，只留扩范围/回 Spec/ADR；但 `proposal.md:111` 的 C3 裁决要点仍写“扩范围/回 Spec/ADR/接受 known limitation（实际缺陷不得转 known limitation）”。同一根因（A-B4）在 proposal 仍存在。 |
| A-B5 同根因 change_id | **关闭** | `review-task.v1.6.0.md:69` 的“登记 change_id”必须同时满足 C2 条件：非 blocker、未改文本、不触及高危不变量、owner/expiry、人类书面接受；`:70` 明确“审查者核对 C2 条件，不只核对是否登记”；`:96` C2 条件含“人类书面接受”；“不适用”须写理由并由审查者判定。 |
| A-B6 C4 定义 | **关闭** | `review-task.v1.6.0.md:39` 定义影响范围（diff 代码路径/事件/迁移/配置及直接调用方）、未覆盖路径、负例、happy path 无负例、配置项边界；`draft/constitution.v5.0.0.md:25` 与 `draft/AGENTS.v4.4.0.md:108` 均引用“review-task §3 的 C4 定义”。 |
| A-B7 C7 MAJOR/版本 | **关闭** | 宪法 v5.0.0（`draft/constitution.v5.0.0.md:1/:3/:99`），AGENTS v4.4.0（`:1/:3`），review-task v1.6.0（`:1/:3`）；`proposal.md:9/:25/:148/:202/:299` 同步；`proposal §10` 不再列“C7 MINOR/MAJOR 未决”。 |
| A-B8 baseline/停止条件 | **关闭（Spec）** | `proposal.md:213-243`：#3/#4 从第一天起硬生效，#1/#2 baseline 后生效；固定窗口为落地后第 1–2 个 R2/R3 审查裁决做 baseline、第 3–5 个评估；作者记录/人类判定。`BASELINE.md:11` 明确 34/28 与审查者 32/30 口径不一致，只作方向；`:33-37` 明确 #3/#4 不受 baseline 门槛。落地前台账仍是落地条件（见 A.4 注 3）。 |
| A-B9 C8 锚点 | **关闭（与 proposal 一致）** | `draft/AGENTS.v4.4.0.md:73-80` 与 `proposal.md:288-295` 六行逐字一致：保留“高危域（宪法 12）”“证据绑定已提交 HEAD；作者不标 AC”“复审必须对每条关闭项表态”“审查范围……不得低于宪法 9”。锚点的“代码阶段”限定仍是注记（见 A.4 注 2）。 |
| A-B10 授权/打包 | **关闭（仅合并送审）** | `HUMAN-DECISION.md:7-8` 的作者记录的人类引语“直接完成draft然后一起送审，没必要分批”支持合并送审；`:12-14` 明确“不是落地批准”；`:17` 写明 PASS 后、落地前另记台账。`proposal.md:25` 已改为“共同根因”，不再用 C7 的“交付目标”作授权；C7 MAJOR 由作者判、审查者可复核。 |

**结论：9/10 关闭；A-B4 在规范文本已修、在 proposal 的 C3 裁决要点仍残留。**

### A.2 仍存 blocker

#### A-B4（同一根因，未完全关闭）：`proposal.md:111` 仍保留“接受 known limitation”
- 位置：`proposal.md:111`；对照 `draft/review-task.v1.6.0.md:70`、live `constitution.md:38`（17：“实际缺陷不得转为豁免”）、live `review-task.md:65`（“实际缺陷不得转 known limitation”）。
- 问题：规范文本 `review-task:70` 已只允许“扩范围/回 Spec/ADR”，但 proposal 的 C3 裁决要点仍写“由人类决定扩范围/回 Spec/ADR/接受 known limitation（实际缺陷不得转 known limitation）”。这与 round 1 的 A-B4 是同一个根因：给“仅症状消除、实际缺陷仍在”的情形一个被 live 宪法 17 禁止的 known limitation 选项。括号里“实际缺陷不得转”并不能救活这个选项，因为该情形本身就是实际缺陷。
- 为什么阻断：proposal 是本包的冲突裁决记录；同一份 package 对 C3 的处置给出两个相反答案。审查者/作者可据 proposal 接受 known limitation，而规范文本不允许；包不自洽。规范文本正确不等于声明记录可以不冲突。
- **分类**：**同一问题（A-B4）未完全关闭**，不是新根因。不是新设计缺口，是 proposal 未随 review-task 同步；修复面是 `proposal.md:111` 一处（以及如作者希望，把 `MODEL.md`/SELF-CHECK 的“已解决”声明与实际同步）。
- **2-FAIL 提示**：A-B4 已连续两轮 FAIL（round 1 `review-task.v1.5.0.md:68`；round 2 `proposal.md:111` 同一根因），按 review-task §6“同一问题 2 次 FAIL 停止/分类/重置”，应由人类分类；本轮不再给第三版局部补丁路径。关闭判据：`proposal.md:111` 的 C3 去向集合与 `review-task:70` 完全一致，不含“接受 known limitation”作为实际缺陷的可选项；package 内不再有相反表述。

### A.3 非阻断注记（不改变 FAIL 计数，但应在批准/落地前收口）

1. **A-B2 的“未改文本”边界**：`review-task.v1.6.0.md:85` 允许阻断“由本 change 引入或加重”的错误；若该错误只在未改文本处可修，仍会与 live `review-task.md:53`“不得要求修改未改文本”有张力。当前文字已把“未触及的既有缺陷”排除，属于可解释边界，不是 blocker；建议在 plan/审查中按“改本 change 代码可修”优先。
2. **A-B9 的“代码阶段”限定**：AGENTS 锚点 `:77` “证据绑定已提交 HEAD”与 live 宪法 11 的“Spec 阶段不要求已提交 HEAD”按字面有歧义。锚点是“永不放宽”的方向表，本轮 Spec 审查不据此判证据；但若以后用于 Spec 阶段，会误伤。非 blocker，建议在 C8 或 proposal §11 明写“代码阶段证据”。
3. **A-B8 的落地前置**：`HUMAN-DECISION.md:17` 明确“PASS 后、落地前另记台账，写明目标、指标 baseline/口径/owner、停止条件、回滚；未写不落地”。这是落地条件，不是 Spec blocker；`BASELINE.md` 的 34/28 只作方向，不能替代落地前 baseline 记录。
4. **A-B10 的落地授权缺口**：见 A.4。
5. **C6 proposal 残留**：`proposal.md:177`（“evidence.md：明确双路径”）与 `:182`（“ledger.md 加‘退回’结论”）仍与 `C6-SYNC.md:71-73`（不改 evidence.md）和 `:56-61`（不改结论枚举）相反；这是 C 的 proposal 背景未同步，不是 A 的 blocker（见 C 的残留建议）。

### A.4 关于“方向批准是否足以支持合并送审”与落地授权缺口

- **合并送审：足够。** `HUMAN-DECISION.md:7-8` 的作者记录的人类引语明确“一起送审，没必要分批”；`:13` 记录为审查组织决定。把 A/C 放在同一审查会话、不按条拆轮次，属于人类审查组织权，不需要额外 Spec 批准点。
- **落地授权：仍有缺口。** `HUMAN-DECISION.md:14` 明确“不是落地批准”；`:15` 的 C7 MAJOR 是作者按 Governance 判断，不是人类已批准版本；`:17` 的落地前台账尚未写；C5 已撤回、C6 尚未执行。具体缺：① 人类对最终 v5.0.0/v4.4.0/v1.6.0 的批准；② 落地前台账（目标、指标 baseline/口径/owner、停止条件、回滚）；③ C7 MAJOR 的版本/批准绑定；④ C5 的书面工具变更决定或已批准 Spec（本轮撤回，不影响 A）；⑤ C6 的 non-normative sync 执行与抽查。以上是 **PASS 后/落地前** 的条件，不是 Spec 阶段的 blocker（A-B10 的“仅合并送审”已关闭），但 A 的 `未覆盖` 必须列明。

### A.5 AC 位移与 review_scope

- **AC 位移：无（治理变更）。**
- **review_scope（A）**：live 宪法/AGENTS/review-task；新 draft 三件全文；proposal/MODEL/BASELINE/HUMAN-DECISION/SELF-CHECK/DIFF；C5/C6 仅作依赖参考；`docs/guides/{metrics,ledger,evidence,modes,mode-prompts,README}.md`、`docs/checklists/README.md`；`docs/review-tracking.md` 顶部与解析；manifest/line counts/live status。未审：代码/CI、C6 执行、人类批准真实性、213 条历史台账逐条语义、mode/gate。
- 不按 mode/gate 判 PASS；未合入、未 Release。

## B. LINT-BASELINE-01 — WITHDRAWN

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 | 实现变更 |
| 阶段 | Spec（plan，无代码） |
| 风险层 | R2 |
| base / head | `f91d6666e8a1e8fae18838e689dca2e116af27f8` / WORKTREE（`C5-LINT-PLAN.md`） |
| 审查者 | `reviewer-gov-balance-01` |
| 裁决 | **WITHDRAWN（不请求裁决；不能启动）** |
| 轮次 | 1/2（round 1 FAIL；round 2 撤回，不计新轮） |
| 未覆盖 | 无代码/CI/lint 实测；无基线；无书面工具决定 |
| release_status | NOT RELEASE |
| AC 位移 | 无（无 Spec/AC；plan） |

- 本轮 **不请求裁决**；`C5-LINT-PLAN.md` 保留为附录。
- 维持 round 1 的 B-B1：无已批准 Spec、无书面“人类工具变更决定”；按 live `AGENTS.md:55-56`（2.2）不能启动。C5 仍不能视为可启动实现变更；无代码/CI delta。
- 未审：实际 lint 运行、CI base、golangci-lint 版本/基线；本轮不新增裁决。

## C. GOV-AB-SYNC-01（R0，1/1 已用；只核 4 个 blocker）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-SYNC-01 |
| 级别 | 治理变更（非规范同步） |
| 阶段 | Spec |
| 风险层 | R0 |
| base / head | `f91d6666e8a1e8fae18838e689dca2e116af27f8` / WORKTREE（`C6-SYNC.md`） |
| 审查者 | `reviewer-gov-balance-01` |
| 裁决 | **4/4 closed（关闭核对；不请求新 R0 轮次）** |
| 轮次 | 1/1（已用） |
| 未覆盖 | 未执行归档移动；未逐行审全部 guides；proposal C6 段未同步；archive 目录未创建 |
| release_status | NOT RELEASE |
| AC 位移 | 无（非规范同步） |

> 不主张新 R0 轮次；以下是关闭核对与建议。**C6 4/4 已关闭；proposal 的 C6 段落仍有两处旧指令，执行前需同步。**

| 项 | 状态 | 核对证据 |
|---|---|---|
| C-B1 暗改 evidence 路径 | **关闭** | `C6-SYNC.md:71-73` 改为“不改 evidence.md”，保留 live 三条路径（specs / docs/implementation / docs/collab），不删 docs/collab；`C6-SYNC.md:11` 的“不碰证据路径政策”现在与正文一致；`proposal.md:197`（冲突表 #7）同步为“C6 不改 evidence.md”。 |
| C-B2 版本引用过期 | **关闭** | `C6-SYNC.md:26-30` 增加 `mode-prompts.md:3`、`:148`（v1.6.0）；`:43-44` 增加 `modes.md:3`（AGENTS v4.4.0、宪法 v5.0.0、review-task v1.6.0）。与 A 的 v5.0.0/v4.4.0/v1.6.0 一致。 |
| C-B3 新增 ledger 结论/字段 | **关闭** | `C6-SYNC.md:56-61` 明确不改结论枚举、不新增字段/列；`退回（流程违规）` 只写现有 `待办` 行（`:58`），known limitation 用现有“已知限制（owner/expiry）”行（`:59`）；`ledger.md:30` 字段政策不改（`:60`）。 |
| C-B4 “无条件”比 A 更严 | **关闭** | `C6-SYNC.md:21` L138 改为“重跑受影响模型表”；`:24` L139 改为“复跑失败项 + diff + 受影响状态及其相邻迁移/后置条件”，与 `draft/review-task.v1.6.0.md:69-70` 一致。 |

**C 的残留建议（不是新 R0 轮次）**：
1. `proposal.md:177` 仍说“`evidence.md`：明确双路径（AC 验收 vs 在途/治理），不写‘统一’”；而 `C6-SYNC.md:71-73` 已改为“不改 evidence.md”。执行前应同步 proposal 的 C6 段，否则实施 agent 可能按 proposal 改 evidence.md，重新触发 C-B1。`proposal.md:182` 仍说“`ledger.md` 加‘退回’结论”，与 `C6-SYNC.md:56-61`“不改结论枚举”相反；同样应同步，否则重新触发 C-B3。
2. `docs/archive/2026-11-30-governance/` 当前不存在；`C6-SYNC.md:81` 只说移到该路径，未写创建目录。实施时需先建目录，否则 `mv` 目标不可用。
3. `C6-SYNC.md:86` 的 `只报题` 等词在 live guides 无命中，不修不是缺陷；但清单把它列为“必查关键词”而无动作，建议在实施记录中标注“无命中/不适用”。
4. `C6-SYNC.md:77` 已正确区分 `checklists/README.md:18` 是指针、`:24` 是权威顺序；这是对 round 1 注记的修正。

**C 结论**：C6 的 4 个 blocker 全部关闭；C 不请求新 R0 轮次。执行前同步 `proposal.md:177/:182`，并补归档目录创建步骤即可。

## 三行总结

1. **A = FAIL（R3 2/2）**：A-B1/A-B2/A-B3/A-B5/A-B6/A-B7/A-B8/A-B9/A-B10 已关闭；唯一残留是 **A-B4 同一根因**在 `proposal.md:111` 仍保留“接受 known limitation”（规范 `review-task:70` 已修）。同一问题第 2 次 FAIL，应按 2-FAIL 交人类分类；修复面是一处 proposal 同步，不是新设计。
2. **B = WITHDRAWN**：C5 不请求裁决；无已批准 Spec/书面工具决定，按 AGENTS 2.2 不能启动，C5-LINT-PLAN 仅为附录。
3. **C = 4/4 关闭（不请求新 R0）**：C6 已修 C-B1/C-B2/C-B3/C-B4；仅提案背景 `proposal.md:177/:182` 未同步、归档目录未写，执行前收口即可。**A-B10 的“合并送审”成立；落地授权缺口仍在（人类最终批准/落地前 baseline 台账/C7 版本批准/C5 决定/C6 执行），`release_status: NOT RELEASE`。**
