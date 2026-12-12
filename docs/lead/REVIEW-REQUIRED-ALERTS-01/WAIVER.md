# REVIEW-REQUIRED-ALERTS-01 人类 waiver（AC-72 告警投递/值班）

- **状态**：APPROVED（waiver）
- **人类决定**：2026-12-13，用户明确“AC-72 告警投递/值班 这部份可以先 waiver”。
- **范围**：仅 `REVIEW-REQUIRED-ALERTS-01` 的 **5 分钟告警规则实际投递 + 值班/on-call 路由**。
- **不包含**：
  - AC-72 后端 metric/SLA/queue（已 `已验证`）；
  - `REVIEW-REQUIRED-ENTRY-01` 用户可见文案/人工入口（仍 `未验证`）；
  - 任何“AC-72 整体已验证”或“5 分钟告警已上线”的表述。
- **决定**：投递/值班由 ops 在 expiry 前交付；本批以 waiver 记录 Release 范围。
- **补偿措施**：
  - 每日人工检查 `mall_refund_review_backlog`、`oldest_seconds`、`unclaimed_oldest_seconds` 与 `refund-ops queue`；
  - 7 天未处置项列入日报（AC-72 后端已交付）；
  - 告警规则/指标/promtool 已在仓库，缺的是 Alertmanager receiver 与值班表。
- **owner / expiry**：ops，2026-12-31。
- **允许表述**：AC-72 后端段已验证；告警投递/值班在 `REVIEW-REQUIRED-ALERTS-01` waiver 下，不得声称已上线或已收到告警。
- **到期**：未交付 receiver/值班或未再次书面 waiver，Release 必须重新评估。
