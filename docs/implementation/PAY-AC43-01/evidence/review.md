# PAY-AC43-01 — 独立 R3 code-only 审查（round 1/2，SCOPED-PASS）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC43-01` |
| 级别 / 阶段 / 风险层 | 实现变更（生产代码：payment 退款身份；测试）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `a7d517a..62c96ff` |
| 审查时仓库 HEAD | `9d29315`（代码与 `62c96ff` 相同：`git diff 62c96ff..9d29315 -- internal/` 为空；`9d29315` 只加 evidence/台账） |
| 审查者 | `reviewer-pay-ac43-01`（独立 subagent；未参与写作；只读代码/测试/迁移/Spec/ADR；只新增本报告并更新台账该条） |
| 裁决 | **SCOPED-PASS（round 1/2；0 blocker）** |
| 未覆盖（SCOPED 边界） | 见 §5：默认 TCC 生产路径的 2 个触发点、`CLOSED` 变体、跨生产者同 key 并发/崩溃重放、退款失败负例 |
| release_status | **NOT RELEASE**；本裁决不是 AC-43 AC-VERIFIED，也不批准合入 |

## 0. 裁决摘要

**0 blocker，SCOPED-PASS（round 1/2）。** 被审 delta 的退款身份与 ADR-0007 Amd1 §4.5/§4.8 一致，未发现资金/幂等/fail-closed 缺陷：

- `internal/services/payment/tcc.go:42-44`、`:77-82`、`:100-105` 三处 `CANCELLED/CLOSED` 捕获修正均调用
  `refundNonEffective(ctx, in, "cancel")`；`internal/services/payment/settlement.go:207` 生成
  `pay:<payment_no>:cancel`，`:218-219` 传 `Reason="payment cancel"` 与 `NonEffectiveCapture=true`，与 ADR
  §4.5/§4.8 及 AC-43 的支付级退款身份一致；旧 `refundUnpayable`（`auto-not-payable:*`）已删除且无残留调用。
- 新测试断言的是**代码产出的 outbox/intent/task 事实**（非仅作者写入的种子值），并独立复跑通过（§1）；
  审查者又用 DB 直读复核了退款行/outbox/intent/task。
- 未发现回归：`refundNonEffective` 的 duplicate 分支未被误用；consumer `pay:<payment_no>:cancel` 路径零 diff；
  `handleSettlementFailure` 的 cancel 分支与新路径同 key 幂等，不冲突；退款失败仍向上返回错误（fail-closed）。
- 越界检查通过：`a7d517a..62c96ff` 仅 `tcc.go`、新测试、evidence 文本；无 Spec/ADR/迁移/其他服务。

**SCOPED 的原因**：生产默认 `PAYMENT_TCC_ENABLED=true`（`cmd/payment/providers.go:96`，
`deploy/compose/services.yml:303`），而新测试用 `New(db, port, "", nil)`（`ac43_cancel_identity_test.go:37`）
使 TCC 关闭，只覆盖 `markPaidDirect`（`tcc.go:100-105`）这一个触发点；默认 TCC 路径的 `tcc.go:42-44` 与
`:77-82` 未被测试覆盖，`CLOSED` 变体和跨生产者同 key 并发/重放也未覆盖（§5）。代码经静态核对三处均正确，
故不构成 blocker，但不足以给无保留 PASS。

## 1. 审查方法与独立复跑

先独立读宪法/AGENTS/review-task、ADR §4.5/§4.8、SPEC-0002 AC-43，再读作者 plan/tasks/evidence；作者自述只作输入。
复跑（本机 `mysql-unicorn`；审查者用任务书指定库 `mall_payment_ac43_rev`）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_payment_ac43_rev?parseTime=true' \
  go test -race ./internal/services/payment -count=1 -v
