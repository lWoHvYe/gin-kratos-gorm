## 本仓 Plan 规则（preset append；覆盖上游 skill 默认）

- **Plan = 交付合同**：必须含 `outcome/done_when/scope/verification/deadline/blockers/follow_ups`；R2 一页，R3 只加高风险控制。不是设计文档，不是独立 B 门。
- **Short path**：`/speckit-plan` 默认不执行 Phase 0/1；不生成 `research.md`、`data-model.md`、`contracts/`、`quickstart.md`。R3 高风险确需时再生成；它们是辅助，冲突以 Spec/ADR 为准。
- **验证**：每条 AC 有 check type + check ref；行为变更至少一个异常/负例；`make verify` ≠ 完整 CI（不含 lint/集成）；B 按风险层复跑，不无差别跑全套。
- **范围**：`allowed_paths`/`forbidden_paths` 必填；`follow_ups` 只记录不做；`/speckit-implement` 不得创建/扩展 ignore 文件、整理目录、做无关重构。
- **交付判断**：`outcome` 必须调用方/AC 可见；只有 docs/index/format/边角测试 → 不完成；半接线线上可达不算完成。

## ADR Constraints（本仓必填，preset append）

> 只列本变更实际受约束的 ADR 条款；无 ADR 写“无”。

| ADR | Revision | 条款 | 不变量 | MUST / MUST NOT | 验证 |
|---|---|---|---|---|---|
|  |  |  |  |  |  |

- 冲突处理：Spec/plan 与 ADR 冲突 → 停止，列冲突与证据；不得自行取舍。
- 不得用 plan 代替 ADR；机制、状态机、并发、迁移以 ADR 为准。
- 无 ADR 的变更：写“无”，并说明为什么未命中宪法附录 B。
