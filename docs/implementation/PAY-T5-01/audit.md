# PAY-T5-01 — AC-39…68 当前 HEAD 证据差距审计（只读）

| 项 | 值 |
|---|---|
| change_id / tier | `PAY-SETTLE-01` / L2；本轮台账 `PAY-T5-01`（`T5-UNFREEZE-01` 解冻后） |
| Actor / 角色 | `t5-auditor`（只读审计者；不改代码/测试/迁移/配置/台账） |
| 审计 HEAD | **`6896cedbf6c84cafd5b0966a0c19a99df3b461f4`**（2026-11-29 12:44 CST，工作树干净） |
| 旧审计 HEAD | `c56126aac3130403656cbe30ad0aac26190f7972`（`docs/implementation/PAY-SETTLE-01-T5-audit.md`） |
| 范围口径 | **仅 T5 证据**：批次只排 `EVIDENCE-READY` / `TEST-GAP`；`FEATURE-GAP` / `BLOCKED` 单列，不排入 T5 批次（2026-11-29 人类批准 `SPEC0002-CUT-01` / `T5-UNFREEZE-01`） |
| 输入 | SPEC-0002 v1.13 §4/§15、ADR-0007 Rev 2.3 + Amd1、ADR-0011（Accepted）、`docs/lead/PAY-SETTLE-01/{tasks,evidence-matrix,t5-status,t5.2-t5.3-evidence,t5-ac63-release-ack-plan}.md`、现有 `internal/services/**` 测试 |
| 环境 | MySQL **26.10.0**（`mysql-unicorn`，127.0.0.1:3306）、NATS **2.10.29**（`nats://127.0.0.1:4222`）、Go 1.27.1 |
| 不声称 | 本审计不是 Reviewer 裁决；不写 `ac-coverage.tsv`；不声称 AC-VERIFIED / Release PASS |

## 0. 结论与统计

**EVIDENCE-READY 7 / TEST-GAP 11 / FEATURE-GAP 9 / BLOCKED 3（共 30 条）。**

| 分类 | 数量 | AC |
|---|---|---|
| **EVIDENCE-READY (E)** | 7 | 50、51、60、63、65、67、68 |
| **TEST-GAP (T)** | 11 | 40、43、46、48、52、53、54、55、57、58、62 |
| **FEATURE-GAP (F)** | 9 | 39、41、44、45、47、49、56、59、64 |
| **BLOCKED (B)** | 3 | 42、61、66 |

与旧审计（E3 / T17 / F10，无 B 分类）相比：**E 3→7、T 17→11、F 10→9、B 0→3**。共 **15 条分类变化**（40、42、44、45、47、49、51、56、57、60、61、62、63、65、66）+ **8 条同类但证据/理由更新**（39、41、43、46、48、58、59、64）；其余 7 条（50、52、53、54、55、67、68）结论与证据未实质变化。关键事实：

1. **AC-57 已实现 `CREATED` 拒绝**：`internal/services/fulfillment/delivery.go:389-393` 对非 `SHIPPED/RECEIVED` 返回 `EVENT_OUT_OF_ORDER`；`delivery_integration_test.go:459` 已覆盖。旧审计“未拒绝 CREATED”过期。但 **CREATED 返回 `EVENT_OUT_OF_ORDER`，与 AC-57 要求的 `SHIPMENT_NOT_SHIPPED` 冲突**（AC-59 要求 `EVENT_OUT_OF_ORDER`），需 PO 裁决。
2. **AC-59 已实现 3/4 分支**：退款投影先于捕获 `refund_consumer.go:72`（拒绝测试是 `refund_consumer_integration_test.go:309`；旧审计引用的 `:125` 实际是 `TestPaymentRefundedOutOfOrderStillSettlesLedger` 的 ledger 收敛用例，**不是**乱序拒绝）、收货先于发货 `delivery.go:392`（测试 `delivery_integration_test.go:459`）、缺货解决先于上报 `shortage.go:128`（测试 `t5_ac59_shortage_test.go:11`）。**第 3 分支“库存失败先于支付成功”仍无事件/消费者，AC-59 仍 F**。
3. **AC-39 仍缺“渠道捕获≠pay_cent 全额退款”**：`payment/service.go:297-300` 金额不符只报错；全仓无 `PAYMENT_AMOUNT_MISMATCH` 字符串；`order/service.go:1373-1382` 的 `paidAmount` 仍允许少付。旧审计结论仍成立。
4. **AC-41/44/45 的退款链路“有代码但不可达”**：`payment/settlement.go:181-226` 的 `handleSettlementFailure`/`refundNonEffective` 已实现，但 `payment/tcc.go:45-46` 对任何 `PAID` 订单直接 `return nil`，未比较 `settlement_payment_no == in.PaymentNo`；TCC 默认开启时第二笔捕获不会退款。旧审计“无实现”不准确，但 AC 结果仍未满足。
5. **AC-42/49 有 gateway 透传但无四事实字段/handler 契约测试**：`internal/services/gateway/order_handlers.go:42-59` 只是把 `Order` proto 原样返回；`api/proto/mall/v1/mall.proto:641-651` 只有 `status/refund_state/available_actions/shipment_status`，无 settlement 处理中状态、无 inventory-ready 事实；`internal/services/gateway/*_test.go` 无 order handler 契约测试。旧审计 T 低估为 F/B。
6. **AC-60/63 已实现并测试**：`t5_ac60_ac63_integration_test.go:26/98`、`legacy_refund_allocation.go:36`、`legacy_resolution_worker.go:362-390`、`migrations/order/0024/0025`；旧审计 F 过期。
7. **AC-47 仍是 F**：`MarkPaid` 库存确认失败只补偿已确认行并返回错误，订单保持 `PENDING_PAYMENT`，无全额退款、无 `CANCELLED`、无 `INVENTORY_NOT_READY`（`order/service.go:650-690`）；`t5_ac47_test.go:40` 只断言补偿调用。
8. **AC-56 仍是 F**：`shortage.go` 只有 `NOTIFIED/RESOLVED_WAIT/RESOLVED_REFUND`（`:22-23`），无 `RESTOCKED`、无补货到货入口/解除禁发；旧审计 T 低估。
9. **AC-66 仍被 T4.4 阻塞**：`fulfillment/settlement_switch.go:93` 明写 “T4.4 is not delivered, so main exits 4”；现有测试只覆盖审批/配置门禁。
10. **AC-61 仍被运维入口/告警阻塞**：只有 `docs/ops.md` runbook 与 REVIEW 指标，无 30 分钟告警、每日对账、人工重放入口。

