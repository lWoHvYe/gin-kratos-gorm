---
id: SPEC-0024
title: INV-44 多组订单组级库存释放
status: approved
version: 1.0.0
updated_at: 2026-12-20
owner: lead
supersedes: ["SPEC-0028 INV-AC-13"]
superseded_by: null
adr: [0042]
change_id: INV-44-MULTI-01
approved_by: human
approved_at: 2026-12-19
---

# Feature Specification: INV-44 多组订单组级库存释放

> **权威分类（2026-12-20，ADR-0046）**：本文件是 change packet，已于 **2026-12-20 merged**：Order 侧行为/AC 合入 [SPEC-0018 §13](../0018-order-lifecycle/spec.md)；Inventory 侧行为/AC 合入 [SPEC-0028 §3.4/§4](../0028-inventory/spec.md)；[SPEC-0002 §3 INV-44](../0002-payment-settlement-admission/spec.md) 更新现行语义/指针（不复制跨模块 AC）；[SPEC-0001 §16.2](../0001-fulfillment-quantity-split/spec.md) 的 `INV-44-MULTI-01` gap 标 closed。本文件保留为 change packet / 审计历史，不再作为唯一长期权威。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| ADDED | SPEC-0018 §13 / INV44-AC-1 | Order 多组 PRE 为触发组产生唯一 `group_reservation_full`，仅含该组 items，不产生 order-scope 请求 | merged 2026-12-20；已验证（reviewer-inv44-code-01 2026-12-19） |
| ADDED | SPEC-0018 §13 / INV44-AC-2 | 单组（含多 warehouse fixtures）/legacy 单组保持 `order_reservation_full` 与旧行为 | merged 2026-12-20；已验证 |
| ADDED | SPEC-0028 §3.4/§4 / INV44-AC-3 | Inventory 只释放触发组预留，同订单其他组不变且可独立释放 | merged 2026-12-20；已验证 |
| ADDED | SPEC-0018 §13（Order 段）/ SPEC-0028 §3.4/§4（Inventory 段）/ INV44-AC-4 | 同 `refund_id` 重放不重复 append；不同组并发释放各一次，无跨组影响 | merged 2026-12-20；已验证 |
| ADDED | SPEC-0018 §13 / INV44-AC-5 | POST/REVIEW 不发 release；四类 PRE 来源走同一 group-scope 路径；legacy_24h 多组不写并保留 follow-up | merged 2026-12-20；已验证 |
| ADDED | SPEC-0028 §3.4/§4 / INV44-AC-6 | group-scope 非法/缺失/数量不符/多 warehouse/组不匹配按校验矩阵 permanent→DLQ，不静默成功 | merged 2026-12-20；已验证 |
| MODIFIED | SPEC-0002 §3 INV-44 | 保留原高层不变量，追加多组 group-scope 现行语义与 SPEC-0018/SPEC-0028 canonical 指针；不复制跨模块 AC | merged 2026-12-20 |
| MODIFIED | SPEC-0001 §16.2 `INV-44-MULTI-01` | `[DEFERRED]` gap 标 `CLOSED`（SPEC-0024 delta merge）；原文与历史 AC 状态保留 | closed/merged 2026-12-20 |
| MODIFIED | SPEC-0028 §7/§8 G7、顶部状态 | G7 由 pending 改 closed；记录已合入；其它 gaps 不变 | merged 2026-12-20 |
| MODIFIED | specs/README.md canonical inventory | SPEC-0024 行 merge 状态 `merged 2026-12-20`；0002/0018/0028 备注同步；保留 change packet 历史 | merged 2026-12-20 |

| MODIFIED (AC supersession) | SPEC-0028 §4.1 / `INV-AC-13` | 原候选 AC 被 group-scope AC 替代，标 historical 并指向 INV44-AC-3/4/6 | merged 2026-12-20（human approved） |

> `supersedes: ["SPEC-0028 INV-AC-13"]`：原 `INV-AC-13` 与合并后的 group-scope AC 重叠，标 historical 并在 SPEC-0028 §4.1 指向 `INV44-AC-3/4/6`；`INV-AC-12` 的 Inventory 旧 `order_reservation_full` 行为仍保留为未验证候选，不 supersede。旧单组语义保留。

