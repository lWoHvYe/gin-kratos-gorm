# Aftersales — as-is module contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.0.0（backfill；human 2026-12-13；AC 保守）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.0.0 / `d0b1e3c` |
| scope | after-sale lifecycle/items/logs, refund quote/line ledgers, return/restock, responsibility/freight hold, refund/restock tasks |
| non-goals | money execution/admission (0002/0016), stock (inventory), order lifecycle |
| ADR | ADR-0001 trust; 0002/0016 cross-refs |

## 1. Boundary

Aftersales owns the after-sale business case and its return/restock/responsibility projections. Order owns admission/commitment; Payment owns refund execution; Inventory owns stock. Aftersales commands them but does not duplicate their facts.

## 2. Lifecycle

`REQUESTED → APPROVED/REJECTED`; `APPROVED → RETURNING/REFUNDING`; `RETURNING → RETURN_RECEIVED/REFUNDING`; `RETURN_RECEIVED/APPROVED → REFUNDING`; `REFUNDING → REFUNDED`; `REJECTED/REFUNDED` terminal.
Types: refund-only and return/refund. Transitions run under `SELECT ... FOR UPDATE`; `version` increments for audit/fencing, not an optimistic predicate. No silent status overwrite; refund-case results require `REFUNDING` + a PENDING breakdown.

`amount_cent` is the requested amount. For goods/lines, `effective_amount_cent` may be **capped to the order ledger available**; an amount-only request above remaining captured is rejected `INVALID_ARGUMENT`.

## 3. Ownership

| Fact | Writer | Read-only |
|---|---|---|
| after_sales/items/logs | Aftersales | BFF/admin |
| amount/line ledger/refund breakdown | Aftersales | ops/BI |
| refund/restock tasks | Aftersales worker/ops command | ops |
| responsibility/freight hold | Aftersales | finance/ops |
| admission/commitment | Order (0002) | Aftersales |
| refund execution | Payment (0016) | Aftersales |

## 4. APIs/errors

Create/Get/Approve/SubmitReturnTracking/ReceiveReturn/Refund/List/Stats/PreviewRefundQuote/ListLineRefunds/AuthorizeCrossWarehouseRestock/DetermineResponsibility/VerifyRestockAuthorization; RefundTask precheck/apply.
Errors: invalid status, amount/line mismatch, unauthorized restock, task conflict, refund not allowed, missing/wrong pending refund case.

## 5. Events

Produced `shop.aftersale.created/completed`, refund/restock task events; consumed dispute/shortage/order/refund-case events. Same-tx outbox; consumers idempotent.

### 5.1 Shipment dispute consumer（2026-12-20 补记）

AfterSales consumes `shop.shipment.dispute.resolved.v1` (durable/queue
`aftersales-dispute-refund`, MaxDeliver 10; `internal/services/aftersales/dispute_consumer.go`).
The producer is Fulfillment ([SPEC-0030 §3.5/§5.2](../0030-fulfillment/spec.md));
Order lifecycle and its event matrix are [SPEC-0018 §12.2](../0018-order-lifecycle/spec.md).
Only `RESOLVED_UPHELD` creates a refund-only after-sale in review, idempotently
via `client_request_id` (`DISPUTE:<dispute_id>`, shipment fallback);
`RESOLVED_REJECTED` is a no-op. AfterSales does not write shipment/receipt facts
or decide refund admission/execution.

## 6. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| S1 | lifecycle transitions/CAS/terminal states | `service_test.go` partial | 未验证 |
| S2 | amount/line ledger/refund quote; goods cap vs amount-only rejection; remainder release | `TestAC12RefundCappedByCapturedRemaining`/`TestAfterSaleAmountLedgerUsesCaptured`/`TestResponsibilityChangeReleasesRefundRemainder` | 有引用 |
| S3 | return/restock worker/task states; last-task/stale-owner serialization | `TestRestockCompletionLastTwoTasksSerialized`/`TestRestockCompletionStaleOwnerIgnored` | 有引用 |
| S4 | responsibility/freight hold; CUSTOMER change releases freight reservation | `TestResponsibilityChangeReleasesRefundRemainder`；responsibility tests partial | 有引用 |
| S5 | refund case/task command; terminal safety/release | `TestApplyRefundCaseResult*`/refund ops tests | 有引用 |
| S6 | cross-ref admission/execution/stock boundaries | 0002/0016/inventory | 有引用 |

## 7. Known gaps

| Gap | owner/expiry |
|---|---|
| Independent Spec first pass; no full state/task table | Aftersales, 2026-12-31 |
| Line ledger/quote rules need exact AC | Aftersales, 2026-12-31 |
| Restock/responsibility edge cases | Aftersales/ops, 2026-12-31 |
| MySQL/worker E2E gaps | Aftersales, 2026-12-31 |
| REPLAY supported only with REFUND_ORCHESTRATOR_ENABLED=false | Aftersales/ops, 2026-12-31 |
