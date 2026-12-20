# Payment settlement consumer switch (fulfillment)

> Part of the [operations runbooks](README.md). Baseline local guide: [Operations guide](../ops.md).

## Settlement consumer switch (fulfillment)

`fulfillment` selects its settlement consumer from three environment values
(ADR-0007 Addendum-r0.4 §2.1, accepted 2026-11-26). The process only **reads**
`settlement_switch_approvals` at startup; it never writes approval rows.

| Variable | Default | Contract |
|---|---|---|
| `FULFILLMENT_SETTLE_CONSUMER_MODE` | `paid` | `paid` / `shadow` / `settled`. Unknown or empty (when set) fails startup. |
| `SETTLE_RELEASE_APPROVAL_ID` | empty | Required only for `settled`; must be empty for `paid`/`shadow` (N5). |
| `SETTLE_RELEASE_RANGE` | empty | Required for `shadow`/`settled`; must exactly equal the approval row's `release_range`. Empty is **not** a wildcard. |
| `FULFILLMENT_CONSUME_ORDER_SETTLED` | unset | Legacy input only: `true` maps to a gated `settled` request, `false`/unset maps to `paid`. It can never select `shadow`. |

`shadow` is **hard-rejected** at startup until T4.4 delivers the observe-only
dual consumer (Director ruling 2026-11-25). Do not write shadow approval rows
expecting the pod to run: a valid gate still exits 4 by design. `paid` remains
the only production default.

### Startup exit codes and reason tokens

| Exit | Meaning | Operator action |
|---|---|---|
| `1` | Infrastructure failure (DB pool, NATS, gRPC dial, tracing, run) | Fix the dependency; this is not a switch rejection. |
| `2` | Config rejection (unknown mode, N5, range missing, legacy conflict) | The error text carries a stable token: `MODE_UNKNOWN`, `N5_APPROVAL_ID_MODE_MISMATCH`, `RELEASE_RANGE_MISSING`; legacy/new conflict keeps its own text. |
| `3` | Approval-row gate rejection | Query `settlement_switch_approvals` and fix the row/range; reason is one of `APPROVAL_ROW_MISSING`, `APPROVAL_NOT_APPROVED`, `APPROVAL_EXPIRED`, `RELEASE_RANGE_MISMATCH`, `APPROVAL_DB_UNAVAILABLE`. |
| `4` | Shadow runtime rejection (`T4_4_SHADOW_NOT_DELIVERED`) | Expected until T4.4 closes; do not delete the guard. |

Exit 3/4 logs are JSON records containing `mode`, `approval_id` and `reason`
(the `error` string repeats `mode=... approval_id=... reason=...`), and they are
emitted **before** any consumer/worker is registered. Expiry is evaluated with
the database clock (`NOW(3)`), never the application host clock.

### Writing approval rows (controlled ops/Director action)

`release_range` is mandatory for both shadow and settled rows. Write a new row;
never `UPDATE` an audit row (revoke and re-issue instead). The application never
writes `status='EXPIRED'`; `EXPIRED` is not a reachable state in R0.4, so
dashboards and alerts must use `expires_at <= NOW(3)`, not `status`.

```sql
-- settled example (shadow rows keep both order.paid retirement columns NULL)
INSERT INTO settlement_switch_approvals
  (approval_id, target_mode, approved_by, approved_at, release_range, evidence_ref,
   expires_at, order_paid_admission_retired_at, order_paid_subject_removal_date, status)
VALUES
  ('settled-2026-12-01', 'settled', '<director>', NOW(3), 'prod', '<change/evidence ref>',
   DATE_ADD(NOW(3), INTERVAL 30 DAY), NOW(3), '2027-01-15', 'APPROVED');
```

After writing, both checks below must pass. The first must return **0 rows**;
a non-zero result blocks the deploy and the row must be re-issued by the
Director/ops (audit rows are immutable), with an incident ticket.

```sql
-- invariant: no APPROVED row may carry an empty release_range
SELECT approval_id FROM settlement_switch_approvals
 WHERE status = 'APPROVED' AND release_range = '';

-- sample sanity print for the row just written
SELECT approval_id, target_mode, release_range, status, expires_at
  FROM settlement_switch_approvals
 WHERE approval_id = 'settled-2026-12-01';
```

