# Implementation Plan: [FEATURE]

**Branch**: `[###-feature-name]` | **Date**: [DATE] | **Spec**: [link]

**Input**: Feature specification from `/specs/[###-feature-name]/spec.md`

**Note**: 本文件是本次变更的**交付合同**，不是设计文档。R2 控制在一页；R3 只加必要控制。R0/R1 不使用本模板。

**Short path（覆盖 `/speckit-plan` 上游默认）**: 默认不执行 Phase 0/1，不生成 `research.md`、`data-model.md`、`contracts/`、`quickstart.md`。R3 高风险且确需时再生成；这些文件是辅助，不是规范输入。若 skill 仍要求生成，按本 short path 跳过，并在 Completion Report 说明“按项目 short path 未生成”。

## 0. 交付合同（必填）

```yaml
change_id: [ID]
risk: R2 | R3
high_risk: false          # 仅 R3；true 时填 §3，B 按高风险核验

outcome: >
  [本次必须完成的、调用方或 AC 可见的真实结果，一句话]

done_when:
  - [可观察的完成判据；必须能映射到 AC 或可复跑检查]
  - [不要写“代码写完”“文档更新”这类过程判据]

scope:
  allowed_paths:
    - [本次允许改动的路径]
  forbidden_paths:
    - [明确不动的路径]

implementation:
  strategy: vertical-slice
  blockers: []
  follow_ups: []          # 只记录，不做，不计进度

deadline:
  timebox: 1-2 turns      # R2；R3 2-3、上限 4；到上限默认停/缩范围

verification:
  - ac: AC-1
    check: [test | contract | metric | oracle]
    ref: [test 路径 / 命令 / 指标]
    expected: PASS
  - negative: [行为变更至少一个异常/负例；没有写“为什么不需要”]
```

- `outcome` 必须调用方/AC 可见；只有文档、索引、格式或边角测试 → 不算完成。
- `done_when` 必须能落到 AC 或可复跑检查；不能只写“实现完成”。
- `follow_ups` 记录但不做；不得拆同一 outcome 规避时间盒。
- `allowed_paths` 之外不改；命中 `forbidden_paths` 即停。
- `blockers` 只写真正阻塞本 outcome 的事项；升 blocker 须人类/审查者书面确认。

## 1. Technical Context（仅 R3 高风险或确有需要；否则写“无”）

[语言/依赖/存储/测试/平台/约束；≤5 行。R2 通常写“无”。]

## 2. Constitution Check（一行）

[无冲突写“无”；有冲突列条款与处理。plan 不是独立 B 门，不以本行代替契约 B。]

## 3. R3 高风险追加（普通 R3 可写“无”）

- **baseline_impact**: [当前基线、受影响的相邻状态/调用方]
- **stop_conditions**: [出现什么就停，不继续扩范围]
- **AC → check**: [AC 编号 → 检查类型/引用]
- **状态所有权**: [唯一写入方]
- **迁移/回滚**: [窗口、回滚、移除]
- **相邻状态**: [哪些状态机/消费者会被触发]

## 4. 改动路径（只列本次会碰的）

```text
[path] — [why]
```

## 5. 实施顺序（垂直切片）

1. **最小可运行链路**：接口、接线、状态、依赖。
2. **行为验证**：测试/契约测试/负例；测试可先行或与实现同步。
3. **业务实现**：完整调用与状态迁移。
4. **异常与恢复**：幂等、并发、超时、失败恢复（适用时）。
5. **集成与验收**：运行实际检查，确认调用方可用。

## 6. 范围守卫

- 不生成/扩展 ignore 文件，不整理目录，不做无关重构；发现即记 `follow_ups`。
- 不把 follow-up 任务塞进本次 `tasks.md`；不开第二套分支掩盖缺陷。
- 不把 plan/tasks 当独立 PASS；代码 B 只看 outcome 是否在 diff。
- 证据默认不提交；放 `.tmp/review/<change_id>/` 或 PR/CI。

<!-- 下方由 preset append 注入 ADR Constraints；不要在本文件重复该表。 -->
