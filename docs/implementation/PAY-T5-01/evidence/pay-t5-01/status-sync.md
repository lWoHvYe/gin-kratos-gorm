# status-sync — T5-STATUS-SYNC-01（Review 写 SPEC-0002 §15.1）

| 项 | 值 |
|---|---|
| change_id | `T5-STATUS-SYNC-01` |
| 类型 | **Review 写入验收状态表**（doc-only；不改代码/测试/迁移/proto；不改 AC/INV 正文与 §15 表头规则） |
| 依据 | `PAY-T5-01` B0–B4 已审证据（[evidence.md](evidence.md)、[review.md](review.md)、[audit.md](../../audit.md)）；`PAY-AC58-CHAIN-01` R3 2/2 SCOPED-PASS（[evidence](../../../PAY-AC58-CHAIN-01/evidence/evidence.md)、[review](../../../PAY-AC58-CHAIN-01/evidence/review.md)）；台账 `ERRCODE-CLOSE-01`、`GOV-AB-MODE-01` |
| 证据绑定 head | B0 `7cae2c5`；B1 `d9f546d`；B2a `9df4224`；B2b-1 `398fba2`；B2b-2 `2360ef6`；B3 `68c95c2`；B4 `68280ed`（29 行）；AC-58 链 `ef84037`（复审 `027bf7c`） |
| 审查者 | `reviewer-t5-status-sync-01`（独立；未参与上述实现/测试写作；只写 §15.1 与本文件/台账） |
| 结论 | §15.1 共 **11 行状态变化：未验证 → 有引用；0 行升 已验证**；AC-50/51/60/63/65/67 补 B0 绑定；AC-62 保持 有引用；F/B 12 条保持原状；**release_status: NOT RELEASE** |
| 不声称 | 不是 Release；不是 merge；不改 AC 正文/INV/Release 状态；不声称任何 AC 整体 AC-VERIFIED（AC-58 仅半段） |

## 1. 判定规则（本轮实际采用）

1. **已验证**：该 AC 的**全部关键分支**都有断言，且证据已由独立审查者复跑（R2/R3 还须绑定 HEAD 的独立 oracle）。只有部分分支 → `有引用`/`未验证`，并在 §15.1 证据列括注缺什么。
2. **有引用**：至少一个关键分支有可复跑的已审证据（测试名 + 文件:行号或日志计数），但仍有未覆盖分支。
3. **未验证**：无可复跑证据，或该 AC 属 `FEATURE-GAP`/`BLOCKED` 且 T5 未纳入。
4. **AC-58 只能半段**：receipt 保留 + `POST_SHIP_ALLOWED` 准入已证；AfterSales 因果边/Payment 退款执行未覆盖 → `有引用`。
5. **AC-62 有 KL**：普通售后 release 的跨服务 task 校验为 known limitation（owner `lead`/expiry 2026-12-31）→ 保持 `有引用`。
6. **不引用未验证的 AC-55 作为“退款完成”证据**；AC-55 本身也只到 `有引用`。
7. F（AC-39/41/44/45/47/49/56/59/64）与 B（AC-42/61/66）12 条不在 T5，保持原状（AC-61 既有 `有引用` 不变，不升级）。
8. 只改 §15.1 的状态/证据路径/审查者列；表头规则与 AC/INV 正文不动。

## 2. 逐 AC 判定与旧状态差异

> 旧状态取自本变更前的 §15.1。证据计数为已审 review/evidence 中记录的独立复跑结果；本轮为表格写入，未新增/重跑测试。

