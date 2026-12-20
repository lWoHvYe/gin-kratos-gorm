# Tasks: Seckill S4 自动对账与安全修复

**Input**: Design documents from `specs/0025-seckill-reconcile-repair/`（spec/plan/research/data-model/contracts/quickstart）

> **流程迁移（2026-12-20）**：GOV-SPECKIT-REALIGN-01 已删除旧的自建 workflow 和校验器；后续按 [spec-guide](../../docs/guides/spec-guide.md) 与 [high-risk-review](../../docs/guides/high-risk-review.md) 执行。旧 workflow/审查门/范围 gate 的记录仅作历史，不再作为命令入口。产品任务、AC 与范围不变。

**Prerequisites**: SPEC-0025 + ADR-0044；高风险；AC 状态只由独立审查者写，本文件不预判 PASS/Release。
**Tests**: 本仓行为变更必须有测试；高风险先写核心 seam 红测试，再实现；负例必须断言副作用（0 Redis 写、attempt 行状态/数量、DB snapshot、无 Hold/Release），不能只写 `err != nil`，多活动扫描负例覆盖非首项并命中目标分支。
**Format**: `- [ ] [TaskID] [P?] [Story?] Description with file path（ADR: 0044 ...；AC: ...；depends: ...；exit: ...）`

## 依赖 / 风险边界

- 改动范围、`stop_conditions` 以 [plan.md](./plan.md) 的 Project Structure/ADR Constraints/stop_conditions 为准；禁止触碰 `migrations/inventory|order|payment|fulfillment|identity|cart|catalog|pricing|aftersales/`、`api/`、其他服务、`docs/adr/`、`docs/implementation/`、`go.mod`、`go.sum`、`.gitignore`、`.dsh/`、`.specify/memory|scripts|templates|presets|extensions|workflows/`。
- 本 change 只新增 Seckill-owned `seckill_reconcile_attempts` 迁移；不写 Inventory `seckill_stocks`/`seckill_stock_ledger`/`inventory_stocks`，不调用 Hold/Release RPC，不改 admission/expiry/DLQ 正常路径，不扩大 S4 范围（WAF/容量/k6/HA/Ambient/runbook）。
- 不提交 evidence/review 材料；`.tmp/review/SECKILL-S4-RECONCILE-01/` 仅作实现期记录。既有未跟踪的 `docs/analysis/`、`.specify/workflows/runs/` 不属于本 change，实施不得修改。
- **Stop conditions**：Redis 读错/不可用、TTL 缺失/非法、Inventory 无法确认权威值、bucket 不变量不成立；无法用 MySQL 专用连接保证整轮 `GET_LOCK`/全路径 `RELEASE_LOCK`/释放失败丢连接；无法区分 `redis.Nil` 与读错；不能保证 pending commit 先于 Redis 写或 unknown 被标成功；flag off 出现 Redis 写/attempt；需要新 proto/依赖/改 Inventory 或产生 SPEC-0004 双权威；目标 Redis < 6.0（不支持 `SET ... KEEPTTL`）→ 立即按 plan stop_conditions 停，不补丁式继续。
- 执行顺序：Phase 1 Setup → Phase 2 Foundational → Phase 3 US1 → Phase 4 US2 → Phase 5 US3 → Phase 6 Polish；同一文件改动不并行。

## Phase 1: Setup

**Goal**: 固定契约约束、环境与基线事实；不做实现。  
**Independent Test**: T001 产出逐条约束清单；T002 记录真实环境与基线测试结果，不声称行为 outcome。

- [ ] T001 读 [spec.md](./spec.md)、[plan.md](./plan.md)、[ADR-0044](../../docs/adr/0044-seckill-reconcile-repair.md)、[contracts/reconcile-repair-contract.md](./contracts/reconcile-repair-contract.md)、[data-model.md](./data-model.md)、[quickstart.md](./quickstart.md)，复述并记录决策 1–7 的 MUST/MUST NOT、状态所有权、失败/负例矩阵与 stop conditions；不改代码，记录到 `.tmp/review/SECKILL-S4-RECONCILE-01/CONSTRAINTS.md`（ADR: 0044 决策1–7/不变量；AC: 无；depends: 无；exit: 约束清单可逐条核对后续任务）。
- [ ] T002 按 `docs/development.md` §1 设置 repository-local Go caches/offline 环境，记录 `git rev-parse HEAD`、确认本地 MySQL/Redis 可达与 Redis version >= 6.0（`SET ... KEEPTTL`），运行现有 seckill 纯单测 `TestValidateFields|TestWarmupKeysUseClusterHashTag|TestTokenIsDeterministicAndHashed` 及（有 `TEST_REDIS_ADDR` 时）`TestReserveScriptIdempotencyAndCompensation`；把命令/exit/head 记录到 `.tmp/review/SECKILL-S4-RECONCILE-01/BASELINE.md`；缺失 env/SKIP 不算 PASS，Redis < 6.0 或环境不可用按 stop condition 停（ADR: 0044 决策3/不变量；AC: 无；depends: T001；exit: 基线记录完整；不满足环境前提则停）。

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: 迁移、开关、尝试存储测试缝、部署默认值、真实 MySQL+Redis 测试 harness；所有 user story 依赖。  
**⚠️ CRITICAL**: 本阶段完成前不能开始 US 行为实现。

