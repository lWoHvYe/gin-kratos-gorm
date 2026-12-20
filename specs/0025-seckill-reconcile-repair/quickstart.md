# Quickstart — SECKILL-S4-RECONCILE-01 validation

**Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md) | **Contract**: [contracts/reconcile-repair-contract.md](./contracts/reconcile-repair-contract.md)

本文件是**实现后的验证指南**；当前尚未实现，不应声称以下场景已通过。

> 流程迁移（2026-12-20）：本文件中的旧验证门名称按 [spec-guide](../../docs/guides/spec-guide.md) 与 [high-risk-review](../../docs/guides/high-risk-review.md) 的新流程理解；旧 workflow 与校验脚本已移除。

## Prerequisites

- 先按 [docs/development.md](../../docs/development.md) §1 设置 repository-local caches/offline Go 环境（`.tmp/gocache`、`.tmp/modcache` 等），后续命令都在该环境运行。
- 真实 MySQL / Redis 可连（本地 compose 或等价环境）：
  - `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'`
  - `TEST_REDIS_ADDR='127.0.0.1:6379'`
  - 测试用 `scripts/test-dsn.sh "$TEST_MYSQL_DSN" seckill` 派生 per-package DB；不得多个包共用同一 schema。SKIP 不算 PASS。
- 迁移 `migrations/seckill/0005_reconcile_attempts.sql` 已应用到 `mall_seckill`（compose 可用 `make db-reset`/重跑 `01-schemas.sh`；K8s 用 migrate job）。测试内也可按同 DDL 建表。
- 需要 Redis >= 6.0（Lua `SET ... KEEPTTL`）；若目标环境低于 6.0，按 stop condition 停下回 ADR，不降级写。

## Red seam first（实现前）

先写核心集成测试并在旧 report-only `reconcile.go` 上运行，确认**红**：

```bash
TEST_MYSQL_DSN="$($PWD/scripts/test-dsn.sh "$TEST_MYSQL_DSN" seckill)" \
TEST_REDIS_ADDR="${TEST_REDIS_ADDR:-127.0.0.1:6379}" \
go test ./internal/services/seckill -run 'TestReconcileReportAndPendingBeforeRedisWrite|TestReconcileLowerRedisKeepsTTL|TestReconcileMissingKeyStockOnlyNX' -count=1
```

旧实现应失败：Redis 仍保持 `old > available`、缺失 key 未创建、无 attempt 行。保留首次失败命令/commit 到 `.tmp/review/SECKILL-S4-RECONCILE-01/`/tasks 记录，再实现转绿；不得用单元测试或 precheck 代替真实 seam。

## Targeted checks（实现后）

```bash
# config 开关：默认 false / opt-in true / 非法布尔启动失败
go test ./internal/platform/config -run SeckillReconcileRepair -count=1

# seckill 既有纯单测/回归（无 env 也应运行）
go test ./internal/services/seckill -run 'TestValidateFields|TestWarmupKeysUseClusterHashTag|TestTokenIsDeterministicAndHashed' -count=1

# 真实 MySQL + Redis 集成矩阵（含负例/并发/失败注入）
TEST_MYSQL_DSN="$($PWD/scripts/test-dsn.sh "$TEST_MYSQL_DSN" seckill)" \
TEST_REDIS_ADDR="${TEST_REDIS_ADDR:-127.0.0.1:6379}" \
go test ./internal/services/seckill -run 'TestReconcile' -count=1

# 并发/leader/race
TEST_MYSQL_DSN="$($PWD/scripts/test-dsn.sh "$TEST_MYSQL_DSN" seckill)" \
TEST_REDIS_ADDR="${TEST_REDIS_ADDR:-127.0.0.1:6379}" \
go test -race -p 1 ./internal/services/seckill -run 'TestReconcile' -count=1

# 回归：既有 admission Lua 测试
TEST_REDIS_ADDR="${TEST_REDIS_ADDR:-127.0.0.1:6379}" \
go test ./internal/services/seckill -run TestReserveScript -count=1

# 迁移/格式/构建门（make verify 不含 lint/集成；完整 CI 另含 lint/集成）
make migrations-check
make fmt-check vet test build arch dtm-contract
```

实现后 `make test-integration` 的 seckill 段也会运行新 reconciler MySQL+Redis 测试（见 Makefile 变更）；如该目标因环境缺失而 SKIP，不算通过。

## Scenario checklist（实现后必须全部满足）

