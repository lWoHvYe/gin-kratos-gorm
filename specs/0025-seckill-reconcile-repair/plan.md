# Implementation Plan: Seckill S4 自动对账与安全修复

**Branch**: `0025-seckill-reconcile-repair` | **Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md)  
**Plan version**: 1.0.0（2026-12-20；流程按 ADR-0045 迁移；机制以 ADR-0044 为准）

> **流程迁移（2026-12-20）**：GOV-SPECKIT-REALIGN-01 已删除旧的自建 workflow 和流程校验器。后续按 [spec-guide](../../docs/guides/spec-guide.md) 的高风险原生路径与 [high-risk-review](../../docs/guides/high-risk-review.md) 执行；本文旧 workflow、审查门与范围 gate 的记录仅作历史，不再作为门禁或命令入口。产品范围、AC 与实现内容不变。

## Summary

把现有 report-only 的 Seckill reconciler（`internal/services/seckill/reconcile.go`）升级为**默认关闭、显式 opt-in 的有界自动修复**：每轮从 MySQL 专用连接获取 `GET_LOCK('seckill:reconcile', 0)` 单 leader，扫描 READY/ACTIVE 活动，读取 Inventory 权威 `seckill_stocks` 与 Redis `seckill:{<id>}:stock`。差异先产生 metric/log 报告，再写 Seckill-owned durable attempt（`PENDING`）后才允许 Redis 写：

- 仅修 Redis > DB available：Redis Lua CAS 在 `current == observed` 且 `PTTL > 0` 时 `SET available KEEPTTL`；确认 set 才是成功，PTTL 非法 fail-closed。
- Redis < DB available 只报告，不建 attempt、不写 Redis、不上调。
- Redis 明确缺失（`redis.Nil`）且 opt-in 时，仅用 NX 创建 `seckill:{id}:stock = DB available`（TTL 同 warmup 规则），不重建 meta/users/tokens/资格。
- 不变量破坏、读取错误/不可用、Inventory 失败、非 READY/ACTIVE、未知/缺失 bucket 一律不写 Redis。
- 不写 Inventory 的 `seckill_stocks`/`seckill_stock_ledger`/`inventory_stocks`，不调用 Hold/Release RPC。

## Technical Context

**Language/Version**: Go（仓库 `go.mod`：go 1.27.0 / toolchain 1.27.5；不新增依赖）  
**Primary Dependencies**: `database/sql` + `go-sql-driver/mysql`（`db.Conn` / `GET_LOCK` / `RELEASE_LOCK`）、`github.com/redis/go-redis/v9`、`internal/platform/config`、`internal/platform/metrics`；既有 `pb.InventoryServiceClient.GetSeckillStock`  
**Storage**: MySQL `mall_seckill` 新增 `seckill_reconcile_attempts`（迁移 `migrations/seckill/0005_reconcile_attempts.sql`，additive）；既有 `seckill_activities`；只读 Inventory 权威（经 gRPC）；Redis 只写 `seckill:{<id>}:stock`  
**Testing**: Go 单元测试（config、Lua/状态判定）；真实 MySQL + Redis 集成测试（`TEST_MYSQL_DSN` 经 `scripts/test-dsn.sh ... seckill`、`TEST_REDIS_ADDR`）；失败注入/负例/并发/`-race`；`make migrations-check`；SKIP 不算 PASS  
**Target Platform**: Linux 后端微服务（seckill）；MySQL 8 / Redis 单机、Sentinel、Cluster 均用现有客户端  
**Project Type**: 后端微服务（单仓库 Go）  
**Performance Goals**: 不改变正常 admission 吞吐；低频 reconciler 保持每轮 30s、每轮最多 100 个 READY/ACTIVE 活动；每活动至多 1 次 durable insert + 1 次 durable update + 至多 1 次 Redis 写（CAS 或 NX）  
**Constraints**: 默认关闭开关（`SECKILL_RECONCILE_REPAIR_ENABLED=false`）；未 opt-in 时 0 Redis 写且无 attempt；fail-closed；不新增 proto/RPC、不改 Inventory schema/ledger、不改 admission/expiry/DLQ 正常路径、不引入 Kubernetes Lease 或 ad-hoc Redis lock  
**Scale/Scope**: 约 `internal/services/seckill/reconcile.go` + `service.go` + 新增集成测试、config、cmd/seckill、1 个 seckill 迁移、deploy env 开关、服务文档、Makefile integration 项

