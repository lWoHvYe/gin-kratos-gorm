# PAY-AC41-01 — 独立 R3 code-only 审查（round 1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC41-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `760e3fc..64cd040` |
| 审查时仓库 HEAD | `64cd040`（`64cd040..4c62912` 仅 `docs/review-tracking.md`） |
| 审查者 | `reviewer-pay-ac41-01`（独立 subagent；未参与写作；只读代码/测试/迁移/Spec/ADR；只新增本报告并更新台账该条） |
| 裁决 | **FAIL（round 1/2；3 blocker）** |
| 未覆盖（SCOPED 边界） | TCC 启用下 Payment→DTM→Order 的真实端到端（本次只命中新增早返回分支，未经过 DTM 调用）；真实双 goroutine 的 Order CAS 竞态（复现用 fake inventory 确定性模拟 CAS=0）；`legacy_payment_resolution` 0/多候选队列；渠道回调 ack/`ERRCODE-CLOSE-01` 映射；跨实例 worker 并发 |
| release_status | **NOT RELEASE**；AC-41 仍 `未验证`（`specs/0002-payment-settlement-admission/spec.md:1081`），本裁决不批准合入 |

## 0. 裁决摘要

**FAIL，3 个 blocker，均落在重复支付的资金路径。** 作者的新测试全部通过（`payment -race` 74/74、`order` 全包 `-race` PASS），但独立复现表明实现只覆盖了“串行第二支付且订单仍 `PAID`、`settlement_payment_no` 非空”的主路径：

- **B1（错误退款，默认 TCC 路径）**：`markPaidTCC` 的早返回把 `settlement_payment_no == ''`（ADR §4.1 明确允许的历史 `PAID` 单）当作“他人已结清”，对同一 `payment_no` 的重放也全额退款。这违反 AC-41 第二条（同 `payment_no` 重放幂等、不退款）与 INV-46（必须先以 Payment 事实解析，0/多候选进 `legacy_payment_resolution`，不得猜测）。
- **B2（应退未退 + 信号缺失，直接回退路径）**：`handleSettlementFailure` 只识别 `PAID`，第二支付在订单已推进到 `ALLOCATED/SHIPPED/...` 时既不退款也不 `DONE`，任务重试到 `FAILED_PERMANENT`；Order 的 `DUPLICATE_PAYMENT` 信号同样只存在于 `status==PAID` 分支。违反 AC-41 第一条与 ADR §2.3/§2.4。
- **B3（并发非胜者被当成功，直接回退路径）**：`MarkPaid` 的 CAS=0 分支重读后只判断 `updated.Status == PAID`，不比较 `settlement_payment_no`，以“本笔”返回成功。Payment 侧因此 `markPaidDirect` 返回 nil、任务 `DONE`、不退款。违反 AC-41 第三条（CAS 唯一胜者、非胜者必须退款）与 AC-45（重读权威状态，只有生效支付就是本 `payment_no` 才可幂等成功）。

## 1. 审查方法与独立复跑

先独立读宪法 v4.1.0、`AGENTS.md` v4.2.0、`review-task.md` v1.4.0、SPEC-0002 AC-41/AC-45/INV-46、ADR-0007 §2.3/§2.4/§4.1/§4.4/§5.1/§5.4，再读作者 plan/tasks/evidence；作者自述只作输入。复跑按任务书命令（同一 `mysql-unicorn`，顺序执行，避免两个包共用 schema）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41_rev?parseTime=true' \
  go test -race ./internal/services/payment -run 'TestAC41' -count=1 -v
# --- PASS: TestAC41DuplicateCaptureIsRefundedAsDup (0.28s)
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41_rev_order?parseTime=true' \
  go test -race ./internal/services/order -run 'TestAC41' -count=1 -v
# --- PASS: TestAC41SecondPaymentCarriesDuplicateCode (0.67s)
```

回归/证据核对：

```bash
# payment 全包（作者证据 74/74 的独立复跑）
TEST_MYSQL_DSN='.../mall_ac41_rev_payfull?parseTime=true' go test -race ./internal/services/payment -count=1
# ok gin-kratos-gorm/internal/services/payment 12.619s
# AC-39 / AC-41（正常首笔/金额不符回归）
TEST_MYSQL_DSN='.../mall_ac41_rev_ord2?parseTime=true' \
  go test -race ./internal/services/order -run 'TestAC39|TestAC41' -count=1 -v
