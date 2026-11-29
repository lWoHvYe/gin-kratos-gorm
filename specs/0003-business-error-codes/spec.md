```yaml
id: SPEC-0003
title: 业务错误码（reason 承载，transport code 不变）
status: withdrawn          # 2026-11-29 人类决定放弃 wire 变更；见 ERRCODE-CLOSE-01
version: 0.3
updated_at: 2026-11-29
owner: Product Owner
change_id: ERRCODE-01
parent_change_id: SPEC0002-CUT-01
approved_by: null
approved_at: null
domain: platform
supersedes: []
superseded_by: null
adr: [0013]
```

# SPEC-0003 — 业务错误码（**withdrawn**，2026-11-29 人类决定放弃 wire 变更）

> **本草案已撤回，不生效。** 2026-11-29 `ERRCODE-CLOSE-01`：放弃新增 `reason` 字段的 wire 变更；SPEC-0001/0002 的“返回 `CODE`”子句按 **message 承载**（PO 裁决），记 known limitation。撤回原因见 `specs/0003-business-error-codes/evidence/errcode-01/review.md`（2/2 FAIL：`Metadata["reason"]` 键冲突、单值 transport 映射与现状不符、BFF 传播分支缺失、AC 列表错误）。本文件仅作历史记录，不得据以实现。

| 项 | 值 |
|---|---|
| 版本 | v0.2-draft（round 1 FAIL 后修订；未批准，不得实现/声称 AC-VERIFIED） |
| change_id | `ERRCODE-01`；父决定 `SPEC0002-CUT-01`（SPEC-0002 v1.13 冻结，新范围进新 spec） |
| 依据 | **SPEC-0002 v1.13 §5.6（22 个错误码，唯一语义）**；SPEC-0002 §5.1/§5.6 映射行；[ADR-0013](../../docs/adr/0013-business-error-codes.md)；`internal/platform/apperr/apperr.go:107-144`；`internal/platform/grpcx/grpcx.go:83-93`；`internal/platform/httpx/httpx.go:67-91`；`internal/platform/bff/bff.go:30-88` |
| 范围 | 只定义**错误呈现契约**：§5.6 的业务码如何以 `reason` 出现在 gRPC 与 BFF 响应；不改任何业务判定/状态机/拒绝条件 |
| 非范围 | 不重写 SPEC-0001/0002 正文；不新增业务拒绝；前端可后续消费 `reason`（本版不要求前端改动） |

## 1. 目标与非目标

**目标**

1. §5.6 的 22 个业务码成为**机器可读、闭集、双端一致**的 `reason` 字段。
2. 传输层 `code`（gRPC code / BFF `code`）**保持现状**；老客户端只读 `code`/`message` 的行为不变。
3. 一次性定义、按服务分批迁移；迁移不改变任何调用点的 `code` 与业务判定。

**非目标**

- 不改变"何时拒绝/何时成功"。
- 不把 `reason` 当业务状态（状态在 SPEC-0002 §2）。
- 不把准入结果值（`POST_SHIP_ALLOWED`/`PRE_SHIP_REVOKED`）当错误码：它们是 AC-27A 谓词值，不是 §5.6 错误码。
- 不改既有 `details.reason`（自由文本子原因，见 §4）。

## 2. 业务规则与验收标准（EARS）

**AC-01 reason 双端携带（闭集）**
- WHEN §5.6 的业务错误发生，THE SYSTEM SHALL 在 gRPC `ErrorInfo.Metadata["reason"]` 与 BFF 错误 JSON 的顶层 `reason` 字段中携带同一个 §5.6 code。
- THE `reason` SHALL 取自 §3 闭集（22 + `INTERNAL`）；闭集外值 SHALL NOT 出现在 `reason`。

**AC-02 transport 不变**
- THE `code`（gRPC 与 BFF JSON）SHALL 保持迁移前的值；`reason` 是新增字段，SHALL NOT 复用或改写 `code`。
- 既有 `ErrorInfo.Reason`（当前 = generic code）SHALL 保持原值，本契约不改写它。

