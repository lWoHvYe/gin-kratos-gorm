# GOV-AB-MODE-01-R3 — A-B 模式草案独立 R3 审查（最终）

| 项 | 值 |
|---|---|
| change_id | **`GOV-AB-MODE-01`** |
| 级别 / 阶段 / 风险层 | 治理变更 / **Spec** / **R3**（作者声明；审查者未升级） |
| base | `31ef2b985137bd767e8828c1cb6af19c76d95d79`（`git rev-parse HEAD`） |
| head | 工作树；被审对象 = 未跟踪目录 `docs/archive/2026-11-29-ab-mode-draft/`（13 文件，1019 行；本轮只复跑 B1/B2 + 非阻断 + diff） |
| 审查者 | `rev-ab-mode`（独立 subagent，未参与写作；只读 draft/live，未改 draft 或其它 live 文件） |
| 裁决 | **PASS** |
| 轮次 | **2/2**（第一次 FAIL：B1/B2；本轮已关闭） |
| R3 未决 | **0 个 blocker**；非阻断：N2/N5/N6/N7/N8/N10 仍在（均非阻断） |
| release_status | **NOT RELEASE**；本 PASS 不批准 merge，不批准草案进入 v4.2/v1.4 生效版本 |

## 0. 最终结论

**PASS（R3 2/2）**。第一次审查的 B1（gate/matrix 规范来源/第二权威）与 B2（EARS 回退）均已关闭；
gate/card 仍是作者侧 exit checklist/可选扩展，不是批准点/证据/状态，B 不检查；“缺 mode/gate 不阻断”
的独立性表述保留。非阻断项 N2/N5/N6/N7/N8/N10 仍在，但按 R3 DoD 不阻断 PASS（不追求零 nit）。

## 0A. Re-review（2/2）— B1/B2 关闭证据

### B1 — 关闭

- **原问题**：`AGENTS.v4.2-draft.md:78,81` 曾把 G1–G6 定为“最低要求”，且“矩阵与边界”指向
  `docs/archive/**`；但 `PHASE-GATES.md:3`/`MODE-MATRIX.md:3` 自标 “DRAFT / NOT EFFECTIVE”，
  `PILOT.md:65` 的推荐提升只含 §2.5 + review-task v1.4 → 规范缺口/事实上的第二权威。
- **修复核对**：`AGENTS.v4.2-draft.md:78` 已改为 **“Phase gate（试点建议，非 current 规则）”**，
  不再有“最低要求”；同处改为“细节见 `docs/guides/modes.md`（提升后创建；试点材料在 archive，
  非 current authority）”。`CORE-DIFF.md:43-47` 新增提升路径：`MODE-MATRIX.md` + `PHASE-GATES.md`
  合并到 `docs/guides/modes.md`（非规范），AGENTS 指针改指 guide，不新增规范文件。
- **结论**：规范缺口与第二权威已消除；`AGENTS.v4.2-draft.md:81` 仍有 archive 矩阵指针，但已明确
  “试点；提升前不生效”，且与 `:78` 的“archive 非 current authority”一致，按提升路径改写，记为
  非阻断 **N10**（编辑性残余，不影响 PASS）。
- **反查**：`grep -n "最低要求"` 在 draft 中 0 命中；`AGENTS:10` 的 “archive 非 current authority”
  未被改动。

### B2 — 关闭

- **原问题**：`PHASE-GATES.md:47` 曾强制“EARS”；`MODE-PROMPTS.md:58`、`MAPPING.md:24` 同向；
  与 live preset 允许 EARS/GWT 双语法、台账 `GOV-SPEC-SYNTAX-01`（v2.1.0 放宽 EARS）冲突。
- **修复核对**：`PHASE-GATES.md:47` 已改为 **“AC 可判定（EARS 或现行 Spec 允许的 GWT/FR/SC 语法）、
  能落到检查”**；`MODE-PROMPTS.md:58` 改为 **“AC：EARS 或现行 Spec 允许的 GWT/FR/SC”**；
  `MAPPING.md:8` 改为“EARS 改为现行允许的可判定语法”，`:24` 改为“可判定 AC（EARS 或现行 Spec
  允许的 GWT/FR/SC）”。`grep -n "EARS"` 的 4 处均在“EARS 或 GWT/FR/SC”/“改为现行允许”语境，
  无强制 EARS。
- **结论**：与 `.specify/presets/gin-kratos-spec/spec-template.append.md:5` 及台账
  `docs/review-tracking.md:1651-1652` 的双语法口径一致；B2 关闭。

## 1. 审查范围与方法（本轮）

- **只复跑失败项 + diff**：B1/B2 的修复点、`AGENTS.v4.2-draft.md` 与 live AGENTS 的 diff、
  `review-task.v1.4-draft.md` 与 live review-task 的 diff、以及非阻断项 N1–N9 的状态。
- **Live 基线**：宪法 v4.1.0（99 行）、`AGENTS.md` v4.1.0（106 行）、`review-task.md` v1.3.0（99 行）、
  `docs/review-tracking.md` 顶部；未采信作者摘要。
- **Draft-only**：`git status --porcelain` 在审查前仅 `?? docs/archive/2026-11-29-ab-mode-draft/`；
  `git diff`、`git diff --cached` 为空；本轮只读 draft，未改 draft/live。写入本报告后 `git status`
  仅新增 `?? docs/collab/qc-reports/GOV-AB-MODE-01-R3.md`（本任务允许的 QC 报告）。
- **行数/预算**：draft AGENTS **116**（≤125）、draft review-task **101**（≤105）、常驻 **99+116=215**
  （≤225）；未变。
