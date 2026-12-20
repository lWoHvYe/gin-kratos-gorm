# Order service

Owns the order aggregate: creation, cancellation, payment confirmation and the
read models for customers and admin. MySQL access is plain `database/sql` with
`github.com/go-sql-driver/mysql` (no ORM). Cross-service consistency uses DTM
sagas.

- gRPC: `:9006` (`GRPC_ADDR`)
- health/metrics: `:9106` (`HTTP_ADDR`)
- database: `mall_order`
- generated API: `api/gen/mall/v1` (`pb.OrderServiceServer`)

## Files

```text
cmd/order/main.go
internal/services/order/service.go   # gRPC handlers, saga orchestration, helpers
internal/services/order/repo.go      # database/sql queries
internal/services/order/service_test.go
migrations/order/0001_init.sql
```

## Configuration

| Env | Default | Purpose |
|---|---|---|
| `MYSQL_DSN` | `root:root@tcp(127.0.0.1:3306)/mall?...` | must point at the `mall_order` schema |
| `NATS_URL` | `nats://127.0.0.1:4222` | JetStream for the outbox relay |
| `ETCD_ENDPOINTS` | empty | optional configuration center only |
| `DTM_ADDRESS` | `127.0.0.1:36790` | DTM server used to submit sagas |
| `PRICING_ADDR` | `pricing:9005` | pricing gRPC target (`GetQuote`, `UnlockCoupon`, `ConsumeCoupon`) |
| `INVENTORY_ADDR` | `inventory:9003` | inventory gRPC target (`Release`, `Confirm`) |
| `INVENTORY_DTM_URL` | `inventory:9003/mall.v1.InventoryService` | direct DTM branch base URL (`+ /Reserve`, `/Release`) |
| `ORDER_DTM_URL` | `order:9006/mall.v1.OrderService` | direct DTM branch base URL (`+ /CreateOrderInner`, `/CancelOrderInner`) |
| `GRPC_ADDR` / `HTTP_ADDR` | `:9000` / `:9100` | set to `:9006` / `:9106` in compose |

DTM uses direct `host:port` branch URLs. The old Kratos discovery resolver and
`driver-kratos` import are gone; Kubernetes/Docker DNS resolves the target.

## Schema (`migrations/order/`)

- `orders` – money in `_cent BIGINT`, `status` as `VARCHAR`, `version` for
  optimistic concurrency, `expire_at` for the payment window,
  `UNIQUE (order_no)` and `UNIQUE (user_id, client_request_id)`.
- `order_items` – item snapshot taken from the quote (line_no/name/price/quantity/
  discount); phase 1 adds `warehouse_id`/`fulfillment_group_no`, and
  `pb.OrderItem` carries them so inventory Confirm/Cancel can address the right
  reservation. A group whose shipping permit is `REVOKED` is treated as closed
  when aggregating order/shipment status, so a refunded unshipped group does not
  keep the order stuck in `ALLOCATED`. `pb.Order.fulfillment_groups` includes each group's status so
  after-sales can validate a return against the shipped group, not only the
  aggregate order status. Split orders also return typed
  `Order.group_actions` (`group_no` + `ship|receive|apply_after_sale`) instead
  of requiring clients to parse `ship_group:G1` strings; `available_actions` is
  retained as a compatibility projection. Phase 3a supports per-warehouse reservation identity; phase 3b
  can persist multiple `fulfillment_groups` from the quote, but
  `WAREHOUSE_SPLIT_ENABLED` defaults false until split shipments/permits exist.
- `order_fulfillment_groups` – phase 1 allocation snapshot. Every existing/new
  order has one `G1`/warehouse-1 group; it is shadow state until the split
  phases in `docs/adr/0002-cross-warehouse-split-orders.md`.
- `order_status_logs` – append-only audit trail of every transition
  (`from_status`, `to_status`, `reason`, `operator`).
