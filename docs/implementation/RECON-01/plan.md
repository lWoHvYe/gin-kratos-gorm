# RECON-01 plan（R3 code-only；Order 日终对账核心）

| 项 | 值 |
|---|---|
| change_id | `RECON-01` |
| 级别 / 风险层 | 实现（R3 code-only；ADR-0005 §11 已 accepted，无新契约/无状态机变更） |
| base | `862b55d`（open-work 快照；HEAD） |
| outcome | Order 每日对账 job 落地：新增 `order_reconciliation_runs`，按 `run_date` 幂等写 runs/diffs；四等式 ①/①a/③/④ 只读计算，差异只暴露不改账 |
| deadline | 2026-12-15（adr-0005 D-02 到期；本 change 只覆盖 Order 侧，Payment/Admin/告警见 follow-up） |
| blockers | 无（ADR §11 已 accepted；表/列已存在，仅 runs 表缺失） |
| done_when | ① `go test ./internal/services/order -run Reconcil` 在真实 MySQL 上 PASS（含差异、修复后差异消失、重跑不重复、业务表零写入）；② `go build ./...`、`go vet`、`make lint-new` 0；③ `cmd/order` 接日循环（00:10 Asia/Shanghai，按 run_date 去重）；④ 复核者独立复跑 |

## 范围

- 新迁移 `migrations/order/0029_order_reconciliation_runs.sql`（`UNIQUE(service,run_date)`）。
- `internal/services/order/reconciliation.go`：`ReconcileDay(ctx, db, runDate)` + `RunReconciliation(ctx, db, logger)`。
- 四等式（只读）：
  - `1_order_pay`：`Σ order_items.line_paid_cent + orders.freight_cent = orders.pay_cent`
  - `1a_freight`：`orders.paid_cent − Σ line_paid_cent = orders.freight_cent`（仅 `paid_cent > 0`）
  - `3_group_freight`：`Σ order_fulfillment_groups.freight_share_cent = orders.freight_cent`
  - `4_shortage_after_sale`：`RESOLVED_REFUND` 缺货案超过 24h 仍无 `refund_after_sale_no`（按 order 聚合）
- runs 行：`checked` = 各等式扫描行数之和；`diffs` = 本次差异行数；同一 `run_date` 重跑先清后写，不累加。
- 调度：进程内每分钟检查；当地 00:10 后、当天无 runs 行则跑一次（失败不写行，下一分钟重试）。

## 非目标

- 不改账、不自动修复差异；不写 Payment ②、Admin 只读、指标/告警（RECON-02/03/04）。
- 不改订单/退款状态机、proto、AC、SPEC/ADR 正文。
- 不做 D-02 的 NATS/DTM/Payment 超时注入（RECON-04）。

## 模型

| 事实 | 所有者 | 触发 | 后置 | 权威 |
|---|---|---|---|---|
| runs/diffs | Order | 每日 00:10 或测试直调 | 只写对账表；业务表 0 写 | ADR-0005 §11 |
| 等式 ①/①a/③/④ | Order | 只读聚合 | 差异行 upsert/replace | ADR-0005 §11.1 |

## stop_conditions

- 需要写业务表/自动改账才能收敛 → 停。
- 现有 schema 缺少等式所需列（需迁移扩列）→ 停，回 ADR/人类。
- 02/03/04 被要求塞进本 change → 拆出。

## follow_ups

- `RECON-02` Payment 等式 ②；`RECON-03` Admin 只读 + `mall_reconciliation_diffs_total` + 差异 >0 告警；`RECON-04` 真实 NATS/DTM/Payment 超时注入。
- D-02 关闭需以上全部完成，本 change 只登记“Order 侧已实现”。

## 审阅非阻断（2026-12-05，reviewer-recon-01）

- N2：同日重跑用“删后重建差异快照”，不是 ADR 字面 upsert；事务内原子、无 stale，语义等价，但 `id/created_at` 会重置。RECON-03 需明确 Admin 是否依赖“首次发现时间”。
- N3：等式 ④ 按 ADR 字面读 `refund_after_sale_no` 投影；该列在 `shop.aftersale.completed.v1` 后才置位，实际衡量“退款完成”而非“after_sale 创建”。需在 RECON-03/ADR 澄清；owner lead/2026-12-15。
- N4：④ 的 expected/actual/diff 是 case 计数，写入 `*_cent` 列；Admin/指标不得按金额求和。
- N5：④ 的 24h 锚点用 `updated_at`（无 `resolved_at` 列）；owner lead/2026-12-15。
- N6：调度只跑当前 CST 日期；跨日/长停机不回补前一天，失败每分钟重试并逐条 Error 日志。
- N9：`checked` 是四等式扫描行数之和（同一订单最多计 3 次），不是 distinct 订单。
- N8：`0029` 的 `service` 默认值已对齐 payment 同名表（无 default）。
- N7/N10：Payment ②、Admin 只读、指标/告警、超时注入、scheduler/并发/跨日/边界测试均为 follow-up（RECON-02/03/04），不阻断本 change。

## 已知限制（owner/expiry）

- 单实例/多实例均安全（runs 行锁串行）；但本 change 不做压测。
- 等式 ④ 的 24h 锚点用 `updated_at`（RESOLVED_REFUND 后的最后变更）；after_sale 缺失时即为解决时间。