**Feature Branch**: `0024-inv44-multi-group-release`  
**Created**: 2026-12-19  
**Status**: Approved v1.0.0（human 2026-12-19 批准；contract B 重开轮 PASS at 8d75879）；canonical merged 2026-12-20
**Input**: open-work P2-10 / SPEC-0001 §16.2 `INV-44-MULTI-01`；继承 [SPEC-0002 INV-44](../0002-payment-settlement-admission/spec.md) 与 [ADR-0007 §5.7](../../docs/adr/0007-payment-settlement-admission.md)，不修改 SPEC-0002 的既有 AC/INV。

## 0. 目标 / 非目标

**目标**

- 多组履约订单中，一个**未离仓**组退款准入成功（`PRE_SHIP_REVOKED`）后，Order 产生该组的持久释放请求，Inventory 只释放该组的预留；不得因为订单还有别的组而永久保留。
- 保留现有所有权：Order 是释放请求的持久 producer，Inventory 是释放/补偿确认的唯一执行者；不把库存状态回写责任移回 Order。
- 保持单组既有语义不退化，并让多组 group-scope 的请求、重试、重放、失败路径可执行、可观测、无跨组泄漏。

**非目标**

- 不在任一单组退款时释放整张多组订单的所有预留。
- 不改变已离仓组的回库/restock 流程，不改变 `AC-27/AC-27A` 的关闭谓词。
- 不做生产数据回填/scan worker；不处理生产 cutover；不新增公开 RPC。
- 不改变退款金额、许可、运单或 Payment 执行路径；不把 legacy_24h 多组释放纳入本轮。

## 1. 背景与当前缺口

`SPEC-0002` INV-44 要求未离仓组的预留由 Inventory 释放，订单负责先产生 durable release request。当前 `internal/services/order/refund_release.go` 的 `appendRefundReleaseTx` 在 `groupCount != 1` 时只记录 `log.Warn("multi-group refund keeps inventory reservations (P1/manual)")` 后返回：**不发 outbox、无重试、无人工队列**。这使多组订单在退款后预留永久滞留，属于已知行为缺口，不是实现细节。

当前数据模型与事实：

- 组由 `order_fulfillment_groups` + `order_items.fulfillment_group_no` 表达；创建校验要求同一订单不同组的 warehouse 不重复，且每个 item 的 warehouse 必须等于其组的 warehouse（`internal/services/order/service.go:1261-1271`）。数据库没有 `(order_no, warehouse_id)` 唯一键；读取时仍需验证，不能把创建校验当成 DB 约束。
- **单组订单可带多 warehouse items**：现有 `TestAdmitRefundSingleGroupEmitsImmediately`/`TestAdmitRefundSystemZeroWritesOrderLevelRelease` 等单组 fixtures 的 G1 含 W1+W3，并断言 `order_reservation_full`。因此“warehouse 唯一=组”只可用于**多组订单的 group-scope 边界**，不能拿来改写单组行为。现有 `seedReleaseGroup` fixture 把 group warehouse 固定为 1，新增多组 fixtures 必须修正（见 §8 baseline_impact）。
- Inventory `stock_reservations` 的唯一键/查询键是 `(order_no, sku_id, warehouse_id)`，当前没有 group 列；单组 release 事件带 order 的全部 items。
- 事件 `events.RefundReleaseRequested` 目前只接受 `release_scope=order_reservation_full`，validator/consumer 拒绝 `group_count != 1`；`hasOrderReleaseEventTx` 按 order 维度去重。outbox 会在 7 天后清理（`pruneAfter`），不能作为 durable 幂等账本。

## 2. 行为要求与确定性 scope 矩阵

### 2.1 订单组数 × 来源 → scope

