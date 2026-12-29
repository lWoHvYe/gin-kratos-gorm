# 0052 — Seckill 资格订单归属与恢复协议

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-29**（human approved；Release 待人类） |
| Change ID | `SECKILL-ORDER-RECOVERY-01` |
| Tier | R3 高风险：资金/库存、跨服务状态机、故障恢复 |
| Date | 2026-12-29 |
| Deciders | human（2026-12-29 approved Spec+ADR）；lead（作者） |
| Related | [SPEC-0033](../../specs/0033-seckill-qualification-recovery/spec.md)、[SPEC-0004](../../specs/0004-seckill/spec.md) §3.3/§3.4、[SPEC-0028](../../specs/0028-inventory/spec.md) §3.3、ADR-0017、ADR-0044 |

## 背景

`e8870c8` 修复了“资格未置 ORDERED 就 ACK”和 DLQ 写失败丢消息，但没有解决订单存在后的资格归属问题：Worker 在 `CreateSeckillOrder` 成功、`CreateIntent` 永久失败时，仍把资格置 `FAILED`（`order_no` 为空）；资格过期随后执行 Redis 补偿并置 `EXPIRED`，而 Inventory 已有订单映射、Order 中存在待支付订单。`order.cancelled` 又只按已持久化的 `order_no` 查找资格，因此无法投影这条记录。

现有 canonical 已写明 `ISSUED -> ORDERING -> ORDERED`，但没有任何代码写入 `ORDERING`；资格过期仍把“`order_no` 为空”当作“订单不存在”的充分证据。幂等创建订单、确定性订单号、`shop.order.paid.v1`/`shop.order.cancelled.v1`、Payment 读取与 Inventory 映射都已是现有能力。现有 `ReleaseSeckillHold` 对“存在任意 mapping”一律返回成功 no-op，无法证明资格 hold 已释放。本 ADR 解决资格状态归属、恢复与这一处 Inventory disposition，不引入支付通道、新 RPC/schema 或用户限购语义。

## Clarify decisions

| question | decision | owner | status | approved_by | date |
|---|---|---|---|---|---|
| `ORDERING` 是否可能被资格过期释放 | 保持 `ORDERING` 时否；它归订单生命周期；判定 `CANCELLED` 后按取消投影先幂等补偿 Redis，Inventory 仍不释放 | author | proposed | human pending | 2026-12-29 |
| 订单存在后支付意图永久失败 | 保持 `ORDERING` + DLQ；由 Order 过期/取消或支付成功收敛 | author | proposed | human pending | 2026-12-29 |
| Order RPC 结果不确定 | 保持 `ORDERING`；只有 Order 创建阶段 gRPC `InvalidArgument`（现有合同保证写入前）+ 成功 NotFound + 证据 version 才 `FAILED`；同命令并发只复用幂等 Order/Payment；legacy/external `FAILED`+Order 防御性修复，`EXPIRED` 不修复 | author | proposed | human pending | 2026-12-29 |
| 是否用 `order.paid` 投影修复 | 是；仅按已持久化 `order_no`；幂等投影 `ORDERED`，已 `ORDERED` 为真 no-op；空 `order_no` 不由事件修复 | author | proposed | human pending | 2026-12-29 |
| 资格过期与 Worker 并发 | 过期方以内部 `EXPIRING` claim（60s lease、20s 单行预算、captured version fence，可 lease 过期 takeover）；Worker 不处理 `EXPIRING`；`FAILED` 带证据版本，仅 legacy/external 行可防御性修复 | author | proposed | human pending | 2026-12-29 |
| 取消后的 Redis 镜像 | Seckill 侧幂等补偿；Inventory DB 释放仍归 Inventory consumer | author | proposed | human pending | 2026-12-29 |
| Mapping 存在时 `ReleaseSeckillHold` | 修改现有 RPC disposition：stock-row lock 下读取全部 ref mappings；恰好一条 RELEASED → 成功、零 mapping → 幂等释放、active/unknown/重复 → Conflict；先判定 mapping 再查 RELEASE_HOLD ledger，不依赖条件唯一索引 | author | proposed | human pending | 2026-12-29 |

## 决策

