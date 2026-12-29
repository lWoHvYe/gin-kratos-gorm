# Gateway — as-is BFF contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.1.0（backfill + 2026-12-30 SPEC-0035 partial merge；human 2026-12-13/2026-12-30）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.1.0 / `ee9b2e9` + SPEC-0035 |
| release | **AI-CONTEXT-ASSIST-01-R1**（human 2026-12-30；SPEC-0035 partial merge） |
| scope | public C-end BFF routing/auth/active-user/user_id rewrite/downstream calls/errors/timeouts/readiness |
| non-goals | domain AC (order/payment/cart/after-sales); admin BFF; UI |
| ADR | ADR-0001 (BFF trust), ADR-0035 (identity auth) |

> **2026-12-30 partial merge（SPEC-0035 / Release `AI-CONTEXT-ASSIST-01-R1`）**：`POST /api/v1/ai/chat` 接受 optional `context`（`order`/`after_sale` + 公开 ref）；BFF 只校验形状并转发，`user_id` 仍只来自访问令牌，context 不构成授权；无 context 旧请求不变。详细上下文服务端行为/AC 在 [SPEC-0007](../0007-ai-chat/spec.md) §3.4/§4.3，change record 保留在 [SPEC-0035](../0035-order-context-assistant/spec.md)。

## 1. Trust boundary

- Gateway is the public auth boundary: parses HS256 JWT, requires user, revalidates active status/token_version; strict checks on checkout/payment.
- Handlers MUST overwrite downstream `user_id` with claims.UserID; body/query user_id is never authoritative.
- Gateway forwards Authorization to **all** downstream metadata. Identity validates JWT/status/token_version/admin/self (ADR-0035); other services still trust BFF fields per ADR-0001.
- Admin routes are owned by the separate admin BFF, not gateway.

## 2. Route classes

| Class | Auth | Examples |
|---|---|---|
| public | none | health/metrics/readyz/auth/catalog reads/seckill reads/`ai/status` |
| authed | JWT + active | addresses/cart/orders/after-sales/shipments/seckill reserve; AI authed routes (flag, non-strict) |
| authed+strict | JWT + strict active | checkout preview/place, payment mock |
| feature flag | auth + flag | AI authed (non-strict); payment mock (**strict+flag**) |

## 3. Invariants

- No handler trusts client `user_id`; it is replaced from claims.
- AI chat 的可选 `context` 只是记录提示：BFF 不把它当身份/授权输入，`user_id` 仍只来自 claims；admin BFF 不发送/处理客户 context。
- `requireActive` cache TTL 5s on non-strict routes; strict bypasses cache on high-risk writes.
- Downstream errors map to stable HTTP status/code; exception: draft-confirm returns 200 with `draft_closed:false` when only the AI close step fails (cart already updated).
- Timeout: default requestTimeout; `/checkout/place` uses checkoutTimeout. AI chat/feedback intentionally detach from client cancellation (`context.WithoutCancel`) and may run to its own bound.
- `readyz` checks identity/order/payment; not a liveness substitute.
- No tables/events owned by gateway.

## 4. APIs/errors

Route groups as §2; error mapping via apperr. Public auth login/register/refresh/logout; handlers may return 400/401/403/404/409/422/429/500/503. OpenAPI is the public contract; public operations MUST declare `security: []`.

- AI chat (`POST /api/v1/ai/chat`) 可在现有 JSON body 中带 optional `context = {kind: "order"|"after_sale", ref}`；BFF 校验 trim/长度/控制字符后转发为 `AIChatRequest.context`，缺省/null 保持旧行为。错误：形状非法 400；AI 通知的记录上下文不存在/非当前用户为泛化 404；依赖失败/Internal/Unknown 等为 503；既有配额/限流/流错误语义不变。不新增 route/RPC/event。

## 4.1 Orchestration

- Preview: empty `items` prices the selected cart lines; ensure stock; create quote. No selected lines → 400.
- Place: CreateOrder → Payment CreateIntent → best-effort Cart.ClearSelected; order is authoritative if clear fails. `stock_changed` 422 includes `next_preview` **when repricing succeeds**.
- Merge: aggregate existing+incoming quantities, one stock check, then sequential AddItem; merge is not atomic across lines.
- Draft confirm: AI GetCartDraft; already confirmed → 200 idempotent; revalidate SKU ENABLED/price and stock; Cart.ConfirmCartDraft; AI CompleteCartDraft; close failure → 200 `draft_closed:false`.

## 5. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| G1 | key authed routes reject missing token; health public | `gateway/core_test.go` `TestAuthedRoutesRejectMissingToken`/`TestHealthz` | 有引用（sample, not full matrix） |
| G2 | user_id rewritten from claims (body spoof ignored) | `gateway/core_test.go` `TestCartUpdateRewritesUserID` | 有引用（cart sample） |
| G3 | requireActive cache 5s/strict bypass; nil Identity fail-closed | `core_test.go` `TestActiveCacheAndStrictBypass`/`TestGatewayActiveCheckFailsClosedWithoutIdentity` | 有引用（cache hit/strict bypass/fail-closed；5s TTL 未直接断言；Gateway/2026-12-31） |
| G4 | downstream error → HTTP mapping | handler tests partial | 未验证（零散 handler/bff 映射测试；无统一矩阵；Gateway/2026-12-31） |
| G5 | timeout/checkoutTimeout/context cancel | `checkout_test.go` `TestPlaceOrderIntentAndBestEffortClear`/`TestDefaultTimeoutAndClientCancel`（place ~35s/default ~15s/cancel） | 有引用（place ~35s/default ~15s/cancel；Gateway/2026-12-31） |
| G6 | health/readyz presence | `gateway/core_test.go` `TestHealthz`；router test partial | 有引用（healthz only；readyz 未覆盖；Gateway/2026-12-31） |
| G7 | OpenAPI route/security/duplicate-param drift | `openapi_test.go` `TestOpenAPIDocumentedRoutesExist`/`TestOpenAPIPublicSecurityAndDuplicateParams` | 有引用 |
| G8 | preview empty→selected cart; no selected 400 | `checkout_test.go` `TestPreviewUsesSelectedCartAndRejectsEmpty` | 有引用（preview selected/no-selected；Gateway/2026-12-31） |
| G9 | place order→intent→best-effort clear; stock_changed 422+next_preview when repricing succeeds | `checkout_test.go` `TestPlaceOrderIntentAndBestEffortClear`/`TestPlaceOrderStockChangedReturnsNextPreview` | 有引用（order/intent 字段、next_preview 内容、payment skip 已断言；调用顺序未断言；Gateway/2026-12-31） |
| G10 | merge aggregates stock before Add; non-atomic lines | no direct test | 未验证（Gateway/2026-12-31） |
| G11 | draft idempotent/price-stock revalidate/200 draft_closed:false | `cart_draft_test.go` partial | 未验证（Gateway/2026-12-31） |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| Full route/auth matrix still not covered; current tests are samples | Gateway, 2026-12-31 |
| No cross-handler user_id rewrite negative test | Gateway, 2026-12-31 |
| No timeout/error mapping matrix | Gateway, 2026-12-31 |
| OpenAPI drift test partial | Gateway, 2026-12-31 |
| ADR-0001 downstream trust residual | gateway/architect, accepted |
