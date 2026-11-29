# ADR-0012: 业务错误码的 wire 表示（transport code 不变 + 闭集 reason）

| 项 | 值 |
|---|---|
| Status | **Proposed**（2026-11-29；待独立契约审查 + 人类批准） |
| Change ID | `ERRCODE-01` |
| Tier | L2：跨服务错误协议、BFF 契约 |
| 关联 Spec | [SPEC-0003](../specs/0003-business-error-codes/spec.md) v0.1-draft |
| 关联 | SPEC-0002 v1.13 AC-39…68；SPEC-0001 v1.7；`internal/platform/apperr/apperr.go`；`internal/platform/httpx/httpx.go` |
| 取代 | 无 |

## 背景

SPEC-0001/0002 有 19 个 AC 点名的业务错误码（`REFUND_ADMISSION_CONFLICT`、`SHIPMENT_NOT_SHIPPED`、`RECEIPT_DISPUTE_OPEN`、`PAYMENT_AMOUNT_MISMATCH`、`DUPLICATE_PAYMENT`、`INVENTORY_NOT_READY` 等），但全仓实现只用 generic gRPC code + message，没有这些字面量。结果是：AC 的"返回 `CODE`"子句永远无法判定，T5 审计在 F/T 之间反复；运维/前端也只能解析 message。

## 决策

1. **transport 不变**：gRPC `code` 继续承载语义类别（`FAILED_PRECONDITION`/`PERMISSION_DENIED`/`ABORTED`/`ALREADY_EXISTS`/`INTERNAL`），既有客户端分支不受影响。
2. **reason 闭集**：19 个 AC 点名码 + `INTERNAL` 兜底，作为常量定义在 `internal/platform/apperr`；调用点只引用常量。
3. **双端字段**：gRPC 在状态 details 放 `google.rpc.ErrorInfo.reason`；BFF 在错误 JSON 放 `code`（若 `code` 已被 generic code 占用，则新增 `reason` 字段——见 SPEC-0003 §8，批准前确认）。
4. **同源**：BFF 从 `apperr` 读取 reason，不重新推导（AC-03）。
5. **兜底**：未提供或闭集外 → `INTERNAL`，不暴露内部字符串（AC-04）。
6. **无行为变更**：迁移只改呈现，不改任何判定（AC-05）。
7. **迁移分批**：先 order/payment/fulfillment（资金/履约主链），再 aftersales/inventory；每批一个 change。

## 备选与否决

- **把业务码直接当 gRPC code**：否决。gRPC code 是传输语义，改成业务码会破坏所有现有客户端与重试/告警分类。
- **只放 message**：否决。不可机器判定，正是当前问题的来源。
- **各服务自定义 code**：否决。会漂移，BFF/运维无法统一。
- **一次性全仓迁移**：否决。范围过大，违反分批/单 change 原则。

## 后果

- 新增 `apperr` reason 字段与常量；gRPC/BFF 编码器各改一处；19 个调用点分批迁移。
- `code`/`reason` 为新增字段，老客户端兼容；transport code 不变。
- AC 的"错误码子句"可由 reason 判定；SPEC-0001/0002 正文不改，由台账注记解释。
- 未迁移的调用点仍走 generic code + message（reason 兜底 `INTERNAL`）；迁移进度按 §延期清单跟踪。

## 假设与不确定性

- 假设 BFF 错误 JSON 结构可加字段而不破坏前端；若 `code` 已被占用，需改用 `reason`（SPEC-0003 §8 `[NEEDS CLARIFICATION]`）。
- 假设 gRPC 客户端忽略未知 status details（标准行为）。
- 不确定项：各服务是否都有统一 gRPC 错误拦截器；实现阶段确认，缺失的补一个共享 encoder。

## 核对（每条决策 → 检查）

| 决策 | 核对 |
|---|---|
| 1 transport 不变 | SPEC-0003 AC-02；回归：既有 code 分支测试 |
| 2 闭集 + 常量 | AC-01/AC-04；`apperr` 单测：闭集外值 → INTERNAL |
| 3 双端字段 | AC-01/AC-03；gRPC details + BFF JSON 各一个契约测试 |
| 4 同源 | AC-03；BFF 编码器只读 `apperr` |
| 5 兜底 | AC-04；负例：无 reason / 非法 reason |
| 6 无行为变更 | AC-05；迁移前后同输入的 code/message 等价测试 |
| 7 分批 | 延期清单；每批独立 change |

## 崩溃窗口与恢复所有者

| 窗口 | 行为 | 恢复所有者 |
|---|---|---|
| 本地提交后、响应前 | 错误呈现无持久状态；客户端收到 5xx/重试 | 调用方（既有幂等） |
| RPC 成功后 | 与 reason 无关 | 既有 |
| 重复/乱序 | reason 同源稳定，不随重试变化（AC-03） | apperr 常量 |
| 取消/确认竞态 | 不改变竞态判定（AC-05） | 既有状态机 |
| 外部重放缺失 | 不适用（纯呈现） | 无 |

## 回滚

- 编码器改动可按服务回滚；reason 字段是新增，回滚后客户端回到 message/generic code，不影响业务。无迁移、无数据回滚。
