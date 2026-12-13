# Payment as-is discovery — 2026-12-13

## Boundary

Payment owns intent/callback/read/outbox, settlement task/MarkPaid/TCC, refund execution/correction: 14 prod files, 33 test files.
Authoritative specs: SPEC-0013 (core), SPEC-0015 (settlement), SPEC-0016 (refund executor), SPEC-0002 (admission/settlement AC), ADR-0034 (TCC replay).

## Tables (12)

`payment_intents, payment_callbacks, payment_settlement_tasks, payment_duplicate_captures, payment_refunds, payment_refund_batches, payment_refund_executions, refunds (legacy), payment_reconciliation_runs, payment_reconciliation_diffs, outbox_events, outbox_dead_letters`.

## State ownership (needs spec table)

| State | Writer | Read-only consumers |
|---|---|---|
| `payment_intents.status/captured/refunded` | Payment callback/refund executor | Order/AfterSales |
| `payment_callbacks` | Payment callback | Payment |
| `payment_settlement_tasks.state/dtm_gid` | Payment worker/Admin replay | Order/Admin |
| `payment_refunds/executions` | Payment `ExecuteRefundCase` | Order/AfterSales |
| `payment_duplicate_captures` | Payment callback | recon/BFF |
| outbox | same tx | Order/AfterSales |

## APIs

`CreateIntent/GetIntent/GetPaymentByOrder/ListOrderIntents/Callback/Refund/RefundOrder/VerifyPayment/ListRefunds/GetRefundByKey/RefundBatch/GetRefundExecutions/GetReconciliation/GetSettlementTask/ReplaySettlementTask`.

## Events

Produced: `shop.payment.succeeded/failed/refunded`, `shop.refund.executed/failed`, `shop.refund.correction_requested`.
Consumed: `shop.order.refund_requested` (legacy flag-off), `shop.refund.execute/case_updated` (orchestrator).

## Idempotency/concurrency

- channel `(channel,event_id)` dedupe; intent by `(order_no, amount_cent, channel)`.
- settlement task by payment_no; worker lease; replay CAS version; TCC gid `payment-confirm:<payment_no>:r<version+1>`.
- refund executor by refund_id/case_id; batch all-or-none; outbox same tx.

## Gaps vs current Specs

1. SPEC-0013/0015 AC mostly `有引用`; no ownership/event/idempotency tables.
2. TCC replay rules live in SPEC-0002 AC-61/ADR-0034, not SPEC-0015.
3. SPEC-0016 status/amendment drift (approved 1.0 + proposed amendment) and AC 41.
4. No consolidated outbox/error taxonomy; replay/recovery split.
5. No API field list for `SettlementTask`/replay; no matrix for duplicate capture/correction.

## Proposed changes (not applied)

- Extend SPEC-0015 §2/§5/§6 with ownership/event/idempotency and TCC replay by reference to AC-61/ADR-0034.
- Extend SPEC-0013 with callback/intent idempotency and outbox matrix.
- Keep SPEC-0016 refund executor authority; only add cross-ref/status errata.
