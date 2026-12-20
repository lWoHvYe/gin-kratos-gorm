# Tasks: AI Turn 与 turn-scoped Action 协议（P3-1 v1）

**Input**: `/specs/0032-ai-turn-action-protocol/`（spec、plan、research、data-model、contracts、quickstart）
**Prerequisites**: plan.md / research.md / data-model.md / contracts/ai-turn-action.md / ADR-0050（PROPOSED，待 human）
**Tests**: 行为与高风险测试是必需项；先核心 seam 红测试，再实现；不可用 unit-only 或更早 guard 假绿。
**Organization**: 按依赖顺序与 user stories 组织；所有路径相对仓库根。

## Phase 1: Setup

**Goal**: 固化精确基线，使 additive proto/SSE 字段可编译；没有被测 seam 就不实现行为。
**Independent Test**: 基线记录有正确 base/head/现有关键测试；新 proto 字段编译通过而不改旧字段语义。

- [x] T001 记录 `7e8ebad` 基线：更新 `.tmp/review/AI-TURN-ACTION-01/BASELINE.md`（base HEAD、`git status`、现有 `AIChat`/draft/HITL 关键测试与命令/exit、canonical SPEC-0006/0007/ADR-0004/0019/0020 行号；注明与本 change 无关的并发 docs 改动）；运行现有 AI/admin/gateway 关键测试并记录；注明隔离 Redis `127.0.0.1:6380` 的测试 env（共享 6379 需要密码，不能记成 PASS）。不改行为（depends: 无；FR: none；AC: none；exit: 基线证据存在，当前测试状态已知）。
- [x] T002 在实现前运行 `speckit-analyze` 只读检查 spec/plan/tasks/contracts；把发现写 `.tmp/review/AI-TURN-ACTION-01/ANALYZE.md` 并回上游修；随后请独立 reviewer 做 PRE-REVIEW，把 Spec/ADR/plan/tasks/analyze 的原始输入交给它；**Gate: 独立 PRE-REVIEW PASS + human 批准 SPEC-0032/ADR-0050（含纳入 admin Chat UI、旧直接 Start 禁用/提示的边界）后才允许 T003+**（depends: T001；FR/AC: all；exit: analyze 无未处置 blocker，review/human gate 已通过）。
- [x] T003 [P] 在 `api/proto/mall/v1/mall.proto` 给 `AIChatEvent` 新增 additive `turn_id=7`、`action_id=8`、`action_type=9`，给 `StartCampaignDraftRequest` 新增 `turn_id=10`、`action_id=11`；用 `make proto` 更新 `api/gen/mall/v1/*`；在 `internal/platform/bff/aistream.go` 的 `aiEvent` 与 switch 转发三个 Chat 字段，**并在 mid-stream Recv 失败时本地合成的 error 复用已转发的 turn_id**；在首个事件前失败时返回既有 HTTP/gRPC error，不伪造 turn。补 `internal/platform/bff/aistream_test.go`；同步 docs/openapi/admin.yaml 与生成 TS 字段（若 SSE 无 schema，记录原因）。旧字段保持兼容（depends: T002；FR: FR-001/FR-005/FR-009/FR-011；AC: AI-TA-01/05/07；exit: proto guard/compile 通过，SSE serialization/error 测试覆盖新增字段）。

## Phase 2: US1 — Turn identity, single-flight, fencing

**Goal**: 同一 `(user,session)` 只有一个活跃 turn；turn id 由服务器签发并贯穿可见事件；失租旧 turn 不能写。
**Independent Test**: 真实 Redis Chat 流首事件有同一 turn id；第二请求在模型前 ABORTED；不同 session/user 可并行；lease 释放/过期后新 turn 可开始。

