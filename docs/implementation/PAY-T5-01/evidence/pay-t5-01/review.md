# PAY-T5-01 独立 R2 代码审查（test-only 证据矩阵）

| 项 | 值 |
|---|---|
| change_id | `PAY-T5-01` |
| 级别 / 阶段 / 风险层 | 实现变更（test-only）/ 代码 / R2（作者声明；审查者未升级） |
| 审查绑定 | 测试提交 `8327849`；文档提交 `21b79e6`；base `7cae2c5`。审查期间工作区 HEAD 前移到 `5880d1e`（`ERRCODE-01` 的 SPEC-0003/ADR-0012 docs，独立 change；`git diff 21b79e6..5880d1e -- internal/` 为空，不触碰本 change 测试或 evidence） |
| Spec/ADR | SPEC-0002 **v1.13** §4.2/§4.7/§15、INV-37/INV-43/INV-44；`specs/0002-payment-settlement-admission/history/scope-cut.md`；ADR-0007 Amd1 §4.5/§4.8；ADR-0011（背景） |
| 审查者 | `reviewer-pay-t5-01`（独立实例，未参与写作；只读 + disposable MySQL/NATS 复跑） |
| 裁决 | **FAIL** |
| 轮次 | **1/2** |
| AC 位移 | 无（本审查不改 §15；B0/B1 证据不构成 AC-VERIFIED） |

## 1. 结论

**FAIL（R2 1/2）**。范围合规（只有 2 个 `_test.go` + `docs/**`，无生产代码/proto/迁移）；B0/B1 在当前环境可复跑，无 FAIL/SKIP；AC-57 的错误码缺口被诚实标注为 known limitation，**不作为本次 blocker**。但 B1 的两条 AC-43 证据不成立或不完整：

- **B1**：AC-43 `CANCELLED` 退款测试实际走的是 `refundUnpayable`（reason `order not payable`、幂等键 `auto-not-payable:<payment_no>`、`non_effective_capture` 未置位），而不是 ADR-0007 Amd1 §4.5/§4.8 要求的支付级取消退款身份 `pay:<payment_no>:cancel` + `non_effective_capture=true`。测试用 `reason` 字符串断言把这条非契约路径固化成“通过”，没有断言 INV-37/INV-43 的单独记账事实；这既不能证明“不是发货退款”，也会使后续修正路径时测试反而 FAIL。
- **B2**：`TestAC43CaptureSurvivesSettlementCrash` 自己 seed 了 capture 与 settlement task，再断言自己写入的 `captured_cent` 未变；它没有经过 `Callback` 的“捕获提交 + 同事务持久化结算意图”，也没有模拟崩溃（首轮是返回错误后 `releaseSettlementTask`，不是 lease 过期/进程崩溃）。它只证明了“预置 task 的 transient 失败可重试并结算一次”，不能证明 AC-43 的 capture 提交/崩溃恢复子句；HELD/CONFIRMED 释放与 INV-44 收敛也未由本测试覆盖。

错误码问题（`SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN` 全仓不存在）**不是本次 blocker**：作者在 plan/evidence/ledger 明确标注为 known limitation（owner `PO`、expiry 2026-12-31），AC-57 测试也未声称错误码已验证；独立的 `ERRCODE-01` 契约草案已另行推进但尚未批准。该问题在本 change 中应保持“未验证”，不得回写成 AC-57 已验证。

## 2. 审查范围

- 代码：`git show 8327849` = `internal/services/payment/t5_ac43_test.go`（+161）、`internal/services/fulfillment/t5_ac57_test.go`（+91）；共 252 行，均为新增测试。
- 文档：`git show 21b79e6` = `docs/implementation/PAY-T5-01/{plan,tasks,audit}.md`、`evidence/pay-t5-01/**`、`docs/review-tracking.md`；另核对了 SPEC-0002 v1.13 §4.2/§4.7/§15、INV-37/43/44、ADR-0007 Amd1 §4.5/§4.8、ADR-0011。
- 未覆盖：FEATURE-GAP AC-39/41/44/45/47/49/56/59/64；BLOCKED AC-42/61/66；B2–B4 尚未提交。未覆盖项不作为 PASS 依据。
- 范围/越界核对：
  - `git diff --stat 7cae2c5..8327849` 只有上述 2 个 `_test.go`；
  - `git diff --stat 7cae2c5..HEAD -- internal/services/order internal/services/aftersales` 为空（B0 包代码与 `7cae2c5` 相同）；
  - 无 `api/**`、`migrations/**`、生产代码变更；
  - `git diff --name-status 7cae2c5..HEAD` 中的 `docs/adr/0012-business-error-codes.md`、`specs/0003-business-error-codes/spec.md` 来自 `5880d1e`（`ERRCODE-01`，独立 change），不属于本 change；未将其纳入裁决。

## 3. 独立复跑（命令与结果）

环境：MySQL 8 `mysql-unicorn`（root/root@127.0.0.1:3306，disposable 库）、NATS `nats://127.0.0.1:4222`；`GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly`。

| # | 命令 | 结果 |
|---|---|---|
| 1 | `git diff --stat 7cae2c5..8327849` | 2 files / 252 insertions；无生产代码/proto/迁移 |
| 2 | `go test -race ./internal/services/payment -run 'TestAC43' -count=1 -v`（DB `mall_payment_t5rev`） | **2 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.668s` |
| 3 | `go test -race ./internal/services/fulfillment -run 'TestAC57' -count=1 -v`（DB `mall_fulfillment_t5rev`） | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.798s` |
| 3b | `go test -race ./internal/services/payment -count=1`；`go test -race ./internal/services/fulfillment -count=1` | 两个 package 全量 `-race`：payment **8.587s**、fulfillment **17.169s**，均 exit 0，**0 FAIL / 0 SKIP**（确认 `-race` 确实作用于对应包，不只是单测名） |
| 4 | B0 order 子集（audit §7 Batch 0 的 `-run`：`TestAC50Review\|TestT17\|TestTccCancel\|TestTCCReview\|TestAC60\|TestAC63\|TestLegacy24h\|TestRefundReleaseAck\|TestT5RealMigration`，DB `mall_order_t5rev`） | **109 PASS / 0 FAIL / 0 SKIP**；`ok ... 66.751s`（`-v` 复跑 `103.676s`） |
| 5 | B0 aftersales 子集（`go test ./internal/services/aftersales -run 'TestZero' -count=1 -v`，DB `mall_aftersales_t5rev`） | **9 PASS / 0 FAIL / 0 SKIP**；`ok ... 6.519s` |
| 6 | 测试后查询 payment outbox：`SELECT JSON_EXTRACT(payload,'$.non_effective_capture'), JSON_EXTRACT(payload,'$.refund_id') FROM outbox_events WHERE aggregate_id='PAY-AC43-C'` | `non_effective_capture = NULL`（即 false/未写），`refund_id = "auto-not-payable:PAY-AC43-C"` |
| 7 | 全仓检索 AC 点名的错误码（`SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`/`PAYMENT_AMOUNT_MISMATCH`/`DUPLICATE_PAYMENT`/`INVENTORY_NOT_READY`） | Go/proto/SQL 实现中均不存在；仅测试注释、SPEC/ADR、审计/台账文档出现 |

## 4. R2 变更切片模型

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 | 本次审查 |
|---|---|---|---|---|---|
| `payment_intents` 捕获事实（`captured_cent/status`） | Payment | 捕获后不因子结算失败回滚；退款后 `refunded_cent` 增加 | 支付回调 / `Refund` | AC-43、AC-53、INV-37/43 | 测试直接 seed，未走 `Callback`（B2） |
| `payment_settlement_tasks` | Payment | `PENDING → PROCESSING → DONE/FAILED_PERMANENT`；失败重试 attempts+1；租约恢复 | `ensureSettlementTask`（回调同事务）/ worker | AC-43、ADR-0007 | B1 测试预置 task；未验证回调同事务持久化（B2） |
| 订单 `CANCELLED` 与支付级取消退款 | Order 写订单；Payment 执行退款 | 订单保持 `CANCELLED`；退款身份应为 `pay:<payment_no>:cancel`、`non_effective_capture=true` | 取消 CAS / 结算发现 CANCELLED | AC-43/AC-46、INV-37/43、ADR-0007 Amd1 §4.5/§4.8 | 测试用 fake 静态 CANCELLED，未验证订单终态；实际 outbox 身份/标志不符（B1） |
| `payment.refunded` 投影 | Payment 发事件；Order 消费 | `non_effective_capture=true` 时 Order 不累加订单级退款（INV-37） | `Refund` 成功 | AC-53/INV-37 | B1 测试未断言该标志；实际事件为 false/缺失（B1） |
| `shipments.status` / `shipment_receipts` | Fulfillment | `SHIPPED → RECEIVED` 只写一次 receipt；`CREATED/CANCELLED` 拒绝；争议未决拒绝 | `ConfirmReceipt` / 承运商签收 | AC-57 | 测试覆盖用户确认的 CREATED/CANCELLED/幂等/争议；未覆盖承运商签收 |
| `delivery_disputes` 未决争议 | Fulfillment | `OPEN` 时拒绝 receipt | `OpenReceiptDispute` | AC-57 | 测试断言拒绝且无 receipt；未断言 status 不变 |
| AC 状态（§15） | Review | 本 change 不写 VERIFIED；AC-43/57 仍“未验证” | — | SPEC-0002 §15 | 一致；不因 B1/B2 证据标任何 AC |

**模型矛盾清单**

1. 支付级取消退款身份：测试期望 `reason = order not payable` / `auto-not-payable`；ADR-0007 Amd1 §4.5/§4.8 要求 `pay:<payment_no>:cancel` + `non_effective_capture=true`；实际事件 `non_effective_capture` 缺失。测试与契约不一致（B1）。
2. 崩溃窗口：AC-43 要求“捕获已提交、结算未完成之间进程崩溃”；测试首轮是返回错误后 `releaseSettlementTask`，没有 `PROCESSING` 租约崩溃窗口，且 task 是 seed 的（B2）。
3. AC-43 的 HELD/CONFIRMED 释放与 INV-44 收敛未由本测试覆盖；现有 `t16_payment_cancel_integration_test.go` 覆盖 Order 侧 `TccCancelConfirm` 与 `order.refund_requested`，但 B1 evidence 未绑定该证据，不能据此声称 AC-43 全条已覆盖。
4. AC-57 错误码条款与实现不符，已被单独列为 known limitation，不构成模型矛盾（测试注释也明确“不作 code clauses verified”）。

## 5. Blockers

### B1（阻断）AC-43 `CANCELLED` 退款测试固化了非 ADR 的退款身份/标志

- 违反：AC-43 `specs/0002-payment-settlement-admission/spec.md:183-185`（订单 `CANCELLED` 时全额退款并保持取消终态）；INV-37 `:133`、INV-43 `:139`；ADR-0007 Amd1 `docs/adr/0007-payment-settlement-admission-amd1.md:300`（支付级退款 `refund_id=pay:<payment_no>:<reason>`）与 `:331`（取消分支 `pay:<payment_no>:cancel`、`non_effective_capture=true`）。
- 证据：
  - 测试 `internal/services/payment/t5_ac43_test.go:137-157` 只断言 `refunds` 行数、`reason = "order not payable"`、intent `REFUNDED/refunded=1000`；`:158-160` 断言 `MarkPaid` 被调用 1 次（失败），没有断言订单状态、没有断言 outbox 的 `non_effective_capture`/`refund_id`。
  - 测试走 `New(db, port, "", nil)`（TCC 关闭）→ `markPaidDirect` → `MarkPaid` 失败 → `refundUnpayable`：`internal/services/payment/tcc.go:89-101` 以 `Reason: "order not payable", IdempotencyKey: "auto-not-payable:"+PaymentNo` 调 `Refund`，未传 `NonEffectiveCapture`；`internal/services/payment/service.go:427` 将 `req.GetNonEffectiveCapture()`（false）写入 `payment.refunded`。
  - 实际事件（复跑 #6）：`non_effective_capture = NULL`、`refund_id = "auto-not-payable:PAY-AC43-C"`；与 ADR 的 `pay:PAY-AC43-C:cancel` / `true` 不符。
  - 合规 helper 已存在但未被本测试覆盖：`internal/services/payment/settlement.go:199-220` 的 `refundNonEffective` 使用 `key = "pay:"+paymentNo+":"+reason` 且 `NonEffectiveCapture: true`；若实现改用该 helper，`:146` 的 `reason` 断言会 FAIL，说明测试锁定的是非契约路径。
- 影响：该测试不能支撑“capture correction，不是发货退款”的 AC-43 结论；若用其标记 AC-43，会把一个支付级退款记账/幂等身份缺陷写成通过。`order/refund_consumer.go:54` 只在 `NonEffectiveCapture` 为 true 时跳过订单投影；false 时会进入订单退款投影（`:71` 对 `paidCent<=0` 返回 `EVENT_OUT_OF_ORDER` 重试），与 INV-37 冲突。
- 说明：本审查不给补丁。作者需决定是修正测试断言/走合规路径，还是将该实现缺陷登记为 FEATURE-GAP/known limitation；在此之前不得把 AC-43 的 CANCELLED 分支作为已验证证据。

### B2（阻断）AC-43 “crash” 测试是 seed + transient retry，未证明 capture→task 持久化与崩溃恢复

