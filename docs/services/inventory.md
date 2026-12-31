# inventory service

> **Authority**: [SPEC-0028 — inventory as-is canonical](../../specs/0028-inventory/spec.md)
> is the only long-term authority for this module (approved as-is v0.2.0,
> 2026-12-20; current Release `INV-REPLAY-WAREHOUSE-01-R1`). It already merges
> the SPEC-0024 group-scope and SPEC-0031 warehouse-scoped replay deltas; its §8
> is the authoritative gap list. This page is a short orientation only.
> SPEC-0001/0002 retain historical or Order-side rules, not inventory canonical.

- Package `internal/services/inventory`; binary `cmd/inventory`
- gRPC `:9003`, health/metrics `:9103`, database `mall_inventory`
- Workers: outbox relay 1s, expiry sweep 1m, ledger metrics 1m, ledger archive 1h
- `op-replay` one-shot CLI (`-operation`, `-skus`, `-warehouses`)

## Boundaries

Inventory owns physical stock counters per `(sku_id, warehouse_id)`, the
reservation lifecycle, whole-order operation progress, seckill substock and its
order mapping, the inventory ledger/archive, restock/admin adjustment, and the
read-only allocation preview. It does not own orders, fulfillment, payment,
after-sale cases or refund admission. It never manages or validates the
`warehouses` table (no runtime query/foreign key, no warehouse admin RPC);
`warehouse_id <= 0` defaults to warehouse 1. Catalog consumes
`shop.inventory.stock.changed.v1` as a projection; Fulfillment does not release
stock. Inventory validates only event self-consistency and relies on Order for
group→warehouse ownership.

## Schema and keys

| Table | Key facts |
|---|---|
| `inventory_stocks` | Unique `(sku_id, warehouse_id)`; `0 <= reserved <= on_hand`; `available = on_hand - reserved`. `GetStock` on a missing row is `NOT_FOUND` (never fabricates zero). `AdminAdjustStock` with positive delta can create a row. |
| `stock_reservations` | Unique `reservation_no`; unique `(order_no, sku_id, warehouse_id)` after `0016` (the old `(order_no, sku_id)` key was dropped). Lifecycle `HELD/CONFIRMED/RELEASED`; restock writes separate `RESTOCKED`/`DAMAGED` placeholder rows. |
| `inventory_ledger` | Unique `(reservation_no, entry_type)`; entries `RESERVE/CONFIRM/RELEASE/RESTOCK/DAMAGED/ADJUST`; rows older than 180 days move to `inventory_ledger_archive`. |
| `inventory_operations` / `inventory_operation_items` | Scope unique `(order_no, operation_type, scope_hash)`; items PK `(operation_id, sku_id, warehouse_id)`; item states `PENDING/DONE/FAILED_PERMANENT/MISSING`. |
| `seckill_stocks` / `seckill_stock_ledger` / `seckill_order_stock` | Owned by Inventory; Seckill calls RPCs only. |
| `outbox_events` | Shared outbox written in the business tx; relayed by `outbox.Relay`. |

Migrations: `0001_init`, `0004_drop_dead_barrier`, `0005`/`0006`/`0007`/`0009`
(shared outbox retry/lease/traceparent/dead-letter archive),
`0006_seckill_stock`, `0007_seckill_order_stock`,
`0008_seckill_order_ref_unique`, `0012_inventory_ledger_archive`,
`0014_remove_smoke_seed`, `0015_inventory_operations`,
`0016_reservation_warehouse_keys`. `dtm_barrier` is not owned by Inventory.

## Core reservation behavior

- **Reserve**: requires non-empty `order_no` (≤64), `sku_id > 0`, `quantity > 0`,
  `ttl_seconds` 0→default 900s, max 86400. Idempotent by
  `(order_no, sku_id, warehouse_id)`: `HELD`/`CONFIRMED` returns the existing
  reservation; `RELEASED` is `CONFLICT` and never revived. The conditional
  `UPDATE ... on_hand - reserved >= qty` prevents oversell; a missing stock row is
  `NOT_FOUND`, insufficient is `FAILED_PRECONDITION`. Inserts the `HELD`
  reservation, `RESERVE` ledger, `shop.inventory.reserved.v1` and
  `shop.inventory.stock.changed.v1` in one tx. Concurrent same-key inserts roll
  back and return the winner.
- **Confirm**: locks `(order_no, sku_id, warehouse_id)`; non-zero request
  quantity must match; a repeated `CONFIRMED` is a no-op and `RELEASED` is
  `CONFLICT`. `HELD→CONFIRMED` deducts `on_hand`/`reserved`, writes `CONFIRM`
  ledger, `shop.inventory.confirmed.v1`, `stock.changed`, and updates seckill
  mapping where present.