# PASS TestAC39MarkPaidRequiresExactAmount / TestAC39TccMarkPaidRequiresExactAmount
# PASS TestAC41SecondPaymentCarriesDuplicateCode
# order 全包（作者 order-race.txt 的独立复跑）
TEST_MYSQL_DSN='.../mall_ac41_rev_ordfull?parseTime=true' go test -race ./internal/services/order -count=1
# ok gin-kratos-gorm/internal/services/order 328.261s
```

- 三个 blocker 均以 `go test -overlay` 在 `.tmp/repro` 的临时副本上复现，未改仓库代码/测试/迁移/配置（复现要点见 §3 各条）。
- `gofmt -l` 对 diff 内 7 个 `.go` 文件无输出；`git diff --check` 无输出。
- `git diff 760e3fc..64cd040 --name-status` 只含 Order/Payment 代码+测试+`docs/implementation/PAY-AC41-01/**`+`docs/review-tracking.md`，无 Spec/ADR/迁移/proto/其他服务（越界检查通过）。

## 2. 模型（变更 + 相邻）

| 事实/状态 | 所有者 | 触发 | 迁移/后置 | 权威 | 结论 |
|---|---|---|---|---|---|
| `orders.settlement_payment_no` | Order | 串行第二支付 | 保持首个；冲突 message 含 `DUPLICATE_PAYMENT` | AC-41；ERRCODE-CLOSE-01 | `status=PAID` 通过；`PAID` 为空、`ALLOCATED+`、CAS 非胜者见 B1/B2/B3 |
| `orders.status`（`PENDING_PAYMENT→PAID` CAS） | Order | 并发双捕获 | 唯一胜者；非胜者必须退款 | AC-41 第三条；AC-45 | **B3：直接路径 CAS=0 返回成功** |
| `refunds`（支付级） | Payment | 非生效 worker | `pay:<no>:dup`、`payment dup`、`non_effective_capture=true`、净额 | ADR §5.1/§5.4 | 正常 `PAID` 通过；空身份在 B1 被误退 |
| `payment_duplicate_captures` | Payment | dup/mismatch 退款前 | `PENDING→REFUNDED`；PK `payment_no`、UK `refund_id` | ADR §4.1 | 正常路径通过；B1 会为非生效/生效不定的捕获写账本 |
| `payment_settlement_tasks` | Payment | worker | dup/cancel/mismatch 成功即 `DONE`；否则退避 | ADR §2.4 | B2 直接路径走 `FAILED_PERMANENT`，未退款 |
| `payment.refunded` 事件 | Payment | `Refund` | `non_effective_capture=true`、`refund_id` | ADR §4.2 | 通过（测试断言 outbox） |
| 历史 `PAID` 且 `settlement_payment_no=''` | Order（legacy 解析） | 回调重放/worker | 先以 Payment 事实解析；0/多候选入队 | ADR §4.1/§4.4；INV-46 | **B1：Payment 直接以 dup 退款，跳过解析** |

**矛盾清单**：

1. `payment/tcc.go:50-56` 识别 `PAID/ALLOCATED/SHIPPED/COMPLETED/PARTIALLY_REFUNDED/REFUNDED`，`payment/settlement.go:189-196` 只识别 `PAID/CANCELLED`；同一重复捕获在 TCC 启用/回退两种配置下资金结果不同（B2）。
2. `payment/tcc.go:53` 用 `!= in.PaymentNo` 判“他人”，`payment/settlement.go:190` 用 `!= ""` 先排除空身份；同一空身份在两条路径下一条退款、一条不退款（B1）。
3. `order/service.go:614-620` 串行 `PAID` 冲突返回 `DUPLICATE_PAYMENT`，`order/service.go:733-750` CAS=0 重读 `PAID` 却不比较 `settlement_payment_no` 直接成功；同是第二支付，串行/并发信号相反（B3）。
4. Order 的 `DUPLICATE_PAYMENT` 只在 `status==PAID` 分支（`order/service.go:615-620`、`order/tcc.go:72-77`）；AC-41 第一条对第二捕获不限定订单状态（B2）。
5. AC-41 第二条“同 `payment_no` 重放不退款”在 `settlement_payment_no` 非空时成立，空身份时被 B1 破坏。

## 3. Blockers

### B1 — 历史 `PAID` 空身份被当成“他人结清”全额退款（资金，默认 TCC 路径）

**违反**：AC-41 第二条（`WHEN 同一 payment_no 的回调重复到达 → 幂等成功，不退款`）；ADR-0007 §4.1（历史 `PAID` 单可为空，按 §4.4 解析）/§4.4/§5.1（`pay:<no>:dup` 只用于非生效捕获）；INV-46（`PAID` 且生效支付为空的订单必须先以 Payment 事实解析；0/多候选进 `legacy_payment_resolution`，不得猜测）。

**代码**：

- `internal/services/payment/tcc.go:47-56` 新增早返回：`PAID/ALLOCATED/...` 下 `order.GetSettlementPaymentNo() != in.PaymentNo` 即 `refundNonEffective(..., "dup")`。当订单是历史 `PAID` 且 `settlement_payment_no=''` 时，`'' != in.PaymentNo` 恒真 → 对**本笔**捕获全额退款并写 `payment_duplicate_captures`。
- 对照 `internal/services/payment/settlement.go:190`：同一语义的 `handleSettlementFailure` 先要求 `SettlementPaymentNo != ""`，说明“空身份不等于他人”的边界在另一条路径已被识别。
- `Order.GetOrder`（`internal/services/order/service.go:334-350`）只读订单，不触发 `legacy_resolution.go:43` 的解析；所以 Payment 看到的仍是空身份。
- 历史空身份是 ADR 明确允许的状态（`migrations/order/0016_settlement_admission.sql:3` 默认 `''`；`legacy_payment_resolution` 表；`MarkPaid` 注释称其为 historical-order bug）。

**可达性**：历史 `PAID` 空身份订单 + 同一 `payment_no` 的回调重放（`Callback` 在 `payment/service.go:250-345` 对重复 `event_id` 仍会再次执行 `markPaidTCC`，见 `:334-344`）；生产默认 `PAYMENT_TCC_ENABLED=true`（`cmd/payment/providers.go:96`），因此走新增的 TCC 早返回。唯一候选时本笔是生效支付；0/多候选时应入队——两种情况下按 `dup` 全额退款都是错的。

**相邻影响**：退款后该 intent 变 `REFUNDED` 且被写进 `payment_duplicate_captures`（非生效），`GetPaymentByOrder`（`payment/service.go:208-219`）会把它从订单级 captured 排除；若本笔实际是唯一生效支付，订单级 captured 从 1000 变成 0。

**复现**（overlay 在 `internal/services/payment` 包；seed `PAID` + `settlement_payment_no=''` 的订单、同一 `payment_no` 的 `SUCCEEDED/1000` intent，启用 TCC 后调 `markPaidTCC`）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41_rev_pay1?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-payment.json ./internal/services/payment \
  -run 'TestReproAC41LegacyPaidEmptyReplayRefunds' -count=1 -v
# --- FAIL: same payment_no replay on legacy PAID (settlement_payment_no='') refunded 1 row(s);
#     AC-41 requires idempotent success, no refund (resolve per ADR 4.4/INV-46)
```

**测试真实性/缺口**：作者 `TestAC41DuplicateCaptureIsRefundedAsDup`（`internal/services/payment/ac41_dup_test.go:15-83`）用 `SettlementPaymentNo: "PAY-AC41-A"` 且 `New(db, port, "", nil)`（TCC 关闭），既没覆盖空身份，也没覆盖新增的 `tcc.go:50-56` 分支（evidence 已声明“TCC 启用路径未单独覆盖”）。该缺口不是单纯未覆盖，而是新分支对允许状态产生错误退款。

### B2 — 订单已推进到 `ALLOCATED+` 的第二支付：不退款、不 `DONE`、无 `DUPLICATE_PAYMENT`（资金，直接回退路径）

**违反**：AC-41 第一条（第二捕获 → 保持唯一生效支付、非生效捕获全额退款、返回 `DUPLICATE_PAYMENT`）；ADR-0007 §2.3（第二个 `payment_no` → 非生效捕获支付级退款）/§2.4（`DUPLICATE_PAYMENT` → 任务 `DONE` + 支付级退款）；AC-45（`PAID` 且生效支付不是本 `payment_no` → 不得触发副作用并退款）。

**代码**：

- `internal/services/payment/settlement.go:181-197` `handleSettlementFailure` 只处理 `PAID`（且 `settlement_payment_no != ""`）与 `CANCELLED`；`ALLOCATED/SHIPPED/COMPLETED/PARTIALLY_REFUNDED/REFUNDED` 落到 `default` → `(false, nil)`。
- `internal/services/payment/tcc.go:102-124` `markPaidDirect`：`MarkPaid` 返回错误后只重读 `mismatch`/`CANCELLED/CLOSED`；其余错误返回 `mapOrderError`，由 `runSettlementOnce`（`settlement.go:157-168`）交给 `handleSettlementFailure`；后者不识别上述状态 → `releaseSettlementTask` 重试 → `attempts >= 10` 时 `FAILED_PERMANENT`，全程零退款。
- Order 侧 `DUPLICATE_PAYMENT` 只在 `status==PAID` 分支（`internal/services/order/service.go:615-620`、`internal/services/order/tcc.go:72-77`）；`ALLOCATED+` 走 `service.go:622-623`/`tcc.go:79-81` 的通用 `order cannot be paid in status ...`，无该 code（ERRCODE-CLOSE-01 要求 message 承载）。
- 同一输入在 TCC 启用时由 `payment/tcc.go:50-56` 退款，TCC 关闭时由本节路径不退款；`PAYMENT_TCC_ENABLED=false` 是仓库声明的回退路径（`cmd/payment/providers.go:96`；`docs/dtm.md:14,61`；`docs/services/payment.md:85,157`）。

**可达性**：`orders.status` 在 `shop.shipment.created.v1` 消费后由 `PAID` 推进到 `ALLOCATED`（`internal/services/order/consumer.go:58`、`:94-136`、`:197`）；第二笔捕获的 `payment_settlement_tasks` 在 worker 停机/积压或第二次支付发生在运单创建之后时才被处理，此时订单已 `ALLOCATED+`。第二 intent 需在订单仍 `PENDING_PAYMENT` 时创建（`payment/service.go:113-115`），但支付/结算可在订单推进后到达。

**复现**（overlay 在 `internal/services/payment` 包；order 返回 `ALLOCATED` + `settlement_payment_no=PAY-A`，TCC 关闭，跑 10 次 `runSettlementOnce`）：

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41_rev_pay1?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-payment.json ./internal/services/payment \
  -run 'TestReproAC41DirectAllocatedDuplicateNotRefunded' -count=1 -v
# --- FAIL: direct fallback: duplicate capture on ALLOCATED order not refunded
#     (task=FAILED_PERMANENT, refunds=0); AC-41 requires the non-effective capture refunded
```

Order 信号复现（overlay 在 `internal/services/order` 包；把已 seed 的 `PAID` 订单改成 `ALLOCATED` 后调 `MarkPaid`/`TccConfirmMarkPaid`）：

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41_rev_ord3?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-order.json ./internal/services/order \
  -run 'TestReproAC41SecondPaymentOnAllocatedLacksDuplicateCode' -count=1 -v
# --- FAIL: MarkPaid second payment on ALLOCATED = FAILED_PRECONDITION:
#     order cannot be paid in status ALLOCATED, want DUPLICATE_PAYMENT
```

### B3 — 并发 CAS 非胜者被当作幂等成功，不退款（资金，直接回退路径）

**违反**：AC-41 第三条（`IF 多个捕获并发 → PENDING_PAYMENT→PAID CAS 唯一胜者决定生效支付；非胜者必须退款`）；AC-45（结算时订单已不是 `PENDING_PAYMENT` 必须重读权威状态裁决；只有 `PAID` 且生效支付就是本 `payment_no` 才幂等成功，否则不得触发副作用并退款）。

**代码**：

- `internal/services/order/service.go:726-750`：CAS 后重读 `updated`；`:733` 只判断 `updated.Status != statusPaid`，`:747-750` 对 `status==PAID` 直接 `replyFor` 成功。`paid` 只影响 `afterPaid`，不参与“本笔是否生效”的裁决；没有比较 `updated.SettlementPaymentNo == paymentNo`。
- 串行场景的守卫在 `:614-620`（读时已 `PAID` → 冲突）；并发场景下该守卫在初始读取时看到 `PENDING_PAYMENT`，CAS 落败后重读 `PAID`，于是绕过守卫返回成功。
- Payment 侧 `internal/services/payment/tcc.go:109-112` 见 `nil` error 直接返回 nil；`internal/services/payment/settlement.go:169-173` 将任务置 `DONE`，不退款。
- 对照 `internal/services/order/tcc.go:145-151`：TCC confirm CAS=0 时会比较 `SettlementPaymentNo == paymentNo`，不同则返回 Conflict（随后 `handleSettlementFailure` 仍能退款）；直接 `MarkPaid` 缺同一裁决。

**可达性**：两个不同 `payment_no` 的回调/worker 实例并发结算同一订单；两者都可能先读到 `PENDING_PAYMENT`，`Confirm`/`checkOrderReady` 之间胜者先提交 `PAID`，落败者在 `freezeAllocationTx`（`internal/services/order/allocation_validation.go:373-386`）CAS 0 后走到上述分支。这正是 AC-41 第三条描述的场景。

**复现**（overlay 在 `internal/services/order` 包；fake inventory 在 `Confirm` 内把订单写成 `PAID/PAY-A`，确定性模拟“胜者在 CAS 前提交”；再调 `MarkPaid(PAY-B)`）：

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac41_rev_ord3?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-order.json ./internal/services/order \
  -run 'TestReproAC41ConcurrentLoserTreatedAsSuccess' -count=1 -v
# --- FAIL: CAS loser MarkPaid(PAY-B) returned success (status=PAID, settlement=PAY-A);
#     AC-41/AC-45 require a duplicate conflict so the capture is refunded
```

**测试真实性/缺口**：`TestConcurrentMarkPaidFreezesOnce`（`internal/services/order/settlement_integration_test.go:824-870`）只用同一个 `payment_no`，不覆盖不同 `payment_no` 的 CAS 落败者；作者 evidence 把“并发由 Order CAS 决定胜者”列为已知限制，但 CAS 只决定胜者，没有让落败者退款——这是实际缺陷，不是可接受限制。

**相邻影响**：落败者既不退款也不写 `payment_duplicate_captures`；`GetPaymentByOrder`（`payment/service.go:208-219`）会把两笔捕获都计入订单级 captured（1000+1000=2000），污染售后/准入读取的订单级金额。

## 4. 通过的检查（不构成 PASS 依据）

- **串行第二支付（`PAID`）**：`order/service.go:615-620`/`order/tcc.go:72-77` 返回 `DUPLICATE_PAYMENT` + details，DB 保持首个 `settlement_payment_no`；作者测试与本次复跑均 PASS。
- **dup 退款身份/账本/任务**：`payment/settlement.go:199-227` 以 `pay:<no>:dup`、`payment dup`、`non_effective_capture=true` 调 `Refund`；`payment_duplicate_captures` `PENDING→REFUNDED`；`refundNonEffective` 成功后任务 `DONE`；作者 `TestAC41DuplicateCaptureIsRefundedAsDup` 断言 refunds/outbox/ledger/task/订单聚合，均为代码产出而非自写值。
- **同 `payment_no` 串行重放（`PAID` 且 `settlement_payment_no` 非空）**：两条路径均 nil/幂等成功，不退款。
- **AC-39 mismatch 不变**：`reason == "dup" || reason == "mismatch"` 的账本条件、mismatch 的 `pay:<no>:mismatch`/`payment mismatch` 未改；payment 全包与 AC-39 测试 PASS。
- **`payment_duplicate_captures` 键冲突**：PK `payment_no`、UK `refund_id`（`migrations/payment/0011_settlement_tasks.sql:22-35`）；`INSERT ... ON DUPLICATE KEY UPDATE refund_id = refund_id` 在正常 dup/mismatch 互斥流程内无冲突。
- **范围**：只改 Order/Payment 代码+测试+docs；无 Spec/ADR/迁移/proto/其他服务；`gofmt`/`git diff --check` 干净。
- **证据核对**：作者 `payment-race.txt` 74 RUN/0 FAIL，与本次 payment 全包 PASS 一致；`order-race.txt` 与本次 order 全包 PASS 一致；evidence:11、台账均写 AC-41 仍 `未验证`，未冒充 AC-VERIFIED。

## 5. 非阻断观察（记录，不作为 PASS 依据）

1. **N1 evidence 未绑定 SHA**：`docs/implementation/PAY-AC41-01/evidence/evidence.md:10` 的 `head` 仍是“本提交”；R3 证据应绑定 `64cd040`。日志本身与本次复跑一致。
2. **N2 fake 的错误码与生产不同**：作者在 `internal/services/payment/t5_ac43_test.go:36-38` 的 fake 返回 `FailedPrecondition`；生产 `MarkPaid` 的 `apperr.Conflict` 经 `apperr.GRPC` 映射为 `AlreadyExists`（`internal/platform/apperr/apperr.go:122`），而 `mapOrderError`（`internal/services/payment/tcc.go:126-137`）没有 `AlreadyExists` 分支，会落到 `Internal`。对 worker 的退款裁决无影响（任何 error 都进 `handleSettlementFailure`），但 Payment 回调对渠道的错误码/`DUPLICATE_PAYMENT` 文本不可依赖；建议硬化（补 `AlreadyExists`/message 解析断言）。
3. **N3 TCC 早返回是默认生产路径，却无作者测试**：`payment/tcc.go:50-56` 只有本次 overlay 复现覆盖；正常 `PAID`+他笔的 dup 退款也没有 TCC 路径断言。evidence 已声明“未单独覆盖”，但该路径正是默认 `PAYMENT_TCC_ENABLED=true`。
4. **N4 `tasks.md` T1–T5 仍 `[ ]`**：属执行进度，不是状态；收口时勾选即可，不阻断。
5. **N5 `refundNonEffective` 账本更新吞错**：`payment/settlement.go:224-226` 的 `UPDATE ... state='REFUNDED'` 用 `_, _ =` 忽略错误；退款成功但账本停在 `PENDING` 时任务仍 `DONE`，属对账可观测性缺口（不改变资金）。
6. **N6 账本 `ON DUPLICATE KEY UPDATE refund_id = refund_id`**：若同一 `payment_no` 已存在旧 `pay:<no>:duplicate` 行，退款用新 key 而账本保留旧 `refund_id`；evidence 声明 UAT 无存量，正常流程 dup/mismatch 互斥，不阻断。
7. **N7 AC-41 “返回 DUPLICATE_PAYMENT” 的可观测性**：TCC 启用时 `markPaidTCC` 退款后返回 nil，回调侧不携带该 code；直接路径的生产 `mapOrderError` 也可能把 `AlreadyExists` 变成 `Internal`。属 `ERRCODE-CLOSE-01`/观测边界，不作为本轮独立 blocker，但应在 B1–B3 修复时一并核对。
8. **N8 evidence 的“并发由 Order CAS 覆盖”表述**：CAS 只决定胜者；直接路径落败者仍返回成功（B3），因此该表述不成立，应改为实际缺陷/修复项。

## 6. 未覆盖 / 审查边界

- **TCC 启用下 Payment→DTM→Order 的真实端到端**：本次 B1 只命中 `markPaidTCC` 的新增早返回分支（未调用 DTM）；TCC 调用成功/失败/Confirm 竞争的真实链路未跑。
- **真实双 goroutine 的 Order CAS 竞态**：B3 用 fake inventory 在 `Confirm` 内确定性写入胜者状态，走的是真实 CAS=0 代码路径，但不是两个真实并发调用；并发时序本身未压测。
- **`legacy_payment_resolution` 0/多候选队列**：B1 只验证“唯一候选/本笔生效”被误退；0/多候选应入队的路径未执行。
- **渠道回调 ack/`ERRCODE-CLOSE-01` 映射**；**`CLOSED` 变体**；**跨实例 worker 并发**；**非生效账本与订单级聚合的更多混合场景**（本次只核对了作者测试的 0/0 断言）。
- AC-41 仍 `未验证`；本报告不写 AC 状态、不批准合入/Release。

## 7. 结论与下一步

**FAIL（round 1/2；3 blocker）。** B1/B2/B3 均为重复支付资金路径的实际缺陷，不是“可以更好”：

1. B1：历史 `PAID` 空身份 + 同 `payment_no` 重放 → 全额退款（AC-41 第二条、INV-46）。
2. B2：`ALLOCATED+` 的第二支付在直接回退路径不退款、任务 `FAILED_PERMANENT`，且无 `DUPLICATE_PAYMENT`（AC-41 第一条、ADR §2.3/§2.4）。
3. B3：并发 CAS 落败者被当幂等成功，不退款（AC-41 第三条、AC-45）。

作者需在 plan 允许路径内修 B1–B3，并重跑受影响状态（`PAID` 空身份、`ALLOCATED+`、TCC 开/关、并发 CAS=0、正常首笔、AC-39 mismatch/cancel）后提交绑定新 HEAD 的证据；不得用局部补丁绕过。按 `review-task.md` §6，下一轮由独立审查者复验 blocker + 受影响相邻状态。**release_status: NOT RELEASE；AC-41 仍 `未验证`；合入/Release 由人类决定。**
