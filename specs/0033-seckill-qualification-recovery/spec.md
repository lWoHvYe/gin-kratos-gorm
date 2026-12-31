---
id: SPEC-0033
title: Seckill 资格与订单归属恢复协议
status: approved
version: 1.0.0
updated_at: 2026-12-29
owner: lead
approved_by: human
approved_at: 2026-12-29
change_id: SECKILL-ORDER-RECOVERY-01
domain: seckill
supersedes: []
superseded_by: null
adr: [0052]
---

# Feature Specification: Seckill 资格与订单归属恢复协议

**Feature Branch**: `0033-seckill-qualification-recovery`
**Created**: 2026-12-29
**Status**: Approved 1.0.0（human 2026-12-29；merged 2026-12-30 Release `SECKILL-ORDER-RECOVERY-01-R1`；release-target audit waived by human）
**Input**: 2026-12-29 对 `c62b42a` 的复查指出：订单创建成功后、`CreateIntent` 永久失败或 `markOrdered` 失败时，Seckill 资格仍是 `FAILED` 且 `order_no` 为空；资格过期随后补偿 Redis 并置 `EXPIRED`，但 Inventory 已存在订单映射、Order 中存在待支付订单。报告建议提前持久化订单号并建立恢复协议。本 change 将该问题收敛为一份可审查的 canonical delta：订单存在后资格由订单生命周期收敛；只有确认没有订单时才允许失败/过期；并在 Worker、过期、事件、replay 与历史审计之间定义可验证的恢复所有权。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0004](../0004-seckill/spec.md) §3.2 | 资格读取返回存储的 `status`；不得因 `expires_at` 已过在读路径合成 `EXPIRED`；只有过期 Worker 在确认无订单且 release+Redis 补偿成功后写入 `EXPIRED` | pending merge |
| MODIFIED | SPEC-0004 §3.3 / AC-SECK-09 | Worker 在首次 Order RPC 前 claim `ORDERING`；订单成功后、支付准备前持久化 `order_no`；存在订单后不再置 `FAILED`/`EXPIRED`；只有 Order 创建阶段 `CreateSeckillOrder` 返回 gRPC `InvalidArgument`（现有 Order 合同保证发生在任何 reservation/order 写入前），随后成功 `GetOrder` NotFound，且仍是 `ORDERING`+空 `order_no`+证据 version 未变时才允许 `FAILED`；其余创建错误（含 NotFound/FailedPrecondition/AlreadyExists/Unavailable/Internal/Unknown/超时）保持 `ORDERING`；并发 Worker 只复用幂等 Order/Payment，不把新代码写入的 `FAILED` 与在途 Order 共存；仅防御性修复已发现的 legacy/external `FAILED`+Order；`EXPIRED` 终态不自动修复；终态 `CANCELLED` 先补偿 Redis 再记状态/ACK；Worker/过期使用有界调用预算和 version fence | pending merge；旧 AC-SECK-09 的失败归属与终态细则由本 change 的 SECK-REC-01..03、08 修订 |
| MODIFIED | SPEC-0004 §3.4 / AC-SECK-08 | 过期以 `EXPIRING`（`updated_at` 60s 租约、`version` claim fence，单行处理预算小于租约）取得处理权；`ORDERING` 永不扫描；先读 Order，按 pending→`ORDERING`、cancelled→`CANCELLED`+幂等 Redis 补偿、paid-like→`ORDERED` 收敛；pending/paid 不补偿 Redis；无订单时才按 Inventory 新 disposition 清理 hold/orphan mapping 并释放，随后 Redis 补偿，才允许 `EXPIRED`；lease 过期允许新 owner 接管，外部效果幂等且终态条件更新 | pending merge |
| MODIFIED | [SPEC-0028](../0028-inventory/spec.md) §3.3 / INV-AC-11 | `ReleaseSeckillHold` 在 stock-row lock 下读取 `(activity_id, ref_no)` 的**全部** mapping（不用 `LIMIT 1`，不依赖可能被跳过的 `uk_seckill_order_ref`）：恰好一条 `RELEASED` → 成功 no-op；零行 → 按 ledger 幂等释放 hold；任一 `HELD`/`CONFIRMED`/未知状态，或多于一条 mapping（即使全部 `RELEASED`）→ Conflict（gRPC `AlreadyExists`）且 0 stock/ledger/mapping 变化。`ReleaseSeckillReservation` 的 NotFound 只表示无 reservation，随后仍由 `ReleaseSeckillHold` 证明无 active mapping。发布目标审计必须核对 `uk_seckill_order_ref` 与重复 ref mapping | pending merge；由 SECK-REC-05 的 Inventory/expiry 测试验证；Release 审计列入重复/未知 mapping 候选 |
| MODIFIED | SPEC-0004 §3.4 / AC-SECK-10 | `order.cancelled` 对所有非终态且订单号匹配的资格（`EXPIRING` 除外）投影 `CANCELLED`；先幂等补偿 Redis 成功后才记状态；已 `CANCELLED` 的重投仍重试补偿但不改状态；没有持久化 `order_no` 的资格不被事件猜测；Inventory 库存释放仍归 Inventory consumer | pending merge |
| MODIFIED | SPEC-0004 §3.4 / AC-SECK-12 | `ReplayDLQ` 接受 `FAILED` 与 `ORDERING`：`FAILED` 条件置 `ORDERING`（不再经过 `ISSUED`），`ORDERING` 保持；`EXPIRED`/`CANCELLED`/`EXPIRING` 跳过；重发使用全新请求且不得被原始 admit 的 `Nats-Msg-Id` 去重吞掉；publish 失败保留 `ORDERING`+DLQ，下一次 replay 可重试；发布成功才删除 DLQ 消息 | pending merge |
| ADDED | SPEC-0004 §3.4（新增订单归属投影） | 消费现有 `shop.order.paid.v1`，仅按已持久化的 `order_no` 匹配非终态资格；幂等投影 `ORDERED`+`payment_no`，已 `ORDERED` 的任何重投均为 no-op（不改状态/`payment_no`/version/`updated_at`），不回退 `payment_no` | 新 SECK-REC-04；Release 时写入 canonical |
| ADDED | SPEC-0004 验收表 | 新增 SECK-REC-01..10，覆盖 ORDERING、确定 `InvalidArgument` 失败、防御性 legacy `FAILED` 修复、`EXPIRED` 终态、过期/租约/孤儿映射、取消补偿、paid 投影、DLQ replay、可观测性与历史审计 | 新 AC 均为未验证，审查者后填 |

本 change 不新增独立 canonical；`SPEC-0004` 仍是 seckill 的唯一长期权威，`SPEC-0028` 仍是 inventory 的唯一长期权威。以上“pending merge”在 human 批准并 Release 前不是现行 canonical 行为。

