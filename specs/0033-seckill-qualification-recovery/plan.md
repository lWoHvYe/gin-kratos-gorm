# Implementation Plan: Seckill 资格与订单归属恢复协议

**Branch**: `0033-seckill-qualification-recovery` | **Date**: 2026-12-29 | **Spec**: [spec.md](./spec.md)
**ADR**: [ADR-0052](../../docs/adr/0052-seckill-qualification-recovery.md) (PROPOSED; human gate pending)

## Summary

修复 `ORDERING` 从未落地、`order_no` 只在最终成功时写入导致的资格/订单/库存状态分裂。Worker 在首次 Order RPC 前 claim `ORDERING`，订单成功后先持久化 `order_no`；只有 Order 创建阶段 gRPC `InvalidArgument`（现有合同保证写入前）+ 成功 `GetOrder` NotFound + 证据 version 条件下才 `FAILED`，其他创建错误保持 `ORDERING`，同命令并发 Worker 只复用幂等 Order/Payment；已存在的 legacy/external `FAILED`+Order 只作防御性修复，`EXPIRED` 不自动修复。过期以 `EXPIRING`（60s 租约、claim version fence、单行 20s 预算）取得处理权，按 Order 权威映射，确认无订单并按 Inventory 新 disposition 清理 reservation/hold 与 Redis 补偿后才 `EXPIRED`；lease takeover 允许，靠幂等外部效果与条件终态保证安全。订单存在后由 Order 生命周期及 `order.paid`/`order.cancelled` 投影收敛；事件只匹配已持久化 `order_no`，空 `order_no` 由 Worker/DLQ replay/operator 审计恢复。补充 DLQ `FAILED→ORDERING`（不经过 `ISSUED`，显式跳过 legacy `ISSUED`）、paid 投影真 no-op、无读路径伪造 `EXPIRED`、卡住状态观测、批量非首项测试、CI 接入与历史审计。不使用新表/新列、新 proto 或新事件格式；只修改 Inventory `ReleaseSeckillHold` 的现有 RPC disposition。

## Technical Context

**Language/Version**: Go 1.27.5（现有 toolchain）；MySQL（database/sql）；Redis；NATS JetStream；gRPC/Kratos。
**Primary Dependencies**: `internal/services/seckill`（worker/expiry/consumer/DLQ）、`internal/platform/id`（确定性订单号）、现有 `Order.GetOrder`（提交主库一致性）、`Payment.ListOrderIntents`（只读恢复）、`shop.order.paid.v1`/`shop.order.cancelled.v1`、现有 Inventory `ReleaseSeckillHold`（disposition 修订）/`ReleaseSeckillReservation`。
**Storage**: `seckill_qualifications` 现有列；新增状态取值 `EXPIRING`，用现有 `updated_at` 作为重试租约、claim 后的 `version` 作为终态 fence。无 migration/schema/proto 改动。Order/Inventory/Payment 仍各自拥有数据库。
**Testing**: 真实 MySQL（seckill/order/inventory 可丢弃库）+ 真实 Redis + 真实 JetStream；真实 gRPC Order/Payment 边界；真实 Order 合同测试证明 `InvalidArgument` 发生在写入前；Inventory disposition 测试；controlled Payment server 验证永久失败；`-race`、同 head 两次、红先行；现有 worker/Inventory 回归。
**Target Platform**: Linux Go 服务；本地 macOS 测试与 Docker 依赖（现有方式）。
**Performance Goals**: 正常成功路径不增加 Order 读取；仅 terminal error/expiry/recovery 路径增加 `GetOrder`（过期候选每轮最多 200 行，单行预算 20s < 60s lease）。Worker handler 仍 15s，DLQ 5s，AckWait 30s。
**Constraints**: Inventory 是库存唯一权威；Seckill 不直接写 Order/Inventory 数据；无 schema/proto 迁移；读取返回存储状态、不合成 `EXPIRED`；新协议处理的行不得以有订单的 `FAILED`/`EXPIRED` 结束（已终态 legacy `EXPIRED`+Order 只审计）；`EXPIRING` 行不得创建订单；失败必须 fail-closed；`ReleaseSeckillHold` 在 stock-row lock 下读取全部 ref mappings，不依赖可能被跳过的唯一索引：恰好一条 RELEASED 成功、零 mapping 才释放、active/unknown/重复一律 Conflict。
**Scale/Scope**: 现有 4 Worker 并发、过期 `LIMIT 200`、30s 过期周期、现有 JetStream stream/replay 上限；不改变准入、活动、库存对账或支付渠道。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Spec 是契约**：SPEC-0033 是 change packet，canonical 是 SPEC-0004；Change delta 已显式标 MODIFIED/ADDED；human 未批准前不实现。
- **状态所有权唯一**：Seckill 仅写 qualification；Order 写 order 状态/事件；Inventory 写 stock/mapping；Payment 写 intent。`EXPIRING` 只由过期 Worker claim（lease takeover 仍只由过期 Worker 路径）；`ORDERING` 由 Worker claim/恢复；读路径不产生状态。
- **人类决定**：Spec/ADR-0052/合入/Release 由 human；独立 PRE-REVIEW/CODE-REVIEW；作者不改 AC 状态。
- **接口/数据版本化**：否新增 proto/schema/event；`EXPIRING` 是现有 `status` 的取值，需显式处理未知状态。无迁移。
- **测试真实性**：核心 seam 先红后实现；故障注入、并发（Worker/过期）、race、同 head 两次；真实 Order/Inventory 数据库收敛测试，不用 stub-only 证明。
- **工程边界**：改 seckill worker/expiry/consumer/DLQ/recovery 辅助、Inventory `ReleaseSeckillHold` 的 disposition、相应测试、必要的 cmd wiring、runbook 与跨服务测试；不改 Order/Payment，不做无关重构。

