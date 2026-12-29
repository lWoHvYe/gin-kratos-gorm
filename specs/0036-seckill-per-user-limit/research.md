# Research: Seckill per_user_limit 单件合同

Date: 2026-12-30
Change: `SECKILL-PER-USER-LIMIT-01`

## R1. Where the supported value is enforced

**Decision**: Enforce exactly `1` at the seckill service boundary through one
package predicate used by `validateFields` (Create/Update) and the DRAFT
branch of `PublishActivity`; return `apperr.Invalid` so the gRPC status is
`InvalidArgument`.

**Rationale**: `internal/services/seckill/service.go` currently checks only
`perUserLimit <= 0`; `internal/services/seckill/repo.go` stores the supplied
value. The admission Lua and DB uniqueness constraint never read
`per_user_limit` to grant multiple items. Rejecting non-1 at the shared field
validation makes create and update consistent and happens before the INSERT
or conditional UPDATE. `UpdateActivity` validates before the DRAFT/version
guard in the repository, so an invalid value cannot be reported as a later
Conflict.

**Alternatives rejected**:

- Add a database CHECK or migration: the Spec explicitly excludes schema
  changes, historical rows already violate the intended value, and MySQL
  check constraints would need a separate migration/rollout decision.
- Clamp `>1` to 1 silently: hides an unsupported admin configuration and makes
  the write appear accepted when the requested contract was not.
- Enforce only in admin-web: direct gRPC/HTTP callers could still create false
  multi-item configuration; the client is not an authority.

## R2. Publish paths and the guard placement

**Decision**: Gate only the `DRAFT` branch of `PublishActivity`, after the
existing ended/status checks and before `Inventory.AllocateSeckillStock`,
`setStatus`, and `warmup`.

**Rationale**:

- `PublishActivity` is the only path that moves `DRAFT` to `READY`/`ACTIVE`.
  `activateDue` (`internal/services/seckill/service.go`) only moves
  `READY` to `ACTIVE`; it does not publish a DRAFT.
- The DRAFT branch is the point where a new publication can still be
  rejected. `READY`/`ACTIVE` legacy attempts still call the existing
  idempotent allocate/warmup path; blocking those would break recovery for
  already-published activities and would not add any eligibility protection
  because admission remains single-item.
- The gate is before all side effects, so a DRAFT non-1 publish leaves the
  activity row, Inventory, and Redis untouched.

**Alternatives rejected**:

- Guard only the UI publish button: direct API calls would still allocate.
- Guard after allocation/status update: leaves Inventory/status changes on a
  rejected legacy publish.
- Guard every status including READY/ACTIVE: would make existing legacy
  warmup/recovery fail even though runtime already grants only one
  qualification.

**Compatibility note**: During a rolling deployment an old server instance
still accepts non-1 writes. The new gate becomes effective for all new
writes only after every seckill instance runs the new validation; Release
must check/record that the rollout is complete before relying on the gate.
There is no DB-level constraint in this change.

## R3. Runtime single-item semantics

**Decision**: Do not change `Reserve`, qualification storage, Worker,
expiry, DLQ, Order, Inventory, or Payment code. Treat "one qualification per
user per activity and quantity=1" as the existing invariant that this change
documents and tests.

**Rationale**:

- The admission Lua script checks/sets the Redis users/tokens markers, and
  `uk_seckill_qualification_user (activity_id, user_id)` prevents a second
  durable qualification. The order command (`publish.go`) and worker use
  `Quantity: 1`.
- No runtime path reads `per_user_limit` to compute quantity. Stored values
  `>1` therefore do not grant additional eligibility today.
- Adding a multi-qualification implementation would require a new product
  contract, data model and high-risk review; SPEC-0036 explicitly excludes it.

**Alternatives rejected**: changing quantity or Lua keys based on
`per_user_limit` (out of scope and unsafe without a new protocol); making
READY/ACTIVE legacy rows unpublishable (would not prevent extra
qualifications and would break existing operations).

## R4. Legacy data policy and operator audit

**Decision**: No automatic rewrite. Add a read-only audit query and a
per-candidate disposition record. DRAFT non-1 is corrected only through the
normal update path to 1 before publish. READY/ACTIVE non-1 remains operational
and is dispositioned by human/operator; this change supports only accepting
those rows. Any READY/ACTIVE stored-value repair requires a separate
human-approved Spec/ADR, not an operator SQL path in this change.

