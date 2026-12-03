# GOV-V7-01 提案 r7：不删条款的 MINOR 增量治理

| 项 | 值 |
|---|---|
| change_id | `GOV-V7-01` |
| 类型 | **MINOR**（宪法 v6.1.0、AGENTS v5.1.0、review-task v2.1.0；只新增规则，不删除/重定义） |
| 治理 diff base/head | `1618c9f..a0b662c`（content head；task head `46954da`；治理文件；REFUND 不在本 change） |
| 目标 | 保留 v6 全部条款，追加作者门/决策权/交付/指标，解决约 3/4 可避免 fact blocker |
| 指标 | 见 §4；owner lead；分母=blocker 总数/change 数 |
| 停止 | reviewer 识别的 fact blocker 占比 >20% 连续 2 change（不含耗时项；无 baseline 不采集） |
| 回滚 | revert 治理 commit；恢复 v6/v5/v2；版本号回退并记录原因 |

## 1. B1–B9 修复

- **B1 边界**：治理 diff 含 `docs/implementation/GOV-V7-01`、`docs/guides/author-check.md`、`docs/adr/0029-governance-v7-author-gate.md`；base `1618c9f`，不含 REFUND 提交。
- **B2 定级**：MINOR；三份文件 v6.1.0/v5.1.0/v2.1.0；只新增 VII.24–26/§10/§9，不删除/重定义现行原则。
- **B3 不变量**：v6.1 保留 v6 全部条款/附录 A–C/Governance；只追加 VII（作者门/薄核心/指标）。v6→v6.1 invariant map 见 §2。
- **B4 引用**：保留 AGENTS §4（AC/Release/Gate record）编号；review-task v3 保留 v2 全部章节，追加 §9；SPEC-0002 §5.9.1 引用不破。
- **B5 review-task**：保留独立性/风险层/类型边界/输出模板/禁止项/DoD/复审范围；追加 blocker 分类/2-FAIL 定义；reviewer 仍须标 fact blocker。
- **B6 作者门**：唯一 9 项手工门 + 证据格式（`docs/guides/author-check.md`）；本 change 不交付自动脚本，`AUTHOR-TOOL-01` 试点后再自动化。
- **B7 决策权**：批准 Spec/ADR 内技术由作者；业务/契约/状态所有权/架构/不可逆交人类；恢复反绕过（v6 §16 原文保留）。
- **B8 定义**：1 B=初次+一次修复验证；same issue=同一关闭判据；fact 2-FAIL 修当前 change+复审；design 回 Spec/ADR；implementation 回代码 B；DoD/迁移回滚/半接线判据见 guide。
- **B9 指标**：baseline 表见 §4（按 review 报告计数，fact/design 分类为人工标注）；脚本/自动化延后，停止条件改用 reviewer 识别的 fact blocker 占比。

## 2. Invariant map（v6 → v6.1）

| v6 | v6.1 |
|---|---|
| I.1–I.5 契约/AC/ADR/接口 | 原样保留 |
| II.6–II.10 独立审查/风险/范围/证据/PASS | 原样保留 |
| III.11–III.14 证据/AC/KL/运行 | 原样保留 |
| IV.15–IV.17 人类/反绕过/提交 | 原样保留 |
| V.18–V.20 治理/状态/预算 | 保留；预算 100/120/90→105/125/100 |
| VI.21–VI.23 Greenfield | 原样保留 |
| 附录 A/B/C | 原样保留 |
| 新增 | VII.24 作者门；25 薄核心不减验证；26 指标校准 |

结论：无删除/降级；MINOR 仅新增原则与预算调整。

## 3. 新增内容

- 宪法 VII.24–26；AGENTS §10；review-task §9；`docs/guides/author-check.md` 9 项手工门（无脚本）。
- AGENTS §4/§5/§6 保留；SPEC-0002 Gate record 引用不变；ADR-0016 由 ADR-0029 supersede（版本/流程，不含 Gate record）。
- 2-FAIL/交付/决策权定义见 AGENTS §10 + guide。

## 4. 指标 baseline（估计，待试点校准）

| change_id | 日期 | blocker（约） | fact（约） | design（约） | 轮次 |
|---|---|---:|---:|---:|---|
| ADR-0015/OPS-TOOL | 12-01 | 24 | 18 | 6 | 4 |
| PAY-OPS-LOCK | 12-02 | 17 | 13 | 4 | 2 |
| REFUND-DOMAIN | 12-02 | 35 | 25 | 10 | 4 |
| REFUND-API | 12-03 | 12 | 10 | 2 | 3 |
| PAY-SPEC | 12-01 | 17 | 14 | 3 | 4 |
| PRICING-SPEC | 12-03 | 20 | 17 | 3 | 3 |
| PAY-CORE-SPEC | 12-03 | 7 | 6 | 1 | 2 |
| GOV-V7-01 | 12-03 | 12 | 10 | 2 | 2 |

合计约 144，fact 约 113（78%），design 约 31（22%）。分类为按报告人工标注；owner lead；口径=blocker 计数。

## 5. 试点

1. 退款 batch：按 9 项手工门留证 → 模型/矛盾/迁移/check ref/旧路径/端到端；不测不存在的脚本。
2. 目标：contract/code B 的 fact blocker=0；旧 Payment 直退退役；端到端可切换。
3. 达标后立 `AUTHOR-TOOL-01`：owner lead；范围=脚本+10 fixture（迁移 AC 状态/路径/test/旧路径/plan 缺节）；验收=误报<20%、漏报 0、替换 item 1–8 中可自动化部分；item 9 Author Sign-off 保留；未达标继续手工门。
4. 不达标按停止/回滚执行。

## 6. 不做

- 不删 v6 条款/附录；不新增角色/状态/审批点；不放宽 2-FAIL/资金/迁移/AC；不让 reviewer 做作者 QA。

## 7. 批准后同步（R1/文档）

- 替换 canonical：宪法 v6.1.0、AGENTS v5.1.0、review-task v2.1.0；去掉“拟议”后缀。
- `specs/0002:1082`（`## 15` 引言）的“宪法 3/5/12（v6）”更新为“（v6.1.0；条文编号不变）”。
- ADR-0016 保留历史；ADR-0029 批准时改 Accepted、写 Deciders/Date，并在 ADR-0016 加 “Superseded by ADR-0029” 注记（仅版本/流程，不含 Gate record）。
- `docs/spec-backfill/SPEC-BACKFILL-01/plan.md`、`docs/spec-backfill/AI-BACKFILL-01/plan.md` 的 AGENTS v5/宪法 v6 引用按 R1 同步到 v5.1/v6.1，或标 historical。
- 不新增角色/状态/审批点；不删除 v6 条款。