### Expiry alert and rollout stop

- Expiry is a **startup-window** property: a running pod does not stop when
  `expires_at` passes and there is no hot switch. The only stop path is a
  Director rollback decision plus a restart.
- Ops MUST alert on rows that have expired but are still `APPROVED`
  (owner=ops, expiry 2026-12-31, tracked in
  `review-tracking/PAY-SETTLE-01`):

```sql
SELECT approval_id, target_mode, expires_at
  FROM settlement_switch_approvals
 WHERE target_mode = 'settled' AND status = 'APPROVED' AND expires_at <= NOW(3);
```

- Record the alert rule in the on-call runbook with one real drill/trigger
  output pointer. A verbal "configured" is not acceptance.
- An instance still running on an expired approval is rolled back/restarted by
  the Director, not by the application.

### Migrating `order/0022` + `order/0023` (R0.4 checks, branch A)

Branch A (Director decision 2026-11-26) keeps `order/0022_r04_checks.sql`
**byte-identical** (blob `240b45f`, sha256 `8339df07…`) and moves every semantic
fix into `order/0023_r04_checks_v2.sql`:

| file | constraints | ordering |
|---|---|---|
| `0022` (frozen) | `chk_refund_app_group_discriminator` (copies the 0017 enum), `chk_lpr_expiry_24h` (lower bound `>=`) | applies first on a fresh DB |
| `0023` (replacement) | `chk_refund_app_group_discriminator_v2` (set membership, no enum copy), `chk_lpr_expiry_24h_v2` (exactly `entered_at + 24h`) | adds both `_v2` first, then drops the old names |

Never replay `0022` after `0023`: the runner ledger prevents it, and a manual
replay would reinstall the legacy `>=` / enum-copy checks.

#### DDL lock profile (F-1; measured on disposable MySQL 8.4.13)

| operation | explicit `ALGORITHM=INPLACE, LOCK=NONE` | actual behaviour |
|---|---|---|
| `ADD CHECK` | **rejected** (`ERROR 1845 ... Try ALGORITHM=COPY`) | `COPY`: table rebuild, `SHARED_NO_WRITE` MDL for the whole rebuild, writes blocked |
| `DROP CHECK` | **accepted** | online, metadata only |

Measured with 500,000 `refund_applications` rows + 200,000
`legacy_payment_resolution` rows on a disposable `mysql:8.4.13` (HEAD bound in
the R0.4-FIX selfcheck):

- `0022` apply (both ADDs, 500,000 / 200,000 rows): 56.5 s.
- `ADD CHECK ..., ALGORITHM=COPY, LOCK=SHARED` on `refund_applications`
  (500,000 rows): 45.0 s wall / 43.7 s statement; MDL `SHARED_NO_WRITE`
  GRANTED from +0.37 s to +43.4 s while a concurrent writer stayed
  `SHARED_WRITE PENDING` and its inserts blocked for 43.8 s (0 errors).
- `ADD CHECK ..., ALGORITHM=COPY, LOCK=SHARED` on `legacy_payment_resolution`
  (200,000 rows): 17.4 s wall / 16.0 s statement; the writer was blocked 16.1 s.
- `DROP CHECK ..., ALGORITHM=INPLACE, LOCK=NONE`: statement time 0.014-0.022 s,
  no blocked writer (max 54 ms), 0 errors.
- `0023` end-to-end on the same scale without a concurrent writer: 49.7 s; a
  replay is a no-op and leaves exactly the two `_v2` constraints.

**Consequence:** the two `ADD CHECK` statements of `0023` MUST run inside a
write-frozen maintenance window, not as an online migration. The two
`DROP CHECK` statements are online. The raw F-1 output is attached to the
R0.4-FIX selfcheck (【F-1】 section).

#### Preflight (read-only) — UAT is treated as prod

Director (2026-11-26) treats **UAT as production** for this migration's
preflight, evidence and lock/maintenance-window scope until further notice:
UAT MUST NOT receive the `ADD CHECK` DDL outside its maintenance window, and it
MUST NOT be used as the "we already applied it" proof for any other environment.

