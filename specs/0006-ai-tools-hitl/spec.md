---
id: SPEC-0006
title: ai-tools-hitl
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.2.0
updated_at: 2026-12-31
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
partial_merge_approved_by: human
partial_merge_approved_at: 2026-12-31
partial_merged_from: SPEC-0038
release: AI-DRAFT-CART-TIMEOUT-01-R1
domain: ai
backfill: true
adr: [0019, 0050]
---

# SPEC-0006 — ai-tools-hitl（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS。AC 台账已按 ADR-0055 清理；known gaps 仍开放。

> **2026-12-20 delta merge**：已将 [SPEC-0032](../0032-ai-turn-action-protocol/spec.md)（Release `AI-TURN-ACTION-01-R1`，ADR-0050）的 turn-scoped `draft_cart`/admin HITL Action 行为合入 §3.2–§3.3、§5–§8；完整 `AI-TA-01..12` 验收表见 [SPEC-0007 §4.2](../0007-ai-chat/spec.md)。既有 AC-AIH 行为不变（turn/action 约束为新增，不 supersede 既有 AC）。

> **2026-12-31 v1.2.0 partial merge（SPEC-0038 / Release `AI-DRAFT-CART-TIMEOUT-01-R1`）**：`draft_cart` 纳入既有 5 秒工具预算；慢依赖或超时必须失败关闭，不返回成功草案、不发布可确认草案提案；正常只读草案、用户绑定、10 分钟有效期与确认前不写购物车语义不变。新增 `AI-DCT-01..04`；其他 AI 工具与整个 Chat 请求时限不变。

## 1. 目标/非目标

**目标**：定义 AI 工具只读边界、购物车/活动 draft、HITL checkpoint 状态机、身份/幂等/失败隔离；作为后续 AI change 的基线。

**非目标**：不定义 Chat/SSE、RAG 索引、provider/breaker/limiter；不定义 BFF 的 campaign/rule 写接口；不定义 UI 确认交互；不允许 AI 直接写 order/payment/inventory。

## 2. 边界/角色

- 只读工具：商品搜索/详情、订单列表/详情、售后列表/详情、政策、知识库、admin 汇总。
- `draft_cart`：read-only 购物车草案；校验 SKU/价格/库存；需身份；不写购物车。
- `campaign_draft`/HITL：只生成 DRAFT；Start 创建 checkpoint；Check 校验绑定并进入 CONFIRMING；Resume 关闭；Abort 记 FAILED。
- 身份：仅 context user；admin 工具只对 admin agent。

## 3. 关键行为

### 3.1 工具

- 读取工具（商品/订单/售后）超时 5s；列表/搜索 max 10；搜索 page_size 默认 5；`draft_cart` 同受共享的 5 秒工具预算（AI-DCT-01..04）。
- 订单/售后工具只用 context user；缺 user/越权拒绝；admin 工具聚合无用户 scope。
- 商品/政策/知识库返回受控摘要；不返回原始敏感数据。
- AI 工具/RPC allowlist 保持只读；本 change 不新增写 Order/Payment/Inventory/Cart/Catalog 的工具或 RPC（AI-TA-08）。

### 3.2 购物车 draft

- 1–10 行；qty 1–99；SKU `ENABLED` 且 price>0；库存足够；read-only；需 user_id。
- 生成 draft_id/items/total/expires_at（10m）/next_action=confirm_in_ui；不写购物车。
- Redis `ai:cart:draft:<id>` 10m；`recent` 最多 5；`done` 标记幂等。
- `GetCartDraft`/`CompleteCartDraft` 校验 user/owner；完成/重复完成幂等。
- 新生成的草案存储 `turn_id`（签发它的成功 turn）；Get/Complete 只校验记录自身 owner 与**生成 turn 的 done marker**，没有“当前 turn”入参：同一 owner 在后续 turn 确认先前成功 turn 的仍有效草案仍允许。旧 unbound/生成 turn 未成功/超过有效期 fail-closed；已确认的既有 done 幂等读取不产生新写入。成功 turn 的确认保留既有价格/库存/未关闭/幂等语义。
- 一个 turn 至多一个 action-bearing 提案；超过一个整 turn 失败（无 done/history/action，不走 last-wins）；普通只读工具次数不限。

### 3.3 活动 draft/HITL