## Constitution Check

*GATE: PASS（按当前宪法 v8.0.0；无违反、无 Complexity Tracking 项）*

- **契约**：行为/AC/状态所有权/兼容均由已批准 SPEC-0025 + ADR-0044 定义；本 change 不改 Inventory 写入所有权，不新增公开接口；迁移为 Seckill-owned additive 表。
- **审查与记录**：高风险；Clarify Q1–Q5 已 human 确认并 closed；实施前独立审查与实现后独立代码审查按 high-risk-review 执行；核心 seam 测试先红后绿。
- **人类与记录**：AC 状态由审查者写；Release record 由人类/审查者流程写清 SPEC-0004 AC-SECK-11 的替代；作者不提前改 SPEC-0004 或自标 AC 状态；证据/审查材料仅放 `.tmp/review/`。
- **流程**：无治理语义变更；单 change 单 outcome；Spec Kit 主体在 `specs/0025-seckill-reconcile-repair/`；`docs/implementation/` 不承载当前 plan/tasks。
- **Greenfield**：不适用。
- **交付范围**：§0 保留已批准的 outcome/done_when/scope/verification 作为范围/验收记录；行为变更含负例/并发/故障注入；这些不再新增流程门或由脚本检查。
- **ADR 触发（宪法 §I.5）**：命中 ADR-0044（跨服务库存一致性、并发/leader、状态机/迁移）；已存在且约束本 plan。
- **工程不变量（宪法 §III）**：C1 幂等/事务/恢复（durable pending + CAS/NX 确认 + 单 leader + 全路径释锁）；C2/C3 Inventory 事实权威与多仓边界不被绕过；C5 不引入未批准技术栈。

## Project Structure

### Documentation (this feature)

```text
specs/0025-seckill-reconcile-repair/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/
│   └── reconcile-repair-contract.md
├── quickstart.md
└── tasks.md              # generated later by /speckit-tasks (not created by /speckit-plan)
```

### Source Code (repository root)

```text
cmd/seckill/
└── main.go               # pass cfg.SeckillReconcileRepairEnabled to Service before workers

internal/platform/config/
├── config.go             # Config field + strict SECKILL_RECONCILE_REPAIR_ENABLED parsing (default false)
└── config_ha_test.go     # default/off, opt-in, invalid fail-closed tests (or new test file)

internal/services/seckill/
├── service.go            # reconcileRepairEnabled field + EnableReconcileRepair(bool); shared warmup TTL helper
├── reconcile.go          # leader lock, scan, decision/report, attempt store, CAS Lua, NX missing-key repair
├── reconcile_test.go     # pure/unit helpers and config-adjacent tests (as needed)
└── reconcile_integration_test.go  # real MySQL + Redis matrix, failures, concurrency, race

migrations/seckill/
└── 0005_reconcile_attempts.sql    # additive Seckill-owned durable attempt table

deploy/compose/services.yml                       # SECKILL_RECONCILE_REPAIR_ENABLED default false passthrough
deploy/k8s/charts/mall/values.yaml                # seckill.reconcileRepairEnabled: false
deploy/k8s/charts/mall/templates/deployments.yaml # seckill env SECKILL_RECONCILE_REPAIR_ENABLED
Makefile                                          # test-integration seckill reconcile block
docs/services/seckill.md                          # reconciler/flag/metric/rollback behavior update
```

**Structure Decision**: 所有代码改动落在既有 seckill 包、config、cmd/seckill、seckill 迁移与部署 env 接线；测试与实现同包；不改 Inventory/Order/Payment/AfterSales/Fulfillment、api/proto、go.mod/go.sum、其他服务迁移。

## Complexity Tracking

无 Constitution violation；无复杂度例外。CAS Lua 与两阶段 attempt 是实现 ADR-0044 必需机制，不是额外抽象层。

## 0. 已批准的范围与验收记录（历史字段，非流程门）

