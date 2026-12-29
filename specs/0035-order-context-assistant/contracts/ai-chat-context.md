# Contract — AI Chat record context

**Change**: `AI-CONTEXT-ASSIST-01` / SPEC-0035

**Canonical**: [SPEC-0007](../../0007-ai-chat/spec.md), [SPEC-0021](../../0021-gateway/spec.md)

**Status**: draft design contract; implementation pending.

## 1. Public BFF contract

`POST /api/v1/ai/chat` (SSE) 增加**可选** `context`；其余字段和 SSE 事件保持不变。

```json
{
  "session_id": "string",
  "message": "string",
  "context": {
    "kind": "order",
    "ref": "ORD-..."
  }
}
```

- `context` 缺省/null：旧行为；无记录读取；无新增字段进入模型。
- `kind`：仅 `order` 或 `after_sale`；大小写敏感（实现应 trim 后按允许值校验）。
- `ref`：去首尾空白后非空、长度 1..64、不得含 CR/LF/控制字符。客户端引用不是授权或事实来源。
- `user_id` 仍只由访问令牌派生；body 中任何用户身份字段均不可覆盖。`context` 不能携带任意用户 id。
- 请求体增加 context 后仍保持 `additionalProperties: false`；OpenAPI 必须声明 context 对象及嵌套字段约束。
- 校验失败（形状/类型/长度）在 BFF 返回 `400 invalid`；AI 服务仍做防御性校验。
- 该字段只支持客户 Chat；admin Chat 不发送/不解析客户上下文。若 admin 请求携带 context，AI 服务 MUST 忽略且不读取客户记录，admin 行为不变。

## 2. gRPC contract（additive）

```proto
message AIChatContext {
  string kind = 1; // "order" | "after_sale"
  string ref  = 2; // public order_no / after_sale_no
}

message AIChatRequest {
  // existing fields 1..4 unchanged
  AIChatContext context = 5;
}
```

- 不新增 RPC、事件类型或响应字段；`subsequent turn`、`turn_id`、action/draft/attribution 等语义不变。
- 兼容性：旧客户端不设置字段 5；新客户端可忽略服务端未使用的扩展字段。生成代码只通过 `make proto` 产生，不手改 `api/gen`。

## 3. AI service behavior

1. 通过现有输入校验和 Turn/预算/限流，绑定请求身份。
2. 若为非 admin 且存在 context：
   - 校验 kind/ref；使用现有只读客户端读取记录（订单按 request `user_id`；售后按返回记录 `user_id` 校验归属），读取预算 5s；
   - 生成安全投影快照（见 [data-model.md](../data-model.md)）；
   - 读取失败时 fail-closed：非法输入 `InvalidArgument`；不存在/非属主统一 `NotFound`，不区分原因；依赖不可用 `Unavailable`。**不调用模型、不追加 session、不产生 action。**
3. 通过校验后，把快照作为本次请求的 system message 前置；不作为会话历史追加。无 context、admin 请求、旧客户端不进入该分支。
4. 回答继续经过既有模型/工具/SSE/Turn/Action/偏好/预算/熔断路径。上下文字段不覆盖任何既有状态。

### Error mapping

| gRPC/AI outcome | Public BFF | 用户可见语义 |
|---|---|---|
| `InvalidArgument` | HTTP 400 | 当前上下文格式不可用；不读取记录 |
| `NotFound`（不存在或非当前用户，统一） | HTTP 404 | 当前记录上下文不可用；不泄露是否存在 |
| `Unavailable` | HTTP 503 | 助手/依赖暂不可用；页面业务不受影响 |
| `ResourceExhausted` | HTTP 429 | 既有配额/限流语义 |
| 无 context 的成功 | HTTP 200 SSE | 与当前版本一致 |

服务端错误消息不得回显客户端原始 ref 或下游错误详情；日志不得新增 PII/原始 ref 记录。

## 4. Storefront UI contract

- 订单详情页：在订单成功加载且 AI 可用时显示页面级“问 AI”入口；点击后打开/切换到现有助手面板，活动上下文为该订单。
- 售后详情页：同样显示页面级“问 AI”，活动上下文为该售后单；显示关联订单号。
- 上下文面板：显示“当前订单/售后单：<ref>”，提供移除上下文、返回通用助手；由页面数据确定性生成已有页面入口（如查看关联订单/售后列表）；不渲染模型生成的任意 URL。
- 全局悬浮入口：始终打开/切换到无上下文对话；不因当前页面曾设置上下文而自动绑定。
- 上下文变更、移除或页面卸载：中止在途请求并清空旧 episode 的可见消息；为新 episode 生成独立 session ID；不静默复用上一记录。
- AI disabled/unavailable：页面级入口不显示；页面业务操作仍可用。带上下文请求失败时显示通用“当前上下文不可用”，允许移除后继续通用咨询，不假装已回答。
- 请求体在上下文激活时每轮都带 `context`；移除后不再发送。SSE 继续使用现有解析与事件显示逻辑。

## 5. Out of scope / invariants

- 不新增写 RPC、写工具、业务状态、审批、数据库迁移、Redis 业务 key 或 admin 能力。
- 不修改订单/售后的权威读取语义、工具所有权检查、现有 AI 工具 allowlist。
- 不把上下文做成长期记忆、跨用户共享、自动推断或主动通知。
- 真实模型 live 结果未运行前，不得声称上下文回答质量已验证。
