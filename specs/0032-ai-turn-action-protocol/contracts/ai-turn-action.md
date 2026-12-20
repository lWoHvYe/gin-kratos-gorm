# Contract — AI Turn / turn-scoped Action v1

## AIChat additions

Existing request/field meanings stay. Additive response fields (old clients may ignore them):

| Field | Type | Meaning |
|---|---|---|
| `AIChatEvent.turn_id` | string | Server-issued turn identity; same on every event of an accepted turn |
| `AIChatEvent.action_id` | string | Present on a `draft` event: cart `draft_id` or campaign action id |
| `AIChatEvent.action_type` | string | `cart_draft` or `campaign_draft` on that `draft` event |

Existing `draft_json` remains the existing payload: cart draft for `cart_draft`; `campaignDraftOutput` (`campaign`, `rule`, `notes`) for `campaign_draft`. Other event types (`delta`, `tool`, `error`, `attribution`, `done`) keep their semantics; after a turn is accepted they also carry `turn_id`.

`turn_id` is never accepted from the request body or model arguments and is never used as authorization. `user_id`/admin still come from the existing server boundaries.

## Turn lease and concurrency

- Same `(user_id, session_id)` with an active turn: fail with gRPC `ABORTED` before any model/tool call and before appending history; no business state changes. A concurrent race has exactly one winner.
- Different user or different session: independent.
- Successful terminal / failure / cancellation / timeout / lease expiry: next request allowed.
- Cancellation or failure: no `ai:turn:done` marker and no incomplete assistant history append.
- No reconnect/resume: an absent terminal response is retried only as a new turn.

## Action confirmation

### Cart draft (existing endpoints)

- `GetCartDraft` / `CompleteCartDraft` still require `user_id` + `draft_id`.
- New stored draft records carry `turn_id`. Both read and complete require a done marker for that owner and turn. Old records without `turn_id` fail closed as not found.
- Cross-user or cross-turn ids return not found; no draft content or Cart write is leaked.
- Successful confirmation keeps existing price/stock/`confirmed`/`Complete` behavior and existing idempotency; duplicate success is not a new Cart write.

### Admin campaign HITL

New fields on `StartCampaignDraftRequest`:

| Field | Type | Meaning |
|---|---|---|
| `turn_id` | string | The successful admin Chat turn that produced the campaign action |
| `action_id` | string | Server-issued campaign action id from that turn's draft event |

`StartCampaignDraft` requires both fields. It accepts only a campaign action whose owner is the requesting admin, whose recorded turn is done and admin, and whose stored draft hash matches the stored payload; it uses that stored payload and does not rebuild a new draft. The legacy name/type/threshold/discount/days/budget/per-user fields are not a fallback path: without a valid Chat-origin action the request is rejected without creating a checkpoint.

Existing Check/Resume/Abort requests and their HITL state guards remain. The checkpoint records the action/turn/draft hash. `Resume` still requires CONFIRMING and `Check` still derives CONFIRMING from INTERRUPTED/FAILED; draft mismatch continues to be CONFLICT. Changing these old paths is out of scope.

### Error classification

| Situation | Result | Side effect |
|---|---|---|
| Same-session active turn | `ABORTED` | none (no model/tool/history) |
| Missing/malformed `turn_id`/`action_id` for Start | `INVALID_ARGUMENT` | no checkpoint |
| Action/turn not found, expired, wrong owner, or legacy unbound record | `NOT_FOUND` | no checkpoint/Cart write |
| Campaign turn not done / action already consumed | `CONFLICT` | no checkpoint |
| Draft hash/action mismatch | `CONFLICT` | no checkpoint/Cart write |
| Redis/turn state unavailable | `UNAVAILABLE` | no model/tool; no state mutation |
| Existing rate/budget/disabled/cancel semantics | unchanged | unchanged |

## State writers and no-write boundary

- Turn active/done state: AI service only.
- Cart draft/turn binding: AI draft store only.
- Campaign action/checkpoint/turn binding: AI service only.
- Business writes: existing Cart confirm and promotion admin BFF only. No new AI write RPC/tool.

## Compatibility / rollout

- Additive proto fields; old Chat clients that ignore them still work for new turns.
- Old unbound drafts/checkpoints fail closed after upgrade; users/admins regenerate. No migration or backfill.
- Existing admin `CampaignDraftView` directly calling Start with old fields is not a valid post-change source; it must go through an admin Chat turn or a later UI adaptation. It must not be allowed to bypass this contract.
- Rollback: stop deploying/using the new flow behind the existing AI flag/config; old AI paths remain; no schema and no reverse business writes. Actions/checkpoints naturally expire by TTL.
