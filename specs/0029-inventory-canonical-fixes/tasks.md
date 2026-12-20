# Tasks: Inventory canonical 缺陷修复（`INVENTORY-CANONICAL-FIX-01`）

**Input**: [spec.md](./spec.md) / [plan.md](./plan.md)（canonical 目标
[SPEC-0028](../0028-inventory/spec.md)，仍 draft）
**Tests**: 必须；G2/G3/G4 均有真实 MySQL 反例回归，SKIP 不算 PASS。
**格式**: `- [x] Tnnn description ... (FR: ...; AC: ...; depends: ...; exit: ...)`

## Phase 1: Baseline

- [x] T001 记录 baseline：`git status --porcelain` 干净、`git rev-parse HEAD` =
  `7e2435e`；读 `docs/development.md`、INVENTORY-CANONICAL-01 的 REVIEW /
  HUMAN-DECISIONS、SPEC-0028、ADR-0005 §5.2 与 inventory test harness
  （`seckillTestDB`）；写 `.tmp/review/INVENTORY-CANONICAL-FIX-01` 证据前不改仓库
  （FR: 全部；AC: —；depends: 无；exit: baseline 记录存在）。

## Phase 2: G2 expiry

- [x] T002 `internal/services/inventory/worker.go` 抽出 `expireOnce`，SELECT 增加
  `warehouse_id` 并在 `Release` 请求带上；新增 `canonical_fix_integration_test.go`
  的 `TestExpiryReleasesExpiredWarehouseNotSiblingW1`（同订单同 SKU 同 qty：W1 未到期
  HELD + W2 过期 HELD，旧实现会错误释放 W1）与
  `TestExpiryReleasesExpiredWarehouseWithNoW1Row`（仅 W2 过期，旧实现漏放 W2）；
  断言仅 W2 变 RELEASED、W1 stock/ledger/事件不变（FR: FR-001；AC: INV-AC-16；
  depends: T001；exit: 两个测试在真实 MySQL PASS）。

## Phase 3: G3 confirm warehouse

- [x] T003a `internal/services/order/service.go::queueInventoryConfirm` 为每个 item
  写 `warehouse_id`；新增
  `internal/services/order/inventory_confirm_warehouse_integration_test.go::TestQueueInventoryConfirmPersistsWarehouseID`
  （真实 order test DB 读 outbox payload），断言 W2/W3 warehouse 原样持久化
  （FR: FR-002；AC: INV-AC-15；depends: T001；exit: 测试 PASS）。
- [x] T003b `internal/services/inventory/confirm_consumer.go` 的 `confirmEvent` 读
  `warehouse_id` 并传 `pb.OrderItem.WarehouseId`；缺失 → `consumer.Permanent`
  （无 W1 回退、无状态写入）。更新现有 confirm 单测/NATS payload；新增
  `TestConfirmHandlerRejectsLegacyPayloadWithoutWarehouse`、
  `TestConfirmConsumerUsesEventWarehouse`（W1/W2 同 SKU 都 HELD，只确认 W2）、
  `TestConfirmConsumerMissingWarehouseRejectedWithoutMutation`（断言 reservation/
  stock 不变，operation/ledger/outbox 0 行），并把 `TestConfirmConsumerNATS` 改为
  W2 多仓 payload（FR: FR-002；AC: INV-AC-15；depends: T003a；exit: 上述测试 +
  `TestConfirmConsumerMultiSKUOperation` PASS）。

## Phase 4: G4 replay

- [x] T004 `internal/services/inventory/operations.go` 增加
  `operation.itemsForSKU`；replay 的 `sku_ids` 去重，未给时选所有含非 DONE item 的
  SKU（去重）；选定 SKU 的全部 warehouse item 中任一 `DONE` → 整请求 CONFLICT
  （不重置）；否则全部非 DONE 的 `FAILED_PERMANENT`/`MISSING` item 逐个扣 counters、
  重置 PENDING/attempts=0（WHERE 带 warehouse_id）。测试：
  `TestReplaySameSKUMultiWarehouseReplaysAllItems`（SKU1 W1+W2 都重置且 SKU2 未选保持
  MISSING）、`TestReplaySameSKUWithoutSelectionReplaysAllWarehouseItems`（空 sku_ids
  也选全部仓）、`TestReplaySameSKUDoneInAnyWarehouseConflicts`（**W2 DONE** 非首项：
  CONFLICT、状态不变、ledger 不重复）（FR: FR-003；AC: INV-AC-08；depends: T001；
  exit: 三个测试 PASS）。

