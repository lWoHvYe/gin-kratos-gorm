# Quickstart / Validation — Inventory Replay 仓粒度选择

**Change**: `INV-REPLAY-WAREHOUSE-01` (SPEC-0031)  
**Contract**: [contracts/replay-scope.md](contracts/replay-scope.md)

## Prerequisites

- Repository clean baseline with the change checked out; read [docs/development.md §1](../../docs/development.md) before Go cache commands.
- Real MySQL available locally (the repo compose `make run-infra` or an equivalent test DB). The `seckillTestDB` fixture skips without `TEST_MYSQL_DSN`; a SKIP is not a PASS.
- Generated protobuf code must be regenerated (`protoc` available, or CI will fail compiled tests until codegen is committed).
- Use the repository-local Go caches:

```bash
export GOCACHE="$PWD/.tmp/gocache" GOTMPDIR="$PWD/.tmp/gotmp"
export GOMODCACHE="$PWD/.tmp/modcache" GOPATH="$PWD/.tmp/gopath"
export GOSUMDB=off GOFLAGS=-mod=readonly GOPROXY=off
export PATH="$PWD/.tmp/bin:$PATH"
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'
export TEST_NATS_URL='nats://127.0.0.1:4222'
export TEST_REDIS_ADDR='127.0.0.1:6379'
```

The inventory integration DB name must be derived per package:

```bash
export INVENTORY_TEST_DSN="$(scripts/test-dsn.sh "$TEST_MYSQL_DSN" inventory)"
```

## Red seam (before implementation)

After adding the new scoped request surface and tests but before selection logic is implemented, the same-head red run must fail on the missing behavior:

```bash
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test ./internal/services/inventory \
  -run 'TestReplaySameSKUWarehouseScope' -count=1
```

Expected red: the target selector test fails (not a pass); record commit, command, exit, and actual assertion message under `.tmp/review/INV-REPLAY-WAREHOUSE-01/`. The red test must specifically reach the scoped selection path and prove that same-SKU `W2 DONE` does not block replaying selected `W1`.

## Green verification (after implementation / convergence)

```bash
# regenerate protobuf first; commit only if clean
make proto
make proto-guard

# real MySQL: the new warehouse-scope tests + unchanged existing replay tests
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test ./internal/services/inventory \
  -run 'TestReplaySameSKU' -count=1

# same environment, same HEAD, second consecutive real-seam run (high-risk rule)
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test ./internal/services/inventory \
  -run 'TestReplaySameSKU' -count=1

# concurrency / race
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test -race ./internal/services/inventory \
  -run 'TestReplaySameSKUWarehouseScope' -count=1

# Admin handler contract: scoped call only when warehouse_ids is non-empty; old path unchanged
go test ./internal/services/admin -run 'TestReplayInventoryOperation' -count=1

# CLI parser / compile path
go test ./cmd/inventory -count=1

# docs/generated OpenAPI consistency (if admin.yaml changes)
(cd frontend && pnpm run generate:api)
git diff --check
python3 scripts/governance_check.py --base HEAD~1
make governance-check-test
```

Expected green:

- `[inventory]` focused tests PASS.
- W1 `MISSING` + W2 `DONE`, `warehouse_ids: [1]` → W1 is replayed/converges; W2 unchanged `DONE`, no extra ledger/outbox.
- W1 and W2 selected → `CONFLICT`, no state/counter/ledger/outbox change.
- unknown/non-matching selector → `NOT_FOUND`, no state change; non-positive ID → invalid input.
- old SKU-only and no-filter behaviors still pass; no schema migration or background scanner.

## Negative / mutation checks (temp copies or test-local fixtures)

1. Remove warehouse filter → old SKU-only path must still reject when any SKU warehouse is `DONE`; demonstrates the old guard is preserved.
2. Add selected `DONE` as a non-first item → entire request `CONFLICT`; assert every item and counter snapshot unchanged and ledger/outbox counts unchanged.
3. Unknown warehouse or a later unmatched SKU → `NOT_FOUND` before any reset; assert no partial mutation.
4. Run two overlapping replay requests concurrently; after one succeeds, the second cannot create a second ledger/stock action.
5. Remove/rename the scoped RPC on a simulated old server → call fails `UNIMPLEMENTED`; Admin must not fall back to old RPC. (Use the gRPC status/contract test, not a production mutation.)

## Evidence to retain (not committed)

`.tmp/review/INV-REPLAY-WAREHOUSE-01/`: baseline/red/green commands & exit codes, negative and concurrency outputs, `PRE-REVIEW.md`, `CODE-REVIEW.md`, `HUMAN-DECISION.md`, and final release evidence. AC status + Release are written only by reviewer/human.
