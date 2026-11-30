# REVIEW — GOV-AB-BALANCE-01 / LINT-BASELINE-01 / GOV-AB-SYNC-01

> 独立审查（R3/R2/R0 分开裁决）。审查者未参与本变更写作；只依据 live 规范、台账、精确 diff、`MANIFEST.sha256` 校验通过的 worktree 草案。作者材料（proposal/MODEL/BASELINE/SELF-CHECK）只作待核实声明，不是证据。
>
> 共同事实：base `f91d6666e8a1e8fae18838e689dca2e116af27f8`；head WORKTREE；`shasum -a 256 -c MANIFEST.sha256` 13/13 OK；tracked live 文件（`.specify/memory`、`AGENTS.md`、`docs/guides`、`docs/checklists`、`docs/review-tracking.md`）无改动。行数：live 宪法 99、AGENTS 116、review-task 101；draft 99/125/99；预算 100/125/105，常驻总量 224/225。**未合入、未 Release、live 未改。**

## A. GOV-AB-BALANCE-01（治理，R3，Spec）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-BALANCE-01 |
| 级别 | 治理变更 |
| 阶段 | Spec |
| 风险层 | R3 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（`docs/lead/GOV-AB-BALANCE-01/`；`MANIFEST.sha256`） |
| 审查者 | `reviewer-gov-balance-01`（独立；未参与写作） |
| 裁决 | **FAIL（10 blocker）** |
| 轮次 | 1/2（R3；一次送审） |
| 未覆盖 | 未独立核实人类 2026-11-30 会话批准（仅作者转述；`docs/review-tracking.md` 无 GOV-AB-BALANCE 条目）；未审代码/CI（非本 change）；未逐条重审全部 213 条历史台账（baseline 用解析+抽查）；未验证 5 条 reset 标记；未审 C5/C6（分开裁决）；未按 mode/gate 判 PASS |
| release_status | NOT RELEASE |
| AC 位移 | **无（治理变更）** |

### A.1 独立模型与事实（先于作者材料建立）

| 对象 | 现行规则（live） | 草案改动 | 权威 | 观察 |
|---|---|---|---|---|
| change 粒度 | 一个 change 只解决一个问题（宪法 20 首条；AGENTS 28） | 改为“一个交付目标或根因”；同 Spec/ADR 相关 AC 可合并（draft 宪法 45；draft AGENTS 28） | 宪法 20 | 是重定义还是澄清，决定版本层；见 A-B7 |
| 证据准入/退回 | 三节交付是宪法 13 的证据要求；退回无独立结论（宪法 31；review-task 62-64） | 缺三节/未绑 HEAD 退回；不计轮；台账记“退回（流程违规）”（draft review-task 60） | review-task §5/§8、ledger | 退回不计轮与“1 轮=初次审查+一次修复验证”一致；但“退回”是 live ledger 结论枚举之外的新状态（`ledger.md:17`） |
| 注记 | 非阻断项无固定去向（review-task §9 live） | 实质注记四去向 + 固定 ledger 写法（draft review-task 94） | review-task §9、ledger | 四去向首句与末句自相矛盾；见 A-B1 |
| 复审/关闭 | 复跑失败项+diff+受影响相邻（宪法 23；review-task 71） | 关闭判据、同根因、仅症状/根因消除；复审范围“至少含…”（draft 宪法 23；draft review-task 67-68） | 宪法 9 | 操作层清单漏“失败项”；known limitation 选项与宪法 17 冲突 |
| hardening | 观察项，不阻断；人工项 owner（review-task §7） | 加 owner/expiry；到期转人类裁决；不追溯（draft 宪法 50；draft AGENTS 49；draft review-task 77-78） | 宪法 20、AGENTS 2.1 | 与 live 硬化观察项方向一致；未见新冲突 |
| 高危未覆盖 | 宪法 12 要求负例/豁免；R3 定义含高危域（宪法 30；review-task 35） | 宪法 10 加“未覆盖路径/缺负例无豁免不得 PASS/SCOPED-PASS”；review-task §3 加“触及即 R3”下限（draft 宪法 25；draft review-task 37） | 宪法 10/12 | “影响范围/未覆盖路径/负例”未在正文定义；不可判定；见 A-B6 |
| 组级冻结 | 触顶由人类分类（宪法 23） | 组级冻结由人类决定；可分离才 SCOPED-PASS+NOT RELEASE（draft review-task 69） | 宪法 9、review-task §6 | 未自动放行；但“可分离”无判据，“NOT RELEASE”未约束合入；见 A.4 注记 5 |
| 防摇摆锚点 | 无（AGENTS §2.4 live 只有轮次） | AGENTS §2.4 表（draft AGENTS 73-80） | AGENTS §2.4、proposal §11 | 与 proposal §11 有语义漂移；见 A-B9 |

### A.2 目标/非目标与冲突裁决

**目标/非目标**：proposal §1/§2 有目标、非目标、边界；目标表述为“一个交付目标：降低审查固定成本、让质量信号可复核”，并明确不改角色/批准点/状态文件、不改轮次定义/上限/重置、不统一证据路径、不把 C5/C6 混入。总体完整，但有三处需要收口：

1. 非目标“不改状态文件”没有覆盖 C1 新增的台账结论“退回（流程违规）”和 C6 新增的 `known_limitation_accepted` 字段。它们在 live `ledger.md:17`/`:30` 之外，属于新的运行结论/字段；宪法 19 要求新状态须人类批准，当前只有“方向批准”的转述（见 A-B10）。
2. 非目标“不统一证据路径”与 C6 `C6-SYNC.md:68-69` 改 `evidence.md:17` 的新文本不一致：新文本把“在途/实现/治理”统一到 `docs/implementation/<change_id>/evidence/`，删除了 `docs/collab/qc-reports/`；这不是“只同步”，见 C-B1。
3. 非目标“不改 R0–R3 分层结构”与 C4“高危域触及即 R3 下限”在字面上冲突；作者以“下限澄清”处理，但该下限在 review-task §3 是新增的判定规则，且定义未落在正文（见 A-B6），“澄清”与“新增”的边界未判定。

**冲突裁决逐项判定**（对应 proposal §5 #1–#14）：

