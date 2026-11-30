# REVIEW-RESET — GOV-AB-BALANCE-01 / LINT-BASELINE-01 / GOV-AB-SYNC-01

> Reset 审查（只写本文件，未覆盖 `REVIEW.md` / `REVIEW-ROUND2.md`）。依据：新 `MANIFEST.sha256`（14/14）、live 规范、精确 diff、worktree 草案、`HUMAN-DECISION.md §4`。作者自述只作待核实声明。
>
> 共同事实：base `f91d6666e8a1e8fae18838e689dca2e116af27f8`；head WORKTREE；`shasum -a 256 -c MANIFEST.sha256` **14/14 OK**；live `.specify/memory`、`AGENTS.md`、`docs/guides`、`docs/checklists`、`docs/review-tracking.md` 无改动。行数：live 宪法 99、AGENTS 116、review-task 101；draft v5.0.0 99、v4.4.0 125、v1.6.0 101；预算 100/125/105。**未合入、未 Release。**

## A. GOV-AB-BALANCE-01（治理，R3，reset 1/2）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-BALANCE-01 |
| 级别 | 治理变更 |
| 阶段 | Spec |
| 风险层 | R3 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（reset manifest） |
| 审查者 | `reviewer-gov-balance-01`（独立；未参与写作） |
| 裁决 | **PASS（reset 1/2；10/10 关闭；无 blocker）** |
| 轮次 | reset 1/2 |
| 未覆盖 | 人类对最终 v5.0.0/v4.4.0/v1.6.0 的批准；落地前台账（baseline/口径/owner/停止/回滚）；C7 MAJOR 的人类版本批准；C6 执行；C5 已转 B 的独立审查；未审代码/CI；未按 mode/gate 判 PASS |
| release_status | NOT RELEASE |
| AC 位移 | **无（治理变更）** |

### A.1 A-B4 关闭核对

- `proposal.md:111` 已改为“由人类决定扩范围/回 Spec/ADR；实际缺陷不得转 known limitation；根因在范围内的，才计同一问题 FAIL”——不再有“接受 known limitation”选项。
- 规范文本 `draft/review-task.v1.6.0.md:70` 仍为“由人类决定扩范围/回 Spec/ADR；实际缺陷不得转 known limitation”，未回退。
- `grep -rn '接受 known limitation'` 在作者 artifact（proposal/draft/C6/MODEL/SELF-CHECK/README/HUMAN-DECISION）中无命中；只有 review 报告（`REVIEW*.md`）把它作为历史问题引用，不是 package 的声明。
- `proposal.md:177` 已改为“`evidence.md`：不改；保留 live 三条路径”；`:182` 已改为“`ledger.md`：不改结论枚举；`退回（流程违规）` 只写现有 `待办` 行”；与 `C6-SYNC.md:71-73` / `:56-61` 一致。
- **结论：A-B4 关闭；package 内无相反表述。**

### A.2 A-B1…A-B10

- A-B1/A-B2/A-B3/A-B5/A-B6/A-B7/A-B8/A-B9/A-B10 在 `REVIEW-ROUND2.md` 的关闭结论未被本轮修改触反；A-B4 本轮关闭。**10/10 关闭，无新回归。**
- 关键位置复核：`draft/review-task.v1.6.0.md:39`（C4 定义）、`:69-70`（失败项/同根因/C2 条件）、`:85`（blocker 边界）、`:96`（四去向唯一答案）；`draft/constitution.v5.0.0.md:23/:25/:99`；`draft/AGENTS.v4.4.0.md:73-80/:108`；`proposal.md:9/:25/:111/:148/:177/:182/:202/:213-243/:288-295/:299`；`HUMAN-DECISION.md §4`。

### A.3 非阻断注记（不改变 PASS）

1. **A-B6 配置边界**：`draft/review-task.v1.6.0.md:37` 的 R3 下限“配置被本 change 改动即 R3”与 `:39` 的 C4 定义“配置项只有在改变高危路径行为时才算‘触及’”按字面可能被混读；当前 `:39` 明确是 C4 定义，C4 与 R3 分层是两个判定，非 blocker。建议以后在 C4 段明写“此定义只用于 C4 影响范围，不改变 §3 R3 下限”。
2. **A-B9 锚点的“代码阶段”限定**：`draft/AGENTS.v4.4.0.md:77`“证据绑定已提交 HEAD”与 live 宪法 11“Spec 阶段不要求已提交 HEAD”按全阶段读有歧义；锚点是“永不放宽”方向表，本轮 Spec 审查不据此判证据。非 blocker。
3. **A-B8 落地前置**：`HUMAN-DECISION.md §4.4` 明确最终批准、落地前 baseline 台账、C7 MAJOR 版本批准、C6 执行仍在 PASS 后；`BASELINE.md` 的 34/28 只作方向。PASS 不等于这些条件已完成。
4. **A-B10 合并送审/落地**：`HUMAN-DECISION.md §4.4` 仍只请求审查；合并送审成立，落地授权缺口仍在（见 A.4）。

