---
id: SPEC-0025
title: Seckill S4 自动对账与安全修复
status: draft
version: 0.1.0
updated_at: 2026-12-20
owner: lead
supersedes: []
superseded_by: null
adr: [0044]
change_id: SECKILL-S4-RECONCILE-01
---

# Feature Specification: Seckill S4 自动对账与安全修复

**Feature Branch**: `0025-seckill-reconcile-repair`  
**Created**: 2026-12-20  
**Status**: Draft  
**Input**: open-work P2-6 的 **Seckill S4 自动对账切片**；来源 [seckill-design §9.3](../../docs/seckill-design.md) 与现有 [SPEC-0004 seckill](../0004-seckill/spec.md)（AC-SECK-11 当前明确“只告警，不自动修”）。

## 0. 目标 / 非目标

**目标**

- 把 Seckill 当前 report-only 的库存对账变成**有界、可观测、幂等的自动修复**：Redis admission mirror 与 Inventory 的 `seckill_stocks.available` 发生不一致时，先报告；按 Clarify Q1 A，只修“Redis 高于 DB available”的危险方向并 CAS 调低为 available，Redis 低于 available 只报告。
- 修复不能造成超卖、重复释放或掩盖 Inventory 的 bucket 不变量破坏；所有修复结果可追踪。

**非目标**

- 不把 Seckill 变成库存权威：DB `seckill_stocks` / `seckill_stock_ledger` 仍归 Inventory，Seckill 只在合法条件下修 Redis mirror。
- 不改资格过期、DLQ replay、准入 Lua、下单 worker 的正常路径；不覆盖 S4 的 WAF、容量、k6、HA/Ambient、runbook。
- 不自动修复 Inventory 的 `total = available + held + sold` 破坏；Redis stock key 明确缺失时仅按 Clarify Q2 B 从 DB available 重建该 stock key，其他 Redis 镜像（meta/users/tokens）和资格不重建；Redis 读取错误/不可用仍只报告并等下一轮。
- 不覆盖多仓秒杀、非 READY/ACTIVE 活动、legacy 数据回填。

## 1. 背景与当前缺口

`SPEC-0004` §3.4 和 AC-SECK-11 规定：对账只比较 Inventory 不变量及 Redis stock 与 Inventory available，差异只告警、不自动修；`docs/seckill-design.md` §9.3 的目标则是 report-first 的低频 reconciler：先告警，再以 ledger/审计记录与告警修复，并由 DB advisory lock 或 Kubernetes Lease 保证单 leader。

当前 `internal/services/seckill/reconcile.go` 的 `reconcileOnce`：
- 扫描 READY/ACTIVE 活动，检查 `total = available + held + sold`；
- 读 Redis `seckill:{id}:stock` 并与 available 比较，只记 metric/log；
- Redis key 不存在或读取失败时直接跳过；
- 无任何写回/修复、无 leader lock、无 durable 修复记录、无直接测试。

本 Spec 选择 S4 的“自动对账/修复”作为独立垂直切片，而不是把整个 S4（WAF/HA/k6/runbook）塞入一个 change。它必须修改 SPEC-0004 AC-SECK-11 的“不自动修”契约；不能留下两套相互矛盾的口径。

## 2. 行为要求

