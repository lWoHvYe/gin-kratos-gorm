# Research — Seckill S4 自动对账与安全修复

**Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md) | **ADR**: [0044](../../docs/adr/0044-seckill-reconcile-repair.md)

## 已确认的现状事实（只读）

- `internal/services/seckill/reconcile.go` 的 `reconcileOnce` 只查询 `seckill_activities` 的 READY/ACTIVE id（LIMIT 100），读 `Inventory.GetSeckillStock`，检查 `total=available+held+sold`，读 Redis `seckill:{<id>}:stock` 只记 metric/log；Redis key 不存在（`redis.Nil`）或读取失败直接跳过；无 leader lock、无 durable record、无写回；无直接测试。
- `cmd/seckill/main.go` 每副本启动 `svc.RunReconciler(ctx, 30*time.Second)`；Redis/MySQL 分别由 `redis.Open`/`db.OpenWithPoolContext` 打开；`config.Load("seckill")` 目前无 reconciler repair 开关。
- `internal/services/seckill/service.go` 持有 `db *sql.DB`、`inventory pb.InventoryServiceClient`、`cache redis.UniversalClient`、`log *slog.Logger`、`now func() time.Time`；`warmup()` 用 `seckill:{id}:meta` + `seckill:{id}:stock`，TTL = `endAt - now + 2h`（<=0 时取 2h）；`warmupKeys` 已集中 key 格式。`New` 仅在 `cmd/seckill/main.go` 调用，测试通过 `Service{...}` 字面量构造。
- `internal/services/seckill/reserve.go` 的 `reserveScript` 以 `EXISTS meta`、`HGET meta status`、`GET stock` 作准入；meta 缺失时 fail-closed（返回 not_warm）。compensation/expiry 只改 stock/meta/users/tokens；本 change 不触碰这些路径。
- Inventory 权威在 `mall_inventory.seckill_stocks`（`activity_id, sku_id, warehouse_id, total, available, held, sold, status, version`，CHECK 非负）与 `seckill_stock_ledger`；Seckill 通过 `GetSeckillStock` 只读访问。`seckill_stocks.status` 有 `ALLOCATED/RELEASED`，但权威可用量字段是 `available`；重试/释放/确认路径在 `internal/services/inventory/seckill.go`。
- Redis 客户端为 `go-redis/v9` 的 `redis.UniversalClient`；支持 `GET`、`PTTL`、`EVAL`、`SetNX`（内部 `SET ... PX ... NX`）、`Script.Run`。`SET ... KEEPTTL` 需要 Redis >= 6.0（当前 dev/compose 与 HA runbook 使用 Redis 7 系列；不引入新依赖）。
- SQL 层是 `database/sql` + `go-sql-driver/mysql`（`otelsql` 包装），`db.Conn(ctx)` 可取专用连接；仓库内尚无 `GET_LOCK/RELEASE_LOCK` 使用点（唯一相关 SQL lease 在迁移脚本里）。MySQL named lock 是**连接/会话级**，不是事务级，必须固定同一条连接持有至整轮结束。
- 现有 metric：`SeckillReconcileMismatch`（`mall_seckill_reconcile_mismatch_total{reason}`），seckill 代码只用 `invariant`、`redis_db`；metrics 全局注册，测试需用 delta 或用包装/清理避免跨测试累积干扰。
- 迁移由 `migrations/<service>/*.sql` 四位前缀文件、`schema_migrations` checksum ledger 执行；seckill 现有 `0001`–`0004`，下一个 additive 文件是 `migrations/seckill/0005_*.sql`；`scripts/check-migrations.sh` 检查前缀唯一与 outbox 位置。
- 现有集成测试约定：MySQL 用 `TEST_MYSQL_DSN` + `scripts/test-dsn.sh` 派生 per-package schema，Redis 用 `TEST_REDIS_ADDR`；未设 env 时 `t.Skip`，SKIP 不算 PASS。`make test-integration` 当前对 seckill 只跑 `TestReserveScript`（Redis Lua）。
- `SPEC-0004` §3.4/AC-SECK-11 当前仍写「只告警，不自动修」，待本 change 批准/Release record 写清替代；`docs/services/seckill.md` 目前描述 report-only reconciler 与 `reason=invariant|redis_db`。

