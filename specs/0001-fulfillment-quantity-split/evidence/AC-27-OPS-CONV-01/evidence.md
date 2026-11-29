# evidence — AC-27-OPS-CONV-01

| 项 | 值 |
|---|---|
| change_id | `AC-27-OPS-CONV-01` |
| 级别 | 实现变更（test-only，无生产代码） |
| 授权 Spec | SPEC-0001 **v1.7** AC-27A IF、§16.2；SPEC-0002 **v1.13** AC-50/69/71 |
| base | `cd34f70` |
| head | `8040776`（T5 补审 2026-11-29） |
| 阶段 | 代码（test-only） |
| 结论 | **SCOPED-PASS @8040776**（T5 补审；KL-1 收窄“runbook/real S6”声明）；**AC-27 / AC-27A / AC-27-NOWB-01 / AC-27-LIVE-01 仍“有引用”**；不声称 AC-VERIFIED/Release |

## 1. diff 范围（`cd34f70..8040776`）

| 文件 | 变更 |
|---|---|
| `internal/services/order/ops_replay_convergence_test.go` | 新增 `TestOpsReplayNowbRearmConvergesToPre` |
| `.../evidence/AC-27-OPS-CONV-01/plan.md`、`tasks.md` | 本 change 的 plan/tasks |
| `.../evidence/AC-27-OPS-CONV-01/evidence.md` | 本证据 |

**无生产代码/schema/迁移改动**（reviewer 复跑 `git diff --stat`：3 files / 133 insertions）。

## 2. 测试范围（实际执行）

| 命令 | 结果 |
|---|---|
| `go build ./...` | PASS |
| `go vet ./internal/services/order` | PASS |
| `TEST_MYSQL_DSN=… TEST_NATS_URL=… go test ./internal/services/order -run 'TestOpsReplay' -count=1 -v` | **PASS 5.580s（4/4）**（reviewer @`8040776`；作者 4.581s） |
| 同上 `-race` | **PASS 6.736s** |
| 新用例单跑 `-run '^TestOpsReplayNowbRearmConvergesToPre$'` | **PASS 1.262s** |
| `go test ./internal/services/order -count=1` | **PASS 268.191s**（reviewer；全包，非 SKIP；作者 206.227s） |
| `git diff --check cd34f70 8040776` | exit 0 |

4 个用例：
- **`TestOpsReplayNowbRearmConvergesToPre`（新增）**：CONSUMED+无运单 → `REVIEW_REQUIRED`/`PENDING_REMOTE`；组未关闭；**pre-abandon admission re-arm**（只清复核标记、同 `refund_id`、`version+1`）；`fakeFulfillmentPort` 返回 `CANCELLED`；生产 `AdmitRefund` → PRE/PRE；`groupIsClosed=true`、`effectiveGroupStatus=CANCELLED`；`orders.status` 保持原值；`Payment.Refund` 0 次。**不是**当前 carrier-first runbook，也不是真实 S6（KL-1）。
- `TestOpsReplayAfterSaleCompletedConsumerConvergence`（D1）：真 `shop.aftersale.completed.v1` consumer，投影 REFUNDED、不改 admission、重复幂等、坏消息进 DLQ。
- `TestOpsReplayTCCRearmReDriveConvergence`（D5 PRE）：re-arm 后 `TccCancelMarkPaid` 重驱到 PRE 且只打款一次，重复幂等。
- `TestOpsReplayTCCRearmPostConvergence`（D5 POST）：已离仓组重驱到 POST。

独立 oracle：直接种子 `order_refund_admissions`/permit/group 后经**生产 `AdmitRefund` 路径**重驱，断言 DB 事实与读模型派生；reviewer 另查 DB：`orders.status=PAID`、admission `PRE/PRE` v4、permit `CONSUMED`、group `ALLOCATED/NONE/HELD`、commitment 1 `RESERVED`、outbox 2 admitted + 1 release；不依赖作者自述。

## 3. 未覆盖范围

