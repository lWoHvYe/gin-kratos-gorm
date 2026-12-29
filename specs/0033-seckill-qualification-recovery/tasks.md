# Tasks: Seckill 资格与订单归属恢复协议

**Input**: Design documents from `/specs/0033-seckill-qualification-recovery/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/qualification-recovery.md, quickstart.md, ADR-0052.

**Tests**: Required. 本项目高风险行为变更不做 test-optional；核心 seam 的测试先于实现，必须命中真实 gRPC/MySQL/Redis/NATS 边界并断言错误分类、状态不变、0 副作用、批量非首项、claim version fence 和 Inventory disposition。T031 是 post-implementation 的真实跨服务最终验证，不冒充 red-first。

## Phase 0: Pre-implementation gates

**Purpose**: 高风险流程门；本阶段通过前不得修改生产代码。

- [x] T001 Run `/speckit-analyze` against SPEC-0033/plan/tasks and resolve every finding upstream; after the read-only run, the author saves the analysis report/decisions in `.tmp/review/SECKILL-ORDER-RECOVERY-01/ANALYZE.md` (no code change). The first PRE-REVIEW found blockers; re-analysis must confirm the revised packet.
- [x] T002 Independent high-risk PRE-REVIEW PASS on the final Spec/ADR/plan/tasks/analyze report; reviewer writes `.tmp/review/SECKILL-ORDER-RECOVERY-01/PRE-REVIEW.md`; author must not edit the review (no code change). Every prior FAIL remains open until an independent re-review PASSes.
- [x] T003 Human approves SPEC-0033, ADR-0052 and the SPEC-0028 §3.3/INV-AC-11 pending disposition delta (approval recorded in the spec/ADR per project Release process); no implementation task may start before this gate.

---

## Phase 1: Setup (test infrastructure only)

**Purpose**: 给真实依赖测试补齐边界，不改变生产行为。

- [x] T004 [P] Extend the worker test harness in `internal/services/seckill/worker_integration_test.go` and `internal/services/seckill/worker_grpc_integration_test.go` with controlled `Order.GetOrder`/status, `Payment.ListOrderIntents`, blocked/late RPCs, and two-handler concurrency support, preserving the existing real-MySQL/Redis/JetStream env and fail-on-skip guard.
- [x] T005 [P] Add the shared recovery/expiry/consumer test harness (real MySQL/Redis/NATS, controlled Order/Payment/Inventory, blocked RPC, Inventory mapping states HELD/CONFIRMED/RELEASED/absent/unknown, orphan reservation+mapping, mapping-without-reservation, duplicate refs on a no-index fixture, lease-takeover, env guard, sequential DB lifecycle) in `internal/services/seckill/recovery_integration_test.go`.
- [x] T006 [P] Build the cross-service convergence test scaffold in `internal/integration/seckill_recovery_test.go` with disposable Seckill/Order/Inventory DBs using real Inventory migrations, real services (including the revised `ReleaseSeckillHold` disposition), real NATS/outbox, and a real gRPC Payment boundary for injected permanent failure (real Payment for paid path where feasible). Do not add assertions for behavior not yet implemented.
- [x] T007 [P] Add Makefile/test-infrastructure hooks for the new suites (`TestSeckillRecovery*`, Inventory `TestSeckillRelease*` disposition, consumer/DLQ/cross-service filters, `TEST_REQUIRE_INTEGRATION=1`) in `Makefile` without asserting failing behavior yet. This task only wires the future test targets.

**Checkpoint**: Test seams and CI wiring are ready; no production code changed.

---

## Phase 2: Foundational shared recovery helpers

**Goal**: 实现所有 story 共用的状态 claim、Order 权威读取、支付号读取、失败/补偿基础设施。

- [x] T008 [P] Write failing real-MySQL tests for `claimOrdering`, `claimExpiring`, the 60-second `EXPIRING` `updated_at` lease/retry, and conditional `EXPIRING` transitions in `internal/services/seckill/recovery_state_integration_test.go` (AC-01/05; ADR-0052 D1/D2/D4; data-model.md `seckill_qualifications.status`, `seckill_qualifications.version`, `seckill_qualifications.updated_at`, `seckill_qualifications.expires_at`, `seckill_qualifications.token_hash`).
- [x] T009 Implement the shared claim/conditional-transition helpers and state constants in `internal/services/seckill/recovery.go`; include `seckill_qualifications.status`, `version`, `token_hash`, `expires_at`, `updated_at` guards from data-model.md. Ensure `ORDERING` is excluded from expiry candidates; `EXPIRING` is expiry-owned (AC-01/05; ADR-0052 D1/D2).
- [x] T010 [P] Write failing controlled-gRPC/MySQL tests for Order existence resolution (`GetOrder` by deterministic order number; committed-primary NotFound vs timeout/Internal/read failure), Order-status → qualification projection, deterministic order number vs stored `order_no` mismatch, and Payment-number read (`ListOrderIntents`, best effort) in `internal/services/seckill/recovery_order_test.go` (AC-02/03/04; data-model.md `seckill_qualifications.order_no`, `seckill_qualifications.payment_no`).
- [x] T011 Implement the Order read, status projection, deterministic-order-number authority/mismatch handling, and payment-number helpers in `internal/services/seckill/recovery.go`; use existing `id.OrderForSeckill`, `Order.GetOrder` (committed primary), and `Payment.ListOrderIntents` only; never infer absent order from an empty local `order_no`. Use data-model.md `seckill_qualifications.order_no`, `seckill_qualifications.payment_no`, `orders.order_no`, `orders.status`, and `payment_intents.order_no`, `payment_intents.amount_cent`, `payment_intents.channel` (AC-02/03/04; ADR-0052 D2/D3).
- [x] T012 [P] Write failing worker tests for the split between DLQ publication and qualification transition: DLQ success may happen without `FAILED`, DLQ failure must not Term/mark state, `FAILED` must be stage/evidence/version-conditioned, and existing NAK/last-delivery requeue/timeout behavior remains, in `internal/services/seckill/worker_dlq_state_test.go` (AC-02/03/08; ADR-0052 D2/D3/D5; data-model.md `seckill_qualifications.status`, `seckill_qualifications.version`, `seckill_qualifications.order_no`).
- [x] T013 Refactor `deadLetter` and `failQualification` in `internal/services/seckill/worker.go` into publish-then-conditional-transition helpers (fail only for create-stage gRPC `InvalidArgument` + successful NotFound + evidence; keep state for every other/ambiguous error), preserving the 15s handler + 5s DLQ budgets, AckWait 30s, and last-delivery requeue (AC-01/02/03; ADR-0052 D2/D3/D5; data-model.md `seckill_qualifications.status`, `seckill_qualifications.version`).
- [x] T014 [P] Write failing Redis/MySQL tests for the error-returning idempotent compensation helper (token-specific, retry after partial failure, no double increment) in `internal/services/seckill/compensation_integration_test.go` (AC-05/06; ADR-0052 D4).
- [x] T015 Add the error-returning compensation helper in `internal/services/seckill/reserve.go` and route expiry/cancel paths through it without changing the admission script semantics (AC-05/06; ADR-0052 D4).

**Checkpoint**: Shared helpers are green; story behavior is still unimplemented.

---

## Phase 3: User Story 1 — 订单已创建但支付准备失败，资格不再错误过期 (P1)

**Goal**: Worker claims/owns `ORDERING`; order creation persists `order_no`; payment-preparation failure stays order-owned; expiry never releases order-owned state; reads never fabricate `EXPIRED`.

**Independent Test**: 真实 MySQL/Redis/JetStream + 真实 gRPC Payment failure: qualification stays `ORDERING` across expiry, then Order cancellation/paid projections converge; no `FAILED`/`EXPIRED` with an order; expired `ISSUED` remains stored `ISSUED` until expiry claims/completes.

- [x] T016 [P] [US1] Write failing worker seam tests for `CreateIntent` permanent failure after Order success (qualification `ORDERING`, DLQ, no `FAILED`/`EXPIRED`, no release), already-completed order status projection, `markOrdered` failure with an existing order, and cancellation cases: pre-existing `CANCELLED` at claim → conflict DLQ; `ORDERING` cancelled by Order authority → idempotent Redis compensation before `CANCELLED`/ACK, compensation failure retaining `ORDERING`, in `internal/services/seckill/worker_payment_failure_integration_test.go` (AC-01/03; ADR-0052 D1–D4).
- [x] T017 [US1] Implement the worker order/payment path in `internal/services/seckill/worker.go`: claim `ORDERING`, resume/idempotent `ORDERED`, persist `seckill_qualifications.order_no` before Payment, inspect an existing Order's terminal status, route Payment failures to DLQ with `ORDERING`, compensate Redis before recording a resolved `CANCELLED` and only then ACK, and repair any order-existing `FAILED` observed after order evidence (compensation failure keeps `ORDERING` retryable). Respect data-model.md `seckill_qualifications.order_no`, `seckill_qualifications.status`, `seckill_qualifications.payment_no`, unique `seckill_qualifications.activity_id`/`seckill_qualifications.user_id`. Update existing worker test expectations that change solely because claim now writes `ORDERING`; keep the pre-existing `CANCELLED` conflict negative assertion (AC-01/02/03; ADR-0052 D1–D4).
- [x] T018 [P] [US1] Write failing expiry tests in `internal/services/seckill/recovery_expiry_integration_test.go` and failing Inventory disposition tests in `internal/services/inventory/seckill_release_disposition_integration_test.go`: expired `ISSUED`/`FAILED` claims `EXPIRING` with 60s lease, claim version fence and 20s single-row budget; read paths return stored `ISSUED` (no synthesized `EXPIRED`); lease takeover/blocked RPC leaves `EXPIRING` and continues batch; Order lookup absent → read `seckill_activities.id/sku_id`, `ReleaseSeckillReservation` NotFound=no reservation, revised `ReleaseSeckillHold` proves no active/ambiguous mapping, then compensate+`EXPIRED`; Order pending → `ORDERING`/`order_no` and no release/Redis compensation; Order cancelled → Redis compensation succeeds before `CANCELLED`, no Inventory release; Order paid-like → `ORDERED`+payment_no (best effort), no release/compensation; lookup/release failure → retain `EXPIRING`. Inventory: production-schema tests use the real migration chain including the conditional `uk_seckill_order_ref`; a separate fixture without that index simulates the historical duplicate case. Under stock-row lock, read all ref mappings: exactly one RELEASED → success; zero mapping → release once and ledger; HELD/CONFIRMED (even with RELEASE_HOLD ledger) → Conflict with zero stock/ledger/mapping movement; unknown status → Conflict; two or more mappings (even if all RELEASED) → Conflict; mapping-without-reservation, reverse torn and duplicates → no silent `EXPIRED`; orphan reservation+mapping → one release; `ORDERING` never scanned; Worker does not process `EXPIRING`; batch non-first negative. Use data-model.md `seckill_qualifications.status`, `seckill_qualifications.version`, `seckill_qualifications.updated_at`, `seckill_activities.id`, `seckill_activities.sku_id`, `seckill_order_stock.activity_id`, `seckill_order_stock.ref_no`, `seckill_order_stock.order_no`, `seckill_order_stock.sku_id`, `seckill_order_stock.status`, `stock_reservations.order_no`, `stock_reservations.sku_id`, `stock_reservations.status` (AC-01/05; ADR-0052 D2/D4).
- [x] T019 [US1] Implement the new expiry flow in `internal/services/seckill/expiry.go`, remove read-time `EXPIRED` synthesis in `internal/services/seckill/reserve.go`/callers, and change `ReleaseSeckillHold` in `internal/services/inventory/seckill.go` to the new disposition: candidate query, 60s `EXPIRING` claim/lease with captured version, 20s per-row bounded context, Order authority read, conditional Order-owned projection, version-fenced final writes, CANCELLED Redis compensation, pending/paid no Redis compensation. For NotFound, read `seckill_activities.id/sku_id`, call `ReleaseSeckillReservation` (NotFound=no reservation; success=released/already RELEASED; Conflict/other=fail closed), then `ReleaseSeckillHold`: under the stock-row lock use an all-mapping query (no `LIMIT 1`, no reliance on `uk_seckill_order_ref`), mapping before ledger; exactly one RELEASED success, zero mapping releases by ledger, active/unknown/duplicate mappings return Conflict with zero stock/ledger/mapping change. Only after both succeed compensate and write `EXPIRED`. Update existing Inventory tests that expected a mapping no-op (including the concurrent release test) to expect Conflict with zero stock movement while retaining no-double-credit assertions. Use data-model.md `seckill_qualifications.status`, `seckill_qualifications.order_no`, `seckill_qualifications.payment_no`, `seckill_qualifications.expires_at`, `seckill_qualifications.updated_at`, `seckill_qualifications.version`, `seckill_qualifications.token_hash`, `seckill_activities.id`, `seckill_activities.sku_id`, `seckill_order_stock.activity_id`, `seckill_order_stock.ref_no`, `seckill_order_stock.order_no`, `seckill_order_stock.sku_id`, `seckill_order_stock.status`, `stock_reservations.order_no`, `stock_reservations.sku_id`, `stock_reservations.status` (AC-01/05; ADR-0052 D2/D4).

**Checkpoint**: US1 core state ownership/read authority is independently testable. Cancellation projection/Redis compensation and paid repair are required by US3 for the full user journey.

---

## Phase 4: User Story 2 — 订单结果不确定时不误判失败 (P1)

**Goal**: Only create-stage gRPC `InvalidArgument` + successful NotFound + evidence can produce `FAILED`; same-command Workers reuse idempotent Order/Payment and never race a `FAILED`; pre-existing legacy/external `FAILED`+Order is defensively repaired; order-success errors never `FAILED`; ambiguous/read failure stays `ORDERING`; `EXPIRED` is terminal.

- [x] T020 [P] [US2] Write failing tests for Order RPC failure stages: committed order + timeout/Internal → same order reused, no DLQ; real Order/Inventory contract test (invalid request) proves gRPC `InvalidArgument` occurs before any reservation/order write — using a recording Inventory boundary and DB counts, zero reservation/Order rows — and that this same request cannot coexist with a successful commit; a valid request through real Inventory returns no `InvalidArgument`; `InvalidArgument` + successful NotFound + evidence version → `FAILED`+DLQ; `InvalidArgument` + GetOrder found (legacy/external attempt) → persist deterministic `order_no`/project, never `FAILED`; `NotFound`/`FailedPrecondition`/`AlreadyExists`/`Unavailable`/`Internal`/`Unknown`/transient exhaustion/read failure (even with NotFound) → `ORDERING`+DLQ; CreateIntent/markOrdered NotFound/Forbidden/unknown/read failure → never `FAILED`; two concurrent handlers for the same valid command → one idempotent Order/Payment and no raced `FAILED`; post-admission activity/command immutability test (DRAFT-only SKU/price updates; admission/republisher/replay/requeue carry identical original fields); seeded legacy/external `FAILED`+Order → defensive repair, seeded `EXPIRED`+Order → no rewrite; duplicate/restarted handler no second order; use `internal/services/seckill/worker_order_recovery_integration_test.go` with real gRPC Order/Payment boundaries (AC-02; ADR-0052 D3/D4).
- [x] T021 [US2] Implement stage-scoped Order-error resolution and defensive legacy repair in `internal/services/seckill/worker.go`/`recovery.go`: only gRPC `InvalidArgument` from `CreateSeckillOrder` may enter the immediate Order-read/`FAILED` path, with successful NotFound, empty `order_no`, still `ORDERING` and unchanged evidence version; if GetOrder finds an Order after `InvalidArgument`, persist deterministic `order_no` and project, never `FAILED`; resolve all other create-stage outcomes at MaxDeliver into `ORDERING`/retry/DLQ, never `FAILED`; deterministic order number, committed-primary NotFound/error distinction; same-command concurrent handlers reuse idempotent Order/Payment and never write a raced `FAILED`; defensively repair a pre-existing legacy/external `FAILED`+Order to `ORDERING`/`ORDERED`/`CANCELLED`, never `EXPIRED`. Use data-model.md `seckill_qualifications.status`, `seckill_qualifications.order_no`, `seckill_qualifications.version` (AC-02; ADR-0052 D3/D4).
- [x] T022 [US2] Update the remaining existing worker regression tests/harness expectations after T021 and explicitly cover the known state changes: `TestSeckillWorkerMarkOrderedFailureRetriesInsteadOfAck` → `ORDERING` (claim happened; no longer `ISSUED`); `TestSeckillWorkerRemoteInternalErrorRetries` → `ORDERING` with incremented claim version; `TestSeckillWorkerDLQPublishFailureDoesNotTerm` → permanent `FailedPrecondition` stays `ORDERING` before/after DLQ, no `FAILED`; `TestSeckillWorkerDLQReplayRoundTrip` → drive the failure with real gRPC `InvalidArgument` or a seeded `FAILED`, then assert `FAILED→ORDERING` (no `ISSUED`) and final `ORDERED`; `TestSeckillWorkerLastDeliveryDLQFailureRequeues` → `ORDERING`; `TestSeckillWorkerRemoteInternalExhaustsRetries` → `ORDERING` (no `FAILED`). Keep `TestSeckillWorkerRemotePermanentErrorDoesNotRetry` with gRPC `InvalidArgument`→`FAILED`, `TestSeckillWorkerMarkOrderedConflictDeadLetters` keeping pre-existing `CANCELLED`, and the existing ACK/NAK/requeue/timeout negatives. Update all other fixtures that assert `ISSUED` after a Worker claim or `FAILED` from non-`InvalidArgument` causes (AC-01/02/08; ADR-0052 D1–D4).

**Checkpoint**: US1+US2 can be tested with absence/ambiguity/same-command concurrency branches and legacy defensive repair without weakening prior ACK/DLQ guarantees.

---

## Phase 5: User Story 3 — 已持久化订单号的支付成功与取消事件修复资格 (P1)

**Goal**: paid/cancelled projections match only persisted `order_no`; paid already-`ORDERED` is no-op; cancellation compensates Redis before state; Inventory remains sole stock releaser; empty-`order_no` recovery stays Worker/operator-owned.

- [x] T023 [P] [US3] Write failing real-NATS/MySQL/Redis consumer tests in `internal/services/seckill/recovery_consumers_nats_integration_test.go`: paid match/non-match/empty `order_no`/duplicate/terminal/`EXPIRING`, already-`ORDERED` true no-op (status/`payment_no`/version/`updated_at` unchanged), conflicting non-empty `payment_no` no overwrite; cancelled match/non-match/empty `order_no`, compensation before state, failure/redelivery retry, already-`CANCELLED` retry without rewrite, `EXPIRING`/terminal skip; malformed payload handling (AC-04/06; ADR-0052 D4).
- [x] T024 [US3] Add the idempotent `shop.order.paid.v1` consumer (durable `seckill-order-paid`) in `internal/services/seckill/consumer.go` and wire it in `cmd/seckill/main.go`; match only persisted `order_no`, update `ISSUED`/`ORDERING`/`FAILED` to `ORDERED` with event `payment_no` (no non-empty overwrite), make already-`ORDERED` a true no-op, skip `CANCELLED`/`EXPIRED`/`EXPIRING`; use data-model.md `seckill_qualifications.order_no`, `seckill_qualifications.status`, `seckill_qualifications.payment_no`, `seckill_qualifications.version` (AC-04; ADR-0052 D4).
- [x] T025 [US3] Extend `RunOrderCancelledConsumer` in `internal/services/seckill/consumer.go`: match only persisted `order_no`; skip `EXPIRED`/`EXPIRING`; for matching non-terminal rows restore the Redis admission mirror idempotently first, then conditionally set `CANCELLED`; for an already-`CANCELLED` row retry compensation without rewriting state; return compensation/database failure for durable retry; never release Inventory. Use data-model.md `seckill_qualifications.order_no`, `seckill_qualifications.status`, and the token-specific compensation contract (AC-06; ADR-0052 D4).

**Checkpoint**: Event-driven convergence is testable independently of worker retries; empty-`order_no` rows are explicitly not event-repaired.

---

## Phase 6: User Story 4 — 安全 replay、历史保护与可观测性 (P2)

**Goal**: Operator replay `FAILED→ORDERING` without `ISSUED`; publish failure retryable; stale observability distinguishes `order_no` presence; release-target audit covers terminal/orphan candidates; cross-service convergence proven.

- [x] T026 [P] [US4] Write failing real-JetStream DLQ tests in `internal/services/seckill/recovery_dlq_integration_test.go`: `FAILED→ORDERING` (no `ISSUED`), `ORDERING` unchanged, legacy `ISSUED` + every other status skipped (0 publish/0 state or version change, DLQ retained), `EXPIRING` skipped, publish failure leaves `ORDERING`+DLQ and a later replay completes, fresh publish not deduped by the admission `Nats-Msg-Id`, delete only after publish, batch non-first skip/guard with zero unintended effects (AC-07; ADR-0052 D5).
- [x] T027 [US4] Implement the replay/publish changes in `internal/services/seckill/dlq.go` and `internal/services/seckill/publish.go`: accept only `FAILED`/`ORDERING`; conditional `FAILED→ORDERING`; explicitly skip every other status including legacy `ISSUED`, with zero publish/state change and DLQ retention; write-before-publish and publish-failure retention; no-dedupe fresh publish; delete-after-publish; use data-model.md `seckill_qualifications.status`, `seckill_qualifications.version`, `seckill_qualifications.updated_at` (AC-07; ADR-0052 D5).
- [x] T028 [P] [US4] Write failing tests for stale `ORDERING`/`EXPIRING` detection thresholds and `order_no`-presence distinction in `internal/services/seckill/recovery_observability_test.go`; no test may assert automatic release; include a documented read-only operator query covering empty `order_no` (AC-09; ADR-0052 D6).
- [x] T029 [US4] Implement the required stale-state gauge/scan `mall_seckill_qualification_stale{status,order_no_present}` with `ORDERING` >5m / `EXPIRING` >2m thresholds in `internal/services/seckill/expiry.go` and `internal/platform/metrics/metrics.go`; do not auto-release or ACK; add operator-facing log/query evidence; use data-model.md `seckill_qualifications.status`, `seckill_qualifications.updated_at`, `seckill_qualifications.order_no` (AC-09; ADR-0052 D6).
- [x] T030 [US4] Write `docs/runbooks/seckill-qualification-recovery.md`: read-only audit queries for legacy `EXPIRED`+order, legacy `CANCELLED` (compensation evidence), legacy `ISSUED`+DLQ, orphan Inventory mapping/no Order, duplicate `(activity_id, ref_no)` mappings, unknown mapping status, and whether `uk_seckill_order_ref` exists; `ReleaseSeckillHold` all-mapping dispositions incl. mapping-without-reservation/duplicate/unknown; `ORDERING`+empty-`order_no` deterministic lookup/repair/replay steps; DLQ replay; full seckill-binary drain and old Order RPC quiescence; Inventory-before-seckill deployment order and rollback rules; trusted-operator boundary: only requeue original stored commands, never edit payloads, direct NATS/DB/DLQ mutation is an incident/audit case; per-candidate human accept/repair evidence. No code test required (FR-012/AC-09/AC-10).
- [x] T031 [US4] Complete `internal/integration/seckill_recovery_test.go`: real Order/Inventory/Seckill services (including the revised `ReleaseSeckillHold` disposition), a real gRPC Payment boundary (permanent failure injected; paid path real where feasible), real outbox/NATS, `Order.RunExpiry`, Seckill expiry/worker restart, two idempotent Workers for the same command; assert final Order `CANCELLED`/paid, qualification states, exactly-once Inventory release, orphan mapping cleanup, mapping-without-reservation/duplicate/unknown mapping not expired, Redis mirror compensation, no duplicate order/payment, empty-`order_no` recovery via Worker/replay/operator, no new-protocol Order-existing `FAILED`/`EXPIRED`, defensive legacy `FAILED`+Order repair, and legacy `EXPIRED`+Order not resurrected (AC-08; ADR-0052 D3/D4). **This is final post-implementation E2E, not a red-first core seam.**

**Checkpoint**: All user stories have real-seam evidence; no historical terminal auto-resurrection.

---

## Phase 7: CI wiring, verification, and handoff

- [x] T032 [US4] Update `Makefile` (and CI invocation if needed) so the new recovery/consumer/DLQ/cross-service suites and the Inventory `TestSeckillRelease*` disposition suite run with `TEST_REQUIRE_INTEGRATION=1` alongside the existing worker target; verify a skip cannot pass, and include the new filters/commands in the evidence. No production behavior change (AC-08/09; SC-005).
- [x] T033 Update `docs/seckill-design.md` with the implemented ORDERING/EXPIRING ownership, read-authority rule, `InvalidArgument`-only failure and legacy defensive repair, event projections, replay, Inventory disposition, and audit/rollout contract; no new normative AC (FR-013/FR-014; ADR-0052).
- [x] T034 Run full verification: `gofmt -l cmd internal api/gen`, `go vet ./...`, `go test ./...`, new recovery suites and real Order/Inventory contract/disposition suites (real migrations + no-index duplicate fixture) twice on the same head, targeted `-race` named by suite, cross-service convergence twice, `git diff --check`, `governance_check.py`; execute the T030 read-only audit against the release target (including duplicate refs and `uk_seckill_order_ref` presence) and record T001/T002/analysis evidence in `.tmp/review/SECKILL-ORDER-RECOVERY-01/`. Check required env and no skipped tests (AC-08/09/10; SC-005/006). **Human 2026-12-30 explicitly waived the release-target audit; local verification completed and the waiver is recorded in the canonical Release records. This task is closed with that explicit waiver, not by claiming the audit passed.**
- [x] T035 Prepare check refs/evidence and hand off for independent CODE-REVIEW and human Release; include T030 audit results (including duplicate refs/index and per-candidate human sign-off), a SPEC-0004 delta-merge/AC history proposal for affected AC-SECK-08/09/10/12, and a SPEC-0028 §3.3/INV-AC-11 disposition merge proposal that also updates the canonical statement that `ReleaseSeckillReservation` is called only by Order, plus `supersedes`/superseded_by history pointers for both canonical specs; author must not set AC status/Release (see `docs/guides/high-risk-review.md`). No code behavior change from this task. **Human 2026-12-30 directed completion of the remaining Release steps; the target audit is waived, CODE-REVIEW R2 PASS is recorded, canonical SPEC-0004/SPEC-0028 Release records are written, and `SECK-REC-10` remains `有引用`.**

---

## Dependencies & Execution Order

- **Gate (Phase 0)** blocks every implementation task. T001 → T002 → T003. The prior PRE-REVIEW FAIL must be closed by re-review PASS; A T003 approval does not waive blockers.
- **Setup (Phase 1)** T004/T005/T006/T007 can run in parallel; they block their test suites/CI.
- **Foundational (Phase 2)** T008→T009, T010→T011, T012→T013, T014→T015; the four chains are mostly independent but T017/T019/T024/T025 depend on T009/T011/T013/T015.
- **US1 (Phase 3)** T016→T017; T018→T019. T017 depends on T009/T011/T013; T019 depends on T009/T011/T015 and removes read-time synthesis in reserve.go.
- **US2 (Phase 4)** T020→T021; T022 depends on T017/T021. Same-command concurrency and real Order contract tests require the T004/T006 harness.
- **US3 (Phase 5)** T023→T024/T025; can begin after foundational + T015. US3 is required for full US1 convergence (order cancellation/paid events).
- **US4 (Phase 6)** T026→T027; T028→T029; T030; T031 depends on T004/T005/T006/T017/T019/T021/T024/T025/T027 and T029 for gauge evidence; T031 is the full AC-08 gate.
- **CI/verification (Phase 7)** T032 after implementation; T033 docs; T034 after all; T035 final handoff.
- **Critical path**: T008/T009 → T016/T017 or T018/T019 → T020/T021 → T023/T024/T025 → T026/T027 → T029/T031 → T032/T034/T035.

## Parallel Opportunities

- Phase 1 test-infrastructure tasks T004/T005/T006/T007 are independent files/workstreams.
- Phase 2 helper test/code pairs: T008/T010/T012/T014 are different files and can be authored in parallel; implementation tasks T009/T011/T013/T015 touch different files except worker.go T013 (single).
- US2 and US3 can proceed after foundational; US4 replay/observability can proceed after foundational, but the AC-08 convergence test waits for US1–US3 and orphan/empty-order test seams.
- True parallel work stops at `worker.go` (T017/T021), `reserve.go` (T019), and shared test harness edits; serialize those file edits.

## Implementation Strategy

1. Do Phase 0 gates and Phase 1 tests first; no production change before human approval.
2. Complete foundational helpers; then US1 as the core ownership/read-authority MVP (T016–T019).
3. Add deterministic failure and defensive legacy repair (US2), then event projections (US3).
4. Add replay/observability/runbook/CI wiring (US4 + T032), then real cross-service convergence and full verification.
5. Stop after independent CODE-REVIEW/human Release handoff; do not self-approve ACs or Release.

## Notes

- Tests are mandatory; core seams T008–T029 are red-first; T031/T034 are final verification, not red-first.
- Do not weaken existing `TestSeckillWorker*` ACK/DLQ/requeue assertions; update expected states only as the new contract explicitly requires.
- No new table/column/proto/event format; `EXPIRING` uses existing `status VARCHAR`, 20s per-row budget < 60s lease, and `updated_at` is the lease clock.
- Existing terminal/orphan history is audited on the release target and never auto-resurrected; full seckill binary must be drained before old/new mixing.
- This change does not include `per_user_limit=1`, payment channel, WAF/HA, or Redis reconciliation policy changes.
