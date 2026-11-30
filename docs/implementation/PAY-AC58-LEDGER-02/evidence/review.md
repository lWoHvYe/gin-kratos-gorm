# PAY-AC58-LEDGER-02 — 独立 R3 代码审查

> Round 2 修复验证见 §9（HEAD `699eb11` / code `b412b8b`；**SCOPED-PASS**，B1/B2 均关闭）。

## 0. 任务书字段（作者填写，未增删）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-02` |
| 级别 | 实现变更 |
| Spec/ADR | `specs/0002-payment-settlement-admission/spec.md`；`docs/adr/0007-payment-settlement-admission.md` §5.1/§5.2 |
| 声称受影响的其他 Spec 的 AC | 无 |
| base / head | `faf827b` / `07b3725`（代码 `c819573`；`c819573..07b3725` 为 evidence/docs） |
| 阶段 | 代码 |
| 风险层 | R3（作者声明；审查者不升级） |
| 审查者 | `reviewer-ledger-02`（独立实例；未参与写作） |
| 审查时仓库 HEAD | `07b3725`（代码与 `c819573` 相同） |
| 裁决 | **FAIL（2 blocker；6 非阻断注记）** |
| release_status | **NOT RELEASE**；AC-55/AC-58 仍 `有引用`（本轮不升级） |

## 1. 裁决摘要

- **空 source 入口拒绝本身可用**：`AdmitRefund` 在任何订单/准入/账本/outbox 写入之前返回 `InvalidArgument`；`upsertRefundApplicationTx`/`refundReleaseSource` 的默认已去除；O19/REVIEW 不写 application 行未变；AfterSales/TCC/zero/legacy 仓内生产调用方均显式传 source；`go test -race -p 1 ./internal/services/order`、integration/aftersales 相关用例均通过。
- **但这条行为与已接受的 T1.4b2 design Rev 1.3 §4.1 的“普通售后 `aftersale`（空串兼容）”冲突；plan/evidence 称该兼容“仅存在于已 withdrawn 的 addendum”，与文档事实不符**（该 design 正是 ADR-0007 指定的 addendum 取代文本）。这是行为/权威层面 blocker（B2）。
- **金额低额（`event.AmountCent < amount_cent`）路径不可达**：`settlePaymentRefundLedgerTx` 在 `commitment RESERVED` 分支先要求 `commitment.amount_cent == event.AmountCent`；真实首笔 Payment 事实低于准入额时在到达新比对之前就失败回滚。新增测试用人为 `commitment SETTLED + application PENDING + order.refunded=0` 的不可达状态制造绿灯，不能证明 plan/evidence 声称的“低准入额 DONE + 订单投影实际金额”。这是本次变更核心目标的 blocker（B1）。
- 风险层维持 R3；未发现新的 schema/迁移/跨服务协议变更；未发现 O19、TCC/零元 writer、等额 DONE 路径回归。

## 2. 独立模型（变更 + 相邻）

