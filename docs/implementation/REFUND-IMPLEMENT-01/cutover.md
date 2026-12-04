# REFUND-IMPLEMENT-01 no-history cutover

| 项 | 值 |
|---|---|
| 前提 | 人类 2026-12-04：旧表无历史/非正式数据；不做 backfill/parity/read-only |
| owner | lead（执行）/ human（批准/停机窗口） |
| 顺序 | ① flag on/drain ② Order 脚本 ③ Payment 脚本 ④ 新路径 E2E ⑤ 观察 |
| Order | `scripts/refund-cutover-empty-order.sql`（refund_applications/refund_batches） |
| Payment | `scripts/refund-cutover-empty-payment.sql`（refunds） |
| 验证 | TCC/legacy/AfterSales/correction 新路径；旧 API/consumer 0；projection 由新路径重建 |
| rollback | **不提供回旧 authority**：旧表为空、TRUNCATE 不可逆；只能 flag off + 维护窗口重建（无历史数据，故无业务丢失）。若 human 要求可回退，必须在执行前另立方案。 |
| limitation | 旧表仍是 projection，不是只读历史；read-only 延后到 projection 移除。 |
