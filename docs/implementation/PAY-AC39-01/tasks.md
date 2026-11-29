# PAY-AC39-01 tasks（R3 code-only）

- [ ] T1 Order：`paidAmount` 要求 `paid_cent == pay_cent`；测试少付/多付拒绝且零副作用
      `ADR: §3.2`
- [ ] T2 Payment Callback：金额不符不再硬拒；记录实际 captured + 建任务
      `ADR: §2.2/§2.3`
- [ ] T3 Payment worker：MarkPaid 被拒且 captured ≠ pay_cent → `refundNonEffective(..., "mismatch")`、任务 DONE
      `ADR: §2.4/§5.4`
- [ ] T4 非生效记账：mismatch 写 `payment_duplicate_captures` 并置 REFUNDED
      `ADR: §4.1/§5.4`
- [ ] T5 回归：order + payment 包 `-race`
- [ ] T6 证据 + 台账 + 独立 R3 审查
