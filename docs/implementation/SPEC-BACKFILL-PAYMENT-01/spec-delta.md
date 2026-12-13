> **Status: applied to canonical Spec; this draft is historical. Use the Spec (SPEC-0018/0013/0015) as authority.**

# SPEC-0013/0015 delta（draft v1.1.0，待契约 B/人类批准）

> 只补 payment 横切契约；0002/0016 的 AC 仍是权威。apply 后：0013/0015 version `1.1.0`、status `approved`（需人类）。

## 1.1 Ownership

| 事实 | 唯一 writer | 只读消费者 | authority |
|---|---|---|---|
| `payment_intents.status/captured/refunded` | Payment callback/refund executor/legacy `Refund` | Order/AfterSales | 0013 C1/C2/C4；0016（cross-ref，not authority） |
| `payment_callbacks` | Payment Callback | Payment | 0013 C2 |
| `payment_settlement_tasks.state/dtm_gid` | Payment callback creates and finishes DONE after TCC success; worker claim/finish/retry; Admin replay CAS | Order/Admin | 0015 S1/S2；0002 AC-61 |
| `payment_refunds/executions` | Payment ExecuteRefundCase | Order/AfterSales | 0016（cross-ref，not authority；P1/P3） |
| `payment_refund_batches` | legacy `RefundBatch` (flag-off path) | Order/Admin | 0016/legacy |
| `payment_duplicate_captures` | Payment callback; `refundNonEffective`; `refund_case_updated_consumer` | recon/BFF | 0013 C4；0016（cross-ref） |
| `refunds` (legacy) | legacy Refund/RefundOrder/RefundBatch (flag off) | Admin/BFF | 0013/0015 legacy |
| `outbox_events/dead_letters` | same tx | Order/AfterSales | 0013 C7 |

## 2.1 Event matrix

| Event | Producer | Consumer | same-tx/durable | check/status |
|---|---|---|---|---|
| `shop.payment.succeeded.v1` | Payment callback | none in repo (external/Order not subscribed) | outbox | P2 未验证 |
| `shop.payment.failed.v1` | Payment callback | none in repo | outbox | P2 未验证 |
| `shop.payment.refunded.v1` | executor + legacy flag off | Order | outbox | P2 |
| `shop.refund.executed.v1` | Payment ExecuteRefundCase | Order | outbox | P2/P3 |
| `shop.refund.failed.v1` | Payment ExecuteRefundCase | Order | outbox | P2/P3 |
| `shop.refund.correction_requested.v1` | Payment non-effective | Order | outbox | P2 |
| `shop.refund.execute.v1` | Order | Payment | durable | P2 |
| `shop.refund.case_updated.v1` | Order | Payment, AfterSales | durable | P2 |
| `shop.order.refund_requested.v1` (legacy) | Order | Payment legacy consumer (flag off) | durable | P2/P3 |

## 3.1 Idempotency/concurrency

| Operation | Key/guard | check |
|---|---|---|
| CreateIntent | `(order_no, amount_cent, channel)` | P1/P3 |
| Callback | `(channel,event_id)` unique; intent status CAS | P1/P3 |
| Settlement worker | payment_no lease; task state CAS | P3 |
| Replay | version CAS; TCC `payment-confirm:<payment_no>:r<version+1>` | P3/P4 |
| Refund execute | `(case_id, command_id)`; `payment_refunds` `(case_id,payment_no)` | P1/P3 |
| Legacy refund | `(payment_no, amount_cent, reason)`/order-level idempotency | P3 |
| Outbox | same tx + event id | P2 |

## 4. Interface

- PaymentService: CreateIntent/GetIntent/GetPaymentByOrder/ListOrderIntents/Callback/Refund/RefundOrder/VerifyPayment/ListRefunds/GetRefundByKey/RefundBatch/GetRefundExecutions/GetReconciliation/GetSettlementTask/ReplaySettlementTask.
- `SettlementTask` fields: payment_no/order_no/state/attempts/dtm_gid/version/last_error; replay requires expected_version + operator/ticket/reason.
- Legacy `Refund`/`RefundOrder`/`RefundBatch` are flag-off fail-closed after cutover; `refunds` remains historical read-only.

## 5. Exception/recovery

- Callback duplicate: unique event id; no double capture/settlement.
- MarkPaid timeout: task retry/FAILED_PERMANENT; manual replay new gid; no auto refund.
- Refund execute atomic: all-or-none; UNKNOWN read-only reconcile; no auto retry money.
- Outbox dead letter: alert; no silent drop.
- Flag-off legacy: old refund path reachable; migration/cutover must drain.

## 6. AC（新增，状态由审查者写）

| AC | behavior | type | check ref | status | authority |
|---|---|---|---|---|---|
| P1 | intent/callback/task/refund/outbox ownership + idempotency | test/contract | `payment/payment_idempotency_test.go`; `ac44_test.go`; `ac_c7c8_test.go`; `settlement_task_integration_test.go`; `refund_executor_test.go` `TestExecuteRefundCaseAtomic`; `scripts/check-refund-writers.sh` | — | 0013 C1/C2/C4/C7；0015 S1/S2 |
| P2 | event matrix (all subjects) | test/contract | `refund_execute_consumer_test.go`、`refund_case_updated_nats_test.go`、`refund_executor_test.go`；`payment.succeeded/failed` no consumer test | — | 0013/0015 |
| P3 | callback/replay/execute/legacy idempotency | test | `payment_idempotency_test.go`；`settlement_replay_test.go` `TestReplaySettlementTaskCAS`/`TestReplaySettlementTaskStateAndTCCGuards`/`TestSettlementWorkerUsesReplayGID`；`refund_batch_integration_test.go` `TestRefundBatchReplayIsIdempotent`；`refund_consumer_flag_test.go` `TestRunRefundConsumerFlagOnDoesNotSubscribe` | — | 0013 C2；0015 S1；0002 AC-61 |
| P4 | TCC replay pointer only | test | `settlement_replay_test.go`；`admin/settlement_replay_handlers_test.go` | — | 0002 AC-61/ADR-0034 |

## 6.1 Authority note (B6)

`SPEC-0016` is currently `approved 1.0 + amendment proposed`; it is **not** an authority input for this delta. F10/F11/F22/F31 are cross-refs only. 0013/0015/0002/ADR-0034 are the authority until the 0016 amendment is approved.

## 7. Known gaps

| Gap | owner/expiry |
|---|---|
| `SPEC-0016:55` `payment_refunds` unique includes `item_id`; migration/code use `(case_id,payment_no)` | lead/Payment, 2026-12-31 |
| 0016 amendment proposed vs code implemented; planned refs missing | lead/Payment, 2026-12-31 |
| P2 producer/consumer oracle; `payment.succeeded/failed` no consumer | Payment, 2026-12-31 |
| N4 event-name drift `payment.correction_requested` vs `shop.refund.correction_requested.v1` | Payment, 2026-12-31 |
