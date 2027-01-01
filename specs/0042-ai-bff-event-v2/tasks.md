# Tasks: AI BFF/前端事件协议 v2 消费切片（SPEC-0042）

**Input**: `specs/0042-ai-bff-event-v2/`（plan/research/data-model/contracts/quickstart）。
**映射**：本包任务 ↔ mall-ai `0041` tasks T023–T028：T023=packet/plan/tasks/analyze（本文件完成即闭环）；US1 后端=其 T024；US3=其 T025；US2=其 T026；UAT 重定=其 T027（Q1 裁决：本地 route mock 口径，真栈留 T029）；其 T028 的锁 tag 重测/canonical 回写在 P6 尾部（依赖 T031 tag，本会话以草稿交付为界）。
**硬门**：实施任务（T003 起）执行前必须完成 T002 PRE-REVIEW（高风险，AGENTS §4）；证据一律 `.tmp/review/AI-STREAM-V2-01-consumer/`，不提交。
**Tests**：本包按高风险纪律全量含测试任务；red seam 先行；完成=工作已执行且达标，不是仅改码。

## Phase 1: Setup

- [x] T001 Bind `github.com/lWoHvYe/mall-ai/contracts/ai v1.0.1-0.20270101073409-e52bc1ceb10b`（FROZEN e52bc1c）in go.mod/go.sum, verify `go build ./...` green and `PayloadJson` present（done in ea406358）

## Phase 2: Foundational（阻塞所有 user story）

- [ ] T002 [Foundational] 高风险实施前独立预审：新上下文只读审 spec/plan/tasks/analyze/research/contracts + 冻结契约原件，报告写 `.tmp/review/AI-STREAM-V2-01-consumer/PRE-REVIEW.md`（不提交）；blocker 清零才允许进入 Phase 3+
- [ ] T003 [Foundational] 在 `internal/platform/metrics/metrics.go` 增加 `AIUnknownEvents` CounterVec（label：`service`、`kind`∈{unknown-type,bad-payload,interrupt-reserved}）并注册（对齐现有 `AIRequests` 注册模式），保证测试可经 `testutil.ToFloat64` 断言
- [ ] T004 [Foundational] 在 `internal/platform/bff/cb_scenarios_test.go` 建场景 harness（US3 的 CDC 前置，归属见依赖段）：`go list -m -f {{.Dir}}` 解析 contracts/ai 模块目录 → 读 `cb/scenarios/*.yaml`（yaml.v3）→ 场景模型（`input_events`/`expected_events`/`expected_consumer_behavior`/`invariants`/`forbidden_events`）→ `input_events.payload` 序列化进 `AIChatEvent.PayloadJson`；harness 自检（7/7 可加载、映射确定）——先于降级实现存在即 red（SSE2-AC-06 前置）

## Phase 3: User Story 1 - BFF v2 转发与未知事件降级 (P1)

**Independent Test**：`go test ./internal/platform/bff/ -count=1`（帧级 + 场景 harness）即可完整验证本 story 并交付"降级不断流"价值。

