# evidence — PAY-AC43-01（R3 code-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC43-01` |
| 级别 | 实现变更（生产代码：payment 取消退款身份；测试） |
| 风险层 | R3 code-only（已有批准 ADR，无新契约） |
| 依据 | ADR-0007 Amd1 §4.5/§4.8；SPEC-0002 AC-43；`PAY-T5-01` evidence §3.1 |
| base | `a7d517a` |
| head | `62c96ff` |
| 结论 | 实现完成，**待独立 R3 审查**；不是 Release |

## 变更

| 文件 | 变更 |
|---|---|
| `internal/services/payment/tcc.go` | 3 处 `CANCELLED/CLOSED` 捕获修正：`refundUnpayable` → `refundNonEffective(..., "cancel")`；删除死函数 `refundUnpayable` |
| `internal/services/payment/ac43_cancel_identity_test.go` | 新增结算路径取消身份测试 |

语义：退款幂等键 `auto-not-payable:<payment_no>` → `pay:<payment_no>:cancel`；reason `order not payable` → `payment cancel`；outbox `non_effective_capture` false/缺省 → **true**，与 Payment consumer 的取消补偿身份一致（ADR-0007 Amd1 §4.5/§4.8）。

## AC-43 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| CANCELLED 捕获修正 | 退款行 key=`pay:<payment_no>:cancel`、reason=`payment cancel`、amount=captured | PASS |
| outbox 事实 | `non_effective_capture=true`、`refund_id=pay:<payment_no>:cancel` | PASS |
| intent | `refunded_cent=1000`、status `REFUNDED` | PASS |
| 结算任务 | `DONE` | PASS |
| 回归 | payment 全包 `-race` **71 RUN / 71 PASS / 0 SKIP / 0 FAIL** | PASS |

## 命令与证据

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_payment_ac43?parseTime=true' \
  go test -race ./internal/services/payment -count=1
# 71/71 PASS
```

证据：`payment-race.txt`。

## 已知限制（owner/expiry）

- 只修同步结算路径；AC-43 的 `HELD/CONFIRMED + INV-44` 收敛仍缺，AC-43 保持 `有引用`。owner `lead`；expiry 2026-12-31。
- 旧 key（`auto-not-payable`）无存量数据迁移；UAT 无此类退款。owner `lead`；expiry 2026-12-31。
- 未改 consumer/order；consumer 取消路径身份不变（既有测试覆盖）。
