# 0042 — INV-44 多组订单组级库存释放（ACCEPTED）

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-19（contract B 重开轮 PASS at 8d75879；human 已批准）** |
| Contract B | **PASS 2026-12-19（重开轮，reviewer-inv44-contract-01，head 8d75879）** |
| Code B | **PASS 2026-12-19（2/2，reviewer-inv44-code-01，head ce8d9e1；AC-1..6 已验证）** |
| Release | **INV-44-MULTI-01-R1 — human approved 2026-12-19（code-level only；not production/UAT）** |
| Change ID | `INV-44-MULTI-01` |
| Tier | 契约 / 实现（R3 高风险：退款、库存、跨服务） |
| Base | `88cb34a` |
| Deciders | human（2026-12-19 已批准） |
| Related | [SPEC-0024](../../specs/0024-inv44-multi-group-release/spec.md)、SPEC-0002 INV-44、ADR-0007 §5.7、ADR-0007 Amendment 1 addendum `INV-44-MULTI-01` |

## 背景

`appendRefundReleaseTx` 对多组订单直接 `return nil`（只 `log.Warn("multi-group refund keeps inventory reservations (P1/manual)")`），因此 INV-44 在多组订单上不成立：组退款后预留永久保留，无 outbox、重试或告警路径。SPEC-0002 INV-44 和 ADR-0007 §5.7 已确定 owner：**Order 负责持久 release request，Inventory 执行 Release/TccCancelConfirm**；本 ADR 只补多组场景的契约和设计。

## 决策（Clarify 已确认；B R1 后修正）

### D1 — scope 选择矩阵（确定性）

| `group_count` | 来源 | PRE | 行为 |
|---|---|---|---|
| 1 | tcc / system_zero / system_shortage / aftersale | `PRE_SHIP_REVOKED` | 保持 `order_reservation_full`（可覆盖单组内多 warehouse）；不改 scope |
| 1 | legacy_24h | 既有路径 | 保持既有单组 order-scope/worker 行为 |
| >1 | tcc / system_zero / system_shortage / aftersale | `PRE_SHIP_REVOKED` | 新增 `group_reservation_full`，仅触发组；每个 refund admission 至多一条 |
| >1 | legacy_24h | — | 不在本轮；`legacy_resolution_worker.go` 的 `errLegacyCompensationBlocked` 保持；follow-up `LEGACY-24H-MULTI-01`（lead/2026-12-31） |
| 任意 | 任意 | POST / REVIEW_REQUIRED / 非终态 | 不发 release |
| 任意 | unsupported | — | `refundReleaseSource` 拒绝并回滚 admission |

**单组是旧语义保护区**：单组 fixtures/历史数据可以有多个 warehouse；它们继续 `order_reservation_full`，不进入 group scope。`insertFulfillmentGroups`/CreateOrderInner 创建校验禁止同订单重复 group warehouse 且要求 item warehouse = group warehouse（`service.go:1261-1271`）；该不变量只用于**多组**的 group-scope 边界，不是 DB 约束，读取时仍须验证。

### D2 — 事件和 producer

- `RefundReleaseRequested` 增加 `release_scope=group_reservation_full`：
  - `group_count=1`（本请求覆盖组数，不是订单总组数）；
  - `group_no=触发组`、`covered_group_nos=[group_no]`、`release_id=rr:<refund_id>`；
  - items 仅来自该组、非空，全部同 warehouse；Order 必须在事务内验证 warehouse=group.warehouse_id 且 items 完整。
- 多组 PRE（四来源）由 `appendRefundReleaseTx` 写一条 group scope；不再因 `group_count>1` no-op。POST 不写。旧 `order_reservation_full` 语义不改。
- 多组 group scope 生产路径**不**读取 `hasOrderReleaseEventTx(order)`。该 order-level guard **只保留给单组 order scope**。
- **幂等权威不是 outbox**：group scope 依赖 `order_refund_admissions` 的 `refund_id` PK + 订单锁 + terminal replay；`appendRefundReleaseTx` 仅在该 refund 从 PENDING→terminal PRE 的同一事务调用一次。outbox 7 天后被 prune，重放同 refund 仍返回 terminal admission、不 append。`release_id=rr:<refund_id>` 是确定性 correlation，不单独用作 durable 幂等存储。同组不同 refund_id 的新 PRE admission 可再发；Inventory 的 `RELEASED` 状态对同组重复释放是 no-op（不承诺跨 refund_id 的 at-most-once，承诺同 refund_id 至多一次、实际释放至多一次）。

