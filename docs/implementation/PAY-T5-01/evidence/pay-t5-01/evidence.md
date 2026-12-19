# evidence — PAY-T5-01（T5 证据矩阵，test-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-T5-01` |
| 级别 | 实现变更（test-only；无生产代码/迁移/proto） |
| 关联 | `specs/0002-payment-settlement-admission/history/scope-cut.md`（`SPEC0002-CUT-01`）；[audit](../audit.md)（HEAD `6896ced`）；SPEC-0002 v1.13 §9/§15 |
| base | `7cae2c5` |
| head | `68c95c2`（B1 `d9f546d`；B2a `9df4224`；B2b-1 `398fba2`；B2b-2 `2360ef6`；B3 `68c95c2`；B4 为证据绑定，随 docs 提交） |
| 阶段 | 代码 |
| 结论 | B0–B4 完成；**B1 2/2 SCOPED-PASS；B2a 2/2；B2b-1 1/2；B2b-2 2/2；B3 2/2 PASS；B4（AC-58/62 证据绑定）待审**（仅声明范围，不代表相关 AC 整体已验证）；不声称 AC-VERIFIED、不是 Release |

## 1. 范围

按 `SPEC0002-CUT-01`：只覆盖审计的 `EVIDENCE-READY`(7) + `TEST-GAP`(11)；`FEATURE-GAP`(9) 与 `BLOCKED`(3) 不进本 change（§4）。

## 2. B0 — E 证据绑定（7 AC，无新测试）

环境：MySQL 8（`mysql-unicorn`；`mall_order_t5b0`、`mall_aftersales_t5b0`）、NATS 2.10、HEAD `7cae2c5`。

| AC | 现有证据（测试） | 结果 |
|---|---|---|
| AC-50 | `ac50_review_integration_test.go`、`ac50_review_audit_fault_test.go`、`ac50_review_race_test.go` | order 子集：**143 RUN / 143 PASS / 0 SKIP / 0 FAIL**（含 cited 的 `TestAdmitRefund*`、`TestTccCancel`、`TestTCCReview`） |
| AC-51 | `t17_evidence_integration_test.go`、`tcc_review_integration_test.go` | 同上 |
| AC-60 | `t5_ac60_ac63_integration_test.go`、`t5_migration_integration_test.go` | 同上 |
| AC-63 | `t5_ac60_ac63_integration_test.go`（legacy 24h ack / Payment 最后） | 同上 |
| AC-65 | `t17_evidence_integration_test.go`、`tcc_*` | 同上 |
| AC-67 | `refund_admission_integration_test.go`（order 子集）+ `zero_refund_integration_test.go`（aftersales） | order 143/143；aftersales **9 RUN / 9 PASS / 0 SKIP / 0 FAIL** |
| AC-68 | `aftersales/zero_refund_integration_test.go` | aftersales 9/9 |

命令与逐条输出：`b0-order.txt`、`b0-aftersales.txt`；计数：`test-counts.txt`；HEAD：`head.txt`。

> AC-51/65/67 的矩阵状态仍按 §15 为"有引用"；本 change 只提供可复跑的绑定，不主张升级。

## 3. B1 — AC-43 + AC-57（新增测试）

| AC | 新增测试 | 断言 | 结果 |
|---|---|---|---|
| AC-43 | `payment/t5_ac43_test.go`：`TestAC43CallbackPersistsCaptureAndSettlementTask` | 走 `Callback`（生产入口）：capture（`captured_cent=1000` 由 `updateIntentStatus` 写入）与 `payment_settlement_tasks` 同事务落库；结算失败后任务 `PENDING`、`attempts=0`；新 worker 续跑 → `DONE`；`MarkPaid` 恰好成功一次；完成任务不被再次 claim | PASS（`-race`） |
| AC-43 | `TestAC43SettlementResumesAfterLeaseExpiry` | 崩溃 owner 占租约 → 租约过期 → 新 owner 可 claim 同一持久任务并推进到 `DONE`（真正 worker 结算由上一行覆盖） | PASS（`-race`） |
| AC-57 | `fulfillment/t5_ac57_test.go`：`TestAC57ReceiptGates` | `CREATED`/`CANCELLED` 拒绝且无 receipt/状态副作用；重复收货幂等（1 条事实）；未决争议拒绝 | PASS（`-race`） |

证据：`b1-ac43-race.txt`（2 PASS）、`b1-ac57-race.txt`（1 PASS）。

### 3.1 AC-43 CANCELLED 分支 → FEATURE-GAP（round 1 B1）

