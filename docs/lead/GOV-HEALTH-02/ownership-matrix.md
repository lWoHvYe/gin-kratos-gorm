# GOV-HEALTH-02 ownership matrix

> 2026-12-14；基线 `main` `70d5f5b`。只读盘点，不移动/拆分文件。
> 行数 = 非空行。类：A 常驻、B 角色/阶段规范、C 任务参考、D 休眠、O 操作（按节读）。

## 1. 当前预算 vs 有效治理阅读量

| 口径 | 行数 | 说明 |
|---|---:|---|
| 当前 checker 预算 | 宪法 50 + AGENTS 64 + review-task 58 = 172 | 只算 3 个文件 |
| A 常驻 | 宪法 50 + AGENTS 64 = 114 | 每轮必读 |
| R3 作者（所有引用 guide 都算） | 114 + change-flow 34 + delivery-contract 13 + spec-guide 32 + author-verification 135 + ai-handoff 84 = 412 | 不含 review-task/README |
| R3 审查者（再加 review-task） | 412 + 58 = 470 | |
| 若把 dorm/任务 guide 全算 | 412 + greenfield 34 + spec-backfill 125 + spec-kit-upgrade 102 = 673 | 不应作为必读 |
| 操作类整文件（仅量级） | development 181 + ops 1225 + contracts 268 + UAT 209 + dtm 55 = 1938 | AGENTS 按节引用；不是治理规则 |

**结论**：当前“预算达标”只证明 3 个文件短；R3 实际引用 412 行。拆分/分类比继续压 AGENTS 更能解释成本。

## 2. 文件矩阵

| 文件 | 非空 | 类 | 触发/读者 | 必要性 | 动作/目标 |
|---|---:|---|---|---|---|
| `.specify/memory/constitution.md` | 50 | A | 全角色 | 必须 | keep；≤75（本仓） |
| `AGENTS.md` | 64 | A | 全角色 | 必须 | keep；≤70；只留路由/硬约束 |
| `.specify/memory/review-task.md` | 58 | B | B | 必须 | keep；≤65；任务书格式移出（见下） |
| `docs/guides/change-flow.md` | 34 | B | R3 作者/B | 必须 | 已拆 `r3-flow.md`；GOV-HEALTH-04 将 `r3-high-risk` 并入 `r3-flow` |
| `docs/guides/delivery-contract.md` | 13 | B | R3/交付 | 必须 | **不拆**；13 行 |
| `docs/guides/spec-guide.md` | 32 | B/C | Spec/plan/tasks | 必要（写作指导） | **拆** `spec-short-path.md`（规范）+ `spec-writing.md`（非规范）；合计 ≤35 |
| `docs/guides/author-verification.md` | 135 | C（最小版 B） | R3 高风险 A | 最小版必要；全文可选 | **拆** `preflight-r3-high-risk.md`（≤20，规范）+ 全文 135 可选 |
| `docs/guides/ai-coding-handoff.md` | 84 | C | A/B 交接 | 大部分重复 | **合并/裁剪**：B 包/角色/风险交给 AGENTS/review-task；≤30 或归档 |
| `docs/guides/greenfield.md` | 34 | D | 仅 greenfield | dormant | dormant/归档；人类书面宣布时启用 |
| `docs/guides/spec-backfill.md` | 125 | C | brownfield 回填 | 任务触发 | keep；不入治理预算 |
| `docs/guides/spec-kit-upgrade.md` | 102 | C | 工具升级 | 任务触发 | keep；不入治理预算 |
| `docs/guides/README.md` | 16 | — | 索引 | 导航 | keep；不是规则；不要算治理规则 |
| `docs/development.md` | 181 | O | build/test | 任务触发 | 按 §1/§9 节读；C 测量 |
| `docs/ops.md` | 1225 | O | build/deploy | 任务触发 | 按节读；C 测量 |
| `docs/contracts.md` | 268 | O | 接口/契约 | 任务触发 | 按节读；C 测量 |
| `docs/runbooks/uat-environment.md` | 209 | O | UAT | 任务触发 | 按节读；C 测量 |
| `docs/dtm.md` | 55 | O | DTM | 任务触发 | 按节读；C 测量 |
| `deploy/k8s/install/debian-k3s.md` | 178 | O | k3s §6/§7 | 任务触发 | 按节读；C 测量 |
| `.specify/templates/spec-template.md` | 102 | C | 写 Spec | 模板 | Clarify 段已补；模板不计治理规则 |

## 3. 必要性判定

- **必须且只应有一处**：宪法（原则）、AGENTS（路由/硬约束）、review-task（B 程序）、change-flow 拆分后的 R3 流程、delivery-contract（交付合同）、R3 高风险最小 preflight、spec short path。
- **合并/降级**：`ai-coding-handoff` 的 B 输入包已被 review-task §0 拥有；角色/风险表已被 AGENTS 拥有；只留 A-B 实操或归档。`greenfield` 休眠。完整 `author-verification` 是可选方法，不是每个 R3 高风险必读。
- **保留但计入 C**：spec-backfill、spec-kit-upgrade、development、ops、contracts、UAT、dtm。
- **规则零例外**：拆出最小版后必须仍由 AGENTS 指向；不能把“必须做 A-Preflight”只留在非规范全文。

