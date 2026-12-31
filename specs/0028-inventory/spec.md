---
id: SPEC-0028
title: inventory — as-is canonical module contract
status: approved
version: 0.3.0
updated_at: 2026-12-30
owner: lead
approved_by: human
approved_at: 2026-12-20
release: SECKILL-ORDER-RECOVERY-01-R1
domain: inventory
change_id: INVENTORY-CANONICAL-01
base: fb5ff55
backfill: true
adr: ["0005", "0007", "0042", "0046", "0048", "0049", "0052"]
partial_merged_from: SPEC-0024
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-20
---

# SPEC-0028 — inventory（as-is canonical，approved / backfill）

> **approved 2026-12-20（human）**：本文件按 `docs/guides/spec-backfill.md` 从 HEAD `fb5ff55` 的代码/迁移/测试/ADR 回填；2026-12-20 的 `INVENTORY-CANONICAL-FIX-01` 已修复 G2/G3/G4（代码+测试）并由 [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md)（**ACCEPTED 2026-12-20**）修正 G5 的 ADR-0005 条款。`specs/README.md` 已于 2026-12-20 登记为 inventory canonical；`INV-AC-13` 与 `INV-AC-08` 已由 §4.1 的当前 AC 替代（映射见 §4.1），`INV-AC-20..23` 已合入。
>
> 来源：`internal/services/inventory/**`（含测试）、`migrations/inventory/**`、`cmd/inventory/main.go`、`api/proto/mall/v1/mall.proto` §InventoryService、SPEC-0001/0002/0018/0024、ADR-0005/0007/0042。研究记录/未决见同目录 [research.md](research.md)。

> **2026-12-20 delta merge（ADR-0046）**：已将 [SPEC-0024](../0024-inv44-multi-group-release/spec.md)（Release `INV-44-MULTI-01-R1`，ADR-0042）的 Inventory 侧 group-scope 行为与 `INV44-AC-3/4/6` 合入 §3.4/§4；Order 侧见 [SPEC-0018 §13](../0018-order-lifecycle/spec.md)。原 `INV-AC-13` 与合入后的 group-scope AC 重叠，`superseded_by` 见 §4.1。G7 已 closed，其他 gaps 仍保留。2026-12-20 human 已批准该 SPEC-0024 partial merge。

> **2026-12-20 delta merge（SPEC-0031 / ADR-0049，Release `INV-REPLAY-WAREHOUSE-01-R1`）**：已将 warehouse-scoped Replay 行为/AC 合入：`INV-AC-08` 已由 `INV-AC-20..23` 替代（映射见 §4.1），§3.2、§5 RPC 列表、§7 兼容/回滚、§8 G4 与 §10 历史记录指针、§12/§13 已更新。旧 SKU-only/无 warehouse 选择器的 Replay 文本只保留为旧入口行为与历史说明；当前能力以本节下列内容和 §3.2 新条目为准。

> **2026-12-30 v0.3.0 delta merge（Release `SECKILL-ORDER-RECOVERY-01-R1`，SPEC-0033 / ADR-0052）**：`ReleaseSeckillHold` 改为在 stock-row lock 下读取 `(activity_id, ref_no)` 全部 mapping：恰好一条 `RELEASED` 成功、零 mapping 按 ledger 释放、active/unknown/duplicate mapping（即使全 RELEASED）Conflict 且 0 库存/ledger/mapping 变化；先判 mapping 再查 ledger，不依赖可能被历史重复跳过的 `uk_seckill_order_ref`。`ReleaseSeckillReservation` 的实际调用方增加 Seckill expiry 的 no-order cleanup；`CreateSeckillReservation` 仍只由 Order 调用。Release-target 审计由 human 于 2026-12-30 明确跳过；`INV-AC-11` 仅变更部分有直接测试，其余旧 RPC 仍无直接测试，证据见 §3.3/§14。

## 1. 目标 / 非目标

**目标**：钉住 inventory 当前必须为真的库存计数器、预留状态机、整单操作、秒杀子库存、退款释放、回库/管理、分配预览与就绪检查，作为后续 change 的 canonical 基线。

**非目标**：
- 不重定义 order 生命周期/取消（SPEC-0018）、支付结算与退款准入（SPEC-0002）、退款执行（SPEC-0016）、售后流程（SPEC-0023）、拆量价格/报价（SPEC-0017/ADR-0027）；不复制其 AC。
- 不定义 catalog 读模型内部实现（只消费 `inventory.stock.changed.v1`）；不定义 gateway/admin BFF 鉴权。
- 不改 proto、表、开关或 DTM 参数；本节已含 2026-12-20 从 SPEC-0024 合入的 group-scope 行为；不定义 Order producer 的组/仓库校验实现，不复述其 AC。

## 2. 边界、owner、上下游

**owner：lead**（本回填 change 指定的 module owner；非从旧代码推导）。服务 `inventory`，库 `mall_inventory`，gRPC `:9003`，health/metrics `:9103`，outbox relay 1s，过期扫描 1m，ledger archive 1h。

| 方向 | 对端 | 交互 |
|---|---|---|
| 上游 | Order | `Reserve/Confirm/Release`、TCC `TccTryConfirm/TccConfirm/TccCancelConfirm/TccQueryConfirm`、`CheckOrderReady`；DTM reserve/release branch；`shop.order.cancelled.v1`、`shop.inventory.compensation.requested.v1`、`shop.inventory.confirm.requested.v1` |
| 上游 | Seckill / Order | Seckill 经 RPC 分配/释放子库存桶、`HoldSeckillStock`/`ReleaseSeckillHold`；`CreateSeckillReservation` 实际调用方是 Order；`ReleaseSeckillReservation` 由 Order 的失败路径和 Seckill expiry 的 no-order cleanup 调用（业务代码都不跨库写 inventory 表） |
| 上游 | AfterSales / Admin | `Restock`（跨仓需 `VerifyRestockAuthorization`）、`AdminAdjustStock`/`ListStocks`/`ListLowStock` |
| 下游 | Order / Catalog | `shop.inventory.confirmed.v1`、`released.v1`、`stock.changed.v1` 投影；`CheckOrderReady` 只读 gate；`shop.inventory.refund_release_completed.v1` ack |
| 共享 | platform | `outbox.Relay`、consumer 框架（重试/DLQ）、DTM barrier、`apperr` 错误码；`outbox_events` 由各业务 tx 写入、平台 relay 发布 |

**边界**：inventory 只拥有“真实库存”事实（SPEC-0001 S13；SPEC-0002 S4）。Order/AfterSales 不写库存表；Fulfillment 不释放库存。库存行由迁移 seed + `AdminAdjustStock`（正 delta 可建行）或外部 ops SQL 提供；`GetStock` 对不存在的行返回 `NOT_FOUND`，不发明 0 行。inventory 不管理也不校验 `warehouses`（无运行期查询/外键）；`warehouse_id <= 0` 归一为 1（`Main Warehouse`）。

### 2.1 状态所有权（唯一 writer）

| 状态 / 表与字段 | 唯一 writer | 说明 |
|---|---|---|
| `inventory_stocks.on_hand / reserved / version` | inventory | Reserve/Confirm/Release/TCC 分支、秒杀分配/归还、Restock、AdminAdjust 在同一 tx 内改；catalog 只读投影，不写 |
| `stock_reservations`（`status`, `expires_at` 等） | inventory | 普通生命周期 `HELD/CONFIRMED/RELEASED`；restock 另写 `RESTOCKED/DAMAGED` 占位行；Order 不写 |
| `inventory_ledger` / `inventory_ledger_archive` | inventory | entry `RESERVE/CONFIRM/RELEASE/RESTOCK/DAMAGED/ADJUST`；archive worker 唯一搬移者 |
| `inventory_operations` / `inventory_operation_items` | inventory | 整单 scope、进度 counters、attempts/last_error；Order/Payment 不写 |
| `seckill_stocks` / `seckill_stock_ledger` / `seckill_order_stock` | inventory | 秒杀服务只调 inventory RPC；生产代码无跨库直写（测试 fixture 除外） |
| `outbox_events`（inventory 的事件）/ `outbox_dead_letters` | inventory 业务 tx 写事件；平台 relay 发布/归档 | `event_id` 唯一；平台 relay 负责重试、dead-letter、7 天 prune |
| `warehouses` | migrations / ops | inventory 不管理也不校验（无运行期查询/外键）；默认归一 W1；无仓库管理 RPC |
| `dtm_barrier` | DTM | 0004 删除本地旧表；不属于 inventory |
| `order_refund_admissions` / `order_fulfillment_groups` | Order | inventory 不写也不跨库读；只消费 release 请求，不能独立校验 group→warehouse |
| `after_sale_*` / 跨仓回库授权 | AfterSales | inventory 只调 `VerifyRestockAuthorization`，不写售后表 |
| catalog 库存投影 | Catalog | inventory 只发 `shop.inventory.stock.changed.v1`；Projection 存储归 catalog（SPEC-0005） |

