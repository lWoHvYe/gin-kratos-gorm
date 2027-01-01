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

## E4 场景夹具（测试态）与逐场景转译表

场景 yaml 字段：`id`、`direction(consumer|both|provider)`、`traces[]`、`notes`、`input_events`、`expected_events`、`expected_consumer_behavior{forwarded,dropped_with_warn,stream_broken}`、`invariants[]`、`forbidden_events[]`。harness 将事件映射为 `*aiv1.AIChatEvent` 序列（对象 `payload` → `PayloadJson` 字符串），断言 SSE 输出帧序列与观测计数。**同源≠透传直通**：consumer 侧按此表转译，防"透传即通过"假绿（PRE-REVIEW M1）。

**转译通则**
1. 有 `input_events`（仅 consumer 向）：直接作 BFF 输入；`expected_consumer_behavior`/`expected_events` 作输出断言。
2. `direction: both` 无 `input_events`：`expected_events` 兼作输入与期望输出（BFF 应 1:1 转发；输出=输入帧逐字段等值即契约成立）。
3. **合成 error 事件**（`x-source: bff-mid-stream-synthesis`，或 error 文本恰为合成文案且上游终态为断流）：从输入序列**剔除**，改为在该位置注入非 EOF `Recv` 失败——必须命中合成分支（AGENTS §4 目标分支断言）。
4. 输入缺 `turn_id`：注入固定 `t-<scenario>`（turn-identity 用 `t-fixed`），满足"服务端签发"前提；输出断言含 turn_id 等值。
5. 产生端不变量 consumer 侧判定表：`usage-before-done`/`error-terminal-no-done`/`turn_id-equal-all-events`/`result-pairs-match-calls-by-name`/`at-most-one-action-event-per-turn`/`draft-requires-action-identity` = consumer 可断言；`no-aggregation-before-first-delta` = **N/A（consumer 无从判定聚合；由 mall-ai provider conformance 承担），理由记录于测试注释**。
6. `direction: provider`（interrupt-reserved-negative）：consumer 转译=全局输出负例守卫——本包所有场景测试输出流中不得出现 `interrupt` 帧；另加注入用例（输入含 interrupt → 不转发、warn kind=interrupt-reserved、不断流）。

**逐场景表**：`unknown-type-degradation` 规则1+4；`single-tool-roundtrip` 规则2+4+5；`parallel-tool-calls` 规则2+4+5；`draft-action` 规则2+4+5；`turn-identity` 规则2+3+4（t-fixed 全事件等值，含合成帧）；`error-then-no-done` 规则2+3+4（合成 error 文本恰为合成文案，命中规则3）；`interrupt-reserved-negative` 规则6。

## E5 前端事件模型（生成物）

`CBEvent` 判别联合：`CBEventDelta | CBEventToolCall | CBEventToolResult | CBEventInterrupt | CBEventDraft | CBEventAttribution | CBEventUsage | CBEventDone | CBEventError | CBEventUnknown`。
- `CBEventUnknown = { type: string; turn_id?: string; [k: string]: unknown }` 仅供解析器兜底（消费方 switch default 即它）。
- per-type 必填字段按 schema `allOf.if/then.required` 生成（如 `CBEventUsage.payload` 含三 token 必填）。
- 版本头：`// contracts/ai <pseudo-version|tag> @<SHA> — generated, do not edit`。