1. **报告先于修复**：发现固定 `activity_id` 的 Redis stock 与 Inventory available 不一致时，必须先产生可观测报告（现有 `SeckillReconcileMismatch` metric + 带 activity/observed/target/reason 的日志），并按 Clarify Q4 A 先成功写入 Seckill-owned durable attempt record；两者都成功后才能进入 Redis 写。durable 记录写失败则不修 Redis，留待下一周期。不得无报告静默改 Redis。
2. **权威与边界**：只允许把 Redis stock 写为 Inventory 当次读取的 `available`；不得改 `seckill_stocks`、正常 `inventory_stocks` 或 `seckill_stock_ledger`；不得调用 ReleaseSeckillStock/HoldSeckillStock 改变库存状态。
3. **安全前置（已有 key）**：DB bucket `total = available + held + sold` 且活动为 READY/ACTIVE、目标 key 存在且 Redis > available 时，才允许进入 CAS 修复；旧值等于或低于 available 只报告（Q1 A）；key 明确缺失走 §2 第 9 条 的 stock-only 重建。
4. **CAS 写入**：读取 Redis 观测值后，写回必须仅当当前 Redis 值仍等于观测值；如果拿到锁后/写前因 admission 或其他 reconciler 改变，则放弃本次写入并留待下一周期。成功修复后直接读回须等于 DB available。只允许 `Redis > DB available → 调低到 available`（Q1 A）；不允许在 Redis 低于 available 时自动加库存。
5. **并发/leader**：按 Clarify Q3 A，使用 MySQL advisory/named lock 单 leader；拿不到锁则跳过；同一活动/周期的修复由 leader + per-write Redis Lua CAS 保护，不能产生两个成功修复或覆盖非法值。不采用 Kubernetes Lease 或 ad-hoc Redis lock。
6. **幂等与恢复**：重复运行同一观测不产生重复修复副作用；durable attempt record 记录每次真实尝试的结果（成功/失败/CAS 放弃）；Redis 写失败/超时只记录失败并留待下一周期重试，不回滚 DB。下一周期能重新判断。
7. **失败关闭**：Redis 读取错误/不可用、Inventory 读取失败、READY/ACTIVE 状态不符、bucket 不变量破坏、未知/缺失 Inventory stock bucket：报告或跳过，**不写 Redis**。唯一例外是 Q2 B 的“Redis key 明确缺失”stock-only 重建（§2 第 9 条）。
8. **兼容**：normal admission/expiry/DLQ 的 Redis/DB 行为不回归；本 change 不改 `SPEC-0004` 的其他 AC。对 AC-SECK-11 的替代口径要在 Release record 写清，不能双权威。
9. **缺失 key 的 stock-only 重建（Q2 B）**：仅当 Redis 明确返回 key 缺失（`redis.Nil`；连接/读取错误不算）、活动为 READY/ACTIVE、DB bucket 不变量成立、metric/log 已产生且 durable attempt record 已成功写入时，才可从 Inventory available 创建 `seckill:{id}:stock` key；写后读回必须等于 available。只重建 stock key：**不**改 meta/users/tokens 或资格；若该 key 已被其他写者创建则不覆盖并放弃本次写入；TTL 按现有 warmup 规则。meta 不存在时不创建 meta，admission 仍 fail-closed；读取错误不做写。

## 3. AC（待 Review）

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-AC-1 对 READY/ACTIVE 的 Redis↔Inventory available 差异先报告（metric+log，含 activity/observed/target）并写入 durable attempt record，记录成功前不写 Redis（Q4 A） | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-2 健康 bucket 下，CAS 成功把 Redis stock 校正为 DB available，读回相等；DB bucket/ledger 不变 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-3 观测后 Redis 值被改变时，本次修复放弃并记录，下一周期可重新观测；不覆盖、不超卖 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-4 多 reconciler 并发时仅一个成功修复；bucket/Redis 最终一致且不重复副作用 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-5 Redis 读取错误/不可用、Inventory 读取失败、bucket invariant 破坏、非 READY/ACTIVE、未知/缺失 Inventory stock bucket：只报告或跳过，不写 Redis/DB；不重建其他镜像 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-6 重复周期/失败重试幂等；durable audit 与 metric/log 可区分 mismatch、修复成功/失败/CAS 放弃；无额外库存释放 | 未验证 | test / metric | 待新增（见 §7 AC→check） | — |
| SECK-AC-7 Redis key 明确缺失时按 Q2 B 只重建 stock key（TTL 同 warmup、不覆盖并发创建的 key、不重建 meta/users/tokens/资格），读回等于 DB available；缺 meta 仍 fail-closed | 未验证 | test | 待新增（见 §7 AC→check） | — |

## 4. 状态所有权

