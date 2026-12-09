# GOV-EXEC-BINDING-01 — 执行层绑定（AGENTS v6.1.0 / review-task v3.1.0）

| 项 | 值 |
|---|---|
| 状态 | 2026-12-06 人类指示调整；执行层已落地；3-change pilot 待执行；宪法未改 |
| 触发 | 2026-12-06 用户提供治理建议，要求核对当前治理文件是否需要调整 |
| base | 0dc9b27 |
| 范围 | `AGENTS.md`、`review-task.md`、plan/tasks 模板与 preset、workflow overlay、`docs/guides/ai-coding-handoff.md` |
| 非目标 | 不重写宪法；不新增角色/状态/常驻指标表；不恢复完整 A-B mode cards；不手改 `.dsh/skills` 或上游 workflow |

## 1. 问题

GOV-DELIVERY-01 的方向正确，但执行层仍有三套方式并存：

- Plan/Tasks 模板仍是上游完整 SDD 结构，与 AGENTS §8 的交付合同不一致；
- `speckit-tasks` 的 “Tests are OPTIONAL” 与 tasks 模板“行为变更必须有测试”冲突；
- `speckit/workflow.yml` 保留 `review-plan` 门（plan 不是独立 B 门），实现后没有独立代码 B 门；
- `lead` 在 §1 三角色之外出现，责任悬空；
- 历史 HANDOFF 的 B 输入包/审查顺序没有进入正式 review-task。

## 2. 改动

| 文件 | 改动 |
|---|---|
| `AGENTS.md` | v6.1.0：定义 lead 是职责帽；A 内部模式；B 输入；Spec Kit short path；测试强制；`make verify` ≠ 完整 CI；time-to-first-code |
| `review-task.md` | v3.1.0：B Review Packet；Outcome→Contract→Implementation→Verification→Boundary 顺序 |
| `plan-template.md` | 交付合同置顶；R2 一页；R3 高风险追加；默认不生成 Phase 0/1 产物 |
| `plan-template.append.md` | 本仓 plan 规则：short path、AC→check、范围守卫、`make verify` ≠ CI |
| `tasks-template.append.md` | 测试非可选；垂直切片顺序；单作者不强制 [P]；implement 范围守卫 |
| `.specify/workflows/overlays/speckit/*` | 移除 `review-plan`；实现后加 `review-code` 独立确认门 |
| `.specify/workflows/overlays/bugfix/*` | 修复后加 `review-fix` 独立确认门 |
| `docs/guides/ai-coding-handoff.md` | 精简 A-B 交接、B 输入包/顺序、风险验证矩阵、short path |
| `docs/guides/spec-guide.md` | 指向新 guide 与 plan 交付合同 |
| `docs/guides/spec-kit-upgrade.md` | preset 0.3.0；更新 plan/tasks 本地 delta |

## 3. 不采纳

- 不重写 `constitution.md`；宪法 v7.0.0 保留。
- 不恢复 PO/Architect/Plan/Review-fix 多阶段制度；A0–A3 只是 A 的内部模式。
- 不手改 `.dsh/skills`；通过模板 append / preset / workflow overlay 覆盖。
- 不新增治理指标表；先用 3 个真实 change 观察。

## 4. Pilot

- 3 个 change：R2、R3、blocked。
- baseline：试点前最近 2 个 change（人工记录；无历史自动数据，首轮只观察）。
- 指标：time-to-first-code、time-to-outcome、outcome completion、B blocker rate、rework、escaped defects、AC verification coverage。
- 目标：time-to-first-code 更早、outcome completion 不下降、B 能发现 A 未发现的真实问题、合入后无新增严重缺陷。

## 5. 停止 / 回滚

- 停止：2 个 pilot 中 time-to-first-code 无改善，或 outcome completion 下降，或 escaped defects 增加，或 B blocker rate 下降但缺陷逃逸上升。
- 回滚：恢复 AGENTS v6.0.0 / review-task v3.0.0；移除两个 workflow overlay；恢复 plan/tasks 模板与 preset 0.2.0；宪法不动。
- 回滚保留 git history；不改 Spec/AC。

## 6. 审批

- 2026-12-06 人类指示调整；执行层已落地。
- 宪法未改；本 change 不产生 Release；`release_status: NOT RELEASE`。

## 7. 未验证 / 后续

- GitHub Rulesets/分支保护未确认（查询受限）；需在仓库设置核实 main 必需检查、独立审查、R3 合入条件。
- CI 的 `lint-new` 在首次 push（`github.event.before` 为全零）会退出 2；建议单独修 CI 的 `BASE_SHA` 回退，不在本治理包内。
- 3-change pilot 尚未开始；baseline 与首批指标待记录。
- A-Preflight 试点见 [`GOV-A-PREFLIGHT-01`](../GOV-A-PREFLIGHT-01/README.md)；**2026-12-09 更新**：仅 R3 高风险最小版写入 AGENTS §5（[GOV-AUTHOR-QUALITY-03](../GOV-AUTHOR-QUALITY-03/README.md)），完整试点仍暂停。
