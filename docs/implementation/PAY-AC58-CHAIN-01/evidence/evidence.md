# evidence — PAY-AC58-CHAIN-01（R3 code-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-01` |
| 级别 | 实现变更（test-only；跨服务 harness） |
| 风险层 | R3 code-only（无 Spec/ADR 变更；SPEC-0002 AC-58 已批准） |
| 关联 | SPEC-0002 v1.13 AC-58；ADR-0007 §4.1；`PAY-T5-01` evidence §3e（因果链未覆盖） |
| base | `31ef2b9` |
| head | `ef84037`（round 2；round 1 `ceb0553`） |
| 阶段 | 代码 |
| 结论 | 实现完成，**待独立 R3 审查**；不是 Release、不声称 AC-58 整体 AC-VERIFIED |

## G2 Plan

- [x] 目标/范围/非目标（plan §目标/非目标）
- [x] 每个 AC 有检查（plan §AC→检查）
- [x] `baseline_impact`、`stop_conditions`、allowed/forbidden（plan）
- [x] 分批：T1 harness → T2 测试 → T3 证据（tasks）
- [x] 无行为/AC/ADR/迁移变更（`git diff 31ef2b9..ceb0553 -- internal/ ':!internal/integration'` 为空）

## G3 Implement

- [x] 测试日志绑定 HEAD（`chain-race.txt`，`-race`，1/1 PASS）
- [x] 受影响 AC（AC-58）有对应检查（下表）
- [x] 非回归：未改生产代码/迁移/Spec/ADR；其他包未触碰
- [x] 已知限制有 owner/expiry/范围/INV（plan §已知限制）
- [x] 未改 Spec/ADR；无越界
- [x] hardening backlog：可选（`make chain-test` 未做，记 backlog，不阻断）
- [x] 没有用局部锁/if/默认 false 掩盖协议问题（纯测试）

## 实现

`internal/integration/ac58_chain_test.go`：

- 从 `TEST_MYSQL_DSN` 派生两个 disposable DB（`mall_chain_order_t`、`mall_chain_fulfillment_t`）；
- 各自执行**真实** `migrations/{order,fulfillment}/*.sql`（含 `DELIMITER`/`PREPARE`/`multiStatements`），不使用内联 DDL；
- Fulfillment 真实服务：`ConfirmReceipt` → `OpenReceiptDispute` → `ResolveReceiptDispute(UPHELD)`；
- Order 真实服务：`AdmitRefund(source=aftersale)`，通过 `EnableSettlementClients` 注入窄端口 fake；
- 回查两侧 DB。

## AC-58 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 争议成立 | `delivery_disputes.status=RESOLVED_UPHELD` | PASS |
| receipt 保留 | `shipment_receipts` 仍 1 行 | PASS |
| shipment 不回退 | `shipments.status=RECEIVED` | PASS |
| 退款准入 | `AdmitRefund` = `POST_SHIP_ALLOWED`；admission 行 `POST_SHIP_ALLOWED`；commitment `RESERVED` | PASS |
| 不取消/不回滚 | 订单 `PAID`、许可 `CONSUMED`、`order_status_logs` 无 `CANCELLED` 行 | PASS |
| 幂等重放 | 同 `refund_id` 重放返回 `POST_SHIP_ALLOWED`；admission/commitment 各 1 行 | PASS |
| 并发重复（**弱**） | 首单已是 terminal 后再并发同 `refund_id`：命中只读快路径，ledger 仍 1/1；**不覆盖首单并发/退款 vs 发货竞态**（见未覆盖） | PASS（仅重复读路径） |
| 负例（超额） | 同组 `AS-CHAIN-OVER` 5000 被拒；该 `refund_id` admission=0；receipt 不变 | PASS |

## 命令与结果

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_chain?parseTime=true' \
  go test -race ./internal/integration -run 'TestAC58' -count=1 -v
# 1 RUN / 1 PASS / 0 SKIP / 0 FAIL
```

证据：`chain-race.txt`。

## 已知限制（owner/expiry）

- 不接 AfterSales 服务；`source=aftersale` 只模拟其边界。owner `lead`；expiry 2026-12-31。
- 两 DB 同 MySQL 实例；跨实例/网络分区不在本测试。owner `lead`；expiry 2026-12-31。
- 仅单组路径；多组/承运商签收不在本 change。owner `lead`；expiry 2026-12-31。
- **首单并发**（两请求同时创建同一 `refund_id`）与**退款 vs 发货**竞态未覆盖；本 change 的“并发”只是 terminal 后的幂等重放。owner `lead`；expiry 2026-12-31。
- 迁移脚本的 `SET @s/PREPARE` 依赖单 session；当前用 `multiStatements` 在同一 Exec 内执行，**未**加 `SetMaxOpenConns(1)`（`ef84037` commit message 的该句不准确，已撤回）。owner `lead`；expiry 2026-12-31。
- 仅证明准入 POST 与事实保留；**未在测试内完成 Payment 退款执行**，且 **AC-55 在 SPEC-0002 §15 仍为“未验证”**，因此本 change 不声称“退款完成”有证据。owner `lead`；expiry 2026-12-31。