| 状态/动作 | 唯一写入方 | 约束 |
|---|---|---|
| `seckill_stocks` / `seckill_stock_ledger` / 正常库存 | Inventory | Seckill 不直接写；由既有 RPC 管理；本 change 不改其数值 |
| Redis `seckill:{id}:stock` | Seckill | admission mirror；本 change 只能按 Q1/Q3 用 CAS 调低，或在 Q2 B key 明确缺失时 stock-only 重建；不改其他镜像 |
| reconciliation report / repair record | Seckill | 按 Q4 A：durable attempt record 先于 Redis CAS；另含 metric/log；不写 Inventory ledger |
| `seckill_activities` / 资格 | Seckill | 不改状态机或资格转换 |

## 5. 异常 / 恢复 / 兼容

- Redis 读取错误/不可用：fail-closed；不写 Redis、不创建 key；只告警/下一周期重试。Redis key 明确缺失：按 Q2 B 只重建 stock key（§2 第 9 条），不改其他镜像/资格，不把缺失当 unlimited/0。
- Inventory RPC/DB 读取失败：不比较、不修复；记录未覆盖，保留原值。
- DB bucket 不变量破坏：只报告给人工/告警；不自动改任何库存 bucket/ledger。
- 修复写入后读回不一致：记录失败，不清空观测；下一周期重新判断；不能重复释放库存。
- 多副本并发：按 Q3 A/ADR-0044 的 MySQL advisory/named lock 单 leader + per-write CAS；不能依赖无锁读后写。
- 回滚/开关：按 Q5 A，全局开关默认关闭，显式 opt-in 才开启，范围限 READY/ACTIVE；关闭开关回到 report-only，DB bucket/ledger 不变。

## 6. Clarify decisions（2026-12-20 human 已确认；Q1–Q5 closed）

| question | decision | owner | status(open/closed) | approved_by | date |
|---|---|---|---|---|---|
| Q1 自动修复的方向/范围：只修 Redis mirror（DB bucket/ledger 不动）且只把 Redis > DB available 调低为 available（Redis 低于 available 只报告），还是双向修复（Redis < available 在有 in-flight/资格保护时加回）？ | A — 只向下修：Redis > DB available 时 CAS 调低为 available；Redis < available 只报告；不写 DB bucket/ledger/正常库存 | human | closed | human | 2026-12-20 |
| Q2 Redis stock key 缺失或读取失败时：本轮只报告并 fail-closed（不创建/重建 key、不重建资格），还是在本 change 从 DB 重建 stock key 或全套 Redis 镜像？ | B — 本 change 只从 DB available 重建 seckill:{id}:stock key，其余 meta/users/tokens 镜像不动 | human | closed | human | 2026-12-20 |
| Q3 多 reconciler 并发/leader：MySQL named/advisory lock + 每写 Redis CAS、仅 Redis CAS，还是 Kubernetes Lease + 每写 Redis CAS？ | A — MySQL advisory/named lock 单 leader（拿不到锁跳过）+ per-write Redis Lua CAS（仅当前值 == 观测值才写 available，保留原 TTL；缺/非法 TTL fail-closed；锁/CAS 失败留待下一周期）；不采用 ad-hoc Redis lock | human | closed | human | 2026-12-20 |
| Q4 修复审计：新增 Seckill-owned durable record（记录每次真实尝试：成功/失败/CAS 放弃）+ metric/log，还是只有 metric/log / 也写 Inventory ledger；且审计写入失败是否阻断 Redis 修复？ | A — 新增 Seckill-owned durable audit record + metric/log，覆盖每次真实尝试（成功/失败/CAS 放弃）；durable 写入成功是先于 Redis CAS 的强制前置，写失败则不修 Redis 并留待下一周期；不写 Inventory ledger | human | closed | human | 2026-12-20 |
| Q5 上线/回滚：默认开自动修复还是默认关闭/opt-in（含 dry-run 选项）；范围是否限 READY/ACTIVE 且关闭开关即回滚到 report-only？ | A — 全局开关默认关闭（opt-in 开启）；范围限 READY/ACTIVE；先 report-only 观察后开启自动修复；关闭开关即回滚到 report-only，DB bucket/ledger 不变 | human | closed | human | 2026-12-20 |

## 7. 备选、边界、验收与开工输入

### 7.1 不做 / 备选