- 违反：AC-43 `specs/0002-payment-settlement-admission/spec.md:183-185`（捕获已提交 → 持久化结算意图；进程在“捕获已提交、结算未完成”之间崩溃 → 重启从持久意图继续，不依赖渠道重放）。
- 证据：
  - `internal/services/payment/t5_ac43_test.go:62-63` 先 `seedPaymentIntent` 写入 `captured_cent=1000`，再用 `ac43SeedTask` 直接 `ensureSettlementTask` 插入 task；生产回调路径 `internal/services/payment/service.go:313` 的“捕获与 task 同事务”没有被调用。
  - `:71-73` 首轮 `runSettlementOnce` 返回错误后，`releaseSettlementTask` 把 task 释放为 `PENDING`（`internal/services/payment/settlement.go:97-120`）；这不是进程崩溃（崩溃会留下 `PROCESSING` + lease，下一次 claim 需等 lease 过期）。测试没有模拟该窗口。
  - `:87-92` 断言 `captured_cent` 仍为 1000，但该值正是测试自己 `seed` 的；结算 worker 不写 `captured_cent`，该断言是空洞的（不能证明“capture 未丢”）。
  - 现有 `TestSettlementTaskCrashResume`（`settlement_task_integration_test.go:68-105`）用 lease 过期模拟 crash，但同样 seed task，且不跑 `runSettlementOnce`/不验证 capture→task；两者叠加仍缺“capture 提交时持久化 task”的证据。
- 影响：测试只证明“预置 task 在 transient 失败后可重试并最终 DONE，且 completed task 不可再 claim”；不能支撑文件名/plan 所称的 crash-resume，也不能支撑“capture 已提交、崩溃后不丢”。若用其作为 AC-43 证据，属于证据缺口。
- 说明：本审查不给补丁。至少应把 evidence 的该行降为“transient retry on a pre-seeded task”，或由作者决定补真实 capture/lease 边界（不在本 change 修生产代码）。

## 6. 未覆盖范围（不得作为 PASS 依据）

- **AC-43 第三子句**：`HELD` 释放 / `CONFIRMED` 补偿释放 + INV-44 收敛，未被 `t5_ac43_test.go` 覆盖；现有 `t16_payment_cancel_integration_test.go` 覆盖 Order 侧 `TccCancelConfirm`，但 B1 evidence 未绑定，且未验证 Payment 结算 worker 该分支。
- **AC-43 “订单保持 CANCELLED”**：测试用静态 fake order（`t5_ac43_test.go:122-124`），没有真实 orders 行/状态迁移断言。
- **AC-43 capture→task 原子持久化**：`service.go:313` 未被测试（B2）。
- **AC-57 承运商签收**：AC-57 `:300` 的“用户已确认或承运商已签收”只覆盖用户确认；承运商 `DELIVERED`/T+1 auto receipt 路径不在本测试。现有 fulfillment 测试可能覆盖部分 auto-confirm，但 B1 evidence 未绑定。
- **AC-57 错误码子句**：`SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN` 未实现；测试只断言 error 非 nil 与当前 message（`t5_ac57_test.go:66-69`），不构成 code 验证（known limitation）。
- **AC-57 `CANCELLED` 状态不变**：测试只断言无 receipt（`:38-40`），未断言 `shipments.status` 仍为 `CANCELLED`；`CREATED` 分支有状态断言（`:30-32`），CANCELLED 分支缺。
- **AC-57 幂等返回值**：重复收货只断言无 error 与 receipt 数=1（`:50-55`），未断言返回状态为 `RECEIVED`。
- **B2–B4**：AC-46/48/52/54、AC-40/53/55、AC-58/62 未提交，未审查。

## 7. 错误码问题（专项判断，非 blocker）

- 事实：全仓 Go/proto/SQL 实现无 `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`/`PAYMENT_AMOUNT_MISMATCH`/`DUPLICATE_PAYMENT`/`INVENTORY_NOT_READY`（复跑 #7）；实现为 generic `apperr` code + message。作者在 `evidence.md:54-55`、`plan.md:70`、台账 known limitation 中已声明 owner `PO`/expiry 2026-12-31，并明确“AC-57 只断言行为、不能据此标 AC-VERIFIED”。
- 裁决：**不阻断本 change**；这属于 AC 文本与实现的契约缺口，应由 PO/Architect 一次裁决（`ERRCODE-01`/SPEC-0003 draft 正在独立推进，未批准）。
- 但不得把 AC-57 标为已验证；若后续把“generic message”写成 code 已验证，才升级为 blocker。测试当前对 `"open receipt dispute"` message 的断言是行为/现状证据，不是 AC-57 的 `RECEIPT_DISPUTE_OPEN` 子句。

## 8. 切线圈定与 AC 状态

- `FEATURE-GAP`（39/41/44/45/47/49/56/59/64）与 `BLOCKED`（42/61/66）未被测试“偷偷验证”，也未写入 B1 结论；`evidence.md:45-50` 明确列为未纳入，符合 `scope-cut.md` §2。
- B0 只绑定 `EVIDENCE-READY` 7 条（50/51/60/63/65/67/68）；`evidence.md:33` 与台账明确 AC-51/65/67 仍“有引用”，未升级。
- §15 中 AC-43/57 仍为“未验证”；本审查不修改 §15。B1 的 FAIL 意味着 AC-43/57 不能因本 change 转“已验证”。

## 9. 与 evidence 的差异/注记（非阻断项）

| 项 | evidence 断言 | 独立结果 | 判断 |
|---|---|---|---|
| B1 耗时 | AC-43 `-race` 1.449s；AC-57 `-race` 1.529s | 1.668s / 1.798s；均 PASS、无 SKIP | 环境差异，不阻断 |
| B1 `-race` 命令 | `b1-*.txt` 只有 `ok` 行，未记录命令/包/`-run` | 本次用 `-race` 对两个 package 复跑（仅选测例执行）通过 | 建议补命令；不阻断 |
| B0 order 耗时 | 45.246s | 66.751s（另一次 `-v` 103.676s）；109 PASS/0 FAIL/0 SKIP | 环境/DB 差异；不阻断，但证据无法逐字复现 |
| B0 aftersales 耗时 | 5.791s | 5.772s / 6.519s；9 PASS/0/0 | 基本一致 |
| AC-67 时间归因 | `evidence.md:28` 写“order + aftersales PASS（5.791s）” | 5.791s 是 `b0-aftersales.txt` 的 aftersales-only 时间；order 是 45.246s | **证据表述错误**；AC-67 事实仍由两次 run 支撑，非阻断，合入前应改正 |
| B0 命令/DB/SKIP | `b0-*.txt` 仅一行 `ok`，无命令/DSN/SKIP 计数 | 按 audit §7 Batch 0 命令复跑通过；0 SKIP | 建议补命令/SKIP/DB；不阻断（本次已独立复跑补证） |
| AC-43 “capture 未丢” | `evidence.md:39` | 断言的是 seed 值；worker 不写该列 | 空洞断言，已计入 B2 |
| AC-43 “不标记已付” | `evidence.md:40` | fake `MarkPaid` 被强制失败，测试期望调用 1 次；未验证成功路径/订单终态 | 弱断言，已计入 B2 |
| AC-57 错误码 | `evidence.md:55` 明确未满足 | 全仓无该 code；测试仅 message | known limitation 成立，非 B1/B2 |

## 10. 硬化（观察项）

- 本 change 的 blocker 涉及资金/退款身份与 AC 证据，属于**可能复发**的约束（支付级退款必须固定 `refund_id=pay:<payment_no>:<reason>` 且 `non_effective_capture=true`；AC 测试不得只断言自己 seed 的值）。按 AGENTS 2.1/review-task §7，建议作者在 plan/tasks 登记一条可机械化的检查（例如对 `payment.refunded` outbox 的支付级退款身份/标志做断言，或在现有测试矩阵中复用该检查）；**未登记不阻断，只记 hardening backlog**。
- 不新增独立门禁；优先扩展现有 payment/outbox 测试断言。

## 11. 交付三件事

- **【测试范围】**：新增 2 个 `_test.go`（AC-43 2 个测试、AC-57 1 个测试）；B0 order 子集 109 PASS、aftersales 子集 9 PASS；`-race` 复跑两个 package；`git diff` 范围核对；payment outbox 身份查询；错误码全仓检索。
- **【未覆盖范围】**：AC-43 HELD/CONFIRMED + INV-44、订单终态、capture→task 原子持久化；AC-57 承运商签收、CANCELLED 状态不变、幂等返回值、错误码子句；B2–B4；FEATURE-GAP/BLOCKED 全量；生产/UAT/部署。
- **【取舍】**：为保持只读，不修改代码/测试/迁移/配置；B1/B2 用现有测试 + DB 查询证明，不替作者设计修复；错误码不纳入本 change 的 blocker，保持 known limitation/`ERRCODE-01` 独立推进。

## 12. 审查者声明

- 未修改任何代码、测试、proto、迁移或配置；只写本文件与 `docs/review-tracking.md` 中 **PAY-T5-01 这一条**的 `Reviewed-by`/`结论`/`待办`/`轮次`。
- 未给补丁；B1/B2 的修复方式（修测试断言、降级为未覆盖，或登记 FEATURE-GAP/known limitation）由作者按 Spec/ADR 决定。
- 本次为 R2 第 1/2 轮；按宪法 20，同一问题 2 次 FAIL 必须停止/分类/重置，不做第三版局部补丁或逐轮加严。

---

# Round 2 复审（2026-11-29，head `d9f546d`）

| 项 | 值 |
|---|---|
| 复审范围 | round 1 B1/B2 + `d9f546d` 新 diff + B0/B1 evidence（`3fb812f`、`fdbce3d`）；AC-57 测试本身未改，不重审 |
| 审查绑定 | 测试 `d9f546d`；证据 `fdbce3d`；工作区 HEAD `fdbce3d`（含 `ERRCODE-01` docs，独立 change） |
| 裁决 | **SCOPED-PASS（R2 2/2）** |
| 轮次 | 2/2 |
| Blockers | **0**（round 1 B1/B2 已关闭；新发现均为非阻断证据/文案项） |

## R2-1 结论

**SCOPED-PASS（2/2）**。round 1 的 B1/B2 均已按切线圈定处理，未发现新的行为/资金 blocker：

- **B1 已关闭**：`TestAC43CancelledOrderRefundsInsteadOfMarkingPaid` 已删除（`git show d9f546d` 确认），不再把 `auto-not-payable`/缺省 `non_effective_capture` 写成通过；缺口在测试文件 NOTE（`t5_ac43_test.go:166-170`）、`evidence.md` §3.1/§4、`plan.md:70`、台账中登记为 **FEATURE-GAP**（owner Developer，expiry 2026-12-31）。这符合 `SPEC0002-CUT-01` “FEATURE-GAP 不进 T5”。
- **B2 已关闭**：`TestAC43CallbackPersistsCaptureAndSettlementTask` 走生产入口 `Callback`；`captured_cent` 由 `updateIntentStatus`（`internal/services/payment/repo.go:165-170`）写入，task 由 `Callback` 事务内的 `ensureSettlementTask`（`service.go:313`）写入，测试不再 seed 这两个事实；`TestAC43SettlementResumesAfterLeaseExpiry` 用 1s 租约 + 1.2s 等待证明 lease 过期后可由新 owner claim。
- **但按 review-task §3/§10，本轮只复审失败项 + 新 diff，结论只能是 SCOPED-PASS，不是全量 R2 PASS**。未覆盖项见 R2-5。

## R2-2 B1/B2 核验

### B2 capture→task 与 lease

- `t5_ac43_test.go:64-123`：seed 只有 PENDING intent（`:69`），随后 `svc.Callback`（`:76-79`）；`Callback` 返回错误后断言 intent `SUCCEEDED/captured=1000`（`:88-94`）、task `PENDING/attempts=0`（`:97-103`），再 `runSettlementOnce` → `DONE`（`:107-115`）、`MarkPaid` 调用 2 次（1 失败 + 1 成功，`:116-118`）、完成任务不可再 claim（`:120-122`）。生产代码依据：`Callback` 的 `s.inTx` 内 `updateIntentStatus` + `ensureSettlementTask`（`service.go:295-317`）。
- “同事务”由代码路径 + callback 后两事实同时存在证明；测试**没有**在 capture 提交/task 写入之间注入失败，因此严格意义上证明的是正常事务路径，不是故障边界。该项作为非阻断注记（R2-4 N1），不影响本轮 SCOPED-PASS。
- `t5_ac43_test.go:127-164`：Callback 失败 → `claimSettlementTask("crashed-owner", 1s)` → `time.Sleep(1200ms)` → `claimSettlementTask("resumer")` 成功 → `finishSettlementTask(DONE)`。这证明 lease 过期后可重新 claim；但 `:154` 的 `DONE` 是测试直接 `finishSettlementTask`，**没有**在 resume 后调用 `runSettlementOnce`，所以“worker 真正续跑结算”仍由 `TestAC43Callback...` 的 `runSettlementOnce` 覆盖，而不是本条。作为非阻断注记（R2-4 N2）。

### B1 删除与 FEATURE-GAP

- `git show d9f546d -- internal/services/payment/t5_ac43_test.go` 确认 CANCELLED 测试整段删除；新文件只保留 capture/task + lease 两条测试，并在 `:166-170` 明确“CANCELLED branch is not verified here”。
- `evidence.md:45-55` 把该缺口列到“§3.1 CANCELLED 分支 → FEATURE-GAP”和“§4 FEATURE-GAP（round 1 新发现）”，owner Developer/expiry 2026-12-31；`plan.md:70` 同样登记；台账 PAY-T5-01 条 known limitation 也列出。符合切线圈定，不把缺口写成通过。
- 残留文案（非阻断）：
  - `tasks.md:8` T2 仍写“[x] AC-43：结算崩溃续跑 + CANCELLED 退款”，与本轮删除 CANCELLED 测试矛盾，应改为“capture/task + lease；CANCELLED 记 FEATURE-GAP”。
  - `plan.md:72` 仍写“FEATURE-GAP 9 条”，新增 AC-43 后应为 10 条（`:70` 已单独列出）。
  - `t5_ac43_test.go:170` 注释写“See PAY-T5-01 evidence §5”，实际缺口在 §3.1/§4。

## R2-3 新测试脆弱性

- `time.Sleep(1200ms)` 对应 1s lease：`time.Sleep` 至少等待 1.2s，MySQL `NOW(3)` 同机；测试实测 1.41s，未出现 flake。1.2s 余量偏小但可接受；不建议再缩短。
- `ac43CallbacksTable` 内联 schema 与 `migrations/payment/0001_init.sql:27-40` 一致（字段、唯一键、索引均对齐）；`paymentTestDB` 不 drop `payment_callbacks`，helper 用 `CREATE TABLE IF NOT EXISTS` + `DELETE`，disposable DB 下可接受。
- payment 包无 `t.Parallel`（`grep -rn 't.Parallel' internal/services/payment/*_test.go` 为空），不存在并行共享表冲突；测试串行运行。
- 结论：未引入阻断性脆弱性。