`round 1` 发现：`CANCELLED` 的捕获修正走的是 `refundUnpayable`（`refund_id=auto-not-payable:<payment_no>`、`non_effective_capture` 缺省），而 ADR-0007 Amd1 §4.5/§4.8 要求 `non_effective_capture=true`、`refund_id=pay:<payment_no>:cancel` 的 `refundNonEffective`（`settlement.go:199-220`）；后者当前对 `CANCELLED` 不可达。按切线圈定，这是实现缺口、不是测试缺口：测试已删除该断言，缺口记入 §4，不在 T5 修。


## 3a. B2a — AC-46 + AC-48（新增测试）

| AC | 新增测试 | 断言 | 结果 |
|---|---|---|---|
| AC-46 | `order/t5_ac46_test.go`：`TestAC46PaidOrderCannotBeCancelled` | 命中 `cannot be cancelled in status` 门禁；状态/`refund_state`/`refunded_cent` 不变；**outbox / 状态日志 / 组 / 退款准入均为 0** | PASS（`-race`） |
| AC-46 | `TestAC46MarkPaidSamePaymentIdempotentOtherPaymentConflicts` | 同 `payment_no` 幂等；不同 `payment_no` 冲突；两条路径都断言订单仍 `PAID`、`paid_cent` 不变、**无重复状态日志/outbox** | PASS（`-race`） |
| AC-48 | `order/t5_ac48_test.go`：`TestAC48ShippingPermitGates` | 非 `PAID` 不可消费许可；许可被 A 船占用后 B 船冲突；退款撤销后不可发货；`NOTIFIED` 缺货阻断；组 `REFUNDING` 阻断 | PASS（`-race`） |
| AC-48 | `TestAC48LineReadinessGate`（4 子测试） | `HELD` 先 `Confirm` 再消费许可；`CONFIRMED` 不再 Confirm；`MISSING` 在许可前阻断；`Confirm` 失败阻断 | PASS（`-race`） |

证据：`b2a-race.txt`（8 RUN / 8 PASS / 0 FAIL / 0 SKIP，含 4 个子测试）。

> AC-48 未覆盖：`CANCELLED` 运单的 fulfillment Ship 拒绝（B2b/后续）、承运商签收。行级 `CONFIRMED` 门禁已由 `TestAC48LineReadinessGate` 覆盖。


## 3b. B2b-1 — AC-54（新增测试）

| AC | 新增测试 | 断言 | 结果 |
|---|---|---|---|
| AC-54 | `order/t5_ac54_test.go`：`TestAC54FullRefundBlocksAllGroupsSingleGroupIsolated` | 整单 `FULL` 时 G1/G2 均被拒（`fully refunded`）且许可 `NONE`；仅 G1 `REFUNDING` 时 G1 被拒、G2 可授权并 `CONSUMED`；已消费许可的退款只置 `REFUNDING`、许可保持 `CONSUMED`、订单仍 `PAID`（取消/回滚不发生） | PASS（`-race`，3 子测试） |

证据：`b2b-ac54-race.txt`（4 RUN / 4 PASS / 0 FAIL / 0 SKIP）。

> AC-54 未覆盖：多组并发退款与取消运单的端到端（需 fulfillment `CancelIfCreated`）；本测试覆盖 order 侧阻断/隔离语义。


## 3c. B2b-2 — AC-52（新增测试）

| AC | 新增测试 | 断言 | 结果 |
|---|---|---|---|
| AC-52 | `order/t5_ac52_test.go`：`TestAC52ShortageRefundShipmentFacts` | ① 许可 `CONSUMED` 但运单仍 `CREATED`（fake 返回 `CANCELLED`）→ 调用 `CancelIfCreated`（1 次）、结果 `PRE`；② 已离仓（组 `SHIPPED`）→ **不调用** `CancelIfCreated`、结果 `POST_SHIP_ALLOWED`、许可保持 `CONSUMED`；③ 运费上限 = 组 `freight_share`：超出 1 分被拒，**admissions/commitments/refund_applications/outbox 均为 0、permit 与订单 `refund_state` 不变**；恰好等于则该金额写入 commitment `freight_cent` | PASS（`-race`，3 子测试） |

证据：`b2b2-ac52-race.txt`（4 RUN / 4 PASS / 0 FAIL / 0 SKIP）。

> AC-52 未覆盖：多组订单的运费分摊组合（本测试为单组）；`system_shortage` 源到 AfterSales/履约的端到端链路。


## 3d. B3 — AC-40 / AC-53 / AC-55（EVIDENCE-READY 绑定，无新测试）

> 审计把这三条列为 TEST-GAP，但按分支核对后，缺口分支均已有测试（与 AC-57/59 同类过期）。B3 round 1 **不新增测试**，只做证据绑定；round 2 按审查新增 `TestAC53MultiIntentOrderLevelProjection`；若 Review 认为某分支仍缺，请按分支指出。

