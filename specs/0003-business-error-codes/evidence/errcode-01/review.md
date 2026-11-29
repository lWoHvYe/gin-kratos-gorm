# ERRCODE-01 Spec 契约审查（R2，round 2/2）

| 项 | 值 |
|---|---|
| 结论 | **ROUND 2 FAIL**（R2 2/2；4 blocker；Spec 阶段不存在 SCOPED-PASS） |
| 对象 | `specs/0003-business-error-codes/spec.md` v0.2-draft + `docs/adr/0013-business-error-codes.md` Proposed |
| base / head | `21b79e6..ea876b0`（契约提交；ledger `5a52cf2`；无代码 diff） |
| 审查者 | `reviewer-errcode-01`（独立；只读） |
| 方式 | 只复跑 round 1 的 B1–B6 + v0.2 diff；未执行测试/服务（Spec 阶段不要求执行证据） |
| 轮次 | 2/2（round 1 FAIL；round 2 FAIL） |
| 未决 | 字段名已清零；round 2 新增 wire/传播缺口见 Blockers |

## Round 2 复审（v0.2 / ADR-0013）

只复跑 round 1 的 B1–B6 与 `5880d1e..ea876b0` 的 diff；未改 Spec/ADR 正文，未执行代码/测试。

### 2.1 旧 blocker 复核

| 旧 blocker | v0.2 处理 | round 2 判定 |
|---|---|---|
| B1 §3 闭集 | §3 共 22 个 §5.6 错误码 + `INTERNAL`；逐行对照 §5.6 的码与“返回方”一致；无 POST/PRE 结果值 | **PASS** |
| B2 BFF `code` | `code` 不变；`ErrorInfo.Reason` 不变；reason 改为新增顶层字段；`[NEEDS CLARIFICATION]` 清零 | **PASS**（但 wire 冲突见 R2-B2/R2-B3） |
| B3 transport/AC-05 | 改为“当前/缺省”值；AC-05 按迁移点断言 `code` | **FAIL**（R2-B1） |
| B4 可达性 | 删除 `runtime.go`；补 `grpcx`/`apperr`/`httpx`/`bff`/`checkout`/order/tcc/details | **PASS（含注记）**：§6 仍写 HEAD `5880d1e`；`12 个 0 次`只是字面量，语义调用点见 R2-B1 |
| B5 同源/metadata | reason 走 `ErrorInfo.Metadata`；AC-03 要求 BFF 复制 | **FAIL**（R2-B2/R2-B3） |
| B6 0001/AC 列表 | 删除“SPEC-0001 同表”；受影响 AC 重算 | **FAIL**（R2-B4） |

### 2.2 Round 2 Blockers

#### R2-B1 — §3 的“当前/缺省”仍有改写现状的残留；AC-05 不能按单值表判定（同 round 1 B3 根因，第二次 FAIL）

**位置**：`specs/0003-business-error-codes/spec.md:74-100`、`:61-64`、`:135-136`；当前代码反例：
- `PAYMENT_AMOUNT_MISMATCH`（Spec `:78` 写 `FAILED_PRECONDITION`）：现有 `payment/service.go:116-118` 用 `apperr.Invalid`（`INVALID_ARGUMENT`/400）；`payment/service.go:297-299` 用 `apperr.Failed`（`FAILED_PRECONDITION`/422）；`order/service.go:1377-1378` 用 `apperr.Invalid`（`INVALID_ARGUMENT`/400）。**同一 reason 现有至少两种 transport code**，单值“当前”不成立。
- `SETTLEMENT_CONFLICT`（Spec `:82` 写 `FAILED_PRECONDITION`）：`order/service.go:619` 用 `apperr.Conflict`（`ALREADY_EXISTS`/409）。
- `REFUND_RESPONSIBILITY_INVALID`（Spec `:99` 写 `FAILED_PRECONDITION`）：`order/refund_composition.go:174-184` 用 `apperr.Invalid`（`INVALID_ARGUMENT`/400）。

**事实/矛盾**：
- §3 说明“已存在调用点必须保持现状”，但表只给每个 reason 一个“当前/缺省”值；上列现有调用点与表值不同。实现若按表改，违反 AC-02/AC-05；若按现状，表就是错的。
- AC-05 的判据只要求“每个迁移点断言 `code` 相同”（`:64`），未给 message 等价判据；且对“同一 reason 多 current code”的情形，表不足以支撑 plan 的逐点列表。
- §6 `:135` 的“其余 12 个 0 次”只是**字面量**计数；`PAYMENT_AMOUNT_MISMATCH`/`REFUND_RESPONSIBILITY_INVALID`/`SETTLEMENT_CONFLICT` 有现存语义调用点（上列），迁移清单若只按“补新调用点”处理会漏掉既有拒绝路径或改变其 code。

**违反**：AC-02、AC-05、附录 A“每条 AC 可判定”；与 round 1 B3 同一根因。回 Spec §2/§3/§6 与 plan 的 per-call-site 表解决，不能靠“缺省值”注记。

#### R2-B2 — 顶层 `reason` 与既有 `details.reason` 在 gRPC metadata 中同键；AC-01/AC-06/ADR 决策 5 自相矛盾（设计问题）

