# Data Model — AI Turn / turn-scoped Action

This change adds **no relational schema, migration, or business event**. The model below is the Redis protocol state owned by the AI service; no new writer is introduced for Order/Payment/Inventory/Cart/Catalog.

## AI Turn

| Attribute | Meaning |
|---|---|
| `turn_id` | Opaque server-generated identity (never supplied by client/model). Returned in every client-visible event of the accepted turn; first-event-before-failure has no visible turn. |
| `user_id` | Authenticated actor; comes from the existing server boundary. |
| `session_id` | Chat session scope, after existing trim/default/truncate handling. |
| `admin` | Whether this was the admin Chat agent. |
| state | Active lease until terminal; then done marker or no marker for failure/cancel. |

### Redis keys

| Key | Value / TTL | Writer |
|---|---|---|
| `ai:turn:{<user>}:active:<session-hash>` | `turn_id`; TTL = chat timeout + 5s; `SET NX`; compare-and-delete on release | AI chat |
| `ai:turn:{<user>}:done:<turn_id>` | marker with user/session/admin; TTL covers both action lifetimes (≥30m) | AI chat terminal commit only, and only if the active lease is still this turn |

### Turn transitions

```text
validated request
  -> acquire active lease (NX)
  -> ACTIVE
       -> success (non-empty answer): atomic terminal commit checks active == turn_id
            -> commit wins: set done -> append history -> emit draft/done -> release lease
            -> lease lost: no done/history/action -> release is a no-op for this turn
       -> error / empty answer / timeout / client cancel before commit: no done marker -> release lease
       -> process crash: lease expires by TTL (late handler terminal commit sees lease lost)
```

- A second request for the same `(user, session)` while the lease exists gets a concurrency failure before model/tool execution.
- Terminal commit and release both check the stored value equals this turn's id; a stale turn cannot write a done marker or delete a newer turn's lease.
- Release uses a fresh short-timeout context, not the canceled request context; if it fails, the TTL is the only fallback.
- A done marker is not authorization by itself; action confirmation also checks the action owner and type. A `turn_id` from another user/session is not accepted.
- No automatic replay/resume: after release/expiry, a client retry is a new turn.
- The active and done keys use the same `{<user>}` Redis Cluster hash tag so the atomic terminal-commit script is single-slot valid; the per-user tag is intentional and all keys about one turn are verified in the same slot test.
- `turn_id` only becomes client-visible at the first event; a failure before any event is an HTTP/gRPC error without an SSE turn event. Every later SSE event, including the BFF-synthesized mid-stream error, must reuse the last `turn_id`.

## AI Action Proposal

| Attribute | Meaning |
|---|---|
| `action_id` | Existing `draft_id` for a cart action; server-generated id for a campaign action. |
| `action_type` | `cart_draft` or `campaign_draft`. |
| `owner_id` | Customer id or admin id, from the server boundary. |
| `turn_id` | Turn that produced the proposal. |
| `draft_hash` | Hash of the exact proposal payload for campaign; existing cart payload is stored verbatim. |
| `payload` | Existing cart draft object or exact `campaignDraftOutput` (`campaign`, `rule`, `notes`). |
| `state` | Persisted action record state: `PROPOSED` or `CONSUMED` (campaign claim tombstone); eligibility also requires the owning turn's done marker. An uncommitted turn never becomes usable. There is no superseded state. |

### Cart action

- Existing key `ai:cart:draft:<draft_id>` keeps the draft JSON; the stored record adds `turn_id`. Existing owner/TTL (10m), recent list and done key semantics remain.
- `GetCartDraft` / `CompleteCartDraft` require owner match, non-empty `turn_id`, and a current done marker for that user/turn. Missing/expired/old unbound records return the existing not-found response and do not write the cart.
- Existing `ai:cart:done:<draft_id>` idempotent confirmed path stays; it returns success for the same owner without a second Cart write.
- A draft created in an active/failed/cancelled/expired turn never becomes confirmable because its turn never gets a done marker.
- A turn has one in-memory action-bearing sink count. More than one action-bearing proposal fails the whole turn (no done/history/action); there is no last-wins or superseded pointer (spec FR-012).
- Read/complete checks only the draft record's own generating turn + owner; a later turn by the same owner does not invalidate a still-valid earlier successful draft, and no current-turn input is accepted.

### Admin campaign action

- New Redis record `ai:action:<action_id>` holds `{owner_id, admin, turn_id, action_type, draft_hash, payload, state}` with TTL covering the existing HITL review window. `state` starts `PROPOSED`; a successful atomic claim sets `CONSUMED` (tombstone). The record is written by the server only.
- The `draft_campaign` Chat tool publishes the exact `campaignDraftOutput` through the current turn's action sink; the successful-turn code stores the record and sends the action fields with the `draft` event.
- `StartCampaignDraft` uses only `turn_id`+`action_id`: loads this record, verifies same admin owner, `admin=true`, request turn equals record turn, turn done, action type=`campaign_draft`, record unexpired/unconsumed, and recomputes the stored payload's hash to compare with stored `draft_hash`. It uses the stored payload, never rebuilds from old fields. The atomic claim (`PROPOSED`→`CONSUMED`) happens before checkpoint creation; a crash after claim leaves no checkpoint and retry is `CONFLICT` (fail closed). Concurrent Start can create at most one checkpoint.
- After Start, existing checkpoint state is authoritative:

```text
INTERRUPTED -> CONFIRMING -> SAVED
      |             |
      +-----------> FAILED -> (Check) -> CONFIRMING -> SAVED
```

- Existing owner, draft hash, TTL (30m), one-shot Resume and CAS guards are retained. Checkpoint meta carries action/turn/draft_hash; Check/Resume verify that captured meta (and the existing request campaign/rule hash), not a live done/action record that may expire. A campaign action creates at most one checkpoint.

## Read-only boundary

- AI tool dependencies remain the existing read-only Catalog/Inventory/Order/AfterSales views. No write RPC/tool is added.
- Cart write remains `Cart.ConfirmCartDraft` behind the gateway's existing confirm route; campaign write remains promotion via admin BFF after Check, then Resume/Abort.
- Admin Chat does not add a write capability; it only records a proposal that must be confirmed by the human flow.
- `draft`/action events only come from this turn's action sink. The old `PopRecent` cross-turn/user recent draft fallback is not used (spec FR-013); the old canonical AC-AIC-10 is superseded at Release.
