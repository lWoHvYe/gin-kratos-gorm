# Research: Seckill qualification/order ownership recovery

Date: 2026-12-29
Change: `SECKILL-ORDER-RECOVERY-01` / SPEC-0033

## D1. Why `ORDERING` must be a real state, not just an early `order_no` write

**Decision**: The Worker conditionally claims `ISSUED → ORDERING` before the first Order RPC and persists `order_no` before Payment preparation.

**Rationale**: The current code only writes `order_no` in the final `markOrdered` UPDATE. `CreateSeckillOrder` succeeds, then `CreateIntent` fails permanently, so the qualification becomes `FAILED` with an empty `order_no`; expiry then compensates Redis and sets `EXPIRED` even though the Order and Inventory mapping exist. A conditional `ORDERING` state gives the Worker a visible ownership marker; expiry cannot release it.

**Alternatives rejected**:
- Write `order_no` immediately after Order returns but keep status `ISSUED`/`FAILED`: expiry can still race between Order commit and the update, and "exists" still has no owner.
- Change only expiry to inspect `order_no`: `order_no` is precisely what is missing in the reported failure.
- Query Inventory's mapping in every expiry path: mapping exists before Order row commit (Inventory reservation is created first), so it is not a sufficient "order exists" authority. Order must be the authority.

## D2. Expiry claim: `EXPIRING` + lease instead of a DB lock around RPCs

**Decision**: Expiry atomically claims an expired `ISSUED`/`FAILED` row as `EXPIRING` (`status`/`version`/`updated_at` conditional), captures the incremented `version` as a final-write fence, uses `updated_at` as a 60-second retry lease with a 20-second per-row external-call budget, and the claim owner performs Order lookup/release/compensation. Lease expiry allows a new expiry owner to take over and increment version; external effects are idempotent and final transitions use the captured `status`+`version`. Worker never processes `EXPIRING`. If Order is CANCELLED, compensation is performed first and then `CANCELLED` is recorded; pending/paid states do not compensate. With no Order, the expiry owner reads `seckill_activities.id/sku_id`, calls `ReleaseSeckillReservation` (NotFound=no reservation; success=released), then the revised `ReleaseSeckillHold` which reads all ref mappings under the stock-row lock (exactly one RELEASED success, zero mapping releases hold, any active/unknown/duplicate Conflict), and only then compensates Redis and writes version-fenced `EXPIRED`; read paths never synthesize `EXPIRED`.

**Rationale**: The old flow can read `ISSUED`, query Order (NotFound), release the hold/compensate Redis, and then race a Worker claiming and creating an Order. Holding a row lock or transaction across Order/Inventory RPCs avoids the race only by keeping DB transactions open during network calls and still needs failure recovery. `EXPIRING` is a durable lease claim, supports bounded retry after crashes, and preserves "no release without proof". The 20s budget is shorter than the 60s lease so a blocked RPC cannot prevent the next scan/takeover; the existing `updated_at` column provides the lease and `version` provides the takeover fence without a migration. The old `ReleaseSeckillHold` mapping no-op collapses active and RELEASED mappings into the same success and cannot prove release; changing its disposition is the smallest existing-contract fix. The conditional `uk_seckill_order_ref` may be absent for historical duplicates, so the disposition reads all mappings and fails closed rather than relying on `LIMIT 1`.