- **Release**: locks the same triple; repeated `RELEASED` is a no-op;
  `CONFIRMED` is `CONFLICT` ("use the restock flow"). `HELD→RELEASED` decrements
  `reserved` and writes `RELEASE` ledger + `released.v1` + `stock.changed`.
  Seckill-mapped reservations use the seckill branch instead of double-counting
  ordinary stock.
- **Expiry**: `RunExpiry` runs every minute, selecting up to 100 expired `HELD`
  rows (`expires_at <= NOW(3)`) with `order_no, sku_id, warehouse_id, quantity`
  and releasing each at its exact original warehouse. A failure logs a warning
  and does not stop the batch (do not reintroduce the old W1-only release bug).
- **TCC / DTM**: `TccTryConfirm` and `TccQueryConfirm` are read-only.
  `TccConfirm`/`TccCancelConfirm` return `UNAVAILABLE` while items are pending and
  fail on failed items. Inside `dtm.InBranch` the whole operation is one branch
  tx; no nested tx/savepoint. After a branch commit (including barrier replay),
  the summary is re-read from MySQL so a stale `PARTIAL` is not reported as
  success.

## Whole-order operations and replay

`applyInventoryOperation` takes `type ∈ {CONFIRM, CANCEL}` and items keyed by
`(sku, warehouse)` (duplicates merged, sorted). `scope_hash = sha256` over the
canonical `sku:warehouse:qty` list; `operation_id = inv:v2:<lowercase type>:<order_no>:<scope_hash[:32]>`.
Same scope reuses progress; a conflicting scope/item set is `CONFLICT` before
any stock write. In the non-DTM path each `PENDING` item runs in its own tx with
a savepoint: success `DONE`; a missing reservation on Cancel is `MISSING` and
does not block later items; confirm misses/permanent conflicts are
`FAILED_PERMANENT`; transient errors stay `PENDING` and increment attempts.
Each item stops after 8 attempts. Terminal state is `SUCCEEDED` (all `DONE`) or
`PARTIAL` (any `FAILED_PERMANENT`/`MISSING`) and writes the terminal event once
per transition; pending work returns `UNAVAILABLE` (NAK), while terminal
`PARTIAL` is ACKed.

- Explicit replay only; there is no background recovery scanner.
  `ReplayInventoryOperation(operation_id, sku_ids)` resets selected non-DONE
  items; a selected item set containing any `DONE` item returns `CONFLICT` with
  no resets. The additive `ReplayInventoryOperationScoped(operation_id, sku_ids,
  warehouse_ids)` narrows selection by optional `sku_ids`/`warehouse_ids`
  (intersection; none given preserves the legacy selection), returns
  `NOT_FOUND` for an unmatched filter, `CONFLICT` for a selected `DONE` item,
  and returns the operation summary (`SUCCEEDED` only when truly complete).
  Admin exposes `/replay-scoped` (strict JSON); the CLI accepts `-warehouses`.
  The old RPC and its empty response are unchanged.
- `Restock` supports `SELLABLE` (adds `on_hand` and `RESTOCK` ledger) and
  `DAMAGED` (ledger only); duplicate `RET:<restockNo[:56]>`/SKU is idempotent.
  Cross-warehouse restock requires `restock_auth_no` and a successful
  `AfterSales.VerifyRestockAuthorization` call (fail-closed).
- `AdminAdjustStock` requires non-zero delta and a reason; positive delta may
  create a stock row, negative delta is guarded by `on_hand + delta >= reserved`;
  it writes the `ADJUST` ledger, `stock.changed.v1` and `adjusted.v1`.
  `ListStocks`/`ListLowStock` provide the admin reads.
- `AllocateOrder` is a read-only preview and writes no reservation/ledger.
  With `QUANTITY_SPLIT_ENABLED=false` it is the legacy single-warehouse
  allocator. When enabled (requires `WAREHOUSE_MODE=split`) it can split a SKU
  across up to two warehouses (whole order ≤3 warehouses) using the configured
  priority/available ranking and deterministic plan search; details and errors
  are in SPEC-0028 §3.5 and ADR-0048.

## Seckill substock

`AllocateSeckillStock`/`ReleaseSeckillStock` and the hold/reservation RPCs own
`seckill_stocks`, its ledger and `seckill_order_stock` mapping. Confirmed
seckill cancellation returns units to an open bucket, or restores ordinary stock
for a closed bucket; mapping releases are idempotent. The module still assumes
single-warehouse seckill (SPEC-0028 G8). `AllocateSeckillStock` and the
hold/reservation RPCs still lack direct tests (G6).