- [ ] T003 新增 `migrations/seckill/0005_reconcile_attempts.sql`：按 `data-model.md` 新增 `seckill_reconcile_attempts`，字段/约束逐项对应 `data-model.md` 的 `seckill_reconcile_attempts.id`（PK AUTO_INCREMENT）、`.activity_id`（BIGINT NOT NULL）、`.observed_redis`（NULL 仅用于 CREATE_STOCK，不得用 0 代表 missing）、`.target_available`（BIGINT NOT NULL、>= 0 CHECK）、`.action`（CHECK `CAS_LOWER`/`CREATE_STOCK`）、`.reason`（VARCHAR(32) NOT NULL）、`.status`（CHECK `PENDING`/`SUCCEEDED`/`ABANDONED`/`FAILED`，默认 `PENDING`）、`.result_reason`（VARCHAR(64) NOT NULL DEFAULT ''）、`.started_at`（DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3)）、`.finished_at`（DATETIME(3) NULL，PENDING 保持 NULL），以及 `idx_seckill_reconcile_attempt_activity`/`idx_seckill_reconcile_attempt_status` 与 `chk_seckill_reconcile_attempt_status`/`chk_seckill_reconcile_attempt_action`/`chk_seckill_reconcile_attempt_target`；additive、无回填、无 down migration；运行 `make migrations-check`（ADR: 0044 决策4/5；AC: 支撑 AC-1/6/7；depends: T001；exit: migration 与 data-model 一致且 `make migrations-check` PASS）。
- [ ] T004 [P] 在 `internal/platform/config/config.go` 新增 `Config.SeckillReconcileRepairEnabled bool`（对应 `data-model.md` 配置模型 `Config.SeckillReconcileRepairEnabled`），解析 `SECKILL_RECONCILE_REPAIR_ENABLED`：默认 false、仅显式 true 开启、非法布尔值返回含变量名的启动错误（fail-closed）；在 `internal/platform/config/seckill_reconcile_test.go` 新增 `TestSeckillReconcileRepairFlag` 覆盖 unset=false、true=opt-in、invalid=报错；运行 `go test ./internal/platform/config -run SeckillReconcileRepair -count=1`（ADR: 0044 决策6；AC: AC-9；depends: T001；exit: config tests PASS，默认 false）。
- [ ] T005 [P] 在 `internal/services/seckill/service.go` 为 `Service` 增加 `reconcileRepairEnabled bool` 与 `EnableReconcileRepair(bool)`（在 workers 启动前设置，每轮读取当前值）；抽取共享 `warmupTTLFor(endAt, now time.Time) time.Duration`（先算 `endAt-now+warmupTTL`，若 `<=0` 才取 `warmupTTL`；与现有 warmup 同规则）并让现有 `warmup()` 使用，保持已有 warmup 行为不变；在 `internal/services/seckill/service_test.go` 增加 `TestWarmupTTLFor` 覆盖 TTL helper 正/负（<=0 clamp，含 endAt 在过去不足 2h 时仍用 `endAt-now+2h` 的边界）断言；运行 `go test ./internal/services/seckill -run 'TestValidateFields|TestWarmupKeysUseClusterHashTag|TestTokenIsDeterministicAndHashed|TestWarmupTTLFor' -count=1`（ADR: 0044 决策6/7；AC: AC-7/9；depends: T001；exit: 纯单测 PASS，warmup 语义不回归）。
- [ ] T006 在 `internal/services/seckill/reconcile.go` 定义包内 `reconcileAttemptStore`（`insertPending(ctx, attempt) (id int64, err error)` 与 `finish(ctx, id, status, resultReason) error`）及默认 SQL 实现：单行 `INSERT` 自动提交后返回，`finish` 仅 `UPDATE ... WHERE id=? AND status='PENDING'`；在 `internal/services/seckill/service.go` 为 `Service` 增加 test seam 字段并在 `New` 初始化默认 store（测试可包装注入 insert/finish 失败与顺序观测，生产不增加分支语义）；字段/状态严格按 `data-model.md` `seckill_reconcile_attempts.id/.activity_id/.observed_redis/.target_available/.action/.reason/.status/.result_reason/.started_at/.finished_at`；运行编译检查与现有 seckill 纯单测（ADR: 0044 决策4/5；AC: AC-1/6；depends: T003,T005；exit: store 接口/默认 SQL 实现可编译，现有纯单测 PASS）。
- [ ] T007 [P] 在 `cmd/seckill/main.go` 创建 `svc` 后、启动 `RunReconciler`/其他 workers 前调用 `svc.EnableReconcileRepair(cfg.SeckillReconcileRepairEnabled)`；不改 worker/启动顺序之外的行为（ADR: 0044 决策6；AC: AC-9；depends: T004,T005；exit: `go build ./cmd/seckill` 通过，开关默认透传 false）。
- [ ] T008 [P] 更新部署默认开关 false：`deploy/compose/services.yml` 的 seckill environment 增加 `SECKILL_RECONCILE_REPAIR_ENABLED: "false"`；`deploy/k8s/charts/mall/values.yaml` 增加 `seckill.reconcileRepairEnabled: false`；`deploy/k8s/charts/mall/templates/deployments.yaml` 在 seckill env 块渲染 `SECKILL_RECONCILE_REPAIR_ENABLED` 取该值；不改其他服务 env（ADR: 0044 决策6；AC: AC-9；depends: T004；exit: 三处默认均为 false，可用 grep/helm template 核对）。
- [ ] T009 在 `internal/services/seckill/reconcile_integration_test.go` 建立真实 MySQL+Redis 测试 harness：`TEST_MYSQL_DSN` 经 `scripts/test-dsn.sh ... seckill` 派生 per-package schema，按现有 identity 集成测试模式重建 DB 并顺序应用 `migrations/seckill/*.sql`；`TEST_REDIS_ADDR` 连真实 Redis；stub `pb.InventoryServiceClient` 嵌入接口仅实现 `GetSeckillStock`（从 fixture 表读并支持 error/barrier），记录 Hold/Release/ReleaseHold/Allocate 等调用计数（必须为 0）；准备 Inventory snapshot fixture 表（`seckill_stocks`/`seckill_stock_ledger`/`inventory_stocks`）与 activity seed/cleanup、唯一 activity id/key；封装 attempt store 包装器（insert/finish 失败注入、顺序事件记录）与 `redis.UniversalClient` 包装器（统计写命令 `Eval`/`SetNX`/`Set`/`Del` 等，委托前/期间可注入并发改值/删除/创建，可让 `Get`/`PTTL`/`Eval`/`SetNX` 返回错误/超时）；缺失 env 时 `t.Skip` 且不得当 PASS（ADR: 0044 验证 planned/决策4；AC: 支撑全部 AC；depends: T003,T006；exit: harness 编译通过，现有纯单测不被破坏）。