- [ ] T005 [US1] RED：在 `internal/platform/bff/aistream_test.go` 新增 v2 帧级红测试（实现前先跑红，输出存 `.tmp/.../RED-US1.log`）：`tool_call/tool_result/usage` 的 `payload_json`→SSE `payload` 对象重封装；未知类型（`future_event`）skip + `OnUnknown` 恰一次 + 流续 + 无 error 帧；v1 `tool` 同降级路径不转发；`done`/`error` 终态后 0 帧；断流合成 error 不追加 done；非法 `payload_json` 走降级（负例断言 0 副作用）
- [ ] T006 [US1] 实现 `internal/platform/bff/aistream.go` v2 转发单点：观测注入参数（`OnUnknown(type,kind)`）；9 类词表；`payload` 重封装；词表外/坏 payload→skip+观测+不断流；`interrupt`=解析+warn（kind=interrupt-reserved）+不转发+不断流；mid-stream 合成保持 last known 非空 turn_id、无值省略字段（data-model.md E1.`payload`、E2.不变量、E3.`合成 error`；contracts/sse-forwarding.md §2）——T005 转绿，既有 turn-id 回归测试保持绿
- [ ] T007 [US1] 接线两 handler：`internal/services/gateway/ai_handlers.go` 与 `internal/services/admin/ai_handlers.go` 传入观测（logger warn + `metrics.AIUnknownEvents`，service 标签 gateway/admin）；HTTP 状态映射/120s/WithoutCancel/CloseSend 等既有面零改动
- [ ] T008 [US1] 补齐 admin 链路 SSE 帧级测试 `internal/services/admin/ai_chat_sse_test.go`：经 admin handler 断言 v2 帧与降级（历史缺口，SSE2-AC-05）
- [ ] T009 [US1] 扩展 `internal/services/gateway/ai_handlers_test.go` 真 gRPC seam（`gatewayAIChatServer`）：Server 端发 v2 事件（含 tool_call payload_json）跑 `/mall.ai.v1.AIService/Chat` 全链断言；`-count=2` 稳定性
- [ ] T010 [US1] 场景 CDC consumer 断言在 T004 harness 上全绿：`unknown-type-degradation`（forwarded=[delta,delta,done]、dropped_with_warn=1、stream_broken=false）、`turn-identity`（含合成 error turn_id 同值）、`error-then-no-done`、`single-tool-roundtrip`、`parallel-tool-calls`、`draft-action`；`direction: provider` 的 `interrupt-reserved-negative` 按 data-model.md E4 转译为"本仓所有 consumer 测试输出无 interrupt 帧"负例（SSE2-AC-06）

## Phase 4: User Story 2 - 两前端解析重做 (P1)

**Independent Test**：`cd frontend && pnpm typecheck && pnpm test` + E2E route mock v2 三剧本；不依赖后端实现完成。

- [ ] T011 [US2] RED：`frontend/packages/api/scripts/gen-cb-events.mjs` 生成脚本（读 contracts/ai 模块内 `cb/events.schema.json`，产出判别联合到 `frontend/packages/api/src/generated/cb-events.ts`，版本头=go.mod 绑定 pseudo-version；9 类 + `CBEventUnknown` 兜底；per-type required 按 allOf if/then——data-model.md E5.`CBEvent`）；vitest `frontend/packages/api/src/__tests__/cbEvents.gen.spec.ts` 断言 union 分支/版本头与 go.mod 一致（先红：脚本不存在）
- [ ] T012 [US2] 共享帧解析：`frontend/packages/api/src/sseFrames.ts` + vitest（分帧、坏帧 warn+skip、`done|error` 终态、未知 type→`CBEventUnknown` 告警不抛）；`frontend/apps/storefront-web/utils/sse.ts` 与 `frontend/packages/api/src/client.ts`（`AdminAIChatEvent`/`parseAdminAIChatChunk`）收敛引用生成类型，删除 v1 `tool` 语义（SSE2-AC-07/08 解析层）
- [ ] T013 [US2] `frontend/apps/storefront-web/components/AiAssistant.vue`：`applyEvent` 按 v2 判别联合重做——tool_call/tool_result 工具状态展示、usage 轻量展示、未知/坏帧单帧忽略（warn）、`turn_id` 进类型、断流/done 终止保持；vitest 补 `utils/aiEvents.test.ts`
- [ ] T014 [US2] `frontend/apps/admin-web/src/views/ai/AiChatView.vue` + `src/__tests__/adminAiStream.spec.ts`：v2 事件渲染与降级容忍；`campaign_draft` action 判定与 HITL 入口行为等值（不放宽）；`!finished` 兜底保持（SSE2-AC-08）
- [ ] T015 [US2] E2E：`frontend/e2e/storefront-ai-context.spec.ts` 手写 v1 SSE fulfill 全部切 v2 事件流，并新增三剧本（单工具环+usage、未知类型/坏帧夹带、断流→error UI）；`frontend/e2e/` 新增/扩展 admin v2 route-mock spec（含 campaign_draft 判定面）；同 head `--count=1` 连跑两次记录（SSE2-AC-12 本地口径）
- [ ] T016 [US2] 前端全门执行达标：`pnpm typecheck && pnpm test && pnpm build`（两 app + @mall/api）全绿，输出存证据目录（任务完成=全绿非仅改码）