| # | 状态/对象 | 所有者 | 迁移/触发 | 后置条件（批准文本） | 代码核对 | 一致？ |
|---|---|---|---|---|---|---|
| R1 | 准入请求 `source`（无持久态） | Order | `AdmitRefund` 入口 | 空 source → 拒绝，零 admission/commitment/application/outbox | `refund_admission.go:329-331` 在 `findOrder` 前返回 `InvalidArgument`；`upsert...:958-966`、`refund_release.go:35-43` 去默认 | **部分**：代码符合表，但表未覆盖与 design §4.1 的冲突（B2） |
| R2 | `refund_applications` PENDING/PROCESSING | Order | `payment.refunded`（commitment 命中） | 低额 → DONE + `log.Error`；高额 → Failed 回滚；等额 → DONE | 低额分支在 `refund_consumer.go:272-287`，但其入口前 `:180-187` 的 RESERVED 等额校验先失败；只有 SETTLED 才到 `mark...` | **否**：低额不可达（B1）；高额首笔也在 commitment 校验先失败，新增的 application 高额错误只覆盖人为 SETTLED 状态 |
| R3 | `refund_applications` 终态非 DONE | Order（人工） | 重放 `payment.refunded` | 不重写终态，告警 | `refund_consumer.go:248-256` 保持；order 全包测试通过 | 是 |
| R4 | release source 映射（无持久态） | Order | `appendRefundReleaseTx` | 空 source 走 `REFUND_RELEASE_SOURCE_UNSUPPORTED`；四类合法 source 不变 | `refund_release.go:35-43`；`TestRefundReleaseSourceMapping` PASS | 是（但与 B2 的入口行为相关） |
| A1 | `order_refund_commitments` RESERVED→SETTLED | Order | `payment.refunded` | RESERVED 金额须等于 Payment 事实 | `refund_consumer.go:180-198`；与本次低额目标冲突（B1） | **否**（相邻） |
| A2 | `refund_applications.amount_cent`=准入额 | Order | `AdmitRefund` Tx1/Tx2 | 准入额是上限，Payment 不得超 | `refund_admission.go:577,581`；commitment/application 同额 | 是 |
| A3 | AfterSales 实际打款额 | AfterSales | `processRefundTask` | 实际可低于批准 effective（运费 hold/封顶） | `workers.go:681` 准入用 effective；`:569-577` Payment 用计算值，可更低 | 是（正是低额路径的真实来源，但被 A1 拦截） |
| A4 | TCC/零元 writer | Order | 各自路径 | TCC 显式 source/commitment；零元 DONE 无 commitment | `tcc_admission.go:178-181`；`refund_admission.go:683+`；相关测试 PASS | 是 |
| A5 | O19/REVIEW 无 application 行 | Order | REVIEW 分支 | 不写 application | `TestAC50ReviewOrdinaryAfterSaleNoApplicationRow` 在全包 PASS；入口改动不触及 | 是 |

## 3. Blocker

### B1（核心目标未达成 / 假绿）低准入额路径在真实首笔事实不可达

**位置**

- `internal/services/order/refund_consumer.go:180-187`：`commitmentReserved` 分支要求 `commitment.AmountCent == event.AmountCent`，否则 `Failed` 并回滚整事务；只有 `:198-209` 的 `commitmentSettled` 分支才会调用 `markRefundApplicationDoneTx`。
- `internal/services/order/refund_consumer.go:272-287`：新增的 `amountCent < applicationAmount → DONE + log.Error` 分支因此只在 commitment 已经 SETTLED 时才可能执行。
- `internal/services/order/refund_consumer_integration_test.go:384-388`：`TestPaymentRefundedUnderAdmittedAmountClosesApplicationDone` 先 `seedKnownTccCommitment(...)`（RESERVED），再手工 `UPDATE ... SET state=SETTLED`，同时保留 application `PENDING`、订单 `refunded_cent=0`。该状态不是任何合法迁移可达的状态：SETTLED 只能由同一 consumers 事务在把 application 置 DONE 时写入；若此前有一笔 10000 的 Payment 事实，application 应已 DONE。
- `internal/services/order/refund_consumer_integration_test.go:346-349`：over 测试同样以手工 SETTLED + PENDING 构造；evidence `:47` 已承认“RESERVED 路径由既有 commitment 金额校验先拦截”，但 `:42/:55` 对 under 路径仍声称低额 DONE。
- `docs/implementation/PAY-AC58-LEDGER-02/plan.md:32,36`、`evidence/evidence.md:18,42,55`：R2 后置条件与测试范围声称“低准入额 DONE + 订单投影实际金额”；与 HEAD 代码不符。
- 真实来源：`internal/services/aftersales/workers.go:681` 用 `effectiveAmountCent` 作为 `AdmitRefund` 金额，`:569-577` 的 `computeLineRefunds`/`effectiveAmountCent` 封顶会让实际 `refundCent` 更低；`refund_admission.go:577,581` 又把准入额同时写入 commitment 与 application。于是首笔低额 `payment.refunded` 必然撞上 `:181` 的等额校验。

