# PAY-FB-01 evidence

| 项 | 值 |
|---|---|
| change_id | `PAY-FB-01` |
| 级别 / 风险层 / 阶段 | 实现变更（test-only）/ **R2** / 代码 |
| base | `c63666a` |
| code HEAD | `84cfba1` |
| 依据 | SPEC-0002 AC-44/45；`PAY-AC44-01` review 的未覆盖项；v5 观察期 baseline #1 |
| 裁决 | pending（独立 R2） |

## 1. 变更（test-only）

- `internal/services/payment/ac44_test.go`：3 次回调（重复 event + 同 payment 新 event）后断言
  `payment_callbacks=2`（重复 `(channel,event_id)` 不二次入库）、`markPaidCalls=3`
  （每次接受的回调都重放幂等 MarkPaid，无额外扇出），并保留 intents/tasks/succeeded/refunds=1/1/1/0。
- `internal/services/order/duplicate_payment_integration_test.go`：AC-45 第二支付拒绝后断言错误含
  `DUPLICATE_PAYMENT`；对订单 `status/paid_cent/settlement_payment_no` 与
  `order_status_logs`/`outbox_events`/`order_refund_admissions`/`refund_applications`
  做前后快照，第二支付与同支付重试均零新增副作用。

无生产代码/迁移/AC 正文变更。

## 2. 测试范围（【测试范围】，绑定 `84cfba1`）

| 命令 | 结果 | 日志 |
|---|---|---|
| `go test -p 1 ./internal/services/payment ./internal/services/order` | **PASS**（payment 16.016s；order 300.609s） | `checks.txt` |
| 聚焦 `TestAC44DuplicateCallbackSingleEffect` / `TestAC45TccConfirmRejectsSecondPayment` | PASS | 会话日志 |
| `make lint` | 0 issues | `checks.txt` |
| `go vet ./...` / `go build ./...` | PASS | `checks.txt` |

## 3. 未覆盖范围

- AC-44 本地持久化失败不 ack：需故障注入，未覆盖（known limitation）。
- AC-45 TCC CAS 落败 post-read、TCC→DTM 端到端：未覆盖（known limitation）。
- AC-41：既有证据不改（本次不新增/不声称升级）。

## 4. 取舍

- 只加断言、不改实现；`MarkPaid=3` 反映 Callback 在事务后对每次回调（含重复 event）重放幂等对账的现状，用于证明“无额外扇出”，不是新增调用。
- AC-44/45 状态仍由 Review 判定；本 change 不声称升级为 `已验证`。

## 5. 独立 oracle

- DB 行计数（`payment_callbacks`、`payment_settlement_tasks`、`outbox_events`、`refunds`）；
- AC-45 前后快照（订单状态/金额/生效支付 + 状态日志/outbox/admission/application）；
- 测试不依赖实现自述。

## 6. 已知限制（owner/expiry）

- AC-44 fault injection（持久化失败不 ack）：owner `lead`/2026-12-31。
- AC-45 TCC CAS post-read/DTM e2e：owner `lead`/2026-12-31。
