# Implementation Plan: AI BFF/前端事件协议 v2 消费切片

**Branch**: `0042-ai-bff-event-v2` | **Date**: 2027-01-01 | **Spec**: [spec.md](./spec.md)

**Note**: `/speckit-plan` 产物。设计权威分层：事件语义/载荷 = mall-ai `contracts/ai/cb/` @FROZEN `e52bc1c`；本 plan 只定消费侧落点与机制。

## Summary

BFF 两条链路（gateway/admin）共用 `internal/platform/bff.ProxyAIStream` 单点：升级为 v2 事件集转发（`payload_json`→SSE `payload` 重封装）、未知类型降级 skip+warn/metrics+不断流（正式 AC 化，替换现有静默 fall-through）、mid-stream error 合成保持 last known turn_id。测试以 mall-ai 场景源（go.mod 绑定的 `contracts/ai@e52bc1c` pseudo-version）做双侧 CDC；版本纪律由 pre-main guard 脚本承接。前端两 app（storefront Nuxt / admin-web Vite）解析重做：类型由 C-B schema 生成链产出并入库绑定版本，解析器逐帧容错。

## Technical Context

- **Language/Version**: Go 1.27（repo-local env，`scripts/dev-env.sh`，`GOPROXY=off` 离线缓存 + `GOSUMDB=off`）；前端 TS（pnpm 12 + turbo，storefront=Nuxt 3.21、admin-web=Vite+Vue3）。
- **Primary Dependencies**: `github.com/lWoHvYe/mall-ai/contracts/ai`（已绑定 pseudo-version `v1.0.1-0.20270101073409-e52bc1ceb10b`，`AIChatEvent.payload_json` 在案）；Prometheus（`internal/platform/metrics`）；前端 openapi-typescript（既有生成链，不动）+ 新增 C-B 事件生成脚本（Node，无新重依赖）。
- **Storage**: N/A（无 schema/migration）。
- **Testing**: go test（httptest/fake stream/真 gRPC seam 已有模式）+ 新增场景 harness（`go list -m` 解析模块目录读 yaml）；前端 vitest + Playwright（route fulfill）；E2E 同 head ×2。
- **Target Platform**: Linux 服务（gateway/admin BFF）+ Web 前端。
- **Project Type**: Web 服务（BFF）+ monorepo 前端 + 跨仓消费切片。
- **Performance Goals**: 无新增数值目标（Q1 数值判定 seam 在 mall-ai 侧）；本仓断流→合成 error 保持既有即时性。
- **Constraints**: 120s AI 流超时/`WithoutCancel` 不变；首 `Recv` 前不写 header（真实 HTTP 状态）不变；不触 C-C/api 与业务服务。
- **Scale/Scope**: 后端 ~4 个包 + 1 guard 脚本；前端 2 app + 1 共享包 + 2 E2E spec；无新目录树。

## Constitution Check

*GATE：Phase 0 前检查，Phase 1 后复查。*

| 宪法条款 | 检查 | 结论 |
|---|---|---|
| I. Spec 是行为契约 | AC 表只写行为（SSE2-AC-01..12），验证在 Tasks/Review；权威外置不复制契约本体 | PASS |
| II. 人类决定与审查 | 高风险定级：实施前独立预审 + 实施后独立代码/测试审查（本会话外新上下文），human 批准/合门独立 | PASS |
| III. 工程不变量 | 不新增状态所有权；不改 Redis/写边界；单点转发不扩散；无无关重构 | PASS |
| IV. 验证与流程 | red seam 先行、负例 0 副作用、场景同源 CDC、E2E 同 head×2、race；不用 unit-only 代替 outcome | PASS |
| V. 提交边界 | 证据入 `.tmp/review/AI-STREAM-V2-01-consumer/` 不提交；只提交 Spec Kit 主体/代码/测试/生成物 | PASS |

Phase 1 后复查：设计未引入新权威点、新依赖（除已登记契约绑定）与新状态 → 维持 PASS。

## Project Structure

### Documentation（本包）

```text
specs/0042-ai-bff-event-v2/
├── spec.md  plan.md  research.md  data-model.md  quickstart.md
├── contracts/sse-forwarding.md   # 本仓拥有的 BFF→前端 SSE 线格式消费契约
├── checklists/requirements.md
└── tasks.md                      # /speckit-tasks 产物
```

### Source Code（真实路径）

