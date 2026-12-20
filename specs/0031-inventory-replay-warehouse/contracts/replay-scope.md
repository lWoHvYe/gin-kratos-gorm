# Contract — Inventory Replay 仓粒度选择

**Change**: `INV-REPLAY-WAREHOUSE-01` (SPEC-0031)
**Canonical**: [SPEC-0028 §3.2 / §4 \(INV-AC-08\)](../../0028-inventory/spec.md)
**ADR**: [0049](../../../docs/adr/0049-inventory-replay-warehouse.md)

## 1. gRPC surface (additive)

Existing, unchanged:

```proto
rpc ReplayInventoryOperation(ReplayInventoryOperationRequest) returns (Empty);
message ReplayInventoryOperationRequest {
  string operation_id = 1;
  repeated int64 sku_ids = 2;
}
```

New:

```proto
rpc ReplayInventoryOperationScoped(ReplayInventoryOperationScopedRequest) returns (ReplayInventoryOperationScopedResponse);
message ReplayInventoryOperationScopedRequest {
  string operation_id = 1;
  repeated int64 sku_ids = 2;
  repeated int64 warehouse_ids = 3;
}
message ReplayInventoryOperationScopedResponse {
  string operation_id = 1;
  string status = 2;
  int32 total_items = 3;
  int32 succeeded_items = 4;
  int32 failed_items = 5;
  int32 skipped_items = 6;
  int32 retryable_items = 7;
}
```

- `warehouse_ids` is optional (empty/omitted means **no warehouse filter**, preserving legacy selection behavior for valid inputs).
- `sku_ids` keeps its existing optional meaning; no new required field.
- The old request message is not modified; old servers never see a `warehouse_ids` field on the old method.
- The old method still returns `Empty`; its nil/error behavior is unchanged. The new scoped response is the only new outcome surface.

## 2. Admin HTTP / CLI

Old Admin path (unchanged): `POST /api/admin/v1/inventory/operations/:operationId/replay` with `{"sku_ids": [...]}`; it calls the old RPC and keeps the old response. In new BFF code its JSON decoder is strict: unknown fields (including `warehouse_ids` and misspellings) are rejected before any downstream call, not ignored.

New Admin path: `POST /api/admin/v1/inventory/operations/:operationId/replay-scoped`

```json
{"sku_ids": [1], "warehouse_ids": [2]}
```

- `warehouse_ids` is optional for parity with the scoped gRPC (empty = legacy selection); `sku_ids` optional.
- Strict JSON decoding: any unknown field (e.g. `warehouse_id`) is `INVALID_ARGUMENT` and no downstream call occurs.
- The new route calls `ReplayInventoryOperationScoped`; it returns the response summary fields as JSON (`operation_id`, `status`, totals/counters). It never calls the old RPC.
- If the scoped RPC returns `UNIMPLEMENTED` (old Inventory server), the handler returns an error (`UNIMPLEMENTED` must not be translated into an old-RPC retry); old RPC call count must be zero.
- Old Admin BFF has no scoped route: a new request to the new path on it gets 404 (fail closed). It also has no strict decoder, so new callers must not use the old `replay` path for `warehouse_ids`; the new path is the only scoped contract.
- CLI: `inventory op-replay -operation <id> [-skus ...] [-warehouses ...]`. `-warehouses` (possibly combined with `-skus`) uses the scoped service path and logs the summary status/counts. Without `-warehouses`, the old path and old flags remain.

## 3. Selection semantics

1. `operation_id` is trimmed; empty is invalid.
2. Deduplicate `sku_ids` and `warehouse_ids`; all IDs must be positive. Scoped interface validation is first and returns `INVALID_ARGUMENT` for invalid input. (Old RPC semantics are untouched; it never gains this scoped validation.)
3. Load the operation under the existing lock. Missing operation → `NOT_FOUND`.
4. If `warehouse_ids` is empty (with valid inputs) → same candidate item set as legacy selection: SKU filter (or all non-DONE SKUs if omitted), each selected SKU's all warehouse items, any DONE → conflict. Scoped error precedence from §4 still applies (for example a supplied SKU list `[1,999]` where SKU1 has DONE returns `NOT_FOUND`, while the legacy old RPC/CLI preserve their base per-SKU order and return `CONFLICT`).
5. If `warehouse_ids` is non-empty:
   - Resolve items where `(no sku_ids OR item.sku_id in sku_ids)` AND `item.warehouse_id in warehouse_ids`.
   - Each supplied SKU and warehouse must participate in at least one matched item; no term may be silently ignored. If there is no match (or an unmatched term) → `NOT_FOUND` before mutation.
   - If the resolved item set contains any `DONE` item → `CONFLICT` before mutation. Explicitly selecting a DONE item is not allowed; a DONE item in an unselected warehouse does not block.
   - Otherwise reset only matched `FAILED_PERMANENT`/`MISSING` items to `PENDING` with `attempts=0`, clear `last_error`, decrement the matching `failed_items`/`skipped_items` counter. `PENDING` items are left pending; any unknown status is a `CONFLICT`.
