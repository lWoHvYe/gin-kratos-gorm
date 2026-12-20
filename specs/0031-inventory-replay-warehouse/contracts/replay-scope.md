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
rpc ReplayInventoryOperationScoped(ReplayInventoryOperationScopedRequest) returns (Empty);
message ReplayInventoryOperationScopedRequest {
  string operation_id = 1;
  repeated int64 sku_ids = 2;
  repeated int64 warehouse_ids = 3;
}
```

- `warehouse_ids` is optional (empty/omitted means **no warehouse filter**, preserving legacy behavior).
- `sku_ids` keeps its existing optional meaning; no new required field or response body.
- The old request message is not modified; old servers never see a `warehouse_ids` field on the old method.

## 2. Admin HTTP / CLI

Admin route (existing path): `POST /api/admin/v1/inventory/operations/:operationId/replay`

```json
{"sku_ids": [1], "warehouse_ids": [2]}
```

- `warehouse_ids` is optional array of positive int64.
- When `warehouse_ids` is non-empty: Admin calls `ReplayInventoryOperationScoped` with the given `sku_ids` and `warehouse_ids`.
- When `warehouse_ids` is absent/`[]`: Admin calls old `ReplayInventoryOperation` with the legacy shape (unchanged).
- If the scoped RPC returns `UNIMPLEMENTED`, Admin surfaces the error; **must not** retry via the old RPC with the same `sku_ids`, because that would broaden replay.
- CLI: `inventory op-replay -operation <id> [-skus ...] [-warehouses ...]`. `-warehouses` non-empty selects the scoped service path; absent preserves the old call.

## 3. Selection semantics

1. `operation_id` must be non-empty (otherwise invalid).
2. Deduplicate `sku_ids` and `warehouse_ids`; all IDs must be positive (otherwise `INVALID_ARGUMENT`).
3. If `warehouse_ids` is empty → exact legacy algorithm: SKU filter (or all non-DONE SKUs if omitted), each selected SKU's all warehouse items, any DONE → conflict.
4. If `warehouse_ids` is non-empty:
   - Resolve items where `(no sku_ids OR item.sku_id in sku_ids)` AND `item.warehouse_id in warehouse_ids`.
   - Each supplied SKU and warehouse must participate in at least one matched item; no term may be silently ignored. If there is no match (or an unmatched term) → `NOT_FOUND` before mutation.
   - If the resolved item set contains any `DONE` item → `CONFLICT` before mutation. Explicitly selecting a DONE item is not allowed.
   - Otherwise reset only matched `FAILED_PERMANENT`/`MISSING` items to `PENDING` with `attempts=0`, clear `last_error`, decrement the matching `failed_items`/`skipped_items` counter. `PENDING` items are left pending; any unknown status is a `CONFLICT`.
5. After reset, the existing operation protocol runs as before. It processes all pending items of the operation (including any item that was already `PENDING` before this request); the selector only chooses which failed/missing items are reset. It does not change the operation protocol.
6. No new state, table, migration, event type, background scanner, or writer.

## 4. Error matrix

| Condition | Error | Side effects |
|---|---|---|
| empty operation id / non-positive SKU or warehouse id in the scoped interface / malformed structured input | `INVALID_ARGUMENT` | none |
| operation not found | `NOT_FOUND` | none |
| no warehouse filter: unknown SKU (existing behavior) | `NOT_FOUND` | none |
| warehouse filter: any supplied SKU or warehouse does not participate in a matched item, or no item matches | `NOT_FOUND` | none |
| resolved selection (new or legacy) contains any `DONE` item | `CONFLICT` | none |
| resolved item has unknown state | `CONFLICT` | none |
| success | OK / empty response | only selected items reset; existing protocol may advance pending items; existing ledger/outbox rules |

Existing legacy path's “no replayable items” behavior is unchanged (`CONFLICT`).

## 5. Compatibility / rollout

- Old method and old JSON/CLI callers are unchanged. New selections must use the scoped RPC.
- An old Inventory server does not implement the new RPC → gRPC `UNIMPLEMENTED`. New Admin/CLI must fail the request, not fall back to the old RPC.
- Deployment order: Inventory (and generated clients) first; only then Admin BFF / CLI users may send `warehouse_ids`.
- Rollback: stop sending `warehouse_ids` and use the old path; do not roll back inventory state/ledger, do not run compensating stock operations.

## 6. Out of scope

- No authentication/authorization change, new admin UI, background replay, new scan worker, Order/Payment/AfterSales change, schema migration, or change to inventory invariants except the explicit selection behavior above.

## 7. Traceability

- AC: `INV-AC-20` (selection & defaults), `INV-AC-21` (scoped success), `INV-AC-22` (safe rejection/concurrency), `INV-AC-23` (legacy compatibility & entry parity).
- Supersedes canonical `INV-AC-08` at Release; old AC is `historical`, new ACs are added to `SPEC-0028`, with `AC supersession history`.
