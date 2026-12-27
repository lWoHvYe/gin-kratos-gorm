---
id: SPEC-0004
title: seckill
status: approved           # backfill baseline；人类 2026-12-02 批准
version: 1.2.0
updated_at: 2026-12-27
owner: lead
change_id: SPEC-BACKFILL-01
approved_by: human
approved_at: 2026-12-02
domain: seckill
backfill: true
adr: [0017, 0044, 0046]
partial_merged_from: SPEC-0025
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-20
release: SECKILL-S4-RECONCILE-01-R1
---

# SPEC-0004 — seckill（as-is module contract，backfilled）

> 2026-12-02 human 批准的 backfill baseline（`AC-SECK-*`）。2026-12-20 v1.1.0 合入 human 已在 `SECKILL-S4-RECONCILE-01-R1`/ADR-0044 批准的 SPEC-0025 对账行为与 SECK-AC-1..9（§4.1，**已验证**）；旧 AC-SECK-11 为 `historical`。其余 backfill AC 状态仍由审查者填写，known gaps 仍开放。

> **2026-12-20 delta merge**：已将 [SPEC-0025](../0025-seckill-reconcile-repair/spec.md)（Release `SECKILL-S4-RECONCILE-01-R1`，ADR-0044）的对账/修复行为与 SECK-AC-1..9 合入本 canonical spec 的 §3.4/§4.1。旧 report-only 的 AC-SECK-11 已标 `historical`；其余 seckill 行为仍以本 SPEC-0004 为 domain canonical。

> **2026-12-27 v1.2.0**：同步 seckill worker 的 ACK/DLQ 现行行为（修复合入 `e8870c8`）：资格置 `ORDERED` 后才 ack；零行仅同订单 `ORDERED` 幂等成功；DLQ 写失败不得直接 Term 原消息（`<MaxDeliver` NakWithDelay；`==MaxDeliver` 先重入队新 request，入队成功后才 Term 原消息）；单条 handler 15s + DLQ 5s < AckWait 30s。AC-SECK-09/12 的 check refs 指向 `worker_integration_test.go`。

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

- 创建校验 campaign_id/sku_id/price_cent/stock_total/per_user_limit/start_at/end_at；`end_at > start_at`；重复 campaign+sku 返回冲突。
- 更新只允许 `DRAFT` 且 version 匹配；否则冲突。
- 发布：`DRAFT -> READY/ACTIVE`（按 start_at），向 inventory 申请 bucket，预热 Redis；重放幂等。
- 暂停：`READY/ACTIVE -> PAUSED`，只释放未售库存；held/sold 不静默退回。
- 预热：仅 `READY/ACTIVE`；读 inventory bucket；写 meta/stock key，TTL=end+warmup。

### 3.2 准入

- 仅 `ACTIVE` 且 `start_at <= now < end_at`；否则失败。
- 每用户 10 次/分钟限流；超过返回 rate limited。
- 先查 DB 资格：同 token 已存在则幂等返回；不重复扣减。
- Redis Lua：未预热 `-1`、非 ACTIVE `-2`、同 token 已存在 `2`、库存<=0 `1`、成功 `0`；成功扣减库存并写 users/tokens。
- 成功：`holdQualification` + `saveQualification`；保存失败则释放/补偿，不留下已扣未持久化。
- 幂等键：HMAC(activity,user,secret) 的 hash；同一用户同一活动一个资格。

### 3.3 资格/下单

- 资格状态：`ISSUED -> ORDERING -> ORDERED`；失败 `FAILED`；过期 `EXPIRED`；取消 `CANCELLED`。
- worker：order 创建成功、payment 成功且资格置 `ORDERED` 后才 ack；资格转换 0 行仅同一 `order_no` 已 `ORDERED` 时幂等成功，其它冲突不得当成功；transient 最多 5 次（NakWithDelay）；永久失败发 DLQ + 资格 `FAILED`。DLQ 写失败不得直接 Term 原消息：`<MaxDeliver` NakWithDelay；`==MaxDeliver` 先重新入队一条新 request（投递计数重置），入队成功后才 Term 原消息，入队也失败则保留原消息；单条 handler 15s + DLQ 5s < AckWait 30s。
- 无 payment intent 不得置 `ORDERED`。
- `order.cancelled` 只把 `ORDERED/ORDERING` 置 `CANCELLED`；不在此 consumer 释放库存。

### 3.4 过期/对账/DLQ

