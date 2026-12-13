# Order as-is discovery — 2026-12-13

## Boundary

Order owns the order aggregate/lifecycle and its projections: 50 prod files, 90 test files.
Authoritative specs: SPEC-0018 (saga/expiry/action), SPEC-0001 (fulfillment), SPEC-0002 (admission/settlement), SPEC-0016 (refund case). This audit does not duplicate their AC.

## Tables (34)

`orders, order_items, order_fulfillment_groups, order_allocation_snapshots, order_allocation_decisions, order_status_logs, order_shipping_permits, order_shortage_cases, order_refund_admissions, order_refund_commitments, order_refund_commitment_lines, order_refund_sequences, refund_cases, refund_items, refund_allocations, refund_applications, refund_batches, refund_commitment_releases, refund_release_receipts, refund_ops_*, refund_review_*, legacy_payment_resolution, legacy_refund_allocations, pricing_confirmation_tasks, order_reconciliation_*, outbox_events, outbox_dead_letters, dtm_barrier`.

## State ownership (needs spec table)

| State | Writer | Read-only consumers |
|---|---|---|
| `orders.status` | Order (create/MarkPaid/Cancel/shipment events) | BFF/Fulfillment/AfterSales |
| group status/refund_state | Order (shipment/refund admission) | BFF/Inventory |
| `order_shipping_permits.state` | Order `AuthorizeShipment`/`BlockShipmentForRefund` | Fulfillment |
| `order_refund_admissions` | Order `AdmitRefund`/re-arm | Payment/AfterSales/ops |
| commitments/releases | Order refund admission/AC-62 | Payment/ops |
| refund case/ops | Order refund case service | Payment/BFF |
| outbox | each writer in same tx | consumers |

## APIs

`CreateOrder`, `CreateSeckillOrder`, `CreateOrderInner`, `CancelOrder`, `CancelOrderInner`, `MarkPaid`, `SettleZero`, `GetOrder/ListOrders/GetOrderStats`, TCC MarkPaid Try/Confirm/Cancel/Query, `AuthorizeShipment`, `BlockShipmentForRefund`, `AdmitRefund`, legacy resolution, shortage, `GetReconciliation`.

## Events

Produced: `shop.order.created/paid/cancelled/allocated/shipped/completed`, `allocation_frozen`, `settled`, `refund_admitted`, `refund_requested`, `refund_projected`, `shortage.reported/resolved`, `shop.refund.execute/case_updated`, `shop.inventory.confirm/compensation.requested`, `shop.shipment.*`.
Consumed: aftersale/shipment/payment/refund/release events.

## Idempotency/concurrency

- `(user_id, client_request_id)` unique; DTM branch by `order_no`/barrier.
- `MarkPaid` by payment_no/status; TCC by dtm gid + payment.
- `AdmitRefund` by refund_id; group/refund case locks; commit/release CAS.
- outbox same tx; consumer idempotency by event id/release id.

## Gaps vs current Specs

1. No single ownership table for permits/admissions/commitments/refund cases/outbox.
2. No produced/consumed event matrix.
3. No idempotency matrix across create/MarkPaid/TCC/admission/refund/release.
4. SPEC-0018 AC covers 3 slices only; excludes fulfillment/admission/refund (by design) and no cross-ref map.
5. New `GetOrder` review marker fields are in SPEC-0002, not in 0018 interface; needs cross-ref.
6. Exception/recovery only saga/expiry; admission/refund/TCC/outbox recovery not consolidated.

## Proposed changes (not applied)

- Extend SPEC-0018 §2/§5/§6 with ownership/event/idempotency matrices and cross-refs.
- Add ACs only for uncovered cross-cutting behavior; keep 0001/0002/0016 AC authority.
- Add interface fields for `refund_review_required/ticket` by reference to AC-72.