## 3. 当前必须为真的行为

### 3.1 库存计数器与单个预留

- `inventory_stocks` 每 `(sku_id, warehouse_id)` 一行；`available = on_hand - reserved`，`0 <= reserved <= on_hand` 由条件更新和表 CHECK 共同保证；每次库存变动 `version` 自增。`GetStock`/`ListStocks` 返回 `version` 与 `available`；不存在的行 `NOT_FOUND`，`BatchGetStock` 1–200 个正 SKU、去重、省略不存在行。
- **Reserve**：`order_no` 去空白、1–64 字符，`sku_id>0`，`quantity>0`，`ttl_seconds` 0 表示默认 900s，上限 86400；`warehouse_id` 归一（<=0 → 1）。幂等键是唯一 `(order_no, sku_id, warehouse_id)`（0016；不是旧文档的 `(order_no, sku_id)`）。已有 `HELD`/`CONFIRMED` 直接返回原 `reservation_no`/`expires_at`（不比较新请求的 quantity/ttl）；已 `RELEASED` 返回 `CONFLICT`，不复活。首次：条件 `UPDATE ... SET reserved = reserved + q, version = version+1 WHERE ... AND on_hand-reserved >= q`；0 行时行存在返回 `FAILED_PRECONDITION`（不足），行不存在返回 `NOT_FOUND`。同 tx 插入 `HELD` 预留（`expires_at=now+ttl`）、`RESERVE` ledger、`shop.inventory.reserved.v1` 和 `stock.changed.v1`；并发的同键唯一索引冲突会回滚并读回赢家，不重复扣减。最后一个单位的并发只有一个 `Reserve` 成功。
- **Confirm**：按 `(order_no, sku_id, warehouse_id)` `FOR UPDATE` 找预留；非零请求 quantity 必须等于预留 quantity；`CONFIRMED` 幂等 no-op；`RELEASED` → `CONFLICT`；`HELD` 时条件扣 `on_hand -= q, reserved -= q, version+1`（`on_hand>=q AND reserved>=q`，0 行 → `FAILED_PRECONDITION`），CAS 状态 `HELD→CONFIRMED`，写 `CONFIRM` ledger、`shop.inventory.confirmed.v1`、`stock.changed.v1`；同时更新秒杀 mapping（见 §3.3）。
- **Release**：同样 `FOR UPDATE` + quantity 校验；`RELEASED` 幂等 no-op；`CONFIRMED` → `CONFLICT`（“use the restock flow”，不能把已消耗的库存还原为可售）；`HELD` 时条件 `reserved -= q, version+1`（`reserved>=q`），CAS `HELD→RELEASED`，写 `RELEASE` ledger、`shop.inventory.released.v1`、`stock.changed.v1`。未知预留 `NOT_FOUND`。秒杀预留走 §3.3 分支，不能再扣一次普通 `inventory_stocks.reserved`。
- 状态只有 `HELD / CONFIRMED / RELEASED`（普通生命周期）；restock 另写 `RESTOCKED`/`DAMAGED` 占位行（`order_no = "RET:"+restockNo[:56]`），不参与该状态机。
- **过期**：`RunExpiry` 每分钟 tick（`main` 传入 1m），每 tick 调 `expireOnce`：查询 `status='HELD' AND expires_at <= NOW(3) ORDER BY expires_at LIMIT 100`，选 `order_no, sku_id, warehouse_id, quantity`，逐条以原 `warehouse_id`（与 quantity）调用 `Release`。`Release` 只命中该 `(order_no, sku_id, warehouse_id)` 的 HELD 行；同订单同 SKU 其他仓的未到期 `HELD` 不受影响，W2 的过期 `HELD` 不再漏放。每条失败只 `logger.Warn`，不中断本轮。`INVENTORY-CANONICAL-FIX-01` 已修复原不带 warehouse 的缺陷（§8 G2；`TestExpiryReleasesExpiredWarehouseNotSiblingW1`、`TestExpiryReleasesExpiredWarehouseWithNoW1Row`）。

### 3.2 整单操作、TCC 与 DTM

- **scope 与 operation 标识**：`applyInventoryOperation(type, order_no, items)`，`type∈{CONFIRM, CANCEL}`。输入按 `(sku, warehouse)` 合并重复项（数量相加）、按 `(sku, warehouse)` 升序；每项 `sku>0, quantity>0`，`warehouse<=0 → 1`；`scope_hash = sha256("sku:warehouse:qty,...")`，`operation_id = "inv:v2:"+lower(type)+":"+order_no+":"+scope_hash[:32]`（0015/0016）。Order/type/scope 不同即不同 operation；同 scope 的重复调用复用进度；若唯一键命中别人 id 或 type/order/scope/total/item 集合不一致 → `CONFLICT`，不写库存。
- **表与状态**：`inventory_operations`（`PENDING → IN_PROGRESS → SUCCEEDED|PARTIAL`，`SUCCEEDED/PARTIAL` 为终态）与 `inventory_operation_items`（`PENDING / DONE / FAILED_PERMANENT / MISSING`），唯一约束 `(order_no, operation_type, scope_hash)` 与 PK `(operation_id, sku_id, warehouse_id)`。计数器 `succeeded_items/failed_items/skipped_items` 是 items 的镜像。
- **本地（非 DTM）协议**：先 ensure operation/items；对每个初始 `PENDING` item 各开一个 tx，`SELECT ... FOR UPDATE` operation/items，业务写入在 `SAVEPOINT inventory_operation_item` 内。成功 `DONE`（attempts+1、counters+1）；取消时缺少预留 → `MISSING`/`skipped_items+1`，**不阻断其余 item**；确认时缺少预留、预留已 `RELEASED`、参数/冲突/不存在等为 `FAILED_PERMANENT`（`failed_items+1`）；`FAILED_PRECONDITION` 与 CAS 竞争 → transient，attempts+1 保持 `PENDING`。transient/permanent 业务写入 `ROLLBACK TO SAVEPOINT` 后再落进度。每个 item 最多尝试 8 次（第 8 次失败记 `FAILED_PERMANENT`，原因 `retry budget exhausted: ...`）；`last_error` 截断到 512 字符。每次失败写 `shop.inventory.operation.item_failed.v1`（MISSING/FAILED_PERMANENT）；全部 item 终态时同 tx 落入 `SUCCEEDED`（全 DONE）或 `PARTIAL`（有失败/跳过）并写 `shop.inventory.operation.completed.v1` 或 `.failed.v1`（每次终态转换写一次；Replay 重置后再次终态会重新发事件）。本地调用在还有 `PENDING` 时返回 `UNAVAILABLE`（调用方 NAK）；终态 `PARTIAL` 可 ACK。
- **DTM 分支**：`dtm.InBranch(ctx)` 时，全部 item 在一个 `dtm.Branch` tx 内执行，不给 item 开本地 savepoint/嵌套 tx；任一 item 失败回滚整个分支，由 DTM 重试；已经由 consumer 提交的 item 跳过。branch 返回后**总是**从 MySQL 读回 operation summary（barrier 重放会跳过回调）；读回的 summary 还有 `Retryable>0` → `INTERNAL`，不能把旧的 `PARTIAL` 报成成功。`TccConfirm`/`TccCancelConfirm`：仍有 pending → `UNAVAILABLE`，`failed>0` → 失败错误（confirm 为 `FAILED_PRECONDITION`），其余成功。
- **TCC 读路径**：`TccTryConfirm` 只读校验所有 item 的预留存在且为 `HELD` 或 `CONFIRMED`，否则失败；`TccQueryConfirm` 同样只读返回 `Prepared`；不修改库存。`CheckOrderReady` 只读：按 `order_no` 取全部预留；**空 lines 时**返回 `Ready=(至少一条且全 CONFIRMED)`，不产生 `MISSING` 行，也不返回 `FAILED_PRECONDITION`；**有 lines 时**逐行按 `(sku, warehouse)` 找状态，缺失记 `MISSING`，非 `CONFIRMED` → `ready=false` 且返回 `FAILED_PRECONDITION`（details `ready=false`）；`reservation_version` = 该订单预留 `max(id)`；不做任何写入，不按 quantity 判定。
- **Replay**：仅显式 `ReplayInventoryOperation(operation_id, sku_ids)` / `inventory op-replay -operation <id> [-skus ...]`；无后台扫描器。锁定 operation 后，`sku_ids` 去重；未给 `sku_ids` 时选所有含非 DONE item 的 SKU（去重）。每个选定 SKU 选择该 SKU 在 operation 中的**全部** `(sku,warehouse)` item（`itemsForSKU`，不是 `item(sku,0)`）：若其中**任一** item 为 `DONE` → 整个请求 `CONFLICT`、不重置任何 item（防止同 SKU 其他仓重复扣/重复发）；否则把该 SKU 所有非 DONE 的 `FAILED_PERMANENT`/`MISSING` item 计数扣回、状态重置为 `PENDING`、attempts=0，全部选定 SKU 重置完后 operation 置 `IN_PROGRESS`，再走本地 per-item 协议；未知 SKU → `NOT_FOUND`，未知 item 状态 → `CONFLICT`。`INVENTORY-CANONICAL-FIX-01` 已修复原「只按 SKU 选第一项」缺陷（§8 G4）。**2026-12-20 G4 closure**：该残余限制已由 SPEC-0031 / ADR-0049 / Release `INV-REPLAY-WAREHOUSE-01-R1` 关闭；旧入口行为保持不变，新增 warehouse-scoped 入口见下条。
- **Warehouse-scoped Replay（2026-12-20，SPEC-0031 / ADR-0049，Release `INV-REPLAY-WAREHOUSE-01-R1`）**：新增 additive `ReplayInventoryOperationScoped(operation_id, sku_ids, warehouse_ids)`，返回 `ReplayInventoryOperationScopedResponse` 的 operation 摘要（operation_id、status、total/succeeded/failed/skipped/retryable 计数）；可选 `warehouse_ids` 与 `sku_ids` 取交集，只给仓库时按该仓范围选择，都不给时沿用旧选择的候选集（scoped 优先级：输入校验→operation 不存在→selector 未匹配→DONE 冲突；旧 RPC/CLI 保持逐 SKU 顺序）；匹配范围含任一 `DONE` → 整请求 `CONFLICT` 零重置；未匹配 → `NOT_FOUND`；只重置选中的 `FAILED_PERMANENT`/`MISSING`，随后走既有 operation 协议；仅 operation 真正 `SUCCEEDED` 才返回 `SUCCEEDED`，仅 skipped 的 `PARTIAL` 和 retryable/failed 的结果按 SPEC-0031 的摘要/错误映射（`UNAVAILABLE`/`FAILED_PRECONDITION`）。新增 Admin `/replay-scoped`（strict JSON）与 CLI `-warehouses`；旧 Admin `/replay`、旧 RPC/CLI 的接口/响应与默认行为保持；无 schema/状态/事件/后台 scanner 变更。部署与回滚见 §7。

