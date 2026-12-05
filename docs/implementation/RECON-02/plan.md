# RECON-02 plan（R3 code-only；Payment 日终对账等式 ②）

| 项 | 值 |
|---|---|
| change_id | `RECON-02` |
| 级别 / 风险层 | 实现（R3 code-only；ADR-0005 §11 已 accepted，无新迁移/契约/状态机） |
| base | `3766d17`（RECON-01 之后） |
| outcome | Payment 每日对账 job 落地：`payment_reconciliation_runs/diffs`（表已在 0010）由 writer 写入；等式 ② 只读，差异只暴露不改账 |
| deadline | 2026-12-15（D-02 到期；本 change 只覆盖 Payment ②，Admin/指标/告警/超时注入仍 follow-up） |
| blockers | 无（表已在；Payment worker 已用 `runtime.Workers`） |
| done_when | ① focused 测试在真实 MySQL PASS（order 级超退、intent 级超退、重跑幂等、修复后差异消失、只读）；② `go build`/`vet`/`lint-new` 0；③ `cmd/payment` 接 00:10 日循环；④ 复核者独立复跑 |

## 范围

- `internal/services/payment/reconciliation.go`：`ReconcileDay` + `RunReconciliation` + 窗口判断。
- 等式 ②（只读）：
  - `2_order_refund_le_captured`：按 order 聚合 `Σ refunded_cent <= Σ captured_cent`；
  - `2_intent_over_refund`：按 order 聚合 intent 级 `Σ max(refunded_cent − captured_cent, 0)`，暴露 order 内被 offset 的单 intent 超退。
- runs：`service='payment'`，`UNIQUE(service,run_date)`；同日重跑删除/重建 diff 快照；失败不写行。
- 调度：当地 00:10 Asia/Shanghai 后、当天无 runs 行则跑；每分钟检查。

## 非目标

- 不改 payment_intents/refund 事实；不自动修复；不写 Admin/指标/告警（RECON-03/04）。
- 不新增迁移；不改 proto/AC/SPEC/ADR 正文。
- 不覆盖真实 NATS/DTM/Payment 超时注入（RECON-04）。

## stop_conditions

- 需要改 `payment_intents` 或退款事实才能对账 → 停。
- ② 需要跨库联查 Order/AfterSales → 停（归 RECON-03/ADR）。
- Admin/指标/告警被塞进本 change → 拆出。

## 审阅（2026-12-05，reviewer-recon-02，B1 已修）

- B1：多 intent 用例改为“订单级健康、单 intent 超退”（A=600/700、B=400/300）→ 只允许 `2_intent_over_refund` 触发；反向核对：把该 SQL 换成 order 级公式会失败。
- N1：order 级 `SUM` 覆盖全部 `payment_intents`（含 `payment_duplicate_captures` 非生效捕获）；Spec 0002 S1/S2 要求订单级只计生效支付。ADR §11 未写明，RECON-03/Admin 消费前需裁决 effective-only vs all-intent；owner lead/2026-12-15。
- N2：`checked` = distinct orders + intents，含非生效/重复计数，Admin 文档需说明。
- N3：失败重试/多副本锁/跨日重启未测试；代码语义由 RECON-03 补。
- N4：同日重跑 delete+insert（非字面 upsert），`id/created_at` 重置；Admin 不得依赖首次发现时间。
- N5：已补 runs `diffs=0` 断言。
- N6：0010 的 `UPDATE refunds` 回填路径在测试零行上执行，未覆盖存量行。

## follow_ups

- `RECON-03` Admin 只读 + `mall_reconciliation_diffs_total` + 差异 >0 告警 + ④ 语义澄清；`RECON-04` 超时注入。
- D-02 关闭需 02/03/04 全部完成；本 change 只登记 Payment ② 已实现。
