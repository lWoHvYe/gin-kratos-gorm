# GOV-DELIVERY-01 — 交付合同重写

| 项 | 值 |
|---|---|
| 状态 | 已批准并落地（2026-12-04）；live v7.0.0/v6.0.0/v3.0.0 |
| base | 6a8347f |
| 版本 | 宪法 v7.0.0、AGENTS v6.0.0、review-task v3.0.0 |
| 核心 | WIP=1、outcome、时间盒、独立 diff 审计、follow-up 不计进度、2-FAIL 人类裁决 |
| 删除 | 作者门 5/9、Architect/Plan/Review-fix 阶段、DoD 6 项、if-else≥2 自动停、未自动化指标 |

## 文件

- `proposal.md`：改什么/为什么/风险/迁移。
- `draft/constitution.v7.0.0.md`
- `draft/AGENTS.v6.0.0.md`
- `draft/review-task.v3.0.0.md`
- `SELF-CHECK.md`
- `GUIDE-CONSOLIDATION.md`
- `REVIEW-TASK.md`：R3 任务书（已送审）

## 边界

- live 已更新；2026-12-04 已送 R3 并批准。
- 不改任何 payment/AI Spec/AC。
- 不新增角色/状态；outcome 是 plan 字段，不是状态文件。