**位置**：`spec.md:46`（AC-01）、`:67`（AC-06）、`:108`（§4）、`:116`（§5）；`docs/adr/0013-business-error-codes.md:24,27,51`；`internal/platform/apperr/apperr.go:134-137`；`internal/services/fulfillment/delivery.go:402`；`internal/services/order/refund_admission.go:206,359,759`；`internal/services/payment/refund_batch.go:438,451`；`internal/services/order/tcc_payment.go:791`；`internal/services/aftersales/workers.go:395`。

**事实/矛盾**：
- `apperr.GRPC` 把 `ae.Details` 的所有键写入 `ErrorInfo.Metadata`（`apperr.go:134-137`）。既有 `Details["reason"]`（`open_dispute`、`LEGACY_PAYMENT_UNRESOLVED`、复核子原因、refund batch reason 等）已经序列化为 `Metadata["reason"]`；`tcc_payment.go:791` 与 `aftersales/workers.go:395` 正是读这个键。
- 新业务 reason 也规定写 `ErrorInfo.Metadata["reason"]`（ADR 决策 2）。**同一个键承载两种语义**：业务闭集码与自由文本子原因。业务码覆盖时既有复核子原因丢失；子原因覆盖时 AC-01 的闭集被破坏；若两者都保留则不可能（map 单键）。
- BFF `remoteDetails` 只返回一个 metadata map（`bff.go:69-88`），无法区分顶层 business reason 与 `details.reason`；AC-06 要求“不同命名空间、不得互相映射”，在该 wire 表示下不可实现。
- ADR `:51` 称“reason 在 metadata 中未使用——实现前 grep 确认”，与上述既有写入/读取事实不符。

**违反**：AC-01、AC-06、附录 A“状态所有权/契约与异常恢复”；宪法 3/10。属**设计问题**（wire 键/命名空间），需回 Spec/ADR 选择不同键或明确迁移既有 `details.reason`，不是局部补丁。

#### R2-B3 — BFF `RemoteError` 对非 FailedPrecondition 分支丢弃 metadata；`TRANSIENT_ERROR`/consumer-only 的 AC-01/AC-03 不可达（新可达性缺口）

**位置**：`spec.md:46`（AC-01）、`:53-56`（AC-03）、`:92`（`TRANSIENT_ERROR` 默认 `UNAVAILABLE`）、`:116`、`:128`；`internal/platform/bff/bff.go:42,52-65,69-88`；`internal/services/order/refund_consumer.go:72`；`internal/services/order/shortage.go:128`；`internal/services/fulfillment/delivery.go:392`。

**事实/矛盾**：
- `RemoteError` 在 `:42` 取 `details`，但只在 `FailedPrecondition/OutOfRange` 分支挂到 `apperr`（`:54-59`）；`AlreadyExists/Aborted`（`:52-53`）、`Unavailable`（`:62-63`）、默认 `Internal`（`:64-65`）丢弃 metadata。`TRANSIENT_ERROR` 默认 `UNAVAILABLE`，BFF 收不到 reason，按 AC-04 会落 `INTERNAL`，与 AC-03“顶层 reason == 下游 metadata reason”冲突。若 `DUPLICATE_PAYMENT`/`SETTLEMENT_CONFLICT` 走 `ALREADY_EXISTS`（见 R2-B1），同样丢失。
- `EVENT_OUT_OF_ORDER` 在 `refund_consumer.go:72` 是 NATS 消费者错误，没有 BFF 响应；AC-01 却要求所有 §5.6 业务错误在 BFF 顶层带 reason。`shortage.go:128`/`delivery.go:392` 是 gRPC 路径，但 consumer-only 的 `EVENT_OUT_OF_ORDER` 使 AC-01 对全部 22 码不可判定。
- Spec §5 `:116` 只处理“`remoteDetails` metadata 为空返回 nil”，没有处理 `RemoteError` 按 code 丢弃 metadata；§6 `:128` 只写“按 gRPC code 重建 apperr”，未指出该丢弃。AC-03 对 `TRANSIENT_ERROR` 及 consumer-only 码不可达。

**违反**：AC-01/AC-03、附录 A“可达性”；宪法 10/11。回 Spec §2/§5/§6 明确“所有 gRPC code 分支都保留 reason”及“哪些 reason 有 BFF 出口”，或限定 AC-01 的 surface。

#### R2-B4 — 受影响 AC 列表漏 AC-48、多 AC-51/60（同 round 1 B6 根因，第二次 FAIL）

**位置**：`spec.md:177`；`specs/0002-payment-settlement-admission/spec.md:216-219`（AC-48：`FULFILLMENT_NOT_ALLOWED`/`SHIPMENT_CANCELLED`）、`:251-263`（AC-51：只有 PRE/POST/REVIEW_REQUIRED，无 §5.6 错误码）、`:315-318`（AC-60：无错误码）。

