# 0020 — AI chat orchestration and failure isolation

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0007；SPEC-0006；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

AI chat 是用户可见的流式入口，已有代码/测试但没有 active Spec。回填需固定校验/限流/预算/熔断/会话/偏好/事件协议，以及失败隔离。

## Decision

1. **入口校验**：Enabled、user_id、message 非空、≤2000 runes、session_id 默认/≤64；否则拒绝。
2. **配额/熔断**：per-user rate limit；daily/global token budget；breaker open -> Unavailable；stream failure -> error event；success reset。
3. **会话**：Redis 30m TTL、最多 20 条；append 失败不使已交付答案失败；load 失败 -> Unavailable。
4. **身份/偏好**：user_id 只来自请求/context；非 admin 加载偏好并发送 attribution；admin 选 admin agent，不加载用户偏好。
5. **事件协议**：`delta/tool/error/attribution/draft/done`；empty answer -> error；客户端断开记为 canceled。
6. **失败隔离**：AI chat 失败不得阻断浏览/下单/支付/结算主链路；只读工具，不直接写业务状态。

## Alternatives

- 无 session/无限 session：否决，成本/上下文失控。
- 预算/熔断失败 fail-open：否决，成本和雪崩风险；入口 fail-closed。
- admin 也加载用户偏好：否决，admin 场景不应受用户偏好影响。

## Consequences

- Redis 故障会短时拒绝 chat；不影响主链路。
- session 30m 过期；历史有界。
- 预算/breaker 需要配置；默认关闭时仅基本限流。
- provider 适配/模型选择归 ai-provider；本 ADR 不定义。

## Verification

- SPEC-0007 AC-AIC-01/02/04/05/06/08/09/10/14（有引用）。
- AC-AIC-03/07/11/12/13 未验证/known gap（AC-AIC-11 无 chat 直接测试）。
- 不执行 AI 代码/测试；回填只写契约。
