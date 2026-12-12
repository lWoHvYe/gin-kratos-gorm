# GOV-SDD-01 — R3 tasks / red seam / design-FAIL freeze

| 项 | 值 |
|---|---|
| change_id | `GOV-SDD-01` |
| 级别 | 治理（MINOR） |
| 人类决定 | **2026-12-12 direct landing**：人类指示“先做治理调整，之后同样提审”；不试点，按宪法 §IV.15 直接落地；人类批准后合入 |
| 影响 | AGENTS v6.5.0、review-task v3.5.0、`docs/guides/spec-guide.md` |
| owner | lead（治理维护）；人类批准 |

## 人类批准

- 2026-12-12 人类批准 **GOV-SDD-01**（顺序 1/2：GOV-SDD-01 → GOV-SDD-02）；
- direct landing，不试点；无 KL；批准对象为当前 head 的治理文本与本 proposal；
- 合入后按 proposal 的指标/停止条件观察，下一次 R3 change 试点记录。

## 目标

修复 AC-61 暴露的执行层问题：Spec/ADR/契约 B 存在，但没有 R3 tasks、没有先红的核心 seam 测试、代码 B 的 design FAIL 被逐条补丁消化。目标不是增加 ceremony，而是让 R3 高风险在**代码前**有可验收任务和核心 seam 证据。

## 指标（可观测）

1. R3 高风险 change 的 plan 目录存在 `tasks` 且每条含 `AC→check/依赖/红 seam/负例/退出`：目标 100%；由契约 B/代码 B 检。
2. 核心 seam E2E 在首个生产代码 commit 前存在并跑红：至少 1 条；作者 A-Preflight + B 复跑。
3. 代码 B 首个 `design` blocker 后，不再出现“同一 change 直接进入 B2–B8 逐条补丁”：0 个此类 change；违反即停/重计划。
4. 不增加 R2 负担：R2 仍一页 plan、无强制 tasks。

## 停止条件

- 若 2 个 R3 change 仍出现“先代码后 seam 测试”或“design FAIL 后逐条补丁”，停用该治理补丁，回退并重新设计流程。
- 若 tasks/red seam 导致 R3 时间盒普遍超 4 turn，或 human 判断收益低于成本，停止并要求缩范围。
- 若与宪法 §II.9（证据最小）冲突，以宪法为准并回退。

## 回滚

- 回退 `AGENTS.md`/`review-task.md`/`spec-guide.md` 到 `78aa38c` 版本；无 schema/迁移/生产数据影响。
- 已创建的历史 tasks/ADRs 不删除；仅停止新规则。

## KL / waiver

- 不试点，按人类 2026-12-12 direct landing；不设 KL。若后续选择试点，另立 `GOV-SDD-PILOT-01`。
- 本 change 不改变 AC/Release；AC-61 仍按原状态。

## 验证

- B 审查三文件一致性、预算、与宪法 §I/§II/§III/§IV 关系；
- 人类批准 direct landing 后合入；
- 下一个 R3 change 用新 tasks/red seam 规则做试点验证（观察项，不阻塞本次合入）。
