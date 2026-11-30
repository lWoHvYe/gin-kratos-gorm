# PAY-AC58-STATUS-SYNC-01 — AC-55 / AC-58 验收状态同步（Review 写入）

## 0. 任务字段

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-STATUS-SYNC-01` |
| 级别 | 实现变更（**doc-only 状态同步**；不改代码/测试/迁移/proto/AC 正文） |
| 阶段 | 代码（验收状态表写回；无代码 delta） |
| 风险层 | R2（只改 §15.1 的 AC-55/AC-58 两行；不改 AC/INV/行为；审查者未升级） |
| base..head | `f789174`（审查/写入前 HEAD；行为代码 `b412b8b`；`f789174` 仅注释与台账/证据，`git diff --stat b412b8b..f789174` 的 `.go` 改动只有两处注释） |
| Spec | `specs/0002-payment-settlement-admission/spec.md` §15.1（AC-55/AC-58） |
| 关联 ADR | ADR-0007 §5.1/§5.2；ADR-0014（Accepted；争议组范围） |
| 审查者 | `reviewer-ac55-ac58-status`（独立；未参与 LEDGER/CHAIN 写作） |
| 结论 | **状态同步完成（0 blocker；AC-55 `有引用 → 有引用`；AC-58 `有引用 → 有引用`；0 行升级）** |
| release_status | **NOT RELEASE** |

## 1. 判定规则（本轮实际采用）

1. **已验证**：该 AC 的**全部关键分支**都有断言，且证据由独立审查者复跑、绑定 HEAD，有独立 oracle（读表/事件/外部事实，不依赖实现自述）。只有部分分支 → `有引用`，并在 §15.1 证据列括注缺什么。
2. **有引用**：至少一个关键分支有可复跑已审证据，但仍有未覆盖分支。
3. 不得把 `SCOPED-PASS` 当全量 `PASS`；不得把“测试绿”当“AC 已验证”；不得用作者自述当证据。
4. 本 AC 判定只看**已审证据 + 当前 HEAD 代码**；`SCOPED-PASS` 的“声明范围”与未覆盖项逐条对照。

## 2. 证据基线与独立 oracle

| 证据 | 绑定 HEAD | 已审裁决 | 对本轮的作用 |
|---|---|---|---|
| `PAY-AC58-LEDGER-01`（A1） | 实现 `98dc630`；审 `3fc2aa7` | R3 SCOPED-PASS；0 blocker；3 注记 | `AdmitRefund` PRE/POST 为 aftersale/system_shortage 写 `refund_applications`；`payment.refunded` → DONE；O19/REVIEW 不写；TCC/零元 writer 不被覆盖 |
| `PAY-AC58-LEDGER-02` | 代码 `b412b8b`；审 `699eb11` | R3 round 1 FAIL（B1/B2）→ round 2 **SCOPED-PASS**（B1/B2 关闭） | 严格等额 fail-closed（低/高/账本分歧均回滚）；空 source 入口归一 `aftersale` + helper 拒绝；等额路径 DONE/重放幂等 |
| `PAY-AC58-CHAIN-03` | 代码 `4867b4b`；审 `2865b7e` | R3 SCOPED-PASS；0 blocker | 四服务 harness：争议 UPHELD → 售后 → 审批/退款 → Order `POST_SHIP_ALLOWED` → Payment `refunds`；receipt 不回滚 |
| `PAY-AC58-CHAIN-04` | 代码 `6401056`；审 `e282673` | R3 SCOPED-PASS；0 blocker | Order `payment.refunded` 投影接缝；after-sale `REFUND_ONLY/1000/DISPUTE:*/G1` 断言 |
| 当前 HEAD `f789174` | 行为代码 `b412b8b` | 本审查者复跑（§5） | `ac58_chain3_test.go` 在 LEDGER-01 后已断言 `refund_applications=DONE`；CHAIN-04 时点“POST 无 application 行”的表述已过时 |

**独立 oracle（不依赖作者自述）**：直接读 `refund_applications`、`order_refund_commitments`、`orders`、`payment.refunded` outbox、`after_sales`/`after_sale_items`、`shipment_receipts`/`shipments`、`refunds`；事件由生产 seam（`payment.refunded` outbox → `order.HandlePaymentRefundedJSON` → `applyPaymentRefunded`）驱动；本审查者在 `f789174` 独立复跑（§5）。

## 3. AC-55（退款完成口径）

### 3.1 旧状态 → 新状态

**`有引用` → `有引用`（证据补充，不升级）**

### 3.2 已覆盖分支（可复跑、已审、有独立 oracle）

| 分支 | 断言/证据 | oracle |
|---|---|---|
| 等额 Payment 事实闭合执行账本与订单投影 | `internal/services/order/refund_consumer_integration_test.go:53` `TestPaymentRefundedSettlesCommitmentApplicationAndBatch`：commitment `SETTLED/10000`、application `DONE`、batch `DONE`、订单 `PAID/REFUNDED/FULL/10000`、`order.refund_projected` 恰 1 条、重放不改 version/不追加 outbox | 读 4 张表 + outbox |
| 金额不一致 fail-closed（低/高/账本分歧） | `refund_consumer_integration_test.go:334` `TestPaymentRefundedAmountMismatchFailsClosed` 3 子例：均报错；application `PENDING/10000`、commitment `RESERVED/10000`、订单 `refunded_cent=0`；ledger 分歧在 application 等额校验处失败、三表回滚 | 读 application/commitment/orders |
| `payment.refunded` 驱动真实四服务投影 | `internal/integration/ac58_chain3_test.go:26` `TestAC58FourServiceDisputeToRefund`：Payment outbox `payment.refunded` → `order.HandlePaymentRefundedJSON` → `refund_applications.state=DONE`；订单 `1000/REFUNDED/FULL` | 4 个 disposable DB + 真实 migrations |
| 无成功事实/部分成功/丢失事件/重复计数/并发 | `internal/services/order/tcc_reconcile_integration_test.go:44,89,159,190,248`：无事实保持 `REFUNDING`/`RESERVED`；部分成功保持 `REFUNDING`；补投影不重复退款；不与事件重复计数；并发幂等 | 读订单/commitment/投影 |
| 零元例外 | AC-67/68 证据（B0 aftersales 9/9）；本改变不改零元短路 | AC-67/68 |

### 3.3 未覆盖分支（不升级的理由）

- **运费 hold/封顶的首笔低额 Payment 事实（既有缺口，非本 change 回归）**：`internal/services/order/refund_consumer.go:181` 的 commitment 等额校验先于 application 判定；真实首笔低额（如 `RESERVED/10000` + Payment `9000`）仍 `Failed` 回滚，application 不 `DONE`、订单不投影。LEDGER-02 只是把该路径明确为“不静默 DONE”，**没有正例断言**；owner `lead` / expiry 2026-12-31（plan/evidence 已披露）。
- **退款执行超时未知**：只有“无成功事实保持 `REFUNDING`/`RESERVED`”的代理断言，没有超时/故障注入直接验证“保持可重试且展示处理中”。
- **payment-level（无 commitment）application 不 `DONE`**：`settlePaymentRefundLedgerTx` 在 commitment 缺失时提前返回（只投影订单），既有非目标。
- **部分/补退使用新 `refund_id` 的语义无断言**：LEDGER-02 的设计取舍是“低额/部分执行必须用新 `refund_id`”，但测试未构造“新 `refund_id` 补退”的正例；`TestTccReconcileWorkerKeepsRefundingForPartialBatch` 是 TCC 组内部分成功，不是补退身份语义。
- **展示语义**：“Order 投影延迟只能显示退款处理中”“超时未知不得显示已退款”的 BFF/UI 断言缺失；后端状态只证明“未完成”，不证明展示文案（`REVIEW-REQUIRED-ENTRY-01` 另属 DEFERRED）。

**结论**：AC-55 的正金额等额完成分支已有可复跑已审证据，但“退款完成口径”仍缺运费 hold 低额正例、超时未知直接断言、payment-level、补退身份与展示语义。按规则 2 保持 `有引用`；`SCOPED-PASS` 不等于全量 PASS。

## 4. AC-58（收货后争议）

### 4.1 旧状态 → 新状态

**`有引用` → `有引用`（证据补充与过时描述修正，不升级）**

### 4.2 已覆盖分支（可复跑、已审、有独立 oracle）

| 分支 | 断言/证据 | oracle |
|---|---|---|
| 争议成立后 receipt 不回滚 | `internal/services/fulfillment/delivery_integration_test.go:322` `TestAC36PostReceiptDisputeDoesNotRollback`：receipt 1 行、`shipments.status=RECEIVED` | 读 fulfillment DB |
| 争议终态 + receipt + 退款准入 | `internal/integration/ac58_chain_test.go:182` `TestAC58DisputeUpheldThenRefundKeepsReceipt`：double DB/双服务；`UPHELD` → `AdmitRefund(source=aftersale)`=`POST_SHIP_ALLOWED`；receipt 1 / `RECEIVED`；dispute `RESOLVED_UPHELD`；订单 `PAID` / permit `CONSUMED`；幂等重放；超额负例零 admission | 读两库：receipt/shipment/dispute/admission/permit/orders |
| 四服务主链：争议 → 售后 → 审批/退款 → 准入 → Payment → 订单投影 | `internal/integration/ac58_chain3_test.go:26` `TestAC58FourServiceDisputeToRefund`：Fulfillment `ConfirmReceipt→OpenReceiptDispute→Resolve(UPHELD)` → outbox → `HandleDisputeResolvedJSON` → `REFUND_ONLY` 售后单 → `Approve/Refund` → `RunRefundWorker` → Order `POST_SHIP_ALLOWED` → Payment `refunds` → after-sale `REFUNDED/1000`；Payment outbox → seam → `refund_applications=DONE` + 订单 `1000/REFUNDED/FULL`；after-sale `REFUND_ONLY/1000/DISPUTE:*/G1`；receipt 1/`RECEIVED` | 4 个 disposable DB + 真实 migrations；outbox payload 驱动 |
| 多组/缺组/未知组/reopen/零元/key 边界 | `internal/services/aftersales/dispute_consumer_test.go` 6 个 `TestAC58*`：两组各 500；多组缺组 fail-closed；reopen 用剩余；零元跳过；key 有界唯一；未知组 fail-closed | 读 after_sales/items |
| 超额拒绝 | `ac58_chain_test.go` 超额负例：`order_refund_admissions` 0 行、无 `CANCELLED` 日志 | 读 order DB |

### 4.3 未覆盖分支（不升级的理由）

- **Payment→Order / Order→Fulfillment adapter 仍为 stub**：`ac58_chain3_test.go:50` `payment.New(paymentDB, orderClientAdapter{}, ...)` 的 Payment→Order 客户端是空实现；`:52` `orderSvc.EnableSettlementClients(..., chainFulfillment{})` 的 `ListShipments` 返回空（`ac58_chain_test.go:53-61`）。主链断言不因此假绿，但“四服务全部真实接线”不成立。
- **Payment 退款金额/状态未断言**：harness 只断言 `refunds` 行 `COUNT(*) > 0`，未断言金额、状态、与 after-sale `1000` 的对齐。
- **NATS/DTM 真实投递/重放**：harness 直接读 outbox payload 再调 JSON seam，未走真实 NATS/DTM。
- **多组端到端、并发投递、跨实例**：多组只在 consumer 单测覆盖，未在四服务 harness 端到端；并发/跨实例未覆盖。
- 说明：**dispute 终态 `RESOLVED_UPHELD` 已由 `TestAC58DisputeUpheldThenRefundKeepsReceipt` 断言**，不计入缺口；`refund_applications=DONE` 已在 LEDGER-01 后由 chain3 断言（CHAIN-04 时点“POST 无 application 行、DONE 不适用”的表述已过时，本轮已在 §15.1 修正）。

**结论**：AC-58 的 receipt 保留 + 进入售后/退款主链已有可复跑已审证据，但 adapter 仍 stub、Payment 金额/状态未断言、NATS/DTM 与多组/并发/跨实例未覆盖。四服务 harness 只证明主链，故保持 `有引用`。

## 5. 复跑日志摘要（本审查者，HEAD `f789174`）

环境：MySQL/NATS/Redis 均在 `127.0.0.1`；包间**串行** `-p 1`；`TEST_MYSQL_DSN` 基库 `mall_status_sync`；Go 1.27.1；日志在 `.tmp/status-sync-01/`（未提交）。

| 命令 | 结果 |
|---|---|
| `go test -p 1 ./internal/services/order -run 'TestPaymentRefundedSettlesCommitmentApplicationAndBatch\|TestPaymentRefundedAmountMismatchFailsClosed\|TestAdmitRefundEmptySourceDefaultsToAfterSale\|TestAdmitRefundUnsupportedReleaseSourceRejects\|TestRefundReleaseSourceMapping' -count=1 -v` | **PASS 5/5（6.075s）**；`TestPaymentRefundedAmountMismatchFailsClosed` 3/3 子例 PASS |
| `go test -p 1 ./internal/integration -run 'TestAC58' -count=1 -v` | **PASS 2/2（10.327s）**：`TestAC58FourServiceDisputeToRefund` 6.62s、`TestAC58DisputeUpheldThenRefundKeepsReceipt` 3.59s；无 SKIP |
| `go test -p 1 ./internal/services/aftersales -run 'TestAC58' -count=1 -v` | **PASS 6/6（2.829s）** |

绑定说明：`f789174` 相对行为代码 `b412b8b` 的 `.go` diff 只有 `refund_admission.go`/`refund_release.go` 两处注释；复跑仍绑定当前 HEAD。

## 6. §15.1 改动摘要（只这两行）

- **AC-55**：状态保持 `有引用`；证据列追加 LEDGER-02（严格等额 3 子例、等额 DONE/重放幂等、空 source 入口归一）与 chain3 的 `refund_applications=DONE`（LEDGER-01 写入 application 行）与订单投影（CHAIN-04 接入）；把“未覆盖”改为当前真实的未升级理由（运费 hold 低额正例、超时未知、payment-level、补退新 `refund_id`、展示语义）；审查者列加 `reviewer-ac55-ac58-status`。
- **AC-58**：状态保持 `有引用`；证据列追加 LEDGER-02（严格等额/空 source）与当前 HEAD 的复跑；修正 CHAIN-04 时点“POST 无 `refund_applications` 行（`DONE` 不适用）”的过时描述（LEDGER-01 后 POST 正数路径已建行并由 harness 断言 `DONE`）；明确 dispute 终态由 chain_test 断言；把“未覆盖”收敛为 adapter stub、Payment 金额/状态、NATS/DTM、多组/并发/跨实例；审查者列加 `reviewer-ac55-ac58-status`。
- **未改**：AC/INV 正文、§15.2、§15.3、其他 AC 行、表头规则、代码/测试/迁移/proto、`release_status`。
- **观察（未改）**：§15.3 仍保留 AC-55/AC-58 的延期行（owner `Developer` / expiry 2026-12-31，`WP-R2` / `T5.5 baseline ADR-0005 dispute tests`）；本轮无 AC 升 `已验证`，故不满足关闭/改期条件，未改该清单。

## 7. 不声称项

- 不是 Release，不是 merge，不是全量 PASS；`release_status: NOT RELEASE`。
- 未把任何 AC 升为 `已验证`；不声称 AC-55/AC-58 AC-VERIFIED。
- 未把 `SCOPED-PASS` 当全量 `PASS`；未用作者自述当证据。
- 未改代码/测试/迁移/proto；未改 AC/INV 正文、§15.2/§15.3、其他 AC 行。
- 已知限制仍需人类接受：AC-55 运费 hold/封顶低额首笔（owner `lead` / expiry 2026-12-31）。