### A.4 合并送审与落地授权

- **合并送审：成立。** `HUMAN-DECISION.md:7-8` 的作者记录的人类引语“一起送审，没必要分批” + `§4.4`“本次仍只请求审查”。
- **落地授权：仍有缺口（post-PASS，不是本轮 Spec blocker）**：① 人类对最终 v5.0.0/v4.4.0/v1.6.0 的批准；② 落地前台账（目标/指标 baseline/口径/owner/停止/回滚）；③ C7 MAJOR 的版本/批准绑定；④ C6 执行；⑤ C5 已转 B 的独立审查（本轮不把 C5 混入 A）。以上必须在 PASS 后另行记录；`release_status: NOT RELEASE`。

### A.5 AC 位移与 review_scope

- **AC 位移：无（治理变更）。**
- **review_scope（A）**：live 宪法/AGENTS/review-task；draft 三件全文；proposal/MODEL/BASELINE/HUMAN-DECISION/SELF-CHECK/DIFF；C5-LINT-PLAN/C6-SYNC 仅作依赖参考；`docs/guides/{metrics,ledger,evidence,modes,mode-prompts,README}.md`；`docs/checklists/README.md`；`docs/review-tracking.md` 顶部与解析；manifest/line counts/live status。未审：代码/CI、C6 执行、人类批准真实性、213 条历史台账逐条语义、mode/gate。
- 不按 mode/gate 判 PASS；未合入、未 Release。

## B. LINT-BASELINE-01（实现，R2，round 2）

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 | 实现变更 |
| 阶段 | Spec（plan，无代码） |
| 风险层 | R2 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（`C5-LINT-PLAN.md`；reset manifest） |
| 审查者 | `reviewer-gov-balance-01` |
| 裁决 | **SCOPED-PASS（B-B1/B-B3/B-B4 关闭；B-B2 有 1 个基线文件路径残留）** |
| 轮次 | 2/2（R2） |
| 未覆盖 | 实际 lint/CI 未运行；`.golangci-baseline.txt` 未实际生成/提交；`github.event.before` 零 SHA 未实测；未安装 golangci-lint；未改代码/CI |
| release_status | NOT RELEASE |
| AC 位移 | **无（无 Spec/AC；plan）** |

### B.1 B-B1…B-B4 核对

| 项 | 状态 | 证据/问题 |
|---|---|---|
| B-B1 人类工具决定准入 | **关闭** | `HUMAN-DECISION.md §4.2` 明确“现在批准为工具变更（按 C5-LINT-PLAN）”；`C5-LINT-PLAN.md:8` 依据 live AGENTS v4.2.0 §2.2、live 宪法 v4.1.0 附录 C5、`HUMAN-DECISION §4`；`:13-15` 记录批准范围与不依赖 draft A。**注**：`:14` 把该批准称为“AGENTS 2.2 的书面工具变更决定”不准确——AGENTS 2.2 本身没有工具变更路由；实际 authority 是人类书面工具决定。 |
| B-B2 基线/新命中可复跑 | **部分关闭（SCOPED-PASS 残留）** | 版本 v2.15.0（`:29`）、v2 config（`:36-51`）、基线按 linter 标签计数（`:74-82`）、`BASE_SHA` PR/push fallback（`:85-89`）均已具体；但 `§4:71` 要求提交的 `.golangci-baseline.txt` 未被 `:75`/`:80` 的命令生成（命令写 `/tmp/lint-baseline.txt` 与 `/tmp/lint-baseline-counts.txt`），`§5:94` 也只列 `/tmp` 产物；这是基线文件路径的实证缺口。另：`github.event.before` 在新分支可为全零 SHA，`:89` 的“为空失败”不覆盖全零。 |
| B-B3 未决收口 | **关闭** | `C5-LINT-PLAN.md:106-115` 六项均写成“决定”；`:117` 明确 `errcheck` 首轮命中是实施数据，不是未决决策。`make verify` 不含 lint（`:62`）、CI base（`:89`）已定。 |
| B-B4 不再依赖 draft A | **关闭** | `C5-LINT-PLAN.md:8` 的依据全部为 live 文本 + `HUMAN-DECISION §4`；`:14` 明写“不依赖未批准的 draft A”。 |

### B.2 B-B2 残留与非阻断注记

1. **`.golangci-baseline.txt` 路径**：`C5-LINT-PLAN.md:71` 说“必须提交”，但 `:75` 写 `/tmp/lint-baseline.txt`，`:80` 写 `/tmp/lint-baseline-counts.txt`；没有命令生成 `.golangci-baseline.txt`。按当前计划实施，基线文件不会被提交，`§5` 的证据清单也不会包含它。这是 B-B2 的残余（不是新设计；补一条复制/重定向或改路径即可）。
2. **零 SHA**：`:89` 的 `github.event.before` 在新分支/首推可能为全零，字符串非空，`BASE` 判断不会失败；`--new-from-rev` 会报错。计划需在实施时处理（例如显式拒绝全零），否则 CI 首推可能失败。
3. **linter 标签解析**：`:80` 的 `grep -oE '\([a-z0-9]+\)$'` 依赖默认文本输出末列 `(linter)`；计划未固定 `--out-format`。当前三个 linter 名字为小写字母，可工作；若未来换输出格式会失效。非 blocker。
4. **AGENTS 2.2 措辞**：`C5-LINT-PLAN.md:14` 的“AGENTS 2.2 的书面工具变更决定”应改为“人类书面工具决定 + AGENTS 2.2 的实现变更路由”；不影响本轮准入（人类决定是更高 authority），但不要让后来者以为 2.2 本身含工具变更路由。

