# PAY-AC41-STATUS-01 — AC-41 验收状态同步（doc-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC41-STATUS-01` |
| 级别 / 阶段 / 风险层 | 实现变更（doc-only 状态同步）/ 代码（验收表）/ **R2**（审查者不升级） |
| 任务书 base..head | `4cecd86..工作树`（HEAD `4cecd86eeb379ff95007fbc1d4785bf15fc12b76`；本 change 仅 docs，未提交） |
| Actor / Reviewed-by | `lead`（作者；未参与本次状态判定）/ `reviewer-ac41-status`（独立；未参与写作） |
| Spec / ADR | `specs/0002-payment-settlement-admission/spec.md` AC-41；`docs/adr/0007-payment-settlement-admission.md` §4.1/§5.1 |
| 结论 | **AC-41 `未验证 -> 有引用`**；不升级 `已验证`；`release_status: NOT RELEASE` |
| 改动范围 | 仅 `spec.md` §15.1 AC-41 行（状态/证据/审查者）+ 本 evidence + 台账；未改 AC/INV 正文、其他 AC、代码、测试 |

## 1. 判定

**结论：`有引用`，不是 `已验证`，也不是“保持未验证”。**

- **满足 `有引用`**：AC-41 三个 clause 均已有可复跑、经独立审查的测试证据（见 §2），且这些测试在已提交 HEAD `4cecd86` 上由本审查者复跑通过（见 §3）。证据不是作者自述：测试直接断言 ADR 身份 `pay:<payment_no>:dup`、`non_effective_capture`、账本状态、任务状态、订单级聚合、`DUPLICATE_PAYMENT` 与 CAS 唯一胜者。
- **不满足 `已验证`**：不是“三个 clause 的全部关键分支均有断言”。至少以下分支没有断言或没有当前 HEAD 的端到端证据：并发捕获**败者的退款执行（Payment 侧）**、**全额退款金额**的显式断言、`refund_state=FULL`（`REFUNDED`）或 `REFUNDING` 时 `DUPLICATE_PAYMENT` 信号（N1）、TCC 并发 CAS 落败与真实 DTM/NATS 端到端。逐项见 §5。
- **不能“保持未验证”**：既有证据已具备可复跑、已审、当前 HEAD 通过三个条件；若仍标 `未验证`，验收表会低估实际覆盖。`未验证` 的旧值来自 T5.0 迁移，不是对当前证据的裁决。

> 不得把本判决当作 AC-41 全量验收或 Release；`有引用` 只表示“至少一个关键分支有可复跑已审证据，但仍有未覆盖分支”。`SCOPED-PASS` 也不是全量。

## 2. 逐 clause 覆盖（当前 HEAD 代码 + 已提交测试）

测试位置均指当前 HEAD `4cecd86` 的工作树；AC-41 测试文件在 `22f49be` 定型，`ac44_test.go` 在 `84cfba1`（PAY-FB-01）增强；`git log` 已核对。

### Clause 1：第二个成功捕获（不同 `payment_no`、金额正确）

| 关键分支 | 断言（文件:行） | 覆盖 |
|---|---|---|
| 订单已 `PAID`，第二支付被拒，生效支付保持首个 | `internal/services/order/ac41_duplicate_test.go:15` `TestAC41SecondPaymentCarriesDuplicateCode`：`:21` 错误含 `DUPLICATE_PAYMENT`；`:25` `settlement_payment_no` 仍为 `PAY-AC41-A`；`:31` `TccConfirmMarkPaid` 第二支付同样被拒 | 有 |
| 订单已 `ALLOCATED`（已结清族），第二支付被拒；本笔重放幂等成功 | `internal/services/order/ac41_duplicate_test.go:38` `TestAC41SecondPaymentOnAllocatedCarriesDuplicateCode`：`:46` 他笔 `DUPLICATE_PAYMENT`；`:49` 本笔成功 | 有 |
| Payment 对非生效捕获退款身份与事实 | `internal/services/payment/ac41_dup_test.go:15` `TestAC41DuplicateCaptureIsRefundedAsDup`：`:43` `pay:PAY-AC41-B:dup` / `payment dup`；`:47-60` `payment.refunded` 且 `non_effective_capture=true`；`:62` 账本 `REFUNDED`；`:69` 任务 `DONE`；`:76-82` `GetPaymentByOrder=0/0` | 有 |
| `ALLOCATED` 直接回退路径的第二捕获退款 | `internal/services/payment/ac41_dup_test.go:109` `TestAC41AllocatedDuplicateRefunded`：`:132` dup key；`:139` 任务 `DONE` | 有 |
| “全额”退款金额 | 同一测试只断言 key/reason/账本/任务/聚合，未直接断言 `refunds.amount_cent == captured_cent`；运行日志显示 `amount_cent=1000`（捕获 seed 1000），但日志不是断言 | **缺** |
| INV-37 订单投影 | Payment 侧聚合 `0/0` 已断言（`:76-82`）；Order 侧 `payment.refunded` 的 `non_effective_capture` 不累加订单退款由 AC-53 证据 `internal/services/order/refund_consumer_integration_test.go:169` `TestPaymentRefundedIgnoresNonEffectiveCapture` 覆盖（`:198-204`），但不在 AC-41 自己的测试内 | 部分/跨 AC |