## Clarifications

### Session 2026-12-29（作者建议，随 Draft 交 human 决定）

- Q: `ORDERING` 会被资格过期 Worker 释放或补偿吗？ → A: 在保持 `ORDERING` 时不会；订单权威判定 `CANCELLED` 后按取消投影先补偿 Redis、成功后才记 `CANCELLED`，Inventory 仍不释放。
- Q: 资格过期与 Worker 并发时谁处理？ → A: 过期方以内部 `EXPIRING` 条件 claim，`updated_at` 作为 60s 租约，claim 后的 `version` 作为终态 fence；`ORDERING` 永不进入过期扫描。每条过期处理有小于 60s 的有界预算；超时/失败保持 `EXPIRING`。租约过期允许另一个过期 Worker 接管并递增 version，外部 release/Redis 补偿幂等；终态只从 `status='EXPIRING' AND version=<claim version>` 条件写入，旧 owner 的迟到写入不能覆盖 takeover。
- Q: 订单已存在、支付意图创建永久失败时资格是什么？ → A: 保持 `ORDERING`，命令进 DLQ；不得置 `FAILED` 或由资格过期置 `EXPIRED`。Order 过期/取消或支付成功事件收敛。
- Q: Order RPC 超时/断连/读取失败时？ → A: 保持 `ORDERING`，重试或 DLQ。只有 Order 创建阶段 `CreateSeckillOrder` 返回 gRPC `InvalidArgument`（现有 Order 合同保证发生在任何 reservation/order 写入前），随后成功 `GetOrder` NotFound，且仍是 `ORDERING`+空 `order_no`+证据 version 未变时才可置 `FAILED`。`NotFound`/`FailedPrecondition`/`AlreadyExists`/`Unavailable`/`Internal`/`Unknown`/超时等即使 `GetOrder` 暂时 NotFound 也不能置 `FAILED`。Order 成功之后（`CreateIntent`/`markOrdered` 等）任何错误，包括 NotFound/Forbidden/未知/读取失败，都不得置 `FAILED`。
- Q: 两个 Worker 同时恢复同一 `ORDERING` 怎么办？ → A: 所有外部调用保持幂等；同一命令的 gRPC `InvalidArgument` 与成功提交不可能共存（由真实 Order 合同测试证明），并发 Worker 只复用同一幂等 Order/Payment。`FAILED` 写入必须条件校验 version/状态/空 `order_no`；对已存在的 legacy/external `FAILED`+Order 只做防御性修复到 `ORDERING`/`ORDERED`/`CANCELLED`；`EXPIRED` 不修复，终态走审计。
- Q: 事件能否修复还没有 `order_no` 的资格？ → A: 不能。`order.paid`/`order.cancelled` 只按已持久化 `order_no` 匹配；`ORDERING` 且 `order_no` 为空由 Worker 重投/DLQ replay 或操作员按确定性订单号审计修复，过期不扫描 `ORDERING`，事件不按 user/activity 猜。
- Q: 是否增加 `shop.order.paid.v1` 投影？ → A: 是。仅匹配已持久化 `order_no` 的非终态资格；已 `ORDERED` 的任何重投均为 no-op（不改状态/`payment_no`/version/`updated_at`），不回退已有 `payment_no`；支付成功事件携带的 `payment_no` 不覆盖已有非空证据，冲突只记录告警。
- Q: `order.cancelled` 已 `CANCELLED` 的重复事件还要补偿吗？ → A: 要。重投仍重试 token 幂等 Redis 补偿但不改状态；补偿失败不记录新的 `CANCELLED`、让 durable consumer 重试。Inventory 仍只由 Inventory consumer 释放。
- Q: DLQ replay 的中间状态？ → A: `FAILED` 先条件置 `ORDERING`（不是 `ISSUED`），`ORDERING` 保持；publish 失败时保留 `ORDERING`+DLQ，下一次 replay 可再次处理；成功发布后才删除 DLQ。终态/`EXPIRING` 跳过；旧代码留下的 `ISSUED`+DLQ 由历史审计/runbook 处理，新代码不再产生。
- Q: Inventory `ReleaseSeckillHold` 在 mapping 存在时 no-op，怎么证明释放？ → A: 修改现有 Inventory `ReleaseSeckillHold` 的 disposition（不改 proto/schema）：在 stock-row lock 下读取该 `(activity_id, ref_no)` 的全部 mapping，不依赖可能被历史重复跳过的唯一索引。恰好一条 `RELEASED` → 成功 no-op；零 mapping → 按 ledger 幂等释放 hold；任一 `HELD`/`CONFIRMED`/未知状态，或多于一条 mapping（即使全 `RELEASED`）→ Conflict（gRPC `AlreadyExists`）且不移动库存。过期无订单路径先以 `ReleaseSeckillReservation`（确定性 order_no+`seckill_activities.id/sku_id`）清理 reservation/mapping，NotFound 表示无 reservation，随后仍调用 `ReleaseSeckillHold` 证明无 active 且无歧义 mapping；成功后才 Redis 补偿，再以 claim version 条件写 `EXPIRED`。mapping-without-reservation、重复 mapping 或未知状态会保持 `EXPIRING`，不会静默过期。
- Q: 存量历史怎么处理？ → A: 发布前排空/替换完整 seckill 二进制（Worker、expiry、consumer 不能用旧版本混合处理）；在 release 目标库只读审计 legacy `EXPIRED`+order、legacy `CANCELLED`（补偿证据不足）、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order；每个候选由 human/operator 接受或修复并记录，不自动复活终态。
- Q: DLQ replay 会被 `Nats-Msg-Id` 去重吞掉吗？ → A: 不能。replay 重发使用全新请求、不复用 admission 的稳定去重 id；Worker 幂等允许 fresh duplicate。
- Q: 取消后的 Redis 准入镜像补偿顺序？ → A: 先 token 幂等补偿，成功后才记 `CANCELLED`/ACK；失败保留 `ORDERING`/`EXPIRING` 可重试；已 `CANCELLED` 的重投仍重试补偿但不改状态。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 订单已创建但支付准备失败，资格不再错误过期 (Priority: P1)

顾客抢到资格，Worker 创建了订单和 Inventory 映射；支付意图创建因永久错误失败。资格必须保留订单归属状态，不能被当作“无订单失败”而在下一次过期扫描时置 `EXPIRED`、放大 Redis 可售量或让订单取消事件找不到它。订单最终取消后，资格和库存都按订单生命周期收敛。

