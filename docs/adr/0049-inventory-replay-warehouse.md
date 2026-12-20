# 0049 — Inventory operation Replay 的仓粒度选择

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20**（human approved；Release `INV-REPLAY-WAREHOUSE-01-R1`） |
| Change ID | `INV-REPLAY-WAREHOUSE-01` |
| Tier | R3 高风险：库存重放/并发/操作员接口 |
| Date | 2026-12-20 |
| Deciders | human（2026-12-20 approved Spec+ADR） |
| Related | [SPEC-0031](../../specs/0031-inventory-replay-warehouse/spec.md)、[SPEC-0028](../../specs/0028-inventory/spec.md) §3.2 / §8 G4 / `INV-AC-08`、[high-risk-review](../../docs/guides/high-risk-review.md) |

## 背景

Inventory 的 `ReplayInventoryOperation(operation_id, sku_ids)` 是显式恢复路径：选择 SKU 时覆盖该 SKU 的全部 `(sku, warehouse)` item，任一 item 为 `DONE` 就整次 `CONFLICT`，其余情况下重置 `FAILED_PERMANENT`/`MISSING` item 并复用 operation 协议。因此同一 SKU 的一个仓已 `DONE` 时，无法只重放其他仓的失败/缺失项，这正是 [SPEC-0028 §8 G4](../../specs/0028-inventory/spec.md) 的已接受残余（owner lead / 2026-12-31）。

当前入口：Admin HTTP `POST /api/admin/v1/inventory/operations/:operationId/replay`（JSON `sku_ids`）、gRPC `ReplayInventoryOperation`、CLI `inventory op-replay -operation <id> [-skus ...]`。现有选择在 `loadOperationTx(..., true)`、`withLocalTxRetry` 的 `FOR UPDATE` 事务内运行。

## Clarify decisions

| question | decision | owner | status(open/closed) | approved_by | date |
|---|---|---|---|---|---|
| 选择器形状 | 可选 `warehouse_ids` 过滤，与现有 `sku_ids` 取交集；只给仓库则在该仓范围内选择；都不给保持现状 | human | closed | human | 2026-12-20 |
| 所选范围含 `DONE` | 整次请求 `CONFLICT`，零重置；不可跳过 DONE | human | closed | human | 2026-12-20 |
| 选择无匹配/未知 | `NOT_FOUND`，零重置；不可静默忽略 selector | human | closed | human | 2026-12-20 |

## 决策

