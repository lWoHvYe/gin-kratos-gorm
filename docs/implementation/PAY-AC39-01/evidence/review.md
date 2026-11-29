# PAY-AC39-01 — 独立 R3 code-only 审查（round 1/2，FAIL）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC39-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `8a738aa..5b243a1` |
| 审查时仓库 HEAD | `728d141`（`5b243a1..728d141` 仅 docs/台账；`git diff 5b243a1..728d141 -- internal/ api/ migrations/ specs/ docs/adr/` 为空） |
| 审查者 | `reviewer-pay-ac39-01`（独立 subagent；未参与写作；只读代码/测试/迁移/Spec/ADR；只新增本报告并更新台账该条） |
| 裁决 | **FAIL（round 1/2；3 blocker）** |
| 未覆盖（审查边界） | 默认 TCC 启用下的 Payment→Order 端到端（作者已声明不覆盖，但本报告 B2 是代码缺陷而非单纯覆盖缺口）；历史 `paid_cent < pay_cent` 数据；多渠道/部分捕获；`payment.succeeded` 仓外消费者；order 全包 `-race`（作者证据 285s，审查者按任务书只复跑 AC-39） |
| release_status | **NOT RELEASE**；本裁决不批准合入，也不把 AC-39 标为已验证 |

## 0. 裁决摘要

**FAIL，3 个 blocker，均落在资金/金额路径。** 作者的新测试全部通过（payment `-race` 72/72、order AC-39 PASS），但三条断言依赖被人工构造的分支，独立复现后失败：

- **B1（资金，直接回退路径）**：`markPaidDirect` 把 `in.AmountCent`（intent/`pay_cent`）作为 `PaidCent` 调 `MarkPaid`，只有在 `MarkPaid` 返回错误后才比较 `captured != pay_cent`；渠道少扣（intent=1000、captured=800）时 `MarkPaid(1000)` 成功，订单直接 `PAID/1000`，不退款、不写非生效账本，任务 `DONE`。新测试用 `failMarkPaid: true` 强制制造错误分支，掩盖了真实成功分支。
- **B2（资金，默认 TCC 写路径）**：Order 的 TCC PAID 写路径仍只拒绝多付：`TccTryMarkPaid`/`TccConfirmMarkPaid` 的 `paid > record.PayCent`（`internal/services/order/tcc.go:43`、`:89`）没有改成严格相等；`freezeAllocationTx` 直接写 `paid_cent=paid`。独立复现 `TccConfirmMarkPaid(PaidCent:800, pay_cent:1000)` → `status=PAID, paid_cent=800`。这是默认生产写路径（`PAYMENT_TCC_ENABLED` 默认 true），作者声明的“Order 严格”只覆盖了 `MarkPaid`。
- **B3（资金口径，非生效捕获）**：新增的 mismatch 支付级退款会把非生效 intent 置 `REFUNDED` 且保留 `captured_cent=800`，但订单级聚合仍把它算进去：`GetPaymentByOrder` 聚合 captured=1800（有效支付 1000 + 非生效 800），`Refund` 的 `order_refunded_cent` 在有效退款 200 时算成 1000（800+200），Order consumer 会把订单投影成“已全额退款”。独立复现两项均失败。与 plan 的“订单级 captured/refunded 不计非生效”、ADR-0007 §4.1/INV-37 冲突。

## 1. 审查方法与独立复跑

先独立读宪法 v4.1.0、AGENTS v4.2.0、`review-task.md`、SPEC-0002 AC-39/INV-30/INV-37、ADR-0007 §2.1–§2.4/§3.1/§3.2/§4.1/§5.4，再读作者 plan/tasks/evidence；作者自述只作输入。复跑按任务书命令（同一 `mysql-unicorn`，顺序执行，避免两个包共用 schema）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev?parseTime=true' \
  go test -race ./internal/services/payment -count=1 -v
