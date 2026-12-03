# GOV-V7-01 提案 v2：不删条款的增量治理

| 项 | 值 |
|---|---|
| change_id | `GOV-V7-01` |
| 类型 | **MAJOR**（治理文件版本：宪法 v7.0.0、AGENTS v6.0.0、review-task v3.0.0） |
| 治理 diff base/head | `1618c9f..<governance head>`；REFUND 实现提交不纳入本 change |
| 目标 | 保留 v6 全部条款，追加作者门/决策权/交付/指标，解决约 3/4 可避免 fact blocker |
| 指标 | 见 §4；owner lead；分母=blocker 总数/change 数 |
| 停止 | author-check 误报 >20%（10 个 fixture）或耗时 >15% 总工时；fact blocker >20% 连续 2 change |
| 回滚 | revert 治理 commit；恢复 v6/v5/v2；版本号回退并记录原因 |

## 1. B1–B9 修复

- **B1 边界**：治理只含 `docs/implementation/GOV-V7-01`；base `1618c9f`，不含 REFUND 提交。
- **B2 定级**：MAJOR；三份文件唯一版本号 v7.0.0/v6.0.0/v3.0.0；不再叫 PATCH/v2。
- **B3 不变量**：v7 保留 v6 全部条款/附录 A–C/Governance；只追加 VII（作者门/薄核心/指标）。v6→v7 invariant map 见 §2。
- **B4 引用**：保留 AGENTS §4（AC/Release/Gate record）编号；review-task 保留 v2 全部章节，追加 §9；SPEC-0002 §5.9.1 引用不破。
- **B5 review-task**：保留独立性/风险层/类型边界/输出模板/禁止项/DoD/复审范围；追加 blocker 分类/2-FAIL 定义；reviewer 仍须标 fact blocker。
- **B6 作者门**：唯一 9 项（guide）；脚本 `scripts/author-check.sh`（审批后安装）；make 目标；fixture 先测误报/漏报；只查本次 diff。
- **B7 决策权**：批准 Spec/ADR 内技术由作者；业务/契约/状态所有权/架构/不可逆交人类；恢复反绕过（v6 §16 原文保留）。
- **B8 定义**：1 B=初次+一次修复验证；same issue=同一关闭判据；fact 2-FAIL 修当前 change+复审；design 回 Spec/ADR；implementation 回代码 B；DoD 含端到端/旧路径/回滚/无半接线。
- **B9 指标**：baseline=近 8 个 R3 change 的 blocker 分类（估计 fact ~75%）；分母/owner/停止/回滚见上；试点前先测脚本。

## 2. Invariant map（v6 → v7）

| v6 | v7 |
|---|---|
| I.1–I.5 契约/AC/ADR/接口 | 原样保留 |
| II.6–II.10 独立审查/风险/范围/证据/PASS | 原样保留 |
| III.11–III.14 证据/AC/KL/运行 | 原样保留 |
| IV.15–IV.17 人类/反绕过/提交 | 原样保留 |
| V.18–V.20 治理/状态/预算 | 保留；预算 100→105 |
| VI.21–VI.23 Greenfield | 原样保留 |
| 附录 A/B/C | 原样保留 |
| 新增 | VII.27 作者门；28 薄核心不减验证；29 指标校准 |

结论：无删除/降级；MAJOR 仅因新增原则与预算调整。

## 3. 新增内容

- 宪法 VII.27–29；AGENTS §10；review-task §9；`author-check.md` 9 项 + 脚本。
- AGENTS §4/§5/§6 保留；SPEC-0002 Gate record 引用不变。
- 2-FAIL/交付/决策权定义见 AGENTS §10 + guide。

## 4. 指标 baseline（估计，待试点校准）

| 指标 | 近 8 个 R3 | 口径 |
|---|---|---|
| fact blocker 占比 | ~75% | fact / 全部 blocker |
| design blocker 占比 | ~20% | design / 全部 |
| review 轮次 | 1–2 契约 + 1–2 代码 | 每 change |
| 半接线状态 | 多次（REFUND S1–S5d） | 新路径不可切换天数 |
| 技术问题上交 | 多次 | 非业务/不可逆问题数 |
| 端到端时间 | 未统计 | 从 change 开始到可切换 |

## 5. 试点

1. 先用 10 个 fixture 测 author-check 误报/漏报；>20% 先修脚本，不推广。
2. 退款 batch：跑 author-check → 模型/矛盾/迁移/check ref/旧路径/端到端。
3. 目标：contract/code B fact blocker=0；旧 Payment 直退退役；端到端可切换。
4. 达标后推广；不达标按停止/回滚执行。

## 6. 不做

- 不删 v6 条款/附录；不新增角色/状态/审批点；不放宽 2-FAIL/资金/迁移/AC；不让 reviewer 做作者 QA。