**Independent Test**: 真实 MySQL+JetStream Worker seam 创建订单后让 `CreateIntent` 永久失败，运行资格过期 Worker 和 Order 过期 Worker，重启 Worker；断言资格为 `ORDERING` 后最终 `CANCELLED`，Order 为 `CANCELLED`，Inventory 预留已释放，期间没有 `EXPIRED`/二次释放/重复订单；若 Order 已支付，`order.paid` 投影到 `ORDERED`。另用 expired `ISSUED` 读取断言存储状态不被读路径伪造成 `EXPIRED`。

**Acceptance Scenarios**:

1. **Given** Worker 已创建订单、持久化 `order_no`，`CreateIntent` 永久失败，**When** `expires_at` 已过且资格过期 Worker 运行，**Then** 该资格保持 `ORDERING`（不置 `FAILED`/`EXPIRED`，不 release/compensate，DLQ 有命令）；Order/Inventory 状态不被 Seckill 直接改动。
2. **Given** 上述订单随后被 Order 过期 Worker 取消，**When** `order.cancelled` 投影完成，**Then** 资格为 `CANCELLED`、Inventory 释放且只释放一次；Seckill 的 Redis 准入镜像在状态记录前按取消投影幂等恢复。
3. **Given** 资格在订单创建后被置 `ORDERED` 前 Worker 崩溃，`CreateIntent` 已成功，**When** Worker 重启并重投，**Then** 既有 Order/Payment 被幂等复用，资格最终 `ORDERED`；若支付已完成而 Worker 无法再处理，`order.paid` 在 `order_no` 已持久化时仍将资格置 `ORDERED`。
4. **Given** 一个 `ISSUED` 资格已过 `expires_at` 但过期 Worker 尚未成功 claim，**When** 通过 `GetQualification`/ReplayDLQ/Worker 读取，**Then** 看到存储的 `ISSUED`（不得伪造成 `EXPIRED`），过期 Worker 仍可 claim 后转为 `EXPIRING`；只有成功完成无订单/释放/补偿的过期 Worker 才能写 `EXPIRED`。

### User Story 2 - 订单结果不确定时不误判失败 (Priority: P1)

调用 Order 的过程中发生超时、断连或 Order 内部错误，Worker 无法确定订单是否已创建。系统必须先把资格保留在 `ORDERING`，通过确定性订单号解析结果；只有 Order 创建 RPC 在写入任何 reservation/order 之前返回 gRPC `InvalidArgument`、随后 `GetOrder` 又成功 NotFound 时才能进入 `FAILED`，不能因为超时或状态依赖错误就释放库存。新代码的该确定错误不能与同一命令的成功提交共存。

**Independent Test**: 用真实 Order 服务和 Inventory 边界证明 `InvalidArgument` 发生在任何写入前，且同一请求不能同时成功提交；用真实 gRPC 边界让 Order 创建调用不可用/超时后恢复，分别覆盖“订单实际已提交”和“订单实际未提交”两条；两个 handler 并发只产生一个幂等订单/意图，不产生 raced `FAILED`；对已存在的 legacy/external `FAILED`+Order 可防御性修复，`EXPIRED`+Order 不自动修复。无法确认时保持 `ORDERING`、不释放库存。

**Acceptance Scenarios**:

1. **Given** 一个 `ISSUED` 资格，**When** Worker 调用 Order 前记录到 `ORDERING`，将 Order RPC 断连并在服务端已提交订单，**Then** Worker 后续按确定性订单号取回订单、持久化 `order_no`，不创建第二个订单，不把资格置 `FAILED`/`EXPIRED`。
2. **Given** Order 持续不可用，Worker 达到 MaxDeliver，**When** 无法确定是否已创建订单，**Then** 命令进 DLQ，资格保持 `ORDERING`，不 release/compensate；`maxDeliver` 之后的 Operator replay 可以恢复处理。
3. **Given** Order 创建阶段 `CreateSeckillOrder` 返回 gRPC `InvalidArgument` 且随后成功读取 NotFound，**When** 资格仍是 `ORDERING`+空 `order_no` 且证据 version 未变，**Then** 资格可置 `FAILED`+DLQ；`NotFound`/`FailedPrecondition`/`AlreadyExists`/`Unavailable`/`Internal`/`Unknown`/超时等其他错误即使读取 NotFound 也不得写 `FAILED`；若 version 已变/已进入其他状态，重新读取并收敛。
4. **Given** 已存在但非新代码产生的 legacy/external `FAILED` 资格而 Order 实际存在，**When** 新 Worker/过期路径观察到 Order 证据，**Then** 可条件修复为 `ORDERING`/`ORDERED`/`CANCELLED`；已终态 `EXPIRED`+Order 不自动修复，进入审计。
5. **Given** Order 创建已成功，之后 `CreateIntent`/`markOrdered` 返回任何错误（含 NotFound/Forbidden/未知/读取失败），**Then** 资格不得置 `FAILED`，保持 `ORDERING` 并按 Order 生命周期收敛。

### User Story 3 - 已持久化订单号的支付成功与取消事件可以修复资格 (Priority: P1)

Worker 可能无法写入最终 `ORDERED`。只要 `order_no` 已持久化，Order 的 `order.paid` 与 `order.cancelled` 事件必须能把匹配的非终态资格投影到正确状态，并且不重复释放库存。没有 `order_no` 的 `ORDERING` 行不靠事件猜测，由 Worker 重投/DLQ replay/操作员确定性订单号审计负责。

**Independent Test**: 在真实 MySQL+JetStream 上分别发布 `order.paid` 与 `order.cancelled`，用匹配/不匹配 `order_no`、`order_no` 为空、已终态资格、重复事件和乱序事件验证状态；断言重复/已 `ORDERED` 事件不重写、终态不被覆盖，支付事件不改库存，取消事件不触发第二次库存释放。

**Acceptance Scenarios**:

1. **Given** 资格 `ORDERING` 且 `order_no` 已持久化，**When** 收到同一订单的 `order.paid`，**Then** 资格变 `ORDERED` 并记录事件中的 `payment_no`；重复事件/已是 `ORDERED` 时保持状态、`payment_no` 和 version 不变；不修改 Order/Inventory。
2. **Given** 资格为非终态且 `order_no` 匹配，**When** 收到 `order.cancelled`，**Then** 先幂等补偿 Redis（失败则返回重试且不改终态），成功后再置 `CANCELLED`；若资格已是 `CANCELLED`，重投仍重试补偿但不改状态；`EXPIRED`/`EXPIRING` 不被覆盖；Inventory release 仍只由 Inventory consumer 执行。
3. **Given** 资格 `ORDERING` 且 `order_no` 为空，**When** `order.paid`/`order.cancelled` 到达，**Then** 不匹配、不改写、不按 user/activity 猜测；Worker 重投、DLQ replay 或操作员按确定性订单号恢复该行。
4. **Given** 订单号不匹配或资格没有 `order_no`，**When** 投影事件到达，**Then** 只记录/告警，不修改任何资格。