1. **订单存在后，资格由订单生命周期拥有。** Worker 在任何 Order RPC 前将资格从 `ISSUED` 条件更新为 `ORDERING`；订单创建成功后、Payment 创建前持久化 `order_no`。本协议处理的行中存在订单的 `ORDERING`/`ORDERED` 不得以 `FAILED`/`EXPIRED` 作为最终状态，也不得由资格过期/补偿流程释放。新代码的确定错误不能与在途成功 Order 共存；已终态 legacy `EXPIRED`+Order 不在自动修复范围。
2. **Order 是订单存在/状态的唯一权威。** Worker/过期方只调用现有 `Order.GetOrder`（按确定性订单号，提交主库视图）确认是否存在；不依据本地 `order_no` 为空推断无订单；确定性订单号优先，非空 `order_no` 冲突时不得盲信。Order 为 `PENDING_PAYMENT` → `ORDERING`，`CANCELLED` → `CANCELLED`，其他已支付/后续状态 → `ORDERED`。Payment 只提供 `payment_no` 读取，不改变资格权威。事件只按已持久化 `order_no` 匹配；空 `order_no` 不靠事件/过期猜，由 Worker 重投、DLQ replay 或 operator 审计修复。
3. **只有确定的前置拒绝才允许失败。** 只有 Order 创建 RPC `CreateSeckillOrder` 返回 gRPC `InvalidArgument`（当前 Order 合同在任何 Inventory reservation/Order 写入之前校验并返回），随后成功 `GetOrder` NotFound、资格仍 `ORDERING`+空 `order_no` 且证据 version 未变，才允许 `FAILED`+DLQ（条件更新）。`NotFound`/`FailedPrecondition`/`AlreadyExists`/`Unavailable`/`Internal`/`Unknown`/超时/断连/查询失败均保持 `ORDERING`，即使 `GetOrder` 暂时 NotFound。若 `InvalidArgument` 后 `GetOrder` 发现既有 Order（legacy/external attempt），不得 `FAILED`，须从 Order 证据持久化/投影。真实 Order/Inventory 合同测试必须证明 `InvalidArgument` 发生在写入前且同一请求不能同时成功提交，valid 请求经真实 Inventory 不会返回 `InvalidArgument`。Order 成功后的 CreateIntent/markOrdered 任何错误（含 NotFound/Forbidden/未知/读取失败）永不置 `FAILED`。同命令并发 Worker 只复用幂等 Order/Payment，不写入 raced `FAILED`；已存在的 legacy/external `FAILED`+Order 才作防御性修复，`EXPIRED` 不修复。
4. **过期使用 `EXPIRING` claim（lease 可 takeover）与 Inventory disposition。** 资格过期 Worker 以条件更新把到期的 `ISSUED`/`FAILED` 行拿到 `EXPIRING`，并捕获递增后的 `version`；`updated_at` 作为 60 秒重试租约，每行外部调用预算 20 秒（<租约），终态 DB 写入也在该 context 内使用 `WHERE status='EXPIRING' AND version=<captured version>`。Worker 不处理 `EXPIRING`；lease 过期允许另一个过期 owner 接管并递增 version，外部效果幂等，旧 owner 的迟到终态写入失败。Order 为 `PENDING_PAYMENT` 时转 `ORDERING`；`CANCELLED` 时先幂等补偿 Redis 再转 `CANCELLED`；paid-like 时转 `ORDERED`；pending/paid 不补偿 Redis，任何有订单路径不释放 Inventory。Order 不存在时，先读取 `seckill_activities.id/sku_id`，调用 `ReleaseSeckillReservation`（NotFound 仅表示无 reservation，继续；成功表示已释放/本就 RELEASED；Conflict/其他错误 fail-closed），再调用修订后的 `ReleaseSeckillHold`：在 stock-row lock 下读取该 `(activity_id, ref_no)` 的全部 mapping（不用 `LIMIT 1`，不依赖可能被跳过的 `uk_seckill_order_ref`）；恰好一条 `RELEASED` 才成功、零 mapping 才按 ledger 幂等释放 hold；HELD/CONFIRMED、未知状态或多于一条 mapping（即使全部 RELEASED）一律 Conflict（不因 RELEASE_HOLD ledger 绕过）且不移动 stock/ledger/mapping。两步成功后才 Redis 补偿，再以 version fence 写 `EXPIRED`；任何失败保留 `EXPIRING`，`EXPIRING` 期间不得创建订单。读路径返回存储状态，不合成 `EXPIRED`。
5. **订单事件修复资格。** 消费现有 `shop.order.paid.v1`，只对匹配持久化 `order_no` 的非终态资格幂等投影 `ORDERED`+`payment_no`；已 `ORDERED` 重投为真 no-op（不改状态/`payment_no`/version），不覆盖已有非空 `payment_no`，冲突只告警。`order.cancelled` 对匹配持久化 `order_no` 的非终态资格先幂等补偿 Redis、成功后再投影 `CANCELLED`；已 `CANCELLED` 的重投仍重试补偿但不改状态。两者不覆盖 `CANCELLED`/`EXPIRED`/`EXPIRING`（`order.paid` 只覆盖非终态；`order.cancelled` 不覆盖 `EXPIRING`），不改 Order/Inventory 业务状态。Inventory 库存释放仍归 Inventory consumer。
6. **DLQ replay 只恢复非终态且不经过 `ISSUED`。** `ReplayDLQ` 只接受 `FAILED`（条件 `FAILED→ORDERING`，不是 `ISSUED`）与 `ORDERING`（保持）；显式跳过所有其他状态，包括 legacy `ISSUED`、`ORDERED`/`CANCELLED`/`EXPIRED`/`EXPIRING` 和未知状态，0 publish、0 状态/version 变化、DLQ 保留。必须在发布前写 `ORDERING`；publish 失败保留 `ORDERING`+DLQ，下一次 replay 仍可重试；重发使用新请求、不复用原始 admission 的 `Nats-Msg-Id`；发布成功后才删除 DLQ 消息。legacy `ISSUED`+DLQ 不重放，走审计/runbook。
7. **不做 schema/proto 迁移，不自动复活已终态历史；只修改一处现有 RPC disposition。** 新状态只是既有 `status VARCHAR` 的取值；`order_no`/`payment_no`/`updated_at`/`version` 已存在。使用已存在的 Order 读取/事件和 Payment 读取；不新增跨服务 API；Inventory `ReleaseSeckillHold` 的 disposition 按 SPEC-0028 §3.3/INV-AC-11 pending delta 修改。已终态历史必须由发布前**目标环境**只读审计 + operator runbook 处理：legacy `EXPIRED`+order、legacy `CANCELLED`（补偿证据不足）、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order、重复 `(activity_id, ref_no)` mapping、未知 mapping 状态，并核对 `uk_seckill_order_ref` 是否存在；每个候选记录 accept/repair 决定，进入 human Release gate。不自动复活/释放。可观测性固定阈值为 `ORDERING` >5 分钟、`EXPIRING` >2 分钟，`ORDERING` 需区分有无 `order_no`；只告警不自动释放。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| `ISSUED` | 准入 `saveQualification` | Worker → `ORDERING`；过期 claim → `EXPIRING`；取消/支付投影 → `CANCELLED`/`ORDERED`（有 order_no 时） | 否 |
| `ORDERING` | Worker claim / 过期发现订单 / DLQ replay | → `ORDERED`（成功）、`CANCELLED`（订单取消投影）；不得 → `FAILED`/`EXPIRED` | 否 |
| `ORDERED` | Worker `markOrdered` / 支付投影 | → `CANCELLED`（未支付取消投影）；不回到 `ORDERING`/`FAILED` | 否（取消前） |
| `FAILED` | Worker 仅因创建阶段 gRPC `InvalidArgument` + 成功 NotFound + 证据/version 写入 | → `ORDERING`（仅 ReplayDLQ 或 legacy/external 防御性修复）；→ `ORDERED`/`CANCELLED`（Order 证据）；过期 claim → `EXPIRING`；不得 → `EXPIRED` | 否（可重放/可防御性修复） |
| `EXPIRING` | 仅资格过期 Worker claim（`updated_at` 60s 租约、20s 单行预算、captured version fence） | → `EXPIRED`（确认无订单且 Inventory disposition + Redis 补偿成功）、`ORDERING`/`CANCELLED`/`ORDERED`（发现订单）；失败/超时留在 `EXPIRING`，lease 可 takeover，终态用 `status`+version 条件 | 否（过程中） |
| `EXPIRED` | 仅过期 Worker，确认无订单后 | 不迁移；replay/投影不改写 | 是 |
| `CANCELLED` | `order.cancelled` 投影 / 过期发现已取消订单 | 不迁移；不复活 | 是 |

