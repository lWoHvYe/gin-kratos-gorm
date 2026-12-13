# Gateway as-is discovery — 2026-12-13

## Boundary

Gateway is the public C-end BFF: 17 prod files, 5 tests. It authenticates JWT, enforces active user, rewrites `user_id`, calls downstream gRPC, maps errors/timeouts, and exposes checkout/cart/after-sales/seckill/AI routes. It owns no tables/events.

## Routes

- Public: `/healthz`, `/metrics`, `/readyz`, auth register/login/refresh/logout, catalog reads, seckill reads, AI status.
- Authed (`/api/v1`): addresses, cart, checkout preview/place, orders/read/cancel/receive, shortages, after-sales, shipments, receipt disputes, seckill reserve/qualification, AI (flag).
- Optional: payment mock (`PaymentMockEnabled`), AI (`AIEnabled`).
- Admin BFF is a separate service; gateway does not expose admin routes.

## Trust/auth

- `httpx.Auth` parses HS256 access JWT, sets claims; `requireUser` ensures user; `requireActive` checks status/token_version (cache 5s; strict bypass for checkout/payment).
- Every handler must overwrite request `user_id` with authenticated user; never trust body/query user_id.
- Gateway propagates Authorization downstream (Identity auth).
- Admin role is enforced in admin BFF, not gateway.

## Errors/timeouts

- `apperr` maps to HTTP status; BFF timeout routes: default requestTimeout, checkoutTimeout for `/checkout/place`.
- Downstream gRPC errors map to 404/409/422/503 per apperr; no silent fallback.
- `readyz` checks identity/order/payment dependencies.

## Tests

`router_test.go`, `openapi_test.go`, `cart_draft_test.go`, `receipt_dispute_handlers_test.go`, `shortage_handlers_test.go`. No broad route/auth matrix test; no timeout/error mapping matrix.

## Gaps

| Gap | owner/expiry |
|---|---|
| No full public/authed/admin route auth matrix test | gateway, 2026-12-31 |
| No user_id rewrite negative test across all handlers | gateway, 2026-12-31 |
| No timeout/downstream error mapping matrix | gateway, 2026-12-31 |
| OpenAPI drift test partial | gateway, 2026-12-31 |
| Admin BFF separate; gateway/admin trust boundary ADR-0001 | gateway/admin, accepted |
