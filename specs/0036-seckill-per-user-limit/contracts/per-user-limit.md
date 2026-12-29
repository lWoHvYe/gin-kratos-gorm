# Contract: Seckill `per_user_limit` 单件合同

Date: 2026-12-30
Change: `SECKILL-PER-USER-LIMIT-01`
Spec: [../spec.md](../spec.md)

## gRPC/API write contract

`CreateSeckillActivity` and `UpdateSeckillActivity` accept
`per_user_limit = 1` only.

| Request | Result |
|---|---|
| `per_user_limit = 1`, other required fields valid | existing create/update semantics |
| `per_user_limit = 0`, missing field, negative, or any value `> 1` | gRPC `InvalidArgument`; no activity row/version increment, no Inventory/Redis write, no qualification/message; update is rejected before DRAFT/version/duplicate checks |
| existing DRAFT with stored value 2, update request with value 1 | accepted as the normal conditional DRAFT/version update; stored value becomes 1 and version increments |
| existing DRAFT with stored value 2, update request still carries 2/0/other non-1 | `InvalidArgument`; stored row/version unchanged |

Error code: `apperr.CodeInvalidArgument` → gRPC `INVALID_ARGUMENT`.
The message identifies the field and the reason and contains
`per_user_limit must be 1`; the exact client-visible message may add the
fixed `seckill supports one item per user per activity` explanation.
The admin BFF (`internal/services/admin/seckill_handlers.go`) passes the
field through unchanged; no proto field, number, type, default, or generated
artifact changes.

Non-integer JSON and out-of-int32 numeric input are rejected by the existing
HTTP binding before a request reaches this int32 service field; values in the
int32 range `> 1` are rejected by the service rule.

## Publish contract

| Stored activity | Request | Result |
|---|---|---|
| DRAFT, `per_user_limit = 1`, not ended | existing publish | existing allocate/status/warmup flow |
| DRAFT, `per_user_limit != 1`, not ended | `PublishActivity` | `InvalidArgument` before Inventory allocate, status update, or Redis warmup; activity/version/stock/Redis unchanged |
| READY/ACTIVE, any stored value (including legacy non-1), not ended | `PublishActivity` | existing idempotent allocate/warmup path; no new qualification semantics |
| any status, ended/non-publishable | existing rejections | unchanged |

`PublishActivity` is the only DRAFT publication path. The scheduler's
`READY→ACTIVE` activation is not a DRAFT publish.

## Qualification runtime contract (unchanged)

- At most one qualification per `(activity_id, user_id)`; quantity is 1.
- Redis admission uses the existing user/token markers and DB unique keys.
- Legacy READY/ACTIVE non-1 rows do not receive additional eligibility.
- No new RPC, event, outbox row, schema object, or migration.

## Admin web contract

- The seckill create/edit form displays `per_user_limit` as fixed read-only 1
  with no editable `per_user_limit` control, and constructs create/update
  payloads with `per_user_limit: 1` only.
- Editing a stored legacy non-1 DRAFT row shows the old value as unsupported
  and requires explicit operator acknowledgement before the save action is
  enabled; the acknowledgement is scoped to the currently opened
  dialog/row and is reset for every create/edit session; after
  acknowledgement the request still sends 1 and the original `version`.
- The list marks legacy non-1 rows as unsupported.
- Server validation remains authoritative; client state is not an authority.
- Promotion campaign/rule `per_user_limit` controls, payloads and API/types
  remain unchanged.

## Promotion independence regression

The Pricing service continues to accept and persist non-1 values on its own
`per_user_limit` fields. A real-MySQL regression in
`internal/services/pricing/promotion_per_user_limit_integration_test.go`
creates a campaign and a promotion rule with values other than 1 and reads
them back from the pricing tables. This is a regression proof of
independence; this change does not alter Pricing production code, UI, API
types, existing tests, or promotion semantics.

## Legacy audit and decision contract

The read-only query in
[the runbook](../../../docs/runbooks/seckill-per-user-limit.md) lists every
`seckill_activities` row with `per_user_limit <> 1`. Each candidate requires
an operator/human record: stable id, status, old value, disposition,
operator/human, timestamp, ticket. `accept` applies to any candidate;
`repair` in this change is limited to DRAFT via the normal update/UI path.
The change does not auto-accept, auto-rewrite, or claim a release-target
disposition without that record.
`SECK-LIMIT-06` is the separate human/operator gate for that record; a
release-target audit may be explicitly waived by the human, but a waiver is
not an audit pass and the AC must not be written as verified.

DRAFT correction uses the normal update/UI path to 1 before publish.
READY/ACTIVE acceptance is valid because runtime is already single-item;
this change provides no non-DRAFT stored-value repair path. Changing
READY/ACTIVE `version` would alter the HMAC admission token identity, and
`WarmupActivity` rewrites Redis stock; both require a separate approved
Spec/ADR with token/quiescence/stock evidence. Operator SQL is not a supported
writer for this change.