## 1. 方法与边界

- 对每条 AC 先读 §4 正文 + §15 当前状态，再在 `internal/services/{order,payment,fulfillment,aftersales,inventory}` 定位实现/测试；`file:line` 均相对仓库根。
- 实跑见 §9；SKIP 不计覆盖。测试库为审计新建的 `mall_*_t5audit`（`show databases` 确认存在，测试自建表）。
- 只读边界：未改业务/测试/迁移/配置/台账；唯一写入本文件。分类是证据输入，不是 Reviewer 的 AC 状态裁决。

## 2. 与旧审计差异表

> “旧”= `PAY-SETTLE-01-T5-audit.md`；“新”=本审计 HEAD `6896ced`。下表列 15 条分类变化 + 8 条同类但证据/理由更新，共 23 行；未列的 7 条（50、52、53、54、55、67、68）结论未实质变化。

| AC | 旧 | 新 | 变化原因（关键证据） |
|---|---|---|---|
| 39 | F | **F** | 结论同；旧引用的 `service.go:245` 已移到 `:297-300`；仍无 `PAYMENT_AMOUNT_MISMATCH`/渠道金额不符退款 |
| 40 | F | **T** | 零元核心 + legacy 零元有捕获门禁/队列已实现：`zero_integration_test.go:22,57,104,129`、`legacy_resolution_worker_test.go:48,77,262`；仅 AC-39 捕获退款分支仍依赖 |
| 41 | F（无实现） | **F（有实现但不可达）** | 新增 `payment/settlement.go:181-226`；但 `payment/tcc.go:45-46` 对任何 PAID 直接返回 nil，未按身份退款；无 `DUPLICATE_PAYMENT` |
| 42 | T | **B** | gateway 只透传 Order proto（`gateway/order_handlers.go:42-59`），无“捕获未结算=支付处理中”事实；proto 只有 `status/refund_state/available_actions/shipment_status`（`mall.proto:641-651`） |
| 43 | T | **T** | 新增 `TestSettlementTaskCrashResume`（`settlement_task_integration_test.go:69`）；CANCELLED/HELD-CONFIRMED 仍缺测试 |
| 44 | T | **F** | 回调金额/订单不一致分支只报错、无 AC-39 退款/告警；且 AC-41 身份分支受 `tcc.go:45-46` 影响；无回调幂等测试 |
| 45 | T | **F** | `TestAC45TccConfirmRejectsSecondPayment` 只测拒绝；PAID 他支付路径 `tcc.go:45-46` 直接成功，不退款；无 `DUPLICATE_PAYMENT` |
| 46 | T | **T** | T1.6 CAS/退款命令测试齐全（`t16:489`），仍缺 `CancelOrder` 在 PAID 时的显式 `ORDER_ALREADY_PAID` 断言 |
| 47 | T | **F** | `MarkPaid` 确认失败不退款/不置 `CANCELLED`、无 `INVENTORY_NOT_READY`（`order/service.go:650-690`）；`t5_ac47_test.go:40` 只测补偿调用 |
| 48 | T | **T** | 许可/退款竞争测试存在（`settlement_integration_test.go:281,341,356,368`）；仍缺 Ship-on-`CANCELLED` 与行 `CONFIRMED` 门禁断言 |
| 49 | T | **F** | gateway 只透传 Order proto，四事实缺“库存可履约”；proto 无 settlement 处理中/库存就绪字段；无 handler 契约测试 |
| 51 | T | **E** | T1.7/TCC 矩阵已覆盖 Σ/逐组/崩溃续跑/无组 G1/已退跳过：`t17:26,204,306,371`、`tcc_compensation:377,581,660,1550` |
| 56 | T | **F** | 无 `RESTOCKED`/补货到货入口/解除禁发（`shortage.go:22-23` 仅三态）；4h/48h 仅部分 |
| 57 | F | **T** | `delivery.go:389-393` 已拒绝 CREATED（返回 `EVENT_OUT_OF_ORDER`），`delivery_integration_test.go:459` 覆盖；CANCELLED/幂等/争议测试仍缺，错误码与 AC-57 冲突 |
| 58 | T | **T** | `TestAC36PostReceiptDisputeDoesNotRollback`（`delivery_integration_test.go:322`）只证 receipt 保留；无“进入售后/退款”断言 |
| 59 | F | **F** | 3/4 分支已实现并测试：退款投影先于捕获（`refund_consumer.go:72`/测试 `:309`）、收货先于发货（`delivery.go:392`/测试 `:459`）、缺货解决先于上报（`shortage.go:128`/`t5_ac59_shortage_test.go:11`）；“库存失败先于支付成功”仍无事件/消费者 |
| 60 | F | **E** | `TestAC60HistoricalPaidReadBackfillRefundShip`/`TestAC60LegacyRefundAllocationIdempotent`/`TestAC60ShippingConfirmsHeldAndBlocksMissing`（`t5_ac60_ac63_integration_test.go:26,166,222`）+ 真实迁移 |
| 61 | F | **B** | 仍只有 runbook/REVIEW 指标（`ac50_review_audit_fault_test.go:18`），30m 告警/日对账/人工入口未交付 |
| 62 | F | **T** | T3.2 已交付（`refund_commitment_release_integration_test.go:31-280`、`ac62_release_app_termination_test.go:17`）；普通售后跨服务 task 校验仍为 known limitation |
| 63 | F | **E** | AC-63 补偿/ack 已闭环：`legacy_resolution_worker.go:275-390`、`refund_release_ack_consumer.go:44-116`；`legacy_resolution_worker_test.go:469,526,559` |
| 64 | F | **F（部分）** | T3.4–T3.6 行/运费/168h 已交付并有测试（`t3_5_*`、`aftersales:1101`）；但后置补退由 AfterSales 直接调 `Payment.RefundOrder`（`aftersales/responsibility.go:173`），未走 Order 三层额度重校验；AC-64 仍有实现缺口 |
| 65 | T | **E** | T1.7 覆盖 Σ 快照/部分失败/崩溃续跑/已离仓 POST：`t17:26,204,306,442`、`tcc_compensation:794,1337,1392` |
| 66 | T | **B** | `settlement_switch.go:93` 明写 T4.4 未交付、shadow 启动 exit 4；现有测试只覆盖审批矩阵（`:157,207,308,399`） |

