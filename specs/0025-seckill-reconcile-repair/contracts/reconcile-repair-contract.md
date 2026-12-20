# Contract — Seckill reconciler repair（SECKILL-S4-RECONCILE-01）

**Date**: 2026-12-20 | **Spec**: [../spec.md](../spec.md) | **Plan**: [../plan.md](../plan.md) | **ADR**: [0044](../../../docs/adr/0044-seckill-reconcile-repair.md)

本文件定义 Seckill reconciler 与 MySQL named lock、Seckill-owned durable attempt、Redis stock mirror、Inventory 只读权威、配置开关之间的内部契约。无公开 proto/RPC/OpenAPI 变更；不写 Inventory 表/ledger。

## 1. 触发与决策矩阵（每活动、每轮）

前置条件：

- 本轮已由单 leader 持有 `GET_LOCK('seckill:reconcile', 0)`（见 §5）。
- 活动在扫描时为 READY/ACTIVE，且在报告/修复前 fresh 重读仍为 READY/ACTIVE。
- Inventory `GetSeckillStock` 成功且 bucket 健康：`total = available + held + sold` 且四值均 >= 0。
- Redis 客户端存在（`cache != nil`）。

| 观测 | 开关 | 前置 | 报告 | durable attempt | Redis 动作 | 结果 |
|---|---|---|---|---|---|---|
| Inventory 失败 / NotFound | 任意 | — | warn log | 无 | 无 | 跳过（0 写） |
| bucket invariant 破坏/负值 | 任意 | — | metric `invariant` + error log | 无 | 无 | 跳过（0 写） |
| 活动不再是 READY/ACTIVE/不存在 | 任意 | — | 跳过（log） | 无 | 无 | 跳过（0 写） |
| Redis GET 错误/不可用/非整数 | 任意 | — | warn log | 无 | 无 | 跳过（0 写，不重建） |
| 有 key，old == available | 任意 | 健康 | 无 | 无 | 无 | consistent/no-op |
| 有 key，old < available | 任意 | 健康 | metric `redis_db` + log(`redis_lt_available`) | **无** | **无** | report-only |
| 有 key，old > available | off | 健康 | metric `redis_db` + log(`redis_gt_available`) | 无 | 无 | report-only |
| 有 key，old > available | on | 健康 | metric `redis_db` + log(`redis_gt_available`) | `CAS_LOWER` PENDING | PTTL 预检 + CAS Lua | 见 §4 |
| key 明确缺失 `redis.Nil` | off | 健康 | metric `redis_missing` + log(`missing_stock_key`, observed=missing) | 无 | 无 | report-only |
| key 明确缺失 `redis.Nil` | on | 健康 | metric `redis_missing` + log(`missing_stock_key`, observed=missing) | `CREATE_STOCK` PENDING（observed=NULL） | `SetNX` + warmup TTL | 见 §4 |

强制顺序（opt-in 修复分支）：

1. 产生可观测报告（metric 自增 + 结构化 log 字段 `activity_id/observed/target/reason`；missing 的 `observed` 为 null/“missing”，绝不写 0）。
2. `INSERT INTO seckill_reconcile_attempts (... status='PENDING' ...)` 并提交成功。
3. 执行至多一次 Redis 写（CAS Lua 的 `EVAL` 或 missing-key 的 `SetNX`）。
4. 用 `UPDATE ... WHERE id=? AND status='PENDING'` 写回同一行终态。
5. 任何阶段 1/2 失败：不得进入阶段 3；Redis 保持原值/缺失。阶段 4 失败：行保持 PENDING/unknown，不得重试 Redis 或标成功。

## 2. 报告契约

- 复用 `metrics.SeckillReconcileMismatch`（`mall_seckill_reconcile_mismatch_total{reason}`）：
  - `invariant`：DB bucket invariant 破坏；
  - `redis_db`：有 key 的 Redis != available（方向由 log reason 区分）；
  - `redis_missing`：Redis 明确返回 `redis.Nil`。
- 修复分支 log 必须含字段：`activity_id`、`observed`、`target`、`reason`；`reason` 为 `redis_gt_available` / `redis_lt_available` / `missing_stock_key`；`target` 为当次 Inventory available。missing 时 `observed` 为 null/`"missing"`，不得为 0。
- attempt 前的 Redis GET 读取错误/不可用、Inventory 失败、缺 bucket、非 READY/ACTIVE 只记 warn/跳过，不建 attempt、不写 Redis；pending 后 PTTL 读错则按 §3 记同一行 `FAILED`/`redis_error`。

## 3. Durable attempt 契约

表结构/状态/字段见 [../data-model.md](../data-model.md)。