```yaml
change_id: SECKILL-S4-RECONCILE-01
risk: high_risk
high_risk: true

outcome: >
  Seckill reconciler 在默认关闭的 opt-in 开关下，通过 MySQL 单 leader + 报告优先 +
  两阶段 durable attempt + Redis CAS/NX，仅把 Redis stock > DB available 的差异调低到
  available、并仅重建明确缺失的 stock key；其余差异只报告，Inventory bucket/ledger 不变。

done_when:
  - 可修复差异（Redis>available 或 redis.Nil missing-key）在 opt-in 下先产生 metric/log 报告并成功提交 pending attempt 后才写 Redis；插入失败时 Redis 值/缺失状态不变
  - Redis>available 且 PTTL>0：CAS Lua 仅当当前值==observed 时写 available 并保留 TTL；确认 set 后同一 attempt 变 succeeded；PTTL=-1/非法/读错 fail-closed 不写并记 failed
  - Redis<available：仅 metric/log 报告，0 Redis 写、无 attempt 行、DB bucket/ledger 不变
  - redis.Nil 缺失且 opt-in：先报告+pending，再 NX 只创建 stock key=available（TTL 同 warmup）；created→succeeded（随后读回更低不翻转）；并发创建→abandoned；不创建/不改 meta/users/tokens/资格；meta 缺失仍只建 stock key 且 admission 拒绝；read error 不重建
  - 整轮由 MySQL 专用连接 GET_LOCK('seckill:reconcile',0) 单 leader 覆盖；未得锁 0 Redis 写；全路径 RELEASE_LOCK，释放非 1/失败丢弃连接不回池且不再写 Redis，下一周期新连接可再取锁；并发仅一个成功修复
  - attempt 两阶段状态机正确：CAS set / NX created→succeeded，条件不成立/NX 未创建→abandoned，Redis 错误/超时/TTL 非法→failed；结果更新失败/写后崩溃保持 pending/unknown，不重用 attempt 再写 Redis、不标成功；重复周期一致状态不建 attempt/不写 Redis
  - 默认开关关闭时含 missing key 在内 0 Redis 写、无 attempt、只 report-only；opt-in 才进入 attempt；关闭开关回到 report-only；DB bucket/ledger 不变
  - 不变量破坏、Inventory 读取失败/缺 bucket、非 READY/ACTIVE、Redis 读错误/不可用：只报告或跳过，0 Redis/DB 写（唯一例外是 opt-in 的 missing-key stock-only 创建）
  - 现有 admission/expiry/DLQ/warmup 行为与既有 tests 不回归；新集成 tests 真实 MySQL+Redis 通过且 `-race` 通过；迁移检查通过

scope:
  change_paths:
    - specs/0025-seckill-reconcile-repair/
    - internal/services/seckill/
    - internal/platform/config/
    - cmd/seckill/
    - migrations/seckill/
    - Makefile
    - deploy/compose/services.yml
    - deploy/k8s/charts/mall/values.yaml
    - deploy/k8s/charts/mall/templates/deployments.yaml
    - docs/services/seckill.md
  out_of_scope_paths:
    - migrations/inventory/
    - migrations/order/
    - migrations/payment/
    - migrations/fulfillment/
    - migrations/identity/
    - migrations/cart/
    - migrations/catalog/
    - migrations/pricing/
    - migrations/aftersales/
    - api/
    - internal/services/inventory/
    - internal/services/order/
    - internal/services/payment/
    - internal/services/fulfillment/
    - internal/services/aftersales/
    - internal/services/gateway/
    - internal/services/admin/
    - docs/adr/
    - docs/implementation/
    - go.mod
    - go.sum
    - .gitignore
    - .dsh/
    - .specify/memory/
    - .specify/scripts/
    - .specify/templates/
    - .specify/presets/
    - .specify/extensions/
    - .specify/workflows/

verification:
  - ac: SECK-AC-1
    check: test
    ref: "internal/services/seckill/reconcile_integration_test.go TestReconcileReportAndPendingBeforeRedisWrite（含 insert 失败 0 Redis 写、metric/log 字段/顺序）"
    expected: PASS
  - ac: SECK-AC-2
    check: test
    ref: "TestReconcileLowerRedisKeepsTTL（CAS set、KEEPTTL、PTTL=-1/非法不写、DB bucket/ledger 不变）"
    expected: PASS
  - ac: SECK-AC-3
    check: test
    ref: "TestReconcileCASConflictAbandons（observed 与写间并发改值/删除 → abandoned，不覆盖，下周期重读）"
    expected: PASS
  - ac: SECK-AC-4
    check: test
    ref: "TestReconcileLeaderLock（真实 MySQL 两连接并发、未得锁 0 写、仅一次修复、释放失败丢连接后下周期可取锁，-race）"
    expected: PASS
  - ac: SECK-AC-5
    check: test
    ref: "TestReconcileFailClosedReadErrorsAndPreconditions（Redis 读错/不可用、Inventory 错/缺 bucket、invariant broken、非 READY/ACTIVE：只报告/跳过、0 Redis/DB 写）"
    expected: PASS
  - ac: SECK-AC-6
    check: test
    ref: "TestReconcileAttemptTwoPhaseAndUnknown（pending→succeeded/abandoned/failed、超时 failed、结果更新失败/崩溃保持 pending、不重用/不标成功、重复周期幂等）"
    expected: PASS
  - ac: SECK-AC-7
    check: test
    ref: "TestReconcileMissingKeyStockOnlyNX（redis.Nil 与 read error 区分、NX 只建 stock key+TTL、created→succeeded、并发创建 abandoned、meta/users/tokens 不变、meta 缺失仍只建 stock 且 admission 拒绝）"
    expected: PASS
  - ac: SECK-AC-8
    check: test
    ref: "TestReconcileRedisBelowAvailableReportOnly（Redis<available 值不变、0 写、无 attempt、DB 不变）"
    expected: PASS
  - ac: SECK-AC-9
    check: test
    ref: "TestReconcileRepairFlagDefaultOff + internal/platform/config TestSeckillReconcileRepairFlag（默认/off 含 missing 0 写无 attempt；opt-in 才 attempt；关闭回 report-only）"
    expected: PASS
  - ac: 回归/迁移
    check: test
    ref: "既有 seckill tests + make migrations-check + go test ./internal/platform/config -count=1"
    expected: PASS
  - negative: "invariant broken / Redis 读错或不可用 / Inventory 失败或缺失 bucket / 非 READY/ACTIVE / PTTL<=0 / CAS 条件不成立 / NX 未创建 / attempt insert 或结果更新失败 → 断言行/RPC/Redis 副作用为 0 或状态为 abandoned/failed/pending，绝不写错方向或伪造成功"

deadline:
  timebox: 高风险 2–3 turns，上限 4（human gate/审查等待不计）
blockers: []
follow_ups:
  - S4 其余项（WAF/容量/k6/HA/Ambient/runbook，lead，2026-12-31；本 change 不宣称 S4 全清）
  - 生产历史 Redis/DB/ledger 不变量实查（lead，2026-12-31）
  - 全量 Redis 镜像/资格重建（另案；Q2 B 仅 stock-only）
  - SPEC-0004 AC-SECK-11 / §3.4 的替代口径由 Release record 写清（本 plan 不改原文本）
```

