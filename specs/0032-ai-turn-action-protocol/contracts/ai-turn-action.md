# Contract — AI Turn / turn-scoped Action v1

## AIChat additions

Existing request/field meanings stay. Additive response fields (old clients may ignore them):

| Field | Type | Meaning |
|---|---|---|
| `AIChatEvent.turn_id` | string | Server-issued turn identity; same on every event of an accepted turn |
| `AIChatEvent.action_id` | string | Present on a `draft` event: cart `draft_id` or campaign action id |
| `AIChatEvent.action_type` | string | `cart_draft` or `campaign_draft` on that `draft` event |

Existing `draft_json` remains the existing payload: cart draft for `cart_draft`; `campaignDraftOutput` (`campaign`, `rule`, `notes`) for `campaign_draft`. Other event types (`delta`, `tool`, `error`, `attribution`, `done`) keep their semantics and carry `turn_id` when emitted by the AI service.

A client-visible accepted turn begins at the first event carrying `turn_id`. If the gRPC/HTTP call fails before any event (including the BFF's first `Recv`), there is no client-visible turn and no turn id is required in the HTTP error. After acceptance, the BFF MUST forward `turn_id` on every event; if it synthesizes a mid-stream error (for example a `Recv` failure), it MUST reuse the last forwarded event's `turn_id`. `turn_id` is never accepted from the request body or model arguments and is never used as authorization. `user_id`/admin still come from the existing server boundaries.

## Turn lease, terminal commit, cancellation

- Same `(user_id, session_id)` with an active turn: fail with gRPC `ABORTED` before any model/tool call and before appending history; no session/business state changes. A concurrent race has exactly one winner.
- Different user or different session: independent. There is no queue.
- Active lease key/value and TTL are defined in data-model; the value is this turn's server-issued id. Release is a compare-and-delete that uses a fresh short-timeout, non-canceled context, not the already-canceled request context. Release failure may only fall back to TTL and must not delete another turn's lease.
- **Success linearization**: after a non-empty answer and before history append/success events, run an atomic Redis terminal-commit check: if the active lease still equals this turn id, set the done marker; otherwise the old turn loses (it MUST NOT append history, set done, send a success/draft action event, or expose a confirmable action). `ABORTED`/an error event with this turn id may be returned if the stream is still live. Only after a successful commit is the existing history pair appended (append failure is warn-only), then draft/action and done events may be sent. A send failure after commit does not revoke the committed success/action.
- **Failure/cancel/timeout/empty-answer before commit**: no done marker, no assistant history append. The stream context can be canceled; terminal cleanup still uses its fresh short context. A cancel/timeout racing after the terminal commit does not undo the committed outcome (commit wins). A `done` store failure means no done/no history/no action and fails closed.
- Lease expiry/restart: no automatic resume, replay, or manual cleanup. A later request starts a normal new turn after the old lease expires. TTL = configured Chat timeout + 5s.

## Action proposal and cardinality

A turn may make many ordinary read-only tool calls but MUST carry at most one action-bearing proposal (`draft_cart` or `draft_campaign`). If a second action-bearing proposal is emitted in the same turn, the whole turn fails: no done marker, no assistant history append, and none of that turn's drafts/actions are confirmable. This is not last-wins and does not require a persisted supersession pointer. The known action-bearing sink is a server-owned in-memory counter for that turn; normal read-only tool calls are unlimited.

Only actions published through the current turn's action sink are emitted. V1 MUST NOT use `PopRecent`/the per-user recent list to emit a prior turn's cart draft as this turn's draft event; with no current-turn sink action there is no `draft` event. This intentionally revises canonical AC-AIC-10's "sink or PopRecent" behavior (Release must mark the old AC historical and map to the new AC).

## Action confirmation

### Cart draft (existing endpoints)

- `GetCartDraft` / `CompleteCartDraft` still require `user_id` + `draft_id`; they have no "current turn" input. The draft record carries its generating `turn_id` and owner.
- Read/complete require that the draft owner matches and that the **generating turn** has a current done marker (plus the existing draft TTL/validity). There is no "A confirms from a later turn is rejected": same owner may confirm a still-valid draft from an earlier successful turn after starting a new turn. The non-success cases are: a generating turn that failed/cancelled/timed out (no done), unknown/expired record, unbound legacy record, or wrong user.
- Cross-user, failed/cancelled generating turn, expired/unknown ID or legacy unbound records return not found (no payload/Cart write). Same-owner later-turn confirmation of its earlier successful draft remains valid while its own TTL/state permit it.
- Successful confirmation keeps existing price/stock/`confirmed`/`Complete` behavior and existing idempotency; duplicate success is not a new Cart write. The existing done/idempotent branch may still report already-confirmed without a new action or new business write.
- Old draft records without `turn_id` are not confirmable; `GetCartDraft`/`CompleteCartDraft` return not found for a new confirmation path. An already-completed old record's idempotent read may remain, but never creates a new write.

### Admin campaign HITL

New fields on `StartCampaignDraftRequest`:

| Field | Type | Meaning |
|---|---|---|
| `turn_id` | string | The successful admin Chat turn that produced the campaign action |
| `action_id` | string | Server-issued campaign action id from that turn's draft event |

`StartCampaignDraft` MUST use only `turn_id` and `action_id`; legacy `name/type/threshold_cent/discount_cent/percent/days/budget_cent/per_user_limit` fields (and any caller campaign/rule/draft hash) are not inputs and MUST be ignored, not used to rebuild or choose a draft. Missing/malformed ids are `INVALID_ARGUMENT` even if legacy fields are present.

The AI service loads the server-written action record `ai:action:<action_id>` and MUST verify all of: current admin owns it; action's `action_type == campaign_draft`; its recorded `turn_id` equals the request's `turn_id`; that turn has a current done marker with admin=true; the action is unexpired and not consumed. It recomputes the hash of the stored payload and compares it with the stored `draft_hash` (the server does this; the caller never supplies a hash). Only after these checks does it use the exact stored payload to create the checkpoint. It never reads or re-builds the draft from legacy request fields.

Start's claim is atomic and one-shot: concurrent/duplicate Start for the same action can create at most one checkpoint; the action has a retained consumed state (tombstone) for its TTL so a duplicate is `CONFLICT`, not a silent second checkpoint. The claim is committed before checkpoint creation; a crash after claim leaves no checkpoint and a retry remains `CONFLICT` (fail closed; re-run admin Chat for a new action). Wrong type/owner/admin, missing/expired action or old unbound data are not-found; turn mismatch/not-done/not-admin, consumed, corrupt stored hash/payload are conflict. The full matrix is below.

After Start, existing Check/Resume/Abort requests and their HITL state guards remain. The checkpoint records the action/turn/draft hash. `Resume` still requires CONFIRMING and `Check` still derives CONFIRMING from INTERRUPTED/FAILED; the existing request `campaign/rule` → `requestDraftHash` check against the checkpoint meta remains (draft mismatch `CONFLICT`). Check/Resume MUST NOT re-read the live done marker or action record after Start, because those TTLs may expire during the existing 30m HITL window; the checkpoint meta already captured the action/turn/draft hash. Hash covers campaign+rule only; `notes` are not part of the draft hash and are not a security binding.

### Error classification

| Situation | Result | Side effect |
|---|---|---|
| Same-session active turn | `ABORTED` | none (no model/tool/history) |
| Terminal commit finds lease lost/replaced | `ABORTED` (or a same-turn_id SSE error if headers already sent) | no history/done/action; old release cannot remove new lease |
| done marker or turn/action store connection/write failure | `UNAVAILABLE` | no commit/no history/action; fail closed before tools for acquire/read failures |
| Missing/malformed `turn_id`/`action_id` for Start | `INVALID_ARGUMENT` | no checkpoint |
| Missing/expired action or wrong owner/admin flag or wrong action type or legacy unbound record | `NOT_FOUND` | no checkpoint/Cart write |
| Request turn ≠ action turn, turn not done/admin, action consumed, corrupt stored payload/hash mismatch | `CONFLICT` | no checkpoint/Cart write |
| Check/Resume request campaign/rule hash mismatch (existing) | `CONFLICT` | no checkpoint/business write |
| Redis connection error on existing meta read | `UNAVAILABLE` (not a silent NOT_FOUND/Internal) | no write |
| Redis `Nil` for absent record | `NOT_FOUND` | no write |
| Existing rate/budget/disabled/cancel semantics | unchanged | unchanged |

## State writers and no-write boundary

- Turn active/done state: AI service only.
- Cart draft/turn binding: AI draft store only.
- Campaign action/checkpoint/turn binding: AI service only.
- Business writes: existing Cart confirm and promotion admin BFF only. No new AI write RPC/tool.
- Read-only AI dependencies allowlist is unchanged; only `draft_campaign`/`draft_cart` pure draft proposals are exposed, never a write tool.

## Compatibility / rollout

- Additive proto fields; old Chat clients that ignore them still work for new turns. The PopRecent cross-turn draft fallback is intentionally removed (see above); no `draft` event is emitted for a prior turn's recent draft.
- Old unbound drafts/checkpoints fail closed after upgrade; users/admins regenerate. No migration or backfill. Old Check/Resume/Abort on a still-valid bound checkpoint keep existing semantics; old unbound Check/Resume must not be able to confirm. An explicit abort of an old unbound checkpoint may only use its existing owner check and never writes business; if treated as missing it is `NOT_FOUND`.
- This v1 includes the admin Chat UI (human Spec gate requirement): admin-web must show the streamed answer/tool/campaign draft action and call the existing Start/confirm/abort routes with the same `turn_id`/`action_id`. The old `CampaignDraftView` direct-start path is disabled/clearly fail-closed and points to the AI assistant; manual draft preview/save remains. Admin-web typecheck/build and focused SSE/action-flow tests must pass; no fake draft and no old-Start fallback.
- Rollback: stop deploying/using the new flow behind the existing AI flag/config; old AI paths remain; no schema and no reverse business writes. Actions/checkpoints naturally expire by TTL.
