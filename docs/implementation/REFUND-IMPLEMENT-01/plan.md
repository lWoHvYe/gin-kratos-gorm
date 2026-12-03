# REFUND-IMPLEMENT-01 plan（R3；按 SPEC-0016 重新生成退款）

| 项 | 值 |
|---|---|
| change_id | `REFUND-IMPLEMENT-01` |
| 级别 / 风险层 | 实现变更 / **R3** |
| base | `d367041`（SPEC-0013/0015/0016 已批准） |
| 目标 | 实现 Order RefundCase 聚合/命令、Payment ExecuteRefundCase、TCC 父子、correction/legacy/zero、迁移/cutover |

## Phase

1. **S1** Order schema + 纯领域状态机/校验 + 单测。
2. **S2** Order repo/命令（Submit/Admission/Cancel/Rearm/Abandon/Zero）+ MySQL 测试。
3. **S3** Order executor command/outbox + result/reconcile + events。
4. **S4** Payment `ExecuteRefundCase` + execution facts + outbox；TCC 父子；correction/legacy。
5. **S5** 迁移/backfill/cutover；退役旧直退/consumer；AC-F1..F27 + 代码 B。

## 允许/禁止

- 允许：migrations/order/0027、migrations/payment/0013、internal/services/order/refund_*、payment/refund_executor*、proto、cmd。
- 禁止：保留 Payment 直退路径（cutover 后）、自动补偿、双写、改 admission/commitment 语义。

## 停止条件

- 旧 in-flight 无法映射/ drain；TCC 父级门禁无法满足 AC-65；Payment 单 tx 无法覆盖 allocations；代码 B 前 AC 无负例。

## 已知限制

- AC-F1..F27 在实现完成前保持 `未验证`；0013 C5/0015 S3–S6 cutover 后重验。