## Phase 3: User Story 1 - Opt-in 单 leader 报告优先的向下 CAS 修复（Priority: P1）🎯 MVP

**Goal**: 在默认关闭的 opt-in 开关下，MySQL 专用连接 `GET_LOCK('seckill:reconcile',0)` 覆盖整轮扫描/报告/attempt/Redis；`Redis > DB available` 差异先产生 metric/log 报告并提交 `PENDING` attempt，之后才用 CAS Lua 向下写为 `available` 且保留 TTL；两阶段状态机正确、unknown 不伪造成功、幂等。  
**Independent Test**: 真实 MySQL+Redis 的 `TestReconcileReportAndPendingBeforeRedisWrite`、`TestReconcileLowerRedisKeepsTTL`、`TestReconcileLeaderLock`、`TestReconcileCASConflictAbandons`、`TestReconcileAttemptTwoPhaseAndUnknown`、`TestReconcileRepairFlagDefaultOff` 独立通过（含负例/并发/`-race`）。

- [ ] T010 [US1] 在 `internal/services/seckill/reconcile_integration_test.go` 先写核心 seam 红测试并在当前 report-only/基础实现上运行确认红：`TestReconcileReportAndPendingBeforeRedisWrite`（opt-in、健康 bucket、old>available：metric/log 字段 `activity_id/observed/target/reason` 先产生，随后 attempt store 顺序记录到 pending insert/commit，最后且仅在两者成功后才 Redis 写；注入 insert 失败 → 无 pending 行、Redis 值保持 old、0 次 Redis 写）；`TestReconcileLowerRedisKeepsTTL`（old>available、PTTL>0 → CAS 写 `available` 且保留原 TTL；PTTL=-1/0/读错 → 不写、attempt `FAILED`（`ttl_invalid`/`redis_error`）；PTTL=-2 → 不写、attempt `ABANDONED`（`cas_not_applied`）；预检 PTTL>0 后 EVAL 时 TTL 变为 -1/0 → Lua 返回 -1 → 同一 attempt `FAILED`/`ttl_invalid`、0 Redis 写；DB bucket/ledger snapshot 不变、Hold/Release 调用 0）；`TestReconcileLeaderLock` 并发基本场景（真实 MySQL 两连接/两 Service，Inventory barrier 卡住持锁轮：未得锁轮 0 Redis 写/0 attempt，持锁轮仅一次成功修复）；`TestReconcileRepairFlagDefaultOff`（默认/off 含 old>available 只 metric/log、0 写、无 attempt）；多活动扫描把目标差异放非首项以证明命中目标分支；把命令/head/失败输出记录到 `.tmp/review/SECKILL-S4-RECONCILE-01/RED-SEAM.md`（不提交）（ADR: 0044 决策1–4/6；AC: AC-1/2/4/9；depends: T009；exit: 核心 seam 测试在旧行为上真实失败且可复跑，不是以编译失败替代）。
- [ ] T011 [US1] 在 `internal/services/seckill/reconcile.go` 重写 `reconcileOnce` 的 leader lock 与报告/前置路径：每轮 `conn, err := s.db.Conn(ctx)`，仅当 `SELECT GET_LOCK('seckill:reconcile', 0)` 返回 1 才执行整轮扫描/报告/attempt/Redis；取连接失败/取锁返回 0/NULL 则跳过整轮（0 Redis 写）；`GET_LOCK` 查询错误必须丢弃该连接不回池（不得回池持锁），整轮 0 Redis 写/0 attempt，不视为已持锁；取锁成功后用单一 defer 在所有正常/错误路径以 detached bounded context 执行 `SELECT RELEASE_LOCK('seckill:reconcile')`，返回非 1/错误则 `conn.Raw(func(any) error { return driver.ErrBadConn })` 丢弃并 `conn.Close()`、记录告警且此后不再发任何 Redis 写，正常返回 1 才允许连接回池；把 release 行为提取为包内可替换 helper 供测试注入；实现扫描 READY/ACTIVE `LIMIT 100`、每活动先 `GetSeckillStock`（失败/NotFound → warn skip）、校验 `total=available+held+sold` 且各值 >=0（失败 → metric `invariant` + error log skip）、报告/修复前 fresh 重读 activity `status,end_at`（非 READY/ACTIVE/不存在 → skip）、`cache==nil` skip、Redis `GET stock` 区分 `redis.Nil`/读错/非整数、`old==available` no-op、flag off report-only、`old<available` 报告 `redis_lt_available`、`old>available` 报告 `redis_gt_available`、missing 报告 metric `redis_missing` + log `missing_stock_key` 且 observed 为 null/missing（绝不 0）；本任务暂不写 Redis（attempt/CAS/NX 在后续任务接入）（ADR: 0044 决策1/2/5/6/7；AC: AC-1/4/5/8/9 前置；depends: T010；exit: 代码编译/现有测试不回归，leader lock 与报告/判定路径按契约工作）。
- [ ] T012 [US1] 在 `internal/services/seckill/reconcile.go` 接入 opt-in 修复链路的报告后两阶段与 `CAS_LOWER`：报告 metric/log 已产生后（仅 opt-in、健康 bucket、old>available）调用 `reconcileAttemptStore.insertPending` 插入 `PENDING` 行（按 `data-model.md` `seckill_reconcile_attempts.action=CAS_LOWER`、`.reason=redis_gt_available`、`.observed_redis=old`、`.target_available=available`、`.status=PENDING`、`.started_at`），insert 失败立即 log error/skip（0 Redis 写、无行）；成功后读 PTTL：读错→同一行 `FAILED`/`redis_error`；`PTTL=-1/0`→`FAILED`/`ttl_invalid`；`PTTL=-2`→`ABANDONED`/`cas_not_applied`；均不写 Redis；`PTTL>0` 发单条 `EVAL` CAS Lua（契约 §4.1：GET current==ARGV1 且 PTTL>0 才 `SET available KEEPTTL`，缺失/不等返回 0，TTL<=0 返回 -1），返回 1→`SUCCEEDED`/`result_reason=cas_applied`、0→`ABANDONED`/`cas_not_applied`、-1→`FAILED`/`ttl_invalid`、命令错误/超时→`FAILED`/`redis_error`；finish 仅 `UPDATE ... WHERE id=? AND status='PENDING'`，更新失败只 log 并保持 `PENDING`/unknown，不重试 Redis、不标成功；不做写后读回/回升/重写；不写 Inventory `seckill_stocks`/`seckill_stock_ledger`/`inventory_stocks`、不调用 Hold/Release（ADR: 0044 决策1/3/4/5；AC: AC-1/2/3/4/6/9；depends: T011；exit: T010 核心红测试转绿，CAS 确认与失败/TTL 映射符合契约与 `data-model.md` 状态机）。
- [ ] T013 [US1] 在 `internal/services/seckill/reconcile_integration_test.go` 补齐并发/CAS 放弃/两阶段 unknown/幂等测试并跑目标命令：`TestReconcileCASConflictAbandons`（观测后 Redis 包装器在 Eval 前改值或删除 → Lua 0 → attempt `ABANDONED`、不覆盖、不超卖、下一周期重读）；`TestReconcileAttemptTwoPhaseAndUnknown`（`PENDING`→`SUCCEEDED`/`ABANDONED`/`FAILED` 全映射；Eval 超时→`FAILED`/`redis_error`；finish 失败或写后崩溃模拟→行保持 `PENDING`/unknown、不标 `SUCCEEDED`、不重用该 attempt 再写 Redis；Redis 已一致时下一周期不建新 attempt、0 Redis 写；仍有差异时新建新 attempt 行；重复周期幂等、Hold/Release 调用 0）；若发现实现缺口在 `reconcile.go` 修复，不得用同一 attempt 再写或伪造成功（ADR: 0044 决策3/4；AC: AC-3/6；depends: T012；exit: 两项测试 PASS，断言终态/副作用/DB snapshot 不变）。
- [ ] T014 [US1] 强化 `TestReconcileLeaderLock` 的取锁错误/释放失败/并发/race 场景：在真实 MySQL 上通过可替换 release helper 注入释放失败（例如先 `KILL CONNECTION` 再执行真实 `RELEASE_LOCK`，或 release 返回非 1/错误），断言连接被 `driver.ErrBadConn` 丢弃/不回连接池、释放失败后 0 Redis 写、旧连接不继续持锁，下一周期新连接可重新 `GET_LOCK` 并完成修复；另覆盖 `db.Conn` 失败与 `GET_LOCK` 返回 NULL/查询错误：整轮 0 Redis 写/0 attempt，查询错误必须丢弃连接不回池且下周期新连接可重新取锁；并发两 Service 在 barrier 下仅一个成功修复、attempt 不重复成功；运行 `TEST_MYSQL_DSN=... TEST_REDIS_ADDR=... go test -race -p 1 ./internal/services/seckill -run TestReconcile -count=1`，记录命令/exit（ADR: 0044 决策2；AC: AC-4；depends: T013；exit: release 失败与并发/race 场景 PASS，SKIP 不算 PASS）。

