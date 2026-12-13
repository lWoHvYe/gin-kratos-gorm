> **Status: applied to canonical Spec; this draft is historical. Use the Spec (SPEC-0018/0013/0015) as authority.**

# SPEC-0018 delta（draft v1.1.0，待契约 B/人类批准）

> 只补 as-is 横切契约；0001/0002/0016 的 AC 仍是权威，不复制。apply 后：version `1.1.0`、status `approved`（需人类）、approved_by/date 记录在 Spec 头。

## 2.1 Ownership

| 事实 | 唯一 writer | 只读消费者 | authority |
|---|---|---|---|
| `orders.status`（六值，不含退款态）；`orders.refund_status` 单独承载 `PARTIALLY_REFUNDED/REFUNDED` | Order create/MarkPaid/Cancel/shipment/refund projection | BFF/Fulfillment/AfterSales | 0018 §2；0002 AC-46/47 |
| `order_fulfillment_groups.status/refund_state` | Order shipment/refund admission | BFF/Inventory | 0001/0002 |
| `order_shipping_permits.state` | Order `AuthorizeShipment`/`BlockShipmentForRefund` | Fulfillment | 0002 AC-46/50 |
| `order_refund_admissions` | Order `AdmitRefund`/re-arm | Payment/AfterSales/ops | 0002 AC-50/69/72 |
| `order_refund_commitments/lines/releases` | Order admission/AC-62 | Payment/ops | 0002 AC-62 |
| `refund_cases/items/allocations/ops/review` | Order refund case service | Payment/BFF | 0016 |
| `order_shortage_cases` | Order shortage | AfterSales/BFF | 0001/0018 |
| `order_status_logs` | Order write tx | audit/BFF | 0018 |
| `order_allocation_snapshots/decisions` | Order allocation | Fulfillment/BFF | 0001/0018 |
| `order_refund_sequences` | Order admission | internal | 0002 |
| `refund_release_receipts` | Order release ack consumer | Inventory/ops | 0002 AC-62 |
| `order_reconciliation_runs/diffs` | Order recon worker | Admin BFF | 0018/0002 AC-61 |
| `legacy_payment_resolution/legacy_refund_allocations` | Order ops/backfill | Payment/ops | 0002/0016 |
| `outbox_events/dead_letters` | each business tx writer | consumers | 0018 |
| `pricing_confirmation_tasks` | pricing confirmation worker | Pricing/Order | non-goal/infra；0018 |
| `dtm_barrier` | DTM | DTM internal | non-goal/infra；0018 |

## 5.1 Event matrix

| Event | Producer | Consumer | same-tx/durable | check ref/status |
|---|---|---|---|---|
| `shop.order.created.v1` | Order create | none in repo (external not evidenced) | outbox | O2 未验证 |
| `shop.order.paid.v1` | Order MarkPaid/TCC | Fulfillment, Pricing | outbox | O2 未验证 |
| `shop.order.cancelled.v1` | Order cancel | Inventory, Pricing, Seckill | outbox | O2 未验证 |
| `shop.order.allocated.v1` | Order allocation | none in repo | outbox | O2 未验证 |
| `shop.order.shipped.v1` | Order shipment event | none in repo | outbox | O2 未验证 |
| `shop.order.completed.v1` | Order completion | none in repo | outbox | O2 未验证 |
| `shop.order.allocation_frozen.v1` | Order allocation | none in repo | outbox | O2 未验证 |
| `shop.order.settled.v1` | Order settlement | Fulfillment | outbox | O2 未验证 |
| `shop.order.refund_admitted.v1` | Order admission | Fulfillment | outbox | O1/O2 |
| `shop.order.refund_requested.v1` | Order cancel | Payment (legacy flag-off) | outbox | O1/P3 |
| `shop.order.refund_projected.v1` | Order refund projection | none in repo | outbox | O2 未验证 |
| `shop.order.shortage.reported.v1` | Order shortage | none in repo | outbox | O2 未验证 |
| `shop.order.shortage.resolved.v1` | Order shortage | AfterSales | outbox | O3 |
| `shop.refund.execute.v1` | Order refund executor | Payment | outbox | O1 |
| `shop.refund.case_updated.v1` | Order refund case | AfterSales, Payment | outbox | O3 |
| `shop.aftersale.created.v1` | AfterSales | Order | durable | O3 |
| `shop.aftersale.completed.v1` | AfterSales | Order | durable | O3 |
| `shop.shipment.created/shipped/received.v1` | Fulfillment | Order | durable | O3 |
| `shop.payment.refunded.v1` | Payment | Order | durable | O3 |
| `shop.refund.executed/failed.v1` | Payment | Order | durable | O3 |
| `shop.refund.correction_requested.v1` | Payment | Order | durable | O3 |
| `shop.inventory.refund_release_completed.v1` | Inventory | Order | durable | O3 |

