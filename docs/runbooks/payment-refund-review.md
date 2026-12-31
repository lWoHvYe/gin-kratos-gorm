# Payment refund review queue, SLA and alerts

> Part of the [operations runbooks](README.md). Baseline local guide: [Operations guide](../ops.md).

## Refund review queue (AC-72 backend segment)

> Owner: ops (queue/SLA) + Developer (Order data checks) + AfterSales (task
> mirror) + Fulfillment (S6 evidence). Expiry 2026-12-31. The 5-minute alert
> rule and the end-user entry are **not** part of this runbook:
> `REVIEW-REQUIRED-ALERTS-01` (deploy) and `REVIEW-REQUIRED-ENTRY-01`
> (frontend/BFF) own them; until they land, keep the existing "退款处理中" copy.

> **Governance note (2026-12-31):** AC-27/27A references below are retained as
> pre-ADR-0055 history, not a current AC status ledger. Do not update old AC
> tables from this runbook; operational safety checks still apply, and
> Review/human determine acceptance.

A persisted refund review is `order_refund_admissions.result='REVIEW_REQUIRED'`
with `state='PENDING_REMOTE'`. It is **not** an admission result and **not** a
terminal state: the permit stays `CONSUMED`, the commitment stays `RESERVED`,
no Payment command ran, and the group is not closed. Zero-amount conflicts are
**not** persisted and never appear in these queries.

### Discovery and SLA

```sql
-- backlog + oldest (the two AC-72 gauges; per source/reason via logs)
SELECT COUNT(*) AS backlog,
       COALESCE(TIMESTAMPDIFF(SECOND, MIN(created_at), NOW(3)), 0) AS oldest_seconds
  FROM order_refund_admissions
 WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE';

-- 7-day overdue rows (must be zero; non-zero is an ops blocker for the daily report)
SELECT refund_id, order_no, group_no, created_at
  FROM order_refund_admissions
 WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE'
   AND created_at < DATE_SUB(NOW(3), INTERVAL 7 DAY);

-- per-item detail for the manual queue
SELECT refund_id, order_no, group_no, amount_cent, version, created_at, updated_at
  FROM order_refund_admissions
 WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE'
 ORDER BY updated_at;

-- TCC batches held for review (reason is the canonical last_error)
SELECT batch_id, order_no, payment_no, state, last_error, updated_at
  FROM refund_batches WHERE state = 'MANUAL_HOLD' ORDER BY updated_at;

-- after-sales mirror (ordinary after-sale / legacy; no refund_applications row)
SELECT after_sale_no, status, attempts, last_error, updated_at
  FROM after_sale_refund_tasks
 WHERE last_error LIKE 'REVIEW_REQUIRED reason=%' ORDER BY updated_at;
```

SLA: first response within **24 hours**, disposition within **7 calendar
days**; overdue items escalate to finance/ops leads and stay open. Never
auto-close, auto-refund, auto-release or auto-promote to `FAILED_PERMANENT`.

### Re-arm (AC-27-NOWB-01 terminal ① / AC-69)

Only ops, only with a real S6 cancellation evidence (existing or previously
existed, recovered by Fulfillment), an authorization, and an ops ticket
(`ticket=RVW:<refund_id>`). **Audit first, clear last** — never clear before the
mirror/log/ticket exist, and never clear `last_error` as the disposition:

1. Open the ops ticket with the actor, authorizer, evidence, time, amount and
   `RVW:<refund_id>`; confirm the mirror `last_error` is the canonical
   `REVIEW_REQUIRED reason=<CODE> ticket=RVW:<refund_id>` (or the D-35
   truncated form). Do not edit/rewrite `last_error`.
2. Write the structured log `review_rearm` (refund_id/order_no/group_no/
   from/to/reason/ticket/version).