> 范围说明：`specs/0025-seckill-reconcile-repair/` 纳入本次变更 diff；`change_paths`/`out_of_scope_paths` 只是改动范围说明，不再有范围脚本门。既有未跟踪的 `.specify/workflows/runs/` 与 `docs/analysis/` 不属于本 change，实施不得修改。

## ADR Constraints

| ADR | Revision | 条款 | 不变量 | MUST / MUST NOT | 验证 |
|---|---|---|---|---|---|
| ADR-0044 | 2026-12-20（human gate 已批 Spec/ADR） | 决策 1（Q1 A） | Inventory bucket/ledger 权威；只修 Redis mirror 且只向下 | MUST 仅将 Redis>available 调到 available；MUST NOT 写 Inventory 表/账本/正常库存、调用 Hold/Release、或上调 Redis<available | AC-2/8 tests；fake Inventory 记录 0 次 Hold/Release；DB 快照不变 |
| ADR-0044 | 同上 | 决策 2（Q3 A） | 单 leader + 整轮专用连接锁 | MUST 每轮 `db.Conn` + `GET_LOCK('seckill:reconcile',0)` 覆盖全部扫描/报告/attempt/Redis；MUST 全路径 `RELEASE_LOCK`；释放非 1/错误 MUST 丢弃连接不回池；MUST NOT 用 K8s Lease/ad-hoc Redis lock | AC-4 真实 MySQL 并发/释放失败/race tests |
| ADR-0044 | 同上 | 决策 3（Q3 A） | 安全 CAS 与 TTL | MUST 观测 old+PTTL；仅 old>available 且 PTTL>0 才 Lua CAS（current==old 且 PTTL>0 → SET available KEEPTTL）；PTTL=-1/非法 MUST fail-closed；CAS/NX 确认才是成功证据；读回 MUST NOT 作为成功/失败依据或触发重写 | AC-2/3/6/7 tests |
| ADR-0044 | 同上 | 决策 4/5（Q4 A） | 报告优先 + 两阶段 durable attempt | MUST metric/log 先于 Redis 写且 pending row commit 先于 Redis 写；insert 失败 MUST NOT 写 Redis；终态映射 succeeded/abandoned/failed；结果更新失败/崩溃 MUST 保持 pending/unknown、MUST NOT 重用 attempt 再写 Redis 或标成功；MUST NOT 写 Inventory ledger | AC-1/6/7 tests（含顺序/失败注入/崩溃模拟） |
| ADR-0044 | 同上 | 决策 6（Q5 A） | 默认关闭的全局开关 | MUST 默认 false；off 时含 missing key 0 Redis 写、无 attempt、只 report-only；opt-in 才进入 attempt；范围限 READY/ACTIVE；关闭即回 report-only；DB bucket/ledger 不变 | config tests + AC-9 tests |
| ADR-0044 | 同上 | 决策 7（Q2 B） | 缺失 key 仅 stock-only NX | MUST 仅在 `redis.Nil` 且 READY/ACTIVE/健康 bucket/report+pending 成功后，NX 创建 stock key（TTL 同 warmup）；并发创建 MUST 放弃；MUST NOT 改 meta/users/tokens/资格；meta 缺失仍可只写 stock 且 admission 仍 fail-closed；读错 MUST NOT 重建 | AC-7 tests（含 meta 缺失与 admission 拒绝） |
| ADR-0044 | 同上 | 不变量/stop conditions | 不掩盖损坏、不双权威 | MUST 不变量破坏只报告/人工；MUST NOT 把 missing 当 0/无限；SPEC-0004 AC-SECK-11 在 Release record 写清替代前不修改原文本 | AC-5 tests；quickstart/rollout 检查；Release 后置 |

