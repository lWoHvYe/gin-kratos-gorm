# Data Model — SECKILL-S4-RECONCILE-01

**Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md) | **ADR**: [0044](../../docs/adr/0044-seckill-reconcile-repair.md)

本 change 只新增一张 Seckill-owned 审计表；不修改 Inventory 表、活动表、资格表或 Redis 其他镜像。

## 新增表：`mall_seckill.seckill_reconcile_attempts`

迁移文件：`migrations/seckill/0005_reconcile_attempts.sql`（`CREATE TABLE IF NOT EXISTS`，additive，无回填，无 down migration；旧代码忽略该表）。

| 列 | 类型 | 约束/语义 |
|---|---|---|
| `id` | `BIGINT NOT NULL AUTO_INCREMENT` | PK；attempt id（每次真实修复尝试唯一） |
| `activity_id` | `BIGINT NOT NULL` | seckill 活动 id；与 `seckill_activities.id` 对应（不建 FK，沿用本仓迁移风格） |
| `observed_redis` | `BIGINT NULL` | 观测到的 Redis stock；`CAS_LOWER` 必为非 NULL；`CREATE_STOCK`（key 明确缺失）为 NULL；**不得用 0 代表 missing** |
| `target_available` | `BIGINT NOT NULL` | 本次写入目标 = 当次 Inventory `available`，必须 >= 0 |
| `action` | `VARCHAR(16) NOT NULL` | `CAS_LOWER`（已有 key 向下修）或 `CREATE_STOCK`（missing-key stock-only NX 创建） |
| `reason` | `VARCHAR(32) NOT NULL` | 触发原因：`redis_gt_available`（CAS_LOWER）或 `missing_stock_key`（CREATE_STOCK） |
| `status` | `VARCHAR(16) NOT NULL DEFAULT 'PENDING'` | `PENDING` / `SUCCEEDED` / `ABANDONED` / `FAILED` |
| `result_reason` | `VARCHAR(64) NOT NULL DEFAULT ''` | 终态原因（见下表）；`PENDING` 时为空 |
| `started_at` | `DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)` | insert pending 时间 |
| `finished_at` | `DATETIME(3) NULL` | 写终态时间；`PENDING` 保持 NULL |

索引/约束（与现有迁移风格一致，使用 CHECK 约束枚举）：

```sql
CREATE TABLE IF NOT EXISTS seckill_reconcile_attempts (
  id BIGINT NOT NULL AUTO_INCREMENT,
  activity_id BIGINT NOT NULL,
  observed_redis BIGINT NULL,
  target_available BIGINT NOT NULL,
  action VARCHAR(16) NOT NULL,
  reason VARCHAR(32) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  result_reason VARCHAR(64) NOT NULL DEFAULT '',
  started_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  finished_at DATETIME(3) NULL,
  PRIMARY KEY (id),
  KEY idx_seckill_reconcile_attempt_activity (activity_id, started_at),
  KEY idx_seckill_reconcile_attempt_status (status, started_at),
  CONSTRAINT chk_seckill_reconcile_attempt_status CHECK (status IN ('PENDING','SUCCEEDED','ABANDONED','FAILED')),
  CONSTRAINT chk_seckill_reconcile_attempt_action CHECK (action IN ('CAS_LOWER','CREATE_STOCK')),
  CONSTRAINT chk_seckill_reconcile_attempt_target CHECK (target_available >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

> 说明：上面是计划中的 DDL 契约，实际文件由实现阶段创建并纳入 `make migrations-check`。

## 状态机（同一 attempt 行）

```text
INSERT PENDING
  ├─ CAS Lua 返回 1 ("set confirmed") / NX 返回 created ──────> SUCCEEDED
  ├─ CAS 条件不成立（current!=observed 或 Lua 时 key 消失）/
  │  NX 未创建（key 已被并发创建）────────────────────────────> ABANDONED
  ├─ PTTL = -2（Pending 后 key 消失）────────────────────────> ABANDONED
  ├─ PTTL = -1/0 / PTTL 读取错误 / Redis 错误或超时 /
  │  Lua 返回 TTL 非法 ──────────────────────────────────────> FAILED
  └─ finish UPDATE 失败/进程崩溃（Redis 动作后）──────────────> 保持 PENDING（unknown，永不自动补标 SUCCEEDED）