### 3.3 秒杀子库存（seckill substock）

- 所有权：`seckill_stocks`、`seckill_stock_ledger`、`seckill_order_stock` 只由 inventory 写（Seckill 服务只调 RPC）。桶以 `activity_id` 为主键，状态 `ALLOCATED/RELEASED`；`warehouse_id` 由分配时的仓库决定；库存“分配”从 `inventory_stocks.reserved` 条件加 `quantity`（`on_hand-reserved>=q`）并写 `seckill_stocks(total=available=q)`、seckill ledger `ALLOCATE`、inventory ledger `RESERVE`、`stock.changed.v1`。同一 `activity_id` 重放且 sku/warehouse/total 相同 → 返回既有桶；参数不同 → `CONFLICT`；并发唯一键冲突读回赢家。`ReleaseSeckillStock` 只把 `available` 部分还回普通 `inventory_stocks.reserved`（`held/sold` 不动），幂等（`RELEASED` 直接返回），写 seckill ledger `RELEASE`、inventory ledger `RELEASE`、`stock.changed.v1`。
- `HoldSeckillStock(activity, quantity, ref_no)`：以 seckill ledger `(activity_id, HOLD, ref_no)` 幂等；bucket 必须 `ALLOCATED` 且 `available>=q`；`available-=q, held+=q`，写 `HOLD` ledger。`ReleaseSeckillHold` 在 stock-row lock 下读取 `(activity_id, ref_no)` 全部 mapping，先判 mapping 再查 `(activity_id, RELEASE_HOLD, ref_no)` ledger：零 mapping 才按 ledger 幂等释放 hold（open bucket 回 `available`；`RELEASED` 桶把 `held` 还普通 reserved 并写 inventory ledger/`stock.changed`）；恰好一条 `RELEASED` mapping 成功 no-op；任一 `HELD`/`CONFIRMED`/未知状态或多于一条 mapping（即使全 `RELEASED`）返回 Conflict（gRPC `AlreadyExists`），0 库存/ledger/mapping 变化。不得使用 `LIMIT 1`，也不得依赖可能因历史重复被条件迁移跳过的 `uk_seckill_order_ref`。
- `CreateSeckillReservation(activity, order_no, sku, qty, ref_no)`：要求 hold ledger 存在、bucket `held>=qty`；插入 `stock_reservations`（`HELD`，warehouse 取桶的 warehouse）和 `seckill_order_stock`（`HELD`）；**不再增加** `inventory_stocks.reserved`、不写 RESERVE ledger/事件（它把资格 hold 转成订单预留；普通 Confirm 才扣库存）。既有同订单/SKU 预留直接返回；mapping 已 HELD 视作已转换。`ReleaseSeckillReservation` 只接受 `HELD` 秒杀预留，转 `RELEASED` 并把 held 还回桶/普通库存（由 mapping 决定）。
- **Confirm/Cancel 与秒杀**：普通 Confirm 找到 `seckill_order_stock`（按 order+sku）时调用 `confirmSeckillMapping`：mapping 已 CONFIRMED no-op；否则要求 HELD、bucket `held>=q`，`held-=q, sold+=q`、mapping `CONFIRMED`、seckill ledger `SELL`（ref=order_no）。普通 `Confirm` 仍照常扣 `inventory_stocks.on_hand/reserved` 并写 `CONFIRM` ledger / `shop.inventory.confirmed.v1`。Cancel/`cancelReservationTx` 对秒杀 mapping：HELD → `releaseSeckillMapping`（held 回 available）；CONFIRMED → `cancelSeckillConfirmed`（open bucket：`sold-=q, available+=q`；RELEASED bucket：`inventory_stocks.on_hand+=q` 并写 `RESTOCK` ledger/`stock.changed`）；随后 CAS 预留到 `RELEASED`。mapping 已 `RELEASED` no-op；已 `CONFIRMED` 的 `releaseSeckillMapping` 返回 `CONFLICT`；`ReleaseSeckillHold` 对已转换 mapping no-op。已关闭桶的 held 释放会归还普通 `inventory_stocks.reserved` 并写 `RELEASE` ledger、`released` 事件、`stock.changed`（closed-bucket 路径 `normalWritten` 防重复记账）。**AS-IS 未验证**：`AllocateSeckillStock/ReleaseSeckillStock/HoldSeckillStock/ReleaseSeckillHold/CreateSeckillReservation/ReleaseSeckillReservation` 无直接测试；只有 cancel/release 分支的集成测试。本模块假设单仓（默认 W1）秒杀。

### 3.4 退款释放请求（INV-44，SPEC-0024 / ADR-0042；2026-12-20 delta merge）