**独立 oracle（临时探针，已删除；不改变仓库）**

在 order 包内用合法首笔前态：application `PENDING/10000`、commitment `RESERVED/10000`、订单 `refunded_cent=0`，发 `AmountCent=9000` 事件：

```text
applyPaymentRefunded(lower-than-admitted first fact) err = FAILED_PRECONDITION: payment refunded amount does not match the reserved commitment
post-state application=PENDING/10000 commitment=RESERVED/10000 order.refunded_cent=0
```

复现方式：在 `TestPaymentRefundedUnderAdmittedAmountClosesApplicationDone` 中去掉 `:385-388` 的手工 SETTLED（保留 RESERVED），或按上述前态新增一个临时探针，运行：

```bash
export PATH="$PWD/.tmp/bin:$PATH"
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache GOPATH=$PWD/.tmp/gopath
export GOSUMDB=off GOFLAGS=-mod=readonly GOPROXY=off
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'
go test ./internal/services/order -run 'TestReviewProbeLowAmountFirstPaymentFact' -count=1 -v
```

**影响**：低额退款仍会在 commitment 校验处失败并回滚；application 不 DONE、订单 `refunded_cent` 不投影（`applyPaymentRefunded` 在 ledger 失败时整事务回滚），与 AC-55 “Payment 事实优先”及 plan R2 后置条件相反。新增 under 测试是**假绿**：它断言的是一个不可达的手工状态。即使未来放开 `:181` 的等额校验，R2 也没有定义低额 DONE 后 commitment 金额如何与 Payment 事实对齐（当前会保留 SETTLED/准入额），账本金额与 Payment 事实不一致。

**不构成修复的项**：`event.AmountCent <= 0`、`applicationAmount <= 0`、`FOR UPDATE`、终态早返回均未解决上述可达性问题；over 分支的“超准入额”错误串同样只在 SETTLED + PENDING 的人为状态下出现，真实 RESERVED 首笔超额的错误来自 commitment 校验（结果仍是 fail-closed，但测试不是它声称的路径）。

### B2（行为/权威）空 source 拒绝与已接受的 T1.4b2 design Rev 1.3 冲突，且证据事实错误

**位置**

- `docs/lead/PAY-SETTLE-01/t1.4b2-design.md:5-7`：`Status: accepted`、`Approved: 2026-11-25`；`:127`：普通售后 `aftersale`（**空串兼容**）。
- `docs/adr/0007-payment-settlement-admission.md:19`：该 addendum 已由 `docs/lead/PAY-SETTLE-01/t1.4b2-design.md` Rev 1.3 取代；design 是现行 B2 source 设计文本，不是“仅 withdrawn addendum”。
- `docs/implementation/PAY-AC58-LEDGER-02/evidence/evidence.md:56` 与 `plan.md:53`：称“该兼容仅存在于已 withdrawn 的 T1.4b2 addendum”；与上述 design 文本不符，属于事实/权威引用错误。
- `internal/services/order/refund_admission.go:329-331`：在读取已持久化 admission 之前拒绝空 source；因此既有空 source 的 `PENDING` admission 不能 resume（`plan.md:64` 已列为已知限制），滚动升级期间仍发送空 source 的旧 AfterSales/TCC 客户端会由“兼容 aftersale”变为 `InvalidArgument`。
- 变更声称为“实现变更（无新契约）”，但没有 Spec/ADR 更新，也没有引用“人类批准移除空串兼容”的明确决定；plan 只写“人类 2026-11-30：先修 LEDGER-01 的两条代码注记”，不足以证明已批准改变该已接受设计行为。