1. **New scoped RPC，不改旧请求。** 新增 additive `ReplayInventoryOperationScoped(ReplayInventoryOperationScopedRequest) returns (ReplayInventoryOperationScopedResponse)`，请求字段 `operation_id=1`、`sku_ids=2`、`warehouse_ids=3`；响应是 operation 摘要：`operation_id`, `status`, `total_items`, `succeeded_items`, `failed_items`, `skipped_items`, `retryable_items`。旧 `ReplayInventoryOperation` / `ReplayInventoryOperationRequest` 的字段、`Empty` 响应和行为完全不变。
2. **Admin/CLI 的独立 scoped 入口。** 旧 Admin 路由 `/inventory/operations/:operationId/replay` 与新路由 `/replay-scoped` 分开：旧路由保持旧 `sku_ids`/旧 RPC/旧响应；新路由严格 JSON（未知/拼错字段 → `INVALID_ARGUMENT`、零 downstream 调用）并调用 scoped RPC 返回摘要。新 BFF 的旧 replay 路由也拒绝未知字段，避免 `warehouse_ids` 被旧解析器忽略。旧 Admin BFF 没有新路由 → 404，不能用旧路由承载新选择。CLI 新增 `-warehouses` 并使用新的 scoped service 方法；旧 `-skus` / 无选项行为不变。CLI 记录 summary。
3. **选择规则与错误优先级。** scoped 输入先校验/去重：trim `operation_id`、所有相关 ID 必须为正，否则 `INVALID_ARGUMENT`；旧 RPC 的输入校验与逐 SKU 错误顺序不变（先检查该 SKU 存在、DONE、状态，再进入下一个 SKU；例如 `[1,999]` 且 SKU1/W2 DONE 仍为 `CONFLICT`）。scoped 接口在操作不存在 → `NOT_FOUND`；任一提供的 SKU/仓库过滤项未参与任何匹配（包括整体为空）→ `NOT_FOUND`；匹配集合包含任一 `DONE` → `CONFLICT`；匹配成功后只把匹配的 `FAILED_PERMANENT`/`MISSING` 重置为 `PENDING`（扣对应 counters、attempts=0、清 last_error）。被选的 `PENDING` 项仍为 pending；既有 `runOperationLocal` 仍运行 operation 中所有 pending item，选择不改变既有 operation 协议。scoped 的 `[1,999]` 场景按 unmatched 优先为 `NOT_FOUND`，与 legacy 入口的 `CONFLICT` 是刻意区分的。
4. **事务/并发。** selection 和 reset 必须在同一个既有 `withLocalTxRetry` 事务和 `loadOperationTx(..., true)` 的 `FOR UPDATE` 锁下完成；不引入新的锁、重试、状态或迁移。拒绝路径必须不修改 operation/items/counters/stock/ledger/outbox。竞争请求在拿到锁后重新读取，若新状态使选择包含 DONE 则 `CONFLICT`；不得第二次执行库存动作。
5. **Fail-closed 混合版本。** 不向旧请求加字段，因为旧服务端会忽略未知 proto 字段，从而把新选择当成旧的 SKU 全仓范围，可能扩大重放。新增 scoped RPC 使尚未升级的 Inventory 服务端返回 `UNIMPLEMENTED`；旧 Admin BFF 不注册 scoped 路由，新请求得到 404。Admin/CLI 不得在得到 `UNIMPLEMENTED` 时悄悄回退到旧 RPC；Admin new route 严格解析 JSON。部署顺序：Inventory 支持 scoped RPC 后，Admin BFF/操作者才使用 `warehouse_ids`。旧的 Admin/CLI 调用继续走旧 RPC。
6. **Scoped outcome，不把接受等同成功。** scoped 成功响应必须返回 operation 摘要：`summary.Retryable>0` → `UNAVAILABLE`；`summary.Failed>0` → `FAILED_PRECONDITION`；否则 OK + 摘要。只有 operation 实际 `SUCCEEDED` 时才可标 `SUCCEEDED`；只剩 skipped（如取消缺预留再次 `MISSING`）时返回 OK + `status=PARTIAL` + skipped 数，不得假报成功。旧 RPC 的 `Empty`/nil 行为不变。
7. **无 schema/状态机变更。** 不新增表、列、迁移、事件类型、状态或后台 scanner；唯一 writer 仍是 Inventory。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| `inventory_operation_items.status` / attempts / counters | Inventory | 选中 `FAILED_PERMANENT`/`MISSING` → `PENDING`；随后已有协议 → `DONE`/`FAILED_PERMANENT`/`MISSING` | `DONE` 永不重置 |
| `inventory_operations.status` | Inventory | 逐既有协议 `PENDING`/`IN_PROGRESS` → `SUCCEEDED`/`PARTIAL` | 不变 |
| `inventory_stocks` / ledger / outbox | Inventory | 只经既有 per-item 协议 | 不变 |

无新状态；`DONE` 是终态且选择命中即 `CONFLICT`。非法状态/不存在 item 不进入 mutation。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 重置事务提交后、执行前崩溃 | 已 reset 的 item 为 `PENDING`；重投/再次显式重放按既有协议继续 | Inventory + operator | 既有 operation/status 与 item 状态 | 后续 integration test / 既有恢复测试 |
| 执行 commit 后、RPC 应答前崩溃 | 库存动作已生效；再次请求同选择看到 DONE → CONFLICT，不重复扣 | operator | ledger 唯一、`FOR UPDATE` | 待 CODE-REVIEW 核验 |
| 重复/延迟请求 | 第一成功后再次 replay 因选中 DONE → CONFLICT；部分成功按既有状态 skip | operator | 既有 item 状态、事务锁 | 待 integration test |
| confirm/cancel 并发 | 事务串行化；拿到锁后的选择读到终态，DONE 冲突或按 pending 继续 | Inventory | `FOR UPDATE` / 既有 CAS | 待并发/race test |
| 外部重放缺失 | 无后台扫描器，无自动恢复；仅显式调用 | operator | N/A（显式操作） | 既有测试 |

## 备选与否决

