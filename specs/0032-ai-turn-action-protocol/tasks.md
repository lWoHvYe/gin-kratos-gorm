# Tasks: AI Turn 与 turn-scoped Action 协议（P3-1 v1）

**Input**: `/specs/0032-ai-turn-action-protocol/`（spec、plan、research、data-model、contracts、quickstart）
**Prerequisites**: plan.md / research.md / data-model.md / contracts/ai-turn-action.md / ADR-0050（PROPOSED，待 human）
**Tests**: 行为与高风险测试是必需项；先核心 seam 红测试，再实现；不可用 unit-only 或更早 guard 假绿。
**Organization**: 按依赖顺序与 user stories 组织；所有路径相对仓库根。

## Phase 1: Setup

**Goal**: 固化基线，使 additive proto/SSE 字段可编译；没有被测 seam 就不实现行为。
**Independent Test**: 基线记录有 base/head/现有关键测试；新 proto 字段编译通过而不改旧字段语义。

- [ ] T001 记录 `c971053` 基线：写 `.tmp/review/AI-TURN-ACTION-01/BASELINE.md`（base HEAD、`git status`、现有 `AIChat`/draft/HITL 关键测试与命令/exit、当前 canonical SPEC-0006/0007/ADR-0004/0019/0020 行号；注明与本 change 无关的并发改动）；运行现有 AI/admin/gateway 关键测试并记录。不改行为（depends: 无；FR: none；AC: none；exit: 基线证据存在，当前测试状态已知）。
- [ ] T002 在实现前运行 `speckit-analyze` 只读检查 spec/plan/tasks/contracts；把发现写 `.tmp/review/AI-TURN-ACTION-01/ANALYZE.md` 并回上游修；随后请独立 reviewer 做 PRE-REVIEW，把 Spec/ADR/plan/tasks/analyze 的原始输入交给它；**Gate: 独立 PRE-REVIEW PASS + human 批准 SPEC-0032/ADR-0050 后才允许 T003+**（depends: T001；FR/AC: all；exit: analyze 无未处置 blocker，review/human gate 已通过）。
- [ ] T003 [P] 在 `api/proto/mall/v1/mall.proto` 给 `AIChatEvent` 新增 additive `turn_id=7`、`action_id=8`、`action_type=9`，给 `StartCampaignDraftRequest` 新增 `turn_id=10`、`action_id=11`；用 `make proto` 更新 `api/gen/mall/v1/*`；在 `internal/platform/bff/aistream.go` 的 `aiEvent` 与 switch 转发这三个 Chat 字段并补 `internal/platform/bff/aistream_test.go`；同步 docs/openapi/admin.yaml 与生成 TS 字段（若 OpenAPI 无 AI chat event 定义，记录不改 schema 的原因）。旧字段保持兼容（depends: T002；FR: FR-001/FR-005/FR-009/FR-011；AC: AI-TA-01/05/07；exit: proto guard/compile 通过，SSE serialization test 有新增字段）。
- [ ] T004 [US1] 新增 `internal/services/ai/turn_integration_test.go` 的真实 Redis（`TEST_REDIS_ADDR`）行为测试：① 已接受 Chat 的每个事件有同一 server-issued turn id（客户端/模型参数不能指定）；② 同一 `(user,session)` 的第二个 Chat 在模型/工具前失败，0 session/业务/lease 改动；③ 不同 user 或 session 可并行；④ 正常结束后同 session 可再开新 turn。**实现前运行并记录 RED-SEAM**（commit、命令、exit、实际失败断言；必须命中新 turn 行为而非编译/早 guard）；先用最小 turn-store/chat 行为 scaffold 让测试可编译但不满足（depends: T003；FR: FR-001/FR-002；AC: AI-TA-01/02；exit: 真实 Redis 目标测试 FAIL，red 证据入 `.tmp/review/AI-TURN-ACTION-01/RED-SEAM.md`）。
- [ ] T005 [US1] 新增 `internal/services/ai/turn.go`（Redis active lease：`ai:turn:active:<user>:<session-hash>` `SET NX`、compare-and-delete release、TTL = `s.cfg.Timeout` + grace；server-issued `turn_id`；done marker helper）与 `context.go` 的 turn-id context；在 `internal/services/ai/service.go` 的 Chat 接入 acquire/release 与事件 `turn_id`，冲突在 breaker/usage/limiter/model 前返回 `ABORTED`；Redis 错误 fail-closed。实现 `data-model.md` 的 `AI Turn.turn_id`、`AI Turn.user_id`、`AI Turn.session_id`、`AI Turn.admin`、`AI Turn.state` 约束（depends: T004；FR: FR-001/FR-002/FR-003；AC: AI-TA-01/02/03；exit: T004 转绿，旧 Chat 正常路径测试不回退）。
- [ ] T006 [US1] 补真实 Redis 的并发/恢复/race 测试：同 session 同时两个请求恰有一个得到 lease；取消/超时/失败释放后可再次开始；残留 active key 到期后可开始；旧 turn 不能删除新 turn 的 lease。`go test -race ./internal/services/ai -run 'TestTurn...' -count=1`；把命令/exit/断言写 `.tmp/review/AI-TURN-ACTION-01/NEGATIVE.md`（depends: T005；FR: FR-002/FR-003/FR-010；AC: AI-TA-02/03/10；exit: 并发/race/lifecycle PASS）。
- [ ] T007 [US2] 新增真实 Redis 行为测试：失败/取消/超时/空答案不设置 done、不追加不完整 assistant 历史，旧成功历史保留；成功（非空答案）才设 done。测试必须走真实 `Chat` stream 的可取消/失败路径，不能只测 store helper（depends: T005；FR: FR-003/FR-004；AC: AI-TA-03/04；exit: 目标测试 FAIL，记录 RED 证据）。
- [ ] T008 [US2] 实现成功/失败生命周期：在 `internal/services/ai/service.go` 的成功答案、session append 与 done/lease 的顺序处设置/不设置 done；defer 在所有返回/取消路径释放 active lease；处理 `PopRecent` 不得把上一 turn 的 draft 当成本 turn 的可确认 action（若保留旧 fallback，必须按其原 turn 绑定，不能伪造当前 turn）。不改变既有成功答案/append 失败隔离语义（depends: T007；FR: FR-003/FR-004/FR-005/FR-011；AC: AI-TA-03/04/07；exit: T007 转绿，旧 Chat 测试 PASS）。
- [ ] T009 [US3] 新增 `internal/services/ai/turn_action_integration_test.go` 的 cart 行为测试：成功 turn 的 `draft_cart` 可走既有 gateway `GetCartDraft`→Cart 确认→Complete 且只写一次；turn 未成功/失败/取消/超时、跨用户、跨 turn、旧无绑定记录不可确认、不写 Cart；已确认幂等保持；价格/库存/未关闭语义继续；同一 turn 多个 action 时仅最后发布者有效、此前 proposal 不可确认（FR-012）。使用真实 Redis，以及现有 gateway `cart_draft_test` fake 或真实 HTTP handler（depends: T005,T008；FR: FR-005/FR-006/FR-007/FR-011；AC: AI-TA-05/06/07；exit: 新增测试先 FAIL，RED 证据）。
- [ ] T010 [US3] 修改 `internal/services/ai/cart_draft_store.go` / `cart_draft_tool.go` / `context.go`：存储 `storedCartDraft.turn_id`；实现 `data-model.md` 的 `AI Action Proposal.action_id`（=cart draft id）、`AI Action Proposal.action_type`（cart_draft）、`AI Action Proposal.owner_id`、`AI Action Proposal.turn_id`、`AI Action Proposal.payload`、`AI Action Proposal.state` 的 cart 映射；tool 从 context 取得 turn id 并保存；`GetCartDraft`/`CompleteCartDraft`（在既有 done 幂等分支之后）要求该 owner 的 done 标记；无绑定旧记录 `NOT_FOUND`。保留现有 10m/recent 5/价格库存/确认顺序/已确认幂等；实现 FR-012 的最后发布 action 标记/确认拒绝旧 proposal；`draft` 事件带 `action_id`（draft_id）与 `action_type=cart_draft`（depends: T009；FR: FR-005/FR-006/FR-007；AC: AI-TA-05/06/07；exit: T009 转绿，旧 cart 测试 PASS）。
- [ ] T011 [US3] 新增 admin campaign 行为测试：admin Chat 的成功 `draft_campaign` 输出 `turn_id/action_id/action_type` 和 exact draft；Start 必须同 admin/同 success turn/同 action_id+hash，能创建 checkpoint；无 turn/旧字段、其他用户/过期/伪造 hash、重复消费全部拒绝且零 checkpoint；同 turn 多 campaign action 仅最后有效（FR-012）。既有人工 Start 测试必须改为 Chat-originated fixture；Update `internal/services/admin/ai_hitl_test.go` 和现 HITL tests accordingly（depends: T005,T008；FR: FR-005/FR-006/FR-009/FR-011；AC: AI-TA-05/08/10；exit: 新式测试先 FAIL，red 证据）。
- [ ] T012 [US3] 修改 `internal/services/ai/context.go`、`tools.go`（`draft_campaign`）、新增 `turn_action.go`：turn action sink 记录 exact `campaignDraftOutput`；实现 `data-model.md` 的 `AI Action Proposal.action_id`（server-generated）、`AI Action Proposal.action_type`（campaign_draft）、`AI Action Proposal.owner_id`、`AI Action Proposal.turn_id`、`AI Action Proposal.draft_hash`、`AI Action Proposal.payload`、`AI Action Proposal.state`；成功 Chat path 才能用 done 标记；`draft` 事件带 action_id/action_type；实现 FR-012 的 supersede 旧 campaign proposal 标记。不得新增 AI 写 RPC/工具；`draft_campaign` 仍只读/纯校验（depends: T011；FR: FR-005/FR-008/FR-009；AC: AI-TA-05/08；exit: action emitter 测试 PASS）。
- [ ] T013 [US3] 修改 `internal/services/ai/adk_hitl.go`：`StartCampaignDraft` 验证 turn_id+action_id 的 owner/admin/done/type/hash/payload（`data-model.md` 的 `AI Action Proposal.owner_id`、`.turn_id`、`.draft_hash`、`.payload`、`.state`），使用 stored draft 创建 checkpoint，consumption 防重；checkpoint meta 加 action/turn 绑定，Check/Resume 验证它并保留原状态机/CAS/TTL。旧无绑定 Start 一律失败（no fallback）；既有人工 HITL 路径正常。更新 `adk_hitl_redis_test.go`/`adk_hitl_test.go` 和其他旧 Start 调用为真实或 fixture 的 Chat action（depends: T012；FR: FR-005/FR-006/FR-009；AC: AI-TA-05/08/10；exit: T011/T013 转绿，旧 HITL 状态测试 PASS）。
- [ ] T014 [US3] 修改 admin BFF `internal/services/admin/ai_hitl.go`（Start 接受/转发 `turn_id`,`action_id`；保留旧字段不构成 fallback）、相关测试，以及 `docs/openapi/admin.yaml` / `frontend/packages/api/src/generated/admin.ts` 的生成类型；若共享 `client.ts` 签名需更新。验证 admin Chat→AI 的真实 in-process gRPC seam（不是只 handler fake）和 `Start` 失败映射。Admin web 没有 Chat UI，本轮不新增 UI；旧直接 Start 表单必须实际 fail closed，不得被兼容 loophole 绕过（depends: T013；FR: FR-005/FR-009/FR-011；AC: AI-TA-05/07/08；exit: admin/gateway tests PASS，生成物新鲜）。
- [ ] T015 [US4] 兼容与只读 allowlist 合同测试：旧 Chat 客户端（不读新字段）仍能完成新 turn；`draft_cart`/`draft_campaign` 与 admin HITL 的既有正常路径通过；旧 unbound draft/checkpoint fail-closed；检查 AI tool dependency 无新增写 RPC/tool（如静态接口/test）。用真实 Redis seam 或现有 handler seam，不得仅断言 `err != nil`（depends: T010,T014；FR: FR-007/FR-008/FR-011；AC: AI-TA-07/08/09；exit: contract/regression tests PASS）。
- [ ] T016 文档同步：`docs/ai-design.md` 记录 Turn/Action v1、`docs/services/inventory.md` 无关不改；更新 OpenAPI admin request schema if missing from T014 and types；不改 canonical SPEC-0006/0007 until Release；写 `.tmp/review/AI-TURN-ACTION-01/A-VERIFY.md` 初始 notes（depends: T003/T014；FR: FR-001/FR-005/FR-009/FR-011；AC: all；exit: docs diff 只描述本协议，未改 canonical 权威）。
- [ ] T017 最终验证：真实 Redis 同 head 连续两次 AI turn/action 测试（`TEST_REDIS_ADDR=... go test ./internal/services/ai -run '...' -count=1`）；`-race` 同 head；`go test ./internal/services/admin ./internal/services/gateway`；`go test ./...`（env-clean variant as available）；`make proto-guard`；`go vet`；`git diff --check`；`python3 scripts/governance_check.py --base c971053`（base 可能需按实际 start 更新）；把命令、exit、head、真实结果写 A-VERIFY（depends: T005,T008,T010,T013,T014,T015,T016；FR/AC: all；exit: 全部 PASS，真实 seam 两次同 head，无未关闭失败）。
- [ ] T018 运行 native `speckit-converge`（在 implement 后）并在需要时回补 tasks/实现；运行第二次 `speckit-analyze` 复核（如果 workflow要求）；把 converge 输出/缺口、code-review 输入包和 `.tmp/review/AI-TURN-ACTION-01/CODE-REVIEW.md` 交独立 reviewer；作者不得自写 PASS/AC/Release（depends: T017；FR/AC: all；exit: converge 无缺口，独立 CODE-REVIEW PASS，blocker 全关闭）。
- [ ] T019 [Release-gated] 仅 human 批准 Release 后：按 Change delta 合入 SPEC-0006 §3.1–§3.3/§4/§6 与 SPEC-0007 §3/§4/§5/§7/§8 的新 turn/action 约束；更新 canonical 的 AC 表、状态/版本/known gaps 与 README（`specs/README.md`）、`docs/adr/README.md`；ADR-0050 ACCEPTED；SPEC-0032 写 Release record、`supersedes`/delta 结果；更新 `docs/roadmap-status.md`/`docs/open-work.md` 的 P3-1（只在成立时）；确认 governance_check PASS、旧无关文本按历史保留（depends: T018 + human Release；FR/AC: all；exit: canonical delta、旧条款/AC history、README/ADR/Release record 一致）。

