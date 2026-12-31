# Fulfillment service

> **Authority**: [SPEC-0030 — fulfillment as-is canonical](../../specs/0030-fulfillment/spec.md)
> is the single long-term authority for this service (approved v1.0.0,
> 2026-12-20; Release `FULFILLMENT-CANONICAL-01-R1`). This page is a short map
> only; behavior, edge cases, AC and known gaps (§8) live in SPEC-0030.
> SPEC-0001 is historical; SPEC-0002 retains Order-side payment/settlement,
> shipping permits (`AuthorizeShipment`) and refund admission.

- gRPC `:9008`, health/metrics `:9108`, database `mall_fulfillment`
- Package `internal/services/fulfillment`, entrypoint `cmd/fulfillment`
- Migrations `migrations/fulfillment/` (`0001`–`0011`; there is no `0008`)

## Responsibilities and boundaries

Fulfillment owns the shipment aggregate and its items, tracking events and
exceptions, delivery evidence and receipts, auto-confirm jobs, receipt disputes
and operation cases, carriers/carrier audit, and the shipment outbox events.
It does not split orders, choose warehouses, release stock or handle money (no
`_cent` columns), and it never writes Order or AfterSales tables.

Order remains the only authority for fulfillment groups, the order lifecycle and
the shipping permit: Fulfillment calls `Order.GetOrder` to validate a
group/warehouse/items and `Order.AuthorizeShipment(order_no, shipment_no,
group_no)` before the first `CREATED→SHIPPED`. A rejected/errored permit leaves
the shipment `CREATED`. Callers supply carrier and tracking data; the service
has no carrier webhook/signature adapter and makes no outbound carrier calls.

## Core RPCs

| RPC | Current behavior |
|---|---|
| `CreateShipment` | Validates against Order; idempotent by `(order_no, fulfillment_group_no)`; emits `shipment.created`. A non-empty carrier/tracking argument may update an existing `CREATED` row only. |
| `Ship` | Requires `AuthorizeShipment`; `CREATED→SHIPPED`, emits `shipment.shipped`, schedules T+7; repeated `Ship` on `SHIPPED` is a no-op. |
| `ConfirmReceipt` | User receipt path: requires Order ownership, `SHIPPED`/`RECEIVED`, no OPEN dispute; writes USER receipt/evidence and emits `shipment.received`. |
| `Receive` | Retired: always `FAILED_PRECONDITION`; it no longer changes state. |
| `RecordTrackingEvent` | Idempotent by `(carrier_code, tracking_no, event_id)`; rank-monotonic `track_status`; DELIVERED evidence schedules T+1; exceptions open an operation case without changing `track_status`. |
| `OpenReceiptDispute` / `ResolveReceiptDispute` | Open within 24h after carrier delivery (or 15 days after a receipt); resolution is `RESOLVED_UPHELD`/`RESOLVED_REJECTED`; emits dispute events. |
| `CancelIfCreated` | Order refund-admission probe: returns `CANCELLED`/`NO_WAYBILL`/`ALREADY_SHIPPED`/`RECEIVED`/`TRANSIENT_ERROR`; only `CREATED` is cancelled under a row lock. |
| `GetShipment`, `GetShipmentByOrder`, `ListShipments`, `ListTrackingEvents` | Read paths, including receipt/dispute projections and filter/paging rules. |
| `CreateCarrier`, `UpdateCarrier`, `SetCarrierStatus`, `ListCarriers` | Carrier registry CRUD; `GetCarrier` is internal-only. |

`CreateShipment` requires the Order client (fail-closed `UNAVAILABLE`) and rejects
missing group/warehouse/SKU quantity mismatches with `FAILED_PRECONDITION`.
Carrier code validation applies only when `CARRIER_REGISTRY_ENABLED=true`;
tracking uniqueness uses the generated `tracking_key`
(`carrier_code:tracking_no`), so an empty carrier code yields no unique key. The
full validation matrix is in SPEC-0030 §3.1/§5.5.

## State machine