## Project Structure

### Documentation (this feature)

```text
specs/0033-seckill-qualification-recovery/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/qualification-recovery.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md                  # /speckit-tasks (not created by this command)
docs/adr/0052-seckill-qualification-recovery.md
docs/runbooks/seckill-qualification-recovery.md   # operator audit/replay/rollback
```

### Source Code (repository root)

```text
internal/services/seckill/reserve.go       # remove read-time EXPIRED synthesis; stored status remains authoritative
internal/services/seckill/worker.go        # ORDERING claim, InvalidArgument-only failure, defensive legacy FAILED repair
internal/services/seckill/recovery.go      # new helpers: order lookup/projection, payment number read, claim helpers
internal/services/seckill/expiry.go        # EXPIRING claim/60s lease/20s row budget, version fence, Order guard, Inventory cleanup, conditional release
internal/services/seckill/consumer.go      # order.cancelled projection + compensation; new order.paid projection
internal/services/seckill/dlq.go           # replay FAILED→ORDERING/no ISSUED, explicit skip of every other status incl. legacy ISSUED
internal/services/seckill/publish.go       # publish helper with/without admission dedupe id
internal/services/seckill/*_test.go        # updated harness + new real-seam tests
internal/services/inventory/seckill.go     # all-mapping disposition for ReleaseSeckillHold (no proto change)
internal/services/inventory/seckill_release_disposition_integration_test.go  # real-migration mapping/duplicate/unknown tests
internal/integration/seckill_recovery_test.go  # real Order/Inventory/Seckill convergence
cmd/seckill/main.go                        # wire order.paid consumer
internal/platform/metrics/metrics.go       # required stale qualification gauge (AC-09)
Makefile                                   # include new recovery/consumer/DLQ/cross-service suites in CI integration target
docs/seckill-design.md                     # worker/expiry recovery contract note
```

**Structure Decision**: 保持服务内现有文件布局；恢复逻辑放独立 `recovery.go`，不改 Order/Payment；只修改 Inventory `ReleaseSeckillHold` 的现有 RPC disposition，不改其 proto/schema。测试沿用 seckill 与 inventory 包的 MySQL/Redis/NATS harness，并增加 `internal/integration` 的真实服务收敛场景。

## Design

### 1. Qualification states and claims

