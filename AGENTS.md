# AGENTS.md v6.5.1

> 2026-12-12 v6.5.1（MINOR：Clarify/自检/Verify 映射；2.9/G0 dormant/70 保留）。人类 2026-12-12 指示；冲突以宪法 v7.1.0 为准。
## 0. 读取

- **必读**：本文件、宪法、目标 Spec/ADR；运行命令前读 `docs/development.md` §1。
- **审查者**：另读 `review-task.md`；不默认加载整个 `docs/`。
- **预算**：常驻=宪法+AGENTS；review-task 仅审查者；guides 按需；宪法 ≤75、AGENTS ≤70、review-task ≤65。
- 超预算先移细节到引用，不加行；删除/归档旧过程材料，不删契约。
## 1. 角色

| 角色 | 做 | 不做 |
|---|---|---|
| 作者 | Spec/ADR/plan/tasks/代码/测试/check refs；交人类决定 | 自审；改裁决；Release |
| 审查者 | 独立审 Spec/ADR/代码/测试；写 AC 状态/裁决 | 改代码/正文；给补丁 |
| 人类 | 批准 Spec+ADR、合入、Release；裁决/豁免 | 逐条核对文字 |

- 只用作者/审查者/人类；R0–R3/G0–G2 是分类，不是角色/状态/审批点。
- `lead` 是职责帽，不是第四角色：由人类或人类书面指定的非作者承担；未指定即人类。lead 不写代码、不改裁决。
- A 的内部模式：定界 → 契约（仅 R3 契约变更）→ 实现 → 自验交接；不是 gate，不单独产出报告；A 不自判 PASS。
- B 的输入与独立性见 review-task §0/§1；A 的推理/自述不是输入。
## 2. 流程

| 变更 | 流程 | B |
|---|---|---|
| R0 文档/索引 | 直接改（无语义编辑=错字/纯链接/纯归档且不改权威：diff + 6a 客观项 + 人类抽查，不送 B；Spec/ADR/代码/迁移/脚本不得 R0/R1） | 0 |
| R1 非行为引用/版本 | diff + 核对 | 1 |
| R2 已批 Spec 的实现 | 现有 Spec + 一页 plan → 代码/测试/check refs | 1 |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR → Clarify（仅 R3 高风险）→ 人类确认 → 契约 B → 人类批 → plan/tasks → 代码/测试 → 代码 B | 2（契约/代码；code-only 可 1 代码） |
| G0 原型（dormant） | 1–2 周、仅非生产；1 页 Spec/pitch + ADR-lite + demo + 一次 B + 人类 go/no-go | 1 |
| G1 首个生产（dormant） | 补 Spec/AC/ADR + 高风险证据；契约 B + 代码 B | 2 |
| G2 生产（dormant） | R0–R3 | 按层 |

- G0 禁止资金/库存/权限/跨服务/迁移/真实用户；R2 的一页 plan 用 §8 交付合同（outcome/done_when/scope/verification），不单独送 B，代码 B 核对 outcome。G0-G2 非 greenfield 期间标 dormant；人类书面宣布 greenfield 时启用。
### 2.1 R3

1. Spec+ADR 同批；未命中附录 B 写“无 ADR + 理由”。
2. Clarify（仅 R3 高风险必做；`clarify_decisions` 每条 question/decision/owner/status(open|closed)/approved_by/date，open 不得进契约 B；author 清、人类确认）→ 契约 B：AC、状态所有权、兼容/回滚、`clarify_decisions`；code-only 且不改这些不重复契约 B；否则必须。人类批准 Spec+ADR（一次，可含 Clarify）。
3. plan/tasks：plan 含 `outcome/done_when/scope/verification/deadline/blockers/follow_ups`；tasks 每条 AC→check/依赖/红 seam/负例/退出条件。R3 高风险必须有 tasks，R2 一页 plan 可无；plan/tasks 不是独立 B 门。高风险另写 `baseline_impact/stop_conditions/AC→check`。
4. 代码/测试/check refs；核心 seam 测试先写红再实现；高风险一行 evidence；代码 B 核对 outcome 是否在 diff；人类合入/Release，Release record 写 Spec/ADR。
### 2.2 轮次

- R0–R2 最多 1 B；R3 最多 2 B（契约/代码）；治理语义变更 1 B 做一致性、人类做取舍，无语义编辑走 R0。
- 2 次 FAIL 人类一次裁决；重开最多 1 次；不自动 reset。代码 B 首个 `design` blocker → 停代码：tasks/plan-only 可在同轮验证；改 ADR/AC/状态所有权 → 回契约 B + 人类批准（按 2-FAIL/重开）；拆 change 需非作者批准且不 reset。
- 审查开始后升级风险层 → 停审/重送/轮次重置；不得降级。
## 3. 任务书