**Rationale**: The repository already contains unsupported legacy values;
silently rewriting them would erase configuration evidence and bypass the
human Release decision. The runtime guarantee holds without rewriting them
because the limit field is not consulted by admission. A normal update
provides version checks for DRAFT; DRAFT also has no supported admissions, so
the version bump cannot invalidate an existing admission token. For
READY/ACTIVE rows, changing `version` would change the HMAC token identity
used by `Reserve` (`tokenFor`), and `WarmupActivity` rewrites the live Redis
stock from DB available; both break the claimed "no runtime semantics change"
property. Those rows are therefore accept-only in this change; a repair needs
an independent design with token/quiescence/stock evidence.

**Alternatives rejected**: one-time SQL migration at deploy (excluded by the
Spec); auto-clamp on read (mutates semantics without audit); let DRAFT
non-1 publish and rely on runtime (would leave an unsupported configuration
active and violate the new contract); operator SQL plus `WarmupActivity` for
READY/ACTIVE (changes the admission token identity and can raise live stock,
and creates a second writer for a core contract field).

## R5. Admin web behavior

**Decision**: Replace the editable number input with a fixed `1` display,
always send `per_user_limit: 1`, and for an edited legacy row show the stored
old value with a required acknowledgement before saving. Keep the existing
API types and endpoints; the server remains authoritative.

**Rationale**: A disabled or editable control can still be bypassed by
devtools/API clients; a constant payload plus a read-only display makes the
UI intent explicit. The warning must use the stored row value because the API
continues to return legacy rows so operators can audit them. The explicit
acknowledgement prevents an unnoticed correction when an operator opens and
saves an old DRAFT for another field.

**Testing approach**: Mount the real Vue component with ElementPlus/Vue Query
and mocked `adminApi`; the red test must assert the rendered fixed-1 display
and the absence of an editable `per_user_limit` control (checking only the
pre-existing default payload of 1 would pass at HEAD). Drive create/edit,
inspect the outgoing payload, exercise the legacy acknowledgement gate, and
assert acknowledgement is scoped to the currently opened row/dialog and does
not carry to another session. Avoid extracting business logic into a tested
helper without testing the rendered boundary.

## R6. Promotion independence

**Decision**: Do not modify Pricing production code, promotion UI, API types
or existing promotion tests. Add a new real-MySQL regression test in the
pricing package that proves `CreateCampaign`/`CreatePromotion` still accept
and persist `per_user_limit` values other than 1. Promotion
campaign/rule `per_user_limit` remains owned by Pricing.

**Rationale**: The two fields have different semantics and code paths.
Seckill's validation is package-local and there is no shared helper. Changing
promotion would expand the outcome and violate the Spec's non-goal.

**Verification note**: The new pricing regression is evidence of
independence, not a new promotion behavior. It uses the pricing migration
chain and a distinct test DB (`pricing-limit`); existing promotion tests are
left unchanged. AC-05 is checked by that real-dependency test, the
diff/scope check, and existing pricing/admin-web test runs.

## R7. Test seams and realistic evidence

**Decision**: Use real MySQL migrations + real Redis for create/update,
publish, legacy audit, and concurrent admission. Use a countable Inventory
stub only to prove that the rejected publish invokes no Inventory RPC; the
positive control uses a stub that can return a stock bucket for warmup. Run
frontend behavior with Vitest. Add the new suite to the Makefile integration
target.

**Rationale**: The existing `newReconcileEnv` helper provisions an isolated
database from migrations and a real Redis client; `newReconcileTestService`
shows the service can be constructed with real dependencies. The rejected
path's central claim is "no call/no write", which a counting stub proves
directly; the accepted path uses real MySQL/Redis for row/state assertions.
Promotion and existing recovery suites provide broader regression. The new
suite must add its own fail-closed environment check when
`TEST_REQUIRE_INTEGRATION=1`; `newReconcileEnv` otherwise skips silently on
missing dependencies. The pricing regression must use the same guard.

**Alternatives rejected**: unit-only validation tests (cannot prove zero DB
or Redis side effects); testing through the UI only (client not authoritative
and does not exercise gRPC); real Inventory for the negative call-count
assertion (heavier and still unable to prove absence better than a counting
seam).

## R8. Risk tier

**Decision**: Author proposes high-risk because the change alters the admin
configuration and DRAFT publication gate ahead of Inventory allocation and
qualification admission, both of which are listed high-risk areas.

**Rationale**: It does not change stock algorithms or funds, but a false
acceptance/publish could create an unsupported configuration for a
high-value purchase path. The high-risk workflow adds an independent design
review and an independent code/test review; this is proportionate to the
contract boundary and the historical-data gate. The human confirmed the
high-risk tier on 2026-12-30; PRE-REVIEW R2 and CODE-REVIEW both passed, and the
real-seam tests and human Release gate remain.
