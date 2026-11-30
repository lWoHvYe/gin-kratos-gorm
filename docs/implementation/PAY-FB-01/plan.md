# PAY-FB-01 plan（R2；AC-41/44/45 证据补强）

| 项 | 值 |
|---|---|
| change_id | `PAY-FB-01` |
| 级别 / 风险层 | 实现变更（test-only）/ **R2**（作者声明；审查者可升级） |
| base | `c63666a`（PROTO-GEN-01 记录） |
| 目标 | 补强 AC-44/AC-45 的可复跑证据：回调事件去重/幂等计数、第二支付拒绝后的零副作用；AC-41 既有证据不改 |
| 依据 | SPEC-0002 AC-44/45；`PAY-AC44-01` review 的未覆盖项（`payment_callbacks` 行数、`MarkPaid` 计数、AC-45 不得副作用）；v5 观察期 baseline #1 |

## 变更

1. `internal/services/payment/ac44_test.go`
   - 断言 `payment_callbacks` 对 `(channel,event_id)` 去重后为 2 行（重复事件不二次入库）。
   - 断言 `ac43OrderPort.markPaidCalls == 3`（3 次回调都重放幂等 MarkPaid，无额外扇出）。
2. `internal/services/order/duplicate_payment_integration_test.go`（AC-45）
   - 第二支付拒绝后断言错误含 `DUPLICATE_PAYMENT`（message-carried，ERRCODE-CLOSE-01）。
   - 对订单 `status/paid_cent/settlement_payment_no` 与 `order_status_logs`/`outbox_events`/`order_refund_admissions`/`refund_applications` 做前后快照，第二支付与同支付重试均不得新增副作用。

无生产代码/迁移/AC 正文变更。

## 非目标

- 不做 AC-44 持久化失败 fault injection（需驱动注入；另 known limitation）。
- 不做 AC-45 TCC CAS 落败 post-read/DTM 端到端（另 known limitation）。
- 不自行升级 AC-44/45 状态；由 Review 判定。

## 检查

| 检查 | 期望 |
|---|---|
| `go test ./internal/services/payment -run TestAC44...` | PASS（callbacks=2、MarkPaid=3） |
| `go test ./internal/services/order -run TestAC45...` | PASS（DUPLICATE_PAYMENT + 零副作用） |
| `go test -p 1 ./internal/services/payment ./internal/services/order` | PASS |
| `make lint` / `go vet ./...` / `go build ./...` | 0 |

## 已知限制（owner/expiry）

- AC-44 持久化失败不 ack：无故障注入；owner `lead`/2026-12-31。
- AC-45 TCC CAS 落败 post-read、DTM 端到端：未覆盖；owner `lead`/2026-12-31。