- 消费 `shop.inventory.refund_release_requested.v1`（durable `inventory-refund-release`，MaxDeliver 20 / AckWait 30s / HandlerTimeout 30s）。**legacy_24h 例外**：`handleRefundReleaseEvent` 在通用校验前把 legacy_24h 直接路由到 ack 路径，因此不受下列 `group_count`/`covered_group_nos` 校验约束（其 schema 只要求 `group_count>0`）。其余事件两种 scope 要求 `group_count==1`：`order_reservation_full` 的 `covered_group_nos` 非空时必须恰为 `[group_no]`；`group_reservation_full` 必须恰为 `[group_no]`（缺失/长度≠1/不匹配→permanent/DLQ，不释放）。`order_reservation_full` 是旧单组/多仓语义：quantity 只作 audit input；item 逐项执行，`HELD` 用 `Release`、`CONFIRMED` 用 `TccCancelConfirm`（权威 quantity 来自预留）、`RELEASED` 与缺预留行 no-op（旧缺失 metric gap 保留）；未知状态/非法 payload = permanent；第一项 retryable 失败返回错误不 ACK，已释放项保持释放，重投跳过。`legacy_24h` 来源：所有 item + `inventory.refund_release_completed.v1` ack 在**一个** tx 内；部分失败全部回滚；permanent 失败写 best-effort `FAILED` ack 后再 DLQ。
- `group_reservation_full`（多组 PRE 组级，2026-12-20 自 SPEC-0024 合入）：只释放触发组 `group_no` 的预留，同订单其他组预留/状态不变，之后可独立释放。`group_count` 必须为 1（请求覆盖组数，不是订单总组数）；`covered_group_nos` 必须恰为 `[group_no]`；items 非空、全部同 warehouse、无重复 `(sku,warehouse)`；空 items/多 warehouse/重复 sku/`covered_group_nos` 不为 `[group_no]`/`group_count != 1` → validator/permanent→DLQ。**先只读校验全部 item** 再执行（后项缺失/数量不符不能留下前项已释放）：缺预留行或 `reservation.quantity != item.quantity` → permanent→DLQ（不调用 Release/Confirm）；`RELEASED` no-op；`HELD` 用 `Release`、`CONFIRMED` 用 `TccCancelConfirm`（使用 reservation 权威 quantity）；未知 scope/schema/永久数据不一致 → permanent→DLQ，不猜测。不同组并发释放各一次、无跨组影响；同 refund 重放不重复释放。Inventory 不能跨库验证 order 的 group→warehouse，Producer 负责；Inventory 只校验事件自洽。
- 幂等权威是 Order 的 `order_refund_admissions`（refund_id PK + 锁 + terminal replay），不是可 prune 的 outbox；group scope 每个 refund admission 至多一条。`release_id=rr:<refund_id>` 是 correlation；同组不同 refund_id 再发时 Inventory 的 `RELEASED` 状态是 no-op。`group_reservation_full` 不走 order-level guard；单组 `order_reservation_full` 保留旧订单级 guard。

### 3.5 回库、管理、低库存、ledger 归档

- **Restock**：`restockNo` 取 `restock_no`，空则 `order_no`；需 `sku_id>0, quantity>0`、`condition∈{SELLABLE(默认), DAMAGED}`；`order_no` 回库键 `RET:`+`truncate(restockNo,56)`。若该 `(returnOrder, sku)` 已有 `stock_reservations` 行则视为重复：直接返回目标仓当前 stock（幂等，不再改库存；行状态为 `RESTOCKED`/`DAMAGED`）。首次：`SELLABLE` 条件 `on_hand += q, version+1`（行不存在 → `NOT_FOUND`）并写 `RESTOCK` ledger、`stock.changed.v1`；`DAMAGED` 不改 `on_hand`，只插 `DAMAGED` 占位行 + `DAMAGED` ledger，**不写 stock.changed**；两者都不产生 `shop.inventory.*` 预留事件。跨仓（target != origin；origin 缺省=target）必须 `restock_auth_no` 非空且注入 AfterSales 客户端，`VerifyRestockAuthorization(restock_auth_no, after_sale_no=restockNo, sku, from=origin, to=target, quantity)` 在 1s 超时内返回 valid，否则 `FAILED_PRECONDITION`（fail-closed）；无授权/无客户端都拒绝。`Restock` 的 `restockNo` 未限制长度，但回库键截断 56 字符。
- **AdminAdjustStock**：需 `sku_id>0, delta!=0, reason!=""`。正 delta：`INSERT ... ON DUPLICATE KEY UPDATE on_hand=on_hand+delta, version+1`，可为新 SKU 建行（reserved=0）；负 delta：条件 `on_hand+delta >= reserved`，失败 `FAILED_PRECONDITION`（含行不存在）。写 `ADJUST` ledger（reservation_no=新 id，order_no=`ADMIN`，quantity=delta）、`shop.inventory.stock.changed.v1` 和 `shop.inventory.adjusted.v1`（aggregate `sku:wh`，payload delta/reason/on_hand/reserved/adjusted_at）；同 tx。`ListStocks`：page 默认 1，page_size <=0 或 >200 用 50，按 `sku,warehouse` 排序、可过滤 sku/wh、返回 total；`ListLowStock`：`threshold>=0`，limit 默认 10、上限 50，`on_hand-reserved <= threshold`，按 available 升序、sku 升序，返回 total；均无测试。
- **ledger 归档**：`RunLedgerArchive` 每小时（默认 1h，main 传 1h）把 `created_at < now-180d` 的 `inventory_ledger` 行按 id 分批最多 1000、最多 5 批复制到 `inventory_ledger_archive` 后从热表删除（同 tx，`INSERT IGNORE` + `DELETE`），保留审计；单测只验证“只移旧行”。`RunLedgerMetrics` 每分钟更新 `mall_inventory_ledger_rows`、`mall_inventory_ledger_oldest_seconds`；归档计数 `mall_inventory_ledger_archived_total`。
- **分配预览 `AllocateOrder`（只读；ADR-0005 §5.2，其候选/比较/搜索条款由 [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md) **ACCEPTED 2026-12-20** 按代码 as-is 修正）**：`QUANTITY_SPLIT_ENABLED` 关时是旧 C 分配器：每 SKU 必须单仓装下，按 `(-available, warehouse_id)` 选仓；失败 `FAILED_PRECONDITION`（单仓装不下带 `single_warehouse_max` + `suggestion=reduce_quantity`，总量不足带 `max_orderable_quantity` + `single_warehouse_max`）。开启时：按 SKU 合并 lines，`available=on_hand-reserved`；读取全部 warehouse 行（含 0 可用）用于 `availability`，候选 `available>0` 且最多 8 个；全部行按 `(business_priority_rank, available 降序, warehouse_id 升序)` 排序（rank 是配置优先级下标，未配置排最后），`Priority` 返回 rank、`Rank` 返回排序后行下标；单 SKU 最多 2 仓，整单最多 3 仓；单仓方案要求 `available>=q`，双仓按候选顺序对 `(i,j)` 给靠前候选先分 `min(avail_i,q)`、余量给 `j`（最多 8+C(8,2)=36 个方案/SKU 由结构蕴含，无独立上限）；方案字典序比较：使用仓数少 → 拆量 SKU 数少 → 被填满仓数多 → 最高业务优先级已用仓分得量多（同 priority 并列取更小 warehouse_id 作确定 tie） → 优先级向量小 → 可用量向量降序大 → warehouse_id 向量小；有界 DFS 按候选方案数升序搜 SKU（无记忆化；节点 ≤20000、deadline 1.5s、每 256 节点检查一次；超预算 `UNAVAILABLE`；新仓后 >3 立即剪枝）。无解 `FAILED_PRECONDITION` 带 `max_orderable_quantity`/`single_warehouse_max`/`min_packages_needed`/`suggestion`（单 SKU 无候选为 `sku_id,max_orderable_quantity=0,single_warehouse_max=0`；候选合计不足为 `sku_id,max_orderable_quantity,suggestion=reduce_quantity`）。输出按原始 SKU 顺序 + split_seq 排序，`line_no` 顺序编号，`split_seq` 从 1；同一 snapshot 重复预览结果一致。不写 reservation/ledger。

### 3.6 消费者

- 三个 durable consumer：`order.cancelled`（`inventory-order-cancelled`）、`inventory.compensation.requested.v1`（`inventory-compensation`）、`inventory.confirm.requested.v1`（`inventory-confirm`）。cancel/compensation payload 的 item 缺 `warehouse_id` → `consumer.Permanent`（不得回退 W1）；confirm payload 的 item 自 `INVENTORY-CANONICAL-FIX-01` 起携带 `warehouse_id` 并按它构造 `pb.OrderItem`，缺失 → `consumer.Permanent`（不按 W1 猜测、无副作用；旧 producer 的缺失 payload 被显式拒绝）。非法 sku/qty 项跳过；空订单/空 items 返回 nil；json 非法 → permanent。cancel/compensation 走 `applyInventoryOperation(CANCEL)`（同一 TCC cancel 路径，缺失预留是 `MISSING` 不早退）；confirm 走 `applyInventoryOperation(CONFIRM)`（不释放库存）。有 `PENDING` 时返回 error 触发重投；终态 `PARTIAL` 可 ACK（per-item 持久记录/事件，不整批重试）。

## 4. AC

> 作者给出可判定 AC；没有直接测试的条款以 code oracle 记录并在 §8 标 gap。code oracle 不能代替行为验证。