### Clause 2：同一 `payment_no` 回调重复到达

| 关键分支 | 断言（文件:行） | 覆盖 |
|---|---|---|
| 同一 `(channel,event_id)` 重复 + 同 `payment_no` 新 event：幂等成功、不退款、无重复副作用 | `internal/services/payment/ac44_test.go:14` `TestAC44DuplicateCallbackSingleEffect`：`:25-37` 三次 Callback 均无 error；`:50-53` intents/tasks/`payment.succeeded` 各 1、refunds 0；`:56-59` `payment_callbacks=2`（重复 event 未二次入库）；`:63` `MarkPaid=3`（每次 accepted callback 的 post-tx 幂等重跑，无额外扇出） | 有 |
| legacy `PAID` 且 `settlement_payment_no=''` 的同笔重放不退款 | `internal/services/payment/ac41_dup_test.go:88` `TestAC41LegacyPaidEmptySettlementReplayNotRefunded`：`:98-104` refunds 0 | 有 |

> `ac44_test.go` 是 AC-44 的主证据，但它直接断言了 AC-41 第二 clause 的行为；本状态同步只把它作为 AC-41 clause 2 的可复跑已审证据引用，不把 AC-44 整条标为已验证。

### Clause 3：多个捕获并发

| 关键分支 | 断言（文件:行） | 覆盖 |
|---|---|---|
| `PENDING_PAYMENT -> PAID` CAS 唯一胜者；败者得到 `DUPLICATE_PAYMENT`；`settlement_payment_no` 为胜者之一 | `internal/services/order/ac41_duplicate_test.go:57` `TestAC41ConcurrentMarkPaidLoserGetsDuplicateCode`：`:73-86` 1 成功/1 duplicate；`:87-93` `settlement_payment_no` 为两笔之一 | 有 |
| **非胜者必须退款（Payment 侧执行）** | 无 AC-41 并发端到端断言。Order 测试只证明败者拿到 `DUPLICATE_PAYMENT`；Payment 的 dup 退款由 `ac41_dup_test.go:15`/`:109` 的**串行**第二支付路径覆盖，未把“并发败者 -> Payment 退款”串起来 | **缺** |
| TCC 并发 CAS 败者 | 作者并发测试只覆盖 `MarkPaid`（direct）；`TccConfirmMarkPaid` 只有串行第二支付断言（`ac41_duplicate_test.go:31`），无真实双 goroutine TCC CAS 落败 | **缺** |
| 跨实例 worker 争用 | 未覆盖 | **缺** |

代码侧核对（HEAD `4cecd86`）：`internal/services/payment/settlement.go:208-226` 的 `handleSettlementFailure` 对 `settledByAnotherPayment` 调用 `refundNonEffective(..., "dup")`；`:228-257` 写 `pay:<no>:dup`、`non_effective_capture` 并置账本 `REFUNDED`；`:262-270` 的已结清状态集合为 `PAID/ALLOCATED/SHIPPED/COMPLETED/PARTIALLY_REFUNDED/REFUNDED` 且要求 `settlement_payment_no != ""`。`internal/services/payment/tcc.go:54` 在 TCC 早返回路径做同样的 dup 判定。`internal/services/order/service.go:663,670,797` 与 `internal/services/order/tcc.go:76,83,160` 返回 `DUPLICATE_PAYMENT`。这些代码路径与测试一致；但代码存在不等于分支被断言。

## 3. 独立复跑（HEAD `4cecd86`）

环境（按任务书，包间串行；只读）：