## Phase 4: User Story 2 - 缺失 key 的 stock-only NX 重建（Priority: P2）

**Goal**: Redis 明确返回 `redis.Nil` 且 opt-in/健康/READY/ACTIVE 时，报告+pending 后仅用 `SetNX` 创建 `seckill:{id}:stock = DB available`（TTL 同 warmup 规则）；不覆盖并发创建、不触碰 meta/users/tokens/资格、meta 缺失仍只建 stock key 且 admission fail-closed。  
**Independent Test**: `TestReconcileMissingKeyStockOnlyNX` 独立通过（含 `redis.Nil` vs read error、并发创建、meta 缺失 + `reserveScript` not_warm、随后读回更低不翻转、flag off）。

- [ ] T015 [US2] 在 `internal/services/seckill/reconcile_integration_test.go` 增补 `TestReconcileMissingKeyStockOnlyNX` 先写并确认当前实现红（missing 分支尚未建 attempt/NX）：(1) `GET` 明确返回 `redis.Nil`、READY/ACTIVE、健康 bucket、opt-in：先 metric `redis_missing` + 日志 `activity_id/observed=missing-or-null/target/reason=missing_stock_key`（绝不 observed=0），再 pending `CREATE_STOCK` `observed_redis=NULL`/`target_available=available`，最后单条 `SetNX` 创建 `seckill:{id}:stock=available` 且 TTL 同 warmup 规则（`endAt-now+2h`，`<=0` 时取 `2h`）；`SetNX=true`→同行 `SUCCEEDED`/`nx_created`；(2) 创建后被合法 admission 读回降低不翻转已确认成功、不重写/回升；(3) 并发创建（包装器已有/委托前创建 key）→ `SetNX=false`→`ABANDONED`/`nx_key_exists`、不覆盖现有 key；(4) meta/users/tokens/资格不变；meta 缺失时仍只创建 stock key（1 次 Redis 写，meta 仍缺失，`reserveScript` 返回 not_warm 拒绝）；(5) Redis read error/unavailable（非 `redis.Nil`）→ 0 Redis 写、无 attempt、不创建 key；(6) 默认/off 含 missing → 0 写、无 attempt、只 report-only；(7) 多活动扫描把 missing 目标放非首项；记录红输出到 `.tmp/review/SECKILL-S4-RECONCILE-01/RED-SEAM.md`（ADR: 0044 决策6/7/4；AC: AC-7/1/9；depends: T012；exit: 红测试可复跑，失败原因是 missing 分支未修复）。
- [ ] T016 [US2] 在 `internal/services/seckill/reconcile.go` 实现 Q2 B missing-key 分支：仅 `errors.Is(err, redis.Nil)` 且健康/READY/ACTIVE/opt-in/已报告后 insert pending `CREATE_STOCK`/`reason=missing_stock_key`/`observed_redis=NULL`/`target_available=available`（按 `data-model.md` `seckill_reconcile_attempts.observed_redis`/`.action`/`.reason`/`.target_available`/`.status`），insert 失败则 skip（0 写）；TTL 用共享 `warmupTTLFor(a.endAt, s.now())` 且必须 >0；执行单条 `SetNX(stockKey, available, ttl)`（`data-model.md` Redis `seckill:{<id>}:stock`）：true→`SUCCEEDED`/`nx_created`、false→`ABANDONED`/`nx_key_exists`、错误/超时→`FAILED`/`redis_error`；finish 同一行仅 `PENDING`；不做写后读回翻转/重写；绝不写 meta/users/tokens/资格；read error/不可用与 flag off 仍走 0 写/无 attempt；运行 `TEST_MYSQL_DSN=... TEST_REDIS_ADDR=... go test ./internal/services/seckill -run 'TestReconcileMissingKeyStockOnlyNX' -count=1`（ADR: 0044 决策7/6/4；AC: AC-7/1/9；depends: T015；exit: T015 测试转绿，meta 缺失/admission 拒绝与并发创建断言通过）。