| `group_count` | 来源 | PRE 准入结果 | 行为 |
|---|---|---|---|
| 1 | tcc / system_zero / system_shortage / aftersale | `PRE_SHIP_REVOKED` | **保持** `order_reservation_full`，可覆盖该单组订单的全部 warehouse items；不改 scope |
| 1 | legacy_24h | 既有 legacy 路径 | **保持**既有单组 order-scope/worker 行为，不改 |
| >1 | tcc / system_zero / system_shortage / aftersale | `PRE_SHIP_REVOKED` | 新增 `group_reservation_full`，仅触发组 Gx；一次 refund admission 至多一条 |
| >1 | legacy_24h | — | 不在本轮：当前 `legacy_resolution_worker.go` 的 `errLegacyCompensationBlocked` 保持，不写 release；登记 follow-up `LEGACY-24H-MULTI-01` |
| 任意 | 任意 | POST / REVIEW_REQUIRED / 非终态 | 不发 release（现有规则不变） |
| 任意 | unsupported | — | `refundReleaseSource` 拒绝并使 admission 事务回滚，不写 |

**多组 group-scope 的前置条件（所有条件同时满足）**：

- `group_count > 1`，触发组 `Gx` 存在；其 order items 非空；
- `Gx` 的 items 全部属于同一 warehouse，且该 warehouse 等于 `Gx.warehouse_id`（不满足就 fail-closed：此请求失败，不得退回 order scope 或猜测释放）；
- `refund_id` 对应的 `order_refund_admissions` 是本次持锁准入写入的 `PRE_SHIP_REVOKED` 终态；
- 不释放 POST/已离仓组，不释放同订单其他组的预留。

**单组保护**：单组订单（包括单组内多 warehouse 的现有 fixtures/历史数据）永远不进入 group scope；`order_reservation_full` 的整单语义与既有校验保持。

### 2.2 幂等 / 并发 / 所有权

1. `release_id=rr:<refund_id>` 仍是确定性 correlation key；**outbox 不是幂等账本**。group scope 的同 refund 幂等由 `order_refund_admissions.refund_id` 的主键、订单锁和 terminal replay 保证：`AdmitRefund` 在同一事务里只在一个 refund 从 PENDING→terminal PRE 的路径调用 `appendRefundReleaseTx`，重放/并发对同一 refund 返回已有 terminal admission，不重新 append。outbox 清理后同 refund 重放也不得再 append。
2. 单组 `order_reservation_full` 仍保留现有 `hasOrderReleaseEventTx(order)` 的订单级 guard（保持旧行为）；**多组 group scope 不使用 order-level guard**，同订单不同组各自按 refund_id 独立请求。
3. 同组不同 refund_id 的新 PRE admission 允许产生新的 group-scope 请求；Inventory 对已 `RELEASED` 的组状态是 no-op，所以“跨 refund_id 最多一次”不作为本 Spec 的承诺；承诺是**同 refund_id 至多一次、真实释放次数至多一次**。
4. 多组并发退款：G1/G2 各自的请求互不吞、互不误释放；Inventory 预留状态机串行化每个 (order,sku,warehouse) 的释放。