| AC | 旧 → 新 | 已绑定证据（测试名 / 日志） | 未覆盖分支（写进 §15.1 括注） |
|---|---|---|---|
| AC-40 | 未验证 → **有引用** | `TestAdmitRefundSystemZeroShortCircuit`（`refund_admission_integration_test.go:449`，零元短路 `DONE/PRE/0`、Payment 0 调用）；`TestLegacyZeroGateCapturedIntentIsNotZero`（`legacy_resolution_worker_test.go:77`，有捕获不得零元 + 排队 1 行）；`TestLegacyExpiryBranches`（`:115`，`capture_unshipped→COMPENSATING`、`capture_shipped→EXPIRED_FINANCE`，无捕获才 `EXPIRED_ZERO`）；`TestLegacyResolutionZeroIdentityAndCapturedZeroConflict`（`legacy_resolution_integration_test.go:141`）；B3 2/2 PASS（`b3-order-race.txt` 21/21） | 正金额捕获全额退款分支受 AC-39 FEATURE-GAP 阻塞（渠道捕获≠`pay_cent` 不退款）；零元无捕获→按 AC-47 预留确认后 `PAID` 未单独断言；零元订单取消分支未单独绑定（AC-67 同缺口）；缺货/售后零元不调 Payment 由 AC-67/68 覆盖 |
| AC-43 | 未验证 → **有引用** | `TestAC43CallbackPersistsCaptureAndSettlementTask`（`payment/t5_ac43_test.go`：走生产 `Callback`，capture 与 `payment_settlement_tasks` 同事务落库；worker 续跑 `DONE`；`MarkPaid` 恰好成功一次；完成任务不可再 claim）；`TestAC43SettlementResumesAfterLeaseExpiry`（1s 租约过期后由新 owner claim）；B1 2/2 SCOPED-PASS（`b1-ac43-race.txt` 2/2） | `CANCELLED` 全额退款分支为 **FEATURE-GAP**（`non_effective_capture`/`refund_id` 身份不符 ADR-0007 Amd1 §4.5/§4.8）；`HELD` 释放/`CONFIRMED` 补偿 + INV-44 未覆盖；capture→task 之间无故障注入；租约用例只 claim、worker 结算由另一条测试覆盖 |
| AC-46 | 未验证 → **有引用** | `TestAC46PaidOrderCannotBeCancelled`（`order/t5_ac46_test.go`：命中 `cannot be cancelled in status` 门禁；状态/`refund_state`/`refunded_cent` 不变；状态日志/outbox/组/退款准入 0）；`TestAC46MarkPaidSamePaymentIdempotentOtherPaymentConflicts`（同 payment 幂等/异 payment 冲突；仍 `PAID`、`paid_cent` 不变、无重复日志/outbox）；B2a 2/2 PASS（`b2a-race.txt` 8/8） | 取消胜出/CAS 唯一胜者、已 `CANCELLED` 幂等（T5 未绑定 `t16`）；`ORDER_ALREADY_PAID` 码按 `ERRCODE-CLOSE-01` 由 message 承载 |
| AC-48 | 未验证 → **有引用** | `TestAC48ShippingPermitGates`（`order/t5_ac48_test.go`：非 PAID、许可被占、`REVOKED`、`NOTIFIED` 缺货、组 `REFUNDING`）；`TestAC48LineReadinessGate`（4 子测试：`HELD`→`Confirm`、`CONFIRMED` skip、`MISSING`/Confirm 失败拒绝）；B2a 2/2 PASS（8/8） | `CANCELLED` 运单 fulfillment `Ship` 拒绝/不得复活；同 `shipment_no` 幂等返回；`RESOLVED_WAIT` 缺货；承运商签收；`FULFILLMENT_NOT_ALLOWED` 按 message 承载 |
| AC-52 | 未验证 → **有引用** | `TestAC52ShortageRefundShipmentFacts`（`order/t5_ac52_test.go`：①未离仓 `CancelIfCreated` 1 次→PRE；②已离仓不取消→POST、permit 保持 `CONSUMED`；③运费上限=组 `freight_share`，超额四表零写 + permit/订单状态不变，恰等额写入 400）；B2b-2 2/2 PASS（4/4） | 多组运费分摊（不摊他组）；`EXCEPTION`+离仓时间；`system_shortage`→AfterSales/履约端到端；`MERCHANT_WAREHOUSE` 责任归因未单独断言 |
| AC-53 | 未验证 → **有引用** | `TestAC53MultiIntentOrderLevelProjection`（`order/t5_ac53_test.go`：两 intent 6000/4000，订单级聚合驱动 `PARTIALLY_REFUNDED`→`REFUNDED`；回放旧聚合不降级）；`TestPaymentRefundedIgnoresNonEffectiveCapture`（`refund_consumer_integration_test.go:169`：commitment `RESERVED`、application/batch 不变、`orders.refunded_cent=0`）；`TestPaymentRefundedUnknownRefundIDProjectsOrderOnly`（`:210`）；`TestGetPaymentByOrderAggregatesCapturedIntents`（`payment/settlement_integration_test.go:155`，Payment 侧聚合只读）；B3 2/2 PASS（`b3-order-race.txt` 21/21、`b3-payment-race.txt` 4/4） | `PAID` 前捕获不计订单额度/订单级 `captured` 起点的独立断言（Payment 聚合测试只证明 Payment 事实）；**不整体 AC-VERIFIED** |
| AC-54 | 未验证 → **有引用** | `TestAC54FullRefundBlocksAllGroupsSingleGroupIsolated`（`order/t5_ac54_test.go`：整单 `FULL` 两组均拒/permit `NONE`；仅 G1 `REFUNDING` 时 G2 可授权 `CONSUMED`；已消费许可 refund-only、组 `REFUNDING`、订单仍 `PAID`）；B2b-1 1/2 PASS（4/4） | `CancelIfCreated` 取消未离仓运单（单组/整单）；多组并发退款端到端 |
| AC-55 | 未验证 → **有引用** | `tcc_reconcile_integration_test.go:44,89,159,190,248`（`SettlesLostEvents` 补投影不重复退款；`KeepsRefundingForPartialBatch` 部分成功保持 `REFUNDING`；`LeavesOutstandingWithoutFact` 无成功事实保持 `REFUNDING`/`RESERVED`；`DoesNotDoubleCountWithEvent`；`ConcurrentIsIdempotent`）；零元例外由 AC-67/68 证据覆盖（B0 aftersales 9/9）；B3 2/2 PASS | `Payment.Refund` 执行/`refund_applications`→`DONE`；超时未知仅以“无成功事实”代理；`PAY-AC58-CHAIN-01` 未执行 Payment 退款；**不得作为“退款完成”证据** |
| AC-57 | 未验证 → **有引用** | `TestAC57ReceiptGates`（`fulfillment/t5_ac57_test.go`：`CREATED`/`CANCELLED` 拒绝且无 receipt/副作用；`SHIPPED`→`RECEIVED`；重复收货幂等 1 行；未决争议拒绝）；B1 2/2 SCOPED-PASS（`b1-ac57-race.txt` 1/1） | 承运商签收/`DELIVERED`；`CANCELLED` 分支未断言 `shipments.status` 不变；幂等返回值未断言；`SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN` 按 `ERRCODE-CLOSE-01` 由 message 承载（known limitation，owner PO/expiry 2026-12-31） |
| AC-58 | 未验证 → **有引用（半段）** | `TestAC36PostReceiptDisputeDoesNotRollback`（`fulfillment/delivery_integration_test.go:322`：争议 upheld 后 receipt 1 行、`shipments.status=RECEIVED`）；`TestAC58DisputeUpheldThenRefundKeepsReceipt`（`internal/integration/ac58_chain_test.go:182`：真实双 DB/双服务，`UPHELD`→`AdmitRefund(source=aftersale)`=`POST_SHIP_ALLOWED`、admission/commitment 各 1 行、receipt 1 行/`RECEIVED`、订单 `PAID`/permit `CONSUMED`、幂等重放、超额负例）；B4 6/6 SCOPED-PASS（`b4-order-race.txt` 49/49、`b4-fulfillment-race.txt` 1/1）；`PAY-AC58-CHAIN-01` R3 2/2 SCOPED-PASS（HEAD `ef84037`；复审 3/3） | **仅半段**：AfterSales 因果边（`CreateAfterSale`/`Refund`/worker/`shipment.dispute_resolved` 消费）；Payment 退款执行；首单并发/退款 vs 发货竞态；PRE/partial/REJECTED；多组/跨实例（owner lead/expiry 2026-12-31）。**不得标 `已验证`** |
| AC-62 | 有引用 → **有引用**（证据补充；无状态位移） | `TestAC62ReleaseMatrixZeroState`（`order/t5_ac62_test.go`：29 行拒绝矩阵，含 `reason_code=""`、同授权非 `RELEASED`、金额/时间/复核/状态/订单/组/不符/授权重用；每行断言零状态/version/release 行）；`TestAC62ChangedAuthAfterReleaseKeepsSingleRelease`；B4 6/6 SCOPED-PASS（`b4-order-race.txt` 49/49）；既有 T3.2（`TestReleaseCommitment*` 7 PASS、`REV-PAY-SETTLE-01-T3.2.md`）与 `PAY-OPS-MANUAL-02` 第 2 轮（`TestAC62ReleaseRequiresAppTermination`、drill D7/D11）保留 | 普通售后 release 的跨服务 task 校验为 known limitation（N-2，owner `lead`/expiry 2026-12-31；ADR-0007 §1）；**不整体 AC-VERIFIED** |
| AC-68 | 未验证 → **有引用** | `TestZeroAfterSaleEndToEndCreateApproveRefundWithoutPayment`、`TestZeroAfterSaleRefundTaskCompletesWithoutPayment`、`TestZeroAfterSaleS19WrittenThenCrashIsIdempotent`（`aftersales/zero_refund_integration_test.go`：S19 `DONE`/0、AfterSales `REFUNDED`/0/0/`CONSUMED`/`refund_no=''`、无 Payment 调用）；B0 aftersales 9/9 @ `7cae2c5` | `DONE(zero_amount)` 展示字面未断言；正金额边界依赖 AC-55（未验证）；有捕获门禁由 AC-40 证据支撑（跨 AC 引用） |
| AC-50 / AC-51 / AC-60 / AC-63 / AC-65 / AC-67 | 状态不变（已验证 / 有引用） | 各原证据保留；追加 T5 B0 复跑绑定（order 143/143、aftersales 9/9 @ `7cae2c5`；命令见 `b0-order.txt`/`b0-aftersales.txt`）；AC-51/65/67 明示“仍不升级” | B0 只做证据绑定/复跑，不新增分支证据 |