未单列的 7 条（50、52、53、54、55、67、68）分类与证据未实质变化：AC-50/67/68 仍 E；AC-52/53/54/55 仍 T。

## 3. 逐 AC 分类索引

| AC | 分类 | 一句话依据 |
|---|---|---|
| 39 | F | 请求金额校验存在但错误码不符；渠道捕获≠pay_cent 不退款；Order 允许少付 |
| 40 | T | 零元无捕获/有捕获门禁已测；捕获退款分支受 AC-39 阻塞 |
| 41 | F | `refundNonEffective` 已存在但 TCC PAID 早退不可达；无 `DUPLICATE_PAYMENT` |
| 42 | B | gateway 透传但无“捕获未结算=处理中”事实；前端无法展示 |
| 43 | T | 崩溃续跑已测；CANCELLED/HELD-CONFIRMED 收敛缺测试 |
| 44 | F | 回调金额/身份冲突退款分支缺失；重复回调副作用无测试 |
| 45 | F | 第二支付拒绝有测试；PAID 他支付不退款；错误码不符 |
| 46 | T | CAS/退款命令已测；PAID 时 `ORDER_ALREADY_PAID` 未断言 |
| 47 | F | 库存明确失败不退款/不 CANCEL；无 `INVENTORY_NOT_READY` |
| 48 | T | 许可矩阵已测；Ship-CANCELLED/行 CONFIRMED 门禁未测 |
| 49 | F | gateway 透传 Order proto，四事实缺库存可履约；无 handler 契约测试 |
| 50 | E | AC-50 REVIEW/额度/释放矩阵测试 + race/fault |
| 51 | E | TCC 逐组/Σ/MANUAL_HOLD/崩溃续跑测试 |
| 52 | T | 缺货退款有测试；未断言 CancelIfCreated/已离仓不取消 |
| 53 | T | 非生效退款订单投影已测；多 intent/聚合口径断言不全 |
| 54 | T | 单组隔离已测；整单全退阻断所有未发组未测 |
| 55 | T | Payment 事实投影已测；超时未知保持处理中缺断言 |
| 56 | F | 无 RESTOCKED/补货到货/解除禁发；4h/48h 部分 |
| 57 | T | CREATED 拒绝已实现/已测；CANCELLED/幂等/争议缺测；错误码冲突 |
| 58 | T | receipt 保留已测；售后/退款进入未断言 |
| 59 | F | 3/4 乱序分支已实现/已测；库存失败先于支付成功缺失 |
| 60 | E | 历史读取/回填/退款/发货 + 真实迁移测试 |
| 61 | B | 30m 告警/人工重放/每日对账未交付 |
| 62 | T | 释放矩阵/D-24/幂等已测；普通售后跨服务 task 为 known limitation |
| 63 | E | 唯一/歧义/零元/COMPENSATING/ack/Payment 最后测试 |
| 64 | F | 行/组/责任/168h 有测试；后置补退未走 Order 三层重校验 |
| 65 | E | Σ 快照/逐组/部分失败/崩溃续跑测试 |
| 66 | B | T4.4 shadow 未交付；只有审批矩阵 |
| 67 | E | 零元短路/正金额拒绝/回库/无 Payment 测试 |
| 68 | E | AfterSales 零元终态端到端测试 |

## 4. EVIDENCE-READY（7）— 只需绑定证据/复跑

> 命令默认：
> `export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly`
> `export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5audit?parseTime=true&loc=UTC' TEST_NATS_URL='nats://127.0.0.1:4222'`
> 其他包把库名换成 `mall_payment_t5audit` / `mall_fulfillment_t5audit` / `mall_aftersales_t5audit` / `mall_inventory_t5audit`。

| AC | 证据（file:line / test） | 覆盖断言 | 建议命令 |
|---|---|---|---|
| **AC-50** | `order/ac50_review_integration_test.go:102,159,203,347,405,438,537,567,597,640`；`ac50_review_audit_fault_test.go:18,117,184`；`ac50_review_race_test.go:59,102,143,179` | 额度/PARTIAL/POST/legacy/zero；REVIEW 不写 PRE；TCC Tx2 gate；audit/re-arm；Ship-vs-cancel 单终态 | `go test ./internal/services/order -run 'TestAC50Review\|TestTCCReviewTx2' -count=1`；`-race`：`-run 'TestAC50Review(Concurrent\|ShipCancelRace\|Tx2Disappeared\|LateCancelDoesNotWash)'` |
| **AC-51** | `order/t17_evidence_integration_test.go:26,204,306,371`；`order/tcc_compensation_integration_test.go:377,512,581,660,1457,1550`；`order/tcc_review_integration_test.go:34,137,228` | PENDING 捕获 CAS；逐组 `tcc:<payment_no>:<group_no>`；全部准入后打款；部分失败；无组 G1；已退跳过；MANUAL_HOLD | `go test ./internal/services/order -run 'TestT17\|TestTccCancel\|TestTCCReview' -count=1`；`-race`：`-run 'TestTccCancelConcurrent'` |
| **AC-60** | `order/t5_ac60_ac63_integration_test.go:26,166,222`；`order/t5_migration_integration_test.go:86-102`；`order/legacy_refund_allocation.go:36`；`refund_seq.go:20,55` | 历史 PAID 读取/唯一回填/退款/发货；`legacy:<order_no>:<seq>` 幂等分配；HELD→Confirm、MISSING→缺货/退款；真实迁移 | `go test ./internal/services/order -run 'TestAC60\|TestT5RealMigration' -count=1 -v` |
| **AC-63** | `order/t5_ac60_ac63_integration_test.go:98`；`order/legacy_resolution_worker_test.go:469,526,559`；`order/refund_release_ack_consumer_test.go:20,57`；`order/legacy_resolution_worker.go:275-390`；`migrations/order/0024,0025` | unique/ambiguous/zero/COMPENSATING；release ack 后 Payment 最后；FAILED/超时零 Payment；重复 ack 幂等；7 天 EXPIRED_FINANCE | `go test ./internal/services/order -run 'TestAC63\|TestLegacy24h\|TestRefundReleaseAck\|TestLegacyExpiry\|TestLegacyExpiredFinance' -count=1 -v` |
| **AC-65** | `order/t17_evidence_integration_test.go:26,204,306,442`；`order/tcc_compensation_integration_test.go:794,1337,1392`；`order/tcc_admission_integration_test.go:36,147,210,371` | 同一 Payment 快照 Σ；快照变化阻断；逐组准入；全部准入后打款；部分失败只补未完成；已离仓 POST/未离仓 PRE | `go test ./internal/services/order -run 'TestT17\|TestTccCancel\|TestTccAdmission' -count=1`；`-race`：`-run 'TestT17RefundingRejectsConcurrentAuthorizeShipment\|TestTccCancelConcurrent'` |
| **AC-67** | `order/ac50_review_integration_test.go:159,567,597`；`order/refund_admission_integration_test.go:446,600`；`aftersales/zero_refund_integration_test.go:182,221,274,327,366,413,497,562,594` | 零元短路同事务 DONE、无 PENDING、不调 Payment；正金额拒绝；回库前不短路；重复幂等；未 PAID 不建 S19 | `go test ./internal/services/order -run 'TestAC50ReviewZero\|TestAdmitRefundZero' -count=1`；`go test ./internal/services/aftersales -run 'TestZero' -count=1` |
| **AC-68** | `aftersales/zero_refund_integration_test.go:497`（端到端）、`:182`、`:562`；`order/refund_admission_integration_test.go:446` | AfterSales `REFUNDED/effective=0/refunded=0/CONSUMED/refund_no=''`；`source=system_zero`；无 Payment；`DONE(zero_amount)` 推导 | `go test ./internal/services/aftersales -run 'TestZeroAfterSaleEndToEnd\|TestZeroAfterSaleRefundTask\|TestZeroAfterSaleApprovalRejects' -count=1 -v` |

