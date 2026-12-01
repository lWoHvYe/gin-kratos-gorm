# OPS-ALERTS-01 plan（R2；复核队列 5 分钟告警）

| 项 | 值 |
|---|---|
| change_id | `OPS-ALERTS-01` |
| 级别 / 风险层 | 实现变更（ops 告警配置）/ **R2** |
| base | `d70b520` |
| 目标 | 交付 AC-61/AC-72 的 `REVIEW-REQUIRED-ALERTS-01` 规则段：`REVIEW_REQUIRED` backlog/oldest 的 5 分钟告警规则 + promtool 测试 + 结构守卫 |
| 依据 | AC-61/AC-72；`docs/ops.md` 复核对账段；`REVIEW-REQUIRED-ALERTS-01`（原 DEFERRED，owner ops） |

## 变更

- `deploy/compose/observability/alerts.yml` 新增：
  - `MallRefundReviewPending`：`mall_refund_review_backlog > 0`，`for: 1m`，warning；
  - `MallRefundReviewStalled`：`mall_refund_review_oldest_seconds > 300`，`for: 1m`，critical。
- **5 分钟 SLA 载体 = `MallRefundReviewPending`**：gauge 每 1m 刷新、规则 `for: 1m`，进入复核后约 1–2m firing（<5m）。`MallRefundReviewStalled` 是 **>5m 的升级告警**（oldest>300s 后再 1–2m firing，约 7m），不承担 5 分钟 SLA；promtool 边界用例覆盖 5m 无告警/7m 告警。
- `alerts_test.yml` 增加两条 series + promtool 断言；`scripts/check-alerts.sh` 的 required map 增加两条。
- `docs/ops.md` 对账段把“rules owned by ALERTS-01”改为已实现位置/指标。

## 非目标

- 不改 metrics/后端（`mall_refund_review_backlog`/`oldest_seconds` 已有）。
- 不做值班路由/Alertmanager 部署（ops，`deploy/**` 运维）。
- 不做用户入口/人工 re-arm 工具（`REVIEW-REQUIRED-ENTRY-01`，另议）。

## 检查

| 检查 | 期望 |
|---|---|
| `scripts/check-alerts.sh` | 结构守卫 OK + promtool SUCCESS |
| 5 分钟 SLA 载体明确 | `MallRefundReviewPending` 1–2m firing；`Stalled` 为 >5m 升级 |
| promtool 边界 | series 从 5m 起为 1/301：5m 无告警、7m Pending/Stalled 告警 |
| 不改代码/迁移/AC 正文 | diff 只含 deploy/docs/scripts |

## 已知限制（owner/expiry）

- 真实 Alertmanager 路由/值班部署未验证；owner ops/2026-12-31。
- 用户可见“退款处理中（需人工核对）”与人工入口仍归 ENTRY-01；owner Lead/BFF/ops/2026-12-31。
