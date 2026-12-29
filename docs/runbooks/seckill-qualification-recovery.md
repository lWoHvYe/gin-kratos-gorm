# Seckill qualification recovery operator runbook

Change: `SECKILL-ORDER-RECOVERY-01` (SPEC-0033, ADR-0052)

This runbook is for the human Release gate and incident recovery of a
qualification that may have an Order or an Inventory mapping without the
qualification state showing it. It is intentionally **read-only for audit**:
repairs require an operator/human decision recorded in the Release evidence.
Do not edit a JetStream payload, a DLQ command, or an Inventory mapping to make
an audit pass.

## 1. Trust boundary and non-goals

- The admission command for a qualification token is immutable in normal
  operation: activity `sku_id`/`price_cent` are editable only while `DRAFT`,
  and the republisher/ReplayDLQ/requeue paths reuse the stored command.
- Direct NATS/DB/DLQ payload mutation is a privileged action outside this
  protocol's trusted-operator boundary. The Worker does not detect or
  automatically audit it. Operators may only requeue the original stored
  command; any observed tampering is an incident and needs an audit record.
- This change does not add a `RELEASE_HOLD`-ledger guard to
  `CreateSeckillReservation`. The cross-service fence is the Seckill
  `EXPIRING` claim, deterministic-only failure classification, and the
  full-binary drain/quiesce in §5.
- Do not use `ReleaseSeckillReservation` alone as proof that no active
  Inventory mapping exists.

## 2. Read-only audit scope

Run these queries on the **release target**, using the normal read-only
credentials. Use the committed primary for Order evidence; do not use a
replica for the audit.

Seckill DB:

```sql
-- Legacy terminal rows with a stored order number.
SELECT id, activity_id, user_id, token_hash, status, order_no, payment_no,
       version, updated_at
FROM seckill_qualifications
WHERE status = 'EXPIRED'
ORDER BY id;

-- Stale non-terminal rows requiring operator visibility.
SELECT id, activity_id, user_id, token_hash, status, order_no, payment_no,
       version, updated_at
FROM seckill_qualifications
WHERE (status = 'ORDERING'  AND updated_at < NOW(3) - INTERVAL 5 MINUTE)
   OR (status = 'EXPIRING'  AND updated_at < NOW(3) - INTERVAL 120 SECOND)
ORDER BY id;

-- The deterministic order number used by the Worker (MySQL form of
-- id.OrderForSeckill: ORD + first 24 lowercase hex chars of
-- SHA256("seckill-order:" + token_hash)).
SELECT token_hash,
       CONCAT('ORD',
              SUBSTRING(LOWER(SHA2(CONCAT('seckill-order:', token_hash), 256)), 1, 24))
         AS deterministic_order_no
FROM seckill_qualifications
WHERE status = 'EXPIRED'
ORDER BY id;
```

Order DB (committed primary); compare every `EXPIRED` row, including rows whose
stored `order_no` is empty, by the deterministic order number above:

```sql
SELECT order_no, user_id, status, created_at, updated_at
FROM orders
WHERE order_no IN ( /* deterministic order numbers from the Seckill query */ )
ORDER BY order_no;
```

Any `EXPIRED` qualification with an Order is a **legacy terminal+Order**
candidate. Do not update the qualification automatically. Record the Order
status and the human accept-or-repair decision.

Legacy `CANCELLED` compensation evidence:

```sql
SELECT id, activity_id, user_id, token_hash, order_no, version, updated_at
FROM seckill_qualifications
WHERE status = 'CANCELLED'
ORDER BY id;
```

There is no durable Seckill-side audit row proving that the token-idempotent
Redis compensation ran. For each candidate, inspect the Redis mirror (using
the Redis port/credentials for the target) and treat missing/TTL-expired keys
as **unknown**, not as proof:

```text
GET / HGET  seckill:{<activity_id>}:users       <user_id>
HGET        seckill:{<activity_id>}:tokens      <token_hash>
```

Legacy `ISSUED` + DLQ (the new replay path intentionally skips `ISSUED`):

```sql
SELECT id, activity_id, user_id, token_hash, order_no, version, updated_at
FROM seckill_qualifications
WHERE status = 'ISSUED'
ORDER BY id;
```

Inspect the `SECKILL` stream's `seckill.order.dlq.*` messages and match the
embedded `command.token_hash`; never mutate the message. Record the stream
sequence and the candidate decision. Do not use `ReplayDLQ` for a legacy
`ISSUED` row.

Inventory DB (mapping/index audit):

