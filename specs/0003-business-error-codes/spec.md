```yaml
id: SPEC-0003
title: 业务错误码（传输码不变，新增闭集 reason）
status: draft              # draft | in-review | approved | superseded
version: 0.1
updated_at: 2026-11-29
owner: Product Owner
change_id: ERRCODE-01
parent_change_id: SPEC0002-CUT-01
approved_by: null
approved_at: null
domain: platform
supersedes: []
superseded_by: null
adr: [0012]
```

# SPEC-0003 — 业务错误码（draft v0.1，待契约审查与人类批准）

| 项 | 值 |
|---|---|
| 版本 | v0.1-draft（未批准；不得据本文件实现或声称 AC-VERIFIED） |
| change_id | `ERRCODE-01`；父决定 `SPEC0002-CUT-01`（SPEC-0002 v1.13 冻结，新范围进新 spec） |
| 依据 | SPEC-0002 v1.13 AC-39…68 的"返回 `CODE`"子句；SPEC-0001 v1.7 同；[ADR-0012](../../docs/adr/0012-business-error-codes.md)；`internal/platform/apperr/apperr.go`；`docs/adr/0012` 的映射表 |
| 范围 | 只定义**错误呈现契约**：AC 点名的业务码如何出现在 gRPC/BFF 响应里；不改任何业务判定、状态机、拒绝条件 |
| 非范围 | 不重写 SPEC-0001/0002 正文；不新增业务拒绝；不保证一次覆盖全仓所有错误点（分批迁移，见 §10） |

## 1. 目标与非目标

**目标**

1. SPEC-0001/0002 的 AC 点名的业务码（下称"reason"）成为**机器可读、闭集、双端一致**的字段。
2. 传输层 gRPC code 的语义**不变**；老客户端只读 transport code/message 的行为不变。
3. 一次定义、逐服务迁移；迁移不改变业务行为。

**非目标**

- 不改变任何"何时拒绝/何时成功"的判定（纯呈现层）。
- 不把 reason 当作业务状态字段（状态仍在 SPEC-0002 §2 的所有者表里）。
- 不重编号/不改写既有 AC；SPEC-0003 只提供它们的错误码承载方式。

## 2. 业务规则与验收标准（EARS）

**AC-01 双端携带**
- WHEN 任一服务返回业务错误，THE SYSTEM SHALL 在 gRPC 状态 details 的 `google.rpc.ErrorInfo.reason` 与 BFF JSON 的 `code` 字段中携带同一个 reason 字符串。
- THE reason SHALL 取自 §3 闭集；不在闭集内的值 SHALL NOT 出现在 `reason`/`code` 中。

**AC-02 传输码不变**
- THE gRPC status code SHALL 保持 §3 映射表的值；reason 子句的引入 SHALL NOT 改变现有客户端的 code 分支。

**AC-03 双端一致**
- WHEN 同一错误经由 gRPC 与 BFF 暴露，THE `reason`（gRPC）与 `code`（BFF）SHALL 相等，且来自同一错误源（不得在 BFF 重新推导）。

**AC-04 未知兜底**
- IF 调用点未提供 reason 或提供闭集外值，THEN THE SYSTEM SHALL 返回 reason `INTERNAL`，且 SHALL NOT 暴露闭集外字符串或内部细节（stack/SQL/路径）。

**AC-05 无行为变更**
- THE 引入 SHALL NOT 改变任一 AC 的成功/失败判定、状态迁移、重试策略或幂等语义；迁移前后同一输入的 transport code 与 message 语义 SHALL 等价。

**AC-06 可观测**
- WHEN 业务错误返回，THE SYSTEM SHALL 允许按 reason 计数（至少日志字段 `reason`；metrics 可后续）；不得把 reason 编码进 message 作为唯一载体。

## 3. 闭集与映射（19 + 兜底）

| reason | gRPC code | 来源（AC 点名） |
|---|---|---|
| `REFUND_ADMISSION_CONFLICT` | FAILED_PRECONDITION | SPEC-0002 AC-50/67 等 |
| `POST_SHIP_ALLOWED` | FAILED_PRECONDITION | SPEC-0002 AC-27/50 |
| `PARTIAL_REFUND_REQUIRES_FULL_GROUP` | FAILED_PRECONDITION | SPEC-0002 AC-64 |
| `PRE_SHIP_REVOKED` | FAILED_PRECONDITION | SPEC-0002 AC-50 |
| `FULFILLMENT_NOT_ALLOWED` | FAILED_PRECONDITION | SPEC-0002 AC-50/65 |
| `SHORTAGE_CASE_CLOSED` | FAILED_PRECONDITION | SPEC-0002 AC-56 |
| `EVENT_OUT_OF_ORDER` | FAILED_PRECONDITION | SPEC-0002 AC-59 |
| `TCC_BATCH_REQUIRES_MANUAL_HANDLING` | FAILED_PRECONDITION | SPEC-0002 AC-51 |
| `SHIPMENT_CANCELLED` | FAILED_PRECONDITION | SPEC-0002 AC-50 |
| `REFUND_RELEASE_NOT_AUTHORIZED` | PERMISSION_DENIED | SPEC-0002 AC-62 |
| `PAYMENT_AMOUNT_MISMATCH` | FAILED_PRECONDITION | SPEC-0002 AC-39 |
| `SHIPMENT_NOT_SHIPPED` | FAILED_PRECONDITION | SPEC-0002 AC-57 |
| `REFUND_COMMITMENT_CONFLICT` | ABORTED | SPEC-0002 AC-62 |
| `RECEIPT_DISPUTE_OPEN` | FAILED_PRECONDITION | SPEC-0002 AC-57 |
| `ORDER_STATE_CONFLICT` | FAILED_PRECONDITION | SPEC-0002 AC-45/46 |
| `ORDER_CANCELLED` | FAILED_PRECONDITION | SPEC-0002 AC-46 |
| `ORDER_ALREADY_PAID` | FAILED_PRECONDITION | SPEC-0002 AC-46 |
| `INVENTORY_NOT_READY` | FAILED_PRECONDITION | SPEC-0002 AC-47 |
| `DUPLICATE_PAYMENT` | ALREADY_EXISTS | SPEC-0002 AC-41/45 |
| `INTERNAL` | INTERNAL | 兜底（AC-04） |

