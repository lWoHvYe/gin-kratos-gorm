# PAY-AC61-TCC-IDEM-01 tasks

| # | task | AC→check | 退出条件 | 状态 |
|---|---|---|---|---|
| T1 | DTM gid spike（同/新 gid） | AC-61 TCC `payment_no` | old gid 拒绝、new gid 重跑记录 | done |
| T2 | Order 同 payment Try/Confirm 幂等 | AC-45/AC-61 | 二次调用 status/paid/log 不变 | ref existing |
| T3 | Inventory 二次 Try/Confirm | AC-61/INV | stock/reservation/ledger 不变 | done |
| T4 | Pricing 二次 Try/Confirm | AC-61 | coupon/outbox 不重复 | done |
| T5 | 结论/ADR 更新 | AC-61 | 三绿（已终态）→ 仍需 partial-confirm window + real DTM/services E2E；未全证不生产 | pending |

T4 已完成；但 partial-confirm window（一个 SKU 已 CONFIRMED、另一个 HELD）与真实 DTM+服务 E2E 未证，仍不得写 `PAY-AC61-TCC-REPLAY` 生产代码。