## R2-4 证据与 live 命令（非阻断，合入前修正）

| # | 问题 | 证据 | 独立复跑/影响 |
|---|---|---|---|
| N1 | B1/B0 命令头不是可执行 DSN | `b1-ac43-race.txt:1`、`b1-ac57-race.txt:1`、`b0-order.txt:1` 用 `TEST_MYSQL_DSN=mall_...`（仅库名） | 按该命令运行会 `t.Fatalf("TEST_MYSQL_DSN must name a database: invalid DSN: missing the slash...")`；用完整 DSN 复跑通过。建议命令头写全 `root:root@tcp(127.0.0.1:3306)/mall_...?parseTime=true&loc=UTC` |
| N2 | B0 命令未包含 evidence 引用的部分测试 | `b0-order.txt:1` 的 `-run` 不含 `TestAdmitRefund*`（`evidence.md:28` AC-67 引用 `refund_admission_integration_test.go`）与 `TestTccCancel`/`TestTCCReview`（AC-51/65 引用 `tcc_*`） | 独立补跑 `TestAdmitRefund|TestTccCancel|TestTCCReview`：**93 PASS / 0 FAIL / 0 SKIP**，74.054s；结论成立，但 evidence 命令应补这些测试或删掉相应引用 |
| N3 | `test-counts.txt:1` 的 PASS 计数与原始输出不符 | 文件写 `b0-order.txt RUN=50 PASS=39`；原始 `b0-order.txt` 实际有 **50 个 `--- PASS`**（39 顶层 + 11 subtests） | `evidence.md:23-29` 的 50/50 与原始输出一致；`test-counts.txt` 的计数脚本未计 subtest，应修正 |
| N4 | B0 证据命令/计数已补，但 `head.txt` 仍是 `7cae2c5` | `head.txt` | B0 代码包与 `7cae2c5` 相同（`git diff 7cae2c5..HEAD -- internal/services/order internal/services/aftersales` 为空），可接受；建议注明“B0 绑定 base，B1 绑定 d9f546d” |

## R2-5 未覆盖（SCOPED-PASS 必须列）

- **AC-43 CANCELLED 分支**：已删除测试并登记 FEATURE-GAP；不是本 change 的证据，不得据此标 AC-43 整体已验证。
- **AC-43 故障边界**：capture→task 同事务的正常路径已测；未在两者之间注入故障（N1）。
- **AC-43 lease 后的 worker 真正结算**：lease 测试只 claim + 手工 finish；`runSettlementOnce` 的结算由另一条测试覆盖（N2）。
- **AC-57 错误码子句**：`SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN` 未实现，测试只断言行为/当前 message；known limitation，不得标 AC-57 已验证。
- **AC-57 承运商签收**、`CANCELLED` 状态不变、幂等返回值：未由本轮测试覆盖。
- **B2–B4**：AC-46/48/52/54、AC-40/53/55、AC-58/62 未提交，未审查。
- **FEATURE-GAP/BLOCKED 全量**：AC-39/41/44/45/47/49/56/59/64、AC-42/61/66，按切线圈定不纳入。

## R2-6 复跑命令与结果

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_payment_t5rev2?parseTime=true&loc=UTC' go test -race ./internal/services/payment -run 'TestAC43' -count=1 -v` | **2 PASS / 0 FAIL / 0 SKIP**；`ok ... 2.769s` |
| 2 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_fulfillment_t5rev2?parseTime=true&loc=UTC' go test -race ./internal/services/fulfillment -run 'TestAC57' -count=1 -v` | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.603s` |
| 3 | 按 `b0-order.txt:1` 的 `-run` + 完整 DSN（`mall_order_t5rev2`） | **50 PASS / 0 FAIL / 0 SKIP**；`ok ... 38.202s` |
| 4 | 按 `b0-aftersales.txt:1` 的 `-run` + 完整 DSN（`mall_aftersales_t5rev2`） | **9 PASS / 0 FAIL / 0 SKIP**；`ok ... 5.158s` |
| 5 | `TEST_MYSQL_DSN=mall_payment_t5b1b go test ./internal/services/payment -run '^TestAC43CallbackPersistsCaptureAndSettlementTask$' -count=1` | **FAIL**：`TEST_MYSQL_DSN must name a database: invalid DSN...`（证明 N1 命令头不可执行，不是测试缺陷） |
| 6 | `go test ./internal/services/order -run 'TestAdmitRefund\|TestTccCancel\|TestTCCReview' -count=1 -v`（完整 DSN） | **93 PASS / 0 FAIL / 0 SKIP**；`ok ... 74.054s`（补 N2 未跑测试） |

## R2-7 裁决与台账

- **SCOPED-PASS（R2 2/2）**：round 1 B1/B2 关闭；本轮无行为/资金 blocker；但只复审 delta + 新证据，且 AC-43 CANCELLED/AC-57 code/承运商/B2–B4 未覆盖，故不写全量 PASS。
- 合入前建议（非阻断）：修 N1–N3、`tasks.md:8`/`plan.md:72` 文案、`t5_ac43_test.go:170` 注释；B0 命令补 `TestAdmitRefund*`/`TestTccCancel`/`TestTCCReview` 或调整引用。
- 未改代码/测试；仅写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/`轮次`。

---

# B2a 批次审查（2026-11-29，head `cce3a4d`；独立问题集）

| 项 | 值 |
|---|---|
| 批次 | **B2a**：AC-46 + AC-48（order 新测试） |
| 审查绑定 | 代码提交 `cce3a4d`；证据 `8bb821c`；工作区 HEAD `2ca0963`（只增 docs/ledger；`git diff cce3a4d..HEAD -- internal/` 为空） |
| 范围 | `internal/services/order/t5_ac46_test.go`（68 行）、`t5_ac48_test.go`（106 行）；无生产代码/proto/迁移 |
| 裁决 | **FAIL**（B2a round 1/2） |
| B1 状态 | B1 已 **SCOPED-PASS（2/2）**，本轮不重审；本批结论只针对 B2a |
| Blockers | B2a-B1、B2a-B2、B2a-B3 |

## B2a-1 结论

FAIL。3 条测试本身都能 PASS（`-race` 3/3），但其中两条 AC-46 测试只证明了“返回错误/成功”，没有断言 AC-46 要求的“无副作用/不得置回未支付”；AC-48 测试则用 nil inventory 绕过了“组内所有行 `CONFIRMED`”这一 AC-48 必检门。它们不是覆盖范围之外的路径，而是本批已声称覆盖的 AC 的关键断言缺口。

错误码按 `ERRCODE-CLOSE-01` 改由 message 承载，本审查**不**因缺少 `ORDER_ALREADY_PAID`/`FULFILLMENT_NOT_ALLOWED` 字面量阻断；但测试仍应断言实际 message 或至少可区分的拒绝原因，否则“被拒”无法证明是目标门禁（见 B2a-B1/B2）。

## B2a-2 Blockers

### B2a-B1（阻断）AC-46 PAID 取消：只断言“有错误”，未断言无 outbox/其他日志，未命中 PAID 门禁

- 位置：`internal/services/order/t5_ac46_test.go:24-42`。
- 现状：`CancelOrder` 只检查 `err == nil`（`:24-26`），随后检查 `status/refund_state/refunded_cent`（`:27-35`）与 `order_status_logs.to_status = CANCELLED` 计数（`:36-42`）。
- 缺口：
  1. **没有断言拒绝原因**。任何错误（例如 `FORBIDDEN`、`INTERNAL`、退款进行中）都能让 `:24` 通过；AC-46 要求的是“支付胜出”的取消拒绝（message 口径见 `scope-cut.md` §6）。`CancelOrder` 的目标分支在 `service.go:437-438`，但测试未校验。
  2. **没有断言 outbox**。`order.cancelled` 事件是库存释放的持久触发点；测试 DB 已建 `outbox_events`（`settlement_integration_test.go:160-169`），但测试未查 `aggregate_id='ORD-AC46'` 的任何事件。一个“写 outbox 后再返回错误”的回归会通过当前测试，并导致已支付订单被释放库存。
  3. **状态日志只覆盖 `to_status=CANCELLED`**，未断言没有任何新增日志；写 `PAID→PAID`/其他日志的回归不会被发现。
  4. 未断言 `order_fulfillment_groups`/退款行/`refund_applications` 未变化。
- 影响：测试名/evidence 声称“无 cancellation side effect”，但关键持久副作用（outbox）未被覆盖；这属于 AC-46“支付胜出后取消不得推进取消流程”的证据缺口。

### B2a-B2（阻断）AC-46 同/异 payment：只断言返回/身份，未断言订单状态和副作用

- 位置：`internal/services/order/t5_ac46_test.go:55-67`。
- 现状：
  - 同 payment：只断言 `err == nil`（`:55-57`），未断言 `orders.status` 仍为 `PAID`、`settlement_payment_no`、无新 `order_status_logs`/outbox/退款。
  - 异 payment：只断言 `CodeConflict` 与 `settlement_payment_no` 未变（`:58-67`），未断言状态/退款/日志/outbox 不变。
- 缺口：一个实现可以在同 payment 路径写重复 `PAID` 日志/事件（或把状态改成 `PENDING`）后仍返回 nil；在异 payment 路径可以把状态置回 `PENDING`/写事件后再返回 `Conflict`，当前测试都会通过。AC-46 明确“不得把订单置回未支付”，AC-41 的同 payment 幂等要求“不重复副作用”，这两点均未被断言。
- 影响：同/异 payment 的核心断言可被实现绕过；evidence `:55` 的“幂等/不覆盖”只证明了函数返回，不足以支撑 AC-46 的状态/副作用结论。

### B2a-B3（阻断）AC-48 组内行 `CONFIRMED` 门禁未覆盖，且被误标为 AC-47 FEATURE-GAP

- 位置：`internal/services/order/t5_ac48_test.go:17-93`；夹具 `internal/services/order/settlement_integration_test.go:277-279`。
- 现状：`settlementService(db)` 只设置 db/log/now，**没有 inventory client**；`AuthorizeShipment` 调用的 `checkOrderReady` 在 `s.inventory == nil` 且 `requireInventory=false` 时直接返回 nil（`service.go:836-841`）。因此 5 个分支都没有经过“组内所有行 `CONFIRMED`”校验。
- 依据：AC-48 `specs/0002-payment-settlement-admission/spec.md:215` 明确要求“组内所有行预留 `CONFIRMED`”；`docs/implementation/PAY-T5-01/audit.md:139` 的 AC-48 最小断言 ② 明确要求 fake `CheckOrderReady` 返回 `HELD`→Confirm、`MISSING`→拒绝。代码 `checkOrderReady` 已存在，仓库已有可复用 fake（`t5_ac60_ac63_integration_test.go:209-214` 的 `ac60Inventory`；`ac47Inventory` 也可参考），所以这是 **TEST-GAP**，不是 AC-47 的 FEATURE-GAP；AC-47 的 F 是 `MarkPaid` 库存失败分支，与 `AuthorizeShipment` 的 `checkOrderReady` 门禁不同。
- 影响：B2a 声称覆盖 AC-48 许可门禁，但漏掉 AC-48 文本第一句的必检条件之一；仅测“非 PAID/许可冲突/REVOKED/缺货/组 REFUNDING”。若 `checkOrderReady` 回归（例如 HELD 未 Confirm、MISSING 被放行），当前 5 分支全部仍 PASS。
- 说明：非阻断地，`permitState` 辅助（`t5_ac48_test.go:95-105`）把 `sql.ErrNoRows` 映射为 `NONE`，所以分支 1 的“permit=NONE”无法区分“无行”和“NONE 行”；当前 `ensurePermitTx` 在状态检查前会插入 NONE 行（`settlement.go:281-296`），该断言语义上仍正确，但不是“未写任何 permit 行”的证明。

## B2a-3 非阻断/未覆盖

- **AC-46 取消胜出/CAS 并发/已 CANCELLED 幂等**未覆盖；本批只测 PAID 取消与 MarkPaid 同/异 payment，属后续批次/未覆盖（不阻断本批，但不得据此标 AC-46 整体已验证）。
- **AC-48 `CANCELLED` 运单的 fulfillment `Ship` 拒绝**未覆盖；evidence §3a 已声明为 B2b/后续，属 fulfillment-side，本轮 order 测试不阻断；但它是 AC-48 正文的最后两条，不能据此标 AC-48 整体已验证。
- **AC-48 承运商签收**不在本批。
- `permitState` 的 `NONE`/无行合流见 B2a-B3 说明；非阻断。
- 证据：`b2a-race.txt` 命令头是完整 DSN，**3 PASS / 0 FAIL / 0 SKIP**，与 `evidence.md:58` 一致；`test-counts.txt` 尚无 b2a 行（非阻断，应补）；`evidence.md:11` 的“B0+B1 … 待 round 2”是旧结论，未同步 B2a（非阻断）；`plan.md` 的 B2 行仍写 `order/t5_ac4x_5x_test.go`（非阻断，实际拆成 `t5_ac46_test.go`/`t5_ac48_test.go`）。
- `orderTestDB` 每测试重建表（`settlement_integration_test.go:49-70`）；order 包无 `t.Parallel`；本批 3 测试串行、无共享表并发；`-race` 已实际作用于 order 包（复跑 3 PASS，3.910s）。

## B2a-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b2rev?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestAC46\|TestAC48' -count=1 -v` | **3 PASS / 0 FAIL / 0 SKIP**；`ok ... 3.910s` |
| 2 | 对照源码：`sed -n '24,42p;55,67p' internal/services/order/t5_ac46_test.go`；`sed -n '17,93p;95,105p' internal/services/order/t5_ac48_test.go` | 见 B2a-B1/B2/B3；测试未查 outbox/状态/`CheckOrderReady` |
| 3 | `git diff --stat cce3a4d..HEAD -- internal/` | 空；代码与 head `cce3a4d` 一致 |

