---
id: SPEC-0006
title: ai-tools-hitl
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.0.0
updated_at: 2026-12-03
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
domain: ai
backfill: true
adr: [0019]
---

# SPEC-0006 — ai-tools-hitl（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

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

- 读取工具（商品/订单/售后）超时 5s；列表/搜索 max 10；搜索 page_size 默认 5；`draft_cart` 未套用 toolTimeout（known gap）。
- 订单/售后工具只用 context user；缺 user/越权拒绝；admin 工具聚合无用户 scope。
- 商品/政策/知识库返回受控摘要；不返回原始敏感数据。

### 3.2 购物车 draft

- 1–10 行；qty 1–99；SKU `ENABLED` 且 price>0；库存足够；read-only；需 user_id。
- 生成 draft_id/items/total/expires_at（10m）/next_action=confirm_in_ui；不写购物车。
- Redis `ai:cart:draft:<id>` 10m；`recent` 最多 5；`done` 标记幂等。
- `GetCartDraft`/`CompleteCartDraft` 校验 user/owner；完成/重复完成幂等。

### 3.3 活动 draft/HITL

- `campaign_draft` 只返回 DRAFT，不写 DB；preview 用 context user。
- `StartCampaignDraft`：AI enabled、cache、uid；ADK interrupt；checkpoint/owner/meta 30m；不写 DB。
- `CheckCampaignDraft`：checkpoint 属主、campaign/rule/draft_hash 绑定；`INTERRUPTED/FAILED -> CONFIRMING`。
- `ResumeCampaignDraft`：仅 `CONFIRMING`；CAS `CONFIRMING -> SAVED`；`SAVED` 幂等；关闭 checkpoint。
- `AbortCampaignDraft`：owner；`INTERRUPTED/CONFIRMING -> FAILED` + reason；`SAVED` 不回退。
- HITL CAS：缺 meta -> NotFound；损坏/非法源 -> Conflict；`FAILED` 不能直接 Resume。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-AIH-01 | 订单/售后工具只用 context user；缺 user/越权拒绝；admin 聚合无 user scope | 测试 | `internal/services/ai/tools_test.go:TestOrderToolsUseContextUserOnly`/`TestAfterSaleToolEnforcesOwnership`/`TestAdminToolsAggregateWithoutUserScope` | 有引用 |
| AC-AIH-02 | 列表/搜索 max 10；搜索 page_size 默认 5、上限 10 | 测试 | `cart_draft_tool_test.go:TestSearchProductsClampsPageSize` | 有引用 |
| AC-AIH-03 | 商品/政策/知识库工具返回受控摘要 | 测试 | `tools_test.go:TestPolicyToolAnswersFromCuratedText`/`TestKnowledgeToolReturnsIndexedPassages`；`agent_test.go:TestMockAgentCallsCatalogTool` | 有引用 |
| AC-AIH-04 | `draft_cart`：1–10 行/qty 1–99/SKU ENABLED/price>0/库存足够/read-only/需身份 | 测试 | `cart_draft_tool_test.go:TestDraftCartValidatesAndSavesDraft`/`RejectsInvalidInputs`/`RejectsDisabledSkuAndInsufficientStock`/`RequiresIdentity` | 有引用 |
| AC-AIH-05 | `draft_cart` Redis 10m/recent 5/Get/Complete 校验 user+owner/幂等 | 契约检查 | `cart_draft_store.go:14-110`；**无直接测试** | 未验证 |
| AC-AIH-06 | `campaign_draft` 只返回 DRAFT 不写 DB；preview 用 context user | 测试 | `tools_test.go:TestCampaignDraftIsNeverPersisted`/`TestPreviewCampaignUsesDraftEvaluation` | 有引用 |
| AC-AIH-07 | Start：Enabled/cache/uid 校验；ADK interrupt；checkpoint/owner/meta 30m；不写 DB | 测试 | `adk_hitl_test.go:TestDraftReviewAgentInterruptsAndResumes`；`adk_hitl_redis_test.go:TestHitlSaveFailureThenFailedThenRetry` | 有引用 |
| AC-AIH-08 | Check：属主/绑定 hash/campaign/rule；INTERRUPTED/FAILED -> CONFIRMING | 测试 | `adk_hitl_redis_test.go:TestHitlSaveFailureThenFailedThenRetry`/`TestHitlCASKeepsSavedTerminal` | 有引用 |
| AC-AIH-09 | Resume：仅 CONFIRMING；CAS -> SAVED；SAVED 幂等；关闭 checkpoint | 测试 | `adk_hitl_redis_test.go:TestHitlSaveFailureThenFailedThenRetry`；`adk_hitl_test.go:TestDraftReviewAgentInterruptsAndResumes` | 有引用 |
| AC-AIH-10 | Abort：owner；INTERRUPTED/CONFIRMING -> FAILED+reason；SAVED 不回退 | 测试 | `adk_hitl_redis_test.go:TestHitlSaveFailureThenFailedThenRetry`/`TestHitlCASKeepsSavedTerminal` | 有引用 |
| AC-AIH-11 | HITL CAS：缺 meta -> NotFound；损坏/非法源 -> Conflict；FAILED 不能直接 Resume | 测试 | `adk_hitl_redis_test.go:TestHitlCASKeepsSavedTerminal`/`TestHitlCASRejectsIllegalSource`/`TestHitlCASMissingAndCorruptMeta` | 有引用 |
| AC-AIH-12 | AI 工具/HITL 失败不影响浏览/下单/支付主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |
| AC-AIH-13 | 读取工具（商品/订单/售后）5s 超时；`draft_cart` 未套用 | 契约检查 | `tools.go:toolTimeout`；**无直接测试** | 未验证 |

