# MAPPING — 归档 v3 prompts → v4.1 modes

> `prompt/*` 现在是停用桩；真实内容在 `docs/archive/2026-11-27-governance/prompt/`。
> 本表说明哪些内容被 mode card 复用、哪些必须丢弃/改写。

| 归档 prompt | v4.1 对应 | 复用 | 必须改写/丢弃 |
|---|---|---|---|
| `Product-Owner.md` | A1 PO mode | 业务边界、AC、状态所有权、不写实现 | L0/L1/L2 分级；EARS 改为现行允许的可判定语法；加非目标/未决 |
| `System-Architect.md` | A2 Architect mode | ADR、状态机、5 崩溃窗口、假设、不写代码 | L1/L2 分级；改为机制/契约边界 |
| `Developer.md` | A3 Implement（Developer）mode | 契约边界、反妥协、测试/证据、先难后易 | L0/L1/L2；改为 plan/tasks + HEAD 证据 + hardening backlog |
| `Reviewer.md` | B Reviewer mode | 有范围 PASS/FAIL、不给补丁、AC 状态 | 合并进 `review-task.md` 当前版本（v1.3；v1.4-draft 批准后）；不再单独维护 prompt |
| `Lead.md` | 无 mode | 编排/路由思想 | v4.1 没有 Lead 角色；由作者/人类承担，不复活 |
| `Quality-Checker.md` | 无独立 mode | 红队题库/五窗口 | QC 角色已并入"作者自检 + B 审查"；不复活 |

## L0/L1/L2 → R0–R3

- 旧 prompt 里的 L0/L1/L2 是**变更分级**；v4.1 用 R0–R3 表示**审查强度**，不是同一概念。
- Mode card 不重新引入 L 级；A 不自行声明 R 层（由任务书声明，B 可升级）。
- 旧文档里的 "QC/Lead/线程" 不再作为 mode；不要为了兼容旧 prompt 恢复这些角色。

## 复用时必须保留的硬边界

1. **PO 不写实现**；**Architect 不写代码/业务**；**Developer 不改 Spec/ADR**；**Reviewer 不改代码/正文**。
2. **可判定 AC**（EARS 或现行 Spec 允许的 GWT/FR/SC）；**状态所有权唯一**；**5 崩溃窗口 + 恢复所有者**。
3. **不给补丁**；**不用局部锁/if 掩盖设计问题**。
4. **证据绑定 HEAD**；**独立 oracle**；**known limitation 有 owner/expiry/INV**。

## 不要复活

- `prompt/` 的 6 个桩文件：保持停用；不新增角色 prompt 文件。
- 旧 "Lead/QC/Thread" 机制：v4.1 已收敛；A-B 只做 mode，不恢复旧角色。
- L0/L1/L2 分级：不回到旧模型；需要轻量审查时用 R0/R1。
