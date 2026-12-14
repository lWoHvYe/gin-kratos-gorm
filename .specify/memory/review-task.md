# 审查任务书（review-task）v3.5.5

> 2026-12-15 v3.5.5（PATCH：GOV-HEALTH-04 治理 ADR/Release 前移检查；R3 B 输入更新）。人类 2026-12-15 指示；低于宪法 v7.2.0 与 AGENTS v6.9.0。
## 0. 任务书与输入

- 任务书格式见 `AGENTS.md` §3。
- B 输入包（A 提供；B 可自行读取原始文件）：change_id/risk、outcome/done_when、Spec/ADR 及版本、`clarify_decisions`、受影响 AC/INV、base/head、diff、checks（命令/退出码/范围）、uncovered、human_decisions。A 的推理链、聊天记录、自评不入包。
- R3 高风险另读 `docs/guides/r3-flow.md`、`docs/guides/preflight-r3-high-risk.md`（规范性）。
## 1. 独立性

- 不审自己；不改代码/正文；不给补丁；不替作者设计。
- 先独立建模型/事实，再读作者材料；自述不是证据。
## 2. 风险

| 层 | 范围 | B |
|---|---|---|
| R0 | 文档/索引/非规范文本 | 0 |
| R1 | 非行为引用/版本 | 1 |
| R2 | 已批 Spec 的实现/测试 | 1 |
| R3 | 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限/安全 | 2（契约/代码） |

- Spec/ADR 不得 R0；代码/迁移/脚本不得 R0/R1；R2 发现契约变更 → R3；风险层锁定，升级 → 停审/重送。
- 治理语义变更：1 B 做一致性、人类做取舍；无语义编辑走 R0（不送 B）。
- R3 code-only 且未改 AC/状态所有权/兼容/回滚 → 只代码 B；改任一 → 契约 B + 代码 B。
### 2.1 Greenfield

- G0：仅非生产、1–2 周、1 页 pitch + ADR-lite + demo；1 B；不建正式 AC/ledger。
- G1：补 Spec/AC/ADR + 高风险证据；契约 B + 代码 B。
- G2：R0–R3。资金/库存/权限/跨服务/迁移/真实用户不得 G0。
- G0-G2 在非 greenfield 期间标 dormant；人类书面宣布 greenfield 时启用。
## 3. 审查

- **顺序**：1 Outcome（先自建状态模型，diff 是否完成调用方可见结果）→ 2 Contract（Spec/ADR/AC/INV）→ 3 Implementation（逻辑/状态迁移/遗漏）→ 4 Verification（测试是否证明行为；命令/退出码/未覆盖）→ 5 Boundary（越界/半接线/静默降级/遗留）。先写自己的判断，再看 A 的 checks 摘要。
- B 时间优先用于语义/状态所有权/边界/测试假绿/兼容/回滚；仍至少复跑一个关键 outcome/AC 检查，不重复 A 已提供且风险相称的全部命令。
- 契约 B（R3）：Spec/ADR 的 AC、状态所有权、兼容/回滚、未决；**R3 高风险另查 `clarify_decisions` 无 open 且人类确认、`baseline_impact/stop_conditions/AC→check`**；普通 R3 沿用既有未决检查、不要求该记录；Spec/ADR 的 outcome 是否调用方/AC 可见且由**非作者**确认；Gate 使用处查 writer/ALLOW/BLOCK。
- 代码 B：代码/测试/check refs 与 Spec/ADR 一致；AC→task→check 映射完整；AC 状态由审查者写；首轮在本次 diff/受影响 AC 范围内，同一失败类的所有实例一次列全（如多个 early-return/多角色），只报单点视为漏审。
- **outcome**：diff 是否含 outcome 代码/测试/接线；只有 docs/index/format/边角测试 → `FAIL: OUTCOME_MISSING`。
- R3：真实 seam E2E/受影响测试；高风险运行两次（定义见 `docs/guides/r3-flow.md`）+负例/并发/race；unit/precheck-only 不能单独作为 outcome 证据（人类 waiver 除外）；不建 evidence/逐 AC 矩阵；能复跑就复跑。
- R2：check refs + 能复跑；行为变更至少一个异常/负例。
- R0/R1：不要求执行证据；不声称测试通过。
- 暗发布：默认关、无用户路径、下一批切换可 PASS；半接线线上可达 FAIL。
- R3 高风险：B 换不同模型（不可用=无第二模型可用；人类全量读关键 diff）+ 人类抽查关键 diff；输出记 `reviewer_model`（模型名或 `not_run`）/`human_spot_check`。
## 4. 失败

- 1 B=初次+一次修复验证；R0–R2 最多 1 次；R3 最多 2 次（契约/代码）。
- 2 次 FAIL 人类一次裁决：继续/缩范围/放弃/重开；无裁决默认停/缩范围；重开最多 1 次；不自动 reset。
- blocker 标 `fact|design|implementation`； design→Spec/ADR/人类，implementation→代码，fact→当前 change；代码 B 首个 design FAIL → 冻结代码：tasks/plan-only 同轮；ADR/AC 回契约 B+人类；拆 change 需非作者批准；不得逐条补丁；复审只验失败项/diff/相邻状态。
- 诊断字段（可选，不改变裁决）：`author_preventable: yes|no|uncertain` + `prevention_mechanism: command|test_design|contract_trace|diff_review|cold_read|unknown`。`yes` 必须指出 A 漏掉的检查/AC/命令；`no` 为依赖 B 独立视角/新设计判断；`uncertain` 为证据不足/契约歧义，默认不猜。该字段只用于根因分析，不改变 blocker 是否成立、轮次、AC 状态或 Release。
## 5. AC/Release

- AC 状态/检查引用按宪法/AGENTS；只有审查者写；无 check ref 不能“已验证”；check ref 失效降级。
- Release 只能人类；Release record 写 Spec/ADR；不在 ledger 保存历史。
- 治理语义变更：合入前检查 ADR/Release record 已存在；不接受事后补记（历史遗留另用 addendum）。
## 6. 输出

```text
change_id/级别/阶段/风险层/base/head/审查者
裁决: PASS|SCOPED-PASS|FAIL; 轮次: n/上限
review_scope: ...
outcome: done|partial|not_started
blocker: B1 ...（文件:行号 + 关闭判据 + must-fix-now|follow-up + author_preventable/prevention_mechanism（可选））
非阻断: N1 ...; AC 位移: ...; 未覆盖: ...
reviewer_model/human_spot_check: ...
```
## 7. 禁止
- 格式/版本/工作树/建议当阻断；给补丁/替作者设计；作者声明范围当边界；逐轮加严；边角测试冒充 outcome；扩大范围须写“为何阻塞本 outcome”，否则进 follow-up；新标准须人类批准。
