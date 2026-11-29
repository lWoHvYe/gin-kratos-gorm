# PAY-AC39-01 — 独立 R3 code-only 审查（round 1 FAIL → round 2 FAIL → 人类重置后 round 3 SCOPED-PASS）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC39-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | round 1 `8a738aa..5b243a1`；round 2 `8a738aa..9da9e25`；reset round 3 `8a738aa..92f5a63` |
| 审查时仓库 HEAD | reset round 3 `92f5a63`（`92f5a63..2ef26ba` 仅 evidence/台账；`git diff 92f5a63..HEAD -- internal/ api/ migrations/ specs/ docs/adr/` 为空） |
| 审查者 | `reviewer-pay-ac39-01`（独立 subagent；未参与写作；只读代码/测试/迁移/Spec/ADR；只新增本报告并更新台账该条） |
| 裁决 | round 1 **FAIL（3 blocker）**；round 2 **FAIL（1 blocker B4）**；人类按宪法 20 分类并授权**结构化重置（选项 C：单点聚合 helper）**；reset round 3 **SCOPED-PASS（0 blocker）**——见 §Round 3 |
| 未覆盖（reset round 3 边界） | TCC 启用下 Payment→Order 端到端（`payment/tcc.go:42/:83`）；历史 `paid_cent < pay_cent`；`captured_cent=0` 遗留守卫；`CLOSED`/多渠道/部分捕获；`RefundOrder` 非生效路径；cancel 路径未入 `payment_duplicate_captures`；仓外 `payment.succeeded` 消费者 |
| release_status | **NOT RELEASE**；SCOPED-PASS 不是 AC-39 AC-VERIFIED，也不批准合入；合入/Release 由人类决定 |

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

---

# Round 2（2026-11-29，head `9da9e25`；最终轮）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC39-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `8a738aa..9da9e25`（round 1 `5b243a1`；round 2 `9da9e25`） |
| 审查时仓库 HEAD | `9da9e25`（`9da9e25..b065f5c` 仅 docs/台账；`git diff 9da9e25..HEAD -- internal/ api/ migrations/ specs/ docs/adr/` 为空） |
| 裁决 | **FAIL（round 2/2；1 blocker B4）**——B1/B2 关闭；B3 的 `GetPaymentByOrder`/`Refund` 两处关闭，但 `RefundBatch` 仍聚合非生效捕获（B4）；round 2 FAIL 触发 §6 2-FAIL 停/分类 |
| 未覆盖（SCOPED 边界） | TCC 启用下 Payment→Order 端到端（`payment/tcc.go:42/:83` 触发点；Order TCC Try/Confirm 已由 `TestAC39TccMarkPaidRequiresExactAmount` 覆盖）；历史 `paid_cent < pay_cent` 数据；`captured_cent=0` 遗留守卫（N2）；`CLOSED`/多渠道/部分捕获；`RefundOrder` 非生效路径（N3）；仓外 `payment.succeeded` 消费者 |
| release_status | **NOT RELEASE**；本裁决是 round 2 FAIL，不批准合入；需人类按 review-task §6 分类/重置 |

## R2.0 结论摘要

**1 blocker（B4），round 2 FAIL。** B1/B2 关闭，B3 只关闭了两处（`GetPaymentByOrder`、`Refund`），漏了 TCC 组级批量退款 `RefundBatch` 的同一 `order_refunded_cent` 聚合；该路径是 ADR §2.6/§5.9 的默认组退款执行器，且本次新增的非生效 mismatch intent 正好会被它计入。