- `outbox_events` – transactional outbox used by the relay worker.
- `dtm_barrier.barrier` – saga barrier table (DTM also creates it lazily).
- `0010_settlement_protocol.sql` – adds `refund_state`, backfills legacy
  `REFUNDING/PARTIALLY_REFUNDED/REFUNDED` lifecycle values from
  `order_status_logs` (default `PAID`), and creates `order_shipping_permits`.
- `0011_fulfillment_groups.sql` – creates `order_fulfillment_groups`, adds
  `line_no/warehouse_id/fulfillment_group_no` to `order_items`, and backfills
  every order as one `G1`/warehouse-1 group.
- `0013_group_refund_state.sql` – adds explicit group `refund_state` and marks
  groups whose permit was already revoked as `REFUNDING`.

## Statuses and settlement

`orders.status` is the fulfilment lifecycle:
`PENDING_PAYMENT` → `PAID` → `ALLOCATED` → `SHIPPED` → `COMPLETED`, plus
`CANCELLED` and `CLOSED`. Only `PENDING_PAYMENT` orders can be paid or
cancelled; a refund in progress blocks both.

Refund state is orthogonal and never written into `status`:
`refund_state` is `NONE/PARTIAL/FULL/REFUNDING`, while
`refund_status/refunded_cent` remain the Payment projection used for display.
`refund_status` is updated by `shop.payment.refunded.v1`.

`order_shipping_permits` is the only shipping authority:

- `AuthorizeShipment(order_no, shipment_no)` requires `PAID/ALLOCATED`, a
  non-refunding/non-full refund state, and CASes the permit to `CONSUMED`.
  Repeating the same shipment is idempotent; a different shipment conflicts.
- `BlockShipmentForRefund(order_no, after_sale_no)` revokes an unused permit
  and sets `refund_state=REFUNDING`. If the permit was already `CONSUMED`,
  refund-only after shipment remains allowed and the permit stays consumed.
- Fulfillment must call `AuthorizeShipment` before `Ship`; the permit row is the
  serialization point for the refund/ship race.

`pb.Order.available_actions` is the server-owned action list for BFF/UI
(`pay`, `cancel`, `ship`, `receive`, `apply_after_sale`). `shipment_status` is
derived from the lifecycle (`CREATED/SHIPPED/RECEIVED`).

## Methods

### `CreateOrder`

1. Validates the request and trims receiver fields; a missing
   `client_request_id` is generated so `UNIQUE (user_id, client_request_id)`
   never collides on empty strings.
2. Idempotency: an existing row for `(user_id, client_request_id)` is returned
   as-is, without touching pricing or DTM.
3. `PRICING_ADDR` `GetQuote(quote_id)` supplies the lines and amounts
   (`total/discount/freight/pay`; the total falls back to the sum of lines and
   `pay = total - discount + freight` when pricing leaves them empty).
4. `order_no = id.Order()`.
5. DTM saga `gid = order-create:<order_no>`:
   - one `Reserve` action per quote line (`ReserveRequest{OrderNo, SkuId,
     WarehouseId: 1, Quantity, TtlSeconds: 900}`) with `Release` as
     compensation;
   - `CreateOrderInner` action carrying the full `CreateOrderInnerRequest`
     (order data + quote lines) with `CancelOrderInner` as compensation.
6. `Submit()` failure returns `UNAVAILABLE` (never a local-transaction
   fallback). Success re-reads the order by `order_no`; if a concurrent request
   won the idempotency key, that order is returned instead.

### `CreateOrderInner` (DTM branch)

Runs inside `dtm.Branch(ctx, db, func(tx *sql.Tx) error)`. Returns
`UNAVAILABLE` when the call has no DTM branch context. Idempotent by
`order_no`; inserts the `PENDING_PAYMENT` order, its items, the status log and
the `shop.order.created.v1` outbox event in the barrier transaction.

