# SELF-CHECK — GOV-DELIVERY-01（R3 审查版）

| 项 | 值 |
|---|---|
| 阶段 | R3 审查版；作者自检；不是独立审查 |
| base | 6a8347f |
| live | 未改 |

## 1. 行数

| 文件 | 行数 / 预算 |
|---|---|
| constitution.v7.0.0 | 66 / ≤75 |
| AGENTS.v6.0.0 | 91 / ≤100 |
| review-task.v3.0.0 | 60 / ≤65 |

## 2. 一致性

- 三件套都删除作者门/阶段链/DoD/if-else 自动停/未自动化指标；补回 KL/豁免、Gate writer、不得静默掩盖、blocker 三类、R3 高风险 plan 控制。
- WIP=1、outcome、时间盒、非作者 diff 审计、follow-up、暗发布、2-FAIL 人类裁决在宪法 21、AGENTS §8、review-task §3/§4/§7 一致；KL/豁免、Gate writer、blocker 三类已补回。
- 无新增角色/状态；outcome 是 plan 字段；无 `mainline_status`。
- R0–R3/G0–G2、独立 B、AC check ref、单一写者、迁移/回滚、证据最小化保留。
- 未改 live/Spec/AC。

## 3. 已知风险

| # | 风险 | owner/expiry |
|---|---|---|
| 1 | 时间盒/审计依赖 lead/人类执行 | lead / 2026-12-31 |
| 2 | 暗发布/change size 的边界需 B 判断 | lead / 2026-12-31 |
| 3 | 旧 author-check 需标记 retired | lead / 2026-12-31 |

## 4. 下一步

人类确认初版 → 送独立 R3 → PASS 后替换 live。
