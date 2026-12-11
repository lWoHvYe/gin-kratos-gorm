# GOV-HEALTH-01 — 治理调整说明（v4 草案）

> **DRAFT (2026-12-11, v4)**：作者草案；其中 D-1/D-2/D-5/2.8/2.9 已由 ADR-0031 ACCEPTED（release `GOV-HEALTH-01C-R1`）；D-9 记录为人类直接落地（pilot 未跑）；60 未做。冲突以宪法、AGENTS.md、review-task.md 为准。
> v4 修订：修正 v3 的事实基础（`.git`/HEAD、宪法 §6、Spec 验收表编号、`release_status` 模板、行数口径、active board 路径）；补 R1/Gate/ledger 历史/pilot 裁决；拆分 D-3/D-6；执行顺序改为“检查器先行、归档其次、规则最后”；把“治理类 A-Preflight”改为 2.5 客观项 + 交叉引用矩阵。

## 0. 事实基线（可复核）

- **仓库**：`.git` 存在；01a/01b checkpoint 已提交 `0650e37`（分支 `gov-health-01`），提交时工作树干净。R2 复审的 base=`6839f2b`，head=`5fbc907`（R2 修复验证）；后续非阻断修复单独 commit。
- **行数**：AGENTS 82 非空行 / 98 总行；宪法 50 / 66；review-task 55 / 65；三件套 187 非空 / 229 总。
- **状态源现状**：`review-tracking.md` 已于 2026-12-02 退役（顶部横幅、`docs/development.md`、`specs/README.md` 都已写明）；v3 写作时 `docs/open-work.md:5/109`、`docs/handoff.md:5` 仍把它当现行，01a 已收口这三处（已提交 `0650e37`）。2.1 的剩余动作只是引用收口，不是重建权威。
- **现行状态源**：active Spec 的验收状态表（当前 SPEC-0002 §15，含 §15.2 baseline/§15.3；SPEC-0013/0015/0016 见各自 Spec；SPEC-0001 §16–17 为历史裁决记录；新 Spec 需模板固化）、Spec/ADR 的 Release record、Gate record（SPEC-0002 §5.9.1）、代码/接口契约。Gate 是宪法 §16 允许的状态源。
- **`release_status`**：不是 Spec Kit 宪法模板字段（模板只有 Version/Ratified/Last Amended）；它是本仓自定义，见宪法头部/§10/§66、review-task 输出、ADR-0016 Release record。移除需同步这些位置。
- **归档面**：`docs/` 根有 29 个 md（C 删除后；base 时 33）；16 个 Spec/ADR 文件仍引用 `docs/implementation|lead|collab`；`HISTORICAL.md` 明示 `docs/implementation` 里有 in-flight 子集（`LINT-BASELINE-01`、`OPS-TOOL-01`、`PAY-AC58-LEDGER-02`、SPEC-0002 evidence）。
- **Spec 模板**：`.specify/templates/spec-template.md` 没有 AC 状态表，也没有 §15/§16；现有 Spec 的编号是各自加的，不能把“§15/§16”当成统一路径。

## 1. 目标与骨架

四件事不变：

1. **单一权威**：按状态类型各有一个权威，不是“所有状态挤进一个文件”。
2. **单一规则源**：同一规则不重复写；常驻上下文最小化。
3. **机械检查**：能自动查的客观项不靠人记；主观项留审查。
4. **框架减重**：低风险变更走轻路径；规则总量与交付规模成正比。

保留骨架：三角色、R0-R3、AC check ref、独立 B（R2/R3；R0/R1 见 D-4/D-7）、2-FAIL、WIP=1、Release 人类专属、Gate record。

## 2. 具体调整

### 2.1 统一状态权威（修改版）