## Phase 5: User Story 3 - 失败关闭前置与 Redis<available 只报告（Priority: P2）

**Goal**: Redis 读取错误/不可用、Inventory 失败/缺 bucket、bucket 不变量破坏/负值、非 READY/ACTIVE、未知/缺失 Inventory bucket 只报告或跳过、0 Redis/DB 写；`Redis < DB available` 仅报告不上调/不建 attempt/不写 Redis；flag 关闭回 report-only。  
**Independent Test**: `TestReconcileFailClosedReadErrorsAndPreconditions`、`TestReconcileRedisBelowAvailableReportOnly` 及开关回滚断言独立通过，全部断言副作用而非只断言 `err`。

- [ ] T017 [US3] 在 `internal/services/seckill/reconcile_integration_test.go` 新增 `TestReconcileFailClosedReadErrorsAndPreconditions`、`TestReconcileRedisBelowAvailableReportOnly` 与开关回滚断言：`TestReconcileFailClosedReadErrorsAndPreconditions` 覆盖 Redis GET 错误/不可用（非 `redis.Nil`）/非整数、Inventory `GetSeckillStock` error/NotFound/缺 bucket、bucket `total!=available+held+sold`/任一负值、活动扫描外或 fresh 重读后非 READY/ACTIVE/删除；断言按矩阵 metric/log 或 warn/skip、0 Redis 写（不创建/重建 key）、0 attempt、DB bucket/ledger snapshot 不变、Hold/Release 调用 0、不重建 meta/users/tokens/资格；pending 后 PTTL 读错→同一行 `FAILED`/`redis_error`、0 Redis 写（不是 0 attempt；PTTL=-2→`ABANDONED`）；多活动扫描把目标负例放非首项并命中目标分支（防止更早 guard 假绿）；`TestReconcileRedisBelowAvailableReportOnly` 验证 Redis<available 在 flag on/off 均产生 metric `redis_db` + 带 `activity_id/observed/target/reason=redis_lt_available` 日志、值不变/不上调、0 Redis 写、无 attempt 行、DB bucket/ledger 不变；开关回滚回归：先 opt-in 产生 attempt 后设 `EnableReconcileRepair(false)` 再跑差异周期 → 回 report-only、0 新 Redis 写/无新 attempt、既有 attempt 行保留、DB bucket/ledger 不变（ADR: 0044 决策1/2/3/4/6/不变量；AC: AC-5/8/9；depends: T016；exit: 测试断言通过，未命中/被更早 guard 掩蔽的用例调整到命中目标分支）。
- [ ] T018 [US3] 在 `internal/services/seckill/reconcile.go` 修复 T017 暴露的 fail-closed 缺口并核对矩阵：所有读取/前置失败都在报告/attempt/Redis 写前返回；fresh 重读非 READY/ACTIVE/不存在 skip；`cache==nil` skip；bucket 负值按 invariant 处理；`old<available` 永不读 PTTL/不建 attempt/不写；missing 仅 `redis.Nil` 进入 NX，其他读错不建 key；flag off 含 missing 与 old>available 均 0 写/无 attempt；运行 `TEST_MYSQL_DSN=... TEST_REDIS_ADDR=... go test ./internal/services/seckill -run 'TestReconcileFailClosedReadErrorsAndPreconditions|TestReconcileRedisBelowAvailableReportOnly' -count=1`（ADR: 0044 决策1/2/3/4/6/7/不变量；AC: AC-5/8/9；depends: T017；exit: 两个测试 PASS，所有负例副作用为 0 或规定终态）。
- [ ] T019 运行回归与门禁并记录真实结果：`go test ./internal/services/seckill -run 'TestValidateFields|TestWarmupKeysUseClusterHashTag|TestTokenIsDeterministicAndHashed|TestWarmupTTLFor' -count=1`；有 `TEST_REDIS_ADDR` 时 `go test ./internal/services/seckill -run TestReserveScript -count=1`；`go test ./internal/platform/config -run SeckillReconcileRepair -count=1`；`TEST_MYSQL_DSN=... TEST_REDIS_ADDR=... go test ./internal/services/seckill -run TestReconcile -count=1`；`make migrations-check`；按 quickstart `make fmt-check vet test build arch dtm-contract`；记录命令/exit/head 到 `.tmp/review/SECKILL-S4-RECONCILE-01/TARGETED-CHECKS.md`，SKIP/缺失 env 不算 PASS（ADR: 0044 验证 planned/不变量；AC: 回归/迁移 + 支撑 AC-1..9；depends: T016,T018；exit: 所有可执行门禁 PASS 或按 stop condition 记录阻塞）。

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: 文档、Makefile 集成入口、作者验证与独立代码审查交接；不做范围外重构、不产生 SPEC-0004 双权威。