## 5. 状态所有权

| 状态/数据 | 唯一写入方 | 说明 |
|---|---|---|
| tool registry/read-only tools | ai-tools-hitl | 工具名/参数/超时/结果上限 |
| cart draft `ai:cart:*` | ai-tools-hitl | Redis 10m；read-only |
| HITL `ai:hitl:*` | ai-tools-hitl | Redis 30m；owner/meta/cp |
| campaign/rule DB | **promotion 服务（经 admin BFF CreateCampaignWithRule）** | 唯一写方；AI 不写；BFF 先 Check，再创建，再 Resume/Abort |

## 6. 接口/事件/错误

- gRPC：`Chat` 工具调用、`StartCampaignDraft`/`CheckCampaignDraft`/`ResumeCampaignDraft`/`AbortCampaignDraft`、`GetCartDraft`/`CompleteCartDraft`。
- 工具：search_products/get_product/list_orders/get_order/list_after_sales/get_after_sale/policy/draft_cart/knowledge/admin tools。
- 错误：Invalid/Unauthenticated/Forbidden/NotFound/Conflict/Unavailable/Internal。
- 依赖：catalog/order/aftersales/inventory/promotion RPC、Redis、RAG（可选）。

## 7. 异常/恢复

- 缺身份：拒绝；不从模型参数补。
- 工具超时/失败：返回错误/降级；不写。
- `draft_cart` 保存失败：不返回成功 draft；不写购物车。
- HITL cp/meta 缺失/损坏：NotFound/Conflict；重新发起。
- FAILED：必须 Check 后 Resume；不能直接 Resume。
- SAVED：终态不回退；重复 Resume 幂等。
- AI 故障：不影响主链路；fail-open 仅限只读降级。

## 8. 兼容/回滚

- `draft_cart`/HITL 是 additive；关掉 AI 不影响主链路。
- HITL checkpoint 30m 过期；过期需重新发起。
- 回滚：停止 AI 工具/HITL；不写 DB；Redis key 自然过期。
- 若允许 AI 直接写，必须新 ADR/新 Spec。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | `draft_cart` validation/save 已有测试；Redis `Get/Complete` 仍无直接测试 | lead / 2026-12-31 |
| 2 | HITL `Check`/`Resume` 并发/SAVED 后 meta/owner 清理无直接测试 | lead / 2026-12-31 |
| 3 | 工具超时/结果上限/失败隔离无直接测试 | lead / 2026-12-31 |
| 4 | admin BFF 的 `CompleteCartDraft`/campaign 创建入口未在本 Spec 内定义（DB 写方已明确为 promotion 服务） | lead / 2026-12-31 |
| 5 | admin 工具权限来源/暴露面需确认 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0019](../../docs/adr/0019-ai-hitl-tool-safety.md)：只读默认、draft→人工确认→BFF 写、HITL 状态机、身份/checkpoint/CAS、失败隔离。
- 直接写/多写工具需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{tools,cart_draft_tool,cart_draft_store,adk_hitl,adk_agent}.go`、HITL/tools 测试、`service_test.go` draft event。
- 置信度：中高；AC-AIH-05/12/13 未验证。
- 未知项按 §9 处理。