| # | 冲突 | v2 裁决 | 判定 | 依据/理由 |
|---|---|---|---|---|
| 1 | C1 退回是否计轮 | 退回不计轮；第 2 次转流程违规 | **保留得更优**（附新状态问题） | draft review-task 60 与“1 轮=初次+一次修复验证”（live review-task 69）一致；但“退回”是 live ledger 结论枚举外的新状态，需人类批准/台账记录 |
| 2 | C3 复审范围 vs 宪法 9 | 保留宪法 9 下限，加“由审查者确定但不得低于下限” | **没有**（操作层缩减下限） | 宪法 draft 23 保留“失败项”；review-task draft 68 的“至少含”清单没有“失败项”，只有“关闭判据/修复 diff”；live review-task 71 原有“复跑失败项”。见 A-B3 |
| 3 | blocker 能否转 change_id | blocker 必须修；仅非阻断/未改文本/非高危既有缺陷可登记，带 owner/expiry/人类接受 | **没有**（绕过路径） | draft review-task 94 允许 C3 同根因“登记 change_id”，未重复“非 blocker/不触及高危”且无“人类接受”；C3 68 允许“不适用+理由”且审查者只核对“是否已登记”。见 A-B5 |
| 4 | C2 阻断范围 | 审查者确定范围内，至少覆盖作者声明范围 | **引入了新问题** | draft review-task 83 “审查者确定范围内可复现错误一律阻断”与同句“未触及既有缺陷走注记”矛盾，也与 live review-task 56“不得要求修改未改文本”冲突；“未弱化不阻断”又缩窄了“diff 新增/改写行违反宪法/附录 C 一律阻断”。见 A-B2 |
| 5 | C3 谁提供失败检查 | 审查者指认已有检查；作者提供/修复 | **保留得更优**（主语缺口） | 方向正确；但 draft review-task 67 “还须指认”无主语，可能被读成作者指认；不构成设计缺口，列为注记 |
| 6 | C4 高危下限/分层 | 保留“触及即 R3”作为下限澄清，限定 diff 中代码/事件/迁移/配置 | **没有**（定义未落地） | proposal 125-129 自己写“定义（必须写进正文）”，draft 宪法 25/AGENTS §4/review-task 37 均未定义“影响范围/未覆盖路径/负例”；review-task 37 只部分定义“触及”。见 A-B6 |
| 7 | 证据路径 | 保留双路径：AC 验收随 Spec；在途/治理用 docs/implementation | **没有** | 规范草案未改路径（保留），但 C6 改 `evidence.md:17` 把“在途/实现/治理”统一到 docs/implementation，删掉 docs/collab；这与 AGENTS 106（R2/R3 证据放 specs/<id>/evidence）冲突。见 C-B1 |
| 8 | C4 审查时长 | 不加 review_started_at/finished_at | **保留得更优** | 与 metrics.md“不测日历时间”一致；live 无该字段，draft 无该字段 |
| 9 | 指标 baseline | 先测 baseline 再启用停止条件；前 2 个 change 建 baseline，之后 3 个评估；未建立前 advisory | **没有** | 关键指标（误报率/按 blocker 轮次）无 baseline（BASELINE 33-38）；宪法 18 要求“含 baseline/口径/owner”；两阶段无可执行记录格式/固定窗口；停止条件 #3/#4 被“baseline 后生效”一并推迟。见 A-B8 |
| 10 | 打包 C1–C4+C7+C8 vs 宪法 20 | 保留合并，由 §0 人类决定授权；C7 不自我授权 | **没有**（授权基础不足） | 人类方向批准可支持“合并送审”，但不是宪法 18 的书面决定（baseline/口径/owner/停止/回滚）；打包理由“一个交付目标”正是 C7 新引入的概念，构成概念循环；C7 无字面自我授权但也不能为打包提供规范依据。见 A-B10 |
| 11 | C7 组级冻结 | 人类决定；可分离且人类批准才 SCOPED-PASS+NOT RELEASE；不可分离整包等待 | **保留得更优**（护栏不完整） | 未自动放行；但“可分离”无判据，“NOT RELEASE”只约束 Release 未约束合入；列为注记 A.4 注记 5 |
| 12 | C3/C7 版本 | C3 MINOR；C7 按澄清/新增记 MINOR，审查者认定重定义则 MAJOR | **没有** | C7 替换宪法 20 首条，是重定义而非澄清/新增；按 Governance（live 宪法 98）应为 MAJOR；draft 仍标 v4.2.0/MINOR。见 A-B7 |
| 13 | C6 规范/非规范 | C6 只做非规范同步；AGENTS §5 不在 C6 改 | **没有** | 文件类型是非规范，但内容改 evidence 路径政策、ledger 结论/字段政策（C6 49-56, 68-69），不是纯同步；见 C-B1/C-B3 |
| 14 | C5 准入 | C5 独立；启动前记录人类工具变更决定或 Spec 归属 | **没有** | 无已批准 Spec；AGENTS 2.2 无“人类工具变更决定”路由；方向批准不是书面工具变更决定；见 B-B1 |

### A.3 Blockers（一次给全）

#### A-B1 C2“缺陷类注记”四去向首句与末句自相矛盾
- 位置：`docs/lead/GOV-AB-BALANCE-01/draft/review-task.v1.6.0.md:94`；同文见 `proposal.md:83`。
- 问题：首句说“实质注记（缺陷类、观测类）只有四种去向：hardening / 新 change_id / known limitation / blocker”；末句说“缺陷类的处置只能是：本 change 修 / 新 change_id / known limitation / blocker；hardening 是修复后的预防检查，不是缺陷的替代去向”。首句允许缺陷类去 hardening，末句禁止。读者可据首句把实际缺陷写成 hardening，正是 C2 要关闭的“缺陷能标签通过”（proposal §1 症状 #1/#4）。
- 为什么阻断：这不是措辞重复，而是同一份规范文本对“缺陷能否用 hardening 结案”给出两个相反答案；R3 治理文本不能用“后句更具体”来补救，因为前句是四去向的正面授权。
- 关闭判据：规范文本对“缺陷类实质注记”只保留一个可执行的去向集合，且与 proposal §5 #3（非阻断/未改文本/非高危 + owner/expiry/人类接受）一致；不得存在“hardening 可作为缺陷替代”的正面授权。