- [x] T004 [US1] 新增 `internal/services/ai/turn_integration_test.go` 的真实 Redis（`TEST_REDIS_ADDR`）行为测试：① 已接受 Chat 的每个 AI 服务事件和 SSE 事件（含 BFF 本地 mid-stream error）有同一 server-issued turn id（客户端/模型参数不能指定）；② 同一 `(user,session)` 的第二个 Chat 在模型/工具前失败，0 session/业务/lease 改动；③ 不同 user 或 session 可并行；④ 正常结束后同 session 可再开新 turn；⑤ 首个事件前失败没有可见 turn 事件（仅错误）。**实现前运行并记录 RED-SEAM**（commit、命令、exit、实际失败断言；必须命中新 turn 行为而非编译/早 guard）；先用最小 scaffold 让测试可编译但不满足（depends: T003；FR: FR-001/FR-002；AC: AI-TA-01/02；exit: 真实 Redis 目标测试 FAIL，red 证据入 `.tmp/review/AI-TURN-ACTION-01/RED-SEAM.md`）。
- [x] T005 [US1] 新增 `internal/services/ai/turn.go`（active lease：`ai:turn:{<user>}:active:<session-hash>` `SET NX`、compare-and-delete release、TTL = `s.cfg.Timeout` + 5s；server-issued turn_id；done marker helper）与 `context.go` turn-id context；**引入 `turnStore` 接口（Redis 实现 + 显式测试 double；nil/不可用 fail closed，绝不跳过租约）**并接入 `NewService`；在 `service.go` 的 Chat 接入 acquire/release、事件 `turn_id`，冲突在 breaker/usage/limiter/model 前返回 `ABORTED`；Redis 错误 fail-closed。实现 `data-model.md` 的 `AI Turn.turn_id`、`AI Turn.user_id`、`AI Turn.session_id`、`AI Turn.admin`、`AI Turn.state` 约束；迁移现有 `newTestService` 等 7 处构造，使既有断言在测试 turn store 上保持通过（不放宽断言）。depends: T004；FR: FR-001/FR-002/FR-003；AC: AI-TA-01/02/03；exit: T004 转绿，旧 Chat 正常路径测试不回退。
- [x] T006 [US1] 补真实 Redis 的并发/恢复/race 测试：同 session 同时两个请求恰有一个得到 lease；取消/超时/失败释放后可再次开始；残留 active key 到期后可开始；旧 turn 不能删除新 turn 的 lease；**TTL 过期后新 turn 已获得 lease 时旧 handler 迟到提交/追加必须失败（terminal commit fencing）**。`go test -race ./internal/services/ai -run 'TestTurn...' -count=1`；把命令/exit/断言写 `.tmp/review/AI-TURN-ACTION-01/NEGATIVE.md`（depends: T005；FR: FR-002/FR-003/FR-010；AC: AI-TA-02/03/10；exit: 并发/race/lifecycle PASS）。

## Phase 3: US2 — Cancellation, failure, history linearization

**Goal**: 取消/失败/超时/空答案不产生 done 与不完整历史；成功 commit 与历史/发送顺序固定，失租迟到不得写。
**Independent Test**: 真实 Chat 流取消/失败/空答案后无 done、无 assistant 历史、lease 可再用；commit 前取消输、commit 后取消不撤销；done 写失败/UNAVAILABLE 时 action 不可确认。

