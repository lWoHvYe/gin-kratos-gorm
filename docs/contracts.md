# Implementation contracts

## Generated API

`api/` is an **independent Go module** (`github.com/lWoHvYe/gin-kratos-gorm/api/v2`,
split in P-1 of the AI 2A pilot, 2027-01-01; v2 released after the D4 AIService
cutout, 2027-01-01; governance pointer: mall-governance repo
`pilots/ai-2a/ai-2a-pilot-plan.md`). The main module consumes it via `require`
(published tag `v2.0.0`, no local replace); external consumers (mall-ai) lock
published tags instead — see mall-governance
`governance/ownership-matrix.md` (C-C). Release tags: `api/v1.0.0` (first formal
version, pre-D4 content with old AIService) and `api/v2.0.0` (current major:
`mall.v1.AIService` removed; C-A lives in mall-ai `contracts/ai v1.0.0`).

C-B consumer binding (SPEC-0042): feature branches may bind the BINDING-frozen
draft pseudo-version of `github.com/lWoHvYe/mall-ai/contracts/ai`; merging to
main requires a formal semver tag (`v1.1.0`, T023/T031). Enforced by
`scripts/check-contracts-ai.sh` (dev mode + `--require-tag` main gate; wired
into `make verify` as `contracts-ai-check`).

All services use the single generated package:

```go
import pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
```

Generated code is committed under `api/gen`; regenerate and commit it whenever
the proto changes:

```bash
protoc --proto_path=api/proto --proto_path=third_party \
  --go_out=api/gen --go_opt=paths=source_relative \
  --go-grpc_out=api/gen --go-grpc_opt=paths=source_relative \
  api/proto/mall/v1/mall.proto
```

## Service layout

```text
cmd/<service>/main.go
internal/services/<service>/
  service.go     # gRPC implementation
  repo.go        # database/sql queries
  worker.go      # optional outbox / scheduled jobs
migrations/<service>/0001_init.sql
```

Each service must:

- open MySQL using `db.Open(cfg.MySQLDSN)`;
- create gRPC server using `grpcx.NewServer(logger)`;
- register its generated service;
- use `runtime.HealthServer(cfg, database, logger)` for internal health/metrics;
- use `runtime.NewApp(cfg, logger, grpcServer, healthServer)` and `app.Run()`;
- use `config.Load("<service>")`;
- use `log.New(cfg.Service, cfg.Env)`;
- use `apperr` for domain errors;
- use NATS/outbox for domain events.

Reference implementation: `internal/services/identity` and `cmd/identity`.

## Ports and env

| Service | gRPC | HTTP/health | DB |
|---|---|---|---|
| identity | 9001 | 9101 | mall_identity |
| catalog | 9002 | 9102 | mall_catalog |
| inventory | 9003 | 9103 | mall_inventory |
| cart | 9004 | 9104 | mall_cart |
| pricing | 9005 | 9105 | mall_pricing |
| order | 9006 | 9106 | mall_order |
| payment | 9007 | 9107 | mall_payment |
| fulfillment | 9008 | 9108 | mall_fulfillment |
| aftersales | 9009 | 9109 | mall_aftersales |
| seckill | 9010 | 9110 | mall_seckill |
| ai | 9011 | 9111 | - (stateless; Redis sessions) |
| gateway | - | 8080 | - |
| admin | - | 8081 | mall_admin |

