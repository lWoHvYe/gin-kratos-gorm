# PAY-AC61-TCC-IDEM-01 plan（TCC service-level idempotency spike）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC61-TCC-IDEM-01` |
| 级别 | 实现（test-only spike；无生产代码/迁移） |
| 风险层 | R2（只加测试） |
| Spec | SPEC-0002 AC-61；ADR-0034 Clarify |
| base | `ceb5f57` |
| outcome | 证明 Order/Inventory/Pricing 的 TCC 分支在“已 PAID/已 CONFIRMED/已 USED”下可被新 gid 重跑而不重复副作用；未证明前不写生产 TCC replay |

## done_when

1. DTM gid 行为 spike 已记录（旧 gid 拒绝、新 gid 重跑分支）——完成。
2. Order：同 payment 的 Try/Confirm 二次调用幂等（现有 `TestAC45...` + 复核）。
3. Inventory：`TccTryConfirm`/`TccConfirm` 二次调用不重复改 stock/reservation——新增测试通过。
4. Pricing：`TccTryConsume`/`TccConfirmConsume` 二次调用不重复消费/outbox——待补。
5. 结论：三服务全绿才允许 `PAY-AC61-TCC-REPLAY`；任一未证 → 回 ADR/waiver。

## 非目标

- 不改生产 `markPaidTCC`/`ReplaySettlementTask`；不新增新 gid 实现；不做 TCC batch。
- 不提交 evidence；测试作为 check refs。

## Verification

- `go test ./internal/services/order -run 'TestAC45|TestAC41'`
- `go test ./internal/services/inventory -run TestTccConfirmIdempotentOnAlreadyConfirmed`
- Pricing 测试待补；未绿不得进入实现。
