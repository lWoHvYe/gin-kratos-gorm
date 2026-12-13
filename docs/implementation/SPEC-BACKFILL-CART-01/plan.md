# SPEC-BACKFILL-CART-01 plan（approved 2026-12-13）

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-CART-01` |
| 级别 | 治理/回填（R2） |
| Spec | 新 `specs/0020-cart/spec.md`（as-is） |
| base | `b6287ff` |
| outcome | cart as-is 契约：用户边界、行 upsert/选中/总价、draft 幂等、outbox、错误/异常；不复制 order/payment AC |
| done_when | ① ownership/state；② API/idempotency；③ event/exception；④ AC/check ref；⑤ 契约 B |

## 非目标

- 不改库存/价格/促销权威；不做 checkout/订单；不新增 cart 状态机。
- 不声称 AC 已验证；当前仅 `totalCent`/gorm 单元测试。