### User Story 4 - 操作员可以安全重放，历史拆分可被识别 (Priority: P2)

操作员可以把 `FAILED`/`ORDERING` 命令安全 replay；replay 不产生新的 `ISSUED` 中间态，失败仍可重试；终态不会被复活。发布前审计旧 `EXPIRED`/`CANCELLED`/`ISSUED`+DLQ 与 Inventory orphan mapping，逐候选由 human 接受或修复。

**Independent Test**: 对 `FAILED`、`ORDERING`、`ORDERED`、`CANCELLED`、`EXPIRED`、`EXPIRING` 分别调用 ReplayDLQ；断言只有 `FAILED`/`ORDERING` 被处理，`FAILED` 变 `ORDERING`，`ORDERING` 保持；publish 失败后 DLQ 仍在、行仍可重试；终态/`EXPIRING` 跳过。发布前在 release 目标执行只读审计并记录每个候选的接受/修复决定。

**Acceptance Scenarios**:

1. **Given** `FAILED` 资格有 DLQ 命令，**When** 操作员 replay，**Then** 资格条件变 `ORDERING` 并重发命令；publish 失败时 DLQ 保留、资格仍 `ORDERING`（不会滞留 `ISSUED`/被过期释放），下一次 replay 可继续；发布成功后删除 DLQ 消息。
2. **Given** `ORDERING` 资格有 DLQ 命令，**When** 操作员 replay，**Then** 资格保持 `ORDERING` 并重发命令，Worker 可继续解析订单/支付；不把 `ORDERING` 当无订单释放。
3. **Given** 资格已 `ORDERED`/`CANCELLED`/`EXPIRED`/`EXPIRING`，**When** 操作员 replay，**Then** 跳过、不发布；已终态/`EXPIRING` 记录不被改写。
4. **Given** 发布目标库中存在 legacy `EXPIRED`+order、legacy `CANCELLED` 补偿证据不足、legacy `ISSUED`+DLQ、orphan mapping/no Order，**When** 发布前审计，**Then** 每个候选都被列出，接受或修复决定被记录；不自动复活终态，不自动释放/覆盖。

### Edge Cases

