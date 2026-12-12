# PAY-AC61-RECON-01 plan（AC-61 第二片）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC61-RECON-01` |
| 级别 | 实现（read-only reconciliation + alerts） |
| 风险层 | R2（已批 AC-61；只读方程/指标/告警；无 schema/proto/状态写入） |
| base | `345d98e` |
| deadline | 2026-12-31 |
| outcome | 每日对账增加非生效捕获、永久失败 settlement、已收未结算、REVIEW_REQUIRED、未完成退款申请；永久失败有即时 gauge/alert；AC-61 仍待人工重放入口补齐 |

## done_when

1. Payment 日切方程 `3_non_effective_capture_backlog`（PENDING duplicate capture >30m）、`4_settlement_failed_permanent`、`5_captured_unsettled`（PENDING/PROCESSING >30m）。
2. Order 日切方程 `5_review_required_backlog`（REVIEW_REQUIRED/PENDING_REMOTE >24h）、`6_unfinished_refund_application`（refund_applications PENDING >24h）。
3. `mall_payment_settlement_failed` gauge + `MallPaymentSettlementFailed` alert；`MallPaymentCapturedUnsettled` 已有。
4. `MallReconciliationDiffs` 覆盖新方程；`docs/ops.md` owner/处置说明。
5. 测试：payment/order recon 新方程、failed gauge、promtool；`go test`/`go build`。

## 非目标 / 仍缺

- 未新增 settlement `FAILED_PERMANENT` 的人工重放 API/CLI；现有 ops runbook/入口仍需 ops 确认（AC-61 不因此单独升 `已验证`）。
- 未把用户文案改为 capture 时间（仍用 `order.created_at` 近似）。
- 不做 in-place repair。

## Verification

- `TEST_MYSQL_DSN=... go test -run 'TestReconcileDay|TestCapturedUnsettled' ./internal/services/{order,payment}`
- `./scripts/check-alerts.sh` + promtool
- `go build ./...`
