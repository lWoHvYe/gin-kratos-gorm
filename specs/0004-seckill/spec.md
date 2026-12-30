---
id: SPEC-0004
title: seckill
status: approved           # backfill baseline；人类 2026-12-02 批准
version: 1.5.0
updated_at: 2026-12-30
owner: lead
change_id: SPEC-BACKFILL-01
approved_by: human
approved_at: 2026-12-02
domain: seckill
backfill: true
adr: [0017, 0044, 0046, 0052, 0053, 0054]
partial_merged_from: SPEC-0025
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-20
release: PAYMENT-CHANNEL-PROD-VALIDATION-01-R1
---

# SPEC-0004 — seckill（as-is module contract，backfilled）

> 2026-12-02 human 批准的 backfill baseline（`AC-SECK-*`）。2026-12-20 v1.1.0 合入 human 已在 `SECKILL-S4-RECONCILE-01-R1`/ADR-0044 批准的 SPEC-0025 对账行为与 SECK-AC-1..9（§4.1，**已验证**）；旧 AC-SECK-11 为 `historical`。其余 backfill AC 状态仍由审查者填写，known gaps 仍开放。

> **2026-12-20 delta merge**：已将 [SPEC-0025](../0025-seckill-reconcile-repair/spec.md)（Release `SECKILL-S4-RECONCILE-01-R1`，ADR-0044）的对账/修复行为与 SECK-AC-1..9 合入本 canonical spec 的 §3.4/§4.1。旧 report-only 的 AC-SECK-11 已标 `historical`；其余 seckill 行为仍以本 SPEC-0004 为 domain canonical。

> **2026-12-27 v1.2.0**：同步 seckill worker 的 ACK/DLQ 现行行为（修复合入 `e8870c8`）：资格置 `ORDERED` 后才 ack；零行仅同订单 `ORDERED` 幂等成功；DLQ 写失败不得直接 Term 原消息（`<MaxDeliver` NakWithDelay；`==MaxDeliver` 先重入队新 request，入队成功后才 Term 原消息）；单条 handler 15s + DLQ 5s < AckWait 30s。AC-SECK-09/12 的 check refs 指向 `worker_integration_test.go`。

> **2026-12-30 v1.3.0 delta merge（human-directed Release `SECKILL-ORDER-RECOVERY-01-R1`）**：将 [SPEC-0033](../0033-seckill-qualification-recovery/spec.md) 的资格/订单归属恢复协议与 [ADR-0052](../../docs/adr/0052-seckill-qualification-recovery.md) 合入。释放资格置 `ORDERING`/`EXPIRING` 的归属、确定性失败、订单事件投影、DLQ replay 语义；旧 AC-SECK-08/09/10/12 转 `historical`，由 §4.3 的 SECK-REC-01..10 承接。SPEC-0028 的 `ReleaseSeckillHold` all-mapping disposition 同 Release 合入。**Human 于 2026-12-30 指示跳过 release-target 只读审计并继续其余 Release 步骤；因此 SECK-REC-10 保持 `有引用`，不声称审计完成**（见 §12 Release record 与 §9 known gaps）。

> **2026-12-30 v1.4.0 delta merge（Release `SECKILL-PER-USER-LIMIT-01-R1`）**：将 [SPEC-0036](../0036-seckill-per-user-limit/spec.md) 与 [ADR-0053](../../docs/adr/0053-seckill-per-user-limit-contract.md) 的单件合同合入 §3.1/§4.4。创建/更新只接受 `per_user_limit=1`；DRAFT 非 1 在任何 Inventory/Redis/状态写前拒绝；READY/ACTIVE 历史非 1 只记录 accept，不做原地 repair。旧 AC-SECK-06/13 转 `historical`，由 §4.4 的 SECK-LIMIT-01..06 承接。**Human 于 2026-12-30 明确豁免本 Release 的 release-target 只读审计（非执行后通过）；`SECK-LIMIT-06` 保持 `有引用`；完整 seckill 实例切换证据未由作者验证**（见 §13 Release record 与 §9 known gaps）。