**事实/矛盾**：
- 列表包含 AC-51/AC-60，但二者正文没有 §5.6 错误码；AC-51 的 `POST_SHIP_ALLOWED`/`PRE_SHIP_REVOKED` 已明确不是错误码（Spec `:40`），AC-60 无任何码。
- 列表遗漏 AC-48；AC-48 正文含 `FULFILLMENT_NOT_ALLOWED`（`:216-218`）与 `SHIPMENT_CANCELLED`（`:219`），二者都在 §5.6 闭集。
- 同一根因（受影响 AC 声明与 §5.6 映射不一致）在 round 1 B6 已 FAIL；本轮为第二次。

**违反**：附录 A“延期清单/业务规则与验收标准”、宪法 11；影响 AC 覆盖与非回归声明。

### 2.3 Round 2 非阻断

- **AC-05 message 判据**：`:62-64` 的判据只断言 `code`；“迁移只允许新增 reason”可在 plan 用 diff 验证，但未写 message 不变测试。非阻断，建议 plan 补字段/diff 断言。
- **§6 HEAD 标注**：`spec.md:121` 仍写 `5880d1e`，契约 head 为 `ea876b0`（无代码 diff，事实仍成立）；`httpx.go:67-91` 的函数实际到 `:92`。非阻断的引用精度问题。
- **Details 空时的 ErrorInfo**：AC-01 要求 `Details` 空也写 metadata reason，当前 `apperr.GRPC` 在 Details 空时不写 ErrorInfo；这会新增带 generic `ErrorInfo.Reason` 的 details（严格说不是“只新增 reason”）。若客户端忽略未知 details 可接受，但 AC-05/§7 应明确“新增 details 不算行为变更”。非阻断。
- **ADR 崩溃窗口/延期清单**：崩溃窗口已改为“不适用”；§11 已有服务/批次/AC/UAT 粒度，owner/expiry 合规，未见删行/批量续期。非阻断。

### 2.4 Round 2 裁决与治理

- **FAIL**。R2-B1 与 R2-B4 分别是 round 1 B3/B6 的同一根因，本轮为第二次 FAIL；按 AGENTS §2.4 与宪法 20，**停止/分类/重置**，不得用第三版局部补丁或第三轮继续。
- R2-B2 属**设计问题**（wire 键/命名空间），R2-B3 属**可达性缺口**；二者为 v0.2 新引入。人类重置时应一并分类；R2-B1–R2-B4 未闭前不得批准、不得实现。

---

## Round 1 记录（v0.1，2026-11-29）

## 1. 范围

- 审查对象是“业务错误码的 wire 表示”这一契约：§3 闭集、gRPC/BFF 双端字段、transport/message 兼容、同源、兜底、可达性、附录 A/B 必备项、分批迁移与延期清单。
- 模型边界：`apperr` 的 Code/Error/GRPC 编码、`grpcx` 拦截器、`httpx`/`bff` 的 BFF 错误 JSON、SPEC-0002 §5.6「业务错误码（唯一语义）」、SPEC-0001 AC-27A 的准入结果谓词、现有 `EVENT_OUT_OF_ORDER` 的 message 前缀与测试依赖。
- 不审代码实现质量；不要求本阶段已有 AC 证据；不改 Spec/ADR 正文（验收表/台账除外）。

## 2. 事实（绑定 head `5880d1e`）

### 2.1 变更切片模型表

