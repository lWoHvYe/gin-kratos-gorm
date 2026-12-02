# 0019 — AI tool safety and HITL write boundary

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0006；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

AI 模块已有工具/HITL 代码，但没有 active Spec。工具默认只读，购物车/活动 draft 只生成草案，真正写入由 BFF/人工确认完成；HITL checkpoint 在 Redis。回填需把这条安全边界写成契约。

## Decision

1. **只读默认**：AI 工具只读商品/订单/售后/库存/政策/知识库投影；不得直接写 order/payment/inventory/catalog 主数据。
2. **写操作边界**：`draft_cart`/`campaign_draft` 只生成 read-only draft；用户在 UI 确认后由 **promotion 服务（经 admin BFF CreateCampaignWithRule）** 唯一写入；BFF 只做 Check/创建调用/Resume/Abort；AI 不写 DB。
3. **身份**：user_id 只来自服务端 context；模型参数/工具参数不得提供 user_id；admin 工具只对 admin agent 暴露，聚合无用户 scope。
4. **HITL 状态机**：`INTERRUPTED -> CONFIRMING -> SAVED`；`INTERRUPTED/FAILED -> CONFIRMING` 只能经 `Check`；`CONFIRMING -> SAVED`；`FAILED` 记录 reason；`SAVED` 终态不回退；状态转换用 Redis CAS。
5. **Checkpoint**：`ai:hitl:cp/owner/meta` 30 分钟 TTL；绑定 admin、campaign/rule、draft_hash；`Resume` 一次性关闭 cp；`Abort` 记录 failure_reason。
6. **失败隔离**：AI/工具/HITL 失败不得阻断浏览、下单、支付、结算主链路；降级/报错，不静默成功。

## Alternatives

- AI 直接写订单/支付/库存：否决，无法保证意图/授权/幂等。
- 模型参数提供 user_id：否决，身份可伪造；只信 context。
- HITL checkpoint 放内存：否决，pod 重启丢失；用 Redis TTL。
- 允许 SAVED 回退/重复写：否决，终态不可回退；重复确认幂等。

## Consequences

- 需要 Redis；checkpoint 30m 过期，过期需重新发起。
- BFF/UI 必须调用 Check/Resume/Abort/Complete；AI 单独无法完成写操作。
- `draft_cart` UI 确认入口/Complete 调用方是已知缺口。
- HITL 并发确认收敛 SAVED；FAILED 必须重新 Check。

## Verification

- SPEC-0006 AC-AIH-01/02/03/04/06/07/08/09/10/11（有引用）。
- AC-AIH-05/12/13 未验证/known gap。
- 不执行 AI 代码/测试；回填只写契约。