| AC | 分支 | 现有测试（`文件:行号`） | 断言 | 结果 |
|---|---|---|---|---|
| 40 | 零元短路不调 Payment | `refund_admission_integration_test.go:449` `TestAdmitRefundSystemZeroShortCircuit` | `DONE/PRE/0`；`payments.getCalls/listCalls=0`；application/admission 行 `source=system_zero` | PASS |
| 40 | 有捕获 intent 不得走零元 | `legacy_resolution_worker_test.go:77` `TestLegacyZeroGateCapturedIntentIsNotZero` | 拒绝、`reason=LEGACY_PAYMENT_UNRESOLVED`、排队 1 行、未写 settlement | PASS |
| 40 | 零元身份/捕获冲突 | `legacy_resolution_integration_test.go:141` `TestLegacyResolutionZeroIdentityAndCapturedZeroConflict` | 冲突拒绝、不写零元身份 | PASS |
| 40 | 有捕获 24h 分支不得 `EXPIRED_ZERO` | `legacy_resolution_worker_test.go:115` `TestLegacyExpiryBranches` | `capture_unshipped -> COMPENSATING`、`capture_shipped -> EXPIRED_FINANCE`（无捕获才 `EXPIRED_ZERO`） | PASS |
| 53 | 非生效捕获不计订单额度 | `refund_consumer_integration_test.go:169` `TestPaymentRefundedIgnoresNonEffectiveCapture` | commitment 仍 `RESERVED`、application/batch 不变、`orders.refunded_cent=0` | PASS |
| 53 | 未知 `refund_id` 只投影订单 | `refund_consumer_integration_test.go:210` `TestPaymentRefundedUnknownRefundIDProjectsOrderOnly` | 订单 `PARTIALLY_REFUNDED/PARTIAL/1000`；无 commitment/application | PASS |
| 53 | **Order 级多 intent 整单判定** | `order/t5_ac53_test.go` `TestAC53MultiIntentOrderLevelProjection` | 两个 intent 先后退 6000/4000：订单级聚合驱动 `PARTIALLY_REFUNDED` → `REFUNDED`；回放旧聚合不降级 | PASS |
| 53 | 多 intent 聚合（Payment 事实，补充） | `payment/settlement_integration_test.go:155` `TestGetPaymentByOrderAggregatesCapturedIntents` | 聚合 captured 金额，只读 | PASS |
| 55 | 无成功事实：保持 | `tcc_reconcile_integration_test.go:159` `TestTccReconcileWorkerLeavesOutstandingWithoutFact` | batch `ADMITTED`、commitments `RESERVED`、order `0/REFUNDING` | PASS |
| 55 | 部分成功：保持 REFUNDING | `tcc_reconcile_integration_test.go:89` `TestTccReconcileWorkerKeepsRefundingForPartialBatch` | batch `PAYING`、G1 `SETTLED`/G2 `RESERVED`、order `6000/PARTIALLY_REFUNDED/REFUNDING` | PASS |
| 55 | 丢失事件补投影 | `tcc_reconcile_integration_test.go:44` `TestTccReconcileWorkerSettlesLostEventsAndProjectsOrder` | 补投影到 REFUNDED，不重复退款 | PASS |
| 55 | 与事件不重复计数 | `tcc_reconcile_integration_test.go:248` `TestTccReconcileWorkerDoesNotDoubleCountWithEvent` | 事件+worker 只结一次 | PASS |
| 55 | 并发幂等 | `tcc_reconcile_integration_test.go:190` `TestTccReconcileWorkerConcurrentIsIdempotent` | 并发不重复 | PASS |

证据：`b3-order-race.txt`（21 RUN / 21 PASS / 0 FAIL / 0 SKIP，含 `TestLegacyExpiryBranches` 与 `TestAC53MultiIntentOrderLevelProjection`）、`b3-payment-race.txt`（4/4/0/0）。

> **未覆盖**：AC-40 的“正金额捕获退款”分支受 **AC-39 FEATURE-GAP**（渠道捕获≠`pay_cent` 不退款）阻塞，不在 T5；AC-55 的零元例外由 AC-67/68 的证据覆盖（本批未重复）。AC-40/53/55 均不得据此标整体 AC-VERIFIED。


## 3e. B4 — AC-58 / AC-62（EVIDENCE-READY 绑定，无新测试）

