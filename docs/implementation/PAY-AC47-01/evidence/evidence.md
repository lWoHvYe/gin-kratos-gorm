# evidence — PAY-AC47-01（R3 code-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC47-01` |
| 级别 | 实现变更（Order 结算准入 + Payment worker） |
| 风险层 | R3 code-only |
| 依据 | SPEC-0002 AC-47/INV-34；ADR-0007 §2.3/§2.4、§3.2、D-11 |
| base | `49c2e65` |
| head | `94311e2`（round 3；round 1 `98534fb`，round 2 `eb70148`） |
| 决策 | 人类 2026-11-29：D-11 计时器 = Payment worker（A）；明确/技术失败按 gRPC 状态分类 |
| 结论 | 实现完成，**待独立 R3 审查**；AC-47 §15 仍 `未验证` |

## 变更

| 文件 | 变更 |
|---|---|
| `order/service.go` | `definiteInventoryFailure`（NotFound/InvalidArgument/FailedPrecondition/Aborted/AlreadyExists/ResourceExhausted）；`abortForInventory` 取消订单（`INVENTORY_NOT_READY` 日志）并返回 message 含 `INVENTORY_NOT_READY`；`checkOrderReady` 返回 definite 标志 |
| `order/tcc.go` | `TccConfirmMarkPaid` 的 definite 库存失败同样 abort |
| `payment/settlement.go` | 结算任务带 `created_at`；超过 D-11（`INVENTORY_NOT_READY_WAIT`，默认 2h）→ `Order.CancelOrder(admin, INVENTORY_NOT_READY)` → cancel 退款 → 任务 DONE + 告警日志 |
| `payment/ports.go` | `orderPort` 增加 `CancelOrder` |

## AC-47 检查

| 分支 | 断言 | 结果 |
|---|---|---|
| 明确失败 | `MarkPaid` 错误含 `INVENTORY_NOT_READY`；订单 `CANCELLED`（reason 同码）；无 `order.paid`；补偿调用 1 次 | PASS（`TestAC47DefiniteInventoryFailureCancelsOrder`） |
| 技术失败 | 返回可重试错误；订单仍 `PENDING_PAYMENT`；无退款 | PASS（`TestAC47TransientInventoryFailureStaysPending`、既有 `TestAC47MarkPaidConfirmFailureCompensates`） |
| D-11 超时 | 3h 旧任务 → 取消订单 → `pay:<no>:cancel` 退款 → 任务 `DONE` | PASS（`TestAC47D11EscalationCancelsAndRefunds`） |
| D-11 前 | 任务未超时 → 保持重试、不退款、订单不取消 | PASS（`TestAC47BeforeD11RetriesWithoutRefund`） |
| 确认成功 | 正常 PAID 非回归（order 全包） | PASS |

## Round 2（B1–B3 修复）

| Blocker | 修复 | 测试 |
|---|---|---|
| B1 HELD 分支任何 Confirm 错误都判 definite | `checkOrderReady` 的 HELD 分支改用 `definiteInventoryFailure(cerr)`；技术失败返回 `Unavailable`（message 含 `INVENTORY_NOT_READY`，可重试） | `TestAC47HeldConfirmTransientStaysPending` |
| B2 D-11 扩到非 Inventory 失败 | `runSettlementOnce` 的 D-11 分支增加 `isInventoryFailure(err)`（仅 message 含 `INVENTORY_NOT_READY` 才升级）；Order/TCC 故障继续重试 | `TestAC47D11NonInventoryFailureDoesNotCancel` |
| B3 CancelOrder 无 deadline | D-11 的 `CancelOrder` 用 `context.WithTimeout(ctx, orderCallTimeout)` | 代码审查（调用点） |

## Round 3（人类授权的针对性重置）

| Blocker | 修复 | 测试 |
|---|---|---|
| B2 初始 Confirm 技术失败缺稳定标记、判据依赖 message | 新增 `internal/platform/inventoryfail`（`Marker`/`Mark`/`Is`），Order 所有库存失败消息统一加标记；Payment 用 `inventoryfail.Is` | Order 瞬态测试断言标记；Payment D-11 用同一标记 |
| B3 worker 的 `GetOrder` 无 deadline | `handleSettlementFailure`、`markPaidDirect`/`markPaidTCC` 错误路径的 `GetOrder` 均用 `context.WithTimeout(ctx, orderCallTimeout)` | `TestAC47D11GetOrderHasDeadline`（hung Order ≤ 3s+2s） |

## 已知限制（owner/expiry）

- D-11 默认 2h，env `INVENTORY_NOT_READY_WAIT` 可配；告警目前只有 `logger.Error`，未接 metrics/告警通道（AC-61 范围）。owner `lead`；expiry 2026-12-31。
- "告知用户库存不足已退款"由错误 message 承载（`ERRCODE-CLOSE-01`），未改 BFF 文案。owner `lead`；expiry 2026-12-31。
- 取消与并发发货/取消的竞态未单独覆盖（Order `CancelOrder` 既有 CAS/状态机保证）。owner `lead`；expiry 2026-12-31。
- TCC 启用下 Payment→DTM→Order 的 D-11 端到端未覆盖（单测走 direct + fake CancelOrder）。owner `lead`；expiry 2026-12-31。