- [ ] T020 [P] 更新 `docs/services/seckill.md`：从“report-only reconciler”更新为默认关闭的 opt-in 自动修复；写清 `SECKILL_RECONCILE_REPAIR_ENABLED=false` 默认/fail-closed、范围 READY/ACTIVE、MySQL 单 leader、报告优先+pending attempt+CAS 向下修/保留 TTL、missing key 仅 stock key NX 重建（不改 meta/users/tokens/资格）、metric reasons `invariant|redis_db|redis_missing`（方向/原因 log 字段）、durable attempt 状态/result_reason、additive migration 顺序与关闭开关回 report-only 的 rollout/rollback；不修改 SPEC-0004 AC-SECK-11 原文本/状态（由 Release record 写清替代）（ADR: 0044 决策1–7/不变量；AC: AC-1..9 运维契约/回归；depends: T018；exit: 文档与实现/契约一致，无 SPEC-0004 改动）。
- [ ] T021 [P] 更新 `Makefile` 的 `test-integration`：在 seckill admission Lua 之后增加 seckill reconcile 项，使用 `TEST_MYSQL_DSN="$($PWD/scripts/test-dsn.sh "$TEST_MYSQL_DSN" seckill)" TEST_REDIS_ADDR="${TEST_REDIS_ADDR:-127.0.0.1:6379}" $(GO) test ./internal/services/seckill -run 'TestReconcile' -count=1`；不改变其他服务块、不把 SKIP 当 PASS（ADR: 0044 验证 planned；AC: AC-1..9 集成入口；depends: T019；exit: `make test-integration` 包含新块且命令路径可复跑）。
- [ ] T022 按 [docs/guides/high-risk-review.md](../../docs/guides/high-risk-review.md) 做实现后的作者验证（独立代码审查前）：在同一环境/同一 head 运行真实 MySQL+Redis seam E2E（`TestReconcile...`）连续两次 PASS，另跑负例（invariant/read error/Inventory fail/非 READY/ACTIVE/PTTL 非法/CAS 冲突/NX 未创建/insert 或 finish 失败）、并发/leader/release 失败与 `-race`；确认 `make verify`/目标集成与 `make migrations-check` 结果，检查 diff 在 plan Project Structure 的改动范围内且未触碰禁改目录/go.mod/go.sum/.gitignore；记录实际命令/exit/head/未覆盖/残留与 `human_spot_check` 状态到 `.tmp/review/SECKILL-S4-RECONCILE-01/A-VERIFY.md`（不提交）；不写 PASS/AC/Release（ADR: 0044 验证 planned/stop conditions；AC: AC-1..9 记录；depends: T019,T020,T021；exit: 2/2 E2E + 负例/并发/race 记录完整；命中 stop condition 立即停并回 Spec/ADR）。
- [ ] T023 按 [docs/guides/high-risk-review.md](../../docs/guides/high-risk-review.md) 准备独立代码审查：向独立审查者提供 change_id `SECKILL-S4-RECONCILE-01`、Spec/ADR 版本、plan/tasks、analyze 报告、base/head diff、AC 列表、checks（实际命令/exit）、uncovered（生产历史不变量/多副本/全量镜像重建/S4 其余）和 human decisions（Q1–Q5 closed）；审查者写 `.tmp/review/SECKILL-S4-RECONCILE-01/CODE-REVIEW.md`（不提交，不要求旧审查任务书）。作者不得自标 AC/Release，SPEC-0004 AC-SECK-11 替代只由 Review/Release record 写清（ADR: 0044 不变量/验证；AC: 全部交接；depends: T022；exit: 审查输入完整并已送审）。
- [ ] T024 逐条核对 `quickstart.md` 场景 1–10、`plan.md` `baseline_impact`/`stop_conditions` 与 AC→check 绑定：记录实际已跑结果、SKIP/未覆盖与 follow-ups；确认未提前修改 SPEC-0004、未触碰 plan 的禁改范围；只等待人类/审查者合入与 Release record，作者不自行声明生产 Release/AC 状态（ADR: 0044 全部决策/不变量；AC: 全部记录；depends: T022,T023；exit: 交付状态与未覆盖清单交 human/gate）。

## AC→check（planned）

