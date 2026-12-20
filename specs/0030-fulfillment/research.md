# SPEC-0030 fulfillment backfill — research / discovery notes

- Change: `FULFILLMENT-CANONICAL-01`; author: fulfillment-canonical-author (subagent); date: 2026-12-20.
- Base: `19c2c03`; `git status --porcelain` clean before writing; `specs/0030-fulfillment/` was not present.
- Scope of this file: sources, as-is findings that affect the canonical text, verification performed, open questions. It is **not** an authority, AC table, review report or Release record. The contract is [spec.md](spec.md).
- **Revision after independent review**: read `.tmp/review/FULFILLMENT-CANONICAL-01/REVIEW.md` in full (verdict FAIL, 6 blockers + non-blocking + AC assessment + human decisions) and revised only [spec.md](spec.md) and this research. Blockers B1–B6 and non-blocking corrections are now reflected; no AC status/reviewer was changed (all remain `未验证` / `—`), no code/schema/other canonical was edited at that revision.
- **Second independent review (2026-12-20)**: CONDITIONAL-PASS — factual blockers B1/B2/B3/B5/B6 closed at text/gap level; B4 (SPEC-0002 double authority) escalated as an open human-gated blocker. Not yet approved at that point.
- **2026-12-20 canonical approval**: human approved SPEC-0030 as fulfillment as-is canonical v1.0.0 (Release `FULFILLMENT-CANONICAL-01-R1`), approving the authority split + 7-AC supersession (G11 CLOSED) and accepting the remaining known gaps as-is (owner lead / expiry 2026-12-31). All 20 `FULFILL-AC-*` remain `未验证` / `—`; this change fixes no defect (docs/spec only).
- **Docs updated for the approval**: `specs/0030-fulfillment/spec.md` (approved frontmatter/version/release/supersedes, Change delta, §4.1 AC supersession history, §7 authority note, §8 G2/G11 sync, §10 Release record), `specs/0002-payment-settlement-admission/spec.md` (7 fulfillment-specific AC rows → `historical`, `partial_superseded_by: SPEC-0030`, top/§15.2 pointers, AC supersession history, `SHIPMENT_CANCELLED` clause annotations), `specs/README.md` (fulfillment → SPEC-0030 canonical; removed “fulfillment 无 canonical” bullet), and this research. No code/test/ADR/other spec (incl. SPEC-0031) changed.

## 1. Discovery path

1. Read `docs/guides/spec-backfill.md` (§1–§6: module boundary/owner, ≤20 AC / ≤5-page guideline, AC decidable + check ref, unknown owner/expiry) and `docs/guides/spec-guide.md` §6 (one canonical per domain; change packet vs canonical; no self-approval).
2. Read `docs/services/fulfillment.md` and `docs/contracts.md` as navigation only; both are stale against the current code (see §3).
3. Read all `internal/services/fulfillment/*.go` (production and tests), `cmd/fulfillment/main.go` (+ tests), `migrations/fulfillment/*.sql`, the Fulfillment RPC/messages in `api/proto/mall/v1/mall.proto`, and relevant platform wiring (`config`, `outbox`, `events`, `consumer`, `metrics`).
4. Read the fulfillment-bearing clauses of SPEC-0001/0002/0018/0023/0028 and ADR-0005/0007 (+ Addendum AC-50/Addendum r0.4), ADR-0014, ADR-0026, and checked `docs/adr/README.md` for a fulfillment-specific ADR 0028 (none exists; see §4).
5. Drafted 20 ACs from actual tests + code oracles; recorded every untested/contradictory clause as a gap instead of claiming verification. All AC statuses are `未验证`, reviewer/date `—`.

## 2. Sources (authoritative inputs)