| 维度 | HEAD 事实 | 草案声称 | 判定 |
|---|---|---|---|
| transport code 来源 | `apperr.Code` 9 值（`internal/platform/apperr/apperr.go:15-25`），`GRPC` 映射到 gRPC code（`apperr.go:107-133`），`HTTPStatus` 映射到 HTTP status（`apperr.go:81-106`） | “transport code 语义不变”（Spec §1/AC-02） | 与 §3 两行映射冲突（见 B3） |
| gRPC details 写入 | 仅当 `len(ae.Details)>0` 才写 `ErrorInfo`；`Reason` 固定为 `string(ae.Code)`（generic code），不是业务码（`apperr.go:134-143`） | “新增 `google.rpc.ErrorInfo.reason`”（Spec §3/ADR 决策 3） | Reason 不是新增字段，且当前值为 generic code；“新增”不成立（见 B3） |
| gRPC 拦截器 | `grpcx.errorMapper` 调用 `apperr.GRPC`（`internal/platform/grpcx/grpcx.go:83-93`，`apperr.GRPC` 在 `:88`）；11 个服务均 `grpcx.NewServer`（`cmd/{order,identity,payment,seckill,catalog,fulfillment,ai,inventory,cart,aftersales,pricing}`） | `runtime.go` 是“gRPC 拦截器/编码点（实现阶段确认）”（Spec §6:111） | 写入点是 `grpcx.go:88` + `apperr.go:107-144`；`runtime.go:18-24` 只组装 app，无拦截器（见 B4） |
| BFF JSON | `httpx.Error` 输出 `{"code": string(ae.Code), "message": ..., "request_id": ..., "details": ...}`；`code` 是 generic（`internal/platform/httpx/httpx.go:72,87-90`） | “BFF JSON 的 `code` 字段携带 reason”（AC-01） | `code` 已被 generic code 占用；前端把 `body.code` 读成 `ApiError.code`（`frontend/packages/api/src/client.ts:135`）（见 B2） |
| BFF 同源 | `bff.RemoteError` 从 gRPC status 重新映射为新的 `apperr`（`internal/platform/bff/bff.go:30-67`）；`remoteDetails` 只取 `ErrorInfo.Metadata`，忽略 `ErrorInfo.Reason`，且 metadata 为空时返回 nil（`bff.go:69-88`） | “BFF 从 `apperr` 读取，不重新推导”（Spec §4:94 / ADR 决策 4 / AC-03） | BFF 侧没有上游 `apperr`；当前正是按 gRPC code 重新推导（见 B5） |
| BFF 出口 | 除 `httpx.Error` 外，还有手写错误体 `gin.H{"code":..., "message":..., "details":...}`（`internal/services/gateway/checkout_handlers.go:152-157:155`） | “各 BFF 的统一错误编码器”（Spec §4:94） | 至少两处出口；手写处不会自动带新字段（见 B4） |
| 19/22 码对账 | SPEC-0002 §5.6 是 22 个错误码（`specs/0002-payment-settlement-admission/spec.md:593-621`）；§3 含其中 17 个，另含 2 个准入成功结果，缺 5 个 | “19 个 AC 点名的业务错误码 + `INTERNAL`” | 集合不成立（见 B1） |
| 现有字面量 | 生产代码非测试：`REFUND_ADMISSION_CONFLICT`、`EVENT_OUT_OF_ORDER`、`REFUND_RELEASE_NOT_AUTHORIZED`、`REFUND_COMMITMENT_CONFLICT` 以 message 前缀存在；`TCC_BATCH_REQUIRES_MANUAL_HANDLING` 以 details `tcc_error` 存在（`internal/services/order/tcc_settlement.go:131,136`）；`POST_SHIP_ALLOWED`/`PRE_SHIP_REVOKED` 是准入结果值；其余 12 个 0 次 | ADR 背景“全仓没有这些字面量” | 事实不成立；迁移不是单一的 message→reason 机械替换（见 B3） |
| 消息依赖 | `EVENT_OUT_OF_ORDER` 以 message 前缀出现在 3 个生产点：`internal/services/fulfillment/delivery.go:392`、`internal/services/order/refund_consumer.go:72`、`internal/services/order/shortage.go:128`；测试断言 `err.Error()` 包含该串（`internal/services/order/t5_ac59_shortage_test.go:18`、`internal/services/order/refund_consumer_integration_test.go:322`、`internal/services/fulfillment/delivery_integration_test.go:467`） | §6 只列 `delivery.go:389-393`；“迁移为 reason”（§6:112） | 漏 2 个生产点 + 测试依赖；是否保留 message 前缀未定义（见 B3/B4） |
| 现有 details.reason | `delivery.go:402` 用 `Details{"reason":"open_dispute"}`；`order/tcc_payment.go:790` 与 `aftersales/workers.go:388` 读 `ErrorInfo.Metadata["reason"]`；SPEC-0002 AC-50/69/71 也用 details `reason` 表示复核子原因（`spec.md:483,605`） | 新增顶层 `reason`，闭集为 19 个业务码（AC-01） | 与既有 `reason` 语义/键冲突；未定义关系（见 B5） |

### 2.2 19 个“码”的实际构成

- §3 表有 17 个来自 SPEC-0002 §5.6 的错误码，另加 `POST_SHIP_ALLOWED`、`PRE_SHIP_REVOKED`，加 `INTERNAL` 兜底，共 20 行。
- 缺的 5 个 §5.6 错误码：`SETTLEMENT_CONFLICT`（`:601`，且 `:620` 明确 AC-45 → 该码）、`TRANSIENT_ERROR`（`:611`）、`LEGACY_PAYMENT_UNRESOLVED`（`:615`）、`TCC_REFUND_SUM_MISMATCH`（`:616`）、`REFUND_RESPONSIBILITY_INVALID`（`:618`）。
- `POST_SHIP_ALLOWED`/`PRE_SHIP_REVOKED` 是退款准入的**成功结果**，不是业务错误：SPEC-0002 `:449` “准入成功仍只有 PRE_SHIP_REVOKED / POST_SHIP_ALLOWED”，`:459` 的 `result ∈ {PRE,POST}` 是成功终态；SPEC-0001 `:622,645` 也把它们当组关闭谓词。把它们放进“错误 reason”并映射为 `FAILED_PRECONDITION`，语义反了。
- §3 的“来源（AC 点名）”列至少有 4 处错误：`SHIPMENT_CANCELLED` 实际在 AC-48（`0002:219`），不是 AC-50；`TCC_BATCH_REQUIRES_MANUAL_HANDLING` 实际在 AC-65（`:401`），不是 AC-51；`FULFILLMENT_NOT_ALLOWED` 实际在 AC-48（`:216-218`），不是 AC-50/65；`ORDER_STATE_CONFLICT` 来自 §5.1 状态机（`:522`），不是 AC-45/46；AC-45 按 §5.6 `:620` 对应的是 `SETTLEMENT_CONFLICT`。
- AC-57 与 AC-59 对同一输入（`CREATED` 运单确认收货）分别要求 `SHIPMENT_NOT_SHIPPED`（`:299`）与 `EVENT_OUT_OF_ORDER`（`:310`）；当前代码选 `EVENT_OUT_OF_ORDER`（`delivery.go:392`）。§3 同时收两码，未定义优先级，迁移/验收会产生二义。

