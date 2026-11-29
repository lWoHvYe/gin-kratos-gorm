# PAY-AC58-CHAIN-02 tasks（R3 code-only）

- [x] T1 消费者：dispute_resolved(UPHELD) → REFUND_ONLY 待审售后单（client_request_id 幂等）
- [x] T2 wiring：`cmd/aftersales` 启动消费者
- [x] T3 测试：UPHELD/重复/REJECTED/零元跳过
- [x] T4 证据 + 台账 + 独立 R3
