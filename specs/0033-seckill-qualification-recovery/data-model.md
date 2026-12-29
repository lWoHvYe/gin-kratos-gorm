# Data Model: Seckill qualification/order recovery

Date: 2026-12-29
Change: `SECKILL-ORDER-RECOVERY-01`

## Entities (existing storage; no schema change)

### `seckill_qualifications` (owned by Seckill)

Existing columns used:

| Column | Type / constraint | Use |
|---|---|---|
| `id` | BIGINT PK AUTO_INCREMENT | scan order |
| `activity_id`, `user_id` | BIGINT; unique `(activity_id,user_id)` | one qualification per activity/user |
| `token_hash` | CHAR(64); unique | deterministic qualification/order join key |
| `status` | VARCHAR(16) | `ISSUED`/`ORDERING`/`ORDERED`/`FAILED`/`EXPIRING`/`EXPIRED`/`CANCELLED` |
| `order_no` | VARCHAR(64) default `''` | Order evidence; set after successful order creation |
| `payment_no` | VARCHAR(64) | set by Worker/`order.paid` when payment intent event/read available |
| `expires_at` | DATETIME(3) | admission expiry; not an authority over order existence |
| `published_at` | DATETIME(3) nullable | command publish evidence; not an order/order state authority |
| `version` | BIGINT default 1 | optimistic transition evidence; incremented by claim/takeover and used as the `EXPIRING` final-write fence |
| `updated_at` | DATETIME(3), auto updated | `EXPIRING` 60s retry lease; stale metric clock (`ORDERING` >5m, `EXPIRING` >2m) |

No column/index/migration is required for this change. The only new value is `EXPIRING` in `status`; it is transient and internal to the expiry claim. Queries that enumerate statuses must include it explicitly where required (expiry retry, replay skip, consumer guard).

`seckill_qualifications.id`, `.created_at` and `.published_at` are existing bookkeeping fields; this change adds no new constraint or writer for them. `seckill_order_stock` / `stock_reservations` fields remain Inventory-owned and are not written by this change.

### `seckill_activities` (owned by Seckill)

Existing row read by expiry; no schema or writer change:

| Column | Use |
|---|---|
| `seckill_activities.id` | joins `seckill_qualifications.activity_id` |
| `seckill_activities.sku_id` | required SKU argument for `ReleaseSeckillReservation(order_no, sku_id)` during no-order cleanup |

### `seckill_order_stock` / `stock_reservations` (owned by Inventory)

- Authoritative mapping of token/ref to order and reservation; Seckill never writes these tables.
- `seckill_order_stock` maps `ref_no` (qualification token) to `order_no`; it is evidence but not the Order existence authority because the reservation can be created before the Order row commits.
- `uk_seckill_order_ref (activity_id, ref_no)` is added by the existing conditional migration and may be absent when historical duplicates caused the migration to skip it. The new disposition MUST NOT assume the index exists or use `LIMIT 1`.
- `ReleaseSeckillHold` is changed (SPEC-0028 pending delta) to read all mappings for `(activity_id, ref_no)` under the stock-row lock before its release-hold ledger: exactly one `RELEASED` mapping → success no-op; zero mappings → idempotent hold release by `(activity_id, RELEASE_HOLD, ref_no)`; any `HELD`/`CONFIRMED`/unknown status or more than one mapping row (even if all `RELEASED`) → Conflict (gRPC `AlreadyExists`) with zero stock/ledger/mapping movement.
- `ReleaseSeckillReservation` returns NotFound when no reservation exists; that is not proof of no mapping. It returns success for a HELD reservation after releasing mapping, or for an already RELEASED reservation; a non-HELD/missing-mapping torn case fails.

| Field | Use |
|---|---|
| `seckill_order_stock.activity_id`, `seckill_order_stock.ref_no` | mapping lookup for the qualification token |
| `seckill_order_stock.order_no`, `seckill_order_stock.sku_id` | deterministic order and Stock SKU join |
| `seckill_order_stock.status` | `HELD`/`CONFIRMED` (Conflict on release-hold), `RELEASED` (success only when it is the sole mapping), unknown (Conflict); duplicates (Conflict) |
| `stock_reservations.order_no`, `stock_reservations.sku_id` | `ReleaseSeckillReservation` lookup |
| `stock_reservations.status` | `HELD` releases; `RELEASED` no-op; other status fails |

### `orders` (owned by Order)

