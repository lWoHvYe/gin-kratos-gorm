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

> **流程迁移（2026-12-20）**：GOV-SPECKIT-REALIGN-01 已删除旧的自建 workflow 和流程校验器；本 change 后续按 [spec-guide](../../docs/guides/spec-guide.md) 与 [high-risk-review](../../docs/guides/high-risk-review.md) 执行。本文旧流程记录仅作历史，不再作为执行入口；产品决策、AC、任务与代码不变。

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
- 读 Redis `seckill:{<id>}:stock` 并与 available 比较，只记 metric/log；
- Redis key 不存在或读取失败时直接跳过；
- 无任何写回/修复、无 leader lock、无 durable 修复记录、无直接测试。

本 Spec 选择 S4 的“自动对账/修复”作为独立垂直切片，而不是把整个 S4（WAF/HA/k6/runbook）塞入一个 change。它必须修改 SPEC-0004 AC-SECK-11 的“不自动修”契约；不能留下两套相互矛盾的口径。

## 2. 行为要求

1. **报告先于修复**：对可修复方向（Redis > available）或 Q2 B 缺失-key 分支，满足 §2.3/§2.9 的前置时，必须先产生可观测报告（现有 `SeckillReconcileMismatch` metric + 带 activity/observed/target/reason 的日志），并按 Clarify Q4 A 先成功写入 Seckill-owned durable attempt record；两者都成功后才能进入 Redis 写。durable 记录写失败则不修 Redis，留待下一周期。不得无报告静默改 Redis。**Redis < available 只产生 metric/log 报告（Q1 A），不进入修复尝试，不写 durable attempt 行，也不写 Redis。**
2. **权威与边界**：只允许把 Redis stock 写为 Inventory 当次读取的 `available`；不得改 `seckill_stocks`、正常 `inventory_stocks` 或 `seckill_stock_ledger`；不得调用 ReleaseSeckillStock/HoldSeckillStock 改变库存状态。
3. **安全前置（已有 key）**：DB bucket `total = available + held + sold` 且活动为 READY/ACTIVE、`seckill:{<id>}:stock` 存在且 Redis > available 时，才允许进入 CAS 修复；旧值等于 available 是 consistent/no-op（不报告、不建 attempt）；旧值低于 available 只报告（Q1 A）；key 明确缺失走 §2 第 9 条 stock-only 重建。
4. **CAS 写入与 TTL（Q1 A/Q3 A）**：读取 Redis 观测 old 及 PTTL。仅 old > available 且 PTTL > 0 时，用一个 Redis Lua CAS：当前 stock == old 时 `SET available KEEPTTL`；若当前值被 admission 或其他 reconciler 改变，则本次放弃。**PTTL 为 -1（永久 key）或其他非法值必须 fail-closed：不写 Redis、记失败、留待下一周期。** 只允许 `Redis > DB available → 调低到 available`；不允许在 Redis 低于 available 时自动加库存。Lua 确认写入成功即修复成功；随后读回可能因合法 admission 而低于 available，不据此在同一 attempt 重写/回升。
5. **并发/leader（Q3 A）**：按 MySQL advisory/named lock 获得单 leader：每轮 `reconcileOnce` 从 `database/sql` 取一条**专用连接** `db.Conn(ctx)` 并 `SELECT GET_LOCK('seckill:reconcile', 0)`；未取得锁/取锁查询出错则跳过整个扫描/修复周期（0 Redis 写）。锁覆盖该轮的所有扫描、报告、attempt 和 Redis 操作（不只是单个 activity）。所有正常/错误路径都必须 `RELEASE_LOCK`；释放返回非 1 或失败时不得把该连接放回池中（标记为坏连接/丢弃并关闭，强制释放），下一周期用新连接再取锁；释放错误发生在该轮 Redis 动作之后，只丢弃连接、不得再发新的 Redis 写。不采用 Kubernetes Lease 或 ad-hoc Redis lock。
6. **durable attempt 两阶段（Q4 A）**：每次真实修复尝试使用同一 attempt 行。Redis 写前 insert/commit `pending` 行（attempt id、activity_id、observed_redis、target_available、action、reason、started_at）；插入失败则不写 Redis。Redis 动作后把结果写回同一行：**CAS Lua 确认 set 或 Q2 B NX 确认 created → `succeeded`**；观测值不相等/key 被并发创建（CAS 条件不成立、NX 未创建）→ `abandoned`；Redis 错误/超时或 TTL 非法 → `failed`。若结果更新失败或进程在 Redis 写后崩溃：该行保持 `pending`/unknown；**不得用同一 attempt 再写 Redis，也不得标成成功**；只能重试该行的结果更新（不写 Redis），下一周期重新读 Redis/DB 并新建 attempt。重复周期看到一致状态则不再建 attempt/不写 Redis。
7. **失败关闭**：Redis 读取错误/不可用、TTL 缺失/非法、Inventory 读取失败、READY/ACTIVE 状态不符、bucket 不变量破坏、未知/缺失 Inventory stock bucket：报告或跳过，**不写 Redis**。唯一例外是 Q2 B 的“Redis key 明确缺失”stock-only 重建（§2 第 9 条）。
8. **兼容**：normal admission/expiry/DLQ 的 Redis/DB 行为不回归；本 change 不改 `SPEC-0004` 的其他 AC。对 AC-SECK-11 的替代口径要在 Release record 写清，不能双权威。
9. **缺失 key 的 stock-only 重建（Q2 B）**：仅当 Redis 明确返回 key 缺失（`redis.Nil`；连接/读取错误不算）、活动为 READY/ACTIVE、DB bucket 不变量成立、metric/log 已产生且 durable attempt record 已成功写入时，才可从 Inventory available 创建 `seckill:{<id>}:stock` key（现有 warmup TTL 规则）。只重建 stock key：**不**改 meta/users/tokens 或资格；若该 key 已被其他写者创建则不覆盖并放弃本次写入。**meta 不存在时仍只创建 stock key（1 次 Redis 写，不创建 meta），meta 不变，admission 仍 fail-closed**；读取错误不做写。
10. **开关（Q5 A）**：全局自动修复开关默认关闭；未 opt-in 时**包括 missing key 重建和 CAS 修复都不得写 Redis**，只保持 report-only（metric/log）；显式 opt-in 才进入 attempt；范围限 READY/ACTIVE；关闭开关即回到 report-only，DB bucket/ledger 不变。
11. **成功/失败状态矩阵**：CAS Lua 确认 set → `succeeded`；Q2 B NX 确认 created → `succeeded`；观测值被改或 key 被并发创建（CAS 条件不成立、NX 未创建）→ `abandoned`；Redis 错误/超时、TTL 非法 → `failed`；结果更新失败/进程崩溃 → `pending`/unknown。**写后读回只作观察/告警，永不作为成功证明，也永不推翻已确认的成功态**；即使读回因合法 admission 低于 available，也不重写/回升。无法确认结果不得标 `succeeded`，按 §2 第 6 条处理。