**结论**：这不是说“空 source 必须继续默认 aftersale”；而是说删除已接受设计中的兼容行为，需要明确的人类决定/设计更新（或按契约变更流程处理），并由 plan/evidence 正确引用。当前证据用错误的“仅存在于 withdrawn addendum”说法支撑“无契约冲突”，不能通过 R3 的权威/未决检查。

**复现**：`TestAdmitRefundEmptySourceRejected`（PASS）证明拒绝行为；冲突为文本/权威层，检查上述 design 行与 evidence/plan 行即可。若人类书面确认“空串兼容退役”并更新 design/plan 引用，B2 可关闭。

## 4. 非阻断注记

1. **over 测试的人为状态**：`refund_consumer_integration_test.go:346-349` 手工 SETTLED + PENDING；evidence `:47` 已承认 RESERVED 路径由 commitment 校验先拦截。结果是 fail-closed，但测试名/错误串暗示走了新 application 校验。建议后续补真实 RESERVED 前态（预期 commitment 错误）或明确标注为“损坏/重放态”测试。
2. **DONE application 不再做金额校验**：`refund_consumer.go:248-256` 对 `state=DONE` 直接返回，不检查 replay 的 `event.AmountCent` 是否超准入额。正常 Payment 按 `refund_id` 幂等，不会出现不同金额；仅对损坏/伪造事件是缺口。
3. **显式 `payment`/`legacy_expired` 的入口封闭不完整**：`refund_admission.go:325-327` 注释称其“must never enter”，但入口只拒绝空 source；`refundReleaseSource` 只在 PRE 路径拒绝，POST 路径可能被 admitted。属既有相邻缺口，非本 change 引入。
4. **空 source 的幂等重放**：入口检查早于 `findRefundAdmission`，同一 `refund_id` 的空 source 重放不再返回已持久化结果；`plan.md:64` 已列为 known limitation（UAT 无此类行），但尚无人类书面接受。
5. **POST 的 commitment 与 ADR §5.2.2 不一致**：ADR `:574` 规定已离仓组 Tx1 不写 commitment，HEAD 代码 `refund_admission.go:577` 仍无条件写；这是既有实现/契约偏差，本次未改；它使 POST application 能被本 consumer 收敛，但若后续按 ADR 修正会重新暴露 application 无 commitment 的 DONE 路径。
6. **低额对账仅日志**：无 metric/告警规则，plan 已列 hardening backlog；不作为本轮 blocker。

## 5. 复跑日志摘要（绑定 HEAD）

仓库 HEAD `07b3725`，代码 HEAD `c819573`；以下均为审查者本轮独立执行：

| 命令 | 结果 |
|---|---|
| `go build ./...` | EXIT 0 |
| `go vet ./internal/services/order` | EXIT 0 |
| `gofmt -l <改动文件>` | 无输出 |
| `git diff --check faf827b..c819573` | EXIT 0 |
| `go test -race -p 1 ./internal/services/order -count=1` | **PASS**，`ok ... 214.563s`（与 evidence `218.330s` 同量级） |
| `go test -p 1 ./internal/integration ./internal/services/aftersales -run 'TestAC58\|TestZero' -count=1 -v` | **PASS**：integration `TestAC58FourServiceDisputeToRefund` 5.01s、`TestAC58DisputeUpheldThenRefundKeepsReceipt` 2.78s（包 7.878s）；aftersales AC58 6/6 + zero 9/9（包 6.449s）。未出现 SKIP |
| `go test -p 1 ./internal/services/order -run '<6 个 LEDGER-02 聚焦用例>' -count=1 -v` | **PASS 6/6**（3.375s） |
| 临时探针（低额首笔，RESERVED 前态） | **不符合 plan**：`FAILED_PRECONDITION: payment refunded amount does not match the reserved commitment`；application PENDING、commitment RESERVED、order 0（探针已删除，见 B1） |