- **B1 关闭（mismatch 路径）**：`markPaidDirect` 与 TCC 分支改传 `capturedAmount(in)`（`internal/services/payment/tcc.go:104`、`:55`，helper `:155`）；Order 收到渠道实际 800 后由 `paidAmount` 拒绝，Payment 的 post-error 分支 `latest.GetPayCent() != in.CapturedCent` 触发 `refundNonEffective(..., "mismatch")`。作者测试断言 `lastPaidCent=800`，fake 不再依赖 `failMarkPaid`；审查者另用 900/1000 的独立变体复跑通过（见 R2.2）。
- **B2 关闭**：`TccTryMarkPaid`/`TccConfirmMarkPaid` 改用 `paidAmount`（`internal/services/order/tcc.go:39`、`:81`；`internal/services/order/service.go:1373`）；round 1 的 overlay 复现 `TccConfirmMarkPaid(PaidCent:800, pay_cent:1000)` 现在返回错误，不再写 `PAID/800`；新增 `TestAC39TccMarkPaidRequiresExactAmount` 覆盖 try/confirm。
- **B3 部分关闭**：`GetPaymentByOrder` 跳过 `payment_duplicate_captures` 的 payment_no（`internal/services/payment/repo.go:343`、`internal/services/payment/service.go:198,209`）；`Refund` 的 `order_refunded_cent` 用 `NOT EXISTS` 排除（`internal/services/payment/service.go:426`）。审查者独立复跑：正常订单 200 不变；混合订单 captured 1000/refunded 0、有效退款 200 后 `order_refunded_cent=200`；`payment_duplicate_captures` 缺失时 fail-closed（见 R2.3）。
- **B4（新发现，blocker）**：`RefundBatch` 的 `order_refunded_cent` 仍是 `SELECT SUM(refunded_cent) FROM payment_intents WHERE order_no=?`（`internal/services/payment/refund_batch.go:226`），没有 `NOT EXISTS` 排除。独立复现：有效 1000 + 非生效 800（ledger `REFUNDED`）时，`RefundBatch` 200 的事件 `order_refunded_cent=1000`（应 200），Order consumer 会把订单投影成全额退款。详见 R2.4b。

## R2.1 独立复跑（HEAD `9da9e25`）

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev2?parseTime=true' \
  go test -race ./internal/services/payment -count=1 -v
# 73 RUN / 73 PASS / 0 FAIL / 0 SKIP；ok gin-kratos-gorm/internal/services/payment 13.162s
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_rev2?parseTime=true' \
  go test -race ./internal/services/order -run 'TestAC39' -count=1 -v
# PASS: TestAC39MarkPaidRequiresExactAmount (0.77s)
# PASS: TestAC39TccMarkPaidRequiresExactAmount (0.94s)
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_r2_order_full?parseTime=true' \
  go test -race ./internal/services/order -count=1