3. Versioned CAS on the authoritative row only (keep `state`):
   ```sql
   UPDATE order_refund_admissions
      SET result = 'PENDING_REMOTE', version = version + 1, updated_at = NOW(3)
    WHERE refund_id = ? AND result = 'REVIEW_REQUIRED'
      AND state = 'PENDING_REMOTE' AND version = ?;   -- require RowsAffected=1
   ```
   TCC: also move the held batch, **keeping** the canonical `last_error`:
   ```sql
   UPDATE refund_batches
      SET state = 'ADMITTING', version = version + 1, updated_at = NOW(3)
    WHERE batch_id = ? AND state = 'MANUAL_HOLD' AND version = ?; -- RowsAffected=1
   ```
4. Replay the original `refund_id` (Order admission) and observe: real
   `CANCELLED` → `PRE_SHIP_REVOKED`, `SHIPPED` → `POST_SHIP_ALLOWED`, still no
   waybill → review again (the row stays). The admission row is never deleted;
   `created_at` is the first-review time, `version` is monotonic.
5. A user who changes to a whole-group refund closes the old review only through
   the AC-62/D-24 authorized release and a **new** `refund_id`; never reuse or
   edit the old decision.

### Legacy PRE audit (before claiming AC-27A closure)

```sql
SELECT a.refund_id, a.order_no, a.group_no, a.result, a.state,
       p.state AS permit_state, g.status AS group_status
  FROM order_refund_admissions a
  LEFT JOIN order_shipping_permits p
         ON p.order_no = a.order_no AND p.fulfillment_group_no = a.group_no
  LEFT JOIN order_fulfillment_groups g
         ON g.order_no = a.order_no AND g.group_no = a.group_no
 WHERE a.result = 'PRE_SHIP_REVOKED'
   AND (a.state = 'PRE_SHIP_REVOKED' OR a.state = 'PENDING_REMOTE');
```

List the rows with `g.group_no IS NULL`, `g.status IN ('SHIPPED','RECEIVED')`,
`a.state='PENDING_REMOTE'` (unverifiable) and `p.state IN ('REVOKED','CONSUMED')`.
**0 rows does not prove safety**; the audit result must be recorded before any
AC-27A closure or safety claim for the affected groups (owner ops + Developer).

### AC-27A consumed-without-valid-PRE alert

The order read model emits `mall_order_ac27a_consumed_without_valid_pre_total`
when a group is unshipped and not cancelled, its permit is `CONSUMED`, and the
Order-owned refund admission is not a valid PRE (`result=state=PRE_SHIP_REVOKED`).
The group stays open. Alert `MallAC27AConsumedWithoutValidPRE` fires when the
counter increases over 10m (`for: 1m`, warning). This is an observation counter:
it does not write a PRE, close a group, or change AC state.

The counter is emitted on the order detail/reply read path (`GetOrder`/
`replyFor`), not by `ListOrders` or a background scan. List-only traffic and
unread orders are not detected; use the SQL below for audit. A normal `Ship`
can transiently show `CONSUMED + ALLOCATED` before the shipment event is
projected; if the SQL returns 0 rows, confirm the current state instead of
reusing an old alert.

Find affected groups:

```sql
SELECT g.order_no, g.group_no, g.status, p.state AS permit_state,
       a.result, a.state
  FROM order_fulfillment_groups g
  JOIN order_shipping_permits p
    ON p.order_no = g.order_no AND p.fulfillment_group_no = g.group_no
  LEFT JOIN order_refund_admissions a
    ON a.order_no = g.order_no AND a.group_no = g.group_no
 WHERE g.status NOT IN ('CANCELLED','SHIPPED','RECEIVED')
   AND p.state = 'CONSUMED'
   AND NOT EXISTS (
     SELECT 1 FROM order_refund_admissions v
      WHERE v.order_no = g.order_no AND v.group_no = g.group_no
        AND v.result = 'PRE_SHIP_REVOKED' AND v.state = v.result
   );
```

Inspect the latest admission row by `version`; multiple rows are audit history.
Keep the group open, do not write PRE/close, and use the refund review queue or
`AC-27-NOWB-01` as appropriate. Owner: ops + Developer. AC-27A remains a
historical reference; this condition does not establish current acceptance.

### AC-27A late shipment reopened a closed group

