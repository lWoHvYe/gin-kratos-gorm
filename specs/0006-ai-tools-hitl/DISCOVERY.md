# 0006 ai-tools-hitl — discovery（不是契约）

> 状态：discovery；未批准。边界：`internal/services/ai/{tools,cart_draft_tool,cart_draft_store,adk_hitl,adk_agent}.go`；不覆盖 chat/SSE、RAG、provider。

## 1. 边界/角色

- 只读工具：商品搜索/详情、订单列表/详情、售后列表/详情、政策、知识库、admin 汇总。
- 购物车 draft：`draft_cart` 只生成 read-only draft，不写购物车；需 UI 确认。
- 活动 draft/HITL：`campaign_draft` 只生成 DRAFT；`StartCampaignDraft` 创建 checkpoint，BFF 保存后 `Resume` 关闭；`Abort` 记 FAILED。
- 身份：只来自 context；模型参数不得带 user_id；admin 工具聚合无用户 scope。
- 不负责：模型调用/流式；RAG 索引；order/payment 写入。

## 2. 状态/所有权

| 状态/数据 | 所有者 | 说明 |
|---|---|---|
| tool registry/read-only tools | ai-tools-hitl | 工具名/参数/超时/结果上限 |
| cart draft（`ai:cart:draft:*`/`recent`/`done`） | ai-tools-hitl | Redis；10m TTL；read-only |
| HITL checkpoint（`ai:hitl:cp:*`） | ai-tools-hitl | Redis；30m TTL |
| HITL owner/meta（`ai:hitl:owner/meta:*`） | ai-tools-hitl | owner/uid、campaign/rule/draft_hash/state/failure_reason |
| campaign/rule 持久化 | BFF/既有写路径 | AI 不写 DB；只在确认后由 BFF 写 |

## 3. 已知行为/候选 AC

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| AIH-01 | 订单/售后工具只用 context user；缺 user/越权拒绝；admin 工具聚合无 user scope | `tools_test.go:TestOrderToolsUseContextUserOnly`/`TestAfterSaleToolEnforcesOwnership`/`TestAdminToolsAggregateWithoutUserScope` | 有引用 |
| AIH-02 | 工具 5s 超时；列表结果 max 10；搜索 page_size 默认 5/上限 10 | `tools.go:toolTimeout/maxToolResult`；**无直接测试** | 未验证 |
| AIH-03 | 商品搜索/详情、政策、知识库返回受控摘要 | `tools_test.go:TestPolicyToolAnswersFromCuratedText`/`TestKnowledgeToolReturnsIndexedPassages`；`agent_test.go:TestMockAgentCallsCatalogTool` | 有引用 |
| AIH-04 | `draft_cart`：1–10 行、qty 1–99、SKU ENABLED/price>0、stock 足够、read-only、需身份 | `cart_draft_tool.go`；**无直接测试** | 未验证 |
| AIH-05 | `draft_cart` 存 Redis 10m、最多 5 条 recent；`Get/Complete` 校验 user/owner、done 幂等 | `cart_draft_store.go`；**无直接测试** | 未验证 |
| AIH-06 | `campaign_draft` 只返回 DRAFT，不写 DB；preview 用 user identity | `tools_test.go:TestCampaignDraftIsNeverPersisted`/`TestPreviewCampaignUsesDraftEvaluation` | 有引用 |
| AIH-07 | `StartCampaignDraft`：Enabled/cache/uid 校验；ADK interrupt；checkpoint/owner/meta 30m；不写 DB | `adk_hitl_test.go:TestDraftReviewAgentInterruptsAndResumes`；`adk_hitl_redis_test.go:TestHitlSaveFailureThenFailedThenRetry` | 有引用 |
| AIH-08 | `Check`：checkpoint 属主/绑定 hash/campaign/rule 校验；INTERRUPTED/FAILED -> CONFIRMING | `adk_hitl_redis_test.go` HITL tests | 有引用 |
| AIH-09 | `Resume`：仅 CONFIRMING；CAS -> SAVED；SAVED 幂等；关闭 checkpoint | 同上 | 有引用 |
| AIH-10 | `Abort`：owner；INTERRUPTED/CONFIRMING -> FAILED+reason；SAVED 不回退 | 同上 | 有引用 |
| AIH-11 | HITL CAS：缺 meta/损坏/非法源返回 NotFound/Conflict；FAILED 不能直接 Resume | `adk_hitl_redis_test.go:TestHitlCAS...` | 有引用 |
| AIH-12 | AI 工具/HITL 失败不影响浏览/下单/支付主链路 | 架构不变量；**无测试** | 未验证 |

## 4. 未知/待裁决

- `draft_cart` 的 UI 确认入口/Complete 调用方；未完成 draft 的清理/过期。
- HITL checkpoint 在 SAVED 后是否必须立即删除；当前删除 cp，保留 meta? `closeDraftCheckpoint` 只删 cp，meta/owner 保留 TTL。
- HITL `Check` 与 `Resume` 的并发语义：CONFIRMING 双确认是否都允许（当前允许，收敛 SAVED）。
- 工具超时/结果上限是否作为正式 AC；当前仅代码常量。
- admin 工具是否只对 admin agent 暴露；权限来源。
- campaign draft 类型/字段校验边界（PERCENT/FIXED_AMOUNT/THRESHOLD）。

## 5. ADR 触发

- AI 写操作安全：只读工具默认、draft→人工确认→BFF 写、HITL 状态机、身份只来自 context、checkpoint/TTL/CAS。
- 若未来允许 AI 直接写，必须新 ADR/新 Spec。

## 6. 下一步

1. 确认 unknown（BFF Confirm/Complete 调用方、HITL 并发/清理）。
2. 写 `specs/0006-ai-tools-hitl/spec.md`；契约 B。