## B2a-5 裁决与台账

- **FAIL（B2a 1/2）**：B2a-B1/B2/B3 为证据缺口/断言不足；当前实现行为未发现新增生产缺陷，但测试不能支撑 evidence 声称的 AC-46/48 覆盖，修测试后复审。
- 本批不改代码/测试；只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`；B1 的 2/2 SCOPED-PASS 保留。

---

# B2a Round 2 复审（2026-11-29，head `9df4224`）

| 项 | 值 |
|---|---|
| 复审范围 | B2a 的 3 个 blocker + 新 diff（`9df4224`）+ B2a evidence（`b583fbd`）；B1 不重审 |
| 审查绑定 | 测试 `9df4224`；证据 `b583fbd`；工作区 HEAD `f5db842`（docs/ledger；`git diff 9df4224..HEAD -- internal/` 为空） |
| 裁决 | **PASS（B2a 2/2）** |
| 轮次 | B1 **2/2 SCOPED-PASS**；B2a **2/2 PASS** |
| Blockers | **0** |

## B2a-R2-1 结论

**PASS（B2a 2/2）**。B2a-B1/B2/B3 均已按 round 1 的具体缺口修复，未发现新的 blocker：

- **B2a-B1 关闭**：AC-46 PAID 取消测试现在校验目标 message，并查 outbox/任意状态日志/组/退款准入均为 0（`t5_ac46_test.go:26-56`）。
- **B2a-B2 关闭**：同/异 payment 两条路径都经 `assertUnpaidSideEffectsAbsent` 校验订单仍 `PAID`、`paid_cent=1000`、`settlement_payment_no` 未被覆盖、状态日志=0、outbox=0（`t5_ac46_test.go:70-101`）。
- **B2a-B3 关闭**：新增 `ac48Inventory` fake 与 `TestAC48LineReadinessGate` 4 子测试，覆盖 `HELD`→Confirm、`CONFIRMED`→skip、`MISSING`→拒绝、Confirm 失败→拒绝；不再依赖 `s.inventory == nil` 的 no-op（`t5_ac48_test.go:110-208`）。
- B2a 复跑 **8 RUN / 8 PASS / 0 FAIL / 0 SKIP**（`-race`，5.085s），与 `b2a-race.txt` 一致。

## B2a-R2-2 修复核验

### B2a-B1（AC-46 PAID 取消）
- `t5_ac46_test.go:26-29` 断言 `err` 含 `cannot be cancelled in status`（命中 PAID 状态门禁，不是任意错误）。
- `:30-38` 断言 `status=PAID`、`refund_state=NONE`、`refunded_cent=0`。
- `:39-56` 五项均为 0：`order_status_logs`（CANCELLED 与任意）、`outbox_events`（`aggregate_id=ORD-AC46`）、`order_fulfillment_groups`、`order_refund_admissions`。
- 回归面：先写 `order.cancelled`/状态日志/组/退款准入再返回错误都会被这些断言抓住；“任意错误”也不再能通过 message 断言。当前代码确实在 `service.go:433-438` 提前返回；测试现在覆盖了该边界。

### B2a-B2（AC-46 同/异 payment）
- `assertUnpaidSideEffectsAbsent`（`:70-91`）在两条路径后都断言 `status=PAID`、`paid_cent=1000`、`settlement_payment_no=PAY-SAME`、状态日志=0、outbox=0。
- 同 payment `:93-96`；异 payment `:98-101`（仍断言 `apperr.CodeConflict`）。
- 回归面：把订单置回 `PENDING`/改 `paid_cent`/覆盖 `settlement_payment_no`/写重复日志或 outbox 都会被抓住；不再只断言函数返回。

### B2a-B3（AC-48 行级门禁）
- `ac48Inventory`（`:110-129`）实现 `CheckOrderReady` 返回指定 lines，`Confirm` 计数并可选失败；`settlementService` 后注入 `svc.inventory`。
- 4 子测试（`:134-208`）：
  - `HELD`：`AuthorizeShipment` 成功、`Confirm=1`、permit `CONSUMED`；
  - `CONFIRMED`：`Confirm=0`、`AuthorizeShipment` 成功；
  - `MISSING`：错误含 `inventory cannot be confirmed`、`Confirm=0`、permit `NONE`；
  - Confirm 失败：错误含 `inventory confirmation failed`、permit `NONE`。
- 与生产 `checkOrderReady`（`service.go:836-884`）的分支一一对应：`CONFIRMED` continue、`HELD` Confirm、默认拒绝；fake 的 `CheckOrderReady` 回复形状与 `CheckOrderReadyReply{Lines:...}` 一致。

## B2a-R2-3 非阻断/未覆盖

- `CONFIRMED` 子测试只断言 `Confirm=0` 与无错误，未断言 permit 被消费；该消费路径由 `TestAC48ShippingPermitGates` 分支 2（`t5_ac48_test.go:36-53`）覆盖，非阻断；若希望子测试自包含，可补 `permit=CONSUMED`。
- `ac48Inventory.CheckOrderReady` 忽略请求，固定返回 lines；当前契约只使用 reply 的 lines，测试目的为门禁分支，非阻断。
- `permitState` 仍把 `sql.ErrNoRows` 映射为 `NONE`；分支 1/MISSING 的 `NONE` 语义正确，但无法区分“无行/NONE 行”，非阻断。
- 未覆盖（不在 B2a 批次）：AC-46 取消胜出/CAS 并发/已 CANCELLED 幂等；AC-48 `CANCELLED` 运单的 fulfillment `Ship` 拒绝（B2b/后续）、承运商签收。不得据此标 AC-46/48 整体已验证。
- 证据：`b2a-race.txt` 8/8/0/0 与复跑一致；`test-counts.txt` 已补 b2a 行；`plan.md` B2 行已改为实际文件。`evidence.md:11` 仍写“B0+B1...待 round 2”（旧结论，非阻断，合入前更新）。

## B2a-R2-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b2r2?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestAC46\|TestAC48' -count=1 -v` | **8 PASS / 0 FAIL / 0 SKIP**；`ok ... 5.085s`（含 4 子测试） |
| 2 | `git diff --stat cce3a4d..9df4224 -- internal/` | 只有 `t5_ac46_test.go`、`t5_ac48_test.go`；无生产代码/proto/迁移 |
| 3 | `git diff --stat 9df4224..HEAD -- internal/` | 空；代码与 head `9df4224` 一致 |

## B2a-R2-5 裁决与台账

- **PASS（B2a 2/2）**：round 1 的 B2a-B1/B2/B3 全部关闭；未发现新 blocker。B1 保持 2/2 SCOPED-PASS。
- 本批不改代码/测试；只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；AC-46/48 仍不得标 AC-VERIFIED（B2b/后续未覆盖）。

---

# B2b-1 批次审查（2026-11-29，head `398fba2`；AC-54）

| 项 | 值 |
|---|---|
| 批次 | **B2b-1**：AC-54（order 新测试） |
| 审查绑定 | 代码提交 `398fba2`；证据 `8158ec4`；工作区 HEAD `800ed5a`（docs/ledger；`git diff 398fba2..HEAD -- internal/` 为空） |
| 范围 | `internal/services/order/t5_ac54_test.go`（98 行）；无生产代码/proto/迁移 |
| 裁决 | **PASS（B2b-1 1/2）** |
| B1/B2a | B1 2/2 SCOPED-PASS；B2a 2/2 PASS（均不重审） |
| Blockers | 0 |

## B2b-1-1 结论

**PASS（B2b-1 1/2）**。3 个子测试各自独立（每个子测试重新 `orderTestDB`、独立订单号），均命中对应拦截点；4 RUN / 4 PASS / 0 FAIL / 0 SKIP（`-race`，2.854s）与 `b2b-ac54-race.txt` 一致。

- **整单 FULL**：G1/G2 均被拒，错误命中 `fully refunded`，两组 permit 均 `NONE`（`t5_ac54_test.go:28-44`）。
- **单组 REFUNDING**：G1 错误命中 `group refund is in progress`，G2 可授权且 permit `CONSUMED`（`:46-65`）；隔离语义成立。
- **已消费许可**：`BlockShipmentForRefund` 后 permit 保持 `CONSUMED`、组 `REFUNDING`、订单仍 `PAID`（`:67-97`）；未回滚/未取消。
- 夹具：`seedSettlementGroup`（`:12-20`）的列与 `orderTestDB` 的 `order_fulfillment_groups`（`settlement_integration_test.go:92-102`）以及迁移 `0013_group_refund_state.sql`/`0014_quantity_split.sql` 的 `refund_state`/`freight_share_cent` 对齐；`(order_no, group_no)`、`(order_no, seq)` 唯一键与 G1 seq=1/G2 seq=2 不冲突。

## B2b-1-2 逐项核验

1. **拦截点独立**：
   - FULL 分支的错误只在 `AuthorizeShipment` 的 `record.RefundState == refundStateFull`（`settlement.go:371-373`）产生；测试用 `fully refunded` 锁定该点。
   - 单组分支的错误只在 group `refund_state` 检查（`settlement.go:374-382`）产生；测试用 `group refund is in progress` 锁定该点。
   - 已消费分支不走 `AuthorizeShipment`，直接验证 `BlockShipmentForRefund` 的“permit CONSUMED 时保持 refund-only”语义（`settlement.go:413-470`）。
2. **refund-only**：`:82-96` 同时断言 permit `CONSUMED`、组 `REFUNDING`、订单 `PAID`；这正是 AC-54 “已发货组只退款、不回滚履约/不取消订单”的可判定子集。
3. **fixture**：多组 seq 1/2 与唯一键一致；`freight_cent/freight_share_cent` 值满足迁移 CHECK（非负）；`orderTestDB` 每子测试重建表，子测试间无状态依赖；order 包无 `t.Parallel`，无并发共享表风险。
4. **证据**：`b2b-ac54-race.txt` 的 `-run 'TestAC54'`、4 RUN/4 PASS/0 FAIL/0 SKIP 与复跑一致；`test-counts.txt` 已含 b2a/b2b 行；`evidence.md` §3b 与 `plan.md` 的 B2 文件行已更新。

## B2b-1-3 非阻断/未覆盖

- 单组子测试只断言 G1 被拒，未断言 G1 permit 为 `NONE`；当前 `AuthorizeShipment` 在 group 检查前执行 `ensurePermitTx`（生成 NONE 行），所以实际状态正确，但“消费后报错”的回归不会被该子测试发现。建议补 `permitState(G1)==NONE`（非阻断；完整 permit 断言由整单 FULL 子测试覆盖）。
- 已消费子测试未断言无 `order.cancelled` outbox/状态日志、未断言 order `refund_state=REFUNDING`；当前 `BlockShipmentForRefund` 只更新组/订单状态，`PAID` 断言已覆盖“不取消”，属非阻断加强项。
- 测试 DDL 未复制迁移的 `chk_order_fulfillment_group_seq`/`chk_order_fulfillment_group_freight` CHECK；本夹具值合法，非阻断。
- 明确未覆盖（作者声明，不阻断本批）：多组并发退款与 `CancelIfCreated` 端到端（B2b-2/AC-52）；AC-52 缺货退款/已离仓只退款/`freight_share`；AC-54 整体 AC-VERIFIED。
- `tasks.md:12` 的 T3b 仍是 `[ ]`（含 AC-54 已完成部分），建议拆成 AC-54 已完 / AC-52 未完；`evidence.md` 头部结论未提 B2b-1；均非阻断。

## B2b-1-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b2b?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestAC54' -count=1 -v` | **4 PASS / 0 FAIL / 0 SKIP**；`ok ... 2.854s` |
| 2 | `git diff --stat 9df4224..398fba2 -- internal/` | 仅 `t5_ac48_test.go`（B2a 非阻断补断言）与 `t5_ac54_test.go`；无生产代码/proto/迁移 |
| 3 | `git diff --stat 398fba2..HEAD -- internal/` | 空；代码与 head `398fba2` 一致 |

## B2b-1-5 裁决与台账

- **PASS（B2b-1 1/2）**：3 子测试与 evidence 一致，未发现 blocker；AC-54 仅本批声明范围，不代表整体 AC-VERIFIED。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B2b-2 批次审查（2026-11-29，head `190a8f2`；AC-52）

| 项 | 值 |
|---|---|
| 批次 | **B2b-2**：AC-52（order 新测试） |
| 审查绑定 | 代码提交 `190a8f2`；证据 `65642d6`；工作区 HEAD `f257612`（docs/ledger；`git diff 190a8f2..HEAD -- internal/` 为空） |
| 范围 | `internal/services/order/t5_ac52_test.go`（116 行）；无生产代码/proto/迁移 |
| 裁决 | **FAIL（B2b-2 1/2）** |
| B1/B2a/B2b-1 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS（均不重审） |
| Blockers | B2b-2-B1 |

## B2b-2-1 结论

FAIL。3 个子测试中 ①② 成立，③ 的 freight cap 命中了正确拦截点，但“拒绝时零写”只断言了 `order_refund_admissions=0`，没有覆盖 commitment/outbox 等持久副作用；无法排除“先写 commitment/outbox 再返回 freight 错误”的回归。

## B2b-2-2 Blocker

### B2b-2-B1（阻断）AC-52 freight cap 拒绝的“零写”断言不完整

- 位置：`internal/services/order/t5_ac52_test.go:96-98`。
- 现状：over-share 请求（`FreightRefundableCent:401`，组 share 400）断言错误含 `freight refund exceeds`，随后只查：
  ```sql
  SELECT COUNT(*) FROM order_refund_admissions WHERE order_no='ORD-AC52-F'
  ```
  为 0。
