# PAY-AC47-01 plan（草稿；R3；PAID 前预留确认与归因）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC47-01` |
| 级别 | 实现变更（Order 结算准入 + Payment worker 退款） |
| 风险层 | R3 |
| base | `49c2e65` |
| 依据 | SPEC-0002 AC-47/INV-34；ADR-0007 §2.3/§2.4、§3.2、D-11（2h 可配） |
| 状态 | 决策已确认（2026-11-29）：D-11 = Payment worker；错误按 gRPC 状态分类 |

## 目标（AC-47 三条）

1. 结算 `PENDING_PAYMENT → PAID` 前，所有行预留 `CONFIRMED` + 分配快照冻结（AC-48/AC-47 既有部分）。
2. Inventory **明确不可补足** → 不 `PAID`、全额退款、订单 `CANCELLED`、返回 `INVENTORY_NOT_READY`、告知用户。
3. Inventory 技术失败/超时 → 持续重试；**超过 D-11（2h，可配）仍无终态** → 按明确失败处理（不 `PAID`、退款、`CANCELLED`、告警）。

## 现状与缺口

- Order `MarkPaid`：`inventory.Confirm` 任何错误都包成 `Unavailable`（重试），不区分"明确失败"；`checkOrderReady` 失败同样。
- Inventory 的明确失败错误：`CodeNotFound`（reservation missing）、`CodeConflict`（reservation released）、`Invalid`（quantity mismatch）；技术失败：`Unavailable`/`DeadlineExceeded`。
- Payment worker：`handleSettlementFailure` 只处理 mismatch/dup/`CANCELLED`；技术失败会重试到 `FAILED_PERMANENT`，**没有 D-11 的 2h 升级**。
- 没有 `INVENTORY_NOT_READY` 错误字符串（仅文档）。

## 设计（已确认）

### 决策 1：D-11 2h 计时器的所有者

| 选项 | 做法 | 代价 |
|---|---|---|
| **A. Payment worker 拥有**（推荐） | 结算任务 `created_at` 即捕获时间；每次重试前若 `now-created_at >= D-11` → 调 Order 的内部取消（`CancelOrderInner` 或专用 `AbortForInventory`）→ 订单 `CANCELLED` → 既有 cancel 退款路径 | 需 Order 暴露一个"库存不可用取消"内部入口（或复用 `CancelOrderInner` 的 reason） |
| B. Order 侧 sweeper | Order 扫描"已捕获但 PENDING_PAYMENT 超 2h"的单；但没有"已捕获"标记（PAID 未写），需要新状态/字段 | 需要迁移/状态，契约变更，升级 R3 契约 |

### 决策 2："明确不可补足"的错误分类

- 建议：Inventory gRPC `NotFound` / `Conflict`(released) / `InvalidArgument`(quantity mismatch) = **明确失败**；`Unavailable` / `DeadlineExceeded` / `Internal` = **技术失败**（重试）。
- 明确失败时：Order 先补偿已确认的行（既有 TccCancelConfirm），把订单置 `CANCELLED`（状态日志 reason `INVENTORY_NOT_READY`），返回 `INVENTORY_NOT_READY`（message 承载，`ERRCODE-CLOSE-01`）；Payment 看到 `CANCELLED` → 支付级退款 `pay:<no>:cancel` → 任务 DONE。
- 风险：`CancelOrderInner` 的语义（是否要求支付事实/是否发事件）需核；若它只处理"已支付取消"，则需新增专用内部入口 → 触及 proto（契约），升级。

## AC→检查（草案）

| 检查 | 期望 |
|---|---|
| 明确失败 | 不 PAID；订单 `CANCELLED`（reason INVENTORY_NOT_READY）；退款 `pay:<no>:cancel`；任务 DONE；错误含 `INVENTORY_NOT_READY` |
| 技术失败 | 不 PAID；任务保持 `PENDING`/退避重试；不退款 |
| D-11 超时 | 2h 后按明确失败处理（退款 + CANCELLED + 告警） |
| 确认成功 | 仍正常 PAID（非回归） |

## stop_conditions

- **决策 1/2 未经人类确认 → 停，不实现**（资金路径不猜）。
- 需要新增 proto/迁移/状态 → 升级 R3 契约，回 Spec/ADR。
- `CancelOrderInner` 不能承载"库存不可用取消" → 停，回人类。

## 允许/禁止路径（确认后）

- 允许：`internal/services/order/{service.go,tcc.go}`、`internal/services/payment/{settlement.go,tcc.go}`、`internal/services/inventory/`（仅错误码 message）、对应 `_test.go`、`docs/**`。
- 禁止：`migrations/**`、`api/**`（除非升级契约）、Spec/ADR 正文。