- 非法迁移：条件更新 rows=0 时重新读取并按终态/冲突处理；不得把未知状态当成功。
- `EXPIRING` 是内部过渡状态，暴露给 API 时仍返回真实状态；运维可按 `updated_at` 识别卡住的记录。`ORDERED` 在未支付取消投影下可转 `CANCELLED`；支付/退款后的资格语义不在本 ADR 扩展。
- 状态字段只有 Seckill 写；Order 订单状态只有 Order 写；Inventory 库存/映射只有 Inventory 写；Payment intent 只有 Payment 写。Seckill 不直接改任何 Order/Inventory 数据库。
- 取消投影/Worker 解析不把 `CANCELLED` 当作 Redis 镜像已恢复的证明：补偿失败时保持 `ORDERING`/`EXPIRING` 可重试，绝不先写 `CANCELLED` 再 ACK 丢失补偿。
- 读路径不合成状态；`GetQualification`、Worker zero-row、ReplayDLQ 都以存储 `status` 为准。`FAILED` 是确定前置拒绝 + 证据/version 条件写入，不是 `ORDERING` 的默认兜底。同命令并发 Worker 不清除 `InvalidArgument` 与成功提交并存；legacy/external `FAILED`+Order 才防御性修复。`EXPIRED` 是终态，不自动修复。
- Inventory `ReleaseSeckillHold` 仅修改 mapping disposition，不改变 proto/schema 或库存唯一权威。它不依赖可能被历史重复跳过的 `uk_seckill_order_ref`：在 stock-row lock 下读取全部 ref mappings，重复/未知/active 都 fail closed。过期无订单路径不以 `ReleaseSeckillReservation` NotFound 当作无 mapping 的充分证明，必须再经 `ReleaseSeckillHold` 证明。

