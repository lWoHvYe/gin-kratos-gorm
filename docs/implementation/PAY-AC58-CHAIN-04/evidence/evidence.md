# evidence — PAY-AC58-CHAIN-04（R3；Order 投影接缝）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-04` |
| 级别 | 实现变更（test-only harness + 导出 JSON seam） |
| 风险层 | R3 code-only |
| 依据 | AC-58；AC-55（投影）；CHAIN-03 SCOPED 边界 |
| base | `1bc69ce` |
| head | `6401056` |
| 结论 | 实现完成，**待独立 R3**；AC-58 仍 `有引用` |

## 变更

| 文件 | 变更 |
|---|---|
| `internal/services/order/refund_consumer.go` | 新增 `HandlePaymentRefundedJSON`（解码 → 校验 → `applyPaymentRefunded`），与 AfterSales JSON seam 同模式；不改消费者逻辑 |
| `internal/integration/ac58_chain3_test.go` | worker 完成后读 Payment outbox `payment.refunded` → 调 seam → 断言订单投影；补 after-sale `type/amount/key/group` 断言 |

## 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 订单投影 | `orders.refunded_cent=1000`、`refund_status=REFUNDED`、`refund_state=FULL` | PASS |
| 售后单 | `REFUND_ONLY`、`amount_cent=1000`、`client_request_id=DISPUTE:*`、item group=G1 | PASS |
| 准入 | `order_refund_admissions.result=POST_SHIP_ALLOWED` | PASS |
| Payment | `refunds` 行 | PASS |
| receipt | 1 行、shipment `RECEIVED` | PASS |

## 未覆盖（SCOPED）

- **`refund_applications` 行在 POST 准入路径不存在**（只有 PRE/TCC/零元路径建行），故 `refund_applications=DONE` 不适用；已改断言为订单投影。这是实现事实，不是本 change 的修复范围。
- NATS/DTM 真实投递、多组、并发、运营审批直调未覆盖。owner `lead`；2026-12-31。

## 命令与证据

```bash
TEST_MYSQL_DSN='.../mall_chain4?parseTime=true' go test -race ./internal/integration -count=1
# 2/2 PASS
```

证据：`integration-race.txt`。
