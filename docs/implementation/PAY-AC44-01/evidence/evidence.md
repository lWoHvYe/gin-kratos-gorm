# evidence — PAY-AC44-01（R2；回调幂等 + AC-45 证据）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC44-01` |
| 级别 | 实现变更（test-only） |
| 风险层 | R2 |
| 依据 | SPEC-0002 AC-44/AC-45 |
| base | `994e40a` |
| head | `0a3d3d1` |
| 结论 | 实现完成，**待独立 R2 审查**；§15 状态由 Review 更新 |

## AC-44 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 重复 `(channel,event_id)` | 第二次 Callback 幂等；intent/task/outbox 各一次；无退款 | PASS（`TestAC44DuplicateCallbackSingleEffect`） |
| 同 `payment_no` 新 event | 幂等；不产生第二次副作用 | PASS（同上） |
| 金额/订单不一致 | 由 AC-39/`PAY-AC39-01` 覆盖（记录捕获 + mismatch 退款） | 引用 |
| 订单已被其他支付结算 | 由 AC-41/`PAY-AC41-01` 覆盖（dup 退款） | 引用 |
| 持久化失败不 ack | **未覆盖**（需故障注入） | 未覆盖 |

## AC-45 绑定

| 检查 | 证据 |
|---|---|
| 第二支付拒绝、同支付幂等 | `TestAC45TccConfirmRejectsSecondPayment`（order） |
| 结算冲突重读 + 唯一胜者 | `TestAC41ConcurrentMarkPaidLoserGetsDuplicateCode`、`TestAC41SecondPaymentOnAllocatedCarriesDuplicateCode` |

## 命令与证据

```bash
TEST_MYSQL_DSN='.../mall_ac44?parseTime=true' go test -race ./internal/services/payment -count=1   # 81/81
TEST_MYSQL_DSN='.../mall_ac44?parseTime=true' go test -race ./internal/services/order -run TestAC45 -count=1
```

证据：`payment-race.txt`、`order-ac45-race.txt`。

## 已知限制（owner/expiry）

- 未覆盖"本地持久化失败 → 不 ack"（需故障注入）。owner `lead`；expiry 2026-12-31。
- AC-45 的 TCC→DTM 端到端未覆盖。owner `lead`；expiry 2026-12-31。