## 3. AC（待 Review）

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-AC-1 对可修复差异（Redis>available 或 Q2 B missing-key）先报告（metric+log，含 activity/observed/target）并成功 insert `pending` durable attempt record；两者都成功前不写 Redis（Q4 A） | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-2 健康 bucket、opt-in、Redis>available 且 key 存在：经 leader+CAS 把 Redis stock 调低为 DB available 并保留原 TTL；TTL 缺失/非法 fail-closed 不写；DB bucket/ledger 不变 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-3 观测后 Redis 值被改变时，本次修复 abandoned 并记录；不覆盖、不超卖，下一周期可重新观测 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-4 Q3 A 单 leader：整轮 scan+attempts 持 MySQL 专用连接 GET_LOCK；未得锁整轮 0 Redis 写；全路径 RELEASE_LOCK，释放失败丢弃连接不回池；并发仅一个成功修复 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-5 Redis 读取错误/不可用、Inventory 读取失败、bucket invariant 破坏、非 READY/ACTIVE、未知/缺失 Inventory stock bucket：只报告或跳过，不写 Redis/DB；不重建其他镜像 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-6 Q4 A 两阶段：pending→succeeded/abandoned/failed；CAS 确认或 NX created→succeeded，超时→failed；结果更新失败/崩溃保持 unknown，不得同 attempt 再写 Redis或标成功；重复周期幂等；无额外库存释放 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-7 Redis key 明确缺失（`redis.Nil`）且 opt-in：metric/log+pending durable 成功后才 NX 只创建 stock key=DB available（TTL 同 warmup）；**NX created→succeeded，即使随后读回更低**；不覆盖并发创建，不改 meta/users/tokens/资格；meta 缺失时仍只写 stock key、meta 不变、admission 仍拒绝；read error 不重建 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-8 Redis < DB available（Q1 A）：只 metric/log 报告，0 次 Redis 写/不上调；不进入 repair attempt、不写 durable attempt 行；DB bucket/ledger 不变 | 未验证 | test | 待新增（见 §7 AC→check） | — |
| SECK-AC-9 Q5 A 开关默认关闭：未 opt-in 时（含 missing key）0 次 Redis 写、只 report-only；显式 opt-in 才进入 attempt；关闭开关回到 report-only，DB bucket/ledger 不变 | 未验证 | test | 待新增（见 §7 AC→check） | — |

## 4. 状态所有权

| 状态/动作 | 唯一写入方 | 约束 |
|---|---|---|
| `seckill_stocks` / `seckill_stock_ledger` / 正常库存 | Inventory | Seckill 不直接写；由既有 RPC 管理；本 change 不改其数值 |
| Redis `seckill:{<id>}:stock` | Seckill | admission mirror；本 change 只能按 Q1/Q3 用 CAS 调低，或在 Q2 B key 明确缺失时 stock-only 重建；不改其他镜像 |
| reconciliation report / repair record | Seckill | 按 Q4 A：pending durable attempt record 先于 Redis 写，写后更新同一行结果；另含 metric/log；不写 Inventory ledger |
| `seckill_activities` / 资格 | Seckill | 不改状态机或资格转换 |