- 冲突处理：Spec/plan 与 ADR 冲突 → 停止并列冲突与证据，不自行取舍。
- 不得用 plan 代替 ADR；机制、状态机、并发、迁移以 ADR-0044 为准。

## 实施顺序与 seam

1. **迁移与数据模型**：新增 `migrations/seckill/0005_reconcile_attempts.sql`（`CREATE TABLE IF NOT EXISTS seckill_reconcile_attempts`，字段/索引/CHECK 见 [data-model.md](./data-model.md)）；additive、无回填、无 down migration。实现后 `make migrations-check` 必须通过。
2. **配置与开关**：`internal/platform/config` 新增 `SeckillReconcileRepairEnabled bool`，env `SECKILL_RECONCILE_REPAIR_ENABLED`，默认 false，非法布尔值启动报错（fail-closed）；`Service` 新增字段与 `EnableReconcileRepair(enabled bool)`，`cmd/seckill/main.go` 在启动 workers 前调用；compose/Helm 显式透传默认 false。测试覆盖默认/true/非法值。
3. **尝试存储与测试缝**：
   - `reconcile.go` 定义包内 `reconcileAttemptStore`（`insertPending` / `finish`），默认 SQL 实现直接使用 `s.db` 单行 INSERT/UPDATE（insert 自动提交后才允许 Redis 写；finish 仅 `UPDATE ... WHERE id=? AND status='PENDING'`）。测试可包装默认 store 注入 insert/update 失败与顺序观测；生产不增加分支语义。
   - Redis 写入用单条 `EVAL`（CAS Lua）和单条 `SetNX`（missing key），便于测试用包装 `redis.UniversalClient` 计数写命令并在委托前注入并发改值/创建；读用 `GET`/`PTTL`。
   - 锁生命周期提取为包内 helper；测试通过包装/替换 release 函数在真实 MySQL 上注入释放错误（例如先 kill 该连接再执行真实 `RELEASE_LOCK`），验证丢弃连接与下周期重获锁；并发 leader 测试用 Inventory stub barrier 确定性卡住第一轮。
