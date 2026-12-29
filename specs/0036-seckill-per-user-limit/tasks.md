# Tasks: Seckill per_user_limit 单件合同

**Input**: Design documents from `/specs/0036-seckill-per-user-limit/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md), [research.md](./research.md), [data-model.md](./data-model.md), [contracts/per-user-limit.md](./contracts/per-user-limit.md), [quickstart.md](./quickstart.md)

**Tests**: Mandatory for this repository change. Write the new behavior tests first and confirm they fail for the intended reason before implementation. The qualification-uniqueness test in US2 is a regression control for existing behavior, so it may pass before the production change; do not present it as a red seam.

**Organization**: Tasks follow the three spec user stories. Shared server validation is delivered in US1; US3 reuses that predicate and therefore depends on US1. The single-item runtime invariant is already present and is protected by US2/US3 regression tests.

## Phase 1: Pre-Implementation Gates

- [x] T001 Run an independent PRE-REVIEW on the final SPEC-0036/ADR-0053/plan/tasks/analyze and the original code/tests; require no blockers before implementation. Retain the failed R1 report (`PRE-REVIEW.md`) and record the next revision round at `.tmp/review/SECKILL-PER-USER-LIMIT-01/PRE-REVIEW-R2.md` (or subsequent Rn), not committed. No test applies; governance gate per `docs/guides/high-risk-review.md`. **Completed: R1 FAIL retained; R2 PASS with no blocker.**
- [x] T002 Confirm human approval of SPEC-0036, ADR-0053 and the risk classification, and record the human's decision in the Spec/ADR metadata only after that approval. Do not self-approve. No test applies; governance gate. **Completed: human approved SPEC-0036 1.0.0, ADR-0053 and high-risk on 2026-12-30, including the narrowed READY/ACTIVE accept-only scope.**

## Phase 2: Foundational (Blocking Prerequisites)

No new shared infrastructure is required. The existing `newReconcileEnv` real MySQL migration + Redis harness is reused, and no schema/proto/event/auth/routing machinery is added. Both gates above block all implementation tasks below.

## Phase 3: User Story 1 - Admin 无法配置不存在的“每人多件” (Priority: P1) 🎯 MVP

**Goal**: Create/Update accept only `per_user_limit=1`; unsupported values return `InvalidArgument` with no side effects; the admin seckill form can only submit 1 and handles legacy DRAFT rows explicitly.

**Independent Test**: Real MySQL+Redis Create/Update with 0, -1, >1 and missing fields fails with InvalidArgument and leaves row/version/stock/Redis untouched; valid 1 still works; the mounted admin-web form always sends 1 and cannot save a legacy DRAFT without explicit acknowledgement.

### Tests for User Story 1 ⚠️

- [x] T003 [P] [US1] Write failing unit tests in `internal/services/seckill/service_test.go` for accepted 1 and rejected 0, -1, 2 and max int32; assert `apperr.CodeInvalidArgument`, the message contains `per_user_limit must be 1`, and validation precedence. Run `go test ./internal/services/seckill -run 'TestValidateFields' -count=1` and record the red result. (SECK-LIMIT-01)
- [x] T004 [P] [US1] Write failing real MySQL+Redis tests in `internal/services/seckill/per_user_limit_integration_test.go` for Create/Update non-1/missing values: no activity row/version change, no stock bucket/ledger, zero Inventory calls and zero Redis writes; an invalid value must win over duplicate campaign+sku or stale version; valid 1 and a legacy DRAFT corrected to 1 still follow existing semantics. Cite `data-model.md` `seckill_activities.per_user_limit` and `seckill_activities.version`. Add a package-local fail-closed env check (`TEST_REQUIRE_INTEGRATION=1` with missing `TEST_MYSQL_DSN`/`TEST_REDIS_ADDR` must fail, not skip) for all new tests in this file. Run with `TEST_REQUIRE_INTEGRATION=1`, the `seckill-limit` test DB and real Redis; record the red result. (SECK-LIMIT-01)
- [x] T005 [P] [US1] Write failing Vitest tests in `frontend/apps/admin-web/src/__tests__/seckillPerUserLimit.spec.ts` for: the mounted create form renders fixed read-only `1` and has **no editable `per_user_limit` control** (this must fail at HEAD; checking only the pre-existing default payload of 1 is insufficient); the fixed read-only display is present on edit; create/edit payload always `per_user_limit: 1`; edit legacy DRAFT shows the old value as unsupported and requires acknowledgement; unacknowledged legacy edit makes no update call; acknowledged edit sends 1 and the original version; non-legacy rows have no warning; list marks legacy rows; acknowledgement opened for legacy row A does not enable saving after closing and opening legacy row B or a create form. Mount the real `SeckillView.vue` with ElementPlus/Vue Query and mocked `adminApi`. Run and record the red result at HEAD. (SECK-LIMIT-02)

### Implementation for User Story 1

- [x] T006 [US1] Implement one package-local exact-1 predicate/error in `internal/services/seckill/service.go` and use it from `validateFields`, so Create and Update return `InvalidArgument` before any write. Do not change other field validation order, duplicate/DRAFT/version behavior, or proto types. Cite `data-model.md` `seckill_activities.per_user_limit`; keep `status`/`version` semantics from `data-model.md`. Run T003 and T004 to green. (SECK-LIMIT-01)
- [x] T007 [US1] Implement the seckill admin form changes in `frontend/apps/admin-web/src/views/promotions/SeckillView.vue`: remove the editable `per_user_limit` input, render fixed read-only 1, always send constant-1 create/update payload, show legacy warning + explicit acknowledgement, reset acknowledgement on every openCreate/openEdit and dialog close, keep original version on update, and mark legacy rows in the list. Do not modify promotion views or promotion API/types. Run T005 and `pnpm -C frontend/apps/admin-web typecheck`. (SECK-LIMIT-02; server authority remains T004/T006)

**Checkpoint**: US1 server and UI boundary tests are green; the legacy DRAFT correction path is available; no promotion file changed.

## Phase 4: User Story 2 - 顾客仍按每用户一个资格购买单件 (Priority: P1)

**Goal**: Preserve the existing runtime single-qualification/quantity-1 guarantee, including for a legacy ACTIVE activity with stored `per_user_limit=2`.

**Independent Test**: Concurrent and repeated `Reserve` for one user on a legacy ACTIVE=2 activity produces one qualification row and one Redis stock decrement; existing recovery/order/payment behavior remains green.

### Tests for User Story 2

- [x] T008 [US2] Add a real MySQL+Redis regression test in `internal/services/seckill/per_user_limit_integration_test.go` using an ACTIVE activity seeded with `per_user_limit=2` and real migrations: concurrent + repeated same-user `Reserve` produces exactly one `seckill_qualifications` row, one Redis stock decrement, and no extra qualification; no production code change is expected. Reuse the T004 fail-closed env check. Cite `data-model.md` `seckill_qualifications.activity_id`, `seckill_qualifications.user_id`, `seckill_qualifications.token_hash` and `seckill_activities.per_user_limit`. Run with `-race`; record the result (regression control, not a new red seam). (SECK-LIMIT-04)
- [x] T009 [US2] Run the existing seckill admission/worker/recovery/expiry suites (the relevant Makefile real-dependency selectors and the recovery cross-service suite) and record that single-item/order/recovery behavior is unchanged. No new production code. (SECK-LIMIT-04; regression evidence for SECK-LIMIT-03)

## Phase 5: User Story 3 - 历史非 1 配置可被发现而不会被静默改写 (Priority: P2)

**Goal**: A DRAFT with stored non-1 cannot publish; READY/ACTIVE legacy rows do not gain eligibility; the read-only audit lists every non-1 candidate and a human/operator can record accept (DRAFT repair only through normal update; no READY/ACTIVE in-place repair).

**Independent Test**: Seed DRAFT/ACTIVE rows with 2; real PublishActivity rejects the DRAFT before any Inventory/Redis/status side effect while DRAFT=1 and READY/ACTIVE legacy paths still work; the runbook audit query lists only non-1 rows without mutation; each candidate disposition is recorded by a human/operator; READY/ACTIVE have no supported in-place repair path.

### Tests for User Story 3

- [x] T010 [P] [US3] Write a failing real MySQL+Redis test in `internal/services/seckill/per_user_limit_integration_test.go` for the DRAFT publish gate: DRAFT legacy=2 -> `InvalidArgument`, status/version unchanged, zero Inventory allocate/release/hold calls, no Redis warmup keys; positive control DRAFT=1 publishes/warmup; READY/ACTIVE legacy=2 still follows the existing idempotent path. Reuse the T004 fail-closed env check. Run and record the red result. Cite `data-model.md` `seckill_activities.per_user_limit`, `seckill_activities.status`, `seckill_activities.version`. (SECK-LIMIT-03)
- [x] T011 [P] [US3] Write a real MySQL read-only audit test in `internal/services/seckill/per_user_limit_integration_test.go` that seeds DRAFT/ACTIVE non-1 and limit=1 rows, executes the runbook audit query (`per_user_limit <> 1`) and asserts only non-1 candidates are returned and no row is changed. Reuse the T004 fail-closed env check. This test may pass before implementation; it is the discoverability control for the audit. (SECK-LIMIT-03)

### Implementation for User Story 3

- [x] T012 [US3] Implement the `PublishActivity` DRAFT-only gate in `internal/services/seckill/service.go` using the exact-1 predicate from T006, placed after the existing status/end checks and before `AllocateSeckillStock`, status update, and warmup. Keep READY/ACTIVE legacy paths unchanged. Run T010 to green. (SECK-LIMIT-03)
- [x] T013 [US3] Write `docs/runbooks/seckill-per-user-limit.md` with the read-only audit query (consistent snapshot; count advisory if split), per-candidate disposition template, DRAFT correction-through-update procedure, READY/ACTIVE **accept-only** procedure with explicit prohibition on non-DRAFT SQL/version changes/`WarmupActivity` refresh (token HMAC + live Redis stock reasons), post-check and rollback; update `docs/runbooks/README.md`. Update the single-item note in `docs/seckill-design.md` so it no longer promises `per_user_limit>1`. No production test; T011 covers query behavior. (SECK-LIMIT-03; human disposition SECK-LIMIT-06)
- [x] T014 [US3] Verify DRAFT correction creates no publish/allocation side effect in T004/T007 and that a corrected DRAFT can publish only with value 1; record the cross-check (server + UI). For READY/ACTIVE, verify the runbook and code ownership provide no supported in-place repair; any repair request requires a separate approved Spec/ADR and must not be performed as an operator SQL or warmup step. (SECK-LIMIT-03/06)

**Checkpoint**: DRAFT non-1 publish is blocked before side effects; legacy rows remain inspectable/no-auto-rewrite; audit query and disposition procedure are ready for the Release gate.

## Phase 6: Polish & Cross-Cutting Concerns

- [x] T015 [P] Add the new `TestSeckillPerUserLimit` real MySQL+Redis suite and the `TestPromotionPerUserLimit` real MySQL pricing regression to the `Makefile` integration target (`seckill-limit` and `pricing-limit` test DBs, `TEST_REQUIRE_INTEGRATION=1`, `-race` where applicable), preserving existing integration lines. (SECK-LIMIT-03/04/05; CI gate)
- [x] T016 Run the full seckill package with real MySQL/Redis/NATS dependencies and the new suite twice on the same head; record outputs. Fix only defects in scope. (SECK-LIMIT-01..04)
- [x] T017 [P] Add a real MySQL pricing regression in `internal/services/pricing/promotion_per_user_limit_integration_test.go` proving `CreateCampaign`/`CreatePromotion` still accept and persist `per_user_limit` values other than 1, with its own fail-closed `TEST_REQUIRE_INTEGRATION` env check; run it with the `pricing-limit` DB, then run existing pricing, Inventory and seckill-recovery regressions and verify no promotion production/UI/API/type source changes and no schema/migration/proto/event changes. Cite `data-model.md` `promotion_campaigns.per_user_limit` and `promotion_rules.per_user_limit`. Record the exact base/head scope check. No promotion production code change. (SECK-LIMIT-05)
- [x] T018 [P] Run the full admin-web test suite and typecheck plus the quickstart commands; record outputs. (SECK-LIMIT-02/05)
- [x] T019 [P] Run `gofmt -l` on changed Go paths, `go vet` on the affected packages, `git diff --check` and `scripts/governance_check.py --base <base>`; record final output. No production test; quality gate.
- [x] T020 Prepare check refs/evidence and request an independent CODE-REVIEW with the exact base/head, tests, and original Spec/ADR/plan/tasks/analyze. Only the reviewer writes AC statuses/final review state; do not self-approve. Record at `.tmp/review/SECKILL-PER-USER-LIMIT-01/CODE-REVIEW.md` (not committed). (All SECK-LIMIT ACs) **Completed: independent CODE-REVIEW PASS, no blocker; reviewer final statuses transcribed: SECK-LIMIT-01..05 已验证, SECK-LIMIT-06 有引用.**
- [x] T021 At the human Release gate, obtain the release-target read-only audit result and per-candidate dispositions (`accept`; DRAFT-only `repair` via normal update; READY/ACTIVE in-place repair not in this change), or record the human's explicit waiver. Never turn a skipped audit into a passed one. (SECK-LIMIT-06) **Completed by human explicit waiver 2026-12-30: release-target audit was not executed; no per-candidate dispositions; `SECK-LIMIT-06` remains 有引用.**
- [x] T022 Only on human instruction, merge the change into `specs/0004-seckill/spec.md` (delta, AC supersession/history, §9 Gap 1, admin UI change record) and write the Release record; record evidence that all seckill instances have the new validation/DRAFT gate (or the explicit mixed-version limitation); keep `specs/0035` and `.tmp` out of scope. Record the final AC statuses from the reviewer/human. (All SECK-LIMIT ACs; human Release) **Completed 2026-12-30: SPEC-0004 v1.4.0 §3.1/§4.2/§4.4/§9/§10/§11/§13, AC-SECK-06/13 historical, Release `SECKILL-PER-USER-LIMIT-01-R1`; full-instance rollout evidence not author-verified and recorded as a limitation; admin UI change record retained in SPEC-0036.**
- [x] T023 On human instruction, prepare/commit only this change's scoped files (excluding parallel `specs/0035` and all `.tmp` review/evidence); do not push. No test; commit boundary per AGENTS §5. (All) **Completed: scoped commit of this change only; .tmp review/evidence and parallel specs/0035 excluded; no push.**

## Dependencies & Execution Order

### Phase Dependencies

- **T001 PRE-REVIEW and T002 human approval**: required before any implementation task (T006+). PRE-REVIEW may be run on the final proposal before T002, but implementation cannot start until both are complete.
- **US1 (T003-T007)**: starts after T001/T002. T003/T004/T005 are red tests; T006 depends on T003/T004; T007 depends on T005. T006 is the shared predicate that US3 uses.
- **US2 (T008-T009)**: starts after T001/T002; no production-code dependency on US1, but it shares the integration test file with US1/US3, so serialize file edits.
- **US3 (T010-T014)**: T010/T011 can be written after the gates; T012 depends on T006's predicate; T014 depends on T004/T007 and T012; T013 is documentation.
- **Polish (T015-T023)**: after US1-US3 implementation and tests. T020 CODE-REVIEW precedes T022 human Release. T021 is the separate human/operator gate (`SECK-LIMIT-06`) and may be waived explicitly; T022/T023 occur only on human instruction.

### Within Each User Story

- The new validation behavior: red unit + real-DB tests before T006; red UI tests before T007.
- The new publish behavior: red real-DB test before T012.
- US2 uniqueness is an existing behavior regression test, not a red-first new seam.
- Existing recovery/Inventory/pricing regressions are run after implementation; they are not replaced by unit/precheck tests.

### Parallel Opportunities

- T003, T004 and T005 touch separate files and can be prepared in parallel (single author should still run each red test before implementation).
- T010 and T011 are in the same new integration test file; do not edit that file concurrently with T004/T008.
- T013 (runbook/docs), T015 (Makefile), T017/T018/T019 (independent verification/promotion regression) touch different files or are read-only after implementation.
- Single-author WIP=1 remains the default: do not start a later story before the current gate/checkpoint is satisfied.

## Implementation Strategy

1. Complete the Pre-Implementation Gates (T001-T002). Do not implement while either gate is open.
2. Deliver US1 first as the MVP: server exact-1 validation + real-DB zero-side-effect tests + admin-web boundary. This closes the false-config write path.
3. Protect US2 immediately with the existing real-runtime uniqueness regression.
4. Add US3's DRAFT gate and audit/disposition runbook.
5. Run the full verification matrix, independent CODE-REVIEW, then human Release/target audit decision. Do not claim a target audit pass, do not self-mark ACs, and do not merge/commit beyond the human's instruction.

## Notes

- AC check refs remain author evidence until the independent reviewer writes final status. Expected statuses before Release are “未验证/有引用”, not “已验证”.
- `per_user_limit>1` is explicitly unsupported; do not add partial multi-item code or hidden flags.
- Promotion code/UI/tests, schema/proto/event/migrations, and unrelated `specs/0035` are out of scope.