**说明**：E 只表示“现有测试覆盖关键断言”，不等于 Reviewer 已 AC-VERIFIED。AC-51/65/67 在 §15 仍为“有引用”；AC-50/60/63 已是“已验证”，本审计复跑一致。

## 5. TEST-GAP（11）— 只写测试可补，含最小可验证断言

> 以下“最小断言”按 1–3 条给出，供直接写测试；测试文件为建议名（当前不存在）。所有新增测试不得改生产代码；若发现必须改生产代码，升级为 F 并停止本批。**注意**：SPEC-0002 §5.6 的部分字符串错误码当前未实现（如 `SHIPMENT_NOT_SHIPPED`、`RECEIPT_DISPUTE_OPEN`、`ORDER_ALREADY_PAID`、`FULFILLMENT_NOT_ALLOWED`、`INVENTORY_NOT_READY`）；T 批只断言“拒绝/状态/副作用”及 `apperr` 类别，字符串错误码的缺口登记在 §6 或 AC-57 注，避免写出必失败测试。

| AC | 现有代码/测试 | 最小可验证断言（1–3 条） | 建议测试文件 / 命令 | 预计 |
|---|---|---|---|---|
| **AC-40** | `order/zero.go:28-64`（零元短路 + captured 门禁）；`legacy_resolution_worker_test.go:48,77,262`；`tcc_precheck_integration_test.go:296` | ① `pay_cent=0` + captured intent → `AdmitRefund(source=system_zero)` 拒绝且 `legacy_payment_resolution` 恰好 1 行、`orders.settlement_payment_no=''`；② 24h 到期仍不得 `EXPIRED_ZERO`，保持 `COMPENSATING`/`EXPIRED_FINANCE`；③ 无捕获零元 → `zero:<order_no>` 且 Payment 零调用 | `order/t5_ac40_test.go`；`go test ./internal/services/order -run 'TestAC40' -count=1 -v` | ~30s |
| **AC-43** | `payment/settlement.go:57-107,146-226`；`settlement_task_integration_test.go:69,105`；`order/t16_payment_cancel_integration_test.go:394,650` | ① captured + `CANCELLED` → Payment 全额退款恰一次（金额=`captured`、幂等键稳定），task `DONE`，订单保持 `CANCELLED`；② `HELD` 释放 / `CONFIRMED` 走 `TccCancelConfirm` 后再退款，顺序可观察（先 release/补偿，后 refund）；③ lease 过期后 resume 只 finish 一次，不重复退款 | `payment/t5_ac43_test.go`；`go test ./internal/services/payment -run 'TestAC43' -count=1 -v`；`-race` 同 run | ~30s |
| **AC-46** | `order/service.go:415-510`；`t16_payment_cancel_integration_test.go:489,193,329` | ① 已 `PAID` 调 `CancelOrder` → 失败（当前为通用 `FailedPrecondition`，`ORDER_ALREADY_PAID` 字符串未实现）、状态仍 `PAID`、无 `order.refund_requested`；② 并发 `CancelOrder` vs 支付确认只产生一个终态，败者返回当前状态；③ 已 `CANCELLED` 再取消幂等返回 `CANCELLED` | `order/t5_ac46_test.go`；`go test ./internal/services/order -run 'TestAC46' -count=1 -v`；`-race` 用于 ② | ~30s |
| **AC-48** | `order/settlement.go:307-408`；`settlement_integration_test.go:281,341,356,368`；`fulfillment/service.go:220-227` | ① 运单 `CANCELLED` 调 `Ship` → 失败、状态仍 `CANCELLED`、无 `shipment.shipped`；② 任一行未 `CONFIRMED`（fake `CheckOrderReady` 返回 `HELD`→Confirm、`MISSING`→拒绝）→ 不消费许可；③ 许可 `CONSUMED` 不同 `shipment_no` → 拒绝，`REVOKED` → 拒绝 | `order/t5_ac48_test.go` + `fulfillment/t5_ac48_test.go`；`go test ./internal/services/order -run 'TestAC48' -count=1`；`go test ./internal/services/fulfillment -run 'TestAC48' -count=1` | ~40s |
| **AC-52** | `order/shortage.go:34-104`；`settlement_integration_test.go:880`；`refund_release_integration_test.go:462`；`aftersales/settlement_integration_test.go:799` | ① SYSTEM 缺货退款未离仓 → `CancelIfCreated` 被调用且该组运单 `CANCELLED`、许可 `REVOKED`/PRE；② 已离仓 → 不调用 `CancelIfCreated`、POST 允许、只退款；③ 金额只含该组 `freight_share`，不摊他组 | `order/t5_ac52_test.go`；`go test ./internal/services/order -run 'TestAC52' -count=1 -v` | ~30s |
| **AC-53** | `payment/service.go:192-218`；`order/refund_consumer.go:54-62`；`order/refund_consumer_integration_test.go:169`；`payment/settlement_integration_test.go:155` | ① 非生效捕获退款（`NonEffectiveCapture=true`）→ 订单 `refunded_cent/refund_status` 不变、承诺不 SETTLED；② 多 intent 时整单判定用订单级 `captured/refunded` 之和，不用单 intent；③ `GetPaymentByOrder` 聚合只作 Payment 事实，不写入订单额度 | `order/t5_ac53_test.go`；`go test ./internal/services/order -run 'TestAC53' -count=1`；`go test ./internal/services/payment -run 'TestAC53' -count=1` | ~40s |
| **AC-54** | `order/settlement.go:368-397`；`settlement_integration_test.go:356,368`；`t17_evidence_integration_test.go:442` | ① 两组订单整单全退 → 两组 `AuthorizeShipment` 均拒绝，未发运单均取消/许可 REVOKED；② 仅 G1 退款 → G2 仍可授权（现有断言保留）；③ 已 `SHIPPED` 组不被取消/不回滚 | `order/t5_ac54_test.go`；`go test ./internal/services/order -run 'TestAC54' -count=1 -v`；`-race` 用于并发组 | ~30s |
| **AC-55** | `order/refund_consumer.go:84-140`；`tcc_reconcile_integration_test.go:44,89,159`；`settlement_integration_test.go:379,423` | ① Payment 退款超时/未知 → 订单保持 `REFUNDING`/可重试，任务未 `DONE`，不显示 `REFUNDED`；② Payment 后到成功 → 投影补到 `REFUNDED`，不重复退款；③ 零元单仍按 AC-68 例外，不走 Payment 事实 | `order/t5_ac55_test.go`；`go test ./internal/services/order -run 'TestAC55' -count=1 -v` | ~30s |
| **AC-57** | `fulfillment/delivery.go:386-408`；`delivery_integration_test.go:459`；`settlement_integration_test.go:177` | ① `CANCELLED` 确认收货 → 拒绝、无 `shipment_receipts` 行、状态不变；② 重复确认（`SHIPPED`/`RECEIVED`）→ 只 1 行 receipt，重复返回幂等；③ 未解决争议 → 拒绝且无 receipt（当前消息 `shipment has an open receipt dispute`；AC 文本 `RECEIPT_DISPUTE_OPEN` 字符串未实现，按 §5 注只断言行为）；④ `CREATED` 拒绝（错误码按 PO 裁决：`SHIPMENT_NOT_SHIPPED` vs `EVENT_OUT_OF_ORDER`；当前为 `EVENT_OUT_OF_ORDER`） | `fulfillment/t5_ac57_test.go`；`go test ./internal/services/fulfillment -run 'TestAC57' -count=1 -v` | ~30s |
| **AC-58** | `fulfillment/delivery.go:724-786`；`delivery_integration_test.go:322` | ① 收货后争议成立 → receipt 行保留、`shipments.status=RECEIVED`；② 随后对该组 `AdmitRefund` 返回 `POST_SHIP_ALLOWED` 且退款可完成，receipt 不回滚；③ 争议成立不自动创建/不覆盖 receipt | `fulfillment/t5_ac58_test.go` + `order/t5_ac58_test.go`；`go test ./internal/services/fulfillment -run 'TestAC58' -count=1`；`go test ./internal/services/order -run 'TestAC58' -count=1` | ~40s |
| **AC-62** | `order/refund_commitment_release.go:73-296`；`refund_commitment_release_integration_test.go:31,106,119,140,173,198,223,258,280`；`ac62_release_app_termination_test.go:17` | ① 普通售后 `FAILED_PERMANENT` + D-24 授权 → 恰好一次 `RESERVED→RELEASED`，task 原终止记录保留，不触发退款；② 缺授权/超阈值/过期/金额不等 → `REFUND_RELEASE_NOT_AUTHORIZED`/`REFUND_COMMITMENT_CONFLICT`，零状态变更；③ 重复释放返回首次结果、无双重释放 | `order/t5_ac62_test.go`；`go test ./internal/services/order -run 'TestAC62\|TestReleaseCommitment' -count=1 -v` | ~40s |

