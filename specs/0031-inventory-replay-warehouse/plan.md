# Implementation Plan: Inventory Replay 的仓粒度选择

**Branch**: `0031-inventory-replay-warehouse` | **Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/0031-inventory-replay-warehouse/spec.md`

## Summary

在 Inventory 的显式 Replay 恢复路径上增加可选 `warehouse_ids` 过滤：与既有 `sku_ids` 取交集，只重置选择范围内的 `FAILED_PERMANENT`/`MISSING` item，并保持 `DONE` 永不重放。为处理混合版本下“旧服务端忽略新字段 → 反而重放更宽 SKU 范围”的风险，不向旧 `ReplayInventoryOperation` 请求加字段，而是新增 additive 的 `ReplayInventoryOperationScoped` RPC；Admin BFF 仅在提供 `warehouse_ids` 时调用它，CLI 新增 `-warehouses`。复用既有 operation/item 锁、事务重放与状态机，无 schema、migration、新状态或后台扫描器。

## Technical Context

**Language/Version**: Go 1.27.0（toolchain go1.27.5）；Protocol Buffers / gRPC；Bash CLI 入口（`cmd/inventory`）  
**Primary Dependencies**: 现有 `internal/services/inventory` replay/operation 协议、`api/gen/mall/v1` gRPC 生成代码、Gin Admin BFF、MySQL；`protoc` 36.2（proto 重生成）；不新增第三方依赖  
**Storage**: MySQL `inventory_operations`、`inventory_operation_items`、`inventory_stocks`、`inventory_ledger`、`outbox_events`；**无迁移**，无新表/列  
**Testing**: Go tests；真实 MySQL（`TEST_MYSQL_DSN`，inventory 包）集成测试；`-race`；Admin handler `httptest`/fake client；`go test`、`make proto-guard`、`governance_check.py`  
**Target Platform**: Linux server（Go services）+ macOS 本地测试；Admin 通过 `/api/admin/v1` HTTP 入口与 gRPC 调用 Inventory  
**Project Type**: Backend services / gRPC API / Admin HTTP BFF / CLI  
**Performance Goals**: 不新增可量化的性能目标；选择在既有单个 operation 的行锁事务内 O(items) 完成，无额外查询  
**Constraints**: 旧 `ReplayInventoryOperation` 请求/语义不变；selection 不允许 silent ignore；已选 `DONE` 整单 `CONFLICT` 零重置；未匹配 `NOT_FOUND` 零重置；无 schema/state/event/scanner；不改 Order/Payment/AfterSales  
**Scale/Scope**: 单 Inventory operation 的 item 集合（既有 bounded operation）；本 change 仅改 Inventory replay API + Admin 转发 + CLI 参数 + 对应文档/契约

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Spec 是契约**：已写 SPEC-0031；受影响 canonical `SPEC-0028 §3.2` / `INV-AC-08` 已明确；`Change delta` 已写；不凭 plan 猜行为。
- **接口契约版本化**：新 scoped RPC 是 additive；旧 method/request 不变；ADR-0049 记录跨 Admin↔Inventory 协议选择与 fail-closed 原因。
- **状态唯一 writer**：Inventory 仍是 `inventory_operations` / `inventory_operation_items` / `inventory_ledger` / `inventory_stocks` 的唯一 writer；不新增写方。
- **人类决定**：最终 Spec/ADR、合入、Release 仍需 human；实施前有独立 PRE-REVIEW，代码后独立 CODE-REVIEW。
- **测试真实性**：核心 seam 红先行：先有失败测试指向选择的 success path，再实现；真实 MySQL seam、负例/并发/race、同一 head 两次 E2E 均有任务。
- **工程边界**：不改无关服务/枚举/目录；无 schema/migration；不扩 ignore；无新依赖；收尾停在作者交接。
- **版本化`WIP`等团队节奏**不是 plan gate 字段；不写入本 plan。

**Post-Design re-check**: PASS（D1 的 new RPC 解决混合版本 fail-closed；D2 的 selection 全在既有锁和事务内；没有新增状态/存储/事件；未违反任何 MUST）。

## Project Structure

### Documentation (this feature)

```text
specs/0031-inventory-replay-warehouse/
├── spec.md
├── plan.md
├── research.md
├── contracts/
│   └── replay-scope.md
├── quickstart.md
├── checklists/
│   ├── requirements.md
│   └── replay-warehouse-review.md   # /speckit-checklist 生成，reviewer-owned
└── tasks.md                             # /speckit-tasks 生成
```

`data-model.md` 不生成：本 change 不新增持久实体/字段/迁移，只是选择现有 operation item；相关实体在 spec Key Entities 与 canonical 已存在。

### Source Code (repository root)

```text
api/proto/mall/v1/mall.proto                  # new scoped RPC + request message
api/gen/mall/v1/mall.pb.go                    # make proto
api/gen/mall/v1/mall_grpc.pb.go               # make proto
internal/services/inventory/operations.go     # selection helper + scoped replay entry
internal/services/inventory/replay_rpc.go     # scoped RPC / CLI adapters
internal/services/inventory/operations_integration_test.go
internal/services/inventory/canonical_fix_integration_test.go  # replay integration tests
cmd/inventory/main.go                         # -warehouses + scoped call
internal/services/admin/catalog_write_handlers.go  # optional warehouse_ids JSON -> scoped RPC
internal/services/admin/catalog_write_handlers_test.go # new handler coverage
docs/openapi/admin.yaml                       # request body schema
frontend/packages/api/src/generated/admin.ts  # regenerated client types
docs/services/inventory.md                     # document selector + CLI
docs/adr/0049-inventory-replay-warehouse.md   # decision / accepted only after human
docs/adr/README.md                             # ADR index
specs/0028-inventory/spec.md                  # Release-time delta merge + old AC historical
specs/README.md                               # index/authority mapping at Release
```

**Structure Decision**: 复用既有 Go 服务布局和 protobuf/gRPC 生成流程；仅触及 Inventory + Admin BFF + command + docs。没有新服务、模块或数据迁移。

## Design

### D1 — API / request shape

- Add additive RPC `ReplayInventoryOperationScoped(ReplayInventoryOperationScopedRequest) returns (Empty)` with `operation_id` (1), `sku_ids` (2), `warehouse_ids` (3).
- Keep `ReplayInventoryOperation` / `ReplayInventoryOperationRequest` byte/contract-compatible; old callers keep old semantics. No `warehouse_ids` field on old request.
- Admin JSON request gains optional `warehouse_ids`; only when non-empty calls `ReplayInventoryOperationScoped`; empty/absent calls old RPC. New `ReplayInventoryOperationScopedForCLI(ctx, opID, skus, warehouses)` and new `-warehouses` flag; old `ReplayInventoryOperationForCLI` remains and delegates with no warehouse filter.
- This is deliberate: old servers ignore unknown protobuf fields and could fall back to all-warehouse SKU replay; a new method on an old server yields `UNIMPLEMENTED` (fail closed).

### D2 — selection semantics

- Dedupe SKU/warehouse filters; reject non-positive IDs with `INVALID_ARGUMENT` at the new entry points.
- No `warehouse_ids` => unchanged legacy SKU-only / no-filter selection.
- With `warehouse_ids`: filter operation items by SKU (if supplied) and warehouse (if supplied); a supplied filter term must appear in the matched set (otherwise `NOT_FOUND`; no silent ignore) and the matched set must be non-empty. Matched range containing any `DONE` => `CONFLICT` before reset.
- On success reset only matched `FAILED_PERMANENT`/`MISSING` items: counters decrement matching item, `status=PENDING`, `attempts=0`, `last_error=''`. Selected `PENDING` items are already pending; existing `runOperationLocal` resumes all pending items (unchanged protocol). No new state/schema/event.
- Keep `loadOperationTx(..., true)` (`FOR UPDATE` operation + items) inside `withLocalTxRetry`; selection and reset stay in one transaction; a refused request does not change counters/items/stock/ledger/outbox. Concurrent overlapped replays must not double-apply.
- Existing code path/old errors for SKU-only and default behavior remain.

### D3 — verification

- Real MySQL tests around `applyInventoryOperation` + scoped replay: W1 missing/failed, W2 DONE, select W1; warehouse-only/intersection; duplicate selectors; DONE in selection → CONFLICT with all state & side-effect counters unchanged; unknown selection → NOT_FOUND zero reset; invalid item later in the set gives no partial reset; default old tests unchanged.
- Admin handler tests: `warehouse_ids` is forwarded to the scoped RPC; empty/absent uses old RPC and preserves JSON compatibility. Generated OpenAPI/TS types updated.
- Proto guard `make proto-guard`; no schema migration. Test command details in `quickstart.md`.
- Red seam: test first hits missing scoped API (or after contract scaffold, observable failure of the target selection behavior); record commit + exact failing output in `.tmp/review/INV-REPLAY-WAREHOUSE-01/`. Post-implementation run same-head true seam twice; `-race`; negative & concurrency.
- Release-time: mark `SPEC-0028 INV-AC-08` historical, add `INV-AC-20..23`, add `AC supersession history`, merge delta into `SPEC-0028`, update `specs/README.md` authority mapping. No claim of AC status before reviewer.

## Complexity Tracking

No constitution violations or added complexity requiring justification.

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：新 ADR-0049 记录 Admin↔Inventory scoped RPC、fail-closed 混合版本、选择/错误矩阵、复用既有事务；`SPEC-0028` 的 `INV-AC-08` 由 `INV-AC-20`..`INV-AC-23` 替代；Inventory 的 `available = on_hand - reserved`、`0 <= reserved <= on_hand`、唯一 writer、ledger/outbox 同事务与唯一 event 等既有 INV 不变。MUST NOT 重放 `DONE` 或新增 writer。
- **状态所有权 / 异常恢复**：Inventory 唯一写 `inventory_operations` / `inventory_operation_items` / stock / ledger / outbox；现有 `FOR UPDATE` + per-item 协议。选择错误在任何 reset 之前返回：`INVALID_ARGUMENT`（非法/非正 filter）、`NOT_FOUND`（不匹配/unknown operation）、`CONFLICT`（选中范围内 DONE/无效状态）。无新重试、超时、迁移或补偿状态；既有崩溃恢复不变。
- **测试**：行为变更有测试；高风险按 `high-risk-review.md`：先红 seam（commit+真实输出）→ implementation → converge → 同一 head 真实 MySQL 集成/真 seam 两次 → 负例（错误分类+状态不变+ledger/outbox 0 变化）→ 并发/race。多 item 负例覆盖非首项，确认命中选择分支而非更早 guard。unit/precheck 不能单独充当 outcome。`TestReplaySameSKU*` 命名保持被 `make test-integration` 的 inventory 过滤器覆盖。
- **范围**：只改 Inventory replay 的 proto/generated、服务、Admin 转发、CLI 参数、相关 docs/tests/ADR/Spec Kit；不改 Order/Payment/AfterSales 或 inventory 其他操作；不做无关重构；evidence/review 只在 `.tmp/review/INV-REPLAY-WAREHOUSE-01/`（不提交）。
