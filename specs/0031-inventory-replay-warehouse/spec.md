---
id: SPEC-0031
title: 库存操作 Replay 的仓粒度选择
status: approved
version: 1.0.0
updated_at: 2026-12-20
owner: lead
approved_by: human
approved_at: 2026-12-20
supersedes: ["SPEC-0028 INV-AC-08"]
superseded_by: null
change_id: INV-REPLAY-WAREHOUSE-01
domain: inventory
adr: [0049]
---

# Feature Specification: 库存操作 Replay 的仓粒度选择

**Feature Branch**: `0031-inventory-replay-warehouse`
**Created**: 2026-12-20
**Status**: Approved 1.0.0
**Input**: 从 [SPEC-0028 Inventory §3.2 Replay / §8 G4](../0028-inventory/spec.md) 的已接受残余出发：同一 SKU 有 `DONE` item 时，当前只能按 SKU 选择，无法只重放其余仓的失败/缺失 item。目标是让已授权的运营重放入口按仓库缩小选择范围，同时保留现有重放的安全边界。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | SPEC-0028 §3.2（Replay 条款）/ §4 `INV-AC-08` | 增加可选的仓粒度选择；现有 SKU-only / 全量选择的语义保持；旧的“无仓粒度选择”残余不再成立 | merged 2026-12-20；旧 AC `historical`（§4.1） |
| ADDED | SPEC-0028 §4 `INV-AC-20`..`INV-AC-23` | 仓粒度选择、安全拒绝、幂等与会话兼容的可验证 AC | merged 2026-12-20（已验证；reviewer inventory-replay-code-01） |

## Clarifications

### Session 2026-12-20

- Q: Replay 的仓粒度选择应该采用哪种请求形状？ → A: 在现有 `sku_ids` 之外增加可选的 `warehouse_ids` 过滤；两者同时提供时取交集；只给仓库时在该仓范围内选择；都不给时保持现有行为。
- Q: 当请求所选的 SKU/仓库范围中包含已完成的 item 时，系统应该怎么处理？ → A: 只要选择范围包含任一 `DONE` item，整次请求返回 `CONFLICT` 并且零重置；操作者必须用更窄的仓库选择避开它。
- Q: 当选择中有一个 SKU 或仓库在 operation 里找不到对应 item（包括整个选择都无匹配）时，应该返回什么结果？ → A: 返回 `NOT_FOUND` 并且零重置；不能把无匹配值当作无关过滤条件静默继续。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 只重放指定的失败仓 (Priority: P1)

运营在处理一个 `PARTIAL` 的 Inventory operation 时，同一 SKU 在一个仓已经 `DONE`、另一个仓仍是 `FAILED_PERMANENT` 或 `MISSING`。她可以经新增 scoped Admin HTTP、gRPC 或 CLI 只选择那个未完成仓重放，让该 item 重新进入既有重放协议并返回明确的 operation 结果摘要；只有底层阻塞已解除时 W1 才会变为 `DONE`，若仍然缺失则摘要必须是 `PARTIAL`/skipped，不能假报成功。

**Why this priority**: 这正是 G4 残余造成的人工恢复阻塞点；不增加任何自动扫描或新的状态机。

**Independent Test**: 为同一 SKU 构造多仓 operation，让 W2 已 `DONE`、W1 为 `MISSING`。先在不补齐 W1 所需预留的情况下用仓粒度选择重放，响应状态必须为 `PARTIAL`（skipped≥1），不能是 `SUCCEEDED`；再补齐 W1 所需条件后以同一选择重放，响应 `SUCCEEDED` 且 W1 为 `DONE`；两次 W2 的库存状态、ledger 与 outbox 均没有额外动作。

**Acceptance Scenarios**:

1. **Given** W1 的 item 为 `MISSING` 或 `FAILED_PERMANENT`、W2 的 item 为 `DONE`，且 W1 的阻塞条件已解除，**When** 运营选择 W1 重放，**Then** 只有 W1 被重置并执行既有重放协议，W1 变为 `DONE`、摘要状态 `SUCCEEDED`；W2 保持 `DONE` 且没有新的 ledger 或重复业务动作。
2. **Given** 同一场景但 W1 的阻塞条件仍未解除，**When** 运营选择 W1 重放，**Then** 请求被接受且返回 operation 结果摘要，`status=PARTIAL`、`skipped_items>0`、`failed_items=0`，不得返回 `SUCCEEDED`；W2 不受影响。
3. **Given** 同一 SKU 在多个非完成仓有待重放 item，**When** 运营只选择其中一个仓，**Then** 仅该仓的 `FAILED_PERMANENT`/`MISSING` item 被重置；其他终态 item、计数器和状态不变，本来已是 `PENDING` 的项仍按既有 operation 协议推进。
4. **Given** 一次仓粒度选择成功重放，**When** 再次用同一选择重放，**Then** 逻辑与现有“不重放已完成项”的规则一致：不会再次扣减或释放库存，不会产生重复 ledger/outbox。