## 3. Blockers（一次列全）

### B1 — §3 闭集不是 SPEC-0002 §5.6 的闭集：混入 2 个成功结果、漏 5 个错误码、来源列多处错误

**位置**：`specs/0003-business-error-codes/spec.md:63-86`；对照 `specs/0002-payment-settlement-admission/spec.md:593-621`（`SETTLEMENT_CONFLICT:601`、`TRANSIENT_ERROR:611`、`LEGACY_PAYMENT_UNRESOLVED:615`、`TCC_REFUND_SUM_MISMATCH:616`、`REFUND_RESPONSIBILITY_INVALID:618`、AC-45→`SETTLEMENT_CONFLICT:620`）；`0002:216-219,401,522`；`0002:449,459`；`0001:622,645`。

**事实/矛盾**：
- §3 将 `POST_SHIP_ALLOWED`、`PRE_SHIP_REVOKED` 作为业务错误 reason 并映射 `FAILED_PRECONDITION`；二者是退款准入成功结果，SPEC-0002 明确“准入成功仍只有 PRE/POST”（`:449`）。把它们放进“错误 reason”闭集，要么它们永远不会作为 error 出现（收录无意义），要么实现会把“准入成功”当 error 返回（违反 AC-50/AC-65/AC-67/AC-70 的成功语义）。
- §3 漏掉 §5.6 的 5 个错误码；其中 `SETTLEMENT_CONFLICT` 由 §5.6 `:620` 明确绑定 AC-45，而审查任务书声称 AC-45 受影响；`TRANSIENT_ERROR` 对应 AC-44 的“可重试错误”（`0002:190`）。因此“19 个全部覆盖”无法成立。
- “来源”列把 4 个码归到错误 AC（见 §2.2），使 AC→reason 的可追溯性错误。
- AC-57/AC-59 的 `CREATED` 收货冲突未在 §3 定义优先级，闭集内部二义。

**违反**：附录 A“每条 AC 可判定/业务规则与验收标准”；宪法 3（Spec 权威、协议/状态机先定）、4（一份业务能力一份权威 Spec）、10（R2/R3 PASS 需模型一致）。这是设计/契约缺口，回 Spec §3 与 ADR 决策 2 解决，不能靠台账注记。

### B2 — BFF `code` 已被 generic code 占用；`[NEEDS CLARIFICATION]` 已可事实确认却未清零，AC-01/03/§4/§5/§7/ADR 决策 3 自相矛盾

**位置**：`spec.md:45-46`（AC-01）、`:51-52`（AC-03）、`:94`（§4）、`:99`（§5）、`:116-117`（§7）、`:121`（§8）；`internal/platform/httpx/httpx.go:72,87`；`frontend/packages/api/src/client.ts:135`；`internal/services/gateway/checkout_handlers.go:155`；ADR `:20`。

**事实/矛盾**：
- 实际 BFF JSON 是 `{"code": "<generic code>", "message": ...}`（`httpx.go:72,87`），例如 `FAILED_PRECONDITION`；前端把 `body.code` 赋给 `ApiError.code`（`client.ts:135`），另有手写错误体同样用 `code`（`checkout_handlers.go:155`）。
- 若按 AC-01 把 reason 放进 `code`：`code` 的语义从 transport 类别变成业务码，现有前端/客户端拿到的 `ApiError.code` 取值会改变（`client.ts:135`），按 `code` 的调用方分支/日志也会受影响，直接违反 AC-02/AC-05；§5 的“`code`/`reason` 是新增字段”对 `code` 不成立。
- 若按 ADR `:20` 的备选新增 `reason`：AC-01 仍写 `code`，AC-03 仍要求 gRPC `reason` == BFF `code`，§4 仍写“BFF JSON `code`”，三处都要改；ADR 决策 3 仍是“放 code，除非…”，不是已决定。
- §8 的 `[NEEDS CLARIFICATION]` 说“批准前须以实际响应确认”；实际响应已在 HEAD 可读（`httpx.go:87`），事实是“被占用”。因此这不是等待实现阶段的不确定项，而是必须现在做的字段决策；按 review-task §3/附录 A，未决项批准前必须清零或转裁决题，§9 却写“无”。

**违反**：附录 A“未决问题/业务裁决题”；review-task §3“R2/R3 意图检查”；宪法 3（契约变更先定义清楚）。这是契约缺口，回 Spec §2/§4/§5/§8 与 ADR 决策 3。

### B3 — AC-02/AC-05“transport 不变/无行为变更”与代码及 §3 映射冲突；AC-05 无判据

**位置**：`spec.md:48-49`（AC-02）、`:57-58`（AC-05）、`:76`（`REFUND_RELEASE_NOT_AUTHORIZED→PERMISSION_DENIED`）、`:79`（`REFUND_COMMITMENT_CONFLICT→ABORTED`）；`internal/services/order/refund_commitment_release.go:358-368`；`internal/platform/apperr/apperr.go:15-25,81-106,107-144`；`internal/platform/bff/bff.go:52-53`；`internal/services/fulfillment/delivery.go:392`、`internal/services/order/refund_consumer.go:72`、`internal/services/order/shortage.go:128`；三个测试断言（见 §2.1）。

