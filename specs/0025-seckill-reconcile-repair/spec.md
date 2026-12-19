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

- 把 Seckill 当前 report-only 的库存对账变成**有界、可观测、幂等的自动修复**：Redis admission mirror 与 Inventory 的 `seckill_stocks.available` 发生不一致时，先报告，再在严格前置条件成立时把 Redis mirror 校正回 Inventory 权威值；自动修复方向须先由 Clarify Q1 定，初选只修“Redis 高于 DB available”的危险方向。
- 修复不能造成超卖、重复释放或掩盖 Inventory 的 bucket 不变量破坏；所有修复结果可追踪。

**非目标**

- 不把 Seckill 变成库存权威：DB `seckill_stocks` / `seckill_stock_ledger` 仍归 Inventory，Seckill 只在合法条件下修 Redis mirror。
- 不改资格过期、DLQ replay、准入 Lua、下单 worker 的正常路径；不覆盖 S4 的 WAF、容量、k6、HA/Ambient、runbook。
- 不自动修复 Inventory 的 `total = available + held + sold` 破坏，也不凭不明确的 Redis key 重建库存（均为报告/人工；是否/为何范围见 Clarify Q2）。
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

1. **报告先于修复**：发现固定 `activity_id` 的 Redis stock 与 Inventory available 不一致时，必须先产生可观测报告（现有 `SeckillReconcileMismatch` metric + 带 activity/observed/target/reason 的日志，另见 Clarify Q4 的 durable 记录）；不得无报告静默改 Redis。
2. **权威与边界**：只允许把 Redis stock 写为 Inventory 当次读取的 `available`；不得改 `seckill_stocks`、正常 `inventory_stocks` 或 `seckill_stock_ledger`；不得调用 ReleaseSeckillStock/HoldSeckillStock 改变库存状态。
3. **安全前置**：只有 DB bucket `total = available + held + sold` 且活动在 READY/ACTIVE、目标 key 存在时，才允许进入修复；不满足只报告，不猜测修复。
4. **CAS 写入**：读取 Redis 观测值后，写回必须仅当当前 Redis 值仍等于观测值；如果拿到锁后/写前因 admission 或其他 reconciler 改变，则放弃本次写入并留待下一周期。成功修复后直接读回须等于 DB available。**是否允许把 Redis 低于 available 的差异自动回升，由 Clarify Q1 定**；初选只允许“Redis > DB available → 调低到 available”，不允许在没有 in-flight/资格保护时自动加库存。
5. **并发/leader**：多个 reconciler（多副本或并发循环）中，同一活动/周期的修复由单 leader/锁保护，不能产生两个成功修复或覆盖非法值；给出实现机制的 ADR 决策（Clarify Q3）。
6. **幂等与恢复**：重复运行同一观测不产生重复副作用；Redis 写失败/超时只记录失败并留待下一周期重试，不回滚 DB。下一周期能重新判断。
7. **失败关闭**：Redis 缺失/不可用、Inventory 读取失败、READY 状态不符、bucket 不变量破坏、未知/缺失 stock bucket：报告或跳过，**不写 Redis**。
8. **兼容**：normal admission/expiry/DLQ 的 Redis/DB 行为不回归；本 change 不改 `SPEC-0004` 的其他 AC。对 AC-SECK-11 的替代口径要在 Release record 写清，不能双权威。

## 3. AC（待 Review）

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-AC-1 对 READY/ACTIVE 的 Redis↔Inventory available 差异先报告（metric+log，含 activity/observed/target），报告成立前不写 Redis | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-2 健康 bucket 下，CAS 成功把 Redis stock 校正为 DB available，读回相等；DB bucket/ledger 不变 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-3 观测后 Redis 值被改变时，本次修复放弃并记录，下一周期可重新观测；不覆盖、不超卖 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-4 多 reconciler 并发时仅一个成功修复；bucket/Redis 最终一致且不重复副作用 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-5 bucket invariant 破坏、Redis key 缺失/不可用、可用量未确认时只报告不修复；不重建 key/不误导 available | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-6 重复周期/失败重试幂等；指标与日志可区分 mismatch 与修复结果；无额外库存释放 | 未验证 | test / metric | 待新增（见 §7 AC→check） | — |

## 4. 状态所有权

| 状态/动作 | 唯一写入方 | 约束 |
|---|---|---|
| `seckill_stocks` / `seckill_stock_ledger` / 正常库存 | Inventory | Seckill 不直接写；由既有 RPC 管理；本 change 不改其数值 |
| Redis `seckill:{id}:stock` | Seckill | admission mirror；本 change 只能在所有前置成立后用 CAS 写为 DB available |
| reconciliation report / repair record | Seckill | 先报告后修复；具体 audit 形态由 Clarify Q4 定 |
| `seckill_activities` / 资格 | Seckill | 不改状态机或资格转换 |

## 5. 异常 / 恢复 / 兼容