**AC-57 的契约冲突（必须先裁决，否则测试只能锁行为不能锁错误码）**：AC-57 要求 `CREATED/CANCELLED → SHIPMENT_NOT_SHIPPED`；AC-59 要求“收货先于发货 → `EVENT_OUT_OF_ORDER`”。当前实现对 `CREATED` 返回 `EVENT_OUT_OF_ORDER`，对 `CANCELLED` 返回通用 `shipment was cancelled`。T5 可先断言“拒绝 + 无副作用”，错误码留给 PO 裁决。

## 6. FEATURE-GAP（9）/ BLOCKED（3）— 不排入 T5 批次

> 按 2026-11-29 范围决定：这些 AC 只登记缺口/依赖，不在 T5 补证据批次中；owner/expiry 沿用 §15.3 的 Developer / 2026-12-31（另有标注除外）。

| AC | 缺什么 / 与 AC 冲突 | 依赖 | 建议 owner / expiry | 关键代码 |
|---|---|---|---|---|
| **AC-39** | ① 全仓无 `PAYMENT_AMOUNT_MISMATCH` 错误码；② 回调“渠道捕获≠intent 金额”只报错，不按 AC-39 全额退款/告警；③ `paidAmount` 只拒超付，允许少付进入 PAID | 无新契约；属实现修复（Phase 0 已批准口径） | Developer / 2026-12-31 | `payment/service.go:116-118,297-300`；`order/service.go:1373-1382` |
| **AC-41** | `refundNonEffective` 已存在但 TCC 路径不可达：`markPaidTCC` 对任何 `PAID` 直接 `return nil`，未比较 `settlement_payment_no`；无 `DUPLICATE_PAYMENT` 返回；无退款测试 | 依赖 AC-39 的支付级退款口径 | Developer / 2026-12-31 | `payment/tcc.go:43-46`；`payment/settlement.go:181-226` |
| **AC-44** | 回调 `payment_no` 已存在但金额/订单不一致：只报错，不按 AC-39 退款/告警；重复回调副作用无测试 | 依赖 AC-39 | Developer / 2026-12-31 | `payment/service.go:284-300` |
| **AC-45** | 第二支付拒绝有测试，但 PAID 且他支付时 `tcc.go:45-46` 直接成功、不退款；无 `DUPLICATE_PAYMENT` | 与 AC-41 同一修复点 | Developer / 2026-12-31 | `payment/tcc.go:43-46`；`order/duplicate_payment_integration_test.go:12` |
| **AC-47** | 库存明确失败/超时：只 `TccCancelConfirm` 补偿已确认行并返回错误；订单保持 `PENDING_PAYMENT`，不 `CANCELLED`、不退款、无 `INVENTORY_NOT_READY` | 无新契约；复用 T1.6 取消/退款命令与 Inventory 补偿 | Developer / 2026-12-31 | `order/service.go:650-690`；`t5_ac47_test.go:40` |
| **AC-49** | API/BFF 不输出“支付/结算/库存可履约/发货许可”四类事实：proto 只有 `status/refund_state/available_actions/shipment_status`，无 settlement 处理中、无 inventory-ready；无 handler 契约测试 | API/BFF 契约（可能加 proto 字段） | Developer + Architect / 2026-12-31 | `mall.proto:641-651`；`order/repo.go:97-127` |
| **AC-56** | 无 `RESTOCKED`、无补货到货入口/解除禁发、无终态后补货拒绝；`shortage.go` 仅 `NOTIFIED/RESOLVED_WAIT/RESOLVED_REFUND`；4h/48h 仅部分测试 | 需仓库补货到货契约/入口（新事件或 RPC） | Developer + PO / 2026-12-31 | `shortage.go:22-23,238` |
| **AC-59** | 第 3 分支“库存失败先于支付成功 → 结算立即失败并退款、不得先确认库存”缺失；`inventory.operation_failed` 已在 registry，但无 Order 消费者/无 order_no 映射 | 事件 schema/消费者（可能需契约变更） | Architect + Developer / 2026-12-31 | `events/registry.go:365`；`order/refund_consumer.go:72`；`fulfillment/delivery.go:392`；`shortage.go:128` |
| **AC-42** | gateway 只透传 Order proto，无“捕获成功但订单 PENDING_PAYMENT 只显示支付处理中”的事实；“PAID≠可发货”无契约测试 | 前端/BFF 字段 + settlement 处理中事实 | Developer + front-end / 2026-12-31 | `gateway/order_handlers.go:42-59`；`mall.proto:641-651`；`order/repo.go:97-127` |
| **AC-61** | 无 30 分钟“支付处理中”用户展示/运营告警；无按 `payment_no/refund_id/after_sale_no/batch_id` 的人工重放入口；无每日对账 | 告警/运维入口/对账作业（T5.3/ops） | ops + Lead / 2026-12-31 | `docs/ops.md`；`ac50_review_audit_fault_test.go:18` |
| **AC-64** | 行/组/责任/168h 已实现；但后置补退由 AfterSales 直接调 `Payment.RefundOrder`（`aftersales/responsibility.go:173`），未按 AC-64 走 Order 行/组/订单三层额度重校验与“累计退运费 ≤ 组实付”校验 | 需 Order 侧补退准入/重校验（可能触及契约） | Developer + Architect / 2026-12-31 | `aftersales/responsibility.go:138-200`；`order/t3_5_*` |
| **AC-66** | T4.4 shadow 消费者未交付；`settlement_switch.go:93` 明写 shadow 启动 exit 4；只有审批/配置门禁测试 | T4.4（shadow 双消费/只记录不建单） | Developer + Architect / 2026-12-31 | `fulfillment/settlement_switch.go:93`；`settlement_switch_integration_test.go:157,207,308,399` |