```text
shipments.status: CREATED --Ship--> SHIPPED --ConfirmReceipt / AUTO_T1 / AUTO_T7--> RECEIVED
                  CREATED --CancelIfCreated / CancelCreatedShipment--> CANCELLED
track_status:     CREATED -> SHIPPED -> IN_TRANSIT -> OUT_FOR_DELIVERY -> DELIVERED (rank only)
exception_state:  NONE / OPEN (an exception does not change track_status)
dispute:          OPEN -> RESOLVED_UPHELD / RESOLVED_REJECTED (not reopenable)
```

- `CANCELLED` cannot `Ship`/confirm receipt; `SHIPPED`/`RECEIVED` cannot be
  cancelled by either cancel path. `Receive` is never a transition.
- A receipt is a row in `shipment_receipts` with source `USER`, `AUTO_T1`,
  `AUTO_T7` or `DISPUTE_RESOLVED`; there is no stored PENDING receipt state.
- As-is caveat: `RESOLVED_REJECTED` writes a `DISPUTE_RESOLVED` receipt and
  emits `shipment.received` but does not change `shipments.status`/`track_status`
  (SPEC-0030 G4). See §8 there for the open auto-confirm, dispute and
  idempotency gaps.

## Cancellation paths

- **`CancelIfCreated`** (Order refund-admission RPC): row-locked result matrix
  above. It writes no outbox event and does not bump `version`; it is keyed by
  status, not `refund_id`. `exception_state != NONE` with `shipped_at` reports
  `ALREADY_SHIPPED`; without `shipped_at` it reports `TRANSIENT_ERROR`.
- **`CancelCreatedShipment`** (internal, driven by
  `shop.aftersale.refund_requested.v1`): cancels only the
  `(order_no, group_no)` `CREATED` row. It does not check
  exception/shipped_at, does not bump `version` or emit outbox, and ignores
  `afterSaleNo` (SPEC-0030 G5).
- There is no `shipment.cancelled` event; neither path writes outbox.

## Tracking, auto-confirm, carriers

- `track_status` only moves forward. Each accepted new DELIVERED event writes
  carrier delivery evidence and upserts a T+1 job; rank advances emit
  `shipment.tracked`, and each new accepted DELIVERED event emits
  `shipment.delivered`. A `DELIVERED` track is terminal for rank only; a new
  event id can still bump `version` and rewrite `delivery_source` (G16).
- Exceptions set `exception_state=OPEN` and upsert `shipment_operation_cases`;
  there is no exception-resolution RPC/worker, and tracking does not gate
  shipment status (G9).
- Auto-confirm runs only when `DELIVERY_AUTO_CONFIRM_ENABLED=true`: every 15s
  it claims due PENDING jobs (LIMIT 50). T+1 confirms 24h after delivery
  evidence (60s grace); T+7 confirms `SHIPPED` with `track_status` still
  `CREATED`/`SHIPPED` and does not forge DELIVERED/delivery source. Job leases
  and uncommitted cancel branches have known gaps; see SPEC-0030 G13/G16.
- Carrier CRUD writes `carrier_audit_logs`; carrier mutation and audit are two
  separate writes (not one transaction, G17). The service layer has no
  authorization.

## Events and consumers

Produced through `outbox.Append` in the business transaction (subject
`shop.shipment.<event>.v1`): `created`, `shipped`, `tracked`, `delivered`,
`exception`, `received`, `dispute.opened`, `dispute.resolved`. Exact producer
fields are in SPEC-0030 §5.2 and the registry minimums in
`internal/platform/events/registry.go`. `received` has no group field (G3).

| Subject | Durable / queue | MaxDeliver | Effect |
|---|---|---|---|
| `shop.order.paid.v1` | `fulfillment-order-paid` / `fulfillment-auto-shipment` | 5 | Auto-create `CREATED` shipments for allowed groups |
| `shop.order.settled.v1` | `fulfillment-order-settled` / same | 5 | Same handler; started only in `settled` mode |
| `shop.order.refund_admitted.v1` | `fulfillment-refund-admitted` | 10 | Only `PRE_SHIP_REVOKED` calls `CancelIfCreated` |
| `shop.aftersale.refund_requested.v1` | `fulfillment-aftersale-refund` | 10 | Calls `CancelCreatedShipment` |

