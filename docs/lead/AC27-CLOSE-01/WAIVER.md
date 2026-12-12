# AC-27 residual waiver（NOWB / LIVE）

- **状态**：APPROVED（waiver，2026-12-13 human）
- **范围**：仅 SPEC-0001 §16.2 的 `AC-27-NOWB-01` 与 `AC-27-LIVE-01` 人工核对/重放入口；不豁免 AC-27A-STATE-01，不豁免 AC-50。
- **AC-27A-STATE-01**：已由 `loadFulfillmentGroups` 的 `a.result=? AND a.state=a.result` 修复；`TestAC27AAdmissionResultDerivation`、`TestAC27AConsumedPreAdmissionClosesFromRealRows` PASS（2026-12-13）。该行关闭，不是 waiver。
- **NOWB**：`CONSUMED+无运单` 保持 `REVIEW_REQUIRED/PENDING_REMOTE`、组未关闭、不打款/不释放；人工按 `docs/ops.md` AC-27-NOWB runbook（Fulfillment S6 证据 + `refund-ops` re-arm/abandon/RELEASE）处理；不自动收敛。
- **LIVE**：`aftersale.completed` DLQ / durable task 租约丢失保持未关闭并告警；人工按 AC-61 manual replay + AfterSales task 重试/新 `refund_id` 处理；不自动写 PRE/关闭/打款。
- **owner / expiry**：ops/AfterSales/Developer，2026-12-31。
- **允许表述**：AC-27A 关闭谓词与读模型告警已实现；NOWB/LIVE 人工路径在 waiver 下，不声称 DLQ/租约已自动收敛。
- **到期**：未交付自动收敛/ops drill 或未再次书面 waiver，Release 重新评估。
