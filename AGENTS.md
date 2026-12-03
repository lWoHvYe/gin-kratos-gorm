# AGENTS.md v5.1.0

> 2026-12-03 v5.1.0（MINOR：保留 v5 全部章节，追加 §10 作者门/决策权/交付/校准；不删除现行规则）。人类 2026-12-03 批准（GOV-V7-01）。只写操作细节，冲突以宪法 v6.1.0 为准。

## 0. 读取层级

- **每次变更必读**：本文件、宪法、目标 Spec/ADR。
- **运行命令/写证据前**：读 `docs/development.md` §1（Go 代理/cache/工具）。
- **审查者**：另读 `review-task.md`；不默认加载整个 `docs/`。
- **预算**：常驻=宪法+本文件；review-task 仅审查者；guides 按需；宪法 ≤105、AGENTS ≤125、review-task ≤100 行。

## 1. 角色

| 角色 | 做 | 不做 |
|---|---|---|
| 作者 | 写 Spec/ADR/plan/tasks/代码/测试/check refs；交人类决定 | 审自己；改裁决；Release |
| 审查者 | 独立审 Spec/ADR/代码/测试；写 AC 状态/裁决 | 改代码；改 Spec/ADR 正文；给补丁 |
| 人类 | 批准 Spec+ADR、合入、Release；裁决/豁免 | 逐条核对文字 |

- 只有这三个角色；不复活 PO/Architect/QC/Lead/线程。
- R0–R3 是审查强度；G0–G2 是 Greenfield 阶段；都不是角色/状态。

## 2. 流程

| 变更 | 流程 | B 次数 |
|---|---|---|
| R0 文档/索引/台账/非规范文本 | 直接改；一次 B | 1 |
| R1 非行为性引用/版本/链接 | diff + 核对表；一次 B | 1 |
| R2 已有批准 Spec 覆盖的实现变更 | 读 Spec；plan 可选；代码/测试/check refs；一次 B | 1 |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR -> 契约 B -> 人类批 -> plan/tasks -> 代码/check refs -> 代码 B -> Release | 2 |
| G0 Greenfield 原型 | 1–2 周 timebox；仅非生产；1 页 Spec/pitch + ADR-lite + plan/tasks 可选 + demo + 一次 B + 人类 go/no-go | 1 |
| G1 首个生产 feature | 补 Spec/AC/ADR；高风险 evidence；契约 B + 代码 B；Release record | 2 |
| G2 生产运行 | 按 R0–R3 | 按层 |

- G0 仅非生产；资金/库存/权限/跨服务/迁移/真实用户不得 G0。

### 2.1 R3 契约

1. 作者写 Spec + ADR（同批）；未命中附录 B 写“无 ADR + 理由”。
2. 审查者做**契约 B**：Spec/ADR 的 AC、状态所有权、兼容/回滚、未决。
3. 人类批准 Spec+ADR（一次）。
4. 作者写 plan/tasks（R3 一页；含 baseline_impact/stop_conditions/AC→检查/允许禁止路径；不作为独立 B 门）。
5. 作者实现代码/测试/check refs；高风险附一页 evidence。
6. 审查者做**代码 B**：代码/测试/check refs/evidence，并核对 plan/tasks 的 baseline_impact/stop_conditions/AC→检查/允许禁止路径；不把 plan/tasks 当独立 PASS。
7. 人类合入/Release；Release record 写 Spec/ADR。

### 2.2 R2 实现变更

- 确认已有批准 Spec 覆盖，且不触及 AC/状态/契约语义；否则按 R3。
- plan 可选；代码/测试/check refs；一次代码 B；Release record。

### 2.3 轮次

- R0/R1/R2 最多 1 次 B；R3 最多 2 次 B（契约、代码）；同一问题 2 次 FAIL 停止/分类/重置，不自动放行。
- 审查开始后风险层升级：停审、重新送审、轮次重置；不得用升级规避上限。

## 3. 审查者任务书

```text
change_id: <编号>; 级别: 契约变更 | 实现变更 | 治理变更; Spec/ADR: <路径，治理变更写"无">
声称受影响的其他 Spec 的 AC: <编号，没有写"无">
base: <sha>; head: <sha>; 阶段: Spec | 代码
风险层: R0 | R1 | R2 | R3（作者声明；审查者可升级）
```

- 审查者先独立建模型/事实，再读作者材料；作者自述不是证据。
- 一次给全 blocker；只列问题，不给补丁；设计缺口回 Spec/ADR。
- 复审范围：失败项、diff、受影响状态/相邻迁移/后置条件；不得扩到无关未改文本。

## 4. AC 与 Release