Order consumes only `shop.shipment.created.v1`, `.shipped.v1` and `.received.v1`
(not `delivered`); AfterSales consumes only
`shop.shipment.dispute.resolved.v1` (durable `aftersales-dispute-refund`).
`tracked`, `delivered`, `exception` and `dispute.opened` have no in-repo
consumer.

## Schema / migrations

| Migration | Contents |
|---|---|
| `0001_init.sql` | `shipments` (`uk_shipments_no`, old `uk_shipments_order`), `shipment_items`, `outbox_events` |
| `0002_shipment_events.sql` | `shipment_events` (schema only; currently no writer) |
| `0003_group_shipments.sql` | Adds `fulfillment_group_no` default `G1`; replaces the order unique key with `uk_shipments_order_group(order_no, fulfillment_group_no)` |
| `0004_carrier_delivery.sql` | carrier/tracking/exception/delivery columns and `uk_shipments_tracking`; carriers, track events, evidence, receipts, jobs, disputes, operation cases, change logs, carrier audit |
| `0005`/`0006`/`0007`/`0009` | shared outbox retry, lease, traceparent and dead-letter archive additions |
| `0010_settlement_shadow_switch.sql` | `settlement_shadow_diffs`, `settlement_switch_approvals` |
| `0011_switch_expiry_check.sql` | fail-closed expiry precheck then `chk_switch_settled_expiry` |

Receipt state is derived from the `shipment_receipts` row (PK `shipment_no`).
`settlement_shadow_diffs` and `shipment_change_logs` have no current writer
(G7/G8).

## Configuration

| Env | Default | Purpose |
|---|---|---|
| `ORDER_ADDR` | `order:9006` | Order gRPC for validation/permit/user ownership |
| `CARRIER_REGISTRY_ENABLED` | `false` | Require an enabled `carriers` row for Create/Ship |
| `DELIVERY_AUTO_CONFIRM_ENABLED` | `false` | Run the T+1/T+7 auto-confirm worker |
| `FULFILLMENT_SETTLE_CONSUMER_MODE` | `paid` | `paid`/`shadow`/`settled`; legacy `FULFILLMENT_CONSUME_ORDER_SETTLED` exists |
| `SETTLE_RELEASE_APPROVAL_ID`, `SETTLE_RELEASE_RANGE` | — | Required by the settlement switch startup gate |

Standard env (`MYSQL_DSN`, `NATS_URL`, `ETCD_ENDPOINTS`, `GRPC_ADDR`, `HTTP_ADDR`)
comes from `config.Load("fulfillment")`. `shadow` passes the approval gate then
exits 4 (not implemented); `settled` requires an approval id and release range
and validates them against `settlement_switch_approvals` before any consumer
starts. Invalid/expired/mismatched approval fails startup (exit 3), never falls
back to `paid`. See SPEC-0030 §3.8/§7.

## Build and test

```bash
GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp/gotmp GOSUMDB=off \
  go build ./cmd/fulfillment ./internal/services/fulfillment
GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp/gotmp GOSUMDB=off \
  go test ./internal/services/fulfillment/... ./cmd/fulfillment ./internal/platform/config
```

Tests include pure unit tests and MySQL/NATS integration tests. The integration
tests skip unless `TEST_MYSQL_DSN` (and `TEST_NATS_URL` for consumer tests) are
set, so a plain run above is a partial signal. Use the repository-local cache
setup from [docs/development.md](../development.md) §1.

## Known gaps

Do not copy feature promises from this page. The authoritative list of current
defects, semantic questions and test gaps is
[SPEC-0030 §8](../../specs/0030-fulfillment/spec.md), including auto-confirm
lease/commit gaps (G13), receipt/event idempotency (G15), nil Order client on
`OpenReceiptDispute` (G12), received payload missing group (G3), auto-shipment
re-delivery side effects (G14), `RESOLVED_REJECTED` status (G4) and missing
`SHIPMENT_CANCELLED` error (G2).
