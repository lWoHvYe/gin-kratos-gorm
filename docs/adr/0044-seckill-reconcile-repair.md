# 0044 — Seckill S4 自动对账与安全修复（ACCEPTED）

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20（human approved Spec+ADR；approval record 在 .tmp/review/SECKILL-S4-RECONCILE-01/）** |
| Change ID | `SECKILL-S4-RECONCILE-01` |
| Tier | R3 高风险（库存、Redis/MySQL 一致性、并发） |
| Base | `1510560` |
| Deciders | human（Clarify 已确认） |
| Related | [SPEC-0025](../../specs/0025-seckill-reconcile-repair/spec.md)、[SPEC-0004](../../specs/0004-seckill/spec.md)、[ADR-0017](0017-seckill-admission-queue.md)、[seckill-design §9.3](../seckill-design.md) |

## 背景

SPEC-0004 / §3.4 / AC-SECK-11 当前规定对账只告警、不自动修；`docs/seckill-design.md` §9.3 的 S4 目标则要求 report-first 的低频 reconciler：比较 DB bucket/ledger、Redis stock 和 active qualifications，先告警，再修复，且用 DB advisory lock 或 Kubernetes Lease 做单 leader。现有 `internal/services/seckill/reconcile.go` 只读、只记录；Redis key 缺失/读失败时直接跳过；多副本当前都会跑 reconciler。本 ADR 只覆盖 **S4 的自动对账/修复垂直切片**，不包含 WAF、k6、HA、runbook。

## 决策（2026-12-20 human Clarify 已确认；Spec+ADR 已获 human 批准）

1. **只修 Redis mirror，方向只向下（Q1 A）。** Inventory 的 `seckill_stocks.total/available/held/sold` 和 `seckill_stock_ledger` 是权威，本 change 不写它们、不调用 Release/Hold、不改正常 `inventory_stocks`。只把 **Redis stock 高于 DB available** 的差异调低到 available；Redis 低于 available 只报告（可能是 in-flight hold），不自动回升。自动修复永不凭空增加可售库存。
2. **单 leader，整轮使用专用连接（Q3 A）。** `reconcileOnce` 每轮通过 `database/sql` 的 `db.Conn(ctx)` 取专用连接（不是连接池随机的单条 Exec），在该连接上 `SELECT GET_LOCK('seckill:reconcile', 0)`；仅返回 1 才执行整轮扫描/报告/attempts，否则整轮跳过。锁覆盖整轮所有 activity 的扫描/修复，不只单个 activity。GET_LOCK 查询错误/异常可能已授锁：必须丢弃该连接不回池，整轮 0 Redis 写/0 attempt；仅返回 0/NULL 确认未持锁可回池。所有正常/错误路径在一个 defer 中 `SELECT RELEASE_LOCK(...)`；释放返回非 1 或错误时必须把连接标坏/丢弃（例如 `conn.Raw(... driver.ErrBadConn)` 或关闭且不回池，MySQL 随连接关闭释锁），下一周期用新连接重新取锁，不能使持锁连接回池永久占用锁。`cmd/seckill/main.go` 每副本启动 reconciler 也由该锁选出单 leader。不采用 Kubernetes Lease 或 ad-hoc Redis lock。
3. **CAS 写回与 TTL（Q3 A）。** 读 Inventory available、读 Redis 观测值 old 和 PTTL。仅当 old > available 且 DB bucket 不变量 `total=available+held+sold` 成立、活动为 READY/ACTIVE、key 存在且 **PTTL > 0** 时，尝试 Redis Lua CAS：仅当当前 stock == old 且 PTTL > 0 才 `SET` available `KEEPTTL`；CAS 失败则不动（下一周期重读）。**PTTL=-1（永久 key）或其他非法 TTL 必须 fail-closed：不写 Redis、记失败、下一周期重读。** CAS Lua 返回 set 确认（或 Q2 B NX 返回 created）才是成功证据；随后读回可能因合法 admission 小于 available，不视为失败、不再同一 attempt 重写或回升，读回永不作为成功证明/不推翻已确认成功态。key 明确缺失走本 ADR 决策 7。
4. **报告 + 两阶段 durable attempt（Q4 A）。** Redis 写前必须产生现有 `SeckillReconcileMismatch` metric 与结构化 log（activity、old、target），并先 insert/commit 一条 Seckill-owned durable attempt 行 `pending`（attempt id、activity_id、observed_redis、target_available、action、reason、started_at）；插入失败则不写 Redis。Redis 动作后更新同一行的结果：**CAS Lua 确认 set 或 Q2 B NX 确认 created → `succeeded`**；观测值不相等/key 被并发创建（CAS 条件不成立、NX 未创建）→ `abandoned`；Redis 错误/超时或 TTL 非法 → `failed`。若结果更新失败或进程在 Redis 写后崩溃：该行保持 `pending`/unknown，**不得用同一 attempt 再写 Redis、不得标成功**；不重试该行结果更新、不标成功，下一周期重新读 Redis/DB 并新建 attempt。Redis 读取错误/不可用、Inventory 读失败、不变量破坏、活动不在 READY/ACTIVE：只报告或跳过，不写。
5. **审计（Q4 A）**：新增 Seckill-owned durable repair-attempt 记录（表/schema 在 plan 明确），覆盖成功/失败/CAS 放弃；durable 记录写入成功是 Redis 写的前置；结果未知不伪造。不能写 Inventory ledger 冒充库存变更。
6. **上线/回滚（Q5 A）**：全局开关默认关闭，显式 opt-in 才开启；开关同时门控 CAS 修复和 Q2 B stock-only 重建（off 时含 missing key 也 0 Redis 写，只 report-only）；范围限 READY/ACTIVE；先 report-only 观察后再开自动修复；关闭开关回到 report-only，DB bucket/ledger 不受影响。需要新增配置项/测试。
7. **缺失 key 的 stock-only 重建（Q2 B）**：Redis 明确返回 key 缺失（`redis.Nil`，不是连接/读取错误）、活动 READY/ACTIVE、bucket 不变量成立、metric/log 已产生且 pending durable attempt record 写入成功后，只从 DB available 创建 `seckill:{<id>}:stock`（TTL 按现有 warmup 规则），用不覆盖的 NX 语义；若 key 已被其他写者创建则不覆盖并放弃。只重建 stock key，不改 meta/users/tokens/资格；**meta 缺失时仍只创建 stock key（1 次 Redis 写，不创建 meta），meta 不变，admission 仍 fail-closed**；读取错误不做写。写后读回可能因 admission 更低，不作为失败证据。