6. After reset, the existing operation protocol runs as before. It processes all pending items of the operation (including any item that was already `PENDING` before this request); the selector only chooses which failed/missing items are reset. It does not change the operation protocol. A `MISSING` item can become `MISSING` again; a request being accepted is not proof that it becomes `DONE`.
7. No new state, table, migration, event type, background scanner, or writer.

## 4. Error precedence and error matrix

For scoped input, the deterministic precedence is:

1. malformed input / empty operation id / non-positive id → `INVALID_ARGUMENT` (no DB lock needed)
2. operation does not exist → `NOT_FOUND`
3. the scoped selection has an unmatched supplied SKU (and, when a warehouse filter is present, an unmatched supplied warehouse / no item) → `NOT_FOUND`
4. resolved selection contains any `DONE` → `CONFLICT`
5. unknown item state → `CONFLICT`
6. execution outcome errors: retryable → `UNAVAILABLE`; failed items remain → `FAILED_PRECONDITION`

A request with both an unmatched selector and a DONE item is `NOT_FOUND` because (3) precedes (4). Invalid input takes precedence over operation not found. Each selection-rejection error is returned before any item reset; for executed results, the summary response below makes success/PARTIAL/error distinguishable.

**Legacy exception:** the old RPC and old CLI helper do NOT use the new scoped precedence. They preserve the base per-SKU order over the supplied SKU list: existence → DONE → item status → next SKU. Thus the same `sku_ids=[1,999]` on an operation with SKU1/W2 DONE is `CONFLICT` on the old RPC/CLI and `NOT_FOUND` on the scoped interface. This is intentional and covered by a regression test.

| Condition | Error / response | Side effects |
|---|---|---|
| empty operation id / non-positive SKU or warehouse id in scoped interface / unknown JSON field | `INVALID_ARGUMENT` | none, no downstream call in Admin |
| operation not found | `NOT_FOUND` | none |
| no warehouse filter: unknown SKU (existing legacy algorithm for valid inputs) | `NOT_FOUND` | none |
| warehouse filter: any supplied SKU or warehouse does not participate in a matched item, or no item matches | `NOT_FOUND` | none |
| resolved selection (new or legacy) contains any `DONE` item | `CONFLICT` | none |
| resolved item has unknown state | `CONFLICT` | none |
| success, all items `DONE` | OK + summary `status=SUCCEEDED` | only selected resets then existing protocol; normal ledger/outbox |
| success, no failed/retryable but skipped remain | OK + summary `status=PARTIAL`, `skipped_items>0` | same; do **not** report SUCCEEDED |
| retryable items remain | `UNAVAILABLE` | executed resets/protocol; no success summary |
| permanent failures remain | `FAILED_PRECONDITION` | executed resets/protocol; no success summary |

Existing legacy path's “no replayable items” behavior is unchanged (`CONFLICT`). `status` is the operation summary status after the protocol; only `SUCCEEDED`/`PARTIAL` can appear in a success response (other statuses are returned as errors per above).

## 5. Compatibility / rollout

- Old method, old admin `replay` path (for valid documented fields), old CLI flags, and old response are unchanged. New successful calls always carry a summary; a mere `Accepted` is not a `SUCCEEDED` outcome.
- An old Inventory server does not implement the scoped RPC → gRPC `UNIMPLEMENTED`; new Admin/CLI fail the request, never fall back to old RPC.
- Old Admin BFF lacks the new scoped route → HTTP 404. New Admin has a strict decoder on its replay endpoints, so a misspelled field cannot collapse to the legacy branch.
- Deployment order: Inventory (new RPC + generated clients) first; then Admin BFF with the new scoped route; only then CLI/operators use `-warehouses` or `replay-scoped`. Never send new selections over the old path.
- Rollback: stop using the scoped route/flag and use old path; do not roll back inventory state/ledger, do not run compensating stock operations.

## 6. Out of scope

- No authentication/authorization change, new admin UI, background replay/scanner, Order/Payment/AfterSales change, schema migration, or other inventory operation change.

## 7. Traceability

- AC `INV-AC-20` (selection & defaults, validation/precedence), `INV-AC-21` (scoped outcome), `INV-AC-22` (safe rejection/concurrency), `INV-AC-23` (entry parity/compatibility).
- Supersedes canonical `INV-AC-08` at Release; old AC is `historical`; new ACs added to `SPEC-0028` with `AC supersession history`.