| AC | 分支 | 现有测试 | 断言 | 结果 |
|---|---|---|---|---|
| 58 | 收货后争议成立不回滚 receipt | `fulfillment/delivery_integration_test.go:321` `TestAC36PostReceiptDisputeDoesNotRollback` | 争议 `upheld` 后 `shipment_receipts` 仍 1 行、`shipments.status=RECEIVED` | PASS |
| 62 | 拒绝矩阵（表驱动，29 行） | `order/t5_ac62_test.go` `TestAC62ReleaseMatrixZeroState` | 覆盖 `ReleaseRefundCommitment` 的全部拒绝分支：必填字段（release_id/refund_id/authorization_id/operator/authorized_by/evidence_ref）、非正金额、非法 reason、`authorized_at` 零/未来、`expires_at` 零/过期、二次复核缺失/越窗/同人、SETTLED/非法状态/commitment 不存在、金额/订单/组不符、TRIGGER 无/PENDING application、release_id 已用（授权不同/授权相同但未 RELEASED 两条分支）、refund 已释放、USER_WITHDRAW+PENDING、空 `reason_code`；每行断言 commitment 状态/version、release 行数、orders/permits 未创建 | PASS |
| 62 | 成功后 changed-auth 不重复释放 | `TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` | 幂等重放；改 `ExpiresAt`/`ReviewedAt` 被拒；commitment 仍 `RELEASED`/version 2、release 行=1、order/permit/group 不变 | PASS |
| 62 | 成功/幂等/dry-run/并发/终止矩阵 | `refund_commitment_release_integration_test.go` 的 `TestReleaseCommitment{SuccessAndIdempotent,DryRunWritesNothing,ConcurrentOnlyOne}`、`ac62_release_app_termination_test.go` | 一次 `RESERVED→RELEASED`、dry-run 零写、并发唯一胜者、TCC 终止判定 | PASS |
| 62 | 普通售后终止才可释放 | `ac62_release_app_termination_test.go:17` `TestAC62ReleaseRequiresAppTermination` | TCC app `PENDING`+`MANUAL_ABANDON` 拒；`FAILED_PERMANENT`/`REJECTED`/`USER_WITHDRAW` 按矩阵 | PASS |

证据：`b4-order-race.txt`（49 RUN / 49 PASS / 0 FAIL / 0 SKIP，含 29 行矩阵）、`b4-fulfillment-race.txt`（1/1/0/0）。

> **未覆盖（AC-58）**：争议成立后的“进入售后/退款流程”因果链**未覆盖**——仓库没有跨服务测试基座（无服务间 `_test` import、无第二 DSN），该链需要新建 harness，属新范围，不在 T5。owner `lead`；expiry 2026-12-31；如需覆盖另立 change（例如 `PAY-AC58-CHAIN-01`）。因此 AC-58 只能声明“receipt 保留”这一半，**不得标整体 AC-VERIFIED**。
>
> **未覆盖（AC-62）**：普通售后 release 的跨服务 task 校验是既有 known limitation（ADR-0007 §1，owner `lead`，expiry 2026-12-31）。

## 4. 未纳入（FEATURE-GAP / BLOCKED）

| 类 | AC | 去向 |
|---|---|---|
| FEATURE-GAP | 39、41、44、45、47、49、56、59、64 | 独立小 change 或 `DEFERRED`（owner Developer/Architect，expiry 2026-12-31） |
| FEATURE-GAP（round 1 新发现） | **AC-43 CANCELLED 分支**（`non_effective_capture`/`refund_id` 身份不符 ADR-0007 Amd1 §4.5/§4.8） | 独立 change；owner Developer，expiry 2026-12-31 |
| BLOCKED | 42、61、66 | `DEFERRED`（BFF/告警/运维入口/T4.4） |

## 5. 已知限制（owner/expiry）

- **错误码约定未决（系统性）**：AC 点名的业务码全仓不存在（`ERRCODE-01` 草案未批准）；影响 AC-39/41/44/45/47/49/57/59/64。owner `PO`；expiry 2026-12-31。
- AC-57 只断言行为；错误码子句未满足，不能据此标 AC-VERIFIED。
- AC-43 只覆盖 capture→task 原子持久化 + 崩溃/租约恢复；CANCELLED 分支见 §3.1/§4。
- AC-62 普通售后 release 的跨服务 task 校验是既有 known limitation；B4 只能补已覆盖路径。
- AC-51/65/67 即使证据充分，是否升级仍由 Review/人类判定。

## 6. 证据文件

`audit.md`、`b0-order.txt`、`b0-aftersales.txt`、`b1-ac43-race.txt`、`b1-ac57-race.txt`、`b2a-race.txt`、`b2b-ac54-race.txt`、`b2b2-ac52-race.txt`、`b3-order-race.txt`、`b3-payment-race.txt`、`b4-order-race.txt`、`b4-fulfillment-race.txt`、`test-counts.txt`、`head.txt`、`review.md`（审查者）。
