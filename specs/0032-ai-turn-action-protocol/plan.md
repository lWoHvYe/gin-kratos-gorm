# Implementation Plan: AI Turn 与 turn-scoped Action 协议（P3-1 v1）

**Branch**: `0032-ai-turn-action-protocol` | **Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/0032-ai-turn-action-protocol/spec.md`

## Summary

给现有 AI Chat 增加 server-issued turn identity、每 `(user, session)` 单活跃 lease、成功/取消/失败生命周期；把现有客户 `draft_cart` 与 admin campaign HITL 草案绑定到产生它们的成功 turn。Cart 继续通过既有 gateway confirm→Cart RPC 写入；admin campaign 必须从同一 admin Chat turn 的 `draft_campaign` Action 经 Start 打开现有 HITL checkpoint，再走既有 Check/Resume/Abort 与 promotion 写入。只新增 Redis 协议状态，不新增 DB schema、migration、业务事件或 AI 写工具；旧无绑定草案/checkpoint fail-closed。

## Technical Context

**Language/Version**: Go 1.27.0（toolchain go1.27.5）；Protocol Buffers / gRPC；Redis（go-redis）；Vue/TS admin Chat UI（Vue/Vite/Pinia，沿用现有包）；不新增第三方依赖
**Primary Dependencies**: `internal/services/ai`（Chat、ADK、cart draft store、HITL）、`internal/platform/bff/aistream.go`、`api/proto/mall/v1/mall.proto`、generated `api/gen/mall/v1`、`internal/services/admin`、`internal/platform/auth`、现有 Redis
**Storage**: Redis only：turn active lease/done marker、cart draft record 的新 `turn_id`、campaign action record；无 MySQL migration/新表/新列
**Testing**: real Redis integration tests（`TEST_REDIS_ADDR`，AI 包）；fake agent/blocking stream；admin BFF httptest/fake client；gateway cart confirm tests；`-race`；`go test ./...`、`make proto-guard`、`governance_check.py`
**Target Platform**: Linux server (Go services) + macOS local test；BFF-admin/gateway SSE；admin campaign direct gRPC caller
**Project Type**: Backend services / gRPC-streaming API / SSE BFF；admin campaign HITL API
**Performance Goals**: no new quantified perf target；one Redis lease/marker operation per accepted Chat, plus existing action-store reads; no DB round-trip added
**Constraints**: 不得扩大 AI 写入权限；旧 unbound 记录 fail-closed；新字段 additive；无 schema/migration/新事件类型；不得改变 HITL 既有状态机语义；旧 Chat 客户端成功路径仍可用
**Scale/Scope**: one accepted Chat turn per user/session; existing Redis TTL model; no queue/worker/backfill. 本 change 包含 admin-web 的新 AI Chat 页面：管理员可在该页取得 campaign draft action 并接既有 HITL Start/确认/Abort；旧 `CampaignDraftView` 的直接 Start 入口禁用/提示，不能绕过 turn 校验。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Spec 是契约**：SPEC-0032 已写 Change delta、clarify 决定、AC；受影响 canonical 是 SPEC-0006 §3.1–§3.3 / §6 与 SPEC-0007 §3–§6；不替代旧 AC，仅添加新约束。
- **状态唯一 writer**：AI 服务是 turn/action 元数据的唯一 writer；Cart writer 仍是 Cart／gateway confirm；promotion 写入仍是 admin BFF 之后的 promotion 服务；无新 writer。
- **人类决定**：Spec/ADR/human gate 后才能实施；独立 PRE-REVIEW、CODE-REVIEW；最终 Release 由 human 写。
- **接口/数据版本化**：只加 additive protobuf 字段（`turn_id`/`action_id`/`action_type` 与 Start 的 `turn_id`/`action_id`）；无 DB schema。ADR-0050 记录机制与失败回滚。
- **AI 安全**：不新增 AI 写工具/写 RPC；仍为 draft→人工确认→BFF/服务写；身份来自服务端；mesh allowlist 不变；AI 故障不阻断浏览/下单/支付。
- **测试真实性**：核心 seam 用真实 Redis 的 Chat turn 租约/动作记录/确认失败路径；先红后实现；并发/负例/race 与两次同 head real-Redis E2E 必跑；不以 unit-only 假绿。
- **工程边界**：只改 AI turn/action、既有 AI draft/HITL、对应 BFF/Proto/生成物与测试；不重构无关 AI/RAG 功能；无 WIP/时间 box 等字段进入 plan。

**Post-Design re-check**: PASS — D1/D2 用现有 Redis 与 TTL，不新增持久 schema；D3/admin Start 只复用 exact stored draft，不绕过校验；D4/D5 保留旧业务写方与只读 allowlist；无未解决 clarifications。

## Project Structure

### Documentation (this feature)

```text
specs/0032-ai-turn-action-protocol/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/ai-turn-action.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
api/proto/mall/v1/mall.proto                 # additive AIChatEvent + StartCampaignDraftRequest fields
api/gen/mall/v1/mall.pb.go                   # regenerated
api/gen/mall/v1/mall_grpc.pb.go              # regenerated
internal/services/ai/turn.go                 # new turn lease/done store (Redis)
internal/services/ai/turn_action.go          # new campaign action record/store helpers
internal/services/ai/context.go              # turn id / action sink context plumbing
internal/services/ai/service.go              # Chat acquire/release/turn id/done/events/action
internal/services/ai/session.go              # only prerequisite/session key reuse if needed
internal/services/ai/cart_draft_store.go     # stored draft turn_id, confirm requires done marker
internal/services/ai/cart_draft_tool.go      # publish cart action with ID/type
internal/services/ai/tools.go                # draft_campaign publishes campaign action, no write tools
internal/services/ai/adk_hitl.go             # Start only from exact admin Chat action; checkpoint binding
internal/platform/bff/aistream.go            # serialize turn_id/action_id/action_type in SSE
internal/services/admin/ai_hitl.go           # Start request fields; no legacy fallback
internal/services/admin/ai_hitl_test.go      # Start routing/bind/negative tests
internal/services/admin/router_test.go       # if generated body/contract requires
internal/services/gateway/cart_draft_test.go # existing confirm + new turn-bound failure tests if needed
docs/openapi/admin.yaml                      # Start request body fields documented
frontend/packages/api/src/generated/admin.ts # regenerated client type; small client.ts type update if required
frontend/apps/admin-web/src/views/promotions/CampaignDraftView.vue # disable old direct Start path / fail-closed message
frontend/apps/admin-web/src/views/ai/AiChatView.vue      # new admin Chat UI + campaign action confirmation flow
frontend/apps/admin-web/src/router/index.ts             # /ai/chat route
frontend/apps/admin-web/src/layouts/AdminLayout.vue    # AI 助手 menu entry
frontend/packages/api/src/client.ts                     # admin Chat stream helper/typing
docs/ai-design.md                            # turn/action protocol note (no duplicate spec)
docs/roadmap-status.md / docs/open-work.md   # P3-1 status after Release if accepted
```

A new admin Chat UI is part of this change (human Spec/ADR gate): a Vue page under `frontend/apps/admin-web/src/views/ai/` consumes the existing admin `/api/admin/v1/ai/chat` SSE, displays text/tool/campaign draft action, and calls the existing Start/confirm/abort routes with the same turn_id/action_id. The old `CampaignDraftView` ADK direct-Start path is disabled or changed to an explicit instruction to use the AI assistant, not left calling an invalid Start. Its manually entered preview/save path remains.

## Design

### D1 — Turn identity, single-flight, fencing and cancellation

- `AIChat` validates existing input/limits first, then acquires an active lease for `(user_id, session_id)` before breaker/usage/limiter/model. Lease value is the server-generated opaque `turn_id`; `SET NX` with TTL = `s.cfg.Timeout + 5s`; Redis connection error → `UNAVAILABLE`, before any model/tool call.
- Use a small `turnStore` interface (Redis implementation plus test double). `NewService` wires the Redis implementation. `New`/service constructions without a store fail closed on Chat; existing `newTestService` helpers must install a harness store explicitly. Never skip leasing on nil cache or rely on SKIP-green tests. Ordinary service tests remain able to cover old Chat semantics.
- Normal/error/cancel/timeout paths release the lease with compare-and-delete. Release uses a fresh short-timeout background context, never the already-canceled stream context; if release fails, TTL is the only fallback. A stale turn cannot delete a newer turn's lease.
- **Terminal commit:** after a non-empty answer and with the request not already canceled, run an atomic Redis compare-and-set: if active lease still equals this turn id, set done marker (owner/session/admin; TTL ≥30m). If the lease was lost/replaced, do not append history, set done, expose confirmable action or send success; return `ABORTED`/same-turn_id error if possible. Commit is the linearization point; cancellation before commit loses, cancellation after commit does not undo success. A done-store failure is `UNAVAILABLE`: no commit/no history/action.
- After a successful commit, append the existing history pair (append failure remains warn-only and does not undo the answer/action), then emit draft/action and done. Failed/cancel/empty-answer before commit never append a partial assistant history. `stream.Send` failure after commit does not revoke the committed success/action. No automatic resume/replay.
- Add additive `AIChatEvent.turn_id=7`, `action_id=8`, `action_type=9`; `bff.aiEvent`/`ProxyAIStream` forwards them. Every service and SSE event of a client-visible accepted turn carries the same turn id. A failure before the first event is an HTTP/gRPC error without an SSE turn; a BFF mid-stream synthesized error MUST reuse the last forwarded turn id. Client/model-supplied turn ids are not accepted.
- **Action cardinality:** `draft_cart`/`draft_campaign` use the current turn's action sink and count only a proposal after its server record is successfully persisted. A turn may make many read-only tool calls but at most one action-bearing proposal. More than one persisted action-bearing proposal fails the whole turn: no done marker, no assistant history, no confirmable action from either proposal; it is not last-wins, and no supersession pointer is persisted. This follows spec FR-012. The cart tool order changes from publish-before-Save to persist-Save-then-publish/count; a failed save is not counted and not exposed.
- **PopRecent is retired for Chat action events:** no `draft` event from the per-user recent list and no `s.drafts == nil` direct-tool-JSON draft branch may be emitted by a turn without a current-turn sink action. This intentionally supersedes canonical AC-AIC-10 at Release (FR-013); do not keep a legacy fallback hidden in tasks.

### D2 — Cart draft binding

- Extend `storedCartDraft` with `TurnID` (JSON `turn_id`); `draft_cart` tool gets turn id from server context and `Save` records it. Existing owner/TTL/recent storage/done key semantics keep, but `PopRecent` is no longer used to emit a Chat draft (D1).
- `GetCartDraft` and `CompleteCartDraft` (after the existing done-idempotent branch) require a non-empty generating `turn_id` in the draft record and a done marker for that record's owner/turn. They do not take or compare a "current turn": a same-owner later turn may confirm an earlier successful draft while its own validity/TTL remains. Missing/expired/wrong-owner/old unbound or failed/cancelled generating turn → `NOT_FOUND`, no Cart write. Existing price/stock/closed/idempotency checks continue.
- Confirm before the generating turn commits is rejected; a failed/cancelled turn never has done, so its draft never confirms. `CompleteCartDraft` still marks the existing done key only after the gateway's Cart confirmation; that order is preserved. No "cross-turn" rejection rule exists for Cart.

### D3 — Admin campaign HITL: stored draft only, atomic claim

- `draft_campaign` tool publishes its exact `campaignDraftOutput` via the current turn action sink (no DB write, no new write RPC). Server allocates `action_id`, computes hash from campaign+rule, stores `ai:action:<id>` with owner/admin/turn/type/draft_hash/payload/state (`PROPOSED`). The successful-turn path sets the done marker and emits a `draft` event with `turn_id`, `action_id`, `action_type=campaign_draft`, exact `draft_json`.
- Action id/hash/payload are server-written; model/client cannot choose them. Record is usable only while its owning turn has a done marker, it is unexpired, and its state is `PROPOSED`.
- Add `StartCampaignDraftRequest.turn_id=10` and `action_id=11`. Start uses **only** these IDs; legacy name/type/... fields and any caller-supplied campaign/rule/hash are not inputs, are ignored, and are never a fallback. Missing/malformed IDs → `INVALID_ARGUMENT` without a checkpoint.
- Start loads `ai:action:<id>` and verifies: owner is this admin; `admin=true`; action_type=`campaign_draft`; action.turn_id equals request turn; that turn has done+admin marker; record unexpired; state is `PROPOSED`; recomputed hash of stored payload equals stored `draft_hash`. It then uses the stored payload to build the checkpoint, never rebuilds from request fields. Wrong owner/type/missing/expired → `NOT_FOUND`; turn mismatch/not done/consumed/corrupt hash-payload → `CONFLICT`.
- Claim is atomic and one-shot via Redis CAS before checkpoint creation: concurrent/duplicate Start can create at most one checkpoint. Claim changes state to `CONSUMED` (tombstone with TTL); a crash after claim but before checkpoint leaves no checkpoint, and retry is `CONFLICT` (fail closed; re-run admin Chat for a new action).
- Checkpoint meta captures action_id/turn/draft_hash and the existing campaign/rule codes. Existing Check/Resume/Abort, owner/TTL/CAS, request campaign/rule→existing draft-hash check remain. Check/Resume MUST NOT re-read the live done/action record (TTL may expire within 30m HITL window); they validate the captured meta and HITL state. Hash covers campaign+rule only; notes are non-security payload.
- **Admin Chat UI (human-required in this change):** add an admin-web AI assistant page (route/menu + SSE consumer through existing admin `/api/admin/v1/ai/chat` with admin auth). It renders `delta`/`tool`/campaign `draft` events, captures the current `turn_id` + action_id from the draft event, shows the exact draft, and invokes the existing Start/confirm/abort routes with those ids (no reconstruction of legacy fields). Start result displays checkpoint/draft and state; confirm requires explicit human confirmation; abort sends the reason; errors are safe/clear. The page must not emit a fake draft when no action, and must not fallback to old Start. `CampaignDraftView` ADK direct-Start is removed/disabled with a link to the assistant; manual preview/save remains. Add frontend unit coverage for SSE parsing/action flow and run admin-web typecheck/build. Add `frontend/e2e/admin-ai-turn-action.spec.ts` to the existing Playwright harness (`frontend/e2e/playwright.config.ts`, `frontend/package.json:test:e2e`): admin login → `/admin/ai/chat` → real SSE campaign draft action → same `turn_id`/`action_id` Start → confirm/abort path, asserting the old direct-start button is disabled/absent. Run the E2E on the same head twice after implementation. If UAT/Chrome is truly unavailable, require a concrete reason and explicit human waiver — lack of a harness is not a valid reason because the harness exists.

### D4 — Compatibility, error mapping, no-write, rollout

- Redis error matrix (contract authoritative): connection/write failure → `UNAVAILABLE` with no model/tool/state write; only `redis.Nil` is `NOT_FOUND`; corrupt metadata/hash or semantic conflicts → `CONFLICT`. Existing Get/Complete/Start/Check/Resume/Abort need explicit mapping rather than current mixed `Internal`/`NotFound`. Add fault-injection tests for acquire/done/read/claim paths (AC AI-TA-09).
- No DB migration; no new business event types, no background scanner, no new read/write RPC methods. Additive proto/SSE fields documented; `docs/openapi/admin.yaml` + generated TS reflect the new required Start inputs. Update `frontend/packages/api/src/client.ts` types/call sites and admin Chat stream helper; admin Chat page/route/menu and disabled old path plus admin-web typecheck/build are required, not just backend.
- Old Chat clients that ignore additive fields remain usable for new turns. Old unbound drafts/checkpoints fail closed after upgrade; old already-confirmed cart read may stay idempotent, but no new write. PopRecent cross-turn draft emission is removed (explicit `AC-AIC-10` supersession at Release); all other old assertion strengths remain.
- AI read-only dependencies/allowlist stays the same; cart writes via gateway→Cart; campaign writes via admin BFF→promotion after Check; `draft_campaign` stays pure draft/read-only. Rollback: disable new flow/AI; records expire by TTL; no schema, no reverse business writes.

### D5 — Verification, red seam and fixture migration

- First real-Redis failing tests for: turn id across AI and BFF SSE events (incl. synthesized mid-stream error); second same-session blocked before model; terminal commit fencing after expiry/new turn; cancel/timeout release via fresh context; multiple action proposals fail whole turn; PopRecent no longer produces a draft event; cart success/failed/cancel/cross-user/old-unbound; admin Start same-turn exact action + old fields rejected; atomic claim/consumed; checkpoint meta/Check/Resume without live done read; Redis fault injection/error classification.
- Use real Redis `TEST_REDIS_ADDR`, fake/blocking agent where appropriate, real admin/gateway httptest and in-process gRPC seam. Existing `newTestService` (7 sites) and HITL direct-Start tests must be migrated to install/inject the new turn/action state and Chat-originated fixtures without weakening their existing assertions; they must not rely on `cache==nil` or SKIP-green. `New`/nil store must fail closed.
- Admin Chat UI tests: typecheck/build plus focused unit tests for SSE parsing of `turn_id`/`action_id`/draft events and for passing the same ids to Start; ensure no legacy payload path remains in `CampaignDraftView`. Use the existing Playwright harness for the real admin browser flow (login → `/admin/ai/chat` → SSE draft → same ids Start → confirm/abort) and run it twice on the same head. The only allowed exception is a concrete unavailable-environment reason plus explicit human waiver; “no existing harness” is not true and cannot be used.
- Run no-Redis unit tests and real-Redis seam tests as distinct commands; both must exit 0, and SKIP is not PASS for the seam. Run `-race` for concurrency. After implementation, run same-head real-Redis seam twice.
- Add proto/OpenAPI/TS freshness checks, unconditional `admin-web` typecheck/build, the existing-harness admin Playwright E2E twice on the same head, `make proto-guard`, `governance_check.py --base 7e8ebad`, `git diff --check`, full tests. Record commands/exit in `.tmp/review/AI-TURN-ACTION-01/A-VERIFY.md`.

## Complexity Tracking

No unjustified constitutional violation. Complexity is one small Redis turn-store + one action-record layer on existing AI code; no new DB/migration/new write actor. The admin Chat UI is now in scope per human gate; it must not be skipped or left as a dead old form.