- [x] T007 [US2] 新增真实 Redis 行为测试：失败/取消/超时/空答案不设置 done、不追加不完整 assistant 历史，旧成功历史保留；成功（非空答案）才在 terminal commit 后设 done；**断言 commit 前取消不成功、commit 后取消不撤销、lease TTL 到期后旧 handler 不能 append/set done、done marker 写失败/连接错时无 history/action、旧 release 不删新 lease、取消后立即新请求可开始（release 用 fresh context 而非 canceled ctx）**。测试必须走真实 `Chat` stream 的可取消/失败路径，不能只测 store helper（depends: T005；FR: FR-003/FR-004；AC: AI-TA-03/04；exit: 目标测试 FAIL，记录 RED 证据）。
- [x] T008 [US2] 实现成功/失败生命周期：在 `internal/services/ai/service.go` 中实现 **terminal commit 原子 fencing**（active lease 仍为 turn_id 才 set done）→ append 既有 history（失败只 warn）→ emit draft/done 的固定顺序；defer 用 fresh short context 在所有返回/取消路径 compare-and-delete release；commit 前错误/取消/超时/空答案不 set done、不 append；commit 后发送失败不撤销 success/action；done 写失败/UNAVAILABLE fail-closed。保留既有成功/append 失败隔离语义，但按 FR-004 的新线性化点改写（depends: T007；FR: FR-003/FR-004/FR-010；AC: AI-TA-03/04；exit: T007 转绿，相关旧 Chat 测试在迁移 fixture 后 PASS）。
- [x] T009 [US2] 在 `internal/services/ai/service.go` **移除 Chat draft 的 `PopRecent` 跨 turn/user 重放路径**：仅有当前 turn action sink 的 draft 才发 `draft`/action 事件；无 sink 就不发旧 draft。更新相关旧 `TestChatEmitsDraftEvent...`/recent 测试与 `SPEC-0007 AC-AIC-10` 的迁移输入（canonical 修改 only at Release）；写清该旧客户端可见变化。默认 `draft_cart` 的 Redis recent 存储可保留但 Chat 不再用于 action 事件（depends: T008；FR: FR-005/FR-011/FR-013；AC: AI-TA-07/11；exit: 旧 draft 不再跨 turn 事件，本 turn sink 正常）。

## Phase 4: US3 — Cart action binding

**Goal**: 客户 `draft_cart` 只能由成功 turn 的 owner 在其有效期确认；同 owner 后续 turn 仍可确认先前成功草案。
**Independent Test**: 成功 turn 草案走既有 gateway confirm→Cart→Complete 一次写入；生成 turn 失败/取消/过期、跨用户、旧 unbound 报 not-found 零写；同 owner 后续 turn 确认先前成功草案仍成功。

- [x] T010 [US3] 新增 `turn_action_integration_test.go` 的 cart 行为测试：成功 turn 的 `draft_cart` 可走既有 gateway `GetCartDraft`→Cart 确认→Complete 且只写一次；生成 turn 未成功/失败/取消/超时、跨用户、过期、旧无绑定记录不可确认、不写 Cart；**同 owner 在后续新 turn 确认先前成功 turn 的仍有效草案是允许的**（不存在当前 turn 入参）；已确认幂等保持；价格/库存/未关闭语义继续；**同一 turn 本应只有一个 action-bearing 提案**（depends: T005,T008,T009；FR: FR-005/FR-006/FR-007/FR-011；AC: AI-TA-05/06/07；exit: 新增测试先 FAIL，RED 证据）。
- [x] T011 [US3] 修改 `internal/services/ai/cart_draft_store.go` / `cart_draft_tool.go` / `context.go`：存储 `storedCartDraft.turn_id`；**调整 cart tool 顺序为成功持久化 draft 记录后再 publish/计入 action-bearing；save 失败不 publish、不计数**；实现 `data-model.md` 的 `AI Action Proposal.action_id`（=cart draft id）、`AI Action Proposal.action_type`（cart_draft）、`AI Action Proposal.owner_id`、`AI Action Proposal.turn_id`、`AI Action Proposal.payload`、`AI Action Proposal.state` 的 cart 映射；tool 从 context 取得 turn id 并保存；`GetCartDraft`/`CompleteCartDraft`（在既有 done 幂等分支之后）只要求**记录自己的 owner + 生成该草案的 turn 的 done marker**，不比较当前 turn；无绑定旧记录/生成 turn 失败 `NOT_FOUND`；保留现有 10m/recent store 5/价格库存/确认顺序/已确认幂等。`draft` 事件带 `action_id`（draft_id）与 `action_type=cart_draft`。**同一个 turn action-bearing >1 的 turn 失败语义在 T012/T014 的 turn sink 中实现，且只对成功持久化的 proposal 计数；不写 last-wins**（depends: T010；FR: FR-005/FR-006/FR-007；AC: AI-TA-05/06/07；exit: T010 转绿，旧 cart 测试 PASS）。
- [x] T012 [US3] 实现**单 action-bearing 提案限制**与 turn sink（可与 T013/T014 共用）：`draft_cart` 与 `draft_campaign` 只对**成功持久化**的当前 turn action-bearing proposal 计数；计数 >1 时整个 turn 失败：不 set done、不追加 answer history、不 emit draft/done（可发同 turn_id error），该 turn 所有 proposal 不可确认；不是 last-wins，也不新增 superseded 指针。普通只读工具调用不计。为 cart/campaign 各加连续两次 action 的失败测试（真实 Chat stream，depends: T011；FR: FR-012；AC: AI-TA-10；exit: 双 action turn 失败、0 可确认 action）。