结论：测试命令本身全绿，但 under 用例的绿灯来自不可达前态；这不是对 plan R2 的 intent-level 验证。作者 evidence 的 `order-race.txt`/`harness.txt`/`focused.txt` 均绑定 `c819573`，与代码 HEAD 一致；未发现日志伪造，发现的是**测试前态/覆盖范围造成的事实性假绿**。

## 6. 未覆盖范围

- 真实首笔“低准入额”（commitment 仍 RESERVED）路径：**未覆盖且当前不可达**（B1）。
- `payment.refunded` 超额/低额在 `state=DONE` 重放态、损坏/伪造事件：未覆盖。
- 显式 `payment`/`legacy_expired` 在 POST 路径的入口封闭：未覆盖。
- 历史空 source 的 PENDING admission resume/迁移：未覆盖（UAT 无行，未迁移）。
- payment-level（无 commitment）application 的 DONE：未覆盖（plan 声明非目标）。
- 多组并发退款、NATS 重放/乱序、TCC batch 低额端到端、滚动升级旧客户端：未覆盖。
- 未跑全量 `make test-integration` / `go test ./...`；本轮按任务书范围跑 order 全包和 integration/aftersales 目标用例。
- 低额 metric/告警规则：未实现（hardening backlog）。

## 7. 模型一致性结论

- R1 source 校验代码与表一致，但与已接受的 B2 design 冲突，且 plan/evidence 的权威引用不准确 → **不一致（B2）**。
- R2 的核心后置条件“低额 → DONE + Payment 事实投影”在真实首笔事实不可达；under 测试前态不合法 → **不一致（B1）**。
- R3 终态非 DONE、R4 release 映射、TCC/零元 writer、O19/REVIEW 无 application 行、等额 DONE 回归：代码与既有模型一致；order 全包/integration/aftersales 复跑支持。
- 无新表/新迁移/新事件；`refund_applications` 仍是 Order 执行账本；未发现新增并发/幂等缺口（`FOR UPDATE` 与既有 order→commitment→application 锁序一致），但低额语义的账本金额对齐未定义。

## 8. 结论与移交

**FAIL（2 blocker）。** 不满足 R3 的“模型/证据/未决清零”：B1 是本次变更的核心目标未达成且测试假绿；B2 是行为/权威冲突与事实引用错误。作者修复后需重跑模型表与失败项/受影响状态（至少：低额首笔 RESERVED 路径、等额 DONE 路径、空 source 入口/重放、order 全包与 integration/aftersales），再由下一轮审查复跑。

本轮未修改代码/测试/plan/tasks/evidence 正文，未修改 Spec/ADR 正文/验收状态；AC-55/58 保持 `有引用`；§15.1 未追加本 change 证据（FAIL，避免把失败变更记为证据）。**release_status: NOT RELEASE**；合入/Release 由人类决定。

## 9. Round 2 验证（HEAD `699eb11` / code `b412b8b`；2/2）

### 9.1 任务与裁决

| 项 | 值 |
|---|---|
| change_id / 级别 / 阶段 | `PAY-AC58-LEDGER-02` / 实现变更 / 代码 |
| base..head | `faf827b..699eb11`（round 2 代码 `07b3725..b412b8b`；`b412b8b..699eb11` evidence） |
| 风险层 / 轮次 | R3 / **2/2**（只验 B1/B2 + diff + 受影响状态） |
| 裁决 | **SCOPED-PASS（round 2/2；0 blocker；B1/B2 均关闭）** |
| release_status | **NOT RELEASE**；AC-55/AC-58 仍 `有引用` |

Round 1 的 FAIL 记录（§3–§8）保留；本节只记录 round 2 修复验证，不重开新面。

### 9.2 B1 关闭核实（严格 fail-closed，不再是假绿）

**代码**：`internal/services/order/refund_consumer.go:266-275` 删除“低额 → DONE + log.Error”，改为 `event.AmountCent != application.amount_cent` → `Failed`；事务回滚。`refund_consumer.go:247-255` 的终态非 DONE 不重写、DONE 幂等返回保持不变。