Common env: `MYSQL_DSN`, `REDIS_ADDR`, `NATS_URL`, `ETCD_ENDPOINTS` (optional
configuration center only), `DTM_ADDRESS`, `JWT_SECRET`, `GRPC_ADDR`, `HTTP_ADDR`.
Service-to-service addresses are direct Kubernetes/Docker DNS names.
Payment/after-sales: `PAYMENT_TCC_ENABLED`, `ORDER_TCC_URL`, `INVENTORY_TCC_URL`, `PRICING_TCC_URL`, `INVENTORY_ADDR`, `PRICING_ADDR`, `PAYMENT_ADDR`.
AI: `AI_ENABLED`, `AI_PROVIDER` (`mock`/`deepseek`), `DEEPSEEK_API_KEY`,
`DEEPSEEK_BASE_URL`, `AI_MODEL`, `AI_MAX_TOKENS`, `AI_TIMEOUT`, `AI_RATE_LIMIT`,
`AI_RATE_WINDOW`, `AI_RAG_ENABLED`, `EMBEDDING_PROVIDER` (`hash`/`openai`),
`EMBEDDING_BASE_URL`, `EMBEDDING_MODEL`, `EMBEDDING_DIM`, `EMBEDDING_API_KEY`,
`AI_DAILY_TOKEN_BUDGET`, `AI_GLOBAL_DAILY_TOKEN_BUDGET`, `AI_CIRCUIT_FAILURES`,
`AI_CIRCUIT_COOLDOWN`, `AI_PRICE_PROMPT_CENTS_PER_1K`,
`AI_PRICE_COMPLETION_CENTS_PER_1K`, `CATALOG_ADDR`, `ORDER_ADDR`,
`AFTERSALES_ADDR`.
See [ai-design.md](ai-design.md).

## Database conventions

- MySQL 8.4. Transactional core uses `database/sql` +
  `go-sql-driver/mysql`; catalog read queries use GORM (`docs/architecture.md`).
- All money columns end with `_cent BIGINT`.
- All status columns are VARCHAR strings.
- Every table has `created_at/updated_at`; mutable aggregates have `version BIGINT`.
- Every service DB has `outbox_events`:
  ```sql
  CREATE TABLE IF NOT EXISTS outbox_events (
    id BIGINT NOT NULL AUTO_INCREMENT,
    event_id VARCHAR(64) NOT NULL,
    topic VARCHAR(128) NOT NULL,
    aggregate_type VARCHAR(64) NOT NULL,
    aggregate_id VARCHAR(64) NOT NULL,
    event_type VARCHAR(64) NOT NULL,
    payload JSON NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    last_error VARCHAR(1024) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    published_at DATETIME(3) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_outbox_event_id (event_id),
    KEY idx_outbox_pending (published_at, id)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
  ```
- DTM branch services also need `dtm_barrier`; DTM creates it automatically, but include it in migration when possible.

## DTM branch rules

- Saga branch handlers must call `dtm.Branch(ctx, db, func(tx *sql.Tx) error { ... })`.
- Business writes and `outbox.Append(ctx, tx, ...)` must use the same `*sql.Tx`.
- A Saga branch invoked outside a DTM context must return `UNAVAILABLE`; do not open a separate transaction.
- Direct admin calls use the service-local transaction helper. TCC
  Confirm/Cancel use the DTM barrier when branch metadata is present and the
  service-local helper otherwise; both paths must be idempotent.
- Branch IDs must be deterministic from `order_no` / `reservation_no`.
- Use `gid = order-create:<order_no>`, `payment-confirm:<payment_no>`. `order-cancel` is not a DTM GID: order cancellation is local + `shop.order.cancelled.v1` outbox compensation.
- Payment-confirm TCC branch methods live in `order/tcc.go`, `inventory/tcc.go`
  and `pricing/tcc.go`; URLs are configurable with `ORDER_TCC_URL`,
  `INVENTORY_TCC_URL`, `PRICING_TCC_URL`.

## Events

Publish through NATS JetStream subjects `shop.<domain>.<event>.v1`.
Use `outbox.Append` inside the state-change transaction. The service worker runs
`outbox.Relay(ctx, db, mqClient, logger, time.Second)`.

Events for Phase 1:

