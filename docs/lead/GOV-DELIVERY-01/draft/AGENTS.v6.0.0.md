# AGENTS.md v6.0.0（初版）

> 2026-12-04 v6.0.0（MAJOR：交付合同/WIP=1/时间盒/独立审计；删除作者门/Architect/Plan/Review-fix 阶段与自证规则；人类待确认后送审）。只写操作细节，冲突以宪法 v7.0.0 为准。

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
| R2 已有批准 Spec 覆盖的实现变更 | 读 Spec；代码/测试/check refs；一次 B | 1 |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR -> 契约 B -> 人类批 -> plan/tasks -> 代码/测试 -> 代码 B | 2 |
| G0 Greenfield 原型 | 1–2 周 timebox；仅非生产；1 页 Spec/pitch + ADR-lite + demo + 一次 B + 人类 go/no-go | 1 |
| G1 首个生产 feature | 补 Spec/AC/ADR；高风险 evidence；契约 B + 代码 B；Release record | 2 |
| G2 生产运行 | 按 R0–R3 | 按层 |

- G0 仅非生产；资金/库存/权限/跨服务/迁移/真实用户不得 G0。

### 2.1 R3 契约

1. 作者写 Spec + ADR（同批）；未命中附录 B 写“无 ADR + 理由”。
2. 审查者做**契约 B**：AC、状态所有权、兼容/回滚、未决。
3. 人类批准 Spec+ADR（一次）。
4. 作者写 plan/tasks：`outcome/done_when/deadline/blockers/follow_ups`；一页，不作为独立 B 门。
5. 作者实现代码/测试/check refs；高风险一行 evidence。
6. 审查者做**代码 B**：代码/测试/check refs/evidence；核对 outcome 是否在 diff；不把 plan/tasks 当独立 PASS。
7. 人类合入/Release；Release record 写 Spec/ADR。

### 2.2 R2 实现变更

- 确认已有批准 Spec 覆盖，且不触及 AC/状态/契约语义；否则按 R3。
- 代码/测试/check refs；一次代码 B；Release record。

### 2.3 轮次

- R0/R1/R2 最多 1 次 B；R3 最多 2 次 B（契约、代码）。
- 2 次 FAIL 后人类一 turn 裁决；重开最多 1 次；不得自动 reset 循环。
- 审查开始后风险层升级：停审、重送、轮次重置；不得用升级规避上限。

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
- 状态：`未验证` / `有引用` / `已验证` / `historical`；只有审查者写；Release 记录单独写。
- **AC 不链接 evidence 文件/日志**；检查引用指向 test path / contract check / metric / oracle id。
- `已验证` 必须有检查引用；R3 高风险无独立 oracle 只能 `有引用`/`未验证`；check ref 失效必须降级。
- Release 记录写 Spec 头部/§15 或 ADR：release_id、批准人、日期、scope、AC 状态、known limitation。
- 运行状态不另建历史 ledger；active board 只记 in-flight。
- Gate record（Spec §5.9.1）：审查者写当前行，Director/人类批准，作者不写；`ALLOW/BLOCK` 固定；与 Release 分开。

## 5. 证据（最小化）

- R0/R1：不执行证据，不声称测试通过。
- R2：一行命令/结果；行为变更至少一个异常/负例分支。
- R3 普通：一行 E2E/受影响测试结果；高风险另加一个负例/并发；不建 evidence 文件/逐 AC 日志/矩阵；B 能复跑就复跑。
- 不能复跑：写明原因/未覆盖，取得人类书面豁免；无豁免不得 PASS。
- Evidence 是证明，不是契约；默认不提交；误提交同一 change 内删除。

## 6. 提交边界

- **默认不提交**：evidence、review 报告、active board、QC/MEMORY/threads、checklists/mode cards。
- **plan/tasks**：Spec Kit 主体提交；ad-hoc 可保留/可提交；只有明确废弃/重复才删。
- 临时材料放 `.tmp/review/<change_id>/` 或 PR/CI artifact；B 读工作区/PR；不 commit。
- **只提交**：Spec、ADR、AC、接口/schema/migration、运行契约、Release 记录、代码/测试。
- **Spec Kit 例外**：`specs/<id>/spec.md`、`plan.md`、`tasks.md`、`research.md`、`data-model.md`、`contracts/`、`quickstart.md`、`checklists/` 提交并保留结构。
- 已提交的 in-flight evidence/process 保留至 Release/迁移；误提交同一 change 内删除。
- 删除前把 release_id/批准人/日期/scope/AC 状态/known limitation 写进 Spec/ADR；check ref 必须仍存在。

## 7. 工具

- Spec Kit：可选；G0/G1 可用 short path；R3 新 feature 可用；不默认 full SDD；`analyze` 只作 lint，不作 PASS。
- 一套 canonical：`specs/<id>/`；保留原目录结构；plan/tasks 只放一处，不双写。
- `docs/development.md`：构建/测试/集成/Go 代理/cache；运行命令前读 §1。
- 不新增角色/状态文件；不引入未批准技术栈。

## 8. 度量（可选）

- 每个 Release 可记：time-to-demo、B 次数、返工数、缺陷数；没有 baseline 不设硬目标，不编造。
- 不做个人绩效；不强制每个 change 记指标。

## 9. 上下文

- 常驻=宪法+AGENTS；review-task 仅审查者；guides 按需；不默认加载整个 `docs/`。
- 超预算时先移细节到引用，不加行；删除/归档旧过程材料，不删契约。

## 10. 交付合同

- **WIP=1**：一个作者同时只有一个 active change；一个 change 只一个 outcome；只有 blocker 可插队，且须写阻塞哪个 outcome。
- **只做 outcome/blocker**：follow-up（索引/格式/补充文档/边角测试/额外重构）记录但不做、不计进度。
- **审计**：lead/人类每 1–2 turn 只看 diff 是否有 outcome 相关代码/测试/接线；连续 2 turn 只有边角 → 停；不采用作者自报的 `mainline_status`。
- **时间盒**：R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；R2 连续 2 turn 无代码/测试 → 停；R3 超 3 turn 未出 caller switch → 人类；任何 change 连续 2 turn 只有 docs/index/format/边角 → 停；超 2 服务/3 AC 组 → 拆。
- **暗发布**：默认关、无用户路径、下一批切换允许；半接线线上可达不算完成；`flag=false` 不自动判未完成。
- **2-FAIL**：人类一 turn 裁决；重开最多 1 次；不自动 reset。
- **已删除**：作者门 5/9 项、Architect/Plan/Review-fix 阶段名、DoD 6 项、`if-else≥2` 自动停、未自动化指标表；需要时由契约 B/代码 B 判断。