- **核心 diff 未扩大**：AGENTS 仅头注/§0 预算/§2.5；review-task 仅头注/模式预期段；宪法无改动。

## 2. Gate/card 非阻断读法（保持）

- **Gate 是作者侧 exit checklist/试点建议；不是批准点/证据/状态；B 不按 gate 判 PASS**：
  `AGENTS.v4.2-draft.md:78,80`；`MODE-MATRIX.md:33,36`；`PHASE-GATES.md:3,13-14`；
  `review-task.v1.4-draft.md:51`。
- **Mode card 可选**：R3 契约建议、R2 不强制、phase bleed 才用；不是批准/证据/状态；B 不检查：
  `AGENTS.v4.2-draft.md:79,80`；`MODE-MATRIX.md:34,36`；`PHASE-GATES.md:12-14`。
- **B 独立性**：B 只读 artifacts/diff/plan/测试日志，不拿 A 推理链；缺 mode/gate 不阻断，缺
  artifacts/证据按原规则阻断：`review-task.v1.4-draft.md:51`；`HANDOFF.md:62-65`；
  `MODE-CARDS.md:105-115`。B1/B2 均不是“B 应检查 mode/gate”的问题。

## 3. 非阻断项状态

- **N1 消解**：`AGENTS.v4.2-draft.md:78` 已无“最低要求”；`:73` 的“非规范”与“试点建议，非 current 规则”
  语义一致，不再自相矛盾。
- **N2 仍在（非阻断）**：`AGENTS.v4.2-draft.md:3` 仍称“其余同 v4.1.0”，但 §0 预算 `≤100`→`≤105`
  已变（`:11`）；`CORE-DIFF.md:10` 已列出该变化，头注表述不完整。
- **N3 消解**：`review-task.v1.4-draft.md:51` 已改为“至少需要已批准 Spec/ADR + plan / 至少需要
  diff/台账/invariant map；证据仍按 §5”，不再用“只需”排除 evidence。
- **N4 消解**：`MODE-PROMPTS.md:3,120` 已改为“AGENTS.md 当前版本（v4.1；v4.2-draft 批准后）/
  review-task.md 当前版本（v1.3；v1.4-draft 批准后）”，不再只引旧版。
- **N5 仍在（非阻断）**：`CORE-DIFF.md:13,15` 仍重复列 `PHASE-GATES` 两行；表内重复，不影响结论。
- **N6 仍在（非阻断）**：`HANDOFF.md:9` 的 packet `mode` 枚举仍为 `PO | Architect | Developer |
  Review-fix`，未含 `Plan`/`Governance`；R2/R3 切换 packet 的表达不完整。
- **N7 仍在（非阻断）**：`MODE-CARDS.md:33` 标题仍为“A2P. Plan mode（R2）”，而 R3 契约也用 Plan；
  card 适用范围标注不完整。
- **N8 仍在（非阻断）**：`MODE-MATRIX.md:13-15` 的正常 mode 顺序含 `Review-fix`，`:44` 明确
  “Review-fix 不是计划 mode：只在 B FAIL 后进入”；R3 契约序列未加“（FAIL 后）”限定。
- **N9 消解**：`PILOT.md:40` 已改为“按该层适用 gate：R2 G2+G3；R3 契约 G4+G5+G2+G3；code-only
  G2+G3；治理 G6”，与 `AGENTS.v4.2-draft.md:78`/`MODE-MATRIX.md:12-15`/`PHASE-GATES.md:76` 一致。
- **N10 新增（非阻断）**：`AGENTS.v4.2-draft.md:81` 仍写“矩阵与边界见 `docs/archive/.../MODE-MATRIX.md`
  （试点；提升前不生效）”；已明确是非 current 的试点指针，且 `CORE-DIFF.md:43-47` 规定提升时改指
  `docs/guides/modes.md`，故不构成第二权威，仅作编辑性残余记录。

## 4. 未覆盖路径

- 无代码/迁移/运行时复跑（阶段 = Spec；本变更无代码）。
- 未执行 `PILOT.md` 的 R0/R1/R2/R3 试点；未做任何提升/合入/Release。
- 未逐行审归档 v3 prompts 全文；仅按 `MAPPING.md` 的对应声明与 `Product-Owner.md` 抽样核对语法口径。
- `REFERENCES.md` 的外部来源未做联网复核（草案自述为非规范“证据/观点”，不作本仓规则）。

## 5. 关键证据（本轮）

- B1：`AGENTS.v4.2-draft.md:78`（“试点建议，非 current 规则”+ guide 指针 + archive 非 current）；
  `CORE-DIFF.md:43-47`（提升路径）；`grep "最低要求"` 0 命中；`AGENTS.md:10` 未改。
- B2：`PHASE-GATES.md:47`；`MODE-PROMPTS.md:58`；`MAPPING.md:8,24`；live
  `.specify/presets/gin-kratos-spec/spec-template.append.md:5`；`docs/review-tracking.md:1651-1652`。
- 行数：`wc -l` → 宪法 99 / live AGENTS 106 / live review-task 99 / draft AGENTS 116 / draft
  review-task 101。
- 隔离：审查前 `git status` 仅 draft 目录；`git diff`/`git diff --cached` 空；本轮未改 draft/live。

## 6. 裁决与状态

- **PASS（R3 2/2）**；B1/B2 已关闭；R3 未决 = **0 个 blocker**。
- 非阻断 N2/N5/N6/N7/N8/N10 仍在；按 R3 DoD 不阻断 PASS（硬化/格式/nit 只记录，不追求零 nit）。
- **release_status: NOT RELEASE**；本报告不批准 merge，不批准草案进入 v4.2/v1.4 生效版本；批准/合入/
  Release 只在人类（宪法 16）。草案未提升 live。