**测试**：`refund_consumer_integration_test.go:334-386` 的 `TestPaymentRefundedAmountMismatchFailsClosed` 使用合法首笔前态（application `PENDING`、commitment `RESERVED/10000`，**无手工 SETTLED**），3 子例：

- `first fact below admission`（事件 9000 / application 10000）：在 `:181` 的 commitment 等额校验处 `Failed`；这是合法 RESERVED 前态的 fail-closed（不是新 application 层分支，但结果正确）。
- `first fact above admission`（事件 11000 / application 10000）：同上，commitment 校验先拦截。
- `application row diverges from commitment`（commitment 10000 / application 9000 / 事件 10000）：通过 commitment 校验后在新 application 等额校验处 `Failed`，三表回滚。

**独立 oracle**（临时探针，已删除）：

```text
low first fact err = FAILED_PRECONDITION: payment refunded amount does not match the reserved commitment
post-state application=PENDING/10000 commitment=RESERVED/10000 order.refunded_cent=0
```

这与 round 1 的探针结果一致，但 round 2 已不再声称该路径会 DONE；plan/evidence 也明确改为“低额不 DONE；运费 hold 低首笔仍是既有缺口”。因此 B1 的“不可达低额 DONE + 假绿”关闭。

**边界**：运费 hold/封顶导致的首笔低额仍在 `refund_consumer.go:180-187` 失败；`git show faf827b:internal/services/order/refund_consumer.go` 显示 base 已有同一等额校验，故不是本 change 引入的回归。该既有缺口已列入 plan/evidence 已知限制（owner `lead`/expiry 2026-12-31），AC-55 仍不升级；人类接受 known limitation 后再谈状态同步。

### 9.3 B2 关闭核实（保持 approved 兼容）

**代码**：`refund_admission.go:325-336` 在入口 `strings.TrimSpace(req.GetSource()) == ""` 时显式置 `source = "aftersale"` 并 `log.Warn`；后续 `resumePendingAdmission`/`upsertRefundApplicationTx`/`appendRefundReleaseTx`/REVIEW 日志均使用归一后的 `source`。`upsertRefundApplicationTx:963-969` 与 `refundReleaseSource:35-49` 对空值拒绝（防御），不再各自静默默认。

**测试**：`refund_release_integration_test.go:441-469` 恢复 `TestAdmitRefundEmptySourceDefaultsToAfterSale`：空 source → `PRE_SHIP_REVOKED`；release 事件 source=`aftersale`；`refund_applications.source=aftersale`。

**独立 oracle**（临时探针，已删除）：

```text
empty-source result="PRE_SHIP_REVOKED" err=<nil>
application.source=aftersale admission_rows=1 release_events=1 release_source="aftersale"
```

**文本**：plan/evidence 已改为引用 `docs/lead/PAY-SETTLE-01/t1.4b2-design.md` Rev 1.3 §4.1（accepted），不再声称兼容“仅存在于 withdrawn addendum”；B2 的权威/事实错误关闭。

### 9.4 复跑（审查者本轮独立执行；包间串行）

仓库 HEAD `699eb11`，代码 `b412b8b`：

| 命令 | 结果 |
|---|---|
| `go test -race -p 1 ./internal/services/order -count=1` | **PASS**，`ok ... 241.560s`（作者 evidence `266.796s` 同量级） |
| `go test -p 1 ./internal/integration ./internal/services/aftersales -run 'TestAC58\|TestZero' -count=1 -v` | **PASS**：integration 2/2（5.44s/2.82s，包 8.369s）；aftersales AC58 6/6 + zero 9/9（包 7.421s）；无 SKIP |
| 聚焦 `TestPaymentRefundedAmountMismatchFailsClosed`（3 子例）/`TestAdmitRefundEmptySourceDefaultsToAfterSale`/`TestRefundReleaseSourceMapping`/`TestPaymentRefundedSettlesCommitmentApplicationAndBatch`/`TestAdmitRefundUnsupportedReleaseSourceRejects` | **PASS 5/5**（4.323s；3 子例全 PASS） |
| `go build ./...` / `go vet ./internal/services/order` / `gofmt -l <改动文件>` / `git diff --check faf827b..699eb11` | 全部 EXIT 0 |
| 独立探针（见 9.2/9.3） | 低额合法 RESERVED 前态 fail-closed、三表不变；空 source 成功且 application.source=aftersale |