- `PENDING` 插入列：`activity_id`、`observed_redis`（missing 为 NULL）、`target_available`、`action`、`reason`、`status='PENDING'`、`started_at`。
- 终态映射：
  - `CAS_LOWER`：`PTTL=-2`（key 在 pending 后消失）→ `ABANDONED`（`cas_not_applied`，不写 Redis）；`PTTL=-1/0` → `FAILED`（`ttl_invalid`，不写 Redis）；PTTL 读错 → `FAILED`（`redis_error`，不写 Redis）；Lua 返回 1 → `SUCCEEDED`（`cas_applied`）；返回 0 → `ABANDONED`（`cas_not_applied`）；返回 -1 → `FAILED`（`ttl_invalid`）；命令错误/超时 → `FAILED`（`redis_error`）。
  - `CREATE_STOCK`：`SetNX` true → `SUCCEEDED`（`nx_created`）；false → `ABANDONED`（`nx_key_exists`）；错误/超时 → `FAILED`（`redis_error`）。
- 终态更新只在 `status='PENDING'` 时生效。更新失败或进程在 Redis 写后崩溃：行保持 `PENDING`/unknown；不得用同一 attempt 再写 Redis、不得改标成功；后续周期重新读 Redis/DB，一致则不建 attempt，仍有新差异则新建 attempt（新 id）。
- 写后读回不是契约/成功证明：不因读回低于 available 而重写、回升或翻转已确认成功态；也不推翻已确认终态。实现可不做写后读回。

## 4. Redis 写契约

### 4.1 CAS_LOWER（已有 key，old > available，opt-in）

预检：`GET stock = old`；`old > available`；活动/不变量健康；`PTTL` 读取成功且 `PTTL > 0`。若 `PTTL=-1/0` 或 PTTL 读错：不执行 Lua，记 `FAILED`（`ttl_invalid`/`redis_error`）；若 `PTTL=-2`（key 消失）：不执行 Lua，记 `ABANDONED`（`cas_not_applied`）。见 §3。

Lua（单条 `EVAL`，原子执行）：

```lua
-- KEYS[1] = seckill:{<id>}:stock
-- ARGV[1] = observed old (decimal string)
-- ARGV[2] = target available (decimal string)
local current = redis.call('GET', KEYS[1])
if current == false then
  return 0
end
if current ~= ARGV[1] then
  return 0
end
local ttl = redis.call('PTTL', KEYS[1])
if ttl <= 0 then
  return -1
end
redis.call('SET', KEYS[1], ARGV[2], 'KEEPTTL')
return 1
```

| 返回值 | 语义 | attempt 终态 | Redis 写 |
|---|---|---|---|
| `1` | 当前值等于 observed 且 TTL>0，已 `SET available KEEPTTL` | `SUCCEEDED` | 1 次（保留 TTL） |
| `0` | 当前 key 缺失或当前值 != observed（admission/另一写者改变） | `ABANDONED` | 0 次（不覆盖） |
| `-1` | 当前 PTTL <= 0（非法/无过期/即将消失） | `FAILED`（`ttl_invalid`） | 0 次（fail-closed） |
| 命令错误/超时 | Redis 不可用/错误 | `FAILED`（`redis_error`） | 未知/无确认；下轮重读，不重用 attempt |

- 禁止在 Redis < available 时上调；禁止在 CAS 未确认时记 SUCCEEDED；禁止 Lua 外再分段写 `SET`/`EXPIRE`（避免丢失 KEEPTTL 原子性）。

### 4.2 CREATE_STOCK（明确缺失 `redis.Nil`，opt-in）

- 仅在报告 + pending 成功后执行单条 `SetNX(stockKey, available, ttl)`（即 `SET key value PX ms NX`，原子不覆盖）：
  - `true` → `SUCCEEDED`（`nx_created`）；随后 admission 可合法降低读回，不翻转/不重写/不回升；
  - `false` → `ABANDONED`（`nx_key_exists`），不覆盖并发创建者；
  - 错误/超时 → `FAILED`（`redis_error`）。
- `ttl` 使用与现有 `warmup()` 相同规则：`endAt - now + warmupTTL`，若 `<= 0` 则取 `warmupTTL`（`2h`）；用共享 helper 保证不漂移。`ttl` 必须 `> 0` 才发写。
- **只创建 stock key**：不创建/修改 `seckill:{<id>}:meta`、`users`、`tokens`，不改资格；meta 缺失时仍只创建 stock key，meta 保持缺失，`reserveScript` 因 `EXISTS meta == 0` 继续 fail-closed（not_warm）。
- Redis 读取错误/不可用（非 `redis.Nil`）绝不进入本分支、不创建 key。

## 5. Leader lock 契约（MySQL named lock）

