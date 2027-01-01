# Consumer Contract: BFF SSE v2 转发线格式（本仓权威）

> 事件语义/载荷结构权威 = mall-ai `contracts/ai/cb/`（`events.schema.json` + `wire-mapping.md`）@FROZEN `e52bc1c`。本文件是本仓对 **BFF→前端 SSE 线格式** 与 **降级/观测行为** 的接口契约声明（SPEC-0021 §4 / SPEC-0022 §2 的 v2 条款落点），Release 时回写 canonical；不复制事件字段权威表。

## 1. 传输

- 端点：`POST /api/v1/ai/chat`（gateway，authed）、`POST /api/admin/v1/ai/chat`（admin，admin+flag）。
- 响应：`text/event-stream`；帧=`data: <json>\n\n`，逐帧 flush；无 `event:`/`id:` 行。
- 首事件先 `Recv` 成功才写 200 header；失败映射真实 HTTP 状态（429/503/404/400 经 `bff.RemoteError`），不发 200+error 帧（既有行为保持）。
- 流超时 120s `WithoutCancel`（两链路一致，SPEC-0022 §3）。

## 2. 转发规则（对齐 wire-mapping 的 consumer 半区）

| 上游 type | BFF 行为 |
|---|---|
| `delta` / `error` / `done` | 透传字段（`delta`/`error`/仅终态标记）+`turn_id` |
| `draft` | 透传 `draft_json`/`action_id`/`action_type`/`turn_id` |
| `attribution` | 透传 `attribution_json`/`turn_id` |
| `tool_call`/`tool_result`/`usage` | `payload_json` → 解析为 JSON 对象写 `payload`；其余字段透传 |
| `interrupt` | 已知保留：解析 + warn（独立观测位）+ 不转发 + 不断流 |
| 词表外（含 v1 `tool`） | skip + warn + metrics `+1` + 不断流（SSE2-AC-02） |
| `payload_json` 非法 JSON | 按词表外降级路径处理（同一观测位） |

- `done`/`error` 为终态帧：写出后本流无任何后续帧。
- mid-stream `Recv` 错误：合成 `{type:"error",error:"assistant stream interrupted",turn_id:<last known 非空，缺省省略字段>}`。
- 帧内字段名与 mall-ai `expected_events` 逐字段一致（CDC 断言基准）。

## 3. 观测契约

- warn 日志：未知类型每事件一次，含 type 名与 service 标签；`interrupt` 保留词单独 warn（可 grep 区分）。
- metrics：`mall_ai_unknown_events_total` CounterVec（labels：`service`∈{gateway,admin}、`kind`∈{unknown-type,bad-payload,interrupt-reserved}）；`interrupt` 独立 kind，测试钉住"unknown≠interrupt"。

## 4. 版本与降级纪律

- 本仓事件 TS 生成物与 Go 绑定同源：`contracts/ai` go.mod 版本 = TS 产物版本头；drift 由 `scripts/check-contracts-ai.sh` 判定。
- 合 main 红线：go.mod 引用必须为正式 semver tag（目标 `v1.1.0`）；pseudo-version/replace → guard FAIL。
- 前端解析必须容忍：词表外 type、多余未知字段、单帧坏 JSON——单帧降级不毁会话。
