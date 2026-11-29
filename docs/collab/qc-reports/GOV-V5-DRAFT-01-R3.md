# GOV-V5-DRAFT-01 — 独立审查报告（R3，Spec 阶段）

> 审查者：`rev-v5-draft`（独立于作者）。日期 2026-11-29。
> base `f314334`；head = 工作树（草案未跟踪）。级别：治理变更；风险层 **R3**（改变审查流程）。阶段：Spec。
> 结论：**PASS（最终，限定范围）**。人类将两次 FAIL 分类为「映射表准确性」（非设计问题），授权只核 B4/B5；B4/B5 复验通过（见文末第 3 轮）。本文件只列违反项与证据，不给补丁/设计。

## 0. 独立基线（不采信作者 INVARIANT-MAP）

自行从 live 推导：宪法 v4.0.0（91 行，原则 1–20 + 附录 A/B/C）、AGENTS v4.0.0（116 行，§0–§6）、review-task v1.2（68 行，§1–§8）。
逐条比对后再读 INVARIANT-MAP/DIFF，发现其自述多处与文本不符（见 B4）。

## 1. Draft-only 检查

`git status --porcelain` 仅 `?? docs/archive/2026-11-29-v5-draft/`；`git diff HEAD --stat` 为空。live 三件与 `docs/review-tracking.md` 未被改动。**无 live 变更，非阻断。**

## 2. 阻断问题

