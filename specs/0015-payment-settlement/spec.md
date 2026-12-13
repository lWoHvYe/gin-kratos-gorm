# Payment Settlement — task / MarkPaid / TCC（v0.2，aligned with 0016）

> **Active draft：settlement task/MarkPaid/TCC；refund execution/correction 由 SPEC-0016 接管。**

| 项 | 值 |
|---|---|
| status | **approved 1.1（2026-12-13 human batch apply；backfill addendum；S1–S6 AC 状态仍以本表/reviewer 为准）** |
| owner | lead |
| version/base | v1.1.0 / v0.4（backfill addendum 2026-12-13） / 代码 `e5a0de0`；flag/cutover 2026-12-04；旧直退 flag on 不可达 |
| scope | `payment_settlement_tasks`、MarkPaid（TCC/direct）、D11 cancel handling（Order 建 case）、TCC seckill skip、旧 refund consumer 的退役 |
| non-goals | 不执行退款、不创建/推进 refund case（SPEC-0016）；不写 Order 状态机 |

## 1. 核心链路

1. 成功 callback 建/复用 settlement task。
2. worker lease claim → intent 非 SUCCEEDED 释放 → MarkPaid（TCC/direct）→ DONE/重试/FAILED_PERMANENT。
3. MarkPaid 永久失败/订单取消/另一 payment 生效：**不直接退款**；Payment 只保留 `payment.succeeded/failed` 事实，Order 消费后建 PAYMENT_CORRECTION case（无独立 correction signal）。
4. D11：库存确认超时 → Order CancelOrder；取消成功 → Order 自行建 cancel correction case（Order 发起，不需要 Payment signal）；Payment 不退款。
   - 实现：`REFUND_ORCHESTRATOR_ENABLED=true` 时 `refundNonEffective` 只写 `payment.correction_requested`；旧 `RunRefundConsumer` 停订阅。
5. TCC：Order/Inventory/Pricing；seckill 跳过 Pricing；失败映射保留 task。
6. 旧 refund consumer（`order.refund_requested` → Payment.Refund）**退役**；由 SPEC-0016 的 Order case 接管。

## 2. 行为

- settlement task 由成功 callback 创建/复用；worker `claim` lease 1m；intent 非 SUCCEEDED 释放；MarkPaid 失败可重试/永久；attempts 上限 → FAILED_PERMANENT。
- MarkPaid 失败分类：
  - RETRYABLE（网络/超时/5xx）→ 释放/重试 task；
  - TERMINAL（dup/cancel/mismatch）→ **不退款**，只保留/关联 `payment.succeeded` 事实，由 Order 建 PAYMENT_CORRECTION case；task 按设计 DONE/FAILED_PERMANENT；
  - 未知 → 保留 task + 告警。
- D11：库存类失败且 task 年龄 ≥ 阈值 → CancelOrder；Order 成功后自行建 cancel correction case；失败 → 释放 task 重试。
- TCC：默认 enabled；seckill 订单跳过 Pricing；Order/Inventory/Pricing prepared/confirm/cancel 各自所有。
- 旧 consumer：cutover 后不再处理 `order.refund_requested`；legacy 由 0016 LEGACY case 迁移。
- outbox：Payment 只写 `payment.succeeded/failed`；`payment.refunded` 由 0016 executor 写。

## 3. AC（状态由审查者写）