- 状态：`ISSUED`、`ORDERING`、`ORDERED`、`FAILED`、`EXPIRING`、`EXPIRED`、`CANCELLED`；`EXPIRING` 是过期 Worker 路径的 claim（lease 内单 claim；lease 过期可被新 owner 接管，外部效果幂等、终态条件写入）。读路径返回存储状态，不合成 `EXPIRED`。
- Worker claim：`UPDATE ... SET status='ORDERING', version=version+1 WHERE token_hash=? AND status='ISSUED'`。0 行时读取：`ORDERING` → resume；`ORDERED` 且同确定性订单号 → 幂等 ACK；其他预存在终态/冲突保持冲突处理（`EXPIRING` 不是 Worker 可处理状态）。
- 订单存在性：使用 `id.OrderForSeckill(tokenHash)` 为权威订单号；若已有非空 `order_no` 与确定性号不一致，不信任该值，须按确定性号查 Order，并用 Order 证据修复或冲突/DLQ。调用现有 `Order.GetOrder{OrderNo, UserId}`（提交主库视图）。仅成功读取且 NotFound 作为“无订单”证据；timeout/Unavailable/Internal/查询失败保持不确定。
- 失败语义：只有“Order 创建步骤 `CreateSeckillOrder` 返回 gRPC `InvalidArgument`（现有 Order 合同保证在任何 reservation/order 写入前）+ 随后成功 `GetOrder` NotFound + 仍 `ORDERING`/空 `order_no` + 证据 version 未变”可 `FAILED`（更新条件带 version）；其他创建错误（`NotFound`/`FailedPrecondition`/`AlreadyExists`/`Unavailable`/`Internal`/`Unknown`/超时/断连/读取失败）即使读 Order NotFound 也保持 `ORDERING`。`InvalidArgument` 后 `GetOrder` 若发现既有 Order（legacy/external attempt），不得 `FAILED`，必须持久化确定性 `order_no` 并按 Order 证据投影。Order 成功后的 `CreateIntent`/`markOrdered` 错误（含 NotFound/Forbidden/未知/读取失败）绝不 `FAILED`，保留 `ORDERING` 并 DLQ。同命令并发 Worker 只复用幂等 Order/Payment，不产生 raced `FAILED`；只有检测到 legacy/external 已存在的 `FAILED`+Order 才条件修复为 `ORDERING`/`ORDERED`/`CANCELLED`。`EXPIRED` 不修复。`markOrdered` 只从 `ORDERING`（兼容旧 `ISSUED`）写 `ORDERED`；零行按当前状态判断：同订单 `ORDERED` 成功，已 `CANCELLED` 的已解决命令可按补偿顺序 ACK，其他冲突不进 `FAILED`。

### 2. Worker path

1. Decode/validate；claim/resume（见上）。
2. `CreateSeckillOrder`（现有 token/确定性订单号幂等）。成功：持久化 `order_no` 到 `ORDERING`；若响应状态不是 `PENDING_PAYMENT`，按 Order 状态投影并结束；否则进入 Payment。失败：transient 且未到 MaxDeliver 继续 NAK；到 MaxDeliver 或永久错误时按 research D3 矩阵解析；只有 gRPC `InvalidArgument` + 成功 NotFound + version 证据允许 `FAILED`，其余保持 `ORDERING`。同命令并发成功只复用同一 Order/Payment；若检测到 legacy/external `FAILED`+Order，按 Order 证据防御性修复，不自动修复 `EXPIRED`。
3. `CreateIntent`。成功：`markOrdered`；错误：transient 且未到 MaxDeliver NAK，永久/耗尽后读取 Order：pending → DLQ + `ORDERING`；cancelled → 先幂等补偿 Redis（失败保留 `ORDERING` 并重试/DLQ），成功后才置 `CANCELLED` 并 ACK；paid-like → 投影 `ORDERED`（payment_no 从事件/现有 Payment 读取）并 ACK；读取失败 → DLQ/重试且保持 `ORDERING`。
4. `markOrdered` 错误：transient 且未到 MaxDeliver NAK；否则读取资格/Order，成功/已取消等已解决终态 ACK（`CANCELLED` 先补偿）；仍 pending/异常 → DLQ + `ORDERING`，绝不 `FAILED`/`EXPIRED`。若检测到 legacy/external `FAILED` 与已存在 Order，按 Order 证据防御性修复；新代码不得产生该竞态，`EXPIRED` 不修复。
5. DLQ：拆分“DLQ 写成功后置 `FAILED`（仅 `InvalidArgument` + 成功 NotFound + version 证据）”与“只写 DLQ、保留状态”。保留现有 DLQ 写失败时 NAK/最后一次 requeue 的语义、预算与 AckWait。过期/取消/支付终态不得由 Worker 误释放；legacy/external `FAILED`+Order 的防御性修复不把 `FAILED` 当成功终态，`EXPIRED` 不修复。
- 命令不可变性与 trust boundary：Activity 的 SKU/price 只在 DRAFT 可改；准入、republisher、ReplayDLQ 与 requeue 都使用原始 command/已锁定 activity 字段，不从 payload 重新猜字段。直接修改 NATS/DB/DLQ payload 是 trusted-operator 边界之外的越权事件，Worker 不做自动 payload 比对；runbook 规定 operator 只能 requeue 原始 DLQ command，并要求事故审计。

