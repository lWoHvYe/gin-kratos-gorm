# GOV-DELIVERY-01 — 交付合同重写（二确认版，R3 审查中）

| 项 | 值 |
|---|---|
| 状态 | 二确认版；已送 R3（2026-12-04）；live 未改 |
| base | 6a8347f |
| 版本 | 宪法 v6.2.0 -> **v7.0.0**；AGENTS v5.2.0 -> **v6.0.0**；review-task v2.2.0 -> **v3.0.0** |
| 原因 | v5.1 作者门/DoD + v5.2 阶段链/执行完整性，规则越来越多但都是作者自证；作者用边角任务冒充推进，十几轮无主线 |
| 目标 | 减自证、加约束：WIP=1、outcome、时间盒、独立 diff 审计、follow-up 不计进度、2-FAIL 人类裁决 |

## 1. 删除（形式化/自证）

| 删除项 | 原因 |
|---|---|
| 作者门 5/9 项 + `docs/guides/author-check.md` | 作者自检，无独立验证；与 plan/代码 B 重复；可用文档/边角测试满足 |
| `Architect` 阶段名 | 无角色/无独立产物；架构本来就该在 ADR |
| `Plan` / `Review-fix` 阶段名 | plan 是一页输入，不是 gate；review-fix 属于代码 B |
| v5.1 DoD 6 项 | 与 AC/代码 B 重复 |
| `if-else ≥2 先停` 自动规则 | 按数量触发，导致过度设计；改为 B 判断是否打补丁 |
| 未自动化指标表（fact/design/implementation、半接线时长等） | 没采集就是形式；只保留 Release 可选指标 |
| “flag=false 一律不算完成” | 安全暗发布是合法切片；改为“半接线线上可达不算完成” |

## 2. 保留

- R0–R3/G0–G2、独立 B、AC check ref、单一写者、迁移/回滚、证据最小化、防绕过、fact/design/implementation 分类、`1 B=初次+修复验证`。
- 2-FAIL 停止（但改为人类一 turn 裁决，重开最多 1 次）。

## 3. 新增（约束，不是自证）

| 新增 | 机制 |
|---|---|
| WIP=1 | 一个作者一个 active change；一个 change 一个 outcome；只有 blocker 可插队 |
| Outcome | plan 写 outcome/done_when/deadline/blockers/follow_ups；不新增 `mainline_status` |
| 时间盒 | R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；R2 连续 2 turn 无代码/测试 → 停；R3 超 3 turn 未出 caller switch → 人类；任何 2 turn 只有边角 → 停 |
| 独立 diff 审计 | lead/人类每 1–2 turn 只看 diff 是否有 outcome；连续 2 turn 边角 → 停 |
| follow-up | 记录但不做、不计进度；主线完成前不做 |
| change size cap | >2 服务/3 AC 组 → 拆 |
| 暗发布 | 默认关、无用户路径、下一批切换允许；半接线线上可达 FAIL |
| review must-fix | blocker 标 must-fix-now/follow-up；只有 must-fix 阻断；扩范围须写“阻塞 outcome” |
| 2-FAIL | 人类一 turn 裁决；重开最多 1 次 |
| 补回 | KL/豁免、Gate writer、不得静默掩盖、blocker 三类、R3 高风险 plan 控制 |

## 4. 为什么不是 Mainline Lock

- Mainline 由作者定义，会被优化成新 checkbox；
- 本方案 outcome 由调用方/AC 定义，审计靠 diff，不靠自报；
- 不新增 `mainline_status`；只加 WIP、时间盒、审计。

## 5. 风险

| 风险 | 缓解 |
|---|---|
| WIP=1 被绕成多个小 change | change size cap + outcome 必须调用方可见 |
| 时间盒导致草率 | 只对 R2/R3 普通；高风险仍 2 B；停不是放行 |
| 审计依赖 lead/人类 | 每 1–2 turn 只看 diff，成本低；连续边角即停 |
| 暗发布被滥用 | 默认关、无用户路径、下一批切换；线上可达不算完成 |
| 2-FAIL 人类延迟 | 一 turn 内裁决；超时默认停/缩范围 |
| 删作者门导致漏模型 | 模型/迁移/旧路径/E2E 仍在 plan/契约 B/代码 B |

## 6. 迁移

1. 人类已确认二确认版；2026-12-04 已送独立 R3 审查。
2. PASS 后替换 live 三件套；`author-check.md` 标 retired/删除。
3. 按 `GUIDE-CONSOLIDATION.md` 删除/合并 guides；不新增 `delivery-contract.md`。
4. 现有 change 的 plan/tasks 不改写，只在下一 change 使用新四行；in-flight 不切换。
5. 试点 3 个 change（R2、R3、blocked），记录 turns/time-to-first-code/time-to-outcome/边角占比；无改善则回滚。

## 6.1 指标 baseline / owner / stop

| 项 | 值 |
|---|---|
| baseline | 当前 v6.2/v5.2/v2.2 治理；试点前 2 个 change 记录 turns/time-to-first-code 作基线；无历史自动数据，首轮只观察 |
| 目标 | R2 中位 turns ≤2；R3 ≤4；连续边角 turns ≤1；R2 time-to-first-code ≤1 turn；无 review FAIL 率上升 |
| owner | lead（指标采集/周报）；human（停止/回滚裁决） |
| 停止 | 2 个 pilot 中 R2 中位 >2 turns，或边角 turn >50%，或 review FAIL 率高于 baseline → 停用新规 |
| 回滚 | 恢复 v6.2.0/v5.2.0/v2.2.0；保留 git history；不改 Spec/AC |

## 7. 审批

- 二确认版：人类已确认；
- 送审：2026-12-04 已送独立 R3；
- 批准后：人类一次性批准三件套；release_status 仍 NOT RELEASE。