- Redis 不可用或 key 不存在：fail-closed；不创建 key、不把缺 key 当 unlimited 或 0；只告警/下一周期重试。
- Inventory RPC/DB 读取失败：不比较、不修复；记录未覆盖，保留原值。
- DB bucket 不变量破坏：只报告给人工/告警；不自动改任何库存 bucket/ledger。
- 修复写入后读回不一致：记录失败，不清空观测；下一周期重新判断；不能重复释放库存。
- 多副本并发：单 leader/锁 + CAS（具体机制 ADR-0044 / Clarify Q3）；不能依赖无锁读后写。
- 回滚/开关：见 Clarify Q5；本 change 需要把从 report-only 到自动修复的切换条件与回滚记录清楚。

## 6. Clarify decisions（open；待 human 确认）

| question | decision (proposal) | owner | status(open/closed) | approved_by | date |
|---|---|---|---|---|---|
| Q1 自动修复的方向/范围：只修 Redis mirror（DB bucket/ledger 不动），且只修 **Redis > DB available** 的危险方向（Redis 低于 DB 只报告）？还是双向（Redis < DB 时另需 in-flight/资格保护）？ | 初选：只向下修 Redis（高于 available 才调低）；DB bucket/ledger 不动；低于 available 暂不自动加库存 | human | open |  |  |
| Q2 Redis key 缺失/读取失败：本轮只报告、不做 redis key/资格重建？ | 保持 report-only + fail-closed；重建另案 | human | open |  |  |
| Q3 并发/leader：MySQL 锁（如 named lock） + Redis CAS（操作级） / 仅 CAS / Kubernetes Lease，选哪个？ | 单 leader DB lock + per-write CAS；不采用 ad-hoc Redis lock | human | open |  |  |
| Q4 修复审计：新增 Seckill-owned repair record + 现有 metric/log，还是只有 metric/log / 也写 inventory ledger？ | 新增 Seckill-owned 审计记录 + metric/log；不写 Inventory ledger | human | open |  |  |
| Q5 上线/回滚：默认开自动修复，还是先 opt-in/dry-run 后开；范围是否限 READY/ACTIVE？ | 范围 READY/ACTIVE；先 opt-in/默认关，观察后开 | human | open |  |  |

## 7. 备选、边界、验收与开工输入

### 7.1 不做 / 备选

- 不做“Redis 低于 DB 就自动加库存”的无条件 reset；会不会重开已使用库存须由权威 bucket 与活动状态确认。
- 不做“发现不变量破坏就自动调整 total/held/sold”的库存修复；这是 Inventory 所有权的账本异常，必须人工。
- 不把 Redis key 丢失当“从 DB 全覆盖重建”的普通修复：DB 有活动/资格状态，Redis 还有 users/tokens 镜像；重建需单独的 S4 方案与 ADR。
- 不改 S4 的 WAF/HA/load/runbook；`SECKILL-S4-RECONCILE-01` 只是一个垂直切片，不宣称 S4 全清。

### 7.2 Baseline impact / stop conditions

- 现有 `SPEC-0004` AC-SECK-11 和 §3.4：“只告警，不自动修”将被本 change 的批准版本替代；在本 change 批准前不得改原文本或声称已替代。
- 受影响的现有代码：`internal/services/seckill/reconcile.go` 的 `reconcileOnce`（当前无修复、无 leader、无测试）；`cmd/seckill/main.go` 当前每副本启动 `RunReconciler`（需要锁/leader）。
- 需要新增真实 Redis + MySQL 集成/并发/negative 测试；现有 `chaos_redis_test.go` 仅覆盖 admission 对 Redis 重启。不能把现有 `seckill-s*` 脚本当 unit outcome。
- **Stop conditions**：Redis key 缺失/环境不能确认权威值；DB bucket invariant 不成立；并发/CAS 无法确保不覆盖新 admission；生产历史数据不变量未验证；计划/路径或 AC 产生双权威。发生时停，不补丁式续写。
- `baseline` 以 implement 前捕获的 HEAD 为准；plan/tasks 若未提交，要么在 capture 前提交 `specs/0025-seckill-reconcile-repair/`，要么将其列入 `allowed_paths`（新 workflow 的 capture gate）。

### 7.3 AC→check（planned）

| AC | planned check |
|---|---|
| SECK-AC-1 | `reconcile` 单元/集成：差异日志+metric 在 Redis 写前，缺省无写 |
| SECK-AC-2 | 真 Redis+MySQL：CAS 成功，读回等于 DB available，DB bucket/ledger 不变 |
| SECK-AC-3 | 在观测/写入间变更 Redis 的并发注入：修复放弃，下一周期重新观测 |
| SECK-AC-4 | 多 reconciler 并发（含 race）：仅一次成功，最终一致，DB 数值不变 |
| SECK-AC-5 | 缺 key/Redis 错/不变量破坏/非 READY/ACTIVE：只报告，不写 Redis/DB |
| SECK-AC-6 | 重复周期、Redis 写失败重试、幂等、metric/log 结果分类、无 stock release |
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