> **2026-12-30 v1.5.0 delta merge（Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`）**：将 [SPEC-0037](../0037-payment-channel-production-validation/spec.md) 的生产支付启动门禁合入 §3.3：本 build 无真实 payment provider；非 `dev` seckill 在 `config.Load` fail-fast，worker mock-payment 路径不可达；`dev` 保留 mock。启动身份固定为不可变入口/`Load` 参数，etcd/配置 `service` 标签不能绕过；旧非 dev 实例需运维停止/排空。PAYCHAN-01..05 canonical AC 见 [SPEC-0013](../0013-payment-core/spec.md) §3.1（本节不复制）；本 Release 不改 seckill 资格/订单/恢复/Inventory 协议，无新增 schema/proto/event/migration。完整 Release record 见 SPEC-0013 §11 与 §14。

## 1. 目标/非目标

**目标**：定义 seckill 模块当前必须为真的准入、资格、下单、过期、取消、对账、DLQ 行为；作为后续 change 的基线。

**非目标**：不定义 order/payment/inventory 内部实现；不改变库存权威（inventory 拥有 bucket）；不覆盖多仓秒杀；不覆盖前端限流/风控。

## 2. 边界/角色

- 活动：创建/更新/查询/发布/暂停/预热/结束。
- 准入：Redis Lua 原子扣减 + HMAC token；DB 资格持久化。
- 下单：worker 消费 `seckill.order.requested.>`，创建 order、确保 payment、失败进 DLQ。
- 过期：释放未转单资格；已转单不重复释放。
- 取消：消费 `shop.order.cancelled.v1`，只改资格状态；库存释放归 inventory consumer。
- 对账：inventory 不变量 + Redis/DB 差异告警；默认只告警，opt-in 时按 §3.4 的自动修复契约执行（2026-12-20 从 SPEC-0025 合入）。
- DLQ：operator-only replay。

## 3. 关键行为

### 3.1 活动

- 创建校验 campaign_id/sku_id/price_cent/stock_total/start_at/end_at 与 `per_user_limit=1`（仅支持单件；0、负数、>1、缺失返回 InvalidArgument，在写入前拒绝）；`end_at > start_at`；重复 campaign+sku 返回冲突。
- 更新只允许 `DRAFT` 且 version 匹配；否则冲突。更新请求同样只接受 `per_user_limit=1`；历史 DRAFT 非 1 只能经正常更新改为 1 后才能发布。
- 发布：`DRAFT -> READY/ACTIVE`（按 start_at），向 inventory 申请 bucket，预热 Redis；重放幂等。**DRAFT 发布要求存储 `per_user_limit=1`，非 1 在任何 Inventory/Redis/状态写前拒绝**；READY/ACTIVE legacy 行保留既有幂等预热/恢复路径，该 gate 不改变其行为。
- 暂停：`READY/ACTIVE -> PAUSED`，只释放未售库存；held/sold 不静默退回。
- 预热：仅 `READY/ACTIVE`；读 inventory bucket；写 meta/stock key，TTL=end+warmup。
- 历史 `per_user_limit` 非 1 不自动改写：DRAFT 只能经正常更新改为 1 后才能发布；READY/ACTIVE 仍按每用户每活动一个资格/quantity=1 运行，Release 只记录 accept disposition。READY/ACTIVE 存储值原地 repair 不在本 Release（`version` 是准入 token 输入、warmup 会重写 Redis stock），如需另开 Spec/ADR。promotion campaign/rule 的 `per_user_limit` 独立不变。

### 3.2 准入

- 仅 `ACTIVE` 且 `start_at <= now < end_at`；否则失败。
- 每用户 10 次/分钟限流；超过返回 rate limited。
- 先查 DB 资格：同 token 已存在则幂等返回；不重复扣减。
- Redis Lua：未预热 `-1`、非 ACTIVE `-2`、同 token 已存在 `2`、库存<=0 `1`、成功 `0`；成功扣减库存并写 users/tokens。
- 成功：`holdQualification` + `saveQualification`；保存失败则释放/补偿，不留下已扣未持久化。
- 幂等键：HMAC(activity,user,secret) 的 hash；同一用户同一活动一个资格。

### 3.3 资格/下单

- 资格读取返回存储的 `status`；不得因 `expires_at` 已过在读路径合成 `EXPIRED`。状态：`ISSUED`、`ORDERING`、`ORDERED`、`FAILED`、`EXPIRING`（内部过期 claim）、`EXPIRED`、`CANCELLED`。
- Worker 在首次 Order RPC 前条件 claim `ISSUED -> ORDERING`（version+1）；`ORDERING` 重投续跑；同确定性订单的既有 `ORDERED` 幂等 ACK；`EXPIRING` 不是 Worker 可处理状态。Order 创建成功后、创建 Payment 前持久化确定性 `order_no`；存储的非空冲突 `order_no` 不得盲信，按 Order 证据解析或冲突/DLQ。
- 失败按阶段收敛：只有 Order 创建阶段 gRPC `InvalidArgument`（真实 Order 合同保证在任何 reservation/Order 写入前）+ 成功 `GetOrder` NotFound + 空 `order_no` + 证据 version 未变才可 `FAILED`+DLQ；其他创建错误（含 NotFound/FailedPrecondition/AlreadyExists/Unavailable/Internal/Unknown/超时/读取失败）保持 `ORDERING`。`InvalidArgument` 后若 Order 已存在（legacy/external attempt），持久化/投影，不 `FAILED`。Order 成功后的 `CreateIntent`/`markOrdered` 错误永不 `FAILED`；pending 保持 `ORDERING`+DLQ；同一确定性订单号并发 Workers 只复用幂等 Order/Payment。
- `order.cancelled` 投影只按持久化 `order_no` 匹配；先 token 幂等 Redis 补偿，成功后才记录 `CANCELLED`/ACK；补偿失败保持可重试；已 `CANCELLED` 的重投重试补偿但不改状态；不释放 Inventory。`shop.order.paid.v1` 只按持久化 `order_no` 投影 `ORDERED`，已 `ORDERED` 为真 no-op，非空 `payment_no` 不覆盖/清除；`EXPIRED`、`CANCELLED`、`EXPIRING` 不被覆盖。
- 防御性修复只针对 legacy/external `FAILED`+Order；`EXPIRED` 是终态，不自动修复；历史 `EXPIRED`+order 进入 Release 审计（本 Release 由 human 豁免目标审计，见 §12）。
- 无 payment intent 不得置 `ORDERED`。transient 最多 5 次（NakWithDelay）；永久/耗尽发 DLQ。DLQ 写失败不得直接 Term 原消息：`<MaxDeliver` NakWithDelay；`==MaxDeliver` 先重新入队新 request，入队成功后才 Term 原消息，入队失败保留原消息；单条 handler 15s + DLQ 5s < AckWait 30s。
- 生产支付启动门禁（2026-12-30 从 SPEC-0037 合入）：本 build 无真实 payment provider；非 `dev` 的 `seckill` 进程在 `config.Load` fail-fast，不启动 worker，不创建/接受 mock payment intent；`dev` 保留 seckill worker mock 支付与恢复路径。启动身份固定为不可变入口/`Load(service)` 参数，etcd/配置 `service` 标签仅作标签，不能绕过门禁或既有 seckill/payment 校验；既有 `PAYMENT_MOCK_ENABLED`/`PAYMENT_SECRET`/`SECKILL_TOKEN_SECRET` 校验保持语义与优先级；旧的非 dev 实例不被启动门禁停止，必须由运维在发布前/随发布停止、排空并移除。真实 provider 接入需新 Spec/ADR；在此之前生产支付不可用。

### 3.4 过期/对账/DLQ

- 过期以 `EXPIRING` claim 取得处理权：到期的 `ISSUED`/`FAILED` 在 60s `updated_at` lease 下 claim，捕获递增后的 `version`；`ORDERING` 永不扫描。每行外部调用与终态写入有 20s 有界预算（< lease）；lease 过期允许新 owner takeover，终态只以 `status='EXPIRING' AND version=<captured>` 条件写入。
- 过期先读 Order（提交主库，按确定性订单号）：pending→持久化 `order_no`/`ORDERING`；cancelled→先幂等 Redis 补偿成功再 `CANCELLED`；paid-like→`ORDERED`（payment_no best effort）；均不释放 Inventory、不补偿 pending/paid。Order NotFound 才读取 `seckill_activities.sku_id`，调用 `ReleaseSeckillReservation`（NotFound=无 reservation）和修订后的全量 mapping `ReleaseSeckillHold`，再 Redis 补偿，最后 version-fenced `EXPIRED`；active/unknown/duplicate mapping 或任何未解决错误保持 `EXPIRING`。
- 对账（2026-12-20 从 SPEC-0025 合入，现行契约）：
  - 先检查 inventory `total=available+held+sold`；不成立只报警、不修复库存。对账范围为 READY/ACTIVE 活动；读取失败/非 READY+ACTIVE/缺 bucket 只 fail-closed，不写 Redis。
  - 每轮用 MySQL 专用连接 `GET_LOCK('seckill:reconcile',0)` 选单一 leader，整轮持锁并全路径释放；释放失败或查询错误丢弃连接。默认 `SECKILL_RECONCILE_REPAIR_ENABLED=false` 只 report-only；opt-in 才可修复。
  - 先写 metric/log，再持久化 `PENDING` attempt；只有本次 attempt 持久化成功后才写 Redis。`Redis > available` 用 Lua CAS 下调到 available 并保留原 TTL；`Redis < available` 只报告、不上调；TTL 非法/并发变化均 fail-closed，不覆盖新准入。
  - key 明确缺失（`redis.Nil`）时仅 NX 重建 stock key（TTL 同 warmup）；不重建 meta/users/tokens/资格，meta 缺失时 admission 仍拒绝。尝试终态为 `SUCCEEDED/ABANDONED/FAILED`；结果更新失败保持 `PENDING`/unknown，不在同 attempt 重写 Redis，下周期新建 attempt。
  - 不写 Inventory bucket/ledger，不调用 Hold/Release/Allocate；完整机制以 ADR-0044 为准。详细 current AC 见 §4.1。
- DLQ replay：仅 operator；limit 1..100（默认 100）；只接受 `FAILED`/`ORDERING`。`FAILED` 条件转 `ORDERING`（不经过 `ISSUED`）；`ORDERING` 保持；其余状态（含 legacy `ISSUED`、终态、`EXPIRING`、unknown）跳过且保留 DLQ；发布失败保留 `ORDERING`+DLQ，发布成功后才删消息；重发不复用 admission 稳定去重 id。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-SECK-01 | 创建/更新校验必填/正数/时间顺序；重复 campaign+sku 冲突；更新仅 DRAFT+version | 测试 | `internal/services/seckill/service_test.go:TestValidateFields`；`repo.go:62-103` | 有引用 |
| AC-SECK-02 | 预热 key 使用 `seckill:{id}:meta/stock`，TTL=end+2h；token 确定性 HMAC | 测试 | `service_test.go:TestWarmupKeysUseClusterHashTag`/`TestTokenIsDeterministicAndHashed`；`service.go:208-246` | 有引用 |
| AC-SECK-03 | 准入 Lua：未预热/非 ACTIVE/已存在/售罄/成功分别返回 -1/-2/2/1/0；成功才扣减 | 测试 | `reserve_redis_test.go:TestReserveScriptIdempotencyAndCompensation`；`reserve.go:33-68` | 有引用 |
| AC-SECK-04 | 同 token 重放不重复扣减；补偿只释放同一 token；不扣他人库存 | 测试 | `reserve_redis_test.go:TestReserveScriptIdempotencyAndCompensation` | 有引用 |
| AC-SECK-05 | Redis 重启/丢失后未预热时 fail-closed（`-1`/Unavailable），不超卖 | 测试 | `chaos_redis_test.go:TestChaosAdmissionSurvivesRedisRestart`；`reserve.go:127-136` | 有引用 |
| AC-SECK-06 (historical) | `per_user_limit` 创建/更新必须 >0；当前准入每用户每活动只发一个资格（quantity=1） | 测试 | → §4.4 SECK-LIMIT-01/04 | historical |
| AC-SECK-13 (historical) | `per_user_limit>1` 的多资格/多件行为未实现、未验证 | 契约检查 | → §4.4 SECK-LIMIT-01/03 | historical |
| AC-SECK-07 | 发布/暂停：DRAFT->READY/ACTIVE；暂停只释放未售；重放幂等 | 契约检查 | `service.go:102-178`；`scripts/seckill-s1.sh`；pause 见 §9 Gap 2 | 有引用 |
| AC-SECK-08 (historical) | 过期：无 order_no 释放+补偿+EXPIRED；有 order_no 置 ORDERED；不重复释放 | 契约检查 | → §4.3 SECK-REC-05/08 | historical |
| AC-SECK-09 (historical) | worker：order+payment 成功且资格 ORDERED 后才 ack（0 行仅同订单 ORDERED 幂等）；transient 最多 5 次；永久失败 DLQ+FAILED；DLQ 写失败不直接 Term（<MaxDeliver NakWithDelay；==MaxDeliver 先重新入队新 request，入队成功后才 Term 原消息）；handler 15s + DLQ 5s < AckWait 30s | test | → §4.3 SECK-REC-01/02/03/08 | historical |
| AC-SECK-10 (historical) | order.cancelled 只改 ORDERED/ORDERING -> CANCELLED，不释放库存 | 契约检查 | → §4.3 SECK-REC-06 | historical |
| AC-SECK-11 (historical) | 对账：inventory 不变量 + Redis/DB 差异告警；不自动修（旧口径，已由 §4.1 SECK-AC-1..9 替代；原文留作历史） | 契约检查 | → §4.1 SECK-AC-1..9 / SPEC-0025 | historical |
| AC-SECK-12 (historical) | DLQ replay：operator-only；limit 1..100；仅 FAILED 非终态；成功后删消息 | 契约检查 | → §4.3 SECK-REC-07 | historical |

### 4.1 对账 AC（current，2026-12-20 从 SPEC-0025 合入）

以下为当前对账/修复行为的 canonical AC；状态/check refs/审查者来自独立 `code-review-seckill-0025`（2026-12-20）。详细机制和 change 历史见 [SPEC-0025](../0025-seckill-reconcile-repair/spec.md) 与 ADR-0044。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-AC-1 对可修复差异（Redis>available 或 Q2 B missing-key）先报告（metric+log，含 activity/observed/target）并成功 insert `pending` durable attempt record；两者都成功前不写 Redis（Q4 A） | 已验证 | test | internal/services/seckill/reconcile_integration_test.go:870 TestReconcileReportAndPendingBeforeRedisWrite; internal/services/seckill/reconcile_more_test.go:149 TestReconcileMissingKeyStockOnlyNX | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-2 健康 bucket、opt-in、Redis>available 且 key 存在：经 leader+CAS 把 Redis stock 调低为 DB available 并保留原 TTL；PTTL=-1/0/读错→`failed`，PTTL=-2→`abandoned`，均不写；预检后 Lua 返回 -1→`failed`/ttl_invalid，不写；DB bucket/ledger 不变 | 已验证 | test | internal/services/seckill/reconcile_integration_test.go:989 TestReconcileLowerRedisKeepsTTL; internal/services/seckill/reconcile_more_test.go:1029 TestReconcileLuaTTLInvalidAfterPrecheck | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-3 观测后 Redis 值被改变时，本次修复 abandoned 并记录；不覆盖、不超卖，下一周期可重新观测 | 已验证 | test | internal/services/seckill/reconcile_more_test.go:490 TestReconcileCASConflictAbandons; internal/services/seckill/reconcile_more_test.go:522 TestReconcileCASKeyDisappearsAbandons | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-4 Q3 A 单 leader：整轮 scan+attempts 持 MySQL 专用连接 GET_LOCK；未得锁/返回 0/NULL 整轮 0 Redis 写；查询错误必须丢弃连接不回池；全路径 RELEASE_LOCK，释放失败丢弃连接；并发仅一个成功修复 | 已验证 | test | internal/services/seckill/reconcile_integration_test.go:1135 TestReconcileLeaderLock; internal/services/seckill/reconcile_more_test.go:1052 TestReconcileLeaderLockAcquireFailures | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-5 attempt 前的 Redis GET 读取错误/不可用、Inventory 读取失败、bucket invariant 破坏、非 READY/ACTIVE、未知/缺失 Inventory stock bucket：只报告或跳过，不写 Redis/DB、0 attempt；pending 后的 PTTL 读错→`failed`/redis_error（不写）；不重建其他镜像 | 已验证 | test | internal/services/seckill/reconcile_more_test.go:735 TestReconcileFailClosedReadErrorsAndPreconditions; internal/services/seckill/reconcile_more_test.go:554 TestReconcileAttemptTwoPhaseAndUnknown | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-6 Q4 A 两阶段：pending→succeeded/abandoned/failed；CAS 确认或 NX created→succeeded，超时→failed；结果更新失败/崩溃保持 unknown，不得同 attempt 再写 Redis或标成功；重复周期幂等；无额外库存释放 | 已验证 | test | internal/services/seckill/reconcile_more_test.go:554 TestReconcileAttemptTwoPhaseAndUnknown | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-7 Redis key 明确缺失（`redis.Nil`）且 opt-in：metric/log+pending durable 成功后才 NX 只创建 stock key=DB available（TTL 同 warmup）；**NX created→succeeded，即使随后读回更低**；不覆盖并发创建，不改 meta/users/tokens/资格；meta 缺失时仍只写 stock key、meta 不变、admission 仍拒绝；read error 不重建 | 已验证 | test | internal/services/seckill/reconcile_more_test.go:149 TestReconcileMissingKeyStockOnlyNX; internal/services/seckill/service_test.go:53 TestWarmupTTLFor | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-8 Redis < DB available（Q1 A）：只 metric/log 报告，0 次 Redis 写/不上调；不进入 repair attempt、不写 durable attempt 行；DB bucket/ledger 不变 | 已验证 | test | internal/services/seckill/reconcile_more_test.go:683 TestReconcileRedisBelowAvailableReportOnly | code-review-seckill-0025 / 2026-12-20 |
| SECK-AC-9 Q5 A 开关默认关闭：未 opt-in 时（含 missing key）0 次 Redis 写、只 report-only；显式 opt-in 才进入 attempt；关闭开关回到 report-only，DB bucket/ledger 不变 | 已验证 | test | internal/platform/config/seckill_reconcile_test.go:9 TestSeckillReconcileRepairFlag; internal/services/seckill/reconcile_integration_test.go:1338 TestReconcileRepairFlagDefaultOff | code-review-seckill-0025 / 2026-12-20 |


### 4.2 AC supersession history

| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |
|---|---|---|---|---|
| AC-SECK-11 | historical | SECK-AC-1..9 | `SECKILL-S4-RECONCILE-01-R1` | code-review-seckill-0025 / 2026-12-20 |
| AC-SECK-08 | historical | SECK-REC-05/08 | `SECKILL-ORDER-RECOVERY-01-R1` | reviewer-seckill-code-r2 / 2026-12-29 |
| AC-SECK-09 | historical | SECK-REC-01/02/03/08 | `SECKILL-ORDER-RECOVERY-01-R1` | reviewer-seckill-code-r2 / 2026-12-29 |
| AC-SECK-10 | historical | SECK-REC-06 | `SECKILL-ORDER-RECOVERY-01-R1` | reviewer-seckill-code-r2 / 2026-12-29 |
| AC-SECK-12 | historical | SECK-REC-07 | `SECKILL-ORDER-RECOVERY-01-R1` | reviewer-seckill-code-r2 / 2026-12-29 |
| AC-SECK-06 | historical | SECK-LIMIT-01/04 | `SECKILL-PER-USER-LIMIT-01-R1` | reviewer-limit-code / 2026-12-30 |
| AC-SECK-13 | historical | SECK-LIMIT-01/03 | `SECKILL-PER-USER-LIMIT-01-R1` | reviewer-limit-code / 2026-12-30 |



### 4.3 资格恢复 AC（current，2026-12-30 从 SPEC-0033 合入）

以下为当前资格/订单归属恢复行为的 canonical AC；状态/check refs/审查者来自 SPEC-0033 的独立 CODE-REVIEW R2。Release=`SECKILL-ORDER-RECOVERY-01-R1`。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-REC-01 Worker 在首次 Order RPC 前置 `ORDERING`，订单成功后先持久化 `order_no` 再准备支付；保持 `ORDERING` 时不被资格过期释放/补偿/置 `EXPIRED`；读取/ReplayDLQ 不合成 `EXPIRED`；重投恢复幂等 | 已验证 | test | internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerClaimsOrderingBeforeOrderRPCAndPersistsOrderNoBeforePayment; internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerTerminalAndExpiringStatesAreNotProcessed; internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerConcurrentHandlersSameCommand; internal/services/seckill/recovery_expiry_integration_test.go::TestSeckillExpiryReadPathReturnsStoredIssued | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-02 阶段化失败：只有 Order 创建阶段 gRPC `InvalidArgument`（现有合同保证写入前）+ 成功 NotFound + 空 `order_no` + 证据 version 未变才 `FAILED`；`InvalidArgument` 后 GetOrder found 时按 Order 证据持久化/投影，不 `FAILED`；其他创建错误及 Order 成功后的 CreateIntent/markOrdered 任何错误都不 `FAILED`；真实 Order 合同测试证明该错误不能与成功提交共存且 valid 请求经真实 Inventory 不返回 `InvalidArgument`；post-admission activity/command immutability 有测试；仅对 legacy/external `FAILED`+Order 防御性修复；`EXPIRED` 终态不修复；新协议结果无有订单的 `FAILED` | 已验证 | test | internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerCreateFailureClassification; internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerInvalidArgumentWithExistingOrderProjectsNotFails; internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerInvalidArgumentVersionFencePreventsFailed; internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerPostAdmissionActivityAndCommandImmutability; internal/services/seckill/worker_order_recovery_integration_test.go::TestSeckillWorkerLegacyFailedWithOrderEvidenceRepairs; internal/integration/seckill_recovery_test.go::TestSeckillRecoveryCrossServiceConcurrentWorkers; internal/integration/seckill_recovery_contract_test.go::TestSeckillRecoveryRealOrderInvalidArgumentContract | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-03 订单存在后支付准备永久失败/重试耗尽：DLQ + `ORDERING`，不 `FAILED`/`EXPIRED`；Order 终态收敛时 `CANCELLED` 先完成幂等 Redis 补偿、失败保留 `ORDERING`；不得产生第二份意图/订单 | 已验证 | test | internal/services/seckill/worker_payment_failure_integration_test.go::TestSeckillWorkerCreateIntentFailureAfterOrderSuccessStaysOrdering; internal/services/seckill/worker_payment_failure_integration_test.go::TestSeckillWorkerCreateIntentFailureOrderCancelledCompensatesThenCancels; internal/services/seckill/worker_payment_failure_integration_test.go::TestSeckillWorkerPaymentFailureOrderLookupUnresolvedStaysOrdering | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-04 `shop.order.paid.v1` 仅匹配已持久化 `order_no` 的非终态资格；非 ORDERED 可置 `ORDERED`+`payment_no`（仅写入空 payment_no）；已 `ORDERED` 的任何重投均为 no-op（无状态/payment_no/version/updated_at 写入），不回退已有 `payment_no`；`EXPIRING`/终态跳过，无库存副作用 | 已验证 | test | internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryPaidConsumerProjectsMatchingStatuses; internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryPaidAlreadyOrderedIsTrueNoOp; internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryPaidPreservesNonEmptyPaymentNo; internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryPaidSkipsTerminalAndExpiring; internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryPaidEmptyAndUnknownOrderNoNoOp | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-05 过期以 `EXPIRING`（`updated_at` 60s 租约、claim version fence、单行预算 < 租约、允许 lease 过期 takeover）取得处理权；`ORDERING` 永不释放；按 Order 状态映射；无订单时按 Inventory 新 disposition 清理 reservation/hold（NotFound=无 reservation、RELEASED=成功、active/unknown/重复 mapping=Conflict、仅恰好一条 RELEASED 或零 mapping 可继续），再做 Redis 补偿并以 claim version 条件才 `EXPIRED`；mapping-without-reservation/重复/未知状态保持 `EXPIRING`；读路径不伪造 `EXPIRED`；批量非首项有 0 副作用负例 | 已验证 | test | internal/services/inventory/seckill_release_disposition_integration_test.go::TestQualificationReleaseActiveOrUnknownMappingConflicts; internal/services/inventory/seckill_release_disposition_integration_test.go::TestQualificationReleaseDuplicateMappingsConflictWithoutRefIndex; internal/services/inventory/seckill_release_disposition_integration_test.go::TestQualificationReleaseSingleReleasedMappingIsNoOp; internal/services/inventory/seckill_release_disposition_integration_test.go::TestQualificationReleaseZeroMappingReleaseIsIdempotent; internal/services/seckill/recovery_expiry_integration_test.go::TestSeckillExpiryOrderNotFoundCleansReservationAndHoldThenExpires; internal/services/seckill/recovery_expiry_integration_test.go::TestSeckillExpiryVersionFenceRejectsStaleOwner; internal/services/seckill/recovery_expiry_integration_test.go::TestSeckillExpiryBatchNonFirstGuardRejectsWithoutSideEffects; internal/integration/seckill_recovery_test.go::TestSeckillRecoveryCrossServiceExpiryInventoryDisposition | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-06 `order.cancelled` 仅匹配已持久化 `order_no` 的非终态资格（`EXPIRING` 除外）；先 token 幂等补偿 Redis、成功后再记 `CANCELLED`；补偿失败可重试/状态可保持；已 `CANCELLED` 重投仍重试补偿但不改状态；空/不匹配 `order_no` 不猜；Inventory 释放仍归 Inventory | 已验证 | test | internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryCancelledCompensatesBeforeSettingCancelled; internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryCancelledCompensationFailureRetriesAndKeepsRetryableState; internal/services/seckill/recovery_consumers_nats_integration_test.go::TestRecoveryCancelledAlreadyCancelledRetriesCompensationWithoutRewrite; internal/services/seckill/recovery_expiry_integration_test.go::TestSeckillExpiryOrderCancelledCompensatesBeforeState | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-07 `ReplayDLQ` 仅接受 `FAILED`→`ORDERING`、`ORDERING` 保持并重发；不产生 `ISSUED` 中间态；跳过所有其他状态（含 legacy `ISSUED`、`ORDERED`/`CANCELLED`/`EXPIRED`/`EXPIRING`/unknown），0 publish/0 状态变化且保留 DLQ；publish 失败保持 `ORDERING`+DLQ 可再次 replay；fresh publish 不被原 admit id 去重；成功发布才删除消息；批量非首项有负例 | 已验证 | test | internal/services/seckill/recovery_dlq_integration_test.go::TestRecoveryDLQFailedMovesToOrderingAndPublishesFresh; internal/services/seckill/recovery_dlq_integration_test.go::TestRecoveryDLQLegacyIssuedIsSkipped; internal/services/seckill/recovery_dlq_integration_test.go::TestRecoveryDLQOrderingStaysAndIsNotDedupedByAdmissionID; internal/services/seckill/recovery_dlq_integration_test.go::TestRecoveryDLQPublishFailureLeavesOrderingAndRetainsDLQ; internal/services/seckill/recovery_dlq_integration_test.go::TestRecoveryDLQBatchNonFirstLegacyIssuedIsSkipped | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-08 `CreateIntent` 永久失败+订单过期+Worker 重启；同命令并发 Worker 幂等、无 raced `FAILED`；legacy `FAILED`+Order 防御性修复；`EXPIRED`+Order 不复活；orphan held mapping/no Order；`ORDERING`+空 `order_no` 的 Worker/DLQ/operator 恢复；真实 Order/Inventory/Seckill（+真实 gRPC Payment 边界）最终收敛、无重复订单/意图/释放、新协议无有订单 FAILED/EXPIRED；同 head 两次与 `-race` 通过；既有 Worker 回归保持 | 已验证 | test | internal/integration/seckill_recovery_test.go::TestSeckillRecoveryCrossServicePermanentPaymentFailure; internal/integration/seckill_recovery_test.go::TestSeckillRecoveryCrossServiceConcurrentWorkers; internal/integration/seckill_recovery_test.go::TestSeckillRecoveryCrossServiceExpiryInventoryDisposition; internal/integration/seckill_recovery_test.go::TestSeckillRecoveryCrossServiceRecoveryAndPaidPaths | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-09 卡在 `ORDERING`（>5m，区分有无 `order_no`）/`EXPIRING`（>2m）的记录可通过结构化日志/指标检测，并可由 runbook 查询定位；不自动释放、不把未知当成功；operator 查询可区分有无 `order_no` | 已验证 | test | internal/services/seckill/recovery_observability_test.go::TestSeckillQualificationRecoveryStaleMetricDistinguishesOrderNoAndThresholds; internal/services/seckill/recovery_observability_test.go::TestSeckillQualificationRecoveryStaleDetectionDoesNotRelease | reviewer-seckill-code-r2/2026-12-29 |
| SECK-REC-10 发布目标只读审计覆盖 legacy `EXPIRED`+order、legacy `CANCELLED` 补偿证据、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order、重复 `(activity_id, ref_no)` mapping、未知 mapping 状态，并核对 `uk_seckill_order_ref` 是否存在；每候选记录 accept/repair 的人类决定；不自动复活终态、不自动 release；审计结果进入 human Release gate | 有引用 | contract | docs/runbooks/seckill-qualification-recovery.md（审计查询、逐候选 sign-off；release-target 审计待 T034/human Release） | reviewer-seckill-code-r2/2026-12-29 |


### 4.4 per_user_limit 单件合同 AC（current，2026-12-30 从 SPEC-0036 合入）

以下为当前 seckill activity `per_user_limit` 单件合同 AC；状态/check refs/审查者来自 SPEC-0036 的独立 CODE-REVIEW（reviewer-limit-code，2026-12-30）。Release=`SECKILL-PER-USER-LIMIT-01-R1`。SECK-LIMIT-06 保持 `有引用`；human 2026-12-30 豁免 release-target 审计，不声称审计已完成。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-LIMIT-01 seckill activity 创建/更新只接受 `per_user_limit=1`；0/负数/>1 返回 InvalidArgument 且 0 活动/版本/outbox/库存/Redis 变化 | 已验证 | test | `internal/services/seckill/service_test.go:TestValidateFieldsPerUserLimitExactlyOne`；`internal/services/seckill/per_user_limit_integration_test.go:TestSeckillPerUserLimitCreateRejectsNonOne,TestSeckillPerUserLimitUpdateRejectsNonOne,TestSeckillPerUserLimitValidCreateUpdateAndLegacyDraftCorrection` | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-02 admin web 秒杀表单固定为 1、不可提交其他值；legacy 非 1 显示不受支持/需修正，客户端校验不能替代服务端 | 已验证 | test | `frontend/apps/admin-web/src/__tests__/seckillPerUserLimit.spec.ts`（4 个挂载组件用例：固定只读 1/无可编辑控件、legacy 确认与重置、创建 payload=1、列表标记）；服务端独立拒绝见 SECK-LIMIT-01 | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-03 DRAFT 非 1 发布被拒绝且 0 状态变化；ACTIVE 历史非 1 不获得额外资格；只读审计查询列出全部非 1 候选且不改写数据 | 已验证 | test; contract | `internal/services/seckill/per_user_limit_integration_test.go:TestSeckillPerUserLimitPublishGate,TestSeckillPerUserLimitLegacyAdmission,TestSeckillPerUserLimitLegacyAuditQuery`；`docs/runbooks/seckill-per-user-limit.md` | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-04 并发/重复准入每用户每活动最多一个资格、一次库存扣减；单件购买/恢复回归保持 | 已验证 | test | `internal/services/seckill/per_user_limit_integration_test.go:TestSeckillPerUserLimitLegacyAdmission`；既有 seckill worker/recovery/expiry 真实依赖回归（review evidence；未修改这些协议） | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-05 promotion campaign/rule 的 per_user_limit 行为、UI 和既有测试不受影响；新增独立真实 MySQL 回归证明 promotion 仍接受并持久化非 1 值；无新 schema/proto/event/migration | 已验证 | test; contract | `internal/services/pricing/promotion_per_user_limit_integration_test.go:TestPromotionPerUserLimitRemainsAccepted`；base/diff scope check 无 promotion production/UI/API/user-visible contract 改动、无 schema/proto/event/migration | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-06 Release 目标库只读审计为每个 legacy 非 1 候选记录 human/operator accept（DRAFT repair 仅经正常更新；READY/ACTIVE 存储值 repair 不在本 change 范围、需另开 change）；或记录 human 明确豁免；豁免不得写成已验证 | 有引用 | contract | `docs/runbooks/seckill-per-user-limit.md`；T021；human 2026-12-30 explicitly waived release-target audit（not executed）；per-candidate dispositions not done | reviewer-limit-code / 2026-12-30；human waiver 2026-12-30 |

## 5. 状态所有权

| 状态/数据 | 唯一写入方 | 说明 |
|---|---|---|
| `seckill_activities.status` | seckill | DRAFT/READY/ACTIVE/PAUSED/ENDED/SOLD_OUT |
| `seckill_qualifications.status` / `order_no` / `payment_no` | seckill | ISSUED/ORDERING/ORDERED/FAILED/EXPIRING/EXPIRED/CANCELLED；条件更新；Order 账权负责订单存在/状态，事件只按持久化 `order_no` 匹配 |
| 库存 bucket/ledger/mapping | inventory | seckill 只调用 Allocate/Release/GetSeckillStock/HoldSeckillStock/ReleaseSeckillHold/CreateSeckillReservation/ReleaseSeckillReservation；`ReleaseSeckillHold` 全量 mapping disposition 见 SPEC-0028 §3.3；Order 也调用 reservation |
| Redis meta/stock/users/tokens | seckill mirror | 非权威；未预热 fail-closed |
| order/payment | order/payment | seckill 只调用 RPC |

## 6. 接口/事件/错误

- gRPC：`CreateActivity/UpdateActivity/GetActivity/ListActivities/PublishActivity/PauseActivity/WarmupActivity/GetActivityStock/Reserve/GetQualification/ReplayDLQ`。
- 事件：`seckill.order.requested.>`、`seckill.order.dlq.*`、`shop.order.cancelled.v1`、`shop.order.paid.v1`（Seckill 新增 durable `seckill-order-paid` consumer；cancelled consumer 先恢复 token 幂等 Redis 镜像）。
- 错误：Invalid/Conflict/Failed/Unavailable/RateLimited/NotFound；具体 code 见 `apperr`。
- 外部依赖：inventory（bucket）、order（CreateSeckillOrder）、payment（ensure intent）、Redis、NATS JetStream。

## 7. 异常/恢复

- Redis 不可用/未预热：fail-closed，不扣减；恢复后需 warmup。
- DB save 失败：释放 Redis 扣减并补偿；不留悬空资格。
- order/payment/资格转换 transient：NakWithDelay 重试最多 5 次；创建阶段仅确定 `InvalidArgument`+成功 NotFound+证据 version 可 `FAILED`；其他失败保持 `ORDERING`/DLQ，订单存在后的 payment 失败永不 `FAILED`/`EXPIRED`。DLQ 写失败不得直接 Term 原消息：低于 MaxDeliver 用 NakWithDelay；到 MaxDeliver 先重新入队新 request，入队成功后才 Term 原消息；入队失败则保留原消息。单条处理（含 DLQ 写）预算 < AckWait。
- `EXPIRING` 失败/超时/lease takeover 保持 `EXPIRING`；终态写入使用 captured version + 20s 有界 context；`ORDERING` 不被过期扫描。
- 过期/取消/对账：幂等；不重复释放/扣减。
- DLQ replay：operator 触发；失败不删除消息，返回 errors。

## 8. 兼容/回滚

- 活动发布/暂停/重启需保持 bucket/Redis/DB 一致；暂停不回收 held/sold。
- 回滚：停止新 seckill Worker/expiry/cancelled/paid consumer，确认旧 `CreateSeckillOrder` RPC quiesce；处理/确认无 `ORDERING`/`EXPIRING` 残留、无 pending cancel 补偿后，再回滚 Inventory `ReleaseSeckillHold` disposition。Inventory disposition 必须先于新 seckill 上线；新 seckill 运行期间禁止回滚 Inventory。已完成的 Order/Inventory 业务事实不回滚；保留历史审计证据。仅 SPEC-0025 的 missing stock-key NX 重建已实现，完整 Redis 重建未实现（fail-closed）。
- `per_user_limit` 单件合同回滚：仅恢复旧校验/UI 并移除 DRAFT gate，不自动改写历史配置；回滚期间以运营控制保持 DRAFT 非 1 不可发布，READY/ACTIVE legacy 仍按每用户一个资格运行；无 schema/数据回滚。
- 生产支付门禁回滚：仅恢复旧代码的非 dev mock-capable 启动，且只允许在经批准的运维控制下进行；不得借此在非 dev 重新暴露 mock 支付；须停止/排空受影响实例并记录。无数据/schema 回滚；门禁不提供旧实例运行时关闭开关。
- 多仓秒杀不在本模块；新增需新 Spec/ADR。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | `per_user_limit>1` 明确不支持：新写入只接受 1；DRAFT 非 1 只能正常更新到 1；READY/ACTIVE legacy 非 1 只接受 accept disposition，存储值原地 repair 不在本 Release（`version` 是准入 token 输入、warmup 会重写 Redis stock），如需另开 change | lead / future change |
| 2 | pause 仍无直接单测；S1/S3 脚本需 stack（过期/取消/DLQ/恢复已有 §4.3 的真实依赖测试；对账已由 SPEC-0025/§4.1 的集成测试覆盖） | lead / 2026-12-31 |
| 2a | **human 于 2026-12-30 明确跳过 release-target 只读审计**（非执行后通过）；legacy 候选审计和 `SECK-REC-10` 未完成；Release 以 human 明示 waiver 记录，不把审计说成已通过 | human / Release record |
| 2b | **human 于 2026-12-30 明确豁免 `SECKILL-PER-USER-LIMIT-01-R1` 的 release-target 只读审计（非执行后通过）**；`SECK-LIMIT-06` 保持有引用，legacy 候选未逐项 sign-off；完整 seckill 实例切换证据未由作者验证，Release 以 human 明示 waiver/限制记录，不把审计或 DB 级强制说成已完成 | human / Release record |
| 3 | 完整 Redis 自动重建未实现（仅 SPEC-0025 的 missing stock-key NX 重建已实现）；其余 fail-closed | lead / 2026-12-31 |
| 4 | 多仓/活动结束清理 TTL 规则未定 | lead / 2026-12-31 |
| 5 | SPEC-0037 生产支付门禁：本 build 无真实 provider；非 dev seckill 不可启动，production/HA 支付不可用；旧非 dev 实例需运维停止/排空，真实 provider 需新 Spec/ADR | human/operator / future provider change |

## 10. ADR

- [ADR-0017](../../docs/adr/0017-seckill-admission-queue.md)：inventory 权威、Redis mirror fail-closed、准入原子性、order 队列/DLQ、per_user_limit>1 known gap（2026-12-30 由 ADR-0053 收口为明确不支持）。
- 多仓秒杀/完整 Redis 重建需新 ADR；不在本回填。
- [ADR-0044](../../docs/adr/0044-seckill-reconcile-repair.md)（自动对账/锁/CAS/audit 机制）与 [ADR-0046](../../docs/adr/0046-spec-authority-delta-merge.md)（本 canonical 的 partial merge 规则）。
- [ADR-0052](../../docs/adr/0052-seckill-qualification-recovery.md)（ACCEPTED 2026-12-29）：资格/订单归属、`EXPIRING`/version fence、订单事件投影、DLQ reuse/replay 与 Inventory `ReleaseSeckillHold` disposition。
- [ADR-0053](../../docs/adr/0053-seckill-per-user-limit-contract.md)（ACCEPTED 2026-12-30）：seckill `per_user_limit` 单件合同；只接受 1，历史非 1 不自动改写，DRAFT 发布 gate，READY/ACTIVE accept-only，promotion 字段独立。
- [ADR-0054](../../docs/adr/0054-payment-production-provider-gate.md)（ACCEPTED 2026-12-30）：本 build 无真实 provider，非 dev payment/gateway/seckill 启动 fail-fast；启动身份不可被 etcd service 标签覆盖；旧实例需运维停止/排空；真实 provider 需新 Spec/ADR。

## 11. Backfill

- 来源：`internal/services/seckill/**`、`migrations/seckill/**`、`scripts/seckill-s*.sh`、`docs/ops.md`。
- 置信度：中；AC-SECK-08/09/10/12 已 historical，由 §4.3 的 SECK-REC-01..09（已验证）/SECK-REC-10（有引用）与 §4.1 的已验证 SECK-AC-1..9 承接；SECK-REC-10 的 release-target 审计由 human 2026-12-30 明确 waiver，未声称已验证。
- 2026-12-30 SPEC-0036 merge：AC-SECK-06/13 已 historical，由 §4.4 的 SECK-LIMIT-01..05（已验证）/SECK-LIMIT-06（有引用）承接；后者的 release-target 审计由 human 2026-12-30 明确 waiver，未声称已验证。
- 2026-12-30 SPEC-0037 merge：合入非 dev 生产支付启动门禁；本 Release 不新增 seckill-specific AC，PAYCHAN-01..05 由 SPEC-0013 §3.1 拥有（gateway/seckill 交叉引用）；seckill 资格/订单/恢复/Inventory 行为无 protocol 改动。
- 未知项按 §9 处理；不把历史偶然写成契约。

## 12. Release record — SECKILL-ORDER-RECOVERY-01-R1

| 项 | 值 |
|---|---|
| release_id | `SECKILL-ORDER-RECOVERY-01-R1` |
| approved_by | human |
| approved_at | 2026-12-29（SPEC-0033/ADR-0052）；2026-12-30 human 明确指示“跳过 release-target 审计，其余继续” |
| scope | SPEC-0033 资格/订单归属恢复协议 + ADR-0052 + SPEC-0028 §3.3/INV-AC-11 `ReleaseSeckillHold` all-mapping disposition；SPEC-0004 §3.2/§3.3/§3.4、AC-SECK-08/09/10/12 historical、§4.3 SECK-REC-01..10；Inventory §2 caller 与 §3.3/INV-AC-11；README/runbook/design 同步 |
| independent review | PRE-REVIEW R4 PASS；CODE-REVIEW R2 PASS（reviewer-seckill-code-r2，2026-12-29）；无 blocker |
| tests | full seckill `-race` pass；full inventory pass；cross-service `TestSeckillRecovery` twice + `-race` pass；real Order/Inventory contract test pass；local repo `go test -p 1 ./...` clean run pass；go vet/gofmt/governance pass |
| AC | `SECK-REC-01..09` 已验证；`SECK-REC-10` 有引用（release-target 审计被 human 明确跳过，不伪造为已验证）；旧 AC-SECK-08/09/10/12 historical |
| known_limitation | release-target read-only audit 未执行，legacy 候选未逐项 human sign-off；`uk_seckill_order_ref` 可能因历史重复被条件迁移跳过，新 disposition 全量读取并 fail closed；`CreateSeckillReservation` 不加 RELEASE_HOLD guard（accepted residual）；direct NATS/DB/DLQ payload mutation 在 trusted-operator boundary 外；Redis key expiry 晚到补偿可为 no-op；consumer DLQ 无自动 replay |
| rollback | 停新 seckill 全二进制并确认旧 Order RPC quiesce、无 `ORDERING`/`EXPIRING`/pending cancel 补偿后，先回滚 seckill，再回滚 Inventory disposition；Order/Inventory 事实不回滚，不删除审计证据 |

## 13. Release record — SECKILL-PER-USER-LIMIT-01-R1

| 项 | 值 |
|---|---|
| release_id | `SECKILL-PER-USER-LIMIT-01-R1` |
| approved_by | human |
| approved_at | 2026-12-30（human 批准 SPEC-0036/ADR-0053/高风险；同轮 Release 决策显式豁免 release-target 审计并授权本 Release 与 scoped commit，不 push） |
| scope | SPEC-0036：seckill activity 创建/更新只接受 `per_user_limit=1`；DRAFT 非 1 在任何 Inventory/Redis/状态写前拒绝；admin seckill 表单固定只读 1、legacy DRAFT 显式确认；READY/ACTIVE 历史非 1 只记录 accept、不做原地 repair；运行时每用户每活动一个资格/quantity=1 不变量回归；promotion 独立回归；runbook/CI/索引 |
| merged canonical | SPEC-0004 v1.4.0 §3.1、§4.2/§4.4、§8、§9/§10/§11/§13；旧 AC-SECK-06/13 historical，新 §4.4 SECK-LIMIT-01..06；admin UI 无独立 canonical，change record 保留在 SPEC-0036；本 Release 不修改 SPEC-0028、Order、Payment 或 promotion canonical |
| independent review | PRE-REVIEW R1 FAIL 由 R2 PASS 关闭；CODE-REVIEW PASS（reviewer-limit-code，2026-12-30），无 blocker；R1 失败报告保留为历史证据 |
| tests | unit `TestValidateFieldsPerUserLimitExactlyOne`；真实 MySQL+Redis `TestSeckillPerUserLimit` 两次 `-race`；完整 seckill 包 `-race`；Inventory seckill/compensation/ledger selector；跨服务 `TestSeckillRecovery` `-race`；完整 pricing 包与 `TestPromotionPerUserLimitRemainsAccepted`；admin-web 11 tests + typecheck；`TEST_REQUIRE_INTEGRATION=1` 缺依赖 fail-closed 检查；`gofmt`/`go vet`/`git diff --check`/governance check |
| AC | `SECK-LIMIT-01..05` 已验证；`SECK-LIMIT-06` 有引用（release-target 审计被 human 明确豁免、未执行）；旧 AC-SECK-06/13 historical |
| known_limitation | release-target 只读审计未执行（human waiver，不声称 audit pass），legacy 非 1 候选未逐项 human/operator sign-off；完整实例切换证据未由作者验证，滚动发布期间旧实例仍可能接受非 1 写入，不能把新实例 gate 写成 DB 级强制；READY/ACTIVE 存储值原地 repair 不在本 Release（`version` 是准入 token HMAC 输入、`WarmupActivity` 会重写 Redis stock），如需另开 change；直接数据库写入不是受支持 writer；非整数/超 int32 JSON 由既有 BFF binding 拒绝；无 schema/proto/event/migration |
| rollback | 回滚服务端校验/DRAFT gate 与 admin UI 固定-确认行为；旧代码恢复 `>0` 接受；不自动改写历史或回滚 schema/数据；回滚后须用运营控制保持 DRAFT 非 1 不可发布，直到重新启用；READY/ACTIVE 历史行不回滚；不 push |

## 14. Release record — PAYMENT-CHANNEL-PROD-VALIDATION-01-R1

| 项 | 值 |
|---|---|
| release_id | `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1` |
| approved_by | human |
| approved_at | 2026-12-30（SPEC-0037/ADR-0054/高风险审批；同轮 Release 决策授权 canonical merge 与 scoped commit，不 push） |
| scope | SPEC-0004 §3.3/§8/§9/§10/§11/§14：本 build 无真实 payment provider；非 `dev` seckill 启动在 `config.Load` fail-fast，worker mock-payment 路径不可达；dev mock 保留；启动身份固定为不可变入口/`Load` 参数，etcd/配置 `service` 标签不能绕过；旧的非 dev 实例需运维停止/排空；不修改 seckill 资格/订单/恢复/Inventory 协议，不新增 seckill-specific AC |
| merged canonical | SPEC-0004 v1.5.0 §3.3、§8、§9/§10/§11、§14；PAYCHAN-01..05 由 SPEC-0013 §3.1 拥有；SPEC-0021 与 SPEC-0037 为配套记录；无 schema/proto/event/migration |
| independent review | SPEC-0037 PRE-REVIEW R1 FAIL 由 R2 PASS 关闭；CODE-REVIEW R1 FAIL（documentation-only B1）由 R2 PASS 关闭；reviewer-payment-codereview，2026-12-30；R1 报告保留 |
| tests | SPEC-0037 config matrix 与 etcd `service` 标签 negative；payment/gateway/seckill 真实二进制 smoke 两次（三服务 exit 2 + provider error）；完整 seckill 包 `-race`（真实 MySQL+Redis+NATS）PASS；gateway/payment 回归与 static/governance PASS |
| AC | 无新增 seckill-specific AC；`PAYCHAN-01..05` 由 SPEC-0013 §3.1 记录为已验证；Release record/canonical merge 已经独立审查者 post-Release 确认 |
| known_limitation | 本 build 无真实 payment provider，非 dev seckill（及 payment/gateway）不可启动，production/HA 支付不可用，直到独立真实 provider change（需新批准 Spec/ADR）。启动门禁不停止旧的非 dev 实例，运维必须在发布前/随发布停止、排空并移除，旧实例移除前不能声称 mock intent 为零；`APP_ENV` 是可信部署配置，未设置/为空默认 dev，错标/误配不是生产授权；无运行时非 dev bypass/占位 channel；无数据/schema 迁移 |
| rollback | 回滚代码会恢复旧代码的非 dev mock-capable 启动，仅允许在经批准的运维控制下进行，不得借此在非 dev 重新暴露 mock 支付；须停止/排空受影响实例并记录；无数据/schema 回滚，门禁不提供旧实例运行时关闭开关；真实 provider 接入需另开 Spec/ADR 并修订/替换 ADR-0054 与门禁 |