- 不做“Redis 低于 DB 就自动加库存”的无条件 reset；会不会重开已使用库存须由权威 bucket 与活动状态确认。
- 不做“发现不变量破坏就自动调整 total/held/sold”的库存修复；这是 Inventory 所有权的账本异常，必须人工。
- 不把 Redis key 丢失当“从 DB 全量重建”的普通修复：按 Q2 B 只在 key 明确缺失时重建 stock key，不改 meta/users/tokens/资格；全量重建另案。
- 不改 S4 的 WAF/HA/load/runbook；`SECKILL-S4-RECONCILE-01` 只是一个垂直切片，不宣称 S4 全清。

### 7.2 Baseline impact / stop conditions

- 现有 `SPEC-0004` AC-SECK-11 和 §3.4：“只告警，不自动修”将被本 change 的批准版本替代；在本 change 批准前不得改原文本或声称已替代。
- 受影响的现有代码：`internal/services/seckill/reconcile.go` 的 `reconcileOnce`（当前无修复、无 leader、无测试）；`cmd/seckill/main.go` 当前每副本启动 `RunReconciler`（需要锁/leader）。
- 需要新增真实 Redis + MySQL 集成/并发/negative 测试；现有 `chaos_redis_test.go` 仅覆盖 admission 对 Redis 重启。不能把现有 `seckill-s*` 脚本当 unit outcome。
- **Stop conditions**：Redis 读取错误/不可用或 Inventory 无法确认权威值；DB bucket invariant 不成立；并发/CAS 无法确保不覆盖新 admission；生产历史数据不变量未验证；计划/路径或 AC 产生双权威。发生时停，不补丁式续写。
- `baseline` 以 implement 前捕获的 HEAD 为准；plan/tasks 若未提交，要么在 capture 前提交 `specs/0025-seckill-reconcile-repair/`，要么将其列入 `allowed_paths`（新 workflow 的 capture gate）。

### 7.3 AC→check（planned）

| AC | planned check |
|---|---|
| SECK-AC-1 | `reconcile` 单元/集成：差异日志+metric 与 durable attempt record 在 Redis 写前，记录失败则无写 |
| SECK-AC-2 | 真 Redis+MySQL：CAS 成功，读回等于 DB available，DB bucket/ledger 不变 |
| SECK-AC-3 | 在观测/写入间变更 Redis 的并发注入：修复放弃，下一周期重新观测 |
| SECK-AC-4 | 多 reconciler 并发（含 race）：仅一次成功，最终一致，DB 数值不变 |
| SECK-AC-5 | Redis 读取错/不变量破坏/非 READY/ACTIVE/缺 Inventory bucket：只报告，不写 Redis/DB |
| SECK-AC-6 | 重复周期、Redis 写失败重试、幂等、durable audit 与 metric/log 结果分类、无 stock release |
| SECK-AC-7 | key 明确缺失/read error 区分；仅 stock key 从 available 重建、TTL 同 warmup、不覆盖并发 key、不改 meta/users/tokens；缺 meta fail-closed |
| 回归 | 现有 admission/expiry/DLQ/正常 Redis warmup 测试保持；无产品行为改变 |

### 7.4 开工输入与工作流

- 目标 change_id：`SECKILL-S4-RECONCILE-01`；Spec 目录：`specs/0025-seckill-reconcile-repair/`。
- Author Pre-Contract Check：`.tmp/review/SECKILL-S4-RECONCILE-01/AUTHOR-PRECHECK.md`；在 contract B 前按模板填写。
- 使用 `gov-speckit` v0.3.0：`high_risk=true`、`contract_b_required=true`；Clarify 最终文本确认后才可 contract B；`human_spot_check` 仍待人类执行。
- 本轮不预判 AC 状态；AC 从「未验证」起，审查者写。

## 8. Contract / ADR linkage

- ADR-0044（proposed）：自动对账的锁、CAS、审计与 switch/rollback 设计；**本文件为 what/why，机制以 ADR 为准**。
- SPEC-0004 AC-SECK-11：待本 Spec/ADR 批准后由 Reviewer/Release record 写清替代关系；在此之前不修改原状态，不声称 AC 已验证。
- 请勿把 SPEC-0004 的已有“只告警”文本当成本 Spec 的阻碍；差异正是本 pilot 的契约变更。
