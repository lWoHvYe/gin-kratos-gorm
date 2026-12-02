# 0022 — AI provider runtime, limits, and usage

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0009；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

AI provider/breaker/limiter/usage 已有代码/测试但没有 active Spec。回填需固定 provider 选择、失败/限流/预算。

## Decision

1. **Provider**：支持 `mock`/`deepseek`；deepseek 缺 key 失败；base URL 默认 `https://api.deepseek.com`；max tokens/timeout 可配；unsupported 失败。
2. **Breaker**：连续失败达阈值 open，cooldown 后 half-open 探测；success reset；open 时 chat 返回 Unavailable。
3. **Limiter**：per-user window；Redis 不可用 fail-closed；Redis nil 为 noop（仅测试/本地）。
4. **Usage**：per-user/global token/cost；UTC 日 key；48h TTL；usage 失败不阻断已交付答案（chat warn）。
5. **Failure isolation**：provider/limits/usage 故障不得阻断浏览/下单/支付主链路。

## Alternatives

- Provider 无 key 时静默 mock：否决，生产假成功。
- Limiter/usage Redis 故障 fail-open：否决，成本/滥用风险；chat fail-closed。

## Consequences

- deepseek 缺 key 启动失败；mock 仅测试/本地。
- Redis 故障 chat 不可用，主链路不受影响。
- breaker/limit 默认值可能需要按容量调整。

## Verification

- SPEC-0009 AC-AIP-01/02/03/05（有引用）。
- AC-AIP-04/06 未验证/known gap。
- 不执行 AI 代码/测试；回填只写契约。
