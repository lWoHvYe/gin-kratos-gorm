# Data Model — 客户订单与售后上下文助手

**Date**: 2026-12-29

**Feature**: [spec.md](./spec.md)

## 1. ChatRecordContext（请求级输入，不持久化）

| Field | Type | Rules |
|---|---|---|
| `kind` | enum-like string | 仅允许 `order` / `after_sale`；空或未知值视为无效 |
| `ref` | string | 页面公开单号；去空白后非空、长度有界、不得含控制字符；不是身份凭证 |

**Source**: 订单详情页为 `order` + `order.order_no`；售后详情页为 `after_sale` + `afterSale.after_sale_no`。

**Lifecycle**: 只存在于一次 Chat 请求/当前前端上下文 episode；不写入 session、偏好、Redis 业务状态或数据库。

**Relationship**: 一个请求最多携带一个 context；一个 context 最多解析一笔当前用户拥有的记录。

## 2. ContextSnapshot（服务端派生的只读投影，不持久化）

服务端用请求 `user_id` 读取权威记录后生成；作为本次模型输入的 system message 内容，不追加到会话历史。

### Order snapshot（来自 `pb.Order`）

- `order_no`、`status`
- `pay_cent`、`paid_cent`、`refunded_cent`、`refund_status`、`refund_state`
- `shipment_status`、`package_count`、`warehouse_count`
- `available_actions`（有界、保持服务端顺序）
- 商品投影：`name` + `quantity`（有界）
- 履约分组投影：`group_no`、`warehouse_id`、`status`、`refund_state`、`refund_review_required`；组级动作 `group_actions` 的 `group_no` + `action`（有界）
- **明确排除**: `receiver_name`、`receiver_phone`、`receiver_address`、原始 `applied_promotions_json` 及任何未列出的 PII/自由文本。

### AfterSale snapshot（来自 `pb.AfterSale`）

- `after_sale_no`、`order_no`、`type`、`status`
- `amount_cent`、`effective_amount_cent`、`refunded_cent`
- `refund_no`、`amount_state`、`restock_state`
- **明确排除**: `user_id`、`reason`、`responsibility_*`、用户填写的退货物流文本、items 明细；不把未在页面/回答所需范围内的内部责任字段注入模型。

### Snapshot rules

- 只由当前请求身份可以读取的记录生成；未拥有/不存在返回泛化 `NotFound`，不生成 snapshot。
- 快照字段有长度/条数上限；不得包含完整对象 JSON、密钥、内部配置或跨用户信息。
- 快照只用于当前请求的模型上下文；不改变订单/售后记录，也不成为新的写入方。

## 3. Existing entities（只读引用）

| Entity | Owner | 本 change 的访问方式 |
|---|---|---|
| Order | Order service | 通过现有 `orderClient.GetOrder` 读取，身份来自请求；只读 |
| AfterSale | After-sales service | 通过现有 `afterSalesClient.GetAfterSale` 读取，并按返回 `user_id` 校验归属；只读 |
| OrderFulfillmentGroup / OrderGroupAction | Order/Fulfillment | 仅作为订单快照字段读取 |
| Chat session / turn | ai-chat | 沿用现有 key、TTL、单活跃 turn、append 语义；上下文不写 session |
| AI tools allowlist | ai-tools-hitl | 不增加/修改工具；上下文解析不是模型工具 |

## 4. Frontend ConversationEpisode（客户端状态，不提交到服务端作为业务状态）

| Field | Type | Rules |
|---|---|---|
| `context` | `{kind, ref, label, href}` or null | 仅由详情页“问 AI”或上下文切换设置；通用入口为 null |
| `links` | `{label, to}[]` | 由当前页面记录数据和已有路由确定性生成；不接受模型生成 URL |
| `sessionId` | string | 每个 context episode 独立；上下文变更/移除时重新生成，旧会话不再复用 |
| `messages` | visible UI state | context episode 变更时清空；在途请求中止；不把旧记录消息带入新 episode |
| `available` | boolean | 来自现有 `/api/v1/ai/status`；不可用时不显示上下文入口 |

**State transitions**

1. 页面点击“问 AI” → `context = current record`，打开新 episode。
2. 移除上下文/返回通用 → `context = null`，中止在途请求，清空消息，生成通用 episode。
3. 切换到另一记录或离开详情页 → 清理旧 context（页面粒度，不静默继承）。
4. 通用悬浮入口 → 清除 context（若存在），打开无上下文 episode。

## 5. Error/Validation Matrix

| Condition | BFF/服务行为 | 证据要求 |
|---|---|---|
| 无上下文 | 保持原 Chat 行为 | 现有无上下文字段回归测试 |
| `kind`/`ref` 缺失或非法 | `InvalidArgument`（BFF 或 AI 服务防御性拒绝） | 400/无效参数测试；不调用模型/不读取记录 |
| 记录不存在/不属于当前用户 | 泛化 `NotFound`；不区分两种原因 | 负例断言无数据、无模型调用、无 session/business 变更 |
| 订单/售后读取依赖不可用 | `Unavailable`（或既有 AI 失败语义） | 失败不阻断页面/主链路；不伪造答案 |
| 上下文有效 | 读取一次、生成安全快照、注入 system message，再进入现有模型流程 | 后续 turn/action/preference/session 行为保持 |
| admin 请求携带上下文 | MUST 忽略，不读取客户记录，admin 行为不变 | admin 回归/负例 |