- **在旧 `ReplayInventoryOperationRequest` 上加 `warehouse_ids`**：请求形状最简单，但旧 Inventory 服务端忽略未知字段，会把选择扩大为旧 SKU 全仓重放；否决。
- **显式 `(sku_id, warehouse_id)` pair 列表**：更精确但接口更大、不能直接表达“这个仓所有 SKU”；Clarify 选择 `warehouse_ids` 过滤，否决。
- **范围含 DONE 时跳过 DONE 继续其他项**：降低操作便利但改变既有安全语义；Clarify 选择整单 CONFLICT，否决。
- **未匹配过滤值当作无害过滤忽略**：可能因为 typo 误用更宽/不同范围；Clarify 选择 `NOT_FOUND`，否决。
- **只靠部署顺序在旧 RPC 上使用新字段**：无法在混合版本期间给 old server fail-closed 保证；新增 scoped RPC，否决。

## 假设与不确定性

- 由现有 Inventory operation 读锁与 `withLocalTxRetry` 保证并发；未新增分布式锁。
- 选择在单 operation item 集合内扫描；不需要性能目标/新索引。
- 旧客户端和旧 Admin BFF 继续使用旧请求，不做行为变更；旧 Admin BFF 没有 scoped 路由，因此必须靠新路径（404）作为兼容边界，不能用旧路径传新选择。
- 旧 Admin BFF 的运行时行为无法在当前代码中真实回放；只做源码/路由结构审查，不声称做过 old binary 测试。
- 无生产混合版本 rollout 的执行操演；由 scoped RPC 的 `UNIMPLEMENTED` 语义和部署顺序约束保证。

## 兼容/回滚

新增 RPC 是 additive；旧 `ReplayInventoryOperation` 请求/响应/语义不变。旧 Inventory 服务端对新 RPC 返回 `UNIMPLEMENTED`；旧 Admin BFF 无 scoped 路由 → 404；新 Admin/CLI 不得静默回退。回滚：停用 scoped 路由/`-warehouses` 并退回旧 RPC/旧 CLI；库存状态/ledger 不回滚，不做补偿式反向库存操作。操作者仍可用旧的 SKU 全仓筛选。

## 验证

- SPEC-0031 `INV-AC-20..23` → 真实 MySQL integration / Admin handler / in-process gRPC seam / CLI tests；无新增 schema。
- 先红 seam：同 SKU W1 `MISSING`/`FAILED_PERMANENT`、W2 `DONE`，选 W1 需成功（在阻塞条件解除时）且 W2 无额外 ledger/outbox；仍 missing 时 summary 为 PARTIAL/skipped 而非 SUCCEEDED；错误选择（含 DONE / unknown）断言错误分类、优先级、状态与 0 副作用；UNIMPLEMENTED 不调用 old RPC。
- 并发/race、同一 head 两次真实 seam、proto guard、`governance_check`。
- 不证明生产部署/权限模型/无后台恢复的能力；这些是本变更的非目标。

## 后果

操作者可精确恢复同 SKU 多仓的未完成项，不再被已完成兄弟仓阻塞；Admin/CLI 多一层 scoped RPC 与输入字段。无生产迁移；回滚时停用 scoped 路由/`-warehouses` 并回到旧路径。取代 `SPEC-0028 INV-AC-08` 的残余口径，待 Release 时迁移 canonical 并记录 AC supersession history（旧 AC `historical`）。

## Release record

| 项 | 值 |
|---|---|
| release_id | `INV-REPLAY-WAREHOUSE-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | warehouse-scoped Inventory operation Replay：`ReplayInventoryOperationScoped` + summary response、Admin `/replay-scoped` strict JSON、CLI `-warehouses`；旧 RPC/Admin/CLI 保持 |
| AC | `INV-AC-20..23` 已验证（inventory-replay-code-01，2026-12-20）；independent code-review PASS after C1 fix；checklist 30/30 |
| known_limitation | 未实际触发 GitHub Actions；旧 Admin BFF/旧 Inventory 二进制未运行；无生产滚动/权限演练；human_spot_check=not_run；无新性能目标 |
| rollback | 停用 `/replay-scoped` 与 CLI `-warehouses`，回到旧 `/replay`、旧 RPC/CLI；无 schema；库存状态/ledger 不反向补偿 |
