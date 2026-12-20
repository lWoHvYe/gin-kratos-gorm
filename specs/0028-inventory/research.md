# SPEC-0028 inventory backfill — research / discovery notes

- Change: `INVENTORY-CANONICAL-01`; author: inventory-canonical-author (subagent); date: 2026-12-20.
- Base: `fb5ff55`; `git status --short` clean before writing; `specs/0028-inventory/` was not present.
- Scope of this file: sources, as-is findings that affect the draft, verification performed, open questions. It is **not** an authority, AC table, review report or Release record. The contract is [spec.md](spec.md).
- **2026-12-20 update (`INVENTORY-CANONICAL-FIX-01`)**: G2/G3/G4 are fixed with real-MySQL regression tests and G5's ADR-0005 amendment is [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md) (**PROPOSED**, pending human approval). The pre-fix findings below are kept as discovery history; the current contract is [spec.md](spec.md) §8. The canonical remains draft and all 19 ACs remain `未验证`.

## 1. Discovery path

1. Read `docs/guides/spec-backfill.md` (- §1–§6 constraints: ≤20 AC / ≤5 pages otherwise split; AC must be decidable and have a check ref; owner required; drift control; do not invent ADR alternatives).
2. Read `docs/services/inventory.md` as a navigation aid. It predated the current code during discovery (see §3) and was updated 2026-12-20; it was not used as authority for conflicting facts.
3. Read all `internal/services/inventory/*.go` (production files first), `cmd/inventory/main.go`, the inventory proto service, all inventory tests, all inventory migrations.
4. Read inventory-bearing parts of SPEC-0001/0002/0018/0024, ADR-0005/0007/0042, and the canonical index `specs/README.md` (read only; not edited).
5. Drafted ACs from tests/oracles and flagged every untested clause instead of claiming verification.

## 2. Sources (authoritative inputs)

| Kind | Source | Used for |
|---|---|---|
| Code | `internal/services/inventory/service.go`, `repo.go`, `tcc.go` | stock counters, reservation state machine, write/DTM branch, default warehouse/TTL |
| Code | `internal/services/inventory/operations.go`, `replay_rpc.go` | whole-order operation scope/state, local/DTM paths, retry budget, events, replay |
| Code | `internal/services/inventory/allocation.go` | read-only preview, split/group caps, planner, candidate order |
| Code | `internal/services/inventory/seckill.go` | seckill substock ownership, bucket/mapping transitions |
| Code | `internal/services/inventory/refund_release_consumer.go` | INV-44 scopes, group validation, legacy_24h ack |
| Code | `internal/services/inventory/restock.go`, `admin.go`, `lowstock.go`, `batch_stock.go` | restock/admin/read APIs |
| Code | `internal/services/inventory/worker.go`, `ledger_archive.go`, `ledger_metrics.go`, `ready.go`, consumers | expiry, archive, metrics, readiness, event consumers |
| Wiring | `cmd/inventory/main.go` | which workers/consumers are actually started (expiry/archive/relay/4 consumers), `op-replay` |
| Proto | `api/proto/mall/v1/mall.proto` lines 237–268 + messages | RPC surface and request/reply fields |
| Tests | `internal/services/inventory/*_test.go`, `internal/integration/inv44_multi_group_release_test.go`, `internal/platform/events/refund_release_test.go` | candidate check refs |
| Migration | `migrations/inventory/0001_init.sql`, `0004_drop_dead_barrier.sql`, `0005_outbox_retry.sql`, `0006_outbox_lease.sql`, `0006_seckill_stock.sql`, `0007_outbox_traceparent.sql`, `0007_seckill_order_stock.sql`, `0008_seckill_order_ref_unique.sql`, `0009_outbox_dead_letter_archive.sql`, `0012_inventory_ledger_archive.sql`, `0014_remove_smoke_seed.sql`, `0015_inventory_operations.sql`, `0016_reservation_warehouse_keys.sql` | schema, keys, checks |
| Spec | SPEC-0001 (current: historical reference, not canonical), SPEC-0002 §2/§4.4/§4.6/§5.6, SPEC-0018, SPEC-0024 | ownership/readiness/release boundaries; SPEC-0002/0018/0001 remain authority for their own domains |
| ADR | ADR-0005 §5, ADR-0007 §3.2/§5.7, ADR-0042 | allocation decision, readiness/inventory ownership, group-scope release |
| Docs | `docs/services/inventory.md` | was stale during discovery (§3); updated 2026-12-20 |

## 3. As-is findings recorded (not code walkthrough)

### 3.1 Docs drift (G1)