4. **reconciler 核心（按 Spec §2 顺序）**：
   - `reconcileOnce(ctx)`：`db.Conn(ctx)` → `SELECT GET_LOCK('seckill:reconcile', 0)`；仅返回 1 执行整轮；`GET_LOCK` 0/错误/停止流程整轮 0 Redis 写；取锁后用单一 defer 在所有正常/错误路径用 detached bounded context `SELECT RELEASE_LOCK('seckill:reconcile')`；返回非 1 或错误 → `conn.Raw(... driver.ErrBadConn)` 丢连接并 `conn.Close()`，不得再发 Redis 写；正常释放才允许连接回池。释放失败日志/告警。
   - 扫描 READY/ACTIVE 活动（沿用 LIMIT 100）；每活动先读 Inventory `GetSeckillStock`（失败/NotFound → log warn/skip，不写）→ 校验 `total=available+held+sold` 且各值 >=0（失败 → `invariant` metric+error log/skip，不写）→ 在报告/修复前重读活动 `status,end_at`（不再是 READY/ACTIVE/已删除 → skip）。
   - Redis 观测：`s.cache == nil` → log/skip；`GET stock`：`redis.Nil` → missing 分支；其他错误/非整数 → log warn/skip（不重建、不写）；有值 old 与 available 比较。
   - 决策/报告：
     * old == available：consistent/no-op（不报告、不建 attempt、不写）。
     * flag off：任何 mismatch（old>available、old<available、missing）只 metric+log，0 attempt/0 Redis 写。
     * old < available：metric `redis_db` + log（reason `redis_lt_available`，activity/observed/target），无 attempt、无 Redis 写。
     * old > available：metric `redis_db` + log（reason `redis_gt_available`）；opt-in 才继续。
     * missing（redis.Nil）：metric `redis_missing` + log（reason `missing_stock_key`，observed 为 null/missing 绝不写 0）；opt-in 才继续。
   - Durable attempt + Redis 动作（仅 opt-in 且满足上述前置）：
     * 报告 metric/log 已产生后 insert `PENDING`（`CAS_LOWER` reason `redis_gt_available` observed=old target=available；或 `CREATE_STOCK` reason `missing_stock_key` observed=NULL target=available）；insert 失败 → log error/skip，0 Redis 写。
     * **CAS_LOWER**：读 PTTL；PTTL 读错或 <=0（含 -1/-2/0）→ 不写 Redis，finish `FAILED`（结果原因 `redis_error`/`ttl_invalid`）；PTTL>0 → 单条 `EVAL` CAS Lua（见 [contracts](./contracts/reconcile-repair-contract.md)）；返回 1→`SUCCEEDED`、0→`ABANDONED`、-1→`FAILED`（`ttl_invalid`）、命令错误/超时→`FAILED`（`redis_error`）。不写后读回、不重写/回升。
     * **CREATE_STOCK**：用共享 `warmupTTL(a.endAt, s.now())`（与现有 warmup 同规则，最小 `warmupTTL`）计算 TTL；单条 `SetNX(stockKey, available, ttl)`；true→`SUCCEEDED`（`nx_created`）、false→`ABANDONED`（`nx_key_exists`）、错误/超时→`FAILED`（`redis_error`）；不触碰 meta/users/tokens/资格。
     * finish 更新同一行；任何 finish 失败只 log error，行保持 `PENDING`/unknown，不重试 Redis、不标成功；后续周期重新读 Redis/DB，只在确有新 mismatch 时新建 attempt（新 id），一致则不建。