## 3. 与旧状态的差异汇总

- **未验证 → 有引用（11 行）**：AC-40、43、46、48、52、53、54、55、57、58、68（AC-58 为半段；AC-68 同时补 B0 绑定）。
- **有引用 → 有引用（无位移，证据补充）**：AC-62（B4 29 行矩阵）；AC-51/65/67（B0 绑定）；AC-61 不变（B 类，T5 未纳入）。
- **已验证 → 已验证（证据补充，非回归）**：AC-50、AC-60、AC-63（B0 复跑一致）。
- **未变**：AC-39/41/42/44/45/47/49/56/59/64/66（F/B，未验证）、AC-61（有引用）、AC-69/70/71/72（非本轮 T5 范围）、§15.2 基线 12 行。
- **没有任何 AC 升为 `已验证`**：AC-53 最接近（3 条正文分支均可由测试对应），但“`PAID` 前捕获不计订单额度/订单级 `captured` 起点”仍无独立断言，且 B3 审查明确“不得整体 AC-VERIFIED”，故保持 `有引用`。
- **AC-51/65/67 保持 `有引用` 而非升级**：B0 审查只做证据绑定/复跑、明确“不主张升级”；且 AC-51/65 的多分支（人工处置/相邻迁移）与 AC-67 的零元订单取消分支仍需逐条判定，升级须另立审查（守“AC 状态只由 Review 写”）。