## 6.1 Idempotency/concurrency

| Operation | Key/guard | check ref |
|---|---|---|
| CreateOrder | `(user_id, client_request_id)` unique + DTM barrier | O1 |
| CreateOrderInner | order_no + DTM branch | O1 |
| MarkPaid/TCC | payment_no + status; dtm gid | O1 |
| Cancel | status CAS PENDING_PAYMENT | O1 |
| AdmitRefund | refund_id unique/CAS | O1 |
| AC-62 release | release_id/refund_id unique | O1 |
| refund execute | `(case_id, command_id)` | O1 |
| outbox | same tx + event id | O2/O3 |

## 7. Interface/read model

- OrderService: CreateOrder/CreateSeckillOrder/CreateOrderInner/CancelOrder/CancelOrderInner/MarkPaid/SettleZero/GetOrder/ListOrders/GetOrderStats/TCC/AuthorizeShipment/BlockShipmentForRefund/AdmitRefund/legacy/shortage/GetReconciliation.
- `GetOrder` group fields: `refund_review_required`, `refund_review_ticket`（authority 0002 AC-72；O4）。
- RefundCaseService/RefundOpsService: case/claim/rearm/abandon/release/replay.

## 8. Exception/recovery

- DTM branch crash: barrier idempotency; no duplicate order/outbox.
- MarkPaid timeout: task remains; worker retry/manual replay (0002 AC-61).
- Admission conflict/REVIEW: no money; REVIEW_REQUIRED persists; manual re-arm (0002 AC-69/72).
- Refund execute UNKNOWN: 0016 reconciler; no auto double-pay.
- Outbox dead letter: relay + DLQ; no silent drop.
- Recon diff: alert + replayable record; no auto repair.

## 9. AC（新增，状态由审查者写）

| AC | behavior | type | check ref | status | authority |
|---|---|---|---|---|---|
| O1 | ownership/permit/admission/commitment/release/refund-case idempotency | test/contract | `order/settlement_integration_test.go` `TestAC48ShippingPermitGates`/`TestShippingPermitAndRefundRace`/`TestBlockShipmentRevokesUnusedPermit`; `order/refund_admission_integration_test.go` `TestAdmitRefundPreShipAndIdempotent`; `order/refund_commitment_release_integration_test.go` `TestReleaseCommitmentSuccessAndIdempotent`/`TestReleaseCommitmentConcurrentOnlyOne`; `scripts/check-refund-writers.sh` | — | 0002 AC-46/50/62/69/72 |
| O2 | produced event matrix (all subjects) | test/contract | 无单点 oracle；producer in `order/service.go`/registry | — | 0018 §5.1 |
| O3 | consumed event matrix | test | `order/consumer_test.go`、`aftersale_created_consumer_test.go`、`refund_case_result_consumer_test.go`、`refund_correction_nats_test.go`、`refund_release_ack_consumer_test.go`、`refund_consumer_integration_test.go` | — | 0018 §5.1 |
| O4 | review marker fields | test | `order/refund_review_projection_integration_test.go` `TestGetOrderExposesRefundReviewMarker` | — | 0002 AC-72 |
| O5 | `orders.status` value set incl refunded states | test | `order/refund_consumer_integration_test.go` | — | 0018 §2；0002 AC-46 |

## 10. Known gaps

| Gap | owner/expiry |
|---|---|
| O2 producer matrix no single oracle; add contract test | Order, 2026-12-31 |
| O5 negative for PARTIALLY_REFUNDED/REFUNDED | Order, 2026-12-31 |
| 0016 planned ref files missing (do not inherit) | lead/Payment, 2026-12-31 |
