# 0022 — AI provider runtime, limits, usage, and preferences

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0009；SPEC-0007；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

AI provider/breaker/limiter/usage/preferences/feedback 已有代码/测试但没有 active Spec。回填需固定 provider 选择、失败/限流/预算、偏好保留、反馈入口。

## Decision

1. **Provider**：支持 `mock`/`deepseek`；deepseek 缺 key 失败；base URL 默认 `https://api.deepseek.com`；max tokens/timeout 可配；unsupported 失败。
2. **Breaker**：连续失败达阈值 open，cooldown 后 half-open 探测；success reset；open 时 chat 返回 Unavailable。
3. **Limiter**：per-user window；Redis 不可用 fail-closed；Redis nil 为 noop（仅测试/本地）。
4. **Usage**：per-user/global token/cost；UTC 日 key；48h TTL；usage 失败不阻断已交付答案（chat warn）。
5. **Preferences**：显式偏好，最多 10/类、值≤40、单行、budget 合法；180d TTL；非 admin prompt/attribution；admin 不加载。
6. **Feedback**：rating±1、comment≤500、日 list、90d；admin summary 有上限；不采集未授权 PII。
7. **Failure isolation**：provider/limits/usage 故障不得阻断浏览/下单/支付主链路。

## Alternatives

- Provider 无 key 时静默 mock：否决，生产假成功。
- Limiter/usage Redis 故障 fail-open：否决，成本/滥用风险；chat fail-closed。
- 偏好永久保留：否决，180d TTL + 用户清除。
- Feedback 无上限：否决，滥用；日 list/汇总上限。

## Consequences

- deepseek 缺 key 启动失败；mock 仅测试/本地。
- Redis 故障 chat 不可用，主链路不受影响。
- 偏好/反馈有保留期；需合规确认。
- breaker/limit 默认值可能需要按容量调整。

## Verification

- SPEC-0009 AC-AIP-01/02/03/05/06/07/08/09（有引用）。
- AC-AIP-04/10 未验证/known gap。
- 不执行 AI 代码/测试；回填只写契约。