## Phase 5: US3 — Admin campaign HITL action binding

**Goal**: 管理员只能从同一成功 admin Chat turn 的 exact campaign action 经 Start 创建 checkpoint；action 只消费一次；Check/Resume 仍用既有状态机。
**Independent Test**: admin Chat 成功 `draft_campaign` 输出 `turn_id/action_id/action_type` 和 exact draft；Start 只凭 turn_id+action_id 创建同 draft checkpoint；无 turn/旧字段/错 owner/过期/错 hash/重复 claim 全部拒绝且零 checkpoint；现有 Check/Resume/Abort 正常。

- [x] T013 [US3] 新增 admin campaign 行为测试（真实 Redis + 真实 admin Chat→AI 入口/必要 fake）：① admin Chat 成功 `draft_campaign` 输出 `turn_id/action_id/action_type` 和 exact draft；② Start 仅凭 `turn_id`+`action_id` 必须匹配同 admin/success turn/同 action_id + stored hash/payload 才能创建 checkpoint；③ 无 turn/旧字段、其他用户/admin、过期/缺失/错误 type、action turn 不匹配、伪造 stored hash/payload、重复消费均按 contract error 分类拒绝且零 checkpoint；④ 重复/并发 Start 至多一个 checkpoint；⑤ `PROPOSED`→`CONSUMED` claim 后崩溃无 checkpoint、重试 CONFLICT；⑥ Check/Resume/Abort 正常，且 Check/Resume 不依赖会过期的 live done/action 记录（只用 checkpoint meta 的 action/turn/draft_hash + 既有 request hash 校验）。既有 HITL direct-Start 测试必须改为 Chat-originated fixture（不放宽断言）。T013 测试先 FAIL 记录红（depends: T005,T008,T012；FR: FR-005/FR-006/FR-009/FR-011；AC: AI-TA-05/08/10；exit: 新式测试 FAIL，red 证据）。
- [x] T014 [US3] 修改 `internal/services/ai/context.go`、`tools.go`（`draft_campaign`）、新增 `turn_action.go` 与 `adk_hitl.go`：turn action sink 在 record 成功持久化后再 publish/计数，记录 exact `campaignDraftOutput`，生成 server action_id / `draft_hash` 并保存 `ai:action:<id>`；实现 `data-model.md` 的 `AI Action Proposal.action_id`、`AI Action Proposal.action_type`、`AI Action Proposal.owner_id`、`AI Action Proposal.turn_id`、`AI Action Proposal.draft_hash`、`AI Action Proposal.payload`、`AI Action Proposal.state`；成功 turn 才通过 done marker 可 Start；`draft` 事件带 action_id/action_type；Start 只用 `turn_id=10` + `action_id=11`，旧字段不得使用/fallback；核验 owner/admin/type/turn=action turn/turn done/admin/未过期/unconsumed，**服务器重算 stored payload hash 与 stored draft_hash**；用 stored payload 建 checkpoint，**claim Redis 原子 PROPOSED→CONSUMED 在 checkpoint 创建前**；checkpoint meta 捕获 action/turn/draft_hash，Check/Resume 仅验 meta，不读 live done/action。实现 contract 的 error 分类（wrong owner/type/missing/expired→Not Found；turn mismatch/not done/consumed/corrupt→Conflict；invalid missing ID→Invalid）。更新 `adk_hitl_redis_test.go`/`adk_hitl_test.go` 和其他旧 Start 调用为 Chat-originated fixture（depends: T013；FR: FR-005/FR-006/FR-008/FR-009；AC: AI-TA-05/08/10；exit: T013 转绿，旧 HITL/Check/Resume/Abort 测试在 fixture 迁移后 PASS）。
- [x] T015 [US3] 修改 admin BFF `internal/services/admin/ai_hitl.go`（Start 接受/转发 `turn_id`,`action_id`；旧字段不构成 fallback）、相关测试，以及 `docs/openapi/admin.yaml` / `frontend/packages/api/src/generated/admin.ts` 生成类型；若共享 `client.ts` 签名需更新。验证 admin Chat→AI 的真实 in-process gRPC seam 和 Start 失败映射（depends: T014；FR: FR-005/FR-009/FR-011；AC: AI-TA-05/07/08；exit: admin/gateway tests PASS，生成物新鲜）。
- [x] T016 [US5] 新增 admin-web 管理员 AI Chat UI（human gate 要求）：`frontend/apps/admin-web/src/views/ai/AiChatView.vue`（路由 `/ai/chat`、`router/index.ts`、`AdminLayout.vue` 菜单）调用既有 `POST /api/admin/v1/ai/chat` SSE，显示 delta/tool/campaign draft action；从 `draft` 读取/显示 `turn_id`、`action_id`、exact draft；用户显式点击“发起审核”时只以该 turn_id/action_id 调既有 Start，展示 checkpoint/draft 并接既有 confirm（campaign/rule from exact draft、显式 confirm）与 abort；错误显示安全提示，无 action 不显示伪造 draft，不得回退旧 Start。**修改 `frontend/apps/admin-web/src/views/promotions/CampaignDraftView.vue`：禁用/移除旧 ADK 直接 Start 入口并指向 AI 助手；保留人工 preview/manual save。** 补 SSE 解析/action 流程的 focused tests，运行 admin-web typecheck/build；**在既有 Playwright harness 新增 `frontend/e2e/admin-ai-turn-action.spec.ts`（admin 登录→`/admin/ai/chat`→真实 SSE campaign draft→同 ids Start→confirm/abort，并断言旧直接 Start 按钮已禁用/提示），同 head 连跑两次；若环境不可用必须记录具体原因并取得 human 书面豁免，不能以“无 harness”跳过**；使用既有 admin token 和 generated API。`frontend/packages/api/src/client.ts` 可加流式 helper 与类型（depends: T003,T015；FR: FR-014/FR-005/FR-011；AC: AI-TA-12/07；exit: 新页面/旧按钮 fail-closed，UI 测试/typecheck/build 与 Playwright E2E×2 PASS）。

