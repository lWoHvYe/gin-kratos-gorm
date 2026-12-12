# REVIEW-REQUIRED-ENTRY-01 plan

| 项 | 值 |
|---|---|
| change_id | `REVIEW-REQUIRED-ENTRY-01` |
| 级别 | 实现（R2，已批 Spec/AC-72 入口段） |
| Spec | SPEC-0002 AC-72 用户入口 |
| base | `3ec8f7a` |
| outcome | C-end order detail exposes `REVIEW_REQUIRED` as “退款处理中（需人工核对）” + `RVW:<refund_id>` ticket; never shows 已退款/退款失败/完成承诺; backend field additive |
| done_when | Order group proto fields; GetOrder projection from `order_refund_admissions`; storefront copy; backend integration test; no lifecycle/refund state mutation |

## 非目标

- 不新增 BFF route；不改 refund state/order status；不做行级审计（REVIEW-AUDIT-01）；不改 AC-72 后端 metric/queue。
