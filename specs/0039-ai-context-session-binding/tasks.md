# Tasks: AI Chat 上下文会话绑定与历史隔离

**Input**: Design documents from `/specs/0039-ai-context-session-binding/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md), [checklists/requirements.md](./checklists/requirements.md), [ADR-0056](../../docs/adr/0056-ai-context-session-binding.md)

**Tests**: Mandatory. This change partitions security-sensitive model history and human selected high-risk review on 2026-12-31. Tests must use the real Chat entry and context verification path, assert exact model input/history scopes and zero failure side effects, and prove the session-partition seam with a real Redis store at the same head twice. Fake/in-memory results are supplementary, never a substitute when real Redis is unavailable. No new browser E2E is required because BFF/storefront/proto are unchanged.

**Organization**: Tasks follow the spec user stories. US1 delivers same-context continuity plus the minimal scope-aware storage. US2 locks cross-context/no-context isolation and unchanged Turn/Action behavior. US3 locks fail-closed validation, compatibility, upgrade/rollback, real Redis and concurrency behavior. Release/canonical merge remains a human gate.

## Phase 1: Pre-Implementation Gates

- [x] T001 Run `/speckit-analyze` over SPEC-0039, ADR-0056, plan, tasks and the code paths in `internal/services/ai/{service,chat_context,session,turn}.go`; fix cross-artifact inconsistencies before implementation. Record findings in `.tmp/review/AI-CONTEXT-SESSION-BIND-01/ANALYZE.md` (not committed). (AI-CSB-01..06) **Completed: PASS after remediating I1–I4; 16/16 FR/SC and 6/6 AC covered; no unresolved CRITICAL/HIGH finding.**
- [ ] T002 Obtain human approval of SPEC-0039, ADR-0056, this plan and the requirements-quality checklist, including confirmation of the risk classification. Do not implement product code before this gate; do not self-approve. Because human selected high-risk, obtain an independent PRE-REVIEW PASS before T003. On actual approval, update SPEC-0039 status/version, ADR-0056 status and clarify-decision rows, the ADR index row, and the plan's ADR note; do not mark Release. **Human approval received 2026-12-31 for SPEC-0039+ADR-0056+plan+checklist with explicit high-risk selection; 2027-01-01 human confirmed B1 revision (all old sessions are invalid for the new version and all new sessions use versioned namespaces) and the B3 canonical merge scope/partial AC-AIC-18 and AC-AIC-20 supersession. Independent PRE-REVIEW re-review is pending before T003.** (AI-CSB-01..06)

## Phase 2: User Story 1 - 同一记录的对话保持连续 (Priority: P1) 🎯 MVP

**Goal**: Give validated contextual customer Chat a server-derived model-history scope, so a follow-up on the same record keeps its own history and differs from another record's history.

**Independent Test**: Call the real `Service.Chat` entry with validated order/after-sale clients, a capturing agent and a scope-aware session store. Complete context A, switch to B and back to A; assert each model input contains only its own user/assistant messages and context snapshots never enter history. This fails with the current shared-base-session behavior before implementation.

### Tests for User Story 1

- [ ] T003 [US1] Add failing behavior tests in `internal/services/ai/service_context_session_test.go` using the real Chat entry, current-interface in-memory history store, validated context fakes and a capturing agent. Cover same-context follow-up continuity and A→B→A isolation, including that the second context B is a non-first context and cannot read A; capture the current red result before changing production signatures. Do not weaken assertions when adapting the store to the final internal scope type. (AI-CSB-01, AI-CSB-02)
- [ ] T004 [US1] Add `internal/services/ai/session_scope_test.go` unit tests for the new versioned keys: stable key for no-context/admin and context scopes; different user, client session, kind, ref and context-vs-no-context separation; unambiguous length-prefixed encoding for delimiter/control-like inputs and crafted/max-length session IDs; context and new base keys never overlap; no new key equals legacy `ai:sess:<uid>:<hash>`; legacy keys cannot be produced by the new scope functions; raw kind/ref strings do not appear in keys. Run them and record the expected compile/red failure. (AI-CSB-01, AI-CSB-02, AI-CSB-03, AI-CSB-06)

### Implementation for User Story 1

- [ ] T005 [US1] In `internal/services/ai/chat_context.go`, change `resolveChatContext` to return both the existing prompt and the verified `kind/ref` identity. Perform this only after the existing shape/ownership validation succeeds; preserve error mapping, 5s read budget, snapshot content and admin/no-context behavior. Update direct callers/tests in `chat_context_test.go`. (AI-CSB-03)
- [ ] T006 [US1] In `internal/services/ai/session.go`, add the internal `sessionScope` type, update `sessionStore.Load/Append` and memory/Redis implementations to accept it, and make every scope use a new versioned, domain-separated key namespace with a length-prefixed full SHA-256: no-context/admin and context key forms are distinct, and must never read or write legacy `ai:sess:<uid>:<hash>`. Retain the legacy key formula only as a test oracle if needed, never as a production lookup. Keep TTL, max 20 and Load/Append semantics unchanged; never put raw refs in keys/logs. (AI-CSB-01, AI-CSB-02, AI-CSB-04, AI-CSB-06)
- [ ] T007 [US1] In `internal/services/ai/service.go`, build a base scope from the normalized/truncated client `sessionID`, fill context kind/ref only after a successful non-admin `resolveChatContext`, and pass that scope to session Load and Append. Keep turn Acquire/Commit/Release, done markers, draft/action, preferences attribution, feedback, logs, SSE and IDs on the existing client `sessionID`; preserve the current validation/order/failure semantics and append-after-terminal-commit rule. Update required fake session-store signatures in `internal/services/ai/*_test.go` only as needed for compilation. (AI-CSB-01, AI-CSB-02, AI-CSB-05)
- [ ] T008 [US1] Rerun the US1 behavior and key tests at the exact new head; verify same-context history is continuous, A→B→A is isolated, and no context snapshot is stored. Record the red→green evidence in `.tmp/review/AI-CONTEXT-SESSION-BIND-01/`. (AI-CSB-01, AI-CSB-02)

## Phase 3: User Story 2 - 切换或移除上下文不会串用历史 (Priority: P1)

**Goal**: Make every context transition and no-context transition use its own history while preserving the existing Turn/Action and draft semantics.

**Independent Test**: Sequence the actual Chat entry through order A, order B, no context, order X as after-sale, and back to order A, using the same user/client session and scope-aware history store. Also verify a second same-session turn is still rejected by the existing active-turn lease while active.

### Tests for User Story 2

- [ ] T009 [US2] Extend `internal/services/ai/service_context_session_test.go` for all transitions: context→no-context, order/after-sale with the same ref, generic history not inherited by first contextual request, no-context history not written into contextual scope, returning to A still sees A's retained history, and different users with identical session/context never sharing history. Assert exact containing/non-containing history content and store scopes. Leave TTL/20-message expiry proof to the required real-Redis seam test in T013. (AI-CSB-02, AI-CSB-04)
- [ ] T010 [US2] Extend `internal/services/ai/service_context_session_test.go` for Turn/Action and lifecycle compatibility: same client session with a different context while a turn is active still returns the existing active-turn conflict with no session/model change; successful contextual turns still publish draft/action with unchanged IDs, no `draft` or history on failure, and existing draft confirmation by owner/turn still works. Add Chat-entry regression tests where session append returns an error after a successful turn: answer and `done` still deliver, the turn releases for a later request, no retry/rewrite/other-scope write occurs, and a warn is observable without changing the result; add an empty assistant-answer case that emits the existing error event, writes no history, publishes no draft and releases the turn. Reuse or extend existing turn/draft tests rather than duplicating their state machines. (AI-CSB-04, AI-CSB-05)

## Phase 4: User Story 3 - 失败关闭、兼容性与可控升级 (Priority: P2)

**Goal**: Prove invalid/unowned/failing context never reads or writes history or calls the model; context-free/admin/old-client request semantics remain; new versioned namespaces never read legacy base; TTL, rollback, key collisions and concurrency behave as specified.

**Independent Test**: Run negative context cases through Chat and assert the existing error classification, zero session loads/appends, zero model calls and no state change; compare legacy-base isolation and new-key separation; run the required real-Redis range/TTL/legacy seam and concurrent/race cases.

### Tests for User Story 3

- [ ] T011 [US3] Extend `internal/services/ai/chat_context_test.go` and `service_context_session_test.go` with invalid kind/ref, nonexistent, other-user, and dependency-failure cases. Assert the existing gRPC classification, no ref/existence leakage, zero session loads/appends and zero model calls, and no state change; make sure each case reaches context verification rather than being rejected by an earlier quota/turn guard. Retain the positive snapshot/PII checks. (AI-CSB-03)
- [ ] T012 [US3] Add compatibility tests for admin context ignored and context-free/old-client request semantics. Simulate pre-upgrade legacy base stores and assert the new version never reads legacy history through any path (context, no-context or admin); new no-context scope continues only within its own new namespace; new namespaces never read legacy base data. Include crafted/max-length/control session IDs, same-ref/different-kind cases, no raw kind/ref in generated keys, and captured logs/errors not echoing refs or internal scopes. In-memory coverage is supplemented by the real-Redis legacy preload in T013. (AI-CSB-03, AI-CSB-04, AI-CSB-06)
- [ ] T013 [US3] Implement and run the real-Redis seam tests in `internal/services/ai/session_redis_test.go` using the existing `redis-ai-turn-test` endpoint (`TEST_REDIS_ADDR=127.0.0.1:6380`). Preload legacy base histories (both context-free and mixed context) using the old exact key formula, then exercise the actual `Service.Chat` entry with `newSessionStore` over a real Redis client and a capturing agent: contextful/no-context/admin paths never read legacy base; new no-context scope itself continues; A→B→A and context/no-context do not cross-read/write; invalid/unowned/dependency-failed context leaves zero keys written and zero model calls; TTL remains 30 minutes and list length caps at 20; append-failure wrapper still delivers answer/done and does not corrupt other scopes; empty answer writes no history. Use unique per-run user/session IDs and clean only this test's keys. Run the real seam twice consecutively at the same head. If real Redis is unavailable, stop and obtain a written human waiver; do not skip and claim a pass. (AI-CSB-01, AI-CSB-02, AI-CSB-03, AI-CSB-04, AI-CSB-06)
- [ ] T014 [US3] Add targeted concurrency/race coverage in `internal/services/ai/service_context_session_test.go` using independent users/sessions/contexts with a thread-safe scope-aware store, plus the same-client-session active-turn conflict case. Assert no cross-scope reads/writes and run `go test -race` on the relevant tests including the real-Redis seam introduced by T013; rejected turns append nothing. (AI-CSB-02, AI-CSB-03, AI-CSB-05, AI-CSB-06)

## Phase 5: Polish, Validation and Human Gates

- [ ] T015 Update non-canonical design documentation after implementation is verified: `docs/ai-design.md` (the implemented context/session binding behavior and its limits). Do not update canonical SPEC-0007, `docs/ai-roadmap.md`, or mark Release before human instruction. (AI-CSB-01..06)
- [ ] T016 Run the full validation set at the final head: `gofmt` on changed Go files; `go vet ./internal/services/ai`; `go test ./internal/services/ai -count=1`; targeted and full `go test -race`; the real-Redis seam twice consecutively with the same `TEST_REDIS_ADDR`; `python3 scripts/test_governance_check.py`; `python3 scripts/governance_check.py --base <base>`; `make tmp-check`; `git diff --check`; scope audit with `git diff --name-only <base>..HEAD` confirming only `internal/services/ai`, Spec/ADR/plan/tasks/checklist/docs/Release files changed and 0 proto/BFF/frontend/tool/RPC/schema/migration/business-state files. Record actual commands/results and unavailability in `.tmp/review/AI-CONTEXT-SESSION-BIND-01/VERIFY.md` and logs (not committed). A real-Redis failure or absence blocks handoff unless human provides a written waiver; unit/fake/Docs CI does not substitute. (AI-CSB-01..06)
- [ ] T017 Run `/speckit-converge` against SPEC-0039, plan, tasks and the exact implementation; append any missing in-scope work or record `Converged`, then rerun affected checks. (AI-CSB-01..06)
- [ ] T018 After the high-risk PRE-REVIEW PASS (T002) and implementation, hand the exact head and base diff to an independent CODE-REVIEW. Record PASS/FAIL, blockers, validation limitations and unresolved risks in `.tmp/review/AI-CONTEXT-SESSION-BIND-01/`; no code/spec changes by the reviewer. (AI-CSB-01..06)
- [ ] T019 At human Release/merge instruction only, finalize the approved canonical delta in `specs/0007-ai-chat/spec.md`: update §3.1 (no-context request invariants vs versioned fresh session), §3.3 (new key form/old base unread), §3.4 (server-enforced context session scope; remove residual), §4.4 add AI-CSB-01..06, §4.1 add partial supersession history rows for AC-AIC-18 and AC-AIC-20 → AI-CSB-04/06 while preserving old AC text, §5 state ownership, §6 API compatibility note, §8 compatibility/rollback, and §9 known gaps; replace any pending mapping rows with the Release ID. Update `specs/README.md`, `docs/ai-design.md`, `docs/ai-roadmap.md` Phase 11 (server-side follow-up addressed, live caveats unchanged), and keep approved ADR-0056 status/index consistent; record the Release in SPEC-0039. Do not mass-migrate historical Specs. (AI-CSB-01..06)
- [ ] T020 After human merge/Release instruction, submit only scoped code/tests/spec/ADR/docs artifacts for commit; keep `.tmp` evidence uncommitted, then merge/push only with human authorization and clean `.tmp/review/AI-CONTEXT-SESSION-BIND-01/` after Release. (AI-CSB-01..06)

## Dependencies & Execution Order

- **Phase 1** T001–T002 is the human/risk gate. No product code before T002. Because human selected high-risk, T002 includes an independent PRE-REVIEW PASS before T003; T001 must finish before the human handoff.
- **Phase 2** T003–T008 is the MVP. T003/T004 are red tests; T005–T007 are implementation in dependency order (resolver identity, scoped store/key, Chat wiring); T008 verifies before US2.
- **Phase 3** T009–T010 depends on T008; they extend behavior coverage and must not require new production semantics beyond Phase 2.
- **Phase 4** T011–T014 depends on the wired Chat scope; T013 is required. If real Redis is unavailable, stop and obtain a written human waiver rather than recording a skip as success; fake/service/unit proof remains supplementary.
- **Phase 5** T015 depends on verified behavior; T016–T017 precede T018; T019–T020 wait for the human Release/merge instruction. T018 review must use the exact final head, not a moving branch tip.
- A single author modifies the same `service.go`/`session.go`/test files; `[P]` is intentionally not used for same-file work. US2/US3 tests should be sequential unless files are disjoint. T002 remains open until the high-risk PRE-REVIEW PASS is recorded.

## Implementation Strategy

1. T002 closes only after the independent high-risk PRE-REVIEW passes; human approval (including the B1 revision) is already recorded. Do not implement before that pass.
2. Implement the minimal US1 slice: resolver identity → scoped store/key → Chat wiring. Preserve all non-history semantics.
3. Lock cross-context/no-context and Turn/Action regressions in US2.
4. Prove failure/compatibility/legacy/Redis/concurrency in US3; do not call fake or skipped tests real-Redis proof.
5. Converge, run the full gates, get independent normal review, then wait for human Release/merge. Do not update canonical or main before that instruction.

## Notes

- No new tools, RPCs, proto fields, BFF/storefront changes, schema, migrations, long-term memory or Redis state types are in scope. If a task needs one, stop and revise Spec/ADR instead of expanding.
- The real-model live/UAT gaps in SPEC-0007 are not closed by this deterministic history-partition change; AI answer quality must not be claimed as verified.
- `.tmp/review/AI-CONTEXT-SESSION-BIND-01/` holds only temporary analysis/verification/review output and is cleaned after Release; it is never committed.
