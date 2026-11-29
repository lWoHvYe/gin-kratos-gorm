# PILOT — R0–R3 模式选择试点

> 非规范试点；不改 v4.1 核心。目标：验证"按 R0–R3 取最小够用模式"是否减少 over-process/phase bleed，同时不削弱 B 的独立审查。

## 假设

- H1：R0/R1 不套 Spec/ADR/plan/mode cards，over-process 不增加；
- H2：R2 只用 Plan/Implement，不启用 PO/Architect；发现契约变更能及时升级 R3；
- H3：R3 契约用 PO→Architect；R3 code-only 跳过 PO/Architect；R3 治理用 Governance；
- H4：B 仍独立，不检查 mode，只审 artifacts/evidence。

## 范围

- **4 个 change：R0、R1、R2、R3 各一个**；不设日历期限，以完成为单位。
- 如果暂时没有 R3，可先做 R0/R1/R2，R3 等到真实高风险变更；不伪造 R3。
- R0/R1 选真实文档/引用改动；R2 选 plan/runbook/非关键实现；R3 选资金/状态/迁移/跨服务。
- 不用纯文档 change 作为唯一证据；至少一个含代码/测试（R2/R3）。

## 每层预期

| 层 | A 的 mode | 不该出现 | B 的检查 |
|---|---|---|---|
| R0 | Direct | Spec/ADR/plan/mode card | R0 1 轮；只审 diff/事实 |
| R1 | Reference | plan/mode card；规范变更 | R1 1 轮；核对无规范变更 |
| R2 | Plan → Implement（→ Review-fix） | PO/Architect；新 Spec/ADR | R2；plan/tasks/evidence |
| R3 契约 | PO → Architect → Plan → Implement → Review-fix | 无 | R3；Spec/ADR/plan/evidence |
| R3 code-only | Implement → Review-fix | 新 PO/Architect/Spec/ADR | R3；approved Spec/ADR + plan |
| R3 治理 | Governance → Review-fix | 业务/代码/契约夹带 | R3；diff/invariant map/台账 |

## 指标

| 指标 | 口径 | 来源 |
|---|---|---|
| 分层轮次 | R0/R1 ≤1，R2/R3 ≤2；超限即记录 | 台账 |
| 返工率 | ≥1 次 FAIL 的 R2/R3 change / 已审 R2/R3 change | 台账 |
| 误报阻断率 | 人类判定非缺陷的阻断 / 总阻断 | 台账 |
| 验证覆盖 | active AC 中自动检查覆盖比例 | Spec 验收表 |
| over-process | R0/R1 出现 Spec/ADR/plan/mode card 的次数 | 试点记录 |
| phase bleed | PO 写实现/Dev 改契约/Architect 写代码/Review-fix 扩范围 | 试点记录 |
| gate 完整性 | 按该层适用 gate：R2 G2+G3；R3 契约 G4+G5+G2+G3；code-only G2+G3；治理 G6 | 试点记录 |
| mode 数 | 实际使用的 mode 数 vs 矩阵预期 | 试点记录 |
| 上下文规模 | packet 行数 + 本 mode 加载文件数 | 试点记录 |
| B 独立性 | B 是否只拿 artifacts、是否被要求检查 mode | 试点记录 |

- 逃逸率/硬化 backlog 可选；没有缺陷记录就不报。
- 不设日历 lead time；不把 commit/文档数当进度。

## 停止/回滚

- R0/R1 被套上 Spec/ADR/plan/mode card/gate（R1 只 G1）→ 停（over-process）；
- R2 启用 PO/Architect 且没有契约变更 → 停（多一层）；
- R2/R3 gate 缺项（artifact 不完整）→ 停，补 gate；不是 B 的 mode 问题；
- R3 code-only 重新写 Spec/ADR → 停（重复）；
- R3 治理夹带业务/代码 → 停（违反一个 change 一个问题）；
- 出现严重 phase bleed → 停，复盘；
- B 被要求“检查 mode”或只拿摘要 → 停（违反独立性）；
- 连续 2 个 change 返工/轮次明显变差 → 停；
- 回滚：删除试点记录，恢复 v4.1 当前做法；不改核心文件。

## 记录

- 写 `docs/implementation/ab-mode-observation.md`（非规范，不进台账状态字段）。
- 每个 change 记：R 层、mode 序列、over-process、phase bleed、轮次、返工、覆盖、上下文规模、B 独立性。
- 试点结束由人类决定：
  1. 只提升 AGENTS §2.5 + review-task v1.4（推荐，若有效）；
  2. 只保留 mode cards 作为非规范 guide；
  3. 放弃。
- 宪法不因本试点修改；见 `CONSTITUTION-NOTE.md`。
