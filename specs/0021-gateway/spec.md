# Gateway — as-is BFF contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | draft（backfill；待契约 B/人类批准） |
| owner | lead |
| version/base | 0.1 / `7dc3fee` |
| scope | public C-end BFF routing/auth/active-user/user_id rewrite/downstream calls/errors/timeouts/readiness |
| non-goals | domain AC (order/payment/cart/after-sales); admin BFF; UI |
| ADR | ADR-0001 (BFF trust), ADR-0035 (identity auth) |

## 1. Trust boundary

- Gateway is the public auth boundary: parses HS256 JWT, requires user, revalidates active status/token_version; strict checks on checkout/payment.
- Handlers MUST overwrite downstream `user_id` with claims.UserID; body/query user_id is never authoritative.
- Gateway forwards Authorization to Identity; downstream services still trust BFF fields per ADR-0001.
- Admin routes are owned by the separate admin BFF, not gateway.

## 2. Route classes

| Class | Auth | Examples |
|---|---|---|
| public | none | health/metrics/readyz/auth/catalog reads/seckill reads |
| authed | JWT + active | addresses/cart/orders/after-sales/shipments/seckill reserve |
| authed+strict | JWT + strict active | checkout preview/place, payment mock |
| feature flag | auth + flag | AI routes, payment mock |

## 3. Invariants

- No handler trusts client `user_id`; it is replaced from claims.
- `requireActive` cache TTL 5s on non-strict routes; strict bypasses cache on high-risk writes.
- Downstream errors map to stable HTTP status/code; no 200 fallback.
- Timeout: default requestTimeout; `/checkout/place` uses checkoutTimeout; client cancellation propagates.
- `readyz` checks identity/order/payment; not a liveness substitute.
- No tables/events owned by gateway.

## 4. APIs/errors

Route groups as §2; error mapping via apperr. Public auth login/register/refresh/logout; authed handlers return 401/403/404/409/422/503. OpenAPI is the public contract.

## 5. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| G1 | key authed routes reject missing token; health public | `gateway/core_test.go` `TestAuthedRoutesRejectMissingToken`/`TestHealthz` | 有引用（sample, not full matrix） |
| G2 | user_id rewritten from claims (body spoof ignored) | `gateway/core_test.go` `TestCartUpdateRewritesUserID` | 有引用（cart sample） |
| G3 | requireActive cache 5s/strict bypass | no dedicated test | 未验证（Gateway/2026-12-31） |
| G4 | downstream error → HTTP mapping | handler tests partial | 未验证（Gateway/2026-12-31） |
| G5 | timeout/checkoutTimeout/context cancel | no test | 未验证（Gateway/2026-12-31） |
| G6 | health/readyz presence | `gateway/core_test.go` `TestHealthz`；router test partial | 有引用（readyz deps partial） |
| G7 | OpenAPI route/field drift | `openapi_test.go` | — |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| Full route/auth matrix still not covered; current tests are samples | Gateway, 2026-12-31 |
| No cross-handler user_id rewrite negative test | Gateway, 2026-12-31 |
| No timeout/error mapping matrix | Gateway, 2026-12-31 |
| OpenAPI drift test partial | Gateway, 2026-12-31 |
| ADR-0001 downstream trust residual | gateway/architect, accepted |
