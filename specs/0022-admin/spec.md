# Admin BFF — as-is module contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.1.0（backfill；human 2026-12-13；2027-01-01 SPEC-0042 partial merge）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.1.0 / `3ec50e5` + SPEC-0042 |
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
- timeouts: 15s BFF; AI stream 120s `WithoutCancel`; AI HITL unary calls（Start/Check/Resume/Abort，含 confirm 链内业务保存）30s `WithoutCancel`（2027-01-02 起，经本仓 bug extension `bff-ai-timeout` 修正；流式/HITL 以外的 15s 及流式 120s 语义不变；brief：mall-ai `specs/0045-hitl-v2/cross-repo/bff-ai-timeout.md`）。

## 4. APIs/errors

`/api/admin/v1/**`; 400/401/403/404/409/422/429/500/503 via apperr. User status, settlement replay, receipt dispute, refunds, inventory replay.

## 5. AC

| AC | 验收标准 |
|---|---|
| A1 | all admin routes require token+admin |
| A2 | missing Identity fails closed 503 |
| A3 | operator derived from claims (receipt/replay) |
| A4 | self-disable rejected after case/space normalization |
| A5 | audit non-GET uid/path/status |
| A6 | downstream error/timeout mapping |
| A7 | OpenAPI routes/security/no duplicate params |
| A8 | AI routes gated by flag; nil AI 503 (incl abort) |
| A9 | OpenAPI response-code drift |
| A10 | admin AI chat/SSE 与 admin-web 消费遵循 SPEC-0021 §5.1 `SSE2-AC-01..12` 家族中 admin 相关条款（AC-05/08/10/11/12）；`campaign_draft` 入口与 HITL 行为对 v1 等值不放宽 |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| OpenAPI response-code drift (AI/SSE v2 部分已随 SPEC-0021 §5.1/SPEC-0042 落地并接入漂移门；其余操作符仍随发布校验) | Admin, 2026-12-31/2027-01-01 |
| Audit lacks entity/action payload | Admin/ops, 2026-12-31 |
| No full error/timeout matrix | Admin, 2026-12-31 |
| Shared JWT/ADR-0001 residual | admin/architect, accepted |