## 状态所有权（不变）

| 事实/动作 | 唯一 owner |
|---|---|
| seckill_stocks / seckill_stock_ledger / 正常库存 | Inventory |
| Redis `seckill:{<id>}:stock` admission mirror | Seckill |
| 对账报告 / 修复审计 | Seckill |
| 活动/资格状态 | Seckill（本 change 不改状态机） |

## 不变量 / stop conditions

- `total = available + held + sold` 被破坏：禁止自动修复任何 bucket；只告警/人工。
- Redis 读取错误/不可用、TTL 缺失/非法、Inventory 读取失败、未知活动/stock：不得把 missing 当 0/无限；不得写 key。Redis key 明确缺失只允许 Q2 B 的 stock-only 重建，不得重建 meta/users/tokens/资格。
- Redis 高于 available 时若不能用 CAS 证明读后未被 admission 改过，本次不写。
- 无法得到单 leader（锁不可用/多副本无协调）、无法保证全路径释放锁或释放失败会丢连接 → 停，不能用 ad-hoc Redis lock。
- 不改变现有 admission Lua、资格过期、DLQ、正常库存，不扩大到 WAF/k6/HA/runbook。
- `SPEC-0004` AC-SECK-11 的"不自动修"必须在本 change 批准时被明确替代/记录；不得两套权威并存。

## 验证（planned）

- 真实 MySQL + Redis：健康 bucket 下 Redis>available → 报告 + pending durable record 后 CAS 修复成功（Lua 确认）、TTL 保留、DB bucket/ledger 不变；Redis<available 只报告、0 Redis 写/无 attempt；PTTL=-1/非法 -> 不写。
- Q2 B：只有 key 确认为缺失时从 DB available 重建 stock key（TTL 同 warmup），不覆盖并发创建、不改 meta/users/tokens/资格；meta 缺失仍只写 stock key、meta 不变、admission 仍拒绝；读取错误不做写。
- 并发/锁：admission/另一 reconciler 在观测到写入之间改变 Redis → CAS 失败/abandoned、本次无写；多副本并发 → 单一 leader/成功修复；未得锁 0 写、RELEASE_LOCK 失败丢连接后新周期可取锁；`-race`。
- Q4 A 两阶段：attempt pending→succeeded/abandoned/failed；写后崩溃或结果更新失败保持 pending/unknown，不重写/不标成功；下一周期新建 attempt 并重读。
- 负例：DB invariant 破坏、Redis 读取错误/不可用（非 key 缺失）、Inventory 失败、活动 PAUSED/ENDED → 不写 Redis/DB；恢复后下一周期可再判断。
- 幂等/重试：写失败后下一周期重试，不重复副作用/释放；审计只记录真实尝试。开关默认关闭（含 missing key）0 Redis 写、opt-in 才尝试，关闭后回 report-only。
- 兼容：现有 admission/warmup/expiry/DLQ 测试不回归；`SPEC-0004` 原 AC-SECK-11 的替代在 Release record 写清。
- 未覆盖：生产历史不变量/多副本真实部署；全量 Redis 镜像/资格重建（非目标，Q2 B 仅 stock-only 重建）；S4 其余项。

## Clarify questions

见 [SPEC-0025 §6](../../specs/0025-seckill-reconcile-repair/spec.md)（2026-12-20 human 已确认 Q1–Q5：只向下修 / 缺失 key 只重建 stock key / MySQL 锁 + CAS / durable 审计为前置 / 默认关 opt-in）。

## Release record

| 项 | 值 |
|---|---|
| release_id | `SECKILL-S4-RECONCILE-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | 本 ADR 决策 1–7 的 Seckill opt-in 自动对账/修复垂直切片；实现与 AC 见 [SPEC-0025](../../specs/0025-seckill-reconcile-repair/spec.md) |
| AC | SECK-AC-1..9 已验证（`code-review-seckill-0025`，2026-12-20） |
| known_limitation | 见 SPEC-0025 §9；含生产历史不变量、多 pod/HA、真实运维演练、human spot check 未覆盖 |
| rollback | `SECKILL_RECONCILE_REPAIR_ENABLED=false` → report-only；additive attempt table 保留 |