### D3 — Inventory 校验和错误矩阵

| scope | 条件 | 结果 |
|---|---|---|
| `order_reservation_full`（旧单组） | 缺预留行 | 保持既有 no-op；missing-reservation metric gap 仍 owner Developer/2026-12-31，本 change 不关闭 |
| `order_reservation_full` | quantity 不符/`RELEASED`/unknown | 保持既有语义：quantity 只作 audit input；`RELEASED` 幂等 no-op；unknown permanent |
| `group_reservation_full` | 缺预留行 | **permanent → DLQ，不 ACK 成功** |
| `group_reservation_full` | reservation quantity ≠ 事件 item quantity（按 sku/warehouse 合计） | **permanent → DLQ，不调用 Release/Confirm** |
| `group_reservation_full` | items 空/多 warehouse/重复 sku/`covered_group_nos` ≠ `[group_no]`/group_count ≠ 1 | validator/permanent → DLQ |
| `group_reservation_full` | `RELEASED` | 幂等 no-op |
| `group_reservation_full` | `HELD` 校验通过 | 既有 Release（该 warehouse 的预留） |
| `group_reservation_full` | `CONFIRMED` 校验通过 | 既有 TccCancelConfirm（该组 reservation 权威 quantity） |
| 任意 | 非法 scope/schema/永久不一致 | permanent → DLQ |

Inventory 只能验证事件自身一致；无法跨库查看 `order_items`/`order_fulfillment_groups`，所以 group→warehouse 的事实由 Order producer 的事务内校验 + 测试负责，不能把它说成 Inventory 的独立校验。旧 order scope 的 missing no-op 必须按 scope 明示保留，不得掩盖 group scope 的 fail-closed。

### D4 — 上线 / 回滚

- 先滚动部署可接受并正确执行 `group_reservation_full` 的 Inventory consumer（全实例确认、旧实例退出），再部署 Order producer；不加 feature flag。
- 一旦 producer 可能写 group scope，**不得**先把 Inventory consumer 回滚到不识别 group scope 的版本：旧 validator 会 Permanent→DLQ，而 admission 已经提交。
- 回滚顺序：先停/回滚 Order producer 到旧版本 → 确认 outbox 无未发布 group-scope、无在途/DLQ 未处理 → 才能回滚 consumer。group-scope outbox 是已提交 admission 的 durable 请求，不得 purge；旧 consumer 误拒后恢复新 consumer，再按 DLQ/重放处理。
- Stop condition：consumer 未全量升级/仍有旧实例/group-scope 无消费者，或需回滚 consumer 但 producer 仍可能写 → 停。

## 状态所有权（不变）

| 事实/动作 | 唯一 owner |
|---|---|
| refund admission / release request outbox | Order |
| 库存预留释放/补偿确认 | Inventory |
| Payment/许可/运单/退货回库 | 各自原 owner（本 change 不改） |

## 备选与否决

- **复用 `order_reservation_full` 并把 items 缩到 G1**：字面整单语义与实际不符，validator/consumer 会误当旧 scope；拒绝。
- **把单组也改成 group scope**：单组现有测试/历史数据允许一个组内多个 warehouse，会破坏已批行为并造成回归；拒绝。
- **给 `stock_reservations` 增加 group_no 并回填**：本 change 不做；仅当多组 group↔warehouse 不变量被证明不成立时，另案设计 schema/迁移（stop condition）。
- **任一单组退款就释放整单预留**：会释放仍在履约其他组的库存，造成超卖；否决。
- **仅在所有组退款后整单释放**：不能解决部分组退款后预留长期保留；否决。
- **把 outbox 的 release_id 查询当幂等账本**：outbox 7 天 prune，非 durable；否决。

## 验证与 baseline_impact