```

| 终态/原因 | `result_reason` 建议值 | 说明 |
|---|---|---|
| `SUCCEEDED` (CAS_LOWER) | `cas_applied` | Lua 原子确认当前值==observed 且 TTL>0 并 `SET available KEEPTTL` |
| `SUCCEEDED` (CREATE_STOCK) | `nx_created` | `SetNX` 返回 true 创建 stock key；后续读回更低不翻转 |
| `ABANDONED` (CAS_LOWER) | `cas_not_applied` | current 缺失（含 PTTL=-2）或 != observed；本次无写 |
| `ABANDONED` (CREATE_STOCK) | `nx_key_exists` | 并发写者已创建 key；本次未覆盖 |
| `FAILED` (任一) | `ttl_invalid` / `redis_error` | PTTL=-1/0（永久/无有效 TTL）、PTTL 读错、Redis 命令错误/超时；无成功写（超时结果未知时按 Spec 记 failed，下轮重读） |
| `PENDING` | `''` | insert 成功但 finish 未成功（更新失败/崩溃）；未知，不重用该 attempt 写 Redis |

不变量：

- 插入必须在 Redis 写之前且已提交；`insertPending` 失败时该活动本轮 0 Redis 写。
- 终态更新只允许 `UPDATE ... SET status=?, result_reason=?, finished_at=NOW(3) WHERE id=? AND status='PENDING'`；不得更新非 PENDING 行，不得把 PENDING 行判为 SUCCEEDED。
- 每个活动每轮至多一个 attempt；`CAS_LOWER` 只在 `observed_redis > target_available` 且 `PTTL > 0`（预检）时尝试；`CREATE_STOCK` 只在明确 `redis.Nil` 时尝试；Redis < available 永不创建 attempt。
- 新 attempt 只由新观测产生；旧 pending 行留作 unknown 审计，不阻止在本轮一致时不建新 attempt、仍不一致时新建一行。

## 既有实体/外部状态（本 change 只读或按契约写）

| Entity / Key | Owner | 本 change 权限 | 说明 |
|---|---|---|---|
| `mall_inventory.seckill_stocks`（`total/available/held/sold/status`） | Inventory | **只读**（经 `Inventory.GetSeckillStock`） | 权威桶；只允许 `total = available + held + sold` 且各项 >= 0 时作为修复目标；不得直接写表、不得写 ledger |
| `mall_inventory.seckill_stock_ledger` | Inventory | **不写** | 本 change 不调用 Hold/ReleaseSeckillStock，不冒充库存变更 |
| `mall_inventory.inventory_stocks` / 正常库存 | Inventory | **不写** | 非目标 |
| `mall_seckill.seckill_activities`（`id,status,end_at,...`） | Seckill | **只读**（scan + 动作前 freshness 重读） | 仅 READY/ACTIVE 在范围内；`end_at` 用于 missing-key warmup TTL 计算 |
| `mall_seckill.seckill_qualifications` | Seckill | **不写** | 不改资格状态/不重建 |
| Redis `seckill:{<id>}:stock` | Seckill | **受控写** | CAS_LOWER 向下写 available 保留 TTL；Q2 B NX 仅在 key 缺失时创建；其余不写 |
| Redis `seckill:{<id>}:meta` / `users` / `tokens` | Seckill | **不写** | 不重建/删除/修改资格与 meta；meta 缺失时 admission 仍 fail-closed |
| `mall_seckill.seckill_reconcile_attempts` | Seckill | **新增读写** | 唯一审计/尝试记录；只插入 PENDING 和更新同一行终态 |

## 配置模型

| 项 | 默认 | 语义 |
|---|---|---|
| `SECKILL_RECONCILE_REPAIR_ENABLED`（`Config.SeckillReconcileRepairEnabled`） | `false` | 全局自动修复开关；false：只读观测/报告，含 missing key 在内 0 Redis 写、无 attempt；true：对满足前置的 READY/ACTIVE 差异进入 attempt/修复；非法布尔值启动失败（fail-closed） |

- 关闭开关即回到 report-only；DB bucket/ledger 不变；已写 attempt 行保留可查。
- 部署传递：compose env 与 Helm `seckill.reconcileRepairEnabled` 默认 false；开启需显式 opt-in。

## 报告/日志模型

| 场景 | Metric `SeckillReconcileMismatch` label | 结构化 log 字段/ reason | attempt |
|---|---|---|---|
| DB bucket invariant 破坏/负值 | `invariant` | `activity_id,total,available,held,sold,reason=invariant`（error） | 无 |
| 有 key：Redis > available | `redis_db` | `activity_id,observed=old,target=available,reason=redis_gt_available`（error） | opt-in 时 `CAS_LOWER` |
| 有 key：Redis < available | `redis_db` | `activity_id,observed=old,target=available,reason=redis_lt_available`（error） | 无（永不 attempt） |
| Redis 明确缺失 `redis.Nil` | `redis_missing` | `activity_id,observed=null/missing,target=available,reason=missing_stock_key`（error log） | opt-in 时 `CREATE_STOCK` |
| Redis GET 读取错误/不可用、非整数（attempt 前） | 无新增 metric | warn log（activity_id,error） | 无 |
| pending 后 PTTL 读错 / PTTL=-1/0 | 无新增 metric | error log（activity_id,error） | CAS_LOWER: `FAILED` (`redis_error`/`ttl_invalid`) |
| pending 后 PTTL=-2（key 消失） | 无新增 metric | warn log（activity_id） | CAS_LOWER: `ABANDONED` (`cas_not_applied`) |
| Inventory 读取失败/缺 bucket | 无新增 metric | warn log（activity_id,error/reason） | 无 |
| 非 READY/ACTIVE（fresh 检查） | 无新增 metric | 跳过（可 debug/warn） | 无 |

- 报告（metric + log）必须先于 pending insert；两者都成功（metric 已增、log 已发、insert 已提交）才可进入 Redis 写。missing 的 observed 在日志和数据行都用 NULL/`missing`，绝不写成 0。