### 3. Expiry Worker

- 候选：到期 `ISSUED`/`FAILED`，以及超过租约的 `EXPIRING`；`ORDERING` 永不扫描。
- 先 claim：到期的 `ISSUED`/`FAILED` 条件转 `EXPIRING` 并把 `version+1`；读取 claim 后的 `version` 作为本次 fence。`EXPIRING` 重试用 `updated_at` 旧于 lease 的条件刷新并 `version+1`；0 行跳过。
- `EXPIRING` retry lease 固定为 60s；lease 超时后下一次扫描才重试，抢到 lease 的过期 Worker 继续处理。
- 每行处理使用 20s 的独立有界 context（Order/Inventory/Redis/最终 DB 写入全部继承，<60s lease）；任一调用超时/失败/未知都保留 `EXPIRING` 并继续后续行，不得阻塞过期 goroutine。lease 过期允许另一 owner 接管并递增 version；外部 release/补偿幂等，最终状态用 `WHERE status='EXPIRING' AND version=<claim version>` 条件写入。
- 读路径（`reserve.go`/`getQualification`/公开读/ReplayDLQ/Worker zero-row）返回存储 `status`，不得因 `expires_at` 已过合成 `EXPIRED`；过期 Worker 是唯一 `EXPIRED` 写入方。
- 查询 Order（按 order_no/确定性号）：
  - `PENDING_PAYMENT` → 持久化 `order_no`，条件 `EXPIRING→ORDERING`；不 release，也不补偿 Redis；
  - `CANCELLED` → 先更新 `order_no`，执行 Redis 补偿（失败保留 `EXPIRING`），成功后 `EXPIRING→CANCELLED`；不 release Inventory；
  - 已支付/后续状态 → 记录 `order_no`、best-effort Payment 读取 `payment_no`，`EXPIRING→ORDERED`；不 release，也不补偿 Redis；
  - NotFound → 读取 `seckill_activities.id/sku_id`（读取失败/activity 缺失保留 `EXPIRING`），先调用 Inventory `ReleaseSeckillReservation`（确定性 order_no+SKU）清理 orphan reservation/mapping：NotFound 只表示无 reservation，继续下一步；成功表示已释放/本就 RELEASED；Conflict/其他错误保留 `EXPIRING`。随后调用修订后的 `ReleaseSeckillHold`：在 stock-row lock 下用不带 `LIMIT` 的查询读取 `(activity_id, ref_no)` 全部 mapping；只有恰好一条 `RELEASED` 才成功 no-op，零 mapping 才按 ledger 幂等释放 hold；任一 `HELD`/`CONFIRMED`/未知状态，或多于一条 mapping（即使全部 `RELEASED`），都返回 Conflict 且不移动 stock/ledger/mapping（不能用 RELEASE_HOLD ledger 绕过），保留 `EXPIRING`。两步都成功后才执行 Redis 补偿（错误保留 `EXPIRING`），全部成功才以 version fence 写 `EXPIRING→EXPIRED`；mapping-without-reservation、重复 mapping、unknown 状态都不能静默过期；
  - 读取失败/未知状态 → 保留 `EXPIRING`，不 release/补偿，记录并等下一轮。
