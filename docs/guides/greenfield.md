# Greenfield 轨（G0/G1/G2）

> **DORMANT（2026-12-14）**：非 greenfield 期间不加载；人类书面宣布 greenfield 时启用。G0-G2 原则仍在宪法 §V。
> 非规范；冲突以宪法/AGENTS 为准。目标是“先学习，再上生产”，不是给原型套 R3。

## 1. 阶段

| 阶段 | 目标 | 流程 | 产物 |
|---|---|---|---|
| **G0 原型** | 验证价值/可行性，可丢弃；1–2 周 timebox；仅非生产 | 1 页 Spec/pitch + ADR-lite + plan/tasks 可选 + demo 测试 + **一次 B** + 人类 go/no-go | prototype note；不进正式 AC/ledger |
| **G1 首个生产 feature** | 进入生产但范围受控 | 补 Spec/AC/ADR；高风险 evidence；契约 B + 代码 B；Release record | Spec/ADR/AC/evidence/Release |
| **G2 生产运行** | 常规交付 | R0–R3；Spec Kit short path 可选 | 完整薄核心 |

## 2. G0

- **1 页 Spec/pitch**：问题、目标/非目标、演示脚本、成功标准、明确“不做生产”。
- **ADR-lite**：只记不可逆选择（语言/框架/存储/外部依赖）；不写完整 5 窗口。
- **plan/tasks**：可选；Spec Kit short path 或 1 页计划。
- **测试**：demo + 关键负例；不要求 HEAD 证据矩阵/独立 oracle。
- **审查**：demo 节点一次 B；不拆 Spec/ADR/Plan/Code 四段。
- **人类 gate**：go / no-go / 重做。
- **产物**：`.tmp/review/<change_id>/` 或 PR；不提交；不建正式 AC 表。G1 才把 Spec/ADR/AC 提交。
- **禁止**：资金/库存/权限/跨服务/迁移/真实用户不得 G0；这类直接 G1/R3。

## 3. G1 Promotion

- 触发：真实用户/钱/数据、多服务、迁移、合规、首次 Release。
- 动作：补正式 Spec/AC/ADR；高风险 evidence；契约 B + 代码 B；写 Release record；禁止原型代码默认晋级。
- 原型 known limitation 必须显式列出；实际缺陷不得转 known limitation。

## 4. G2

- 按 R0–R3；Spec Kit short path 只做 spec/plan/tasks 前端，不替代 B/ADR/AC。
- G0/G1 的 timebox/appetite 由人类在 kickoff 时定；超时默认停/降范围，不自动延期。
- 不 full SDD 9 步；`analyze` 只作 lint；plan/tasks 作者自检；`converge` 可选。

## 5. Spec Kit 主体（G1/G2）

- 进入 G1 后，feature 落 `specs/<id>/`：`spec.md`、`plan.md`、`tasks.md` 必提交；`research.md`、`data-model.md`、`contracts/`、`quickstart.md`、`checklists/` 如生成则保留。
- 这是 **feature package**，不是“过程材料”；不要删、不要搬到 `.tmp`、不要双写 `docs/lead`。
- evidence/review/active board 仍默认不提交，放 `.tmp/review/<change_id>/`。
- G2 沿用同一结构；Spec Kit 的 `plan/tasks` 不作为独立 B 门，但代码 B 要核对。

## 6. 度量

- G0：time-to-demo、B 次数、返工、promotion 补契约成本。
- G1/G2：按 metrics.v2；无 baseline 不硬停。
- 没有收益就停用 G 轨，回 R0–R3。
