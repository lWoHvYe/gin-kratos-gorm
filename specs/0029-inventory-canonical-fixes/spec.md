---
id: SPEC-0029
title: Inventory canonical 缺陷修复（G2/G3/G4）与 ADR-0005 修正（G5）
status: approved
version: 0.1.0
updated_at: 2026-12-20
owner: lead
approved_by: human
approved_at: 2026-12-20
change_id: INVENTORY-CANONICAL-FIX-01
adr: ["0005", "0048"]
---

# Feature Specification: Inventory canonical 缺陷修复（`INVENTORY-CANONICAL-FIX-01`）

> **权威分类（2026-12-20，ADR-0046）**：本文件是 change packet，不是 canonical。
> behavior canonical 是 [SPEC-0028](../0028-inventory/spec.md)（**approved canonical 2026-12-20**）；
> 本 change 已合入 canonical（merged 2026-12-20），`specs/README.md` 已登记 inventory。
> SPEC-0024 delta merge 仍 pending；其它 canonical/spec 未改。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | **SPEC-0028 §3.1 / INV-AC-16** | `RunExpiry` 查询与 `Release` 透传精确 warehouse_id；不再默认 W1 | merged 2026-12-20 |
| MODIFIED | SPEC-0028 §3.6 / INV-AC-15 | `inventory.confirm.requested.v1` items 增加 warehouse_id；缺失→permanent、零副作用，不回退 W1 | merged 2026-12-20 |
| MODIFIED | SPEC-0028 §3.2 / INV-AC-08 | Replay 按 SKU 选择其全部 warehouse items；任一 DONE→CONFLICT；无 SKU 选全部非 DONE SKU | merged 2026-12-20 |
| MODIFIED | ADR-0005 §5.2 / SPEC-0001 §6.2 | 以代码为 as-is 权威，ADR-0048 修正 AllocateOrder 排序/比较/无记忆化描述 | ADR-0048 ACCEPTED 2026-12-20 |

## 背景

独立审查 `.tmp/review/INVENTORY-CANONICAL-01/REVIEW.md`（CONDITIONAL-PASS）与
human 2026-12-20 裁决（`HUMAN-DECISIONS.md`）要求在 Inventory canonical 批准前：

- **G2**：修 `RunExpiry` 丢失 `warehouse_id`，会错误释放同订单同 SKU 的 W1 未到期
  `HELD`，或漏放 W2 过期 `HELD`。
- **G3**：`queueInventoryConfirm` / `inventory.confirm.requested.v1` 增加
  `warehouse_id`；consumer 按该仓确认，缺失 payload 的兼容策略必须显式并有测试。
- **G4**：`replayOperation` 只按 SKU 取第一项；必须按 SKU 安全处理同 SKU 多仓。
- **G5**：human 以代码为 as-is 权威；以新 ADR（[ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md)，
  **ACCEPTED 2026-12-20**）修正 ADR-0005 §5.2 的候选排序、双仓分配、
  方案比较与 DFS 记忆化差异；**不改** ADR-0005 / ADR-0047。
- **G9**：single-file waiver 已由 human 接受，不变。

## User Scenarios & Testing

### US1 — 过期扫描只释放真正到期的仓库预留（P1）

同一订单同一 SKU 在 W1/W2 各有 `HELD`：W1 未到期、W2 已过期。`expireOnce`/`RunExpiry`
恰好释放 W2；W1 状态、reserved 与 ledger/事件不变。W1 完全没有预留时，W2 过期行
仍被释放（不再因为默认 W1 查不到而只 warn）。真实 MySQL + `Service.Release` seam；
扫描 SQL 选 `warehouse_id` 并传给 `Release`。失败只 warn，不中断本轮。

### US2 — 多仓订单的确认补偿按事件仓库收敛（P2）

Order producer 为 `inventory.confirm.requested.v1` 的每个 item 写
`warehouse_id`；Inventory consumer 读入并构造 `pb.OrderItem.WarehouseId`。
同一订单同 SKU 的 W1/W2 都是 `HELD` 时，confirm 事件只确认事件指定的 W2，
W1 保持 `HELD`。缺失 `warehouse_id` 的旧 payload 被 `consumer.Permanent` 拒绝，
不回退 W1、不写任何 operation/ledger/outbox。滚动顺序：先 Order producer，后
Inventory consumer；回滚相反。

### US3 — 同 SKU 多仓的显式 Replay 不再只选第一项（P3）

选定的每个 SKU 覆盖该 SKU 在 operation 中的**全部** `(sku,warehouse)` item。
其中任一 item 为 `DONE` → 整个请求 `CONFLICT`，不重置任何 item，不重复扣；
否则重置该 SKU 全部非 DONE 的 `FAILED_PERMANENT`/`MISSING` item 并重放。
`sku_ids` 去重；未给时选择含非 DONE item 的 SKU（去重）。未知 SKU → `NOT_FOUND`。
**残余限制**：SKU-only API 无法在某个 item 已 DONE 时只重放同 SKU 其他仓的失败
item（返回 CONFLICT），需后续 warehouse 粒度的 Replay；本 change 不新增 proto 字段。

### US4 — 分配器规范与代码一致（P4）

[ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md) 以 ACCEPTED
记录 as-is 代码：`(priority_rank, available desc, warehouse_id)` 候选排序、双仓先填
靠前候选、`comparePlans` 的规模（含独立 `splitSKUCount` 判据与
`topPriorityQuantity`）、有界 DFS 无记忆化、≤36 方案由结构蕴含、错误详情字段。
ADR-0005 与 ADR-0047 正文不动；`docs/adr/README.md` 计数 42→43 并加索引；
ADR-0048 获 human ACCEPTED（2026-12-20），SPEC-0028 同批批准为 canonical。

