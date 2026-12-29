# Contract: Seckill qualification order ownership and recovery

Change: `SECKILL-ORDER-RECOVERY-01` / SPEC-0033

This change adds no proto/RPC/event format. It tightens the existing internal state-machine contract, adds one new consumer of an existing event, and changes the disposition of the existing Inventory `ReleaseSeckillHold` RPC (SPEC-0028 pending delta).

## Writers and read authority

| Data | Sole writer | Contract |
|---|---|---|
| Qualification `status`/`order_no`/`payment_no` | Seckill | Conditional SQL transitions; no other service writes |
| Order existence/status | Order | `GetOrder` from committed primary; `order.paid`/`order.cancelled` durable events |
| Payment intent | Payment | `CreateIntent` idempotent by order/amount/channel; read-only helpers for recovery |
| Inventory stock/mapping | Inventory | reserve/release idempotent; `ReleaseSeckillHold` disposition is defined below; Seckill never writes |
| Redis admission mirror | Seckill | existing token-specific compensation; no inventory authority |

Read paths (`GetQualification`, Worker zero-row checks, ReplayDLQ, expiry candidate reads) return the stored `status`. They MUST NOT synthesize `EXPIRED` from `expires_at`. Only the expiry owner may write `EXPIRED`.

## Worker command contract

1. Before Order RPC, `ISSUED -> ORDERING` conditionally. `ORDERING` redelivery resumes. Existing `ORDERED` for the same deterministic order is idempotent ACK. Pre-existing other terminal/conflict states retain conflict handling; `EXPIRING` is not Worker-processable.
2. Successful order creation: persist `order_no` while `ORDERING` before Payment preparation. The deterministic order number is authoritative; a conflicting stored non-empty `order_no` must be resolved from Order evidence or conflict/DLQ.
3. Failure is stage-scoped:
   - `FAILED` is allowed only when the Order-creation RPC returned gRPC `InvalidArgument` (the current Order contract emits it before any Inventory reservation or Order write), the subsequent successful `GetOrder` is NotFound, the row is still `ORDERING` with empty `order_no`, and the captured version matches. The update MUST be version/evidence-conditioned. Every other create-stage error (including `NotFound`/`FailedPrecondition`/`AlreadyExists`/`Unavailable`/`Internal`/`Unknown`/timeout/disconnect/read failure) stays `ORDERING` even if the Order read is NotFound.
   - After order success, `CreateIntent`/`markOrdered` or any `GetOrder`/Payment error (including NotFound/Forbidden/unknown/read failure) MUST NOT set `FAILED`; stay `ORDERING`, retry or DLQ.
   - Existing order but payment not ready: DLQ + `ORDERING`; exactly-once success remains Worker/event-driven.
   - Order authority terminal: `CANCELLED` is recorded only after the token-idempotent Redis compensation succeeds; `ORDERED` can be recorded when Order/payment evidence is complete. A resolved command may ACK; an unresolved/contradictory state must not be ACKed as success.
4. Same-command concurrency: all external calls idempotent; two Workers reuse the same Order/Payment; gRPC `InvalidArgument` and a successful commit for the same request cannot coexist (pinned by a real Order/Inventory contract test), so new code does not create a raced `FAILED`. Every `FAILED` write is conditional on the evidence/version captured. A pre-existing legacy/external `FAILED` that is observed with Order evidence may be defensively repaired to `ORDERING`/`ORDERED`/`CANCELLED`; `EXPIRED` is terminal and is not repaired. Rows produced by this protocol must not end with an existing Order in `FAILED`/`EXPIRED`.
   The per-token command payload is immutable across redelivery/replay/requeue; activity SKU/price updates are DRAFT-only and the system paths use stored immutable fields. Direct NATS/DB/DLQ payload mutation is outside the trusted-operator boundary, is not detected by the Worker, and must not be used as a legitimate second create; the runbook requires requeueing the original command.
5. Existing per-command timeout, `MaxDeliver`, NAK/DLQ/requeue and ACK ordering remain.

## Expiry contract

- Candidates are expired `ISSUED`/`FAILED` plus unresolved `EXPIRING` rows; `ORDERING` is never an expiry candidate.
- Atomically claim `EXPIRING` and capture the incremented `version`; `updated_at` is a 60-second lease; each row has a bounded external-call budget of 20 seconds (< lease). Lease expiry permits a new expiry owner, which increments version; external effects are idempotent and every final transition uses `WHERE status='EXPIRING' AND version=<captured claim version>` within the bounded context.
- Order read:
  - `PENDING_PAYMENT` → record `order_no`, set `ORDERING`; no Redis compensation;
  - `CANCELLED` → Redis compensation first, then set `CANCELLED`; no Inventory release;
  - paid-like → record `order_no`, set `ORDERED` (payment number best effort); no release/compensation;
  - NotFound → read `seckill_activities.id/sku_id` (missing/unreadable activity fails closed); call `ReleaseSeckillReservation(deterministic order_no, sku_id)`: NotFound means no reservation (continue), success means released/already RELEASED, Conflict/other errors keep `EXPIRING`. Then call the revised `ReleaseSeckillHold`: under the stock-row lock it reads all mappings for the ref (no `LIMIT 1`, no reliance on `uk_seckill_order_ref`); exactly one `RELEASED` returns success, zero mappings releases the hold by ledger, and any `HELD`/`CONFIRMED`/unknown status or more than one mapping returns Conflict and keeps `EXPIRING`. Only after that successful disposition does Redis compensation run; only after that may a version-fenced `EXPIRED` be written. Mapping-without-reservation/duplicates therefore fail closed;
  - read error/unknown/timeout → keep `EXPIRING`, fail closed, no release; continue the batch loop.