5. **红 seam/测试先行**：先写集成测试 harness（真实 Redis + MySQL，测试内镜像 migration 建 `seckill_activities`/`seckill_reconcile_attempts` 及 Inventory 权威 fixture 表；stub Inventory client 记录调用且只实现 GetSeckillStock 读 fixture）；在旧 report-only 代码上核心测试（opt-in 下 Redis>available 应 CAS 到 available、missing 应只建 stock key）必须失败（红），记录命令/commit 到 tasks/A-verify；再实现转绿。负例断言 side-effect（0 Redis 写、attempt 行状态/数量、DB bucket/ledger snapshot、无 Hold/Release 调用），不能只断言 err==nil。
6. **回归/兼容**：既有 `TestReserveScriptIdempotencyAndCompensation`、`TestChaosAdmissionSurvivesRedisRestart`（需要时）、`service_test.go` 保持；admission/expiry/DLQ/正常 warmup 不改；`service.go` 抽共享 warmup TTL helper 时保持现有行为不变。
7. **部署/文档**：更新 compose/Helm env 默认 false；更新 `docs/services/seckill.md` 的 reconciler 状态、开关、metric reason（含 `redis_missing`）、durable attempt 状态、rollout/rollback；不提前修改 SPEC-0004 AC-SECK-11 或 AC 状态表。
8. **实现后验证**：`make verify` + 目标集成 `-race` + 迁移检查；按 high-risk-review 做同环境两次真实 seam、负例/并发/race 的作者验证，再做独立代码审查；Release record 写清 SPEC-0004 AC-SECK-11 替代及验收。

## baseline_impact

- 受影响的现有契约：`SPEC-0004` §3.4 与 AC-SECK-11「只告警，不自动修」；本 change 实现/批准后由 Release record 写清替代，不修改原文本/状态；不产生双权威。
- 受影响的现有代码/文档：
  - `internal/services/seckill/reconcile.go` 当前无写回、无 leader、无 durable audit、无直接 tests；整体替换实现。
  - `internal/services/seckill/service.go` 新增开关字段/方法；若提取 warmup TTL helper 需保证既有 warmup 语义不变。
  - `cmd/seckill/main.go` 当前每副本无条件启动 `RunReconciler`；新实现每副本仍启动，但每轮由 MySQL named lock 选单 leader。
  - `docs/services/seckill.md` 当前写「report-only reconciler」与 metric reasons `invariant|redis_db`；实现后必须更新，避免与新行为矛盾。
  - `deploy/compose/services.yml` 与 Helm chart 当前无 reconciler repair 开关；需显式默认 false 透传。
  - 现有 seckill tests：`reserve_redis_test.go`/`chaos_redis_test.go`/`service_test.go` 是 admission/warmup 回归，不作为新 AC evidence；当前 grep 无可清理的「reconcile 永不写 Redis」测试断言。
- 受影响数据：新增 `mall_seckill.seckill_reconcile_attempts` 表；不修改 `seckill_activities`/`seckill_qualifications`、Inventory 任意表或 Redis meta/users/tokens/资格。
- 不在基线内/不改：`SPEC-0004` 其他 AC/状态机、Inventory API/ledger、Order/Payment/AfterSales/Fulfillment、WAF/k6/HA/runbook、`.gitignore`、go.mod/go.sum。
- 独立审查以 implement 前后准确的 base/head diff 为准；plan/tasks/spec 在 implement 前提交或纳入同一 diff。

## stop_conditions

- 任何修复会写 Inventory `seckill_stocks`/`seckill_stock_ledger`/`inventory_stocks`、调用 Hold/Release、或上调 Redis（包括 Redis<available、读回更低后回升）→ 停。
- DB bucket `total != available+held+sold`、负值、可用量不确定或生产历史不变量未验证 → 只报告/停，不自动修任何 bucket/ledger。
- 无法通过 MySQL `db.Conn` 专用连接取得/覆盖整轮 `GET_LOCK('seckill:reconcile',0)`；无法保证全路径 `RELEASE_LOCK`；释放失败连接可能回池继续持锁；或发现必须改用 K8s Lease/ad-hoc Redis lock → 停，回 ADR/Spec，不续写。
- 无法区分 Redis 明确缺失（`redis.Nil`）与读取错误/不可用，或 Q2 B 会触碰 meta/users/tokens/资格 → 停在该分支，不扩大到全量重建。
- 不能保证 pending attempt commit 先于 Redis 写；或结果未知/更新失败会被标记 succeeded、会重用同一 attempt 再写 Redis → 停并回两阶段设计。
- flag 默认关闭/off 时出现任何 Redis 写或 attempt 行；或开关关闭不能回 report-only；或 DB bucket/ledger 被改动 → 停。
- 需要新增 proto/RPC/新依赖、修改 Inventory/其他服务、或产生 SPEC-0004 双权威 → 停，回 Spec/ADR。
- 时间盒 2–3 turns、上限 4；超时或 2-FAIL 无人类裁决默认停/缩范围（见 [delivery-contract.md](../../docs/guides/delivery-contract.md)）。

