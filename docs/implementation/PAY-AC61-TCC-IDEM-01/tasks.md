# PAY-AC61-TCC-IDEM-01 tasks

| # | task | AC→check | 退出条件 | 状态 |
|---|---|---|---|---|
| T1 | DTM gid spike（同/新 gid） | AC-61 TCC `payment_no` | old gid 拒绝、new gid 重跑记录 | done |
| T2 | Order 同 payment Try/Confirm 幂等 | AC-45/AC-61 | 二次调用 status/paid/log 不变 | ref existing |
| T3 | Inventory 二次 Try/Confirm | AC-61/INV | stock/reservation/ledger 不变 | done |
| T4 | Pricing 二次 Try/Confirm | AC-61 | coupon/outbox 不重复 | done |
| T5 | partial-confirm window | AC-61/INV | 一 CONFIRMED + 一 HELD；二次 Try/Confirm 收敛、ledger 不重复 | done |
| T6 | 真实 DTM + 三服务 E2E | AC-61 | **blocked**：UAT 新 gid 重放时 `TccConfirmMarkPaid` 对 `ALLOCATED` 返回 `order cannot be paid in status ALLOCATED`；本地同一测试 PASS → UAT Order 镜像/代码不一致，先刷新镜像再重跑 | blocked |

T4/T5 已完成；真实 DTM+三服务 E2E 未证，仍不得写 `PAY-AC61-TCC-REPLAY` 生产代码。
