# Aftersales as-is discovery — 2026-12-13

## Boundary

Aftersales owns after-sale lifecycle, items, logs, amount/line ledgers, refund breakdowns, refund/restock tasks, responsibility/freight holds, refund-case command mirror. 11 prod files, 18 tests. Order owns money execution/admission; Payment owns refund execution; Inventory owns stock.

## Tables (18)

`after_sales, after_sale_items, after_sale_logs, after_sale_amount_ledger/versions, after_sale_line_ledger, after_sale_refund_breakdowns, after_sale_refund_tasks, after_sale_restock_tasks, after_sale_refund_cases, after_sale_freight_holds, after_sale_legacy_amount_adjustments, restock_exception_authorizations, refund_ops_task_commands, outbox_events/dead_letters`.

## States

`after_sales.status`: REQUESTED → APPROVED/REJECTED; APPROVED → RETURNING/REFUNDING; RETURNING → RETURN_RECEIVED/REFUNDING; RETURN_RECEIVED/APPROVED → REFUNDING; REFUNDING → REFUNDED/FAILED; REJECTED/REFUNDED terminal. Types: refund_only / return_refund (per code).

## Ownership

| State | Writer | Read-only |
|---|---|---|
| after_sales/items/logs/ledgers | Aftersales | admin/order BFF |
| refund/restock tasks | Aftersales workers/commands | ops |
| responsibility/freight hold | Aftersales | finance/ops |
| refund admission/commitment | Order (cross-ref) | Aftersales |
| refund execution | Payment (cross-ref) | Aftersales |
| stock | Inventory | Aftersales |

## APIs/events

Create/Get/Approve/SubmitReturnTracking/ReceiveReturn/Refund/List/Stats/PreviewRefundQuote/ListLineRefunds/AuthorizeCrossWarehouseRestock/DetermineResponsibility/VerifyRestockAuthorization; RefundTask Precheck/ApplyCommand.
Produced: `shop.aftersale.created/completed`, refund task/restock events. Consumed: dispute resolved, shortage resolved, refund case results, order events.

## Findings/gaps

- No independent Spec; lifecycle/returns/restock/responsibility split across 0001/0002/0016.
- State/status transition table and task state ownership missing.
- Refund quote/line ledger rules need explicit AC.
- Responsibility/freight hold and restock authorization need boundaries.
- Unknown: exactly which refund task failure paths are replayable vs AC-61/0016.
- `effective_amount_cent` may be capped to available captured on create; as-is, not an error. Needs explicit AC.
- Self-check: full aftersales tests pass; fixed a data race in `fakePaymentService` (test-only); `-race` now passes.

## Recommendation

Create SPEC-0023 with own lifecycle/return/restock/responsibility contract; cross-ref 0001/0002/0016 for money/admission/stock; contract B.
