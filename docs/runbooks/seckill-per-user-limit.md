# Seckill per_user_limit single-item audit and disposition runbook

Change: `SECKILL-PER-USER-LIMIT-01` (SPEC-0036, ADR-0053)

This runbook is for the human Release gate and legacy-data disposition of a
seckill activity whose stored `per_user_limit` is not 1. The change itself
ships **no migration and no automatic rewrite**. The runtime already issues at
most one qualification per user per activity with quantity 1, independent of
this stored value.

Do not run a direct SQL `UPDATE` as part of a deployment or to make an audit
pass; DRAFT is corrected only through the normal admin/API update path in §3.
Do not change `version` or call `WarmupActivity` for a READY/ACTIVE row as a field
repair: `version` is an input to the deterministic admission token and warmup
rewrites the live Redis stock key. This change provides **no in-place repair**
for READY/ACTIVE rows.

## 1. Read-only audit

Run on the **release target** with read-only credentials. Do not export
secrets or unrelated personal data. The row list and the optional count should
be read in one read-only transaction so the evidence is consistent:

```sql
START TRANSACTION READ ONLY;

SELECT id, campaign_id, sku_id, warehouse_id, name, status, per_user_limit,
       version, start_at, end_at, updated_at
FROM seckill_activities
WHERE per_user_limit <> 1
ORDER BY status, id;

SELECT status, COUNT(*) AS candidates
FROM seckill_activities
WHERE per_user_limit <> 1
GROUP BY status
ORDER BY status;

COMMIT;
```

`per_user_limit` is `NOT NULL`, so `<> 1` includes 0, negative values and every
value greater than 1. One read-only transaction is normally a consistent
snapshot under the repository's InnoDB REPEATABLE READ assumption. If the
target isolation level, session setup, or tooling gives the two SELECTs
different snapshots (for example READ COMMITTED or separate transactions), the
per-candidate row list from the first snapshot stays primary evidence; the
count is advisory and may drift under concurrent writes.

The author cannot access the release target. If a target audit is not run,
record the human's explicit waiver; do not write “audit passed” or upgrade an
audit-dependent AC as verified.

## 2. Per-candidate record

Copy this table into the Release evidence and fill one row for every candidate
returned by the audit. Do not replace it with a count-only summary.

| Candidate id | Status | Old value | Evidence/current runtime | Disposition (`accept`; `repair` DRAFT only) | Operator/human | Timestamp | Ticket/change |
|---|---|---|---|---|---|---|---|
| | | | | | | | |

Definitions:

- **accept**: leave the stored legacy value unchanged. Record why this is
  safe. READY/ACTIVE rows are operationally safe because the runtime does not
  use this field to grant extra qualifications; the audit records the
  unsupported configuration. This is the only disposition available for
  READY/ACTIVE rows in this change.
- **repair**: in this change, only DRAFT may be repaired, using the normal
  update/UI path to 1. Record before/after evidence (old/new value, version,
  ticket, timestamp). No non-DRAFT SQL repair is approved or documented here.

## 3. DRAFT disposition (must repair before publish)

A DRAFT activity with `per_user_limit != 1` **must not be published**. Correct
it through the normal admin edit form or `UpdateSeckillActivity` with
`per_user_limit: 1` and the current `version`:

1. Open the DRAFT in admin-web. The form shows the old value as unsupported
   and requires explicit acknowledgement (scoped to that opened dialog/row)
   before saving.
2. Save with `per_user_limit = 1`; the server validates, updates the row under
   the existing `DRAFT` + `version` condition, and increments `version`.
3. Confirm the row now has `per_user_limit = 1` and the expected version, then
   publish through the normal publish path.

Do not use direct SQL for DRAFT. Publishing before correction is rejected with
`InvalidArgument` and must not allocate Inventory or warm Redis. DRAFT has no
supported admission (Reserve requires ACTIVE), so this pre-publication version
change does not invalidate an issued admission token.

## 4. READY/ACTIVE disposition (accept only in this change)

READY/ACTIVE rows are already published. Runtime admission still grants at
most one qualification per user/activity and quantity 1, so accepting the
legacy stored value is valid when the operator/human records that decision.

Do **not** run an `UPDATE` on `per_user_limit` or `version` for a READY/ACTIVE
row, and do **not** call `WarmupActivity` after changing it:

- `Reserve` computes the deterministic HMAC token from
  `activity_id:user_id:activity.version`; changing `version` changes the
  token hash of every existing user and breaks idempotent retries.
- `WarmupActivity`/`warmup` writes the DB bucket's `available` back to the
  live Redis stock key; during an active sale that can raise capacity and
  violates the existing report-only/no-auto-raise rule.

Direct database writes are outside the trusted application boundary and are
not a supported repair path for this change. This runbook intentionally gives
no non-DRAFT repair SQL. If the business requires changing the stored
READY/ACTIVE value, stop and open a separately approved Spec/ADR for token
identity, in-flight/already-issued qualifications, quiescence/reconciliation,
and verification; it is not an automatic migration and not a follow-up to this
deployment. For PAUSED/ENDED/SOLD_OUT rows, the same rule applies: record
accept or escalate to that separate change; do not use the DRAFT path as a
workaround.

## 5. Post-check and Release evidence

After a DRAFT repair, re-run the read-only query in §1 and confirm that no
DRAFT with a non-1 value remains. READY/ACTIVE rows should keep their stored
value, status, and version unless a separate approved change performs a
repair. The final Release record should list:

- the audit result, or the human's explicit waiver (a waiver is not a passed
  audit), including per-candidate dispositions and any DRAFT repair ticket;
- confirmation that **all** running seckill instances have the new
  validation/DRAFT gate before the Release treats the `/100%` server claim as
  effective; otherwise record the mixed-version limitation explicitly (the
  gate is not a database-level constraint);
- confirmation that no unsupported READY/ACTIVE in-place repair, version
  mutation, or warmup-as-metadata refresh was performed.

The application has no new status column for this audit; do not add compliance
data to the database to make it look automated.

## 6. Rollback

Rollback of the code restores the previous “accept any positive value”
behavior for new writes/old UI; it does not and must not rewrite historical
data. Rollback removes the DRAFT publish gate, so record the governance risk
and keep DRAFT non-1 rows unpublishable by operational control until the
change is re-enabled. No schema or data rollback is needed for this change.
