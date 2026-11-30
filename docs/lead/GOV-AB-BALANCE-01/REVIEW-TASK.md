# 审查任务书（一次送审，分开裁决）

> 人类 2026-11-30 决定：提案整体批准，draft 完成后**一起送审**，不按条拆轮次。下面三个 artifact 在同一审查会话中分开裁决，不互相替代。

## A. GOV-AB-BALANCE-01（治理，R3；人类授权 reset）

```text
change_id: GOV-AB-BALANCE-01; 级别: 治理变更; Spec/ADR: 无（治理变更；草案见 docs/lead/GOV-AB-BALANCE-01/draft/）
声称受影响的其他 Spec 的 AC: 无
base: f91d6666e8a1e8fae18838e689dca2e116af27f8; head: WORKTREE（draft 包；MANIFEST.sha256）
阶段: Spec
风险层: R3
```

**轮次**：人类 2026-11-30 按 2-FAIL 分类为“记录同步/实现错误”，授权修 `proposal.md:111` 与 C 背景并**重置 A 轮次**；本轮按 reset 1/2 审，不是第三版局部补丁。

**审查对象**：
- `draft/constitution.v5.0.0.md`
- `draft/AGENTS.v4.4.0.md`
- `draft/review-task.v1.6.0.md`
- `proposal.md`（背景/冲突裁决/指标/回滚）
- `MODEL.md`（模型表/invariant map/矛盾清单/可达性）
- `BASELINE.md`（预落地 baseline）
- `SELF-CHECK.md`（作者自检，不是证据）
- `HUMAN-DECISION.md`（人类会话决定记录；只证明方向/合并送审，不是落地批准）

**必须核**：
- 目标/非目标是否完整；C1–C4、C7、C8 是否与现行宪法/AGENTS/review-task 冲突；冲突裁决是否保留了更优的一方。
- 宪法 9 的下限是否真的保留；C3 是否仍允许审查者无限扩范围。
- C2/C3 对 blocker/change_id 的处理是否还有绕过路径。
- C4“触及/未覆盖/负例”是否可判定；C1 退回是否真的不计轮。
- C7 的组级冻结/部分通过是否仍可能自动放行；C7 是 MINOR 还是 MAJOR。
- 指标/停止条件是否有 baseline；没有 baseline 时是否仍会被当成硬停止。
- 行数是否 ≤ 预算；AGENTS 125 是否已到上限。
- 每条新句能否映射到模型表；是否存在“谁授权谁”的循环（尤其 C7 与本次打包）。
- 人类 2026-11-30 的方向批准是否足以支持“合并送审”；若不足，指出缺什么。

## B. LINT-BASELINE-01（实现，R2，plan）— 人类已批准工具变更，R2 round 2

```text
change_id: LINT-BASELINE-01; 级别: 实现变更; Spec/ADR: 无（人类 2026-11-30 书面工具变更决定；见 HUMAN-DECISION.md §4、C5-LINT-PLAN.md）
声称受影响的其他 Spec 的 AC: 无
base: f91d6666e8a1e8fae18838e689dca2e116af27f8; head: WORKTREE（C5-LINT-PLAN.md；MANIFEST.sha256）
阶段: Spec（plan，无代码）
风险层: R2
```

**状态**：人类 2026-11-30 已批准为工具变更；本轮按 R2 round 2 审 plan。重点核 B-B2（基线/新命中可复跑）、B-B3（未决收口）、B-B4（不再依赖 draft A）。

**必须核**：
- 人类工具变更决定是否足够（HUMAN-DECISION §4）；是否已不依赖未批准的 draft A。
- 基线/新命中口径是否可复跑；是否会用总命中数噪声阻断。
- 版本/config/CI/回滚是否足够具体。
- 是否把 C5 混进治理包（应独立）。

## C. GOV-AB-SYNC-01（非规范同步，R0）

```text
change_id: GOV-AB-SYNC-01; 级别: 治理变更（非规范同步）; Spec/ADR: 无
声称受影响的其他 Spec 的 AC: 无
base: f91d6666e8a1e8fae18838e689dca2e116af27f8; head: WORKTREE（C6-SYNC.md；MANIFEST.sha256）
阶段: Spec
风险层: R0
```

**审查对象**：`C6-SYNC.md`。**R0 1/1 已用**；本轮只核 4 个 blocker 的修复，不再开新轮；最终由人类裁决。

**必须核**：
- 是否只改非规范文件；是否暗改 AGENTS §5/证据路径政策。
- 行号/替换文本是否与当前 live 文件对得上；`checklists/README.md` 是否被误改。
- `review-protocol.md` 归档后的引用是否收口。
- 是否有与 C1–C4/C7/C8 相反或过期的表述。

## 输出要求

- 每个 change_id 分开给：报告头（change_id/级别/阶段/风险层/base/head/审查者/裁决/轮次/未覆盖/release_status）+ PASS/SCOPED-PASS/FAIL + 问题（带 `文件:行号`）+ AC 位移（治理变更写“无”）+ review_scope。
- 先独立建模型/事实，再读作者材料；作者自述不是证据。
- 一次给全 blocker；不给补丁；设计缺口回 Spec/ADR。
- 不按条拆轮次；三个 artifact 同一次审查，但裁决分开。
- 不审 mode/gate 是否存在；只审 artifacts/证据。
- 报告写到 `docs/lead/GOV-AB-BALANCE-01/REVIEW.md`；不改 live 台账/规范/代码。
- 本轮：A 给 round 2 裁决；C 只核 4 个 blocker 是否关闭并给人类建议（不主张新 R0 轮次）；B withdrawn，不裁决。
- Spec 阶段不要求已提交 HEAD（宪法 11）；base/head 只用于变更绑定，`head` 用 WORKTREE + `MANIFEST.sha256`。
