# evidence — AC-27-LIVE-01

| 项 | 值 |
|---|---|
| change_id | `AC-27-LIVE-01` |
| 级别 | 实现变更（test-only，无生产代码） |
| 授权 Spec | `specs/0001-fulfillment-quantity-split/spec.md` v1.7 AC-27A IF、§16.2 `AC-27-LIVE-01`；SPEC-0002 v1.13 AC-61/69/71 |
| base | `c163204` |
| head | `db2fac8`（B-1/B-2 fix）；初版 `117e110`；本证据为 N-1…N-5 的 docs 收口 |
| 阶段 | 代码（test-only） |
| 结论 | **待 R3 审查**；`AC-27-LIVE-01` 的 DLQ/租约丢失证据；不声称 AC-VERIFIED/Release；AC-27 整体仍“有引用” |

## 1. diff 范围（`c163204..db2fac8`）

| 文件 | 变更 |
|---|---|
| `internal/services/aftersales/ac27_live_lease_test.go` | 新增 3 个 lease 用例；`TestOpsReplayAfterSaleScannerSkipsFailedTask`；同 `refund_id` 断言 |
| `.../evidence/AC-27-LIVE-01/plan.md`、`tasks.md` | 本 change 的 plan/tasks |
| `.../evidence/AC-27-LIVE-01/evidence.md` | 本证据（docs 提交） |

**无生产代码/schema/迁移改动。**

## 2. 执行（live MySQL/NATS；非 disposable drill）

| 命令 | 结果 |
|---|---|
| `TEST_MYSQL_DSN=…/mall_integration_test TEST_NATS_URL=… go test ./internal/services/order -run 'TestOpsReplay' -count=1 -v` | **PASS 5.603s**（4/4：DLQ 消费、TCC re-arm PRE/POST、NOWB 终态①） |
| `TEST_MYSQL_DSN=…/mall_integration_aftersales go test ./internal/services/aftersales -run 'TestOpsReplayAfterSale' -count=1 -v` | **PASS 2.313s**（3/3：过期租约恢复、active lease 不抢、scanner 不选 FAILED） |
| `… go test -race ./internal/services/aftersales -run 'TestOpsReplayAfterSale' -count=1` | **PASS 3.410s** |
| `… go test -race -p 1 ./internal/services/order -count=1` @`4206c27` | **PASS 307.400s**（代码与 `c163204` 相同；`c163204` 仅 docs/ledger） |
| `PAY-OPS-MANUAL-02` drill D1–D11 @`4206c27` | **PASS 79/0**（终态②/AC-62 carrier-first，交叉引用，非本 change） |

3 个 lease 用例：
- **`TestOpsReplayAfterSaleLeaseRecovery`**：transient failure → task PENDING；模拟 `PROCESSING` + 过期 lease；真实 `runRefundBatch`/`claimRefundTask` re-claim；`DONE`/`REFUNDED`、attempts 2、Payment 1、admission 2、`last_error` 清空。
- **`TestOpsReplayAfterSaleActiveLeaseNotStolen`**：`PROCESSING` + future lease 不被抢；0 Payment、admission 仍 1。
- **`TestOpsReplayAfterSaleScannerSkipsFailedTask`**：worker/scanner 不选 `FAILED_PERMANENT`；0 Payment。explicit `Refund` RPC 可重开同一 task（ADR §4.1 无代码 guard），不在本证据，人类 2026-11-29 接受为 known limitation（owner lead，expiry 2026-12-31）。

独立 oracle：真实 `runRefundBatch`/`claimRefundTask` + DB 事实（`after_sale_refund_tasks`/`after_sales`）+ fake Order/Payment 的调用计数；不依赖作者自述。

## 3. AC 映射（待裁决）

| 条款 | 检查 | 本证据可背书 |
|---|---|---|
| `AC-27-LIVE-01` 租约丢失 → 收敛 | 3 个 lease 用例 | 证据（待审查） |
| `AC-27-LIVE-01` DLQ → replay 收敛 | 4 个 `TestOpsReplay*` | 重跑（待审查） |
| `AC-27-NOWB-01` 终态②/AC-62 | `PAY-OPS-MANUAL-02` drill | 交叉引用（另 change） |
| AC-27 整体 | 仍 **有引用** | 不 AC-VERIFIED |
| AC-27A / `AC-27-NOWB-01` 终态① | 既有 `AC-27A-STATE-01`/`AC-27-OPS-CONV-01` | 不改变其状态 |

## 4. 未覆盖/已知限制

- **test-only + in-process true worker/consumer + live MySQL/NATS**；不是部署的多服务 LIVE；AfterSales 租约测试的 Order/Payment 是测试 double。owner `lead`；expiry **2026-12-31**；影响：不能声称生产部署验证。
- **显式 `Refund` RPC 可重开 `FAILED_PERMANENT` task**（`ensureRefundTaskTx`；ADR §4.1 已写“无代码 guard；显式新请求可能重开”）；人类 2026-11-29 接受为 known limitation；owner `lead`；expiry **2026-12-31**；影响：AC-27-NOWB-01 的“abandon 后禁止 re-arm”本证据只覆盖 ops re-arm/worker，不覆盖显式新 Refund；受影响不变量 `INV-45`/`INV-51`；收紧需另立代码 change，AC-27 整体仍有引用。
- `AC-27-OPS-CONV-01` 自身 T5 审查仍待（其 `tasks.md` `[ ]`）；本 change 重跑其 4 个 replay 用例，但**不代替**其自身审查；若审查者要求先审，停并交人类。
- AC-27 整体仍 **有引用**：`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27A-STATE-01` 未全部关闭前不 AC-VERIFIED；不是 Release。

## 5. 结论

- 本 change 补齐 `AC-27-LIVE-01` 的 **AfterSales durable task 租约丢失** 负例，并重跑 DLQ/re-arm 4 用例；AC-27-LIVE-01 是否可关闭由审查者/人类裁决，作者不自标。
