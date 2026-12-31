# 团队交付节奏（非 Spec Kit gate）

> 这不是 SDD 流程、角色或审批规则；只记录团队如何控制同时进行的工作量和超时。Spec Kit 原生质量门和 [high-risk-review.md](high-risk-review.md) 独立存在。

## 节奏

- 一个作者一个 active change；一个 change 一个 outcome。只做 outcome 和 blocker；follow-up 只记录，不顺手做。
- 时间盒是团队约定，不是额外 gate：普通变更 1–2 turn，高风险普通 2–3、上限 4；到上限或连续无代码/测试进展，人类决定继续、缩范围或停。
- 同一失败最多修复验证一次后请人类裁决；无裁决默认停或缩范围，不自动 reset。
- 暗发布默认关闭、无用户路径才可算阶段性完成；半接线线上可达不算完成。
- 首个设计类 blocker 要回 Spec/ADR 或 design 修正，不要用局部补丁继续堆实现。

这些约定不改变 Tasks 的验证责任、Review 的判断责任、Release 或人类批准；也不要求在 plan/spec/tasks 里填写 deadline、allowed_paths、2-FAIL 或类似字段。