## 4. §15.3 延期清单处理

- **未关闭任何行**：本轮无 AC 升 `已验证`，故不满足关闭条件；不删除、不批量续期、不改 owner/expiry（仍 2026-12-31，除 AC-62 KL 为 `lead`）。
- **未修改 §15.3 文本**：各 AC 的剩余缺口已写入 §15.1 证据列括注，避免与“延迟清单不得删行/续期”规则冲突。
- **观察项（非本轮范围，未改）**：§15.3 仍列 AC-60/AC-63 的 tsv 迁移行（`WP-B2`），而 §15.1 已为 `已验证`；该块自述“本表是迁移清单”，本轮不改，留待单独状态表清理。

## 5. 独立核对与限制

- 本轮为**验收表写入（doc-only）**：未改代码/测试/迁移/proto/Spec AC/INV 正文；`git diff` 只应含 `specs/0002.../spec.md` §15.1、本文件、`docs/review-tracking.md`。
- 未复跑测试（状态同步不新增证据）；状态判定依据是已由 `reviewer-pay-t5-01` / `reviewer-ac58-chain-01` 独立复跑并裁决的证据（B0 由审查者复跑、最终日志 order 143/143 + aftersales 9/9；B1 2/2；B2a 8/8；B2b-1 4/4；B2b-2 4/4；B3 21/21+4/4；B4 49/49+1/1；AC-58 链 3/3）。
- 已核对测试文件/行号存在：`t5_ac43_test.go`、`t5_ac46_test.go`、`t5_ac48_test.go`、`t5_ac52_test.go`、`t5_ac53_test.go`、`t5_ac54_test.go`、`t5_ac57_test.go`、`t5_ac62_test.go`、`ac58_chain_test.go`、引用的既有测试与 `b*.txt` 计数。
- **§15 表头规则未改**：其中“证据路径照录 tsv / 本次不新增证据”是 `GOV-CONVERT-01` 迁移时点的陈述；本轮 T5 证据绑定按“本表由 Review 更新”写入，规则文本保持原样（非阻断，见台账注记）。
- 未使用未验证的 AC-55 作为“退款完成”证据；AC-58/AC-62 均未标 `已验证`。
- Release 状态未触碰；`release_status: NOT RELEASE`。

## 6. 声明

- 本文件与 §15.1 的写入者是独立审查者，不是上述测试/证据的作者；未给补丁、未改代码。
- 作者不得据此改回/外推 AC 状态；`已验证` 仍需后续证据与 Review 裁决。