- 所有外部动作都幂等；`EXPIRING` lease 过期允许 takeover，外部释放/补偿按 token/ref 幂等、终态只从 `EXPIRING` + captured version 条件写入。任何 `EXPIRED` 必须在 Inventory 新 disposition 确认无 active mapping/hold 已释放 + Redis 补偿成功后才写入；`CANCELLED` 必须在 Redis 补偿成功后写入。

### 4. Event projections

- **`shop.order.paid.v1`**（新增 consumer，durable `seckill-order-paid`）：只按已持久化 `order_no` 匹配；`ISSUED`/`ORDERING`/`FAILED` 可条件置 `ORDERED` 并仅在存储 `payment_no` 为空时写事件 `payment_no`（不覆盖非空证据）；已 `ORDERED` 任何重投为真 no-op（不改状态/`payment_no`/version/`updated_at`）；`EXPIRED`/`CANCELLED`/`EXPIRING` 不覆盖；不同 `payment_no` 只记录告警，不回退；不写库存/Redis；空 `order_no` 不猜。
- **`shop.order.cancelled.v1`**（现有 consumer 扩展）：按 `order_no` 找资格；`EXPIRED`/`EXPIRING` 不覆盖；其他非终态先幂等执行 `compensate`（返回 error 让 durable consumer 重试），补偿成功后再条件置 `CANCELLED`；资格已 `CANCELLED` 时仍重试补偿但不改写状态；不调用 Inventory。
- 两者使用现有 `internal/platform/consumer`（持久化、重试、DLQ、per-message 边界），不走裸 NATS。严格按已持久化 `order_no` 匹配，不按 user/activity 猜测；`ORDERING`+空 `order_no` 是 Worker 重投/DLQ replay/operator 审计的责任，不是事件投影的责任。
- `cmd/seckill/main.go` 启动 paid consumer；保留现有 cancelled consumer。

### 5. DLQ replay and publish helper

- `ReplayDLQ`：
  - 只接受 `FAILED`/`ORDERING`。`FAILED` → 条件 `FAILED→ORDERING`（不是 `ISSUED`；0 行重新读取，不误改；version/状态条件）；`ORDERING` 保持。跳过所有其他状态，包括 `ISSUED`（legacy）、`ORDERED`、`CANCELLED`、`EXPIRED`、`EXPIRING` 和未知状态：0 publish、0 状态/version 变化、DLQ 保留。
  - 以新请求发布，**不复用** 原始 admission 的 `Nats-Msg-Id=tokenHash`；否则去重窗口可能让 replay 成功但无投递。
- 先写 `ORDERING` 再发布；发布失败时行保持 `ORDERING`、DLQ 保留，下一次 replay 仍接受 `ORDERING` 并重试；发布成功后才删除 DLQ 消息；删除失败/发布失败保留并报告。新代码不产生 `ISSUED` 中间态；legacy `ISSUED`+DLQ 不重放，保留给历史审计/runbook。
- `publishQualification` 的稳定去重 id 仅用于 admission/republisher；增加无 dedupe id 的发布入口供 replay/人工 requeue 使用。requeueCommand 现有无 id 语义保持。
- 不改变 DLQ 失败时的 NAK/最后一次 requeue 重试策略；DLQ 消息格式、subject、limit 保持。

### 6. Observability and operator path

- 在过期循环刷新/暴露卡住状态指标 `mall_seckill_qualification_stale{status=...,order_no_present=...}`：`ORDERING` 超过 5 分钟、`EXPIRING` 超过 2 分钟即计为 stale；`ORDERING`/`EXPIRING` 必须能区分有/无 `order_no`（或提供等价 runbook 查询）；只观测，不自动释放，不 ACK。
- `docs/runbooks/seckill-qualification-recovery.md`：只读审计/查询需覆盖 legacy `EXPIRED`+order、legacy `CANCELLED`（补偿证据不足）、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order（含 mapping-without-reservation、重复 `(activity_id, ref_no)` mapping、未知 mapping 状态、`uk_seckill_order_ref` 是否存在的解释）；提供 `ORDERING`+空 `order_no` 的确定性订单号查询与人工修复/重放步骤、DLQ replay、发布前排空完整 seckill 二进制（worker/expiry/consumer）并确认旧 `CreateSeckillOrder` RPC quiesce、Inventory 先于新 seckill 的部署顺序、回滚前处理 `ORDERING`/`EXPIRING`；明确 operator 只能 requeue 原始 DLQ command，不得编辑 payload，NATS/DB/DLQ 直接篡改是 trusted-operator trust boundary 之外的事件。每个候选的 accept/repair 决定进入 Release evidence，不自动复活/释放。
- 现有 `GetQualification` 暴露状态/订单号/支付号；读路径返回存储状态，不合成 `EXPIRED`；不新增对外 RPC。

