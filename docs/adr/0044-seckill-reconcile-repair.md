# 0044 — Seckill S4 自动对账与安全修复（PROPOSED）

| 项 | 值 |
|---|---|
| Status | **PROPOSED 2026-12-20（draft；Clarify 待 human）** |
| Change ID | `SECKILL-S4-RECONCILE-01` |
| Tier | R3 高风险（库存、Redis/MySQL 一致性、并发） |
| Base | `1510560` |
| Deciders | human（待定） |
| Related | [SPEC-0025](../../specs/0025-seckill-reconcile-repair/spec.md)、[SPEC-0004](../../specs/0004-seckill/spec.md)、[ADR-0017](0017-seckill-admission-queue.md)、[seckill-design §9.3](../seckill-design.md) |

## 背景

SPEC-0004 / §3.4 / AC-SECK-11 当前规定对账只告警、不自动修；`docs/seckill-design.md` §9.3 的 S4 目标则要求 report-first 的低频 reconciler：比较 DB bucket/ledger、Redis stock 和 active qualifications，先告警，再修复，且用 DB advisory lock 或 Kubernetes Lease 做单 leader。现有 `internal/services/seckill/reconcile.go` 只读、只记录；Redis key 缺失/读失败时直接跳过；多副本当前都会跑 reconciler。本 ADR 只覆盖 **S4 的自动对账/修复垂直切片**，不包含 WAF、k6、HA、runbook。

## 决策（PROPOSED；待 Clarify）

1. **只修 Redis mirror，方向先只向下。** Inventory 的 `seckill_stocks.total/available/held/sold` 和 `seckill_stock_ledger` 是权威，本 change 不写它们、不调用 Release/Hold、不改正常 `inventory_stocks`。只把 **Redis stock 高于 DB available** 的差异调低到 available；Redis 低于 available 只报告（可能是 in-flight hold），是否允许修复由 Clarify Q1 决定。这样自动修复永远不能凭空增加可售库存。
2. **单 leader。** `RunReconciler` 每轮扫描/修复先用 MySQL advisory lock（或等价的 DB 锁）取得单 leader 权；未拿到锁者跳过，不读后写。锁的实现（MySQL named lock vs Kubernetes Lease）由 Clarify Q3/ADR 确认。候选实现是 `GET_LOCK('seckill:reconcile', 0)`，周期结束释放；失败只留待下一周期。
3. **CAS 写回。** 读 Inventory available、读 Redis 观测值 old。仅当 old > available 且 DB bucket 不变量 `total=available+held+sold` 成立、活动为 READY/ACTIVE、key 存在时，尝试用一个 Redis Lua CAS：仅当当前 stock == old 才 `SET` 为 available 并保留原 TTL；CAS 失败则不动（下一周期重读）。成功写后读回必须等于 available。
4. **先报告，后修复；失败不复写。** Redis 写前必须产生现有 `SeckillReconcileMismatch` metric 与结构化 log（activity、old、target）；本轮新增 repair 结果 metric/log 或 durable 审计见 Clarify Q4。Redis 写失败/超时记录失败，不 retry 到无限；下一周期重新观测。不得清空或重建 key；缺 key/Redis 不可用/Inventory 读失败/不变量破坏/活动不在 READY/ACTIVE：只报告或跳过，不写。
5. **审计（proposal）**：新增 Seckill-owned repair audit record（或等价持久事件），至少含 activity_id、observed_redis、target_available、报告时间、尝试/结果、reason、错误；不能写 Inventory ledger 冒充库存变更。具体表/事件形态待 Clarify Q4。
6. **上线/回滚**：初选先 opt-in / 默认关闭自动修复，保留 report-only 观察后再开（Clarify Q5）；回滚关开关即可回到 report-only，DB bucket/ledger 不受影响。需要新增配置项/测试。

## 状态所有权（不变）

| 事实/动作 | 唯一 owner |
|---|---|
| seckill_stocks / seckill_stock_ledger / 正常库存 | Inventory |
| Redis `seckill:{id}:stock` admission mirror | Seckill |
| 对账报告 / 修复审计 | Seckill |
| 活动/资格状态 | Seckill（本 change 不改状态机） |

## 不变量 / stop conditions

- `total = available + held + sold` 被破坏：禁止自动修复任何 bucket；只告警/人工。
- Redis key 缺失/读失败、Inventory 读取失败、未知活动/stock：不得把 missing 当 0/无限；不得创建 key。
- Redis 高于 available 时若不能用 CAS 证明读后未被 admission 改过，本次不写。
- 无法得到单 leader（锁不可用/多副本无协调）→ 停，不能用 ad-hoc Redis lock。
- 不改变现有 admission Lua、资格过期、DLQ、正常库存，不扩大到 WAF/k6/HA/runbook。
- `SPEC-0004` AC-SECK-11 的"不自动修"必须在本 change 批准时被明确替代/记录；不得两套权威并存。

## 验证（planned）

- 真实 MySQL + Redis：健康 bucket 下 Redis>available → 报告后 CAS 修复成功、读回等于 available、DB bucket/ledger 不变。
- 并发：admission/另一 reconciler 在观测到写入之间改变 Redis → CAS 失败、本次无写；多副本并发 → 单一成功修复；`-race`。
- 负例：DB invariant 破坏、Redis key 缺失/不可用、Inventory 失败、活动 PAUSED/ENDED → 不写 Redis/DB；恢复后下一周期可再判断。
- 幂等/重试：写失败后下一周期重试，不重复副作用/释放；审计只记录真实尝试。
- 兼容：现有 admission/warmup/expiry/DLQ 测试不回归；`SPEC-0004` 原 AC-SECK-11 的替代在 Release record 写清。
- 未覆盖：生产历史不变量/多副本真实部署；自动 Redis 重建/资格重建（非目标）；S4 其余项。

## Clarify questions

见 [SPEC-0025 §6](../../specs/0025-seckill-reconcile-repair/spec.md)（方向/缺失 key/leader 机制/审计形态/默认开还是 opt-in）。本 ADR 的机制以 Clarify 后版本为准。