## Dependencies & Execution Order

- T001 → T002 →（独立 PRE-REVIEW PASS + human Spec/ADR 批准）→ T003 → T004（红）→ T005 → T006 → T007（红）→ T008 → T009（红）→ T010 → T011（红）→ T012 → T013 → T014 → T015 → T016 → T017 → T018 → T019（human Release 后）。
- T004/T007/T009/T011 的 red 一定先于对应 implementation；red 证据必须来自真实 Redis/真实服务入口并记录实际失败，不允许 compile fail 或早 guard 的拒绝冒充目标路径。
- T003 proto/SSE 字段可编译是 US1–US3 的前置；T005/T008 的 turn/lease 是 cart/admin action 绑定的前置。
- admin Start 旧测试必须用 Chat-originated fixture 重写；不得为了旧测试保留 bypass。
- `TEST_REDIS_ADDR` 未设置时相关测试是 SKIP 而非 PASS；最终验证必须提供可运行 Redis 并记录真实 exit。

## Implementation Strategy

- MVP：先通过 US1（turn identity + 单会话拒绝 + 事件绑定）和 US2（取消/失败不产生 done、lease 恢复）；然后 US3 把现有 `draft_cart` 与 admin campaign HITL 绑定到成功 turn（含旧 Start fail-closed）；最后做 US4 兼容/只读/文档。
- 本 change 不新增业务写入动作或 AI 写工具；不引入 DB schema/migration/新事件类型/后台 scanner；不擅自改 admin web Chat UI。
- admin campaign 的 Chat 入口是本次前置协议；没有 turn 的旧 Start 和旧 unbound checkpoint 是明确 fail-closed，不迁移。
- 完成前必须：PRE-REVIEW PASS、human Spec/ADR gate、red seams、真实 Redis E2E ×2、race/负例、converge、独立 CODE-REVIEW、human Release、canonical delta merge。