### 7. Tests

- **Worker real seam**（现有 harness 扩展）：真实 gRPC Order 增加 `GetOrder`（NotFound/已存在/终态/内部错误）、真实 gRPC Payment 增加 `ListOrderIntents`（无/已捕获）；真实 Order/Inventory 合同测试证明 invalid request 的 `InvalidArgument` 发生在任何 reservation/order 写入前且不能与成功提交共存，valid request 经真实 Inventory 不会得到 `InvalidArgument`；覆盖 claim、order_no 持久化、order RPC 已提交/未提交、只有 `InvalidArgument` + NotFound + version 可 `FAILED`（其他创建错误不可）、`InvalidArgument` 但 GetOrder found 时按 Order 证据持久化/投影而不 `FAILED`、CreateIntent/markOrdered 后 NotFound 不得 `FAILED`、同命令并发仅一个幂等 Order/Payment、legacy/external `FAILED`+Order 防御性修复、`EXPIRED`+Order 不修复、Payment 永久失败、markOrdered 失败、终态解析、DLQ 状态/ACK 矩阵、重启恢复。新增 post-admission immutability 测试：活动 SKU/price 仅在 `DRAFT` 状态可改，准入/republisher/ReplayDLQ/requeue 使用一致的原始 command 字段；operator 篡改被记录为 trust boundary 外事件。
- **更新既有测试预期**：`ORDERING` 成为真实状态；transient 耗尽且订单存在性未知时保持 `ORDERING`+DLQ（不再 `FAILED`）；DLQ 写失败测试中状态为 `ORDERING`。点名更新 `TestSeckillWorkerMarkOrderedFailureRetriesInsteadOfAck`（ORDERING）、`TestSeckillWorkerRemoteInternalErrorRetries`（ORDERING/version+1）、`TestSeckillWorkerDLQPublishFailureDoesNotTerm`（ORDERING before/after DLQ）、`TestSeckillWorkerDLQReplayRoundTrip`（以 InvalidArgument/seed FAILED 驱动，`FAILED→ORDERING`，不再 `ISSUED`）、`TestSeckillWorkerLastDeliveryDLQFailureRequeues`（ORDERING）、`TestSeckillWorkerRemoteInternalExhaustsRetries`（ORDERING）；保留 `TestSeckillWorkerRemotePermanentErrorDoesNotRetry`（InvalidArgument→FAILED）和 CANCELLED 冲突负例。不得降低原 ACK/NAK/DLQ 断言。
- **Expiry + Inventory**: 真实 MySQL/Redis + controlled Order/Inventory，Inventory 测试使用真实 migration chain（含 `uk_seckill_order_ref`；重复用例另用无该 index 的 fixture 模拟迁移被跳过）：到期 claim、60s lease、claim version fence、20s 单行预算、lease 过期 takeover、Order PENDING/CANCELLED/paid/NotFound/read error、阻塞调用不阻塞后续行且保留 `EXPIRING`、Worker/Expiry 不创建订单。Inventory `ReleaseSeckillHold` 在 stock-row lock 下读全部 ref mappings：恰好一条 RELEASED → 成功 no-op；active HELD/CONFIRMED → Conflict（即使存在 RELEASE_HOLD ledger）；未知状态 → Conflict；任意重复 mapping（含全部 RELEASED）→ Conflict/0 stock movement；零 mapping → 释放并写 ledger。正常无订单只 NotFound reservation 后释放 hold→补偿→`EXPIRED`；orphan reservation+mapping 释放一次；mapping-without-reservation / 反向 torn 均不静默 `EXPIRED`；pending/paid 不补偿、`CANCELLED` 先幂等补偿 Redis 成功后才记状态；`ORDERING` 不被扫描；batch 非首项负例。
- **Consumers**: 真实 NATS+MySQL：paid/cancelled 幂等、乱序/重复、终态保护、cancelled 补偿重试、paid payment_no；Inventory 不被 Seckill 直接改。
- **DLQ**: real JetStream：FAILED→ORDERING（不产生 ISSUED）、ORDERING 保持、publish 失败保留 ORDERING+DLQ 并可再次 replay、EXPIRING/终态/legacy ISSUED 全部跳过（0 publish/0 状态变化，DLQ 保留）、fresh publish 不被 dedupe、删除时机、worker 重放后收敛、batch 非首项负例。
- **Cross-service convergence**: `internal/integration/seckill_recovery_test.go` 使用真实 Order/Inventory DB+service、可丢弃 Seckill DB、真实 NATS/outbox；Payment 为真实 gRPC 边界，永久失败在服务端注入，成功/paid 路径尽量使用真实 Payment。运行 `Order.RunExpiry`、Seckill expiry、Worker（可重启），断言 Order `CANCELLED`/paid、Inventory reservation/mapping released、qualification 终态、Redis 镜像补偿恰好一次、新协议行无有订单的 `FAILED`/`EXPIRED`、无重复订单/意图/释放；legacy `FAILED`+Order 可修复、legacy `EXPIRED`+Order 不复活；paid 路径用真实 `order.paid` 事件投影。顺序执行，真实 seam 两次同 head + `-race`。
- **Observability**: stale gauge/scan test（含 order_no_present 区分、>5m/>2m）；runbook 的审计只读查询由人工/脚本验证；历史审计结果进入 Release。
- 核心 seams T008–T029 先红后实现；T031 是 post-implementation 的真实跨服务最终验证，不冒充 red-first。`go vet`、`gofmt`、`git diff --check`；既有 worker/expiry/reconcile 回归；新测试接入 CI（Makefile 过滤/测试目标与 `TEST_REQUIRE_INTEGRATION=1`）。