- Worker 在写 `ORDERING` 后、调用 Order 前崩溃：重投后从 `ORDERING` 恢复；不得被资格过期释放，也不得重复创建订单。
- Worker 在 Order 已提交、写 `order_no` 前崩溃：重投/`GetOrder` 按确定性订单号识别既有订单；不得把资格置 `FAILED`。若检测到 legacy/external `FAILED`+Order，只作防御性修复；`EXPIRED`+Order 不自动修复。
- 两个 Worker 并发续跑同一 `ORDERING`：同一命令的 `InvalidArgument` 与成功提交不能共存；Order/Inventory/Payment 幂等，`FAILED` 写入带 version/空 `order_no` 条件；不得产生 raced `FAILED`；发现 legacy/external `FAILED`+Order 时防御性修复，`EXPIRED` 终态走审计。
- `CreateIntent` 已创建但 `markOrdered` 失败：资格保持 `ORDERING`；重投复用既有意图；支付成功后 `order.paid` 在 `order_no` 已持久化时修复为 `ORDERED`。
- 订单在资格被置 `ORDERED` 前取消：取消投影按 `order_no` 匹配；若取消事件早于 `order_no` 持久化或事件被漏消费，Worker 重投/DLQ replay 或操作员按确定性订单号收敛，`CANCELLED` 时先幂等补偿 Redis；过期不扫描 `ORDERING`，事件不猜空 `order_no`。
- `order.paid` 先于 Worker 写入 `ORDERED` 到达、重复到达、乱序到达：只对匹配 `order_no` 的非终态/可修复状态投影；`CANCELLED`/`EXPIRED`/`EXPIRING` 不覆盖；已 `ORDERED` 重投不发生状态/`payment_no`/version 变化。
- 资格过期与 Worker 同时处理同一资格：过期 Worker 先以 `EXPIRING` 取得 claim，Worker 不得进入 `EXPIRING`，`ORDERING` 永不被过期释放；不得出现“已补偿 Redis 但随后订单创建成功”的状态。新代码的 `InvalidArgument` 在写入前发生，且 full-binary drain 要求旧 Order RPC 已 quiesce，因此不存在“新 Worker 在途创建订单、过期 Worker 清理同一 FAILED”的路径。
- `EXPIRING` 行处理超时/失败或 Worker 崩溃：每行有小于 60s 租约的有界调用预算；超时/失败保留 `EXPIRING`，下一轮或 lease 过期后的新 owner 按幂等外部效果重试；claim 后 `version` 作为终态 fence；确认订单存在时转订单归属状态，确认不存在且完成 release+补偿后才 `EXPIRED`。
- 过期扫描时 Order 不存在但 Inventory 仍有 orphan order mapping/reservation：不能仅凭 `ReleaseSeckillHold` 成功的 no-op 判为已释放。Inventory 新 disposition 对任一 active mapping、未知状态或任意重复 mapping（即使全部 RELEASED）返回 Conflict；`ReleaseSeckillReservation` NotFound 只表示无 reservation，随后仍由 `ReleaseSeckillHold` 在 stock-row lock 下读取该 ref 的全部 mapping，证明无 active 且无歧义；mapping-without-reservation/重复/未知状态保持 `EXPIRING` 并告警。
- 过期扫描时为确认订单存在而调用 Order 失败/超时：fail-closed，不释放、不补偿，保留 `EXPIRING`；不得将查询失败当 NotFound。
- 读取 `GetQualification`、ReplayDLQ、Worker zero-row 判断遇到已过 `expires_at` 的 `ISSUED`：以存储状态 `ISSUED` 为准；不得在读取时合成 `EXPIRED`；只有过期 Owner 完成转移后才看到 `EXPIRED`。
- 库存/Redis/NATS 写失败或 DLQ 发布失败：保持原有幂等与重试语义；不新增第二次释放；失败后资格状态必须可由事件/重放/过期重试收敛。
- 历史记录已经 `EXPIRED` 但实际存在订单、已经 `CANCELLED` 但补偿证据不足、或 `ISSUED`+DLQ：本 change 不自动复活/自动释放；发布目标只读审计必须列出并由 human 逐候选接受/修复，记录证据；不得用事件静默覆盖已终态。
- 没有对应非终态资格的已终态历史 orphan Inventory mapping/reservation（无 Order）：纳入审计，候选需 human/operator 决定；属于本协议 `EXPIRING` 候选的 orphan mapping/reservation 只在 FR-006 的 Order NotFound 与 Inventory 清理证据齐备时自动清理。
- 多个 Worker/实例并发处理同一 token：不得产生第二个订单、第二个有效 reservation 或第二次库存 release；以 Order/Payment 幂等键、Inventory 映射和资格条件更新为准。
- 支付意图创建返回“订单已不是 PENDING_PAYMENT”：Worker 不得继续制造新意图；先按 Order 状态把资格收敛到 `CANCELLED`/已支付对应终态或保留待处理；`CANCELLED` 先补偿 Redis 再 ACK。
- Order `GetOrder` 作为“无订单”证据必须读主库/已提交视图；现有 Order 合同还必须保证 `CreateSeckillOrder` 的 `InvalidArgument` 只发生在任何 reservation/order 写入前，且同一请求不可能同时成功提交；由真实 Order/Inventory 合同测试约束。若未来引入副本/异步可见性或改变该错误分类，本协议不可在没有显式修订下运行。
- 批量过期扫描（最多 200 行）和 replay 扫描（stream 多条）必须逐项处理：前项成功不能掩盖非首项的错误跳过/副作用；非首项负例测试不可省略。
- 旧/新 seckill 二进制不能混合处理 cancel/worker/expiry 事件：旧 cancel consumer 不补偿 Redis、旧 Worker/expiry 不认识 `EXPIRING`；部署必须排空/替换完整 seckill 工作路径。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Seckill MUST own only qualification state. Order owns order existence/status; Inventory owns stock and the qualification-to-order mapping; Payment owns payment intent. No Seckill path may change Order/Inventory business state directly; Seckill only calls existing Order/Payment/Inventory read/command contracts.
- **FR-002**: Before the first Order RPC for a qualification, the Worker MUST conditionally move `ISSUED` to `ORDERING`; redelivery/resume of `ORDERING` MUST be idempotent. Existing `ORDERED` (same deterministic order) is idempotent success; other pre-existing terminal conflicts retain conflict handling. The Worker MUST NOT process `EXPIRING` and MUST NOT create an Order from it.
- **FR-003**: On successful order creation, the Worker MUST persist `order_no` while the qualification remains `ORDERING`, before creating a payment intent. A later retry MUST reuse the existing order/payment intent instead of creating a second one. The deterministic seckill order number is authoritative; if a stored non-empty `order_no` conflicts with it, the Worker MUST NOT trust the conflicting value; it MUST query Order by the deterministic number, repair the stored number only from Order evidence, or conflict/DLQ if evidence is unresolved.
- **FR-004**: The Worker MUST scope failure to stages. `FAILED` is permitted only from the Order-creation step when that `CreateSeckillOrder` call returned gRPC `InvalidArgument`, the existing Order contract guarantees that code is emitted before any Inventory reservation or Order write, a subsequent successful `GetOrder` by deterministic order number returned NotFound, the qualification is still `ORDERING` with empty `order_no`, and the captured evidence version matches. The `FAILED` update MUST be conditional on that evidence/version. Every other create-stage error — including `NotFound`, `FailedPrecondition`, `AlreadyExists`, `Unavailable`, `Internal`, `Unknown`, timeout, disconnect or read failure — MUST remain `ORDERING`, even when `GetOrder` returns NotFound. If `InvalidArgument` is followed by `GetOrder` finding an existing Order (e.g. legacy/external attempt), the Worker MUST NOT set `FAILED`; it MUST persist the deterministic `order_no` and project from Order authority. After an order exists, a `CreateIntent`/`markOrdered` failure (including NotFound/Forbidden/unknown/read failure) NEVER sets `FAILED`; the qualification stays `ORDERING` and retries/DLQ. Same-command Workers MUST reuse the idempotent Order/Payment and MUST NOT create a raced `FAILED`; the Order contract test must prove `InvalidArgument` and a successful commit cannot coexist. If a new Worker/expiry observes a pre-existing legacy/external `FAILED` with Order evidence, it MUST defensively repair toward `ORDERING`/`ORDERED`/`CANCELLED`; rows created under this protocol MUST NOT end `FAILED` with an existing Order. Already-`EXPIRED` history remains terminal/audit-only.
- **FR-005**: After an order exists, payment-preparation failure (permanent or exhausted) MUST NOT move the qualification to `FAILED`/`EXPIRED`. The command enters DLQ with diagnostics while the qualification stays `ORDERING`; the Order's own lifecycle/events, or operator replay, MUST drive convergence. `GetOrder`/Payment reads used for this decision MUST be read from committed primary state; no replica/async view is an acceptable absence proof.
- **FR-006**: Qualification reads MUST return the stored `status`; no read path (public read, Worker, ReplayDLQ, expiry) may synthesize `EXPIRED` from `expires_at`. Expiry of `ISSUED`/`FAILED` MUST first claim the row as `EXPIRING` with a 60-second `updated_at` retry lease and a per-row external-call budget strictly below that lease. If Order is `PENDING_PAYMENT`, record `order_no` and move to `ORDERING`; if `CANCELLED`, move to `CANCELLED` after idempotent Redis compensation; if paid-like, record `order_no` and move to `ORDERED`; pending/paid MUST NOT compensate Redis and no order-existing path may release Inventory. Only after a successful Order NotFound read, successful removal/cleanup of the qualification hold and any orphan order mapping/reservation through the revised Inventory release contracts, and successful Redis compensation may the row become `EXPIRED`. The Inventory sequence is: resolve `seckill_activities.id/sku_id` (missing/unreadable activity fails closed); call `ReleaseSeckillReservation` for the deterministic order/SKU (NotFound means no reservation; success means released/already released; Conflict or any other error fails closed); then call `ReleaseSeckillHold`, which under the stock-row lock MUST read all mappings for `(activity_id, ref_no)`, never `LIMIT 1`, and MUST NOT rely on `uk_seckill_order_ref` being present. Exactly one `RELEASED` mapping returns success no-op; zero mappings releases the hold only by ledger with no prior release; any `HELD`/`CONFIRMED`/unknown status, or two or more mapping rows (even if all are `RELEASED`), returns Conflict with zero stock/ledger/mapping movement. Mapping-without-reservation, duplicate mappings and unknown status MUST fail closed and preserve `EXPIRING`; an active mapping no-op is NOT proof. `EXPIRING` retries are lease-based; lease expiry permits another expiry Worker to take over and increments version; external effects MUST be idempotent and final transitions MUST use `WHERE status='EXPIRING' AND version=<captured claim version>` plus the same bounded context. Lookup/release/cleanup failures MUST fail closed and preserve `EXPIRING`.
- **FR-007**: Worker/expiry transitions to order-owned states MUST use conditional state updates and MUST NOT release a qualification concurrently claimed for ordering. Concurrent Workers may resume `ORDERING`; all external calls remain idempotent, and `FAILED` writes MUST be evidence/version-conditioned. A Worker/expiry with Order evidence that observes a pre-existing `FAILED` MAY defensively repair the qualification; `EXPIRED` is terminal and MUST NOT be repaired automatically (legacy `EXPIRED`+Order goes to audit). Rows produced by this protocol MUST NOT end `FAILED` with an existing Order, and same-command concurrency MUST NOT produce the `InvalidArgument`-then-commit race. Concurrent handlers/expiry MUST NOT create duplicate Orders/Payment intents or double-release stock.
- **FR-008**: The Seckill service MUST consume `shop.order.paid.v1` and project only qualifications with a persisted matching `order_no`. For non-ORDERED non-terminal statuses (`ISSUED`/`ORDERING`/`FAILED`) it MAY set `ORDERED` and write event `payment_no` only when the stored `payment_no` is empty (never clear/overwrite non-empty evidence). If already `ORDERED`, the handler MUST be a true no-op regardless of event payment number (no status/payment_no/version/updated_at write; differing non-empty evidence is log/alert only). It MUST skip `CANCELLED`/`EXPIRED`/`EXPIRING` and MUST NOT change Inventory/Order stock. Events MUST NOT guess a qualification from user/activity when `order_no` is empty.
- **FR-009**: The `order.cancelled` consumer MUST project non-terminal qualifications with a matching persisted `order_no` to `CANCELLED`; `EXPIRED`, `EXPIRING` and already-`CANCELLED` rows MUST NOT be rewritten. Before recording `CANCELLED` it MUST complete the token-idempotent Redis admission-mirror compensation; on compensation failure it MUST leave/return the row retryable (or, for already-`CANCELLED`, retry compensation without state change) and let durable redelivery continue. It MUST NOT release Inventory stock; Inventory release remains owned by the Inventory consumer. Events with empty/mismatched `order_no` MUST be no-ops/alert only.
- **FR-010**: `ReplayDLQ` MUST accept only non-terminal `FAILED` and `ORDERING`: `FAILED` MUST conditionally move to `ORDERING` (not `ISSUED`) before publishing; `ORDERING` remains `ORDERING`. It MUST skip every other status — `ISSUED`, `ORDERED`, `CANCELLED`, `EXPIRED`, `EXPIRING` and any unknown status — with zero publish and zero qualification/version change, leaving the DLQ record in place. If publishing fails, the row MUST remain `ORDERING` and the DLQ record MUST remain recoverable; a subsequent replay MUST accept `ORDERING` and retry. Replay MUST publish a fresh request without the stable admission dedupe id, and MUST delete the DLQ message only after successful publish. New code MUST NOT create an intermediate `ISSUED` row; legacy `ISSUED`+DLQ rows are retained for audit/runbook.
- **FR-011**: Existing terminal conflict, ACK/NAK, DLQ-publish-failure, MaxDeliver, timeout-budget and idempotent-redelivery semantics MUST continue to hold unless this spec explicitly changes a transition. A Worker/expiry path that resolves an in-flight Order to `CANCELLED` MUST complete the idempotent Redis mirror compensation before recording `CANCELLED`/ACKing; compensation failure MUST keep `ORDERING`/`EXPIRING` retryable. A genuinely unresolved or contradictory state MUST NOT be silently ACKed as success; terminal `ORDERED`/`CANCELLED` resolution never creates an order-side stock release.
- **FR-012**: Legacy rows MUST be handled explicitly: non-terminal rows with existing orders are eligible for the expiry guard/repair above; already-terminal `EXPIRED`+order, legacy `CANCELLED` with insufficient compensation evidence, legacy `ISSUED`+DLQ, and orphan Inventory mapping/no Order are outside automatic resurrection/release. A pre-deploy (not only test-database) read-only audit MUST enumerate these candidates on the release target, including duplicate `(activity_id, ref_no)` mapping rows, unknown mapping statuses, and whether `uk_seckill_order_ref` exists; every candidate MUST have an operator/human accept-or-repair decision recorded; the result is a human Release gate. No automatic sweep may overwrite terminal state or release orphan stock without an explicit decision.
- **FR-013**: Recovery MUST be observable enough to distinguish `ISSUED`, `ORDERING` with/without `order_no`, `EXPIRING`, `FAILED` and terminal states. The stale gauge/log MUST expose at least `status` and the `order_no` presence/absence for `ORDERING` (or an equivalent documented operator query), with fixed thresholds `ORDERING` >5 minutes and `EXPIRING` >2 minutes. Detection MUST NOT automatically release or ACK; a bound per-row processing budget and takeover semantics MUST be visible in logs/metrics. Scanning is batch (`LIMIT`/stream range); a non-first candidate's reject/skip MUST not be masked by an earlier success.
- **FR-014**: Batch expiry and DLQ replay MUST test/handle at least two items where the first is processed and a later (non-first) item must be rejected or skipped with zero unintended side effects, proving the target guard (not an earlier guard) rejects it. Red-first evidence is required for the core seams; the final cross-service convergence test is explicitly post-implementation verification, not claimed as red-first.
- **FR-015**: The implementation/CI MUST run the new recovery/consumer/DLQ/cross-service suites, not only the existing `TestSeckillWorker*`/`TestReconcile` filters; skip-required environments MUST fail in CI (`TEST_REQUIRE_INTEGRATION=1`), and the same-head two-run/race evidence MUST name the stateful suites and record exit codes. Legacy audit evidence and the SPEC-0004 delta-merge/AC history proposal MUST accompany the human Release, but the author MUST NOT set AC status or write Release.

