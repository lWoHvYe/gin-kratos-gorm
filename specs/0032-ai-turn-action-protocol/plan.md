# Implementation Plan: AI Turn 与 turn-scoped Action 协议（P3-1 v1）

**Branch**: `0032-ai-turn-action-protocol` | **Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/0032-ai-turn-action-protocol/spec.md`

## Summary

给现有 AI Chat 增加 server-issued turn identity、每 `(user, session)` 单活跃 lease、成功/取消/失败生命周期；把现有客户 `draft_cart` 与 admin campaign HITL 草案绑定到产生它们的成功 turn。Cart 继续通过既有 gateway confirm→Cart RPC 写入；admin campaign 必须从同一 admin Chat turn 的 `draft_campaign` Action 经 Start 打开现有 HITL checkpoint，再走既有 Check/Resume/Abort 与 promotion 写入。只新增 Redis 协议状态，不新增 DB schema、migration、业务事件或 AI 写工具；旧无绑定草案/checkpoint fail-closed。

## Technical Context

**Language/Version**: Go 1.27.0（toolchain go1.27.5）；Protocol Buffers / gRPC；Redis（go-redis）；Vue/TS admin 仅涉及现有接口类型的必要编译更新；不新增第三方依赖
**Primary Dependencies**: `internal/services/ai`（Chat、ADK、cart draft store、HITL）、`internal/platform/bff/aistream.go`、`api/proto/mall/v1/mall.proto`、generated `api/gen/mall/v1`、`internal/services/admin`、`internal/platform/auth`、现有 Redis
**Storage**: Redis only：turn active lease/done marker、cart draft record 的新 `turn_id`、campaign action record；无 MySQL migration/新表/新列
**Testing**: real Redis integration tests（`TEST_REDIS_ADDR`，AI 包）；fake agent/blocking stream；admin BFF httptest/fake client；gateway cart confirm tests；`-race`；`go test ./...`、`make proto-guard`、`governance_check.py`
**Target Platform**: Linux server (Go services) + macOS local test；BFF-admin/gateway SSE；admin campaign direct gRPC caller
**Project Type**: Backend services / gRPC-streaming API / SSE BFF；admin campaign HITL API
**Performance Goals**: no new quantified perf target；one Redis lease/marker operation per accepted Chat, plus existing action-store reads; no DB round-trip added
**Constraints**: 不得扩大 AI 写入权限；旧 unbound 记录 fail-closed；新字段 additive；无 schema/migration/新事件类型；不得改变 HITL 既有状态机语义；旧 Chat 客户端成功路径仍可用
**Scale/Scope**: one accepted Chat turn per user/session; existing Redis TTL model; no queue/worker/backfill. admin-web has no Chat UI today → this slice is API-level; its old direct-start form must fail closed and not bypass the turn.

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
docs/ai-design.md                            # turn/action protocol note (no duplicate spec)
docs/roadmap-status.md / docs/open-work.md   # P3-1 status after Release if accepted
```

No admin Chat UI exists in `frontend/apps/admin-web`; adding one is out of scope for this slice. The existing `CampaignDraftView` directly calls old Start fields and must not be treated as a valid source; the BFF/API will reject it fail-closed. A later UI adaptation must route admin action creation through admin Chat.

## Design

### D1 — Turn identity and session single-flight