#### A-B2 C2 blocker 范围/“未弱化不阻断”自相矛盾并越过 live §4
- 位置：`draft/review-task.v1.6.0.md:83`；live `review-task.md:56`（“R2/R3 模型覆盖被改工件定义/依赖的状态/权威；可引用未改条款/代码，但不得要求修改未改文本”）、`:57`（“不把可以更好写成阻断”）。
- 问题：同句先规定“diff 新增或改写的行里违反宪法（含 14）或附录 C 的行为一律阻断”，随后规定“审查者确定范围内可复现的错误行为一律阻断”，最后又说“未触及的既有缺陷走注记去向”。第二句不限于 diff 行，会把审查者范围内的未改既有缺陷也纳入阻断，与最后一句和 live §4 冲突；同时“未弱化不阻断”又给“diff 新增/改写行的新缺陷但不弱化既有行为”开了不阻断的口子，与第一句冲突。
- 为什么阻断：这同时是“过宽”（未改文本被要求修）和“过窄”（新缺陷只要不弱化就放行）两个方向；审查者无法判定同一句到底以哪句为准。它直接决定 blocker 边界，是 R3 的核心语义。
- 关闭判据：blocker 规则明确限定到“本 change diff 新增/改写行”或明确列出未改文本的例外；“未弱化”有可判定定义，且不得缩窄“违反宪法/附录 C 一律阻断”的首句；与 live §4 的“不得要求修改未改文本”一致。

#### A-B3 C3 复审操作层漏“失败项”，低于宪法 9 下限
- 位置：`draft/constitution.v5.0.0.md:23`（下限含“失败项、diff、受影响状态及其相邻迁移/后置条件”）；`draft/review-task.v1.6.0.md:68`（“至少含：关闭判据、同根因出现点及其登记、修复 diff、受影响状态及其相邻迁移/后置条件”，无“失败项”）；live `review-task.md:71`（原“reviewer 复跑失败项+diff+受影响状态的相邻模型”）。
- 问题：“关闭判据”是判定标准，不是“复跑失败项”；reviewer 按 draft §6 的清单可以只核关闭判据和 diff，不复跑原失败检查，仍自称“至少含”满足。`C6-SYNC.md:24` 的未来指南反而写了“复跑失败项 + diff”，说明作者意图保留失败项，A 的 review-task §6 是遗漏。
- 为什么阻断：宪法 9 新增句明确把“失败项”列为不得低于的下限；操作文件（review-task）是审查者实际执行的文本。宪法保留、操作层删掉，等于“由审查者确定”仍可缩减下限——这正是任务要求核的点。
- 关闭判据：review-task §6 的复审下限清单与宪法 9 的“失败项、diff、受影响状态及其相邻迁移/后置条件”逐项对应；不存在只核“关闭判据/修复 diff”即可通过、无需复跑失败项的路径。

#### A-B4 C3“接受 known limitation”与“实际缺陷不得转 known limitation”冲突
- 位置：`draft/review-task.v1.6.0.md:68`；live `constitution.md:38`（17：“实际缺陷不得转为豁免”）、`review-task.md:65`（“实际缺陷不得转 known limitation”）。
- 问题：文本说“仅症状消除且根因不在本 change 范围内的……由人类决定扩范围/回 Spec/ADR/接受 known limitation（实际缺陷不得转 known limitation）”。如果“仅症状消除”，根因/实际缺陷仍在；此时“接受 known limitation”被括号立即排除，等于给了一个不可用的选项，并与 live 宪法 17/ review-task §5 直接冲突。
- 为什么阻断：这是“实际缺陷能否以 known limitation 结案”的硬规则；live 规则明确禁止。文本同时允许、禁止，作者/审查者可按需选择，构成绕过。
- 关闭判据：该句的去向集合不包含“实际缺陷转 known limitation”；如保留“接受 known limitation”，必须限定为“非实际缺陷”的情形，并与 live 宪法 17/ review-task §5 一致。

#### A-B5 C3 同根因“登记 change_id”绕过 C2 的 blocker 禁令；C2 也漏“人类接受”
- 位置：`draft/review-task.v1.6.0.md:67`（同根因处置“本 change 已修 / 登记 change_id 带 owner 与 expiry / 不适用 + 理由”）；`:68`（“未改文本处的同根因出现点，审查者只核对是否已登记，不要求在本 change 内修”）；`:94`（C2 限制“非 blocker、未改文本、不触及高危不变量”+ owner/expiry）；`proposal.md:193`（冲突表 #3 写“owner/expiry/人类接受”）。
- 问题：
  1. C3 的“同根因出现点”没有重复 C2 的“非 blocker、不触及高危不变量”条件；一个 blocker 的同一根因若出现在未改文本处且属高危，C3 允许“登记 change_id”，审查者只核对“是否已登记”，不要求修，也不要求高危豁免或人类接受。这是 blocker→change_id 的绕过路径。
  2. “不适用 + 理由”没有任何登记；审查者“只核对是否已登记”无法核“不适用”的理由，等于作者可自行把同根因出现点标为不适用。
  3. C2 的 change_id 条件只写 owner/expiry，漏了 proposal §5 #3 声明的“人类接受”；实际缺陷可在没有人类接受的情况下被延期。
- 为什么阻断：C2 的核心承诺是“blocker 不得转 change_id（宪法 15）”；C3 的同根因登记是它的直接旁路。C2 自己又漏了人类接受，两个文件合起来仍可用 change_id 延期实际缺陷。
- 关闭判据：C3 同根因登记与 C2 的 change_id 条件完全一致（非 blocker/未改文本/非高危/owner/expiry/人类接受）；“不适用”也必须可核对（理由 + 审查者判定），审查者不是只核“是否登记”；C2 的 change_id 条件包含 proposal §5 #3 的人类接受。

#### A-B6 C4“影响范围/未覆盖路径/负例”未在正文定义，PASS/SCOPED-PASS 禁令不可判定
- 位置：`draft/constitution.v5.0.0.md:25`（“本 change 影响范围内的高危域若有未覆盖路径或缺少负例……”）；`draft/AGENTS.v4.4.0.md:108`；`draft/review-task.v1.6.0.md:37`（只部分定义“触及”：代码路径/事件/迁移/配置被改动即 R3；仅改文字不算）；`proposal.md:125-129` 作者自己写“定义（必须写进正文，避免歧义）”，但三份 draft 都没有这些定义。
- 问题：
  - “影响范围”是 diff 行、受影响调用链、还是整个仓库？proposal 的定义是“本 change 的 diff 改动了该域的代码路径、事件、迁移或配置”，但 draft 宪法 10 用的是“本 change 影响范围内”，不是“diff 改动”；两个范围不等价。
  - “未覆盖路径”是“没有测试/证据的路径”，但“有测试但没负例”是否算？“缺负例”是“没有失败/拒绝/回滚测试”，与“happy path 重复”如何区分？
  - review-task §3 只定义了“触及”的下限，且“仅改文字的文档不算”不能覆盖“配置/事件”的边界（例如改一个高危域配置项但无行为路径）。
