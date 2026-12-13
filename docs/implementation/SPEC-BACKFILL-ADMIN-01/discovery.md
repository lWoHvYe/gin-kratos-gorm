# Admin BFF as-is discovery — 2026-12-13

## Boundary

Admin is the back-office HTTP BFF: 16 prod files, 8 tests. It owns no tables/events; authenticates shared JWT, requires `admin` role, strict active check, audits mutations, and forwards to gRPC services.

## Routes

- Public infra: `/healthz`, `/metrics`, `/readyz`.
- `/api/admin/v1/**`: all require JWT + admin role + strict active + audit.
- AI routes gated by `aiEnabled`; settlement replay/refund/users/inventory/catalog/orders/fulfillment/aftersales/promotion/seckill.

## Security/ownership

| State | Writer | Read-only |
|---|---|---|
| admin action/operator | admin BFF derives `admin:<uid>` from claims | downstream audit |
| user status | admin BFF → Identity | Identity |
| settlement replay | admin BFF operator/ticket/reason → Payment | Payment |
| receipt dispute resolution | admin BFF operator → Fulfillment | Fulfillment |
| audit | admin BFF log (uid/method/path/status/request id) | ops |

## Findings

- `activeCheck` previously failed open when Identity client nil; fixed to 503 fail-closed.
- Route role matrix test added for all `/api/admin/v1` routes (user token → 403).
- `adminUserID` derives operator from claims; no body operator accepted (receipt/replay).
- OpenAPI admin.yaml still has `{param}` duplicate paths; OAS invalid, route test normalizes. Known gap.
- Strict active check performs a redundant non-strict GetUser; nil-client behavior now closed.
- Shared JWT/ADR-0001 residual.

## Tests

router_test, openapi_test, receipt_dispute, settlement replay, reconciliation, AI HITL; new route matrix/fail-closed tests.

## Gaps

| Gap | owner/expiry |
|---|---|
| OpenAPI `{param}` duplicate paths/security | admin, 2026-12-31 |
| Audit lacks entity/action payload | admin/ops, 2026-12-31 |
| No full error/timeout matrix | admin, 2026-12-31 |
| Shared JWT/ADR-0001 residual | admin/architect, accepted |
