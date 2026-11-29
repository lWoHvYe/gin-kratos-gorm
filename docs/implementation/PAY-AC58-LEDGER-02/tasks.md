# PAY-AC58-LEDGER-02 tasks

- [x] T1 `AdmitRefund` 入口拒绝空 source；helper/release 去掉默认
- [x] T2 `markRefundApplicationDoneTx` 比对 application amount（超→fail；低→DONE+对账日志）
- [x] T3 更新空 source 既有测试 + 新增超/低准入额测试
- [x] T4 order 包 `-race` + 受影响包回归
- [ ] T5 evidence + 独立 R3 审查
