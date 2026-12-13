# SPEC-BACKFILL-GATEWAY-01 plan（approved 2026-12-13）

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-GATEWAY-01` |
| 级别 | 治理/回填（R2） |
| Spec | 新 `specs/0021-gateway/spec.md`（as-is BFF 边界） |
| base | `7dc3fee` |
| outcome | gateway as-is 契约：public/auth/admin 路由、JWT/requireActive、user_id 重写、下游调用/超时/错误映射、checkout/cart/draft 编排边界；不复制领域 AC |
| done_when | ① route/auth matrix；② ownership/trust；③ error/timeout；④ AC/check ref；⑤ 契约 B |

## 非目标

- 不复制 order/payment/cart 领域 AC；不做 admin BFF；不改路由/行为。
- 不声称 AC 已验证；gateway 测试以 handler/router 为主。
