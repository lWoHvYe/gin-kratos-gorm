# evidence — PAY-AC58-CHAIN-02（按 ADR-0014 重置）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 | 契约 + 实现变更 |
| 风险层 | R3 |
| 重置点 | `a2a77dd`；实现 head `2a3ade0`（round 2） |
| 当前状态 | ADR-0014 **Accepted**（2026-11-30）；实现完成，待独立 R3 代码审查 |

## 实现（按 ADR-0014）

| 文件 | 变更 |
|---|---|
| `internal/services/fulfillment/delivery.go` | resolve payload 带 `fulfillment_group_no`（join shipments）+ `dispute_id/status/resolved_at_unix` |
| `internal/platform/events/registry.go` | `shipmentEvent` 增 `dispute_id/resolved_at_unix`（可选，不收紧） |
| `internal/services/aftersales/dispute_consumer.go` | 按组取行；按 INV-47 行剩余建 items；`computeLineRefunds` 算 expected；剩余 0 跳过+告警；缺组多组 fail-closed；key `DISPUTE:<dispute_id>` / `DISPUTE:S:<shipment>` |

## AC-58 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 多组两组 | 两张 REFUND_ONLY/REQUESTED，金额各 500，key DISPUTE:501/502 | PASS（`TestAC58MultiGroupCreatesPerGroupAfterSale`） |
| 缺组多组 | fail-closed（错误含 fulfillment_group_no），0 张单 | PASS（`TestAC58MissingGroupFailsClosed`） |
| reopen/剩余 0 | 不建第二张（1 张） | PASS（`TestAC58ReopenUsesRemaining`） |
| key 长度/唯一 | ≤64、不同 shipment/reopen 不同 | PASS（`TestAC58DisputeKeyIsBoundedAndUnique`） |
| 零元 | 跳过 | PASS（`TestAC58ZeroOrderDisputeSkipped`） |
| 回归 | fulfillment + events 全包 `-race` 101 RUN/0 FAIL | PASS（`fulfillment-events-race.txt`） |

## Round 2（B1–B3 修复）

| Blocker | 修复 | 测试 |
|---|---|---|
| B1 registry 与 ADR §7 不一致 | `shipment.dispute_resolved` required 恢复为 `{shipment_no, order_no}`；`shipmentEvent` 补 `dispute_id/resolved_at_unix`；`inventoryEvent` 移除误加字段 | 编译/全包 |
| B2 producer `COALESCE(...,'G1')` 掩盖缺组 | 改为 `JOIN shipments` 取真实组；空组 → `Failed("dispute shipment has no fulfillment_group_no")` | fulfillment 全包 |
| B3 组不属于订单仍 ack | `disputeGroup` 校验组在订单 groups 中；否则 fail-closed | `TestAC58UnknownGroupFailsClosed` |

**范围说明**：本 change 的实现提交是 `06e027c`（+本 round 修复）；`a2a77dd..HEAD` 的 range 还包含其他工作（Spec 0001/0002/0003/README、docs/guides 等）的提交，不属本 change 的实现范围。

## 命令与证据

```bash
TEST_MYSQL_DSN='.../mall_ac58?parseTime=true' go test -race ./internal/services/aftersales -run 'TestAC58' -count=1
TEST_MYSQL_DSN='.../mall_ac58_f?parseTime=true' go test -race ./internal/services/fulfillment ./internal/platform/events -count=1
```

证据：`aftersales-ac58-race.txt`、`fulfillment-events-race.txt`。
