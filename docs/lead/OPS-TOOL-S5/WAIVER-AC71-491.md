# AC-71:491 人类 waiver（告警投递/值班路由）

- **状态**：APPROVED（waiver）
- **人类决定**：2026-12-10，用户选择 B（waiver）
- **范围**：仅 SPEC-0002 **AC-71:491** 的“升级告警至运营负责人/财务”中的**真实投递/值班路由**段；不豁免 AC-71:486–490，不豁免 AC-72 后端段，不豁免 B1/B3。
- **决定**：该段由 `REVIEW-REQUIRED-ALERTS-01`（DEFERRED，owner ops，expiry 2026-12-31）承担；本批已交付规则/指标：
  - `MallRefundReviewPending`、`MallRefundReviewStalled`；
  - `MallRefundReviewUnclaimed24h`、`MallRefundReviewDisposition7d`；
  - `mall_refund_review_backlog`、`oldest_seconds`、`unclaimed_oldest_seconds`；
  - promtool 边界测试与 ops runbook。
- **允许表述**：AC-71 可在“SLA 投递/值班由 `REVIEW-REQUIRED-ALERTS-01` 承担、expiry 2026-12-31”的 KL 下升级为 `已验证`；不得声称“5 分钟告警已上线”或“运营/财务已收到告警”。
- **补偿措施**：SLA 指标/规则、每日对账列出 7 天未处置项、runbook 人工检查；到期前 ops 必须交付 receiver/值班或再次书面 waiver。
- **不包含**：alertmanager 实际 receiver、值班表、真实 drill 接收证据；这些仍是 `REVIEW-REQUIRED-ALERTS-01` 的交付物。
