# 0050 — AI Turn / turn-scoped Action 协议 v1

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20**（human approved Spec+ADR；Release `AI-TURN-ACTION-01-R1` approved 2026-12-20） |
| Change ID | `AI-TURN-ACTION-01` |
| Tier | R3 高风险：权限/审批、AI 写安全入口、状态机/并发 |
| Date | 2026-12-20 |
| Deciders | human（2026-12-20 approved Spec+ADR）；lead |
| Related | [SPEC-0032](../../specs/0032-ai-turn-action-protocol/spec.md)、SPEC-0006、SPEC-0007、ADR-0004 §4/§5、ADR-0019、ADR-0020 |

## 背景

[ADR-0004](../../docs/adr/0004-p3-0-contract-and-production-scope.md) 明确要求 P3-1 先有 AI Turn/Action protocol 的 Spec/ADR，覆盖 turn identity、session concurrency、draft/confirm、cancellation、recovery 与 mesh read-only allowlist。现状是 Chat 每次请求没有 turn 身份，同一 session 可并发写历史；`draft_cart` 与 admin campaign HITL 都只有草案 ID/checkpoint ID，不绑定到产生它的某次 AI 处理；admin campaign HITL 的 Start 还可不经 Chat 直接创建 checkpoint。P3-1 因此仍 blocked。

本 ADR 只定义并交付 **v1 有界协议**：不新增业务动作、不让 AI 直接写业务状态；把现有两个只读草案动作（客户 `draft_cart` 与 admin campaign HITL）绑定到成功的 turn，并补齐 turn identity/单会话并发/取消/有界恢复。

## Decision

1. **Turn identity。** 每个被接受的 `AIChat` 请求由服务器生成 opaque `turn_id`；客户端/模型不能指定它，也不能用它当授权。该 turn 从第一条带 `turn_id` 的客户端可见事件开始；此前失败是普通 HTTP/gRPC error。此后 AI 服务及 BFF SSE 的每个事件（包括 BFF 合成的 mid-stream error）带同一 `turn_id`。
2. **Session concurrency, lease & terminal commit。** 以 `(user_id, session_id)` 为键在 Redis 建 active lease（`NX`，TTL = Chat timeout + 5s；注入式 `turnStore`，nil fail-closed）。冲突请求在模型/工具/历史追加前立即失败为 `ABORTED`；不排队。**Success 的线性化点是原子 terminal commit：active lease 仍等于本 turn id 时才可设 done；失租的迟到 turn 不得写 history/done/action。** commit 后才 append 既有 history（append 失败只 warn），然后发送 draft/done；commit 前 cancel/timeout/error/空答案不 append 不 done；commit 后发送失败不撤销 success/action。done 写失败 → `UNAVAILABLE` 无 history/action。Release 用 fresh short-timeout context compare-and-delete（不能用已取消 ctx），失败由 TTL 兜底；旧 turn 不能删新 lease。v1 不自动恢复/重放。
3. **Action binding & cardinality。** Action 必须由成功 turn 的输出产生。`draft_cart` 保留 `draft_id` 为 action_id，草案存 `turn_id`；读/确认只校验记录自己的 owner 与**生成该草案的** turn 的 done（没有“当前 turn”入参，同 owner 在后续 turn 确认先前成功草案仍允许），失败/取消生成 turn 或旧 unbound fail-closed。admin campaign action 记录包含 owner/admin/turn/type/draft_hash/原样 payload/state，`draft_campaign` 经当前 turn action sink 发布，成功 turn 才可 Start。一个 turn 可做多个只读工具调用，但**至多一个 action-bearing 提案**；多于一个则整个 turn 失败（无 done/history/action，不是 last-wins，无 superseded 指针）。per-user `PopRecent` 不再重放上一 turn 的 draft；没有本 turn sink 就不发 draft，Release 时 AC-AIC-10 按 supersession 更新。
4. **Admin HITL 必须来自同一 admin Chat turn，且只使用 stored draft。** `StartCampaignDraftRequest` 增加 `turn_id`/`action_id`，Start 只使用这两个 ID；旧 campaign/rule/阈值等字段与任何调用方 hash 都不是输入、不得 fallback。AI 服务验证 owner/admin/type、请求 turn==action turn 且 done/admin、记录未过期且 state=`PROPOSED`，并**重算 stored payload 的 hash 与 stored draft_hash 比对**，然后使用 exact stored payload 创建 checkpoint。`PROPOSED→CONSUMED` 的 Redis 原子 claim 发生在 checkpoint 创建前，保证并发/重复 Start 至多一个 checkpoint；claim 后崩溃则无 checkpoint、重试 CONFLICT（fail-closed，重新走 admin Chat）。既有 Check/Resume/Abort 状态机、owner/TTL/CAS 与 request→checkpoint meta draft hash 比对保留；Check/Resume 不再依赖会过期的 live done/action record。v1 不保留 direct Start 或旧 unbound checkpoint 的确认路径。
5. **Cancellation/recovery & error mapping。** 客户端断开/超时/流失败在 commit 前时，未完成 turn 无 done，其 cart draft/campaign action 不可确认；已成功旧 turn 历史/草案不删。lease 释放/过期使新 turn 可用；不自动重试模型/工具/业务写。Cart draft 10m、HITL 30m 的 TTL/确认语义保留；done 标记 TTL 至少 30m。Redis 连接/写失败 → `UNAVAILABLE`；`redis.Nil` 才 `NOT_FOUND`；损坏/语义冲突 → `CONFLICT`；不得把存储错误伪装为 NotFound/Internal 并继续写。不新增 DB migration/schema/业务事件/后台 scanner。
6. **只读 allowlist / 状态所有权。** AI 服务对业务依赖仍为现有只读工具 view，不新增写 Order/Payment/Inventory/Cart/Catalog 的 RPC/tool。Cart 写入仍是 gateway 的既有 confirm→Cart RPC；campaign 写入仍是 admin BFF 在 Check 后调 promotion。Turn/action 元数据只由 AI 服务写；Action 的审批状态仍为既有 HITL `INTERRUPTED/CONFIRMING/SAVED/FAILED`，不另造第二状态机。
7. **兼容/回滚 & admin Chat UI 边界。** 新 proto 字段 additive，旧 Chat 客户端可忽略；但升级后**所有没有 turn 绑定的旧草案/HITL checkpoint 都不可确认**，用户/管理员重新生成（Clarify 决定）。旧 `PopRecent` 跨 turn 草案不再发送；其他旧断言保持。**本 change 包含 admin Chat UI**（human gate 要求）：admin-web 新增 AI 助手页，经既有 admin `/api/admin/v1/ai/chat`（admin 角色保护）取得 campaign draft action，再用同 turn_id/action_id 接既有 Start/确认/Abort；页面显示回答/tool/draft 与 checkpoint 状态，失败不回退。旧 `CampaignDraftView` 直接 Start 必须禁用/明确提示，人工 preview/save 保留；admin-web typecheck/build 与 SSE/flow 测试必须通过。回滚：停用新 flow 或关闭 AI；无数据迁移，动作/checkpoint 自然 TTL 过期；不得反向补偿库存/订单/支付。