- **AC 状态** → active Spec 的验收状态表（当前 SPEC-0002 §15，含 §15.2 baseline/§15.3；SPEC-0013/0015/0016 见各自 Spec；SPEC-0001 §16–17 为历史；不写死统一的“§15/§16”）。
- **Release** → Spec/ADR 的 Release record（已有 ADR-0016、ADR-0030、SPEC-0016 §16 先例）。
- **Gate** → Gate record（宪法 §16；SPEC-0002 §5.9.1）；不并入 Release。
- **active work** → `.tmp/review/<change_id>/`（不提交；AGENTS §6）；不设第二个 board 文件。
- **review-tracking** → 保持 RETIRED 横幅；正文作为历史保留或移 archive，旧路径留 redirect；不删 2468 非空行历史，不改写引用它的 Spec/ADR。
- **裁决/冻结** → 已落地的以 ADR/Release/Gate 为准；未落地的审查记录在 `.tmp`，不冒充状态权威。
- 改哪里：`docs/open-work.md:5`、`docs/open-work.md:110`、`docs/handoff.md:5`（01a 已提交 `0650e37`；N1 修复随 follow-up commit）；`docs/development.md` 与 `specs/README.md` 已基本对齐。

### 2.2 治理文本不写运行状态

- 头部只留版本、日期、supersedes 链接 + 人类批准记录；删除 `release_status` 字段（若 D-2 通过）。
- 同步删除/改写：宪法头部、宪法 §66 重复字段、review-task 输出行；历史 ADR（如 ADR-0016）不改，按宪法 §4 用新 ADR supersede，未来 Release record 不再写该字段。
- 宪法 §10 的“`release_status: PASS` 不是 Release”改为文字“PASS 不等于 Release”，不再依赖字段。
- 不删“人类批准/日期”，那不是运行状态，是治理 provenance。

### 2.3 检查器先行，归档其次

顺序改为：**6a 检查器（只读）→ 归档 inventory → 规则重写 → 6b 预算检查**。

- **6a**：Markdown 相对链接目标存在（锚点暂不校验，作为 follow-up）；AC check ref 仅对“测试”类型解析 `path[:line]`，contract/metric/oracle 跳过；范围 = 全树 current docs/specs（排除历史目录/evidence/qc，见 2.5）；允许 baseline 历史断链，只失败新增断链。
- **归档**：先做 inventory（路径、owner、active/historical、referenced-by）；只移动 historical 且无 active 引用的文件；`docs/implementation` 的 in-flight 子集保留；`docs/` 根 29 个文档先分类，不做“只放现行”的一刀切。
- **review-tracking**：旧路径留 redirect stub，历史移 `docs/archive/2026-12-02-governance/`；不删内容。
- **AGENTS §6**：保持“只提交 X”，不写例外；新增 `*/evidence/`、`*/qc-reports/` 的拒绝规则写入脚本，按 diff 检查（树级检查会撞历史文件）。
- **README**：顶部加 2–3 行 “Start here”：AGENTS、宪法、`specs/README.md`、`docs/development.md` §1、`docs/ops.md`（未落，待 01b 后续）。

### 2.4 去重与预算

- **宪法**：原则/不变量 + §15–17 的治理约束；不要声称“只写原则”却把 §15–17 移走。
- **AGENTS**：风险层、路由、操作规则；**review-task**：审查程序、裁决格式、失败处理；**guides**：解释与示例、非规范。
- **风险表/角色表/验证规则**：不喊“各留一处”，先做 ownership matrix——宪法保留不可协商原则，AGENTS 保留操作表，review-task 保留 B 程序；重复行改链接。
- **§8 不整体移 guide**：宪法 §21 指向 AGENTS §8，guides 非规范；只把例子/模板移 guide，规范细则留在 AGENTS，或移到独立规范文件并改 §21。
- **命令前置**：只放 2–3 行 pointer 到 `docs/development.md` §1，不复制命令（避免双源）。
- **目标**：AGENTS 70 已落地（v6.3.0，70 非空行，硬限 70）；60 不作为目标；按 §2.4 的 ownership/placement 审计，不为了行数删规则。
- 预算表作为附录（每行 keep/move/delete + 去向），随 01b 提交。

### 2.5 机械检查（定义）