## 5. 异常 / 恢复 / 兼容

- Redis 读取错误/不可用：fail-closed；不写 Redis、不创建 key；只告警/下一周期重试。Redis key 明确缺失：按 Q2 B 只重建 stock key（§2 第 9 条），不改其他镜像/资格，不把缺失当 unlimited/0。TTL 为 -1/非法：fail-closed 不写。
- Inventory RPC/DB 读取失败：不比较、不修复；记录未覆盖，保留原值。
- DB bucket 不变量破坏：只报告给人工/告警；不自动改任何库存 bucket/ledger。
- 修复写入后读回可能因合法 admission 低于 available：不视为失败、不重写/回升；CAS 的 Lua 确认才是成功证明；结果更新失败/崩溃保持 pending/unknown，按 §2 第 6 条，不重用 attempt。
- 多副本并发：按 Q3 A/ADR-0044 的 MySQL advisory/named lock 单 leader + per-write CAS；锁必须用专用连接覆盖整轮、全路径 RELEASE_LOCK，释放失败丢弃连接；不能依赖无锁读后写。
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
- **Stop conditions**：Redis 读取错误/不可用、TTL 缺失/非法或 Inventory 无法确认权威值；DB bucket invariant 不成立；并发/CAS 或单 leader 锁无法保证不覆盖新 admission/不会泄漏锁；生产历史数据不变量未验证；计划/路径或 AC 产生双权威。发生时停，不补丁式续写。
- 独立审查以精确 base/head diff 为准；implement 前先提交 `specs/0025-seckill-reconcile-repair/`（或确保它处于同一待审 diff）；不再有实现范围脚本门，范围以 plan 的改动边界、diff review 和 stop conditions 为准。

### 7.3 AC→check（planned）

| AC | planned check |
|---|---|
| SECK-AC-1 | `reconcile` 单元/集成：metric+log + pending durable row 在 Redis 写前；insert 失败 -> Redis 值不变、0 次写 |
| SECK-AC-2 | 真 Redis+MySQL：opt-in、Redis>available、PTTL>0 -> CAS 写 available 且 KEEPTTL；PTTL=-1/非法 -> 不写；DB bucket/ledger 不变 |
| SECK-AC-3 | 在观测/写入间变更 Redis 的并发注入：attempt=abandoned、无覆盖、下一周期重新观测 |
| SECK-AC-4 | 两个 MySQL 连接/多 reconciler 并发（含 race）：仅一个 leader；未得锁 0 Redis 写；RELEASE_LOCK 失败丢弃连接，下一周期可再取锁；仅一次成功修复 |
| SECK-AC-5 | Redis 读取错/不变量破坏/非 READY/ACTIVE/缺 Inventory bucket：只报告，不写 Redis/DB |
| SECK-AC-6 | 两阶段 attempt 状态机：CAS 确认/NX created→succeeded，超时→failed；崩溃/结果更新失败注入：unknown 不标成功、不重用 attempt 再写、下周期重读；重复周期幂等 |
| SECK-AC-7 | key 明确缺失/read error 区分；先 report+pending 再 NX 只建 stock key（TTL 同 warmup）；NX 成功（含随后读回更低）→succeeded、超时→failed；不覆盖并发 key、不改 meta/users/tokens/资格；meta 缺失仍只写 stock key、meta 不变、admission 拒绝 |
| SECK-AC-8 | Redis<DB available：Redis 值不变、0 次 Redis 写/不上调；不建 durable attempt 行；DB bucket/ledger 不变 |
| SECK-AC-9 | 默认 flag off（含 missing key）：0 次 Redis 写、无 attempt、只 report-only；opt-in 才进入 attempt；关闭开关后回归 report-only/DB 不变 |
| 回归 | 现有 admission/expiry/DLQ/正常 Redis warmup 测试保持；无产品行为改变 |

### 7.4 开工输入与工作流

- 目标 change_id：`SECKILL-S4-RECONCILE-01`；Spec 目录：`specs/0025-seckill-reconcile-repair/`。
- 高风险流程（迁移后）：按原生 SDD 走 clarify/plan/checklist/tasks/analyze/implement/converge；实施前和实现后各做一次独立审查，按 [high-risk-review](../../docs/guides/high-risk-review.md) 执行。
- Clarify Q1–Q5 已 human 确认并 closed；最终 Spec/ADR 以 human 批准为准，不再使用旧的 Clarify 摘要或二次文本确认门。
- `human_spot_check` 仍待人类执行。
- 本轮不预判 AC 状态；AC 从「未验证」起，审查者写。

## 8. Contract / ADR linkage

- ADR-0044（proposed）：自动对账的锁、CAS、审计与 switch/rollback 设计；**本文件为 what/why，机制以 ADR 为准**。
- SPEC-0004 AC-SECK-11：待本 Spec/ADR 批准后由 Reviewer/Release record 写清替代关系；在此之前不修改原状态，不声称 AC 已验证。
- 请勿把 SPEC-0004 的已有“只告警”文本当成本 Spec 的阻碍；差异正是本 pilot 的契约变更。