### Key Entities

- **Seckill qualification**: `ISSUED` (admitted, not yet claimed), `ORDERING` (order attempt in flight/owned), `ORDERED` (order + payment intent prepared; may later cancel before payment), `FAILED` (only gRPC `InvalidArgument` from the Order-creation stage with successful NotFound/evidence conditions; ReplayDLQ moves to `ORDERING`, and defensively repaired legacy/external rows may move to an order-owned state), `EXPIRING` (expiry-owned claim with `version` fence), `EXPIRED` (terminal, never auto-repaired), `CANCELLED`. Unique by `(activity, user)` and token; `order_no`/`payment_no` are evidence for projections; `updated_at` is the 60s lease clock for `EXPIRING` retry.
- **Order**: authoritative for existence/status and emits `order.paid` / `order.cancelled`; its deterministic seckill order number is the cross-service join key. `GetOrder` MUST be read from the committed primary authority for absence evidence.
- **Inventory mapping/reservation**: authoritative for held/sold/released stock; Seckill never edits it. Orphan mapping/reservation is cleaned only through Inventory's release contracts. Under this change, `ReleaseSeckillHold` reads all mappings for the ref: exactly one RELEASED is an idempotent success; zero mappings can release the hold; any active/unknown status or multiple mappings yields Conflict. `ReleaseSeckillReservation` NotFound means no reservation and is not by itself proof that no active mapping exists.
- **Projection events**: existing durable Order events consumed by Seckill; paid/cancelled projections match only persisted `order_no` and are idempotent; events cannot repair `order_no`-empty qualifications.
- **DLQ**: operator-owned recovery path; records command/failure; replay never uses a state that can be stranded by a failed publish; record status is not a second qualification truth.
- **Audit/runbook**: read-only candidate enumeration for legacy terminal/orphan states and operator decisions; human-owned Release gate.

