# Implementation Plan: Inventory canonical 缺陷修复（`INVENTORY-CANONICAL-FIX-01`）

**Branch**: `0029-inventory-canonical-fixes` | **Date**: 2026-12-20 | **Spec**:
[spec.md](./spec.md) | **Canonical target**: [SPEC-0028](../0028-inventory/spec.md)（draft）

## Summary

修复 Inventory canonical 审查确认的 G2/G3/G4 三个行为缺陷并补真实 MySQL 回归；
以 [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md)（**PROPOSED**）
按 human 裁决修正 ADR-0005 §5.2 的 G5 条款；同步 SPEC-0028 的当前行为/gap/AC 引用
（19 AC 状态全部保持 `未验证`，仍 draft）。不改 proto/schema/migration，不合并 0024，
不改 `specs/README.md` 登记，不改 ADR-0005/ADR-0047 正文，不造 Release record。

## Technical Context

- **Language**: Go（仓库现有 toolchain；不改依赖）。
- **Runtime seam**: 真实 MySQL（`TEST_MYSQL_DSN` 用 `scripts/test-dsn.sh` 派生
  `inventory` / `order` 独立 schema）；confirm NATS 测试用真实 `TEST_NATS_URL`
  （本地 JetStream）；测试中 `t.Skip` 不算 PASS。
- **Scope**: `internal/services/inventory` 的 `worker.go`、`confirm_consumer.go`、
  `operations.go`、新增/更新测试；`internal/services/order` 的 `queueInventoryConfirm`
  payload 与新增测试；`docs/adr/{README.md,0048-...}`；`specs/0028-inventory/{spec,research}.md`；
  本 change packet。
- **Out of scope**: 分配器算法/记忆化、其它 canonical/spec、README 登记、0024 merge、
  proto/schema/migration、独立审查/批准。

## Design decisions

| Gap | 设计 |
|---|---|
| G2 | 把每 tick 的扫描抽成 `expireOnce`，`SELECT order_no, sku_id, warehouse_id, quantity ...`，逐条 `Release` 带原 `warehouse_id`。只命中该 `(order,sku,warehouse)` 的 HELD 行；失败只 warn，循环不变。测试：W1 未到期 + W2 过期同 qty（旧实现会放错 W1）；仅 W2 过期（旧实现会只 warn 漏放 W2）。 |
| G3 | Order `queueInventoryConfirm` 为每个 item 写 `warehouse_id`；Inventory `confirmEvent` 结构加 `warehouse_id`，`handleConfirmRequest` 读入并构造 `pb.OrderItem.WarehouseId`。兼容策略选择 **拒绝**：缺失 `warehouse_id` → `consumer.Permanent`（与 cancel/compensation 的 INV-44 一致，不隐式 W1、不写库、不无限重试）。滚动：Order producer 先、Inventory consumer 后；回滚相反（写进 SPEC-0028 §7）。 |
| G4 | 新增 `operation.itemsForSKU`；replay 的 `sku_ids` 去重，未给时选所有含非 DONE item 的 SKU 去重；每个 SKU 取全部 warehouse item。先检查该 SKU 任一项 `DONE` → 整请求 `CONFLICT`（事务回滚，不重置/不重复扣）；否则逐个重置非 DONE 的 `FAILED_PERMANENT`/`MISSING` item（扣 counters、attempts=0、status=PENDING，SQL 按 `(sku,warehouse)`）。未知 SKU → `NOT_FOUND`。残留：同 SKU 有 DONE item 时无法只重放其它仓失败 item（无 warehouse 选择器）。 |
| G5 | 新 ADR-0048 `PROPOSED 2026-12-20`，逐条引用 ADR-0005 §5.2（与 §19.1 #10）并记录代码 as-is：候选排序 `(priority_rank,available desc,warehouse_id)`；双仓先填候选顺序靠前仓；比较序列（`splitSKUCount` 独立、`topPriorityQuantity` 替代单仓最大分配量）；无记忆化（节点≤20000、1.5s 每 256 节点检查）；≤36 方案由候选≤8/仅枚举≤2 仓结构蕴含；错误详情字段。ADR-0005/0047 不改；README 42→43 + 索引。 |

## Files

- Code: `internal/services/inventory/{worker,confirm_consumer,operations}.go`；
  `internal/services/order/service.go`。
- Tests: `internal/services/inventory/{confirm_consumer_test,confirm_consumer_nats_integration_test,canonical_fix_integration_test}.go`；
  `internal/services/order/inventory_confirm_warehouse_integration_test.go`。
- Test entry: `Makefile` `test-integration` 的 inventory/order `-run` 过滤器加入
  `TestExpiry*`、`TestReplaySameSKU*`、`TestConfirmConsumerUsesEventWarehouse`、
  `TestConfirmConsumerMissingWarehouse*`、`TestConfirmHandler*`、
  `TestQueueInventoryConfirmPersistsWarehouseID`（否则新回归不进该入口）。
- Docs: `docs/adr/0048-inventory-allocation-as-is-amendment.md`、`docs/adr/README.md`、
  `specs/0028-inventory/{spec,research}.md`、`specs/0029-inventory-canonical-fixes/{spec,plan,tasks}.md`。

## Verification plan（作者执行；精确命令/exit 在 handoff）

1. `gofmt -l <changed-go-files>` 输出为空；`git diff --check` exit 0。
2. `TEST_MYSQL_DSN=<base> TEST_NATS_URL=... go test ./internal/services/inventory -count=1`
   （per-package schema 由 `scripts/test-dsn.sh ... inventory` 派生）。
3. 新/相关 inventory 回归 `-race -count=2`（含 NATS confirm）：
   `TestExpiry|TestReplaySameSKU|TestConfirmConsumerUsesEventWarehouse|TestConfirmConsumerMissingWarehouse|TestConfirmHandler|TestConfirmConsumerNATS|TestConfirmConsumerMultiSKUOperation`。
4. Order producer：`go test -race -count=2 ./internal/services/order -run TestQueueInventoryConfirmPersistsWarehouseID`。
5. `python3 scripts/governance_check.py`（链接 + spec 检查引用）。

## Risks / rollback

- 旧 confirm payload 被永久拒绝是有意变更；滚动顺序与回滚顺序见 SPEC-0028 §7。
  已发出的旧 payload 必须按 DLQ 处理，不得静默 W1 重放。
- G4 的 SKU-only 语义仍无法在有 DONE 兄弟项时重放失败项；记录在 G4 与 AC-08，等
  warehouse 粒度 API 的后续 change（不在本 scope）。
- ADR-0048 为 PROPOSED：human 未批准前 canonical 仍是 draft、G5 未关闭；若 human
  否决，应另开代码缺陷（回到 ADR-0005 算法），本计划不预设。
- 回滚：按 §7 先回滚 Inventory consumer 再回滚 Order producer；G2/G4 退回需同时
  还原对应代码/测试；不改 schema，故无迁移回滚。

## Constitution Check

高风险库存行为变更：核心 seam 用真实 MySQL + `Service`/consumer + NATS，负例断言
状态不变/0 副作用，同 SKU 多仓覆盖非首项，`-race` 重复跑。独立审查与 human 批准
不由作者代做；本 change 不修改任何 AC 状态、不写 Release record。