```text
change_id: <编号>; 级别: 契约|实现|治理; Spec/ADR: <路径，治理写"无">
声称受影响的其他 Spec AC: <编号，没有写"无">; base: <sha>; head: <sha>; 阶段: Spec|代码; 风险层: R0|R1|R2|R3（作者声明；审查者可升级）
```
- 审查者先独立建模型/事实，再读作者材料；自述不是证据。
- 一次给全 blocker；只列问题；设计缺口回 Spec/ADR；复审只验失败项/diff/相邻状态。
## 4. AC/Release

- AC 列：`AC | 状态 | 检查类型 | 检查引用 | 审查者/日期`；状态：未验证/有引用/已验证/historical，审查者写；Release record 单独写。
- AC 不链接 evidence；check ref 指 test/contract/metric/oracle；无 ref 只能有引用/未验证；check ref 失效必须降级。
- Release record：release_id/批准人/日期/scope/AC 状态/KL；写 Spec/ADR。
- 运行状态只落 AC/Release/Gate/代码；Gate record：审查者写当前行、人类批准、作者不写；`ALLOW/BLOCK`；与 Release 分开。
## 5. 证据

- R0/R1 不执行/不声称测试；R2 一行命令/结果，行为变更至少一个异常/负例；R3 普通一行 E2E，高风险加一个负例/并发。
- 不建 evidence 文件/逐 AC 矩阵；B 能复跑就复跑，不能复跑写原因/未覆盖 + 人类书面豁免；Evidence 是证明不是契约，默认不提交，误提交同 change 删。
- 不得静默吞异常/用 fallback 掩盖缺陷；不得为完成砍复杂逻辑；不为小问题加第二套分支。
- 按风险层核验：R2 受影响测试+负例；R3 普通一行 E2E；R3 高风险 E2E+负例/并发/race。`make verify` ≠ 完整 CI（无 lint/集成）。
- R3 高风险（资金/库存/权限/跨服务状态机/迁移）：核心 seam 红测试先于实现；A 送 B 前做 A-Preflight（`docs/guides/author-verification.md` §4.1 第 14–16 项）并跑两次/负例/race；底稿 `.tmp`，不提交，不是 gate/PASS，不替代 B/不写 AC。
- R3 高风险：B 换不同模型（不可用=无第二模型可用；人类全量读关键 diff）+ 人类抽查关键 diff；review-task 输出记 `reviewer_model`（模型名或 `not_run`）/`human_spot_check`。
## 6. 提交边界

- 只提交：Spec/ADR/AC、接口/schema/migration、运行契约、Release record、代码/测试、Spec Kit 主体（`specs/<id>/spec.md/plan.md/tasks.md` 及辅助文件）。
- 不提交：evidence、review、active board、QC/MEMORY/threads、checklists/mode cards；放 `.tmp/review/<change_id>/` 或 PR/CI。
- 删除前把 release_id/批准/日期/scope/AC 状态/KL 写进 Spec/ADR；check ref 仍存在。
## 7. 工具

- Spec Kit 可选；G0/G1 short path；R3 新 feature 可用；不默认 full SDD；`analyze` 只作 lint。
- **Spec Kit short path（覆盖 skill 默认）**：R2 只写一页 plan、不生成 Phase 0/1 的 research/data-model/contracts/quickstart；R3 按需；行为变更必须有测试；`speckit-implement` 不顺手创建/扩展 ignore、整理目录或做无关重构。工具细节见 `docs/guides/spec-guide.md` §6。
- 一套 canonical：feature-level plan/tasks 在 `specs/<id>/`，change-level 在 `docs/implementation/<change_id>/`；同一层只放一处；`docs/development.md`：构建/测试/集成/Go 代理/cache；运行命令前读 §1。
## 8. 交付合同

- **WIP=1**：一个作者一个 active change；`next outcome`/`done_when` 由人类或人类书面指定的非作者 lead 确认（或 AC 客观决定）；只有 blocker 可插队，且写阻塞哪个 outcome。
- **只做 outcome/blocker**：follow-up（索引/格式/文档/边角测试/额外重构）记录但不做、不计进度；升 blocker 须人类/reviewer 书面；不得拆同一 outcome 规避上限，拆分需非作者批准。
- **审计/时间盒**：人类或书面指定的非作者 lead 在 1-turn checkpoint 看 diff 是否缩小 outcome 差距（代码/测试/接线），记 `.tmp/review/<change_id>/PROGRESS.md`（不提交）；记 time-to-first-code/time-to-outcome；连续 2 turn 只有边角 → 停；不采用作者自报。时间盒：R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；R2 连续 2 turn 无代码/测试 → 停；R3 超 3 turn 无 caller switch → 人类；任何 2 turn 只有边角 → 停；到上限/无人类裁决默认停/降级；>2 服务/3 AC 组需人类例外，否则拆。turn 只作上限，另看“到首个有效代码/测试的 turn”和“outcome 差距是否缩小”。
- **暗发布**：默认关、无用户路径、下一批切换允许；B 核验无用户路径；半接线线上可达不算完成。
- **2-FAIL**：人类一次裁决；无裁决默认停/缩范围；重开最多 1 次；不自动 reset。