**事实/矛盾**：
- 当前 `releaseNotAuthorized` 与 `releaseConflict` 都用 `apperr.Failed` → gRPC `FAILED_PRECONDITION` / HTTP 422（`refund_commitment_release.go:358-368`）。§3 分别改成 `PERMISSION_DENIED` 与 `ABORTED`：前者改变 gRPC/HTTP code，后者在当前 `apperr.Code` 中没有对应值（`apperr.go:15-25`），BFF 还会把 `Aborted` 映射为 `CONFLICT`/409（`bff.go:52-53`；`apperr.go:81-106` 的 422/409 差异）。这与 AC-02“保持 §3 映射表的值”、AC-05“无行为变更”直接冲突。
- 当前 `ErrorInfo.Reason` 是 `string(ae.Code)`（generic），且只在 `Details` 非空时写（`apperr.go:134-143`）。把它改成业务 reason 不是“新增字段”，而是改变已存在 `ErrorInfo.Reason` 的取值；仓库内已有消费者读 `ErrorInfo.Metadata["reason"]`（`order/tcc_payment.go:790`、`aftersales/workers.go:388`），外部客户端是否忽略 details 没有证据。
- AC-05 只写“transport code 与 message 语义 SHALL 等价”，未定义“等价”判据：精确字符串？允许去掉 code 前缀？`EVENT_OUT_OF_ORDER` 正以 message 前缀存在 3 处，且 3 个测试断言 `err.Error()` 含该串；若迁移去掉前缀，测试/客户端行为改变；若保留，reason 与 message 重复。§6“迁移为 reason”没有回答。
- 12 个码当前不存在，迁移是“新增 reason + 可能改 message”，不存在“迁移前后同一输入”的 before 状态，AC-05 对它们不可判定。

**违反**：附录 A“每条 AC 可判定”；宪法 3（已批准契约不得静默改写）、10（PASS 需模型一致）；AC-02/AC-05 自身。回 Spec §2 AC-02/AC-05 与 §5/§6，明确等价判据与兼容策略。

### B4 — 可达性/所有权不实：`runtime.go` 不是拦截器，漏 order 两处、`httpx` 无行号、BFF 手写出口未覆盖，拦截器兜底未写

**位置**：`spec.md:105-112`（§6）；`internal/platform/runtime/runtime.go:18-24`；`internal/platform/grpcx/grpcx.go:83-93`；`internal/platform/apperr/apperr.go:67-76,107-144`；`internal/platform/httpx/httpx.go:67-92`；`internal/platform/bff/bff.go:30-67,69-88`；`internal/services/gateway/checkout_handlers.go:155`；`internal/services/fulfillment/delivery.go:392`、`internal/services/order/refund_consumer.go:72`、`internal/services/order/shortage.go:128`；ADR `:44`。

**事实/矛盾**：
- §6 第 3 行称 `runtime.go` 是“gRPC 拦截器/编码点（实现阶段确认）”；实际 `runtime.go` 只有 `NewApp`/健康检查，没有拦截器；所有服务的 gRPC 错误经 `grpcx.errorMapper`（`grpcx.go:88`）→ `apperr.GRPC`（`apperr.go:107-144`）。
- §6 第 1 行 `apperr.go:13-24` 只覆盖 `Code` 类型/常量，没有给真正的写入点 `apperr.go:134-143`；作为可达性不完整。
- §6 第 2 行 `httpx.go` 没有 `文件:行号`；实际写入点是 `internal/platform/httpx/httpx.go:67-92`（body 在 `:87`）。附录 A 要求每条可达性给 `文件:行号`。
- §6 只列 `delivery.go:389-393`，漏 `order/refund_consumer.go:72`、`order/shortage.go:128`；三者都是 `EVENT_OUT_OF_ORDER` 的生产点，且被测试断言（见 §2.1）。
- §4 说“各 BFF 的统一错误编码器”，但 `checkout_handlers.go:152-157` 手写 `gin.H{code,message,request_id,details}`，不经过 `httpx.Error`；AC-01“任一服务返回业务错误”若包含 BFF，此路径无 reason。
- ADR `:44` 仍称“不确定各服务是否都有统一 gRPC 错误拦截器”；HEAD 已可确认 11 个服务全部用 `grpcx.NewServer`，共享 `errorMapper`。没有拦截器时的兜底（非 `apperr` 错误由 `apperr.From` 变 `INTERNAL`，`apperr.go:67-76`）也未在 Spec/ADR 写明。
- AC-04 的 `INTERNAL` 兜底要求所有错误都带 `reason`；当前 `apperr.GRPC` 仅在 `Details` 非空时写 `ErrorInfo`（`apperr.go:134`），多数现有错误没有 details，兜底不会出现在 gRPC details。Spec/ADR 未说明是否改这个写入条件；这是 AC-01/AC-04 的可达性缺口。