**额外“本轮不能关闭”的 T 项（有测试但受 known limitation/裁决约束）**：

- **AC-62**：释放矩阵/D-24 已测，但普通售后 release 的跨服务 task 校验是 known limitation（§15.3/ADR-0007 §1，owner `lead`，expiry 2026-12-31）；T5 只能补“普通售后路径”证据，不能声称 AC-62 整体 AC-VERIFIED。
- **AC-57**：拒绝行为已测，但错误码与 AC-57 文本冲突，需 PO 裁决后才能定“可关闭”。

## 7. 批次建议（只含 E/T；不新增契约、不碰生产代码）

> 排序：先证据绑定（不写测试）→ 最小测试面 → 中等测试面。每批可一次交付 + 一次审查；命令均使用 §4 的 DSN 前缀。预计耗时按本机实测同包启动开销估算，不含首次编译。

### Batch 0 — EVIDENCE-READY 证据绑定（7 AC，无新测试）

| 项 | 内容 |
|---|---|
| AC | 50、51、60、63、65、67、68 |
| 改动 | 只写 `evidence_path`/命令/HEAD 绑定到矩阵；可复用 §4 命令 |
| 测试文件 | 无新增；只复跑/引用 |
| 命令 | `go test ./internal/services/order -run 'TestAC50Review\|TestT17\|TestTccCancel\|TestTCCReview\|TestAC60\|TestAC63\|TestLegacy24h\|TestRefundReleaseAck\|TestT5RealMigration' -count=1`；`go test ./internal/services/aftersales -run 'TestZero' -count=1` |
| 预计 | 2–3 min（order 子集 ~60–100s + aftersales ~20s） |
| 风险 | 证据必须绑定当前 HEAD；AC-51/65/67 仍“有引用”，不得写 AC-VERIFIED |

### Batch 1 — 最小测试面：AC-43 + AC-57（2 AC）

