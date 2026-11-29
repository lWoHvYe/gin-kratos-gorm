# evidence — PAY-AC58-CHAIN-02（按 ADR-0014 重置）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 | 契约 + 实现变更 |
| 风险层 | R3 |
| 重置点 | `a2a77dd`（round 2 2-FAIL 后，人类授权按 ADR-0014 重置） |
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

## 命令与证据

```bash
TEST_MYSQL_DSN='.../mall_ac58?parseTime=true' go test -race ./internal/services/aftersales -run 'TestAC58' -count=1
TEST_MYSQL_DSN='.../mall_ac58_f?parseTime=true' go test -race ./internal/services/fulfillment ./internal/platform/events -count=1
```

证据：`aftersales-ac58-race.txt`、`fulfillment-events-race.txt`。
