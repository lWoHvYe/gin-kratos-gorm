# Tasks: AI draft_cart 工具的执行时限与失败关闭

**Input**: Design documents from `/specs/0038-ai-draft-cart-timeout/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md), [checklists/requirements.md](./checklists/requirements.md)

**Tests**: Mandatory. New behavior is a tool timeout and fail-closed boundary; tests must prove the real `draft_cart` handler returns within the budget, does not publish on timeout and preserves the success path. No new browser/E2E environment is required because this change touches only the AI tool handler and its context behavior.

**Organization**: Tasks follow the spec user stories. US1 protects the normal draft path; US2 adds bounded failure across dependency waits; US3 verifies failed attempts are not confirmable and retry works. All implementation is confined to the AI draft tool and its tests; canonical Spec-0006 merge is Release-gated.

## Phase 1: Pre-Implementation Gates

- [x] T001 Run `/speckit-analyze` over SPEC-0038, plan, tasks and the code paths in `internal/services/ai/{cart_draft_tool,tools,context,cart_draft_store}.go`; fix cross-artifact inconsistencies before implementation. Record findings in `.tmp/review/AI-DRAFT-CART-TIMEOUT-01/ANALYZE.md` (not committed). **Completed: PASS; 8/8 FR and 5/5 SC covered; no unresolved CRITICAL/HIGH finding.**
- [x] T002 Obtain human approval of SPEC-0038 and the plan. Do not implement product code before this gate; do not self-approve. Record only actual human approval metadata. **Completed: human 2026-12-31 approved SPEC-0038 and the 5-second total tool budget.**

## Phase 2: Foundational (Blocking Prerequisites)

No schema, migration, configuration, new tool or rollout infrastructure is needed. The existing `toolTimeout` (5 seconds), `context.WithTimeout`, Eino tool handler, draft writer and draft sink are reused. T001 and T002 block all implementation below.

## Phase 3: User Story 1 - 正常购物车草案保持可用 (Priority: P1)

**Goal**: Preserve valid draft generation while adding the tool-level deadline. A normal request still returns one read-only, user-scoped, 10-minute draft and one confirmable draft proposal; existing validation behavior stays intact.

**Independent Test**: Run the existing valid/invalid/identity draft tests plus a success test that inspects the context deadline seen by the catalog/inventory/draft writer; assert the draft fields and draft sink count are unchanged and the tool's sub-context has a 5-second deadline when the parent has none.

### Tests for User Story 1

- [x] T003 [US1] Extend `internal/services/ai/cart_draft_tool_test.go` with a success-path test that records the context deadline observed by catalog/inventory/draft writer, asserts the tool adds a 5-second deadline when the parent has none, and verifies one read-only user-scoped draft plus one draft-sink publication; keep the existing valid/invalid/identity/stock tests green. (AI-DCT-01)
- [x] T004 [US1] Add a regression assertion in `internal/services/ai/cart_draft_tool_test.go` that non-timeout optional product-name lookup failure still returns the draft without a name, while the required item, price, stock and identity checks behave as before. (AI-DCT-01, AI-DCT-03)

### Implementation for User Story 1

- [x] T005 [US1] In `internal/services/ai/cart_draft_tool.go`, create the tool-level deadline at the start of the `draft_cart` handler using the existing `toolTimeout`, derive from the caller context so a shorter parent deadline wins, and preserve the successful return/save/publish sequence only when the context is still valid. Do not create a new timeout constant or config option. (AI-DCT-01)

**Checkpoint**: The normal success path and existing validations are unchanged, and the handler visibly uses a bounded child context.

---

## Phase 4: User Story 2 - 慢依赖不会让草案请求无限等待 (Priority: P1)

**Goal**: Every required lookup, optional name lookup and draft save is bounded by the same tool deadline; when the budget expires, the tool fails without success output, partial rows or a draft proposal.

**Independent Test**: Use context-aware blocking fakes at `GetSku`, `GetStock`, `GetProduct` and `CartDraftWriter.Save` with a short parent deadline; assert each call returns an error before/at the budget, no draft sink publication occurs, no success value is returned and no cart write path exists. Include a multi-line case where a later line blocks.

### Tests for User Story 2

- [x] T006 [US2] Add table-driven timeout tests in `internal/services/ai/cart_draft_tool_test.go` for required `GetSku` and `GetStock` blocking until their context is done; assert the tool fails within the budget and publishes no draft. Include a two-line case where the second SKU/stock lookup blocks after the first succeeds and assert no partial success. (AI-DCT-02)
- [x] T007 [US2] Add timeout tests in `internal/services/ai/cart_draft_tool_test.go` for an optional `GetProduct` lookup that blocks until deadline and for a blocking `CartDraftWriter.Save`; assert both fail with context timeout, publish no draft, and do not depend on a writer being present or on the optional error being ignored. (AI-DCT-02, AI-DCT-03)
- [x] T008 [US2] Add a regression test in `internal/services/ai/cart_draft_tool_test.go` that a deadline already expired before/after a successful save cannot return success or publish a draft; cover the context-check requirement independently of downstream clients. (AI-DCT-02, AI-DCT-03)

### Implementation for User Story 2

- [x] T009 [US2] Update `internal/services/ai/cart_draft_tool.go` so required client errors return immediately, a blocked optional `GetProduct` is not ignored once the context is expired, the context is checked before save, after save and before publish, and `publishActionDraft` is never called after an expired deadline; once a draft is published it is the success linearization point and must not be converted into an error by a later context check. Preserve the existing non-timeout optional-name fallback and metrics/error paths. (AI-DCT-02, AI-DCT-03)

**Checkpoint**: Stalled dependencies fail by the budget at every seam; no partial draft or draft proposal escapes.

---

## Phase 5: User Story 3 - 失败尝试不会被误认为可确认草案 (Priority: P2)

**Goal**: A timed-out attempt leaves no confirmable draft event, and after recovery a fresh retry can succeed with a new draft. Parent deadlines remain authoritative.

**Independent Test**: Attach a draft sink to a timed-out invocation and assert it has no draft/action; restore a healthy fake and invoke again to get a successful new draft with a new ID. Use a parent deadline shorter than the tool budget and assert the tool never extends it.

### Tests for User Story 3

- [x] T010 [US3] Add tests in `internal/services/ai/cart_draft_tool_test.go` for no draft-sink publication on timeout, a fresh retry after the fake dependency recovers that succeeds with a new draft ID, and a parent deadline shorter than 5 seconds that is honored rather than extended. (AI-DCT-04)

### Implementation for User Story 3

- [x] T011 [US3] Verify/fix `internal/services/ai/cart_draft_tool.go` so draft IDs remain per-attempt, timeout failures do not mutate shared draft-sink/action state, and retry creates a new independent attempt; do not add automatic retry, backoff or background cleanup. (AI-DCT-04)

**Checkpoint**: Failed attempts are non-confirmable, retries succeed after recovery, and no parent context is extended.

---

## Phase 6: Verification and Release Handoff

- [x] T012 Run `gofmt` on changed Go files, `go vet ./internal/services/ai`, `go test ./internal/services/ai` (including the new timeout/success tests), targeted `go test -race` for the new tests, and `git diff --check`; record actual command, exit and output in `.tmp/review/AI-DRAFT-CART-TIMEOUT-01/` (not committed). (AI-DCT-01..04)
- [x] T013 Run `/speckit-converge` against SPEC-0038, plan, tasks and implementation; append any remaining in-scope work or record `Converged`, then rerun affected checks. (AI-DCT-01..04)
- [x] T014 Run structural governance checks (`python3 scripts/test_governance_check.py`, `python3 scripts/governance_check.py --base <base>`), inspect the final diff for out-of-scope files, and hand the exact head to normal code review. Do not use Docs CI as proof that the timeout behavior works. (AI-DCT-01..04) **Completed: governance checks PASS; independent code/test review PASS at 1e73421; report `.tmp/review/AI-DRAFT-CART-TIMEOUT-01/CODE-REVIEW.md` (not committed).**
- [x] T015 After human Release/merge instruction only, merge the approved behavior into `specs/0006-ai-tools-hitl/spec.md`: update §3.1 and §9 (remove the draft_cart timeout gap), add `AI-DCT-01..04` to canonical AC, update the change delta result, and record the Release in SPEC-0038. Do not merge before instruction and do not mass-migrate historical Specs. (AI-DCT-01..04) **Completed 2026-12-31: SPEC-0006 v1.2.0 merged; Release `AI-DRAFT-CART-TIMEOUT-01-R1` recorded; no historical Specs mass-migrated.**
- [x] T016 After human merge instruction, submit only the scoped code/tests/spec artifacts for commit; keep `.tmp` evidence and review output uncommitted. **Completed 2026-12-31: scoped implementation and Release artifacts committed; `.tmp` review/evidence remains uncommitted.**

## Dependencies & Execution Order

- **T001 analyze → T002 human Spec approval** must complete before implementation (T003-T011).
- **US1** (T003-T005) establishes the bounded context and success regression; it is the MVP slice.
- **US2** (T006-T009) depends on T005's context boundary; T006/T007 touch the same test file, so run sequentially.
- **US3** (T010-T011) depends on T005 and T009; it validates failure/retry behavior.
- **Verification** (T012-T014) runs after implementation; T015/T016 wait for human Release/merge instruction.
- The real test seam is the `newDraftCartTool` handler and its context-aware fakes; no product code outside `internal/services/ai/cart_draft_tool.go` is planned. Existing tests are regression controls, not proof of the new timeout boundary.

## Parallel Opportunities

- T006 and T007 are separate test cases in the same file and should be authored sequentially by one author to avoid conflicts.
- Documentation/Release tasks T015/T016 are gated and not parallelizable with implementation.

## Implementation Strategy

1. Complete T001/T002 and keep the author handoff honest.
2. Implement US1 (bounded context + success tests) as the smallest working slice.
3. Add US2/US3 failure and retry tests, then adjust T009 only where tests expose a missing context/error check.
4. Converge, run focused/race tests and plain code review; leave canonical merge and Release to the human.