| 项 | 内容 |
|---|---|
| AC | 43、57 |
| 改动 | 仅新增测试；不改生产代码/迁移/proto |
| 测试文件 | `internal/services/payment/t5_ac43_test.go`；`internal/services/fulfillment/t5_ac57_test.go` |
| 命令 | `go test ./internal/services/payment -run 'TestAC43' -count=1 -v`；`go test ./internal/services/fulfillment -run 'TestAC57' -count=1 -v`；`-race` 同 run |
| 预计 | 各 ~30s，合计 ~1 min（含编译） |
| 风险 | AC-57 错误码先按“拒绝+无副作用”断言，错误码待 PO；AC-43 的 HELD/CONFIRMED 顺序断言需 fake inventory 记录调用顺序，避免依赖真实服务 |

**为什么先做这一批**：两条都是“实现已存在、只缺关键断言”，改动面最小（2 个包、2 个测试文件），可最快验证旧审计的 AC-57 过期结论，并为后续 order 批提供 fixture 参考。

### Batch 2 — order/fulfillment 许可与缺货：AC-46 + AC-48 + AC-52 + AC-54（4 AC）

| 项 | 内容 |
|---|---|
| AC | 46、48、52、54 |
| 改动 | 仅新增测试；复用现有 `seed*`/fake ports |
| 测试文件 | `internal/services/order/t5_ac46_test.go`、`t5_ac48_test.go`、`t5_ac52_test.go`、`t5_ac54_test.go`；如需可加 `fulfillment/t5_ac48_test.go` |
| 命令 | `go test ./internal/services/order -run 'TestAC46\|TestAC48\|TestAC52\|TestAC54' -count=1 -v`；`-race` 用于 AC-46/54 |
| 预计 | ~40–60s（order 包启动 + 8–10 个测试）；`-race` 另 ~25s |
| 风险 | AC-46 的并发用例易受时序影响，优先用现有 CAS 断言而非 sleep；AC-52 的 `CancelIfCreated` 需 fake fulfillment 记录 group；AC-54 整单全退的组数据需多组 fixture |

### Batch 3 — payment/order 口径：AC-40 + AC-53 + AC-55（3 AC）

| 项 | 内容 |
|---|---|
| AC | 40、53、55 |
| 改动 | 仅新增测试；不碰生产代码 |
| 测试文件 | `internal/services/order/t5_ac40_test.go`、`t5_ac53_test.go`、`t5_ac55_test.go` |
| 命令 | `go test ./internal/services/order -run 'TestAC40\|TestAC53\|TestAC55' -count=1 -v` |
| 预计 | ~40s |
| 风险 | AC-40 的“captured intent 全额退款”分支受 AC-39 阻塞：本批只断言“不得零元/必须排队/不得 EXPIRED_ZERO”，不得把 AC-39 未实现写成通过；AC-55 用 fake payment 超时，避免真实等待 |

### Batch 4 — 收货后/释放：AC-58 + AC-62（2 AC）

| 项 | 内容 |
|---|---|
| AC | 58、62 |
| 改动 | 仅新增测试；AC-62 普通售后路径只记录 known limitation，不伪装全量 |
| 测试文件 | `internal/services/fulfillment/t5_ac58_test.go`、`internal/services/order/t5_ac58_test.go`、`internal/services/order/t5_ac62_test.go` |
| 命令 | `go test ./internal/services/fulfillment -run 'TestAC58' -count=1`；`go test ./internal/services/order -run 'TestAC58\|TestAC62' -count=1` |
| 预计 | ~35s |
| 风险 | AC-58 跨服务（Fulfillment receipt + Order admit）需 fake/DB 边界写清；AC-62 只断言普通售后路径的当前行为并记录 known limitation，不得写成整体闭环 |

**T5 批次总量**：E 7 + T 11 = 18 AC；新增测试约 25–30 个断言；不新增迁移/proto/生产代码。F/B 的 12 条不在上述批次。

## 8. 本轮 T5 明确不能关闭的 AC

| AC | 分类 | 原因 | owner | expiry |
|---|---|---|---|---|
| 39 | F | 渠道金额不符退款/错误码/少付校验未实现 | Developer | 2026-12-31 |
| 41 | F | 非生效捕获退款在 TCC PAID 早退不可达；无 `DUPLICATE_PAYMENT` | Developer | 2026-12-31 |
| 42 | B | gateway 无“支付处理中”事实，前端无法展示 | Developer + front-end | 2026-12-31 |
| 44 | F | 回调金额/身份冲突退款分支缺失 | Developer | 2026-12-31 |
| 45 | F | PAID 他支付不退款；错误码不符 | Developer | 2026-12-31 |
| 47 | F | 库存明确失败不退款/不 CANCEL/无 `INVENTORY_NOT_READY` | Developer | 2026-12-31 |
| 49 | F | 四事实 API/BFF 输出缺失 | Developer + Architect | 2026-12-31 |
| 56 | F | 无 RESTOCKED/补货到货/解除禁发 | Developer + PO | 2026-12-31 |
| 59 | F | 库存失败先于支付成功分支缺失（3/4 已实现） | Architect + Developer | 2026-12-31 |
| 64 | F | 后置补退未走 Order 三层额度重校验（行/运费/168h 主路径已实现） | Developer + Architect | 2026-12-31 |
| 61 | B | 30m 告警/人工重放/每日对账未交付 | ops + Lead | 2026-12-31 |
| 66 | B | T4.4 shadow 消费者未交付 | Developer + Architect | 2026-12-31 |
| 62 | T（known limitation） | 普通售后 release 跨服务 task 校验未实现（TCC 矩阵已测）；只能补证据，不能整体 AC-VERIFIED | lead | 2026-12-31 |
| 57 | T（待裁决） | 拒绝行为已实现，但 `SHIPMENT_NOT_SHIPPED` vs `EVENT_OUT_OF_ORDER` 契约冲突；PO 裁决前不能关闭 | PO | 2026-12-31 |

## 9. 实际执行的命令与结果（HEAD `6896ced`）

> 全部使用 `GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly`；`TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/<表内 DB>?parseTime=true&loc=UTC'`；`TEST_NATS_URL='nats://127.0.0.1:4222'`；日志在 `/tmp/t5audit/`（仓外，未污染工作树）。**0 FAIL / 0 SKIP**（`--- SKIP` 计数为 0；grep 无输出时退出码 1 属预期）。