Before a window, run the read-only preflight on every persistent environment
(shared dev, UAT-as-prod, prod, any shared/durable pre-prod):

```sql
SELECT filename, checksum, applied_at FROM schema_migrations
 WHERE filename IN ('order/0022_r04_checks.sql','order/0023_r04_checks_v2.sql');
SELECT status, COUNT(*) FROM schema_migration_attempts
 WHERE filename IN ('order/0022_r04_checks.sql','order/0023_r04_checks_v2.sql')
 GROUP BY status;
```

Record environment, output rows/checksum, operator, time and HEAD, plus
`sha256sum migrations/order/0022_r04_checks.sql`. Branch A is the fail-closed
choice, so this preflight does not change the path; it tells ops which
environment still needs `0023` and whether any environment recorded a 0022
checksum other than `8339df…` (an interim branch-B apply). A different 0022
checksum is a data-integrity incident: do not edit the file; re-issue the
migration through the window and record it in `docs/review-tracking.md`.

#### Maintenance window (UAT-as-prod and production)

Owner: Developer + ops; expiry 2026-12-31.

1. Approve/announce the window. Measure the exact row counts first
   (`SELECT COUNT(*)` on both tables) and scale the estimate from the F-1
   numbers above; if the tables are much larger than the evidence run, extend
   the window instead of assuming online DDL (there is none for `ADD CHECK`).
2. Back up `mall_order` (`mysqldump --single-transaction`) and record its
   sha256 plus the current ledger rows.
3. Freeze Order writes for the window (scale the `order` deployment to zero or
   stop the writers; the `SHARED_NO_WRITE` MDL blocks all DML, so app writes
   during the rebuild would only queue and time out).
4. Run the prechecks from `0022`/`0023`; they must return 0 rows. A non-zero
   result means stop and repair the data with an audited write.
5. Run the migration job (`mall/migrate:dev`): `0022` on a fresh env, then
   `0023` (both COPY adds + the online drops).
6. Verify before resuming writes: the two `_v2` constraints exist, the old
   names are gone, `CHECK_CLAUSE` matches the equality/discriminator semantics
   (`scripts/verify-r01-migrations.sh`), the prechecks return 0 rows, and the
   ledger checksums match.
7. Resume writes and watch the error rate; the `ADD CHECK` validation is
   fail-closed (error 3819) for any row that still violates it.

Rollback / recovery (no down migration, ADR §10):

- Before `0023` commits: kill the job. A `COPY` `ADD CHECK` that is killed rolls
  back. Both v2 adds run before any old-name DROP, so a blocked second ADD
  leaves both legacy checks in force (and the v2 names are skipped on the next
  run). Use the failed-attempt flow below.
- After `0023` commits: restore the `mall_order` dump (or a fresh instance and
  repoint), or write a reviewed forward fix. Never `DROP` the v2 constraint or
  bulk-update rows just to make data fit; never edit `0022`.
- A wrong manual row is corrected by an audited write; the constraint stays.

#### Failed attempt recovery

`0022`/`0023` run against MySQL's implicit DDL commit: a dirty row or an
interruption can leave the first CHECK installed and the next missing while the
runner records `FAILED`/`RUNNING` in `schema_migration_attempts`; the runner
then refuses a replay. The `0022` header's "conditional ALTERs make a re-run
after cleanup safe" claim is superseded and MUST NOT be used.

1. Read the precheck output / error 3819 to find the blocking row(s). Do not
   rerun blindly.
2. Repair data with an audited write only (set the group field or
   `expires_at = DATE_ADD(entered_at, INTERVAL 24 HOUR)`); never drop the
   constraint or bulk-update to hide it.
3. After operator sign-off delete the attempt row for the filename
   (`status IN ('FAILED','RUNNING')`).
4. Re-run the migration job (`0023` converges: the v2 adds are skipped and the
   old names are dropped).
5. Verify both v2 `CHECK_CLAUSE` values and a zero precheck count.
   `scripts/verify-r01-migrations.sh` performs these semantic assertions on a
   real MySQL 8.4, including the partial "v2 added, old not dropped" state.
