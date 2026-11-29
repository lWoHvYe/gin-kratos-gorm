# PAY-AC47-01 tasks（R3 code-only）

- [x] T1 Order：definite 库存失败 → abort + `INVENTORY_NOT_READY`
- [x] T2 Payment：D-11 2h 升级 → CancelOrder → cancel 退款 → DONE
- [x] T3 测试：明确/技术失败、D-11 前/后
- [x] T4 回归：payment + order 全包 `-race`
- [x] T5 证据 + 台账 + 独立 R3