## Requirements

- **FR-001 (G2)**：`internal/services/inventory/worker.go` 的过期扫描必须携带
  `warehouse_id` 调用 `Release`；回归测试必须同时覆盖「W1 不被误释放」与
  「W2 过期行被释放」（包括没有 W1 行的情形），断言 stock/ledger 无跨仓副作用。
- **FR-002 (G3)**：Order `queueInventoryConfirm` 在 payload 每个 item 写
  `warehouse_id`；Inventory `handleConfirmRequest` 读取并传
  `pb.OrderItem.WarehouseId`。缺失 `warehouse_id` → `consumer.Permanent`
  （无 W1 回退、无状态写入）。测试覆盖 producer payload、consumer 多仓确认、
  缺失 payload 的拒绝与 0 副作用。
- **FR-003 (G4)**：Replay 的 SKU 选择覆盖该 SKU 全部 warehouse item；任一 `DONE`
  → 整请求 `CONFLICT` 且不重置；其余非 DONE item 逐个扣回 counters、重置
  `PENDING`/attempts=0。测试覆盖同 SKU 多仓全部重放（显式与无 sku 参数）、
  W2 DONE 阻塞、无重复 ledger。
- **FR-004 (G5)**：新增 `docs/adr/0048-inventory-allocation-as-is-amendment.md`
  为 `ACCEPTED 2026-12-20`；准确引用 ADR-0005 §5.2 与 §19.1 #10；不改 ADR-0005/
  ADR-0047；`docs/adr/README.md` 42→43 + 索引行；Release 记录见 ADR-0048。
- **FR-005 (canonical 同步)**：`specs/0028-inventory/spec.md` 更新 G2/G3/G4 为
  **FIXED/已补测试**、G5 指向 ADR-0048（ACCEPTED 2026-12-20）；同步 §3
  当前行为、§5 事件 payload、§7 滚动/回滚、§8/§9；**status approved**；
  19 条 `INV-AC-*` 的 `状态` 全部保持 `未验证`、审查者/日期保持 `—`；
  不改 `specs/README.md`、不合 0024、不改其它 canonical/spec。
- **FR-006 (验证范围)**：只跑相关 inventory/order 测试；必须用
  `scripts/test-dsn.sh "$TEST_MYSQL_DSN" inventory|order` 派生独立 schema 的
  真实 MySQL；需要 NATS 的测试用真实 `TEST_NATS_URL` 且 SKIP 不算 PASS。
  运行 gofmt、相关 go test（含 race/重复）；不 git commit、不提交 `.tmp` evidence；
  不改 proto/schema/migration。

## Acceptance mapping（候选；不改变 AC 状态）

| Fix | SPEC-0028 AC | 新回归测试（真实 MySQL） | 作者结论 |
|---|---|---|---|
| G2 | INV-AC-16 | `canonical_fix_integration_test.go::TestExpiryReleasesExpiredWarehouseNotSiblingW1`、`::TestExpiryReleasesExpiredWarehouseWithNoW1Row` | fixed；AC 仍 `未验证` |
| G3 | INV-AC-15 | `canonical_fix_integration_test.go::TestConfirmConsumerUsesEventWarehouse`、`::TestConfirmConsumerMissingWarehouseRejectedWithoutMutation`；`confirm_consumer_nats_integration_test.go::TestConfirmConsumerNATS`；`confirm_consumer_test.go::TestConfirmHandlerRejectsLegacyPayloadWithoutWarehouse`；`order/inventory_confirm_warehouse_integration_test.go::TestQueueInventoryConfirmPersistsWarehouseID` | fixed；AC 仍 `未验证` |
| G4 | INV-AC-08 | `canonical_fix_integration_test.go::TestReplaySameSKUMultiWarehouseReplaysAllItems`、`::TestReplaySameSKUWithoutSelectionReplaysAllWarehouseItems`、`::TestReplaySameSKUDoneInAnyWarehouseConflicts` | fixed；AC 仍 `未验证` |
| G5 | INV-AC-17（行为不变） | 无新增行为测试；规范修正 ADR-0048 ACCEPTED | ADR-0048 ACCEPTED 2026-12-20 |

## Out of scope / 非目标

- 不在本 change 中自写 AC `已验证`；Release record 属 human 批准后的记录。
- 不改其它 canonical/spec、0024 delta merge。
- 不实现 DFS 记忆化、不改分配器算法/测试、不改 G1/G6/G7/G8/G9 的其它 gap。
- 不新增 proto 字段/迁移/表；不新增 warehouse 级 Replay RPC（记 G4 残余）。

## Release record

| 项 | 值 |
|---|---|
| release_id | `INVENTORY-CANONICAL-FIX-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | G2/G3/G4 defects fixed with tests；G5 via ADR-0048；SPEC-0028 v0.1.1 approved as inventory canonical and merged；specs/README inventory index updated |
| verification | independent code review `review-inventory-canonical` PASS (BLK-1/2/3 closed)；inventory full MySQL+NATS tests + race PASS；governance_check PASS |
| known_limitation | 19 `INV-AC-*` remain `未验证`；G4 SKU-only replay residual (human accepted)；G1/G6/G7/G8 gaps remain；SPEC-0024 delta merge still pending |
| rollback | new ADR supersedes; historical text retained; do not restore fixed G2/G3/G4 defects |