- `campaign_draft` 只返回 DRAFT，不写 DB；preview 用 context user。成功 admin Chat turn 的 `draft_campaign` 由当前 turn action sink 发布 server-written action：owner/admin/turn/type/draft_hash/payload/state=`PROPOSED`，`ai:action:<id>` TTL 30m；同一 turn 至多一个 action-bearing proposal。
- `StartCampaignDraft`：AI enabled、cache、uid；请求**只接受** `turn_id`+`action_id`（新增字段 additive；旧草稿字段被忽略，不得 fallback）。从 `ai:action:<id>` 读取 server-stored exact payload，验证 owner/admin/type、请求 turn 等于 action turn、生成 turn done 且 admin、未过期/未 consumed，并由服务器重算 stored payload 的 hash 与 stored `draft_hash` 比对。`PROPOSED→CONSUMED` 的单个 Redis key 原子 claim 在 checkpoint 创建之前；并发/重复 Start 至多一个 checkpoint，claim 后失败重试 CONFLICT、不留下可确认 checkpoint。checkpoint/owner/meta 30m；meta 捕获 `turn_id`/`action_id`/`draft_hash`；不写 DB。
- 新 HITL checkpoint 必须带绑定 meta；旧不要 turn/action 的 unbound checkpoint 的 Check/Resume fail-closed（missing meta NotFound、损坏/冲突 Conflict）。Check/Resume/Abort 继续按既有状态机/owner/CAS/TTL；Check/Resume 不再依赖已过期的 live done/action record。
- `CheckCampaignDraft`：checkpoint 属主、campaign/rule/draft_hash 绑定；`INTERRUPTED/FAILED -> CONFIRMING`。
- `ResumeCampaignDraft`：仅 `CONFIRMING`；CAS `CONFIRMING -> SAVED`；`SAVED` 幂等；关闭 checkpoint。
- `AbortCampaignDraft`：owner；`INTERRUPTED/CONFIRMING -> FAILED` + reason；`SAVED` 不回退。
- HITL CAS：缺 meta -> NotFound；损坏/非法源 -> Conflict；`FAILED` 不能直接 Resume。
- Redis/action/turn store 连接或写失败 -> Unavailable，缺失记录才 NotFound；不得把存储错误伪装 NotFound/Internal 继续写。

## 4. 验收标准（AC）

| AC | 验收标准 |
|---|---|
| AC-AIH-01 | 订单/售后工具只用 context user；缺 user/越权拒绝；admin 聚合无 user scope |
| AC-AIH-02 | 列表/搜索 max 10；搜索 page_size 默认 5、上限 10 |
| AC-AIH-03 | 商品/政策/知识库工具返回受控摘要 |
| AC-AIH-04 | `draft_cart`：1–10 行/qty 1–99/SKU ENABLED/price>0/库存足够/read-only/需身份 |
| AC-AIH-05 | `draft_cart` Redis 10m/recent 5/Get/Complete 校验 user+owner/幂等 |
| AC-AIH-06 | `campaign_draft` 只返回 DRAFT 不写 DB；preview 用 context user |
| AC-AIH-07 | Start：Enabled/cache/uid 校验；ADK interrupt；checkpoint/owner/meta 30m；不写 DB |
| AC-AIH-08 | Check：属主/绑定 hash/campaign/rule；INTERRUPTED/FAILED -> CONFIRMING |
| AC-AIH-09 | Resume：仅 CONFIRMING；CAS -> SAVED；SAVED 幂等；关闭 checkpoint |
| AC-AIH-10 | Abort：owner；INTERRUPTED/CONFIRMING -> FAILED+reason；SAVED 不回退 |
| AC-AIH-11 | HITL CAS：缺 meta -> NotFound；损坏/非法源 -> Conflict；FAILED 不能直接 Resume |
| AC-AIH-12 | AI 工具/HITL 失败不影响浏览/下单/支付主链路 |
| AC-AIH-13 | 读取工具（商品/订单/售后）5s 超时；`draft_cart` 的同类预算与失败关闭见 AI-DCT-01..04 |
| AI-DCT-01 | 依赖正常时，合法的 `draft_cart` 请求在既有 5 秒工具预算内成功返回只读、用户绑定、10 分钟有效的草案，并仅发布一次可确认提案；既有输入、价格/库存、身份、存储与确认前不写购物车语义保持 |
| AI-DCT-02 | 任一必需商品/库存读取或草案保存阻塞、超时或不可用时，整个工具在 5 秒预算内失败，不返回成功草案、不发布草案提案、不返回部分行结果，也不写购物车 |
| AI-DCT-03 | 预算覆盖整个多行请求；可选商品名称查询的非超时普通失败可保持无名称回退，但预算过期后不得继续成功；父上下文更早到期时必须遵循更早截止时间 |
| AI-DCT-04 | 失败尝试没有可确认草案或草案事件；依赖恢复后重新请求可在预算内成功并生成新的草案；其他 AI 工具时限、Chat 总时限、工具集合、proto/schema/migration 不变 |

### 4.1 Action-facing Turn/Action AC 指针

turn-scoped Action 的完整 AC 行为表合并在 canonical [SPEC-0007 §4.2](../0007-ai-chat/spec.md)。其中适用于本 spec 的条目为 `AI-TA-05`（Action 绑定/Start/旧 unbound）、`AI-TA-06`（确认语义）、`AI-TA-08`（只读 allowlist/权限）、`AI-TA-09`（错误映射/fault injection）、`AI-TA-10`（并发/单 action）与 `AI-TA-12`（admin Chat UI 与旧 direct Start 禁用）。既有 AC-AIH 行为原文保留，不受这些 additive AC 的 supersession。

## 5. 状态所有权