# 72 RUN / 72 PASS / 0 FAIL / 0 SKIP；ok gin-kratos-gorm/internal/services/payment 12.310s
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev?parseTime=true' \
  go test -race ./internal/services/order -run 'TestAC39' -count=1 -v
# --- PASS: TestAC39MarkPaidRequiresExactAmount (0.87s)
```

- 三个 blocker 均用 `go test -overlay` 在 `.tmp/repro` 的临时副本上复现，未改仓库代码/测试/迁移/配置（详见 §3 各条“复现”）。
- `gofmt -l` 对 diff 内 8 个 `.go` 文件无输出；`8a738aa..5b243a1 --name-status` 只含 Payment/Order 代码+测试+`docs/implementation/PAY-AC39-01/**`，无 Spec/ADR/迁移/proto/其他服务（越界检查通过）。

## 2. 模型（变更 + 相邻）

| 事实/状态 | 所有者 | 触发 | 迁移/后置 | 权威 | 结论 |
|---|---|---|---|---|---|
| `payment_intents.captured_cent` | Payment | Callback | `SUCCEEDED` 时写渠道实际金额（800） | ADR §2.2 | 通过；测试断言 800 |
| `payment_settlement_tasks` | Payment | Callback/worker | `PENDING→DONE`（mismatch 退款成功/失败时 fail-closed） | ADR §2.4 | 通过（TCC 路径见 B2 边界） |
| `refunds`（支付级） | Payment | mismatch worker | `pay:<no>:mismatch`、`payment mismatch`、`non_effective_capture=true` | ADR §5.4 | 通过 |
| `payment_duplicate_captures` | Payment | mismatch 退款前 | `PENDING→REFUNDED`，refund_id=同上 | ADR §4.1/§5.4 | 通过（更新错误被吞，见 §5） |
| `orders.status/paid_cent`（`MarkPaid`） | Order | 直接回退 | 仅 `paid_cent == pay_cent`；零元 0==0 | ADR §3.1/§3.2 | **B1 的上游**：Payment 传的是 intent 金额，不是 captured |
| `orders.status/paid_cent`（TCC Confirm） | Order | TCC Try/Confirm | 仍只拒绝 `paid > pay_cent` | ADR §3.1/§3.2 | **B2：`paid < pay_cent` 可写 PAID** |
| 订单级 captured | Payment（`GetPaymentByOrder`）/Order 投影 | 退款准入/售后 | 只计生效支付 | ADR §4.1/INV-37 | **B3：聚合了非生效 800** |
| 订单级 refunded | Payment（`Refund` 事件）/Order consumer | 有效支付退款 | 只计生效支付的退款 | ADR §4.1/§4.2 | **B3：SUM 了非生效 800** |
| 零元单 | Order | `MarkPaid(paid=0,pay=0)` | `paidCent<=0` 取 `pay_cent=0`，`0==0` 通过 | AC-40 | 通过（无新增测试；见 §5） |

**矛盾清单**：B1 = 回调已记录 800 但直接 `MarkPaid` 用 1000 判定；B2 = “Order 严格”只改了 `MarkPaid`，未改默认 TCC 写路径；B3 = “订单级不计非生效”只在 `payment.refunded` 事件消费处过滤（`refund_consumer.go:54-59`），`GetPaymentByOrder`/`Refund` 聚合没有过滤。

## 3. Blockers

### B1 — 直接回退路径未把 mismatch 判在成功分支之前，少付可 `PAID`（资金）

**违反**：AC-39 第三条 WHEN（渠道捕获 ≠ `pay_cent` → 不计入订单、全额退款、返回 `PAYMENT_AMOUNT_MISMATCH`）；INV-30；ADR-0007 §2.3/§2.4。

**代码**：

- `internal/services/payment/tcc.go:97-119` `markPaidDirect`：`:104` 调 `MarkPaid` 时传 `PaidCent: in.AmountCent`；`:108-111` 只有在 `MarkPaid` 返回错误后才 `latest.GetPayCent() != in.CapturedCent` 判 mismatch。
- `internal/services/order/service.go:1373-1383` `paidAmount` 比较的是请求的 `paid_cent` 与 `record.PayCent`，不是 Payment 的 `captured_cent`。
- 正常路径：`CreateIntent` 保证 `intent.AmountCent == pay_cent`（`internal/services/payment/service.go:116-119`），所以 `markPaidDirect` 传 1000；Order 接受 1000，订单 `PAID/1000`，而 `payment_intents.captured_cent=800`。退款分支永远不触发，worker `finishSettlementTask(DONE)`（`settlement.go:169`）。
- 触发条件：`PAYMENT_TCC_ENABLED=false` 或 `s.tcc == nil`（`cmd/payment/providers.go:96` 的可配置回退；`docs/dtm.md`、`docs/services/order.md` 均声明该路径可用）；新测试本身就走这条路径（`ac39_mismatch_test.go:52` `New(db, port, "", nil)`）。

**测试真实性**：`internal/services/payment/ac39_mismatch_test.go:48-51` 把 fake 设为 `failMarkPaid: true`，只有人为让 `MarkPaid` 失败，`:108-111` 的 mismatch 判定才可达；生产 `MarkPaid(1000)` 不会失败。证据表“回调金额不符 → PASS”只证明了错误分支。

**复现**（不改仓库；用 overlay 把同一测试的 `failMarkPaid` 临时置 false）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
mkdir -p .tmp/repro
sed 's/failMarkPaid: true/failMarkPaid: false/' internal/services/payment/ac39_mismatch_test.go > .tmp/repro/ac39_mismatch_test.go
printf '{"Replace":{"%s":"%s"}}' "$PWD/internal/services/payment/ac39_mismatch_test.go" "$PWD/.tmp/repro/ac39_mismatch_test.go" > .tmp/repro/overlay.json
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev_pay2?parseTime=true' \
  go test -overlay=.tmp/repro/overlay.json ./internal/services/payment \
  -run 'TestAC39MismatchedCaptureIsRefundedPaymentLevel' -count=1 -v
# --- FAIL: TestAC39MismatchedCaptureIsRefundedPaymentLevel
#     ac39_mismatch_test.go:71: intent = 800/0/SUCCEEDED, want 800/800/REFUNDED
```

### B2 — 默认 TCC 的 PAID 写路径仍接受少付（资金）

**违反**：AC-39 第一条 WHEN（确认支付时金额严格等于 `pay_cent`）；INV-30；ADR-0007 §3.1/§3.2（`paid_cent == pay_cent`，否则 `PAYMENT_AMOUNT_MISMATCH`）。

**代码**：

- `internal/services/order/tcc.go:39-45` `TccTryMarkPaid`：`paid <= 0` 取 `pay_cent`，然后只 `if paid > record.PayCent`；少付直接通过只读探测。
- `internal/services/order/tcc.go:86-90` `TccConfirmMarkPaid`：同样只 `paid > record.PayCent`；随后 `freezeAllocationTx`（`internal/services/order/allocation_validation.go:373-376`）无金额校验，直接 `UPDATE orders SET paid_cent = ?`。
- 本次 diff 只把 `internal/services/order/service.go:1377` 的 `paidAmount` 改成 `!=`；`TccTryMarkPaid`/`TccConfirmMarkPaid` 未改。默认生产 `PAYMENT_TCC_ENABLED=true`（`cmd/payment/providers.go:96`），TCC Confirm 是 PAID 的第二个写路径。
- Payment 正常回调因 `internal/services/payment/tcc.go:42` 的 `captured != pay_cent` 前置守卫不会把 800 送进 TCC；但 Order 作为 PAID 权威写入方自身没有严格校验，防线被放在调用方。intent 金额与 `pay_cent` 不一致（历史/改价/直接 RPC）时，TCC 请求的 `PaidCent=in.AmountCent`（`tcc.go:55`）即少付。

**测试真实性**：`TestAC39MarkPaidRequiresExactAmount` 只测 `MarkPaid`；TCC 触发点在 evidence 中声明“未覆盖”，但本项不是单纯未覆盖，而是默认写路径的实际拒绝条件错误。

**复现**（overlay 在 `internal/services/order` 包注入；用现有 `orderTestDB`，未改仓库测试）：

```bash
# 复现文件追加到 duplicate_payment_integration_test.go 的临时副本，核心：
#   INSERT orders(... pay_cent=1000 ... status=PENDING_PAYMENT)
#   svc.TccConfirmMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo:"ORD-UNDER", PaymentNo:"PAY-U", PaidCent:800})
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev_ord2?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-order.json ./internal/services/order \
  -run 'TestReproTccConfirmAcceptsUnderpay' -count=1 -v
# --- FAIL: TccConfirmMarkPaid accepted underpay: status=PAID paid_cent=800 (want rejection)
```

### B3 — 非生效 mismatch 退款进入订单级 captured/refunded 聚合（资金口径）

**违反**：ADR-0007 §4.1（订单级 captured = 生效支付 captured；订单级 refunded 只计生效支付；`payment_duplicate_captures` 不进入订单级）；§4.2（Order 只消费 `order_captured_cent/order_refunded_cent`）；INV-37；plan 第 34 行“订单级 captured/refunded 不计非生效”。

**代码**：

- 新路径：`internal/services/payment/settlement.go:199-227` `refundNonEffective(..., "mismatch")` 调 `Refund`，把非生效 intent 置 `REFUNDED` 且 `refunded_cent=captured`（800）。
- `internal/services/payment/service.go:186-217` `GetPaymentByOrder` 对 `intentsByOrder`（含 `REFUNDED`）全量 `aggregate.CapturedCent += captured`、`RefundedCent += refunded`；同订单有效 1000 + 非生效 800 → captured=1800。
- `internal/services/payment/service.go:417-419` `Refund` 的 `order_refunded` 是 `SUM(refunded_cent) FROM payment_intents WHERE order_no=?`，未排除非生效；有效退款 200 时事件 `order_refunded_cent=1000`。
- `internal/services/order/refund_consumer.go:90-103` 对 `non_effective_capture=false` 的有效退款事件优先使用 `event.OrderRefundedCent`，把 `orders.refunded_cent` 写成 1000，`refund_status=REFUNDED`/`refund_state=FULL`（实际只退了 200）。
- `internal/services/aftersales/settlement.go:54-60` `capturedForOrder` 用 `GetPaymentByOrder().CapturedCent` 作为售后可退上限（1800），与 Payment 单笔上限（1000）不一致，会把售后申请抬到不可能全额打款的额度。

**可达性**：mismatch 捕获（800）被支付级退款后，订单仍 `PENDING_PAYMENT`；用户换渠道/新建有效 intent（1000）成功支付；后续售后退款 200。两次退款事件一非生效（被 consumer 过滤）一生效（带 `order_refunded_cent=1000`），投影被污染。该路径在本次 change 之前不存在（旧 Callback 在写 captured 前硬拒，非生效 intent 不会留下已退款状态）。

**测试真实性**：`ac39_mismatch_test.go` 只断言单个 mismatch intent 的 refund/ledger/task，没有“同订单非生效 + 生效 intent”的聚合断言；证据表“订单级 captured 不聚合”没有测试支撑。

**复现**（overlay 在 `internal/services/payment` 包；seed 一个 `REFUNDED/800` 非生效 intent + 一个 `SUCCEEDED/1000` 有效 intent，调用 `Refund(200)`/`GetPaymentByOrder`）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev_pay3?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-refund.json ./internal/services/payment \
  -run 'TestRepro(OrderRefundedCountsNonEffectiveIntent|GetPaymentByOrderCountsNonEffectiveCapture)' -count=1 -v
# --- FAIL: order_refunded_cent = 1000 (intent refunded=200), want 200
# --- FAIL: GetPaymentByOrder captured = 1800 (refunded=800), want effective 1000
```

## 4. 通过的检查（不构成 PASS 依据）

- **Callback 金额不符不再硬拒**：`internal/services/payment/service.go:290-314` 删除 `in.AmountCent != req.AmountCent` 的硬拒；`SUCCEEDED` 时把 `captured_cent` 写成 `req.AmountCent`（渠道实际 800，不是 intent 1000）；新测试 `ac39_mismatch_test.go:64-72` 断言 800/800/REFUNDED（代码产出）。
- **支付级退款身份/flags**：`settlement.go:207` `pay:<payment_no>:mismatch`、`:218` `Reason="payment mismatch"`、`:219` `NonEffectiveCapture=true`；outbox `payment.refunded` 带 `refund_id`/`non_effective_capture`（测试 `:83-98`）。
- **非生效账本**：`settlement.go:208-215` 为 `duplicate|mismatch` 写 `payment_duplicate_captures`（`PENDING`），退款成功后 `:224-225` 置 `REFUNDED`；测试 `:100-107`。`payment_duplicate_captures` PK=`payment_no`、UK=`refund_id`（`migrations/payment/0011_settlement_tasks.sql:22-35`），同一 payment_no 不会同时出现 dup/mismatch 两个原因，未发现预期流程内的键冲突。
- **worker**：`runSettlementOnce`（`settlement.go:143-175`）在 `markPaidTCC` 成功后退款/结算成功即 `finishSettlementTask(DONE)`；退款失败返回错误，`releaseSettlementTask` 保持 `PENDING`/重试，不 DONE（fail-closed）。
- **mismatch 优先于 CANCELLED/CLOSED**：TCC 路径 `tcc.go:42-46` 在 status switch（`:47-52`）之前；直接路径 `:108-111` 在 `:112` CANCELLED/CLOSED 之前。
- **幂等/去重**：`payment_callbacks` 的 `UNIQUE(channel,event_id)` 去重仍在（`service.go:267-288`）；`advance` 对 `SUCCEEDED/REFUNDED` 重放返回 `changed=false`（`:533-551`），`Refund` 按 `(payment_no, idempotency_key)` 幂等（`:361-406`）。
- **Order 少付/多付（`MarkPaid`）**：`service.go:1373-1383` 要求 `paid_cent == pay_cent`；`paidAmount` 在库存 `Confirm`（`:639-665`）之前调用，少付/多付不会碰库存；新测试 `ac39_paid_amount_test.go:25-38` 断言拒绝、`PENDING_PAYMENT`、`paid_cent=0`（未断言 inventory/outbox，见 §5）。
- **零元单**：`paidAmount` 的 `paidCent <= 0 → record.PayCent` 使 `paid=0,pay=0` 通过（`service.go:1374-1377`）；无新增测试。
- **范围/gofmt**：`8a738aa..5b243a1 --name-status` 仅 Payment/Order 代码+测试+`docs/implementation/PAY-AC39-01/**`；无 Spec/ADR/迁移/proto；`gofmt -l` 干净。
- **AC-43 夹具补 `PayCent`**：`t5_ac43_test.go:73,135`、`ac43_cancel_identity_test.go:35` 补 `PayCent:1000` 是让 fake 订单具备生产字段，避免新的 mismatch 守卫误伤 cancel 用例；不掩盖 B1（B1 需要 `MarkPaid` 成功，而 AC-43 fake 是 `failMarkPaid:true`）。

## 5. 非阻断观察（记录，不作为 PASS 依据）

1. **AC 状态声明不一致**：`docs/implementation/PAY-AC39-01/evidence/evidence.md:11` 与台账原文写 “AC-39 仍‘有引用’”，但权威 `specs/0002-payment-settlement-admission/spec.md:1079` 是 **未验证**；本次 Review 在台账中按 §15.1 纠正为未验证，不升“已验证”。
2. **`paidAmount` 的 `<=0` 默认**：对 `pay_cent>0` 的订单，显式 `PaidCent=0`（或负数）仍会被当成 `pay_cent` 通过；这是既有 API 约定而非本次 diff 新增。零元单需要 0 通过，但“严格相等”在 `<=0` 分支上并非逐字成立。无生产调用方发送 0/负数（Payment 侧 `AmountCent>0`）。
3. **账本更新吞错**：`settlement.go:225` `UPDATE payment_duplicate_captures ... state='REFUNDED'` 用 `_, _ =` 忽略错误；退款成功但账本停在 `PENDING` 时任务仍 DONE，属对账可观测性缺口（不改变资金）。
4. **`payment.succeeded` payload**：`service.go:554-572` 仍用 `in.AmountCent`（intent 金额），`in.CapturedCent` 在事务内没有回填到结构体；仓内无该事件消费者，若仓外消费者把 `amount_cent` 当 captured 会看到 1000 而非 800。
5. **mismatch 退款金额未取净额**：`settlement.go:200-203` 用 `in.CapturedCent`（非 `captured-refunded`）；正常 mismatch intent 的 `refunded_cent=0`，若有历史部分退款会由 `Refund` 拒绝（fail-closed），但不符合 ADR §5.4 的“净额”表述。
6. **AC-39 “返回 `PAYMENT_AMOUNT_MISMATCH`”不可观测**：Callback 在 mismatch 时返回 `Ok`（退款异步）；`paidAmount` 的错误 message 含该 token，但正常 mismatch 不经过该错误分支；plan/evidence 已把它列为 `ERRCODE-CLOSE-01` 的已知限制（owner lead/expiry 2026-12-31），但 AC 文本要求仍未被测试。
7. **order 全包**：作者 `order-race.txt` 只有一行 `ok ... 285.280s`；审查者按任务书只复跑 `-run TestAC39`，未独立复跑全包。
8. **历史少付数据**：evidence 已声明 UAT 无 `paid_cent < pay_cent` 存量、未迁移；本次变更只收紧新 `MarkPaid`，已有 `PAID` 行不受影响（`MarkPaid` 对 `PAID` 早返回，`service.go:614-619`）。声明与实现一致，但无独立数据核对。

## 6. 未覆盖 / 审查边界

- 默认 TCC 启用下 Payment→Order 的端到端 mismatch（B2 只直接调用 Order TCC RPC；Payment 正常路径的 `captured` 前置守卫未在测试中覆盖）。
- `CLOSED` 变体；多渠道/部分捕获；`payment.succeeded` 仓外消费者。
- 历史 `paid_cent < pay_cent` 数据与 `captured_cent=0` 的遗留 intent（migration 0002 已回填，未做生产数据核对）。
- order 全包 `-race`（作者证据 285s；审查者只跑 AC-39）。
- AC-39 业务错误码（`ERRCODE-CLOSE-01` 未批准；plan 已登记 known limitation）。

## 7. 结论与下一步

**FAIL（round 1/2）**。B1/B2/B3 均为资金/金额路径的实际缺陷，不是“可以更好”；按宪法 9/12/14，资金阻断未解决不得 PASS。

下一步（作者）：
1. 修 B1/B2/B3，并在 plan 的允许路径内重跑 payment/order 相关测试 + `-race`；若 B3 需要改 `order/refund_consumer.go`/aftersales 或扩展允许路径，先更新 plan/tasks，不要用局部补丁绕过。
2. 重跑后提交绑定新 HEAD 的证据；round 2 由独立审查者复验 B1/B2/B3 的复现用例 + 受影响状态（订单级聚合、TCC confirm、直接回退）。
3. 不把 AC-39 标“已验证”；合入/Release 仍由人类决定。