**AC-03 BFF 传播而非重推导**
- WHEN BFF 收到带 `ErrorInfo.Metadata["reason"]` 的下游错误，THE BFF SHALL 把该值放入本地错误的 `reason`，不得按 `code` 重新推断业务码。
- WHEN 下游未带 `reason`，THE BFF SHALL 按 AC-04 兜底。
- THE BFF 顶层 `reason` 与下游 `ErrorInfo.Metadata["reason"]` SHALL 相等。

**AC-04 未知兜底**
- IF 调用点未提供 `reason` 或提供闭集外值，THEN `reason` SHALL 为 `INTERNAL`，且 SHALL NOT 暴露闭集外字符串或内部细节。

**AC-05 无行为变更（可判定）**
- FOR EACH 已迁移调用点，`code`（gRPC/HTTP）与 message 语义 SHALL 与迁移前相同；迁移只允许新增 `reason`。
- `EVENT_OUT_OF_ORDER` 迁移时 SHALL 保留 message 前缀（既有 3 处测试断言 `err.Error()` 含该串），并额外写 `reason`。
- 判据：每个迁移点的回归测试断言迁移前后 `code` 相同（plan 列出调用点与当前 code）。

**AC-06 命名空间隔离**
- 顶层 `reason`（闭集业务码）与既有 `details.reason`（自由文本子原因，如 `open_dispute`）SHALL 是不同命名空间；SHALL NOT 把 `details.reason` 映射/复制到顶层 `reason`，反之亦然。

**AC-07 可观测**
- WHEN 业务错误返回，THE 日志 SHALL 带 `reason` 字段（metrics 可后续）；不得只把 reason 编码进 message。

## 3. reason 闭集（SPEC-0002 §5.6 的 22 个 + 兜底）

> `transport code` 列是**当前/缺省**值：已存在调用点必须保持现状（AC-05）；未实现的新调用点默认 `FAILED_PRECONDITION`（`TRANSIENT_ERROR` 默认 `UNAVAILABLE`）。本表不授权改写任何现有 code。

| # | reason | 返回方（§5.6） | 当前/缺省 transport |
|---|---|---|---|
| 1 | `PAYMENT_AMOUNT_MISMATCH` | Payment | FAILED_PRECONDITION |
| 2 | `DUPLICATE_PAYMENT` | Payment/Order | FAILED_PRECONDITION |
| 3 | `ORDER_CANCELLED` | Order | FAILED_PRECONDITION |
| 4 | `ORDER_ALREADY_PAID` | Order | FAILED_PRECONDITION |
| 5 | `SETTLEMENT_CONFLICT` | Order | FAILED_PRECONDITION |
| 6 | `INVENTORY_NOT_READY` | Order | FAILED_PRECONDITION |
| 7 | `FULFILLMENT_NOT_ALLOWED` | Order | FAILED_PRECONDITION |
| 8 | `SHIPMENT_CANCELLED` | Fulfillment | FAILED_PRECONDITION |
| 9 | `REFUND_ADMISSION_CONFLICT` | Order | FAILED_PRECONDITION |
| 10 | `PARTIAL_REFUND_REQUIRES_FULL_GROUP` | Order | FAILED_PRECONDITION |
| 11 | `SHORTAGE_CASE_CLOSED` | Order | FAILED_PRECONDITION |
| 12 | `SHIPMENT_NOT_SHIPPED` | Fulfillment | FAILED_PRECONDITION |
| 13 | `RECEIPT_DISPUTE_OPEN` | Fulfillment | FAILED_PRECONDITION |
| 14 | `EVENT_OUT_OF_ORDER` | 消费者 | FAILED_PRECONDITION |
| 15 | `TRANSIENT_ERROR` | Payment/Order | UNAVAILABLE |
| 16 | `ORDER_STATE_CONFLICT` | Order | FAILED_PRECONDITION |
| 17 | `REFUND_RELEASE_NOT_AUTHORIZED` | Order | FAILED_PRECONDITION（现状，不变） |
| 18 | `REFUND_COMMITMENT_CONFLICT` | Order | FAILED_PRECONDITION（现状，不变） |
| 19 | `LEGACY_PAYMENT_UNRESOLVED` | Order | FAILED_PRECONDITION |
| 20 | `TCC_REFUND_SUM_MISMATCH` | Order | FAILED_PRECONDITION |
| 21 | `TCC_BATCH_REQUIRES_MANUAL_HANDLING` | Order（TCC） | FAILED_PRECONDITION |
| 22 | `REFUND_RESPONSIBILITY_INVALID` | Order | FAILED_PRECONDITION |
| — | `INTERNAL`（兜底） | 全部 | INTERNAL |

