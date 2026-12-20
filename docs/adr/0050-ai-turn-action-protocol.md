# 0050 — AI Turn / turn-scoped Action 协议 v1

| 项 | 值 |
|---|---|
| Status | **PROPOSED 2026-12-20**（待 human Spec/ADR 批准） |
| Change ID | `AI-TURN-ACTION-01` |
| Tier | R3 高风险：权限/审批、AI 写安全入口、状态机/并发 |
| Date | 2026-12-20 |
| Deciders | human（待批准）；lead |
| Related | [SPEC-0032](../../specs/0032-ai-turn-action-protocol/spec.md)、SPEC-0006、SPEC-0007、ADR-0004 §4/§5、ADR-0019、ADR-0020 |

## 背景

[ADR-0004](../../docs/adr/0004-p3-0-contract-and-production-scope.md) 明确要求 P3-1 先有 AI Turn/Action protocol 的 Spec/ADR，覆盖 turn identity、session concurrency、draft/confirm、cancellation、recovery 与 mesh read-only allowlist。现状是 Chat 每次请求没有 turn 身份，同一 session 可并发写历史；`draft_cart` 与 admin campaign HITL 都只有草案 ID/checkpoint ID，不绑定到产生它的某次 AI 处理；admin campaign HITL 的 Start 还可不经 Chat 直接创建 checkpoint。P3-1 因此仍 blocked。

本 ADR 只定义并交付 **v1 有界协议**：不新增业务动作、不让 AI 直接写业务状态；把现有两个只读草案动作（客户 `draft_cart` 与 admin campaign HITL）绑定到成功的 turn，并补齐 turn identity/单会话并发/取消/有界恢复。

## Decision

1. **Turn identity。** 每个被接受的 `AIChat` 请求由服务器生成 opaque `turn_id`；客户端/模型不能指定它，也不能用它当授权。该 turn 的每个 `AIChatEvent` 带同一 `turn_id`。Accepted turn 必须成功产生非空答案才设 done 标记；错误/超时/取消/空答案不设 done。
2. **Session concurrency & lease。** 以 `(user_id, session_id)` 为键在现有 Redis 建 active lease（`NX`，TTL = chat timeout + 小 grace）。冲突请求在模型/工具/历史追加前立即失败为 `ABORTED`；不排队。正常/异常路径用 compare-and-delete 释放；崩溃遗留按 TTL 过期。v1 不自动恢复/重放未完成 turn；客户端重试是新的 turn。
3. **Action binding。** Action 必须由成功 turn 的输出产生。`draft_cart` 保留现有 `draft_id` 作为 action_id，草案存储增加 `turn_id`；`GetCartDraft`/`CompleteCartDraft` 要求同一 owner 且该 user/turn 有 done 标记，旧的无 turn 记录 fail-closed。admin campaign draft 的 action id 由服务器生成，记录包含 owner/admin/turn/type/draft_hash/原样 payload；`draft_campaign` Chat tool 通过 turn action sink 发布提案，成功 turn 才可被 Start 使用。
4. **Admin HITL 必须来自同一 admin Chat turn。** `StartCampaignDraftRequest` 增加 `turn_id` 与 `action_id` 并强制校验：action 是 campaign、owner 是请求 admin、turn 已成功且 admin、action 的 turn 与请求一致、payload/draft_hash 匹配。Start 使用 action 保存的 exact draft，不能用旧字段重新 build；验证通过后才创建 checkpoint。v1 不保留直接 Start/旧无绑定 checkpoint 的合法路径。既有 Check/Resume/Abort 状态机、owner 绑定、draft hash、30m TTL 与 promotion 写路径继续；Check/Resume 的额外动作不新增。
5. **Cancellation/recovery。** 客户端断开/超时/流失败时，未完成 turn 没有 done；其 cart draft 与 campaign action 不可确认；已成功旧 turn 的历史/草案不被删除。active lease 释放/过期使新 turn 可用；不自动重试模型、工具或业务写。Cart draft 10m、HITL 30m 的原有 TTL 和确认语义保留；done 标记 TTL 至少覆盖最长 action 生命周期。不新增 DB migration/schema/业务事件/后台 scanner。
6. **只读 allowlist / 状态所有权。** AI 服务对业务依赖仍为现有只读工具 view，不新增写 Order/Payment/Inventory/Cart/Catalog 的 RPC/tool。Cart 写入仍是 gateway 的既有 confirm→Cart RPC；campaign 写入仍是 admin BFF 在 Check 后调 promotion。Turn/action 元数据只由 AI 服务写；Action 的审批状态仍为既有 HITL `INTERRUPTED/CONFIRMING/SAVED/FAILED`，不另造第二状态机。
7. **兼容/回滚。** 新 proto 字段 additive，旧 Chat 客户端可忽略；但升级后**所有没有 turn 绑定的旧草案/HITL checkpoint 都不可确认**，用户/管理员重新生成（Clarify 决定）。旧直接 CampaignDraftView 表单需在后续改为经由 admin Chat 获取 action，不能绕过新校验。回滚：停用新 flow 或关闭 AI；无需数据迁移，动作/checkpoint 自然 TTL 过期；不得反向补偿库存/订单/支付。

## Alternatives rejected

- 新持久 DB 模型/迁移：v1 只需短生命周期 lease 和已有 TTL 的 action；新表会增加恢复/清理语义，非本切片必要。
- `draft_cart` 扩成 AI 直接调用 Cart 写：违背宪法 C4 与 ADR-0019 的 draft→人工确认→RPC 边界。
- 只给 Chat 加 turn id、不绑定动作：P3-1 的 draft/confirm 安全边界无法验证（被撤销的 turn 草案仍可确认）。
- Admin Start 用 `turn_id` 但重新填任意字段，或 Start 自建独立 turn：前者不证明同一 draft（Clarify 明确拒绝），后者违反同一 admin Chat turn 的要求。
- 旧无绑定草案继续兼容到 TTL：Clarify 明确选 fail-closed，避免保留无 turn 确认路径。

## Consequences

- 每次 `AIChat` 增加一次 Redis lease 和 done marker（短 TTL），成本小；对现有 Redis 的可用性依赖更明确（失败在模型前 fail-closed）。
- 同一 session 并发请求会立即失败，客户端需要重新发送；这是已确认的交互取舍。
- Admin campaign 旧表单路径停止自动成功；必须在同一次 admin Chat turn 拿到 action，才能 Start/审阅/确认。Admin web 当前没有 Chat UI，本轮为 API 层交付，页面适配是后续工作，不能作为绕过理由。
- 旧 unbound 草案/ckpt 在升级后失效，用户需重新生成。没有迁移/回滚补偿。
- Turn/Action 协议是后续 P3 AI 写能力的安全前置；本 ADR 只建立边界，不授权任何新写入动作。
