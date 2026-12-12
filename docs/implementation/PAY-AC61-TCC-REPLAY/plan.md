# PAY-AC61-TCC-REPLAY plan

| 项 | 值 |
|---|---|
| change_id | `PAY-AC61-TCC-REPLAY` |
| 级别 | 实现（R3 高风险） |
| 风险层 | R3（TCC settlement 状态机/资金/跨服务） |
| Spec | SPEC-0002 AC-61 `payment_no` TCC 分支 |
| ADR | ADR-0034（TCC new-gid replay；UAT spike） |
| base | `7a050b1` |
| outcome | TCC `FAILED_PERMANENT` settlement task 可人工 replay：生成新 gid、worker 用 task gid 调 TCC；旧 gid/legacy 409；不自动重试/不重复副作用 |

## done_when

1. `ReplaySettlementTask` 允许 `dtm_gid=payment-confirm:*`：生成 `<base>:r<version+1>`；`legacy-unknown`/未知 gid 409；direct 保持空 gid。
2. `markPaidTCCWithGID`：worker 使用 claim 的 task.GID；callback 保持固定 gid；同 payment 的 ALLOCATED/SHIPPED/COMPLETED/... 幂等。
3. 测试：TCC replay 新 gid、legacy 409、ALLOCATED Try/Confirm；UAT 新 gid 两次重放（已完成）。
4. 代码 B；AC-61 仍 `有引用`（TCC batch/capture/AC-72 residual）。

## 非目标

- TCC batch-only replay；历史 legacy；capture-time；AC-72 入口。
- 自动重试；不新增 schema/proto。

## Verification

- `go test ./internal/services/payment -run 'TestReplaySettlementTask|TestTcc'`
- 本地 ALLOCATED idempotency test
- UAT 新 gid 两次重放 evidence