# 71 RUN / 71 PASS / 0 SKIP / 0 FAIL；ok gin-kratos-gorm/internal/services/payment 8.246s（exit 0）
```

- 单跑新测试：`go test -race ./internal/services/payment -run 'TestAC43CancelledOrderUsesPaymentLevelCancelIdentity' -count=1 -v`
  → `--- PASS`（0.20s）。
- 独立 oracle（测试结束后直读 DB，不依赖测试断言）：
  ```bash
  docker exec mysql-unicorn mysql -uroot -proot -N -e "
    SELECT idempotency_key,reason,amount_cent,status FROM mall_payment_ac43_rev.refunds;
    SELECT JSON_EXTRACT(payload,'\$.refund_id'),JSON_EXTRACT(payload,'\$.non_effective_capture'),JSON_EXTRACT(payload,'\$.reason')
      FROM mall_payment_ac43_rev.outbox_events WHERE event_type='payment.refunded';
    SELECT refunded_cent,status FROM mall_payment_ac43_rev.payment_intents WHERE payment_no='PAY-AC43-CID';
    SELECT state FROM mall_payment_ac43_rev.payment_settlement_tasks WHERE payment_no='PAY-AC43-CID';"
  # refund  pay:PAY-AC43-CID:cancel  payment cancel  1000  SUCCEEDED
  # outbox  "pay:PAY-AC43-CID:cancel"  true  "payment cancel"
  # intent  1000  REFUNDED
  # task    DONE
  ```
- 相邻后置复核（Order 消费者对新 flag 的投影）：`TestPaymentRefundedIgnoresNonEffectiveCapture` 与
  `TestPaymentRefundedUnknownRefundIDProjectsOrderOnly`（`TEST_MYSQL_DSN=.../mall_order_ac43_rev`，`-race`）
  → 2/2 PASS；`internal/services/order/refund_consumer.go:54-58` 对 `non_effective_capture=true` 直接返回，
  不再把取消修正计入订单 `refunded_cent`（INV-37），与 ADR §4.5 一致。
- `gofmt -l internal/services/payment/tcc.go internal/services/payment/ac43_cancel_identity_test.go` 空；
  `go vet ./internal/services/payment` 干净（exit 0）。
- 范围：`git diff a7d517a..62c96ff --name-status` = `A payment-race.txt`、`A ac43_cancel_identity_test.go`、
  `M tcc.go`；`git show --name-only 62c96ff` 无 Spec/ADR/迁移/其他服务。审查者未改代码/测试/迁移/配置。

## 2. 模型与事实核对

| 要求（ADR/AC） | 实现事实 | 证据 | 判定 |
|---|---|---|---|
| 支付级退款（取消）`refund_id=pay:<payment_no>:cancel`（§4.5/§4.8） | `settlement.go:207` `key := "pay:"+PaymentNo+":"+reason`；`reason="cancel"` | 新测试 `ac43_cancel_identity_test.go:44-49`；DB 直读 | 成立 |
| 取消退款 `non_effective_capture=true`，Order 投影不累加订单级 refunded（INV-37） | `settlement.go:219` 传 `NonEffectiveCapture: true`；`service.go:427` 写入 `payment.refunded` | 新测试 `:52-70` 断言 outbox 的 `non_effective_capture`/`refund_id`；DB 直读；Order 相邻测试 2/2 | 成立 |
| 取消 reason 为 `payment cancel` | `settlement.go:218` `Reason: "payment " + reason` | 新测试 `:48`；DB 直读 | 成立 |
| 三处 CANCELLED/CLOSED 触发点（TCC 前、TCC 失败后、direct MarkPaid 失败后） | `tcc.go:42-44`、`:77-82`、`:100-105` 均调用同一 helper | 仅第三处有新测试（见 §5） | 代码成立；覆盖不全 |
| 不创建组级 application/不进入组扇出/不改 permit（§4.8） | Payment 侧只写 `refunds`+outbox；无组级写 | diff 仅 `tcc.go`；helper 无组级调用 | 成立（Order 侧 producer 未改） |
| 同 key 重放幂等 | `Refund` 先 `refundByKey`（`service.go:357,372`），唯一键 `uk_refunds_idempotency(payment_no,idempotency_key)`（`0012_refund_batch.sql:41-53`） | `TestOrderRefundRequestedCommandIsIdempotent`（`consumer_test.go:242-282`）2 次投递 → 1 refund/1 event；本次复跑 PASS | 代码/相邻证据成立；本次未单独重放结算路径 |
| 退款失败 fail-closed | `refundNonEffective` 返回错误 → `markPaidTCC`/`markPaidDirect` 返回错误 → `runSettlementOnce` release 任务、`Callback` 返回错误 | `tcc.go:44,79-84,102-107`；`settlement.go:157-167` | 代码核对成立；无负例测试（§5） |
| 结算任务终态 | 退款成功 → `finishSettlementTask(... DONE)` | 新测试 `:84-87`；DB 直读 | 成立 |

**矛盾/guideword 检查**：

- `refundNonEffective` 的 `payment_duplicate_captures` 分支（`settlement.go:208-216`、`:224-226`）只在
  `reason=="duplicate"` 时进入；本 change 三处均传 `"cancel"`，未被误用。`handleSettlementFailure` 的
  duplicate 分支（`settlement.go:190-191`）零 diff。
- consumer 取消路径零 diff：`internal/services/payment/consumer.go:151,184-204` 仍为
  `pay:<payment_no>:cancel` + `NonEffectiveCapture=true`；现有 `consumer_test.go` 身份断言不变。
- `handleSettlementFailure` 的 cancel 分支（`settlement.go:192-193`）与新路径同 key（`refundNonEffective("cancel")`），
  仅在 `markPaidTCC` 已返回错误后执行，重放幂等；不构成重复退款或冲突。`CLOSED` 不在该 switch 中，失败时
  走任务重试而不是同一轮内二次修正——是既有行为，不是本 change 引入的重复。
- 事件 `refund_id` 由 `service.go:423` 取 `idempotencyKey`；`refunds.reason` 与 outbox reason 一致（本次复核）。

## 3. 测试真实性

- 新测试不是“只断言自己写入的 DB 值”：它只种子 intent/order/settlement task，被断言的 `refunds` 行、
  `payment.refunded` outbox 事实、intent `refunded_cent/status`、task `DONE` 都由 `runSettlementOnce →
  markPaidDirect → refundNonEffective → Refund` 产生；outbox 断言直接读 `payload` JSON 的
  `non_effective_capture`/`refund_id`，是契约事实而非实现自述。
- 覆盖的是**第三触发点**：`New(db, port, "", nil)`（`ac43_cancel_identity_test.go:37`）→ `s.tcc==nil`
  → `markPaidDirect`（`tcc.go:33-35`）→ `MarkPaid` 失败 → 重读 `CANCELLED` → `tcc.go:100-105`。
- 未覆盖：`tcc.go:42-44`（TCC 前置）、`tcc.go:77-82`（TCC 失败后重读）、`CLOSED` 变体；`grep -rn "EnableTCC"
  internal/services/payment/*_test.go` 无命中，包内没有 TCC 开启的取消测试。生产默认是 TCC 开启
  （`cmd/payment/providers.go:96`），因此被测的是 `PAYMENT_TCC_ENABLED=false` 的回退路径。
- 未断言负例：退款失败（`refundNonEffective` 返回错误）时任务 release、不静默 DONE；无该测试，但有代码核对。
- 现有 `TestOrderRefundRequestedCommandIsIdempotent` 覆盖同一 `pay:<no>:cancel` key 的 2 次投递幂等，
  可作为该身份的相邻证据，但不是“Order consumer 与结算 worker 跨生产者并发”的竞态证据。

## 4. 越界与声明诚实

- **越界：无。** `git diff a7d517a..62c96ff --name-status` 仅 3 个文件（`tcc.go`、新测试、evidence 文本）；
  `9d29315` 仅 evidence/台账（docs）。未改 Spec/ADR/迁移/proto/其他服务。
- 工作树另有**不属于本 change** 的未提交改动：`specs/0002-payment-settlement-admission/spec.md`（T5 状态同步）
  与未跟踪的 `plan.md`/`tasks.md`/`PAY-T5-01 .../status-sync.md`；本审查未修改它们。
- AC-43 声明：evidence/台账均称 AC-43“有引用、HELD/CONFIRMED+INV-44 仍缺”，与工作树
  `spec.md:1083`（`有引用`）一致；但**已提交 HEAD 的 AC-43 行仍是 `未验证`**
  （`git show 62c96ff:specs/0002-payment-settlement-admission/spec.md | grep '^| AC-43 |'`），
  即该声明依赖尚未提交的 T5 状态同步。不是代码缺陷，但人类合入时需同时落地状态同步，否则台账声明与权威表不一致（N2）。
- 旧 `auto-not-payable` key 存量：`plan.md:55`/`evidence.md:45` 已声明“UAT 无存量、未做迁移，owner lead/expiry 2026-12-31”；
  审查者本机无法验证 UAT 存量。就代码而言，旧 key 退款成功后 intent 已是 `REFUNDED/PARTIALLY_REFUNDED`，
  `runSettlementOnce` 在 `in.Status != SUCCEEDED` 时不会再次退款（`settlement.go:153-156`），故不构成同笔二次退款路径。

## 5. 未覆盖（SCOPED-PASS 边界）

1. **默认 TCC 生产路径的触发点**：`tcc.go:42-44`（TCC 前置取消）与 `tcc.go:77-82`（TCC 失败后重读取消）
   无测试；新测试的 `New(db, port, "", nil)` 只走 `markPaidDirect`。复现：
   `grep -rn "EnableTCC" internal/services/payment/*_test.go`（无命中）；生产默认见
   `cmd/payment/providers.go:96` 与 `deploy/compose/services.yml:303`。
2. **`CLOSED` 变体**：三处条件都含 `CLOSED`，测试只种 `CANCELLED`（`ac43_cancel_identity_test.go:34`）。
3. **跨生产者同 key 并发/重放**：Order 取消命令 consumer 与结算 worker 都可能以
   `pay:<payment_no>:cancel` 调 `Refund`；本次未做两者并发/崩溃窗口测试（既有幂等证据仅 consumer 重放）。
4. **退款失败负例**：`tcc.go:79-84`/`:102-107` 的“退款失败→不放行”没有执行证据；仅静态核对。
5. **AC-43 的 `HELD` 释放 / `CONFIRMED` 补偿 + INV-44**：本 change 非目标，evidence 已声明；AC-43 保持
   `有引用`，不是 AC-VERIFIED。

## 6. 非阻断注记（N）

- **N1（事实/应修）**：`internal/services/payment/t5_ac43_test.go:166-170` 的 NOTE 仍称“reachable cancel path
  currently uses refundUnpayable (auto-not-payable, non_effective_capture absent)”，该断言已被本 change 证伪；
  这是测试文件里对当前行为的错误陈述，建议作者在合入前更新（不阻断本 delta 的行为判定）。
- **N2（记账/依赖）**：AC-43 的 §15.1 行（工作树 `spec.md:1083`）仍把“`CANCELLED` 全额退款分支”列为
  FEATURE-GAP；本 change 已关闭同步结算路径的该缺口，下一轮状态同步应删除该子句、保留 HELD/CONFIRMED+INV-44；
  同时需提交 T5 状态同步，台账“有引用”才与权威表一致（§4）。
- **N3（覆盖，SCOPED 主因）**：默认 TCC 路径未覆盖，见 §5.1；建议补测试或按宪法 12 取得人类书面豁免。
- **N4（覆盖）**：无退款失败负例、无跨生产者并发；建议在后续 change 补（或人类书面豁免）。
- **N5（可观测性）**：同一 key 的两个生产者 reason 文本不同——结算路径为 `payment cancel`
  （`settlement.go:218`），Order 命令 consumer 用事件 reason（如 `pending captured cancel <payment_no>`，
  `consumer.go:142-151`）；身份以 `refund_id` 为准，功能无影响，但按 reason 聚合/对账时需知悉。
- **N6（证据记账）**：作者 evidence 使用 DSN `mall_payment_ac43`（`evidence.md:35`），任务书环境为
  `mall_payment_ac43_rev`；审查者以 `_rev` 复跑 71/71 PASS，不影响结论。
- **N7（工件状态）**：`plan.md`/`tasks.md` 仍为未跟踪文件、tasks 复选框未勾；合入时需提交（不影响代码判定）。
- **硬化（观察项，不阻断）**：可机械化的复发约束是“取消修正必须 `pay:<payment_no>:cancel` +
  `non_effective_capture=true`”。建议记入后续 tasks/backlog（如：同一 `refund_id` 的跨生产者重放测试，
  或对 CANCELLED/CLOSED 分支的断言检查），不作为本 PASS 条件。

## 7. 结论

- **SCOPED-PASS（round 1/2；0 blocker）**：声明范围（同步结算路径的取消捕获修正身份）证据满足，
  模型自洽；未覆盖见 §5。
- **不是 AC-43 AC-VERIFIED，不是 Release**；AC-43 仍 `有引用`（HELD/CONFIRMED+INV-44 未覆盖）。
- 人类合入前建议：处理 N1/N2（事实与状态同步），并就 §5.1/§5.3 的覆盖缺口决定“补证据或书面豁免”。