```bash
export PATH="$PWD/.tmp/bin:$PATH" GOCACHE="$PWD/.tmp/gocache" GOTMPDIR="$PWD/.tmp/gotmp" \
  GOMODCACHE="$PWD/.tmp/modcache" GOPATH="$PWD/.tmp/gopath" \
  GOLANGCI_LINT_CACHE="$PWD/.tmp/golangci-cache" GOSUMDB=sum.golang.org \
  GOTOOLCHAIN=go1.27.4 GOFLAGS=-mod=readonly GOPROXY=off
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'
```

| # | 命令 | 结果 | 原始日志 |
|---|---|---|---|
| 1 | `go test -p 1 ./internal/services/payment -run 'TestAC41' -count=1 -v` | **PASS 3/3**，`ok ... 1.026s`，EXIT 0 | `test-payment-ac41.txt` |
| 2 | `go test -p 1 ./internal/services/order -run 'TestAC41' -count=1 -v` | **PASS 3/3**，`ok ... 2.593s`，EXIT 0 | `test-order-ac41.txt` |
| 3 | `go test -p 1 ./internal/services/payment -run 'TestAC44' -count=1 -v` | **PASS 1/1**，`ok ... 0.516s`，EXIT 0 | `test-payment-ac44.txt` |
| 4（附加） | `go test -race -p 1 ./internal/services/payment -run 'TestAC41' -count=1 -v` | **PASS 3/3**，`ok ... 2.077s`，EXIT 0 | `test-payment-ac41-race.txt` |
| 5（附加） | `go test -race -p 1 ./internal/services/order -run 'TestAC41' -count=1 -v` | **PASS 3/3**，`ok ... 3.463s`，EXIT 0 | `test-order-ac41-race.txt` |
| 6（附加） | `go test -race -p 1 ./internal/services/payment -run 'TestAC44' -count=1 -v` | **PASS 1/1**，`ok ... 1.551s`，EXIT 0 | `test-payment-ac44-race.txt` |

说明：

- 聚焦运行没有 `SKIP`；NATS 未设置，本次 AC-41/AC-44 用例不依赖 NATS；Redis 不适用（任务书已说明）。
- **只跑聚焦集合，不声称全包**；`-race` 是额外复跑，不替代全包/跨服务证据。
- 复跑前 `git status --porcelain` 为空（工作树干净）；随后只新增本 evidence 目录。
- HEAD `4cecd86` 与上次 AC-41 审查 HEAD `22f49be` 不同：`payment/settlement.go`、`payment/tcc.go`、`order/service.go`、`order/tcc.go` 在两者之间有 AC-47/超时等改动（见 `git diff 22f49be..HEAD`）。因此上次审查只能作为“已审证据/缺口清单”，**不能作为当前 HEAD 的绑定**；当前绑定以本节复跑 + §2 代码核对为准。

## 4. 已有的独立审查

- `docs/implementation/PAY-AC41-01/evidence/review.md`（`reviewer-pay-ac41-01`，独立 R3 code-only）：
  - Round 1 FAIL 3 blocker（B1 legacy 空身份被误退、B2 `ALLOCATED+` 应退未退/无信号、B3 CAS 落败被当成功）。
  - Round 2（HEAD `22f49be`）**SCOPED-PASS，0 blocker，1 residual N1**；B1–B3 经独立 overlay 复现后全部关闭；复跑 payment AC-41 3/3、order AC-41 3/3、payment/order 全包与 `-race`。
  - 该审查明确列出未覆盖：TCC 真实 DTM 端到端、跨实例 worker、`refund_state=FULL`（`REFUNDED`）/`REFUNDING` 的 Order 信号（N1）、legacy 空身份 second capture 依赖 §4.4、渠道 ack/`ERRCODE-CLOSE-01`。
  - 该审查当时**没有**把 AC-41 标为已验证；本状态同步也不把它当作全量验收，只按 §1 的规则把已有分支证据落为 `有引用`。
- 台账 `docs/review-tracking.md` 的 `PAY-AC41-01` 条（2026-11-29）记录了同一 SCOPED-PASS 与 known limitation；本次条目取代其“AC-41 仍 `未验证`”的**状态陈述**，不取代其裁决。

## 5. 未覆盖与“为什么不是已验证”（独立判断）

### 5.1 阻断升级 `已验证`（至少这些缺口存在）

以下缺口不影响本 doc-only 状态同步的“0 blocker”结论；它们是 AC-41 未到 `已验证` 的覆盖/语义缺口，记录为未覆盖（沿用 `PAY-AC41-01` 的 known limitation 口径；人类接受待定）。

