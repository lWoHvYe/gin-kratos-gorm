# Data Model — AI Turn / turn-scoped Action

This change adds **no relational schema, migration, or business event**. The model below is the Redis protocol state owned by the AI service; no new writer is introduced for Order/Payment/Inventory/Cart/Catalog.

## AI Turn

| Attribute | Meaning |
|---|---|
| `turn_id` | Opaque server-generated identity (never supplied by client/model). Returned in every event of the accepted turn. |
| `user_id` | Authenticated actor; comes from the existing server boundary. |
| `session_id` | Chat session scope, after existing trim/default/truncate handling. |
| `admin` | Whether this was the admin Chat agent. |
| state | Active lease until terminal; then done marker or no marker for failure/cancel. |

### Redis keys

| Key | Value / TTL | Writer |
|---|---|---|
| `ai:turn:active:<user>:<session-hash>` | `turn_id`; TTL = chat timeout + grace; `SET NX`; compare-and-delete on release | AI chat |
| `ai:turn:done:<turn_id>` | marker with user/session/admin; TTL covers both action lifetimes (≥30m) | AI chat, only after a successful non-empty answer |

### Turn transitions

```text
validated request
  -> acquire active lease (NX)
  -> ACTIVE
       -> success (non-empty answer): mark done -> release lease
       -> error / empty answer / timeout / client cancel: no done marker -> release lease
       -> process crash: lease expires by TTL
```

- A second request for the same `(user, session)` while the lease exists gets a concurrency failure before model/tool execution.
- Releasing a lease checks the stored value equals this turn's id, so an old turn cannot delete a newer turn's lease.
- A done marker is not authorization by itself; action confirmation also checks the action owner and type. A `turn_id` from another user/session is not accepted.
- No automatic replay/resume: after release/expiry, a client retry is a new turn.

## AI Action Proposal

| Attribute | Meaning |
|---|---|
| `action_id` | Existing `draft_id` for a cart action; server-generated id for a campaign action. |
| `action_type` | `cart_draft` or `campaign_draft`. |
| `owner_id` | Customer id or admin id, from the server boundary. |
| `turn_id` | Turn that produced the proposal. |
| `draft_hash` | Hash of the exact proposal payload for campaign; existing cart payload is stored verbatim. |
| `payload` | Existing cart draft object or exact `campaignDraftOutput` (`campaign`, `rule`, `notes`). |
| `state` | Proposal lifecycle: produced during an active turn, usable only after the turn is done; consumed/expired semantics below. |

### Cart action

- Existing key `ai:cart:draft:<draft_id>` keeps the draft JSON; the stored record adds `turn_id`. Existing owner/TTL (10m), recent list and done key semantics remain.
- `GetCartDraft` / `CompleteCartDraft` require owner match, non-empty `turn_id`, and a current done marker for that user/turn. Missing/expired/old unbound records return the existing not-found response and do not write the cart.
- Existing `ai:cart:done:<draft_id>` idempotent confirmed path stays; it returns success for the same owner without a second Cart write.
- A draft created in an active/failed/cancelled/expired turn never becomes confirmable because its turn never gets a done marker.
- `AI Action Proposal.state` also records superseded when another action proposal supersedes it in the same turn; only the last published action is usable (spec FR-012).

### Admin campaign action

- New Redis record `ai:action:<action_id>` holds `{owner_id, admin, turn_id, action_type, draft_hash, payload}` with TTL covering the existing HITL review window.
- The `draft_campaign` Chat tool publishes the exact `campaignDraftOutput` through the current turn's action sink; the successful-turn code stores the record and sends the action fields with the `draft` event.
- `StartCampaignDraft` consumes only this record: same admin owner, `admin=true`, turn done, action type/hash matches, record not already consumed. It uses the stored payload instead of rebuilding from arbitrary fields. Missing old fields or missing/expired binding is rejected with no checkpoint.
- After Start, existing checkpoint state is authoritative:

```text
INTERRUPTED -> CONFIRMING -> SAVED
      |             |
      +-----------> FAILED -> (Check) -> CONFIRMING -> SAVED
```

- Existing owner, draft hash, TTL (30m), one-shot Resume and CAS guards are retained. The checkpoint meta also carries the action/turn binding. A campaign action creates at most one checkpoint.

## Read-only boundary

- AI tool dependencies remain the existing read-only Catalog/Inventory/Order/AfterSales views. No write RPC/tool is added.
- Cart write remains `Cart.ConfirmCartDraft` behind the gateway's existing confirm route; campaign write remains promotion via admin BFF after Check, then Resume/Abort.
- Admin Chat does not add a write capability; it only records a proposal that must be confirmed by the human flow.