**违反**：附录 A“可达性检查（文件:行号）”“状态所有权”；宪法 7（阻断需可溯源）；AC-01/AC-03 的“任一服务/统一编码器”不可核验。回 Spec §4/§6 与 ADR“假设/不确定性”。

### B5 — AC-03“同一错误源、不重新推导”不可实现；BFF 侧无上游 `apperr`，且新顶层 `reason` 与既有 `details.reason` 冲突

**位置**：`spec.md:51-52`（AC-03）、`:88-95`（§4）、`:99-101`（§5）；`internal/platform/bff/bff.go:30-67,69-88`；`internal/services/fulfillment/delivery.go:402`；`internal/services/order/tcc_payment.go:790`；`internal/services/aftersales/workers.go:388`；`0002:483,605`。

**事实/矛盾**：
- BFF 收到的是 gRPC status，不是下游的 `apperr`；`RemoteError` 按 transport code 新建一个 `apperr`（`bff.go:30-67`），`remoteDetails` 只复制 `ErrorInfo.Metadata`，完全忽略 `ErrorInfo.Reason`（`bff.go:69-88`）。所以“BFF 从 `apperr` 读取 reason，不重新推导”当前不成立；要实现 AC-03 必须先定义“同源 = 原样复制 `ErrorInfo.reason`，不得按 code 重映射/重新拼字符串”，并说明 BFF 在 `code` 已占用时如何输出。
- 若 BFF 新增顶层 `reason`，它与既有 `details.reason`（`delivery.go:402` 的 `open_dispute`；SPEC-0002 `:483,605` 的 `CONSUMED_WITHOUT_SHIPMENT` 等复核子原因）同名不同义；仓库内 `tcc_payment.go:790`、`aftersales/workers.go:388` 正依赖 `ErrorInfo.Metadata["reason"]`。新顶层字段与旧 details 键的关系未定义，存在把复核子原因误当业务码/反过来的风险。
- AC-03 的“gRPC `reason` 与 BFF `code` 相等”在 `code` 保持 generic 时不可能；在 `code` 改成 reason 时又触发 B2 的行为变更。二难未解决。

**违反**：附录 A“状态所有权/契约与异常恢复”；宪法 3/10；AC-03。回 Spec §4/§5 与 ADR 决策 3/4。

### B6 — “SPEC-0001 同表”“19 个 AC 点名码”与受影响 AC 列表不可核验

**位置**：`spec.md:24`（依据：“SPEC-0001 v1.7 同”）、`:23`（父决定）、`:142-143`（延期清单）；`docs/review-tracking.md:6`；`specs/0001-fulfillment-quantity-split/spec.md:905-908`（§17 historical）、`:622,645`；`0002` 的 AC-46/48/50/56/62/65/67/70/71 等。

**事实/矛盾**：
- SPEC-0001 v1.7 是 historical reference（`specs/README.md:7,10`；`0001:22,905-908`），没有“同表错误码子句”；它只在 AC-27A 用 `PRE_SHIP_REVOKED`/`POST_SHIP_ALLOWED` 作关闭谓词（`:622,645`），这反而支持 B1 的“结果值不是错误码”。
- 任务书/台账声称受影响 AC 为 AC-39/41/42/44/45/47/49/57/59/64；实际字面出现业务码的 AC 至少还有 AC-46/48/50/56/62/65/67/70/71（如 `0002:201-202,216-219,230-244,292-294,333-334,401,469-472,476`）；而 AC-42/49 没有“返回 CODE”，AC-44/45 对应的 `TRANSIENT_ERROR`/`SETTLEMENT_CONFLICT` 又不在 §3。声明与 §3 互相矛盾，“19 个 AC 点名的码”无法作为可核验集合。
- 延期清单第二行把“AC 的错误码子句重新解释为 reason”推迟到批准后由台账注记；冻结的 SPEC-0002 v1.13（`scope-cut.md:7`）要求新范围进新 spec（`:23`），台账注记不能替代对冻结文本的解释/取代决定；该解释应在本次 Spec 批准范围内明确，而不是延后。

**违反**：宪法 4/5（单一权威/状态源）、11（受影响 AC 与非回归要列出）；附录 A“延期清单/业务规则与验收标准”；AGENTS §4（台账只记状态，不改契约）。回 Spec §1/§12 与台账/任务书更正。

## 4. Non-blockers

