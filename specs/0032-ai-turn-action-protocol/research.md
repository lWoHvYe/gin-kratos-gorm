# Research — AI Turn 与 turn-scoped Action（AI-TURN-ACTION-01）

## Sources

- [SPEC-0007 agentic chat](../0007-ai-chat/spec.md) §3.1–§3.3, §5–§7
- [SPEC-0006 tools/HITL](../0006-ai-tools-hitl/spec.md) §3.1–§3.3, §5
- [ADR-0004](../../docs/adr/0004-p3-0-contract-and-production-scope.md): P3-1 needs its own Turn/Action Spec/ADR covering turn identity, session concurrency, draft/confirm, cancellation, recovery and mesh read-only allowlist
- [ADR-0019](../../docs/adr/0019-ai-hitl-tool-safety.md), [ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md)
- Current `internal/services/ai/{service,session,cart_draft_store,cart_draft_tool,adk_hitl,context}.go`
- [docs/ai-design.md](../../docs/ai-design.md), [docs/ai-hardening-review.md](../../docs/ai-hardening-review.md)

## Decisions

### D1 — Turn identity is server-issued; one live turn is leased in Redis

- **Decision**: Generate an opaque turn id at the server for each accepted `AIChat` request. The active lease occupies the existing Redis with key `ai:turn:active:<user>:<session-hash>` and an `NX` value. Release is a compare-and-delete script in a defer. TTL is the existing chat timeout plus a small grace period. `ai:turn:done:<turn-id>` marks success and carries the owner/admin/session identity for the action confirmation window.
- **Rationale**: Sessions, rate limits and HITL checkpoint state already depend on Redis; no schema/migration or new dependency is needed. A lease plus TTL lets a crash recover without a scanner. Server issuance prevents client/model input from selecting another turn.
- **Alternatives**: Postgres/MySQL turn table (new migration, more state; unnecessary for a live lease); in-process mutex (breaks across replicas/restarts); queue concurrent requests (requires a durable wait state and timeout semantics).

### D2 — A turn terminates only once; history is appended only for successful turns

- **Decision**: A turn is accepted only after validation and active-lease acquisition. On successful non-empty answer, append the existing user+assistant pair and mark the turn done before exposing the final done/draft events. On rejected/cancelled/error/empty-answer paths, do not set done and do not append a partial assistant message. The existing stream timeout/cancellation context supplies the bound. There is no automatic resume or replay.
- **Rationale**: Aligns the new boundary with existing append semantics and avoids partial assistant history. Recovery is bounded by lease TTL; retry is a new turn.
- **Alternatives**: Persist every partial turn (new durable state, unrelated to v1); reuse a client-supplied turn id (new idempotency surface not required by this slice).

### D3 — Action id is the existing proposal id; action records are turn-bound

- **Decision**:
  - For `draft_cart`, the existing `draft_id` remains the action id. The stored draft adds `turn_id`, and both read and complete require the owning user and a current `done` marker. Legacy records lacking `turn_id` fail closed.
  - For admin `campaign_draft`, a server-generated action id is stored with the exact `campaignDraftOutput`, owner, admin flag, turn id and draft hash. The `draft_campaign` tool publishes this proposal through the turn's action sink rather than only returning JSON to the model. A successful turn activates it via the same done marker.
  - `AIChatEvent` gains additive `turn_id`, `action_id`, `action_type`; `draft_json` keeps its existing payload shape for old clients.
- **Rationale**: Keeps the existing draft flows and their confirmation end points as the only write path while making the proposed draft non-forgeable across users and turns. It also makes the admin HITL draft auditable from the same Chat turn.
- **Alternatives**: A new write endpoint for both actions (violates draft→confirm boundary); encode the action id only in model text (not trustworthy); create a generic action database table (out of v1 scope).

### D4 — Admin campaign HITL must be started from the same admin Chat turn

- **Decision**: Add `turn_id` and `action_id` to the admin campaign Start request. The AI service verifies: action is a campaign action, owner is the requesting admin, turn is done and admin, the action record's stored turn matches, and the stored draft hash matches. Start then reuses the stored draft output rather than rebuilding arbitrary fields. A missing/invalid/turn-mismatched/old/unbound Start fails closed with a non-retryable validation/not-found/conflict result and creates no checkpoint. After Start, existing Check/Resume/Abort and promotion save semantics remain.
- **Rationale**: The clarify answer requires the same admin Chat turn and exact draft. Rebuilding from input fields would allow a different draft under a valid turn id. Reusing the stored output makes the binding meaningful.
- **Alternatives**: Accept any completed admin chat turn (weak binding); create an independent HITL turn (explicitly rejected by clarify); keep a legacy direct-start path (contradicts fail-closed).

### D5 — Fail-closed rollout, no data migration

- **Decision**: Existing unbound cart drafts and HITL checkpoints cannot be confirmed after the upgrade; users/admins regenerate. New fields are additive; old chat clients can ignore them. No DB schema/migration/new event type/background scanner. New Redis keys use TTLs tied to existing draft (10m) / HITL (30m) lifetimes; the done marker is retained at least 30m so a valid admin Chat action can be started.
- **Rationale**: Matches the clarify answer, prevents a silent old path, and avoids a migration/compat state machine. The 10m/30m lifetime is already the product contract.
- **Alternatives**: Accept legacy unbound records until their TTL (keeps a no-turn confirmation path); migrate old draft records (cannot reconstruct a truthful turn).

### D6 — Read-only allowlist is not widened; admin HITL has no new write owner

- **Decision**: Keep the existing AI read dependencies and all business write owners unchanged. The new action metadata lives in AI-owned Redis records only. Admin campaign writes remain in the promotion service via the existing admin BFF after Check; cart writes remain via the existing Cart RPC after the gateway confirm endpoint. v1 adds no write tool/RPC.
- **Rationale**: Preserves C4 and the original ADR-0019 boundary. The protocol is approval provenance, not a new business writer.
- **Alternatives**: Let AI call promotion/cart write endpoints directly (rejected by constitution and ADR-0019).

## Open implementation notes

- Per-turn action sink must not emit an action from another turn through `PopRecent`; the action's stored turn id is authoritative and events carry the current turn id only for actions produced by that turn.
- One action id is one proposal: a duplicate admin Start must not create a second checkpoint; a cart confirm remains the existing idempotent confirmed result.
- Existing HITL state (`INTERRUPTED/CONFIRMING/SAVED/FAILED`) stays the action's approval state; no second state machine is introduced.
- Admin web currently has no Chat UI; the contract is API-level for this slice. Do not claim the existing direct-start form is a valid source. Any UI adaptation must show the fail-closed outcome rather than bypass it.