## 4. 状态所有权

| 事实 | 唯一所有者 | 说明 |
|---|---|---|
| `code`（transport） | `internal/platform/apperr`（9 值）+ `httpx.HTTPStatus` | 既有；不变 |
| `reason` 常量 | `internal/platform/apperr`（§3 闭集） | 新增；调用点只引用常量 |
| gRPC `ErrorInfo.Metadata["reason"]` | `apperr.GRPC`（`apperr.go:107-144`） | 新增 metadata 键；`ErrorInfo.Reason` 保持 generic |
| BFF `reason` | `bff.RemoteError`/`remoteDetails`（`bff.go:30-88`）+ `httpx.Error`（`httpx.go:67-91`） | BFF 复制下游 reason，不推导 |
| `details.reason` | 各调用点（既有） | 自由文本子原因；与顶层 `reason` 不同命名空间（AC-06） |
| AC 状态 | Review（各 Spec §15） | 本 Spec 不拥有 SPEC-0001/0002 的 AC 状态 |

## 5. 契约与异常恢复

- **兼容**：`reason` 为新增字段；`code`/`message` 不变；前端 `ApiError.code` 行为不变（`frontend/packages/api/src/client.ts:135`）。
- **传播**：BFF 从 gRPC status 的 `ErrorInfo.Metadata["reason"]` 复制；`remoteDetails` 当前忽略 `ErrorInfo.Reason` 且 metadata 为空返回 nil，实现须保证 reason 在 metadata 非空/为空两种情况下都能读到（reason 写入独立于 `Details`）。
- **手写错误体**：`internal/services/gateway/checkout_handlers.go:152-157` 绕过 `httpx.Error`；迁移清单必须包含该出口，否则 `reason` 缺失（AC-01）。
- **崩溃窗口**：纯呈现变更，无持久状态；5 个窗口（本地提交后、RPC 成功后、重复/乱序、取消/确认竞态、外部重放缺失）均**不适用**，恢复所有者=既有业务路径。
- **ADR**：[ADR-0013](../../docs/adr/0013-business-error-codes.md)。

## 6. 可达性（当前代码，HEAD `5880d1e`）

| 点 | 现状 |
|---|---|
| `internal/platform/apperr/apperr.go:107-144` | `GRPC()` 写 `ErrorInfo` 仅当 `Details` 非空，`Reason=string(ae.Code)`；无业务 reason |
| `internal/platform/grpcx/grpcx.go:83-93` | `errorMapper` 调 `apperr.GRPC`；11 个服务均 `grpcx.NewServer`（`cmd/*/main.go`） |
| `internal/platform/httpx/httpx.go:67-91` | 统一 BFF 错误体：`{code, message, request_id, details}`；`code` = generic |
| `internal/platform/bff/bff.go:30-88` | `RemoteError` 按 gRPC code 重建 apperr；`remoteDetails` 只取 Metadata，忽略 `ErrorInfo.Reason` |
| `internal/services/gateway/checkout_handlers.go:152-157` | 手写错误体，绕过 `httpx.Error` |
| `internal/services/fulfillment/delivery.go:392` | `EVENT_OUT_OF_ORDER` message 前缀（1/3） |
| `internal/services/order/refund_consumer.go:72` | 同上（2/3） |
| `internal/services/order/shortage.go:128` | 同上（3/3） |
| `internal/services/order/tcc_settlement.go:131,136` | `details.tcc_error` 承载 `TCC_BATCH_REQUIRES_MANUAL_HANDLING` 语义 |
| 既有 `details.reason` | `fulfillment/delivery.go:402`（`open_dispute`）、`order/tcc_payment.go:790`、`aftersales/workers.go:388`、SPEC-0002 `:483,605` |
| 生产字面量现状 | `REFUND_ADMISSION_CONFLICT`/`EVENT_OUT_OF_ORDER`/`REFUND_RELEASE_NOT_AUTHORIZED`/`REFUND_COMMITMENT_CONFLICT` 以 message 前缀存在；`TCC_BATCH_REQUIRES_MANUAL_HANDLING` 以 `details.tcc_error` 存在；其余 12 个 0 次 → 迁移不是单一机械替换 |

