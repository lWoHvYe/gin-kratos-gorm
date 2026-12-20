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

- **Decision**: Generate an opaque turn id at the server for each accepted `AIChat` request. The active lease occupies existing Redis at `ai:turn:{<user>}:active:<session-hash>` (`SET NX`, value=turn id, TTL = Chat timeout + 5s). Release is a compare-and-delete script using a fresh short-timeout context (never the canceled request context). `ai:turn:{<user>}:done:<turn-id>` marks success with owner/session/admin; only an atomic terminal commit that checks the active lease is still this turn may set it. A stale turn that lost its lease must not write history/done/action. The `turnStore` is an injectable interface (Redis in production, explicit test double in unit tests; nil fail-closed, never skip leasing).
- **Rationale**: Sessions, rate limits and HITL checkpoint state already depend on Redis; no schema/migration or new dependency is needed. A lease plus TTL lets a crash recover without a scanner. Server issuance prevents client/model input from selecting another turn.
- **Alternatives**: Postgres/MySQL turn table (new migration, more state; unnecessary for a live lease); in-process mutex (breaks across replicas/restarts); queue concurrent requests (requires a durable wait state and timeout semantics).

### D2 — A turn terminates only once; history is appended only for successful turns

- **Decision**: A turn is accepted only after validation and active-lease acquisition and becomes client-visible at its first `turn_id` event; a failure before any event is an HTTP/gRPC error. Success linearizes at the atomic terminal commit (active lease still ours → set done) after a non-empty answer and before history append. Only then append the existing user+assistant history pair (append failure is warn-only), then emit draft/done. A cancellation/timeout before commit has no done/history; a cancel racing after commit does not undo it. Done-store failure is `UNAVAILABLE` with no history/action. No automatic resume/replay. BFF-synthesized mid-stream errors reuse the last forwarded turn id.
- **Rationale**: Aligns the new boundary with existing append semantics and avoids partial assistant history. Recovery is bounded by lease TTL; retry is a new turn.
- **Alternatives**: Persist every partial turn (new durable state, unrelated to v1); reuse a client-supplied turn id (new idempotency surface not required by this slice).

### D3 — Action id is the existing proposal id; action records are turn-bound

- **Decision**:
  - For `draft_cart`, the existing `draft_id` remains the action id. The stored draft adds `turn_id`; read/complete verify that record's owner and the **generating** turn's done marker. They take no current-turn input, so the same owner may confirm its earlier successful draft from a later turn; failed/cancelled generating turns and old unbound records fail closed. Legacy records lacking `turn_id` fail closed.
  - For admin `campaign_draft`, a server-generated action id is stored with the exact `campaignDraftOutput`, owner, admin flag, turn id, draft hash, payload and persisted state (`PROPOSED`/`CONSUMED`). The `draft_campaign` tool publishes this proposal through the turn's action sink rather than only returning JSON to the model. A successful turn activates it via the same done marker.
  - A turn may have many read-only tool calls but at most one action-bearing proposal. A second action-bearing proposal fails the whole turn (no done/history/action); it is not last-wins and no supersession pointer exists.
  - `AIChatEvent` gains additive `turn_id`, `action_id`, `action_type`; `draft_json` keeps its existing payload shape for old clients. The old per-user `PopRecent` cross-turn draft fallback is retired for Chat action events (AC-AIC-10 superseded at Release).
- **Rationale**: Keeps the existing draft flows and their confirmation end points as the only write path while making the proposed draft non-forgeable across users and turns. It also makes the admin HITL draft auditable from the same Chat turn.
- **Alternatives**: A new write endpoint for both actions (violates draft→confirm boundary); encode the action id only in model text (not trustworthy); create a generic action database table (out of v1 scope).

### D4 — Admin campaign HITL must be started from the same admin Chat turn

- **Decision**: Add `turn_id` and `action_id` to `StartCampaignDraftRequest`; Start uses only these IDs. The AI service loads the server-written action, verifies owner/admin/type, request turn equals the action's turn and is done, record is unexpired/`PROPOSED`, then recomputes the stored payload's hash against the stored `draft_hash`, and uses the exact stored payload (never caller draft fields). The request's legacy campaign fields/hash are not inputs. An atomic `PROPOSED`→`CONSUMED` claim before checkpoint creation makes Start one-shot; concurrent Start creates at most one checkpoint. Crash after claim before checkpoint leaves no checkpoint and retry is CONFLICT (fail closed). After Start, existing Check/Resume/Abort and promotion write semantics remain; checkpoint meta validates without live done/action reads.
- **Rationale**: The clarify answer requires the same admin Chat turn and exact draft. Rebuilding from input fields would allow a different draft under a valid turn id. Reusing the stored output makes the binding meaningful.
- **Alternatives**: Accept any completed admin chat turn (weak binding); create an independent HITL turn (explicitly rejected by clarify); keep a legacy direct-start path (contradicts fail-closed).

### D5 — Fail-closed rollout, no data migration

- **Decision**: Existing unbound cart drafts and HITL checkpoints cannot be confirmed after the upgrade; users/admins regenerate. New fields are additive; old chat clients can ignore them. No DB schema/migration/new event type/background scanner. New Redis keys use TTLs tied to existing draft (10m) / HITL (30m) lifetimes; the done marker is retained at least 30m. `PopRecent` is not an action source. This change **includes the admin Chat UI** (human gate requirement): a new admin-web AI assistant page uses existing admin `/api/admin/v1/ai/chat` (admin role), displays delta/tool/campaign draft actions, and calls Start/confirm/abort with the same turn_id/action_id. The old `CampaignDraftView` direct-Start path is disabled or clearly fail-closed; its manual preview/save remains. Admin-web typecheck/build and focused SSE/action-flow tests must pass.
- **Rationale**: Matches the clarify answer, prevents a silent old path, and avoids a migration/compat state machine. The 10m/30m lifetime is already the product contract.
- **Alternatives**: Accept legacy unbound records until their TTL (keeps a no-turn confirmation path); migrate old draft records (cannot reconstruct a truthful turn).

### D6 — Read-only allowlist is not widened; admin HITL has no new write owner

- **Decision**: Keep the existing AI read dependencies and all business write owners unchanged. The new action metadata lives in AI-owned Redis records only. Admin campaign writes remain in the promotion service via the existing admin BFF after Check; cart writes remain via the existing Cart RPC after the gateway confirm endpoint. v1 adds no write tool/RPC.
- **Rationale**: Preserves C4 and the original ADR-0019 boundary. The protocol is approval provenance, not a new business writer.
- **Alternatives**: Let AI call promotion/cart write endpoints directly (rejected by constitution and ADR-0019).

## Open implementation notes

- Per-turn action sink must not emit an action from another turn through `PopRecent`; only a current-turn sink action may be emitted. A no-sink turn sends no draft event.
- One action id is one proposal: a duplicate admin Start must not create a second checkpoint; cart confirm keeps existing idempotent result. More than one action-bearing proposal fails the whole turn.
- Existing HITL state (`INTERRUPTED/CONFIRMING/SAVED/FAILED`) stays the approval state; no second state machine is introduced. Check/Resume validate captured checkpoint meta, not a live done/action record.
- Redis connection/write failure is UNAVAILABLE, redis.Nil is NOT_FOUND, corrupt metadata/semantic conflicts are CONFLICT; add fault-injection tests. Do not preserve current mixed `Internal`/`NotFound` storage-error mapping.
- Admin web includes the new Chat UI in this change; the old direct-start form must be disabled or fail-closed explicitly, never bypass the turn policy. The UI must show the draft/action and use existing Start/confirm/abort routes, not reconstruct legacy fields.