## 决策与理由

### D1. 单 leader：MySQL named lock + 专用连接（Q3 A）

- `reconcileOnce` 每轮 `conn, err := s.db.Conn(ctx)`，在 `conn` 上 `SELECT GET_LOCK('seckill:reconcile', 0)`；仅返回 1 才执行整轮（扫描、报告、attempt、Redis 操作）；0/NULL/查询错误跳过整轮（0 Redis 写）。
- 取锁成功后，单一 `defer` 在所有正常/错误路径执行 `SELECT RELEASE_LOCK('seckill:reconcile')`，使用 detached bounded context（避免 worker ctx 已取消导致无法释锁）；返回非 1 或执行错误时，通过 `conn.Raw(func(any) error { return driver.ErrBadConn })` 强制丢弃底层连接并 `conn.Close()`，绝不放回池；随后日志告警，且不再发任何 Redis 写。MySQL 在会话关闭时释放 named lock，下一周期用新连接重新取锁。
- 理由：满足 Q3 A，跨副本无需 K8s API 权限/Lease 资源；锁覆盖整轮而非单 activity，避免两个副本分别修不同 activity 时仍发生跨轮竞态；连接级锁能通过关闭会话可靠释放。
- 备选：Kubernetes Lease（需额外 RBAC/协调，Q3 已拒绝）；ad-hoc Redis lock（锁与库存同存储，Redis 故障时无法保证单 leader，且 Q3 明确拒绝）；每 activity 取锁（无法覆盖整轮扫描/attempt 顺序，且事务/释放更频繁）。

### D2. durable attempt 表与两阶段（Q4 A）

- 新增 Seckill-owned 表 `seckill_reconcile_attempts`（详见 [data-model.md](./data-model.md)），字段含 `id`（attempt id）、`activity_id`、`observed_redis`（missing 时 NULL）、`target_available`、`action`、`reason`、`status`、`result_reason`、`started_at`、`finished_at`。
- 顺序强制：metric/log 报告 → `INSERT ... status='PENDING'` 自动提交成功 → Redis 动作 → `UPDATE ... SET status=终态 WHERE id=? AND status='PENDING'`。insert 失败则不写 Redis；finish 失败只日志，行保持 `PENDING`/unknown；后续周期不重用旧 attempt，不把 pending 改成 succeeded，只在重新读取后仍有新 mismatch 时新建 attempt。
- 理由：Redis 写不可回滚；持久化 pending 是「先审计后写」的强制前置。attempt 行是审计/追踪事实，不是库存权威；不写 Inventory ledger 以免冒充库存变更。
- 备选：仅 metric/log（不满足 Q4 A 的 durable 前置）；写 Inventory ledger（违反所有权且账本与库存变更耦合，Q4 已拒绝）；把 pending 重试扫成成功（无 Redis 确认证据，违反「不得标成功」）。

### D3. Redis CAS 写回与 TTL（Q1 A/Q3 A）

- 先 `GET stock`；`redis.Nil` 走 D4；其他错误/非整数值 fail-closed 跳过（不写）。有值时 `old == available` 为 consistent/no-op；`old < available` 只报告无 attempt；`old > available` 才进入修复候选。
- 修复候选且 opt-in：报告 → insert pending → 读 `PTTL`；`PTTL=-2`（pending 后 key 消失）→ 不写 Redis、finish `ABANDONED`；`PTTL=-1/0` → `FAILED`（`ttl_invalid`）；读取错误 → `FAILED`（`redis_error`）；`PTTL > 0` → 用单条 `EVAL` 执行 Lua CAS：
  - `current == observed` 且 `PTTL > 0` → `SET stock available KEEPTTL` 返回 1 → `SUCCEEDED`；
  - `current` 缺失或 `current != observed`（admission/另一写者改变）→ 返回 0 → `ABANDONED`；
  - `PTTL` 变成 -1/0（观测后变化）→ 返回 -1 → `FAILED`（不写）；`current` 消失 → 返回 0 → `ABANDONED`；
  - Redis 命令错误/超时 → `FAILED`。
