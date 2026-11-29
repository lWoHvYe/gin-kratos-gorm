# PAY-AC43-01 tasks（R3 code-only）

- [ ] T1 `tcc.go`：3 处 `refundUnpayable` → `refundNonEffective(..., "cancel")`；删除旧函数
      `ADR: §4.5/§4.8`
- [ ] T2 测试：结算路径 CANCELLED → key/reason/non_effective_capture/intent/task
      `ADR: §4.5/§4.8`
- [ ] T3 回归：payment 包全量 + `-race`
- [ ] T4 证据 + 台账
- [ ] T5 独立 R3 审查；人类合入