- `shop.order.created.v1`
- `shop.order.paid.v1`
- `shop.order.allocated.v1`
- `shop.order.shipped.v1`
- `shop.order.completed.v1`
- `shop.order.cancelled.v1`
- `shop.order.refund_requested.v1`
- `shop.inventory.reserved.v1`
- `shop.inventory.confirmed.v1`
- `shop.inventory.released.v1`
- `shop.inventory.operation.completed.v1`
- `shop.inventory.operation.failed.v1`
- `shop.inventory.operation.item_failed.v1`
- `shop.payment.succeeded.v1`
- `shop.payment.refunded.v1`
- `shop.shipment.created.v1`
- `shop.shipment.shipped.v1`
- `shop.shipment.tracked.v1`
- `shop.shipment.delivered.v1`
- `shop.shipment.exception.v1`
- `shop.shipment.received.v1`
- `shop.shipment.dispute.opened.v1`
- `shop.shipment.dispute.resolved.v1`
- `shop.aftersale.returning.v1`
- `shop.aftersale.received.v1`
- `shop.aftersale.restock_pending.v1`
- `shop.aftersale.restocked.v1`
- `shop.aftersale.restock_failed.v1`
- `shop.aftersale.refund_requested.v1`
- `shop.aftersale.completed.v1`

Consumers:

- inventory/pricing consume `shop.order.cancelled.v1` for durable compensation.
- order consumes only `shop.shipment.created.v1`, `shop.shipment.shipped.v1`
  and `shop.shipment.received.v1` to project `ALLOCATED` / `SHIPPED` /
  `COMPLETED`; `delivered` is delivery evidence, not receipt.
- after-sales consumes `shop.shipment.dispute.resolved.v1` (durable
  `aftersales-dispute-refund`); only `RESOLVED_UPHELD` creates a refund-only
  after-sale.
- payment consumes `shop.order.refund_requested.v1`.
- fulfillment consumes `shop.order.paid.v1` / `shop.order.settled.v1` to
  auto-create `CREATED` shipments, `shop.order.refund_admitted.v1` to probe
  `CancelIfCreated`, and `shop.aftersale.refund_requested.v1` (payload
  `order_no`, `group_no`) to move a `CREATED` parcel to `CANCELLED`.
- no in-repo consumer binds `shop.shipment.tracked.v1`,
  `shop.shipment.delivered.v1`, `shop.shipment.exception.v1` or
  `shop.shipment.dispute.opened.v1`.
- Split orders expose typed `Order.group_actions` (group_no + action) in
  addition to the legacy `available_actions` strings.
- `OrderFulfillmentGroup.refund_state` is projected from a blocked permit and
  `shop.aftersale.completed.v1` (which carries `group_no`).
- Every current core outbox event type is registered in
  `internal/platform/events`; `outbox.Append` validates payloads and rejects
  unregistered event types. Add a schema for every new event and keep optional
  fields `omitempty` (see ADR 0004).
- Core refund/fulfillment event payloads are typed in `internal/platform/events`:
  refund-requested, after-sale-completed and payment-refunded. Legacy events
  remain map payloads until their consumers are migrated.

### ADR 0005 Amendment 1 events

Current fulfillment shipment payloads are defined by
[SPEC-0030 §5.2](../specs/0030-fulfillment/spec.md) and
`internal/platform/events/registry.go`; `outbox.Append` validates the registry
minimum. ADR-0005 §18.8 records older field names (`track_status`,
`occurred_at_unix`, `confirmed_at_unix`, `dispute_id`) and is history for these
events:

| Topic | Registry minimum | Current producer payload also carries |
|---|---|---|
| `shop.shipment.created.v1` | `shipment_no`, `order_no`, `status` | `fulfillment_group_no`, `warehouse_id`, `carrier`, `carrier_code?`, `tracking_no`, `items[]` |
| `shop.shipment.shipped.v1` | `shipment_no`, `order_no`, `status` | `fulfillment_group_no`, `warehouse_id`, `carrier`, `tracking_no`, `items[]` |
| `shop.shipment.tracked.v1` | `shipment_no`, `order_no`, `status` | `fulfillment_group_no?`, `carrier_code`, `tracking_no`, `event_id`, `occurred_at` |
| `shop.shipment.delivered.v1` | `shipment_no`, `order_no`, `status` | `fulfillment_group_no?`, `carrier_code`, `tracking_no`, `source=CARRIER_DELIVERED`, `occurred_at` |
| `shop.shipment.exception.v1` | `shipment_no`, `order_no`, `exception_type` | `fulfillment_group_no?`, `carrier_code`, `tracking_no`, `event_id`, `occurred_at` |
| `shop.shipment.received.v1` | `shipment_no`, `order_no`, `source` | `status=RECEIVED` (no group field yet; SPEC-0030 G3) |
| `shop.shipment.dispute.opened.v1` | `shipment_no`, `order_no` | `source=USER_CONFIRM`, `occurred_at` |
| `shop.shipment.dispute.resolved.v1` | `shipment_no`, `order_no` | `fulfillment_group_no`, `source=<resolution>`, `status=<resolution>`, `dispute_id`, `resolved_at_unix`, `occurred_at` |