- Authoritative for order existence and status: `PENDING_PAYMENT`, `PAID`, `ALLOCATED`, `SHIPPED`, `COMPLETED`, `CANCELLED`, `REFUNDING`/`REFUNDED`/`PARTIALLY_REFUNDED`, `CLOSED`.
- Seckill joins by deterministic seckill order number (`id.OrderForSeckill(tokenHash)`) or the returned `order_no`.
- Seckill only reads Order (`GetOrder`) and consumes its events; never writes.

| Field | Constraint / use |
|---|---|
| `orders.order_no` | authoritative order identity used for the deterministic join |
| `orders.status` | authoritative lifecycle status; mapped to qualification `ORDERING`/`CANCELLED`/`ORDERED` |

### `payment_intents` (owned by Payment)

- Payment intent is idempotent by `(order_no, amount_cent, channel)`.
- Seckill reads payment number for recovery of an already-paid order; Payment owns actual payment/refund state.

| Field | Constraint / use |
|---|---|
| `payment_intents.order_no` | idempotency key component; matches the seckill order |
| `payment_intents.amount_cent` | idempotency key component; read-only recovery context |
| `payment_intents.channel` | idempotency key component; read-only recovery context |

## Qualification state model

| State | Meaning | Writer | Terminal |
|---|---|---|---|
| `ISSUED` | admission accepted; hold exists; command published | admission | no |
| `ORDERING` | Worker owns order creation/resume; order may or may not exist; `order_no` when known | Worker claim/order result | no |
| `ORDERED` | order + payment intent prepared | Worker markOrdered / `order.paid` projection | no before cancellation; cancellation may make `CANCELLED` |
| `FAILED` | Order-creation-stage gRPC `InvalidArgument` failure only; ReplayDLQ may restore `ORDERING`; pre-existing legacy/external Order evidence may defensively repair | Worker only after `InvalidArgument` + NotFound + empty `order_no` + evidence version | no (replayable/defensively repairable) |
| `EXPIRING` | expiry Worker owns check/release; no Worker may create order | expiry claim only | no (transient) |
| `EXPIRED` | confirmed no order; hold released; Redis mirror compensated | expiry owner only | yes |
| `CANCELLED` | Order cancelled; cancellation projected | `order.cancelled` / expiry order projection | yes |

Transition guards:

- Read paths (`GetQualification`, Worker zero-row, ReplayDLQ, expiry) use stored `status`; no `EXPIRED` synthesis from `expires_at` (see `data-model` status field).
- `claimOrdering`: `WHERE token_hash=? AND status='ISSUED'`; 0 rows re-reads current state. `ORDERING` resumes; `ORDERED` same deterministic order ACKs idempotently; pre-existing other terminal/conflict retains conflict behavior; `EXPIRING` is not processable.
- `claimExpiring`: `WHERE token_hash=? AND status IN ('ISSUED','FAILED') AND expires_at <= NOW(3)`; claim sets `version=version+1`; 0 rows → skip. Retry of an existing `EXPIRING` requires a fresh 60s lease (`updated_at` older than the retry window), refreshes and increments `version`; each row has a 20s external-call budget and lease takeover is allowed with idempotent effects.
- All final transitions from `EXPIRING` use `WHERE status='EXPIRING' AND version=<claim version>` and the same 20s bounded context; 0 rows means another owner/result already won and the handler must re-read, not perform release again.
- Worker final write: `ORDERED` from `ORDERING`; `CANCELLED` only from order-cancelled projection or Worker/expiry resolution after Order authority reports cancelled; `FAILED` only from the Order-creation stage with gRPC `InvalidArgument` + successful GetOrder NotFound + empty `order_no` + unchanged evidence version. A zero-row `FAILED`/order-repair case re-reads and defensively repairs only a pre-existing legacy/external `FAILED` from Order evidence.
- No state read synthesizes `EXPIRED`; a pre-existing legacy/external `FAILED` with Order evidence may be defensively repaired (`FAILED→ORDERING`/`ORDERED`/`CANCELLED`); rows produced by this protocol never end with Order-existing `FAILED`/`EXPIRED`. Already-terminal `EXPIRED` is never repaired. No `ORDERING/ORDERED/EXPIRING→EXPIRED` except expiry's confirmed-absent path from `EXPIRING`; only after hold + orphan mapping/reservation cleanup according to the new Inventory disposition + Redis compensation.
- `order.paid` projection: only persisted `order_no=?`; `ISSUED`/`ORDERING`/`FAILED` may set `ORDERED` with event `payment_no` only when stored `payment_no` is empty (never overwrite/clear non-empty; conflicting non-empty evidence alert-only). Already-`ORDERED` is a true no-op for any event (no status/payment_no/version/updated_at write); skip `CANCELLED`/`EXPIRED`/`EXPIRING`; empty `order_no` never matches.
- `order.cancelled` projection: `order_no=? AND status IN ('ISSUED','ORDERING','ORDERED','FAILED')`; not `EXPIRED`, `EXPIRING`; Redis compensation is attempted first and `CANCELLED` is recorded only after it succeeds. An already-`CANCELLED` row is not rewritten but its idempotent compensation is retried on redelivery.
- `ReplayDLQ`: accepts only `FAILED`/`ORDERING`; `FAILED→ORDERING` via `WHERE status='FAILED'` (no `ISSUED` intermediate); `ORDERING` unchanged; skip every other status including legacy `ISSUED`, `ORDERED`, `CANCELLED`, `EXPIRED`, `EXPIRING` and unknown with 0 publish/0 state change and DLQ retained; publish failure leaves `ORDERING`+DLQ; fresh publish; delete only after publish success.

