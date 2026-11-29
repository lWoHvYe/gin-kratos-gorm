# evidence — PAY-AC41-01（R3 code-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC41-01` |
| 级别 | 实现变更（Order 冲突信号 + Payment 退款身份） |
| 风险层 | R3 code-only |
| 依据 | SPEC-0002 AC-41；ADR-0007 §2.3/§4.1/§5.1/§5.4 |
| base | `760e3fc` |
| head | `22f49be`（round 2；round 1 `64cd040`） |
| 结论 | 实现完成，**待独立 R3 审查**；AC-41 在 §15.1 仍 `未验证`，本 change 不声称升级 |

## 变更

| 文件 | 变更 |
|---|---|
| `order/service.go` | 第二支付冲突 message 携带 `DUPLICATE_PAYMENT`（details: order_no/payment_no/settlement_payment_no） |
| `order/tcc.go` | `TccConfirmMarkPaid` 同一冲突同样携带 `DUPLICATE_PAYMENT` |
| `payment/tcc.go` | 订单已由**另一**支付结清时（PAID/ALLOCATED/SHIPPED…）→ `refundNonEffective(..., "dup")`，不再当作成功返回 |
| `payment/settlement.go` | 非生效 reason 改为 ADR 的 `dup`（`pay:<no>:dup`）；ledger 条件 `dup`/`mismatch` |

## AC-41 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 第二支付信号 | `MarkPaid`/`TccConfirmMarkPaid` 返回含 `DUPLICATE_PAYMENT`；`settlement_payment_no` 仍为首个 | PASS（`TestAC41SecondPaymentCarriesDuplicateCode`） |
| worker 退款 | 退款 key `pay:<B>:dup`、reason `payment dup`、`non_effective_capture=true` | PASS（`TestAC41DuplicateCaptureIsRefundedAsDup`） |
| 非生效记账 | `payment_duplicate_captures` `REFUNDED` | PASS（同上） |
| 任务 | `DONE`（不再重试） | PASS（同上） |
| 聚合 | 非生效捕获不计入订单 captured/refunded（复用 AC-39 helper） | PASS（同上） |
| 同 payment_no 重放 | 幂等（既有 `payment_callbacks` + intent 状态机测试） | 既有测试 |

## 命令与证据

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41?parseTime=true' \
  go test -race ./internal/services/payment -count=1     # 76/76 PASS
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41?parseTime=true' \
  go test -race ./internal/services/order -count=1       # 全包 PASS
```

证据：`payment-race.txt`、`order-ac41-race.txt`、`order-race.txt`。

## Round 2（B1–B3 修复）

| Blocker | 修复 | 测试 |
|---|---|---|
| B1 历史 `PAID`（`settlement_payment_no=''`）被当他人结清而退款 | `markPaidTCC` 增加 `settlement != ""` 条件；空值按 §4.4 遗留单处理，不退款 | `TestAC41LegacyPaidEmptySettlementReplayNotRefunded` |
| B2 `ALLOCATED+` 第二支付不退款、信号缺失 | `settledByAnotherPayment` 覆盖 PAID/ALLOCATED/SHIPPED/COMPLETED/PARTIALLY_REFUNDED/REFUNDED；Order 对这些状态返回 `DUPLICATE_PAYMENT` | `TestAC41AllocatedDuplicateRefunded`、`TestAC41SecondPaymentOnAllocatedCarriesDuplicateCode` |
| B3 CAS 落败者被当幂等成功 | `MarkPaid`/`TccConfirmMarkPaid` 的 CAS 落败重读：settlement 相同才成功，否则 `DUPLICATE_PAYMENT` | `TestAC41ConcurrentMarkPaidLoserGetsDuplicateCode`（双 goroutine，1 成功/1 duplicate） |

## 已知限制（owner/expiry）

- 并发双捕获的胜者由 Order `PENDING_PAYMENT → PAID` CAS 决定（既有 CAS 测试）；本 change 的 payment 测试是串行第二支付。owner `lead`；expiry 2026-12-31。
- TCC 启用路径的 duplicate 分支未单独覆盖（`markPaidTCC` 的早返回已改，测试走 direct）。owner `lead`；expiry 2026-12-31。
- 旧 `pay:...:duplicate` key 无存量（UAT）。owner `lead`；expiry 2026-12-31。