| # | 包 / 范围 | DB | 命令（`-run` 摘要） | 结果 | 耗时 |
|---|---|---|---|---|---|
| 1 | order T5 子集 | `mall_order_t5audit` | `-run 'Test(AC5[0-9]\|T5\|Legacy\|RefundRelease\|RefundConsumer\|PaymentRefunded)'` | **67 RUN / 62 PASS / 0 FAIL / 0 SKIP** | 60.217s（wall 1m7.253s） |
| 2 | order T5.3/AC60/63/62/TCC 子集 | `mall_order_t5audit` | `-run 'Test(AC60\|AC63\|AC47\|AC62\|ReleaseCommitment\|T17\|TccCancel\|TccAdmission\|AdmitRefund\|T3\|ConcurrentMarkPaid\|GroupShortage\|ShippingPermit\|AuthorizeShipment\|MultiGroupRefund\|MultiGroupZero\|PaymentRefundedBeforeCapture)'` | **100 PASS / 0 FAIL / 0 SKIP** | wall 1m38.183s |
| 3 | order `-race` 竞态子集 | `mall_order_t5audit` | `-race -run 'Test(AC50ReviewConcurrent\|AC50ReviewShipCancelRace\|AC50ReviewTx2Disappeared\|AC50ReviewLateCancelDoesNotWash\|T1_6ConcurrentPendingCapturedCancelSingleWinner\|ShippingPermitAndRefundRace\|TccCancelConcurrentAndRepeatedIsIdempotent\|TccCancelConcurrentPrecheckConvergesOnFrozenBatch\|TccAdmissionConcurrentIsIdempotent\|MultiGroupConcurrentRefundsDoNotWriteRelease\|RefundBatchConcurrent\|AdmitRefundConcurrentSameLine)'` | **12 PASS / 0 FAIL / 0 SKIP** | wall 24.364s |
| 4 | payment 全包 | `mall_payment_t5audit` | `go test ./internal/services/payment -count=1 -v` | **49 PASS / 0 FAIL / 0 SKIP** | wall 10.638s |
| 5 | payment 全包 `-race` | `mall_payment_t5audit` | `go test -race ./internal/services/payment -count=1 -v` | **49 PASS / 0 FAIL / 0 SKIP** | wall 14.844s |
| 6 | fulfillment 子集 | `mall_fulfillment_t5audit` | `-run 'Test(AC\|Ship\|Cancel\|Settlement\|Refund\|Review\|Create\|Validate)'` | **30 PASS / 0 FAIL / 0 SKIP** | wall 15.836s |
| 7 | aftersales 子集 | `mall_aftersales_t5audit` | `-run 'Test(Zero\|AC14\|AC31\|AC32\|Review\|AfterSale\|Refund)'` | **23 PASS / 0 FAIL / 0 SKIP** | wall 19.445s |
| 8 | inventory 子集 | `mall_inventory_t5audit` | `-run 'Test(RefundRelease\|Compensation\|Confirm\|Cancel\|Release\|Legacy\|Ack)'` | **35 PASS / 0 FAIL / 0 SKIP** | wall 12.356s |

**覆盖面核对**：#1/#2 覆盖 `t5_*`、`ac5*`、`legacy_*`、`refund_release*`、`refund_consumer*` 以及 AC-60/63 的 T5 用例；#4/#5 覆盖 payment 全包（settlement/refund batch 等；callback 仅有参数校验用例）；#6 覆盖 fulfillment 收货/许可/切换；#7 覆盖零元售后；#8 覆盖 refund release consumer。所有上述 run 的 `--- SKIP` 计数为 0，未用 SKIP 充当覆盖。

**关键跑出项**（从日志确认）：
- `TestAC60HistoricalPaidReadBackfillRefundShip` PASS 1.79s；`TestAC63LegacyResolutionAndQueue` PASS 2.23s；`TestAC60LegacyRefundAllocationIdempotent` PASS 0.56s；`TestAC60ShippingConfirmsHeldAndBlocksMissing` PASS 1.16s。
- `TestLegacy24hAckThenPaymentAndExpiredRefund` PASS 1.00s；`TestLegacy24hFailedAckKeepsCompensatingAndPaysNothing` PASS 0.90s；`TestLegacy24hPaymentFailureKeepsCompensating` PASS 1.05s。
- `TestSettlementTaskCrashResume` / `TestSettlementTaskMaxAttemptsFailsPermanent` 在 payment 全包中 PASS。
- `TestAC59ReceiptBeforeShipmentRejected`、`TestPaymentRefundedBeforeCaptureRejected`、`TestAC59ShortageResolutionBeforeReportRejected` PASS。
- `TestAC62ReleaseRequiresAppTermination` PASS 4.23s；`TestAC47MarkPaidConfirmFailureCompensates` PASS 0.51s。

**未跑**：order 全包（非 `-race`）/order 全包 `-race` 未在本轮重跑（T5.2 旧证据为 195.753s；本审计只跑上述子集）；未跑生产/UAT/部署/告警；未做真实前端 E2E。**不得把未跑项当覆盖。**

## 10. 结论与给 Lead 的建议

1. **T5 可以在本轮补完的**：7 条 E 的证据绑定 + 11 条 T 的测试；按 Batch 0→4 交付，全部 test-only，不新增契约、不碰生产代码。
2. **必须先回实现的 9 条 F**：AC-39/41/44/45（同一支付捕获退款簇）、AC-47（库存失败退款/取消）、AC-49（四事实 API）、AC-56（RESTOCKED）、AC-59（库存失败先于支付成功）、AC-64（后置补退三层重校验）。其中 AC-39/41/44/45 可以合成一个 L2 实现变更（同一代码区域），但**不在 T5 批次内**。
3. **3 条 B**：AC-42/61/66 分别依赖前端/BFF、运维告警入口、T4.4；T5 不排。
4. **旧审计最需要纠正的三点**：AC-57 已拒绝 CREATED（但错误码冲突）；AC-59 已实现 3/4 分支（第 3 分支仍缺）；AC-41/45 不是“无实现”，而是“实现存在但 TCC PAID 早退使其不可达”，这比旧结论更严重——资金正确性必须回实现修。
5. **AC-60/63/AC-50/51/65/67/68** 现有测试已足够支撑证据矩阵；Reviewer 仍需按精确 HEAD 复核后写 AC 状态，本审计不代替裁决。
