# 0018 — Catalog single-warehouse stock projection and cursor contract

| 项 | 值 |
|---|---|
| Status | Accepted 2026-12-02（backfill 回填，人类按建议确认） |
| Deciders | Human；lead（backfill） |
| Related | SPEC-0005；ADR-0005（多仓拆单） |
| Supersedes | 无 |

## 背景

catalog 的 `skus.stock` 是展示投影；当前部署单仓，事件只投影 `warehouse_id=1`。回填时需明确这是临时限制还是正式契约；同时 cursor 是客户端可见格式。

## Decision

1. **库存投影**：inventory 是权威；catalog 只按 `shop.inventory.stock.changed.v1` 的 `stock_version` 单调更新 `skus.stock`；旧版本/非单仓事件忽略；`available<0` 归零；checkout 由 DTM Reserve 复核。
2. **单仓假设**：当前只投影 `warehouse_id=1`；多仓聚合不在本模块，需新 Spec/ADR。单仓是**当前限制**，不是永久业务规则。
3. **cursor 契约**：`ListProducts` cursor 为 base64 JSON（sort/price/id）；空 cursor 首页；非法 cursor 返回 Invalid；`page>1000` 拒绝；page_size 越界归一 20；排序 `newest/price_asc/price_desc`。
4. **缓存**：product cache 60s；miss/损坏回源；库存事件后按 sku 失效；缓存不可用不阻断读。

## Alternatives

- catalog 作为库存权威：否决，库存写入/预留属 inventory。
- 直接按 warehouse 聚合多仓：当前无多仓数据/契约，推迟。
- 用 offset 分页替代 cursor：否决，深分页不稳定；cursor 是客户端契约。

## Consequences

- 多仓上线前必须新增 Spec/ADR，不能静默扩投影。
- cursor 字段/编码变更需兼容或新版本。
- cache 最终一致；强一致读需绕过 cache/回源。

## Verification

- SPEC-0005 AC-CAT-01..05（有引用）；AC-CAT-06..09 未验证（known gaps，见 SPEC §9 Gap 1–4）；`cursor_test.go`、`pagination_integration_test.go`、`stock_projection_integration_test.go`。
- 单仓/多仓、缓存一致性仍是 known gap。
- ADR accepted ≠ Spec approved；SPEC-0005 仍 `draft`。
