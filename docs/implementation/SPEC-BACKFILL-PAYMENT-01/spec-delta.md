# SPEC-0013/0015/0016 delta（draft，待契约 B）

> 只补 payment 横切契约；0002/0016 的 AC 仍是权威，不复制。拟升 0013 1.1.0、0015 1.1.0。

## Ownership

| 事实 | 唯一 writer | 只读消费者 |
|---|---|---|
| `payment_intents.status/captured/refunded` | Payment callback/refund executor | Order/AfterSales |
| `payment_callbacks` | Payment Callback | Payment |
| `payment_settlement_tasks.state/dtm_gid` | Payment worker/Admin replay | Order/Admin |
| `payment_refunds/executions` | Payment ExecuteRefundCase | Order/AfterSales |
| `payment_duplicate_captures` | Payment callback | recon/BFF |
| outbox | same tx | Order/AfterSales |

## Event matrix

| Event | Producer | Consumer |
|---|---|---|
| `shop.payment.succeeded.v1` | Payment callback | Order |
| `shop.payment.failed.v1` | Payment callback | Order |
| `shop.payment.refunded.v1` | Payment refund executor | Order |
| `shop.refund.executed.v1` | Payment ExecuteRefundCase | Order |
| `shop.refund.failed.v1` | Payment ExecuteRefundCase | Order |
| `shop.refund.correction_requested.v1` | Payment non-effective | Order |
| `shop.refund.execute.v1` | Order | Payment |
| `shop.refund.case_updated.v1` | Order | Payment/AfterSales |

## Idempotency

| Operation | Key/guard |
|---|---|
| CreateIntent | `(order_no, amount_cent, channel)` |
| Callback | `(channel, event_id)` unique; intent status CAS |
| Settlement worker | payment_no lease; task state CAS |
| Manual replay | version CAS; TCC `payment-confirm:<payment_no>:r<version+1>` (AC-61/ADR-0034) |
| Refund execute | case_id/refund_id; all-or-none batch |
| Outbox | same tx + event id |

## TCC replay placement

- SPEC-0015 adds a pointer to SPEC-0002 AC-61/ADR-0034; does not duplicate the AC.
- Old gid is not reused; `legacy-unknown`/unknown rejected; no auto retry.

## Known gaps

| Gap | owner/expiry |
|---|---|
| 0016 amendment proposed vs code implemented | Payment/lead, 2026-12-31 |
| SPEC-0015 AC-S5 TCC behavior test ref | Payment, 2026-12-31 |
| outbox/error taxonomy consolidation | Payment, 2026-12-31 |
