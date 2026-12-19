## 0. 交付合同（本仓追加，必填；与上方标准模板并用）

```yaml
change_id: [ID]
risk: R2 | R3
high_risk: false          # 仅 R3；true 时填高风险控制

outcome: >
  [本次必须完成的、调用方或 AC 可见的真实结果，一句话]

done_when:
  - [可观察的完成判据；必须能映射到 AC 或可复跑检查]

scope:
  allowed_paths: []
  forbidden_paths: []

verification:
  - ac: AC-...
    check: [test | contract | metric | oracle]
    ref: [test 路径 / 命令 / 指标]
    expected: PASS
  - negative: [行为变更至少一个异常/负例；没有写“为什么不需要”]

deadline:
  timebox: [R2 1-2 turns；R3 2-3、上限 4]
blockers: []
follow_ups: []          # 只记录，不做，不计进度
```

## 本仓 Plan 规则（preset append；和上方标准模板一起使用）

- **Plan = 设计 + 交付合同**：保留标准模板的 Summary / Technical Context / Constitution Check / Project Structure；并补上 §0 交付合同。Plan 不是独立 B 门。
- **R2 一页 profile**：已批 Spec、不改 AC/状态所有权/兼容回滚时，只填交付合同 + ADR Constraints + 最小 Technical Context + 改动路径/实施顺序/负例；“一页”是内容预算，不是字面页数门槛。标准模板的项目结构 / Complexity Tracking / Phase 0-1 产物通常写 N/A，不生成 `research.md`、`data-model.md`、`contracts/`、`quickstart.md`。需要完整设计才能说清时应按 R3 处理。
- **R3**：按标准模板展开；`research/data-model/contracts/quickstart` 按需生成，可提交；R3 高风险必须有 `tasks`（AC→check/依赖/红 seam/负例/退出）并在 plan 补 `baseline_impact/stop_conditions/AC→check` 等控制。
- **验证**：每条 AC 有 check type + check ref；行为变更至少一个异常/负例；`make verify` ≠ 完整 CI（不含 lint/集成）；B 按风险层复跑，不无差别跑全套。
- **范围**：`allowed_paths`/`forbidden_paths` 必填；`follow_ups` 只记录不做；`/speckit-implement` 不得越出 allowed_paths，不创建/扩展 ignore、不整理目录、不做无关重构。allowed_paths 的基线是 implement 前捕获的 `IMPLEMENTATION-BASE`（HEAD）；plan/tasks 生成了未提交的 `specs/<id>/` 文件时，先提交它们，或把 `specs/<id>/` 列入 allowed_paths，否则会被 gate 判越界。
- **交付判断**：`outcome` 必须调用方/AC 可见；只有 docs/index/format/边角测试 → 不完成；半接线线上可达不算完成。
- **B**：独立上下文（同模型可），只读原始材料、不改代码/正文、不给补丁；保留 `reviewer_model/human_spot_check`；human gate 不能代替 B。

## ADR Constraints（本仓必填，preset append）

> 只列本变更实际受约束的 ADR 条款；无 ADR 写“无”。

| ADR | Revision | 条款 | 不变量 | MUST / MUST NOT | 验证 |
|---|---|---|---|---|---|
|  |  |  |  |  |  |

- 冲突处理：Spec/plan 与 ADR 冲突 → 停止，列冲突与证据；不得自行取舍。
- 不得用 plan 代替 ADR；机制、状态机、并发、迁移以 ADR 为准。
- 无 ADR 的变更：写“无”，并说明为什么未命中宪法附录 B。