| AC | behavior | check type | check ref | status | 审查者/日期 |
|---|---|---|---|---|---|
| AC-S1 | settlement claim/finish/lease/attempts | test | `settlement_task_integration_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-S2 | MarkPaid 失败重试/永久失败 | test | `t5_ac43_test.go`；`settlement_task_integration_test.go` | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-S3 | 非重试失败不直接退款；Order 依据 payment.succeeded 建 case | test | `payment/refund_orchestrator_guard_test.go`（correction fact）；`payment/ac_s3s4_test.go` TestAC_S3DuplicateSettlementWritesCorrectionOnly（settlement dup 负例） | 有引用 | reviewer-refund-domain 2026-12-04；reviewer-s3s4 2026-12-06 |
| AC-S4 | D11 CancelOrder 后 Payment 不退款；Order 建 cancel case | test | `payment/refund_orchestrator_guard_test.go`（cancel fact）；`payment/ac_s3s4_test.go` TestAC_S4D11CancelWritesCorrectionOnly（D11 cancel 负例） | 有引用 | reviewer-refund-domain 2026-12-04；reviewer-s3s4 2026-12-06 |
| AC-S5 | TCC seckill skip/fallback/失败映射 | test | `tcc_behavior_test.go`（seckill 跳过 pricing；regular 走 pricing；mapOrderError 映射） | 有引用 | reviewer-refund-domain 2026-12-04 |
| AC-S6 | 旧 refund consumer 退役、无 Payment 直退 | arch/test | `scripts/check-refund-writers.sh`；`TestPaymentOldRefundAPIsDisabled`；`TestRunRefundConsumerFlagOnDoesNotSubscribe` | 有引用 | reviewer-refund-domain 2026-12-04 |

## 4. 所有权

| 状态/表 | 唯一写者 |
|---|---|
| `payment_settlement_tasks` | Payment（callback 创建；worker lease/finish） |
| `payment.succeeded/failed` | Payment |
| `payment.refunded` | SPEC-0016 executor（Payment） |
| Order status / admissions | Order |
| TCC prepared/confirm/cancel | Order/Inventory/Pricing |

## 5. 异常/恢复

- worker 崩溃：lease 过期重取；MarkPaid 幂等/重试。
- 本地持久化失败：release/retry；不假装 DONE。
- CancelOrder 失败：释放 task 重试；不直接退款。
- `payment.succeeded` 丢失/迟到：Order 定时 reconcile intent/task；Payment 可重发事实。
- TCC 失败：映射 apperr；保留 task。

## 6. 兼容/回滚

- 无新迁移；TCC env 向后兼容。
- 旧 consumer 退役：cutover 后停 `RunRefundConsumer`，保留代码只读；回滚需与 0016 一起回退，不能单独恢复 Payment 直退。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| S1 | TCC MarkPaid/seckill skip/fallback 无行为测试 | lead/2026-12-31 |
| S2 | dup/cancel settlement-specific 负例已由 ac_s3s4_test.go 补；worker-level mismatch、D11 取消失败/阈值窗口仍缺；旧 ac47 legacy flag-off 测试保留 | lead/2026-12-31 |
| S3 | D11 阈值/取消失败窗口证据有限 | lead/2026-12-31 |
| S4 | 旧 consumer/cutover 已实现；新 orchestrator-on 测试 ac_s3s4_test.go 即目标；旧 ac47 legacy flag-off 测试保留 | lead/2026-12-31 |

## 8. ADR

- 无新 ADR：settlement 语义沿用 ADR-0007；退款执行/correction 由 ADR-0026/SPEC-0016 决定。

## 9. 引用

- SPEC-0016（refund case/executor）；SPEC-0013（intent/callback）；SPEC-0002 AC-39/41/43/45/47/52/56。

## 10. Module contract addendum（backfill 2026-12-13）

> 仅补 payment 横切 as-is 契约；0016 仍为 `approved 1.0 + amendment proposed`，不是本 addendum 的 authority；F10/F11/F22/F31 仅 cross-ref。AC 状态由审查者写。

### 10.1 Ownership

| 事实 | 唯一 writer | 只读消费者 | authority |
|---|---|---|---|
| `payment_intents.status/captured/refunded` | Payment callback/refund executor/legacy `Refund` | Order/AfterSales | 0013 C1/C2/C4 |
| `payment_callbacks` | Payment Callback | Payment | 0013 C2 |
| `payment_settlement_tasks.state/dtm_gid` | Payment callback creates and finishes DONE after TCC success; worker claim/finish/retry; Admin replay CAS | Order/Admin | 0015 S1/S2；0002 AC-61 |
| `payment_refunds/executions` | Payment ExecuteRefundCase | Order/AfterSales | 0016 cross-ref（not authority）；P1/P3 |
| `payment_refund_batches` | legacy `RefundBatch` (flag-off) | Order/Admin | 0016 cross-ref |
| `payment_duplicate_captures` | Payment callback; `refundNonEffective`; `refund_case_updated_consumer` | recon/BFF | 0013 C4 |
| `refunds` (legacy) | legacy Refund/RefundOrder/RefundBatch (flag off) | Admin/BFF | 0013/0015 legacy |
| `outbox_events/dead_letters` | same tx | Order/AfterSales | 0013 C7 |

### 10.2 Event matrix

| Event | Producer | Consumer | same-tx/durable |
|---|---|---|---|
| `shop.payment.succeeded.v1` | Payment callback | none in repo（external/Order not subscribed） | outbox |
| `shop.payment.failed.v1` | Payment callback | none in repo | outbox |
| `shop.payment.refunded.v1` | executor + legacy flag off | Order | outbox |
| `shop.refund.executed.v1` | Payment ExecuteRefundCase | Order | outbox |
| `shop.refund.failed.v1` | Payment ExecuteRefundCase | Order | outbox |
| `shop.refund.correction_requested.v1` | Payment non-effective | Order | outbox |
| `shop.refund.execute.v1` | Order | Payment | durable |
| `shop.refund.case_updated.v1` | Order | Payment, AfterSales | durable |
| `shop.order.refund_requested.v1` (legacy) | Order | Payment legacy consumer（flag off） | durable |

### 10.3 Idempotency/concurrency

| Operation | Key/guard |
|---|---|
| CreateIntent | `(order_no, amount_cent, channel)` |
| Callback | `(channel,event_id)` unique; intent status CAS |
| Settlement worker | payment_no lease; task state CAS |
| Replay | version CAS; TCC `payment-confirm:<payment_no>:r<version+1>` |
| Refund execute | `(case_id, command_id)`; `payment_refunds` `(case_id,payment_no)` |
| Legacy refund | `(payment_no, amount_cent, reason)`/order-level idempotency |
| Outbox | same tx + event id |

### 10.4 Interface/exception

- PaymentService methods and `SettlementTask` fields as in proto; replay requires expected_version/operator/ticket/reason.
- Callback duplicate: unique event id; MarkPaid timeout: task retry/FAILED_PERMANENT/manual replay; refund execute atomic all-or-none; UNKNOWN read-only reconcile; outbox DLQ alert; flag-off legacy path drains on cutover.

### 10.5 AC（状态由审查者写）

| AC | behavior | type | check ref | status | authority |
|---|---|---|---|---|---|
| P1 | intent/callback/task/refund/outbox ownership + idempotency | test/contract | `payment/payment_idempotency_test.go`; `ac44_test.go`; `ac_c7c8_test.go`; `settlement_task_integration_test.go`; `refund_executor_test.go` `TestExecuteRefundCaseAtomic`; `scripts/check-refund-writers.sh` | — | 0013 C1/C2/C4/C7；0015 S1/S2 |
| P2 | event matrix (all subjects) | test/contract | `refund_execute_consumer_test.go`、`refund_case_updated_nats_test.go`、`refund_executor_test.go`；`payment.succeeded/failed` no consumer test | — | 0013/0015 |
| P3 | callback/replay/execute/legacy idempotency | test | `payment_idempotency_test.go`；`settlement_replay_test.go` `TestReplaySettlementTaskCAS`/`TestReplaySettlementTaskStateAndTCCGuards`/`TestSettlementWorkerUsesReplayGID`；`refund_batch_integration_test.go` `TestRefundBatchReplayIsIdempotent`；`refund_consumer_flag_test.go` `TestRunRefundConsumerFlagOnDoesNotSubscribe` | — | 0013 C2；0015 S1；0002 AC-61 |
| P4 | TCC replay pointer only | test | `settlement_replay_test.go`；`admin/settlement_replay_handlers_test.go` | — | 0002 AC-61/ADR-0034 |