| 状态/数据 | 唯一写入方 | 说明 |
|---|---|---|
| tool registry/read-only tools | ai-tools-hitl | 工具名/参数/超时/结果上限 |
| cart draft `ai:cart:*` | ai-tools-hitl | Redis 10m；read-only |
| HITL `ai:hitl:*` | ai-tools-hitl | Redis 30m；owner/meta/cp |
| campaign/rule DB | **promotion 服务（经 admin BFF CreateCampaignWithRule）** | 唯一写方；AI 不写；BFF 先 Check，再创建，再 Resume/Abort |
| campaign action `ai:action:<id>` | ai-tools-hitl | server-owned owner/admin/turn/type/draft_hash/payload/state；30m；PROPOSED→CONSUMED claim |
| turn active/done `ai:turn:{<user>}:*` | ai-chat | shared hash tag；active lease timeout+5s；done ≥30m；terminal commit 仅当前 lease turn 可写 |

## 6. 接口/事件/错误

- gRPC：`Chat` 工具调用、`StartCampaignDraft`/`CheckCampaignDraft`/`ResumeCampaignDraft`/`AbortCampaignDraft`、`GetCartDraft`/`CompleteCartDraft`。
- 工具：search_products/get_product/list_orders/get_order/list_after_sales/get_after_sale/policy/draft_cart/knowledge/admin tools。
- 错误：Invalid/Unauthenticated/Forbidden/NotFound/Conflict/Unavailable/Internal；turn/action 的 Redis 连接/写失败 → Unavailable；缺失记录/错 owner/错 type → NotFound；turn 未完成/非 admin、turn mismatch、consumed、corrupt hash → Conflict。
- `StartCampaignDraftRequest` 新增 `turn_id=10`、`action_id=11`；这两个是唯一 Start 输入；`AIChatEvent` 新增 `turn_id`/`action_id`/`action_type` additive 字段；不新增写 RPC/写工具。
- 依赖：catalog/order/aftersales/inventory/promotion RPC、Redis、RAG（可选）。

## 7. 异常/恢复

- 缺身份：拒绝；不从模型参数补。
- 工具超时/失败：返回错误/降级；不写。turn/action store 写失败：Unavailable，不设置 done、不 append history、不暴露可确认 action。
- `draft_cart` 保存失败：不返回成功 draft；不写购物车；同一 turn 两个 action-bearing proposal：整 turn 失败、无 done/history/draft。
- HITL cp/meta 缺失/损坏：NotFound/Conflict；旧 unbound checkpoint 不可确认；重新发起。
- Admin Start 在 claim 后崩溃/checkpoint 创建失败：无 checkpoint、重试 CONFLICT；必须重新走 admin Chat；不存在回滚/重放 claim。
- FAILED：必须 Check 后 Resume；不能直接 Resume。
- SAVED：终态不回退；重复 Resume 幂等。
- AI 故障：不影响主链路；fail-open 仅限只读降级。

## 8. 兼容/回滚

- `draft_cart`/HITL 是 additive；关掉 AI 不影响主链路。
- HITL checkpoint 30m 过期；过期需重新发起。
- 升级后没有 turn 绑定的旧 draft/checkpoint 一律 fail-closed，需要重新生成；已确认旧记录既有 done 幂等读取保持，但不产生新写入。admin campaign HITL 不再有旧 direct Start/旧字段 fallback；旧 admin UI 路径禁用/改为提示。
- 回滚：停止 AI 工具/HITL；不写 DB；Redis key natural expire；不回退旧无 turn Start 或恢复 PopRecent。
- 若允许 AI 直接写，必须新 ADR/新 Spec。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | `draft_cart` validation/save 已有测试；Redis `Get/Complete` 仍无直接测试 | lead / 2026-12-31 |
| 2 | HITL `Check`/`Resume` 并发/SAVED 后 meta/owner 清理无直接测试 | lead / 2026-12-31 |
| 3 | 工具超时/结果上限/失败隔离：`draft_cart` 的 5 秒预算与失败关闭已由 SPEC-0038 的 context-aware handler tests 覆盖；其他读取工具的超时/结果上限/失败隔离仍无直接测试；未做真实 Redis/SSE Chat E2E | lead / 2026-12-31 |
| 4 | admin BFF 的 `CompleteCartDraft`/campaign 创建入口未在本 Spec 内定义（DB 写方已明确为 promotion 服务） | lead / 2026-12-31 |
| 5 | admin 工具权限来源/暴露面需确认 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0019](../../docs/adr/0019-ai-hitl-tool-safety.md)：只读默认、draft→人工确认→BFF 写、HITL 状态机、身份/checkpoint/CAS、失败隔离。
- [ADR-0050](../../docs/adr/0050-ai-turn-action-protocol.md)：AI Turn / turn-scoped Action v1（Release `AI-TURN-ACTION-01-R1`，2026-12-20）。
- 直接写/多写工具需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{tools,cart_draft_tool,cart_draft_store,adk_hitl,adk_agent,turn,turn_action,context}.go`、HITL/tools 测试、`service_test.go` draft event、真实 Redis turn/action 测试与 `frontend/e2e/admin-ai-turn-action.spec.ts`。
- 置信度：中高；AC-AIH-05/12/13 未验证。
- 未知项按 §9 处理。
