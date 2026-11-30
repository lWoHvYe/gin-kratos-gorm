# GOV-AB-SYNC-01 — 非规范同步清单（草案）

| 项 | 值 |
|---|---|
| change_id | GOV-AB-SYNC-01 |
| 级别 / 风险层 | 治理变更（非规范同步）/ R0 |
| 阶段 | Spec/清单（本文件只列改动；不改 live） |
| 依据 | GOV-AB-BALANCE-01 批准后的 C1–C4、C7、C8 文本 |
| 状态 | 草案；等治理包批准后执行；不改变规范语义 |

> 本清单只改 `docs/guides/**`、`docs/checklists/**`、`docs/guides/README.md`；**不碰 AGENTS §5、不碰证据路径政策、不碰宪法/AGENTS/review-task 正文**。发现规范冲突时停，回 GOV-AB-BALANCE-01，不在本 change 暗改。

## 1. 必改项（文件:行号 → 新文本）

### 1.1 `docs/guides/mode-prompts.md`

**L137** 原：`1. 只改失败项 + 必要相邻；一次修完；`
新：`1. 按 B 的关闭判据修，不扩范围；一次修完；`

**L138** 原：`2. 改状态/触发/后置/所有权 → 重跑模型表；`
新：`2. 改状态/触发/后置/所有权 → 重跑受影响模型表；`

**L139** 原：`3. 复跑失败项 + diff；R2/R3 加受影响相邻状态；`
新：`3. 复审范围按 review-task §6，且不低于宪法 9 下限；复跑失败项 + diff + 受影响状态及其相邻迁移/后置条件；`

**L3** 原：`> 配合 `docs/guides/modes.md`；非规范，冲突以宪法 v4.1.0 / AGENTS v4.2.0 / review-task v1.4.0 为准。`
新：`> 配合 docs/guides/modes.md；非规范，冲突以宪法 v5.0.0 / AGENTS v4.4.0 / review-task v1.6.0 为准。`

**L148** 原：`你是独立审查者，不是作者。按 .specify/memory/review-task.md v1.4.0 执行。`
新：`你是独立审查者，不是作者。按 .specify/memory/review-task.md v1.6.0 执行。`

**L157–158** 在 Reviewer 输出行后补：
`每条 blocker 附关闭判据；实质注记按类型标去向；缺三节/未绑定 HEAD 退回；不替作者补写；复审范围按 review-task §6（不低于宪法 9）。`

### 1.2 `docs/guides/modes.md`

**L42（G1）** 原：`- [ ] 触及规范语义 → 停，升级 R3。`
新：`- [ ] 规范措辞 → R2；行为/AC/状态/契约变更 → R3。`

**L130（Reference）** 原：`- Stop：diff 触及规范语义 → 升级 R3。`
新：`- Stop：规范措辞 → R2；行为/AC/状态/契约变更 → R3。`

**L3** 原：`> 配合 `AGENTS.md` v4.2.0 §2.5 使用；非规范操作指南，冲突以宪法/AGENTS/review-task 为准。`
新：`> 配合 AGENTS.md v4.4.0 §2.5 使用；非规范操作指南，冲突以宪法 v5.0.0 / AGENTS v4.4.0 / review-task v1.6.0 为准。`

**L195** 原：`- R3 治理夹带业务变更 → 违反一个 change 一个问题；`
新：`- R3 治理夹带业务变更 → 违反一个 change 一个交付目标或根因；`

### 1.3 `docs/guides/README.md`

**L15** 原：`| `review-protocol.md` | 调整 review 经济性 / 做 pilot 时；不用于单次变更裁决 |`
新：`| `review-protocol.md` | 已归档到 `docs/archive/2026-11-30-governance/`；不再作为当前协议 |`

同时确认 `docs/guides/README.md` 不再有指向该文件的“当前入口”。

### 1.4 `docs/guides/ledger.md`

- **不改结论枚举，不新增字段/列**。`退回（流程违规）` 只写在现有 `待办` 行内（例如 `待办: 退回（流程违规）: 缺三节; return_count: 1`），不新增 `结论:` 枚举。
- known limitation 继续用现有“已知限制（owner/expiry）”行，不新增 `known_limitation_accepted` 字段。
- 不改 `ledger.md:30` 的“只有硬化升级为硬门禁才新增字段/列”。
- 不加 `review_started_at/finished_at`。

### 1.5 `docs/guides/metrics.md`

- 加“退回口径”：退回数 / R2/R3 change；退回不计轮、不计返工率。
- 加“注记去向计数”：按缺陷类/观测类的去向统计；无去向注记单列。
- 加“两阶段 baseline”：前 2 个 R2/R3 change 只记录，之后 3 个评估；baseline 未建立前仅误报率/按 blocker 轮次 advisory，#3/#4 安全条件从第一天起硬。
- 明确不采用：`A 可自查比例`、`审查时长`（沿用现行“不测日历时间”）。
- 不把 lead time 重新引入。

### 1.6 `docs/guides/evidence.md`

- **不改**。保留 live 三条路径：AC 验收 `specs/<id>/evidence/<change_id>/`；在途 `docs/implementation/**`；治理 `docs/collab/qc-reports/`。不把“在途/实现/治理”统一到一条，不删除 `docs/collab`。

### 1.7 `docs/checklists/README.md`

**L18** 是指针（审查 -> AGENTS §3）；**L24** 是权威顺序（宪法 > AGENTS > 本目录），不是指针。只核对 L18 是否仍指向当前 AGENTS §3 任务书；L24 不改。当前没有“一个 change 一个问题”的直接命中，不硬改。

### 1.8 `docs/guides/review-protocol.md`

- 先 `mkdir -p docs/archive/2026-11-30-governance`，再移到 `docs/archive/2026-11-30-governance/review-protocol.md`。
- 不改内容；归档后不作为当前协议。

## 2. 必查关键词

`只报题`、`失败项`、`hardening`、`硬化`、`SCOPED-PASS`、`一个问题`、`批后`、`evidence 路径`、`写死的版本号`、`review-protocol`、`审查时长`、`A 可自查`。

命中处对照 GOV-AB-BALANCE-01 的已批准文本判断；不确定时停，回治理包，不自行加规则。

## 3. 完成标准

- 实施 agent 交“文件:行号 → 改动”对照清单。
- 审查者抽查，不逐行全审。
- `git diff --check` 通过；没有规范文件被改。
- 所有改动可回滚：每个文件独立 hunk，归档移动可用 `mv` 反向恢复。

## 4. 不做什么

- 不把证据路径统一成一条。
- 不把 `review-protocol` 的旧规则并入 review-task。
- 不新增角色/批准点/状态文件。
- 不在本 change 里改 C1–C4/C7/C8 的规范文本。