## 崩溃、竞态与恢复窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| Worker 写 `ORDERING` 后、调用 Order 前崩溃 | 重投从 `ORDERING` 恢复；过期不释放；不出现订单 | Worker / JetStream 重投 | 同一 token/唯一资格；Order 创建按 token 幂等 | SECK-REC-01/02/08 |
| Order 已提交、写 `order_no` 前崩溃 | 重投按确定性订单号取回并持久化；不创建第二个订单；新代码不会并发写入 `FAILED`；发现 legacy/external `FAILED`+Order 时防御性修复 | Worker / Order 幂等 | `id.OrderForSeckill(tokenHash)`；Order unique；`FAILED` 证据/version 条件 | SECK-REC-02/08 |
| 两个 Worker 同时续跑 `ORDERING` | 同命令 Order/Payment/Inventory 幂等；gRPC `InvalidArgument` 不能与成功提交共存（真实 Order 合同测试）；不写 raced `FAILED` | Worker | 条件写入 + 幂等 Order/Payment + Order 合同测试 | SECK-REC-02/08 |
| Payment 意图已创建、写 `ORDERED` 前崩溃 | 重投复用既有意图；`order.paid` 投影可修复 `ORDERED`；最终不丢支付 | Worker / 支付事件投影 | `order_no+amount+channel` 的 Payment 唯一/幂等 | SECK-REC-03/04/08 |
| 过期 claim 后 release/清理/补偿前崩溃 | 行停在 `EXPIRING`；60s lease 到期可被新 owner 接管并递增 version；单行 20s 预算；未确认无订单/未按 Inventory disposition 清理/未补偿不释放；订单创建被 `EXPIRING` 阻断；旧 owner 的终态写入因 version 不匹配失败 | Expiry Worker | 条件 claim + `updated_at` 租约 + version fence；Inventory disposition/Redis 补偿幂等 | SECK-REC-05/08 |
| `order.paid`/`order.cancelled` 投影与 Worker/过期并发 | Order 权威状态最终胜出；终态不被覆盖；无订单才 `EXPIRED`；不重复释放/不复活 | Seckill consumer / Worker / Expiry | 条件更新 + 事件 durable retry；Inventory 映射唯一 | SECK-REC-04/05/06/08 |

