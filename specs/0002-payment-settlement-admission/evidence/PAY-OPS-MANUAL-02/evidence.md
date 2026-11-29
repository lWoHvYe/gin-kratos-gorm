# PAY-OPS-MANUAL-02 实现/证据（R3）

- change_id: PAY-OPS-MANUAL-02; 级别: 实现变更; 风险层: R3
- base: a73f240; 当前工作树（release guard、TestAC62/71、runbook guard、drill D7b）；提交待审查/批准
- Spec: SPEC-0002 v1.13（approved）; ADR: 0007-amd1 1.0
- 结论: **待 R3 代码审查**（测试/drill 已通过；不声称 AC-VERIFIED/Release）。证据在 base `a73f240` + 工作树运行；本 change 提交为 HEAD 后由审查者复跑并绑定。

## AC→检查

| AC | 检查 | 状态 |
|---|---|---|
| AC-62 ② | TCC app `PENDING` + `MANUAL_ABANDON` → 拒；`FAILED_PERMANENT` → 释放并保记录 | `TestAC62ReleaseRequiresAppTermination` PASS（4.85s） |
| AC-62 ① | app `REJECTED` + `USER_WITHDRAW` → 释放；`FAILED_PERMANENT` + `USER_WITHDRAW` → 拒 | 同上 PASS |
| AC-69 普通 | abandon 后 task re-arm CAS 0 rows；task 保持 `FAILED_PERMANENT` | drill D7b（后台运行） |
| AC-71 TCC | guarded admission/batch re-arm 0 rows；强制 ADMITTING 时 driver 拒绝、0 Payment | `TestAC71TccNoRearmAfterAbandon` PASS（1.28s） |
| 回归 | release 既有路径（无 app 普通售后） | `TestReleaseCommitmentSuccessAndIdempotent` PASS（0.93s） |

## 代码/脚本变更

- `internal/services/order/refund_commitment_release.go`：`validateReleaseTrigger` 的 `FAILED_PERMANENT`/`MANUAL_ABANDON` 分支查询 `refund_applications`；存在且非 `FAILED_PERMANENT` → `REFUND_RELEASE_NOT_AUTHORIZED`；无行（普通售后/legacy）保持。
- `docs/ops.md`：TCC re-arm 的 admission/batch CAS 加 `NOT EXISTS ... state='FAILED_PERMANENT'`；并在 re-arm 事务内 `SELECT ... FROM refund_applications ... FOR UPDATE` 预检 `FAILED_PERMANENT`；abandon 后 0 rows/停止。
- `scripts/drill-ops-replay.sh`：D7b 新增普通 task re-arm 0 rows + TCC admission/batch re-arm 0 rows，断言 batch `MANUAL_HOLD`、app `FAILED_PERMANENT`、admission `REVIEW`、commitment `RESERVED`、0 release。
- 新测试：`ac62_release_app_termination_test.go`、`ac71_rearm_after_abandon_test.go`。

## 命令/结果

```text
GOCACHE=$PWD/.gocache GOTMPDIR=$PWD/.gotmp TMPDIR=$PWD/.gotmp \
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC' \
go test ./internal/services/order -run 'TestAC62ReleaseRequiresAppTermination|TestAC71TccNoRearmAfterAbandon|TestReleaseCommitmentSuccessAndIdempotent' -count=1 -v
→ PASS (7.206s)
```

- drill D1-D11：**PASS**（69 passed / 0 failed；`DRILL PASSED`；日志 `.tmp/evidence-ops-replay/drill.log`；HEAD `a73f240` + 工作树）。新增 D7b 输出：ordinary re-arm 0 rows、TCC admission/batch re-arm 0 rows、batch `MANUAL_HOLD`、app `FAILED_PERMANENT`、admission `REVIEW`、commitment `RESERVED`、0 release。
- order 包 `-race -p 1`：**PASS**（`ok gin-kratos-gorm/internal/services/order 275.284s`，exit 0）。

## 未覆盖/已知限制

- 普通售后 release 无法跨服务校验 AfterSales task；控制是 D-24 owner approval/工单证据 + drill task 状态（已知限制，owner lead，expiry 2026-12-31）。
- 手工 SQL 可绕过 runbook guard；TCC driver 仍拒 `FAILED_PERMANENT`（0 Payment），但 batch 可留 `ADMITTING` 需人工修复（已知限制）。
- 全量 Spec/AC 验收、Release 不在本阶段；本 change 不写 `RELEASED` 之外的 AC 状态。