1. **ADR 编号重复**：已有 Accepted 的 `docs/adr/0012-spec-single-layout.md:1` 与新增 `docs/adr/0012-business-error-codes.md:1` 同为 ADR-0012，而 Spec YAML `adr: [0012]`（`spec.md:15`）无法唯一指向。建议批准前消除编号/引用歧义；不属于业务语义阻断。
2. **备选未覆盖既有 Details/metadata 通道**：`apperr.Error.Details` 已能进入 `ErrorInfo.Metadata` 与 BFF `details`（`apperr.go:31-33,134-137`；`bff.go:69-87`）。ADR 的备选（`:28-31`）否决了“直接当 gRPC code/只放 message/各服务自定义/一次迁移”，但没有评估“复用 Details/metadata”的更小方案。当前方案不算过重，但 ADR 应记录该备选与否决理由（非阻断设计意见）。
3. **崩溃窗口表**：ADR `:58-66` 有 5 行，但“本地提交后/ RPC 成功后/取消确认竞态”多写“既有/与 reason 无关”，缺少具体恢复所有者与幂等/证据列；纯呈现变更更适合明确写“全部不适用 + 理由”，而不是逐行硬凑。非阻断。
4. **延期清单粒度**：`spec.md:142-143` 的 owner/expiry/reason 字段齐全，但“19 个 reason 的调用点迁移”未按服务/批次/AC 拆分，也未写 UAT“不覆盖”；ADR 决策 7 说“每批一个 change”，清单没有批次。未发现“删行/批量续期”迹象；非阻断的跟踪缺口。
5. **`INTERNAL` 命名复用**：`reason` 闭集含 `INTERNAL`（`spec.md:86`），与 `apperr.CodeInternal`（`apperr.go:22`）同名；应明确 reason 的类型/命名空间，避免调用点把 Code 当 Reason。非阻断。
6. **AC-06 可观测落点未写**：当前日志/metrics 用 generic code（`httpx.go:73-81`、`grpcx.go:63-64`）；Spec 只说“至少日志字段 reason；metrics 可后续”，未给实现期证据计划。非阻断（属 plan/tasks 细节）。
7. **SPEC-0003 未进 index**：`specs/README.md` 当前无 0003；草案期以 Spec YAML 为准（宪法 5），批准时再登记即可。非阻断。

## 5. 差异（作者声明 vs 本审查事实）

| 作者声明 | 事实 |
|---|---|
| “19 个 AC 点名码全部覆盖” | §3 是 17 个 §5.6 错误码 + 2 个准入成功结果；缺 5 个 §5.6 错误码；`SETTLEMENT_CONFLICT` 对应 AC-45、`TRANSIENT_ERROR` 对应 AC-44 均未覆盖 |
| “transport code 不变；无行为变更” | `REFUND_RELEASE_NOT_AUTHORIZED`/`REFUND_COMMITMENT_CONFLICT` 按 §3 改 PERMISSION_DENIED/ABORTED，与当前 `FAILED_PRECONDITION`（`refund_commitment_release.go:358-368`）及 BFF 409/422 不同；`ErrorInfo.Reason` 当前是 generic code，不是新字段 |
| “BFF `code` 新增字段” | `code` 已存在且是 generic（`httpx.go:72,87`），前端消费（`client.ts:135`），手写出口也用（`checkout_handlers.go:155`） |
| “BFF 从 apperr 读取 reason” | BFF 只有 gRPC status；`RemoteError` 重新映射 code，`remoteDetails` 忽略 Reason（`bff.go:30-88`） |
| “`runtime.go` 是 gRPC 拦截器/编码点” | 拦截器在 `grpcx.go:83-93`，编码在 `apperr.go:107-144`；`runtime.go:18-24` 无拦截器 |
| “全仓没有这些字面量” | 4 个以 message 前缀存在，1 个以 details `tcc_error` 存在，2 个是准入结果值，12 个 0 次；3 处 `EVENT_OUT_OF_ORDER` + 3 个测试断言 |
| “SPEC-0001 v1.7 同表” | SPEC-0001 为 historical，无错误码表；只用 PRE/POST 作为 AC-27A 关闭谓词（`:622,645`） |
| “SPEC-0002 正文不改，批准后台账注记解释” | 未改正文属实；但 §3 与冻结 §5.6 冲突，台账注记不能解决两个“唯一语义”表的冲突；需 Spec/ADR 层面决定 |
| “19 个 reason 的调用点迁移” | 实际是 4 个 message 前缀 + 1 个 details `tcc_error` + 2 个结果值 + 12 个不存在码；迁移不是单一机械替换，需分批并处理测试/前端 message 兼容 |

## 6. 未覆盖 / 限制

- 未运行任何测试或服务；未验证运行时 gRPC details 的实际线上形态；未取得外部客户端/生产 trace。
- 未逐条复跑 SPEC-0002 的 19/22 个码在所有服务中的调用点；只核对了关键反例（`EVENT_OUT_OF_ORDER` 三处、release 两处、BFF/前端/手写出口）。
- 未覆盖 AC-42/AC-49（无字面码）、AC-44/AC-45（§3 缺码）的完整验收；未评估 `SPEC-0001` 全部 historical AC 的回归。
- 未审 `docs/ops.md`、告警/运维脚本对未来 reason 的消费；未做前端运行时分枝验证（仅静态读 `client.ts`）。
- 未做第二 reviewer / 不同模型复核（R2 不要求；R3 才要求）。

## 7. 裁决

- **FAIL**。不是“再补几句”能关闭的问题：§3 闭集与冻结的 SPEC-0002 §5.6 冲突、把成功结果当错误码；BFF `code` 已占用使 AC-01/AC-03 无法同时成立；transport/message 的“无行为变更”被当前代码与测试直接证伪；可达性/同源/所有权与 HEAD 不符。
- 回作者修订 Spec/ADR（§3、§2 AC-01/02/03/05、§4/§5/§6/§8、ADR 决策 3/4），修后按 R2 同轮复跑失败项 + diff + 受影响模型；本轮不计 PASS，不进入人类批准/实现。