- 为什么阻断：这是“不得 PASS/SCOPED-PASS”的硬禁令；术语不可判定，审查者/作者可以各自解释，禁令无法执行。proposal 自己要求“必须写进正文”，正文没有做到。
- 关闭判据：三份规范文本中的“影响范围/触及/未覆盖路径/负例”有可判定定义（至少与 proposal 125-129 一致），且“影响范围”与“diff 改动”的关系一致；PASS/SCOPED-PASS 禁令按该定义可执行。

#### A-B7 C7 是重定义，应按 MAJOR；draft 仍标 v4.2.0/MINOR
- 位置：`draft/constitution.v5.0.0.md:45`（替换宪法 20 首条：“一个 change 解决一个交付目标或一个根因；同一已批准 Spec/ADR 下的一组相关 AC 的实现可合并……”）；`:3`、`:99`（v4.2.0/MINOR）；`draft/AGENTS.v4.4.0.md:3`（MINOR）；live `constitution.md:98`（Governance：“删除/重定义原则为 MAJOR，新增规则为 MINOR，澄清为 PATCH”）；`proposal.md:202`（#12 作者也把重定义交审查者判定）、`:280`（未决 #3）、`:298`（若 MAJOR 则 v5.0.0）。
- 问题：C7 不是新增一条规则，而是替换宪法 20 既有的“一个 change 只解决一个问题”，并把“交付目标/根因”和“同一 Spec/ADR 下相关 AC 可合并”写成新的判准。这是对原则的重定义，不是澄清/新增；按 Governance 应为 MAJOR。draft 仍以 v4.2.0/MINOR 送审，版本与批准路径不一致。
- 为什么阻断：版本层决定批准绑定；MAJOR 变更不能用 MINOR 的版本头批准，否则批准无法绑定唯一修订版本。作者在 proposal 中承认“若审查者认定重定义则按 MAJOR，不争辩”，现在应落到版本。
- 关闭判据：C7 的版本层有单一结论；若判 MAJOR，宪法版本/批准记录按 MAJOR（v5.0.0）绑定，AGENTS/review-task 的版本与批准一致；不得同时保留“v4.2.0/MINOR”和“C7 可能 MAJOR”两个待定状态。

#### A-B8 指标/停止条件无可用 baseline；两阶段不可执行；安全停止条件被一并推迟
- 位置：`proposal.md:213-234`（两阶段 baseline；停止条件“baseline 建立后生效”）；`BASELINE.md:26-38`（误报率/按 blocker 轮次无 baseline；“baseline 未建立前，停止条件为 advisory，不作为硬停止”）；live `constitution.md:42`（18：“人类可书面决定直接落地，但必须同时写目标、可验证指标（含 baseline/口径/owner）、停止条件与回滚；无指标不落地”）、`docs/guides/metrics.md:33`（“无 baseline 不设硬目标”）。
- 问题：
  1. **baseline 缺口**：误报阻断率、按 blocker 计的轮次没有 baseline；作者自认。宪法 18 要求“含 baseline/口径/owner”，两阶段是延后，不是满足；`metrics.md` 明确“无 baseline 不设硬目标”。
  2. **两阶段不可执行**：没有固定开始/结束（“落地后前 2 个 change”可数，但“落地”时点/记录人/记录载体未定）；live ledger 格式没有误报率/按 blocker 轮次/注记去向字段，C6 才会加；前 2 个 change 可能在没有字段的情况下记录。proposal 的指标表没有 owner 列；BASELINE 的“34 个条目”无提取脚本/条目清单，我的解析是 32 条有风险行、30 条 R2/R3；32 条中 30 条有轮次标记（10 条 1/2、17 条 2/2、2 条 1/1、1 条混合），2 条无；“34/28”和“5 次 reset”不能稳定复算。
  3. **安全条件被推迟**：停止条件 #3（高危未覆盖无豁免仍 PASS/SCOPED-PASS）和 #4（无去向注记/blocker 转 change_id 绕过）不需要 baseline；文本却把四条都放在“baseline 建立后生效”，使最初 2 个 change 在规则未验证时连这两条也不硬停。任务问“没有 baseline 时是否仍会被当成硬停止”——答案是不能，且 #3/#4 不应被 baseline 门槛覆盖。
- 为什么阻断：治理变更的直接落地条件（宪法 18）未满足；停止条件不可执行/不可判定，无法证明“可验证收益”。这不是“观察期数据不足”的注记，而是落地前提缺失。
- 关闭判据：关键指标有可复跑的 baseline（或明确的人类“试点、不直接落地”决定，且停止条件 #3/#4 从一开始就是硬条件）；两阶段有固定窗口/记录格式/owner，且能在 live ledger 中记录；停止条件不被“baseline 未建立”整体推迟。

#### A-B9 C8 锚点与 proposal §11 语义不一致，削弱“永不放宽”
- 位置：`draft/AGENTS.v4.4.0.md:73-80`；`proposal.md:287-294`；live `constitution.md:29`（11：“R2/R3 代码阶段标‘已验证’必须有……绑定已提交 HEAD 的证据；Spec 阶段审草案，不要求已提交 HEAD”）。
- 问题：
  1. proposal 第 3 行写“证据绑定**已提交** HEAD”；draft 表写“证据绑定 HEAD”，丢掉“已提交”。这会把“代码阶段已验证须绑定已提交 HEAD”弱化成工作树 HEAD，且若按全阶段读，会与宪法 11 的“Spec 阶段不要求已提交 HEAD”冲突。
  2. proposal 第 4 行写“复审**必须**对每条关闭项表态”；draft 表写“复审对每条关闭项表态”，丢掉“必须”，锚点的强制力被削弱。
  3. proposal 第 1 行写“高危域（宪法 12）的 diff……”；draft 表写“高危 diff……”，丢掉“宪法 12”，可判定性下降。
- 为什么阻断：C8 的目的是“防摇摆锚点”，其价值在“永不放宽”一列的精确性；把“已提交/必须/宪法 12”这些限定词删掉，等于在锚点里先放宽一次。任务明确要求核“C8 锚点是否与 proposal §11 一致”，答案是不一致。
- 关闭判据：AGENTS §2.4 锚点六行与 proposal §11 语义逐项一致（至少保留“已提交”“必须”“宪法 12”这些限定）；表可渲染；行数不超 125。