## Phase 5: ADR-0048 + canonical sync

- [x] T005 写 `docs/adr/0048-inventory-allocation-as-is-amendment.md`（PROPOSED
  2026-12-20，逐条修正 ADR-0005 §5.2 候选排序/双仓分配/比较序列/记忆化/错误详情），
  不改 ADR-0005/0047，不造 Release record；`docs/adr/README.md` 42→43 并加索引行
  （FR: FR-004；AC: —；depends: T001；exit: ADR 链接可解析、索引含 0048）。
- [x] T006 同步 `specs/0028-inventory/spec.md`：§3.1 expiry、§3.2 Replay、§3.5
  allocation、§3.6 consumer、§5 confirm payload、§7 滚动/回滚、§8 G2/G3/G4→FIXED、
  G5→ADR-0048 PROPOSED、G6 去 RunExpiry、§9 ADR；AC-08/15/16 增测试引用且
  **状态仍 `未验证`、审查者/日期仍 `—`、仍 draft、19 AC**；同步 research 的过时
  finding 并保留历史；新增 0029 packet（本目录 spec/plan/tasks）；不改
  `specs/README.md` inventory 登记、不合并 0024、不改其它 canonical/spec
  （FR: FR-005；AC: 全部 19 条状态不变；depends: T002-T005；exit: 表结构/链接/
  check refs 检查通过；reviewer/human 决定是否批准）。
- [x] T006b `Makefile` 的 `test-integration` inventory/order `-run` 过滤器加入
  新回归测试名（G2 expiry、G3 confirm handler/consumer/producer、G4 replay），
  让 `make test-integration` 不遗漏这些测试（FR: FR-006；AC: G2/G3/G4 测试；
  depends: T002-T004；exit: 过滤器含全部新测试名）。

## Phase 6: Author verification / convergence

- [x] T007 `gofmt -l <changed go files>` 空输出；`git diff --check` exit 0；
  `python3 scripts/governance_check.py` PASS（新 ADR 链接、spec check refs）
  （FR: FR-006；AC: —；depends: T002-T006；exit: 见 handoff 的精确命令/exit）。
- [x] T008 跑真实环境：inventory 全包 `go test ./internal/services/inventory -count=1`
  （MySQL 派生 schema + NATS）；新/相关 inventory 回归
  `go test -race -count=2 ... -run 'TestExpiry|TestReplaySameSKU|TestConfirmConsumerUsesEventWarehouse|TestConfirmConsumerMissingWarehouse|TestConfirmHandler|TestConfirmConsumerNATS|TestConfirmConsumerMultiSKUOperation'`；
  order producer `go test -race -count=2 ./internal/services/order -run TestQueueInventoryConfirmPersistsWarehouseID`
  （FR: FR-006；AC: G2/G3/G4 测试；depends: T007；exit: 全部 PASS，无 SKIP 当 PASS）。
- [x] T009 Author analyze/converge：对照 spec/plan/tasks/代码复核 FR-001..FR-006；
  无未映射 FR；未发现需追加的新任务；AC 状态未改。**仍待**：独立代码审查
  （reviewer 写 `.tmp/review/.../CODE-REVIEW.md`）、human 批准 SPEC-0028 与
  ADR-0048（PROPOSED→ACCEPTED）、之后才可做 README 登记/0024 merge
  （FR: 全部；AC: 状态只归 reviewer/human；depends: T008；exit: handoff 说明）。
- [ ] T010 独立代码审查 + human final approval：作者不执行、不写 PASS/Release；
  等 reviewer/human。ADR-0048 目前 PROPOSED，canonical 仍 draft
  （FR: —；AC: 全部 19 条；depends: T009；exit: reviewer/human 的记录）。

## Convergence

- Author converge（T009）：FR-001..FR-006 均已在代码/测试/文档落点；G9 waiver
  保留不动；无新行为范围。未关闭项：独立审查、ADR-0048 human final approval、
  SPEC-0028 approval/README 登记/0024 merge（均非作者动作）。