## 7. 假设与不确定性

- 假设客户端忽略未知 JSON 字段/未知 metadata（标准行为）。
- 假设 `ErrorInfo.Metadata` 可新增 `reason` 键且不破坏既有 `tcc_error`/`details` 消费者。
- 不确定项：是否有仓库外消费者读取 `ErrorInfo.Reason`（当前为 generic code）；**保护措施**：本契约不改 `ErrorInfo.Reason`。

## 8. 未决问题

- 无（`[NEEDS CLARIFICATION]` 已清零：BFF `code` 被 generic 占用，故 reason 用新字段；见 §5/§6）。

## 9. 业务裁决题

- 无。

## 10. 验收状态表（全部未验证）

| AC | 状态 | 检查类型 | 证据路径 | 审查者 |
|---|---|---|---|---|
| AC-01 | 未验证 | 契约检查 | - | - |
| AC-02 | 未验证 | 契约检查 | - | - |
| AC-03 | 未验证 | 契约检查 | - | - |
| AC-04 | 未验证 | 测试 | - | - |
| AC-05 | 未验证 | 回归测试（按调用点） | - | - |
| AC-06 | 未验证 | 契约检查 | - | - |
| AC-07 | 未验证 | 可观测指标 | - | - |

## 11. 延期清单（实现按服务/批次，含 UAT 口径）

| 批 | 服务/点 | AC | owner | expiry | UAT 覆盖 |
|---|---|---|---|---|---|
| 1 | `order`（含 refund_consumer/shortage/tcc_settlement） | 01/02/04/05/06/07 | Developer | 2026-12-31 | 是 |
| 2 | `payment` | 01/02/04/05/07 | Developer | 2026-12-31 | 是 |
| 3 | `fulfillment`（delivery 3 点） | 01/02/04/05/07 | Developer | 2026-12-31 | 是 |
| 4 | `gateway`/BFF 传播 + 手写出口 | 01/03/06 | Developer | 2026-12-31 | 是 |
| 5 | `aftersales`/`inventory` 其余调用点 | 01/02/04/05 | Developer | 2026-12-31 | 否（UAT 不覆盖，留 backlog） |

## 12. 与既有契约的关系

- SPEC-0002 v1.13 §5.6 是 reason 的唯一语义来源；本 Spec **不新增、不改写** §5.6，只定义其 wire 承载。
- SPEC-0001 v1.7 是 historical，**没有错误码表**；其 AC-27A 的 `PRE_SHIP_REVOKED`/`POST_SHIP_ALLOWED` 是谓词值，不进 reason 闭集。
- 受影响的 AC（正文含 §5.6 码，或 §5.6 映射明确指向）：SPEC-0002 AC-39/41/44/45/46/47/50/51/56/57/59/60/62/64/65/67/70/71。AC-42/49 不含字面码，不在本契约范围。
- 本 Spec 是 `SPEC0002-CUT-01` 的"新范围进新 spec"实例；未批准前不得实现。