- 成功证据只有 Lua 返回 1（或 D4 NX created）。写后读回只可能因合法 admission 变低，不作成功证明/不触发同 attempt 重写或回升；实现不强制做写后读回，测试自行读 Redis 断言状态。
- 理由：Redis 单线程执行 Lua 保证「比较当前值与 TTL + 写入 + 保留 TTL」原子；只向下修避免凭空增加可售库存（Q1 A）；`KEEPTTL` 保留活动 warmup 的剩余寿命，避免修复延长 key 生命周期。

### D4. 缺失 key 的 stock-only NX 重建（Q2 B）

- 仅当 `GET stock` 明确返回 `redis.Nil`、活动当前 READY/ACTIVE、bucket 不变量成立、已报告且 pending attempt 插入成功、opt-in 时：计算与 `warmup()` 相同的 TTL（`endAt-now+warmupTTL`，`<=0` 时取 `warmupTTL`；抽取共享 helper 避免漂移），单条 `SetNX(stockKey, available, ttl)`：
  - true（created）→ `SUCCEEDED`（`nx_created`），即使之后 admission 使读回低于 available 也不翻转/回升；
  - false（key 已被并发创建）→ `ABANDONED`（`nx_key_exists`），不覆盖；
  - 错误/超时 → `FAILED`（`redis_error`）。
- 不读写 meta/users/tokens/资格；meta 缺失时仍只创建 stock key，admission 因 `EXISTS meta == 0` 继续 fail-closed；读取错误/不可用绝不当 missing，不创建。
- 理由：Q2 B 限定只修 stock mirror；`SET NX PX` 原子不覆盖并发写者；meta 不重建避免伪造活动状态/资格。

### D5. 开关与配置（Q5 A）

- `Config.SeckillReconcileRepairEnabled bool`，env `SECKILL_RECONCILE_REPAIR_ENABLED`，默认 false；显式设置时严格解析布尔值，非法值启动失败（fail-closed，与现有 AI/warehouse 开关一致）。`Service.EnableReconcileRepair(bool)` 在 `cmd/seckill/main.go` 启动 workers 前设置，`reconcileOnce` 每轮读取当前值（测试可切换；生产变更需重启/重新部署）。
- flag off：仍执行单 leader 扫描与只读观测/报告（含 missing key 与 Redis<available 的 metric/log），但不读 PTTL、不建 attempt、不写 Redis；flag on 仅对 READY/ACTIVE 且满足前置的差异进入 attempt/修复。关闭开关即回到 report-only，DB bucket/ledger 不受影响。
- 部署接线：compose env 默认 `false`；Helm `seckill.reconcileRepairEnabled` 默认 false 并由 deployments template 渲染 `SECKILL_RECONCILE_REPAIR_ENABLED`；文档写清先 report-only 观察再 opt-in 与回滚方式。
- 备选：默认开自动修复（违反 Q5 A 与 fail-safe 上线）；仅运行时动态配置中心（本仓库 config 为启动加载，无动态 reload，不做额外配置中心改造）；开关只门控 CAS 不门控 missing key（违反 AC-9「含 missing key」）。

### D6. 报告、metric 与日志字段

