# Research — Inventory Replay 的仓粒度选择

- **Change**: `INV-REPLAY-WAREHOUSE-01` / SPEC-0031
- **Baseline code HEAD**: `19c2c03`（unrelated untracked `specs/0030-fulfillment/` not part of this change）
- **Source**: [SPEC-0028 §3.2 / §8 G4](../0028-inventory/spec.md) residual; approved ADR-0049 (PROPOSED until human gate)
- **Date**: 2026-12-20

## Baseline facts

- Canonical `SPEC-0028 §3.2` defines explicit replay: `ReplayInventoryOperation(operation_id, sku_ids)`; one SKU can have one `(sku, warehouse)` item per warehouse and can span warehouses.
- Current `replayOperation` in `internal/services/inventory/operations.go`: dedupe `sku_ids`; no SKU filter derives SKUs from all non-DONE items; each selected SKU selects **all warehouses**, returns `CONFLICT` if any of those items is `DONE`, otherwise resets `FAILED_PERMANENT`/`MISSING` items (decrement counters, `PENDING`, `attempts=0`) and reruns the existing local protocol.
- G4 residual: if a warehouse of a SKU is `DONE`, operator cannot replay only another warehouse's failed/missing item; SKU-only selection conflicts.
- Existing entries: Admin `POST /api/admin/v1/inventory/operations/:operationId/replay` (JSON `sku_ids`), gRPC `ReplayInventoryOperation`, CLI `inventory op-replay -operation <id> [-skus ...]`.
- Existing lock/transaction: `loadOperationTx(ctx, tx, id, true)` (`FOR UPDATE` operation + items) inside `withLocalTxRetry`; no schema change needed for selection.
- Existing response caveat discovered by PRE-REVIEW: old replay returns nil when the operation is left with only `skipped_items` (e.g. cancel's MISSING reservation); `ReplayInventoryOperation` returns `Empty` and Admin returns `{"ok":true}`. `MISSING` does not become `DONE` just because it was rearmed. The new scoped API must expose the actual outcome; it must not equate acceptance with success.

## Clarifications applied

1. Optional `warehouse_ids` filter alongside existing `sku_ids`; both = intersection; warehouse-only = select in those warehouses; neither = legacy selection.
2. Any selected range containing a `DONE` item => whole request `CONFLICT`, zero reset; do not skip DONE.
3. Any unmatched SKU/warehouse filter term (including no match overall) => `NOT_FOUND`, zero reset; do not silently ignore.
4. Scoped input validation precedes operation lookup; error precedence is invalid input → operation missing → unmatched selector → DONE/unknown state.

## Decisions

### D1 — Separate scoped RPC and scoped Admin path (both additive, fail closed)

- Add `ReplayInventoryOperationScoped(ReplayInventoryOperationScopedRequest) returns (ReplayInventoryOperationScopedResponse)`.
  - request: `operation_id=1`, `sku_ids=2`, `warehouse_ids=3`;
  - response: `operation_id`, `status`, `total_items`, `succeeded_items`, `failed_items`, `skipped_items`, `retryable_items`.
- Keep old `ReplayInventoryOperation` / `ReplayInventoryOperationRequest` / `Empty` response / behavior unchanged. No `warehouse_ids` field on the old request.
- New Admin route: `POST /api/admin/v1/inventory/operations/:operationId/replay-scoped` with optional `sku_ids`, optional `warehouse_ids` (strict JSON: unknown fields rejected, no downstream call). Old route `/replay` keeps old shape/old RPC; new BFF makes its legacy route strict too and rejects `warehouse_ids` there.
- New CLI flag `-warehouses` calls `ReplayInventoryOperationScopedForCLI(..., skus, warehouses)` and logs the operation summary. Old `ReplayInventoryOperationForCLI` remains and delegates with no warehouse filter. No `-warehouses` uses the old path.
- **Why**: old servers ignore unknown proto fields and old BFF ignores unknown JSON fields. Reusing old method/path would let a new selection silently fall back to old all-warehouse SKU selection (widening replay). A new RPC makes old Inventory return `UNIMPLEMENTED`; a new Admin path is absent in old BFF and returns 404. No automatic fallback allowed. New route strict decode prevents typo fields being ignored.

### D2 — Selection, validation, and outcome

- Scoped validation first: trim `operation_id`; empty/invalid or non-positive SKU/warehouse ID => `INVALID_ARGUMENT`; dedupe both filters. Old RPC does not gain this validation.
- Then load operation under `FOR UPDATE`; missing => `NOT_FOUND`.
- No `warehouse_ids` (valid inputs) => same candidate items as legacy (SKU-only choices/no-filter defaults); scoped error precedence applies. The old RPC/CLI keep base per-SKU order; regression `[1,999]` old CONFLICT vs scoped NOT_FOUND.
- With `warehouse_ids`: eligible = items matching SKU filter (if given) AND warehouse filter; each supplied SKU and warehouse must participate in at least one match; no match/unmatched term => `NOT_FOUND`; matched range contains any `DONE` => `CONFLICT` before reset. A DONE in an unselected warehouse does not block; a warehouse-only selection containing another SKU's DONE conflicts unless SKU filter narrows.
- Precedence: invalid input → operation missing → unmatched selector → DONE conflict → unknown item state → execution outcome. A request with both unmatched selector and DONE is `NOT_FOUND`. This is an observable contract; test it.
- Reset only matched `FAILED_PERMANENT`/`MISSING`: decrement matching counter, status `PENDING`, `attempts=0`, last_error clear. `PENDING` remains pending; existing `runOperationLocal` then processes all pending items (unchanged protocol). A `MISSING` item may stay `MISSING` after replay. `DONE` remains untouched.
- Outcome mapping: after execution, `summary.Retryable>0` => `UNAVAILABLE`; `summary.Failed>0` => `FAILED_PRECONDITION`; else OK + response summary. `SUCCEEDED` only when the operation is truly `SUCCEEDED`; skipped-only PARTIAL returns OK + `status=PARTIAL` + skipped count; no fake success. Old RPC nil/error behavior and `Empty` response unchanged.
- Reuse existing transaction (`FOR UPDATE`, `withLocalTxRetry`), no new lock/schema/state/event/scanner/writer. Concurrency tests must produce real overlaps and allow a logically valid double-success only when one real stock/ledger action occurs.

### D3 — ADR and spec authority

- ADR-0049 records: new scoped RPC, new Admin path, why field addition is rejected, response/outcome, selection/error precedence, compatibility/rollout, reuse of existing transaction.
- Change packet supersedes `SPEC-0028 INV-AC-08` at Release: old AC becomes `historical`, new ACs `INV-AC-20..23`, canonical gets `AC supersession history`, G4 cleared, RPC list/§7/§10/known_limitation updated. Draft does not mutate canonical.
- Change packet frontmatter `supersedes` begins `[]` per draft workflow; at merge it becomes `["SPEC-0028 INV-AC-08"]` together with canonical old AC historical + history pointer.

### D4 — Compatibility / rollout

- Old method, old Admin valid payload/response, old CLI flags unchanged. New callers must use new scoped entry; new Admin BFF strict decoding rejects misspelled fields. Old Admin BFF has no scoped route -> 404; old Inventory has no scoped RPC -> `UNIMPLEMENTED`. New Admin/CLI never fall back to old RPC.
- Deployment: Inventory supports scoped RPC first; then Admin BFF with new route; then operators use `-warehouses`. Rollback: stop using scoped route/flag; no reverse stock operations, no ledger rollback; keep state.
- Old BFF/new-field runtime test is not possible in current checkout (old binary unavailable); the contract-level safeguard is a new route absent from the old router. New BFF tests cover strict decode and no-fallback on `UNIMPLEMENTED`.

### D5 — Tests / oracle plan

- Real MySQL integration around `applyInventoryOperation`: W1 missing/failed + W2 DONE, select W1; cleared blocker -> SUCCEEDED + W1 DONE; still-missing -> OK `PARTIAL`/skipped (not SUCCEEDED); warehouse-only/intersection; duplicate/empty intersection; non-first DONE; unknown/unmatched; invalid and precedence; default legacy tests unchanged; repeat success call no double action; pending semantics.
- Admin handler tests: new scoped route JSON + scoped RPC; strict unknown field rejection; legacy route rejects `warehouse_ids`; old route still works. In-process Admin HTTP→generated gRPC client→server connection test (minimum gRPC entry seam) and a `UNIMPLEMENTED` no-fallback test asserting old RPC call count zero. A full old BFF run is not reproducible in current code; document residual for review.
- CLI parser/helper tests for `-warehouses`; CLI logs summary.
- High-risk: red seam test before selection implementation (record commit + actual failing expected behavior); after implementation same-head real-MySQL E2E twice, `-race`, negative/concurrency tests with zero side effects, `make proto-guard`, governance and `git diff --check`.

## Known scope limits / open questions

- No new UI; recovery surface is new Admin route / gRPC / CLI. No auth model change.
- No performance target; selection scans the single operation's items inside its existing lock transaction.
- No production rollout executed; old BFF cannot be runtime-tested here.
- No unresolved spec clarification after the 3 answers.
