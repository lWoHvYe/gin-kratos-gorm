# Payment Settlement — task / MarkPaid / TCC（v0.2，aligned with 0016）

> **Active draft：settlement task/MarkPaid/TCC；refund execution/correction 由 SPEC-0016 接管。**

| 项 | 值 |
|---|---|
| status | backfilled (draft/active)；settlement 契约 B 待审 |
| owner | lead |
| version/base | v0.2 / code `5652f83`；设计对齐 `SPEC-0016` |
| scope | `payment_settlement_tasks`、MarkPaid（TCC/direct）、D11 cancel signal、TCC seckill skip、旧 refund consumer 的退役 |
| non-goals | 不执行退款、不创建/推进 refund case（SPEC-0016）；不写 Order 状态机 |

## 1. 核心链路

1. 成功 callback 建/复用 settlement task。
2. worker lease claim → intent 非 SUCCEEDED 释放 → MarkPaid（TCC/direct）→ DONE/重试/FAILED_PERMANENT。
3. MarkPaid 永久失败/订单取消/另一 payment 生效：**不直接退款**；发出 correction signal（Order 消费后建 PAYMENT_CORRECTION case）。
4. D11：库存确认超时 → Order CancelOrder；取消成功 → Order 建 cancel correction case；Payment 不退款。
5. TCC：Order/Inventory/Pricing；seckill 跳过 Pricing；失败映射保留 task。
6. 旧 refund consumer（`order.refund_requested` → Payment.Refund）**退役**；由 SPEC-0016 的 Order case 接管。

## 2. 行为

- settlement task 由成功 callback 创建/复用；worker `claim` lease 1m；intent 非 SUCCEEDED 释放；MarkPaid 失败可重试/永久；attempts 上限 → FAILED_PERMANENT。
- MarkPaid 失败分类：
  - RETRYABLE（网络/超时/5xx）→ 释放/重试 task；
  - TERMINAL（dup/cancel/mismatch）→ 写 correction signal（Payment 自己**不退款**），task DONE/FAILED_PERMANENT 按设计；
  - 未知 → 保留 task + 告警。
- D11：库存类失败且 task 年龄 ≥ 阈值 → CancelOrder；成功 → 发 cancel correction signal；失败 → 释放 task 重试。
- TCC：默认 enabled；seckill 订单跳过 Pricing；Order/Inventory/Pricing prepared/confirm/cancel 各自所有。
- 旧 consumer：cutover 后不再处理 `order.refund_requested`；legacy 由 0016 LEGACY case 迁移。
- outbox：Payment 只写 `payment.succeeded/failed` 和 correction signal；`payment.refunded` 由 0016 executor 写。

## 3. AC（状态由审查者写）

| AC | behavior | check type | check ref |
|---|---|---|---|
| AC-S1 | settlement claim/finish/lease/attempts | test | `settlement_task_integration_test.go` |
| AC-S2 | MarkPaid 失败重试/永久失败 | test | `t5_ac43_test.go`；`settlement_task_integration_test.go` |
| AC-S3 | 非重试失败只发 correction signal、不直接退款 | test | 新 `settlement_correction_signal_test.go`（代码改造后） |
| AC-S4 | D11 CancelOrder + cancel signal/不直接退款 | test | `ac47_d11_test.go` + 新 signal 断言 |
| AC-S5 | TCC seckill skip/fallback/失败映射 | test | `tcc.go` 无行为测试（未验证） |
| AC-S6 | 旧 refund consumer 退役、无 Payment 直退 | arch/test | `scripts/check-refund-writers.sh` + 新退役测试 |

## 4. 所有权

| 状态/表 | 唯一写者 |
|---|---|
| `payment_settlement_tasks` | Payment（callback 创建；worker lease/finish） |
| `payment.succeeded/failed` / correction signal | Payment |
| `payment.refunded` | SPEC-0016 executor（Payment） |
| Order status / admissions | Order |
| TCC prepared/confirm/cancel | Order/Inventory/Pricing |

## 5. 异常/恢复

- worker 崩溃：lease 过期重取；MarkPaid 幂等/重试。
- 本地持久化失败：release/retry；不假装 DONE。
- CancelOrder 失败：释放 task 重试；不直接退款。
- correction signal 丢失：Order 定时 reconcile `payment.succeeded`/task；Payment 可重发。
- TCC 失败：映射 apperr；保留 task。

## 6. 兼容/回滚

- 无新迁移；TCC env 向后兼容。
- 旧 consumer 退役：cutover 后停 `RunRefundConsumer`，保留代码只读；回滚需与 0016 一起回退，不能单独恢复 Payment 直退。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| S1 | TCC MarkPaid/seckill skip/fallback 无行为测试 | lead/2026-12-31 |
| S2 | correction signal 契约/丢失恢复未实现 | lead/2026-12-31 |
| S3 | D11 阈值/取消失败窗口证据有限 | lead/2026-12-31 |
| S4 | 旧 consumer 退役与 0016 cutover 需同一窗口 | lead/2026-12-31 |

## 8. ADR

- 无新 ADR：settlement 语义沿用 ADR-0007；退款执行/correction 由 ADR-0026/SPEC-0016 决定。

## 9. 引用

- SPEC-0016（refund case/executor）；SPEC-0013（intent/callback）；SPEC-0002 AC-39/41/43/45/47/52/56。
