# Data Model: Seckill per_user_limit 单件合同

Date: 2026-12-30
Change: `SECKILL-PER-USER-LIMIT-01`

## Existing storage (no schema change)

### `seckill_activities` — owned by Seckill

| Field | Existing type/constraint | Contract in this change |
|---|---|---|
| `id` | BIGINT PK AUTO_INCREMENT | unchanged |
| `campaign_id`, `sku_id`, `warehouse_id` | existing required fields | unchanged |
| `per_user_limit` | `INT NOT NULL DEFAULT 1` | accepted write value is exactly `1`; stored values other than 1 are legacy, returned read-only, never auto-rewritten; READY/ACTIVE legacy values have no in-place repair in this change |
| `status` | existing `DRAFT`/`READY`/`ACTIVE`/`PAUSED`/`ENDED`/`SOLD_OUT` | unchanged transitions; a DRAFT with non-1 limit cannot be published |
| `version` | BIGINT optimistic edit version; also an input to the deterministic admission token | create/update/publish existing semantics; invalid limit produces no increment; DRAFT correction to 1 increments on the normal update before any admission; READY/ACTIVE version is not changed by this change |
| `start_at`, `end_at`, `stock_total`, `price_cent`, `name`, `campaign_id`, `sku_id` | existing | unchanged validation and write paths |

Validation rules:

- Create/Update: `per_user_limit == 1`; otherwise `InvalidArgument` before any
  write. The field is not optional (proto default 0 is rejected).
- Publish: only a DRAFT row with stored `per_user_limit == 1` may be
  transitioned; READY/ACTIVE legacy rows keep the existing idempotent path.
- Repair: only DRAFT may be repaired, through the normal DRAFT+version update
  before publication/admission. READY/ACTIVE are accept-only in this change;
  changing their `version` would change the admission token identity, and
  `WarmupActivity` rewrites live Redis stock. No operator SQL or other second
  writer is supported.
- No new column, index, CHECK, or migration.

Legacy examples:

| Stored status/value | New write? | Publish? | Runtime qualification |
|---|---|---|---|
| DRAFT, 2 | Update to 1 only | Rejected until corrected | none (not active) |
| READY or ACTIVE, 2 | unchanged; not editable by app; accept-only in this change | existing idempotent warmup/recovery allowed | at most one per user/activity, quantity 1 |
| any status, 1 | existing semantics | existing semantics | at most one per user/activity, quantity 1 |

### `seckill_qualifications` — owned by Seckill

No change. The existing Redis `users`/`tokens` markers are the admission
evidence; these DB fields remain the durable evidence:

| Field | Existing constraint | Contract in this change |
|---|---|---|
| `seckill_qualifications.activity_id`, `seckill_qualifications.user_id` | unique `(activity_id, user_id)` | at most one qualification per user/activity; legacy `per_user_limit>1` must not produce a second |
| `seckill_qualifications.token_hash` | unique | deterministic admission/recovery join key |

A legacy activity with `per_user_limit > 1` must not produce a second
qualification; no new state or quantity is introduced.

### `promotion_campaigns.per_user_limit` / `promotion_rules.per_user_limit` — owned by Pricing

No change. Their `per_user_limit` columns are independent and retain their
existing semantics; this change neither reads nor writes them. A new
real-MySQL regression verifies that both still accept and persist non-1
values (for example 2 and 3).

## Read-only audit projection

The runbook query projects:

| Column | Purpose |
|---|---|
| `id` | stable candidate key |
| `status` | DRAFT is publish-blocked; READY/ACTIVE is runtime operational |
| `per_user_limit` | the unsupported stored value |
| `version` | evidence for DRAFT correction; READY/ACTIVE is not mutated by this change |
| `start_at`, `end_at`, `updated_at` | operator context |
| `campaign_id`, `sku_id`, `warehouse_id` | operator identity/context |

The audit query does not update rows. A per-candidate decision record lives
in the human/operator evidence; the application stores no new decision column
or table.
