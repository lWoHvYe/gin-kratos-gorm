# CORE DIFF — v4.1.0 → v4.2.0-draft（仅模式选择）

> 只列与模式相关的核心上下文变化；其余 v4.1.0 内容不变。

## 1. 变化表

| 文件 | v4.1 | v4.2-draft | 变化 |
|---|---|---|---|
| 宪法 | v4.1.0，99 行 | **不变** | 模式是操作细节；见 `CONSTITUTION-NOTE.md` |
| AGENTS | v4.1.0，106 行 | **v4.2.0-draft，116 行** | 新增 §2.5 模式 + phase gate；review-task 预算 100→105 |
| review-task | v1.3.0，99 行 | **v1.4.0-draft，101 行** | 新增“模式预期（非阻断）” |
| MODE-MATRIX | 无 | 新增 | R0–R3 × 变更类型 × mode/gate |
| PHASE-GATES | 无 | 新增 | G1–G6 阶段出口 checklist（试点建议） |
| MODE-CARDS / PROMPTS | 已有 | 补充 Direct/Reference/Plan/Governance | 覆盖 R0/R1/R2/R3 治理 |
| PHASE-GATES | 无 | 新增 | G1–G6；gate 是试点建议，card 可选 |

## 2. AGENTS §2.5 摘要

- R0/R1：Direct/Reference；不建 Spec/ADR/plan，不套 mode cards。
- R2：Plan → Implement（→ Review-fix）；不启用 PO/Architect；发现行为/AC/ADR/迁移变更即停，重分类 R3。
- R3 契约：PO → Architect → Plan → Implement → Review-fix；R3 code-only 跳过 PO/Architect；R3 治理用 Governance。
- **Gate 试点建议**：R0 无；R1 G1；R2 G2+G3；R3 契约 G4+G5+G2+G3；code-only G2+G3；治理 G6。
- **Card 可选**：R3 契约建议；R2 不强制；phase bleed 才用。
- mode/gate 不是角色/状态/证据；B 不检查 mode/gate，只审 artifacts。

## 3. review-task v1.4 摘要

- R0/R1 不要求 mode cards；R2 应能看到 plan/tasks；R3 契约应能看到 Spec/ADR/plan；R3 code-only 至少需要已批准 Spec/ADR+plan；R3 治理至少需要 diff/台账/invariant map；证据仍按 §5。
- mode/gate 不是证据；缺 mode/gate 不阻断；缺 artifacts/证据按原规则阻断。
- R2 发现行为/AC/ADR/迁移变更 → 升级 R3，不继续实现。

## 4. 行数/预算

| 项 | 行数 |
|---|---:|
| 宪法 | 99（不变） |
| AGENTS v4.2-draft | 116（≤125） |
| 常驻合计 | 215（目标 ≤225） |
| review-task v1.4-draft | 101（≤105，仅审查者） |

> 这是"操作层 +10 行"，不是流程重写；宪法不变。

## 4.1 提升路径

- 试点有效后，把 `MODE-MATRIX.md` + `PHASE-GATES.md` 合并到 `docs/guides/modes.md`（非规范）。
- `AGENTS §2.5` 的指针改指 `docs/guides/modes.md`；不新增规范文件。
- 宪法不变；review-task v1.4 只保留“mode/gate 非阻断”一句。

## 5. 风险

| 风险 | 处理 |
|---|---|
| over-process（R0/R1 套 cards/gates） | 矩阵明确"不用"（R1 只 G1）；B 不检查 mode/gate |
| gate/card theater | gate 是作者侧；没有 evidence 不判 PASS；B 不检查 |
| 作者不遵守 mode | artifacts/exit 检查；不靠 mode 本身 |
| B 变成流程警察 | 明确"不检查 mode/gate，只审 artifacts" |
| 模式选择错层 | R2 发现契约变更 → 升级 R3；R3 design gap → 回 Architect |