### User Story 2 - 危险或无效的选择不会留下部分副作用 (Priority: P2)

运营偶尔会选错仓库，或把已完成的 item 放进选择范围。系统必须在任何 item 重置前拒绝这类请求，并让 operation、items、计数器、库存与事件保持请求前的样子。

**Why this priority**: Replay 会移动库存；一个“先重置第一项再发现后面不能做”的请求会扩大损坏面。

**Independent Test**: 临时副本/集成测试分别提交包含 `DONE` item、未知选择、包含不存在 item 的选择以及并发请求；断言错误码正确、所有业务状态和副作用数不变，且未被更早的无关 guard 假拒绝。

**Acceptance Scenarios**:

1. **Given** 选择范围包含任一 `DONE` item，**When** 运营提交重放，**Then** 返回 `CONFLICT`，在重置任何 item 之前终止；operation、items、计数器、库存、ledger 与 outbox 均不变。
2. **Given** 选择指向不存在于该 operation 的 SKU 或仓库，或没有匹配的 item，**When** 提交重放，**Then** 返回 `NOT_FOUND` 并且没有任何重置；即使无效 item 位于选择列表靠后位置也不能留下前面 item 的副作用。
3. **Given** 同一请求同时有非法 ID、未知 selector、operation 不存在或多个错误条件，**When** 提交重放，**Then** 按 scoped 输入规则（非法输入 → operation 不存在 → selector 无匹配 → 选中 `DONE`）优先级返回确定错误，且零重置。
4. **Given** 两个请求并发重放重叠范围，**When** 两个事务竞争，**Then** 不得产生第二次库存动作或 ledger；一次成功或按既有并发语义失败均可，但最终库存/ledger/outbox 只能反映一次真实动作。

### User Story 3 - 现有入口和默认行为不受影响 (Priority: P3)

旧运营脚本与调用方在不提供仓粒度选择时继续使用旧 Admin `/replay`、旧 gRPC method 与 CLI 旧参数，并得到原有行为；新增 scoped 入口（新 Admin path、`ReplayInventoryOperationScoped`、CLI `-warehouses`）对同一选择解释一致。

**Why this priority**: 这是 additive 能力，不能让既有恢复脚本静默变宽或变窄。

**Independent Test**: 既有 replay 测试不改期望仍通过；旧请求（没有仓选择）对新服务器的结果与新请求在新旧入口上相同；空选择维持当前默认语义。

**Acceptance Scenarios**:

1. **Given** 调用方只给原有 SKU 选择，**When** 请求重放，**Then** 解析仍按该 SKU 的全部仓执行，且任一 `DONE` item 仍使整次请求 `CONFLICT`。
2. **Given** 调用方未给任何选择，**When** 请求重放，**Then** 仍选择所有非 `DONE` item。
3. **Given** 运营在新的 scoped Admin HTTP、CLI 与 scoped gRPC 入口提交同一选择，**When** 它们都调用重放入口，**Then** 选中的 item 范围、结果摘要或错误分类一致。

### Edge Cases