```sql
-- Historical duplicate refs; production may lack uk_seckill_order_ref because
-- migration 0008 is conditional on no duplicates.
SELECT activity_id, ref_no, COUNT(*) AS mapping_count,
       GROUP_CONCAT(status ORDER BY id) AS statuses
FROM seckill_order_stock
GROUP BY activity_id, ref_no
HAVING COUNT(*) > 1
ORDER BY activity_id, ref_no;

-- Unknown mapping statuses.
SELECT id, activity_id, order_no, ref_no, status
FROM seckill_order_stock
WHERE status NOT IN ('HELD', 'CONFIRMED', 'RELEASED')
ORDER BY id;

-- Mapping without a reservation (torn state).
SELECT s.id, s.activity_id, s.order_no, s.sku_id, s.ref_no, s.status
FROM seckill_order_stock s
LEFT JOIN stock_reservations r
  ON r.order_no = s.order_no AND r.sku_id = s.sku_id
WHERE r.id IS NULL
ORDER BY s.activity_id, s.ref_no, s.id;

-- Reservation without its mapping (reverse torn state).
SELECT r.reservation_no, r.order_no, r.sku_id, r.status
FROM stock_reservations r
LEFT JOIN seckill_order_stock s
  ON s.order_no = r.order_no AND s.sku_id = r.sku_id
WHERE r.status <> 'RELEASED' AND s.id IS NULL
ORDER BY r.order_no, r.sku_id;

-- Verify the conditional unique key.
SHOW INDEX FROM seckill_order_stock
WHERE Key_name = 'uk_seckill_order_ref';
```

Inventory/Order join is not assumed to share a schema. Export the
`seckill_order_stock.order_no` candidates and query the Order DB by `order_no`:
an orphan mapping/no Order, a mapping-without-reservation and a duplicate-ref
mapping are all separate audit candidates. A `uk_seckill_order_ref` absence is
itself a recorded candidate even if no duplicate is currently found.

## 3. Required audit record

For every candidate record at least:

| Column | Content |
|---|---|
| Candidate type | `EXPIRED+order`, `CANCELLED compensation unknown`, `ISSUED+DLQ`, `orphan mapping/no Order`, `duplicate ref`, `unknown mapping status`, `index absent` |
| Stable key | qualification `token_hash` and/or Inventory `activity_id/ref_no/order_no` |
| Evidence | DB values, Order read, Redis read, stream sequence, index check |
| Decision | `accept` or `repair`, operator/human name and timestamp |
| Follow-up | ticket/change id; no automatic status change |

No automatic sweep may resurrect a terminal `EXPIRED`, release an orphan
mapping without the decision, or rewrite a `FAILED` row for a legacy/external
Order.

## 4. Ordering and deployment/rollback

1. Run the read-only audit above and obtain per-candidate human accept/repair
   decisions. Record them in the Release evidence.
2. Deploy the Inventory `ReleaseSeckillHold` disposition **before** the new
   seckill binary. Old seckill expiry treats a Conflict as an error and skips,
   which is safe; new seckill must not run against the old no-op disposition.
3. Drain the **complete** seckill binary (Worker, expiry, cancelled consumer),
   not just one goroutine. Confirm no old `CreateSeckillOrder` RPC is still in
   flight (request quiescence) before letting new expiry act on a pre-existing
   `FAILED` row.
4. Start the new seckill binary. Verify:
   - an expired `ISSUED` row is read as stored `ISSUED` until expiry commits;
   - `ORDERING` rows stay out of the expiry scan and stale metrics can
     distinguish `order_no` present/absent;
   - `ReplayDLQ` accepts only `FAILED`/`ORDERING`, and legacy `ISSUED` is
     skipped;
   - an active or duplicate Inventory mapping is not treated as released.

Rollback only in this order: stop the new seckill binary, resolve/confirm no
`ORDERING`/`EXPIRING` row and no pending cancellation compensation, then roll
back Inventory. Do not roll back Inventory while a new seckill expiry process is
running. Completed Order/Inventory business facts are not rolled back; keep the
audit evidence.

## 5. DLQ and operator actions

- Replay an eligible command with the admin endpoint:
  `POST /api/admin/v1/seckill/dlq/replay` with `{"activity_id": ..., "limit": ...}`
  using an authenticated admin token. Replay only changes `FAILED→ORDERING` or
  leaves `ORDERING`; it never creates `ISSUED` as an intermediate state.
- If the publish fails, the qualification remains `ORDERING` and the DLQ
  message remains. Retry through the same path after the dependency recovers.
- Requeue only the original stored command. Do not edit the command payload.
- A legacy `ISSUED`+DLQ row is not replayed by this path. Record it as an audit
  candidate and follow the human decision.
- A `FAILED` row may be defensively repaired only when a committed Order exists.
  An already-`EXPIRED`+Order row is terminal and audit-only.

## 6. Runbook verification

Runbook commands are read-only except the documented admin replay endpoint.
Validate the queries against a disposable test DB during implementation
(T030/T034) and against the release target as a release-gate evidence step.
Record commands, timestamps, exit codes/counts and the per-candidate decisions;
do not commit production data.
