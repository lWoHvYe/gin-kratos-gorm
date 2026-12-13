# Cart — as-is module contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.0.0（backfill；human 2026-12-13；AC 保守）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.0.0 / `f6e294a` |
| scope | carts/cart_items/cart_draft_confirmations, selected/total, catalog snapshot, cart outbox |
| non-goals | price/stock/promotion authority; checkout/order; cart lifecycle beyond ACTIVE |
| ADR | ADR-0001 trust boundary (user_id from BFF); no new ADR |

## 1. Trust boundary

- Cart does not authenticate; `user_id` is supplied by BFF (ADR-0001). Callers must use the authenticated user; direct gRPC can act as any user.
- Catalog is read-only authority for price/name at add/draft. **Each Add/draft refreshes the whole line** (name/price); Update/Remove/read never re-price. Checkout owns final revalidation.

## 2. Invariants

- One cart per user (`carts.user_id` unique); missing cart reads as empty, no row creation.
- One line per `(cart_id, sku_id)`; add accumulates quantity. **9999 is a per-call input cap; the line total is not capped (as-is known gap, can exceed 9999).**
- Selected lines only contribute to total; quantity≤0/negative price lines contribute 0.
- Draft confirmation `(user_id,draft_id)` unique; retry returns confirmed cart, never re-adds.
- Cart mutation + outbox event same tx.
- No stock/price validation at update/remove; checkout owns revalidation.

## 3. APIs/errors

GetCart, AddItem, UpdateItem, RemoveItem, ClearSelected, ConfirmCartDraft.
Errors: user_id/sku_id required; quantity >0 and ≤9999 per call (line total may exceed); catalog unavailable/SKU not found; cart item not found (update); draft_id/items 1–10 invalid; draft already confirmed returns cart.

## 4. Event/transaction

- Topic `shop.cart.updated.v1`; event types `cart.item_added/updated/removed/selected_cleared`.
- Payload `{user_id, sku_id}`; for `selected_cleared`, `sku_id=0`. Aggregate `cart`/user_id; same tx outbox.
- At-least-once relay; no in-repo consumer; consumers must be idempotent by event id/user+sku.
- Draft event per line on first confirmation only.

## 5. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| C1 | GetCart empty/no-create; total selected only | `cart/service_test.go` `TestTotalCent`; gorm test | 有引用 |
| C2 | Add upsert/accumulate/selected/quantity caps | `cart/cart_integration_test.go` `TestCartAddUpdateRemoveClear` | 有引用 |
| C3 | Update existing only; qty≤0 removes; selected applied | `cart/cart_integration_test.go` `TestCartAddUpdateRemoveClear` | 有引用 |
| C4 | Remove idempotent; no event when absent | `cart/cart_integration_test.go` `TestCartAddUpdateRemoveClear` | 有引用 |
| C5 | ClearSelected selected-only; event only when deleted | `cart/cart_integration_test.go` `TestCartAddUpdateRemoveClear` | 有引用 |
| C6 | Draft idempotency/retry/catalog-down/atomic | `cart/cart_integration_test.go` `TestConfirmCartDraftIdempotentAndRetry`/`TestConfirmCartDraftConcurrentOnce` | 有引用 |
| C7 | Same-tx outbox event schema/count | `cart/cart_integration_test.go` `TestConfirmCartDraftIdempotentAndRetry` | 未验证 |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| 9999 is per-call only; line total uncapped/overflow untested；C5 payload sku_id=0 未断言 | Cart, 2026-12-31 |
| Test DB helper refuses non-test DB names | Cart, 2026-12-31 |
| Catalog failure covered for draft retry; Add catalog-down/SKU-not-found not tested | Cart, 2026-12-31 |
| carts.status no lifecycle | Cart, 2026-12-31 |
| cart events no consumer/replay contract; outbox failure injection absent | Cart, 2026-12-31 |
| user_id trust boundary ADR-0001 | gateway, accepted |
