# evidence — PAY-AC58-CLEANUP-01（R2；纯重构）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CLEANUP-01` |
| 级别 | 实现变更（重构，无行为变化） |
| 风险层 | R2 |
| base | `c0f6449` |
| head | `6b63975` |
| 结论 | 实现完成，待独立 R2 |

## 变更

| 文件 | 变更 |
|---|---|
| `aftersales/dispute_consumer.go` | `RunDisputeConsumer` 改为调用 `HandleDisputeResolvedJSON`（删除重复 decode/校验，保留 Permanent 分类）；`disputeItems` 改一次 `GROUP BY line_no` 查询 |
| `order/refund_consumer.go` | `RunRefundConsumer` 改为调用 `HandlePaymentRefundedJSON` |

## 等价性

- JSON/空 order/负值/Permanent 分类与重构前一致；
- `GROUP BY` 与逐行 SUM 使用同一谓词（`a.status <> 'REJECTED'`、`line_no`）。

## 验证

| 套件 | 结果 |
|---|---|
| aftersales `TestAC58`（-race） | PASS |
| `internal/integration`（-race） | 2/2 PASS |
| order 全包（-race） | PASS（415s） |