### B1 硬化不是“处处仅观察”：同一文件内自相矛盾
- `review-task.v5.md:85` 把「硬化」列入可成为阻断依据的来源（“……或模型/证据/AC/**硬化**（R2/R3）”）。
- `review-task.v5.md:95` 把「硬化记录」写进一句话 DoD（R2、R3 均含）。
- 对照 `review-task.v5.md:43-46`（“未做只记 backlog，**不阻断**”）、`:73`（“要求（**不阻断 PASS**）”）、`constitution.v5.md:51`（“**不作为 PASS 条件**”）、`AGENTS.v5.md:51`（“观察项，**不阻断**”）。
- 违反：任务书 focus「hardening is observation only (not a PASS gate) everywhere」；宪法 20 可硬化约束条款。R3 未决。

### B2 提升步骤把 live 写在独立审查/人类批准之前（或重复批准）
- `README.md:26-32`：标题「提升步骤（**批准后**）」，但编号 1–4 直接「替换 live 文件 / 放 guides / 更新 checklists」，第 5 步才是「跑一次独立 R2/R3 治理审查 + 人类批准」。
- 按编号执行 = 未审文本先入 live，违反宪法 20「草案不得写到 live；live 只放评审通过/人类批准的文本」与 Governance 顺序；与 `INVARIANT-MAP.md:96-98`（先 R3 PASS → 人类批准 → 再提升）互相矛盾。
- 若按标题理解为“全部在批准后”，第 5 步的“审查+批准”即重复/空转，提升清单不可按字面执行。R3 未决。

### B3 风险层升级的反滥用条款被删，且未标记
- v4 `review-task.md:29`：升级时「**停审**，作者补新层的模型表/矛盾/可达性/证据……**下层轮次不继承**……**不得用升级规避上限**」。
- v5 仅 `review-task.v5.md:14`（“升级按 §6 重置”）与 `:64`（“重置为 0，按新层重审”）：停审、补新层材料、不得用升级规避上限三项**消失**。
- 后果：R2/R3 失败后可“升级”把轮次清零，2 轮上限与 2-FAIL 停止可被规避——这正是本次治理变更触及的审查流程核心。
- `INVARIANT-MAP.md:18` 却称原则 9「保留/无」。R3 未决。

### B4 丢失检查表未执行且结论不实；“瘦身”数字为假
- `INVARIANT-MAP.md:81-88` 六项「丢失检查」**全部未勾选**，却是本次提升的唯一防丢失门；其中 `:83`（§5 证据“是”）与 `:81-82`（§3 任务书“保留”）不实：
  - v4 `AGENTS.md:79`「全部已批准文本」「base/head 只用于变更绑定/证据，**不是 R2/R3 的模型边界**」在 v5/引用中均无对应（grep 全空）。
  - v4 `AGENTS.md:109-111`「并**带对应 AC**」「**缺项按证据不足退回**」未进入 v5 AGENTS 或 `references/evidence.md`。
- `DIFF.md:27`：「239 → 223（宪法 89→100，AGENTS **150**→123）」。实测 HEAD：宪法 **91**、AGENTS **116**；v5 为 100 + 123。真实常驻 **207 → 223（+16）**，AGENTS **116 → 123（+7，反而变长）**；89/150 在任何口径（总行/非空行 66/85）下都不成立。
- 违反：宪法 20「结构收益……给出可观察指标」、宪法 21 上下文预算的立论；事实错误。R3 未决。

### B5 引用层吸收规范语义，与“引用非规范”冲突（第二权威/规则悬空）
- `AGENTS.v5.md:103`：「`SCOPED-PASS`/`release_status` **语义**见 `docs/guides/ledger.md`」；`:112`/`:116` 同类把证据/口径细节指向 guides。
- 但 `AGENTS.v5.md:11` 规定 `docs/guides/**`「**非规范，不作为验收依据**」；`constitution.v5.md:53`「引用文件非规范」；`references/ledger.md:3` 亦自称非规范。
- 结果：`release_status` 语义（v4 `AGENTS.md:105` 的规范句）现在只存在于非规范文件；若 guide 算权威，即为第二权威；若不算，则该规范句失去规范力。二选一都违反 focus「no second authority / 引用非规范」。
- 附带未标记丢失：`AGENTS.v5.md:104` 删「尾注**必须真实**」；`:105` 删「**在途/长期 Spec 在台账登记**」（v4 `AGENTS.md:105`）。R3 未决。

### B6 指标口径不可度量 + 宪法 18 自合规缺 baseline/owner
- `references/metrics.md:12` 误报阻断率需「非缺陷阻断数」；`:30` 要求台账记「阻断数、非缺陷阻断数」。但 `references/ledger.md:14-23` 的条目格式**无这两个字段**；`ledger.md:40` 记的是「轮次、风险层、**自检捕获**、是否硬化」，而 `metrics.md:3` 已把「self-check capture」退役、`DIFF.md:11` 亦称删除。两处记录集合互相矛盾，误报阻断率/返工率无法按口径稳定算出。
- `metrics.md:13`/`:31` 以「Spec **§15**」为验证覆盖来源；但 active SPEC-0001 的验收表在 **§17**（`specs/0001-fulfillment-quantity-split/spec.md:905`），列名为「检查类型」而非 `check_type`。
- `constitution.v5.md:43` 要求可验证指标「含 **baseline/口径/owner**」；`PILOT.md` 无 baseline、无 owner；`metrics.md:33`「无 baseline 不设硬目标」；`REFERENCE-MAP.md:12` 声称 owner 移到 metrics.md，但 metrics.md **无 owner 字段**（grep 仅命中 REFERENCE-MAP）。`DIFF.md:45` 声称「按宪法 18……PILOT.md 给出」不实。R3 未决。

### B7 过程膨胀 / ceremony（overbuild）
- `AGENTS.v5.md:73-83` 新增 §2.4 R0–R3 一览，**复制** review-task 的表；违反本草案自己的 `REFERENCE-MAP.md:24`「同一规则只在一处定义；其他位置只链接，不复制」与 `constitution.v5.md:53`「操作细节转引用」。
- 硬化出现在 `constitution.v5.md:51`、`AGENTS.v5.md:19/46/51/63`、`review-task.v5.md:43-46/69-78/85/95`、`references/ledger.md:31/40` 共 6 个文件，但 `references/metrics.md`/`PILOT.md` 无硬化指标（grep 无命中）→ 按草案自己的宪法 20「结构收益……无法度量的不加」，这是 ceremony。
- 净量：review-task 68→95（+40%）、AGENTS 116→123、宪法 91→100，常驻 **+16**；与「防 instruction bloat／缩短证伪时间」的立项目标相反。R3 未决。

## 3. Invariant-loss 表（v4 → v5）

| v4 项（位置） | v5 状态 | 说明 |
|---|---|---|
| 宪法 1–5、7–8、10–17、19、20 其余、附录 A/B/C | **present** | 附录 C 与 v4 逐字一致（已 diff） |
| 宪法 6：工件类型下限/层内语义、审查强度随逃逸率升降 | **weak/absent** | “按语义风险分”保留；下限规则退化为枚举；“随逃逸率升降”消失 |
| 宪法 18（流程变更须指标/停止/回滚） | **present（文本）/absent（自合规）** | 本草案无 baseline/owner |
| AGENTS §3 任务书字段 | **present** | 字段在；判断依据段（全部已批准文本、base/head 非模型边界）absent |
| AGENTS §4 台账 | **weak** | 格式→非规范 guide；release_status 语义失去规范力；在途 Spec 登记 absent |
| AGENTS §5 证据 | **weak/absent** | “带对应 AC”“缺项按证据不足退回” absent |
| review-task §3 风险层锁定/升级 | **absent（部分）** | 停审/补新层材料/下层轮次不继承/不得用升级规避上限 absent |
| review-task §6 | **weak** | “不得只改失败句”absent，“更新模型表”保留 |
| review-task §7 硬化（新增） | **present** | 但 §8:85、§9:95 使其可阻断，与“仅观察”矛盾 |
| review-task §8/§9 known-limitation 护栏 | **absent（部分）** | “影响 AC/不变量/资金/状态 → 回 Spec/ADR”消失；“实际缺陷不得转”保留 |

## 4. 明确回答

- **R3 未决问题：7 个 blocking（B1–B7），未清零 → 不得 PASS。** 裁决：**FAIL**。
- **硬化**：按设计应为观察项、非 PASS 门；但草案在 `review-task.v5.md:85`/`:95` 把它变成可阻断依据与 DoD 项，故“处处仅观察”不成立（B1）。若作者按声明本意统一为不阻断，B1 可消，但 B7 的 ceremony 与无度量仍成立。
- **未覆盖路径（声明）**：未逐字审 `docs/guides/spec-writing.md`、`docs/checklists/author.md`（仅审草案 append）、`docs/guides/spec-kit.md`、`docs/adr/template.md`、`docs/guides/review-protocol.md`；未审 SPEC-0001/0002 全文（仅查 §15/§17 定位）；未审计 PILOT 指标数值（无 baseline 可算）。
- **Draft-only**：通过，无 live 变更。
- **提升可行性**：在 B1–B6 修复前不可提升；B7 决定 v5 是否真的“更短”。

---

## 第 2 轮（2026-11-29，R3 2/2；只复跑 B1–B7 + 新 diff）

**仍为草案，live 未改**（`git status` 仅 `?? docs/archive/...` + 本报告）。常驻复查：宪法 100 + AGENTS 107 = **207**（净 0，与 DIFF:27 一致）。

| 项 | 结果 | 证据 |
|---|---|---|
| B1 硬化仅观察 | **已修** | `review-task.v5.md:89` 阻断依据无“硬化”；`:99` DoD 无“硬化记录”；`:46/:77` 观察项；与 `constitution.v5.md:51`、`AGENTS.v5.md:50` 一致 |
| B2 提升顺序 | **已修** | `README.md:26-33`：1 审查 → 2 人类批准 → 3 才替换 live |
| B3 升级反滥用 | **已修** | `review-task.v5.md:26` 依据段；`:39` 停审/补新层/重置/下层不继承/不得用升级规避上限；`:71` 不得只改失败句 |
| B4 丢失检查/计数 | **部分** | 六项已 `[x]`（`:81-92`）、计数已更正（`:94-98`）；但 `:45` 仍称 §2.4“一览/摘要”（现仅一行指针）、`:62-63` 仍称 §8“不得把硬化记录当阻断”、DoD“硬化记录”（现文均无） |
| B5 第二权威 | **部分** | `AGENTS.v5.md:91` 已保留 `SCOPED-PASS`/`release_status` 规范语义；但 `REFERENCE-MAP.md:10` 仍写“SCOPED-PASS 语义→`docs/guides/ledger.md`”，按图提升会回退本项 |
| B6 指标/18 自合规 | **基本已修** | `ledger.md:20/40` 增“非缺陷 k/非缺陷阻断数”；`metrics.md:12/30` 使用；`PILOT.md:21-24` 增 baseline/owner。残余：`metrics.md:13/31` 仍只写 §15（PILOT:33 补 §17） |
| B7 膨胀 | **已修** | `AGENTS.v5.md:71-73` 仅一行指针，无重复表；常驻 +0 |

**第 2 轮 blocking（2）**
1. **B4 残余**：`INVARIANT-MAP.md:62-63` 与修后 `review-task.v5.md:89/99` 矛盾（虚构§8“不得把硬化记录当阻断”、DoD“硬化记录”），`:45` 亦称 §2.4 为“一览/摘要”。该表是提升前唯一防丢失门，按现文会误导提升。
2. **B5 残余（含未标记丢失）**：`REFERENCE-MAP.md:10` 仍把 `SCOPED-PASS` 语义列为“移动”到 guides，与 `AGENTS.v5.md:91` 冲突；且 v4 `AGENTS.md:103` 的 `change_id` 规则（一次一个/新 Spec 用目录名/在途登记/登记后不改不复用）在 v5 全无（grep 空），`INVARIANT-MAP.md:47` 称“AGENTS 留规则”不实。

**非阻断注记**：硬化仍无 `metrics.md`/`PILOT.md` 指标（宪法 20 结构收益只给理由未给可观察指标），属 ceremony 风险；`metrics.md:13/31` 的 §15 口径脆弱。

**第 2 轮结论：FAIL（窄）**。R3 未决 2 项，未清零，不得 PASS。B1/B2/B3/B6/B7 已验修复。→ 已由第 3 轮（B4/B5 定向核验 PASS）取代，见文末最终结论。

---

## 第 3 轮 — 最终结论（B4/B5 定向核验，人类授权）

人类将两次 FAIL 分类为「映射表准确性」（非设计问题），授权只核 B4/B5，不全量重审。仍为草案，live 未改（`git status` 仅 `?? docs/archive/...` + 本报告）。

- **B4：PASS**。`INVARIANT-MAP.md:62`（阻断依据不含硬化）、`:63`（DoD 不含硬化）与 `review-task.v5.md:89/99` 一致；`:45` 已是“§2.4 只留一行指针”；实测 宪法 100 + AGENTS 107 = **207 → 207**，review-task 68→99（`:96-98`）。
- **B5：PASS**。`REFERENCE-MAP.md:10` 已改为“台账格式/插入位置/尾注→guides；`SCOPED-PASS`/release 语义与 `change_id` 规则保留 AGENTS §4”；`AGENTS.v5.md:90-92` 实含 `change_id`（一次一个/新 Spec 用目录名/在途登记/登记后不改、不复用）与 `SCOPED-PASS`/`release_status` 规范语义。

**最终裁决：PASS（限定范围：B4/B5 映射表准确性；两次 FAIL 已由人类分类非设计问题）。** 非阻断注记仍有效（硬化缺量化指标；`metrics.md:13/31` 仅 §15）——不影响本次 PASS，提升时按 `INVARIANT-MAP.md:100-106` 门槛执行。