- 过期扫描 `ISSUED/FAILED` 且 `expires_at <= now`；`order_no != ""` 置 `ORDERED`，不释放；否则 release+compensate+`EXPIRED`。
- 对账（2026-12-20 从 SPEC-0025 合入，现行契约）：
  - 先检查 inventory `total=available+held+sold`；不成立只报警、不修复库存。对账范围为 READY/ACTIVE 活动；读取失败/非 READY+ACTIVE/缺 bucket 只 fail-closed，不写 Redis。
  - 每轮用 MySQL 专用连接 `GET_LOCK('seckill:reconcile',0)` 选单一 leader，整轮持锁并全路径释放；释放失败或查询错误丢弃连接。默认 `SECKILL_RECONCILE_REPAIR_ENABLED=false` 只 report-only；opt-in 才可修复。
  - 先写 metric/log，再持久化 `PENDING` attempt；只有本次 attempt 持久化成功后才写 Redis。`Redis > available` 用 Lua CAS 下调到 available 并保留原 TTL；`Redis < available` 只报告、不上调；TTL 非法/并发变化均 fail-closed，不覆盖新准入。
  - key 明确缺失（`redis.Nil`）时仅 NX 重建 stock key（TTL 同 warmup）；不重建 meta/users/tokens/资格，meta 缺失时 admission 仍拒绝。尝试终态为 `SUCCEEDED/ABANDONED/FAILED`；结果更新失败保持 `PENDING`/unknown，不在同 attempt 重写 Redis，下周期新建 attempt。
  - 不写 Inventory bucket/ledger，不调用 Hold/Release/Allocate；完整机制以 ADR-0044 为准。详细 current AC 见 §4.1。
- DLQ replay：仅 operator；limit 1..100（默认 100）；只重放 `FAILED` 且非终态；重置 `ISSUED`、重发、成功后删消息；跳过 cancelled/expired/ordered。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-SECK-01 | 创建/更新校验必填/正数/时间顺序；重复 campaign+sku 冲突；更新仅 DRAFT+version | 测试 | `internal/services/seckill/service_test.go:TestValidateFields`；`repo.go:62-103` | 有引用 |
| AC-SECK-02 | 预热 key 使用 `seckill:{id}:meta/stock`，TTL=end+2h；token 确定性 HMAC | 测试 | `service_test.go:TestWarmupKeysUseClusterHashTag`/`TestTokenIsDeterministicAndHashed`；`service.go:208-246` | 有引用 |
| AC-SECK-03 | 准入 Lua：未预热/非 ACTIVE/已存在/售罄/成功分别返回 -1/-2/2/1/0；成功才扣减 | 测试 | `reserve_redis_test.go:TestReserveScriptIdempotencyAndCompensation`；`reserve.go:33-68` | 有引用 |
| AC-SECK-04 | 同 token 重放不重复扣减；补偿只释放同一 token；不扣他人库存 | 测试 | `reserve_redis_test.go:TestReserveScriptIdempotencyAndCompensation` | 有引用 |
| AC-SECK-05 | Redis 重启/丢失后未预热时 fail-closed（`-1`/Unavailable），不超卖 | 测试 | `chaos_redis_test.go:TestChaosAdmissionSurvivesRedisRestart`；`reserve.go:127-136` | 有引用 |
| AC-SECK-06 | `per_user_limit` 创建/更新必须 >0；当前准入每用户每活动只发一个资格（quantity=1） | 测试 | `service_test.go:TestValidateFields` | 有引用 |
| AC-SECK-13 | `per_user_limit>1` 的多资格/多件行为未实现、未验证 | 契约检查 | 无；见 §9 Gap 1 | 未验证 |
| AC-SECK-07 | 发布/暂停：DRAFT->READY/ACTIVE；暂停只释放未售；重放幂等 | 契约检查 | `service.go:102-178`；`scripts/seckill-s1.sh`；pause 见 §9 Gap 2 | 有引用 |
| AC-SECK-08 | 过期：无 order_no 释放+补偿+EXPIRED；有 order_no 置 ORDERED；不重复释放 | 契约检查 | `expiry.go:34-90`；**无直接测试** | 未验证 |
| AC-SECK-09 | worker：order+payment 成功且资格 ORDERED 后才 ack（0 行仅同订单 ORDERED 幂等）；transient 最多 5 次；永久失败 DLQ+FAILED；DLQ 写失败不直接 Term（<MaxDeliver NakWithDelay；==MaxDeliver 先重新入队新 request，入队成功后才 Term 原消息）；handler 15s + DLQ 5s < AckWait 30s | test | `internal/services/seckill/worker.go:60-117`；`internal/services/seckill/worker.go:119-166`；`internal/services/seckill/worker.go:185-213`；`internal/services/seckill/worker.go:251-272`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerMarkOrderedFailureRetriesInsteadOfAck`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerMarkOrderedConflictDeadLetters`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerDLQPublishFailureDoesNotTerm`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerLastDeliveryDLQFailureRequeues`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerAlreadyOrderedRedeliveryAcks`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerHandlerBoundsMessageWithDeadline`；`scripts/seckill-s3.sh` | 有引用 |
| AC-SECK-10 | order.cancelled 只改 ORDERED/ORDERING -> CANCELLED，不释放库存 | 契约检查 | `consumer.go:27-40`；**无直接测试** | 未验证 |
| AC-SECK-11 (historical) | 对账：inventory 不变量 + Redis/DB 差异告警；不自动修（旧口径，已由 §4.1 SECK-AC-1..9 替代；原文留作历史） | 契约检查 | → §4.1 SECK-AC-1..9 / SPEC-0025 | historical |
| AC-SECK-12 | DLQ replay：operator-only；limit 1..100；仅 FAILED 非终态；成功后删消息 | 契约检查 | `dlq.go:16-70`；`internal/services/seckill/worker_integration_test.go::TestSeckillWorkerDLQReplayRoundTrip` | 未验证 |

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


