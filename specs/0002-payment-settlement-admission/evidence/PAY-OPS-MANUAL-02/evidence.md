# PAY-OPS-MANUAL-02 实现/证据（R3）

- change_id: PAY-OPS-MANUAL-02; 级别: 实现变更; 风险层: R3
- base: a73f240; 实现 `f9e6edb`（release guard/tests）；修复 `4206c27`（ADR errata 1.1 carrier-first/runbook/drill/tests）；证据以 `4206c27` 为准（审查者复跑）
- Spec: SPEC-0002 v1.13（approved）; ADR: 0007-amd1 1.0 + **errata 1.1（carrier-first；R3 第 2 轮复审后生效）**
- 结论: **SCOPED-PASS（R3 2/2，B-1…B-3 关闭；待人类批准）**；ADR errata 1.1 carrier-first + runbook 全组守卫 + drill ①/多组；不声称 AC-VERIFIED/Release。

## AC→检查

| AC | 检查 | 状态 |
|---|---|---|
| AC-62 ② | TCC app `PENDING` + `MANUAL_ABANDON` → 拒；`FAILED_PERMANENT` → 释放并保记录 | `TestAC62ReleaseRequiresAppTermination` PASS（4.85s） |
| AC-62 ① | app `REJECTED` + `USER_WITHDRAW` → 释放；`FAILED_PERMANENT` + `USER_WITHDRAW` → 拒 | 同上 PASS |
| AC-69 普通 | abandon 后 task re-arm CAS 0 rows；task 保持 `FAILED_PERMANENT` | drill D7b（后台运行） |
| AC-71 TCC | guarded admission/batch re-arm 0 rows；强制 ADMITTING 时 driver 拒绝、0 Payment；终态集合（FAILED_PERMANENT/REJECTED/CANCELLED）；多组 batch | `TestAC71TccNoRearmAfterAbandon` + `TestAC71TccTerminalSetNoRearm` + `TestAC71TccMultiGroupBatchNoRearm` PASS |
| 回归 | release 既有路径（无 app 普通售后） | `TestReleaseCommitmentSuccessAndIdempotent` PASS（0.93s） |

## 代码/脚本变更

- `internal/services/order/refund_commitment_release.go`：`validateReleaseTrigger` 的 `FAILED_PERMANENT`/`MANUAL_ABANDON` 分支查询 `refund_applications`；存在且非 `FAILED_PERMANENT` → `REFUND_RELEASE_NOT_AUTHORIZED`；无行（普通售后/legacy）保持。
- `docs/ops.md`：**carrier-first**（ordinary task / TCC batch+全部 app 先 `FOR UPDATE` 预检；终态 `FAILED_PERMANENT/REJECTED/CANCELLED` → 零写）；Order CAS 的 admission 按 `refund_id`、batch 按 `batch_id` 全组加 `NOT EXISTS`；task 更新在 Order CAS 之后。
- `scripts/drill-ops-replay.sh`：D7b ordinary 先走 task 预检并断言 admission 不变；TCC 用真实 `tcc:PAY-OPS-2:G1`；新增 ① `REJECTED` 与多组 batch（G1 terminal、G2 PENDING）负例；断言 batch `MANUAL_HOLD`、admission `REVIEW`、commitment `RESERVED`、0 release。
- 新测试：`ac62_release_app_termination_test.go`、`ac71_rearm_after_abandon_test.go`。

## 命令/结果

```text
GOCACHE=$PWD/.gocache GOTMPDIR=$PWD/.gotmp TMPDIR=$PWD/.gotmp \
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC' \
go test ./internal/services/order -run 'TestAC62ReleaseRequiresAppTermination|TestAC71TccNoRearmAfterAbandon|TestReleaseCommitmentSuccessAndIdempotent' -count=1 -v
→ PASS（作者 9.871s；审查者@`4206c27` 17.039s；含 TestAC71 terminal set/multi-group）
```

- drill D1-D11：**PASS 79/0**（`DRILL PASSED`；审查者复跑 @`4206c27`；作者复跑 @`f9e6edb`+WT；carrier-first/①/多组断言全 OK）。
- order 包 `-race -p 1`：**PASS**（作者 284.851s；审查者@`4206c27` 307.400s，exit 0）。

## 未覆盖/已知限制

- 普通售后 release 无法跨服务校验 AfterSales task；控制是 D-24 owner approval/工单证据 + drill task 状态（已知限制，owner lead，expiry 2026-12-31）。
- 手工 SQL 可绕过 runbook guard；TCC driver 仍拒 `FAILED_PERMANENT`（0 Payment），但 batch 可留 `ADMITTING` 需人工修复（已知限制）。
- 全量 Spec/AC 验收、Release 不在本阶段；本 change 不写 `RELEASED` 之外的 AC 状态。
