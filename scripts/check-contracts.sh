#!/bin/sh
# Contract gate for the cross-service surfaces that carry group/refund facts.
set -eu
cd "$(dirname "$0")/.."
python3 scripts/check-proto-evolution.py
go test ./internal/platform/events -count=1
go test ./internal/services/admin ./internal/services/gateway -run 'TestOpenAPI' -count=1

# The generated TypeScript must match the committed OpenAPI specs byte-for-byte.
(cd frontend && pnpm generate:api >/dev/null)
# C-B v2 event types must match the bound contracts/ai schema (SPEC-0042 R3).
(cd frontend && node packages/api/scripts/gen-cb-events.mjs >/dev/null)
git diff --exit-code -- frontend/packages/api/src/generated
