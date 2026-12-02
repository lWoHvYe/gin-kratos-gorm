---
id: SPEC-0004
title: seckill
status: approved           # backfill baseline；人类 2026-12-02 批准
version: 1.0.0
updated_at: 2026-12-02
owner: lead
change_id: SPEC-BACKFILL-01
approved_by: human
approved_at: 2026-12-02
domain: seckill
backfill: true
adr: [0017]
---

# SPEC-0004 — seckill（as-is module contract，backfilled）

> 人类 2026-12-02 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

## 1. 目标/非目标

**目标**：定义 seckill 模块当前必须为真的准入、资格、下单、过期、取消、对账、DLQ 行为；作为后续 change 的基线。

**非目标**：不定义 order/payment/inventory 内部实现；不改变库存权威（inventory 拥有 bucket）；不覆盖多仓秒杀；不覆盖前端限流/风控。

## 2. 边界/角色

- 活动：创建/更新/查询/发布/暂停/预热/结束。
- 准入：Redis Lua 原子扣减 + HMAC token；DB 资格持久化。
- 下单：worker 消费 `seckill.order.requested.>`，创建 order、确保 payment、失败进 DLQ。
- 过期：释放未转单资格；已转单不重复释放。
- 取消：消费 `shop.order.cancelled.v1`，只改资格状态；库存释放归 inventory consumer。
- 对账：inventory 不变量 + Redis/DB 差异告警；不自动修复。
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
- worker：order 创建成功且 payment 成功后才 ack；transient 最多 5 次（NakWithDelay）；永久失败发 DLQ + 资格 `FAILED`。
- 无 payment intent 不得置 `ORDERED`。
- `order.cancelled` 只把 `ORDERED/ORDERING` 置 `CANCELLED`；不在此 consumer 释放库存。

### 3.4 过期/对账/DLQ

- 过期扫描 `ISSUED/FAILED` 且 `expires_at <= now`；`order_no != ""` 置 `ORDERED`，不释放；否则 release+compensate+`EXPIRED`。
- 对账：inventory `total=available+held+sold`；Redis stock vs inventory available；差异只告警，不自动修。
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
| AC-SECK-09 | worker：order+payment 成功才 ack；transient 最多 5 次；永久失败 DLQ+FAILED | 契约检查 | `worker.go:44-158`；`scripts/seckill-s3.sh`；见 §9 Gap 2 | 有引用 |
| AC-SECK-10 | order.cancelled 只改 ORDERED/ORDERING -> CANCELLED，不释放库存 | 契约检查 | `consumer.go:27-40`；**无直接测试** | 未验证 |
| AC-SECK-11 | 对账：inventory 不变量 + Redis/DB 差异告警；不自动修 | 契约检查 | `reconcile.go:30-80`；**无直接测试** | 未验证 |
| AC-SECK-12 | DLQ replay：operator-only；limit 1..100；仅 FAILED 非终态；成功后删消息 | 契约检查 | `dlq.go:16-70`；**无直接测试** | 未验证 |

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
- order/payment transient：Nak 重试最多 5 次；永久失败 DLQ+FAILED。
- 过期/取消/对账：幂等；不重复释放/扣减。
- DLQ replay：operator 触发；失败不删除消息，返回 errors。

## 8. 兼容/回滚

- 活动发布/暂停/重启需保持 bucket/Redis/DB 一致；暂停不回收 held/sold。
- 回滚：停止 worker/consumer/scheduler，保留 DB 资格；Redis 可重建（当前未实现自动重建，fail-closed）。
- 多仓秒杀不在本模块；新增需新 Spec/ADR。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | `per_user_limit>1` 未实现/未验证；当前一用户一资格 | lead / 2026-12-31 |
| 2 | 过期/取消/对账/DLQ/pause 无直接单测；S1/S3 脚本需 stack | lead / 2026-12-31 |
| 3 | Redis 自动重建未实现；只 fail-closed | lead / 2026-12-31 |
| 4 | 多仓/活动结束清理 TTL 规则未定 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0017](../../docs/adr/0017-seckill-admission-queue.md)：inventory 权威、Redis mirror fail-closed、准入原子性、order 队列/DLQ、per_user_limit>1 known gap。
- 多仓秒杀/Redis 重建需新 ADR；不在本回填。

## 11. Backfill

- 来源：`internal/services/seckill/**`、`migrations/seckill/**`、`scripts/seckill-s*.sh`、`docs/ops.md`。
- 置信度：中；AC-SECK-08/10/11/12 未验证。
- 未知项按 §9 处理；不把历史偶然写成契约。