## 4. 需同批收口的相邻项（历史清单；2026-12-14 已收口）

**状态**：以下 7 项均已收口：任务书回 AGENTS §3；高风险/两次定义在 r3-high-risk；Clarify 模板已加；plan/tasks 路径见 AGENTS §7/spec-guide §3（宪法 v7.2.0 §13 只定提交边界）；GOV-SDD 见 ADR-0038；skill policy 见 ADR-0037（accepted）。剩余 C/S/anchors 见 §7。

| 项 | 当前问题 | 建议 |
|---|---|---|
| 任务书 | AGENTS §3 → review-task §0；作者需要 reviewer 文档 | 移回 AGENTS §3 或 author-facing 短文档；review-task 只留 B 输入 |
| 高风险定义 | 只在 AGENTS §5 括号里出现 | 在 AGENTS/change-flow 定义一次，Clarify/A-Preflight/B 引用 |
| “两次” | AGENTS/review-task 要求但无定义 | 在 change-flow/author-verification 写清：同一 seam、同一环境、连续两次运行？还是两个环境？ |
| Clarify 模板 | `clarify_decisions` 无 Spec 段 | spec-template/ADR template 增加 Clarify/decisions 字段 |
| plan/tasks 路径 | AGENTS §7/spec-guide 指 `docs/implementation`，AGENTS §6/HISTORICAL 不允许新写/提交 | 定一个 canonical 路径 + 提交策略；路径在 AGENTS §7/spec-guide §3，宪法 §13 只定提交边界 |
| GOV-SDD ADR/Release | 仅 proposal + `.tmp` B 报告；ADR-0031 scope 过时 | 补 ADR-0036/Release record；或明确合并到 GOV-HEALTH-02 |
| Skill | 12 个 speckit skill | ADR-0037 accepted；Superpowers 不整包；grill-me 仅候选，试点未批 |

## 5. 监控目标（G-4 已接受；超限告警）

| 角色/阶段 | 必须读 | 目标 |
|---|---|---:|
| 全角色 | A（宪法+AGENTS） | ≤130（GOV-HEALTH-05 当前 119） |
| B | A + review-task + R3 flow pack + preflight（R3 高风险） | ≤250 |
| R3 作者（必读） | A + flow pack ≤40 + preflight ≤20 + spec short path ≤10 | ≤200 |
| R3 作者（含可选全文） | 上述 + spec-writing/author-verification 全文/ai-handoff | 单独测量，不冒充必读 |
| 操作任务 | development/ops/UAT/contracts/dtm 节选 | 单独测量，按节 pin |

> 目标不是“再砍 10 行”，而是让 **必读/可选/操作/休眠** 四类各自可见；引用的规范行必须进预算，引用的任务行必须进 C 测量。


## 6. 实施后计数（`gov-health-02`；B PASS；preflight 行数含 GOV-HEALTH-03）

| 文件 | 非空 | 类/说明 |
|---|---:|---|
| AGENTS | 68 | A（任务书回到 §3；预算 70） |
| constitution | 50 | A |
| review-task | 55 | B（任务书格式移出；B 输入包保留） |
| r3-flow | 7 | B（规范性） |
| r3-high-risk | 9 | B（规范性；含高风险/两次定义） |
| delivery-contract | 13 | B（规范性；未拆） |
| preflight-r3-high-risk | 9 | B（规范性最小版；含 N/A） |
| spec-short-path | 5 | B（规范性） |
| spec-guide | 30 | C（非规范写法） |
| author-verification | 136 | C（完整方法，可选） |
| ai-coding-handoff | 12 | C（裁剪后） |
| greenfield | 35 | D（dormant） |
| spec-backfill / spec-kit-upgrade | 125 / 102 | C（任务触发） |
| guides README | 20 | 索引 |
| change-flow | 3 | redirect（不作为活跃预算） |

**实施后**：A=118（≤130）；当前 R3 作者必读=161（≤200）；R3 B=212（≤250）；R3 作者含完整 author-verification/ai-handoff 的可选阅读=339（旧基线 412，减少 73）。

## 7. 收口后（GOV-HEALTH-03，2026-12-14；GOV-HEALTH-04 2026-12-15）

- `make context-report`：C 类整文件 12 个 / 2626 行（任务触发、按节读，**不是硬预算**）；S 类 skill catalog：12 skills / body 2341 / descriptions 12（present=12）；k3s 178 行已入表。
- checker：11 fixtures（补 missing-file）；A/R3 作者/R3 B 监控目标不变，当前 162/213；超限只告警，不阻断。
- 已知限制（已决策）：锚点、SPEC-0016 `planned ref`、mode-card/copy 路径不自动校验；由 B/人类人工核对。
- GOV-HEALTH-04：`r3-high-risk.md` 已并入 `r3-flow.md`；context 角色预算为告警；ADR/Release 合入前见 ADR-0039。
- 无新 skill；grill-me 试点未批准；Superpowers 不引入。