- 复用 `SeckillReconcileMismatch`：`invariant`、`redis_db`（有 key 的 Redis != available 两个方向）、`redis_missing`（`redis.Nil` 缺失 key）。新增 label value 是向后兼容的新 series，并更新 `docs/services/seckill.md`。
- 修复相关结构化日志字段：`activity_id`、`observed`（missing 时为 null/“missing”，绝不为 0）、`target`（available）、`reason`（`redis_gt_available` / `redis_lt_available` / `missing_stock_key`）；invariant 日志保留 total/available/held/sold 并带 reason。读取错误/Inventory 失败/非 READY/ACTIVE/缺 bucket 记录 warn 日志并跳过；不建 attempt。
- 顺序测试通过包装 attempt store 与 Redis 包装器的共享事件序列验证：metric/log 报告发生在 pending insert 之前、pending commit 在 Redis 写之前；insert 失败时报告仍存在但 Redis 0 写。

### D7. 测试架构与故障注入 seam

- 真实 MySQL+Redis 集成测试（`reconcile_integration_test.go`）：`TEST_MYSQL_DSN` 派生 per-package schema（`scripts/test-dsn.sh ... seckill`），测试内建与迁移一致的 `seckill_activities`、`seckill_reconcile_attempts` 及 Inventory 权威 fixture 表（`seckill_stocks`/`seckill_stock_ledger`/`inventory_stocks` 仅作只读快照/断言，reconciler 不直连这些表）；stub `pb.InventoryServiceClient` 嵌入接口只覆盖 `GetSeckillStock`，从 fixture 表读并记录 Hold/Release/其他 RPC 调用计数（必须为 0）。真实 Redis 用 `TEST_REDIS_ADDR`，每个用例使用唯一 activity id 与 key 前缀隔离并在 cleanup 删除。
- 故障注入：
  - attempt store 用包内接口，测试包装默认 SQL store：可让 insert 失败、finish 失败（模拟结果更新失败/写后崩溃）、记录调用顺序。
  - Redis 用嵌入 `redis.UniversalClient` 的测试包装器：统计写方法（`Eval`/`SetNX` 等）次数；在委托前注入并发改值/删除/创建（CAS/NX 冲突与 abandoned）；可让 `PTTL`/`GET`/`Eval`/`SetNX` 返回错误/超时；不改变生产代码。
  - leader 并发：Inventory stub 的 `GetSeckillStock` 用 channel barrier 卡住持锁轮；第二个 Service 的 `reconcileOnce` 在持锁期间运行，断言 GET_LOCK 0、0 Redis 写/无 attempt，再放行第一轮。
  - 释放失败：锁 helper 的 release 可通过包内可替换函数/挂钩在真实连接上先 `KILL CONNECTION` 再执行真实 `RELEASE_LOCK`，触发错误并走丢弃连接路径；测试断言连接未回池且下一轮新连接能取锁。
  - 配置单测在 `internal/platform/config`；Lua 返回码可用真 Redis 集成测试覆盖（不必单独 mock Redis）。
- 真实环境要求：`TEST_MYSQL_DSN` 与 `TEST_REDIS_ADDR` 缺失时测试 skip；`make test-integration`/quickstart 显式设置并在实现后要求 PASS（SKIP 不算 PASS）。race 用 `go test -race -p 1 ./internal/services/seckill -run TestReconcile -count=1`。

## 未决/Unknowns

- 无 NEEDS CLARIFICATION；Clarify Q1–Q5 已 closed 并经 human 文本确认（SPEC-0025 §6 / ADR-0044）。
- 生产历史 Redis/DB 不变量与多副本真实部署未在本地验证，已列入 stop conditions/follow-ups；若实现中发现历史 bucket 不变量不成立，按 stop condition 停，不自动修。
- Redis 版本要求 `SET ... KEEPTTL`（>=6.0）；当前部署镜像/runbook 为 7.x，实现前只需确认环境实际版本，不引入新依赖；若发现目标环境低于 6.0，停并回 ADR（不降级为覆盖 TTL 的写）。
