# Admin BFF — as-is module contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.0.0（backfill；human 2026-12-13；AC 保守）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.0.0 / `3ec50e5` |
| scope | `/api/admin/v1` auth/role/strict active/audit; operator derivation; downstream calls/error/timeouts; replay/AI HITL |
| non-goals | admin UI; domain AC; new approval workflow |
| ADR | ADR-0001 (BFF trust), ADR-0035 (identity auth) |

## 1. Trust boundary

- Every `/api/admin/v1` route requires JWT + `admin` role + strict active check (no 5s cache bypass for admin mutations).
- Identity is the active/token_version authority; missing Identity client is **fail-closed 503**, not bypass.
- Operator is derived from `admin:<claims.UserID>`; body operator fields are ignored for privileged commands.
- Admin BFF forwards Authorization; downstream domain services still trust BFF fields per ADR-0001.

## 2. Routes

- Public infra: health/metrics/readyz.
- Admin group: JWT+admin+strict active+audit.
- All AI routes (chat/draft, feedback, RAG, ops brief/latest/feedback) are gated by `aiEnabled`; nil AI returns 503, downstream errors map via `bff.RemoteError`; payment mock is not an admin route.
- Replay/refund/user status/receipt dispute are privileged mutations and audited.

## 3. Invariants

- No admin route is public except infra.
- Self-disable is rejected by BFF; last active admin is enforced by Identity.
- `adminUserID` claims-only; no body/query operator.
- Audit logs uid/method/path/status/request id for non-GET.
- Downstream errors map through `bff.RemoteError`; no silent 200.
- timeouts: 15s BFF; AI stream 120s `WithoutCancel`.

## 4. APIs/errors

`/api/admin/v1/**`; 400/401/403/404/409/422/429/500/503 via apperr. User status, settlement replay, receipt dispute, refunds, inventory replay.

## 5. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| A1 | all admin routes require token+admin | `admin/router_test.go` `TestAdminRoutesRequireAdminRole` | 有引用 |
| A2 | missing Identity fails closed 503 | `TestAdminActiveCheckFailsClosedWithoutIdentity` | 有引用 |
| A3 | operator derived from claims (receipt/replay) | receipt dispute/settlement tests | 有引用 |
| A4 | self-disable rejected after case/space normalization | `admin/router_test.go` `TestAdminSelfDisableNormalizesStatus` | 有引用 |
| A5 | audit non-GET uid/path/status | `admin/audit_test.go` `TestAuditLogsMutationsOnly` | 有引用 |
| A6 | downstream error/timeout mapping | `admin/router_test.go` `TestAdminAIRoutesFlagAndErrorMapping`；handler tests partial | 有引用 |
| A7 | OpenAPI routes/security/no duplicate params | `openapi_test.go` `TestOpenAPIAdminRoutesExist`/`TestOpenAPIAdminNoDuplicateParams` | 有引用 |
| A8 | AI routes gated by flag; nil AI 503 (incl abort) | `admin/router_test.go` `TestAdminAIRoutesFlagAndErrorMapping` | 有引用 |
| A9 | OpenAPI response-code drift | `openapi_test.go` `TestOpenAPIAdminSuccessCodes`; 16 routes aligned to handlers | 未验证 |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| OpenAPI response-code drift (remaining AI/SSE not in table) | Admin, 2026-12-31 |
| Audit lacks entity/action payload | Admin/ops, 2026-12-31 |
| No full error/timeout matrix | Admin, 2026-12-31 |
| Shared JWT/ADR-0001 residual | admin/architect, accepted |