## Order status → qualification projection

| Order status | Qualification projection | Notes |
|---|---|---|
| `PENDING_PAYMENT` | `ORDERING` (+ `order_no`) | Payment may or may not exist; Worker continues intent creation |
| `CANCELLED` | `CANCELLED` | Do not release Inventory here; idempotent Redis mirror compensation before state; no release of Inventory |
| paid or later (`PAID`, `ALLOCATED`, `SHIPPED`, `COMPLETED`, refund/closed states) | `ORDERED` | Payment number best-effort from existing Payment read; authoritative status remains Order |
| absent / NotFound | no order: `FAILED` only from the Order-creation stage after gRPC `InvalidArgument` + successful NotFound + evidence version; otherwise stay `ORDERING` | Expiry may release only after its own `EXPIRING` claim, Order NotFound, Inventory reservation/hold disposition cleanup, and Redis compensation |
| unknown/future | keep order-owned (`ORDERING`+`order_no` or leave `EXPIRING` fail-closed) | Never release on an unknown status; log/alert |

## Event payloads used

- `shop.order.paid.v1`: `order_no`, `user_id`, `payment_no`, `paid_cent`, `pay_cent`, `status`, `paid_at`, `items`.
- `shop.order.cancelled.v1`: `order_no`, `user_id`, `quote_id`, `reason`, `operator`, and existing cancel context.

Consumers filter strictly by persisted `order_no`; no guess by user/activity. Duplicate/reordered events are idempotent; paid already-`ORDERED` is no-op. `EXPIRED`/`CANCELLED`/`EXPIRING` are not resurrected (`order.paid`/`order.cancelled` skip `EXPIRING`; expiry resolves it). `order_no`-empty `ORDERING` rows are not repaired by events; Worker redelivery/DLQ replay/operator audit owns them.

## Redis mirror

- Keys: `seckill:{activity}:users`, `tokens`, `stock`, `meta`.
- `compensateScript` removes only the same token/user and increments stock only when the meta key exists; it is token-specific and idempotent.
- Cancel projection invokes compensation **before** recording `CANCELLED`/ACK; failure keeps the Worker/expiry in `ORDERING`/`EXPIRING` or the consumer retryable, and already-`CANCELLED` redelivery retries compensation. Inventory release remains separate.
- Existing reconciliation (`Redis < available` report-only) is unchanged; no new automatic raise of Redis is introduced.

## Historical / compatibility data

- Non-terminal rows: handled by new expiry guard/projections; an old `ISSUED`/`FAILED` row with an existing Order must not be released.
- Already-terminal history is audit scope: `EXPIRED`+order, legacy `CANCELLED` (compensation evidence), legacy `ISSUED`+DLQ, orphan Inventory mapping/no Order, duplicate `(activity_id, ref_no)` mapping rows, unknown mapping status, and whether `uk_seckill_order_ref` exists; every candidate gets an operator/human accept-or-repair decision; terminal rows are not overwritten/auto-resurrected.
- State values are strings in an existing VARCHAR column; deployment must replace/drain the entire seckill binary (worker/expiry/cancelled consumer), not only one goroutine, and wait for old `CreateSeckillOrder` RPCs to quiesce before new expiry handles a legacy `FAILED` row. The Inventory `ReleaseSeckillHold` disposition deploys before the new seckill binary; rollback stops new seckill first, resolves `ORDERING`/`EXPIRING` and pending cancellation compensation, and only then reverts Inventory.
