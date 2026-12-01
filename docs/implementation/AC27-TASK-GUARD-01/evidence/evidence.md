# AC27-TASK-GUARD-01 evidence

| 项 | 值 |
|---|---|
| change_id | `AC27-TASK-GUARD-01` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R3** / 代码 |
| base | `d220da6` |
| code HEAD | `3885969` |
| 依据 | ADR-0007 §8 Task 终态；`AC-27-LIVE-01` KL（human 2026-11-29 接受）；人类 2026-12-01 选择先补 |
| 裁决 | pending（独立 R3） |

## 1. 变更

`ensureRefundTaskTx` 不再重置 `FAILED_PERMANENT` task：INSERT 缺失行后在事务内 `SELECT ... FOR UPDATE`；若 status=`FAILED_PERMANENT` 返回 `Conflict("REFUND_TASK_TERMINAL: ... new refund_id is required")`。`Refund` RPC 两个分支与 `shortage_consumer` 均回滚，不重开、不重复 Payment/outbox；新售后（新 `refund_id`）可正常创建自己的 task。

## 2. 模型

| # | 对象 | 所有者 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| T1 | `after_sale_refund_tasks` | AfterSales | explicit `Refund` / shortage / ensure | FAILED_PERMANENT 不可重开；稳定 `REFUND_TASK_TERMINAL`；after-sale 状态不变；Payment 0 新调用 | ADR-0007 §8 | AC-27 / INV-45/51 |
| T2 | 新退款 | AfterSales | 新售后（新 `refund_id`） | 独立 task 创建/执行；旧终态不受影响 | ADR-0007 §5.5 | AC-27 |

## 3. 测试范围（【测试范围】，绑定 `3885969`）

| 命令 | 结果 | 日志 |
|---|---|---|
| `TestRefundRPCDoesNotReopenFailedPermanentTask` | PASS：第二次 Refund → Conflict/`REFUND_TASK_TERMINAL`；task 仍 FAILED_PERMANENT；after-sale 仍 REFUNDING；Payment 调用不变；新 `refund_id` 成功 | `checks.txt` |
| `TestOpsReplayAfterSaleScannerSkipsFailedTask` | PASS（scanner 不重开，不回归） | `checks.txt` |
| `TestZeroRefundTaskExhaustionFailsPermanent` | PASS（终态不回归） | `checks.txt` |
| `go test -p 1 ./internal/services/aftersales` | **PASS（作者 24.670s；reviewer 25.164s）** | `checks.txt` |
| 聚焦 `-race` | PASS | `checks.txt` |
| `make lint` / `go vet ./...` / `go build ./...` | 0 / 0 / 0 | `checks.txt` |

## 4. 未覆盖范围

- 部署式多服务 LIVE、AC-27A 告警/入口、ops 对 `REFUND_TASK_TERMINAL` 的人工新单入口（文本/工单）未覆盖；AC-27 整体仍 `有引用`。
- 其他 AC-27 分支（replay-conflict→NOWB、admission/payment 成功后崩溃窗口）不变。
- 未跑全量 `make test-integration`（Redis/环境限制）。

## 5. 取舍

- 用稳定错误串 `REFUND_TASK_TERMINAL`（Conflict，message-carried）而不是新增错误码：符合 ERRCODE-CLOSE-01，ops 可检索。
- 不迁移/不删除既有 FAILED_PERMANENT 行；新退款必须新 `refund_id`（ADR §4.1）。
- 不改 TCC `refund_batches` 的“同 batch/refund_id 重试”语义（不经本 helper）。

## 6. 独立 oracle

- `after_sale_refund_tasks.status` 仍 `FAILED_PERMANENT`；`after_sales.status` 仍 `REFUNDING`；`payment.refundCalls` 不变（DB/port 事实）。
- 新售后 task 独立存在且非 FAILED_PERMANENT。
- 聚焦/全包测试与 lint/vet/build 退出码。

## 7. 已知限制（owner/expiry）

- 部署式 LIVE、AC-27A 告警、人工入口仍缺；AC-27 整体仍 `有引用`。owner `lead`/2026-12-31。