- **6a**：链接目标 + AC test path 存在性（锚点 follow-up）；范围、baseline、parser 如 2.3。
- **6b**：治理文档非空行预算；AGENTS 70（已落地；60 未做）/宪法 75/review-task 65。
- **CI**：新增 docs-only workflow（实际 paths: `**/*.md`、`.specify/**`、`scripts/governance_check.py`、`scripts/governance_baseline.txt`、`scripts/test_governance_check.py`、`Makefile`、`.github/workflows/docs.yml`；不触发 `go.yml`）；Makefile 加 `governance-check`。
- **误报**：连续 2 个 change 误报 >1 次 → 停用该项；“误报”= 检查器报断但人工确认有效。
- 不查禁用词、旧版本引用（主观策略，留人工）。

### 2.6 计数器简化

- 1 次审查 = 1 个裁决 + 1 个修复周期；不单独数 fix cycle。
- 已改：AGENTS §2.2、review-task §4 用“人类一次裁决”；`turn` 只在 AGENTS §8 交付合同/时间盒出现。
- 不新增术语表。

### 2.7 A-Preflight 限定范围

- 现行 AGENTS §5 已是通用三项；只加“不适用写 `N/A + 理由`”；支付/库存细节留 guide。
- 不新增“治理类 A-Preflight”概念；治理的 preflight 就是 2.5 客观项 + 交叉引用矩阵。

### 2.8 审查独立性（不新增元数据文件）

- 不引入 `reviewer_context` 字段。
- R3 高风险：B 换用不同模型 + 人类抽查关键 diff；在 review-task 输出加一行 `reviewer_model` / `human_spot_check`（这是输出行，不是新状态文件）；不可换模型时 fallback：人类全量读关键 diff。
- 安全/权限类规则进 CI/权限层；列出具体 CI 项，不泛泛写“放 CI”。

### 2.9 分级轻路径

- **R0（文档/索引）**：diff + 6a + 人类抽查；不送独立 B（D-4）。
- **治理无语义编辑**：走 R0；但“纯归档移动”若改变权威引用，不算无语义。
- **治理语义变更（PATCH/MINOR/MAJOR）**：1 个独立 B 做一致性（冲突、批漏、引用漂移）；人类做取舍；B 先建事实模型再读提案（宪法 §6，不是 §4）。
- **B 输入包（治理）**：提案文件、base/head diff、现行宪法/AGENTS/review-task、相关 ADR、裁决题、6a 结果；`Spec/ADR: 无` 不再等于“无输入”。
- 2-FAIL 仍适用；1 B = 初次 + 一次修复验证。

### 2.10 条件项

- **CODEOWNERS**：单作者，暂不建；出现多协作者再加。
- **G0-G2 dormant**：宪法/AGENTS/review-task 三处同步；触发 = 人类书面宣布 greenfield；非 greenfield 期间不删原则，只标 dormant。

## 3. 执行顺序

0. **落盘/commit**：提案 + 01a；base/head 可给。
1. **01a（PATCH）**：三处过期引用 + ledger 横幅/路径；按现行 R0/R1 走，至少 diff + 核对。
2. **01b（MINOR）**：6a 检查器 → 归档 inventory → 2.4 去重/预算 → 6b 预算检查；独立 B。
3. **决策 ADR**：D-1…D-9；再落 2.2/2.8/2.9/2.10。

不再“归档先行”；改为“检查器先行、归档其次、规则最后”。

**01b 进度（2026-12-11）**：6a/6b 检查器、baseline、`make governance-check`、docs-only CI 已提交；R2 治理复审 SCOPED-PASS（head `5fbc907`）。**C 档删除已执行：199 个历史文件（明细 `01b-delete-manifest.tsv`），4 个 ADR/active 引用保留，13 个被引用文件保留。** 2.4 的 AGENTS 70/去重已落地（v6.3.0，70 非空行）；2.6 计数器、README Start here 已落；D-1 Spec 模板、D-2 release_status、D-5 G0 dormant、2.8 R3 高风险输出、2.9 R0 轻路径已落；ADR-0031 已 ACCEPTED（GOV-HEALTH-01C-R1）。D-9 已按人类直接落地记录（pilot 未跑）；60 不作为目标（placement audit）。

## 4. 指标 / 停止 / 回滚