外部重放缺失：DLQ replay 使用新请求、不被原 `Nats-Msg-Id` 去重；只接受 `FAILED`/`ORDERING`，legacy `ISSUED` 与所有其他状态跳过且保留 DLQ；`EXPIRING` 交给过期 Worker 而不是 replay。已 `EXPIRED` 历史的恢复不由自动协议承担，另行走查审计。

## 备选与否决

- **只提前写 `order_no`、不改状态归属。** 仍会在 `CreateIntent` 失败时把 `order_no` 为空/资格 `FAILED` 留给过期释放；Worker 崩溃窗口也未解决。否决。
- **过期时开 DB 行锁并同步调用 Order/Inventory RPC。** 能封闭部分竞态，但长事务跨服务调用会阻塞 Worker claim、占用连接，且无法优雅处理部分成功。改用 `EXPIRING` 状态与幂等外部补偿。否决。
- **保留 `FAILED` + `order_no`，靠恢复程序事后修。** 会让用户/操作员看到错误终态，并依赖额外扫描；`order.cancelled` 的匹配与过期释放语义仍需重写。否决。
- **只加 `order.paid` 投影，不加过期 claim/存在性检查。** 无法解决 Worker/过期竞态与 `CreateIntent` 失败后的错误过期。否决。
- **把取消投影直接改成 Inventory 释放。** 会破坏 Inventory 的库存唯一权威和现有 consumer 所有权。否决；只在 Seckill 侧恢复 Redis 准入镜像。
- **为新状态加迁移/索引。** 现有 `status` 字段和过期索引足够；新状态取值不构成 schema 迁移。否决额外迁移。
- **允许状态依赖的永久 Order 错误直接置 `FAILED`。** 这类错误可与另一 Worker 已发起的成功 Order 提交共存，需额外 Worker attempt fence 才能防住；当前 Order 合同也没有可区分的“确定无订单”原因。改为只接受写入前 gRPC `InvalidArgument`，其余保持 `ORDERING`。否决增加在途 fence 的方案。
- **保留 `ReleaseSeckillHold` 的 mapping no-op，只靠 `ReleaseSeckillReservation` NotFound 判无订单。** NotFound 只表示无 reservation，无法排除 mapping-without-reservation；active mapping 与 RELEASED mapping 也不能区分。新增 read RPC/schema 比修改唯一调用方的现有 disposition 更大。否决保留 no-op。
- **依赖 `uk_seckill_order_ref` 或 `LIMIT 1` 判定唯一 mapping。** 该唯一键来自条件迁移，历史重复存在时可被跳过；`LIMIT 1` 可能先取到 RELEASED 而另一个 HELD/CONFIRMED 仍在。改为全量读取并 fail closed，同时把重复/index 核对列入 Release 审计。否决依赖索引/单行查询。

## 反模式自省

- 没有把订单状态复制进第二张权威表；本协议只给资格加一个内部过期 claim 状态，订单存在/状态仍以 Order 为唯一权威。
- 没有把“当前实现 `order_no` 为空”当作设计事实；过期和 Worker 都以 Order 读取确认。
- 不引入默认关闭后长期保留的双路径：新迁移只在 human 批准后启用；旧已 `EXPIRED` 行走审计/runbook，不做静默兼容。
- 仍保留的代价（Redis 在订单取消时的镜像补偿、`EXPIRING` 可观测性、历史数据审计）在本 ADR 和 Spec 中明示，不伪装成已解决。

## 假设与不确定性