> **2026-12-20 delta merge**：以下表末 3 行 `INV44-AC-3/4/6` 由 [SPEC-0024](../0024-inv44-multi-group-release/spec.md) 合入。原 `INV-AC-13` 与合并后的 group-scope AC 重叠，映射见 §4.1；`INV-AC-12` 的 Inventory 旧 `order_reservation_full` 行为仍保留，不 supersede。Inventory 侧行为见 §3.4，Order 侧见 SPEC-0018 §13。

> **2026-12-20 INV-REPLAY delta merge**：`INV-AC-08` 已由 `INV-AC-20..23` 替代（映射见 §4.1）。

| AC | 验收标准 |
|---|---|
| INV-AC-01 | `available=on_hand-reserved`；`GetStock` 只读已有行（缺行 NOT_FOUND）、`warehouse<=0→1`；`BatchGetStock` 校验 1–200、正 SKU、去重、省略缺失、返回 total |
| INV-AC-02 | Reserve 参数/默认值/TTL 边界；同 `(order_no,sku,warehouse)` 的 HELD/CONFIRMED 重放返回原值，RELEASED→CONFLICT；warehouse 是预留键；并发抢最后一件只一个成功且不减成负 |
| INV-AC-03 | Confirm：HELD→CONFIRMED 同 tx 扣 `on_hand/reserved`、CAS、`CONFIRM` ledger、`confirmed.v1`；重复 Confirm no-op；RELEASED→CONFLICT；非零 quantity 必须匹配；部分成功重投只补未完成项、不重复 ledger/事件 |
| INV-AC-04 | Release：HELD→RELEASED 扣 reserved、`RELEASE` ledger、`released.v1`；重复 Release no-op；CONFIRMED 必须走 restock 路径（Release 拒绝）；未知预留 NOT_FOUND；取消可同时处理 HELD 与 CONFIRMED（后者回库） |
| INV-AC-05 | 整单操作 scope：按 `(sku,warehouse)` 合并重复、排序、SHA-256 scope 与 `inv:v2:<type>:<order>:<hash[:32]>`；非法 type/空 item/非正 sku qty 拒绝；Confirm/Cancel 或不同数量和仓是不同 operation；scope 命中冲突 id/集合不一致→CONFLICT 且不写库存 |
| INV-AC-06 | 本地整单协议：per-item tx + savepoint；进度落库可重启恢复；transient 保持 PENDING 且 attempts+1，第 8 次→FAILED_PERMANENT；取消缺预留记 MISSING 且不阻断后续；每次终态转换发一次终态事件（Replay 重置后可再发）；有 pending 返回 UNAVAILABLE（可重投），终态 PARTIAL 可 ACK |
| INV-AC-07 | DTM branch：全部 item 在一个事务内，任一失败整体回滚（无 operation/ledger 残留）；已提交 item 跳过；branch 后读回已提交 summary，pending→错误，不能把 PARTIAL 报成成功；`TccConfirm/TccCancelConfirm` 的 pending→UNAVAILABLE、failed→失败 |
| INV-AC-08 | 显式 Replay：`sku_ids` 去重，未给时选含非 DONE item 的 SKU；每个 SKU 选该 SKU 的**全部** `(sku,warehouse)` item，任一 item `DONE`→整请求 `CONFLICT` 且不重置任何 item；否则只重置该 SKU 全部非 DONE 的 `FAILED_PERMANENT`/`MISSING` item 的 counters 与状态（attempts=0）；重放后操作可收敛 `SUCCEEDED`/`PARTIAL`；gRPC 与 `op-replay` CLI 共用；无后台扫描器；同 SKU 有 DONE item 时不能只重放其余仓失败 item（残余限制） |
| INV-AC-09 | TCC 读路径：`TccTryConfirm` 只读要求每项预留 HELD/CONFIRMED；`TccQueryConfirm` 只读；`CheckOrderReady` 只按预留状态：有 lines 时缺失→MISSING；非全 CONFIRMED→ready=false + FAILED_PRECONDITION；空 lines 时仅返回 Ready（无 MISSING、无错误）；不改库存，返回 reservation_version=max(id) |
| INV-AC-10 | 秒杀 mapping/桶取消：确认取消回到 open bucket（sold→available）；closed bucket 的 HELD 释放归还普通 reserved 并写 ledger/事件；已有订单 mapping 的资格释放不双重计入；并发释放只生效一次；closed bucket 一次 ledger |
| INV-AC-11 | 秒杀 RPC：按 activity_id 幂等分配（参数不同 CONFLICT），从普通 reserved 划出桶并写 seckill/inventory ledger；ReleaseSeckillStock 只还 available、不动 held/sold；HoldSeckillStock 按 ref_no ledger 幂等；ReleaseSeckillHold 在 stock-row lock 下读全部 (activity_id, ref_no) mapping，先判 mapping 再查 RELEASE_HOLD ledger：恰好一条 RELEASED 成功、零 mapping 按 ledger 释放、active/unknown/duplicate（即使全 RELEASED）Conflict 且 0 库存/ledger/mapping 变化，不使用 LIMIT 1/不依赖条件 uk_seckill_order_ref；CreateSeckillReservation 要求 hold ledger 且不再加普通 reserved，写预留+mapping；ReleaseSeckillReservation 只放 HELD；其调用方为 Order 与 Seckill expiry cleanup |
| INV-AC-12 | 旧 `order_reservation_full`：HELD→Release、CONFIRMED→TccCancelConfirm、RELEASED/缺预留 no-op、quantity 仅 audit；未知状态/permanent 不吞；部分失败不 ACK、重投不多扣；legacy_24h item+ack 同 tx，部分失败回滚，permanent 写 FAILED ack |
| INV-AC-13 | 多组 `group_reservation_full`：只释放触发仓；全部 item 先只读校验（后项缺失/quantity 不符/多仓/covered 不匹配→permanent，无副作用）；RELEASED no-op；HELD→Release、CONFIRMED→TccCancelConfirm 用权威 quantity；不同组并发各一次、不碰兄弟仓；同 refund 重放不重复 |
| INV-AC-14 | Restock：SELLABLE 只加 `on_hand`+`RESTOCK` ledger+stock.changed，DAMAGED 只写 `DAMAGED` ledger（不加库存）；同 `RET:` 键重放幂等；跨仓缺/错授权或无 AfterSales 客户端则 FAILED_PRECONDITION，合法授权才入目标仓 |
| INV-AC-15 | 消费者：cancel/compensation 以事件精确 warehouse 走 CANCEL（HELD 释放、CONFIRMED 回库），缺 warehouse→permanent；confirm 事件 item 携带 `warehouse_id` 并按该仓走 CONFIRM（同 SKU 其他仓不变），缺 `warehouse_id`→permanent 且无副作用；invalid item 跳过；confirm 不释放库存；合法重复投递不重复扣，retryable→error，终态 PARTIAL 可 ACK；NATS durable 订阅存在 |
| INV-AC-16 | 过期扫描每分钟扫 HELD 且 expires_at≤NOW(3)、按 expires_at、LIMIT 100，带 `order_no, sku_id, warehouse_id, quantity` 逐条按精确仓 `Release`（幂等、失败只 warn 不中断）；main 已挂载 |
| INV-AC-17 | AllocateOrder 只读预览：单仓可满足不拆；两仓按量拆≤2 行；总量不足/需 3 仓/整单>3 组→FAILED_PRECONDITION + 详情；同一 snapshot 输出确定；split 开关关闭保持单仓；配置仓优先级生效；availability 含 0 可用仓；不写 reservation |
| INV-AC-18 | 事件/outbox 契约：reservation 事件确定性 id `inv-<event_type>-<res_no>` 截 64；operation aggregate id `invop:<sha256[:32]>` ≤64；每次终态转换/item_failed 事件一次且与进度同 tx（Replay 后可重发）；stock.changed/操作完成/失败 payload 字段与 `fail`/`completed` topic 按当前 writer；未知 event_type 由 outbox 校验 fail-closed |
| INV-AC-19 | 管理/归档：AdminAdjustStock 校验+正 delta 建行/upsert、负 delta 不得低于 reserved、ADJUST ledger+adjusted 事件同 tx；ListStocks/ListLowStock 分页/阈值/排序；ledger archive 只移动超过 180 天的旧行并由 metrics 暴露 |
| INV-AC-20 | 仓粒度选择的解析、默认/组合语义与 scoped/legacy 输入校验区别、错误优先级确定且可重复 |
| INV-AC-21 | 选中 W1 可以重放；成功摘要区分 SUCCEEDED / 仅 skipped 的 PARTIAL；未选中项与 `DONE` 兄弟仓零多余额外动作 |
| INV-AC-22 | 选择含 `DONE` 或未知/不存在 item 时按错误优先级整单失败，状态/计数器/库存/ledger/outbox 零变更；并发不重复执行 |
| INV-AC-23 | 旧路径/旧响应不变；新 scoped Admin（严格 JSON）、gRPC、CLI 选择与结果一致；UNIMPLEMENTED 不回退；无 schema/状态/后台扫描器变更 |
| INV44-AC-3 | Inventory 只释放触发组的预留；同订单其他组的预留/状态不变，G2 后续可独立释放 |
| INV44-AC-4 | （Inventory 段）不同组并发释放各一次，无跨组影响；同 refund 重放不重复释放 |
| INV44-AC-6 | group-scope 的非法/缺失/数量不符/多 warehouse/组不匹配按 SPEC-0024 §5 矩阵 permanent→DLQ，不静默成功 |