- **指标**：
  - AGENTS 非空行 82 → 70（硬限 ≤70）；60 不作为目标，改用 ownership/placement 审计。
  - docs-only 机械检查覆盖：新 docs-only workflow 对 docs-only PR 的执行率（baseline 0，目标 100%）。
  - R0/治理审查开销：B 轮次 + 人类裁决次数；先记 2 个 change 作 baseline，只观察。
- **停止**：检查器连续 2 个 change 误报 >1 次 → 停用该项；减重导致规则语义丢失 → 回退该项；60 不再作为目标。
- **回滚**：revert 治理 commit；ADR 不删，用新 ADR supersede；Release record 保留。
- **试点**：按宪法 §15，先试点或人类书面直接落地；若跳过，按 ADR-0030 先例在 Release record 写 `pilot 未跑` KL。

## 5. 不改什么

- 不改业务代码、Spec AC 正文、接口、schema、migration。
- 不新增角色、状态文件、审批门；Gate 是既有，不是新增。
- 不恢复 evidence 台账或逐 AC 矩阵。
- 不重写宪法原则；G0-G2 只 dormant 标注，不删除。

## 6. 需要人类确认

| # | 裁决题 | 建议 |
|---|---|---|
| D-1 | 状态权威 = 各 active Spec 验收表（0002 §15/§15.2；0013/0015/0016 各自；0001 §16–17 历史）+ Release record + Gate record + `.tmp/review/<change_id>/` active work | 接受（含 Gate；不写“§15/§16”） |
| D-2 | 移除 `release_status` 字段（同步 §10/§66、review-task；历史 ADR 不改） | 接受；保留人类批准/日期 |
| D-3a | 治理语义变更 = 1 个独立 B 做一致性 + 人类做取舍 | 接受 |
| D-3b | 无语义编辑走 R0 轻路径 | 接受；定义“无语义”，归档移动若改权威引用不算 |
| D-4 | R0 不送独立 B | 接受 |
| D-5 | G0-G2 标 dormant，人类书面宣布 greenfield 时唤醒 | 接受；三处同步 |
| D-6 | AGENTS 70 已落地；60 不作为目标（placement audit）；§8 不整体移 guide；命令只放 pointer | 接受 70（已落地 70）；60 不采用；§8 留 AGENTS |
| D-7 | R1 是否保留 1 B | 建议保留（低风险但仍是引用/版本变更） |
| D-8 | review-tracking 历史：保留/归档 + redirect | 建议归档 + redirect，不删 |
| D-9 | 是否跳过试点 | 建议先试点，或人类书面直接落地 + KL |

## 7. 社区依据（带链接与边界）

- **Gloaguen et al. 2026**（[arXiv 2602.11988](https://scixplorer.org/abs/2026arXiv260211988G/abstract)）：context 文件不普遍提升成功率，成本 +20% 以上。边界：这是“有无 context file”的对比，不是 82→60 行的边际收益；不能单独证明 60 行阈值。
- **ThoughtWorks 技术雷达**（[Spec-driven development](https://www.thoughtworks.com/zh-cn/radar/techniques/spec-driven-development)）：SDD 在 Assess（2025-11-05），支持“值得评估、不全量铺开”，不支持具体行数。
- **NeuralTrust**（[AGENTS.md: Guide, Risks and Security](https://neuraltrust.ai/blog/agents-md)）：AGENTS.md 是上下文，不是执法配置；支持“客观规则进 CI/hook”。
- **GitHub 2500+ 仓库分析**：v3 未给出处，本版删除或标为轶事；Kiro/Spec Kit/OpenSpec 的断言同理，补链接后才作为依据。
- 结论：证据支持“少而可执行”，不支持“60 行”这个精确阈值；60 只能作为本仓试验目标，带停止/回滚。

## 8. 备注

- 本提案是作者草案，不是现行规则；正式 B 需独立实例 + 任务书（含 base/head、提案文件、6a 结果）。
- 若批准，记 ADR，Release record 写 Spec/ADR；不新增状态文件。
- 01a 只做事实收口；模板改动、检查器、去重、D 项落地放 01b/决策 ADR。
