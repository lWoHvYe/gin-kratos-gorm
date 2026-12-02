# PAY-AC58-CLEANUP-01 plan（R2；消费者 seam 复用 + N+1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CLEANUP-01` |
| 级别 | 实现变更（重构；无行为变化） |
| 风险层 | R2（Plan → Implement） |
| base | `c0f6449` |
| 依据 | CHAIN-04 审查 non-blocking：seam 复制；`disputeItems` 逐行 SUM |

## 变更

1. `RunDisputeConsumer` / `RunRefundConsumer` 复用 `Handle*JSON`，删除重复的 decode/校验（保留 consumer.Permanent 分类）。
2. `disputeItems` 用一次 `GROUP BY line_no` 查询剩余已用数量，替换逐行查询。

## 不变量

- 行为不变：JSON 解析/空 order/负值/no-op 与原来一致；错误分类不变。
- 查询结果与逐行 SUM 等价（`status <> 'REJECTED'`、`line_no`）。

## 测试

- aftersales `TestAC58`；
- order 全包 `-race`（消费者/准入回归）；
- payment 相关（RefundConsumer 无直接单测，靠 order 全包）。

## 停止条件

- 行为差异（错误码/重试分类）→ 回退该项。

## 已知限制

- 无（纯重构）。
