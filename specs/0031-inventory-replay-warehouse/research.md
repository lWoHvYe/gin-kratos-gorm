# Research — Inventory Replay 的仓粒度选择

- **Change**: `INV-REPLAY-WAREHOUSE-01` / SPEC-0031
- **Baseline HEAD**: `19c2c03`（SPEC-0030 fulfillment 未提交工作树不纳入本 change）
- **Source**: [SPEC-0028 §3.2 Replay / §8 G4](../0028-inventory/spec.md) 的残余限制
- **Date**: 2026-12-20

## Baseline facts (source of truth, not implementation instructions)

- Canonical [SPEC-0028 §3.2](../0028-inventory/spec.md) says `ReplayInventoryOperation(operation_id, sku_ids)` is the only explicit recovery surface; an operation can have one `(sku, warehouse)` item each, and one SKU can appear in multiple warehouses.
- Today `replayOperation` in `internal/services/inventory/operations.go` dedupes `sku_ids`; with no SKU filter it derives SKUs from all non-DONE items; then for each SKU it selects **all warehouses**, returns `CONFLICT` if any of those items is `DONE`, otherwise resets the `FAILED_PERMANENT`/`MISSING` items (decrements counters, sets `PENDING`, `attempts=0`) and reruns the existing local protocol.
- G4's accepted residual: if one warehouse of a SKU is `DONE`, the operator cannot replay only another warehouse's failed/missing item; SKU-only selection conflicts.
- Existing callers: Admin HTTP `POST /api/admin/v1/inventory/operations/:operationId/replay` (JSON `sku_ids`), gRPC `ReplayInventoryOperation`, and CLI `inventory op-replay -operation <id> [-skus ...]`.
- Existing operation lock/transaction: `loadOperationTx(ctx, tx, id, true)` takes `FOR UPDATE` on operation/items inside `withLocalTxRetry`; no schema change is needed for selection.

## Clarifications applied

1. Selector shape: optional `warehouse_ids` alongside existing `sku_ids`; both = intersection; warehouse-only = select inside those warehouses; neither = existing behavior.
2. A selected range containing any `DONE` item => whole request `CONFLICT`, zero reset. Do not skip DONE.
3. A selected SKU/warehouse with no matching operation item (including an entirely empty match) => `NOT_FOUND`, zero reset; do not silently ignore unmatched filter values.

## Decisions

### D1 — New scoped RPC instead of adding an optional field to the old request

Add a new additive gRPC surface:

- `ReplayInventoryOperationScoped(ReplayInventoryOperationScopedRequest) returns (Empty)`
- request fields: `operation_id`, `sku_ids`, `warehouse_ids`.

Keep existing `ReplayInventoryOperation` / `ReplayInventoryOperationRequest` and their behavior unchanged (no warehouse field is added there). Admin BFF accepts optional JSON `warehouse_ids`; it calls `ReplayInventoryOperationScoped` when `warehouse_ids` is non-empty, and calls the old RPC when it is empty. The CLI adds `-warehouses` and uses a new `ReplayInventoryOperationScopedForCLI` service method; old `ReplayInventoryOperationForCLI` delegates with empty warehouses.

**Rationale**: protobuf old servers ignore unknown fields. If a new caller sent `warehouse_ids` to an old Inventory server on the old RPC, the server would silently fall back to the old all-warehouse SKU selection, which can widen a replay and violate SC-002/FR-004. A new RPC makes old servers return `UNIMPLEMENTED` (fail closed); old clients continue to use old fields/methods. New Admin BFF must only select the scoped RPC when `warehouse_ids` is non-empty; deployment order is Inventory server first, then BFF/CLI users. The old RPC stays available for existing calls.

**Alternatives rejected**:

- Add `warehouse_ids` to `ReplayInventoryOperationRequest` and reuse the old RPC: simplest shape, but old server ignores the field and could replay more warehouses than the caller intended. Rejected for high-risk compatibility.
- Explicit `(sku_id, warehouse_id)` pair list: precise but chosen against in clarify Q1; it also adds a larger signature and cannot directly express “all SKUs in this warehouse”.
- Feature flag only: still requires all replicas to flip together and cannot prove an old server rejected the scoped selection.

### D2 — Selection algorithm and safety boundary

For a request with warehouse selection:

