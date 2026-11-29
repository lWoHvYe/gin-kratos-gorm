# PAY-AC41-01 tasks（R3 code-only）

- [ ] T1 Order：MarkPaid/TccConfirmMarkPaid 冲突 message 含 `DUPLICATE_PAYMENT`
      `ADR: §2.3`
- [ ] T2 Payment：`dup` 身份（`pay:<no>:dup`）与 ledger 条件
      `ADR: §5.1/§5.4`
- [ ] T3 测试：Order 第二支付信号；Payment worker 退款/ledger/task/聚合
- [ ] T4 回归：payment `-race`、order AC 测试
- [ ] T5 证据 + 台账 + 独立 R3
