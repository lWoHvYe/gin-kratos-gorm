# SPEC-0018 delta（draft，待契约 B）

> 只补 as-is 横切契约；0001/0002/0016 的 AC 仍是权威，不复制。拟升 1.1.0。

## 2.1 Cross-domain ownership

| 事实 | 唯一 writer | 只读消费者 |
|---|---|---|
| `orders.status` | Order（create/MarkPaid/Cancel/shipment event） | BFF/Fulfillment/AfterSales |
| `order_fulfillment_groups.status/refund_state` | Order（shipment/refund admission） | BFF/Inventory |
| `order_shipping_permits.state` | Order（AuthorizeShipment/BlockShipmentForRefund） | Fulfillment |
| `order_refund_admissions/commitments/releases` | Order（AdmitRefund/re-arm/AC-62） | Payment/AfterSales/ops |
| `refund_cases/items/allocations/ops` | Order refund case service | Payment/BFF |
| outbox | 业务同 tx writer | consumers |

## 5.1 Event matrix

| Event | Producer | Consumers | Notes |
|---|---|---|---|
| `shop.order.created.v1` | Order | AfterSales/BI | same tx outbox |
| `shop.order.paid.v1` | Order | Fulfillment/AfterSales/Payment projection | MarkPaid/TCC only |
| `shop.order.cancelled.v1` | Order | Inventory/Pricing | cancel only |
| `shop.order.allocation_frozen.v1` | Order | Inventory | allocation freeze |
| `shop.order.settled.v1` | Order | Fulfillment/AfterSales | settlement |
| `shop.order.refund_admitted.v1` | Order | Payment/AfterSales | admission |
| `shop.order.refund_requested.v1` | Order | Payment | legacy flag-off |
| `shop.refund.execute.v1` | Order | Payment | refund executor |
| `shop.refund.case_updated.v1` | Order | AfterSales/BFF | case projection |
| `shop.order.shortage.reported/resolved.v1` | Order | AfterSales/BFF | shortage |
| `shop.aftersale.created/completed.v1` | AfterSales | Order | consumed |
| `shop.shipment.created/shipped/received.v1` | Fulfillment | Order | consumed |
| `shop.payment.refunded.v1` | Payment | Order | consumed |

## 6.1 Idempotency/concurrency

| Operation | Key/guard | Recovery |
|---|---|---|
| CreateOrder | `(user_id, client_request_id)` unique + DTM barrier | repeat returns winner |
| CreateOrderInner | order_no + DTM branch | repeat no-op |
| MarkPaid/TCC | payment_no + status; dtm gid | repeat no duplicate paid/outbox |
| Cancel | status CAS PENDING_PAYMENT | repeat no-op |
| AdmitRefund | refund_id unique/CAS | repeat same decision |
| AC-62 release | release_id/refund_id unique | repeat no-op |
| refund case execute | case_id/refund_id CAS | retry/unknown |
| outbox | same tx + event id | consumer idempotent |

## 8. Known gaps

| Gap | owner/expiry |
|---|---|
| AC-27-NOWB/LIVE manual path | ops/AfterSales, 2026-12-31 |
| `refund_review` fields spec cross-ref to AC-72 | BFF/Order, 2026-12-31 |
| catch-all exception matrix for outbox/DLQ | Order, 2026-12-31 |