## Consumers and events

Durable consumers:

| Subject | Durable | Behavior |
|---|---|---|
| `shop.order.cancelled.v1` | `inventory-order-cancelled` | Whole-order `CANCEL` operation (missing reservations are `MISSING`, not early-exit) |
| `shop.inventory.compensation.requested.v1` | `inventory-compensation` | Same `CANCEL` operation |
| `shop.inventory.confirm.requested.v1` | `inventory-confirm` | `CONFIRM` operation; item `warehouse_id` is required |
| `shop.inventory.refund_release_requested.v1` | `inventory-refund-release` | Refund release (scopes below); MaxDeliver 20 |

Payload items must carry `warehouse_id` for cancel/compensation/confirm; a
missing `warehouse_id` is `consumer.Permanent` (never fall back to W1). Invalid
SKU/quantity items are skipped; empty orders/items are a no-op. Pending work
returns an error, terminal `PARTIAL` is ACKed.

Produced events (same-tx outbox): `shop.inventory.reserved.v1`,
`confirmed.v1`, `released.v1`, `stock.changed.v1`,
`operation.completed.v1`, `operation.failed.v1`, `operation.item_failed.v1`,
`adjusted.v1`, `refund_release_completed.v1`, plus legacy
`refund_release_requested.v1`. Reservation payload carries `reservation_no,
order_no, sku_id, warehouse_id, quantity, status, expires_at_unix,
occurred_at_unix`; `stock.changed` carries `sku_id, warehouse_id, on_hand,
reserved, available, version, changed_at`. `outbox.Append` rejects unregistered
event types.

### Refund release scopes

`shop.inventory.refund_release_requested.v1` accepts `order_reservation_full`
(legacy single-group scope; `legacy_24h` is routed to the ack path before the
group checks) and `group_reservation_full` (multi-group PRE; only the triggering
`group_no`). For non-legacy events `group_count` must be 1 and
`covered_group_nos` must be exactly `[group_no]`; `group_reservation_full` also
requires non-empty items, one warehouse, and no duplicate
`(sku_id, warehouse_id)`. All items are validated read-only before any mutation:
missing reservation, quantity mismatch, multi-warehouse items, or
covered/group/count mismatch are permanent → DLQ. `RELEASED` is a no-op; `HELD`
uses `Release`, `CONFIRMED` uses `TccCancelConfirm` with the reservation
quantity. The durable idempotency authority is Order's
`order_refund_admissions.refund_id` (not the prunable outbox). Rollout/rollback
order is in SPEC-0028 §3.4/§7: deploy the consumer accepting both scopes before
the producer; roll back the producer first.

## Configuration

| Env | Purpose |
|---|---|
| `MYSQL_DSN`, `NATS_URL`, `ETCD_ENDPOINTS`, `GRPC_ADDR`, `HTTP_ADDR`, `DTM_ADDRESS` | Standard service settings (`GRPC_ADDR=:9003`, `HTTP_ADDR=:9103`) |
| `WAREHOUSE_MODE` | `off` / `shadow` / `split` (legacy `WAREHOUSE_SPLIT_ENABLED`, `WAREHOUSE_ALLOCATION_SHADOW` still map to it) |
| `QUANTITY_SPLIT_ENABLED` | Enables the two-warehouse quantity-split allocator; requires `WAREHOUSE_MODE=split` |
| `INVENTORY_WAREHOUSE_PRIORITY` | Comma-separated positive warehouse ids in business-priority order |
| `AFTERSALES_ADDR` | AfterSales gRPC for cross-warehouse restock authorization (default `aftersales:9009`) |

`cmd/inventory/main.go` starts the outbox relay, expiry sweep, ledger metrics
and archive workers, four durable consumers, and the gRPC/health server.

## Build and test

```bash
GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp/gotmp GOSUMDB=off \
  go build ./cmd/inventory ./internal/services/inventory
GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp/gotmp GOSUMDB=off \
  go test ./internal/services/inventory/...
```

The package has unit tests and many MySQL integration tests; they skip unless
`TEST_MYSQL_DSN` is set, and the NATS consumer tests also need `TEST_NATS_URL`.
Use the repository-local cache setup from [docs/development.md](../development.md)
§1. See SPEC-0028 §4 for AC status and §8 for current coverage gaps (notably G5
allocation as-is ADR-0048, G6 direct-test gaps, G8 seckill scope, G9 single-file
waiver).
