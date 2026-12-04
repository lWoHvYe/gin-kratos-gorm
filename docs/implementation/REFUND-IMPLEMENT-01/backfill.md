# REFUND-IMPLEMENT-01 backfill/cutover

## Scope

- Order old `refund_applications`/`refund_batches` → new `refund_cases`/`refund_items`.
- TCC parent/child state aggregation; zero/shortage/aftersale/payment/legacy kind mapping.
- Payment old `refunds` rows are **Payment-owned history**, not execution commands;
  they are not rewritten into `payment_refunds` (which records new execution commands).
- Parity: per-order old app total/DONE sum ↔ new case total/terminal sum.

## Steps

1. `BackfillRefundLedger(ctx, db, dryRun=true)`; require `Mismatches` empty.
2. Enable `REFUND_ORCHESTRATOR_ENABLED=true` on Order/Payment/AfterSales; drain old callers.
3. Apply `scripts/refund-cutover-readonly.sql` (triggers).
4. Verify: old direct writes fail; new callers pass; parity remains clean.

## Rollback

- Drop the six triggers in `scripts/refund-cutover-readonly.sql`.
- Set flag off; old tables unchanged (backfill only inserts new cases).