- 同一 SKU 的 `DONE` 在未被选择的仓库时，不得阻塞被选中的失败仓；`DONE` 在被选择范围内时，必须阻塞整次请求。
- 重复的 SKU 或仓库选择要被去重，不能导致重复计数修改。
- 空选择（不指定选择）保持现有“所有非 DONE item / SKU 全仓”的规则；不能因新增筛选而缩小默认范围。
- 选择包含不存在于 operation 的 SKU 或仓库（包括位于选择列表非首项）时，不能产生任何重置；scoped 输入的错误优先级必须先于 `DONE` 冲突判断。
- 只给仓库选择、且该仓里存在其他 SKU 的 `DONE` item 时，按 Q2 的整单 `CONFLICT` 处理；要缩小范围可同时给 `sku_ids`。
- 重放后 item 仍可能为 `MISSING`（取消缺预留时）；此时 scoped 响应应返回 `PARTIAL`/skipped 而非假 `SUCCEEDED`。
- 选择的全部 item 已是 `DONE` 时属于冲突，不得再次重放。
- 选择只决定重置范围；既有 operation 协议仍会运行所有 `PENDING` item，因此未选中的既有 `PENDING` 项可以按原协议推进，但不得被本次请求重置。
- 既有 operation 状态、计数器、尝试次数与终态事件保持原有协议；不新增状态，不新增后台自动重放。
- 既有 `inventory op-replay` 操作参数保持可用；新增选择只能是可选的，并且必须与 gRPC 语义一致。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 系统必须允许运营在显式重放中在既有 `sku_ids` 之外提供可选的 `warehouse_ids` 过滤，以缩小可用 item 集合。两者同时提供时取交集；只给 `warehouse_ids` 时在该仓范围内选择；都不给时保持现有行为。
- **FR-002**: 未提供仓粒度选择时，系统必须保持当前 SKU-only 与无选择的行为不变；提供仓粒度选择时，只有选定范围内、状态为 `FAILED_PERMANENT` 或 `MISSING` 的 item 可以被重置为待重放，未被选中的终态 item 不得改变。随后仍按既有 operation 协议运行待处理 item，本来已是 `PENDING` 的未选中项也继续按原协议推进。
- **FR-003**: 选择解析必须确定、可重复：重复的标识被去重；同时给 SKU/仓选择时取交集，只给仓选择时在该仓范围内选择，未给任何选择时保持现有默认；不得依赖列表顺序。
- **FR-004**: 如果所选范围包含任意 `DONE` item，请求必须在重置任何 item 之前失败为 `CONFLICT`，所有业务状态与副作用不变；不能跳过该 `DONE` 只重放其他项。
- **FR-005**: 选择引用了不属于该 operation 的 SKU 或仓库（含非首项和没有任何匹配项的选择）时必须返回 `NOT_FOUND` 且不产生任何重置；不能将无匹配值当无关过滤器忽略。非正数/畸形标识属于非法输入，不得被静默忽略。Scoped 输入的判断优先级固定为：输入结构/ID 非法 → `INVALID_ARGUMENT`；operation 不存在 → `NOT_FOUND`；selector 无匹配 → `NOT_FOUND`；解析后的范围含 `DONE` 或未知 item 状态 → `CONFLICT`。旧 RPC 的输入校验和逐 SKU 错误优先级不变（先按 SKU 顺序检查 existence → DONE → item 状态；例如 `[1,999]` 且 SKU1 有 DONE 时旧入口仍返回 `CONFLICT`，scoped 返回 `NOT_FOUND`）。
- **FR-006**: 成功重放必须复用既有 operation item 重放协议：将命中的 item 置为待处理、重置尝试次数并更新被重置 item 对应的计数器，随后按既有本地/事务规则执行；不得新增操作状态、schema、事件类型或迁移。
- **FR-007**: 旧 Admin 路由 `POST /api/admin/v1/inventory/operations/:operationId/replay` 保持旧 `sku_ids`/旧 RPC/旧响应；新增独立 scoped 路由 `POST /api/admin/v1/inventory/operations/:operationId/replay-scoped`（严格拒绝未知 JSON 字段，使用 scoped RPC），并新增 gRPC `ReplayInventoryOperationScoped` 与 CLI `-warehouses`。这些 scoped 入口对同一选择解析为同一组 item，均遵守安全与默认规则；旧调用方式、旧参数与旧响应继续可用。Admin/CLI 收到旧 Inventory 的 `UNIMPLEMENTED` 时必须报错，绝不能回退旧 RPC。
- **FR-008**: 重放只能在显式请求下发生；不得新增后台扫描器、自动恢复或对已 `DONE` item 的再次业务执行。并发请求不得造成重复库存动作或重复 ledger。
- **FR-009**: scoped 成功响应必须返回可判定的 operation 摘要（operation_id、status、total/succeeded/failed/skipped/retryable 计数）：只有 operation `SUCCEEDED` 才可标 `SUCCEEDED`；`failed=0` 且仍有 skipped 时返回 OK + `status=PARTIAL` 及计数；`retryable_items>0` 返回 `UNAVAILABLE`，`failed_items>0` 返回 `FAILED_PRECONDITION`，不得只以空响应/`ok:true` 掩盖结果。

### Key Entities *(include if feature involves data)*