| From | Trigger | To | Owner / guard |
|---|---|---|---|
| `ISSUED` | Worker claims | `ORDERING` | Worker; conditional `WHERE status='ISSUED'`; stored status authoritative |
| `ISSUED`/`FAILED` | Expiry claims an expired row | `EXPIRING` | Expiry Worker; conditional claim, 60s lease, per-row budget < lease |
| `EXPIRING` | Order absent; hold+orphan mapping cleanup and Redis compensation succeed | `EXPIRED` | Expiry Owner; only after all release evidence and compensation succeed, with `version=<claim version>` fence |
| `EXPIRING` | Order exists (pending) | `ORDERING` | Expiry Owner; persist `order_no`, no release |
| `EXPIRING` | Order exists (cancelled / paid-like) | `CANCELLED` / `ORDERED` | Expiry Owner; `CANCELLED` only after Redis compensation succeeds; no release |
| `ORDERING` | Payment intent ready and `markOrdered` succeeds | `ORDERED` | Worker; same deterministic order |
| `FAILED` | Pre-existing legacy/external Order evidence observed | `ORDERING`/`ORDERED`/`CANCELLED` | Defensive repair owner; conditional on Order authority; new code does not produce a raced `FAILED`; no `EXPIRED` repair |
| `FAILED` | Operator replay | `ORDERING` | Replay; conditional, before publish; publish failure leaves `ORDERING`+DLQ |
| `ORDERING` | Operator replay | `ORDERING` | Replay; keeps ownership; fresh publish |
| `ISSUED`/`ORDERING`/`ORDERED`/`FAILED` | `order.cancelled` with matching persisted `order_no` | `CANCELLED` | Projection/expiry/worker; Redis compensation before state; never from `EXPIRING`/`EXPIRED` |
| `ISSUED`/`ORDERING`/`FAILED`/`ORDERED` | `order.paid` with matching persisted `order_no` | `ORDERED` | Projection; already `ORDERED` is no-op; never from `EXPIRING`/`CANCELLED`/`EXPIRED` |

`ORDERED` is not terminal for cancellation-before-payment: `order.cancelled` may move it to `CANCELLED`; payment/refund after that is outside qualification semantics. `EXPIRED` is terminal and is never repaired automatically; legacy `EXPIRED`+Order is audit-only. Read paths do not synthesize states; every state write has one owner and is conditional.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For rows processed under this protocol, after the fault-injection scenarios no qualification with an existing order ends in `FAILED` or `EXPIRED`; every such qualification converges to `ORDERING`, `ORDERED` or `CANCELLED` according to Order authority, including after ambiguous Order results, crashes and concurrent Workers. Already-terminal legacy `EXPIRED`+order rows are outside this outcome and remain audit-only.
- **SC-002**: A permanent `CreateIntent` failure plus order expiry converges within one Order expiry/event cycle to Order `CANCELLED`, qualification `CANCELLED`, Inventory reservation/mapping released exactly once, Redis admission mirror compensated exactly once, and no duplicate order/payment intent; an orphan held mapping/no Order is not silently treated as released.
- **SC-003**: Ambiguous Order RPC, same-command concurrent Workers, lease takeover and expiry/Worker crash windows do not create a second order, a second effective reservation, a second stock release, or a state that can be released after Order evidence appears; unresolved outcomes remain `ORDERING`/`EXPIRING` and visible. The Order contract test proves `InvalidArgument` cannot coexist with a successful commit.
- **SC-004**: Repeated/paid/cancelled/replayed events are idempotent; already-`ORDERED` paid projection is a no-op; `ORDERED`/`CANCELLED`/`EXPIRED` terminal records are never resurrected by replay or a later stale event.
- **SC-005**: The new real-dependency tests (real MySQL/Redis/JetStream plus real Order/Inventory services and a real gRPC Payment boundary; Payment permanent failure may be injected at that boundary while the paid path uses real Payment where feasible) pass twice on the same head and under `-race`; new suites are wired into CI with required env, not only the legacy worker/reconcile filters; existing worker regression suites stay green.
- **SC-006**: On the release target, the legacy read-only audit enumerates every candidate (EXPIRED+order, legacy CANCELLED, ISSUED+DLQ, orphan Inventory mapping, duplicate `(activity_id, ref_no)` mappings and unknown mapping status) and verifies whether `uk_seckill_order_ref` exists, with a recorded operator/human accept-or-repair decision before Release; no automatic resurrection or release occurs.

## Assumptions