作者 evidence 的 `order-race.txt`/`harness.txt`/`focused.txt`/`static.txt` 均绑定 `b412b8b`；本轮未发现日志伪造或新的不可达前态测试。round 2 的 mismatch 测试全部 `orderTestDB(t)` 独立 schema，未复用共享状态。

### 9.5 plan/evidence 与 HEAD 一致性

- plan R2：严格等额（`plan.md:31`）与 HEAD `refund_consumer.go:266-275` 一致；plan 的目标/非目标、R1/R4、已知限制与 HEAD 一致。
- evidence §0/§1/§2/§3/§4：低额改为“不 DONE/既有缺口”、空 source 改为 entry 归一 + helper 拒绝，均与 HEAD 一致；不再有“低额 DONE/订单投影”或“仅 withdrawn addendum”的旧陈述。
- **非阻断注记**：`tasks.md:3-5` 仍是 round 1 的旧描述（T1“入口拒绝空 source”、T2“低→DONE+对账”、T3“超/低准入额测试”），与 HEAD/plan 不一致；tasks 只是执行进度（宪法 5），不阻断，但应由作者更新。
- **非阻断注记**：`upsertRefundApplicationTx:965-966` 与 `refund_release.go:31` 的注释仍写“AdmitRefund rejects an empty source”，与 round 2 的“入口归一为 aftersale”相反；行为由 helper 拒绝兜底，注释需订正。
- **非阻断注记**：`refund_composition.go:156-159` 仍对非 TCC/空 source 将 composition source 置 `aftersale`；空 source 结果与入口归一一致，但“默认集中在入口”的表述略有出入（既有代码）。

### 9.6 剩余未覆盖

- 运费 hold/封顶的首笔低额 Payment 事实：仍 fail-closed，不 DONE/不投影；既有缺口（owner `lead`/expiry 2026-12-31），本 change 未修复。
- 金额不一致仅有错误回滚/日志；无 metric/告警规则（hardening backlog）。
- payment-level（无 commitment）application 的 DONE（既有非目标）。
- `state=DONE` 重放的不同金额、损坏/伪造事件未做金额校验（既有边界）。
- 显式 `payment`/`legacy_expired` 在 POST 路径的入口封闭（既有相邻缺口）。
- 历史空 source PENDING admission 的迁移/审计（入口归一后行为与 base 兼容）。
- 多组并发退款、NATS 重放/乱序、TCC batch 低额端到端、全量 `make test-integration` 未跑。
- 低额/不一致 metric、告警规则未实现。

### 9.7 Round 2 结论

**SCOPED-PASS（round 2/2；0 blocker；B1/B2 均关闭）。** 变更切片模型（R1 source 归一、R2 严格等额、R3 终态、R4 release 映射）与 HEAD 代码一致；新测试使用合法 `RESERVED` 前态，未再以不可达 `SETTLED+PENDING` 制造假绿；空 source 兼容经入口归一 + helper 防御 + 独立探针核实；order 全包、integration/aftersales、聚焦用例均独立复跑通过。

剩余为已披露的既有缺口/未覆盖路径，AC-55/58 仍 `有引用`，不声称 AC-VERIFIED。**release_status: NOT RELEASE**；AC 状态同步、known limitation 的人类接受与合入/Release 由人类另行决定。本轮未改代码/测试/plan/evidence 正文，未改 Spec/ADR 验收状态；临时探针已删除。
