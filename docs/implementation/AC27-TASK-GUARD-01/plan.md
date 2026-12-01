# AC27-TASK-GUARD-01 plan（R3；FAILED_PERMANENT refund task 不重开）

| 项 | 值 |
|---|---|
| change_id | `AC27-TASK-GUARD-01` |
| 级别 / 风险层 | 实现变更 / **R3**（状态机/资金恢复） |
| base | `d220da6`（AC-41 状态同步后） |
| 目标 | 关闭 `AC-27-LIVE-01` 的 known limitation：explicit `Refund` RPC（及 SYSTEM 缺货路径）不得经 `ensureRefundTaskTx` 重开 `FAILED_PERMANENT` task；终态要求新 `refund_id`/新售后 |
| 依据 | ADR-0007 §8 Task 状态机 / SPEC-0001 §16.2 AC-27-NOWB-01（`FAILED_PERMANENT` 终态）；`AC-27-LIVE-01` KL（human 2026-11-29 接受，owner lead/expiry 2026-12-31）；人类 2026-12-01 选择先补此项 |

## 变更

`ensureRefundTaskTx`：
- 无 task → `INSERT` PENDING（不变）。
- 已有 task → 不再 `attempts=0/status=PENDING` 重置；`SELECT ... FOR UPDATE` 后若 status=`FAILED_PERMANENT`，返回 `Conflict("REFUND_TASK_TERMINAL: ... new refund_id is required")`。
- 其他状态（PENDING/PROCESSING/DONE）保持 no-op。
- 调用方 `Refund` RPC 的两个分支与 `shortage_consumer` 都因错误回滚，不重开、不重复副作用。

## 模型

| # | 对象 | 所有者 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| T1 | `after_sale_refund_tasks` | AfterSales | `Refund` RPC / shortage consumer / ensure | `FAILED_PERMANENT` 不可重开；返回稳定 `REFUND_TASK_TERMINAL`；after-sale 状态不变 | ADR-0007 §8 | AC-27 / INV-45/51 |
| T2 | 新退款 | AfterSales | 新建售后（新 `refund_id`） | 新 task 独立创建/执行；旧终态不受影响 | ADR-0007 §5.5 | AC-27 |

## 非目标

- 不改其他 AC-27 缺口（部署式 LIVE、AC-27A 告警、explicit Refund 新 id 的 ops 入口）。
- 不重开/迁移既有 `FAILED_PERMANENT` 行。
- 不改 Payment/Order 状态机。

## 检查

| 检查 | 期望 |
|---|---|
| `TestRefundRPCDoesNotReopenFailedPermanentTask` | 第二次 `Refund` 返回 Conflict/`REFUND_TASK_TERMINAL`；task 仍 FAILED_PERMANENT；after-sale 仍 REFUNDING；Payment 0 新调用；新售后/新 `refund_id` 可创建 |
| `TestOpsReplayAfterSaleScannerSkipsFailedTask` | 既有 scanner 不重开（不回归） |
| `TestZeroRefundTaskExhaustionFailsPermanent` | 既有终态不回归 |
| `go test -p 1 ./internal/services/aftersales` | PASS |
| `make lint` / `go vet ./...` / `go build ./...` | 0 |

## 停止条件

- 其他合法路径依赖重开（TCC batch 复用同 refund_id 属 Order/`refund_batches`，不经本 helper）→ 停/区分。
- 新 refund_id 无法创建 → 停，回 Spec/ADR。

## 已知限制（owner/expiry）

- 部署式多服务 LIVE、AC-27A 告警/入口仍缺；AC-27 整体仍 `有引用`。owner `lead`/2026-12-31。