### 4.1 AC supersession history

| 被替代 AC | superseded_by | release |
|---|---|---|
| INV-AC-13 | INV44-AC-3, INV44-AC-4, INV44-AC-6 | INV-44-MULTI-01-R1 |
| INV-AC-08 | INV-AC-20, INV-AC-21, INV-AC-22, INV-AC-23 | INV-REPLAY-WAREHOUSE-01-R1 |


## 5. 接口 / 事件 / schema

- **RPC**（`api/proto/mall/v1/mall.proto`）：`GetStock, BatchGetStock, Reserve, Confirm, Release, AdminAdjustStock, ListStocks, ListLowStock, ReplayInventoryOperation, ReplayInventoryOperationScoped, AllocateOrder, Restock, TccTryConfirm, TccConfirm, TccCancelConfirm, TccQueryConfirm, CheckOrderReady, AllocateSeckillStock, ReleaseSeckillStock, GetSeckillStock, HoldSeckillStock, ReleaseSeckillHold, CreateSeckillReservation, ReleaseSeckillReservation`。
- 2026-12-20 新增 `ReplayInventoryOperationScoped`（request：`operation_id=1, sku_ids=2, warehouse_ids=3`；response：`operation_id,status,total_items,succeeded_items,failed_items,skipped_items,retryable_items`）；旧 `ReplayInventoryOperation`/`Empty` 未改。
- **生产事件**（outbox 同 tx；topic / event_type）：`shop.inventory.reserved.v1`/`inventory.reserved`、`confirmed.v1`/`inventory.confirmed`、`released.v1`/`inventory.released`、`stock.changed.v1`/`inventory.stock_changed`、`operation.completed.v1`/`inventory.operation_completed`、`operation.failed.v1`/`inventory.operation_failed`、`operation.item_failed.v1`/`inventory.operation_item_failed`、`adjusted.v1`/`inventory.adjusted`、`refund_release_completed.v1`/`inventory.refund_release_completed` 及 legacy `refund_release_requested.v1`/`inventory.refund_release_requested`。reservation payload：`reservation_no, order_no, sku_id, warehouse_id, quantity, status, expires_at_unix, occurred_at_unix`；stock.changed：`sku_id, warehouse_id, on_hand, reserved, available, version, changed_at`。
- **消费事件**：`shop.order.cancelled.v1`（order_no, items[sku_id,warehouse_id,quantity]）、`shop.inventory.compensation.requested.v1`（同）、`shop.inventory.confirm.requested.v1`（order_no, items[sku_id,warehouse_id,quantity]；`warehouse_id` 自 `INVENTORY-CANONICAL-FIX-01` 起必需，缺失→`consumer.Permanent` 不回退 W1）、`shop.inventory.refund_release_requested.v1`（schema_version, release_id, refund_id, order_no, group_no, group_count, covered_group_nos, release_scope, source, reason, items[sku_id,warehouse_id,quantity], requested_at）。Order 的 `queueInventoryConfirm` producer 写入每个 item 的 `warehouse_id`。payload 顶层以 `internal/platform/events` validator 为准。
- **schema/migrations**：`0001_init`（warehouses/inventory_stocks/stock_reservations/inventory_ledger/outbox_events；CHECKs 与唯一键）；`0004`（drop 旧 dtm_barrier）；`0005/0006/0007/0009`（outbox 重试/租约/traceparent/dead-letter archive）；`0006_seckill_stock`、`0007_seckill_order_stock`、`0008_seckill_order_ref_unique`（秒杀桶/映射，ref 唯一可因历史重复跳过）；`0012_inventory_ledger_archive`；`0014_remove_smoke_seed`；`0015_inventory_operations`；`0016_reservation_warehouse_keys`（预留唯一键 + operation item 加 warehouse_id）。0001 的 smoke 行由 0014 清理；`dtm_barrier` 不归 inventory 所有。

## 6. 异常 / 恢复 / 幂等

- 所有业务状态变更与 ledger/outbox 同 tx；outbox 失败导致事务失败，不会部分提交（`write` 在有 DTM 分支时用 `dtm.Branch`，否则 `db.WithTx`）。
- 并发：`Reserve` 条件更新防超卖；同预留的 Confirm/Release 用 `FOR UPDATE` + status CAS；整单操作按 operation 行 `FOR UPDATE`；并发 Confirm/Cancel 终态以取消为准（`TestConcurrentConfirmAndCancelKeepInvariants`）。
- 重复：reservation 键幂等；operation scope 幂等；seckill 按 activity/ref_no/ledger 幂等；refund release 以 reservation 状态为准（`RELEASED` no-op）；outbox event_id 唯一。
- 崩溃/重投：consumer 失败 NAK（transient）或 permanent→DLQ（框架统一上报/metric，`consumer.Permanent`）；outbox relay 重试退避、20 次后 dead-letter；`outbox.Append` 拒绝未知 event 类型的 payload。
- 整单 item 失败不会丢后续项：本地协议只 `MISSING` 跳过取消；确认缺失/已释放是永久失败项；`attempts` 有 8 次上界。显式 Replay 供运营重放 permanents（无自动扫描器）。
- 过期与 ledger：见 §3.1/§3.5；archive 按 180 天保留，失败只记录 warn 不清空。

## 7. 兼容 / 回滚

- 纯 backfill 文本本身不改行为/代码/schema；2026-12-20 `INVENTORY-CANONICAL-FIX-01` 已改 G2/G3/G4 的运行时行为并补测试（见 §8），G5 的规范修正见 [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md)（ACCEPTED，不改 schema/proto/开关）。回滚本 canonical 需新 ADR；代码回滚需同时退回对应测试并恢复旧缺陷语义，不是本 canonical 的回滚动作。`QUANTITY_SPLIT_ENABLED` 关闭时保留旧单仓分配；`WAREHOUSE_MODE=split` 等配置校验属 platform（见 `internal/platform/config`）。
- 多组释放的滚动顺序（SPEC-0024）仍是：先全量部署能接受 `group_reservation_full` 的 Inventory consumer，再部署 Order producer；无 feature flag。一旦 producer 可写 group scope，**不得先把 consumer 回滚到不认识 group scope 的版本**；正确回滚是 producer 先停/回滚并确认 outbox/在途/DLQ 处理完。group-scope outbox 不得 purge；旧 consumer 误拒后恢复新 consumer，按 DLQ 重放。
- G3 的 confirm 事件增加 `warehouse_id` 的滚动顺序：先部署 Order producer（旧 Inventory consumer 会忽略未知字段），再部署 Inventory consumer（新 consumer 对缺失 `warehouse_id` 的 confirm 事件返回 `consumer.Permanent`，不回退 W1）。回滚顺序相反：先把 Inventory consumer 退回能接受旧 payload 的版本，再退回 Order producer；否则旧 producer 发出的缺失 warehouse 事件会被新 consumer 永久拒绝进 DLQ。已发出的旧 payload 需按 DLQ 处理后再滚动，不得静默 W1 重放。
- `legacy_24h` 多组未释放（`LEGACY-24H-MULTI-01`，owner lead/2026-12-31）与本 backfill 无关，不在本 canonical 解决。
- 2026-12-20 已执行 SPEC-0024 delta merge（ADR-0046）：Inventory 侧行为与 `INV44-AC-3/4/6` 合入本 canonical §3.4/§4，Order 侧进 SPEC-0018 §13，SPEC-0002 INV-44 更新指针，SPEC-0001 §16.2 gap closed；`specs/README.md` 的 inventory canonical 与 merged 状态已登记。