## Phase 6: US4 — Compatibility, error mapping, read-only boundary

**Goal**: 旧 Chat 客户端成功流程/旧断言强度保留；旧 unbound fail-closed；Redis 状态错误分类与故障注入可验证；AI 只读 allowlist 不变。
**Independent Test**: 旧 Chat 不读新字段仍可新 turn；既有 `draft_cart`/admin HITL 正常路径通过（fixture 迁移）；旧 unbound draft/checkpoint 不可确认；Redis 失败→`UNAVAILABLE` 且零模型/业务写入；无新增写工具/RPC。

- [x] T017 [US4] 兼容/错误/只读合同测试：旧 Chat 客户端（不读新字段）成功新 turn；既有 `draft_cart` 成功流程与 admin HITL 正常流程通过（迁移 fixture 后，保留原失败/幂等/副作用断言，不放宽）；旧 unbound draft/checkpoint 不可确认；`GetCartDraft`/`CompleteCartDraft`/Start 的 Redis 连接/写失败→`UNAVAILABLE`、`redis.Nil` 才 `NOT_FOUND`、损坏/语义冲突→`CONFLICT`，用可注入失败 store 覆盖 acquire/done/read/claim 路径，且零模型/工具/业务写入；AI tool dependency 无新增写 RPC/tool 的静态/接口检查。含 `AI-TA-09` fault-injection，不仅依赖 T019 的“全部 PASS”（depends: T010,T014,T015；FR: FR-007/FR-008/FR-010/FR-011；AC: AI-TA-07/08/09；exit: contract/regression/fault-injection PASS）。
- [x] T018 文档同步：`docs/ai-design.md` 记录 Turn/Action v1、admin Chat UI、PopRecent 移除和 AC-AIC-10 supersession 预登记；`docs/openapi/admin.yaml` 请求 schema 若 T015 未做则补齐；不改 canonical SPEC-0006/0007 until Release；记录 `frontend/apps/admin-web` typecheck/build 命令结果。写 `A-VERIFY.md` 初始 notes（depends: T003/T015；FR: FR-001/FR-005/FR-009/FR-011；AC: all；exit: docs diff 只描述本协议，未改 canonical 权威）。
- [x] T019 最终验证：真实 Redis 同 head 连续两次 AI turn/action 测试（`TEST_REDIS_ADDR=... go test ./internal/services/ai -run '...' -count=1`）；`-race` 同 head；**无 Redis unit 测试**（newTestService 注入 fake turn store）与**有 Redis seam**分别记录 exit，SKIP 不算 PASS；`go test ./internal/services/admin ./internal/services/gateway`；`go test ./...`（env-clean variant as available）；`make proto-guard`；`go vet`；`git diff --check`；`python3 scripts/governance_check.py --base 7e8ebad`；`admin-web typecheck/build` 无条件执行与既有 Playwright harness 的 admin UI E2E 同 head 连跑两次。把命令、exit、head、真实结果写 `.tmp/review/AI-TURN-ACTION-01/A-VERIFY.md`（depends: T005,T008,T009,T011,T012,T014,T015,T016,T017,T018；FR/AC: all；exit: 全部 PASS，真实 seam 两次同 head，无未关闭失败）。
- [x] T020 运行 native `speckit-converge`（在 implement 后）并在需要时回补 tasks/实现；运行第二次 `speckit-analyze` 复核（如果 workflow要求）；把 converge 输出/缺口、code-review 输入包和 `.tmp/review/AI-TURN-ACTION-01/CODE-REVIEW.md` 交独立 reviewer；作者不得自写 PASS/AC/Release（depends: T019；FR/AC: all；exit: converge 无缺口，独立 CODE-REVIEW PASS，blocker 全关闭）。
- [x] T021 [Release-gated] 仅 human 批准 Release 后：按 Change delta 合入 SPEC-0006 §3.1–§3.3/§4/§6 与 SPEC-0007 §3/§4/§5/§7/§8 的新 turn/action 约束；**将 SPEC-0007 `AC-AIC-10` 标 historical，新增 supersession history，并把新 AI-TA AC/映射写进 canonical**；更新 canonical 状态/版本/known gaps 与 README（`specs/README.md`）、`docs/adr/README.md`；ADR-0050 ACCEPTED；SPEC-0032 写 Release record、`supersedes`/delta 结果；更新 `docs/roadmap-status.md`/`docs/open-work.md` 的 P3-1（只在成立时）；确认 governance_check PASS、旧无关文本按历史保留（depends: T020 + human Release；FR/AC: all；exit: canonical delta、旧条款/AC history、README/ADR/Release record 一致）。

