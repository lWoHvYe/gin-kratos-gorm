# Quickstart Validation — AI Turn / turn-scoped Action

## Prerequisites

- Redis available (set `TEST_REDIS_ADDR`) and the normal repo Go toolchain.
- Existing AI tests use the usual local test environment; no new database/migration.
- Do not enable a production AI flag or call a write RPC from a tool; these are read-only/draft-confirm flows.

## Core validation

1. **Turn identity / single-flight (real Redis):** call `Chat` with a fake blocking agent; read the first event and assert `turn_id` is present. Start a second `Chat` for the same user/session and assert `ABORTED` before agent invocation. Use another session or user and assert it runs. Release the first agent; the same session starts a new turn. Inspect Redis lease TTL/release.
2. **Failure/cancel:** cancel or fail the first turn; assert no done marker, no incomplete assistant history and a new request can use the session. Simulate an expired lease and assert no manual cleanup is needed.
3. **Cart action:** generate a `draft_cart` inside a successful turn; confirm via the existing gateway confirm path and assert one Cart write. Repeat after success for idempotency. Try confirm before done, after failed/cancelled turn, from another user or with an old unbound record; all must not write.
4. **Admin campaign action:** have the admin Chat turn produce `draft_campaign`; capture `turn_id`/`action_id` from the draft event. Call `StartCampaignDraft` with turn/action ids; assert its draft matches the stored action and existing Check/Resume/Abort flow still works. Call Start with an old payload, another admin's turn, expired/wrong action or after consumption; expect invalid/not-found/conflict with zero checkpoint.
5. **No write boundary:** run a semantic check of AI tool dependencies and assert no write tool/RPC is added. Existing cart/campaign write owners remain unchanged.

## Commands (fill the exact test filter after tasks are generated)

```bash
export TEST_REDIS_ADDR=...                 # real Redis for turn/action tests
go test ./internal/services/ai -run '<new AI turn/action tests>' -count=1
go test ./internal/services/ai -run '<new AI turn/action tests>' -count=1
go test -race ./internal/services/ai -run '<new AI turn/action tests>' -count=1
go test ./internal/services/admin ./internal/services/gateway -count=1
make proto-guard
go test ./...
```

Expected: all pass; the same-head real-Redis seam is run twice; no schema migration and no new outbound write dependency appear in the diff.
