# Quickstart — INV-44-MULTI-01 validation

**Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)  
本文件是**实现后的验证指南**，当前尚未实现，不应声称已跑通。

## Prerequisites

- 按 [docs/development.md](../../docs/development.md) §1 设置 repository-local caches/offline Go 环境后再运行任何命令。
- MySQL integration 需 `TEST_MYSQL_DSN`；按仓库现有 `make test-integration` / `scripts/test-dsn.sh` 方式使用。不得把 SKIP 当 PASS。
- 当前 change 无 schema/migration；若测试要求迁移变动，先停（stop condition）。

## Targeted checks（实现后）

```bash
# events contract: old order scope still valid; new group scope valid/invalid matrix
go test ./internal/platform/events -run RefundRelease -count=1

# Inventory consumer: group scope success + all negative/permanent paths
go test ./internal/services/inventory -run RefundRelease -count=1

# Order producer: multi-group group-scope, single-group order-scope, sources, replay
TEST_MYSQL_DSN="$TEST_MYSQL_DSN" go test ./internal/services/order -run 'RefundRelease|MultiGroup' -count=1

# concurrency/race for the touched paths
TEST_MYSQL_DSN="$TEST_MYSQL_DSN" go test -race -p 1 ./internal/services/order ./internal/services/inventory -run 'RefundRelease|MultiGroup' -count=1
```

(具体 test 名/DSN suffix 以实现时 `docs/development.md` 与仓库现有 Makefile 为准；以上是目标范围，不是当前通过证明。)

## Scenario checklist (must pass after implementation)

1. **Multi-group G1 PRE** (`aftersale`): G1/G2 different warehouses → one `group_reservation_full` event for G1 only, items cover all G1 items, no `order_reservation_full`, no G2 items.
2. **Inventory only G1**: consume event → G1 reservation RELEASED, G2 reservation still HELD/CONFIRMED; later G2 PRE produces its own event and releases once.
3. **Replay**: same refund_id / same outbox event replay → no duplicate append, no duplicate release; terminal replay still no append after outbox row is cleanup/absent.
4. **Concurrent**: G1/G2 refunds concurrently → each group event/release once; no cross-group effect.
5. **Single-group guard**: existing single-group + single-group-multiwarehouse/zero tests remain `order_reservation_full`; old `hasOrderReleaseEventTx(order)` guard preserved.
6. **POST/REVIEW**: no release for shipped/review group; other groups unaffected.
7. **Source matrix**: TCC / system_zero / system_shortage / aftersale under group scope; legacy_24h multi-group remains no release; unsupported source rejection.
8. **Negative group scope**: missing reservation, quantity mismatch, multi-warehouse/empty/duplicate items, covered mismatch, group_count !=1 → `consumer.Permanent`/DLQ; no Release/Confirm; no ACK success.
9. **Rollback dry-run**: consumer-first sequence understood; do not roll consumer back while producer may write group scope.
10. **High-risk author verification**: same environment/head real seam E2E twice, plus negative/concurrency/race; record results (review/evidence in `.tmp/review/INV-44-MULTI-01/`).