#### A-B10 打包/授权基础：C7 不自授权，但“一个交付目标”是概念循环；方向批准不足以支持落地
- 位置：`proposal.md:25`（#7：“这些项共同服务一个交付目标……C7 的合法性来自本次人类决定，不来自 C7 自身”）、`:200`（#10：“保留合并，由 §0 人类决定授权”）、`:272`（“C7 的合法性在 §0 人类决定，不在 C7 自身”）；`draft/constitution.v5.0.0.md:45`（“一个交付目标或根因”）；`README.md:8`、`REVIEW-TASK.md:3`、`proposal.md:16-17`（2026-11-30 方向批准）；`docs/review-tracking.md` 无 GOV-AB-BALANCE 条目。
- 问题：
  1. C7 **没有字面自我授权**：它只说“同一 Spec/ADR 下相关 AC 可合并”，本包不是 AC 实现；C7 的规范依据不构成本包的授权。但本包把 C1–C4、C7、C8 打成“一个交付目标”，而这个“一个交付目标”正是 C7 新引入的判准；用未批准的 C7 概念来证明本包是“一个 change”，构成概念循环。外部依据只有人类方向批准。
  2. 2026-11-30 的批准是**方向批准**（proposal 17 自认“不是 R3 审查裁决，也不是 Release”），不是宪法 18 的“书面决定直接落地”——后者必须同时有目标、可验证指标（含 baseline/口径/owner）、停止条件与回滚；本包的 baseline 缺（A-B8），版本层未定（A-B7），且没有 ledger 记录。
  3. 因此（在把该批准当作事实的前提下）：**方向批准足以支持“合并送审”**（把 A/B/C 放在同一审查会话、不按条拆轮次，这是人类作为审查组织者的程序决定），但**不足以支持批准/落地**，也不足以单独把本包从宪法 20 的“一个 change 一个问题”中豁免。
- 为什么阻断：这是“谁授权谁”的核心；如果 reviewers 接受“方向批准”作为打包和落地的双重依据，等于用作者转述替代宪法 18 的书面决定。任务明确要求核“C7 是否用自身授权本次打包”和“方向批准是否足以支持合并送审”；结论是：C7 没有字面自授权，但打包理由概念循环；合并送审可以，落地/批准不行。
- 关闭判据：本包有书面的（ledger 可查的）人类决定，写明：三项 change 的打包范围、C7 版本层、指标 baseline/口径/owner、停止条件/回滚、C5 的工具变更决定；或 C7 先按 MAJOR 批准后再谈本包；不接受“方向批准”同时充当打包和落地授权。

### A.4 非阻断注记（不改变 FAIL 清单）

1. **行数/预算**：宪法 99/100、AGENTS 125/125、review-task 99/105；常驻总量 224/225。AGENTS 恰在 125 上限，C8 表 8 行（表头+分隔+6 行）可渲染；这不是缺陷，但无余量，任何再加行都要先移细节到引用（与 proposal 257 一致）。
2. **`MODEL.md` 映射声明过强**：`MODEL.md:65`/`proposal.md:272` 称“每条新句都能映射”；C1 的“不代劳”句（draft review-task 85）和 C2 的“未弱化不阻断”句（draft review-task 83）没有独立行；“退回”有行，但 live ledger 的“退回”结论没有行。建议作者核对映射（不阻断，因为规则本身仍可审）。
3. **C1 “退回（流程违规）”是新运行结论**：live `ledger.md:17` 的结论枚举是 PASS/SCOPED-PASS/FAIL/批准/冻结/Release；draft review-task 60 引入“退回（流程违规）”，C6 49 才补。宪法 19 要求新状态经人类批准；方向批准是否覆盖这个新结论没有写明。需要的话在 A 或 C6 的批准记录中明确。
4. **C1 第 2 次退回起**：`draft/review-task.v1.6.0.md:60` 的“第 2 次退回起”可读成“从第 2 次起每次都转流程违规”或“仅第 2 次”，建议明确计数语义；不影响“不计轮”的结论。
5. **C7 组级冻结**：`draft/review-task.v1.6.0.md:69` 没有自动放行；但“可分离”无判据，“NOT RELEASE”只约束 Release，不约束合入（merge）；若人类批准“其余组 SCOPED-PASS”，一个冻结组仍在 change 内，合入边界未定义。列为注记，因为“自动放行”已由“人类书面批准”挡住。
6. **C4 hardening owner/expiry**：与 live 硬化观察项“不阻断”一致；到期转人类裁决、不追溯，未见与 live 宪法 20/AGENTS 2.1 的冲突。
7. **C6-SYNC.md:82 的 `只报题` 等笔误**：live `docs/guides/**` 未命中这些字符串（只在 proposal/C6 自身出现），所以 C6 不修不是缺陷；但 C6 把 `只报题` 列为“必查关键词”而无一行动作，容易让实施者误以为已覆盖（C 的注记）。
8. **C6 归档目录**：`docs/archive/2026-11-30-governance/` 当前不存在；C6 说“移到”并“可 mv 反向恢复”，但未写创建目录；实施 agent 需先建目录，否则 `mv` 目标路径不可用。C 注记（见 C.3 注记 2）。

### A.5 AC 位移与 review_scope

- **AC 位移：无（治理变更）。** 未改任何 Spec 的 AC/§15/§17；不更新验收表。
- **review_scope（A）**：live 宪法/AGENTS/review-task 全文；draft 三件全文；proposal/MODEL/BASELINE/SELF-CHECK/DIFF/DRAFT.patch；C5-LINT-PLAN/C6-SYNC（只作 A 的依赖/冲突参考，裁决分开）；`docs/guides/{metrics,ledger,evidence,modes,mode-prompts,README}.md`；`docs/checklists/README.md`；`docs/review-tracking.md` 顶部与解析；`shasum -c MANIFEST.sha256`；`git status`；行数/尾随空白抽查。未审：代码/CI（非本 change）、C5/C6 的独立裁决、人类批准真实性、全部 213 条历史台账逐条语义、5 条 reset 标记、mode/gate 存在性。
- **不按 mode/gate 判 PASS；未合入、未 Release。**