### 8. Rollout / rollback

- 无 schema/proto migration。`EXPIRING` 是现有 `status` 的新取值；旧版本不识别它，旧 cancel consumer 不补偿 Redis，因此 **完整 seckill 二进制（Worker、expiry、cancelled consumer）不允许旧新版本并发**。发布前排空/缩容整个 seckill 服务（或停止其工作 goroutine），确认旧 `CreateSeckillOrder` RPC 已 quiesce 后再启用新版本；不建议 mixed-version rolling。Inventory 的 `ReleaseSeckillHold` disposition 必须先于新 seckill 上线；新 seckill 运行期间不得回滚到旧 Inventory（旧 no-op 会让 expiry 误判释放）。
- 发布前在 release 目标库做只读审计：legacy `EXPIRED`+order、legacy `CANCELLED`（Redis 补偿证据不足）、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order、重复 `(activity_id, ref_no)` mapping、未知 mapping 状态，并核对 `uk_seckill_order_ref` 是否存在；`uk` 不存在时新 disposition 仍靠全量读取 fail closed。精确候选集/查询/pass-accept 判据在 runbook，逐候选由 human/operator 接受或修复并记录在 Release evidence，不在测试库代替生产审计，不自动复活/释放。
- 回滚前处理/确认 `ORDERING`/`EXPIRING` 行已收敛；旧过期/Worker/consumer 不识别新状态且不补偿 Redis；回滚前不能有 pending `EXPIRING`/未补偿取消。先停新 seckill 并处理这些行，再回滚 Inventory；新 seckill 运行期间禁止回滚 Inventory 的 disposition。Order/Inventory 已完成的业务事实不回滚；不删除审计证据。
- 不触及 per_user_limit、支付渠道、WAF、HA、库存对账策略。
- Release merge（human）：作者准备 SPEC-0004 §3.3/§3.4 的 delta merge、SPEC-0028 §3.3/INV-AC-11 的 disposition merge（含更新 canonical 中 `ReleaseSeckillReservation` 仅由 Order 调用的陈述）、重复 mapping/`uk_seckill_order_ref` 审计结果，以及受影响 AC（AC-SECK-08/09/10/12 和 INV-AC-11）的 historical/superseded 映射与 `supersedes` 指针提案；human 审核并写 Release record，更新 `specs/README.md`。作者不自行改 AC 状态或写 Release。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：[ADR-0052](../../docs/adr/0052-seckill-qualification-recovery.md)（PROPOSED）记录状态归属、`EXPIRING`、事件投影、DLQ 与回滚；ADR-0017/0044 的 Inventory 权威、Redis fail-closed、对账边界保持；Seckill 不得写 Inventory/Order 数据库。
- **状态所有权 / 异常恢复**：每个状态只有一个写入方；`ORDERING`/`EXPIRING` 的 claim 使用条件更新；`EXPIRING` 终态使用 claim version fence；外部 RPC 不在 DB 事务内长期持有；所有 release/补偿/replay 幂等；Order/读取失败 fail-closed；已终态不复活。
- **新增硬化**：读路径不合成状态；Worker `FAILED` 只由 `InvalidArgument` + NotFound + 证据/版本写入，其他错误保持 `ORDERING`，`InvalidArgument` 但 GetOrder found 时按 Order 证据收敛；仅 legacy/external `FAILED`+Order 防御性修复；`EXPIRED` 不修复；`ReplayDLQ` 只接受 `FAILED`/`ORDERING` 并显式跳过 legacy `ISSUED`；`order.paid` 对已 `ORDERED` 真 no-op；Inventory 新 disposition 对 active/unknown/重复 mapping fail closed，不依赖条件唯一索引；过期为每行有界预算并处理 orphan mapping；命令不可变性有 DRAFT-only/原始 payload 测试和 trusted-operator runbook 边界；批量扫描/历史审计/CI 接入有专门测试。
- **测试**：真实依赖、红 seam、负例（错误分类/状态不变/0 副作用）、并发/race、同 head 两次；不能以 stub-only 或 unit-only 代替跨服务收敛。
- **范围**：改 seckill 恢复路径、Inventory `ReleaseSeckillHold` disposition、必要 cmd/metrics、测试/runbook；不重构 Order/Payment，不改 Inventory 其他行为；不新增 schema/proto/事件；不做 `per_user_limit` 或支付渠道变更。

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| 新增 `EXPIRING` 过渡状态 | 过期释放与 Worker 创建订单必须互斥；崩溃后需可重试而不破坏订单 | 行锁/长事务跨 RPC 会阻塞 Worker、占用连接且难以恢复部分成功；release 后再条件更新仍有竞态。 |
| 失败路径增加 `GetOrder`/Payment 读取 | 本地 `order_no` 不能证明 Order 不存在；Order 状态是唯一权威 | 用 `order_no` 为空或 Inventory mapping 推断会把已提交订单误判为失败；映射在订单提交前已存在。 |
| 修改 Inventory `ReleaseSeckillHold` disposition | 现有 mapping no-op 无法区分“已释放”和“active mapping/torn mapping”，过期路径无法安全确认；唯一 ref key 可能因历史重复被迁移跳过 | 新增 read RPC/schema 需要新 proto 和更大迁移；仅凭 `ReleaseSeckillReservation` NotFound 会漏掉 mapping-without-reservation；只信任 `uk_seckill_order_ref` 会在历史重复时误判；接受 no-op 会把库存仍在订单侧的行误置 `EXPIRED`。 |

## Dependencies / Out of scope

- 依赖：Order 现有幂等与 `GetOrder`、`order.paid`/`order.cancelled`；Payment 现有 `ListOrderIntents`/`CreateIntent` 幂等；Inventory `ReleaseSeckillHold` 新 disposition 与既有 `ReleaseSeckillReservation`；MySQL/Redis/NATS 现有配置。
- 不在本 change：给 `CreateSeckillReservation` 增加 RELEASE_HOLD ledger guard（跨服务 fence 由 `EXPIRING`/确定分类/旧 RPC drain-quiesce 提供，后续如需 Inventory 自足防线另开 change）、`per_user_limit=1` 合同校验、真实支付渠道/回调、WAF/waiting room、自动扩缩容、生产 HA 演练、Redis `Redis<available` 自动上调、已终态历史自动复活。已知 residual：Redis key 过期后晚到补偿可能 no-op；consumer DLQ 无自动 replay 路径；Order 未来若改为副本读，本协议的 NotFound 证据需重新设计。
