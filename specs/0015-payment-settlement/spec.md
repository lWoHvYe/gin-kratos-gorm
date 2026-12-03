# Payment Settlement — task / consumer / TCC MarkPaid

> **Active draft：settlement task/consumer/TCC 仍为当前基线；refund case 执行结果由 SPEC-0016 接管。**

| 项 | 值 |
|---|---|
| status | backfilled (draft/active)；settlement/consumer/TCC 契约 B 待审 |
| owner | lead |
| version/base | v0.1 / code `5652f83`；Spec HEAD `f41e5ff` |
| scope | settlement task、MarkPaid（TCC/direct）、失败退款链、refund consumer、TCC seckill skip |
| non-goals | 不写 intent/callback 基础（0013）、Refund 基础（0014）；不拥有 Order 状态机 |

## 1. 核心链路覆盖

- 成功 callback 后 settlement task：lease claim → 非 SUCCEEDED 释放 → MarkPaid → DONE/重试/FAILED_PERMANENT。
- MarkPaid TCC：Order/Inventory/Pricing；seckill 跳过 Pricing；失败映射 → settlement task 重试。
- 非重试失败：dup（另一 payment 生效）、cancel（订单取消）、mismatch（AC-39）→ `refundNonEffective`。
- D11：库存确认超时 → Order CancelOrder → cancel 退款。
- refund consumer：payment-level cancel 命令执行；legacy 用 net；其他 observe-only；可重试/确定性拒绝。
- TCC enabled 默认；未启用 direct MarkPaid fallback。

## 2. 行为

- settlement task 由成功 callback 建/复用；worker `claim` lease 1m；intent 非 SUCCEEDED 释放；MarkPaid 失败按可重试/永久分类；attempts 上限 → FAILED_PERMANENT。
- MarkPaid 失败：`handleSettlementFailure` 仅对“另一 payment 已结算/订单 CANCELLED”退款；其他失败重试，不退款。
- D11：库存类失败且 task 创建 ≥ 等待阈值 → CancelOrder；CancelOrder 成功后再走 cancel 退款；CancelOrder 失败释放 task。
- consumer：只执行 `pay:<payment_no>:cancel` 及 legacy cancel-after-confirm；金额用事件净额；legacy 缺净额时用 Payment captured-refunded；绝不用 paid_cent；可重试 `Unavailable/Internal/RateLimited` 保留消息；确定性拒绝 ack+metric+error log；其他 observe-only。
- TCC：默认 enabled；seckill 订单跳过 Pricing；Order/Inventory/Pricing 的 prepared/confirm/cancel 各自所有。

## 3. AC

| AC | behavior | check type | check ref | status |
|---|---|---|---|---|
| AC-S1 | settlement claim/finish/lease/attempts | test | `settlement_task_integration_test.go` | — |
| AC-S2 | MarkPaid 失败重试/永久失败 | test | `t5_ac43_test.go`（MarkPaid 失败）；`settlement_task_integration_test.go` | — |
| AC-S3 | 非重试（dup/cancel/mismatch）退款链 | test | `ac39_mismatch_test.go`；`ac41_dup_test.go`；`ac47_d11_test.go` | — |
| AC-S4 | D11 CancelOrder + cancel 退款 | test | `ac47_d11_test.go` | — |
| AC-S5 | consumer payment-level cancel | test | `consumer_test.go` | — |
| AC-S6 | consumer legacy net/observe-only/retry/reject | test | `consumer_test.go` | — |
| AC-S7 | TCC seckill skip/fallback | test | 无直接行为测试（`TestTCCConfiguration` 仅配置）；未验证 | — |
| AC-S8 | TCC enabled 默认/URL/失败映射 | test | `tcc.go` 无行为测试；未验证 | — |

## 4. 所有权

| 状态/表 | 唯一写者 |
|---|---|
| `payment_settlement_tasks` | Payment（callback 创建；worker lease/finish） |
| outbox（consume/retry） | 0013 写 succeeded/failed；0014 写 refunded；0015 只消费，不写 |
| Order status / admissions | Order |
| TCC prepared/confirm/cancel | Order/Inventory/Pricing |

## 5. 异常/恢复

- worker 崩溃：lease 过期重取；MarkPaid 幂等/重试。
- 本地持久化失败：任务 release/retry；不假装 DONE。
- CancelOrder 失败：释放 task，重试；不得直接退款。
- consumer 可重试保留；确定性拒绝 ack+告警；observe-only 记录。
- TCC 失败：映射 apperr；保留 task。

## 6. 兼容/回滚

- 无新迁移；TCC env 开关向后兼容。
- 回滚停 worker/consumer；task/outbox 保留。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| S1 | TCC MarkPaid/seckill skip/fallback 无直接行为测试 | lead/2026-12-31 |
| S2 | consumer 本地持久化失败不 ack 的负例未单列 | lead/2026-12-31 |
| S3 | D11 阈值/取消失败窗口证据有限 | lead/2026-12-31 |
| S4 | `orders==nil` 测试直连 fallback；生产必注入 | lead/2026-12-31 |

## 8. ADR

- 无新 ADR：as-is 回填；TCC/DTM 既有 ADR-0007 继续有效。

## 9. 引用

- 跨模块：SPEC-0002 AC-39/41/43/45/47；Core：0013；Refund：0014。