## 3. AC（待实现；状态由审查者写）

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| INV44-AC-1 多组 PRE：Order 为触发组产生唯一 `group_reservation_full`，仅含该组 items；不产生 order-scope 请求 | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestMultiGroupRefundWritesGroupScopedRelease`、`TestMultiGroupOtherPRESourcesEmitGroupScope` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-2 单组（含多 warehouse fixtures）/legacy 单组保持 `order_reservation_full` 与旧行为，不回归 | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestAdmitRefundSingleGroupEmitsImmediately`、`TestAdmitRefundSystemZeroWritesOrderLevelRelease`、`TestAdmitRefundRemoteAdmissionPreWritesOrderLevelRelease` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-3 Inventory 只释放触发组的预留；同订单其他组的预留/状态不变，G2 后续可独立释放 | 已验证 | test | `internal/services/inventory/refund_release_consumer_test.go`：`TestRefundReleaseHandlerGroupScopeReleasesOnlyTriggeringWarehouse`、`TestRefundReleaseHandlerGroupScopeConfirmedUsesMatchingQuantity`；`internal/integration/inv44_multi_group_release_test.go`：`TestINV44MultiGroupRefundReleaseSeam` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-4 同 refund_id 重放（含 terminal replay/outbox 清理后）不重复 append；不同组并发释放各一次，无跨组影响 | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestMultiGroupConcurrentRefundsWriteGroupScopedReleases`、`TestMultiGroupRefundReplayAfterOutboxCleanupDoesNotAppend`；`internal/services/inventory/refund_release_integration_test.go`：`TestRefundReleaseConsumerGroupScopeConcurrentGroups` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-5 POST/REVIEW 组不发 release；多组的四个 PRE 来源走同一条 group-scope 路径；legacy_24h 多组不写 release 并保留 follow-up | 已验证 | test | `internal/services/order/refund_release_integration_test.go`：`TestMultiGroupZeroRefundWritesGroupScopedRelease`、`TestMultiGroupOtherPRESourcesEmitGroupScope`、`TestMultiGroupPostDoesNotWriteReleaseOutbox`、`TestMultiGroupReviewRequiredDoesNotWriteReleaseOutbox`；`internal/services/order/legacy_resolution_worker_test.go`：`TestLegacy24hMultiGroupStaysBlockedWithoutRelease` | reviewer-inv44-code-01 2026-12-19 |
| INV44-AC-6 group-scope 的非法/缺失/数量不符/多 warehouse/组不匹配按 §5 矩阵 permanent→DLQ，不静默成功 | 已验证 | test | `internal/services/inventory/refund_release_consumer_test.go`：`TestRefundReleaseHandlerGroupScopeRejectsMissingAndQuantityMismatch`、`TestRefundReleaseHandlerGroupScopeValidatesAllItemsBeforeAnyMutation`、`TestRefundReleaseHandlerGroupScopeReleasedIsNoOp`；`internal/platform/events/refund_release_test.go`：`TestRefundReleaseContractRejectsInvalidGroupScope` | reviewer-inv44-code-01 2026-12-19 |

## 4. 状态所有权与边界

| 状态/动作 | 唯一写入方 | 约束 |
|---|---|---|
| release request（outbox） | Order | 与 `AdmitRefund` 同事务；group scope 按 refund_id 产生，不丢弃 |
| 库存预留 `stock_reservations` | Inventory | 按组/仓释放；Order 不直接写库存 |
| refund admission / 组退款状态 | Order | 不因释放请求改变 |
| Payment / 许可 / 运单 | 各自原所有者 | 本 change 不改语义 |

**组/仓身份（Clarify Q1 的精确化）**：多组订单的每组只有一个 warehouse，`group.warehouse_id` 是组边界；Order producer 读取并校验该不变量。Inventory 数据库看不到 `order_fulfillment_groups`/`order_items`，所以 Inventory 只能验证事件自身一致（同一 group scope 的 items 同 warehouse、covered=group_no、数量等），**不能**独立验证 group↔warehouse 映射；该项依赖 Order 的事务内校验与测试。若历史数据不满足该不变量，按 §8 stop condition 停并另案，不猜测释放。

## 5. 校验 / 错误矩阵（按 scope）

| scope | 输入/状态 | 行为 |
|---|---|---|
| `order_reservation_full`（单组旧行为） | 缺预留行 | 保持既有 no-op（已知 missing-reservation metric 缺口仍归 Developer/2026-12-31，本 change 不关闭） |
| `order_reservation_full` | quantity 不符/`RELEASED`/unknown | 保持既有语义：quantity 只作 audit input；`RELEASED` 幂等 no-op；unknown permanent |
| `group_reservation_full` | 缺预留行 | **permanent → DLQ，不 ACK 成功**，不得把未释放当成功 |
| `group_reservation_full` | reservation quantity 与事件 item quantity 不符（按 sku/warehouse 合计） | **permanent → DLQ，不调用 Release/Confirm** |
| `group_reservation_full` | items 为空/多 warehouse/重复 sku/`covered_group_nos` 不是 `[group_no]`/group_count ≠ 1 | validator/permanent → DLQ |
| `group_reservation_full` | `RELEASED` | 幂等 no-op（同 refund 重放不重复释放） |
| `group_reservation_full` | `HELD`（校验通过） | 调用既有 Release（按该 warehouse 的预留） |
| `group_reservation_full` | `CONFIRMED`（校验通过） | 调用既有 TccCancelConfirm（使用该组 reservation 的权威 quantity） |
| 任意 scope | 无法识别的 scope、schema、永久数据不一致 | permanent → DLQ，不猜测 |

`group_reservation_full` 的 Producer 侧必须验证组存在、组 items **完整**（覆盖该组全部 items、不得只取部分）且非空、同一 warehouse、warehouse = group.warehouse_id、refund admission 为 PRE。Inventory 不跨库查询；Producer 验证与事件 validator/consumer 校验共同构成边界。旧 `order_reservation_full` 的 missing-reservation no-op 是显式保留的旧语义，不与 group scope 的 fail-closed 混淆。

## 6. 发布 / 回滚 / 兼容

1. **上线顺序**：先滚动部署能识别并正确执行 `group_reservation_full` 的 Inventory consumer（全部实例确认），等待旧 consumer 退出；再部署写 group-scope 的 Order producer。无 feature flag。
2. **回滚顺序**：一旦 Order producer 可能已经写 group scope，**不得先把 Inventory consumer 回滚到不识别 group scope 的版本**（旧 validator 会把它 `consumer.Permanent`→DLQ，admission 已提交，重放要人工）。正确顺序：先回滚/停 Order producer 到旧版本并确认无新 group-scope 产生 → 确认 outbox 无未发布 group-scope、无 in-flight/consumer DLQ 未处理 → 才能回滚 consumer。
3. **已发/在途/DLQ**：group-scope 事件是已提交 admission 的 durable 请求，不得 purge；若旧 consumer 已误拒，恢复新 consumer 后按 DLQ/重放流程处理。停止条件：consumer 未全量升级、存在旧 consumer 实例、任何 group-scope 事件无消费者、或需要回滚 consumer 但 producer 仍可能写入 → 停（不得继续/不得回滚）。
4. 兼容：旧 `order_reservation_full` 事件、单组/legacy 单组路径保持；group scope 只由新 producer 对新多组路径产生。未修改 SPEC-0002 的 AC/INV。

## 7. Clarify decisions（2026-12-19 human 已确认；R1 修订后于 2026-12-19 经 human 重确认）

**Human re-confirmation（可追溯记录）**：contract B R2 的 B1R 指出 v0.3.0 改写了已确认的 Q1/Q3/Q4/Q5 文本后沿用了旧 human 确认。2026-12-19，human 在本会话明确选择「重开一次契约 B，并确认以上四点」；确认的新文本就是本表 Q1/Q3/Q4/Q5 的 `decision`（以及 §2.1/§2.2/§5/§6 的对应规则）。这条重确认发生在 B R1 修订之后，不与 v0.2.0 的初次确认混同；同一会话中 human 也作出 2-FAIL 的「重开一次契约 B」裁决。本节为这次 human 确认/裁决的记录，B 不代批。

| question | decision (proposal) | owner | status(open/closed) | approved_by | date |
|---|---|---|---|---|---|
| Q1 组与库存预留如何对上：沿用“同订单 warehouse 唯一=组” invariant，还是给 reservation 加 group_no/迁移？ | 多组按组边界使用 warehouse 唯一不变量；不给 reservations 加 group_no、不做迁移；**单组保留 order scope，即使单组含多 warehouse**；读取时校验，历史数据违反则 fail-closed 并另案 | human | closed | human（R1 修订后重确认） | 2026-12-19 |
| Q2 新事件语义：新增 `release_scope=group_reservation_full`，还是复用 `order_reservation_full` 并仅缩小 items？ | 新增 `group_reservation_full`；旧 `order_reservation_full` 的整单语义（单组）不变 | human | closed | human | 2026-12-19 |
| Q3 幂等去重：`hasOrderReleaseEventTx(order)` 改为按 `release_id`（`rr:<refund_id>`）检查；是否每个 group 退款一个 release_id？ | `release_id=rr:<refund_id>` 作 correlation；**group scope 的 durable 幂等权威是 `order_refund_admissions` PK(refund_id)+订单锁+terminal replay，不是可 prune 的 outbox**；单组 order scope 保留 `hasOrderReleaseEventTx(order)` guard，同订单不同组各一条 | human | closed | human（R1 修订后重确认） | 2026-12-19 |
| Q4 覆盖范围：TCC/system_zero/system_shortage/aftersale 都走多组 group scope；legacy_24h 是否也扩展到多组？ | 多组四个 PRE 来源走 group scope；单组四来源保持 order scope；legacy_24h 多组暂不释放并登记 `LEGACY-24H-MULTI-01` | human | closed | human（R1 修订后重确认） | 2026-12-19 |
| Q5 上线顺序/回滚：是否先上可接受新 scope 的 Inventory consumer，再上 Order producer；要不要 flag？ | Inventory consumer 先行；不加 feature flag；回滚必须 producer 先行（§6） | human | closed | human（R1 修订后重确认） | 2026-12-19 |

## 8. baseline_impact / stop_conditions / AC→check（B R1 B5 要求）

### baseline_impact

- 需要重写（不是“现有测试保持”）的多组旧断言：
  - `internal/services/order/refund_release_integration_test.go:173` `TestMultiGroupRefundDoesNotWriteRelease`
  - `:207` `TestMultiGroupConcurrentRefundsDoNotWriteRelease`
  - `:553` `TestMultiGroupZeroRefundDoesNotWriteRelease`
  它们当前断言多组写 0 条 release；在新契约下改为断言触发组产生 group-scope 请求/允许各一条，并保留“不释放其他组”的负例。
- `seedReleaseGroup` 目前固定写入 `warehouse_id=1`（`:66`）；新增/改写的多组 fixtures 必须传正确 warehouse，且 items 与组 warehouse 一致。既有单组多 warehouse fixture（`:242`/`:339` 等）仍覆盖 `order_reservation_full`，不改成 group scope。
- `internal/services/inventory/refund_release_consumer_test.go:109` 的 missing/reservation no-op 测试只保留给旧 `order_reservation_full`；新增 group-scope 缺失/数量不符/多 warehouse 的 permanent→DLQ 测试。
- `internal/platform/events/refund_release_test.go` 现有合法 payload 覆盖旧 scope；新增 `group_reservation_full` 合法/非法矩阵。
- `docs/open-work.md` P2-10：In-flight pilot 指向 SPEC-0024；`LEGACY-24H-MULTI-01` 独立登记（owner lead / expiry 2026-12-31）。
- 受影响 active Spec：不修改 SPEC-0002 AC/INV 状态；本 change 只补 INV-44 的多组缺口/新 AC。

### stop_conditions

- 多组订单的 group↔warehouse 不变量被历史数据或新 fixture 证明不成立 → 停；不得猜测、不得退回 order scope；另案设计 schema/迁移。
- consumer 尚未全量支持 group scope、旧 consumer 仍可能在跑、或有 group-scope 请求无人消费 → 停发布。
- 无法证明同 refund terminal replay 不重复 append（含 outbox 清理后） → 停，回到幂等设计。
- 单组 legacy 多 warehouse 行为被改为 group scope 或旧 scope/旧事件回归 → 停。
- 需要回滚 consumer 而 producer 仍可能写 group scope，或 DLQ/在途 group-scope 未处理 → 停，不得回滚。

### AC→check（planned；实现时写入 AC 的检查引用）

| AC | planned check |
|---|---|
| AC-1 | 新增 Order `TestMultiGroupRefundEmitsGroupScopedReleaseForTriggeringGroup`（组 items 完整、其他组不入事件） |
| AC-2 | 既有 `TestAdmitRefundSingleGroupEmitsImmediately` / zero/sources 等单组测试保持；不改成 group scope |
| AC-3 | 新增 Inventory `TestRefundReleaseHandlerGroupScopeReleasesOnlyTriggeringWarehouse` + group/boundary 负例 |
| AC-4 | 新增 replay（terminal/admission after outbox cleanup）+ concurrent G1/G2 测试；断言无重复 append/无跨组释放 |
| AC-5 | 既有 POST/no-release 测试 + multi-group after-sale/zero/shortage/TCC 新增测试；legacy_24h blocking 断言 |
| AC-6 | 新增 missing reservation / quantity mismatch / multi-warehouse / covered-group mismatch 的 permanent→DLQ 测试 |
| 回归 | 现有 `refund_release`/Inventory consumer 测试中非上述旧断言的单组/负例保持 |

## 9. 未决、follow-up 与声明

- 本 Spec 已由 human 批准（v1.0.0）；未修改 SPEC-0002 的 AC/INV 状态；AC 状态按 reviewer 的 code B 报告写入 §3。尚未完成 human Release。
- `SPEC-0002` 是现行 active 契约；本 change 只承接其 INV-44 的多组缺口并引用它，不重写 0002。
- Follow-up `LEGACY-24H-MULTI-01`：legacy_24h 的多组释放仍不处理，owner lead，expiry 2026-12-31（`docs/open-work.md`）；不得把本 change 当作已解决。
- Old `order_reservation_full` missing-reservation metric gap（owner Developer，expiry 2026-12-31）不在本 change 关闭；不得在报告中声称已解决。
- 任何实现改动前必须先完成契约 B、human 批准 Spec+ADR、plan/tasks（含 AC→check/红 seam/负例/退出）与红测试。

## 10. Contract B record

- 2026-12-19：contract B 重开轮 **PASS**（`reviewer-inv44-contract-01`，head `8d75879`；前两轮 B1–B5 已关闭、B1R 经 human 重开/重确认关闭）。本记录不代替 human 对 Spec+ADR 的批准。

## 11. Human approval

- 2026-12-19：human 批准 SPEC-0024 v1.0.0 + ADR-0042 作为 `INV-44-MULTI-01` 的实现基线，进入 plan/tasks（human 会话确认）。

## 12. Code B / AC record

- 2026-12-19：code B 第 2 轮 **PASS**（`reviewer-inv44-code-01`，head `ce8d9e1`；R1 B1 与 N1–N5 复核）。按 reviewer 报告，§3 的 INV44-AC-1..6 写为「已验证」并由 `reviewer-inv44-code-01 2026-12-19` 记录。
- Reviewer 非阻断 N1（`group has no items` fail-closed 子例实际先在 quota 检查被拒，未命中 `loadGroupReleaseItems` 空 items 分支）保留为 follow-up；不改变 AC 判定。
- **Release 未执行**：等待 human 合入/Release 裁决；全仓不是 production Release。（2026-12-19 原文保留；2026-12-20 human 已批准 canonical delta merge）

## 13. Release record

| 项 | 值 |
|---|---|
| release_id | `INV-44-MULTI-01-R1` |
| approved_by | human |
| approved_at | 2026-12-19 |
| scope | SPEC-0024 v1.0.0 / ADR-0042 的 code-level 实现：event contract、Order producer、Inventory consumer、tests/seam；**不包含**生产部署、生产 cutover 或 UAT |
| AC | INV44-AC-1..6 **已验证**（reviewer-inv44-code-01，2026-12-19）；code B 第 2 轮 PASS at `ce8d9e1` |
| known_limitation | N1：`group has no items` fail-closed 子例先在 quota 检查被拒，未命中 `loadGroupReleaseItems` 空 items 分支；生产历史 group↔warehouse 审计未做；seam 不是 NATS/网络/DLQ broker；完整 CI/lint 未在 ce8d9e1 重跑；`LEGACY-24H-MULTI-01` 与 old order-scope missing-reservation metric 仍 follow-up；`human_spot_check` not_run；**不是 production Release** |
| rollback | 回退 `90a77b8..ce8d9e1` 的 code/tests 与相关 docs 提交；无 schema migration，SPEC-0002 AC/INV 未改；ADR/Release record 不删，必要时新 ADR supersede |

## 14. Canonical delta merge record（2026-12-20）

按 ADR-0046/0047 与 human 已批准的 SPEC-0024/ADR-0042 执行 delta merge：Order 侧合入 SPEC-0018 §13，Inventory 侧合入 SPEC-0028 §3.4/§4，SPEC-0002 §3 INV-44 更新现行语义/指针，SPEC-0001 §16.2 `INV-44-MULTI-01` 标 closed。`supersedes` = `["SPEC-0028 INV-AC-13"]`；`INV-AC-13` 标 historical 并指向 `INV44-AC-3/4/6`（AC supersession history 见 SPEC-0028 §4.1）。`INV-AC-12` 保持未验证。上面的 §13 Release record 保留为 2026-12-19 的发布历史，不回写其原始内容。