- 缺口：未查 `order_refund_commitments`（`refund_id='R-AC52-F-OVER'` 或 order 级）、`outbox_events`（该请求/该 refund_id 的事件）、`refund_applications`、permit/order 状态。测试数据库这些表均存在（`orderTestDB` 的 `order_refund_commitments`/`outbox_events`），成本很低。
- 依据：用户检查项 ③“拒绝时是否真的零写”；AC-52 要求缺货退款走准入且运费不超上限，拒绝发生在 `validateRefundComposition` 的 freight cap（`refund_composition.go:132-145`，错误在 `:142`）。若一个回归在 cap 拒绝前写 commitment/outbox（或 permit 变更）但仍返回该错误，当前测试仍 PASS，且会留下持久副作用/虚假承诺。
- 当前代码在 `validateRefundComposition` 返回错误时尚未进入 Tx1 写入（`refund_admission.go:505-508`），所以**当前行为正确**；这是测试未断言“零写”的证据缺口，不是已发生的生产缺陷。
- 复现：
  ```bash
  TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b2b2?parseTime=true&loc=UTC' \
  go test -race ./internal/services/order -run 'TestAC52' -count=1 -v
  # 4 PASS；测试未查询 commitments/outbox
  ```

## B2b-2-3 ①② 与 fixture 核验

- ① `t5_ac52_test.go:22-43`：组 `PENDING`、permit `CONSUMED`、fake `CancelIfCreated` 返回 `CANCELLED`；`AdmitRefund` 在 `permitConsumed` 且 `exitClassUnshipped` 时置 `needsProbe=true`（`refund_admission.go:525-544`），由 `finishRemoteAdmission` 调 `CancelIfCreated`，结果 PRE；`cancelCalls=1` 来自该分支，未发现其他调用点。
- ② `:45-73`：组 `SHIPPED` → `exitShipped`，`result=POST` 且不进入 probe（`refund_admission.go:537-540`）；`cancelCalls=0`、permit 保持 `CONSUMED`，与“投影直判 POST”一致。
- ③ `:75-115`：over 请求命中 `refund_composition.go:142` 的 freight cap；exact 请求 `freight_cent=400` 写入 `order_refund_commitments`。数值路径正确。
- 夹具：`seedReleaseOrder`（`refund_release_integration_test.go:42-64`）与 `seedReleaseGroup`（`:66-75`）使用实际列；`(order_no,group_no)`/`(order_no,seq)` 唯一键无冲突；每子测试 `orderTestDB` 重建表，无状态依赖；order 包无 `t.Parallel`，`-race` 实际作用于包。
- 证据：`b2b2-ac52-race.txt` / `test-counts.txt` **4 RUN/4 PASS/0 FAIL/0 SKIP**，复跑 4 PASS（4.702s），一致。

## B2b-2-4 非阻断/未覆盖

- ① 的 fake 只计数，不记录 `CancelIfCreated` 的 request（order/group/refund_id）；当前单请求场景够用，非阻断。
- ② 未断言 admission/commitment 的 POST 结果与无 cancel 的关联细节；结果/许可已覆盖。
- 测试 DDL 未复制迁移的 group CHECK 约束；夹具值合法，非阻断。
- 明确未覆盖（作者声明）：多组订单的运费分摊组合（本测试单组）；`system_shortage` 源到 AfterSales/履约端到端；B3/B4、F/B 全量。AC-52 不得据此标整体 AC-VERIFIED。
- 文档：`tasks.md` T3b-2 已标 `[x]`；`evidence.md` §3c 已写；无阻断性文档问题。

## B2b-2-5 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b2b2?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestAC52' -count=1 -v` | **4 PASS / 0 FAIL / 0 SKIP**；`ok ... 4.702s` |
| 2 | `git diff --stat 398fba2..190a8f2 -- internal/` | 仅 `t5_ac52_test.go`；无生产代码/proto/迁移 |
| 3 | `git diff --stat 190a8f2..HEAD -- internal/` | 空；代码与 head `190a8f2` 一致 |

## B2b-2-6 裁决与台账

- **FAIL（B2b-2 1/2）**：B2b-2-B1 为 freight cap 拒绝的“零写”证据缺口；①② 与 exact freight=400 成立。修测试后复审（无需改生产代码）。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B2b-2 Round 2 复审（2026-11-29，head `2360ef6`）

| 项 | 值 |
|---|---|
| 复审范围 | B2b-2-B1 + 新 diff（`2360ef6`）+ 更新后的 `b2b2-ac52-race.txt` |
| 审查绑定 | 测试 `2360ef6`；证据 `14b3200`（工作区 `b2b2-ac52-race.txt` 的耗时更新未提交，不影响结论）；`git diff 2360ef6..HEAD -- internal/` 为空 |
| 裁决 | **PASS（B2b-2 2/2）** |
| 轮次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 **2/2 PASS** |
| Blockers | **0** |

## B2b-2-R2-1 结论

**PASS（B2b-2 2/2）**。B2b-2-B1 已关闭：over-share 拒绝现在断言四张表零写 + permit/order 状态不变；后续 OK 请求不会被污染（零写断言在 OK 之前，且使用不同 `refund_id`）。复跑 **4 PASS / 0 FAIL / 0 SKIP**（4.702s），与 `b2b2-ac52-race.txt` 一致。

## B2b-2-R2-2 逐项核验

1. **四张表零写**：`t5_ac52_test.go:96-119` 对 `refund_id='R-AC52-F-OVER'` 查：
   - `order_refund_admissions` = 0；
   - `order_refund_commitments` = 0；
   - `refund_applications` = 0；
   - `outbox_events WHERE aggregate_id='ORD-AC52-F'` = 0。
   这覆盖了“在 cap 拒绝前写 commitment/outbox/application”的回归；`outbox` 用 order 聚合键，恰好覆盖 `appendRefundAdmitted` 的落点，且在后续 OK 请求之前查询，不被污染。
2. **permit/order 状态**：`:120-130` 查 `order_shipping_permits.state='CONSUMED'` 且 `orders.refund_state='NONE'`；与 `validateRefundComposition` 在 Tx1 之前返回（`refund_admission.go:505-508`）一致，拒绝不改变状态/许可。
3. **脆弱性**：OVER 与 OK 使用不同 `refund_id`（`R-AC52-F-OVER` / `R-AC52-F-OK`），且 OVER 的零写断言全部在 OK 之前；`orderTestDB` 每子测试重建表；无 `t.Parallel`；未发现新脆弱性。
4. **证据**：`b2b2-ac52-race.txt` 4/4/0/0 与复跑一致；`test-counts.txt` b2b2 4/4；`evidence.md` §3c 已更新为“四表零写 + 状态不变”。
5. **①②**：round 1 已核验成立（未离仓 `needsProbe` → CancelIfCreated 1 次/PRE；已离仓 `exitShipped` → POST/0 次/permit CONSUMED），本轮测试代码未改这两段，复跑仍 PASS。

## B2b-2-R2-3 未覆盖

- 多组订单的运费分摊组合（本测试单组）。
- `system_shortage` 源到 AfterSales/履约的端到端链路。
- B3/B4、F/B 全量；AC-52 不得据此标整体 AC-VERIFIED。

## B2b-2-R2-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b2b2b?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestAC52' -count=1 -v` | **4 PASS / 0 FAIL / 0 SKIP**；`ok ... 4.702s` |
| 2 | `git diff --stat 190a8f2..2360ef6 -- internal/` | 仅 `t5_ac52_test.go` 的零写断言；无生产代码/proto/迁移 |
| 3 | `git diff --stat 2360ef6..HEAD -- internal/` | 空；代码与 head `2360ef6` 一致 |

## B2b-2-R2-5 裁决与台账

- **PASS（B2b-2 2/2）**：B2b-2-B1 关闭；无新 blocker。B1 2/2 SCOPED-PASS、B2a 2/2 PASS、B2b-1 1/2 PASS 保留。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B3 批次审查（2026-11-29，head `c481f46`；AC-40/53/55 证据绑定）

| 项 | 值 |
|---|---|
| 批次 | **B3**：AC-40/53/55，EVIDENCE-READY 绑定，无新测试 |
| 审查绑定 | 证据 `c481f46`/`7ae554b`；工作区 HEAD `7ae554b`；`git diff c481f46..HEAD -- internal/` 为空 |
| 范围 | `evidence.md` §3d、`b3-order-race.txt`、`b3-payment-race.txt`；本轮无代码/测试变更 |
| 裁决 | **FAIL（B3 1/2）** |
| Blockers | B3-B1（AC-53 ② Order 侧多 intent 判定）、B3-B2（AC-40 ② 24h 分支未绑定） |

## B3-1 结论

FAIL。B3 的多数绑定成立：AC-40 ①/③、AC-53 ①/③、AC-55 5 个分支均可由 cited tests 支撑；AC-55 零元例外由 AC-67/68 覆盖。但有两处**审计原分支**仍未被 B3 证据覆盖，因此“TEST-GAP → EVIDENCE-READY”的整体再分类不能接受：

1. **AC-53 ②**：多 intent 时 Order 侧“整单判定用订单级 captured/refunded 之和”，目前只有 Payment 聚合测试，Order 侧仍缺。
2. **AC-40 ②**：24h 有捕获不得 `EXPIRED_ZERO`（保持 `COMPENSATING`/`EXPIRED_FINANCE`）测试存在（`TestLegacyExpiryBranches`），但既不在 B3 命令也不在 §3d 表；绑定缺失。

## B3-2 Blockers

### B3-B1（阻断）AC-53 ② 多 intent 的 Order 级整单判定仍缺

