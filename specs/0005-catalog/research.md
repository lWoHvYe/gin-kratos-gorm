# 0005 catalog — discovery（不是契约）

> 状态：discovery，未批准。边界：`internal/services/catalog/**`；inventory 是库存权威，catalog 只保留展示投影。
> 来源：`service.go`、`cursor.go`、`stock_consumer.go`、`gorm_repo.go`、测试。

## 1. 边界/角色

- 商品/SKU 读取：`GetProduct`、`ListProducts`、缓存、GORM 读侧。
- 分页：keyset cursor（`newest`/`price_asc`/`price_desc`），page size 上限。
- 库存投影：消费 `shop.inventory.stock.changed.v1`，按 `stock_version` 单调更新 `skus.stock`；单仓（warehouse_id=1）假设。
- 缓存：product cache + 事件后按 sku 失效。
- 不负责：库存写入、下单校验、价格计算、支付。

## 2. 状态/所有权

| 数据 | 所有者 | 说明 |
|---|---|---|
| product/SPU/SKU 主数据 | catalog DB | 读模型 |
| `skus.stock` | catalog projection | 展示用；inventory 权威；checkout 由 DTM Reserve 复核 |
| cache | catalog | 可丢；DB 回源 |
| cursor | client/无状态 | base64 JSON，非法/空处理 |

## 3. 已知行为（候选 AC）

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| CAT-01 | cursor round-trip；非法 cursor 拒绝/忽略 | `cursor_test.go:TestProductCursorRoundTrip` | 有引用 |
| CAT-02 | page size 超限拒绝 | `cursor_test.go:TestListProductsRejectsPageOverLimit` | 有引用 |
| CAT-03 | GORM 读侧 SPU->PB 包含 media/attributes | `gorm_repo_test.go:TestGormSPUToPB`/`...IncludesMediaAndAttributes` | 有引用 |
| CAT-04 | keyset 分页两个 reader 一致 | `pagination_integration_test.go:TestKeysetPaginationBothReaders` | 有引用 |
| CAT-05 | 库存投影拒绝旧 version，单调更新 | `stock_projection_integration_test.go:TestStockProjectionRejectsOlderVersion` | 有引用 |
| CAT-06 | 非 `warehouse_id=1` 事件忽略，不覆盖投影 | `stock_consumer.go`；**无直接测试** | 未验证 |
| CAT-07 | 库存事件后 product cache 失效 | `stock_consumer.go`；**无直接测试** | 未验证 |
| CAT-08 | 缓存 miss/损坏回源；缓存不可用不影响读 | `service.go`；**无直接测试** | 未验证 |

## 4. 未知/待裁决

- 单仓假设是否永久；多仓时 projection 的 key/聚合口径。
- `stock_version` 来源/初始值/回退；事件乱序/重复/缺口。
- 缓存 TTL/一致性；product 更新是否走 outbox。
- keyset 排序的 NULL/价格相等/下架商品口径。
- page size 上限具体值/错误码。
- 读侧 GORM 与 database/sql 的分工边界。

## 5. ADR 触发

- 单仓/多仓库存投影（跨服务、数据模型）。
- keyset 分页/排序契约（客户端兼容）。
- 缓存一致性/失效（若引入强约束）。

## 6. 下一步

1. 确认未知项（人类/代码 owner）。
2. 把 CAT-01..08 转可判定 AC（补负例/乱序/缓存故障）。
3. 写 `specs/0005-catalog/spec.md`；契约 B。