## Phase 5: User Story 3 - CDC 同源与版本闸门 (P2)

**Independent Test**：`scripts/check-contracts-ai.sh` 自测 + 场景 harness 独立跑。

- [ ] T017 [US3] `scripts/check-contracts-ai.sh`：解析 go.mod `contracts/ai` 行——正式 semver tag=PASS；pseudo-version/replace=FAIL+指引；`--require-tag` 强制 pre-main 口径；内置自测用例（fixture go.mod 两形态）；接入 `make verify`/`scripts/` 检查链并在 `docs/contracts.md` 加一行说明（SSE2-AC-11）
- [ ] T018 [US3] `docs/openapi/gateway.yaml`/`docs/openapi/admin.yaml` AI chat SSE 描述切 v2 事件集（响应体仍 `type: string`；FR-011）；`scripts/check-contracts.sh` openapi drift 门保持绿

## Phase 6: Polish & 收口（含跨切面验证）

- [ ] T019 全量回归：`go vet ./...` + `go test -race ./internal/... -count=1` + `go test ./internal/services/gateway/ -run 'AIChat|CBSce' -count=2`（实现后同 head 双跑）+ 前端双跑记录；证据 `.tmp/review/AI-STREAM-V2-01-consumer/`
- [ ] T020 [P] BINDING consumer 行状态更新回报：写交接文本（本仓分支/SHA/绑定 pseudo-version/验证结论）入 `.tmp/.../BINDING-CONSUMER-HANDOFF.md`——**不直接写 mall-ai 仓**（单写会话规则），交 root/mall-ai 会话落行
- [ ] T021 [P] `specs/README.md` 0042 行状态随本包推进更新（draft→待审），Change delta 映射位注保持
- [ ] T022 `/speckit-converge` 闭环：残余缺口回写 tasks 或声明 Converged；作者交接声明（含 T027 真 UAT 栈、T028 锁 v1.1.0 重测、SPEC-0021/0022 canonical 回写三项已知延后项与依赖；**并为 Release record 备妥披露输入**：排空切换窗口、新旧互读不假设、v1 `tool` 降级容忍面——SSE2-AC-10）
- [ ] T023（延后，依赖 T031 tag）锁 `contracts/ai v1.1.0` 重测全链 + guard 换 tag 口径复核 + Release 时回写 SPEC-0021 §4/§5/§6、SPEC-0022 §2/§5 条款（映射位按 spec Change delta 注）；本会话不执行，交接披露

## Dependencies & Completion Order

- T002（PRE-REVIEW 硬门）→ Phase 3/4/5 开工；T003、T004 先于 T005/T010。
- US1 内：T005(red) → T006 → T007/T008/T009 → T010；US2 与 US1 可并行（不同文件域）；US3 的 T017/T018 独立。
- T019 依赖全部实现任务；T022 依赖 T019；T023 依赖 mall-ai T031。
- 合 main 红线：T023 锁 tag 完成前不得合入（guard 兜底）。

## Parallel Examples

- T003 ∥ T004（不同文件）；US1（T005–T010，Go）∥ US2（T011–T016，前端）∥ T017/T018；T020 ∥ T021。

## Implementation Strategy

- **MVP = Phase 2 + US1**：BFF 单点 v2 + 降级可观测 + 场景 CDC 绿——已可独立验证 SSE2-AC-01..06（对外行为主面）。
- 增量 2 = US2（前端重做，独立验收）；增量 3 = US3 机制门；收口 = Phase 6。
- 每步提交到 `0042-ai-bff-event-v2`；红证据先于实现提交到 `.tmp/`。
