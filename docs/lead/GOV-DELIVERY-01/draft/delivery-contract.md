# Delivery Contract（非规范；v7 草案）

## 1. Plan 四行

每个 change 的 plan 只写：

```text
outcome: <调用方可见结果 / 一条 AC>
done_when: <命令/测试/切换>
deadline: <turn/时间>
blockers: <阻塞 outcome 的>
follow_ups: <记录但不做：索引/格式/补充文档/边角测试/额外重构>
```

- outcome 不能是 docs/index/format/边角测试；
- outcome 必须能被 diff/命令验证；
- outcome 改变 = 人类重新确认，不能静默扩缩。

## 2. WIP=1

- 一个作者同时只有一个 active change；
- 只有 blocker 可插队，且须写“阻塞哪个 outcome”；
- follow-up 记录，不做，不计进度。

## 3. 时间盒

| 变更 | 目标 | 停 |
|---|---:|---|
| R0/R1 | 1 turn | 1 turn 后交付 |
| R2 | 1–2 turn | 第 2 turn 无代码/测试 → 停 |
| R3 | 2–3 turn | 第 4 turn 无 caller switch → 人类 |
| R2 | 1–2 turn | 连续 2 turn 无代码/测试 → 停 |
| 任意 | — | 连续 2 turn 只有 docs/index/format/边角 → 停 |

“停”= 停下交人类/lead；不是再做一轮边角。

## 4. 独立审计

Lead/人类每 1–2 turn 只看 diff：

- 是否有 outcome 相关代码/测试/接线？
- 还是只有 docs/index/format/边角测试/AC 文本？

连续 2 turn 只有边角 → 停。  
不看作者自报；不新增 `mainline_status` 字段。

## 5. 变更大小

- 一个 change 一个 vertical slice；
- 超过 2 个服务 / 3 个 AC 组 → 拆 change；
- 不允许一个 change 同时做“新账本 + 迁移 + 切调用方 + 删旧路径”。

## 6. 暗发布

允许：默认关、无用户路径、下一批切换。  
不允许：半接线但线上可达、flag 默认开但未完成、旧路径仍可写。

## 7. Review

- 契约 B：审 Spec/ADR/plan outcome；
- 代码 B：先判 outcome 是否在 diff；只有 docs/index/format/边角测试 → `OUTCOME_MISSING`；
- blocker 标 `must-fix-now` / `follow-up`；只有 must-fix 阻断；
- 扩大范围必须写“为何阻塞本 outcome”，否则进 follow-up。

## 8. 2-FAIL

2 次 FAIL → 人类一 turn 裁决：继续/缩范围/放弃/重开；重开最多 1 次；不得自动 reset 循环。

## 9. 已删除

作者门 5/9 项、Architect/Plan/Review-fix 阶段名、DoD 6 项、`if-else≥2` 自动停、未自动化指标表。  
模型/迁移/旧路径/E2E 仍属 R3 Spec/plan/代码 B 审查点，不是独立自证阶段。