| AC | tasks | planned check / test |
|---|---|---|
| SECK-AC-1 | T010/T011/T012/T015/T016 | `TestReconcileReportAndPendingBeforeRedisWrite`（metric/log 字段与顺序、insert 失败 0 Redis 写）+ missing 分支报告/pending 顺序 |
| SECK-AC-2 | T010/T012 | `TestReconcileLowerRedisKeepsTTL`（CAS set、KEEPTTL、PTTL=-1/0/读错→FAILED、PTTL=-2→ABANDONED，不写；DB bucket/ledger 不变） |
| SECK-AC-3 | T012/T013 | `TestReconcileCASConflictAbandons`（observed 与写间并发改值/删除 → ABANDONED、不覆盖、下周期重读） |
| SECK-AC-4 | T010/T011/T014 | `TestReconcileLeaderLock`（真实 MySQL 两连接并发、未得锁 0 写、仅一次修复、释放失败丢连接后下周期可取锁、`-race`） |
| SECK-AC-5 | T017/T018 | `TestReconcileFailClosedReadErrorsAndPreconditions`（Redis 读错/不可用、Inventory 错/缺 bucket、invariant broken、非 READY/ACTIVE：只报告/跳过、0 Redis/DB 写） |
| SECK-AC-6 | T012/T013 | `TestReconcileAttemptTwoPhaseAndUnknown`（pending→succeeded/abandoned/failed、超时 failed、finish 失败/写后崩溃保持 pending、不重用/不标成功、重复周期幂等） |
| SECK-AC-7 | T005/T015/T016 | `TestReconcileMissingKeyStockOnlyNX`（`redis.Nil` 与 read error 区分、NX 只建 stock key+TTL、created→succeeded、并发创建 abandoned、meta/users/tokens 不变、meta 缺失仍只建 stock 且 admission 拒绝） |
| SECK-AC-8 | T017/T018 | `TestReconcileRedisBelowAvailableReportOnly`（Redis<available 值不变、0 写、无 attempt、DB 不变） |
| SECK-AC-9 | T004/T005/T007/T008/T010/T012/T017/T018 | `TestSeckillReconcileRepairFlag` + `TestReconcileRepairFlagDefaultOff` + 开关回滚断言（默认/off 含 missing 0 写无 attempt；opt-in 才 attempt；关闭回 report-only） |
| 回归/迁移 | T019 | 既有 seckill tests + `make migrations-check` + `go test ./internal/platform/config -count=1` + quickstart 门禁 |

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: T001 → T002；无代码依赖，可立即开始。
- **Foundational (Phase 2)**: T003/T004/T005（依赖 T001）→ T006（依赖 T003,T005）→ T009（依赖 T003,T006）；T007（依赖 T004,T005）、T008（依赖 T004）可在各自依赖就绪后并行。Foundational 完成前不开始 US 行为实现。
- **US1 (Phase 3)**: T010（依赖 T009）→ T011 → T012 → T013 → T014。
- **US2 (Phase 4)**: 复用 US1 的 report/store/lock 基础；T015（依赖 T012，先写红）→ T016。
- **US3 (Phase 5)**: T017（依赖 T016，覆盖所有负例/报告-only/回滚）→ T018 → T019（依赖 T016,T018）。
- **Polish (Phase 6)**: T020/T021（依赖 T018/T019，可并行）→ T022（依赖 T019,T020,T021）→ T023（依赖 T022）→ T024（依赖 T022,T023）。

### User Story Dependencies

- **US1 (P1)**: MVP 核心；依赖 Foundational。无 US2/US3 依赖。
- **US2 (P2)**: 依赖 Foundational + US1 的共享报告/store/lock（T012 后开始）；独立验证 missing-key stock-only 行为。
- **US3 (P2)**: 依赖 Foundational + US1/US2 的所有分支已接入；独立验证失败关闭、Redis<available 和开关回滚。

### Within Each User Story

- 核心 seam 测试先写并确认红（T010、T015）→ 对应实现 → 负例/并发/unknown 测试与修复 → 回归与门禁。
- 同一文件（`internal/services/seckill/reconcile.go`、`reconcile_integration_test.go`、`service.go`）不并行改动。
- 任一 stop condition 命中立即停，回到 Spec/ADR，不补丁式续写。

## Parallel Example

```bash
# Phase 2 after T001 (different files, no file conflict):
Task: "T004 [P] config SeckillReconcileRepairEnabled flag + tests in internal/platform/config/"
Task: "T005 [P] Service.EnableReconcileRepair + shared warmupTTLFor in internal/services/seckill/service.go"

# After T003/T004/T005 complete (different files):
Task: "T006 [P] reconcileAttemptStore interface + SQL store in internal/services/seckill/reconcile.go"
Task: "T007 [P] cmd/seckill/main.go EnableReconcileRepair wiring"
Task: "T008 [P] deploy/compose + Helm default false env wiring"

# Polish after T019 (different files):
Task: "T020 [P] docs/services/seckill.md reconciler/flag/metric/attempt/rollback update"
Task: "T021 [P] Makefile test-integration seckill reconcile block"
```

## Implementation Strategy

### MVP First（US1 only）

1. 完成 Phase 1 Setup + Phase 2 Foundational。
2. 完成 US1：默认关闭 opt-in + MySQL 单 leader + 报告优先 + pending attempt + CAS 向下修/保留 TTL + 两阶段/unknown/CAS 冲突/并发/race。
3. **STOP and VALIDATE**：在真实 MySQL+Redis 上运行 `TestReconcile...` 与 `-race`，确认红 seam 已转绿、负例副作用为 0；SKIP 不算 PASS。

### Incremental Delivery

1. Foundational → 迁移/开关/存储/harness 就绪。
2. US1 → 向下 CAS 自动修复最小安全链路 → 独立验证。
3. US2 → missing-key stock-only NX 重建 → 独立验证（含 meta 缺失 admission 拒绝）。
4. US3 → 失败关闭前置、Redis<available 只报告、开关回滚与全量回归/门禁。
5. Polish → 文档/Makefile/作者验证/独立代码审查；Human/Reviewer 处理合入与 Release record（含 SPEC-0004 AC-SECK-11 替代）。