- **Inventory Operation / Operation Item**：现有 `inventory_operations` 与 `inventory_operation_items`；一项由 SKU 与 warehouse 唯一标识，状态含 `PENDING` / `DONE` / `FAILED_PERMANENT` / `MISSING`。
- **Replay Selection**：一次显式重放的请求范围；可能是旧选择（无/仅 SKU）或新增的仓粒度选择；只影响哪些待重放 item 被 reset，不成为新的持久事实。
- **Inventory Reservation / Ledger / Outbox**：既有库存动作与幂等证据；本 change 不新增其所有权、schema 或事件类型。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 在同一 SKU W1 为 `MISSING`/`FAILED_PERMANENT`、W2 已 `DONE` 的操作里，当 W1 的阻塞条件解除后选择 W1 可使其变成 `DONE` 且摘要 `SUCCEEDED`；若仍缺失，摘要必须为 `PARTIAL`/skipped 而不是 `SUCCEEDED`。两次 W2 的库存、ledger 与 outbox 都没有任何额外变更。
- **SC-002**: 选择范围内有任何 `DONE`、或引用未知/不存在选择时，请求失败且 operation、全部 items、计数器、库存、ledger 与 outbox 的副作用数均为 0。
- **SC-003**: 在不提供仓粒度选择时，现有 replay 测试（含“SKU 有 DONE → CONFLICT”和“无选择 → 所有非 DONE”）保持通过，行为与基线一致。
- **SC-004**: 新的 scoped Admin HTTP、scoped gRPC 与 CLI `-warehouses` 对同一选择产生相同的选中范围、结果或错误分类；同一服务器版本下解析无差异。
- **SC-005**: 没有新增 schema migration、状态、事件类型或后台扫描器；现有库存不变量在成功、拒绝和并发路径下保持成立。
- **SC-006**: scoped 成功响应在 `SUCCEEDED` 与只剩 skipped 的 `PARTIAL` 之间可区分，并展示计数；重试/失败分别以 `UNAVAILABLE` / `FAILED_PRECONDITION` 错误分类，不出现“只 skipped 却 `SUCCEEDED`”。

## Assumptions

- 调用方已经拥有现有 Inventory 恢复操作权限；本 change 不改鉴权模型、不新建管理 UI。
- 不修改 Order、Payment、AfterSales 或 fulfilled 流程；只改变显式 Inventory operation Replay 的选择与安全边界。
- 默认无仓选择的行为是现行 canonical 行为，升级不能使既有运营命令悄悄变宽。
- 维持单调、幂等的库存不变量：已 `DONE` 的 item 永不重放，任何失败选择都不产生部分重置。
- 无 schema 迁移；本次 scope 来自 [SPEC-0028 §8 G4](../0028-inventory/spec.md) 的残余限制，不扩展为后台自动 replay 或重做整个 operation 协议。
- 旧 Admin BFF 版本没有 scoped 路由；新的 scoped path 在旧 BFF 上应为 404（fail closed）。旧 Inventory 服务端没有 scoped RPC，调用返回 `UNIMPLEMENTED`。新 Admin/CLI 不得在任一 `UNIMPLEMENTED` 后回退旧 RPC。

## 状态所有权 / 兼容 / 回滚

- 唯一 writer 不变：`inventory_operations` / `inventory_operation_items` 只由 Inventory 写；`inventory_ledger`、`inventory_stocks` 与 outbox 的写入仍沿既有 operation 协议，不新增第二 writer。
- 兼容：旧 Admin `/replay`、旧 `ReplayInventoryOperation` 与旧 CLI 参数保持原样。新的 scoped 能力只走新 Admin path `.../replay-scoped`（严格 JSON）、新 gRPC `ReplayInventoryOperationScoped` 与 CLI `-warehouses`；旧 Admin BFF 无新路由→404，旧 Inventory 无新 RPC→`UNIMPLEMENTED`，新 Admin/CLI 不得回退旧 RPC。滚动顺序：Inventory 先支持 scoped RPC，再部署 Admin BFF/操作者；绝不能向旧路由发送新选择。
- 回滚：停用新选择的调用路径并回到旧的 SKU-only/全量 Replay；不删除 inventory 状态或 ledger；不通过反向业务操作抹去已发生的库存动作。