If an already-closed group receives an S3-confirmed `SHIPPED`/`RECEIVED`
event, the read model is allowed to reopen it (the departure guard wins). The
persisted PRE admission and permit terminal facts are **not** rewritten; a
persisted `CANCELLED` group stays cancelled but still alerts. The order consumer
increments `mall_order_ac27a_late_shipment_reopened_total`; alert
`MallAC27ALateShipmentReopened` fires on any increase over 10m (`for: 1m`,
warning).

Find groups closed by a PRE admission that now show a departure status:

```sql
SELECT g.order_no, g.group_no, g.status, p.state AS permit_state,
       a.result, a.state
  FROM order_fulfillment_groups g
  JOIN order_shipping_permits p
    ON p.order_no = g.order_no AND p.fulfillment_group_no = g.group_no
  JOIN order_refund_admissions a
    ON a.order_no = g.order_no AND a.group_no = g.group_no
 WHERE a.result = 'PRE_SHIP_REVOKED' AND a.state = a.result
   AND g.status IN ('SHIPPED','RECEIVED');
```

Use the latest admission row by `version`; keep the PRE/permit audit facts and
do not roll back the receipt. Mark the group as a data-check case (owner
Developer/Order + Fulfillment S6 evidence) and follow `AC-27-NOWB-01` if the
departure cannot be confirmed. AC-27A remains a historical reference; this
condition does not establish current acceptance.

### Reconciliation (daily)

```sql
-- review rows vs the manual queue / reason distribution (zero-amount excluded)
SELECT COUNT(*) FROM order_refund_admissions
 WHERE result = 'REVIEW_REQUIRED' AND state = 'PENDING_REMOTE';
SELECT batch_id, last_error FROM refund_batches WHERE state = 'MANUAL_HOLD';
```

`REVIEW_REQUIRED` must never be counted as refunded/closed/released/completed.
The 5-minute SLA alert is `MallRefundReviewPending` (backlog > 0, `for: 1m`;
the gauge refreshes every minute, so it fires about 1–2m after entry).
`MallRefundReviewStalled` (oldest > 300s, `for: 1m`) is the **>5m escalation**
and fires about 7m after entry; it is not the 5-minute SLA carrier. The 24h
first-response and 7d disposition escalations are
`MallRefundReviewUnclaimed24h` (`mall_refund_review_unclaimed_oldest_seconds >
86400`, `for: 5m`) and `MallRefundReviewDisposition7d`
(`mall_refund_review_oldest_seconds > 604800 and
mall_refund_review_backlog > 0`, `for: 5m`). All rules are in
`deploy/compose/observability/alerts.yml`, with promtool boundary cases in
`alerts_test.yml` and the structural guard `scripts/check-alerts.sh`. The backend gauges (`mall_refund_review_backlog`,
`mall_refund_review_oldest_seconds`, `mall_refund_review_unclaimed_oldest_seconds`)
feed them; deployment/duty routing remains an ops responsibility
(`REVIEW-REQUIRED-ALERTS-01`).

## Refund case SLO / alerts (SPEC-0016)

| Signal | Alert | Owner |
|---|---|---|
| `mall_refund_case_backlog{state=~"REQUESTED|REVIEW_REQUIRED|PENDING_ADMISSION|ADMITTED|EXECUTING|UNKNOWN"}` | >0 for 15m | order |
| `mall_refund_case_oldest_seconds` | >900s | order |
| `mall_consumer_messages_total{subject="shop.refund.execute.v1",result="dlq"}` | >0 | payment |
| `mall_refund_review_backlog` | >0 for 15m | order/ops |
| stuck manual queue | `refund_review_commands` EXPIRED/UNKNOWN or TCC MANUAL_HOLD | ops |

## Payment settlement reconciliation alerts (AC-61)

Owner: payments/operations. These alerts are read-only signals; they never
retry, settle or refund automatically.

- `MallPaymentCapturedUnsettled` (`mall_payment_captured_unsettled > 0`, 5m):
  a captured payment has a settlement task in `PENDING`/`PROCESSING` for more
  than 30 minutes. Check the [settlement consumer switch](payment-settlement-switch.md) runbook and the task lease;
  do not mark the order paid manually.
