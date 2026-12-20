# Quickstart / Validation — Inventory Replay 仓粒度选择

**Change**: `INV-REPLAY-WAREHOUSE-01` (SPEC-0031)  
**Contract**: [contracts/replay-scope.md](contracts/replay-scope.md)

## Prerequisites

- Repository at the implementation HEAD; read [docs/development.md §1](../../docs/development.md) before Go cache commands.
- Real MySQL available locally (repo compose `make run-infra` or an equivalent test DB). The `seckillTestDB` fixture skips without `TEST_MYSQL_DSN`; a SKIP is not a PASS.
- Generated protobuf code must be regenerated (`protoc` available; codegen must be committed before compiled tests).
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

Inventory tests use a per-package DB name:

```bash
export INVENTORY_TEST_DSN="$(scripts/test-dsn.sh "$TEST_MYSQL_DSN" inventory)"
```

## Red seam (before selection implementation)

After contract scaffold plus tests, before the selection logic is implemented:

```bash
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test ./internal/services/inventory \
  -run 'TestReplaySameSKUWarehouseScope' -count=1
```

Expected red: the target selector/summary test fails on the missing behavior. It must fail because the new scoped path ignores the warehouse filter (or returns an incomplete summary), not because of compile/package errors. Record commit, command, exit and actual assertion under `.tmp/review/INV-REPLAY-WAREHOUSE-01/RED-SEAM.md`.

The key red assertions:

- same SKU: W1 `MISSING`/`FAILED_PERMANENT`, W2 `DONE`; select W1 succeeds only after selection is implemented; W2 ledger/outbox unchanged;
- W1 still missing after retry returns OK summary `status=PARTIAL`, `skipped_items>0`, never fake `SUCCEEDED`;
- `DONE` in selection => `CONFLICT` zero reset; unknown/unmatched => `NOT_FOUND` zero reset (precedence);
- invalid/non-positive => `INVALID_ARGUMENT`; invalid later item gives no partial reset.

## Green verification (after implementation / convergence)

```bash
# regenerate protobuf first; commit only if clean
make proto
make proto-guard

# real MySQL: new tests + unchanged legacy replay tests
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test ./internal/services/inventory \
  -run 'TestReplaySameSKU' -count=1

# same environment, same HEAD, second consecutive real-seam run (high-risk)
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test ./internal/services/inventory \
  -run 'TestReplaySameSKU' -count=1

# concurrency / race
TEST_MYSQL_DSN="$INVENTORY_TEST_DSN" go test -race ./internal/services/inventory \
  -run 'TestReplaySameSKUWarehouseScope' -count=1

# Admin: new scoped route, strict decoder, no fallback, real gRPC wiring seam
go test ./internal/services/admin -run 'TestReplayInventoryOperation' -count=1

# CLI parser/helper tests and compile path
go test ./cmd/inventory -count=1

# regenerate admin TS if admin.yaml changed
(cd frontend && pnpm run generate:api)
git diff --check
python3 scripts/governance_check.py --base 19c2c03
make governance-check-test
```

Expected green:

- Existing `TestReplayMissingCancelItem`, `TestReplaySameSKU*` legacy tests PASS unchanged.
- W1 rearmable → summary `SUCCEEDED` (W1 DONE); W1 still blocked → summary `PARTIAL` with skipped count, not `SUCCEEDED`.
- Selected `DONE` → `CONFLICT` no state/counter/ledger/outbox change. Unknown/unmatched → `NOT_FOUND` with precedence over DONE conflict. Invalid ID → `INVALID_ARGUMENT`.
- Old Admin `/replay`, old gRPC method and old CLI flags unchanged. New `replay-scoped` route requires strict JSON and returns summary; unknown field rejected before downstream call. New Admin/CLI never fall back to old RPC on `UNIMPLEMENTED` (old RPC call count zero in the test).
- No schema migration, no new state/event or background scanner.

## Negative / mutation checks

1. Remove warehouse filter on a scoped request → selection behaves like legacy SKU-only and rejects when any selected SKU warehouse is `DONE`; old guard is preserved.
2. Add selected `DONE` as a non-first item → whole request `CONFLICT`; assert every item/counter snapshot and ledger/outbox counts unchanged.
3. Unknown warehouse or later unmatched SKU → `NOT_FOUND` before any reset; assert no partial mutation and precedence.
4. Run two overlapping replay requests concurrently using a real lock/barrier; allow a logically valid single/double success, but assert exactly one real stock/ledger/outbox action.
5. Simulated old Inventory (`UNIMPLEMENTED` on scoped RPC) and Admin hidden test: error returned, old RPC call count zero. Old BFF has no scoped route (new route 404) — this is a structural compatibility boundary, not a runtime old-binary test.
6. Malformed/unknown JSON to the new Admin endpoint → `INVALID_ARGUMENT`, no downstream call.
7. Same scope repeated after success → `CONFLICT`, no second stock action.

## Evidence retained (not committed)

`.tmp/review/INV-REPLAY-WAREHOUSE-01/`: baseline/red/green commands & exit codes, negative and concurrency outputs, `ANALYZE.md`, `PRE-REVIEW.md`, `CODE-REVIEW.md`, `HUMAN-DECISION.md`, final release evidence. AC status + Release are written only by reviewer/human.