- 每轮 `reconcileOnce` 从 `database/sql` 取专用连接：`conn, err := db.Conn(ctx)`；取连接失败 → log 并返回（0 Redis 写）。
- 在专用连接上 `SELECT GET_LOCK('seckill:reconcile', 0)`；仅当返回 **1** 才执行整轮扫描/报告/attempt/Redis 操作。返回 0/NULL → 跳过整轮（0 Redis 写）；仅此确认未持锁时可回池。**查询错误/异常可能已经授锁：必须丢弃该连接不回池（`driver.ErrBadConn`/关闭），整轮 0 Redis 写/0 attempt**，不视为已持锁。
- 锁覆盖整轮全部 activity 的扫描、报告、attempt、Redis 操作，不按 activity 取放。
- 取锁成功后，单一 defer 在所有正常/错误路径用 detached bounded context（不因 worker ctx 取消而跳过）执行 `SELECT RELEASE_LOCK('seckill:reconcile')`：
  - 返回 1 → 正常关闭连接（可回池）；
  - 返回非 1 或查询错误/超时 → 通过 `conn.Raw(func(any) error { return driver.ErrBadConn })` 强制丢弃底层连接（随后 `conn.Close()`），确保会话关闭使 MySQL 释放 named lock，绝不让持锁连接回池；记录错误告警；此后不得再发任何 Redis 写（释放发生在本轮动作之后）。
- 下一周期用新连接重新 GET_LOCK；不采用 Kubernetes Lease 或 ad-hoc Redis lock。

## 6. 配置/上线/回滚契约

| 项 | 契约 |
|---|---|
| Env | `SECKILL_RECONCILE_REPAIR_ENABLED`（默认 `false`；非法布尔值启动失败） |
| Config 字段 | `Config.SeckillReconcileRepairEnabled bool`；`Service.EnableReconcileRepair(bool)` 在 workers 启动前配置 |
| off 行为 | 仍单 leader 只读扫描/报告（含 `redis_missing` 与 `redis_lt_available`）；0 Redis 写、无 attempt |
| on 行为 | 仅对满足前置的 READY/ACTIVE 差异建 attempt/修复（CAS_LOWER 或 CREATE_STOCK） |
| 范围 | READY/ACTIVE；不扩大 |
| 上线顺序 | 先应用 additive migration `0005_reconcile_attempts.sql` → 部署默认 off（report-only 观察 metric/log/attempt=0）→ 显式 opt-in 开启 → 观察 attempt 状态与 Redis/DB |
| 回滚 | 将开关设回 false 并重启/重新部署即回 report-only；DB bucket/ledger 不变；attempt 表/已有行保留可查；无需破坏性 down migration |
| 兼容 | admission Lua、资格过期、DLQ replay、repair 正常 warmup 不回归；不写 Inventory bucket/ledger/normal stock；SPEC-0004 AC-SECK-11 由 Release record 写清替代，不双权威 |

## 7. 失败/负例矩阵（测试必须断言的副作用）

| 场景 | 期望副作用 |
|---|---|
| invariant 破坏 / 负值 / Inventory 失败或缺失 bucket | 0 Redis 写、0 attempt、DB bucket/ledger snapshot 不变；无 Hold/Release 调用 |
| 活动非 READY/ACTIVE（扫描外或 fresh 变化） | 0 Redis 写、0 attempt |
| Redis GET 错误/不可用/非整数 | 0 Redis 写（不创建 key）、0 attempt；不把 missing 当 0/无限 |
| flag off（含 missing key、old>available、old<available） | 0 Redis 写、0 attempt、report-only metric/log |
| old < available | 值不变/不上调、0 写、0 attempt、DB 不变 |
| old > available, PTTL=-1/0/读错 | 值不变、0 Redis 写、attempt `FAILED`（或 insert 失败则无 attempt 且 0 写） |
| old > available, PTTL=-2（key 消失） | 值不变、0 Redis 写、attempt `ABANDONED`（`cas_not_applied`） |
| CAS 条件不成立（观测后值变/删除） | 不覆盖、attempt `ABANDONED`、下周期重读 |
| 缺失 key 并发创建 | 不覆盖、attempt `ABANDONED`、现有 key 保留 |
| 缺失 key 且 meta 缺失 | 仅 stock key 创建（1 次 Redis 写）、meta 仍缺失、admission `not_warm` 拒绝、attempt `SUCCEEDED` |
| attempt insert 失败 | 0 Redis 写、无 pending 行；报告 metric/log 仍已产生 |
| attempt finish 失败/写后崩溃 | Redis 最多已写一次；行保持 `PENDING`/unknown、不标 `SUCCEEDED`、不重用该 attempt 再写；下周期一致无新 attempt/仍有差异才新 attempt |
| 未得锁/取锁失败 | 整轮 0 Redis 写、0 attempt |
| RELEASE_LOCK 返回非 1/错误 | 连接被丢弃/不回池、不释放后写 Redis；下周期新连接可重新 GET_LOCK |
| 多 reconciler 并发 | 仅一个持锁执行修复；Redis 最终值正确、attempt 不重复成功修复 |