- 当前 runbook 的 **S6-first / carrier precheck/lock / `review_rearm` 审计 / `version=?` CAS / `RowsAffected=1` / task reset + worker**；本测试只模拟 pre-abandon admission re-arm。
- AfterSales task/TCC batch 的 re-arm、`last_error` canonical、worker/`NO_REPLAY_DRIVER`（归 `AC-27-LIVE-01`/`PAY-OPS-MANUAL-02`）。
- AC-27-NOWB-01 **终态② / AC-62 释放**（`PAY-OPS-MANUAL-02` R3 2/2 SCOPED-PASS 已覆盖，本 change 不重复验收）。
- AC-27A IF 的告警、迟到 `SHIPPED/RECEIVED` 重开、读模型告警路径。
- AC-50/AC-69/AC-71 全量、AC-27 EARS-1/EARS-2 全量、AC-27A 全量、§16.2 其他前后置项。
- 部署式多服务 LIVE、AC-61 人工重放入口/对账、`make verify` 全套、其他包集成。
- 存量 `result=PRE, state≠result` 数据审计（§16.2 AC-27-NOWB-01 一次性审计）。

## 4. 取舍

- **test-only**：不新增生产代码；re-arm 用 SQL 模拟 **pre-abandon admission re-arm**，不伪造当前 runbook 的 carrier-first/真实 S6。
- **用生产 `AdmitRefund` 重驱**而不是直接 UPDATE 成 PRE：确保断言覆盖真实准入路径与落库。
- **AC-27 仍 有引用**：本 change 不声称 AC-VERIFIED；终态②由 `PAY-OPS-MANUAL-02`、lease 由 `AC-27-LIVE-01` 分别覆盖。

## 5. AC 映射（待裁决）

| 条款 | 检查 | 本证据可背书 |
|---|---|---|
| `AC-27-NOWB-01` 终态 ① | 新用例（pre-abandon admission re-arm） | 有引用 |
| DLQ/TCC 重放 | OPS-P5b D1/D5 复跑 | 有引用 |
| `AC-27-LIVE-01` | 独立 `AC-27-LIVE-01`（lease） | 有引用（另 change） |
| `AC-27-NOWB-01` 终态 ② / AC-62 | `PAY-OPS-MANUAL-02` | 有引用（另 change） |
| AC-27 整体 | 未全部关闭 | 有引用；不 AC-VERIFIED |

## 6. 已知限制 KL-1（人类接受后注记）

| 字段 | 内容 |
|---|---|
| 内容 | 本测试的 re-arm 是 **pre-abandon admission re-arm**（只清 `REVIEW_REQUIRED`、同 `refund_id`、`version+1`），不是当前 `docs/ops.md` D5 的 carrier-first runbook；S6 是 `fakeFulfillmentPort` 返回 `CANCELLED`，不是真实 `shipments` 证据。 |
| owner / expiry | `lead`（测试/证据）/ `ops`（runbook）；expiry **2026-12-31**。 |
| 范围 / 影响 | 仅 `AC-27-NOWB-01` 终态① 与 `AC-27-LIVE-01` 的本测试证据；影响 `INV-51`（re-arm 需真实 S6+授权+审计）、`INV-52`（不得用取消副作用分类）。 |
| 处置 | 不阻断本测试的 Order 收敛断言（SCOPED-PASS）；但**不得**把本测试作为当前 carrier-first runbook 的证据，也不得据此把 AC-27-NOWB-01 标 `已验证`；carrier-first 由 `PAY-OPS-MANUAL-02` 覆盖。 |
| 批准点 | 人类接受 KL-1 后作注记；不接受则阻断 AC-27-NOWB-01 ① 升“已验证”（不影响 T5 测试审查结论）。 |

## 7. 结论

- T5 补审 **SCOPED-PASS**（`reviewer-ac27-ops-conv-01`，2026-11-29）；无阻断。
- `AC-27-NOWB-01`/`AC-27-LIVE-01` 是否关闭由审查者/人类裁决；**AC-27 整体仍 有引用**；不足 AC-VERIFIED/Release。