| Kind | Source | Used for |
|---|---|---|
| Code | `internal/services/fulfillment/service.go` | CreateShipment/Ship/Receive/ConfirmReceipt-adjacent loader, validation, group integrity, queries, read APIs |
| Code | `internal/services/fulfillment/delivery.go` | carrier registry, tracking, delivery evidence, receipts, auto-confirm jobs, disputes, carrier admin |
| Code | `internal/services/fulfillment/cancel_if_created.go` | CancelIfCreated matrix and CancelCreatedShipment |
| Code | `internal/services/fulfillment/consumer.go` | order.paid / order.settled auto-create |
| Code | `internal/services/fulfillment/admission_consumer.go` | refund_admitted consumer (PRE only) |
| Code | `internal/services/fulfillment/refund_consumer.go` | aftersale refund_requested consumer |
| Code | `internal/services/fulfillment/dispute_sla.go` | overdue gauge worker |
| Code | `internal/services/fulfillment/settlement_switch.go` | startup approval gate / mode matrix |
| Wiring | `cmd/fulfillment/main.go` | worker/consumer registration, gate order, exits 3/4, defaults |
| Proto | `api/proto/mall/v1/mall.proto` §FulfillmentService / messages | RPC and fields |
| Tests | `internal/services/fulfillment/*_test.go`, `cmd/fulfillment/main_test.go`, `internal/platform/config/settlement_switch_test.go`, `internal/integration/ac58_chain*.go` | candidate check refs |
| Migrations | `migrations/fulfillment/0001_init.sql` … `0011_switch_expiry_check.sql` | keys, columns, backfills, check constraints |
| Platform | `internal/platform/{outbox,events,consumer,config}` | outbox validation/retry, event registry, consumer retry/DLQ, switch env parsing |
| Docs | `docs/services/fulfillment.md`, `docs/contracts.md` | were stale during discovery (§3); updated 2026-12-20 |
| Spec | SPEC-0001 (historical, traceability only), SPEC-0002 (S5/S6/S20, AC-50/57/58/59), SPEC-0018 (§12 event matrix), SPEC-0023, SPEC-0028 | boundaries/ownership; their AC not copied |
| ADR | ADR-0005, ADR-0007 (+ Addenda), ADR-0014, ADR-0026, ADR-0042/0048 boundary refs | shipment/tracking/receipt/dispute design, switch, group dispute scope, refund ownership boundary |

## 3. As-is findings and drift (documentation is not authority)

### 3.1 `docs/services/fulfillment.md` vs code/migrations/tests

The doc is internally inconsistent and stale in many places:

| Doc claim (approx.) | Current evidence |
|---|---|
| only migration `0001_init.sql` listed | migrations exist through `0011_switch_expiry_check.sql` (with no `0008` file) |
| `Receive`: `SHIPPED→RECEIVED`; repeated `Receive` on `RECEIVED` idempotent | `service.go::Receive` always returns `FAILED_PRECONDITION`; receipt comes from ConfirmReceipt/auto-confirm/dispute. `receiveOutcome` remains only as unit-tested residue |
| `shipments` unique by `order_no` (`uk_shipments_order`), “Phase 1 one shipment per order / no split parcels” | `0003_group_shipments.sql` drops that key and adds `uk_shipments_order_group(order_no, fulfillment_group_no)`; code keys idempotency by order+group; multi-group lookup requires shipment_no when >1 |
| idempotency: existing shipment returned unchanged | new `CreateShipment` requires Order `GetOrder`; existing `CREATED` row can be updated (carrier/tracking/warehouse, version+1) when carrier/tracking is supplied; duplicate tracking → CONFLICT |
| no shipment cancellation | `CancelIfCreated` RPC (`CREATED→CANCELLED`, exception-aware) and `CancelCreatedShipment` (after-sale refund consumer) exist; status `CANCELLED` exists |
| no event consumption | durable consumers exist for `shop.order.paid.v1`, `shop.order.settled.v1`, `shop.order.refund_admitted.v1`, `shop.aftersale.refund_requested.v1` |
| “There are no integration tests”; unit tests cover pure parts only | multiple MySQL/NATS integration tests with `TEST_MYSQL_DSN`/`TEST_NATS_URL` skip guards (`delivery_integration_test.go`, `settlement_integration_test.go`, `review_consumer_integration_test.go`, `settlement_switch_integration_test.go`, `cancel_if_created_test.go`, etc.) |
| events: delivered appended when Receive commits | Receive retired; `shop.shipment.delivered.v1` is appended by `RecordTrackingEvent` on accepted carrier DELIVERED events; other events (tracked/exception/received/disputes) also exist |
| automatic shipment: operator assigns real carrier/tracking then calls Ship | with `CARRIER_REGISTRY_ENABLED`, empty carrier_code/tracking on CREATED makes Ship fail; the only current way to fill them is re-calling `CreateShipment` (which updates a CREATED row) — docs omit this update path |
| “The service is self-contained” / no order access | no cross-DB table access, but every CreateShipment requires `Order.GetOrder(Admin)` and Ship requires `AuthorizeShipment`; `orders==nil` fails closed in CreateShipment/ConfirmReceipt, but `OpenReceiptDispute` has no nil guard and panics (B5/G12) |
| schema listed only initial columns; says no `_cent` | 0004 adds carrier_code/track_status/shipped_at/delivered_at/delivery_source/exception_state/tracking_key and many delivery/dispute/carrier tables; no `_cent` columns remains true |
| no carrier API integration | still no outbound carrier API; but carrier registry CRUD, tracking ingestion and carrier audit exist (§3.3/§3.4) |

