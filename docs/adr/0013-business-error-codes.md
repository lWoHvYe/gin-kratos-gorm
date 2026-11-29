# ADR-0013: 业务错误码的 wire 承载（`reason` 新增字段，`code` 与 `ErrorInfo.Reason` 不变）

| 项 | 值 |
|---|---|
| Status | **Rejected / Withdrawn**（2026-11-29 人类决定 `ERRCODE-CLOSE-01`：放弃 wire 变更；保留为设计记录） |
| Change ID | `ERRCODE-01` |
| Tier | L2：跨服务错误协议、BFF 契约 |
| 关联 Spec | [SPEC-0003](../specs/0003-business-error-codes/spec.md) v0.2-draft |
| 关联 | SPEC-0002 v1.13 **§5.6**（22 个错误码唯一语义）、§5.1；`internal/platform/{apperr,grpcx,httpx,bff}`；`internal/services/gateway/checkout_handlers.go` |
| 取代 | 无（撤销前稿 ADR-0012-business-error-codes 的错误设计：transport 改映射 + 复用 `code`/`ErrorInfo.Reason`） |

## 背景（round 1 审查确认的事实）

1. **`code` 已被占用**：`httpx.Error` 输出 `code = string(ae.Code)`（`httpx.go:72,87`），前端把它读成 `ApiError.code`（`client.ts:135`）；`bff.RemoteError` 按 gRPC code 重建 apperr（`bff.go:30-67`）。
2. **`ErrorInfo` 现状**：只在 `len(ae.Details)>0` 时写入，且 `Reason = string(ae.Code)`（generic code），不是业务码（`apperr.go:134-143`）。
3. **BFF 无上游 apperr**：`remoteDetails` 只复制 `ErrorInfo.Metadata`，忽略 `Reason`（`bff.go:69-88`）；BFF 侧"同源"当前不成立。
4. **既有 `details.reason`**：`delivery.go:402`（`open_dispute`）、`tcc_payment.go:790`、`aftersales/workers.go:388`、SPEC-0002 `:483,605`。
5. **既有字面量**：`REFUND_ADMISSION_CONFLICT`/`EVENT_OUT_OF_ORDER`/`REFUND_RELEASE_NOT_AUTHORIZED`/`REFUND_COMMITMENT_CONFLICT` 以 message 前缀存在；`TCC_BATCH_REQUIRES_MANUAL_HANDLING` 以 `details.tcc_error` 存在；其余 12 个 0 次。
6. **§5.6 是 22 个码**，不是 19；`POST_SHIP_ALLOWED`/`PRE_SHIP_REVOKED` 是 AC-27A 谓词值，不是错误码。

## 决策

1. **`code` 不变**：gRPC code / BFF `code` 保持现状；reason 不复用 `code`。
2. **`ErrorInfo.Reason` 不变**：保持 generic code（避免破坏仓库外读取者）；业务码放 **`ErrorInfo.Metadata["reason"]`**，且**独立于 `Details`** 写入（Details 为空也要写）。
3. **BFF 传播**：`bff.RemoteError`/`remoteDetails` 读取 `Metadata["reason"]`，写入本地 `apperr.Reason`；`httpx.Error` 输出顶层 `reason`。BFF 不按 `code` 推导。
4. **闭集 22 + `INTERNAL`**：常量在 `apperr`；未知/缺失 → `INTERNAL`，不泄漏内部串。
5. **命名空间**：顶层 `reason`（闭集业务码）与 `details.reason`（自由文本子原因）不同；不互相映射（AC-06）。
6. **无行为变更**：迁移只新增 reason；`EVENT_OUT_OF_ORDER` 保留 message 前缀（既有 3 处测试断言 `err.Error()` 含该串）。
7. **覆盖面**：含手写出口 `checkout_handlers.go:152-157`，否则 AC-01 在 checkout 路径不成立。
8. **分批**：order → payment → fulfillment → gateway/BFF → 其余（见 SPEC-0003 §11），每批一个 change。

## 备选与否决

- **复用 `ErrorInfo.Reason` 承载业务码**：否决。该字段当前是 generic code，可能被仓库外读取；改语义违反"无行为变更"。
- **把 BFF `code` 改成 reason**：否决。前端 `ApiError.code` 与既有客户端分支会变（B2）。
- **复用 `details.reason`**：否决。已有自由文本子原因（`open_dispute` 等），语义/键冲突（B5）。
- **各服务自定义 reason**：否决。会漂移。
- **一次性全仓迁移**：否决。范围过大，违反分批/单 change。
- **只改 message**：否决。不可机器判定，正是原问题。

## 后果

- `apperr.Error` 增 `Reason` + 常量闭集；`GRPC()` 增 metadata 写入（不影响 `ErrorInfo.Reason`）；`bff` 增传播；`httpx.Error` 增 `reason`；`checkout_handlers.go` 手写体迁移。
- 22 个码中 12 个当前 0 处字面量，迁移是"补调用点 + 加 reason"，不是机械替换；每个迁移点必须保持当前 `code`（AC-05）。
- 前端 `code` 行为不变；`reason` 可后续消费。
- 未迁移点走 `INTERNAL` 兜底，不影响业务。

## 假设与不确定性

- 假设客户端忽略未知 metadata/JSON 字段（标准行为）。
- 假设 `Metadata["reason"]` 不与既有键冲突（既有键：`tcc_error`、`reason`（details，不是 metadata）、`stock_changed` 等；`reason` 在 metadata 中未使用——实现前 grep 确认）。
- 不确定项：仓库外是否读取 `ErrorInfo.Reason`；本 ADR 不改它，故风险为零。

## 核对（每条决策 → 检查）

| 决策 | 核对 |
|---|---|
| 1 `code` 不变 | AC-02；每个迁移点的 code 回归测试 |
| 2 metadata reason + Reason 不变 | AC-01/AC-04；gRPC details 测试：Details 空/非空都写 reason，Reason 仍是 generic |
| 3 BFF 传播 | AC-03；BFF 契约测试：下游 reason → 顶层 reason 相等 |
| 4 闭集兜底 | AC-04；非法/缺失 reason → INTERNAL |
| 5 命名空间 | AC-06；负例：`details.reason=open_dispute` 不得变成顶层 reason |
| 6 无行为变更 | AC-05；EVENT_OUT_OF_ORDER 三处 message 前缀回归 |
| 7 手写出口 | AC-01/AC-03；checkout 路径契约测试 |
| 8 分批 | §11 延期清单；每批独立 change |

## 崩溃窗口与恢复所有者

纯呈现变更，无持久状态；5 个窗口（本地提交后、RPC 成功后、重复/乱序、取消/确认竞态、外部重放缺失）**不适用**；恢复所有者=既有业务路径。

## 回滚

按服务回滚编码器改动即可；`reason` 是新增字段，回滚后客户端回到 `code`/`message`，业务不受影响。无迁移、无数据回滚。