- 依赖现有 Order 幂等（token/确定性订单号）、Payment 幂等（order/amount/channel）、`GetOrder` 按确定性号从提交主库读取、`order.paid`/`order.cancelled` durable 事件、Payment 读取与 Inventory `ReleaseSeckillHold` 新 disposition/既有 `ReleaseSeckillReservation`。
- 同一 qualification token 的已准入 order command 在重投、DLQ replay 与 operator requeue 中保持不可变，字段始终来自原始命令。系统内由 DRAFT-only activity update 和 stored-command republisher/replay/requeue 保证。直接修改 NATS/DB/DLQ payload 属于 trusted-operator boundary 之外的越权事件，Worker 不检测；operator 只能 requeue 原始命令，篡改按事故审计处理，不能当作合法第二创建。
- `uk_seckill_order_ref (activity_id, ref_no)` 由现有条件迁移添加，历史重复存在时可能不存在。新 disposition 不依赖该索引，必须全量读取 mappings 并对重复/未知/active 一律 Conflict；Release 审计核对索引与重复 mapping。
- 本 change 不给 `CreateSeckillReservation` 额外增加“RELEASE_HOLD ledger 存在则拒绝”的校验；不得从 `EXPIRING` 创建订单、确定分类与旧 RPC drain/quiesce 一起构成跨服务 fence。若后续要把 Inventory 做成完全自足的防线，应另开 change 并补测试。
- Order 创建合同假设：`CreateSeckillOrder` 的 gRPC `InvalidArgument` 只发生在请求校验阶段，早于任何 Inventory reservation/Order 写入，且同一请求不能同时成功提交；真实 Order/Inventory 合同测试固定这一点。未来若改成状态依赖错误或写入后错误，必须修订本 ADR。
- Order 查询的线性一致性假设：若 Order 刚提交而读取可能落后，不能把 NotFound 作为“无订单”的充分证据。只有写入前 gRPC `InvalidArgument` + 成功 NotFound 才能置 `FAILED`；不确定/查询失败保持 `ORDERING`。旧 Worker/consumer 或外部直接写 Order 不在新协议保证内；发布时完整二进制 drain、确认旧 `CreateSeckillOrder` RPC quiesce，并审计。
- Redis 是准入镜像而非库存权威；本 ADR 不改变现有 Redis<available 只报告的对账策略，只增加取消投影的幂等补偿。若补偿失败，保持可重试并最终由同一 token 幂等修复。
- 已 `EXPIRED` 历史记录和超过流保留期的消息不可由本协议自动修复；需要 operator 审计/runbook。
- Redis 准入 key/用户标记过期后，晚到的取消/过期补偿可能成为 no-op；现有 reconcile 对 Redis<available 只报告，不自动上调。该残余进入 runbook/AC-10，不在本 ADR 假装保证永久可追回。
- `order.paid`/`order.cancelled` 的 consumer DLQ 没有自动 replay；长时间 Redis/DB 故障超出 consumer 重试后需 operator 路径。

## 兼容/回滚

- 无 schema/proto/event 变更；新状态为既有 `status` 的取值，`EXPIRING` 需要显式处理未知状态；读路径不合成状态。Inventory 仅修改现有 `ReleaseSeckillHold` disposition（SPEC-0028 pending delta）。
- 滚动发布：必须排空/替换**完整 seckill 二进制**（Worker、过期、cancelled consumer），不是只替换部分 goroutine；旧 Worker/expiry 不识别 `EXPIRING`、旧 cancel consumer 不补偿 Redis。混合版本不在保证内。发布/回滚 plan 必须先处理 `ORDERING`/`EXPIRING`/未补偿记录。Inventory disposition 先部署；新 seckill 运行期间不得回滚 Inventory。
- 回滚代码前必须确认无 `ORDERING`/`EXPIRING` 残留、无 pending cancel 补偿；先停新 seckill，再回滚 Inventory。否则旧 no-op 可能误释放、跳过 replay 或不补偿。已完成的 Order/Inventory 业务事实不回滚；不删除审计证据。
- 发布前需在目标库审计 legacy `EXPIRED`+order、legacy `CANCELLED`（补偿证据不足）、legacy `ISSUED`+DLQ、orphan Inventory mapping/no Order、重复 `(activity_id, ref_no)` mapping、未知 mapping 状态，并核对 `uk_seckill_order_ref`；逐候选 human accept/repair，结果进 Release gate；不自动恢复/释放已终态。

## 验证