1. **报告优先 + pending 先行（AC-1）**：opt-in、健康桶、Redis>available → metric `redis_db` 与带 `activity_id/observed/target/reason` 的日志先产生，随后提交 `PENDING` `CAS_LOWER` attempt（observed=old、target=available），最后才发 Redis 写；注入 attempt insert 失败 → Redis 值保持 old、0 次 Redis 写、无 pending 行，但报告已产生。
2. **向下修 + 保留 TTL（AC-2）**：Redis>available、PTTL>0 → CAS Lua 返回 set 确认，Redis 值变 available，TTL 保持（约原剩余时间，不延长）；attempt 同一行 `SUCCEEDED`；DB bucket/ledger snapshot 不变、无 Hold/Release RPC。PTTL=-1/0/PTTL 读取失败 → 不写 Redis（值不变）、attempt `FAILED`（`ttl_invalid`/`redis_error`）；pending 后 PTTL=-2（key 消失）→ attempt `ABANDONED`、不写。
3. **CAS 并发放弃（AC-3）**：在观测与 Lua 之间用 Redis 测试包装器把 stock 改为其它值或删除 → Lua 返回 0，本次不覆盖、attempt `ABANDONED`；下一周期重新读取后再决定；无超卖。
4. **单 leader + 释放失败（AC-4）**：真实 MySQL 两个连接/两个 reconciler 并发（Inventory stub barrier 卡住持锁轮）→ 未得锁的轮 0 Redis 写/0 attempt；持锁轮只成功修复一次；`-race` 通过；模拟 `RELEASE_LOCK` 失败（kill 连接后调用真实 release）→ 连接被丢弃不回池、释放失败后 0 Redis 写，下一周期新连接可重新 `GET_LOCK` 并完成修复。
5. **失败关闭前置（AC-5）**：Redis GET 错误或不可用（非 `redis.Nil`）、Inventory 读取失败、Inventory 缺 bucket、bucket `total != available+held+sold` 或负值、活动非 READY/ACTIVE（含观测后状态变化）→ 只报告/跳过，0 Redis 写/0 attempt；pending 后 PTTL 读错→same attempt `FAILED`（不是 0 attempt），DB bucket/ledger 不变，不重建 meta/users/tokens/资格。
6. **两阶段与 unknown（AC-6）**：pending→`SUCCEEDED`/`ABANDONED`/`FAILED` 映射正确（CAS 确认/NX created→succeeded；条件不成立/NX 未创建→abandoned；超时/TTL 非法→failed）；注入 finish 更新失败或模拟写后崩溃 → 行保持 `PENDING`/unknown、不标 succeeded、不重用该 attempt 再写 Redis；Redis 已一致时下一周期不建新 attempt，仍有差异时新建另一行 attempt；重复周期幂等、无额外库存释放。
7. **缺失 key stock-only（AC-7）**：key 明确缺失（`redis.Nil`）且 opt-in：先报告+pending，再 `SetNX` 只创建 `seckill:{id}:stock = available`（TTL 同 warmup 规则）；created→`SUCCEEDED`（即使随后读回被 admission 降低也不翻转/不回升）；并发包装器先创建 key → `ABANDONED` 不覆盖；meta/users/tokens/资格保持原值；**meta 缺失**时仍只创建 stock key（1 次 Redis 写、meta 仍缺失、admission 脚本返回 not_warm 拒绝）；GET/read error 不重建。
8. **Redis 低于 available（AC-8）**：Redis<available → metric `redis_db` + log(`redis_lt_available`)、0 次 Redis 写/不上调、无 attempt 行、DB bucket/ledger 不变（flag on/off 相同）。
9. **开关默认关闭/回滚（AC-9）**：config 默认 `SECKILL_RECONCILE_REPAIR_ENABLED=false`；off 时含 missing key 与 Redis>available 在内 0 Redis 写、0 attempt、只 report-only；显式 opt-in 才进入 attempt；再把开关设回 false → 回到 report-only、0 写、DB bucket/ledger 不变；compose/Helm 默认渲染 false。
10. **回归**：既有 admission/expiry/DLQ/warmup 行为不变，既有 tests 全绿；`make migrations-check` 通过；文档 `docs/services/seckill.md` 已同步新开关/metric/attempt/回滚语义。

## Rollout / rollback 演练（部署后）

1. 先应用 additive migration `0005_reconcile_attempts.sql`；旧代码可忽略新表。
2. 部署默认 off（`SECKILL_RECONCILE_REPAIR_ENABLED=false`），观察 report-only 的 metric/log（含 `redis_missing`、`redis_lt_available`/`redis_gt_available`），确认无 attempt 行/0 Redis 写。
3. 显式 opt-in 开启一个环境，观察 attempt 表 `SUCCEEDED/ABANDONED/FAILED/PENDING` 分布、Redis stock 与 Inventory available、无异常写。
4. 回滚：将开关设回 false 并重新部署/重启；确认回到 report-only、DB bucket/ledger 不变；保留 attempt 表与已有行可查；无需破坏性 DB 回滚。

## 实现后作者验证（独立代码审查前）

- 按 [docs/guides/high-risk-review.md](../../docs/guides/high-risk-review.md) 在**同一环境/同一 head** 连续执行真实 MySQL+Redis seam E2E 两次，另加负例/并发/race；记录实际命令/退出码/未覆盖/残留到 `.tmp/review/SECKILL-S4-RECONCILE-01/A-VERIFY.md`（不提交）。
- 确认 diff 在 plan 的改动范围内、`make verify` 与目标集成通过；不写 PASS/AC/Release（作者不自标）。
- 未覆盖项（生产历史不变量、真实多副本部署、全量镜像重建）按 stop condition/follow-up 记录，不当作已通过。
