# PAY-REFUND-ORDER-FIX-01 plan（R3；RefundOrder 无 key 重试超退）

| 项 | 值 |
|---|---|
| change_id | `PAY-REFUND-ORDER-FIX-01` |
| 级别 / 风险层 | 实现变更 / **R3**（资金/幂等） |
| base | `1295297` |
| 目标 | 禁止 `RefundOrder` 在无 `idempotency_key` 时退款；消除重试超退 |

## 变更

- `RefundOrder` 校验 `idempotency_key` 非空，否则 `Invalid`，零退款写。
- 生产调用方（AfterSales responsibility/workers）均已带 key，无兼容破坏。
- 新增测试：无 key 拒绝且 `refunds` 计数 0；带 key 多 intent 分配回归通过。

## 非目标

- 不改 `Refund`/`RefundBatch` 幂等；不改 allocation 算法；不新增表。
- 不解决 order-level allocation 的跨 payment 事务（另一个 known gap，owner/expiry）。

## 检查

| 检查 | 期望 |
|---|---|
| `TestRefundOrderRequiresIdempotencyKey` | Invalid，0 refund |
| `TestRefundOrderAllocatesAcrossCapturedIntents` | PASS |
| payment 全包/lint/vet/build | PASS/0 |

## 停止条件

- 发现无 key 的合法调用方 → 回 Spec/兼容方案，不静默放宽。
- AfterSales 生产调用未带 key → 修复调用方，不降低校验。

## 已知限制

- 带同一 key 的 order-level 部分失败续退仍依赖既有 allocation；跨多 payment 的 all-or-none 未实现（owner lead/2026-12-31）。
