# 0044 — Seckill S4 自动对账与安全修复（PROPOSED）

| 项 | 值 |
|---|---|
| Status | **PROPOSED 2026-12-20（Clarify Q1–Q5 closed by human；待 contract B / human Spec 批准）** |
| Change ID | `SECKILL-S4-RECONCILE-01` |
| Tier | R3 高风险（库存、Redis/MySQL 一致性、并发） |
| Base | `1510560` |
| Deciders | human（Clarify 已确认） |
| Related | [SPEC-0025](../../specs/0025-seckill-reconcile-repair/spec.md)、[SPEC-0004](../../specs/0004-seckill/spec.md)、[ADR-0017](0017-seckill-admission-queue.md)、[seckill-design §9.3](../seckill-design.md) |

## 背景

SPEC-0004 / §3.4 / AC-SECK-11 当前规定对账只告警、不自动修；`docs/seckill-design.md` §9.3 的 S4 目标则要求 report-first 的低频 reconciler：比较 DB bucket/ledger、Redis stock 和 active qualifications，先告警，再修复，且用 DB advisory lock 或 Kubernetes Lease 做单 leader。现有 `internal/services/seckill/reconcile.go` 只读、只记录；Redis key 缺失/读失败时直接跳过；多副本当前都会跑 reconciler。本 ADR 只覆盖 **S4 的自动对账/修复垂直切片**，不包含 WAF、k6、HA、runbook。

## 决策（2026-12-20 human Clarify 已确认；ADR 仍待 contract B / human Spec 批准）

1. **只修 Redis mirror，方向只向下（Q1 A）。** Inventory 的 `seckill_stocks.total/available/held/sold` 和 `seckill_stock_ledger` 是权威，本 change 不写它们、不调用 Release/Hold、不改正常 `inventory_stocks`。只把 **Redis stock 高于 DB available** 的差异调低到 available；Redis 低于 available 只报告（可能是 in-flight hold），不自动回升。自动修复永不凭空增加可售库存。
2. **单 leader（Q3 A）。** `RunReconciler` 每轮扫描/修复先用 MySQL advisory/named lock 取得单 leader 权；未拿到锁者跳过，不读后写。候选实现是 `GET_LOCK('seckill:reconcile', 0)`，周期结束释放；失败只留待下一周期。不采用 Kubernetes Lease 或 ad-hoc Redis lock。
3. **CAS 写回（Q3 A）。** 读 Inventory available、读 Redis 观测值 old。仅当 old > available 且 DB bucket 不变量 `total=available+held+sold` 成立、活动为 READY/ACTIVE、key 存在时，尝试用 Redis Lua CAS：仅当当前 stock == old 才 `SET` 为 available 并保留原 TTL；CAS 失败则不动（下一周期重读）。成功写后读回必须等于 available。key 明确缺失不走此 CAS 修复，改走本 ADR 决策 7。
4. **先报告，后修复；失败不复写（Q4 A）。** Redis 写前必须产生现有 `SeckillReconcileMismatch` metric 与结构化 log（activity、old、target），并先成功写入 Seckill-owned durable repair-attempt record（覆盖成功/失败/CAS 放弃）；durable 写失败则不修 Redis、记录并留待下一周期。Redis 写失败/超时记录失败，不无限 retry；下一周期重新观测。Redis 读取错误/不可用、Inventory 读失败、不变量破坏、活动不在 READY/ACTIVE：只报告或跳过，不写。
5. **审计（Q4 A）**：新增 Seckill-owned durable repair-attempt 记录（表/schema 在 plan 明确），至少含 activity_id、observed_redis、target_available、报告时间、尝试/结果、reason、错误；每次真实尝试都要有记录。durable 记录写入成功是 Redis 写的前置；不能写 Inventory ledger 冒充库存变更。
6. **上线/回滚（Q5 A）**：全局开关默认关闭，显式 opt-in 才开启；范围限 READY/ACTIVE；先 report-only 观察后再开自动修复；关闭开关回到 report-only，DB bucket/ledger 不受影响。需要新增配置项/测试。
7. **缺失 key 的 stock-only 重建（Q2 B）**：Redis 明确返回 key 缺失（`redis.Nil`，不是连接/读取错误）、活动 READY/ACTIVE、bucket 不变量成立、metric/log 已产生且 durable attempt record 写入成功后，只从 DB available 创建 `seckill:{id}:stock`（TTL 按现有 warmup 规则）；写后读回必须等于 available。只重建 stock key，不改 meta/users/tokens/资格；若 key 已被其他写者创建则不覆盖并放弃；meta 不存在也不重建 meta（admission 仍 fail-closed）；读取错误不做写。

## 状态所有权（不变）

| 事实/动作 | 唯一 owner |
|---|---|
| seckill_stocks / seckill_stock_ledger / 正常库存 | Inventory |
| Redis `seckill:{id}:stock` admission mirror | Seckill |
| 对账报告 / 修复审计 | Seckill |
| 活动/资格状态 | Seckill（本 change 不改状态机） |

## 不变量 / stop conditions

- `total = available + held + sold` 被破坏：禁止自动修复任何 bucket；只告警/人工。
- Redis 读取错误/不可用、Inventory 读取失败、未知活动/stock：不得把 missing 当 0/无限；不得写 key。Redis key 明确缺失只允许 Q2 B 的 stock-only 重建，不得重建 meta/users/tokens/资格。
- Redis 高于 available 时若不能用 CAS 证明读后未被 admission 改过，本次不写。
- 无法得到单 leader（锁不可用/多副本无协调）→ 停，不能用 ad-hoc Redis lock。
- 不改变现有 admission Lua、资格过期、DLQ、正常库存，不扩大到 WAF/k6/HA/runbook。
- `SPEC-0004` AC-SECK-11 的"不自动修"必须在本 change 批准时被明确替代/记录；不得两套权威并存。

## 验证（planned）

- 真实 MySQL + Redis：健康 bucket 下 Redis>available → 报告 + durable record 后 CAS 修复成功、读回等于 available、DB bucket/ledger 不变；Redis<available 只报告。
- Q2 B：只有 key 确认为缺失时从 DB available 重建 stock key（TTL 同 warmup），不覆盖并发创建、不改 meta/users/tokens/资格、缺 meta 仍 fail-closed；读取错误不做写。
- 并发：admission/另一 reconciler 在观测到写入之间改变 Redis → CAS 失败、本次无写；多副本并发 → 单一成功修复；`-race`。
- 负例：DB invariant 破坏、Redis 读取错误/不可用（非 key 缺失）、Inventory 失败、活动 PAUSED/ENDED → 不写 Redis/DB；恢复后下一周期可再判断。
- 幂等/重试：写失败后下一周期重试，不重复副作用/释放；审计只记录真实尝试。
- 兼容：现有 admission/warmup/expiry/DLQ 测试不回归；`SPEC-0004` 原 AC-SECK-11 的替代在 Release record 写清。
- 未覆盖：生产历史不变量/多副本真实部署；全量 Redis 镜像/资格重建（非目标，Q2 B 仅 stock-only 重建）；S4 其余项。

## Clarify questions

见 [SPEC-0025 §6](../../specs/0025-seckill-reconcile-repair/spec.md)（2026-12-20 human 已确认 Q1–Q5：只向下修 / 缺失 key 只重建 stock key / MySQL 锁 + CAS / durable 审计为前置 / 默认关 opt-in）。
