# PAY-AC61-SLA-01 plan（AC-61 第一片，R2）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC61-SLA-01` |
| 级别 | 实现（observability + 用户文案；无 proto/schema/接口变更） |
| 风险层 | R2（已批 SPEC-0002 AC-61；只加只读 metric/worker 与文案） |
| Spec | SPEC-0002 AC-61 第 1 条（30 分钟已收未结算） |
| base | `14fdb28` |
| deadline | 2026-12-31（AC-61 拆两片：本片 + `PAY-AC61-RECON-01`） |
| outcome | 已收未结算超过 30 分钟时，运营有 gauge/alert，用户看到“支付处理中，已记录，无需重复支付”；不改变 AC-47 终态、不自动退款 |

## done_when

1. Payment gauge `mall_payment_captured_unsettled` = `payment_settlement_tasks` 中 `state IN (PENDING,PROCESSING)` 且 `created_at <= NOW()-30m` 的条数；worker 每分钟刷新，只读。
2. 告警 `MallPaymentCapturedUnsettled`（>0，5m，warning）进 `alerts.yml`/`check-alerts.sh`/`alerts_test.yml`。
3. 订单页支付轮询超时文案改为“支付处理中，已记录，无需重复支付；请稍后刷新页面确认。”；不清除订单状态、不声称已支付。
4. 测试：payment worker 计数（old/recent/DONE 三态）；promtool；前端 typecheck。
5. `cmd/payment` 注册 worker；`go test`/`go build`；AC-61 仍 `有引用`（本片不单独升 AC）。

## 非目标

- 不实现每日对账补口（`PAY-AC61-RECON-01`）。
- 不改 `payment_settlement_tasks` schema、不自动重试/不自动退款。
- 不新增用户入口/接口。

## Verification

- `TEST_MYSQL_DSN=... go test -run TestCapturedUnsettled ./internal/services/payment`
- `./scripts/check-alerts.sh` + promtool
- `go build ./...`；`pnpm typecheck`
