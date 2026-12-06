---
description: "Task list template for feature implementation"
---

# Tasks: [FEATURE NAME]

**Input**: Design documents from `/specs/[###-feature-name]/`

**Prerequisites**: plan.md (required), spec.md (required), ADR (required for contract changes)

**Tests**: 行为变更必须有测试/验证任务；不得标 optional。纯文档/治理任务可写“无测试理由”。

**Organization**: 默认按**垂直切片**组织；只有 Spec 明确分多个 user story 时才按 story 分节。不要用 Setup/Foundational/Polish 制造空转阶段。

## 0. 与交付合同对齐

- `outcome`: [from plan.md]
- `done_when`: [from plan.md]
- `scope`: allowed / forbidden paths [from plan.md]
- 每个任务映射 AC/check；`follow_ups` 不生成任务；不把边角工作塞进本次。

## 1. Format

```text
- [ ] T001 [P?] [US?] Description with exact file path (AC-x; ADR: <id> §X | ADR: 无)
```

- **[P]**: 只在文件不同、无未完成依赖时使用；单作者不强制并行。
- **[US]**: 仅多 story 的 Spec 使用；单 outcome 变更省略。
- **AC**: 写在描述里，不新增一套状态。

## 2. 垂直切片模板（单 outcome 默认）

### Slice 1 — 最小可运行链路

**Goal**: 调用方能看到的最小可用路径；接口、接线、状态、依赖。

- [ ] T001 [接口/接线/状态] in `[path]` (AC-1; ADR: ...)
- [ ] T002 [依赖/迁移/配置] in `[path]` (AC-1; ADR: ...)

### Slice 2 — 行为验证

**Goal**: 先证明预期行为；测试可先行或与实现同步。

- [ ] T003 [正向行为测试] in `[test path]` (AC-1; ADR: ...)
- [ ] T004 [异常/负例/并发] in `[test path]` (AC-2; ADR: ...)

### Slice 3 — 业务实现

**Goal**: 完整调用与状态迁移；不做无关重构。

- [ ] T005 [业务实现] in `[path]` (AC-1; ADR: ...)
- [ ] T006 [错误处理/边界] in `[path]` (AC-2; ADR: ...)

### Slice 4 — 异常与恢复

**Goal**: 幂等、重试、超时、失败恢复（仅适用时）。

- [ ] T007 [恢复/补偿/幂等] in `[path]` (AC-3; ADR: ...)

### Slice 5 — 集成与验收

**Goal**: 调用方实际可用；check ref 可复跑。

- [ ] T008 [集成/E2E/契约检查] in `[path]` (AC-1..n; ADR: ...)
- [ ] T009 [runbook/ops 记录，仅本 outcome 需要] in `[path]` (AC-1..n; ADR: ...)

## 3. 多 Story（仅当 Spec 明确分 story）

### US1 — [Title] (Priority: P1)

- [ ] T010 [US1] [行为/实现/测试] in `[path]` (AC-1; ADR: ...)

### US2 — [Title] (Priority: P2)

- [ ] T011 [US2] [行为/实现/测试] in `[path]` (AC-2; ADR: ...)

> 多 story 时仍先完成一个可交付切片；不按“全部模型→全部服务→全部端点”横向铺开。

## 4. Dependencies & Execution

- 依赖顺序：Slice 1 → Slice 2/3（可交错）→ Slice 4 → Slice 5。
- 同一文件的任务串行；不要为了 [P] 强行并行。
- 每轮至少推进一个代码/测试/接线任务；连续两轮只有文档/清单 → 停。
- 行为变更的测试必须先失败或与实现同步，不允许事后补一个只证明“能跑”的测试。

## 5. Notes

- 不生成 follow-up 任务；`follow_ups` 只记录，不做。
- 不创建/扩展 ignore 文件，不整理目录，不做无关重构；发现即记 follow-up。
- 不把 plan/tasks 当独立 PASS；实现后仍需代码 B。
- 不把 `research.md`/`data-model.md`/`contracts/` 当规范输入；冲突以 Spec/ADR 为准。
- 任务描述必须让另一个执行者无需聊天记录即可完成。