There is no `shop.shipment.cancelled.v1`; cancel paths write no outbox event.
The remaining Amendment 1 events keep the ADR fields (normative:
[ADR-0005 §18.8](adr/0005-fulfillment-quantity-split.md)):

- `shop.order.allocation_frozen.v1`: `order_no`, `allocation_hash`,
  `package_count`, `warehouse_count`, `frozen_at`.
- `shop.order.shortage.reported.v1`: `order_no`, `group_no`, `status`,
  `detected_at_unix`, `notify_deadline_unix`, `notified_at_unix`,
  `choose_deadline_unix`, `reason_code`.
- `shop.order.shortage.resolved.v1`: `order_no`, `group_no`, `status`,
  `resolution`, `reason_code`, `resolved_at`, `items[]` (`line_no`, `sku_id`,
  `quantity`).
- `shop.aftersale.line_refunded.v1`: `after_sale_no`, `order_no`, `line_no`,
  `quantity`, `refunded_amount_cent`.
- `shop.aftersale.completed.v1`: adds `group_no`, `effective_amount_cent`,
  `freight_cent`, `rule_id`, `responsibility_party`.

Consumers:

- order consumes `shop.shipment.received.v1` to project a group `RECEIVED`;
  `shop.shipment.delivered.v1` is delivery evidence only.
- after-sales consumes `shop.shipment.dispute.resolved.v1` (durable
  `aftersales-dispute-refund`).
- aftersales consumes `shop.order.shortage.resolved.v1` to create a system
  refund and durable refund task (`SYS-SHORTAGE:<order_no>:<group_no>`).
- pricing consumes `shop.aftersale.completed.v1` to release promotional quota
  proportionally and idempotently.
- order consumes `shop.aftersale.completed.v1` for group refund state and
  shortage-case refund visibility.

## Settlement model (transaction refactor A)

- `orders.status` is the fulfilment lifecycle only:
  `PENDING_PAYMENT -> PAID -> ALLOCATED -> SHIPPED -> COMPLETED`, plus
  `CANCELLED/CLOSED`. Refund progress is `refund_state`
  (`NONE/PARTIAL/FULL/REFUNDING`) plus the `refund_status/refunded_cent`
  projection; neither is written into the lifecycle.
- `shop.payment.refunded.v1` updates the projection only. Eligibility and caps
  never read the projection.
- Shipping is a permit owned by Order (`order_shipping_permits`):
  `Fulfillment.Ship` calls `Order.AuthorizeShipment`; a refund request calls
  `Order.BlockShipmentForRefund` on the same permit row. A permit already
  `CONSUMED` still allows refund-only after shipment.
- After-sales uses a per-order lifetime amount ledger
  (`after_sale_amount_ledger`) with `captured_cent` from Payment.
  `effective_amount_cent` is versioned in `after_sale_amount_versions`.
  `REFUNDED` stays `CONSUMED`; only rejected/cancelled requests release.
- `RETURN_RECEIVED` means the parcel arrived; `restock_state` gates refund
  admission (`DONE` required for `RETURN_REFUND`). Restock and refund retries
  are durable task rows (`after_sale_restock_tasks`,
  `after_sale_refund_tasks`), not status scanners.
- `Payment.GetPaymentByOrder` is the read-only settlement fact source for
  after-sales.

## API / errors

- Return `apperr.*` from services; `grpcx` maps to gRPC status.
- Validation happens in the service; reject empty IDs, negative quantities, invalid states.
- No panics in request paths.

## Testing

- Unit tests plus the opt-in Phase 1.5 E2E script (`make e2e-phase15`).
- Focus on money math, state transitions, reservation/refund idempotency.
- `go build ./cmd/<service>` and `go test ./internal/services/<service>/...` must pass.

