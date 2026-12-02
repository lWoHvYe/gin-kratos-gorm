---
id: SPEC-0005
title: catalog
status: approved           # backfill baseline；人类 2026-12-02 批准
version: 1.0.0
updated_at: 2026-12-02
owner: lead
change_id: SPEC-BACKFILL-01
approved_by: human
approved_at: 2026-12-02
domain: catalog
backfill: true
adr: [0018]
---

# SPEC-0005 — catalog（as-is module contract，backfilled）

> 人类 2026-12-02 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

## 1. 目标/非目标

**目标**：定义 catalog 当前必须为真的商品/SKU 读取、分页、库存投影、缓存行为；作为后续 change 的基线。

**非目标**：不定义 inventory 库存写入/预留；不定义 checkout 校验；不定义价格计算/支付；不覆盖多仓聚合（当前单仓投影）。

## 2. 边界/角色

- 商品/SKU 读取：`GetProduct`、`ListProducts`、`GetSku`、admin 读取。
- 分页：page/page_size + keyset cursor；`newest/price_asc/price_desc`。
- 库存投影：消费 `shop.inventory.stock.changed.v1`，按 `stock_version` 更新 `skus.stock`。
- 缓存：product 60s；事件后按 sku 失效；缓存不可用回源。
- 不负责：库存权威、下单预留、价格计算、支付。

## 3. 关键行为

### 3.1 读取

- `GetProduct` 先查 cache；miss 回源 DB；不存在的产品返回 NotFound；已删除（DELETED）不可见。
- 列表支持分类过滤；空分类返回空列表。
- admin 列表独立查询；不改变公开列表语义。

### 3.2 分页

- `ListProducts` 的 `page>1000` 返回 Invalid；`page<=0` 归一为 1；`page_size<=0` 或 `>100` 归一为 20。
- cursor 为 base64 JSON（sort/price/id）；空 cursor 表示首页；非法 cursor 返回 Invalid。
- keyset 分页不得重复/跳过；最后一页无 next cursor。
- 排序：`price_asc/price_desc`，其他归一为 `newest`。

### 3.3 库存投影

- 消费 `shop.inventory.stock.changed.v1`；`warehouse_id>0 && !=1` 忽略（单仓假设）。
- `version<=0` 忽略；`stock_version < event.version` 才更新；旧版本不覆盖。
- `available<0` 归零；更新后按 sku 失效 product cache。
- `skus.stock` 只是展示投影；checkout 由 inventory/DTM Reserve 复核。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-CAT-01 | cursor round-trip；空/非法 cursor 处理 | 测试 | `internal/services/catalog/cursor_test.go:TestProductCursorRoundTrip`；`pagination_integration_test.go` | 有引用 |
| AC-CAT-02 | `page>1000` 拒绝；`page_size` 越界归一 20 | 测试 | `cursor_test.go:TestListProductsRejectsPageOverLimit`；`service.go:736-748` | 有引用 |
| AC-CAT-03 | GORM 读侧 SPU->PB 含 media/attributes | 测试 | `gorm_repo_test.go:TestGormSPUToPB`/`...IncludesMediaAndAttributes` | 有引用 |
| AC-CAT-04 | keyset 分页两 reader 一致、无重复/跳过 | 测试 | `pagination_integration_test.go:TestKeysetPaginationBothReaders` | 有引用 |
| AC-CAT-05 | 库存投影旧 version 不覆盖，新 version 更新，available<0 归零 | 测试 | `stock_projection_integration_test.go:TestStockProjectionRejectsOlderVersion`；`stock_consumer.go:70-100` | 有引用 |
| AC-CAT-06 | `warehouse_id>0 && !=1` 事件忽略；不覆盖单仓投影 | 契约检查 | `stock_consumer.go:43-50`；**无直接测试** | 未验证 |
| AC-CAT-07 | 库存事件后按 sku 失效 product cache | 契约检查 | `stock_consumer.go:50-56`；`service.go:74-78`；**无直接测试** | 未验证 |
| AC-CAT-08 | 分类过滤：无分类不过滤；空分类返回空列表 | 契约检查 | `service.go:117-128`；**无直接测试** | 未验证 |
| AC-CAT-09 | 缓存不可用/损坏时回源 DB，不阻断读 | 契约检查 | `service.go:48-105`；**无直接测试** | 未验证 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| product/SPU/SKU 主数据 | catalog（admin 写路径） | 唯一写方；本 pilot 只验收读/投影，写路径见 §9 Gap 5 |
| `skus.stock` | catalog projection | 消费 inventory 事件；展示用 |
| product cache | catalog | 可丢；DB 回源；60s TTL |
| cursor | 无状态 | 客户端持有 |

## 6. 接口/事件/错误

- gRPC：`GetProduct/ListProducts/GetSku/ListAdminProducts/...`。
- 事件：`shop.inventory.stock.changed.v1`。
- 错误：Invalid（page/cursor）、NotFound、Internal。
- 依赖：MySQL、Redis（可选）、NATS。

## 7. 异常/恢复

- cache miss/损坏：回源 DB；cache 写失败不影响读。
- 库存事件乱序/重复：旧 version 忽略；新 version 更新；缓存失效。
- 非单仓事件：忽略，保持投影；多仓需新 Spec/ADR。
- DB 不可用：返回 Internal；不做静默降级。

## 8. 兼容/回滚

- cursor 是客户端可见契约；字段/编码变更需兼容/新 cursor。
- 单仓投影是当前限制；多仓聚合不在本模块。
- 回滚：停止 stock consumer；投影保留最后版本；不自动回滚 `skus.stock`。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | 单仓假设（warehouse_id=1）未作为正式 ADR | lead / 2026-12-31 |
| 2 | 缓存一致性/TTL/失效无直接测试 | lead / 2026-12-31 |
| 3 | 多仓投影 key/聚合未定义 | lead / 2026-12-31 |
| 4 | 分类过滤/空分类无直接测试 | lead / 2026-12-31 |
| 5 | product/SPU/SKU 写路径（Create/Update/Delete/Status）未纳入本 pilot | lead / 2026-12-31 |

## 10. ADR

- [ADR-0018](../../docs/adr/0018-catalog-single-warehouse-projection.md)：库存投影/单仓限制/cursor 契约/缓存。
- 多仓/强缓存一致性需新 ADR；不在本回填。

## 11. Backfill

- 来源：`internal/services/catalog/**`、`migrations/catalog/**`、`stock_consumer.go`、测试。
- 置信度：中；AC-CAT-06..09 未验证。
- 未知项按 §9 处理。