The idempotency key is forwarded through DTM saga branch headers
(`x-client-request-id`) because `CreateOrderInnerRequest` has no
`client_request_id` field; without the header the branch falls back to
`order_no`.

### `CancelOrder`

Owner (or `admin`) loads the order; `CANCELLED` is returned idempotently,
`PAID`/`SHIPPED`/`COMPLETED`/`CLOSED` return `FAILED_PRECONDITION`; any
`REFUNDING/FULL` refund state blocks cancellation. A
`PENDING_PAYMENT` order is cancelled in a local transaction (guarded update +
status log + `shop.order.cancelled.v1`), then inventory `Release` and pricing
`UnlockCoupon` run best-effort (failures are logged, the cancellation stands).

### `CancelOrderInner` (DTM compensation)

`dtm.Branch` transaction: missing or already cancelled orders are a no-op;
otherwise `PENDING_PAYMENT` → `CANCELLED` with status log and
`shop.order.cancelled.v1`.

### `MarkPaid`

Direct fallback used only when `PAYMENT_TCC_ENABLED=false`. The default path is
the order TCC in `tcc.go`; inventory and pricing are confirmed by their own TCC
branches. `MarkPaid` remains idempotent for rollback and old callers.

### Cancellation and fulfillment projection

`CancelOrder` commits `PENDING_PAYMENT -> CANCELLED` and writes
`shop.order.cancelled.v1` with the order lines and quote id. Inventory and
pricing consume that event to release stock and unlock the coupon; the
post-commit calls are not best-effort inline calls.

Order consumes `shop.shipment.created.v1`, `shop.shipment.shipped.v1` and
`shop.shipment.received.v1` to move `PAID -> ALLOCATED -> SHIPPED -> COMPLETED`
with a compare-and-set and status log; `delivered` is delivery evidence only.
Duplicate events are safe.

### `GetOrder`

Requires `user_id` matching the order owner unless `admin` is set.

### `ListOrders`

Filters by `user_id` (always for non-admin, optional for admin) and `status`,
paginates with `page`/`page_size` (default 20, max 100) ordered by `id DESC`,
and returns `total` plus items grouped in one extra query.

## Events

Published through the outbox relay (`outbox.Relay`, 1s tick):
`shop.order.created.v1`, `shop.order.paid.v1`, `shop.order.cancelled.v1`
(aggregate `order`, aggregate id = `order_no`).

## Notes / known gaps

- `CreateOrderInnerRequest` (proto) does not carry `client_request_id`; the
  value is transported via DTM branch headers. Adding the field to the proto
  would remove that workaround (contract change owned by the platform agent).
- Coupon ids are not duplicated in `orders`; `ConsumeCoupon`/`UnlockCoupon`
  resolve the coupon with a best-effort `GetQuote`.
- `MarkPaid` is the `PAYMENT_TCC_ENABLED=false` fallback; the default payment
  path is the DTM TCC in `tcc.go`.

## Fulfillment event projection

The order service runs durable JetStream consumers for
`shop.shipment.created.v1`, `shop.shipment.shipped.v1` and
`shop.shipment.received.v1`. They project the order state through
`PAID -> ALLOCATED -> SHIPPED -> COMPLETED` using a compare-and-set and an
append-only status log. Duplicate events are safe.

## Payment TCC

The default payment confirmation is the TCC in `tcc.go` with gid
`payment-confirm:<payment_no>`. `MarkPaid` remains only as the
`PAYMENT_TCC_ENABLED=false` rollback path.

## Phase 1.5 refund projection

`0002_refund_projection.sql` adds `refunded_cent`; `0003_refund_status.sql` adds
the orthogonal `refund_status` (`PARTIALLY_REFUNDED` / `REFUNDED`). Refund events
update the amount and refund status without overwriting the fulfilment status
(`PAID -> SHIPPED -> COMPLETED`). Shipment projection uses a compare-and-set
retry so concurrent CREATED/SHIPPED events cannot lose an update.