## 4. 状态所有权

| 事实 | 唯一所有者 | 说明 |
|---|---|---|
| transport code + message | `internal/platform/apperr` | 既有；不变 |
| reason | `internal/platform/apperr`（闭集常量） | 新增；调用点只引用常量，不拼字符串 |
| BFF JSON `code` | 各 BFF 的统一错误编码器 | 从 `apperr` 读取，不重新推导 |
| AC 状态 | Review（各 Spec §15） | 本 Spec 不拥有 SPEC-0001/0002 的 AC 状态 |

## 5. 契约与异常恢复

- **兼容**：`code`/`reason` 是新增字段；既有客户端忽略未知字段即兼容。不得改变既有 transport code。
- **崩溃窗口**：错误编码是请求路径内的纯函数，无持久状态；无 outbox/迁移。
- **重复/乱序**：同一错误重复返回时 reason 稳定（同源），不得随重试变化。
- **缺失**：见 AC-04 兜底。
- **ADR**：wire 表示由 [ADR-0012](../../docs/adr/0012-business-error-codes.md) 决定。

## 6. 可达性（当前代码）

| 点 | 现状 |
|---|---|
| `internal/platform/apperr/apperr.go:13-24` | 只有 generic `Code`；无 reason 字段 |
| `internal/platform/httpx/httpx.go` | BFF JSON 错误编码；当前输出 code/message |
| `internal/platform/runtime/runtime.go` | gRPC 拦截器/编码点（实现阶段确认） |
| `internal/services/fulfillment/delivery.go:389-393` | 现有 `EVENT_OUT_OF_ORDER` 以 message 前缀承载 → 迁移为 reason |

## 7. 假设与不确定性

- 客户端（BFF/前端/运维脚本）当前按 message 或 generic code 分支；新增 `code` 不破坏它们（AC-02/AC-05）。
- 老 BFF 若已有 `code` 字段（generic）→ 需要确认是否改为 reason 或新增字段；实现阶段以实际 JSON 为准（[NEEDS CLARIFICATION] 见 §8）。

## 8. 未决问题

- `[NEEDS CLARIFICATION]` BFF 错误 JSON 现有字段名：若已有 `code` 承载 generic code，则 reason 放 `code` 还是新增 `reason`？批准前须以实际响应确认（`internal/platform/httpx/httpx.go` + 一次真实 4xx 响应）。

## 9. 业务裁决题

- 无（reason 闭集与映射已在 §3 给出；如有异议按编号改表）。

## 10. 验收状态表（全部未验证）

| AC | 状态 | 检查类型 | 证据路径 | 审查者 |
|---|---|---|---|---|
| AC-01 | 未验证 | 契约检查 | - | - |
| AC-02 | 未验证 | 契约检查 | - | - |
| AC-03 | 未验证 | 契约检查 | - | - |
| AC-04 | 未验证 | 测试 | - | - |
| AC-05 | 未验证 | 回归测试 | - | - |
| AC-06 | 未验证 | 可观测指标 | - | - |

## 11. 延期清单（实现迁移，按服务分批）

| 项 | owner | expiry | reason |
|---|---|---|---|
| 19 个 reason 的调用点迁移（order/payment/fulfillment/aftersales/inventory） | Developer | 2026-12-31 | 实现阶段；本 Spec 只定义契约 |
| SPEC-0001/0002 AC 的"错误码子句"重新解释为 reason | PO | 2026-12-31 | 批准后回写台账注记，不改 AC 正文 |

## 12. 与既有契约的关系

- SPEC-0001 v1.7 / SPEC-0002 v1.13 的 AC 正文**不变**；其"返回 `CODE`"子句由本 Spec 的 reason 承载（批准后在台账注明）。
- 本 Spec 是 `SPEC0002-CUT-01` 的"新范围进新 spec"第一个实例。
- 未批准前不得实现；不得以本文件声称任何 AC-VERIFIED。
