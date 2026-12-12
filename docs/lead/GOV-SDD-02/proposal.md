# GOV-SDD-02 — Clarify / author self-check / Verify mapping

| 项 | 值 |
|---|---|
| change_id | `GOV-SDD-02` |
| 级别 | 治理（MINOR） |
| 人类决定 | **2026-12-12 direct landing**：人类指示“继续治理文件部分”；不试点，直接落地；人类批准后合入 |
| 影响 | AGENTS v6.5.1、review-task v3.5.1、`docs/guides/spec-guide.md` |
| owner | lead（治理维护）；人类批准 |

## 人类批准

- 2026-12-12 人类批准 **GOV-SDD-02**（顺序 2/2：GOV-SDD-01 → GOV-SDD-02）；
- direct landing，不试点；无 KL；批准对象为当前 head 的治理文本与本 proposal；
- 合入后按 proposal 的指标/停止条件观察，下一次 R3 change 试点记录。

## 目标

在 GOV-SDD-01 的 tasks/red seam 基础上，补齐三个缺口：

1. **Clarify**：R3 高风险在 Spec/ADR 后、契约 B 前，把未决的产品/状态/权限选择写成 `decisions/open_questions`；B 不能替代人类做选择。
2. **自检**：核心 seam 红测试先于实现；A-Preflight 之外，作者要跑两次/负例/race，unit/precheck-only 不能冒充 outcome。
3. **Verify**：代码 B 检查 AC→task→check 映射和真实 seam E2E；不把 `make verify` 当完整 CI。

## 指标（可观测）

1. R3 高风险 change 的 **Spec/ADR** 有 `clarify_decisions`（question/decision/owner/status/approved_by/date），无 `open` 进入契约 B，人类确认：目标 100%。
2. 核心 seam 红测试在首个生产代码 commit 前存在：至少 1 条；作者自检 + B 复跑。
3. 代码 B 的 AC→task→check 映射完整，真实 seam E2E 连续两次/负例/race：目标 100%。
4. 不增加 R2/普通 R3 负担：R2 不 Clarify；R2 出现未决/契约变更按 `review-task §2` 升 R3；非高风险 R3 由契约 B 处理，不强制 Clarify。

## 停止条件

- 若 Clarify 让 R3 普遍超 4 turn，或连续 2 个 change 仍出现“未决项拖到 B”，停用并回退。
- 若自检/Verify 变成重复跑全量 CI、成本高于收益，停止并要求缩范围。
- 与宪法 §II.9 证据最小冲突时，以宪法为准并回退。

## 回滚

- 回退 `AGENTS.md`/`review-task.md`/`spec-guide.md` 到 `9877981`；无 schema/迁移/生产数据影响。
- 已产生的 Clarify decisions/tasks 保留，仅停止新规则。

## KL / waiver

- 不试点，按人类 2026-12-12 direct landing；不设 KL。后续如选择试点，另立 `GOV-SDD-PILOT-02`。

## 验证

- B 审查三文件一致性、预算、与宪法 §I/§II/§III/§IV 关系；
- 人类批准 direct landing 后合入；
- 下一个 R3 change 用 Clarify/自检/Verify 规则做观察，不阻塞本次合入。
