# Contract — OpsBrief 取消/退款解释与 admin 下钻

**Change packet**: `AI-OPS-EXPLAIN-01` / SPEC-0034
**Owner**: lead · **Status**: approved Spec 1.0.0; released via `AI-OPS-EXPLAIN-01-R1` (2026-12-29); merged into SPEC-0010 v1.1.0

## 1. Response boundary

`OpsBrief` and `LatestOpsBrief` keep their existing response shape. No new RPC, response field, event, database column, OpenAPI endpoint or write path is introduced.

Fields used by this change:

- `OpsBriefReply.summary`: human-readable admin text; add the fragments defined below only when triggered.
- `OpsBriefReply.exception_links`: existing string list; keep low-stock links, append admin cancellation/after-sale links.

The client renders these fields already in `AiQualityView.vue`; no new UI component is required.

## 2. Explanation triggers and values

The same request window is passed to order, after-sale and inventory aggregates. All displayed counts/amounts come from those responses.

| Trigger | Summary MUST include | `exception_links` MUST include |
|---|---|---|
| `OrderStats.CancelledOrders > 0` | The window's cancelled-order count | `/admin/orders?status=CANCELLED` |
| `AfterSaleStats.Total > 0` | The window's after-sale total, refunded count and refunded amount | `/admin/aftersales` plus `/admin/aftersales?status=REQUESTED`, `APPROVED`, `REFUNDED` for each non-zero count |

If a trigger is false, its summary fragment and links are absent. No threshold, configuration flag, history baseline or prediction is added. The deterministic formatting is the explanation; no model-generated text or number is used.

Link order is stable: existing low-stock links, then cancellation link if triggered, then generic after-sale link, then `REQUESTED`, `APPROVED`, `REFUNDED` filtered links in that order. The new admin links are not duplicated. Existing low-stock links are preserved as-is; because low-stock rows may include the same SKU in multiple warehouses, those legacy links may repeat. Deduplicating them is outside this change (AC-AIO-13).

## 3. Admin drill-down contract

- Admin routes are served under `/admin/`; the `href` values above include that prefix. `/orders` or `/aftersales` without the prefix would hit the storefront and are not valid targets.
- `OrdersView.vue` and `AfterSalesView.vue` read the initial `status` query parameter when mounted and use it as the existing list filter; the existing dropdown and API semantics remain.
- Missing or non-string `status` is ignored (show all). No new server route or query parameter is added.
- Existing low-stock links (`/inventory?sku_id=<id>`) are intentionally left unchanged by AC-AIO-13, even though that legacy URL also lacks the admin prefix. That pre-existing deployment-path issue is a residual for follow-up, not part of this change.

## 4. Failure and compatibility

- Any existing aggregate dependency failure keeps `Unavailable`; no partial explanation is returned and no latest/done is written.
- `LatestOpsBrief` continues to read `ai:ops:latest` JSON and does not regenerate the explanation. Old cached briefs without the new text remain readable and are not treated as "no exception".
- Rollback removes the formatting and admin query initialization; response schema and stored JSON remain compatible; no migration is needed.

## 5. Out of scope

Cause analysis, per-order/per-user details, model narrative, new aggregate RPCs, threshold configuration, write actions, approval changes, and fixing the legacy low-stock link prefix.