- **INV-REPLAY-WAREHOUSE-01 rollout（2026-12-20，SPEC-0031 / ADR-0049）**：先部署 Inventory 的 `ReplayInventoryOperationScoped`，再部署 Admin BFF 和使用 `-warehouses` 的 CLI。旧 Admin `/replay` 与旧 `ReplayInventoryOperation` 继续可用，但新选择必须使用新路径/方法（新 BFF 的旧 `/replay` 用 strict JSON 拒绝未知字段，包括 `warehouse_ids`）。旧 Inventory 对新 scoped RPC 返回 `UNIMPLEMENTED`，旧 Admin BFF 对新路径返回 404，新 Admin/CLI 不得回退旧 RPC。回滚：停用 `/replay-scoped` 与 `-warehouses`，退回旧入口；库存状态/ledger 不反向补偿。

## 8. 已知缺口 / 未决（owner lead，expiry 2026-12-31，除非另注）

| # | 缺口 / `[NEEDS CLARIFICATION]` | owner / expiry |
|---|---|---|
| G1 | **CLOSED 2026-12-20**：`docs/services/inventory.md` 已按本 canonical 重写，旧漂移记录见 research §3 / git history。 | lead / 2026-12-31（closed 2026-12-20） |
| G2 | **FIXED 2026-12-20（`INVENTORY-CANONICAL-FIX-01`，独立复审 PASS 2026-12-20）**：原缺陷 `RunExpiry` SELECT 未带 `warehouse_id`，`Release` 归一 W1，会错误释放 W1 未到期 `HELD` 或漏放 W2 过期 `HELD`。修后 `expireOnce` SELECT `order_no, sku_id, warehouse_id, quantity`，逐条按原 warehouse 调 `Release`；`TestExpiryReleasesExpiredWarehouseNotSiblingW1`、`TestExpiryReleasesExpiredWarehouseWithNoW1Row` 在真实 MySQL 覆盖 W1 不误放 / W2 正确释放。AC-16 状态仍 `未验证`。 | lead / 2026-12-31 |
| G3 | **FIXED 2026-12-20（`INVENTORY-CANONICAL-FIX-01`，独立复审 PASS 2026-12-20）**：原 confirm payload 无 `warehouse_id`，重投默认 W1。修后 Order `queueInventoryConfirm` 为每个 item 写 `warehouse_id`；Inventory `handleConfirmRequest` 读入并构造 `pb.OrderItem.WarehouseId`。兼容策略：缺失 `warehouse_id` 的旧 payload → `consumer.Permanent`（不回退 W1、不写库）；滚动顺序见 §7。测试：`TestQueueInventoryConfirmPersistsWarehouseID`、`TestConfirmConsumerUsesEventWarehouse`、`TestConfirmConsumerMissingWarehouseRejectedWithoutMutation`、`TestConfirmHandlerRejectsLegacyPayloadWithoutWarehouse`、`TestConfirmConsumerNATS`（W2 confirm 不动 W1）。AC-15 状态仍 `未验证`。 | lead / 2026-12-31 |
| G4 | **CLOSED 2026-12-20（SPEC-0031 / ADR-0049 / Release `INV-REPLAY-WAREHOUSE-01-R1`）**：旧 SKU-only API 的“同 SKU 有 DONE item 时不能只重放其他仓失败 item”残余限制已关闭；新增 additive `ReplayInventoryOperationScoped`（可选 `warehouse_ids`/`sku_ids`）+ Admin `/replay-scoped` + CLI `-warehouses`，按仓库缩小选择；未匹配 → `NOT_FOUND`、选中 DONE → `CONFLICT`、仅重置选中失败/缺失并返回 operation 摘要；旧 RPC/CLI 与既有行为保留。原 G4 修复历史见 §4 的 historical AC-08/supersession history 与 git history；当前覆盖见 `INV-AC-20..23`（已验证，inventory-replay-code-01 2026-12-20）。 | lead / closed 2026-12-20 |
| G5 | **[ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md)（ACCEPTED 2026-12-20）**：human 2026-12-20 决定以代码为 as-is 权威，另写新 ADR 修正 ADR-0005 §5.2。ADR-0048 记录：候选按 `(business_priority_rank, available desc, warehouse_id)` 排序；双仓按候选顺序先填靠前仓；`comparePlans` 依次比使用仓数→拆量 SKU 数（独立判据）→filled 仓数→最高优先级已用仓分得量（非“单仓最大分配量”）→优先级向量→可用量向量→warehouse_id 向量；有界 DFS 无记忆化（节点≤20000、1.5s）；≤36 方案/SKU 由候选≤8 且仅枚举≤2 仓蕴含；错误详情字段差异也已记录。ADR-0005/0047 正文未改；ADR-0048 的 Release record 见其正文。 | lead / 2026-12-31 |
| G6 | 高风险项直接测试缺口：GetStock NOT_FOUND/default、ListStocks/ListLowStock、AdminAdjustStock、Restock（SELLABLE/DAMAGED 无库存变化、重放幂等）、秒杀 Allocate/Release/Hold/Create RPC、`TccTryConfirm`/`TccQueryConfirm` 只读、真实 DTM barrier 重放、planner 预算耗尽 `UNAVAILABLE`、ledger metrics/长循环、`refund_release` 的 legacy missing-reservation metric。以上 AC 仅为 oracle/间接测试，不得据此声称已验证（G2/G3 新增的真实 MySQL 回归测试见 §4 AC-15/16，相关 AC 仍 `未验证`；G4 已由 SPEC-0031 关闭，AC-20..23 已验证）。 | lead / 2026-12-31 |
| G7 | **CLOSED 2026-12-20（SPEC-0024 delta merge，ADR-0046）**：Inventory 侧行为与 `INV44-AC-3/4/6` 已合入本 canonical §3.4/§4，Order 侧见 SPEC-0018 §13，SPEC-0002 §3 INV-44 指针已更新，SPEC-0001 §16.2 `INV-44-MULTI-01` 标 closed，`specs/README.md` 标 merged 2026-12-20。原记录保留：「既有 0001/0002/0018/0024 与 inventory 的边界尚未做 delta merge：SPEC-0024 §3 的 INV44-AC-1..6 已由其独立审查确认（reviewer-inv44-code-01，仅 0024 的 scope），但 0024 仍为 pending change packet；SPEC-0001 §16.2 的 `INV-44-MULTI-01` 记录仍按当时状态；本 canonical 已于 2026-12-20 登记 `specs/README.md`；0024 delta merge 仍 pending。」旧 `order_reservation_full` missing-reservation metric gap 仍 owner Developer/2026-12-31，未关闭。 | lead / 2026-12-31（closed 2026-12-20） |
| G8 | 无后台 replay 扫描器（设计如此，仅显式 Replay）；单仓假设的秒杀仍存在（`CreateSeckillReservation` 用 W1 预查/缺省）；`AdminAdjustStock` 的正 delta 可建新行与旧文档“只能外部 provisioning”不一致（以代码为准）。 | lead / 2026-12-31 |
| G9 | 体量已接近 guide 的拆分阈值（>20 AC / >5 页）：当前 26 行 AC（17 未验证 `INV-AC-*` + 2 historical + 4 已验证 `INV-AC-*` + 3 `INV44-AC-*` verified）。若独立审查认为超页，建议按 core reservation+operations、seckill substock、refund-release、restock/admin+allocation 拆 canonical 子模块并把空白写 gap；human 2026-12-20 已接受 single-file waiver（记录在 `.tmp/review/INVENTORY-CANONICAL-01/HUMAN-DECISIONS.md`）。 | lead / 2026-12-31 |

## 9. ADR / 回填置信度 / 来源