- `ORDERING` is never an expiry candidate; `EXPIRING` rows must not create Orders. `EXPIRING` retries are lease-based with claim-version fencing; no automatic state synthesis on read.

## Inventory release disposition contract (SPEC-0028 pending delta)

- `ReleaseSeckillHold(activity_id, ref_no, quantity)` first locks the stock row, then resolves all mapping rows for `(activity_id, ref_no)` before checking the `RELEASE_HOLD` ledger. It must not use `LIMIT 1`; `uk_seckill_order_ref` is conditional and may be absent.
- Zero mappings → existing idempotent hold release by `(activity_id, RELEASE_HOLD, ref_no)`; a prior release ledger is success no-op.
- Exactly one `RELEASED` mapping → success no-op; Inventory already accounted for the unit.
- Any `HELD`/`CONFIRMED`/unknown mapping status, or more than one mapping row (even if all are `RELEASED`) → Conflict (gRPC `AlreadyExists`), zero stock/ledger/mapping change. This call must not return a misleading success.
- `ReleaseSeckillReservation` retains its existing semantics (`NotFound` = no reservation, RELEASED = success no-op, HELD = release mapping/reservation, CONFIRMED/other = error). It is not used as standalone proof that no active mapping exists.

## Projection contracts

- `shop.order.paid.v1`: match only a persisted `order_no`; skip `CANCELLED`/`EXPIRED`/`EXPIRING`. `ISSUED`/`ORDERING`/`FAILED` may become `ORDERED`, writing event `payment_no` only when stored `payment_no` is empty (never overwrite/clear non-empty; conflicting non-empty evidence is alert-only). Already-`ORDERED` is a true no-op for any event: no status, `payment_no`, version or `updated_at` write. No stock write. Empty `order_no` is never guessed.
- `shop.order.cancelled.v1`: match only a persisted `order_no`; skip `EXPIRED`/`EXPIRING`; for `ISSUED`/`ORDERING`/`ORDERED`/`FAILED` restore the Redis admission mirror first, then conditionally set `CANCELLED`; for an already-`CANCELLED` row retry compensation without rewriting state. Duplicate/redelivered events retry compensation; failures are returned to the durable consumer. No Inventory write.
- The same cancel compensation rule applies when expiry/worker authority finds an already-`CANCELLED` Order; never on `PENDING_PAYMENT` or paid-like orders.
- Consumers use durable subscriptions/shared retry; handler errors are retried, malformed payloads are permanent. Events cannot repair `order_no`-empty rows: those are Worker redelivery/DLQ replay/operator audit cases.

## DLQ replay contract

- Scan only `seckill.order.dlq.*` commands.
- Accept only `FAILED` (conditional `FAILED→ORDERING`, not `ISSUED`) and `ORDERING` (unchanged). Skip every other status — `ISSUED` (legacy), `ORDERED`, `CANCELLED`, `EXPIRED`, `EXPIRING` and unknown — with zero publish and zero state/version change; retain the DLQ message.
- Write `ORDERING` before publishing. Publish a fresh request without the stable admission dedupe id. If publish fails, the row remains `ORDERING` and the DLQ message remains; a later replay accepts `ORDERING` and retries. Delete the DLQ message only after successful publish.
- New code never creates an `ISSUED` intermediate; legacy `ISSUED`+DLQ rows are not replayed and remain for audit/runbook.

## Failure classification

- `NOT_FOUND` from Order read means "absent" only after a successful committed-primary read. A source timeout/transport/internal error leaves absence unresolved (`ORDERING`), even if the read says NotFound. Order read NotFound is necessary but not sufficient for `FAILED`: the create-stage gRPC `InvalidArgument` and version/evidence conditions in the Worker contract are also required.
- `InvalidArgument` followed by `GetOrder` finding an Order (legacy/external attempt) must persist the deterministic `order_no` and project from Order authority; it must not write `FAILED`.
- `FAILED` is only the create-stage `InvalidArgument` path above; after order success, no failure class (including NotFound/Forbidden/unknown/read failure) lowers an order-owned qualification to `FAILED`/`EXPIRED`; already-`EXPIRED` history is terminal/audit-only.
- No Inventory release is a side effect of a pure projection/conflict; cancel projections may perform only token-idempotent Redis compensation. Only expiry's `EXPIRING` path can set `EXPIRED`, and only after confirmed no-order + the Inventory disposition proves no active mapping/hold is present + Redis compensation.
- Batch scans are per-item: a success on the first candidate must not mask a non-first candidate's guard/skip or unintended side effects.

## Compatibility and Release gate

- No schema/proto migration; `EXPIRING` is a new `status` value; stored status is authoritative.
- Already-terminal history is audited on the release target: legacy `EXPIRED`+order, legacy `CANCELLED` (compensation evidence), legacy `ISSUED`+DLQ, orphan Inventory mapping/no Order, duplicate `(activity_id, ref_no)` mappings, unknown mapping status, and whether `uk_seckill_order_ref` exists. Each candidate has a recorded human/operator accept-or-repair decision; terminal states are not resurrected or auto-released.
- Mixed-version rollout/rollback must drain/replace the entire seckill binary (worker, expiry, cancelled consumer), not only one goroutine, and wait for old `CreateSeckillOrder` RPCs to quiesce. The Inventory `ReleaseSeckillHold` disposition deploys before new seckill; new seckill must stop before Inventory is rolled back. Resolve `ORDERING`/`EXPIRING` and pending cancellation compensation before old code runs.
- `GetOrder` must read the committed primary; a future replica/async visibility change requires a new Spec/ADR. Redis key expiry can make late compensation a no-op; consumer DLQ has no automatic replay. These are documented residuals.