Non-conflicting doc statements that still match code: order_no/item validation and `INVALID_ARGUMENT`; duplicate SKU merge; one shipment per order+group; no DTM branch (plain local transactions); money not handled.

### 3.2 `docs/contracts.md` vs code

- Its shipment event required-field lists do not match runtime payloads/registry (e.g. it requires `confirmed_at_unix` for received, `track_status`/`occurred_at_unix` for tracked, `dispute_id` for opened; actual `trackingEventPayload` uses `occurred_at`, and `events/registry.go` only requires shipment_no/order_no + status/exception_type/source at minimum).
- It says Order consumes shipment created/shipped/**delivered**; actual `internal/services/order/consumer.go` binds created/shipped/**received** (delivered is not consumed for projection).
- It lists fulfillment consuming only `order.paid` and `aftersale.refund_requested`; code also consumes `order.settled` and `order.refund_admitted`.
- It describes `Fulfillment.Ship` calling AuthorizeShipment; code does that only for CREATED; repeated Ship on SHIPPED is an idempotent no-op without permit.
- It says the received payload carries `confirmed_at_unix`; current `trackingEventPayload` has no such field, and user-confirm/auto-confirm/rejected-dispute received payloads omit `fulfillment_group_no` (see G3).

### 3.3 SPEC-0001 / SPEC-0002 / SPEC-0018 / SPEC-0023 boundaries

- **SPEC-0001 is `historical`** (front matter + §17 “全部 AC 不再作为 current evidence”). Its §4.1 S6/S7/S8 ownership, §6.8 carrier/tracking/receipt rules, §7.4 state diagram are used for traceability only; no SPEC-0001 AC is copied into SPEC-0030.
- **SPEC-0002 fulfillment authority split — RESOLVED 2026-12-20 (human; G11 CLOSED)**: SPEC-0030 is the fulfillment canonical; SPEC-0002 keeps the Order-side S5 permit/refund admission/S20 etc. Its 7 fulfillment-specific old ACs (§15.2 AC-21 `有引用`, AC-22/35/37 `已验证`; §15.1 AC-57/58 `有引用`, AC-59 `未验证` before this change) are now `historical` (original check refs/evidence retained) with a top/§15.2 pointer and an AC supersession history table; §4.4 AC-48/§5.2/§5.6 `SHIPMENT_CANCELLED` clauses are annotated historical/superseded. Mapping (`spec.md` §4.1): AC-21→FULFILL-AC-07/20, AC-22→10/11, AC-35→07/10, AC-37→07 (display copy out of canonical scope), AC-57→06/10, AC-58→11, AC-59→06/10. `specs/README.md` now maps fulfillment → SPEC-0030 (approved 2026-12-20; 20 AC unverified). Current code still returns generic `FAILED_PRECONDITION` (no `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`/`SHIPMENT_CANCELLED`; G2); accepted as-is, fix is a separate change.
- **SPEC-0018** §12 says Order consumes `shop.shipment.created/shipped/received` and `order.settled` drives fulfillment; it also shows empty-group fallback to G1, which interacts with the missing `fulfillment_group_no` in received events (G3). Fulfillment does not own Order order/group lifecycle.
- **SPEC-0023** owns after-sale cases/refunds/returns; Fulfillment only consumes `shop.aftersale.refund_requested.v1` and never writes after-sale tables or amounts.
- **SPEC-0028** owns inventory reservations/release; Fulfillment does not touch inventory. ADR-0042 (multi-group refund release) and ADR-0048 (allocation as-is) are boundary/context only, not fulfillment behavior.

### 3.4 ADR 0028 check

`docs/adr/README.md` lists no `0028-*` file and `ls docs/adr` shows ADR 0026 then 0027 then 0030+. The requested set “至少 0005/0007/0026/0028” cannot include 0028: the available relevant ADRs are **0005, 0007 (+ AC-50 and r0.4 Addenda), 0014, 0026**, with ADR-0042/0048/SPEC-0002/0018 as boundary references. This is recorded rather than inventing a citation.

### 3.5 High-risk as-is details captured in the canonical

- `CreateShipment` requires Order `GetOrder(Admin)` **always** (even when the order has no fulfillment groups); missing/failing Order client is fail-closed (`UNAVAILABLE`). Existing `(order_no, group)` row can be mutated while CREATED by a retried CreateShipment; this is not a pure read.
- `RecordTrackingEvent` does not gate on `shipment.status`: DELIVERED can be recorded for CREATED/CANCELLED rows and writes `delivered_at`/evidence/T1 job. Exception state only goes `NONE→OPEN`; there is no API/worker to resolve/close `shipment_operation_cases`. **`track_status=DELIVERED` is terminal only for the rank field**: a new different-event-id DELIVERED still bumps `version`, overwrites `delivery_source` to `CARRIER_DELIVERED` (including a previous `USER_CONFIRM`), `INSERT IGNORE`s evidence, attempts the T1 upsert, and appends `delivered` (non-blocking correction; G16).
- Both `CancelIfCreated` and `CancelCreatedShipment` write status only: no version bump, no outbox event, no `shop.shipment.cancelled` topic. `CancelCreatedShipment` bypasses the exception_state/shipped_at guard used by `CancelIfCreated` (G5).
- Dispute `RESOLVED_REJECTED` `INSERT IGNORE`s a receipt and **unconditionally** appends `shop.shipment.received.v1` without checking `RowsAffected`; post-receipt REJECTED therefore emits a second received even though the receipt already exists (B3/G15). It does not change `shipments.status`/track_status/delivery fields (G4). `RESOLVED_UPHELD` never writes a receipt; both resolutions emit `dispute.resolved` with `fulfillment_group_no`.
- `ConfirmReceipt` idempotency is conditional: Order client, order ownership, CANCELLED, status and OPEN-dispute checks run before `INSERT IGNORE`; a post-receipt OPEN dispute, missing/failing Order client, or ownership mismatch makes a retry fail before the idempotent branch (B3/G15). `shipment_receipts` has no stored `PENDING` state; `loadShipment` derives `receipt_state=CONFIRMED` only from row presence, and there is no stored receipt-status column (non-blocking correction).
- `OpenReceiptDispute` has no `s.orders==nil` guard (unlike `ConfirmReceipt`): calling it without an Order client panics on nil `GetOrder`, not returns `UNAVAILABLE` (B5/G12). It checks the evidence window **before** looking up an existing OPEN dispute, so after the 24h/15d evidence window an existing OPEN dispute is no longer returned idempotently (non-blocking correction; G16).
- Auto-confirm **B1**: T7 `IN_TRANSIT`/`OUT_FOR_DELIVERY`, T7 `DELIVERED`/other track, T1 without valid `delivered_at`, and `!confirm || status != SHIPPED` update job CANCELLED then `return err` (nil) without `tx.Commit()`; deferred rollback leaves the job PENDING with its lease until expiry. Only missing-shipment/existing-receipt/OPEN-dispute and T1-not-yet-due branches commit; success commits DONE. `SPEC-0002 §15.2 AC-35` note already records this pre-existing defect. **B2**: the lease is not a fence (claim UPDATE has no lease/version predicate); a second worker that already selected the job can overwrite the lease and, after the first commits receipt/status/DONE, its receipt branch unconditionally sets job CANCELLED, so `DONE→CANCELLED` is possible; no focused two-worker MySQL test exists (G13).
- Auto-create **B6**: redelivery of `order.paid`/`order.settled` passes `Carrier="AUTO"` and, while the shipment is still CREATED, enters CreateShipment's existing-row update branch: carrier/warehouse are rewritten and `version+1` / `updated_at` change every delivery even though no second row or second created event appears. `RunOrderSettledConsumer` passes an empty queue, but `consumer.Subscribe` substitutes the durable name, so its effective queue=durable=`fulfillment-order-settled` (G14).
- `T7→T1` arbitration is unresolved: `upsertAutoConfirmJobTx` overwrites a still-PENDING job's reason and due when the reason differs (possible earlier due); SPEC-0002 §15.2 AC-35 note says ADR-0005 must decide (G16).
- `received` events from user confirm / auto-confirm / rejected dispute carry no `fulfillment_group_no`; Order defaults a missing group to G1 (G3). In-repo consumers are exactly: Order binds only `shop.shipment.created/shipped/received`; AfterSales binds only `shop.shipment.dispute.resolved.v1` (non-blocking boundary correction).
- `settlement_shadow_diffs` exists in schema but has no writer; `shadow` mode passes approval validation then exits 4 (T4.4 not delivered). `paid` is default; `settled` is gated by DB-clock approval checks; no hot switch.
- Error taxonomy is generic (`apperr` codes); no `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`, and no old SPEC-0002 `SHIPMENT_CANCELLED` (G2; old clause now superseded, G11 CLOSED).
- Carrier audit is not atomic with the carrier row write (Create/Update/SetStatus mutate carriers then insert `carrier_audit_logs` separately; an audit failure returns an error after the mutation already happened); `UpdateCarrier` does not require a non-empty name (G17). `ListTrackingEvents` rejects empty/whitespace `shipment_no` with `INVALID_ARGUMENT` (previously omitted).
- Dead/legacy schema: `shipment_events`, `shipment_change_logs` have no production writer (G7); `receiveOutcome` unit test remains although Receive is retired.

## 4. Verification performed (author-side)

- Before first writing: `git status --porcelain` clean (HEAD `19c2c0317ae0ae7f072915fb4236d5c0a077328e`), `specs/0030-fulfillment/` absent. After the review revision: our two files are the only files this author touched; another workstream's untracked `specs/0031-inventory-replay-warehouse/` exists and was not touched.
- Independent review (read-only), first draft: **FAIL** (6 blockers B1–B6 + non-blocking + AC assessment; full report `.tmp/review/FULFILLMENT-CANONICAL-01/REVIEW.md`, not committed). Revision addressed it; second review verdict CONDITIONAL-PASS (see header); a re-review was still required before human approval.
- AC reference script (author-side, after revision): parsed the AC table, 20 rows, **102** backticked refs checked; every referenced file exists; every `_test.go::TestName` has a matching `func TestName(`; every production `.go::Symbol` name exists in the file; all 20 statuses are `未验证` and all reviewer/date cells are `—`; no table row has extra unescaped `|` cells. Result: **PASS**. This checks existence only, not semantic coverage.
- Whitespace: `git diff --check` exits 0 (it does not inspect untracked files); additionally `git diff --no-index --check /dev/null <each new file>` produced no whitespace errors for both new files. Result: **PASS**.
- `go test ./internal/services/fulfillment ./cmd/fulfillment -count=1` with the docs' `GOCACHE/GOTMPDIR` settings: **not runnable in this sandbox**. Two attempts (default and `GOPROXY=off GOFLAGS=-mod=readonly`) failed at setup with `operation not permitted` writing Go module cache files under `/Users/lWoHvYe/go/pkg/mod/...`; no test result was produced. `TEST_MYSQL_DSN` and `TEST_NATS_URL` are unset in this environment, so MySQL/NATS integration tests would skip anyway. This is an environment limitation, not evidence that tests pass; the independent reviewer/lead must run the full suite (and opt-in MySQL/NATS tests) on a writable environment.
- No AC was set to `有引用`/`已验证`; only the reviewer may do that. After the 2026-12-20 human approval, all 20 SPEC-0030 ACs are still `未验证` with `—` reviewer/date.
- **Approval-time checks (2026-12-20, after all edits)**: `python3 scripts/governance_check.py --base 50e9937` → **PASS** (19 pre-existing ambiguous-basename WARNs, 0 FAIL); `python3 scripts/test_governance_check.py` → 13 tests OK; `git diff --check` → exit 0; `git diff --no-index --check /dev/null specs/0030-fulfillment/spec.md` and same for `research.md` → no whitespace errors. AC status scan: 0030 = 20 rows all `未验证` / `—`; 0002 = exactly the 7 fulfillment-specific status cells changed to `historical`, original check refs/evidence text intact. `specs/0031-inventory-replay-warehouse/` untouched.

Limits: the author did not run the MySQL/NATS integration suites; the reference check only confirms existence, not behavioral correctness.

## 5. Unknowns / human decisions

1. **B4 / G11 authority split & supersession — RESOLVED 2026-12-20 (human)**: human approved SPEC-0030 as fulfillment canonical and the §4.1 7-AC mapping; SPEC-0002 fulfillment-specific ACs/clauses are now `historical`/superseded with pointers and README updated. `SHIPMENT_CANCELLED` remains unimplemented (generic `FAILED_PRECONDITION`, G2) and is accepted as-is; fixing it is a separate change. Items 2–14 below remain open known gaps / separate-change decisions, recorded with owner lead / expiry 2026-12-31 in `spec.md` §8/§10 (not fixed by this release).
2. **B1/B2 auto-confirm acceptance vs fix**: accept as-is the lost CANCELLED updates (job remains PENDING with lease) and non-fencing lease / `DONE→CANCELLED` risk, or schedule a fix with a focused two-worker MySQL test; also decide `T7→T1` arbitration (SPEC-0002 §15.2 AC-35 note requires ADR-0005 decision).
3. **B3 / G4 dispute receipt-event semantics**: should `RESOLVED_REJECTED` emit `received` only when a receipt row is newly inserted and should it update `shipments.status` to RECEIVED? Current code unconditionally emits received and leaves status SHIPPED; post-receipt REJECTED can emit a second received. Also define ConfirmReceipt retry semantics when a post-receipt OPEN dispute exists.
4. **B5 nil Order client**: accept the panic as a high-risk as-is gap or fix with an error-path test (return `UNAVAILABLE` or equivalent).
5. **B6 auto-create redelivery**: accept the CREATED-row field/version rewrite on every order.paid/settled redelivery or make replay effect-idempotent; record effective settled queue=durable (`fulfillment-order-settled`).
6. **G3 received payload group**: add `fulfillment_group_no` to `shop.shipment.received.v1` from all three producers and/or make Order fail-closed on missing group for multi-group orders. Cross-service contract decision; affects SPEC-0002/0018/Order consumer; owner lead, needs human ruling.
7. **G5 cancellation path consistency**: should `CancelCreatedShipment` (aftersale consumer) use the same exception/shipped_at guard as `CancelIfCreated`? Should cancel paths write a shipment event/version? This changes cancellation behavior for existing clients/consumers.
8. **G7/G17 carrier/tracking governance & audit**: ADR-0005 §7.2 requires admin-only changes with a change_reason enum and `shipment_change_logs`; current only path is CreateShipment retry with no reason/operator/audit. Decide whether to implement an admin RPC/atomic audit and non-empty name validation or accept the as-is deviations (audit failure leaves the carrier row changed; Update accepts empty name).
9. **G8 shadow mode**: keep fail-closed exit 4 until T4.4 is built, or implement dual-consume/diff recording and wire `settlement_shadow_diffs`.
10. **G1/G2 docs errata**: sync `docs/services/fulfillment.md`, `docs/contracts.md` (event fields/consumers) and error taxonomy after canonical review/human approval; not modified in this change.
11. **G6 idempotency/state semantics**: whether `refund_admitted` should check `state=result`, whether `TRANSIENT_ERROR` should be retried (currently ACKed), whether `CancelIfCreated` should persist `refund_id`, and whether empty `carrier_code` should still enforce waybill uniqueness.
12. **G9 tracking order**: whether tracking events must require SHIPPED (currently no gate), and what operator path resolves/displays OPEN exception cases (no close/resolve API/worker).
13. **G16 remaining semantics**: late duplicate OPEN dispute after the evidence window currently returns window-expired instead of the same OPEN; a new DELIVERED after DELIVERED still bumps version/overwrites `delivery_source` (including USER_CONFIRM) and emits delivered; `receipt` has no stored PENDING. Decide whether these are fixed or accepted.
14. **ADR-0028**: not present in this repository; if the lead expected a specific ADR under that number, confirm whether it exists elsewhere/branch. This file cites no invented ADR.

## 6. Non-evidence / exclusions

- SPEC-0001 §17 historical AC rows (including shipment AC-20 etc.) are **not** current evidence and are not used as check refs.
- SPEC-0002/0018/0023/0028 ACs are not copied into this spec's AC table; only their ownership/event/consumer boundaries are referenced. SPEC-0002's 7 fulfillment-specific old ACs are now `historical`/superseded by SPEC-0030 (2026-12-20 human authority split); original text/evidence retained.
- `docs/services/fulfillment.md` and `docs/contracts.md` were **not** edited in this change (docs errata were completed 2026-12-20; G2 SHIPMENT_CANCELLED gap remains). `specs/README.md` was edited in the 2026-12-20 approval: canonical inventory registers fulfillment → SPEC-0030 and the old “fulfillment 无 canonical” bullet is removed.
- Nothing in `.tmp/**` was read as authority.
- `.tmp/review/FULFILLMENT-CANONICAL-01/REVIEW.md` was read in full for corrections; it is process material and is not copied into commit. Approval edits touched only `specs/0030-fulfillment/spec.md`, `specs/0030-fulfillment/research.md`, `specs/0002-payment-settlement-admission/spec.md` and `specs/README.md`; the untracked `specs/0031-inventory-replay-warehouse/` from another workstream was not touched.