## B. LINT-BASELINE-01（实现，R2，Spec/plan）

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 | 实现变更 |
| 阶段 | Spec（plan，无代码） |
| 风险层 | R2 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（`C5-LINT-PLAN.md`；`MANIFEST.sha256`） |
| 审查者 | `reviewer-gov-balance-01`（独立） |
| 裁决 | **FAIL（不能启动；4 blocker）** |
| 轮次 | 1/2（R2） |
| 未覆盖 | 未安装/运行 golangci-lint；未改代码/CI；未实测基线；未验证 CI base；未审实现（无代码）；未按 mode/gate 判 PASS |
| release_status | NOT RELEASE |
| AC 位移 | **无（无 Spec/AC；plan）** |

### B.1 事实

- live `Makefile:159` 有 `verify: fmt-check vet test test-race build arch dtm-contract migrations-check proto-guard`，没有 `lint`；live `.github/workflows/go.yml` 没有 lint step；`.golangci.yml` 不存在；`golangci-lint` 当前未安装（`which` 无）。计划 §2/§3 是从零接入，不是既有检查的扩展。
- `C5-LINT-PLAN.md:8` 把依据写成“AGENTS v4.4.0（草案）§2.2；宪法 v5.0.0（草案）C5”，即依赖尚未批准的 A；`proposal.md:154-161` 把 C5 列入同一包但要求独立。
- 计划 §0 自认“若审查者认为整体批准不足以替代 AGENTS 2.2 的已批准 Spec 覆盖，则本 change 暂停”；§7 自认 4 项未决。

### B.2 Blockers

#### B-B1 准入不成立：没有已批准 Spec，也没有书面的“人类工具变更决定”；不能启动
- 位置：`C5-LINT-PLAN.md:8`（依据 draft 治理）、`:13-14`（“人类 2026-11-30 在会话中批准本提案整体方向；C5 作为工具变更记录在此”）、`REVIEW-TASK.md:38`（B 任务书也写“人类 2026-11-30 工具变更方向批准”）；live `AGENTS.md:55-56`（2.2：只有“行为已被批准 Spec 覆盖、且不触及契约主题”走实现变更，否则按契约变更）。
- 问题：AGENTS 2.2 没有“人类工具变更决定”这条独立路由；要么有已批准 Spec 覆盖，要么按契约变更（Spec/ADR）。当前两者都没有。2026-11-30 是方向批准/会话批准，不是一份写明工具、版本、范围、CI 门禁、回滚、owner 的书面决定；也没有 ledger 条目。C5 计划自己承担“若审查者认为不足则暂停”，现在应明确：**不能启动**。
- 为什么阻断：这是变更路由的准入；不是“计划写得不够细”，而是这个 change 目前没有合法的 Spec 覆盖/书面决定基础。任务 B 明确要求“若两者都不足，明确说不能启动”。
- 关闭判据：有已批准 Spec 覆盖 lint 接入，或有人类书面决定（台账/决定文件）明确：工具/版本、启用 linter、允许的路径、CI 门禁、回滚、owner/expiry；且该决定能被审查者引用，不依赖未批准的 A。

#### B-B2 基线/新命中口径不可复跑
- 位置：`C5-LINT-PLAN.md:65-76`（基线命令与 `--new-from-rev`）。
- 问题：
  1. `golangci-lint run ... > /tmp/lint-baseline.txt 2>&1 || true; grep -c '^'` 统计的是日志总行数，不是每个 linter 的命中数；`|| true` 把工具失败也吞掉，无法区分“0 命中”和“工具没跑起来”。计划第 70 行要求“每个 linter 的命中数、文件清单”，但给出的命令不产出这些。
  2. 没有固定 HEAD、没有固定 golangci-lint 版本（第 29、97 行；版本号是未决项）；`--new-from-rev="$(git merge-base HEAD origin/main)"` 依赖 `origin/main`，计划自己说“若 CI 无 origin/main，用 `github.event.before` 或既有 base 约定；implement 时写死并验证”——即阻断口径的核心 base 是待定项。
  3. 基线文件是“可选”（第 77 行）；若省略，基线不可复现，之后的新命中口径没有参照。
- 为什么阻断：R2 plan 的“变更切片可复跑”要求命令/结果绑定 HEAD；这里连“什么算新命中”的 base 和“命中数”的解析都没有确定。按此计划实施后，CI 可能用总日志行数/不同 base 造成误阻断或漏阻断。
- 关闭判据：有固定版本、固定 base（含 CI 无 origin/main 时的确定 fallback）、按 linter 可解析的命中计数、失败不被 `|| true` 吞掉；基线文件/日志绑定 HEAD；命令可从 plan 直接复跑。

#### B-B3 4 项未决没有可判定的期限/范围，R2 未决阻断
- 位置：`C5-LINT-PLAN.md:95-100`；`review-task.md:100`（R2/R3：未决问题阻断）。
- 问题：未决表 4 项（版本/v1-v2 语法、errcheck 初始命中/排除、verify 是否含 lint、CI base）只有 owner，没有日期 expiry、范围/受影响不变量；“implement 前”是阶段，不是期限。`verify` 二选一（第 59 行）是 CI 门禁的核心，仍未决；`.golangci.yml` 的 v2/v1 也不定（第 31 行）。R2 plan 不能带着这些未决进入实施。
- 为什么阻断：未决项直接决定“是否阻断 CI”“哪些命中算新”“用哪个 base”；不解决就无法判定 PASS/FAIL。
- 关闭判据：4 项有明确的决定（或 owner/日期 expiry/范围/影响），且 `verify`/CI 的门禁关系、配置语法、errcheck 排除、base 已定；未决不再阻断实施。

#### B-B4 权威链依赖未批准的 draft A，不是独立实现变更
- 位置：`C5-LINT-PLAN.md:8`（依据 AGENTS v4.4.0（草案）§2.2、宪法 v5.0.0（草案）C5）；`proposal.md:154-161`；`C5-LINT-PLAN.md:25`（“不把 C5 混进治理 change；本 change 独立送审”）。
- 问题：计划声称独立，却把未批准的 draft 治理文本作为“依据”；若 A 被 FAIL/改版/C7 MAJOR，C5 的依据随之失效。C5 应依据 live 已批准文本（AGENTS v4.2.0/宪法 v4.1.0）或等待 A 批准后再启动；不能同时说“独立”和“依据 draft A”。
- 为什么阻断：这是 authority chain 的事实错误；R2 的 plan 必须能指向已批准的依据，而不是另一份待审草案。
- 关闭判据：C5 的依据是 live 已批准文本，或 A 已批准后引用其版本；不把未批准 draft 当作当前依据。