## Event consumers

- `fulfillment` consumes `shop.order.paid.v1` (`fulfillment-order-paid`) and
  `shop.order.settled.v1` (`fulfillment-order-settled`, only in the `settled`
  switch mode) to auto-create `CREATED` shipments from order items;
  `shop.order.refund_admitted.v1` (`fulfillment-refund-admitted`) probes
  `CancelIfCreated`; and `shop.aftersale.refund_requested.v1`
  (`fulfillment-aftersale-refund`) calls `CancelCreatedShipment`. All are
  durable and idempotent (existing-row update gaps are in SPEC-0030 G14).
- `order.paid` payload includes `items` (`sku_id`, `name`, `price_cent`,
  `quantity`, `discount_cent`).

## Phase 1.5 additions

- Catalog admin now covers category/brand CRUD, SPU/SKU CRUD, image and
  attribute lists, draft/publish status, and `GetAdminProduct`/
  `ListAdminProducts`.
- `skus.stock` is a display projection. Inventory owns the counters and emits
  `shop.inventory.stock.changed.v1`; catalog consumes it with a durable
  `catalog-stock-projection` consumer.
- C-end product search filters in MySQL by category subtree, brand, price and
  keyword, with `price_asc`/`price_desc`/`newest` ordering.
- Identity exposes `UpdateAddress`, `DeleteAddress`, `SetDefaultAddress`.
- Payment supports idempotent partial refunds, `captured_cent`, `refunded_cent`
  and `ListRefunds`. Mock channel only; no provider SDK.
- `order.refunded_cent` follows `shop.payment.refunded.v1`; partial/full refund
  statuses are projected asynchronously.
- After-sales supports `RETURN_REFUND`: approve, submit return tracking, receive
  the parcel, restock (`SELLABLE`) or record `DAMAGED`, then refund. Restock is
  idempotent by after-sale number.
- Fulfillment exposes `ListShipments` for the back office.
- Phase 1.5 validation is covered by `scripts/e2e-phase15.sh` against a running
  stack in addition to unit tests. It is intentionally not run by `make test`.

Events added:

- `shop.inventory.stock.changed.v1`
- `shop.aftersale.returning.v1`
- `shop.aftersale.received.v1`
- `shop.order.refund_projected.v1`

Consumer added:

- catalog `catalog-stock-projection`.
- order `order-refund-projection`.

`orders.refund_status` (`0003_refund_status.sql`) is the refund projection,
separate from the fulfilment `orders.status`. The order E2E checks both the
asynchronous `refunded_cent`/`refund_status` and the catalog stock projection.

Concurrency validation: `make concurrency-phase15` starts two checkouts for a
one-unit SKU and requires exactly one order plus
`on_hand=1,reserved=1,available=0`. It is opt-in because it needs a running
stack, like the Phase 1.5 E2E.

## Phase 2 promotion contracts

`PromotionService` is registered on the pricing gRPC server (`pricing:9005`) and
uses the `mall_pricing` schema. It exposes campaign/rule admin CRUD, evaluation,
budget reservation (`ReservePromotions`), confirmation and release. Quotes carry
`promotion_discount_cent`, `applied_promotions_json`, `promotion_version`; orders
carry the applied promotion snapshot for history and refund allocation.

Rules use `expr-lang/expr` for the condition expression and typed JSON for
scope/effect. The stacking policy is deterministic priority/id order by default;
campaigns can opt into `BEST`, which enumerates the highest-benefit valid subset
for small candidate sets. Exclusive rules, stack groups, per-campaign
exclusivity and a hard stack cap are enforced. Budget reservation is
idempotent by `(order_no, rule_id)` and uses a budget ledger; `0` budget means
unlimited. Coupons remain separate instruments but participate through the
`coupon_applied` context and `allow_with_coupon` rule flag. Activity type
`SECKILL` is executed by the dedicated seckill service; see
[seckill.md](services/seckill.md) for S1-S4 (bucket, Redis admission, JetStream
worker and payment linkage).