## Requirement Traceability

| Requirement | Tasks |
|---|---|
| FR-001 | T003, T004, T005 |
| FR-002 | T004, T005, T006 |
| FR-003 | T005, T006, T007, T008 |
| FR-004 | T007, T008, T015 |
| FR-005 | T009, T010, T011, T012, T013, T014 |
| FR-006 | T009, T010, T011, T013 |
| FR-007 | T010, T015 |
| FR-008 | T012, T015 |
| FR-009 | T011, T012, T013, T014 |
| FR-010 | T006, T007, T008, T017 |
| FR-011 | T008, T010, T014, T015 |
| FR-012 | T009, T010, T011, T012, T013 |
| SC-001 | T004, T005, T006, T017 |
| SC-002 | T007, T009, T010, T011, T013, T017 |
| SC-003 | T006, T008, T017 |
| SC-004 | T010, T014, T015, T017 |
| AI-TA-01 | T003, T004, T005 |
| AI-TA-02 | T004, T005, T006 |
| AI-TA-03 | T006, T007, T008 |
| AI-TA-04 | T007, T008 |
| AI-TA-05 | T009, T010, T011, T012, T013, T014 |
| AI-TA-06 | T009, T010, T013 |
| AI-TA-07 | T003, T008, T014, T015 |
| AI-TA-08 | T012, T014, T015 |
| AI-TA-09 | T006, T017 |
| AI-TA-10 | T006, T009, T011, T013 |