### B.3 非阻断注记

1. **没有把 C5 混进治理包**：C5-LINT-PLAN 是独立 artifact；A 的三份 draft 没有 lint 规则。这一点符合要求。
2. **回滚具体**：`C5-LINT-PLAN.md:90` 的“移除 make lint 调用与 CI step；保留 .golangci.yml 但不阻断；不改业务代码”是可执行的；比版本/config 部分具体。
3. **不追求全仓零命中**：`C5-LINT-PLAN.md:23`/`:76` 明确不裸比总命中，方向正确；问题在基线命令和 base 未定（B-B2），不是意图。
4. **C5 的风险/缓解**：errcheck 误报、CI 变慢、版本不兼容已列出（第 88-91 行）；没有覆盖“本地无网络复用已安装二进制”的安装来源/校验，属于实施细节，不单独阻断。

### B.4 AC 位移与 review_scope

- **AC 位移：无（无 Spec/AC；plan）。**
- **review_scope（B）**：`C5-LINT-PLAN.md` 全文；`proposal.md` C5 节（154-161）；live `Makefile`（targets/verify）、`.github/workflows/go.yml`、`.golangci*` 是否存在、`which golangci-lint`；A 的 draft（仅用于依赖/冲突）。未审：实现代码/CI 改动（无）、实际 lint 运行、CI base 实测。不按 mode/gate 判 PASS。

## C. GOV-AB-SYNC-01（非规范同步，R0）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-SYNC-01 |
| 级别 | 治理变更（非规范同步） |
| 阶段 | Spec |
| 风险层 | R0 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（`C6-SYNC.md`；`MANIFEST.sha256`） |
| 审查者 | `reviewer-gov-balance-01`（独立） |
| 裁决 | **FAIL（4 blocker + 3 注记）** |
| 轮次 | 1/1（R0） |
| 未覆盖 | 未执行归档移动；未逐行审 `docs/guides/**` 全部文件（只审 C6 列出文件+头部+关键词）；未审 `docs/collab` 历史证据（非当前）；未验证 archive 目录创建；未审 C6 未列出的 guides |
| release_status | NOT RELEASE |
| AC 位移 | **无（非规范同步）** |

### C.1 事实与替换位置核对

- `C6-SYNC.md:11` 声明只改非规范文件，**不碰 AGENTS §5、不碰证据路径政策**；`C6-SYNC.md:95-97` 声明不把证据路径统一成一条、不新增角色/批准点/状态文件。
- 逐项核对 live 行号：`mode-prompts.md:137-139`（Review-fix 三条）、`:157-158`（Reviewer 输出行）对得上；`modes.md:42`（G1“触及规范语义→升级 R3”）、`:130`（Reference Stop）、`:195`（“一个 change 一个问题”）对得上；`guides/README.md:15`（review-protocol 指针）对得上；`evidence.md:17`（三条证据路径）对得上；`checklists/README.md:18`（审查指针）与 `:24`（“宪法 > AGENTS > 本目录”）——L18 是指针，L24 是权威顺序，不是指针；C6 把 L24 说成“核对指针”不准确，但“不硬改”的结论本身没有造成 live 改动。
- `docs/archive/2026-11-30-governance/` 当前不存在。

### C.2 Blockers

#### C-B1 暗改证据路径政策：`evidence.md:17` 从三条路径改为“AC 验收 / docs/implementation”两条，并与 AGENTS §5 冲突
- 位置：`C6-SYNC.md:11`（“不碰证据路径政策”）与 `C6-SYNC.md:68-69`（改 `evidence.md:17`）；live `docs/guides/evidence.md:17`（`specs/<id>/evidence/<change_id>/`；在途 `docs/implementation/**`；治理 `docs/collab/qc-reports/`）；live `AGENTS.md:106`（R2/R3 证据放 `specs/<id>/evidence/<change_id>/`）。
- 问题：C6 的新文本把“在途/实现/治理”合并到 `docs/implementation/<change_id>/evidence/`，删除 `docs/collab/qc-reports/`；这既不是原来的三条路径，也不是 C6 声明的“只同步”。更严重的是：AGENTS §5 仍要求 R2/R3 证据在 `specs/<id>/evidence/<change_id>/`，而新 guide 会把实现证据指向 `docs/implementation`，形成规范/指南冲突。C6 不能以“evidence.md 是非规范”为由改路径政策，因为它是当前操作指南，且变更后与 AGENTS §5 不一致。
- 为什么阻断：任务 C 明确要求核“是否暗改 AGENTS §5/证据路径政策”。AGENTS §5 文本没改，但操作指南被改成与它冲突；这是事实/冲突类缺陷，R0 即使轻也阻断。
- 关闭判据：C6 不改证据路径政策（保留 evidence.md 原三条路径或只做措辞同步）；或者把路径政策变更移出 C6，回到 A/人类决定，并同步 AGENTS §5；不得让 guide 与 AGENTS §5 冲突。

#### C-B2 版本引用过期未同步（C6 的“必查关键词”没有覆盖实际行）
- 位置：`C6-SYNC.md:15-27`（mode-prompts 只列 137-139/157-158）、`:31-38`（modes 只列 42/130/195）、`:40-45`（README 只列 L15）、`:82`（“必查关键词：……写死的版本号……”）；live `docs/guides/mode-prompts.md:3`（“冲突以宪法 v4.1.0 / AGENTS v4.2.0 / review-task v1.4.0 为准”）、`:148`（“按 review-task.md v1.4.0 执行”）；live `docs/guides/modes.md:3`（“配合 AGENTS.md v4.2.0 §2.5”）。
- 问题：A 批准后，这三处版本引用全部过期（宪法 v5.0.0/v5.0.0、AGENTS v4.4.0、review-task v1.6.0）；C6 的必改清单没有列它们，`mode-prompts.md:148` 还是 Reviewer prompt 的直接执行指令。C6 的完成标准是“不再有与 C1–C4/C7/C8 相反或过期的表述”，这里恰好有“过期”。
- 为什么阻断：这是 R0 的事实/纰漏；实施 agent 按 C6 清单执行会留下过期版本引用。`写死的版本号` 是类别，不是实际行号；C6 没有把它落成文件:行号。
- 关闭判据：C6 的必改清单包含 `mode-prompts.md:3`、`mode-prompts.md:148`、`modes.md:3` 的版本引用，并在 A 的版本确定后同步；或明确这些引用不在 C6 范围并给出 owner/时限（但“不再过期”的完成标准仍会失败）。