## Dependencies & Execution Order

- T001 → T002 →（独立 PRE-REVIEW PASS + human Spec/ADR 批准）→ T003 → T004（红）→ T005 → T006 → T007（红）→ T008 → T009 → T010（红）→ T011 → T012 → T013（红）→ T014 → T015 → T016（Admin Chat UI）→ T017 → T018 → T019 → T020 → T021（human Release 后）。
- T004/T007/T010/T013 的 red 一定先于对应 implementation；red 证据必须来自真实 Redis/真实服务入口并记录实际失败，不允许 compile fail 或早 guard 的拒绝冒充目标路径。
- T003 proto/SSE 字段可编译是 US1–US3 的前置；T005/T008/T009 的 turn/lease/terminal fence 是 cart/admin action 绑定的前置；T012 双 action 失败语义须在 T010–T014 完成。
- admin Start 旧测试必须用 Chat-originated fixture 重写；不得为了旧测试保留 bypass；旧测试断言不能被放宽。
- `TEST_REDIS_ADDR` 未设置时相关测试是 SKIP 而非 PASS；最终验证必须提供可运行 Redis 并记录真实 exit；无 Redis 的 unit 测试使用显式注入的 test turn store，不靠跳过租约。

## Implementation Strategy

- MVP：先通过 US1（turn identity + 单会话拒绝 + 事件绑定）和 US2（取消/失败不产生 done、terminal commit fencing、lease 恢复）；然后 US3 把现有 `draft_cart` 与 admin campaign HITL 绑定到成功 turn（含旧 Start fail-closed 和旧 UI 禁用）；最后 US4 兼容/错误/只读/文档。
- 本 change 不新增业务写入动作或 AI 写工具；不引入 DB schema/migration/新事件类型/后台 scanner；**包含 admin Chat UI**（human gate 要求）：新增管理端 AI 助手页，并把旧表单直接 Start 禁用/明确提示；这是 human Spec 批准时明确的纳入范围。
- admin campaign 的 Chat 入口是本次前置协议；没有 turn 的旧 Start 和旧 unbound checkpoint 是明确 fail-closed，不迁移。
- 完成前必须：PRE-REVIEW PASS、human Spec/ADR gate、red seams、真实 Redis E2E ×2、race/负例/故障注入、converge、独立 CODE-REVIEW、human Release、canonical delta merge。

