# Quickstart: Seckill per_user_limit 单件合同 validation

Date: 2026-12-30
Change: `SECKILL-PER-USER-LIMIT-01`

This is a validation/run guide, not a second specification. The contract is
[contracts/per-user-limit.md](./contracts/per-user-limit.md); the data is
described in [data-model.md](./data-model.md).

## Prerequisites

- Go 1.27.x and repository modules.
- A disposable MySQL database reachable through `TEST_MYSQL_DSN` with a
  database name containing `/mall_integration_test` (the repository's
  `scripts/test-dsn.sh` derives package-specific DBs; it drops/recreates the
  derived test DB).
- Redis reachable through `TEST_REDIS_ADDR` (default example
  `127.0.0.1:6379`).
- Frontend dependencies installed (`frontend/package.json`).

The new seckill tests use real MySQL migrations and real Redis. They do not
require NATS.

## Commands

From the repository root, example with the local integration test DSN:

```bash
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'
export TEST_REDIS_ADDR='127.0.0.1:6379'

# Unit validation and real MySQL+Redis single-item suite
go test ./internal/services/seckill -run 'TestValidateFields' -count=1
TEST_REQUIRE_INTEGRATION=1 \
  TEST_MYSQL_DSN="$(scripts/test-dsn.sh "$TEST_MYSQL_DSN" seckill-limit)" \
  go test -race ./internal/services/seckill -run 'TestSeckillPerUserLimit' -count=1

# Admin-web component boundary
pnpm -C frontend/apps/admin-web exec vitest run \
  src/__tests__/seckillPerUserLimit.spec.ts
pnpm -C frontend/apps/admin-web typecheck

# Promotion independence real-MySQL regression
TEST_REQUIRE_INTEGRATION=1 \
  TEST_MYSQL_DSN="$(scripts/test-dsn.sh "$TEST_MYSQL_DSN" pricing-limit)" \
  go test ./internal/services/pricing -run 'TestPromotionPerUserLimit' -count=1
```

The Makefile integration target also runs the new suite under
`seckill-limit`; use `make test-integration` when a full dependency-backed
run is needed.

## Expected outcomes

- `CreateSeckillActivity`/`UpdateSeckillActivity` with `per_user_limit` 0,
  negative, or >1 returns `InvalidArgument`/`INVALID_ARGUMENT` and leaves the
  activity count, version, stock/ledger, Inventory calls, and Redis untouched.
- `per_user_limit=1` still creates/updates under the existing duplicate,
  DRAFT-only, version, and publish semantics.
- A DRAFT stored with value 2 cannot publish: no status/version change and no
  Inventory/Redis side effect. A DRAFT with 1 still publishes; READY/ACTIVE
  legacy rows remain on the existing idempotent path.
- Concurrent/repeated admission for a legacy ACTIVE row with value 2 still
  yields one qualification and one Redis stock decrement for the user.
- The admin-web create/edit payload always sends `per_user_limit: 1`; a
  legacy DRAFT row displays the old value as unsupported and cannot be saved
  until the operator acknowledges; the save then sends 1 and the original
  version. The red test for the new UI behavior must assert the rendered
  fixed read-only 1 and the absence of an editable `per_user_limit` control;
  checking only the pre-existing default payload is insufficient. The
  acknowledgement must reset when another row/dialog is opened.
  Non-legacy rows show no legacy warning.
- The promotion campaign/rule `per_user_limit` UI/API/code and existing tests
  remain unchanged; the new pricing regression still accepts and persists
  non-1 values, and no promotion production/UI/API file is in the change diff.

## Read-only legacy audit

Run the query and record each candidate using the template in
[docs/runbooks/seckill-per-user-limit.md](../../docs/runbooks/seckill-per-user-limit.md).
Do not use a direct SQL update as part of the automated deploy. DRAFT
correction uses the admin form/normal update to 1 before publish; READY/ACTIVE
is accepted (runtime is already single-item) and recorded by human/operator.
This change provides no READY/ACTIVE in-place repair, operator SQL, or
`WarmupActivity` refresh: `version` is part of the admission token HMAC and
warmup rewrites Redis stock. A non-DRAFT repair requires a separate approved
Spec/ADR with token/quiescence/stock evidence.

## Verification evidence to attach at handoff

- Exact commit/base+head and command outputs for the unit/real-DB/UI runs;
- The new suite's fail-before/implement/pass sequence for the high-risk
  contract seams;
- Release-target audit result (or the human's explicit waiver, with AC status
  left honest), the separate `SECK-LIMIT-06` human/operator gate, and
  per-candidate disposition records (accept, or DRAFT repair through the
  normal update path);
- Confirmation that no promotion/schema/proto/event/migration files changed.
