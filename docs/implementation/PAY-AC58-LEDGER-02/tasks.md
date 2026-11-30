# PAY-AC58-LEDGER-02 tasks

- [x] T1 `AdmitRefund` 入口显式归一空 source（`aftersale` + warn）；helper/release 去默认
- [x] T2 `markRefundApplicationDoneTx` 严格等额（任何不一致 → Failed 回滚）
- [x] T3 空 source 兼容回归 + 低/高/账本分歧三子例
- [x] T4 order 包 `-race` + 受影响包回归
- [x] T5 evidence + 独立 R3 审查（round 1 FAIL → round 2 SCOPED-PASS，B1/B2 关闭）