## Alternatives rejected

- 新持久 DB 模型/迁移：v1 只需短生命周期 lease 和已有 TTL 的 action；新表会增加恢复/清理语义，非本切片必要。
- `draft_cart` 扩成 AI 直接调用 Cart 写：违背宪法 C4 与 ADR-0019 的 draft→人工确认→RPC 边界。
- 只给 Chat 加 turn id、不绑定动作：P3-1 的 draft/confirm 安全边界无法验证（被撤销的 turn 草案仍可确认）。
- Admin Start 用 `turn_id` 但重新填任意字段，或 Start 自建独立 turn：前者不证明同一 draft（Clarify 明确拒绝），后者违反同一 admin Chat turn 的要求。
- 旧无绑定草案继续兼容到 TTL：Clarify 明确选 fail-closed，避免保留无 turn 确认路径。

## Consequences

- 每次 `AIChat` 增加一次 Redis lease 和 done marker（短 TTL），成本小；对现有 Redis 的可用性依赖更明确（失败在模型前 fail-closed）。
- 同一 session 并发请求会立即失败，客户端需要重新发送；这是已确认的交互取舍。
- Admin campaign 旧表单路径被禁用/明确提示；必须在同一次 admin Chat turn 拿到 action 才能 Start/审阅/确认。admin-web 本 change 新增 AI Chat 页面走既有 admin Chat API；旧表单不能作为绕过，admin Chat UI 类型/构建必须通过。
- 旧 unbound 草案/ckpt 在升级后失效，用户需重新生成。没有迁移/回滚补偿。
- Turn/Action 协议是后续 P3 AI 写能力的安全前置；本 ADR 只建立边界，不授权任何新写入动作。


## Release record

| 项 | 值 |
|---|---|
| release_id | `AI-TURN-ACTION-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| source | SPEC-0032 v1.0.0（Release record 见该 spec 末节） |
| merged canonical | SPEC-0007 v1.1.0 §3.1–§3.2、§4.1–§4.2、§5–§8；SPEC-0006 v1.1.0 §3.2–§3.3、§4.1 pointer、§5–§8；AC-AIC-10 → historical / `AI-TA-11`；`specs/README.md`、ADR 索引、roadmap/open-work 已同步 |
| AC / review | `AI-TA-01..12` 已验证（reviewer `ai-turn-action-code-reviewer`，2026-12-20）；CODE-REVIEW R2 PASS（head `b20559c`，runtime `4f19ff9`）；checklist 38/38 |
| evidence | 真实 Redis suite ×2 + `-race`、`go test ./...`、admin/gateway/bff、proto-guard、governance、admin-web typecheck/vitest/build、API tsc；UAT Playwright 4 分支 ×2 均 4 passed；真实 MySQL 并发 Cart 确认 PASS |
| known_limitation | `human_spot_check=not_run`；未实际触发 GitHub Actions；未做全仓 race、真实 TTL 到期/崩溃/滚动部署/真实 provider 调用；UAT 失败/close 分支通过 request route 注入；campaign double-action 的 action store 用 memory double；Start/Resume checkpoint store 无直接故障注入；UAT 镜像 digest 未独立核对。**Red-first 时序偏差已获 human 书面 waiver**（`.tmp/review/AI-TURN-ACTION-01/HUMAN-WAIVER-CR01.md`）；不声称 test-first，后验 base worktree probe 为替代证据。 |
| rollback | 需另立 human 批准 change；停用 admin Chat 新入口并保留人工 preview/save，不恢复旧 direct Start 或 PopRecent，不回退旧 unbound 确认路径；不反向补偿库存/订单/支付；turn/action/HITL key 自然 TTL 过期；无 DB migration |