- **ADR**：沿用 ADR-0005（拆量/选仓/只读预览与预算；其 §5.2 的候选排序/双仓分配/方案比较/记忆化条款由 [ADR-0048](../../docs/adr/0048-inventory-allocation-as-is-amendment.md) **ACCEPTED 2026-12-20** 按代码 as-is 修正）、ADR-0007（结算前 `CheckOrderReady`、INV-44 owner、无事务内远程释放）、ADR-0042（多组 group scope 释放/校验/上线回滚）。ADR-0048 已于 2026-12-20 获 human 批准（ACCEPTED）。2026-12-20 的 SPEC-0024 delta merge 依 [ADR-0046](../../docs/adr/0046-spec-authority-delta-merge.md) / [ADR-0047](../../docs/adr/0047-spec-delta-history-check.md)。
- **置信度**：主流程（Reserve/Confirm/Release、整单 operation、TCC、退款释放、秒杀 mapping cancel）从代码 + 集成测试高；无直接测试/文档落后/边界漂移项为中低，按上文 gaps 单列。`未验证` 只是未经过独立审查，不代表代码失败。
- **输入来源**：
  - 代码：`internal/services/inventory/{service,repo,tcc,operations,allocation,seckill,refund_release_consumer,restock,admin,lowstock,batch_stock,worker,ready,ledger_archive,ledger_metrics,replay_rpc,consumer,confirm_consumer,compensation_consumer}.go`；`cmd/inventory/main.go`；`api/proto/mall/v1/mall.proto`；`internal/platform/{outbox,events,consumer,mq,config}`（只引用）。
  - 测试：`internal/services/inventory/*_test.go`（AC 表逐项列名）；`internal/services/order/inventory_confirm_warehouse_integration_test.go`（G3 producer）；`internal/integration/inv44_multi_group_release_test.go`；`internal/platform/events/refund_release_test.go`。
  - 迁移：`migrations/inventory/0001_init.sql`、`0004_drop_dead_barrier.sql`、`0005_outbox_retry.sql`、`0006_outbox_lease.sql`、`0006_seckill_stock.sql`、`0007_outbox_traceparent.sql`、`0007_seckill_order_stock.sql`、`0008_seckill_order_ref_unique.sql`、`0009_outbox_dead_letter_archive.sql`、`0012_inventory_ledger_archive.sql`、`0014_remove_smoke_seed.sql`、`0015_inventory_operations.sql`、`0016_reservation_warehouse_keys.sql`。
  - Spec/ADR：SPEC-0001 §4/§6/§16.2、SPEC-0002 §2/§4.4/§4.6/§5.6、SPEC-0018、SPEC-0024、ADR-0005 §5、ADR-0007 §3.2/§5.7、ADR-0042。

## 10. 历史 Release record — INVENTORY-CANONICAL-FIX-01-R1（v0.1.2，2026-12-20）

> 本条是 v0.1.2 当时的历史 Release record；其中的 G4 SKU-only replay 残余已由 2026-12-20 `INV-REPLAY-WAREHOUSE-01-R1` 关闭，`INV-AC-08` 已转 `historical`（见 §4.1/§13）。旧文保留为历史，不再作为当前限制。

| 项 | 值 |
|---|---|
| release_id | `INVENTORY-CANONICAL-FIX-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | inventory as-is canonical v0.1.2（包含 G2/G3/G4 缺陷修复后的当前行为、18 条未验证 INV-AC + 1 historical、状态所有权/接口/schema/异常恢复/known gaps；2026-12-20 合入 SPEC-0024 Inventory 侧行为与 `INV44-AC-3/4/6`）；G5 由 ADR-0048 修正 |
| review | 独立复审 PASS；`governance_check` PASS；inventory 全包真 MySQL+NATS 测试及 `-race` PASS（见 .tmp review；不提交） |
| known_limitation | G4 SKU-only replay 残余：同 SKU 任一仓 DONE 时整请求 CONFLICT（human 接受）；G6 覆盖缺口、G1 docs 已 closed；G8 staging限制仍未关闭（G7 已于 2026-12-20 由 SPEC-0024 merge closed）；G9 单文件 waiver 已接受；18 条 `INV-AC-*` 未验证，1 条 historical |
| rollback | 新 ADR supersede 本 canonical 并保留历史；不得静默回退到已修复的 G2/G3/G4 旧缺陷语义 |

## 11. SPEC-0024 canonical delta merge record（2026-12-20）

| 项 | 值 |
|---|---|
| source | [SPEC-0024](../0024-inv44-multi-group-release/spec.md)（Release `INV-44-MULTI-01-R1`，ADR-0042，human 2026-12-19） |
| rule | ADR-0046 / ADR-0047；spec-guide §6 |
| merged | 2026-12-20 |
| this canonical | §3.4（Inventory group-scope 行为）、§4 表末 `INV44-AC-3/4/6`、§7 滚动顺序、§8 G7 closed |
| other canonical | SPEC-0018 §13（Order producer）；SPEC-0002 §3 INV-44 指针；SPEC-0001 §16.2 `INV-44-MULTI-01` closed |
| supersedes | `INV-AC-13` → `INV44-AC-3/4/6`（见 §4.1 AC supersession history）；`INV-AC-12` 保持未验证、不 supersede |

## 12. INV-REPLAY-WAREHOUSE-01 canonical delta merge record（2026-12-20）

| 项 | 值 |
|---|---|
| source | [SPEC-0031](../0031-inventory-replay-warehouse/spec.md)（Release `INV-REPLAY-WAREHOUSE-01-R1`，ADR-0049，human 2026-12-20） |
| rule | ADR-0046 / ADR-0047；spec-guide §6 |
| merged | 2026-12-20 |
| this canonical | §3.2 warehouse-scoped Replay 新条目、§4 `INV-AC-08` historical + `INV-AC-20..23` verified + §4.1 history、§5 scoped RPC/摘要、§7 rollout/rollback、§8 G4 closed、§10 historical pointer、top header counts |
| supersedes | `INV-AC-08` → `INV-AC-20, INV-AC-21, INV-AC-22, INV-AC-23`（§4.1）；旧 AC 行保留 historical |
| source packet | SPEC-0031 保留为 change packet；canonical 只此一份长期权威。check refs: `internal/services/inventory/replay_warehouse_integration_test.go`、`internal/services/inventory/replay_outcome_test.go`、`internal/services/admin/catalog_write_handlers_test.go`、`cmd/inventory/main_test.go` |

## 13. Release record — INV-REPLAY-WAREHOUSE-01-R1

| 项 | 值 |
|---|---|
| release_id | `INV-REPLAY-WAREHOUSE-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | SPEC-0031 / ADR-0049 的 warehouse-scoped Inventory operation Replay：可选 `warehouse_ids` + `sku_ids`、选中 DONE 整单 CONFLICT、未匹配 NOT_FOUND、scoped 摘要 outcome、Admin `/replay-scoped` strict JSON、gRPC `ReplayInventoryOperationScoped`、CLI `-warehouses`；旧 RPC/Admin/CLI 保持 |
| known_limitation | 未实际触发 GitHub Actions；未运行旧 Admin BFF/旧 Inventory 二进制（新路径 404/UNIMPLEMENTED 为源码/结构边界）；未执行生产滚动/权限演练；`human_spot_check=not_run`；性能目标未新增 |
| rollback | 停用 Admin `/replay-scoped` 与 CLI `-warehouses`，退回旧 `/replay`、旧 `ReplayInventoryOperation`/CLI；`INV-AC-08` 保持 historical；不删除/不反向库存状态与 ledger；无 schema migration |

## 14. Release record — SECKILL-ORDER-RECOVERY-01-R1

| 项 | 值 |
|---|---|
| release_id | `SECKILL-ORDER-RECOVERY-01-R1` |
| approved_by | human |
| approved_at | 2026-12-29（SPEC-0033/ADR-0052）；2026-12-30 human 明确指示“跳过 release-target 审计，其余继续” |
| scope | SPEC-0028 §2/§3.3/INV-AC-11：`ReleaseSeckillHold` 全量 mapping disposition（恰好一条 RELEASED 成功、零 mapping 按 ledger 释放、active/unknown/duplicate Conflict、mapping 先于 ledger、不依赖条件 `uk_seckill_order_ref`）；`ReleaseSeckillReservation` 调用方增加 Seckill expiry cleanup；`CreateSeckillReservation` 仍只由 Order 调用 |
| independent code evidence | SPEC-0033 CODE-REVIEW R2 PASS（reviewer-seckill-code-r2，2026-12-29）；SPEC-0033 SECK-REC-05 已验证包含 all-mapping disposition 测试 |
| tests | `internal/services/inventory/seckill_release_disposition_integration_test.go`（active/unknown/duplicate/one-RELEASED/zero mapping；真实 migration chain + 无 index duplicate fixture）；更新后的 `seckill_integration_test.go` no-double-credit/concurrent 测试；跨服务 expiry disposition |
| known_limitation | release-target 审计被 human 跳过；历史 duplicate ref / `uk_seckill_order_ref` 缺失由新 disposition fail closed 并需 audit；`CreateSeckillReservation` 不增加 RELEASE_HOLD guard（accepted residual） |
| rollback | Inventory disposition 先于新 seckill；回滚时先停新 seckill 并处理 `ORDERING`/`EXPIRING`/pending compensation，再回滚 Inventory；Order/Inventory 事实不回滚 |
