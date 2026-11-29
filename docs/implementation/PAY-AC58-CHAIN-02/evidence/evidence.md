# evidence — PAY-AC58-CHAIN-02（R3 code-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 | 实现变更（AfterSales 消费者） |
| 风险层 | R3 code-only |
| 依据 | SPEC-0002 AC-58；`shipment.dispute_resolved`；人类决策：待审不自动退款 |
| base | `3a2f774` |
| head | `c658b33`（round 2；round 1 `bb8e013`） |
| 结论 | **已被 ADR-0014 重置**（按组金额/建单；本文件保留 round 1/2 记录） |
| 原结论 | 实现完成，**待独立 R3 审查**；AC-58 因果边尚未端到端（CHAIN-03） |

## 变更

| 文件 | 变更 |
|---|---|
| `internal/services/aftersales/dispute_consumer.go` | 订阅 `shop.shipment.dispute.resolved.v1`；`HandleDisputeResolved`（可测）；`createDisputeAfterSale` 建 REFUND_ONLY 待审单，`client_request_id=DISPUTE:<order>:<shipment>` |
| `cmd/aftersales/main.go` | 启动 `RunDisputeConsumer` |

## AC-58 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| UPHELD | 建 1 张 `REFUND_ONLY`、待审、`user_id` 正确、reason 含 shipment | PASS（`TestAC58DisputeUpheldCreatesPendingAfterSale`） |
| 重复投递 | 仍 1 张（幂等） | PASS（同上，两次调用） |
| REJECTED | 无操作 | PASS（同上） |

## 命令与证据

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac58?parseTime=true' \
  go test -race ./internal/services/aftersales -run 'TestAC58' -count=1
```

证据：`aftersales-ac58-race.txt`。

**既有失败（非本 change）**：`TestAC12RefundCappedByCapturedRemaining`、`TestConcurrentAfterSaleCreateRespectsCaptured` 在 base `994e40a` 上同样失败（`preexisting-failures.txt` 记录），本 change 未触碰相关逻辑。

## Round 2（B1–B2 修复）

| Blocker | 修复 | 测试 |
|---|---|---|
| B1 幂等键截断（`VARCHAR(64)` 截断 `DISPUTE:<order>:<shipment>`） | 键改为 `DISPUTE:<dispute_id>`（ADR §18.8 身份）；无 dispute_id 时用 shipment 回退；超过 64 字符用 sha256 缩写，不截断 | `TestAC58DisputeKeyIsBoundedAndUnique`（生产长度 ID 两 shipment 不碰撞、reopen 不同 key） |
| B2 事件依赖非契约字段 | Producer 按 ADR §18.8 补 `dispute_id`/`status`/`resolved_at_unix`；registry 把 `dispute_id`/`status` 列为必填；consumer 以 `status` 为准（`source` 回退） | `TestAC58DisputeUpheldCreatesPendingAfterSale`、fulfillment 全包 |

证据补强：断言 `amount_cent=1000`、`status=REQUESTED`、`client_request_id=DISPUTE:501`（≤64）、零元跳过。

## 已知限制（owner/expiry）

- 多组订单的事件不含 group_no，REFUND_ONLY 无 items 会被拒；拆单需 payload 扩展（新契约）。owner `lead`；expiry 2026-12-31。
- 只建单不自动退款；端到端由 `PAY-AC58-CHAIN-03` harness 驱动。owner `lead`；expiry 2026-12-31。
- 消费者幂等依赖 `client_request_id` 唯一键；NATS 重投递验证为单元级。owner `lead`；expiry 2026-12-31。