### Parallel Team Strategy

- 单作者优先按依赖与文件冲突串行；`[P]` 不是并行义务。
- 若多人协作：Phase 2 的 T004/T005 及后续 T006/T007/T008 可分工，但同一文件不并发；Foundational 完成前无人开始 US 实现；US1 完成后 US2/US3 的理论独立性受共享 report/store 影响，建议按 US1→US2→US3 顺序交付。

## Notes

- `[P]` 仅表示不同文件且无未完成依赖；本仓单作者不为填 `[P]` 强行并行。
- `[Story]` 映射 spec.md 的 AC 行为切片；每条任务均带 `ADR: 0044 ...`、`AC`、`depends`、`exit`，实现完成前逐条核对 ADR 的 MUST/MUST NOT；无法核对则停。
- 测试不是可选；负例断言 error 分类之外的副作用（0 Redis 写、attempt 行状态/数量、DB snapshot、无 Hold/Release），多活动扫描负例覆盖非首项；SKIP 不算 PASS；证据不提交，放 `.tmp/review/SECKILL-S4-RECONCILE-01/`。
- 不提前修改 SPEC-0004 AC-SECK-11 或自标 AC/Release；不创建/扩展 ignore 文件、不整理目录、不做无关重构；发现无关问题记 follow-up。
- 若计划/范围或 AC 产生双权威、diff 越出 plan 的改动范围或命中 stop condition，停止并回 Spec/ADR。

## Phase 7: Convergence

> 来源：HEAD `81d97d7` 代码/测试现状的 converge 评估。下列为已有实现但 spec/data-model/tasks 要求的验证或报告细节尚未覆盖的缺口；不改已有任务，不重复已通过测试的场景。

- [x] T025 补齐 missing-key 修复链路的报告/顺序/insert 失败验证：在 `TestReconcileMissingKeyStockOnlyNX` 断言 metric `redis_missing` 与结构化日志字段 `activity_id`、`observed`（null/missing，不得为 0）、`target`、`reason=missing_stock_key`；用 eventRecorder 断言 log → pending INSERT commit → SetNX 的顺序；注入 `insertPending` 失败时 stock key 仍缺失、0 Redis 写、无 attempt 行；用多活动 fixture 把 missing 目标放在非首项并确认命中 missing 分支而非被更早 guard 拒绝 per SECK-AC-1 / SECK-AC-7 / tasks T015-T016 (partial)
- [x] T026 补齐 missing-key NX 的 TTL 与写后不翻转验证：断言 `SetNX` 创建 key 的 PTTL 符合共享 `warmupTTLFor` 规则（`end_at-now+2h`，`<=0` clamp 到 `2h`）；创建后模拟合法 admission 将 stock 读回为低于 available，下一周期只报告 `redis_lt_available`、不重写/不上调、不新建 attempt，已确认的 `SUCCEEDED`/`nx_created` 行不被翻转；同时 seed 资格数据并断言资格行不变 per SECK-AC-7 / tasks T015 (partial)
- [x] T027 补齐 missing-key 的 `SetNX` 错误/超时分支：用 `reconcileRedis.setNXErr` 注入错误，断言同一 pending attempt 终态 `FAILED`/`redis_error`、不标成功、`SetNX` 仅调用一次、不重试/不写其他 key；真实 Redis 下 key 仍缺失（`redis_error` 路径与 `ABANDONED`/`nx_key_exists` 区分） per SECK-AC-7 / tasks T016 (partial)
- [x] T028 补齐 unknown/放弃分支与下一周期重试验证：注入 finish 失败且 Redis 仍与 DB 不一致（如 `evalErr` + `setFinishErr`），断言旧 attempt 行保持 `PENDING`/unknown、不被改标成功或重用；清除注入后下一周期为仍存在的差异新建不同 id 的 attempt 并完成修复，旧行仍为 `PENDING`；另补 `beforeEval` 删除 key 时 Lua 返回 0 → `ABANDONED`/`cas_not_applied`、不覆盖、0 写 per SECK-AC-6 / SECK-AC-3 / tasks T013 (partial)
- [x] T029 补齐 AC-5 fail-closed 负例矩阵：扫描后经 Inventory stub hook 将活动改为 PAUSED/ENDED 或删除，验证 fresh 重读命中目标 guard 后 0 Redis 写/0 attempt；Inventory NotFound（缺失 stock bucket）；bucket 负值（如 available=-1 且 total 之和相等）与既有 invariant broken 用例断言 metric `invariant` incremented 及 error log 字段 `activity_id/total/available/held/sold`；Redis GET 返回非整数值；多活动扫描把上述负例放非首项；每例断言 0 Redis 写、0 attempt、DB snapshot 不变、无 Hold/Release per SECK-AC-5 / tasks T017 (partial)
- [x] T030 补齐 Redis<available 的 flag-off 与日志字段验证：`TestReconcileRedisBelowAvailableReportOnly` 在 flag on 与 flag off 两种情况下均断言 metric `redis_db`、日志字段 `activity_id/observed/target/reason=redis_lt_available`、Redis 值不变/不上调、0 Redis 写、无 attempt 行、DB snapshot 不变 per SECK-AC-8 / tasks T017 (partial)
- [x] T031 补齐 data-model 报告/日志模型缺口：`seckill bucket invariant violated` error log 增加 `reason=invariant`；pending 后 PTTL 读取错误与 `PTTL=-1/0` 分支增加含 `activity_id,error`（或 `ttl_invalid` 原因）的 error log；`PTTL=-2` 分支增加 warn log；补测试断言上述日志存在且不改变 Redis/attempt 终态 per plan:data-model 报告/日志模型 / tasks T011-T012 (partial)