`docs/services/inventory.md` says (examples) “there are no integration tests”, “No expiry sweeper”, “No RPC to provision or adjust stock”, reservation unique `(order_no, sku_id)`, operation id `inv:<type>:<order_no>:<scope_hash[:32]>` and “reject duplicate items”. The current code/tests/migrations contradict all of these:

- `internal/services/inventory` has 17 `_test.go` files and the tests use `TEST_MYSQL_DSN` (skip when unset) — e.g. `seckillTestDB` in `seckill_integration_test.go`.
- `RunExpiry` exists and is started in `cmd/inventory/main.go` at 1m; `AdminAdjustStock`, `Restock`, `ListStocks`, `ListLowStock` exist.
- reservation unique key is `(order_no, sku_id, warehouse_id)` from `0016_reservation_warehouse_keys.sql` and the query/unique key in code uses warehouse (`reservationByOrderSku` + `split_reservation_integration_test.go`).
- operation id is `inv:v2:<lower(type)>:<order_no>:<scope_hash[:32]>`; duplicates with the same `(sku, warehouse)` are **merged** (sum quantities), not rejected (`newOperationSpec`, tests `TestNewOperationSpecMergesSameSkuWarehouseAndSeparatesWarehouses`).
- allocation is no longer the doc's “lowest warehouse id that fits the whole line”: with quantity split enabled it is a bounded, multi-warehouse planner (ADR-0005).

The service doc is therefore not a valid source for contract wording until re-synced after this canonical is approved.

### 3.2 High-risk behavioral details that changed the draft

- **Reserve replay** returns any existing HELD/CONFIRMED reservation and does not compare new quantity/ttl; RELEASED is CONFLICT. Unique key includes warehouse.
- **Operation canonicalization** merges duplicate `(sku, warehouse)` inputs; default warehouse 1; `scope_hash` canonical string is `sku:warehouse:qty` comma-joined sorted by sku then warehouse.
- **Operation local protocol** uses a savepoint per item and commits item progress even when the business outcome is transient/permanent; `markItemRetryTx` becomes FAILED_PERMANENT on the 8th attempt. Cancel's missing reservation is `MISSING` (skipped), confirm's is permanent.
- **Operation DTM path** applies all items in one `dtm.Branch` and reads the committed summary back (barrier replay may skip the callback).
- **`CheckOrderReady`** returns `FAILED_PRECONDITION` + `ready=false` for non-CONFIRMED; missing line = `MISSING`; version = max reservation id. It ignores requested quantity.
- **Seckill ownership** is inventory-only: `seckill_stocks`/`seckill_stock_ledger`/`seckill_order_stock` are written by inventory; production seckill service calls inventory RPCs (grep found no production SQL outside inventory). Seckill reservations do not add `inventory_stocks.reserved` again at conversion; the bucket was carved out at allocation.
- **Refund release**: legacy `order_reservation_full` missing reservation is intentionally no-op; group scope is strict (all-item read validation before any mutation, missing/quantity mismatch → permanent). Legacy_24h has one transaction + ack outbox; a permanent failure writes a best-effort FAILED ack after rollback.
- **Restock**: `DAMAGED` writes a ledger row but never changes `on_hand`; idempotency key is `RET:` + first 56 chars of restockNo (lookup is by `(returnOrder, sku)`); SELLABLE writes stock.changed, no inventory reservation event. Cross-warehouse needs AfterSales verify with 1s timeout, fail-closed.
- **Admin adjust**: positive delta can create a stock row (so “stock only provisioned out of band” is no longer absolute); negative delta is guarded by `on_hand + delta >= reserved`.
- **Ledger archive**: 180-day retention, up to 5 batches of 1000 per pass, copy then delete per transaction; `TestArchiveLedgerMovesOnlyOldRows`.

### 3.3 Untested / drifting clauses (→ spec G2–G8)