#### C-B3 不是纯非规范同步：新增 ledger 运行结论/字段并改字段政策
- 位置：`C6-SYNC.md:49-56`（结论枚举加“退回（流程违规）”；待办加 `return_count`/`注记去向`；加 `known_limitation_accepted`；改 `ledger.md:30` 的“只有硬化升级为硬门禁时才新增字段/列”）；live `docs/guides/ledger.md:17`（结论枚举无“退回”）、`:30`（字段政策）；`C6-SYNC.md:95-97`（“不新增角色/批准点/状态文件”）；`proposal.md:94`（“不新增 ledger 列”）与 `:123`（“ledger.md 新增字段：仅 known_limitation_accepted”）。
- 问题：C6 在执行时新增了一个运行结论（“退回”）、一个新字段（`known_limitation_accepted`）和一条新的字段政策（“新增字段/列仅限人类批准或审查结论所需”）。这超出“非规范同步”：它改变了台账的运行状态枚举/字段规则，属于治理状态语义；而 C6 自称“非规范同步”，且 A 内部本身矛盾（proposal 94 说“不新增 ledger 列”，proposal 123 又说新增 `known_limitation_accepted`）。C6 把这个矛盾落到执行，且与 C6 的“不新增…状态文件”自我限制也不一致（虽然字面是“文件”）。
- 为什么阻断：宪法 19 要求新状态经人类批准；C6 是 R0，不能自行新增运行结论/字段政策。若需要，应在 A（R3）或单独人类决定中批准，再由 C6 执行。
- 关闭判据：C6 只同步 A 已批准的状态/字段；新增“退回”结论/`known_limitation_accepted`/字段政策有 A 或人类的明确批准，并在 A 的模型/台账中登记；C6 不自行定义运行状态。

#### C-B4 比 A 更严：`mode-prompts` 的“无条件重跑模型表”与 review-task §6 “受影响模型表”不一致
- 位置：`C6-SYNC.md:20-21`（新 L138：“重跑模型表（无条件，不只在‘改了状态’时）”）与 `draft/review-task.v1.6.0.md:67`（“重跑受影响模型表”）；`C6-SYNC.md:24`（新 L139 又写“复跑失败项 + diff + 受影响相邻状态”）。
- 问题：A 的规范文本是“受影响模型表”；C6 的指南改成“无条件”重跑整个模型表，是比 A 更严的新规则。指南虽非规范，但实施/审查者会按它执行；它也与 A“降低固定成本”的目标冲突。C6 应是同步，不是加规则。另：C6 新 L139 的“受影响相邻状态”缩写也漏了 A §6 的“相邻迁移/后置条件”；虽然“按 review-task §6”可补，但文本本身不一致。
- 为什么阻断：这会造成“非规范指南比规范文本更严/更窄”的漂移；且 C6 的完成标准是“与 C1–C4/C7/C8 一致”，这里不一致。
- 关闭判据：C6 的 mode-prompts 文本与 A 的 review-task §6 一致（“受影响模型表”，或 A 明确改为“无条件”）；不引入 A 没有的额外要求。

### C.3 注记（不单独阻断）

1. `C6-SYNC.md:53` 对 `checklists/README.md:24` 的描述不准确（L24 是“宪法 > AGENTS > 本目录”，不是 review-task 指针）；“不硬改”的结论本身没有造成错误，实施时不要把它当指针改。
2. `docs/archive/2026-11-30-governance/` 不存在；C6 未写 `mkdir -p`，实施 agent 直接 `mv` 会因目录不存在失败；需在实施步骤里处理（不改变 C 的裁决）。
3. C6 的 typo 清单（`只报题`/`翻新基线`/`无法去向记数`）在当前 live guides 中无命中，不修不是缺陷；但 `C6-SYNC.md:82` 把它们列成“必查关键词”而没有动作，实施者可能误以为已覆盖。

### C.4 AC 位移与 review_scope

- **AC 位移：无（非规范同步）。**
- **review_scope（C）**：`C6-SYNC.md` 全文；live `docs/guides/{mode-prompts,modes,README,ledger,metrics,evidence}.md`、`docs/checklists/README.md`、`docs/guides/review-protocol.md` 引用面；`docs/review-tracking.md` 中的 review-protocol 历史引用；`docs/archive` 目录；A 的 draft（仅用于“是否与 C1–C4/C7/C8 一致”）。未审：C6 未列出的 guides 全量、`docs/collab` 历史证据语义、归档移动的实际执行。不按 mode/gate 判 PASS。

## 总结（三行）

1. **A = FAIL（R3，1/2）**：10 个 blocker，核心是 C2/C3 的注记/blocker/change_id 绕过与“失败项”下限、C4 术语未定义、C7 应 MAJOR、baseline/停止条件不可执行、C8 锚点漂移；**不能批准**。
2. **B = FAIL（R2，1/2，不能启动）**：无已批准 Spec/书面工具变更决定；基线/新命中口径不可复跑，4 项未决阻断；C5 未混入治理包，但依赖 draft A，独立性不成立。
3. **C = FAIL（R0，1/1）**：不是纯非规范同步——暗改 evidence 路径政策（与 AGENTS §5 冲突）、新增 ledger 运行结论/字段、`mode-prompts` 版本引用过期且“无条件”比 A 更严；列出的替换行号本身大多对得上。

**最需要作者先修的 3 件事**：
1. **A：先收口 C2/C3 的绕过与下限**——四去向只能有一个可执行答案；blocker 规则不得同时覆盖未改既有缺陷又要求“未弱化不阻断”；恢复“复跑失败项”；同根因 change_id 与 C2 条件/人类接受对齐；删除“实际缺陷可接受 known limitation”的矛盾。
2. **A：再收口 C4 定义 + C7 版本/baseline/授权 + C8 锚点**——把“影响范围/未覆盖路径/负例”写进正文；C7 按 MAJOR 处理版本；baseline/停止条件满足宪法 18（#3/#4 不应被 baseline 推迟）；锚点保留“已提交/必须/宪法 12”。
3. **B/C：B 先取得合法的 Spec/书面工具决定并让基线可复跑；C6 把证据路径/ledger 状态字段的政策变更移出 R0，并同步 `mode-prompts.md:3/:148`、`modes.md:3` 的版本引用与 A 的“受影响模型表”措辞。**
