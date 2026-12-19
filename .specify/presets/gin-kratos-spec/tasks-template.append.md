## 本仓任务规则（preset append；覆盖上游默认）

- **测试不是可选**：行为变更必须有测试/验证任务；上游 `Tests are OPTIONAL` 在本仓不适用。纯文档/治理任务可写“无测试理由”。
- **负例要证明行为**：断言错误分类（如 permanent/DLQ）、状态不变、执行器/副作用调用数为 0，不能只写 `err != nil`；多 item/batch 的负例覆盖非首项，且必须命中目标分支（防止更早 quota/guard 造成假绿）。核心 seam 先红后绿；反向变异只作补充证据。
- **按垂直切片排序**：最小可运行链路 → 行为验证（含负例）→ 业务实现 → 异常/恢复 → 集成/验收。测试可先行或与实现同步，但不得连续多轮只写文档/清单。
- **只做本 outcome**：每个任务映射 AC/check；`follow_ups` 不生成任务；不做无关重构、目录整理、ignore 扩展；发现即记 follow-up。
- **[P] 不是并行义务**：单作者按依赖和文件冲突决定；不为填 [P] 强行并行。
- **实现守卫**：`/speckit-implement` 不得创建/扩展 ignore 文件、整理目录、做无关重构；这些不是本 outcome。
- **Checklist 不是 gate**：`checklists/` 是 author self-check（可提交）；未勾选项不能代替 B 或阻止/放行 AC。
- **B**：独立上下文（同模型可），只读原始材料；作者不得自标 PASS/AC/Release。

## ADR Traceability（本仓必填，preset append）

- 每条任务必须带 `ADR: <id> §X` 或 `ADR: 无`；契约变更无 ADR 引用不得开始。
- 第一条任务：读 linked ADR + Spec，列出本任务受约束项。
- `research.md` / `data-model.md` / `contracts/` 是可选辅助，不是规范输入；与 Spec/ADR 冲突以 Spec/ADR 为准。
- 实现完成前，逐条核对 ADR 的 MUST / MUST NOT 与验证方式；无法核对则停止。