## 5. 状态所有权

| 状态/数据 | 唯一写入方 | 说明 |
|---|---|---|
| `seckill_activities.status` | seckill | DRAFT/READY/ACTIVE/PAUSED/ENDED/SOLD_OUT |
| `seckill_qualifications.status` | seckill | ISSUED/ORDERING/ORDERED/FAILED/EXPIRED/CANCELLED |
| 库存 bucket/ledger | inventory | seckill 只调用 Allocate/Release/GetSeckillStock |
| Redis meta/stock/users/tokens | seckill mirror | 非权威；未预热 fail-closed |
| order/payment | order/payment | seckill 只调用 RPC |

## 6. 接口/事件/错误

- gRPC：`CreateActivity/UpdateActivity/GetActivity/ListActivities/PublishActivity/PauseActivity/WarmupActivity/GetActivityStock/Reserve/GetQualification/ReplayDLQ`。
- 事件：`seckill.order.requested.>`、`seckill.order.dlq.*`、`shop.order.cancelled.v1`。
- 错误：Invalid/Conflict/Failed/Unavailable/RateLimited/NotFound；具体 code 见 `apperr`。
- 外部依赖：inventory（bucket）、order（CreateSeckillOrder）、payment（ensure intent）、Redis、NATS JetStream。

## 7. 异常/恢复

- Redis 不可用/未预热：fail-closed，不扣减；恢复后需 warmup。
- DB save 失败：释放 Redis 扣减并补偿；不留悬空资格。
- order/payment/资格转换 transient：NakWithDelay 重试最多 5 次；永久失败 DLQ+FAILED。DLQ 写失败不得直接 Term 原消息：低于 MaxDeliver 用 NakWithDelay；到 MaxDeliver 先重新入队新 request，入队成功后才 Term 原消息；入队失败则保留原消息。单条处理（含 DLQ 写）预算 < AckWait。
- 过期/取消/对账：幂等；不重复释放/扣减。
- DLQ replay：operator 触发；失败不删除消息，返回 errors。

## 8. 兼容/回滚

- 活动发布/暂停/重启需保持 bucket/Redis/DB 一致；暂停不回收 held/sold。
- 回滚：停止 worker/consumer/scheduler，保留 DB 资格；仅 SPEC-0025 的 missing stock-key NX 重建已实现，完整 Redis 重建未实现（fail-closed）。
- 多仓秒杀不在本模块；新增需新 Spec/ADR。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | `per_user_limit>1` 未实现/未验证；当前一用户一资格 | lead / 2026-12-31 |
| 2 | 过期/取消/pause 无直接单测；S1/S3 脚本需 stack（DLQ replay 已有 worker_integration_test.go 覆盖；对账已由 SPEC-0025/§4.1 的集成测试覆盖） | lead / 2026-12-31 |
| 3 | 完整 Redis 自动重建未实现（仅 SPEC-0025 的 missing stock-key NX 重建已实现）；其余 fail-closed | lead / 2026-12-31 |
| 4 | 多仓/活动结束清理 TTL 规则未定 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0017](../../docs/adr/0017-seckill-admission-queue.md)：inventory 权威、Redis mirror fail-closed、准入原子性、order 队列/DLQ、per_user_limit>1 known gap。
- 多仓秒杀/完整 Redis 重建需新 ADR；不在本回填。
- [ADR-0044](../../docs/adr/0044-seckill-reconcile-repair.md)（自动对账/锁/CAS/audit 机制）与 [ADR-0046](../../docs/adr/0046-spec-authority-delta-merge.md)（本 canonical 的 partial merge 规则）。

## 11. Backfill

- 来源：`internal/services/seckill/**`、`migrations/seckill/**`、`scripts/seckill-s*.sh`、`docs/ops.md`。
- 置信度：中；AC-SECK-08/10/12 未验证；AC-SECK-11 已 historical，由 §4.1 的已验证 SECK-AC-1..9 替代。
- 未知项按 §9 处理；不把历史偶然写成契约。