- `MallPaymentSettlementFailed` (`mall_payment_settlement_failed > 0`, 5m):
  a settlement task is `FAILED_PERMANENT`. Use the Admin API/runbook:
  `GET /api/admin/v1/payments/settlement-tasks/{payment_no}` to read the current
  `state/version/attempts/last_error`, then
  `POST /api/admin/v1/payments/settlement-tasks/{payment_no}/replay` with
  `expected_version/reason/ticket` (operator is derived from the Admin session).
  Only `FAILED_PERMANENT` is accepted; replay resets to `PENDING` and the worker
  must be enabled. TCC-owned tasks (`payment-confirm:*`) are replayed with a
  **new gid** (`:r<version+1>`); old gids are **not reused** (`:rN` is generated);
  `legacy-unknown`/unknown gids are rejected and escalate to ops.
  **Warning**: `created_at` is not reset, so replaying an old inventory-failed
  task can immediately hit D-11 and cancel the order / queue an existing
  correction refund; inspect the order and age first. Do not reset the task
  manually.
- `MallReconciliationDiffs` includes the daily equations
  `3_non_effective_capture_backlog`, `4_settlement_failed_permanent`,
  `5_captured_unsettled` (payment) and `5_review_required_backlog`,
  `6_unfinished_refund_application` (order). A non-zero diff is a read-only
  finding; do not repair data in place.

## AC-61 manual entry matrix

| Key / condition | Entry | Current scope |
|---|---|---|
| `payment_no`, settlement `FAILED_PERMANENT` | `GET/POST /api/admin/v1/payments/settlement-tasks/{payment_no}[/replay]` | Direct tasks (empty gid) and TCC (`payment-confirm:*`, new gid) replay; old gid not reused (`:rN`); pre-rollout `legacy-unknown` 409/ops review; no auto retry |
| `refund_id` / `after_sale_no`, automatic refund task permanently failed | `refund-ops request --action REPLAY` (authorized/audited; ordinary task only) | `amount_state=RELEASED` + `REFUNDING` + `effective_amount_cent == amount_cent` only; no existing successful refund; human abandon `FAILED_PERMANENT` is rejected; TCC/batch-only and orchestrator-on are 409; TCC batch permanent failure uses AC-62 `RELEASE` + new `refund_id` (AC-61 waiver) |
| permit admission conflict / reservation release failure | `refund-ops request --action RELEASE` (only the AC-62/D-24 approved path) | Existing RefundOpsService; do not re-arm automatically |
| `REVIEW_REQUIRED` | `refund-ops queue` / `claim` / `request --action REARM|ABANDON`; alerts from AC-72 backend | User-visible entry is `REVIEW-REQUIRED-ENTRY-01`; delivery/on-call is `REVIEW-REQUIRED-ALERTS-01` |
| user-visible processing | payment pending ≥30m copy; refund `已选择退款，退款处理中` | Never show “已退款/已关闭/退款失败” for a review item |

`refund-ops` is the Order RefundOpsService CLI; it never writes Payment/Order tables
directly. `REARM` requires a new authorization and deliberately rejects
`FAILED_PERMANENT`; only an automatic permanent failure can use the separate
audited `REPLAY` action. Human abandon remains terminal and requires a new
authorized refund case.

## Refund failure alerts (AC-61)

- `MallAfterSaleRefundFailedPermanent` (`mall_aftersale_refund_recovery_total{result="failed_permanent"} > 0`):
  an ordinary after-sale refund task reached `FAILED_PERMANENT`; use the
  `refund-ops` manual replay path.
- `MallRefundAdmissionConflict` (`mall_refund_admission_conflict_total > 0`):
  `REFUND_ADMISSION_CONFLICT` was returned (including zero-amount conflicts);
  inspect the admission/ticket, do not auto-retry.
- `MallRefundReleaseFailed` (`mall_refund_release_failed_total > 0`):
  the Inventory release acknowledgement failed; this is not the AC-62 commitment
  `RELEASE`; treat it as an Inventory reservation-release failure and follow the
  Inventory release runbook. No automatic retry.
