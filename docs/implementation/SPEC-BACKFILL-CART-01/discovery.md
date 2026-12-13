# Cart as-is discovery — 2026-12-13

## Boundary

Cart owns per-user cart, cart lines, selected state, total projection, draft confirmation idempotency, cart outbox. 3 prod files, 2 tests. It does not own price/stock/promotions; catalog is authoritative at add time.

## Tables

`carts(user_id unique, status ACTIVE)`, `cart_items(cart_id,sku_id unique, name,price_cent,quantity,selected)`, `cart_draft_confirmations(user_id,draft_id unique,cart_id)`, `outbox_events/dead_letters`.

## State/ownership

| State | Writer | Read-only |
|---|---|---|
| carts/items/selected | Cart mutation tx | gateway/checkout |
| cart_draft_confirmations | Cart ConfirmCartDraft tx | AI/gateway |
| price/name snapshot | Cart at add/draft (catalog read) | checkout |
| outbox | same tx | consumers (none in repo) |

## Behavior

- `GetCart` read never creates rows; missing cart = empty.
- Add resolves SKU via Catalog, upserts `(cart,sku)`, accumulates quantity, sets selected=true, max 9999.
- Update requires existing line; quantity≤0 removes; selected applied always (proto3 bool).
- Remove idempotent; no event when absent.
- ClearSelected removes selected; event only when rows deleted.
- ConfirmCartDraft idempotent `(user_id,draft_id)`; 1–10 lines; retries return confirmed cart even if catalog down; atomic cart/items/confirm/outbox.
- Total sums selected lines only; ignores quantity≤0/negative price.

## Events

`shop.cart.updated.v1` event types item_added/updated/removed/selected_cleared; payload `{user_id,sku_id}`; same-tx outbox; no in-repo consumer.

## Gaps

| Gap | owner/expiry |
|---|---|
| No service integration tests for add/update/remove/clear/draft | Cart, 2026-12-31 |
| No catalog failure/negative path tests | Cart, 2026-12-31 |
| `carts.status` always ACTIVE, no lifecycle semantics | Cart, 2026-12-31 |
| No idempotency key for Add/Update/Remove (not required by API) | Cart, 2026-12-31 |
| cart events no consumer; retention/replay undefined | Cart, 2026-12-31 |
| user_id trusted from BFF (ADR-0001) | gateways, accepted |