1. Normalize and dedupe both filters; reject non-positive IDs as invalid input (CLI and gRPC boundary both validate).
2. Compute the eligible item set as the intersection of the supplied SKU and warehouse filters. If `warehouse_ids` is absent, keep the legacy SKU-only / no-filter path byte-for-byte.
3. When `warehouse_ids` is present: every supplied filter term must participate in at least one matched item; if not (including no match overall), return `NOT_FOUND` before changing anything. Do not ignore a mistyped SKU/warehouse.
4. If the resolved set contains any `DONE` item, return `CONFLICT` before resetting anything. This includes an explicitly selected DONE item; explicitly selecting a DONE sibling is not allowed.
5. Reset only the selected `FAILED_PERMANENT` / `MISSING` items (decrement the matching counters, set `PENDING`, `attempts=0`, clear `last_error`); selected `PENDING` items are left pending. Existing code re-runs all pending items in the operation after reset, so an unselected item that was already `PENDING` can still advance under the pre-existing protocol — selection only controls which failed/missing items are reset, not the operation protocol.
6. Keep operation/items row locks, transaction rollback, `IN_PROGRESS` transition, and existing terminal-event behavior. Do not create a new state, schema, migration, background scanner, or event type.
7. Errors: invalid/zero/negative filters → `INVALID_ARGUMENT`; unmatched/unknown filter or operation not found → `NOT_FOUND`; DONE in resolved scope → `CONFLICT`; invalid item state → existing conflict classification; no replayable items with only the old default path → existing `CONFLICT`.

**Why**: the selection is data the operator can already derive from operation items; the new capability must narrow, never widen, a replay. `FOR UPDATE` + existing transaction wrapper serializes concurrent replays; a losing concurrent caller sees the post-first state and cannot double-apply stock or ledger.

### D3 — ADR and spec authority

Write **ADR-0049** for the Admin↔Inventory scoped replay interface, the fail-closed mixed-version choice (new RPC), selection semantics, and the bound to existing transaction behavior. The change packet supersedes `SPEC-0028 INV-AC-08` at Release: old AC becomes `historical`; its replay behavior is carried by new ACs `INV-AC-20`..`INV-AC-23`; canonical gets an `AC supersession history` row. Draft does not mutate the canonical spec yet.

### D4 — Compatibility / rollout

- Old `ReplayInventoryOperation` request and behavior are unchanged; old Admin JSON without `warehouse_ids` calls the old RPC; old CLI flags unchanged.
- New Admin BFF only calls the scoped RPC when `warehouse_ids` is non-empty. New CLI with `-warehouses` uses the scoped path. This makes an old Inventory server return `UNIMPLEMENTED` instead of silently broadening.
- Deploy Inventory first, then Admin BFF/CLI use `warehouse_ids`; rollback stops using the scoped path first and preserves existing inventory state/ledger. No data migration rollback exists.

### D5 — Tests / oracle plan

- Real MySQL integration tests around `applyInventoryOperation` and the replay RPC: same SKU W1 `MISSING`/`FAILED_PERMANENT`, W2 `DONE`; warehouse-scoped selection replays W1 only and leaves W2, stock, ledger and outbox untouched. Additional cases: warehouse-only, SKU+warehouse intersection, unknown selector, selected DONE (including DONE not first), invalid selector non-first, duplicate IDs, default old behavior, concurrency, race.
- Admin handler test: JSON `warehouse_ids` reached the scoped client request; empty/absent `warehouse_ids` still uses old RPC; old `sku_ids` shape keeps working case.
- CLI parser/routing test where feasible; at minimum the service-level `ReplayInventoryOperationScopedForCLI` covers the same scope function.
- `go test -race` on inventory tests; true seam E2E repeated twice at the same head after implementation; negative tests assert error class, state unchanged, 0 ledger/outbox side effects.
- Existing tests `TestReplayMissingCancelItem`, `TestReplaySameSKUMultiWarehouseReplaysAllItems`, `TestReplaySameSKUWithoutSelectionReplaysAllWarehouseItems`, `TestReplaySameSKUDoneInAnyWarehouseConflicts` remain the baseline and must keep passing unchanged.

## Known scope limits / open questions

- No new UI; the recovery surface is Admin HTTP/gRPC/CLI only. No authorization model change.
- Performance: selection is a single operation's item scan; no scale target is introduced.
- No real production rollout is performed; compatibility is enforced by the new RPC failure mode plus deployment order.
- No unresolved spec clarification after the 3 answers above.