**Alternatives rejected**: `SELECT ... FOR UPDATE` around RPCs (long transaction/connection occupancy, partial effects); release first then update status (old race); expire using only `order_no`; add a new lease table/column (unnecessary schema); add a new mapping-read RPC/schema (larger proto change than revising the sole consumer's disposition); keep the mapping no-op and route thin mapping evidence to audit (cannot prove normal release versus an active order mapping without a mapping read); rely on the conditional unique key or `LIMIT 1` (historical duplicates can bypass the key and hide an active mapping).

**Residual**: an `EXPIRING` row's Order lookup failure/NotFound ambiguity is fail-closed and may delay stock availability. Lease takeover may overlap expired owners; the 20s context and version fence stop stale final writes, while side effects remain idempotent. A mapping-without-reservation, duplicate ref mapping or unknown mapping status stays `EXPIRING` and needs audit. Already-terminal history is audited separately.

## D3. Order authority and the failure matrix

**Decision**: Use the existing `Order.GetOrder` by deterministic `id.OrderForSeckill(tokenHash)` to resolve existence (committed primary). Never infer "no order" from an empty local `order_no` or from a transient/ambiguous Order error. Only gRPC `InvalidArgument` from the Order-creation RPC `CreateSeckillOrder` — which the current Order contract emits after request validation and before any Inventory reservation or Order write — plus successful NotFound + empty `order_no` + unchanged evidence version may set `FAILED` (conditional update). Every other create-stage error (including NotFound/FailedPrecondition/AlreadyExists/Unavailable/Internal/Unknown/timeout) stays `ORDERING`, even when the read is NotFound. If `InvalidArgument` is followed by GetOrder finding an Order (legacy/external attempt), persist the deterministic order number and project from Order evidence; never write `FAILED`. Same-command Workers reuse idempotent Order/Payment and cannot produce a raced `FAILED`; the in-system immutability guards are DRAFT-only activity updates and stored-command replay/requeue. A conflicting same-token payload is outside the trusted-operator boundary, is not detected by the Worker, and must not be treated as a legitimate create. A pre-existing legacy/external `FAILED` with Order evidence may be defensively repaired. After order success, CreateIntent/markOrdered errors (including NotFound/Forbidden/unknown/read failure) never set `FAILED`; stay ORDERING/DLQ. `EXPIRED` is terminal and never auto-repaired. Existing `order.paid`/`order.cancelled` events project terminal outcomes only for persisted `order_no`; events cannot repair empty-`order_no` rows.

**Failure matrix**:

| Worker sees | Order lookup | Qualification outcome |
|---|---|---|
| CreateSeckillOrder returns gRPC `InvalidArgument` (contract: before any reservation/order write) | explicit NotFound after successful read; still ORDERING/empty order_no/version unchanged | FAILED + DLQ with conditional evidence; expiry may later release |
| CreateSeckillOrder returns `InvalidArgument` but an Order exists (legacy/external attempt) | Order found | persist deterministic `order_no` and project from Order authority; never FAILED |
| CreateSeckillOrder returns NotFound/FailedPrecondition/AlreadyExists/Unavailable/Internal/Unknown/timeout/disconnect | order found | ORDERING + order_no, continue/resolve order; no FAILED |
| CreateSeckillOrder returns any other error | NotFound, read failed, or absent | ORDERING + DLQ; no FAILED/EXPIRED/release |
| CreateIntent permanent/exhausted after order exists | PENDING_PAYMENT | ORDERING + DLQ; order lifecycle owns |
| CreateIntent failure | CANCELLED | Redis mirror compensated before recording CANCELLED/ACK; compensation failure keeps ORDERING retryable |
| CreateIntent failure | paid-like | ORDERED + payment_no (best effort) + ACK |
| CreateIntent failure | NotFound/Forbidden/unknown/read failure | ORDERING + DLQ/retry; NEVER FAILED |
| markOrdered conflict/error | ORDERED same order | ACK idempotent |
| markOrdered error with order exists | pending/unknown | ORDERING + DLQ; no FAILED |
| Same-command concurrent Workers | order found/absent | reuse one idempotent Order/Payment; never write a raced FAILED |
| Pre-existing legacy/external FAILED with an Order committed | Order found | defensive repair FAILED→ORDERING/ORDERED/CANCELLED; `EXPIRED`+Order is audit-only |

`GetOrder`/`ListOrderIntents`/Payment read are existing RPCs; no new proto. A real Order/Inventory contract test pins that invalid-request `InvalidArgument` happens before any reservation/order write and cannot coexist with a successful commit, and that a valid request through real Inventory does not return `InvalidArgument`; a future classification change must revise this ADR. A post-admission immutability test pins DRAFT-only activity edits and identical command fields across admission/republisher/replay/requeue. `order.paid` and `order.cancelled` carry `order_no`/`payment_no` and are consumed through `internal/platform/consumer` (durable + retry/DLQ).

**Alternatives rejected**: treat `NotFound` after any timeout as absence (race with in-flight commit); rely on Inventory mapping as Order authority (mapping precedes Order commit); allow state-dependent permanent errors to set `FAILED` (they can coexist with an in-flight successful Order and would require a Worker attempt fence); mark FAILED and rely on a later repair scan (user-visible/stock semantics remain wrong until repair).

## D4. Event projections and Redis mirror

**Decision**: Add an idempotent `shop.order.paid.v1` consumer matching only persisted `order_no`: non-ORDERED non-terminal rows may become `ORDERED`, writing event `payment_no` only when stored `payment_no` is empty; already-`ORDERED` is a true no-op for any event (no version/`payment_no`/`updated_at` rewrite), non-empty `payment_no` is never cleared, conflicting non-empty evidence is alert-only. Extend `order.cancelled` to all matching non-terminal order-owned states (not `EXPIRING`/`EXPIRED`): Redis compensation runs first and `CANCELLED` is recorded only after it succeeds; already-`CANCELLED` redelivery retries compensation without rewriting state. Empty `order_no` never matches.

**Rationale**: Worker success is not the only way an Order can become paid; a Worker that dies after `CreateIntent` can leave the qualification `ORDERING` while the Order gets paid. The durable paid event is the existing authority and needs no new event; a duplicate event must not churn version/`updated_at` or overwrite payment evidence. Cancel before payment must both project `CANCELLED` and restore Redis availability for a never-paid unit; otherwise the admission mirror remains artificially low. The compensation script is token-specific and idempotent, so duplicate/retried events cannot double-credit. Events cannot repair a row without `order_no`; Worker redelivery/DLQ replay/operator audit is that owner. Inventory mapping release and double-release protection remain in Inventory.

**Alternatives rejected**: rely only on Worker retries (DLQ may be unattended); make Seckill update Inventory (violates stock authority); skip Redis compensation (permanent undersell); reuse a stable `Nats-Msg-Id` on replay (dedupe window can swallow the republished request).

## D5. DLQ replay

**Decision**: `ReplayDLQ` accepts only `FAILED` (conditional → `ORDERING`, never `ISSUED`) and `ORDERING` (unchanged); every other status, including legacy `ISSUED`, `ORDERED`, `CANCELLED`, `EXPIRED`, `EXPIRING` and unknown, is skipped with zero publish, zero state/version change and DLQ retention. It writes `ORDERING` before publishing, republishes a fresh request without a stable admission `Nats-Msg-Id`, and deletes only after successful publish. If publish fails, the row remains `ORDERING` and the DLQ message remains; a later replay accepts `ORDERING`. Legacy `ISSUED`+DLQ is audited, never replayed.

**Rationale**: An `ORDERING` row is explicitly non-terminal and can still be unresolved. Replaying it must not cause expiry/release. Transitioning `FAILED` to `ORDERING` before publishing means a failed publish cannot strand the row in an expired `ISSUED` state that replay would skip; expiry never scans `ORDERING`, and the DLQ keeps the retry. Reusing `Nats-Msg-Id=tokenHash` can silently dedupe within JetStream's dedupe window, so the existing replay helper cannot be reused blindly. Worker idempotency makes a fresh duplicate safe.

## D6. Historical data and rollout

**Decision**: Non-terminal legacy rows are handled by the Order-existence guard and projections. Release-target audit covers legacy `EXPIRED`+order, legacy `CANCELLED` (compensation evidence), legacy `ISSUED`+DLQ, orphan Inventory mapping/no Order, duplicate `(activity_id, ref_no)` mappings, unknown mapping status, and whether `uk_seckill_order_ref` exists; each candidate needs an operator/human accept-or-repair decision, recorded in Release evidence. Drain/recycle the complete seckill binary (worker, expiry, cancelled consumer) and wait for old `CreateSeckillOrder` RPCs to quiesce before enabling the new state machine. Deploy the `ReleaseSeckillHold` disposition before new seckill; roll back seckill before Inventory. Operators may only requeue the original DLQ command; direct NATS/DB/DLQ payload mutation is outside the trusted boundary and is an incident/audit case.

**Rationale**: `EXPIRED` may already have compensated Redis/released Inventory; resurrecting automatically could double-credit or create an order against released stock. The change is schema-free but state-protocol-sensitive; a mixed-version Worker/expiry/consumer does not understand `EXPIRING` and the old cancel consumer does not compensate Redis. New seckill expiry against the old `ReleaseSeckillHold` would still see an active mapping no-op as success, so Inventory deployment order and rollback quiescence are correctness requirements. A test-database audit is not a release-target audit.

## D7. Test strategy

- Real MySQL (migrations, conditional transitions, claim/version fencing, Inventory mappings/ledgers), real Redis (admission mirror/compensation), real JetStream (ACK/NAK/DLQ/event consumers). Inventory disposition tests use the real migration chain, including the conditional `uk_seckill_order_ref`; a separate no-index fixture simulates historical duplicate refs.
- Real gRPC boundaries for any classification/transaction outcome that changes service-to-service behavior; no in-process `apperr` stubs for the new failure paths. A real Order/Inventory contract test must prove invalid-request `InvalidArgument` is pre-write and cannot coexist with a successful commit, valid requests through real Inventory do not return `InvalidArgument`, and a post-admission immutability test pins DRAFT-only activity edits plus identical command fields across admission/republisher/replay/requeue.
- Controlled Order/Payment read failures and a real `order.paid`/`order.cancelled` event flow (or durable event publish) for projection tests.
- Expiry claim/lease and Worker/expiry concurrency need a real MySQL lock/CAS race test and a negative "no release while `ORDERING`/unknown" test; same-command concurrent Worker test must prove one idempotent Order/Payment and no raced `FAILED`; seeded legacy `FAILED`+Order may be defensively repaired, seeded `EXPIRED`+Order must not change.
- Stage-scoped negative tests: CreateIntent/markOrdered NotFound/Forbidden/unknown/read failure never `FAILED`; create-stage gRPC `InvalidArgument` + NotFound + version evidence may; `InvalidArgument` with GetOrder found must persist/project, never FAILED; other create errors, including state-dependent permanent errors, never. Inventory all-mapping disposition: exactly one RELEASED success, zero mapping release, HELD/CONFIRMED/unknown/duplicate (even with release ledger, even if all RELEASED) Conflict, mapping-without-reservation not expired.
- Fault injection: `CreateIntent` permanent failure + Order expiry + Worker restart; Order committed before `order_no` persisted; transient Order timeout exhaustion; duplicate/out-of-order paid/cancelled; paid duplicate no-op; replay publish failure then retry; replay terminal/EXPIRING; expiry blocked per-row timeout/lease takeover; batch non-first candidates. Same-head twice and `-race`.
- Cross-service convergence test should use real Order/Inventory services with disposable DBs and a real gRPC Payment boundary (permanent failure injected at the boundary; paid path uses the real Payment service where feasible); stub-only tests cannot prove the Order/Inventory DB convergence. Include orphan mapping and empty-`order_no` repair paths.
- Stale observability thresholds are fixed at `ORDERING` >5 minutes and `EXPIRING` >2 minutes; `ORDERING` distinguishes `order_no` present/absent; the metric/log gate never triggers automatic release.
- Existing Worker tests that encode the old state machine are explicitly updated in T022: `FailedPrecondition`/Internal exhaustion stays `ORDERING`, DLQ publish-failure state is `ORDERING`, and the replay round-trip source becomes `InvalidArgument`/seeded `FAILED` with `FAILED→ORDERING` (no `ISSUED`). T026's real-JetStream tests remain the primary replay proof.
- Core seams T008–T029 are red-first; T031 is post-implementation final E2E, not claimed red-first. New suites and `TEST_REQUIRE_INTEGRATION=1` must be wired into CI, not only existing worker/reconcile filters.

## D8. Constraints checked

- No new Order/Inventory/Payment schema, proto, event format, or channel. Seckill adds a new value to the existing `status` VARCHAR and uses existing `updated_at` as the lease plus `version` as the fence. Inventory's existing `ReleaseSeckillHold` disposition changes as a SPEC-0028 pending delta and does not rely on the conditional `uk_seckill_order_ref`.
- Existing `GetOrder`/Payment reads and `order.paid`/`order.cancelled` payloads are sufficient.
- Redis reconcile policy (`Redis < available` report-only) is unchanged; the only new Redis write is the idempotent cancel/expiry compensation. Redis key expiry can make late compensation a no-op; consumer DLQ has no auto-replay; both are documented residuals.
- `per_user_limit`, payment channel/WAF/HA remain separate future changes.