- Order creation remains idempotent by user + qualification token and by deterministic order number; Payment intent creation remains idempotent by order/amount/channel.
- For one qualification token, the admitted order command is immutable across redelivery, DLQ replay and operator requeue; all retries use the original payload/fields. The in-system guards are: activity SKU/price updates are DRAFT-only after admission, and republisher/replay/requeue use the stored command/immutable activity fields. Direct NATS/DB/DLQ payload mutation is outside this protocol's trusted-operator boundary and is not detected by the Worker; operators must requeue the stored command and must not edit it. Privileged payload tampering is an incident/audit responsibility, not a legitimate concurrent create.
- `Order.GetOrder` by deterministic order number reads the committed primary and returns NotFound only when no record exists; no read replica/async visibility is used for absence proof. A future change to replicas/visibility must return to Spec/ADR.
- Current `CreateSeckillOrder` returns gRPC `InvalidArgument` only after request validation and before any Inventory reservation or Order write; a real Order/Inventory contract test pins that ordering. A future change that emits `InvalidArgument` after an effect, or makes it state-dependent, requires a new classification and cannot rely on this protocol.
- Order `GetOrder`, `shop.order.paid.v1`, `shop.order.cancelled.v1`, and the Payment read surface are available and keep their contracts; the new paid consumer/Inventory cleanup uses existing APIs/events only.
- No Order/Payment/Inventory schema, proto or event format change is required. `EXPIRING` is a new value in the existing `status VARCHAR`; no column/index migration. The only Inventory behavior change is `ReleaseSeckillHold`'s mapping disposition in SPEC-0028 §3.3.
- `uk_seckill_order_ref (activity_id, ref_no)` is added by the existing conditional migration and may be absent when historical duplicates caused it to be skipped. The new disposition MUST still read all mappings and fail closed on duplicates; it does not assume the index exists. The release-target audit verifies the index and enumerates duplicate ref mappings.
- Inventory is the sole stock authority. Redis is an admission mirror; this change adds idempotent compensation on cancellation/expiry but does not change the reconcile rule that `Redis < available` is report-only. Late compensation after Redis key expiry is a no-op and remains a documented residual.
- `EXPIRING` retry lease is 60 seconds; per-row expiry processing budget is 20 seconds (below lease); stale thresholds are `ORDERING` >5 minutes and `EXPIRING` >2 minutes.
- Existing non-terminal rows are eligible for the protocol at deploy time; already-terminal history and mappings without a non-terminal qualification are audited separately. The release requires draining/replacing the entire seckill binary (worker, expiry, cancelled consumer), not just one loop, and waiting for old `CreateSeckillOrder` RPCs to quiesce before the new expiry can act on a legacy `FAILED` row.
- The new Inventory `ReleaseSeckillHold` disposition must be deployed before the new seckill binary; rolling back Inventory while new seckill expiry is running is forbidden. Full details are in plan/ADR.
- Consumer DLQ for `order.paid`/`order.cancelled` has no automatic replay in this change; its durable retry bounds and operator/runbook path are documented. A long Redis/DB outage may require operator action.
- This change does not include `per_user_limit=1` enforcement, a real payment channel, WAF/waiting room, autoscaling or a full production HA exercise.

## 项目验收与契约约定

| AC | 验收标准 |
|---|---|
| SECK-REC-01 | Worker 在首次 Order RPC 前置 `ORDERING`，订单成功后先持久化 `order_no` 再准备支付；保持 `ORDERING` 时不被资格过期释放/补偿/置 `EXPIRED`；读取/ReplayDLQ 不合成 `EXPIRED`；重投恢复幂等 |
| SECK-REC-02 | 阶段化失败：只有 Order 创建阶段 gRPC `InvalidArgument`（现有合同保证写入前）+ 成功 NotFound + 空 `order_no` + 证据 version 未变才 `FAILED`；`InvalidArgument` 后 GetOrder found 时按 Order 证据持久化/投影，不 `FAILED`；其他创建错误及 Order 成功后的 CreateIntent/markOrdered 任何错误都不 `FAILED`；真实 Order 合同测试证明该错误不能与成功提交共存且 valid 请求经真实 Inventory 不返回 `InvalidArgument`；post-admission activity/command immutability 有测试；仅对 legacy/external `FAILED`+Order 防御性修复；`EXPIRED` 终态不修复；新协议结果无有订单的 `FAILED` |
| SECK-REC-03 | 订单存在后支付准备永久失败/重试耗尽：DLQ + `ORDERING`，不 `FAILED`/`EXPIRED`；Order 终态收敛时 `CANCELLED` 先完成幂等 Redis 补偿、失败保留 `ORDERING`；不得产生第二份意图/订单 |
| SECK-REC-04 | `shop.order.paid.v1` 仅匹配已持久化 `order_no` 的非终态资格；非 ORDERED 可置 `ORDERED`+`payment_no`（仅写入空 payment_no）；已 `ORDERED` 的任何重投均为 no-op（无状态/payment_no/version/updated_at 写入），不回退已有 `payment_no`；`EXPIRING`/终态跳过，无库存副作用 |
| SECK-REC-05 | 过期以 `EXPIRING`（`updated_at` 60s 租约、claim version fence、单行预算 < 租约、允许 lease 过期 takeover）取得处理权；`ORDERING` 永不释放；按 Order 状态映射；无订单时按 Inventory 新 disposition 清理 reservation/hold（NotFound=无 reservation、RELEASED=成功、active/unknown/重复 mapping=Conflict、仅恰好一条 RELEASED 或零 mapping 可继续），再做 Redis 补偿并以 claim version 条件才 `EXPIRED`；mapping-without-reservation/重复/未知状态保持 `EXPIRING`；读路径不伪造 `EXPIRED`；批量非首项有 0 副作用负例 |
| SECK-REC-06 | `order.cancelled` 仅匹配已持久化 `order_no` 的非终态资格（`EXPIRING` 除外）；先 token 幂等补偿 Redis、成功后再记 `CANCELLED`；补偿失败可重试/状态可保持；已 `CANCELLED` 重投仍重试补偿但不改状态；空/不匹配 `order_no` 不猜；Inventory 释放仍归 Inventory |
| SECK-REC-07 | `ReplayDLQ` 仅接受 `FAILED`→`ORDERING`、`ORDERING` 保持并重发；不产生 `ISSUED` 中间态；跳过所有其他状态（含 legacy `ISSUED`、`ORDERED`/`CANCELLED`/`EXPIRED`/`EXPIRING`/unknown），0 publish/0 状态变化且保留 DLQ；publish 失败保持 `ORDERING`+DLQ 可再次 replay；fresh publish 不被原 admit id 去重；成功发布才删除消息；批量非首项有负例 |
| SECK-REC-08 | `CreateIntent` 永久失败+订单过期+Worker 重启；同命令并发 Worker 幂等、无 raced `FAILED`；legacy `FAILED`+Order 防御性修复；`EXPIRED`+Order 不复活；orphan held mapping/no Order；`ORDERING`+空 `order_no` 的 Worker/DLQ/operator 恢复；真实 Order/Inventory/Seckill（+真实 gRPC Payment 边界）最终收敛、无重复订单/意图/释放、新协议无有订单 FAILED/EXPIRED；同 head 两次与 `-race` 通过；既有 Worker 回归保持 |
| SECK-REC-09 | 卡在 `ORDERING`（>5m，区分有无 `order_no`）/`EXPIRING`（>2m）的记录可通过结构化日志/指标检测，并可由 runbook 查询定位；不自动释放、不把未知当成功；operator 查询可区分有无 `order_no` |
| SECK-REC-10 | 发布目标只读审计覆盖 legacy `EXPIRED`+order、legacy `CANCELLED` 补偿证据、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order、重复 `(activity_id, ref_no)` mapping、未知 mapping 状态，并核对 `uk_seckill_order_ref` 是否存在；每候选记录 accept/repair 的人类决定；不自动复活终态、不自动 release；审计结果进入 human Release gate |