- `AIChat` validates existing input/limits first, then acquires a Redis active lease for `(user_id, session_id)` before breaker/usage/limiter/model. The lease value is the server-generated opaque `turn_id`; `SET NX` with TTL = `s.cfg.Timeout + 5s`.
- Acquire conflict returns gRPC `ABORTED` with no model/tool/session/business mutation. Redis error returns unavailable before model.
- A defer releases the lease via compare-and-delete (only this turn's value). Normal/error/cancel/timeout paths all release. Crash recovery is the TTL; no scanner/resume.
- All accepted-turn `AIChatEvent`s carry `turn_id`; `AIChatEvent` gains `turn_id=7`, `action_id=8`, `action_type=9`. `bff.aiEvent`/`ProxyAIStream` forwards these additive fields. Client-supplied/request/model turn id is not accepted.
- On success (non-empty answer), append the existing history pair, set a done marker with owner/session/admin for ≥30m, then emit draft/action events and done. Failures/cancel/empty-answer set no marker and do not append an incomplete assistant message.
- One effective Action per turn: if multiple action-bearing tool calls happen, only the last proposal is valid; supersede/reject earlier action ids at confirm time. Ordinary read-only tool calls remain unlimited. This follows spec FR-012.
- Note: the existing `PopRecent` fallback can refer to a previous turn's draft. New action binding uses the stored action's own turn, not the current turn id; an event is only emitted for actions of this turn. If cross-turn recent replay cannot be made truthful, do not use it to create an actionable event (keep legacy behavior for old clients only where safe; define in tasks).

### D2 — Cart draft binding

- Extend `storedCartDraft` with `TurnID` (JSON `turn_id`); `draft_cart` tool gets turn id from server context and `Save` records it. Existing owner/TTL/recent/done semantics stay.
- `GetCartDraft` and `CompleteCartDraft` (after existing done-idempotent branch) require a non-empty known turn id in the draft and a done marker for that owner/turn. Missing/mismatched/old unbound → `NOT_FOUND`, no Cart write. Existing successful confirm path and its price/stock/closed/idempotency checks unchanged.
- Confirm with a draft created before success is rejected; on success the done marker exists. A failed/cancelled turn never has done, so its draft never confirms. Cross-user/different-turn IDs reveal nothing.
- `CompleteCartDraft` marks existing done key only after the gateway's Cart confirmation; this existing order of writes is preserved.

### D3 — Admin campaign HITL action binding

- `draft_campaign` tool publishes its `campaignDraftOutput` through the current turn action sink (no DB write; no new write RPC). Server allocates `action_id` and stores an `ai:action:<id>` record with owner/admin/turn/type/draft hash/payload. The successful-turn path sets the same done marker and emits a `draft` event with `turn_id`, `action_id`, `action_type=campaign_draft`, and `draft_json` (exact output).
- The action record's `action_id`/hash/payload are server-written; model or client cannot choose them. The action is only usable while its owning turn has a done marker and the record is unexpired.
- Add `StartCampaignDraftRequest.turn_id=10` and `action_id=11`. `StartCampaignDraft` requires both, verifies same admin owner, admin Chat marker, done marker, action type/turn, stored draft hash/payload, and one-shot consumption before creating a checkpoint. It uses the exact stored draft rather than rebuilding from legacy fields. Missing/invalid/old payload → no checkpoint. Legacy Start fields are not a fallback.
- Existing `Start` result/checkpoint/draft_json and existing HITL Check/Resume/Abort, draft hash, owner, TTL, CAS and promotion flow remain. Add action/turn binding to checkpoint meta and verify it on Check/Resume; duplicate/consumed Start must not create a second checkpoint. Admin UI update is not part of this slice; legacy direct-start fails closed.

### D4 — Compatibility / no-write / rollout

- No DB migration; new Redis TTL records are ephemeral. No new business event types, no background scanner, no new read/write RPC methods. `docs/openapi/admin.yaml` and regenerated TS reflect additive request fields; gateway SSE docs reflect additive event fields.
- Old Chat clients don't need to read new fields; existing normal path continues. Old unbound drafts/checkpoints are explicitly not confirmable after upgrade (Clarify answer); they cannot be migrated.
- AI read-only dependencies/allowlist stays the same; cart writes still via gateway → Cart; campaign writes via admin BFF → promotion after Check; `draft_campaign` remains pure validation/read-only.
- Rollback: disable new flow/AI; no data migration or reverse business action; records expire by TTL. Remove additive client fields only after compatibility window if needed.

### D5 — Verification and red seam

- First create failing real-Redis tests for: turn id on Chat events; second same-session request blocked before model; lease release/expiry; failed/cancelled draft cannot confirm; successful cart draft confirm; admin Start requires same-turn action and rejects old/wrong-turn; action consumption/race; admin HITL state path still works.
- Test through the actual AI gRPC service/AIChat stream with a fake or blocking agent as appropriate, Redis `TEST_REDIS_ADDR`, real gateway/admin httptest as existing seams. Use `go test -race` for turn/action concurrency. Same-head real Redis run twice after implementation.
- Add contract tests for additive proto fields/openapi; run `make proto-guard`, `governance_check.py`, `git diff --check`, full compile/tests.

## Complexity Tracking

No unjustified constitutional violation. Complexity is one small Redis turn-store + one action-record layer on existing AI code; no new DB/migration/new write actor. If implementation discovers the admin Chat action UI is needed to exercise real human flow, treat that as a separate explicit follow-up, not a silent shortcut around the new Start validation.
