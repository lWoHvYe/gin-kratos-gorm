# RECON-05 plan（R2；对账指标 + 差异告警）

| 项 | 值 |
|---|---|
| change_id | `RECON-05` |
| 级别 / 风险层 | 实现（R2；ADR-0005 §11.2 已批；指标/告警，无迁移/契约/状态机） |
| base | `f5a7afc`（RECON-04 之后） |
| outcome | 每次对账 run 后设置 `mall_reconciliation_diffs_total{service,equation}`（gauge；干净 run 归零），并新增 `MallReconciliationDiffs`（>0 持续 10m，warning）告警 + promtool firing 用例 |
| deadline | 2026-12-15（D-02） |
| blockers | 无 |
| done_when | ① 两服务 run 后 metric 按 equation 置位/归零（单测断言）；② `make alerts-check` 通过（结构 + promtool firing）；③ `go build`/`vet`/`lint-new` 0；④ 复核者独立复跑 |

## 范围

- `internal/platform/metrics`：新增 `ReconciliationDiffs` GaugeVec，名 `mall_reconciliation_diffs_total`（ADR 指定名；虽是 `_total` 但语义为“最近一次 run 的差异数”，干净 run 必须归零才能让告警清除）。
- `internal/services/{order,payment}/reconciliation.go`：commit 后按各自 equation 列表设置（含 0）。
- `deploy/compose/observability/alerts.yml`：`max by (service, equation) (mall_reconciliation_diffs_total) > 0`，for 10m，warning。
- `alerts_test.yml`：firing 用例；`scripts/check-alerts.sh` required map 增加。
- 测试：order/payment 对账测试断言 metric 值（run 后 >0、修复后 0）。

## 非目标

- 不做 Admin 只读（RECON-06）、真实 NATS/DTM/Payment 超时注入（RECON-07）。
- 不改 metric 名（ADR 指定 `_total`）；不加 histogram/counter。

## stop_conditions

- `_total` 作为 gauge 被 Prometheus 规范拒绝 → 停，回 ADR 改指标名。
- 告警需要按 equation 静默/分级 → 记录，不在本 change。

## 审阅（2026-12-05，reviewer-recon-05：PASS，0 blocker）

- N1：D-02 行改为仅剩 RECON-06/07（本提交已改）。
- N2：多副本/重启时“跳过已 run 的副本”不重设 gauge，可能保留旧正值；当前 deployments 默认 1 副本，不阻塞。后续在跳过路径按当日 diffs 重水化，或补多副本/重启用例。
- N3：run 在 commit 前失败保留上一次成功值；无“最后成功/失败”信号与回滚用例。
- N4：`docs/ops.md` 未记录 `MallReconciliationDiffs` 处置/owner（runbook 另立）。
- N5：equation 列表与 SQL 循环是两份字面量；未来新增等式需同步。
- N6：`check-alerts.sh` 输出仍写 "backlog rules"（文案）。

## follow_ups

- RECON-06/07；告警通知渠道/runbook 另立。
