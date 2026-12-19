# Contract — `inventory.refund_release_requested` (INV-44-MULTI-01)

**Date**: 2026-12-19 | **Spec**: [../spec.md](../spec.md) | **ADR**: [0042](../../../docs/adr/0042-inv44-multi-group-release.md)

Internal outbox/NATS contract between Order (producer) and Inventory (consumer). JSON event `events.RefundReleaseRequested` (schema_version=1). No public RPC/proto change.

## Scope matrix (produce)

| order group_count | source | PRE result | event |
|---|---|---|---|
| 1 | tcc / system_zero / system_shortage / aftersale | PRE_SHIP_REVOKED | `order_reservation_full` (unchanged; single-group multi-warehouse allowed) |
| 1 | legacy_24h | legacy path | unchanged order-scope/worker |
| >1 | tcc / system_zero / system_shortage / aftersale | PRE_SHIP_REVOKED | `group_reservation_full` for the triggering group only |
| >1 | legacy_24h | — | none (follow-up LEGACY-24H-MULTI-01) |
| any | any | POST/REVIEW_REQUIRED/non-terminal | none |

## `group_reservation_full` fields

| field | rule |
|---|---|
| schema_version | 1 |
| release_scope | `group_reservation_full` |
| group_count | 1（covered group count，不是 order total） |
| group_no | 触发退款组；非空 |
| covered_group_nos | 必须精确为 `[group_no]`（实现 validator 按此） |
| release_id | `rr:<refund_id>` |
| refund_id | 本次 admission 的 refund_id；非空 |
| order_no | 非空 |
| source / reason | 四类 source 及对应 reason（既有映射） |
| items | 该组全部 items（完整、非空、无重复 sku+warehouse、同 warehouse = group.warehouse_id、quantity 合计） |
| requested_at | RFC3339 |

## Consumer validation / result

| condition | result |
|---|---|
| group scope: missing reservation | permanent→DLQ; no ACK success |
| group scope: reservation quantity != event quantity (aggregate by sku+warehouse) | permanent→DLQ; no Release/Confirm |
| group scope: items multi-warehouse / empty / duplicate / covered != [group_no] / group_count != 1 | validator/permanent→DLQ |
| group scope: reservation `RELEASED` | idempotent no-op |
| group scope: `HELD` after validation | call Release for that warehouse/sku reservation |
| group scope: `CONFIRMED` after validation | call TccCancelConfirm with reservation's authoritative quantity |
| unknown scope/schema/unknown status | permanent→DLQ |
| order scope (legacy single group): missing reservation | existing no-op retained (old metric gap not closed) |
| order scope: quantity mismatch / RELEASED / unknown | existing semantics unchanged (quantity audit-only; RELEASED no-op; unknown permanent) |

Inventory has no `order_items`/`order_fulfillment_groups` access; group→warehouse is validated by Order producer inside its transaction; Inventory validates event self-consistency only. Idempotency authority is `order_refund_admissions.refund_id` PK + order lock + terminal replay (not outbox pruning).

## Compatibility / rollout

- Old `order_reservation_full` events and single-group/legacy paths remain.
- Deploy consumer that accepts both scopes first; then producer. No feature flag.
- Rollback: producer first; don't roll consumer back while any producer may emit group scope; preserve outbox/in-flight/DLQ; restore new consumer to drain DLQ.