### B.3 AC 位移与 review_scope

- **AC 位移：无（无 Spec/AC；plan）。**
- **review_scope（B）**：`C5-LINT-PLAN.md` 全文；`HUMAN-DECISION.md §4`；`proposal.md` C5 节（`:154-161`）；live `Makefile`（`verify:159` 无 lint）、`.github/workflows/go.yml`（无 lint step）、`.golangci*` 是否存在、`which golangci-lint`；A 的 draft 仅作冲突参考。未审：实际 lint/CI 运行、`.golangci-baseline.txt` 生成、零 SHA CI 实测、代码/CI 改动（无）。不按 mode/gate 判 PASS。

## C. GOV-AB-SYNC-01（R0，1/1 已用；4/4 关闭，不请求新轮次）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-SYNC-01 |
| 级别 | 治理变更（非规范同步） |
| 阶段 | Spec |
| 风险层 | R0 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（`C6-SYNC.md`；reset manifest） |
| 审查者 | `reviewer-gov-balance-01` |
| 裁决 | **4/4 closed（关闭核对；不请求新 R0 轮次）** |
| 轮次 | 1/1（已用） |
| 未覆盖 | 未执行归档移动；未逐行审全部 guides；proposal/C6 的 C6 背景已核对但未执行；未实测 `mv` |
| release_status | NOT RELEASE |
| AC 位移 | 无（非规范同步） |

| 项 | 状态 | 核对证据 |
|---|---|---|
| C-B1 暗改 evidence 路径 | **关闭** | `C6-SYNC.md:71-73` 为“不改 evidence.md”，保留 live 三条路径（specs / docs/implementation / docs/collab）；`proposal.md:177` 已同步“不改；保留 live 三条路径”；`C6-SYNC.md:11` 与正文一致。 |
| C-B2 版本引用过期 | **关闭** | `C6-SYNC.md:26-30` 增加 `mode-prompts.md:3`、`:148`（v1.6.0）；`:43-44` 增加 `modes.md:3`（AGENTS v4.4.0、宪法 v5.0.0、review-task v1.6.0）。 |
| C-B3 新增 ledger 结论/字段 | **关闭** | `C6-SYNC.md:56-61` 不改结论枚举、不新增字段/列；`退回` 只写现有 `待办` 行（`:58`）；known limitation 用现有“已知限制”行（`:59`）；`ledger.md:30` 不改（`:60`）；`proposal.md:182` 已同步“不改结论枚举”。 |
| C-B4 “无条件”比 A 更严 | **关闭** | `C6-SYNC.md:21` L138 为“重跑受影响模型表”；`:24` L139 为“复跑失败项 + diff + 受影响状态及其相邻迁移/后置条件”，与 A `review-task:69-70` 一致。 |

**C 建议（不请求新 R0）**：
1. `C6-SYNC.md:81` 已加 `mkdir -p docs/archive/2026-11-30-governance`，之前的归档目录缺口关闭。
2. `C6-SYNC.md:86` 的 `只报题` 等词在 live guides 无命中；清单仍把它列为“必查关键词”而无动作，建议在实施记录标注“无命中/不适用”（非 blocker）。
3. `proposal.md:177/:182` 已同步；C6 的 C6 背景（`:175` 等）与 C6 §1.4/§1.6 一致；未发现相反表述。

## 三行总结

1. **A = PASS（reset 1/2）**：A-B4 已关闭（`proposal.md:111` 已删“接受 known limitation”；规范 `review-task:70` 不变；package 无相反表述）；10/10 关闭。剩余只是落地授权/最终批准/baseline 台账/C7 版本批准/C6 执行等 post-PASS 条件，`release_status: NOT RELEASE`。
2. **B = SCOPED-PASS（R2 2/2）**：B-B1 人类工具决定满足准入；B-B3/B-B4 关闭；B-B2 的基线命令已可复跑，但 `.golangci-baseline.txt` 仍未被命令生成（`C5-LINT-PLAN.md:71` vs `:75/:80`），`github.event.before` 全零也是残留；补这两处后再实施。
3. **C = 4/4 关闭（不请求新 R0）**：`proposal.md:177/:182` 已同步，C6 4/4 关闭，`C6-SYNC.md:81` 已加 `mkdir -p`；仅 `只报题` 关键词无命中的记录建议，无相反表述。