- AC 表列：`AC | 状态 | 检查类型 | 检查引用 | 审查者/日期`。
- 状态：`未验证` / `有引用` / `已验证` / `historical`；只有审查者写；Release 记录单独写，不新增 AC 状态。
- **AC 不链接 evidence 文件/日志**；检查引用指向 test path / contract check / metric / oracle id。
- `已验证` 必须有检查引用；R3 高风险无独立 oracle 只能 `有引用`/`未验证`；check ref 被改名/删除后必须降级为 `有引用`/`historical`。任何重命名/删除 test 的 change 必须同步更新 AC；review 在下一个 change 核对；可选 `make ac-check`。
- Release 记录写 Spec 头部/§15 或 ADR：release_id、批准人、日期、scope、AC 状态、known limitation。
- 运行状态不另建历史 ledger；active board 只记 in-flight。
- Gate record（Spec §5.9.1）：审查者写当前行，Director/人类批准，作者不写；`ALLOW/BLOCK` 固定枚举；与 Release record 分开。

## 5. 证据

- R0/R1：不要执行证据，不得声称测试通过。
- R2：可选一页命令/HEAD/结果；行为变更的 check ref 至少覆盖一个异常/负例分支。
- R3 高风险：一页 evidence：变更、命令/HEAD、结果、未覆盖、取舍、已知限制；能复跑必须复跑。
- 不能复跑：写明原因/未覆盖，取得人类书面豁免；无豁免不得代码阶段 PASS。
- Evidence 是证明，不是契约；默认不提交，误提交的同一 change 内删除，不要求归档。

## 6. 提交边界

- **默认不提交**：evidence、review 报告、active board、QC/MEMORY/threads、checklists/mode cards。
- **plan/tasks**：Spec Kit 主体提交；ad-hoc plan/tasks 可保留/可提交，不因“过程材料”强制删除；只有明确废弃/重复才删。
- 临时材料放 `.tmp/review/<change_id>/` 或 PR/CI artifact；B 读工作区/PR；不 commit。
- **只提交**：Spec、ADR、AC、接口/schema/migration、运行契约、Release 记录、代码/测试。
- **Spec Kit 例外**：`specs/<id>/spec.md`、`plan.md`、`tasks.md`、`research.md`、`data-model.md`、`contracts/`、`quickstart.md`、`checklists/` 是 feature package，提交并保留目录结构；不要搬到 `.tmp`。
- 已提交的 in-flight evidence/process 是过渡例外：保留至 Release/迁移，不提前删；新提交按本规则。
- 误提交的在同一 change 内删除，**不用等到 Release**；git history 是最后追溯。
- 删除前把 release_id/批准人/日期/scope/AC 状态/known limitation 写进 Spec/ADR；AC 检查引用必须指向仍存在的 test/contract/metric。

## 7. 工具

- Spec Kit：**可选**；G0/G1 可用 short path（specify -> plan -> tasks -> implement）；R3 新 feature 可用；不默认 full SDD；`analyze` 只作一致性 lint，不作 PASS。
- 一套 canonical：`specs/<id>/`；Spec Kit 主体文件保留原目录结构；plan/tasks 只放一处，不双写 `docs/lead` 与 `specs/`。
- `docs/development.md`：构建/测试/集成/Go 代理/cache；任何阶段运行命令前读 §1。
- 不新增角色/状态文件；不引入未批准技术栈。

## 8. 度量（可选）

- 每个 Release 可记：time-to-demo、B 次数、返工数、缺陷数；没有 baseline 不设硬目标，不编造。
- 不做个人绩效；不强制每个 change 记指标。

## 9. 上下文

- 常驻=宪法+AGENTS；review-task 仅审查者；guides 按需；不默认加载整个 `docs/`。
- 超预算时先移细节到引用，不加行；删除/归档旧过程材料，不删契约。

## 10. 作者门、决策权与校准（v5.1 追加；细则 `docs/guides/author-check.md`）

- **决策权**：批准 Spec/ADR 内的技术选型由作者定；业务/契约/状态所有权/架构缺陷/不可逆交人类或回 Spec/ADR。人类批准点仍为 Spec+ADR、合入、Release、豁免/KL。
- **作者门（不过不送审，不是 B）**：①模型表；②矛盾/可达；③`文件:行号`打开；④migration 不可变；⑤check ref 真实；⑥AC 状态留空；⑦旧路径退役/flag；⑧端到端命令；⑨自检结论。细则见 `docs/guides/author-check.md`；自动脚本另立 `AUTHOR-TOOL-01`。
- **交付批次**：一个 change 一个目标；可内部分阶段，但每个 checkpoint 必须可运行；禁止半接线；代码 B 一次覆盖全部阶段。
- **DoD**：端到端可运行、旧路径退役/flag、AC ref 真实、负例/并发/故障、迁移回滚语义见 guide、无半接线。
- **2-FAIL 分类**：fact→修作者门并修当前 change；design→回 Spec/ADR/人类；implementation→代码 B。`1 次 B = 初次 + 一次修复验证`；same issue=同一关闭判据未满足；**reset 仅用于 design**；fact/implementation 在当前 change 修复并复审，不换 change。
- **指标**：fact/design/implementation blocker、review 轮次、半接线时长、技术问题数、端到端时间；框架变更可一次改多变量，试点后逐变量校准；日常每次一个变量，有 2 个 change 数据；不因一次 FAIL 加轮次，不因薄核心删 invariant。
- **反绕过**：不得用删除/新 change_id/缩范围/known limitation 绕过 FAIL；实际缺陷不得转 KL。
