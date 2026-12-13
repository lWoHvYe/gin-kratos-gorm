# SPEC-BACKFILL-AFTERSALES-01 plan（approved 2026-12-13）

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-AFTERSALES-01` |
| 级别 | 治理/回填（R2；退款/回库边界） |
| Spec | 新 `specs/0023-aftersales/spec.md`（as-is） |
| base | `6a07f83` |
| outcome | aftersales as-is 契约：售后单生命周期、退款/退货/回库、责任/运费 hold、额度 ledger、任务/事件；跨引用 0001/0002/0016，不复制领域 AC |
| done_when | ① 边界/ownership；② 状态/接口/事件；③ AC/check ref；④ 契约 B |

## 审计结论

aftersales 有独立生命周期（REQUESTED/APPROVED/REJECTED/REFUNDING/RETURNING/RETURN_RECEIVED/REFUNDED）、退货/回库、责任判定、运费 hold、额度 ledger、refund task；现有 0001/0002/0016 只覆盖碎片，**应建独立模块 Spec**，不并入 order/payment。