- 不能声称“现有测试全部保持”：`TestMultiGroupRefundDoesNotWriteRelease`、`TestMultiGroupConcurrentRefundsDoNotWriteRelease`、`TestMultiGroupZeroRefundDoesNotWriteRelease` 正是旧 no-op 断言，需重写（`refund_release_integration_test.go:173,207,553`）。`seedReleaseGroup` 固定 warehouse_id=1，需改成支持正确 group warehouse；单组多 warehouse 的旧 fixtures 保持 order scope，不转 group scope。
- Inventory `TestRefundReleaseHandlerSkipsReleasedAndMissingReservations` 只保留给旧 order scope；group scope 新增 missing/quantity/multi-warehouse/covered 的 permanent→DLQ 测试。
- `internal/platform/events/refund_release_test.go` 旧 payload 为 order scope；新增 group scope 合法/非法测试。
- 完整 AC→check / stop_conditions / baseline_impact 见 SPEC-0024 §8。
- 需要独立 B：R3 高风险 contract B（已 FAIL R1，本版修正后复审）+ 后续 code B、A-Preflight、真实 seam E2E/负例/并发；当前无实现、无行为测试，不声称 outcome 或 AC verified。

## 后果

- 多组订单的 PRE 退款不再 silent no-op；每个预解组按 group scope 精确释放，且可重试、可审计。
- 变更 `internal/platform/events` scope/validator、Order producer、Inventory consumer 与测试；不改退款/许可/运单/支付状态所有权；不做 schema 迁移（若 group↔warehouse 不变量不成立则停止另案）。
- 不把 outbox 作为幂等权威、不用 order-level guard 卡多组、不让旧 consumer 回滚误伤已提交请求。

## Clarify 结论（2026-12-19 human 已确认；R1 修订后于 2026-12-19 经 human 重确认）

**Human re-confirmation（可追溯记录）**：contract B R2 的 B1R 指出 v0.3.0 改写了 Q1/Q3/Q4/Q5 的已确认文本却沿用旧确认。2026-12-19 human 在本会话选择「重开一次契约 B，并确认以上四点」；确认的新文本即本 ADR 和 SPEC-0024 §7 的 Q1/Q3/Q4/Q5 文本。该重确认发生在 B R1 修订之后，不与 v0.2.0 初次确认混同；同一会话 human 还作出 2-FAIL 的「重开一次契约 B」裁决（AGENTS §2.2/§8）。B 不代批；新的确认/裁决记录保留在 SPEC-0024 §7。

1. 组↔仓库：多组沿用现有 warehouse 唯一不变量；不加 group 列/迁移。单组可含多 warehouse，保持 order scope。
2. 新 scope：`group_reservation_full`；旧 `order_reservation_full` 保持单组整单语义。
3. 幂等：release_id 作 correlation；durable authority 为 `order_refund_admissions` PK(refund_id)+订单锁+terminal replay；单组保留 order-level guard，多组按 refund 独立。
4. 来源：多组四类 PRE 走 group scope；单组四类保持 order scope；legacy_24h 多组暂不释放并登记 `LEGACY-24H-MULTI-01`（lead/2026-12-31）。
5. 发布：Inventory consumer 先行、不加 flag；回滚必须 producer 先行，consumer 不得在 producer 可能仍写时回滚。

## Release record

| 项 | 值 |
|---|---|
| release_id | `INV-44-MULTI-01-R1` |
| approved_by | human |
| approved_at | 2026-12-19 |
| scope | INV-44 多组 group-scoped release 实现（events/Order/Inventory/tests/seam）；仅 code-level，不含生产部署/cutover/UAT |
| AC | INV44-AC-1..6 已验证（reviewer-inv44-code-01，2026-12-19）；code B 2 轮 PASS at ce8d9e1 |
| known_limitation | N1 empty-group-items 子例先被 quota 检查拒绝，未命中目标 helper 分支；生产历史数据审计未做；无 NATS/网络/DLQ broker seam；完整 CI/lint 未在 final head 重跑；legacy_24h multi 与 old order-scope missing metric 仍 follow-up；human_spot_check not_run；不是 production Release |
| rollback | 回退 code/test/docs commits；无 migration；ADR 不删，必要时 supersede |
