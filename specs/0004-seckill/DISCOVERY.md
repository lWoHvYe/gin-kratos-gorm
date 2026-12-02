# 0004 seckill — discovery（不是契约）

> 状态：discovery，未批准，不可作为 Release/AC 依据。下一步转 `spec.md`，补 AC/状态所有者/ADR。
> 模块边界：`internal/services/seckill/**` + `migrations/seckill/**`；库存 bucket 归 inventory，order/payment 归各自服务。

## 1. 边界/角色

- 活动管理：创建/更新/查询/预热/结束（`CreateActivity/UpdateActivity/GetActivity/...`）。
- 准入：Redis Lua 原子扣减 + 资格 token；DB `seckill_qualifications` 持久状态。
- 下单：worker 消费 `seckill.order.requested.>`，创建 order、确保 payment、发布 DLQ。
- 过期：定时释放未转单资格；`order_no != ""` 视为已转单，不重复释放。
- 取消：消费 `shop.order.cancelled.v1`，把 `ORDERED/ORDERING` 置 `CANCELLED`；库存释放归 inventory consumer。
- 对账：inventory `total=available+held+sold`；Redis `seckill:{id}:stock` vs inventory available；不自动修复。
- DLQ：`ReplayDLQ` 只把 `FAILED` 且未终态的资格重置为 `ISSUED` 并重发；operator-triggered。

## 2. 状态/所有权

| 状态/数据 | 所有者 | 说明 |
|---|---|---|
| 活动 `DRAFT/READY/ACTIVE/PAUSED/ENDED/SOLD_OUT` | seckill DB | `seckill_activities` |
| 资格 `ISSUED/ORDERING/ORDERED/FAILED/EXPIRED/CANCELLED` | seckill DB | `seckill_qualifications` |
| 实际库存 bucket | inventory | `seckill_stocks`/ledger；seckill 不权威 |
| Redis `meta/stock/users/tokens` | seckill mirror | 准入镜像，不是权威；可从 DB/inventory 重建？**待确认** |
| 订单/支付 | order/payment | seckill 只调用 RPC |

## 3. 已知行为（候选 AC）

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| SECK-01 | 创建活动校验 campaign/sku/price/stock/perUserLimit/时间；重复 campaign+sku 冲突 | `service_test.go:TestValidateFields`；`repo.go` | 有引用 |
| SECK-02 | 预热 key 使用 `{activity_id}` hash tag；token 确定性 HMAC | `service_test.go:TestWarmupKeysUseClusterHashTag`/`TestTokenIsDeterministicAndHashed` | 有引用 |
| SECK-03 | 未预热返回 `-1`；非 ACTIVE 返回 `-2`；已有 token 返回 `2`；库存<=0 返回 `1`；成功扣减返回 `0` | `reserve_redis_test.go:TestReserveScriptIdempotencyAndCompensation`；`reserve.go` Lua | 有引用 |
| SECK-04 | 补偿只释放同一 token 的扣减；重放不扣他人库存 | 同上 | 有引用 |
| SECK-05 | Redis 重启后准入不重复扣减/不超卖（chaos） | `chaos_redis_test.go:TestChaosAdmissionSurvivesRedisRestart` | 有引用 |
| SECK-06 | 过期：无 order_no 释放+补偿+EXPIRED；有 order_no 置 ORDERED，不重复释放 | `expiry.go`；**无直接测试** | 未验证 |
| SECK-07 | worker：order 创建成功且 payment 成功后才 ack；transient 最多 5 次；永久失败发 DLQ + FAILED | `worker.go`；`seckill-s3.sh` | 未验证（脚本） |
| SECK-08 | order.cancelled 只把 ORDERED/ORDERING 置 CANCELLED，不释放库存 | `consumer.go`；**无直接测试** | 未验证 |
| SECK-09 | 对账：inventory 不变量 + Redis/DB 差异告警；不自动修 | `reconcile.go`；**无直接测试** | 未验证 |
| SECK-10 | DLQ replay：只重放 FAILED/非终态，limit<=100，成功后删消息 | `dlq.go`；**无直接测试** | 未验证 |

> S1/S2/S3 脚本：`scripts/seckill-s1.sh`、`s2.sh`、`s3.sh`；是否可复跑/需要 stack，需在 Spec 中写 check ref 与未覆盖。

## 4. 未知/待裁决

- per-user limit 是否在准入脚本/DB 强制？代码片段未见，需确认。
- Redis 丢失/重启后的重建口径：从 DB 资格/库存重建，还是 fail-closed？chaos 只覆盖一部分。
- `PAUSED`/`SOLD_OUT` 的自动/人工迁移规则；活动结束后 key TTL/清理。
- DLQ 重放与 order 已创建/支付已成功的竞态；重放是否幂等。
- 资格 `ORDERING` 的进入/退出条件；worker 失败后的补偿/释放 owner。
- 库存 bucket 与 seckill activity 的 `stock_total`/`warehouse_id` 关系；单仓/多仓假设。

## 5. ADR 触发

- Redis mirror vs inventory authority（是否可重建、是否 fail-closed）。
- DLQ/retry/ack 语义（at-least-once、5 次、重放）。
- 活动/资格状态机（是否新增状态、谁写）。
- token/secret/防重放。

## 6. 下一步

1. 确认未知项（人类/代码 owner）。
2. 把 SECK-01..10 转成可判定 AC（补负例/并发/故障）。
3. 写 `specs/0004-seckill/spec.md`；契约 B。
