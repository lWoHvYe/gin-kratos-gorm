# Quickstart validation: Seckill qualification/order recovery

Change: `SECKILL-ORDER-RECOVERY-01` (draft; implementation pending human approval)

## Prerequisites

- MySQL/Redis/NATS JetStream for seckill; real Order/Inventory DBs for convergence; a real gRPC Payment boundary (permanent failure injected at the server; real Payment for paid path where feasible).
- Same environment as the existing worker suite, and CI must use `TEST_REQUIRE_INTEGRATION=1` so a missing dependency fails rather than skips:

```bash
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_seckill-worker?parseTime=true&loc=UTC'
export TEST_REDIS_ADDR=127.0.0.1:6380
export TEST_NATS_URL=nats://127.0.0.1:4222
export TEST_REQUIRE_INTEGRATION=1
```

## Validation scenarios

1. **ORDERING ownership and read authority**
   - Seed `ISSUED`; publish a worker command with Order/Payment success.
   - Assert claim `ORDERING`, `order_no` persisted before Payment, no expiry while `ORDERING`, and an expired-but-unclaimed `ISSUED` row is read as `ISSUED` (not synthesized `EXPIRED`) until expiry commits.
2. **Order ambiguity, deterministic failure and same-command concurrency**
   - Make Order return timeout/Internal after commit; redeliver. Assert deterministic Order lookup reuses the same order and no second order/payment.
   - Real Order/Inventory contract test: an invalid `CreateSeckillOrder` request returns gRPC `InvalidArgument`, performs zero reservation/order writes, and cannot coexist with a successful commit for that request; a valid request through real Inventory does not return `InvalidArgument`.
   - Run two handlers concurrently for the same valid command. Assert they reuse one idempotent Order/Payment, no raced `FAILED`, and no duplicate order/reservation.
   - Stage negatives: only `InvalidArgument` + successful NotFound + empty `order_no` + unchanged version may produce `FAILED`; `InvalidArgument` with GetOrder found must persist the deterministic `order_no` and project from Order evidence; other create errors (even with NotFound) and post-order CreateIntent/markOrdered NotFound/Forbidden/unknown/read failure never write `FAILED` or release stock. Seed legacy `FAILED`+Order → defensive repair; seed legacy `EXPIRED`+Order → no rewrite.
   - Post-admission immutability: activity SKU/price cannot change after DRAFT, and admission/republisher/ReplayDLQ/requeue carry identical original command fields. Operator payload editing/direct stream mutation is outside the trusted boundary and is recorded in the runbook as an incident/audit case.
3. **CreateIntent permanent failure + order expiry + orphan mapping**
   - Order succeeds; Payment permanently fails; run expiry and Order expiry workers; restart Worker. Assert `ORDERING`→eventually `CANCELLED`, Inventory release once, Redis mirror compensation once, no `EXPIRED`/`FAILED` with an order.
   - Inventory disposition: exactly one RELEASED mapping → success; zero mapping → release once; HELD/CONFIRMED/unknown or duplicate mappings (even if all RELEASED, even with a `RELEASE_HOLD` ledger) → Conflict with zero stock/ledger/mapping movement. Normal no-order path may get `ReleaseSeckillReservation` NotFound, then `ReleaseSeckillHold` reads all mappings under the stock-row lock and proves there is no active/ambiguous mapping. Seed orphan HELD mapping/reservation with no Order → one release + `EXPIRED`; seed mapping-without-reservation, reverse-torn, duplicate-ref on the no-index fixture, or unknown status → no silent `EXPIRED`, stays `EXPIRING`. Use real Inventory migrations for production-schema tests.
4. **Paid/cancelled projections**
   - Let CreateIntent succeed and block/fail markOrdered; publish `shop.order.paid.v1`. Assert `ORDERED` + event `payment_no`; duplicate/out-of-order event is a true no-op (no version/`payment_no`/`updated_at` write); no `payment_no` regress; `CANCELLED`/`EXPIRED`/`EXPIRING` untouched; empty-`order_no` rows never match.
   - Publish `shop.order.cancelled.v1`; assert Redis compensation before `CANCELLED`, retry after compensation failure, already-`CANCELLED` redelivery retries compensation, no Inventory write in Seckill.
5. **Expiry claim, per-row budgets, takeover and batch**
   - Run expiry with a blocked Order RPC and a second expired candidate. Assert the blocked row stays `EXPIRING` after its 20s budget, the loop continues to the later candidate, 60s lease takeover increments version and retries idempotently, and a stale owner's final write using the old version loses the conditional update. A non-first candidate that should be skipped has zero side effects.
   - Assert Worker never creates an Order from `EXPIRING`; only confirmed no-order + release/cleanup + Redis compensation yields `EXPIRED`.
6. **DLQ replay**
   - Replay `FAILED`, `ORDERING`, legacy `ISSUED`, `ORDERED`, `CANCELLED`, `EXPIRED`, `EXPIRING`. Assert only `FAILED→ORDERING` and `ORDERING` republish; no `ISSUED` intermediate; legacy `ISSUED` and every other status skipped with zero publish/state change and DLQ retained; publish failure leaves `ORDERING`+DLQ and a later replay completes; fresh publish is not deduped; delete only after publish.
   - Batch test at least two DLQ messages where a later message must be skipped/guarded with zero unintended side effects.
7. **Legacy audit on the release target**
   - Enumerate legacy `EXPIRED`+order, legacy `CANCELLED` (compensation evidence), legacy `ISSUED`+DLQ, orphan Inventory mapping/no Order, duplicate `(activity_id, ref_no)` mappings, unknown mapping status, and whether `uk_seckill_order_ref` exists.
   - Assert read-only audit reports without mutating; every candidate has a recorded operator/human accept-or-repair decision; drain the full seckill binary before deployment, not only one goroutine, and wait for old `CreateSeckillOrder` RPCs to quiesce. Deploy the Inventory `ReleaseSeckillHold` disposition before new seckill; roll back new seckill before Inventory. Operators requeue only the original DLQ command; direct payload mutation is outside the trusted boundary.

## Commands (once implemented)

```bash
TEST_REQUIRE_INTEGRATION=1 go test -race ./internal/services/seckill -run 'TestSeckillWorker|TestSeckillQualificationRecovery|TestSeckillRecovery' -count=1 -v
TEST_REQUIRE_INTEGRATION=1 go test -race ./internal/services/seckill -count=1
TEST_REQUIRE_INTEGRATION=1 go test -race ./internal/services/inventory -run 'TestSeckillRelease' -count=1 -v
TEST_REQUIRE_INTEGRATION=1 go test -race ./internal/integration -run 'TestSeckillRecovery' -count=1 -v
go vet ./...
gofmt -l cmd internal api/gen
git diff --check
```

The new suites must be included in the Makefile/CI integration target; the legacy `TestSeckillWorker*`/`TestReconcile` filters alone do not run them. Run the stateful real-dependency scenarios twice on the same head; record commands, exit codes and env/cause. T031 is final post-implementation E2E, not red-first; core seams are red-first.
