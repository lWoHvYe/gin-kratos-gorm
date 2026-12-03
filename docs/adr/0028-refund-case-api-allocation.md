# ADR-0028 — RefundCase gRPC API 与 Order allocation planner

| 项 | 值 |
|---|---|
| Status | **Proposed（R3 契约 amendment）** |
| Change ID | `REFUND-API-01` |
| Tier | R3（跨服务/资金/迁移） |
| Base | `5435620` |
| Related | SPEC-0016 §14；ADR-0026 |

## 决策

1. **Order 是唯一 allocation planner**：caller 只提交金额/items/group/payment 依据，不提交 allocations；Order 读 Payment 的 per-intent 事实规划。
2. **Payment 暴露 per-intent 只读事实**：`Intent.non_effective`（来自 `payment_duplicate_captures`）+ `ListOrderIntents`；`GetPaymentByOrder` 保持聚合，不用于规划。
3. **内部 `RefundCaseService`**：Submit/Get/Cancel/Claim/Review/ResolveLegacy；仅内部网络/服务身份。
4. **admission 绑定**：`refund_cases` 增 `refund_id` 唯一索引；SubmitCase 写 refund_id；AdmitRefund 按 refund_id 找 case，strict 拒绝缺失/transitional 创建兼容 case+告警（`REFUND_CASE_BINDING`，cutover 后 strict）。`admission_result` 是 materialized projection：唯一刷新者=Order Admission writer，与 admission 同 tx；权威 `order_refund_admissions`。
5. **TCC**：新增 `CreateTCCBatch(batch_id, groups[])`；一次创建父+全部子，组子带 group_no/payment_no/refund_id/amount；逐子规划；父只聚合。
6. **legacy**：ResolveLegacyPayment 只传 `payment_no`；Order planner 按该 payment 的 intents 规划 allocations，caller 不传 allocations。
7. **cutover 门禁**：`REFUND_ORCHESTRATOR_ENABLED`/`REFUND_CASE_BINDING` 控制旧 Payment 直退/consumer/`refundNonEffective` 与 strict/transitional；0028 迁移 ALTER+backfill；每步 gate+回滚。
8. **旧 `refundNonEffective`**：settlement 失败在 cutover 后只发 correction 事实，Order 建 case；不得 Payment 直退。

## 备选

- caller 规划：边界差，否决。
- Payment 规划：违反单一写者，否决。
- 事件驱动 Submit：caller 无法同步拿到 case/admission，否决。

## 后果

- Proto `Intent.non_effective`、`RefundCaseService`、`refund_cases.refund_id` 索引、flag/cutover；代码后续实现。
- ADR-0026 的单一写者不变；本 ADR 只补 API/planner/cutover。