| # | 缺口 | 所属 clause | 判断依据 |
|---|---|---|---|
| G1 | **并发捕获败者的退款执行（Payment 侧）无断言** | Clause 3 | Order 只断言败者拿到 `DUPLICATE_PAYMENT`；Payment dup 退款是串行第二支付路径的单元测试。没有“两个 `payment_no` 并发捕获 -> 一个 CAS 胜者 -> 败者 worker 实际退款”的端到端断言。这是 AC-41 第三 clause 的核心后置条件。 |
| G2 | **“全额退款”金额未直接断言** | Clause 1 | `ac41_dup_test.go:15` 未查 `refunds.amount_cent`；运行日志的 `amount_cent=1000` 不是断言。捕获额与退款额相等是“全额”的可判定条件，缺显式断言。 |
| G3 | **`refund_state=FULL`（订单 `REFUNDED`）或 `REFUNDING` 时 Order 返回的不是 `DUPLICATE_PAYMENT`（N1）** | Clause 1 | `internal/services/order/service.go:647-649` 的 `RefundState` guard 先于状态分支返回 `order refund is in progress`；`tcc.go:62-64` 同。Payment 仍由 `settledByAnotherPayment` 退款（无资金影响），但 AC-41 C1 要求返回 `DUPLICATE_PAYMENT`；该状态分支与 AC-41 的字面信号不一致。 |
| G4 | **TCC 并发 CAS 落败 + 真实 DTM/NATS 端到端未覆盖** | Clause 3 / 跨服务 | 只有 direct `MarkPaid` 的双 goroutine 测试；`TccConfirmMarkPaid` 的 CAS 落败/真实 DTM 分支无并发端到端证据。 |
| G5 | **跨实例 worker 争用未覆盖** | Clause 1/3 | `FOR UPDATE SKIP LOCKED` 的多实例争用无证据；单实例 worker 通过不等于多实例。 |

> G1/G2/G3/G4 是主阻断；G5 是恢复/部署边界。任一项都不影响 `有引用` 的成立，但都阻止 `已验证`。

### 5.2 记录但不单独阻断升级

| 缺口 | 判断 |
|---|---|
| **金额不正确按 AC-39** | AC-41 正文 `spec.md:173` 明确“金额不正确的捕获按 AC-39 处理，不按本条处理”；不属于 AC-41 缺口，不阻断 AC-41 状态。 |
| **INV-37 订单投影** | Payment 侧聚合 `0/0` 已断言；Order 侧 `non_effective_capture` 不累加订单退款由 AC-53 的 `TestPaymentRefundedIgnoresNonEffectiveCapture`（`refund_consumer_integration_test.go:169`）覆盖。缺的是“AC-41 测试内直接绑定 Order 投影”，属跨 AC 证据，不是无证据；不单独阻断 `有引用`。 |
| **多 `payment_no` 端到端** | Order 信号、Payment dup 退款、AC-44 回调幂等分别有测试，但没有“两笔真实支付回调 -> 两个 settlement worker -> 退款/唯一生效”的全链路。是组合路径缺口，支持不升级 `已验证`，不单独阻断 `有引用`。 |
| **legacy 空身份 second capture 依赖 §4.4** | 已有 `TestAC41LegacyPaidEmptySettlementReplayNotRefunded` 证明“同笔重放不退款”；second capture 的解析按 ADR §4.4 由 legacy 队列拥有，未在 AC-41 端到端执行。 |
| **NATS/DTM** | TCC 真实 DTM 是跨服务恢复问题（AC-43/AC-45 相邻）；AC-41 的 Order 方法级分支已有串行断言。作为组合缺口记录，不把 NATS 传输本身当作 AC-41 业务缺口。 |

## 6. HEAD 绑定与只读约束

- HEAD：`4cecd86eeb379ff95007fbc1d4785bf15fc12b76`（`2026-12-01T07:53:17+08:00`，`docs(sec): SEC-DEPS-01 - rebind static evidence at a60ee62 (N3)`）。
- 复跑前工作树干净；本 change 仅新增 `docs/implementation/PAY-AC41-STATUS-01/**`，修改 `specs/0002-payment-settlement-admission/spec.md` §15.1 的 AC-41 行与 `docs/review-tracking.md` 顶部台账。
- 未改代码、测试、迁移、proto、AC/INV 正文或其他 AC；未提交 git；`release_status: NOT RELEASE`。
- AC-41 不在 §15.2（§15.2 仅 SPEC-0001 baseline AC），因此未动 §15.2；§15.3 延期清单未改（AC-41 的 owner/expiry 行保持原样）。
