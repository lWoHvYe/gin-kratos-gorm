# PAY-AC58-CHAIN-02 tasks（按 ADR-0014）

- [x] T0 契约：ADR-0014 round 3 审查 + 人类批准
- [x] T1 producer：`shipment.dispute_resolved` 带 `fulfillment_group_no`
- [x] T2 registry：`shipmentEvent` 补 `dispute_id/resolved_at_unix`（可选）
- [x] T3 consumer：按组行 + INV-47 剩余建单；剩余 0 跳过；缺组多组 fail-closed
- [x] T4 测试：多组两组各一张、缺组 fail-closed、reopen 剩余、key 长度
- [ ] T5 证据 + 独立 R3
