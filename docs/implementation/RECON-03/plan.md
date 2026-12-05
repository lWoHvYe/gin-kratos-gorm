# RECON-03 plan（R2；Payment ② order 级 effective-only）

| 项 | 值 |
|---|---|
| change_id | `RECON-03` |
| 级别 / 风险层 | 实现（R2；ADR-0005 §11 + SPEC-0002 S1/S2 已批；无迁移/契约变更） |
| base | `3b8c8d0`（RECON-02 之后） |
| outcome | ② order 级只聚合生效支付：`payment_duplicate_captures` 标记的非生效捕获不进入 `Σ captured/refunded`，避免用非生效捕获掩盖有效 intent 的超退 |
| deadline | 2026-12-15（D-02） |
| blockers | 无 |
| done_when | ① 新用例“有效 intent 超退 + 非生效 duplicate 使 order 级看似健康”在旧 SQL 下必失败、新 SQL 下 PASS；② focused/全 payment 包 PASS；③ `lint-new` 0；④ 复核者独立复跑 |

## 范围

- `internal/services/payment/reconciliation.go` 的 `2_order_refund_le_captured`：
  - diff/count SQL 加 `NOT EXISTS (SELECT 1 FROM payment_duplicate_captures ...)`，与 `repo.go` 的 `orderRefundedCent` 生效口径一致；
  - `2_intent_over_refund` 仍覆盖全部 intent（非生效 intent 自身超退仍应暴露）。
- 新测试 `TestReconcileDayPaymentExcludesNonEffectiveCaptures`：有效 1000/1200 + duplicate 800/0 → 旧 SQL order 级 1800/1200 显示健康；新 SQL 报 order 级 200 + intent 级 200。
- 更新 `RECON-02` 的 N1 为已处理（不改 AC/SPEC/ADR 正文）。

## 非目标

- 不改 `payment_intents`/`payment_duplicate_captures` 数据；不改 ② 的 intent 级口径；不做 Admin/指标/告警（RECON-04/05）。

## stop_conditions

- 非生效捕获需要跨 Order/AfterSales 判定 → 停（当前 `payment_duplicate_captures` 已足够）。
- 需要改 `checked` 的 Admin 语义 → 记录，不在本 change。

## 审阅（2026-12-05，reviewer-recon-03：PASS，0 blocker）

- N1（RECON-02）closed：order 级 SQL/count 与 `repo.orderRefundedCent` 同谓词；用 base SQL overlay 反证新用例会失败。
- NB1：`checked` 是“生效 distinct order + 全部 intent”混合域；Admin 消费前需文档化。
- NB2：`payment_duplicate_captures` 只记 dup/mismatch，cancel 分支不回写；cancelled 订单捕获仍计入 order 级，但无生效 sibling，不会掩盖有效超退；若需 S1 字面 effective-only 另立 change/ADR（owner lead）。
- NB3：文档编号漂移已在本提交校正（RECON-02 N1 → closed；D-02 剩余项 → RECON-04/05/06/07）。
- NB4：未单独构造“非生效 intent 自身超退”边角；intent 级仍全量覆盖，风险低。

## follow_ups

- RECON-04 ④ 创建投影、RECON-05 指标/告警、RECON-06 Admin 只读、RECON-07 超时注入。