- 依据：AC-53 [spec.md:271-273](specs/0002-payment-settlement-admission/spec.md#L271-L273)，尤其 `:273` “同一订单存在多个 intent，不得用单 intent 金额做整单判定”；[audit.md:141](docs/implementation/PAY-T5-01/audit.md#L141) 的 AC-53 最小断言 ②。
- 现状：§3d `evidence.md:97` 只绑定 `payment/settlement_integration_test.go:155` 的 `TestGetPaymentByOrderAggregatesCapturedIntents`；该测试证明 Payment `GetPaymentByOrder` 聚合 captured/refunded（Payment 事实），不是 Order 的整单退款判定。
- Order 侧现有测试：`TestPaymentRefundedIgnoresNonEffectiveCapture`（`refund_consumer_integration_test.go:169`）与 `TestPaymentRefundedUnknownRefundIDProjectsOrderOnly`（`:210`）均使用单个事件/单组，未构造两个 intent 的订单级 `captured/refunded` 判定；`refund_consumer.go:90-101` 直接使用 `event.OrderRefundedCent`/`event.CapturedCent`，需要一个 Order 侧测试证明整单判定取聚合值而非单 intent。
- 结论：这是 **TEST-GAP**，不是 EVIDENCE-READY；需要新增 Order 侧测试（两个 intent 的聚合 captured/refunded 驱动 `applyPaymentRefunded`/整单判定），不能以 Payment 聚合测试替代。
- 复现：
  ```bash
  grep -n "GetPaymentByOrderAggregatesCapturedIntents" docs/implementation/PAY-T5-01/evidence/pay-t5-01/b3-payment-race.txt
  grep -rn "intents\|CapturedCent" internal/services/order/refund_consumer_integration_test.go
  # 仅 Payment 聚合；Order 测试无 multi-intent 场景
  ```

### B3-B2（阻断）AC-40 ② 24h 有捕获分支未绑定/未运行

- 依据：AC-40 [spec.md:165](specs/0002-payment-settlement-admission/spec.md#L165)（有捕获不得按零元；24h 走捕获分支，不得 `EXPIRED_ZERO`）；[audit.md:136](docs/implementation/PAY-T5-01/audit.md#L136) 的 AC-40 最小断言 ②。
- 现状：`TestLegacyExpiryBranches`（`legacy_resolution_worker_test.go:115`）已有：
  - `capture unshipped -> COMPENSATING`（有捕获、未离仓，保持非零元）；
  - `capture shipped -> EXPIRED_FINANCE`（有捕获、已离仓）。
  本审查单独复跑该测试 **5/5 PASS，5.847s**；但 `b3-order-race.txt:1` 的 `-run` 不含 `TestLegacyExpiryBranches`，§3d 表（`evidence.md:92-94`）也没有该分支行。
- 结论：测试存在，但 B3 的“证据绑定”没有绑定/运行它，AC-40 ② 仍不可由本批证据复现；需把 `TestLegacyExpiryBranches` 加入 `b3-order-race.txt` 命令与 §3d 表（无需新测试）。
- 复现：
  ```bash
  grep -n "TestLegacyExpiryBranches" docs/implementation/PAY-T5-01/evidence/pay-t5-01/b3-order-race.txt || echo "not bound"
  TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b3r?parseTime=true&loc=UTC' \
  go test -race ./internal/services/order -run 'TestLegacyExpiryBranches' -count=1 -v
  # 5 PASS
  ```

## B3-3 已成立分支/未覆盖

- **AC-40**：① `TestAdmitRefundSystemZeroShortCircuit`（无 Payment、DONE/PRE/0）成立；③ `TestLegacyResolutionZeroIdentityAndCapturedZeroConflict`（零元身份/捕获冲突）成立；`TestLegacyZeroGateCapturedIntentIsNotZero` 覆盖有捕获不得零元 + 排队。正金额捕获退款分支受 AC-39 FEATURE-GAP 阻塞，按切线圈定不在 T5；保留未覆盖。
- **AC-53**：① `TestPaymentRefundedIgnoresNonEffectiveCapture` 成立（commitment RESERVED、application/batch 不变、order refunded=0）；③ `TestPaymentRefundedUnknownRefundIDProjectsOrderOnly` 成立（订单投影、无 commitment/application）；② 见 B3-B1。
- **AC-55**：`SettlesLostEvents`（补投影、REFUNDED、无重复退款）、`KeepsRefundingForPartialBatch`（REFUNDING/PARTIAL）、`LeavesOutstandingWithoutFact`（无成功事实、0/REFUNDING）、`DoesNotDoubleCountWithEvent`、`ConcurrentIsIdempotent` 均成立；零元例外由 AC-67/68 的 `TestZeroAfterSale*` 覆盖（B0 证据），本批不重复，合理。
- **未覆盖**：AC-40 正金额捕获退款（AC-39 F）；AC-53 ②（B3-B1）；AC-40 ②（B3-B2）；AC-40/53/55 均不得标整体 AC-VERIFIED。

## B3-4 证据/复跑

| # | 命令 | 结果 |
|---|---|---|
| 1 | `b3-order-race.txt:1` 的 `-run` + 完整 DSN（DB `mall_order_t5b3r`） | **14 RUN / 14 PASS / 0 FAIL / 0 SKIP**；`ok ... 16.361s` |
| 2 | `b3-payment-race.txt:1` 的 `-run` + 完整 DSN（DB `mall_payment_t5b3r`） | **4 RUN / 4 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.428s` |
| 3 | `go test -race ./internal/services/order -run 'TestLegacyExpiryBranches' -count=1 -v`（完整 DSN） | **5 PASS**；但不在 B3 命令/表中 |

## B3-5 裁决与台账

- **FAIL（B3 1/2）**：B3-B1 需新增 Order 侧 multi-intent 测试；B3-B2 需把已有 `TestLegacyExpiryBranches` 绑定到 B3 命令/表（无新测试）。其余绑定成立；AC-55 零元例外由 AC-67/68 覆盖。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B3 Round 2 复审（2026-11-29，head `68c95c2`）

| 项 | 值 |
|---|---|
| 复审范围 | B3-B1/B3-B2 + 新 diff（`68c95c2`）+ 更新后的 B3 evidence（`1152bae`） |
| 审查绑定 | 测试 `68c95c2`；证据 `1152bae`；工作区 HEAD `4094463`（docs/ledger；`git diff 68c95c2..HEAD -- internal/` 为空） |
| 裁决 | **PASS（B3 2/2）** |
| 轮次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 **2/2 PASS** |
| Blockers | **0** |

## B3-R2-1 结论

**PASS（B3 2/2）**。B3-B1/B3-B2 均已关闭，未发现新的 blocker：

- **B3-B1 关闭**：新增 [t5_ac53_test.go](internal/services/order/t5_ac53_test.go#L13-L53) `TestAC53MultiIntentOrderLevelProjection`：两次退款事件 6000/4000，`OrderRefundedCent` 6000→10000，订单投影从 `PARTIALLY_REFUNDED` 到 `REFUNDED/FULL`；第二笔的 `RefundedCent=4000` 单独使用不会到 FULL，证明使用订单级聚合而不是单 intent；回放旧聚合 6000 不降级。
- **B3-B2 关闭**：`TestLegacyExpiryBranches` 已加入 `b3-order-race.txt:1` 的 `-run` 与 §3d 行 95；`capture_unshipped -> COMPENSATING`、`capture_shipped -> EXPIRED_FINANCE`（无捕获才 `EXPIRED_ZERO`）。
- 复跑 **B3-order 21/21/0/0**（24.180s）、**B3-payment 4/4/0/0**（1.658s），与 evidence 一致。

## B3-R2-2 逐项核验

1. **AC-53 ② 订单级聚合**：`applyPaymentRefunded` 使用 `event.OrderRefundedCent`/`event.CapturedCent`（`refund_consumer.go:90-101`）；新测试的第二笔 `RefundedCent=4000`、`OrderRefundedCent=10000`，若实现误用单 intent 会停在 4000/PARTIAL，测试会 FAIL。第一笔 6000→PARTIAL，第二笔→FULL；回放旧 6000 后仍 10000/FULL，覆盖“回放不降级”。Payment 聚合测试保留为补充，不再是 Order 级判定的唯一依据。
2. **AC-40 ② 24h**：`TestLegacyExpiryBranches` 子测试明确 `capture_unshipped -> COMPENSATING`、`capture_shipped -> EXPIRED_FINANCE`；两者都不是 `EXPIRED_ZERO`；无捕获子测试才是 `EXPIRED_ZERO`。命令/表均已绑定；本审查复跑 B3-order 21/21 包含该测试。
3. **其余 B3 分支**：AC-40 ①（`TestAdmitRefundSystemZeroShortCircuit`）、AC-40 ①/③（`TestLegacyZeroGateCapturedIntentIsNotZero`、`TestLegacyResolutionZeroIdentityAndCapturedZeroConflict`）、AC-53 ①/③（`TestPaymentRefundedIgnoresNonEffectiveCapture`、`TestPaymentRefundedUnknownRefundIDProjectsOrderOnly`）、AC-55 5 分支均与 §3d 一致；AC-55 零元例外由 AC-67/68 的 `TestZeroAfterSale*` 覆盖（B0 证据）。
4. **证据**：`b3-order-race.txt` 21/21、`b3-payment-race.txt` 4/4 与复跑一致；`test-counts.txt` 已更新 21/21；`evidence.md` §3d 行 95/98 已绑定新测试。

## B3-R2-3 非阻断/未覆盖

- `evidence.md:88` 的“本批不新增测试”是 B3 初版文案；round 2 已新增 `TestAC53MultiIntentOrderLevelProjection`，建议同步为“初版无新测试；round 2 补 AC-53 Order 级测试”（非阻断）。
- 新测试用两个 `PaymentNo` 的事件与 `OrderRefundedCent` 聚合模拟两 intent，不在 Order 包内落 `payment_intents` 行；Payment 侧两 intent 由 `TestGetPaymentByOrderAggregatesCapturedIntents` 补充，组合覆盖 AC-53 ②，非阻断。
- `b3-order-race.txt`/`test-counts.txt` 的耗时/计数更新在工作区未提交（`4094463` 后）；内容与复跑一致，非阻断。
- **未覆盖**：AC-40 正金额捕获退款（AC-39 FEATURE-GAP，按切线圈定不在 T5）；AC-40/53/55 均不得据此标整体 AC-VERIFIED；B4、F/B 全量未做。

## B3-R2-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `b3-order-race.txt:1` 的 21-test `-run` + 完整 DSN（DB `mall_order_t5b3r2`） | **21 RUN / 21 PASS / 0 FAIL / 0 SKIP**；`ok ... 24.180s` |
| 2 | `b3-payment-race.txt:1` 的 4-test `-run` + 完整 DSN（DB `mall_payment_t5b3r2`） | **4 RUN / 4 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.658s` |
| 3 | `git diff --stat 68c95c2..HEAD -- internal/` | 空；代码与 head `68c95c2` 一致 |

## B3-R2-5 裁决与台账

- **PASS（B3 2/2）**：B3-B1/B3-B2 关闭；B3 在声明范围内证据成立，未发现新 blocker。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B4 批次审查（2026-11-29，head `d323801`；AC-58/AC-62 证据绑定）

| 项 | 值 |
|---|---|
| 批次 | **B4**：AC-58/62，EVIDENCE-READY 绑定，无新测试 |
| 审查绑定 | 证据 `d323801`；工作区 HEAD `bd10ce1`；`git diff d323801..HEAD -- internal/` 为空 |
| 范围 | `evidence.md` §3e、`b4-order-race.txt`、`b4-fulfillment-race.txt`；无代码/测试变更 |
| 裁决 | **FAIL（B4 1/2）** |
| 前序批次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS |
| Blockers | B4-B1（AC-58 争议→退款因果链）、B4-B2（AC-62 拒绝分支零状态断言不完整） |

## B4-1 结论

FAIL。AC-62 的 D-24 矩阵/幂等/并发/授权重用/终止态测试总体成立，known limitation 边界与 §15 一致；但 AC-58 的两侧绑定没有覆盖“争议成立 → 进入售后/退款、refund 可完成且 receipt 不回滚”的因果链；AC-62 若干拒绝分支只断言错误/无 release 行，未断言“零状态变更”的承诺/订单/许可状态。

## B4-2 Blockers

### B4-B1（阻断）AC-58 争议→售后/退款的因果链未覆盖

- 依据：AC-58 [spec.md:303-304](specs/0002-payment-settlement-admission/spec.md#L303-L304)：“争议成立 → 保留已收货事实并**进入售后/退款流程**，不得回滚 receipt”。
- 现状：
  - Fulfillment [delivery_integration_test.go:321-380](internal/services/fulfillment/delivery_integration_test.go#L321-L380) `TestAC36PostReceiptDisputeDoesNotRollback` 只证明争议 upheld 后 receipt 仍 1 行、shipment `RECEIVED`；没有创建/触发售后或退款。
  - Order [t5_ac52_test.go:45-73](internal/services/order/t5_ac52_test.go#L45-L73) `already_shipped` 只从组 `SHIPPED` + permit `CONSUMED` 调用 `AdmitRefund`，source 是 `system_shortage`，不是由争议/售后触发；它证明“已发货可 POST 退款”，不证明 AC-58 的“争议成立 → 进入退款流程”。
  - 两侧分别成立，但没有一条测试把争议结果与退款准入连接起来；AC-58 的关键 SHALL 仍缺。
- 最小可行断言（不是泛泛 E2E）：
  1. 复用 fulfillment 的 receipt/dispute fixture，使 receipt=1、shipment=`RECEIVED`、dispute=`RESOLVED_UPHELD`；
  2. 对同一 order/group 创建售后退款申请（`source=aftersale`，`refund_id=AS-...`，或等价的 AfterSales 路径），调用 `AdmitRefund`；
  3. 断言 `POST_SHIP_ALLOWED`、`order_refund_admissions`/commitment 写入、`order.refunded_cent`/状态按 POST 投影；
  4. 再断言 `shipment_receipts` 仍 1 行、`shipments.status=RECEIVED`、permit 保持 `CONSUMED`、无 `CancelIfCreated`/无回滚。
  这可以用两侧现有 DB/fake 组合成一条跨服务边界测试，不需要完整部署 E2E。
- 结论：AC-58 仍是 TEST-GAP，不能作为 EVIDENCE-READY 的两侧绑定通过；作者声明的“跨服务端到端未打通”在本 AC 上不可接受（AC-58 的正文就是跨事实因果）。

### B4-B2（阻断）AC-62 拒绝分支的“零状态变更”断言不完整

- 依据：AC-62 [spec.md:328-345](specs/0002-payment-settlement-admission/spec.md#L328-L345)：“任一字段缺失/越权/超阈值未复核/过期/撤销 → 拒绝，**不得改变任何额度或状态**”；`SETTLED`/金额不符同样拒绝且不得双重扣减。
- 现状（`refund_commitment_release_integration_test.go`）：
  - `TestReleaseCommitmentRejectsSettled:106-117` 只查 `refund_commitment_releases=0`，未断言 commitment 仍 `SETTLED`、订单/许可未变。
  - `TestReleaseCommitmentSecondReview:119-138` 只断言缺复核/同人复核报错，未断言拒绝路径 release 行=0、commitment 仍 `RESERVED`。
  - `TestReleaseCommitmentExpiredAndMismatch:140-171` 只查 release 行=0，未断言 commitment/订单/许可未变。
  - `TestReleaseCommitmentTrigger:173-196` 只断言错误，未查 release 行/commitment。
  - `TestReleaseCommitmentAuthorizationReuse:280-...` 只断言第二个授权报错，未查 release 行/commitment。
  - `TestReleaseCommitmentDryRun` 与 `TestAC62ReleaseRequiresAppTermination` 的零状态断言较完整；`SuccessAndIdempotent`/`Concurrent` 也成立。
- 影响：一个回归若在拒绝前/后改 commitment 状态、写 order 额度或允许行，当前这些子测试仍 PASS；AC-62 的“拒绝不得改变任何额度或状态”证据不足。
- 结论：AC-62 的 D-24 矩阵测试需要在这些拒绝分支补零状态断言（commitment 原状态/版本、`order_refund_commitments`、permit/group/order 不变、release 行=0）；这属于测试断言缺口，不需要改生产代码。

## B4-3 已成立/未覆盖

- **AC-62 已成立**：`TestReleaseCommitmentSuccessAndIdempotent`（RESERVED→RELEASED、版本、release 行=1、二次幂等、授权变化拒绝、permit/group/order 不变）、`TestReleaseCommitmentDryRunWritesNothing`、`TestReleaseCommitmentConcurrentOnlyOne`、`TestReleaseCommitmentTriggerVariants`、`TestAC62ReleaseRequiresAppTermination`（PENDING+MANUAL_ABANDON 拒；FAILED_PERMANENT/REJECTED/USER_WITHDRAW 按矩阵；app/admission 保留）。
- **AC-62 known limitation**：普通售后 release 的跨服务 task 校验未实现，owner `lead`/expiry 2026-12-31；SPEC §15 [spec.md:1102](specs/0002-payment-settlement-admission/spec.md#L1102) 与 evidence 一致，**不作为 blocker**；AC-62 仍“有引用”，不得整体 AC-VERIFIED。
- **AC-58**：receipt 保留（fulfillment）与 shipped 退款准入（order）各自成立；因果链见 B4-B1。
- **未覆盖**：AC-58 争议→售后/退款链路；AC-62 拒绝分支零状态断言（B4-B2）；AC-58/62 整体 AC-VERIFIED；B1–B4 全量 release 未审。

## B4-4 证据/复跑

| # | 命令 | 结果 |
|---|---|---|
| 1 | `b4-order-race.txt:1` 的 `-run` + 完整 DSN（DB `mall_order_t5b4r`） | **18 RUN / 18 PASS / 0 FAIL / 0 SKIP**；`ok ... 17.084s` |
| 2 | `b4-fulfillment-race.txt:1` 的 `-run` + 完整 DSN（DB `mall_fulfillment_t5b4r`） | **1 RUN / 1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.673s` |
| 3 | `git diff --stat d323801..HEAD -- internal/` | 空；代码与 head `d323801` 一致 |

## B4-5 裁决与台账

- **FAIL（B4 1/2）**：B4-B1 需一条最小跨服务边界测试（争议结果 → AfterSales/Order 退款准入 + receipt 不回滚）；B4-B2 需给 AC-62 拒绝分支补零状态断言。其余 AC-62 矩阵/known limitation 成立。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B4 Round 2 复审（2026-11-29，head `a7b1123`）

| 项 | 值 |
|---|---|
| 复审范围 | B4-B1（AC-58 收缩）/B4-B2（AC-62 零状态）+ 新 diff（`a7b1123`）+ 更新证据 |
| 审查绑定 | 测试 `a7b1123`；证据 `d323801` + `a7b1123` 更新；工作区 HEAD `59f62a7`（docs/ledger；`git diff a7b1123..HEAD -- internal/` 为空） |
| 裁决 | **FAIL（B4 2/2）** |
| 前序批次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS |
| Blockers | **B4-B2 残留**（Trigger 第二次拒绝未做零状态断言） |

## B4-R2-1 结论

FAIL。**B4-B1 的“收缩声明”可接受**：AC-58 因果链需要跨服务 harness，仓库无该基座，按 `SPEC0002-CUT-01` 属新范围；AC-58 只声明 receipt 保留半段并明确未覆盖，符合切线圈定。**B4-B2 仍未完全关闭**：`TestReleaseCommitmentTrigger` 的 PENDING 应用触发（第二次拒绝）之后没有调用新 helper，未断言 commitment/release/order/permit 零状态。

## B4-R2-2 B4-B2 残留（阻断）

### B4-B2-R（阻断）`TestReleaseCommitmentTrigger` 第二次拒绝未断言零状态

- 位置：`internal/services/order/refund_commitment_release_integration_test.go:203-227`。
- 现状：
  - 第一次拒绝（无 `refund_applications` 的 `BUSINESS_REJECT`）后 `:213` 调用了 `assertReleaseRejectedNoStateChange`；
  - 插入 `refund_applications(state='PENDING')` 后，`:218-220` 第二次拒绝只断言 `err != nil`，之后直接 `UPDATE state='REJECTED'` 并成功释放（`:221-226`）；
  - **第二次拒绝后没有** `assertReleaseRejectedNoStateChange`。
- 影响：一个回归在 PENDING 触发拒绝时写 commitment 状态/version、release 行或 order/permit 行，当前测试不会发现；最终成功路径只断言 `err == nil`，不检查之前的第二拒绝是否已污染状态。这正是 B4-B2 要求覆盖的“拒绝零状态变更”之一，且作者声明“Trigger（两次拒绝后）”与代码不符。
- 修法（测试断言，不改生产代码）：在 `:220` 之后、`UPDATE` 之前加入 `assertReleaseRejectedNoStateChange(t, db, "R-TRIGGER", commitmentReserved)`；其余 4 个路径的 helper 已正确。
- 复现：
  ```bash
  TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b4r2?parseTime=true&loc=UTC' \
  go test -race ./internal/services/order -run 'TestReleaseCommitmentTrigger' -count=1 -v
  # PASS，但第二次拒绝后无零状态断言
  ```

## B4-R2-3 AC-58 收缩判断（可接受，非 blocker）

- 事实核对：仓库没有跨服务测试基座——`grep` 未发现 `order` 测试 import `fulfillment`（反之亦然），也没有第二 DSN；现有 helper 均为单 package、单 `TEST_MYSQL_DSN`。
- 判断：AC-58 的“争议成立 → 进入售后/退款 → POST/退款完成 → receipt 不回滚”需要同时驱动两个服务/DB，属于新测试 harness，不是 `SPEC0002-CUT-01` 的 T5 证据绑定范围；作者删除 `TestAC52...already_shipped` 的 AC-58 绑定、只保留 receipt 保留半段，并在 evidence §3e 明确 AC-58 因果链未覆盖/owner `lead`/expiry 2026-12-31/另立 change，符合“T5 只补证据、新范围另立”。
- 因此本审查**不**把 AC-58 因果链作为 B4 的 blocker；但 AC-58 只能 SCOPED-PASS 于“receipt 保留”半段，不得整体 AC-VERIFIED。
- 若未来另立 change，最小路径：新增跨 package 集成测试，用两个 `*sql.DB`（两个 DSN）分别跑 `orderTestDB`/`fulfillmentTestDB` 等价的 DDL；在一条测试里先 `ResolveReceiptDispute(upheld)` 得到 receipt=1/RECEIVED，再调用 Order `AdmitRefund(source=aftersale, refund_id=AS-...)`，断言 POST、commitment/order 投影，再回查 receipt/shipment 不变。该 harness 不属于本 T5。

## B4-R2-4 AC-62 其余核验

- 5 个拒绝路径的 helper 已覆盖：`RejectsSettled`（SETTLED/version1）、`SecondReview`（两次拒绝后 Reserved/version1）、`ExpiredAndMismatch`、`Trigger` 第一次、`AuthorizationReuse`（R-AUTH2）；DryRun/Concurrent/AppTermination 原有断言成立。
- `SuccessAndIdempotent` 的 `RESERVED→RELEASED`、permit/group/order 不变、release 行=1、二次幂等、授权变化拒绝仍成立。
- `TestAC62ReleaseRequiresAppTermination` 4 子测试成立；AC-62 known limitation（普通售后跨服务 task 校验，owner lead/expiry 2026-12-31）与 SPEC §15 一致，不阻断。
- 证据：B4-order 18/18/0/0（17.084s）、B4-fulfillment 1/1（1.673s）与 `b4-*` 日志一致；`TestReleaseCommitmentTrigger` 单独复跑 PASS，但缺第二拒绝零状态断言。

## B4-R2-5 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `b4-order-race.txt:1` 的 18-test `-run` + 完整 DSN（DB `mall_order_t5b4r`） | **18 PASS / 0 FAIL / 0 SKIP**；`ok ... 17.084s` |
| 2 | `b4-fulfillment-race.txt:1` 的 1-test `-run` + 完整 DSN（DB `mall_fulfillment_t5b4r`） | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.673s` |
| 3 | `go test -race ./internal/services/order -run 'TestReleaseCommitmentTrigger' -count=1 -v` | PASS；缺 `:220` 后的 helper 断言 |

## B4-R2-6 裁决与台账

- **FAIL（B4 2/2）**：B4-B2 的 Trigger 第二次拒绝零状态断言仍缺；B4-B1 的收缩可接受，AC-58 因果链列为未覆盖（SCOPED-PASS 半段），不是 blocker。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B4 Round 3 复审（2026-11-29，head `634444e`；人类授权针对性修复后）

| 项 | 值 |
|---|---|
| 复审范围 | 人类授权的 1 行修复 + `634444e` + B4 evidence 重跑 |
| 审查绑定 | 测试 `634444e`；证据 `81720dc`（docs/ledger）；工作区 HEAD `81720dc`；`git diff 634444e..HEAD -- internal/` 为空 |
| 裁决 | **FAIL（B4 3/3）** |
| 前序批次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS |
| Blockers | **B4-B2 残留（第三处）**：`SuccessAndIdempotent` 的 changed-auth/changed-reviewed-at 拒绝后无零状态断言 |

## B4-R3-1 结论

FAIL。1 行修复正确：`TestReleaseCommitmentTrigger` 的 PENDING 第二次拒绝后、`UPDATE ... REJECTED` 前已调用 helper（`:221`）；Trigger 路径已补全。但“其它拒绝路径”仍有一处漏调：`TestReleaseCommitmentSuccessAndIdempotent` 在成功释放后用 changed `ExpiresAt`/`ReviewedAt` 两次拒绝（`:98-107`），之后只断言 order/permit/group/refunded，**未再断言 commitment `RELEASED/version=2`、release 行仍=1**；该测试的 `:95` 只覆盖了同请求幂等，不覆盖这两个“变更授权后的拒绝”。

## B4-R3-2 Blocker

### B4-B2-R3（阻断）SuccessAndIdempotent 的 changed-auth 拒绝后未断言“仍只有一次释放”

- 位置：`internal/services/order/refund_commitment_release_integration_test.go:98-107`（拒绝），`:108-125`（后续断言）。
- 现状：
  - 初始释放后 `:84-86` 查 release 行=1；同请求幂等后 `:95-97` 再查=1；
  - `:99-102` changed `ExpiresAt` 被拒，`:103-107` changed `ReviewedAt` 被拒；
  - 之后只检查 order status/settlement/permit/group/refunded（`:108-125`），没有再次查 `refund_commitment_releases`/commitment state/version。
- 影响：一个回归在两个 changed-auth 拒绝路径上写第二行 release（或改 commitment）仍会 PASS；AC-62 “同一 `refund_id` 重复提交返回首次结果、不重复释放/不改变额度”的零状态没有覆盖这两个路径。`assertReleaseRejectedNoStateChange` 不适用（该承诺已 `RELEASED/version=2`，helper 期望 `version=1`/release 行=0），因此需要一个新的 post-success 断言：commitment 仍 `RELEASED/version=2`、`refund_commitment_releases` 仍=1、order/permit/group 不变。
- 修法（测试断言，不改生产代码）：在 `:107` 之后补上述断言（或扩展 helper 接受 `wantVersion`/`wantReleaseRows`，在 SuccessAndIdempotent 用 `RELEASED/2/1`）。
- 复现：
  ```bash
  TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b4r4?parseTime=true&loc=UTC' \
  go test -race ./internal/services/order -run 'TestReleaseCommitmentSuccessAndIdempotent' -count=1 -v
  # PASS，但 changed-auth 拒绝后无零状态断言
  ```

## B4-R3-3 已核验/AC-58 判断

- **1 行修复正确**：`TestReleaseCommitmentTrigger:218-221` 在 PENDING 第二次拒绝后、`UPDATE` 前调用 helper；helper 检查 commitment 状态/version、release 行、orders/permits，满足 B4-B2 的 Trigger 路径。
- 其它 5 条路径：`RejectsSettled`、`SecondReview`（两次拒绝后）、`ExpiredAndMismatch`、`Trigger` 第一次+第二次、`AuthorizationReuse` 均有 helper（或成功路径断言）；仅 `SuccessAndIdempotent` 的 changed-auth/reviewed-at 两个拒绝漏掉 post-success 零状态断言。
- **AC-58 收缩可接受**：仓库无跨服务测试基座（无服务间 `_test` import、无第二 DSN）；AC-58 因果链需新 harness，属新范围，不在 T5。保留 AC-58 只覆盖“receipt 保留”半段；因果链：未覆盖，owner `lead`/expiry 2026-12-31，建议 `PAY-AC58-CHAIN-01`。本审查不将其作为 B4 blocker，但 AC-58 不得整体 AC-VERIFIED。
- AC-62 known limitation（普通售后跨服务 task 校验，owner lead/expiry 2026-12-31）与 SPEC §15 一致，不阻断。
- 证据：B4-order 18/18/0/0（11.934s）、B4-fulfillment 1/1（1.554s）与 `b4-*` 一致；`test-counts` 18/18、1/1。

## B4-R3-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `b4-order-race.txt:1` 的 18-test `-run` + 完整 DSN（DB `mall_order_t5b4r3`） | **18 PASS / 0 FAIL / 0 SKIP**；`ok ... 11.934s` |
| 2 | `b4-fulfillment-race.txt:1` 的 1-test `-run` + 完整 DSN（DB `mall_fulfillment_t5b4r3`） | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.554s` |
| 3 | `go test -race ./internal/services/order -run 'TestReleaseCommitmentSuccessAndIdempotent' -count=1 -v` | PASS；changed-auth 拒绝后无零状态断言 |

## B4-R3-5 裁决与台账

- **FAIL（B4 3/3，人类授权轮次重置后）**：Trigger 1 行修复正确；但 `SuccessAndIdempotent` 的 changed-auth/reviewed-at 拒绝仍缺 post-success 零状态断言。AC-58 收缩可接受，因果链未覆盖（SCOPED-PASS 半段），不是 blocker。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B4 表驱动重写复审（2026-11-29，head `542958a`；人类授权重写）

| 项 | 值 |
|---|---|
| 复审范围 | 人类授权的表驱动重写：`t5_ac62_test.go` + `TestAC62ReleaseMatrixZeroState` + `TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` |
| 审查绑定 | 测试 `542958a`；证据 `a37d3f3`；工作区 HEAD `5429fb7`（docs/ledger；`git diff 542958a..HEAD -- internal/` 为空） |
| 裁决 | **FAIL（B4 4/4，人类授权重写）** |
| 前序批次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS |
| Blockers | **B4-B2-R4**：表只覆盖 9 条拒绝路径，`ReleaseRefundCommitment` 仍有未覆盖的拒绝分支 |

## B4-R4-1 结论

FAIL。9 行表的 expected（state/version/release rows）、100000 二次复核阈值、每子测试重建 DB、成功后的 changed-auth 断言均正确；`TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` 关闭了上一轮缺口。但“表覆盖全部拒绝路径”的声明不成立：按 `ReleaseRefundCommitment` 分支逐条核对，仍有多条拒绝分支不在表中，且其中多条也没有旧测试覆盖。

## B4-R4-2 Blocker：表缺的具体路径

### B4-B2-R4（阻断）`TestAC62ReleaseMatrixZeroState` 不是全量拒绝矩阵

- 位置：`internal/services/order/t5_ac62_test.go:37-70`（9 行表）；`internal/services/order/refund_commitment_release.go:73-209`（分支）。
- 已覆盖（9）：SETTLED、missing reviewer、same-person review、expired authorization、amount/order/group mismatch、TRIGGER without application、TRIGGER with PENDING application。
- **表中缺失的拒绝分支**（按代码顺序）：
  1. `validateReleaseAuthorization` 的必填字段缺失：`release_id`、`refund_id`、`authorization_id`、`operator`、`authorized_by`、`reason_code`、`evidence_ref`（表只覆盖了 `reviewer` 这一“二次复核”字段）；
  2. `amount_cent <= 0`；
  3. `reason_code` 非法（不在 `releaseReasonCodes`）；
  4. `authorized_at` 缺失/未来时间；
  5. `expires_at` 为零值（过期已覆盖，零值未覆盖）；
  6. 金额 ≥100000 时 `reviewed_at` 缺失/超出窗口（表只覆盖 missing reviewer/same-person，未覆盖 reviewed_at 本身）；
  7. commitment 不存在（`refund_id` 无行）；
  8. commitment 状态既非 `SETTLED` 也非 `RESERVED`（如 `PENDING/RELEASED` 的非法态；表只覆盖 SETTLED）；
  9. `release_id` 已存在但 commitment 不是 `RELEASED`；
  10. 同一 `refund_id` 已有另一条 release（`loadRefundCommitmentReleaseByRefund` 命中）；
  11. `USER_WITHDRAW` 且 application 为 `PENDING`（表只有 `BUSINESS_REJECT` PENDING；`TestAC62ReleaseRequiresAppTermination` 的 pending-manual-abandon 是 `MANUAL_ABANDON`，不等于 USER_WITHDRAW）。
- 旧测试补充情况：`AuthorizationReuse` 覆盖 authorization_id 复用；`SuccessAndIdempotent`/`ChangedAuthAfterRelease` 覆盖成功后的 changed-auth（`release_id` 已存在同/异授权）；`TestAC62ReleaseRequiresAppTermination` 覆盖 MANUAL_ABANDON PENDING；但上述 1–10（除已注明）仍无测试覆盖，尤其必填字段缺失、amount<=0、非法 reason、authorized_at/expires 零值、reviewed_at、commitment not found、非 RESERVED 非法态、refund_id 已有 release。
- 结论：表驱动本身正确，但“全量矩阵”不成立；AC-62 的 D-24“任一字段缺失/越权/过期/撤销/金额不符/SETTLED”仍有未测分支。请按上述路径补表行，而不是再补零散断言。

## B4-R4-3 已核验/AC-58

- 9 行 expected 正确：`settled` 的 wantState=SETTLED/version1/release0；missing reviewer/same-person 用 100000 触发阈值；amount mismatch/order/group/trigger 的 state/version/release 正确；每子测试 `orderTestDB` 重建，无共享状态。
- `TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` 正确覆盖成功后 changed ExpiresAt/ReviewedAt：commitment `RELEASED/version2`、release=1、order/permit/group/refunded 不变；上一轮缺口关闭。
- AC-58 收缩仍可接受：仓库无跨服务 harness；AC-58 只覆盖 receipt 保留半段，因果链未覆盖（owner `lead`/expiry 2026-12-31，另立 `PAY-AC58-CHAIN-01`），不得整体 AC-VERIFIED。
- AC-62 known limitation（普通售后跨服务 task 校验）与 SPEC §15 一致，不阻断。
- 证据：B4-order **29/29/0/0**（25.174s）、B4-fulfillment 1/1（1.554s）与 `b4-*` 一致。

## B4-R4-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b4r5?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestReleaseCommitment|TestAC62|TestAC52ShortageRefundShipmentFacts' -count=1 -v` | **29 PASS / 0 FAIL / 0 SKIP**；`ok ... 25.174s` |
| 2 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_fulfillment_t5b4r3?parseTime=true&loc=UTC' go test -race ./internal/services/fulfillment -run 'TestAC36PostReceiptDisputeDoesNotRollback' -count=1 -v` | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.554s` |
| 3 | `git diff --stat 542958a..HEAD -- internal/` | 空；代码与 head `542958a` 一致 |

## B4-R4-5 裁决与台账

- **FAIL（B4 4/4，人类授权重写）**：表驱动 expected/隔离/证据正确，changed-auth 缺口已关闭；但表缺上述 11 项拒绝分支（见 B4-B2-R4），不能称“全量拒绝矩阵”。AC-58 因果链未覆盖（SCOPED-PASS 半段），不是本 blocker。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B4 全量矩阵复审（2026-11-29，head `ca29cea`；人类授权表驱动补全）

| 项 | 值 |
|---|---|
| 复审范围 | `TestAC62ReleaseMatrixZeroState` 26/27 行补全 + `TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` |
| 审查绑定 | 测试 `ca29cea`；证据 `d62d697`；工作区 HEAD `f43949a`（docs/ledger；`git diff ca29cea..HEAD -- internal/` 为空） |
| 裁决 | **FAIL（B4 5/5，人类授权表驱动补全）** |
| 前序批次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS |
| Blockers | **B4-B2-R5**：表仍有 2 条 `ReleaseRefundCommitment` 拒绝分支未覆盖 |

## B4-R5-1 结论

FAIL。表已覆盖大部分分支，expected/阈值/隔离/证据均正确；但按 `ReleaseRefundCommitment` 逐分支核对，仍缺 2 条具体拒绝路径：

1. **`release_id` 已存在且授权相同、commitment 非 `RELEASED`**；
2. **`reason_code` 为空（必填字段缺失）**。

表实际是 **27 行**（不是 26 行；47 RUN 中包含 27 个子测试 + 父测试），多出的一行不构成问题，但上述 2 条仍缺。

## B4-R5-2 Blocker：表缺的两条路径

### B4-B2-R5（阻断）`release_id` 已存在同授权 + 非 `RELEASED` 未覆盖

- 代码分支：`internal/services/order/refund_commitment_release.go:128-135`：
  - `existing != nil` 且 `sameReleaseAuthorization` 为 true，但 `state != commitmentReleased` → `releaseConflict("release row exists but commitment is not RELEASED")`。
- 表行 `release_id already used`（`t5_ac62_test.go` 新行）预置的 release 行使用 `authorization_id='AUTH-OLD'`，而请求用 `AUTH-R-MATRIX`，实际命中 `!sameReleaseAuthorization`（`:129-131`）分支，**不是** `state != RELEASED` 分支。旧测试 `SuccessAndIdempotent`/`ChangedAuth` 只覆盖 state=`RELEASED` 的幂等/异授权，未覆盖同授权 + 非 RELEASED。
- 需加一行：预置与请求完全相同的 release 字段（release_id/refund_id/amount/authorization/operator/authorized_by/reason/evidence/authorized_at）且 commitment 仍 `RESERVED`；期望 `REFUND_COMMITMENT_CONFLICT`、state/version 不变、release 行仍=1、orders/permits=0。
- 影响：该内部一致性拒绝路径无测试；回归可在此路径写状态/额外行而不被发现。

### B4-B2-R5（阻断）`reason_code` 为空未覆盖

- 代码分支：`validateReleaseAuthorization`（`refund_commitment_release.go:211-221`）遍历必填字段 map，`reason_code == ""` 返回 `REFUND_RELEASE_NOT_AUTHORIZED`（missing reason_code）。
- 表已有 `illegal reason code`（`NOT_A_REASON`，非空、走 `:225-226` 的非法枚举分支），以及 release_id/refund_id/authorization_id/operator/authorized_by/evidence_ref 缺失，但 **没有 `reason_code=""`**；这两条是不同校验分支。
- 需加一行：`ReasonCode=""`；期望 `REFUND_RELEASE_NOT_AUTHORIZED`、commitment `RESERVED/version1`、release 行=0、orders/permits=0。
- 影响：D-24 “任一字段缺失”仍缺 reason 字段；与 `illegal reason` 不等价。

## B4-R5-3 已核验成立

- 其余 25 行 expected 正确：`settled`、missing/same reviewer（100000 阈值）、expired、amount/order/group mismatch、trigger without/PENDING（BUSINESS）、missing release/refund/authorization/operator/authorized_by/evidence、amount<=0、illegal reason、authorized_at 零/未来、expires 零、reviewed_at 缺失/越窗、commitment not found（`wantNoCommitment` 跳过状态）、illegal state PENDING、release_id 已存在（异授权，release=1）、refund 已有 release（`REL-OLD`，release=1）、USER_WITHDRAW+PENDING。
- 两个预置 release 行 expected=1 正确：`release_id already used` 与 `refund already released` 均 seed 1 行、请求被拒、行数保持 1；`commitment not found` 跳过状态断言并查 release=0，正确。
- `TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` 已覆盖成功后 changed ExpiresAt/ReviewedAt，commitment RELEASED/version2、release=1、order/permit/group 不变；关闭上一轮缺口。
- 每子测试 `orderTestDB` 重建，无共享状态；reviewer 阈值 100000 用对；-race 47/47/0/0（32.722s）。
- AC-58 收缩可接受：因果链需新跨服务 harness，属新范围，仅 receipt 半段覆盖；owner `lead`/expiry 2026-12-31/`PAY-AC58-CHAIN-01` 建议；不是本 blocker。
- AC-62 known limitation 与 SPEC §15 一致，不阻断。

## B4-R5-4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b4r6?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestReleaseCommitment|TestAC62|TestAC52ShortageRefundShipmentFacts' -count=1 -v` | **47 PASS / 0 FAIL / 0 SKIP**；`ok ... 32.722s` |
| 2 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_fulfillment_t5b4r3?parseTime=true&loc=UTC' go test -race ./internal/services/fulfillment -run 'TestAC36PostReceiptDisputeDoesNotRollback' -count=1 -v` | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.554s` |
| 3 | `git diff --stat ca29cea..HEAD -- internal/` | 空；代码与 head `ca29cea` 一致 |

## B4-R5-5 裁决与台账

- **FAIL（B4 5/5，人类授权表驱动补全）**：仅缺上述 2 条；其余 25 行、changed-auth、证据/隔离均成立。AC-58 因果链未覆盖（SCOPED-PASS 半段），不是本 blocker。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。

---

# B4 最终复审（2026-11-29，head `68280ed`；29 行矩阵）

| 项 | 值 |
|---|---|
| 复审范围 | 人类授权最后 2 行 + 全表 29 行 + `TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` |
| 审查绑定 | 测试 `68280ed`；证据 `307e6bc`；工作区 HEAD `307e6bc`；`git diff 68280ed..HEAD -- internal/` 为空 |
| 裁决 | **SCOPED-PASS（B4 6/6；AC-58 因果链未覆盖）** |
| 前序批次 | B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS |
| Blockers | **0**（AC-58 因果链为声明未覆盖，不是 blocker） |

## B4-F1 结论

**SCOPED-PASS（B4 6/6）**。29 行表已覆盖 `ReleaseRefundCommitment` 的拒绝/成功分支；最后两行命中正确；`TestAC62ChangedAuthAfterReleaseKeepsSingleRelease` 保留；未发现新 blocker。AC-58 只覆盖“receipt 保留”半段，因果链未覆盖（需新跨服务 harness，属新范围），故 B4 为 SCOPED-PASS，不是全量 PASS。

## B4-F2 最后两行核验

### 1. `release_id exists with same authorization but commitment not released`
- `afterReq` 在请求发出前把 `req.AuthorizedAt`/`req.ExpiresAt` 截断到毫秒，并用**同一请求**的 `release_id/refund_id/amount/authorization_id/operator/authorized_by/reason/evidence/authorized_at/expires_at` 预置 release 行（`reviewed_at` 为空）。
- 代码命中顺序：`existing != nil` → `sameReleaseAuthorization`（时间用 `releaseTimesEqual` 的 1ms 容差，截断后相等）为 true → `state != commitmentReleased` → `releaseConflict("release row exists but commitment is not RELEASED")`（`refund_commitment_release.go:128-135`），**不是** `!sameReleaseAuthorization`。
- 期望：`wantErr="commitment is not RELEASED"`、state `RESERVED`、version 1、release 行=1；与表一致。

### 2. `empty reason_code`
- `ReasonCode=""` 命中 `validateReleaseAuthorization` 的必填字段 map（`refund_commitment_release.go:211-221`），与“非法枚举”（非空 `NOT_A_REASON`）是不同分支。
- 期望：`REFUND_RELEASE_NOT_AUTHORIZED`、state `RESERVED`、version 1、release=0；与表一致。

## B4-F3 分支覆盖结论

- 表实际 **29 行**；B4-order **49/49/0/0**（33.651s），B4-fulfillment 1/1；`test-counts` 49/49。
- 覆盖：必填字段（含 reason_code 空）、amount<=0、非法 reason、authorized_at 零/未来、expires 零/过期、reviewed_by 缺失/同人、reviewed_at 缺失/越窗、commitment not found、SETTLED/PENDING 非法态、order/group/amount mismatch、release_id 已存在（异授权与同授权非 RELEASED）、refund_id 已有 release、trigger 无/PENDING application（BUSINESS/USER_WITHDRAW）、MANUAL_ABANDON PENDING（`TestAC62ReleaseRequiresAppTermination`）、成功/幂等/dry-run/并发/changed-auth。
- 未发现新的独立拒绝分支缺口；`reviewed_at` 的 future 侧与 before 侧共用同一 `if` 校验，表用 before 侧覆盖该拒绝分支（非阻断边界注记）。
- AC-58 因果链：仍需跨 Fulfillment/Order DB 的 harness；不在 T5，owner `lead`/expiry 2026-12-31，建议 `PAY-AC58-CHAIN-01`。AC-58 仅 SCOPED-PASS 于 receipt 半段。
- AC-62 known limitation（普通售后跨服务 task 校验）与 SPEC §15 一致，不阻断。

## B4-F4 复跑命令

| # | 命令 | 结果 |
|---|---|---|
| 1 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_t5b4r7?parseTime=true&loc=UTC' go test -race ./internal/services/order -run 'TestReleaseCommitment|TestAC62|TestAC52ShortageRefundShipmentFacts' -count=1 -v` | **49 PASS / 0 FAIL / 0 SKIP**；`ok ... 33.651s` |
| 2 | `TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_fulfillment_t5b4r3?parseTime=true&loc=UTC' go test -race ./internal/services/fulfillment -run 'TestAC36PostReceiptDisputeDoesNotRollback' -count=1 -v` | **1 PASS / 0 FAIL / 0 SKIP**；`ok ... 1.554s` |
| 3 | `git diff --stat 68280ed..HEAD -- internal/` | 空；代码与 head `68280ed` 一致 |

## B4-F5 裁决与台账

- **SCOPED-PASS（B4 6/6）**：29 行矩阵、最后两行、changed-auth、证据均成立；无 B4-B2 blocker。AC-58 因果链未覆盖（SCOPED-PASS 半段，owner lead/expiry 2026-12-31）。
- 只写本文件与 `docs/review-tracking.md` 中 PAY-T5-01 条的 `Reviewed-by`/`结论`/`待办`/轮次；未改代码/测试。