- 决策 1/2/3 → SECK-REC-01/02/03/08：真实 MySQL+JetStream Worker seam、真实 gRPC Order/Payment 错误分类、重启/超时/订单已提交/未提交分支；真实 Order/Inventory 合同测试证明 invalid request 的 `InvalidArgument` 写入前且不能与成功提交共存、valid request 经真实 Inventory 不返回 `InvalidArgument`；post-admission activity/command immutability 测试（DRAFT-only、admission/republisher/replay/requeue 一致字段）；同命令并发仅幂等不写 raced `FAILED`；`InvalidArgument` 后 GetOrder found 不 `FAILED`；legacy/external `FAILED`+Order 防御性修复、`EXPIRED`+Order 不修复；CreateIntent/markOrdered 后 NotFound 不失败；终态 `CANCELLED` 补偿顺序均有负例/0 副作用断言；红先行、同 head 两次、`-race`。
- 决策 4 → SECK-REC-05：真实 MySQL/Redis + 真实 Order/Inventory 边界（Payment 失败可在真实 gRPC 边界注入）；60s lease、captured version fence、20s 单行预算、lease takeover；Inventory 使用真实 migration chain，并另用无 `uk_seckill_order_ref` 的 fixture 覆盖历史重复；全量 mappings 下约定外 active/unknown/重复 → Conflict，恰好一条 RELEASED 成功、零 mapping 释放，mapping-without-reservation/重复不静默过期；失败 fail-closed；读路径不合成 `EXPIRED`。
- 决策 5 → SECK-REC-04/06：真实 NATS 事件 + MySQL 消费者幂等、乱序/重复/终态/`EXPIRING` 保护、已 `ORDERED` no-op、空 `order_no` 不匹配、Redis 补偿恰好一次；Inventory 释放仍由 Inventory consumer。
- 决策 6 → SECK-REC-07：真实 NATS JetStream 上验 `FAILED→ORDERING`（无 `ISSUED`）/`ORDERING`，legacy `ISSUED`/`EXPIRING`/终态全部跳过且保留 DLQ，publish 失败后的重试、去重与删除时机。
- 决策 7 → SECK-REC-09/10：stale 指标区分有无 `order_no`；runbook/目标库审计/逐候选接受，覆盖重复 ref mapping、未知 mapping 状态、`uk_seckill_order_ref` 是否存在、operator 原始 payload trust boundary；`governance_check` 与 Release merge proposal；不得把已终态历史自动恢复纳入自动测试通过条件。
- 批量非首项、CI 新测试过滤与 required env、T031 post-implementation 定位均有专门任务/证据；T031 不冒充 red-first。
- 高风险独立审查：实施前 PRE-REVIEW 与实现后 CODE-REVIEW；所有新 AC 在审查前保持未验证。

## 后果

- 资格多一个内部 `EXPIRING` 状态，需要监控卡住的行并运行租约重试；每行 20s 预算，lease 60s；Worker/过期/消费者状态分支增加，但每个状态只有一个写入方。
- 观测指标 `mall_seckill_qualification_stale{status,order_no_present}` 以 `ORDERING` >5 分钟、`EXPIRING` >2 分钟为阈值，仅告警/runbook，不自动释放。
- Order 读取增加依赖：过期 Worker 在释放前必须读 Order，Order 不可用时宁可暂缓释放（fail-closed），可能延迟库存可用但不能制造超卖。
- 订单存在但支付意图未准备好的命令仍会进 DLQ，操作员可见；支付/订单事件与 replay 负责收敛。
- 取消后 Redis 准入镜像可恢复，但 Inventory 释放、库存对账所有权不变。
- 需要发布前排空完整 seckill 二进制并确认旧 Order RPC quiesce、Inventory disposition 先上线、审计已终态/orphan 历史并逐候选接受；不自动迁移/复活。
- `uk_seckill_order_ref` 可能因历史重复而被条件迁移跳过；新 disposition 全量读取 mappings 并对重复/未知 fail closed，因此未修复的重复 mapping 会保留 `EXPIRING` 待人工处理，不能靠唯一索引静默越过。
- 本 ADR 不取代 ADR-0017/0044；补充资格订单归属、过期 claim/version fence、订单事件投影、replay 与 Inventory `ReleaseSeckillHold` disposition。ADR-0052 批准前，SPEC-0033/SPEC-0028 的 pending delta 不是现行行为。