# ok gin-kratos-gorm/internal/services/order 230.062s（作者证据 337.834s；均 PASS）
```

与作者证据一致：`payment-race.txt` 的 73 RUN/73 PASS 与本次 73/73 相符；`order-race.txt` 为全包 PASS。作者 `order-ac39-race.txt` 仍是 round 1 的旧日志（只含 `TestAC39MarkPaidRequiresExactAmount`），N1 要求补新 TCC 测试。

## R2.2 B1–B3 overlay 复验（不只看测试通过）

所有 overlay 都在 `.tmp/repro` 的临时副本上执行，未改仓库代码/测试/迁移/配置。

- **B1（独立变体，900/1000）**：在 `ac39_mismatch_test.go` 副本追加 `TestR2B1Mismatch900`，seed `amount=1000, captured=800` 的 intent，fake Order `pay_cent=1000` 且 `MarkPaid` 按金额拒绝。结果 `PASS`：`lastPaidCent=900`（不是 1000），intent `900/900/REFUNDED`，`refunds.idempotency_key=pay:PAY-R2-B1:mismatch`，ledger `REFUNDED`。这证明 B1 修复不是对 800 的硬编码。
- **B2（round 1 复现复用）**：round 1 的 `TestReproTccConfirmAcceptsUnderpay`（`TccConfirmMarkPaid(PaidCent:800, pay_cent:1000)`）在 `9da9e25` 上现在 `PASS`（返回错误，订单不变）；round 1 的 `status=PAID paid_cent=800` 不再出现。
- **B3（独立三例）**：用 `settlement_integration_test.go` 新 schema（含 `payment_duplicate_captures`）：
  - `TestR2NormalRefundedUnchanged`：仅有效 intent，`Refund(200)` → `order_refunded_cent=200`（正常订单不变）。
  - `TestR2NonEffectiveExcluded`：有效 1000 + 非生效 800（ledger `REFUNDED`）→ `GetPaymentByOrder` captured 1000/refunded 0；有效退款 200 → `order_refunded_cent=200`（`Refund` 两处关闭；`RefundBatch` 见 B4）。
  - `TestR2MissingLedgerTableFailsClosed`：DROP `payment_duplicate_captures` 后 `GetPaymentByOrder` 与 `Refund` 均返回错误；`refunds` 0 行、intent `refunded_cent=0`（事务回滚，fail-closed）。
- **B4（overlay 复现，FAIL）**：用同一 mixed 订单（有效 1000 + 非生效 800，ledger `REFUNDED`），调用 `RefundBatch(PAY-E4, 200)`；事件 `order_refunded_cent=1000`，期望 200。见 R2.4b。

## R2.3 回归检查

- **正常 `Refund` 的 `order_refunded_cent` 不变**：`TestR2NormalRefundedUnchanged` PASS（200）；payment 全包 73/73 也覆盖既有多 intent/退款用例。
- **`payment_duplicate_captures` 表缺失**：当前实现是 **fail-closed**（`nonEffectivePaymentNos` 返回 `apperr.Internal`，`GetPaymentByOrder` 报错；`Refund` 的 `NOT EXISTS` 查询报错并回滚事务，不写 refunds、不改 intent）。审查者认为**应保持 fail-closed**：把缺表当空集会让非生效 capture 重新进入 B3 的聚合，属于静默错误；代价是缺迁移时读 API/退款不可用，必须在发布清单中声明 `migrations/payment/0011_settlement_tasks.sql`（`payment_duplicate_captures`）已应用。作者已更新 `paymentTestDB` schema；payment 全包 73/73 证明旧测试 schema 不再缺表。
- **order 全包**：审查者 `-race` PASS 230.062s（作者 337.834s）。
- **`gofmt -l`**：round 2 改动文件无输出。

## R2.4 范围

`git diff 8a738aa..9da9e25 --name-status` 只含：

- Payment：`service.go`、`tcc.go`、`repo.go`、`ac39_mismatch_test.go`、`settlement_integration_test.go`、`t5_ac43_test.go`、`ac43_cancel_identity_test.go`；
- Order：`tcc.go`、`service.go`（round 1）、`ac39_paid_amount_test.go`；
- docs：`docs/implementation/PAY-AC39-01/**`、`docs/review-tracking.md`。

无 Spec/ADR/迁移/proto/其他服务改动；round 2 的 `repo.go` 新查询复用既有 `payment_duplicate_captures`（migration 0011 已在库中），未新增迁移。

## R2.4b B4 — `RefundBatch` 仍把非生效捕获计入 `order_refunded_cent`（资金口径，blocker）

**违反**：ADR-0007 §4.1（订单级 refunded 只计生效支付；`payment_duplicate_captures` 不进入订单级）/§4.2；INV-37；本次 B3 的目标。

**代码**：`internal/services/payment/refund_batch.go:226-227` 的
`SELECT COALESCE(SUM(refunded_cent), 0) FROM payment_intents WHERE order_no = ?` 没有 `NOT EXISTS` 排除；结果在 `:237-242` 的 `events.PaymentRefunded{OrderRefundedCent: orderRefunded, NonEffectiveCapture: false}` 中发出。`RefundBatch` 是 ADR §2.6/§5.9 的 TCC 组级批量退款执行器，事件会被 `internal/services/order/refund_consumer.go:90-103` 用于 `orders.refunded_cent` 投影。

**可达性**：AC-39 新增的 mismatch 支付级退款把非生效 intent 置 `REFUNDED/800` 并写 ledger；同一订单之后由有效支付 1000 结算；TCC 组级退款/补偿走 `RefundBatch` 200。事件 `order_refunded_cent = 800 + 200 = 1000`，Order consumer 把订单投影成 `REFUNDED/FULL`（实际只退了 200）。

**复现**（overlay 在 `refund_batch_integration_test.go` 副本追加；seed 有效 1000 + 非生效 800 + ledger，调用 `RefundBatch(200)`）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac39_r2_rb?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-rb-r2.json ./internal/services/payment \
  -run 'TestR2RefundBatchIncludesNonEffectiveInOrderRefunded' -count=1 -v
# --- FAIL: RefundBatch order_refunded_cent = 1000, want 200: non-effective 800 must be excluded
```

**证据缺口**：作者 B3 的 `TestAC39NonEffectiveCaptureExcludedFromOrderAggregates` 只覆盖 `GetPaymentByOrder` 与 `Refund`，没有覆盖 `RefundBatch`；payment 73/73 也不会发现，因为既有 `RefundBatch` 测试没有“有效 + 非生效同订单”的 seed。

## R2.5 未覆盖 / 残余（B4 之外；不阻断项）

1. **TCC 启用下 Payment→Order 端到端仍未覆盖**：`internal/services/payment/tcc.go:42`（TCC 前置 mismatch 守卫）与 `:83`（TCC 失败分支）没有测试；作者已声明，代码静态核对一致。Order 的 TCC Try/Confirm 已由 `TestAC39TccMarkPaidRequiresExactAmount` 覆盖，但 Payment→DTM→Order 的链路未端到端。
2. **历史 `paid_cent < pay_cent` 数据**：作者已声明 UAT 无存量、未迁移；本次只收紧新写入，已有 `PAID` 行早返回（`internal/services/order/service.go:614-619`），未做生产数据核对。
3. **`captured_cent=0` 遗留守卫（N2）**：`capturedAmount` 已用于请求金额（`tcc.go:104`/`:55`），但 `tcc.go:42`、`:83`、`:109` 的 mismatch 比较仍用原始 `in.CapturedCent`；对 `captured_cent=0` 的遗留 intent，TCC/错误路径会误判 mismatch 并退款。migration 0002 已回填 SUCCEEDED/REFUNDED；`PARTIALLY_REFUNDED` 不被 worker 处理，故正常迁移库不可达；作为 round 1 已记观察项保留，不升级为 blocker，建议硬化（用 `capturedAmount` 统一守卫 + 历史数据核对）。
4. **`RefundOrder` 非生效路径（N3）**：`internal/services/payment/service.go:600-679` 的 `RefundOrder` 仍遍历 `intentsByOrder`（含非生效）并调用 `Refund`（未设 `NonEffectiveCapture`）；仅在 mismatch 退款 PENDING/FAILED 且订单已被另一支付结算、售后并发退款时可能把非生效 intent 当有效退款。正常 mismatch 路径已全额退款（available=0）不触发；不在 AC-39 正常路径，列为残余/硬化 backlog。
5. **`CLOSED`/多渠道/部分捕获**、**仓外 `payment.succeeded` 消费者**：未覆盖（与 round 1 相同）。

## R2.6 证据/声明修正（N1，合入前必须）

以下为**非阻断**但事实不一致，作者需在合并前修正：

1. `docs/implementation/PAY-AC39-01/evidence/evidence.md:10` 的 `head` 仍为 `PENDING`；应为 `9da9e25`。
2. `evidence.md:32` 写 payment `72/72`；`payment-race.txt` 与审查者复跑均为 **73/73**。
3. `order-ac39-race.txt` 仍是 round 1 日志（只有 `TestAC39MarkPaidRequiresExactAmount`），缺 round 2 的 `TestAC39TccMarkPaidRequiresExactAmount`。
4. `evidence.md:11` 与台账原文写 AC-39“有引用”；权威 `specs/0002-payment-settlement-admission/spec.md:1079` 是 **未验证**。本 Review 在台账按 §15.1 纠正；不得写成 AC-VERIFIED。
5. `tasks.md` T5（回归）仍 `[ ]`，但 round 2 已跑；T6 待本轮审查结束。属进度勾选，非状态。

## R2.7 结论

**FAIL（round 2/2；1 blocker B4）。** B1/B2 关闭；B3 只关闭了 `GetPaymentByOrder` 与 `Refund` 两处，`RefundBatch`（ADR §2.6/§5.9 的默认 TCC 组退款执行器）仍把非生效 mismatch 800 计入 `order_refunded_cent`（200 的有效批量退款报成 1000），Order consumer 会把订单投影成全退。B4 是 B3 根因（非生效捕获进入订单级 refunded）的未覆盖路径；即便按“新根因”计，也已到 2/2 上限。**按 review-task §6 停止/分类/重置，不得第三版局部补丁**。人类需在“实现错误/证据不足/设计问题/契约缺口/环境”中分类并决定后续流程；在此之前不批准合入。

**release_status: NOT RELEASE**；AC-39 仍为 `未验证`。人类重置后，作者修 B4（`RefundBatch` 的同一排除）并修正 N1 的 evidence 文本，再由人类决定是否重新送审；合入/Release 由人类决定。

---

# Round 3（人类按宪法 20 分类/授权结构化重置（选项 C）后的 reset round 1；head `92f5a63`）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC39-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment）/ **代码** / **R3** |
| 任务书 base..head | `8a738aa..92f5a63`（reset 后；历史 round 1 `5b243a1`、round 2 `9da9e25`） |
| 审查时仓库 HEAD | `92f5a63`（`92f5a63..2ef26ba` 仅 evidence/台账；`git diff 92f5a63..HEAD -- internal/ api/ migrations/ specs/ docs/adr/` 为空） |
| 裁决 | **SCOPED-PASS（reset 后 1/2；0 blocker）** |
| 未覆盖（SCOPED 边界） | TCC 启用下 Payment→Order 端到端（`payment/tcc.go:42/:83`）；历史 `paid_cent < pay_cent`；`captured_cent=0` 遗留守卫（N2）；`CLOSED`/多渠道/部分捕获；`RefundOrder` 非生效路径（N3）；cancel 路径未入 `payment_duplicate_captures`（N4）；仓外 `payment.succeeded` 消费者 |
| release_status | **NOT RELEASE**；本裁决不是 AC-39 AC-VERIFIED，也不批准合入 |

## R3.0 重置授权

人类按宪法 20 对 round 2 的 2-FAIL 分类，授权**结构化重置**（选项 C：把订单级 refunded 聚合收敛为单点 helper，而不是再补第三处内联 SQL）。本段是 reset 后的 **round 1/2**，不是对 round 2 的局部复验；round 1/2 记录保留在 §0–§7 与 §Round 2。

## R3.1 B4 关闭（独立复验）

- **单点 helper**：`internal/services/payment/repo.go:366` 新增 `repo.orderRefundedCent`（`SUM(i.refunded_cent) ... NOT EXISTS payment_duplicate_captures`）；`Refund`（`internal/services/payment/service.go:423`）与 `RefundBatch`（`internal/services/payment/refund_batch.go:225`）共用，两处内联 SQL 已删除。
- **全量盘点**：`grep -rn 'SUM(i.refunded_cent)\|SUM(refunded_cent)' internal/services/payment/*.go` 仅剩 helper 内一处（`repo.go:368`）；测试文件中的 `SUM(refunded_cent)`（`settlement_integration_test.go:212`）是测试断言，非生产读路径。
- **B4 overlay 复跑（round 2 原复现）**：同一混合订单（有效 1000 + 非生效 800，ledger `REFUNDED`），`RefundBatch(200)` → 事件 `order_refunded_cent=200`（round 2 为 1000）。`PASS`。
- **作者测试**：`TestAC39NonEffectiveCaptureExcludedFromOrderAggregates` 扩展为同订单先 `RefundBatch(200)` → 200，再 `Refund(200)` → 400；`payment -race` **73/73 PASS**。
- **`NonEffectiveCapture:false` 语义**：独立直读 B4 overlay 的 outbox，`RefundBatch` 事件为 `order_refunded_cent=200`、`non_effective_capture=NULL`、`amount_cent=200`。该批量退款是**有效退款**（对生效支付），flag 保持 false 正确；helper 排除的是**别的**非生效 capture（mismatch/duplicate），不是本笔。ADR §5.4 的支付级非生效退款仍走 `Refund` 并置 `true`，未被混淆。

## R3.2 其他订单级聚合读者（grep 结论）

- **Payment 侧**：唯一的订单级 refunded 聚合是 `repo.orderRefundedCent`；`GetPaymentByOrder`（`service.go:186-217`）仍用 `nonEffectivePaymentNos` 跳过非生效 intent，未绕过。`service.go:622` 的 `SUM(amount_cent)` 是 `RefundOrder` 对 **同一 order-level idempotency_key 的 refunds 行** 求和（幂等续跑），不是订单级 captured/refunded 聚合；不触发 B4。
- **Order 侧**：`refund_consumer.go:90` 消费的是事件字段 `OrderRefundedCent`（现两处生产者都走 helper）；`tcc_reconcile.go` 的金额投影用 `order_refund_commitments` 的 `SETTLED` 求和，不读 Payment 的订单级聚合；`refund_admission.go`/`tcc_precheck.go` 用 `GetIntent(settlement_payment_no)` 的生效 intent 权威值；`aftersales/settlement.go:54` 用 `GetPaymentByOrder`（已跳过非生效）。
- **结论**：在 payment/order 生产代码中没有发现其它订单级 captured/refunded 读路径绕过 helper 或 `nonEffectivePaymentNos`。残余是**非生效 producer** 而非 reader：cancel 路径的 `refundNonEffective("cancel")` 不写 `payment_duplicate_captures`（N4），helper 无法排除它；该事件 `non_effective_capture=true` 被 consumer 跳过，且 CANCELLED 订单不能进入有效支付聚合，故列为 AC-43 边界/硬化 backlog，不是本轮 blocker。

## R3.3 N1 修净情况

- `evidence.md:10` 的 `head` 已为 `92f5a63`（该修正位于 post-head docs 提交 `2ef26ba`；代码 HEAD 仍 `92f5a63`）。
- `evidence.md:32` 已为 payment `73/73`；`payment-race.txt` 73 RUN/73 PASS，与审查者复跑一致。
- `order-ac39-race.txt` 已补 `TestAC39TccMarkPaidRequiresExactAmount`（2 RUN/2 PASS）。
- `evidence.md:11` 已改为“SPEC-0002 §15.1 的 AC-39 仍为 `未验证`（Review 未升级），本 change 不声称升级”。
- 仅 `tasks.md` T5/T6 仍 `[ ]`：T5 已实际跑过、T6 是本轮审查；按 AGENTS/review-task，任务勾选是执行进度、不是 AC 状态，不阻断；建议作者收口时勾选。

## R3.4 范围

`git diff 8a738aa..92f5a63 --name-status` 只含：

- Payment：`service.go`、`tcc.go`、`repo.go`、`settlement.go`、`refund_batch.go`、`ac39_mismatch_test.go`、`settlement_integration_test.go`、`t5_ac43_test.go`、`ac43_cancel_identity_test.go`；
- Order：`tcc.go`、`service.go`、`ac39_paid_amount_test.go`；
- docs：`docs/implementation/PAY-AC39-01/**`、`docs/review-tracking.md`。

无 Spec/ADR/迁移/proto/其他服务改动；`repo.orderRefundedCent` 复用既有 `payment_duplicate_captures`（migration 0011），无新增迁移；`gofmt -l` 改动文件无输出。

## R3.5 未覆盖 / 残余（SCOPED 边界，不阻断本轮）

1. **TCC 启用下 Payment→Order 端到端**：`payment/tcc.go:42`（TCC 前置 mismatch 守卫）与 `:83`（TCC 失败分支）无测试；Order 的 TCC Try/Confirm 已由 `TestAC39TccMarkPaidRequiresExactAmount` 覆盖。作者已声明，代码静态核对一致。
2. **历史 `paid_cent < pay_cent`**：UAT 无存量、未迁移；本次只收紧新写入，已有 `PAID` 行早返回（`internal/services/order/service.go:614-619`）。
3. **`captured_cent=0` 遗留守卫（N2）**：`capturedAmount` 用于请求金额，但 `payment/tcc.go:42/:83/:109` 的 mismatch 比较仍用原始 `in.CapturedCent`；migration 0002 已回填 SUCCEEDED/REFUNDED，`PARTIALLY_REFUNDED` 不被 worker 处理，正常迁移库不可达；硬化 backlog。
4. **`RefundOrder` 非生效路径（N3）**：`internal/services/payment/service.go:600-679` 仍遍历 `intentsByOrder`（含非生效）并调用 `Refund`（未设 `NonEffectiveCapture`）；仅在 mismatch 退款 PENDING/FAILED + 订单已被另一支付结算 + 售后并发退款时可达；正常 mismatch 已全额退款（available=0）不触发。
5. **cancel 路径未入 `payment_duplicate_captures`（N4）**：`refundNonEffective("cancel")` 的事件 `non_effective_capture=true` 被 consumer 跳过；`GetPaymentByOrder` 对 CANCELLED 订单仍会聚合该 intent，但 CANCELLED 订单不进入有效支付/售后聚合；AC-43 边界。
6. **`CLOSED`/多渠道/部分捕获**、**仓外 `payment.succeeded` 消费者**：未覆盖（与 round 1/2 相同）。

## R3.6 结论

**SCOPED-PASS（reset 后 1/2；0 blocker）。** B4 通过单点 helper 关闭，`Refund`/`RefundBatch` 共用且全量 grep 只剩 helper 一处；`RefundBatch` 的 `NonEffectiveCapture:false` 语义正确（有效退款），order 级聚合只排除非生效 capture；未发现其它订单级聚合 reader 绕过 helper。B1/B2/B3 在 round 2 已关闭且未被本轮回退。剩余缺口（TCC 端到端、历史数据、`captured_cent=0` 遗留守卫、`RefundOrder`、cancel 账本、CLOSED/多渠道）已列明。

**release_status: NOT RELEASE**；AC-39 仍为 `未验证`。人类按宪法 20 授权重置后，本轮为 SCOPED-PASS；合入/Release 由人类决定。
