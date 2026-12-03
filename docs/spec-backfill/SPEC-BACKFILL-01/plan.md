# SPEC-BACKFILL-01 — 模块化 Spec 回填 pilot

| 项 | 值 |
|---|---|
| 级别 | R2（治理/文档，不改行为） |
| 批准 | 人类 2026-12-02 批准 SPEC-0004/0005 v1.0.0 作为 backfill baseline；不是 Release |
| 目标 | 用 seckill（高风险）+ catalog（中风险）验证“模块 Spec 回填”成本/质量；不一次性全仓 |
| 依据 | `docs/guides/spec-backfill.md`；AGENTS v5.1.0.0.0；宪法 v6.1.0.0.0 |
| 产物 | `specs/0004-seckill/spec.md`、`specs/0005-catalog/spec.md`（as-is + AC + owner/未知项）；本 plan/tasks |
| 不做 | 不改代码/AC 状态；不补 order/payment 等已覆盖模块；不把 evidence/review 提交 |

## 1. 范围

- **seckill**：`internal/services/seckill/**`；库存预留/发布/过期/DLQ/对账；不覆盖 order/payment 全链路。
- **catalog**：`internal/services/catalog/**`；商品/SKU 读模型/游标/库存投影消费；不覆盖 inventory 写入。
- 每个模块一个 owner；边界/上下游/非目标写清。

## 2. 输出

- 模块 Spec：目标/非目标、行为、AC、状态所有权、接口/错误、异常/恢复、兼容/回滚、known gaps、ADR 链接或“无 ADR + 理由”、`backfilled` 标记。
- AC：可判定；每条 check ref（test/contract/metric/oracle）；无测试标 `未验证`。
- ADR：只在不可逆/跨服务/迁移/状态机/技术选型时写；否则明确“无 ADR + 理由”。
- 审查：契约 B（只审 Spec/ADR，不审实现）。
- 成本记录：discovery/spec/review 实际耗时 vs 估算。

## 3. 估算

| 模块 | discovery | spec | 契约 B | 合计 |
|---|---:|---:|---:|---:|
| seckill | 2–3h | 2–3h | 1–2h | 0.5–1.5 人日 |
| catalog | 1–2h | 1–2h | 1h | 0.5–1 人日 |

## 4. 退出/停止

- 退出：两份 Spec 契约 B PASS；AC 均有 check ref 或标未验证；未知项有 owner/expiry；成本记录完整。
- 停止：耗时 >2x；>30% AC 无 check ref 且无 owner/expiry；Spec 变代码 walkthrough；找不到 owner；第一次 change 仍需重写 Spec。

## 5. 风险

| 风险 | 缓解 |
|---|---|
| 模块边界与代码目录不一致 | 以变更边界/owner 为准；必要时拆子模块 |
| 回填成代码说明书 | 只写 must-be-true；AC 可判定；不写 walkthrough |
| ADR 无历史理由 | 标 `inferred/unknown`；不编造 |
| 双权威（与 SPEC-0002 冲突） | 两个 pilot 均无 active Spec；不与 0002 重叠 |
| 文档漂移 | owner + change 同步 + 季度抽样 |