## AC→check（计划绑定；实现后由审查者写入 AC 表实际引用）

| AC | planned check |
|---|---|
| SECK-AC-1 | `TestReconcileReportAndPendingBeforeRedisWrite`：metric/log 字段（activity/observed/target/reason）先于 insert/Redis；store 顺序观测；insert 失败 → Redis 值/缺失不变、0 写 |
| SECK-AC-2 | `TestReconcileLowerRedisKeepsTTL`：真 Redis+MySQL，opt-in、Redis>available、PTTL>0 → CAS 写 available 且 TTL 保留；PTTL=-1/非法 → 不写、attempt failed；DB bucket/ledger 不变 |
| SECK-AC-3 | `TestReconcileCASConflictAbandons`：Redis 包装器在 CAS 前改值/删除 → abandoned、不覆盖、无超卖，下周期重新观测 |
| SECK-AC-4 | `TestReconcileLeaderLock`：两 Service/并发 round + race；barrier 下仅一个持锁写入；未得锁 0 写；真实释放失败（kill 连接后再 RELEASE_LOCK）→丢弃连接不回池、下周期可取锁；仅一次成功修复 |
| SECK-AC-5 | `TestReconcileFailClosedReadErrorsAndPreconditions`：Redis GET/PTTL 错误/不可用、Inventory 失败/缺 bucket、invariant broken、活动非 READY/ACTIVE → 0 写、无 attempt（或按矩阵 failed）、DB 不变 |
| SECK-AC-6 | `TestReconcileAttemptTwoPhaseAndUnknown`：pending→succeeded/abandoned/failed；超时→failed；finish 失败/写后崩溃模拟 → pending、不用同 attempt 再写、不标成功；下周期一致无新 attempt、仍差异则新 attempt；重复周期幂等 |
| SECK-AC-7 | `TestReconcileMissingKeyStockOnlyNX`：redis.Nil vs read error；先 report+pending 再 NX 只建 stock key=available（TTL 同 warmup）；created→succeeded（随后读回低不翻转）、超时→failed；并发创建→abandoned；meta/users/tokens/资格不变；meta 缺失仍只写 stock 且 admission 拒绝 |
| SECK-AC-8 | `TestReconcileRedisBelowAvailableReportOnly`：Redis<available 值不变、0 次写/不上调、无 attempt 行、DB bucket/ledger 不变 |
| SECK-AC-9 | `TestReconcileRepairFlagDefaultOff` + config `TestSeckillReconcileRepairFlag`：默认 false（含 missing）0 写/无 attempt/report-only；opt-in 才 attempt；关闭后回 report-only、DB 不变 |
| 回归 | 既有 `TestReserveScriptIdempotencyAndCompensation`、`TestChaosAdmissionSurvivesRedisRestart`（按环境）、`service_test.go`；`make migrations-check`；config tests |

## Phase 0/1 artifacts

- [research.md](./research.md)：现状事实、关键技术决策与备选、测试缝方案。
- [data-model.md](./data-model.md)：新表 `seckill_reconcile_attempts`、状态机/字段/不变量、Redis key 与配置模型。
- [contracts/reconcile-repair-contract.md](./contracts/reconcile-repair-contract.md)：leader lock、报告/attempt、CAS Lua、missing-key NX、开关/回滚的内部契约与失败矩阵。
- [quickstart.md](./quickstart.md)：实现后验证命令、AC 场景清单、red seam/作者验证与回滚演练。
- `tasks.md`：由 `/speckit-tasks` 生成（必须含 AC→check、依赖、红 seam、负例/并发/race、退出条件）。
