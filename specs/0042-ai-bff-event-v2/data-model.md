# Data Model: SPEC-0042 消费切片

本变更无持久化 schema、无迁移；实体全部是传输/测试态。字段级权威在 mall-ai `contracts/ai/cb/events.schema.json` @e52bc1c，本文件只登记本仓内的形态与判定规则。

## E1 SSE v2 帧（BFF→前端，线格式）

| 字段 | 来源（proto `AIChatEvent`） | 规则 |
|---|---|---|
| `type` | `type` | v2 词表 9 类；词表外→E2 降级，不转发 |
| `turn_id` | `turn_id` | 全事件同值（AI-TA-01）；空值不更新 last known |
| `delta` | `delta` | 仅 `delta` 类型 |
| `payload` | `payload_json`（JSON 解析后的对象） | 仅 `tool_call/tool_result/usage`；解析失败→降级；`interrupt` 见 E4（解析+warn，不转发） |
| `error` | `error` | 仅 `error` 类型；mid-stream 合成见 E3 |
| `draft_json`/`action_id`/`action_type` | 同名 | `draft` 类型三件套；判定面不变（FR-008） |
| `attribution_json` | `attribution_json` | 原样 |

- 帧格式保持 `data: <json>\n\n` + 逐帧 flush；无 `event:` 行（前端兼容现状）。
- `tool`（v1）不在词表：按未知事件降级，即切换后不再产生 `tool` 帧。

## E2 未知事件降级（行为状态机）

`收到事件 → type∈词表? ─是→ 正常转发`
`└ 否 → skip（不写帧）+ OnUnknown(type)（warn 日志 + metrics +1）→ 继续读下一事件`

不变量：不产生 error 帧、不关流、不丢后续事件、不追加历史（0 副作用）。计数粒度=每事件一次。

## E3 合成 error（mid-stream 失败）

`Recv 非 EOF 错误 → 写 {type:"error",error:"assistant stream interrupted",turn_id: lastKnown} → 停流`
`Recv io.EOF → 静默收尾（不合成）`
`lastKnown 为空 → turn_id 字段省略（不伪造）`

## E4 场景夹具（测试态）

场景 yaml 字段：`id`、`direction(consumer|both|provider)`、`input_events`（consumer 向：BFF 入参）、`expected_events`、`expected_consumer_behavior{forwarded,dropped_with_warn,stream_broken}`、`invariants[]`、`forbidden_events[]`。harness 将 `input_events` 映射为 `*aiv1.AIChatEvent` 序列（`payload`→`payload_json` 字符串），断言 SSE 输出帧序列与观测计数。`direction: provider`（`interrupt-reserved-negative`）是产生端负例守卫，consumer 侧转译为：本仓任何 consumer 测试输出流中不出现 `interrupt` 帧。BFF 对 `interrupt` 的裁决（对齐 wire-mapping"按已知类型解析占位、warn、不断流"+ 阶段 2 产生端缺席 + SSE2-AC-06）：**已知类型、解析并 warn（独立于 unknown 计数），不转发、不断流**——不向 UI 传播无渲染语义的占位帧；产生端保证由 mall-ai T018 场景 conformance 承担。

## E5 前端事件模型（生成物）

`CBEvent` 判别联合：`CBEventDelta | CBEventToolCall | CBEventToolResult | CBEventInterrupt | CBEventDraft | CBEventAttribution | CBEventUsage | CBEventDone | CBEventError | CBEventUnknown`。
- `CBEventUnknown = { type: string; turn_id?: string; [k: string]: unknown }` 仅供解析器兜底（消费方 switch default 即它）。
- per-type 必填字段按 schema `allOf.if/then.required` 生成（如 `CBEventUsage.payload` 含三 token 必填）。
- 版本头：`// contracts/ai <pseudo-version|tag> @<SHA> — generated, do not edit`。