## Requirement Traceability

| Requirement | Tasks |
|---|---|
| FR-001 | T003, T004, T005, T015 |
| FR-002 | T004, T005, T006 |
| FR-003 | T005, T006, T007, T008 |
| FR-004 | T007, T008, T015 |
| FR-005 | T010, T011, T012, T013, T014, T015 |
| FR-006 | T010, T011, T013, T014 |
| FR-007 | T011, T017 |
| FR-008 | T014, T017 |
| FR-009 | T013, T014, T015 |
| FR-010 | T006, T007, T008, T017, T019 |
| FR-011 | T008, T011, T015, T017 |
| FR-012 | T010, T011, T012, T013, T014 |
| FR-013 | T009, T017 |
| FR-014 | T015, T016 |
| SC-001 | T004, T005, T006, T019 |
| SC-002 | T007, T010, T013, T014, T019 |
| SC-003 | T006, T008, T019 |
| SC-004 | T010, T015, T017, T019 |
| SC-005 | T016, T019 |
| AI-TA-01 | T003, T004, T005 |
| AI-TA-02 | T004, T005, T006 |
| AI-TA-03 | T006, T007, T008 |
| AI-TA-04 | T007, T008 |
| AI-TA-05 | T010, T011, T013, T014, T015 |
| AI-TA-06 | T010, T011, T014 |
| AI-TA-07 | T003, T008, T009, T016, T017 |
| AI-TA-08 | T014, T015, T017 |
| AI-TA-09 | T006, T017, T019 |
| AI-TA-10 | T006, T010, T012, T013, T014 |
| AI-TA-11 | T009, T017 |
| AI-TA-12 | T016, T019 |

## Phase 7: Convergence

- [x] T022 Add an in-process gRPC seam test proving the admin Start handler forwards `turn_id`/`action_id` to `AIService.StartCampaignDraft` and maps its INVALID_ARGUMENT/NOT_FOUND/CONFLICT errors to the existing HTTP error mapping, instead of only the fake-client handler test (missing, source: T015 / AI-TA-12 / FR-009).
- [x] T023 Execute the existing real-browser Playwright `frontend/e2e/admin-ai-turn-action.spec.ts` twice on the same implemented head against a deployed admin-web+AI stack; record commands/results in A-VERIFY, or obtain a concrete environment-unavailable reason plus explicit human waiver before Release (missing, source: SC-005 / T016 / T019).
