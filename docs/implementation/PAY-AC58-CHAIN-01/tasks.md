# PAY-AC58-CHAIN-01 tasks（R3 code-only）

> 模式：Implement → Review-fix；G2+G3；不改 Spec/ADR/生产代码。

- [x] T1 harness：两个 disposable DB + 真实 `migrations/` runner（含 `DELIMITER`）
      `ADR: §4.1`
- [x] T2 测试：Fulfillment `ConfirmReceipt → OpenReceiptDispute → Resolve(UPHELD)`；Order `AdmitRefund(source=aftersale)` → `POST_SHIP_ALLOWED`；回查 receipt/shipment/dispute 不回滚
      `ADR: §4.1`
- [x] T3 证据：`-race`/命令/计数绑定 HEAD；已知限制 owner/expiry
      `ADR: §4.1`
- [ ] T4 独立 R3 审查（作者不审自己）
- [ ] T5 人类合入

## 停止

迁移跑不通、需改生产代码、或断言失败无法区分实现缺陷与夹具 → 停。