## 项目验收与契约约定

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| INV-AC-20 仓粒度选择的解析、默认/组合语义与 scoped/legacy 输入校验区别、错误优先级确定且可重复 | 已验证 | test | `internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeRejectsUnknownAndInvalid`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeIntersection`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeWarehouseOnly`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeDedupesSelectors`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeEmptyWarehouseFilterKeepsLegacyConflict`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeNoFiltersUsesLegacy`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplayLegacyUnknownSkuAfterDoneKeepsConflictPrecedence` | inventory-replay-code-01 / 2026-12-20 |
| INV-AC-21 选中 W1 可以重放；成功摘要区分 SUCCEEDED / 仅 skipped 的 PARTIAL；未选中项与 `DONE` 兄弟仓零多余额外动作 | 已验证 | test | `internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeReplaysSelectedWarehouse`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeStillMissingReturnsPartial`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeFailedPermanentReplays`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeStillFailedReturnsFailed`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeCLIHelperReplaysSelected`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopePendingItemsContinue`；`internal/services/inventory/replay_outcome_test.go::TestReplayOutcomeSummaryAndErrorClassification` | inventory-replay-code-01 / 2026-12-20 |
| INV-AC-22 选择含 `DONE` 或未知/不存在 item 时按错误优先级整单失败，状态/计数器/库存/ledger/outbox 零变更；并发不重复执行 | 已验证 | test | `internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeRejectsSelectedDone`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeRejectsUnknownAndInvalid`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeEmptyIntersection`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeConcurrent`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplayLegacyUnknownSkuAfterDoneKeepsConflictPrecedence` | inventory-replay-code-01 / 2026-12-20 |
| INV-AC-23 旧路径/旧响应不变；新 scoped Admin（严格 JSON）、gRPC、CLI 选择与结果一致；UNIMPLEMENTED 不回退；无 schema/状态/后台扫描器变更 | 已验证 | test; contract | `internal/services/admin/catalog_write_handlers_test.go::TestReplayInventoryOperationScopedRouteReturnsSummary`；`internal/services/admin/catalog_write_handlers_test.go::TestReplayInventoryOperationScopedRouteRejectsUnknownJSONField`；`internal/services/admin/catalog_write_handlers_test.go::TestReplayInventoryOperationScopedUnimplementedDoesNotFallback`；`internal/services/admin/catalog_write_handlers_test.go::TestReplayInventoryOperationAdminToGRPCActualSeam`；`internal/services/admin/catalog_write_handlers_test.go::TestReplayInventoryOperationLegacyRouteKeepsOldShape`；`internal/services/admin/catalog_write_handlers_test.go::TestReplayInventoryOperationLegacyRouteRejectsWarehouseFields`；`cmd/inventory/main_test.go::TestParseReplayIDFlag`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplaySameSKUWarehouseScopeCLIHelperReplaysSelected`；`internal/services/inventory/replay_warehouse_integration_test.go::TestReplayLegacyUnknownSkuAfterDoneKeepsConflictPrecedence`；`internal/services/inventory/operations_integration_test.go::TestReplayMissingCancelItem`；`internal/services/inventory/canonical_fix_integration_test.go::TestReplaySameSKUMultiWarehouseReplaysAllItems`；`internal/services/inventory/canonical_fix_integration_test.go::TestReplaySameSKUWithoutSelectionReplaysAllWarehouseItems`；`internal/services/inventory/canonical_fix_integration_test.go::TestReplaySameSKUDoneInAnyWarehouseConflicts`；`internal/services/inventory/replay_outcome_test.go::TestReplayOutcomeSummaryAndErrorClassification` | inventory-replay-code-01 / 2026-12-20 |

- 本 change 已替代 `SPEC-0028` 的 `INV-AC-08`：旧 AC 的“无仓粒度选择、同 SKU 有 DONE 则无法只重放其余仓”的残余限制不再成立；旧 AC 已标 `historical`，`superseded_by` 与 AC supersession history 已在 §4.1/§12 记录。
- 高风险测试要求已落实：red seam、负例/并发/race、同一 head 真实 seam 两次与 independent CODE-REVIEW；AC 状态由审查者写，Release 由人类批准。
- 无 schema 变更；接口/选择器/兼容机制由 [ADR-0049](../../docs/adr/0049-inventory-replay-warehouse.md) 记录。

## Release record

| 项 | 值 |
|---|---|
| release_id | `INV-REPLAY-WAREHOUSE-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | SPEC-0031 / ADR-0049：可选 `warehouse_ids` 的 Inventory operation Replay、outcome 摘要、Admin `/replay-scoped`（严格 JSON）、gRPC `ReplayInventoryOperationScoped`、CLI `-warehouses`；旧入口/旧响应保持 |
| AC | `INV-AC-20..23` 已验证（reviewer `inventory-replay-code-01`，2026-12-20；check refs 见上表）；independent code review PASS after C1 fix；checklist 30/30 |
| known_limitation | 未实际触发 GitHub Actions；旧 Admin BFF/旧 Inventory 二进制未运行（404/UNIMPLEMENTED 为源码/结构边界）；未执行生产滚动/权限演练；`human_spot_check=not_run`；未新增性能目标 |
| rollback | 停用 `/replay-scoped` 与 CLI `-warehouses`，退回旧 `/replay`、旧 `ReplayInventoryOperation`/CLI；不删除/不反向补偿库存状态与 ledger；旧 AC `historical`，supersession 仍留档 |