```text
internal/platform/bff/aistream.go            # v2 转发单点 + 降级可观测（注入点）
internal/platform/bff/aistream_test.go       # v2 帧映射/降级/终态/mid-stream 断言（red 先行）
internal/platform/bff/cb_scenarios_test.go   # 场景 CDC harness（go list -m → 7 yaml）
internal/platform/metrics/metrics.go         # 新增 AIUnknownEvents 计数器并注册
internal/services/gateway/ai_handlers.go     # 注入 warn/metrics 观测件；行为不变面保持
internal/services/gateway/ai_handlers_test.go# gateway 链路 v2 帧级 + gRPC seam 断言
internal/services/admin/ai_handlers.go       # 同 gateway（Admin:true 差异保持）
internal/services/admin/*_test.go            # admin 链路 SSE 帧级测试补齐（现缺）
scripts/check-contracts-ai.sh                # pre-main guard（contracts/ai 引用形态）+ 生成链 drift 检查
docs/openapi/gateway.yaml  docs/openapi/admin.yaml  # SSE 事件集描述切 v2（FR-011）
frontend/packages/api/src/generated/cb-events.ts     # C-B 生成物（版本头 = go.mod 绑定 SHA）
frontend/packages/api/scripts/gen-cb-events.mjs      # 生成脚本（读模块内 events.schema.json）
frontend/apps/storefront-web/utils/sse.ts(+.test.ts) # v2 解析重做
frontend/apps/storefront-web/utils/aiEvents.ts(+.test.ts) # applyEvent 纯函数化（组件外可测）
frontend/apps/storefront-web/components/AiAssistant.vue
frontend/apps/admin-web/src/__tests__/adminAiStream.spec.ts
frontend/packages/api/src/client.ts          # AdminAIChatEvent/解析 → 引用生成类型
frontend/apps/admin-web/src/views/ai/AiChatView.vue
frontend/e2e/storefront-ai-context.spec.ts   # v1 手搓 SSE fulfill → v2 事件流/降级/断流
frontend/e2e/admin-ai-stream-v2.spec.ts      # 新增 route-mock v2 剧本（Q1 本地口径）
frontend/e2e/admin-ai-turn-action.spec.ts    # 真 UAT 断言保持不 mock + 文件头注记（Q1：真栈执行留 T029；不得 mock 化）
```

**Structure Decision**: 不新增顶层目录；后端改现有单点 + 测试文件内新增 harness；前端生成链挂进既有 `@mall/api` 包，复用 OpenAPI drift 检查同款模式（`scripts/check-contracts.sh`）。

## 设计要点（约束实现）

1. **v2 帧模型**：SSE JSON = `{type,turn_id,...}`；`tool_call/tool_result/usage` 的 `payload_json`（proto string）在 BFF 解析为对象写入 `payload`；解析失败按未知事件降级路径处理（Edge Case）。`interrupt`=已知保留类型：解析+warn+**不转发**+不断流（data-model E4 裁决）。前端永不见 `payload_json`。
2. **降级可观测注入**：`ProxyAIStream` 增加观测参数（`AIObservability{OnUnknown func(eventType, kind string)}`，kind∈{unknown-type,bad-payload,interrupt-reserved}），gateway/admin 各自接 warn 日志 + `metrics.AIUnknownEvents`（Prometheus 名 `mall_ai_unknown_events_total`，labels `service`,`kind`，对齐仓内 `mall_*_total` 平铺惯例）；测试注入捕获件断言恰一次，并经 handler 链用 `testutil.ToFloat64` 断真实接线（PRE-REVIEW N4）。不引新日志框架。
3. **场景 CDC**：harness 用 `go list -m -f {{.Dir}} github.com/lWoHvYe/mall-ai/contracts/ai` 定位模块目录，读 `cb/scenarios/*.yaml`（yaml.v3），构造 fake `AIEventStream`（`direction: both/consumer` 场景进 `ProxyAIStream`，`expected_consumer_behavior`/`expected_events`/`invariants`/`forbidden_events` 逐项断言）。不复制 yaml。
4. **TS 生成链**：`gen-cb-events.mjs` 读同一模块目录内 `cb/events.schema.json`，输出判别联合（9 类按 allOf then 的 required 收窄；`payload` 按类型细分）+ 版本头（go.mod SHA/pseudo-version）；`check-contracts-ai.sh` 重生成做字节 drift 检查（同 openapi 模式）。不引 json-schema-to-typescript（if/then 语义丢失风险，见 research R3）。
5. **前端解析**：共享帧解析（storefront `sse.ts` 与 admin `client.ts` 收敛到 `@mall/api` 的帧解析 + 生成类型）：分帧→`JSON.parse` 容错→type 判别；词表外/坏帧 warn+skip；终态判定只认 `done|error`。v1 `tool` 分支删除（走降级路径）。
6. **pre-main guard**：脚本解析 go.mod 中 `github.com/lWoHvYe/mall-ai/contracts/ai` 行——伪版本（含 `-0.` 时间戳形态）→ FAIL + 指引；纯 semver tag → PASS；供 CI/verify 与本地 make 目标调用（SSE2-AC-11）。

## Complexity Tracking

无宪法违例，无需豁免。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：无本仓新 ADR（映射位裁决=spec Change delta 注；理由：两 canonical 为紧凑 backfill spec，先例 SPEC-0037 合入方式）。跨仓 INV：AI-TA-01（turn_id 同值）为回归保持项；MUST NOT 在本仓复制 C-B 字段权威、MUST NOT 以草稿 SHA 进 main（BINDING 规则 + guard）。
- **状态所有权/异常恢复**：无新增状态写入方；SSE 转发无状态。切换窗口=排空发布，新旧互读不假设；回滚=回退 BFF 镜像（v1 事件在 v2 BFF 下自然走降级，不毁流——这是降级 AC 的回滚安全属性）。
- **测试**：red seam 先行（未知类型 warn/metrics 断言与 payload 重封装先红后绿，证据 `.tmp/`）；负例（非法 `payload_json`、空 turn_id、终态后事件、坏帧）断言 0 副作用与不断流；gateway 真 gRPC seam 测试扩展 v2 事件并在实现后同 head 连跑两次 + `go test -race`；前端 vitest 逐帧容错 + E2E route mock v2/降级/断流同 head×2。admin 链路补齐帧级测试（历史缺口）。
- **范围**：上表路径之外不动；`interrupt` 只作保留词解析容忍不实现产生；不改 `internal/services/gateway|admin` 其余路由、不动 C-C api、不改业务服务与 AI 域 canonical。
