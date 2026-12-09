# GOV-AUTHOR-QUALITY-03 — R3 高风险最小 A-Preflight 提升

| 项 | 值 |
|---|---|
| 状态 | **ACTIVE（2026-12-09）**：仅 R3 高风险最小版进入 AGENTS §5；完整 A-Preflight 仍为非规范指南 |
| 批准 | 人类 2026-12-09 指令（任务书 `GOV-AUTHOR-QUALITY-03`；commit message 可复核） |
| base / head | `7cbc892` / `6da78c5 + 状态同步提交`（最终字节以包含本记录的提交及后续同步提交为准；`git log -- docs/lead/GOV-AUTHOR-QUALITY-03`） |
| 触发 | OPS-TOOL-S3B1/S4-2 的三轮审查：B1/B3 同一 public early-return 缝、B2 单 tx 测试无牙、D-24 三角漏检；均为 A 送 B 前可发现 |
| 范围 | AGENTS §5 一行：R3 高风险（资金/库存/权限/跨服务状态机/迁移）做最小 A-Preflight；review-task §3 同一失败类实例一次列全；author-verification 14–18 细节 |
| 非目标 | 不扩 R2/R0/R1；不新增角色/状态/审批门；不改宪法；不要求完整四层/模板；不提交 A-VERIFY |
| 关联 | [GOV-A-PREFLIGHT-01](../GOV-A-PREFLIGHT-01/README.md)（历史试点）、[GOV-AUTHOR-QUALITY-01](../GOV-AUTHOR-QUALITY-01/README.md)（完整设计）、[author-verification](../../guides/author-verification.md) |

## 1. 为什么部分提升

OPS-TOOL-S3B1 与 S4-2 暴露了三类可预防问题：

1. 抽事务/抽 public 入口后，DryRun/AlreadyReleased 的 commit/log 副作用回归；
2. 核心单 tx 不变量缺少“改错实现必须 FAIL”的测试；
3. 资金/权限三角（operator/authorizer/reviewer）未两两校验。

这些问题都不需要 B 的独立设计判断，A 用固定自检即可发现；但完整 A-Preflight 仍是试点、证据不足，因此只把**最小三检查**写入 AGENTS §5，不提升完整指南。

## 2. 指标

| 指标 | 基线 | 目标 |
|---|---|---|
| R3 高风险 change 在送 B 前完成最小 A-Preflight | 0（S3B1/S4-2 前） | 100%（后续 3 个 R3 高风险 change） |
| 首轮 B blocker 中 `author_preventable=yes` 的数量 | S3B1: 6、S4-2: 3（含同缝分轮） | 同类检查相关 blocker 降为 0 |
| A-Preflight 额外耗时 | 未测 | ≤1 turn/change；超时即停 |

## 3. 停止 / 回滚

- **停止**：连续 3 个 R3 高风险 change 未减少 `author_preventable=yes`，或 A-Preflight 持续 >1 turn/change、明显拖慢交付。
- **回滚**：删除 AGENTS §5 新行；恢复 review-task §3 类扫描限定句；author-verification §7/§8/§9 恢复试点/停止措辞；ai-coding-handoff §9 恢复“试点”；GOV-A-PREFLIGHT-01 / GOV-AUTHOR-QUALITY-01 / GOV-EXEC-BINDING-01 的 2026-12-09 状态行改回“暂停/未提升”；本记录标 SUPERSEDED，不删除。
- **回滚批准**：人类书面；不自动回滚。

## 4. 约束

- A-Preflight 是作者内部自检，不是 AGENTS §1 的“自审”；不替代 B、不产生 PASS/AC 状态、不提交 `.tmp` 底稿。
- 只强制最小三检查；完整四层、模板、冷读仍按需。
- review-task 的“同一失败类”限定在本次 diff/受影响 AC 内，不要求全仓/全 AC 穷举。

release_status: **NOT RELEASE**（治理记录，不是产品 Release）。