- **G2 FIXED 2026-12-20** (`INVENTORY-CANONICAL-FIX-01`): `RunExpiry`/`expireOnce` selects `order_no, sku_id, warehouse_id, quantity` and passes `warehouse_id` to `Release`; tests `TestExpiryReleasesExpiredWarehouseNotSiblingW1`, `TestExpiryReleasesExpiredWarehouseWithNoW1Row`. (Pre-fix: omitted warehouse → W1 default, could release W1 or miss W2.)
- **G3 FIXED 2026-12-20**: Order `queueInventoryConfirm` writes `warehouse_id`; Inventory `handleConfirmRequest` reads/passes it. Missing `warehouse_id` → `consumer.Permanent` (no W1 fallback). Tests `TestQueueInventoryConfirmPersistsWarehouseID`, `TestConfirmConsumerUsesEventWarehouse`, `TestConfirmConsumerMissingWarehouseRejectedWithoutMutation`, `TestConfirmConsumerNATS`.
- **G4 FIXED 2026-12-20**: Replay selects all `(sku,warehouse)` items for a selected SKU; any DONE → whole-request CONFLICT without reset; tests `TestReplaySameSKUMultiWarehouseReplaysAllItems`, `TestReplaySameSKUWithoutSelectionReplaysAllWarehouseItems`, `TestReplaySameSKUDoneInAnyWarehouseConflicts`. Residual: SKU-only replay cannot retry a failed sibling when another warehouse item of the same SKU is DONE.
- **G5 RESOLVED BY HUMAN DECISION, ADR PENDING**: human 2026-12-20 chose code as as-is authority; [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md) (`PROPOSED`) amends ADR-0005 §5.2 candidate sort, two-warehouse fill order, objective (`splitSKUCount` independent, `topPriorityQuantity` replaces max single-warehouse allocation), no DFS memoization, and error detail shapes. `≤36 schemes/SKU` is implied by candidates≤8 and ≤2 warehouses. ADR-0005/0047 text is not edited.
- Tests exist for: allocation matrix, reservation/warehouse key, AC-08 last-unit concurrency, operations local/DTM-free paths, TCC confirm idempotency, refund release both scopes + legacy24h, seckill cancel/release mapping branches, restock cross-warehouse auth, ready gate, archive old rows, consumers (unit + some NATS).
- No direct tests found for: `GetStock` NOT_FOUND/default, `AdminAdjustStock`, `ListStocks`, `ListLowStock`, `Restock` (SELLABLE/DAMAGED/idempotency), `AllocateSeckillStock`/`ReleaseSeckillStock`/`HoldSeckillStock`/`ReleaseSeckillHold`/`CreateSeckillReservation`/`ReleaseSeckillReservation`, `TccTryConfirm`/`TccQueryConfirm`, real DTM barrier replay, planner budget-exhaustion `UNAVAILABLE`, ledger metrics/long loops, legacy missing-reservation metric. (`RunExpiry` now has the two G2 tests above.)

## 4. Verification performed

- `git status --short` before work: clean; `git rev-parse --short HEAD` = `fb5ff55`; `ls specs` did not contain `0028-inventory` (no occupancy conflict).
- Final AC table: **19 ACs** (INV-AC-01..19), all status `未验证`, reviewer/date `—`, 84 backticked check refs. A script extracted every `file::TestName` ref in §4 and checked (a) file exists, (b) `func TestName(` is present in that file; oracle refs point to existing files/functions. Result: **84 refs, 0 bad**; all 19 rows have exactly 6 columns and the expected status/reviewer values. (See commands below.)
- No Go formatting needed (only Markdown added); no code/test/migration/schema changes; no commit.
- No web or network input used; no CUA.

Commands used (reproducible):

```bash
git status --short && git rev-parse --short HEAD
grep -nE '^func Test' internal/services/inventory/*_test.go
grep -rnE 'AdminAdjustStock|ListLowStock|ListStocks|RunExpiry|AllocateSeckillStock|HoldSeckillStock|CreateSeckillReservation|TccQueryConfirm' internal/services/inventory/*_test.go
python3 - <<'PY'
# parse file::TestName from spec §4, assert file exists and function is declared
...
PY
```

## 5. Open questions for independent reviewer / human

1. **Resolved 2026-12-20** — G2 and G3 confirmed defects, fixed by `INVENTORY-CANONICAL-FIX-01` (see §3.3 and spec §8).
2. **Resolved 2026-12-20** — G5 human decision: code is as-is authority; ADR-0048 PROPOSED amends ADR-0005 (pending human approval).
3. **Resolved 2026-12-20** — G4 fixed with all-warehouse-item SKU selection; warehouse-level replay selection remains a residual follow-up.
4. **G7 delta merge** — merging SPEC-0024 into this canonical (and into 0001/0002/0018 pointers) remains a separate, pending step; inventory README registration waits for review + human approval.
5. Are `TccTryConfirm`/`TccQueryConfirm` and the seckill allocation/hold/create RPCs intended to have direct tests before this canonical can be called “covered”? Current draft marks them as oracle-only gaps.

## 6. Not done by design

- Did not edit `specs/README.md`, any existing canonical spec, ADR, code, tests, migrations, or docs.
- Did not mark any AC `已验证`/`有引用`; the AC table status is `未验证` for all rows and reviewer/date is `—`.
- Did not create a `plan.md`/`tasks.md` or commit; this change is a canonical backfill draft awaiting independent review and human approval.
