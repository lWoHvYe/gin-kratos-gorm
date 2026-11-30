# review — PAY-FB-01（R2，代码阶段；AC-44/45 回调去重与第二支付零副作用证据）

| 项 | 值 |
|---|---|
| change_id | `PAY-FB-01` |
| 级别 | 实现变更（test-only） |
| 阶段 | 代码 |
| 风险层 | **R2**（作者声明；审查者不升级，理由见 §1） |
| base | `c63666a` |
| head | `d4c4a46`（code `84cfba1`；`84cfba1..d4c4a46` 仅 evidence/docs） |
| 审查者 | `reviewer-pay-fb-01`（独立；未参与写作；只读；只新增本报告、更新台账与 SPEC §15.1 证据列） |
| 裁决 | **SCOPED-PASS（R2 1/2；0 blocker）** |
| 轮次 | R2 1/2 |
| 未覆盖（SCOPED 边界） | AC-44 本地持久化失败不 ack；AC-44 金额/订单不一致（AC-39）；AC-44 订单已被其他 `payment_no` 结算（AC-41）；AC-45 TCC confirm CAS 落败/post-read；AC-45 TCC→DTM 端到端；AC-45 库存/优惠/发货副作用未直接断言；AC-45 退款执行由 AC-41 引用（AC-41 仍 `未验证`）；作者证据无 `-race`（审查者 focused `-race` 通过）；NATS 依赖的 order 全包测试 SKIP（SKIP≠PASS；AC-44/45 不依赖） |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**（AC-44/45 `有引用 -> 有引用`；§15.1 证据列更新，不升级、不声称 AC-VERIFIED） |

## review_scope

- 变更：`git diff c63666a..d4c4a46 --name-status` = 2 个测试文件（`internal/services/payment/ac44_test.go`、`internal/services/order/duplicate_payment_integration_test.go`）+ 4 个新文档（`docs/implementation/PAY-FB-01/{plan.md,tasks.md,evidence/evidence.md,evidence/checks.txt}`）。
- 范围核对：`git diff 84cfba1..d4c4a46 -- internal/` **空**；无生产代码、迁移、schema、proto、配置或 AC 正文变更；无测试文件删除。
- 审查对象：AC-44/45 的新增断言是否真实覆盖作者声称的事实；`PAY-AC44-01` review 的两个未覆盖项（`payment_callbacks` 行数、`MarkPaid` 计数；AC-45 不得副作用）是否被本 change 补上。
- 不审：AC-41 的退款执行（本 change 不改）；TCC/DTM 端到端；库存/优惠/发货服务的真实副作用；CI 实跑；全包 `-race`（见 §5 注记）。
- 只读；不改代码/测试/plan/evidence；不提交 git。

## 1. 变更切片模型与风险层

| 模型 | 触发 | 状态/所有者 | 后置条件 | 权威/oracle | AC |
|---|---|---|---|---|---|
| **M1 AC-44 回调幂等/去重** | `Payment.Callback`（`service.go:252`） | `payment_callbacks`（Payment，`UNIQUE(channel,event_id)`）；`payment_intents.status`；`payment_settlement_tasks`；`outbox_events` | 重复 `(channel,event_id)` 不二次入库；同 `payment_no` 新 event 不新增结算效果；每次成功回调后仍重放一次幂等 `MarkPaid`（direct 模式） | DB 行计数（intents/tasks/outbox/refunds/callbacks）+ 测试双 `ac43OrderPort.markPaidCalls` | AC-44 |
| **M2 AC-45 结算冲突** | `Order.TccConfirmMarkPaid`（`tcc.go:50`） | `orders.status/paid_cent/settlement_payment_no`（Order）；status logs/outbox/admissions/applications | 第二支付 `PAY-B` 在 `PAY-A` 已结算时返回 `DUPLICATE_PAYMENT`；订单字段与四表前后快照不变；同支付重试幂等且零新增 | DB 前后快照（`duplicate_payment_integration_test.go:31-58`） | AC-45 |
| **M3 副作用面** | 同上 | 库存（Inventory）、优惠（Pricing）、发货组（Order/Fulfillment） | 第二支付不得触发库存/优惠/发货副作用 | 本测试为 nil inventory/promotion/pricing、无 `order_items`；只比较订单侧四表；**未直接断言** | AC-45 |
| **M4 证据/范围** | — | code HEAD `84cfba1`；evidence `d4c4a46` | 测试计数绑定 code HEAD；evidence 三节齐全 | `checks.txt:1` + 审查者复跑 | — |

**风险层结论**：作者声明 R2，审查者**不升级**。本 change 的 diff 只改测试与 docs，生产 `Callback`/`TccConfirmMarkPaid`、迁移、schema、AC 均未变；R2 的“变更切片可复跑 + 证据计划”足够。若本 change 声称把 AC-44/45 升为 `已验证`，则按资金/状态机语义应升 R3；本 change 明确不声称，故不触发升级。

## 2. 独立复跑（HEAD `d4c4a46`；code `84cfba1`）

环境：仓库内 `.tmp/*` cache；`GOPROXY=off`、`GOFLAGS=-mod=readonly`、`GOSUMDB=off`；MySQL `127.0.0.1:3306`（`TEST_MYSQL_DSN=.../mall_integration_test?parseTime=true&loc=UTC`）；Redis 不适用。未设置 `TEST_NATS_URL`：order 包中 NATS 依赖测试（如 `ops_replay_convergence_test.go:29`）会按设计 SKIP，**SKIP ≠ PASS**；AC-44/45 聚焦测试与 payment 包不依赖 NATS，故不影响本 change 的声明范围。

| 检查 | 结果 |
|---|---|
| `go test -p 1 ./internal/services/payment ./internal/services/order -count=1` | **PASS**：payment **23.270s**、order **396.614s**（作者 evidence：16.016s/300.609s；同 PASS，环境耗时差异） |
| `go test ./internal/services/payment -run TestAC44 -count=1 -v` | **PASS** `TestAC44DuplicateCallbackSingleEffect` **0.478s** |
| `go test ./internal/services/order -run TestAC45 -count=1 -v` | **PASS** `TestAC45TccConfirmRejectsSecondPayment` **1.643s** |
| `go test -race ./internal/services/payment -run TestAC44 -count=1 -v` | **PASS** **2.005s**（审查者补充；作者 evidence 未含 `-race`） |
| `go test -race ./internal/services/order -run TestAC45 -count=1 -v` | **PASS** **2.430s**（审查者补充） |
| `make lint` | **0 issues**（`LINT_EXIT=0`） |
| `go vet ./...` | **0**（`VET_EXIT=0`） |
| `go build ./...` | **0**（`BUILD_EXIT=0`） |
| `git diff 84cfba1..d4c4a46 -- internal/` | **空**（evidence commit 无 code delta） |

补充：

- 作者 `checks.txt:1` 绑定 `84cfba1...`，与 code HEAD 一致；本审查在当前 `d4c4a46` 复跑，`internal/` 与 `84cfba1` 相同，故结果可直接绑定。
- 作者 `checks.txt` 的 `--- lint/vet/build` 段只记录了 `golangci-lint`，未记录 `go vet`/`go build` 命令与输出；`evidence.md:30-31` 仍声称二者 PASS。审查者独立复跑均为 0，事实成立；缺原始日志按格式/完备性注记（N8），不阻断。
- 作者 evidence 无 `-race`；审查者 focused `-race` 通过。全包 `-race` 未跑（order 全包非 `-race` 已 396s；`-race` 全包成本高），按注记 N9 处理。
- 未设置 `TEST_NATS_URL`：order 全包中 NATS 依赖测试为 SKIP；本 change 的 AC-44/45 聚焦测试不需要 NATS，但“order 全包 PASS”不等于“所有测试已执行”，SKIP 不计 PASS。

## 3. 事实核实

### 3.1 范围

- `git diff c63666a..d4c4a46` 只有测试 + docs；**无生产/迁移/schema/proto/AC**；**无测试删除**。
- `duplicate_payment_integration_test.go` 的改动是把“第二支付必须有错”收紧为“错误含 `DUPLICATE_PAYMENT`”，并新增前后快照；base 的断言未被删除或弱化。
- `ac44_test.go` 只新增 `payment_callbacks=2`、`markPaidCalls=3` 与 helper；原有 1/1/1/0 计数保留。

### 3.2 AC-44：3 次回调 → callbacks=2 / MarkPaid=3

- 测试调用顺序（`ac44_test.go:22-37`）：`EV-AC44-1` 第一次；`EV-AC44-1` 重复；`EV-AC44-2` 同 `payment_no` 新 event。
- `payment_callbacks=2`（`ac44_test.go:56-58`）：重复 `(channel,event_id)` 走 `insertCallback` 的唯一键重复分支（`repo.go:188-199`），不插入第三行；新 event 插入第二行。DB 事实与“重复 event 不二次入库”一致。
- `markPaidCalls=3`（`ac44_test.go:63-65`）：`Callback` 在事务提交后重新加载 intent，只要 `cbStatus=SUCCEEDED && in.Status=SUCCEEDED` 就调用一次 `markPaidTCC`（`service.go:334-347`）；本测试未启用 TCC，`markPaidTCC` 走 `markPaidDirect`（`tcc.go:32-35`、`tcc.go:107`），每次回调一次 `MarkPaid`。3 次回调 → 3 次调用，**没有额外扇出**；重复 event 是“本地账本 no-op 但仍重放幂等对账”，与 `Callback` 注释（`service.go:248-251`）一致。
- 原效果计数仍为 intents/tasks/succeeded/refunds = 1/1/1/0；新断言不依赖实现返回的自述，`payment_callbacks` 与 intents/tasks/outbox/refunds 都是 DB 事实；`markPaidCalls` 是测试双在 port 边界的调用计数，不是实现自报。
- 精度注记（N5）：`payment_callbacks` 查询按 `payment_no` 计数，未按 `(channel,event_id)` 分别断言；`markPaidCalls` 是总数，不能证明“每次回调各一次”的分布（当前实现由代码核对确认）。不构成假绿，但作为硬化项。

### 3.3 AC-45：第二支付 `DUPLICATE_PAYMENT` + 前后快照

- 第一笔 `PAY-A` 成功后订单为 `PAID`/`paid_cent=10000`/`settlement_payment_no=PAY-A`；第二笔 `PAY-B` 命中 `TccConfirmMarkPaid` 的 `record.Status == statusPaid` 且 `settlement_payment_no != paymentNo` 分支（`tcc.go:72-78`），返回 `apperr.Conflict("DUPLICATE_PAYMENT: ...")`；测试用 `strings.Contains` 断言（`duplicate_payment_integration_test.go:50-53`），符合 ERRCODE-CLOSE-01 的 message-carried 码。
- `before := snapshot()` 在第一笔之后（`:48`）；第二笔被拒后 `after == before`（`:56-58`）；同支付 `PAY-A` 重试成功且 `after == before`（`:60-65`）。快照包含：
  - `orders.status/paid_cent/settlement_payment_no`（按值比较）；
  - `order_status_logs`/`outbox_events`/`order_refund_admissions`/`refund_applications` 的行数（按 `order_no`/`aggregate_id` 过滤）。
- 代码路径核对：第二支付在 `tcc.go:72-84` 早退，早于 `checkOrderReady`（`:101`）与 `afterPaid`（`:169`），因此本路径不会调用库存/优惠/发货；同支付重试在 `:72-75` 早退。测试观察到的“订单侧零新增”与代码路径一致。
- **副作用面缺口（N1）**：测试用 `New(db, nil, ..., nil, nil, nil, nil)`，inventory/promotion/pricing 全为 nil，订单也没有 `order_items`；因此测试**无法观察**库存/优惠/发货副作用，且未断言 `order_fulfillment_groups`/`pricing_confirmation_tasks` 等订单侧表。AC-45 的“不得触发库存/优惠/发货副作用”分支没有直接证据；这与作者 evidence 只列订单侧四表一致，不构成对已声明范围的假绿，但**阻断 AC-45 升级**，并作为 hardening 去向。
- 退款分支：Order 侧只拒绝第二支付；Payment 侧的 `refundNonEffective` 由 AC-41 执行，本 change 未覆盖；AC-41 仍 `未验证`（SPEC §15.1）。因此“否则……并退款”在本 change 只有 Order 侧的一半证据。
- 精度注记（N6）：四表快照只比较行数/订单字段，不比较已有行的内容；若第二支付更新既有 outbox/log/admission/application 行而不新增，计数不会发现。当前早退路径不写，故不是假绿，但作为硬化项。

### 3.4 证据与绑定

- 作者 `checks.txt:1` 的 HEAD 为 `84cfba1...`（code HEAD）；`d4c4a46` 只加 evidence/docs；审查者在 `d4c4a46` 复跑且 `internal/` 无 delta，结果可绑定。
- `evidence.md` 有【测试范围】§2、【未覆盖范围】§3、【取舍】§4；绑定 code HEAD；符合 R2 证据三节要求。
- `checks.txt` 未记录 vet/build 原始输出；focused 测试的“会话日志”未入库（只有全包日志）；按格式/完备性注记（N8），不按证据失效退回。
- 作者 evidence 未跑 `-race`；审查者 focused `-race` PASS；按硬化项（N9）。

## 4. AC-44/45 状态判定

**均不可升级为 `已验证`，保持 `有引用`。**

- **AC-44**：本 change 补上了事件去重（callbacks=2）与重放计数（MarkPaid=3），但 AC-44 仍有三个关键分支未覆盖：本地持久化失败 → 不 ack（需故障注入）；金额/订单不一致（AC-39）；订单已被其他 `payment_no` 结算 → 按 AC-41 退款。按“全部关键分支 + 独立 oracle”判定不满足，故不升级。
- **AC-45**：本 change 补上了 serial TCC confirm 的 `DUPLICATE_PAYMENT` 与订单侧四表前后快照，但仍有：TCC confirm CAS 落败/post-read；TCC→DTM 端到端；库存/优惠/发货副作用（测试为 nil 依赖/无 items，未观察）；退款执行（AC-41 未验证）。按同一标准不满足，故不升级。
- 本 change 不声称 AC-VERIFIED；SPEC §15.1 只更新 AC-44/45 的证据列（加入本 change 的新断言），状态列保持 `有引用`。

## 5. 问题

**blocker：0。** 未发现本 change diff 引入/加重的生产行为、测试假绿或证据伪造；AC-45 的库存/优惠/发货证据缺口是既有 AC 覆盖缺口（test-only diff 未改生产路径；C4 影响范围是测试代码），已按 N1 记录为 hardening 并阻断 AC 升级，但不构成本 change 的 blocker。

### 注记（非阻断，§9 唯一去向）

| 编号 | 注记 | 去向 |
|---|---|---|
| N1 | AC-45 库存/优惠/发货副作用未直接断言：测试用 nil inventory/promotion/pricing、无 `order_items`，只比较订单侧四表；AC-45 的该分支无证据，阻断 AC-45 升级 | **hardening**（owner `lead`/expiry `2026-12-31`；范围 AC-45 第二支付负例；受影响不变量：库存/优惠/发货不得被触发） |
| N2 | AC-44 本地持久化失败 → 不 ack 无故障注入 | **known limitation**（作者已声明；owner `lead`/expiry `2026-12-31`；范围 AC-44 回调失败路径；受影响不变量：fail-closed/ack-after-commit；人类接受待定） |
| N3 | AC-45 TCC confirm CAS 落败/post-read、TCC→DTM 端到端未覆盖 | **known limitation**（作者已声明；owner `lead`/expiry `2026-12-31`；范围 AC-45 TCC 裁决/恢复；受影响不变量：结算状态迁移；人类接受待定） |
| N4 | AC-45 “否则……并退款”的 Payment 执行只由 AC-41 引用，AC-41 仍 `未验证` | **known limitation**（AC-41 §15.3 owner `Developer`/expiry `2026-12-31`；本 change 不改 AC-41 证据） |
| N5 | AC-44 计数精度：`payment_callbacks` 按 `payment_no` 而非 `(channel,event_id)`；`markPaidCalls` 只有总数，未证明每次回调各一次 | **hardening**（owner `lead`/expiry `2026-12-31`） |
| N6 | AC-45 四表快照只比行数，不比较既有行内容；更新型副作用不会被发现 | **hardening**（owner `lead`/expiry `2026-12-31`） |
| N7 | 测试注释 `duplicate_payment_integration_test.go:54-55` 写“inventory/outbox/refund/ledger”，但断言只覆盖订单侧四表；文字与断言范围不一致 | **不适用（文字/清晰度）**；§9 风格注记不适用，作者可在后续 test/docs 提交修正，不影响本裁决 |
| N8 | `checks.txt` 未记录 `go vet`/`go build` 输出；focused 测试日志仅写“会话日志”未入库 | **不适用（格式/完备性）**；审查者独立复跑 vet/build 0，全包日志覆盖 focused 测试 |
| N9 | 作者 evidence 无 `-race`；本 change 触及资金/结算测试证据 | **hardening**（owner `lead`/expiry `2026-12-31`；后续 AC-44/45 证据附 focused `-race` 或故障注入） |

**非缺陷阻断：0**（本轮无 blocker，故无人类判定为“非缺陷”的阻断）。

## 6. v5 baseline #1 记录（只记录，不设目标）

| 指标 | 值 |
|---|---|
| 轮次 | **R2 1/2** |
| blocker 总数 | **0** |
| 非缺陷阻断数 | **0** |
| 按 blocker 计的 B 轮次 | **0**（无 blocker；本轮 1 轮完成） |
| 是否 FAIL | 否 |
| 退回数 | 0（evidence 三节齐全、绑定 code HEAD） |
| 注记去向 | hardening **4**（N1/N5/N6/N9）；known limitation **3**（N2/N3/N4）；不适用 **2**（N7/N8）；新 change_id **0**；无去向 **0** |
| 是否硬化 | 是（N1/N5/N6/N9 记入 hardening backlog） |

## 7. 结论

**SCOPED-PASS（R2 1/2；0 blocker）。** 本 change 的两个测试文件确实补强了 AC-44/45 的声明范围证据：AC-44 的 `payment_callbacks=2` 与 `MarkPaid=3` 是真实 DB/port 观测，且与 `Callback` 的 post-tx 重放语义一致；AC-45 的第二支付 `DUPLICATE_PAYMENT` 与订单侧四表前后快照在 HEAD 上可复跑。无生产/schema/迁移/AC 变更，无删除的既有测试。

**AC-44/45 不升级**（保持 `有引用`）：AC-44 的持久化失败/金额不一致/AC-41 分支与 AC-45 的 TCC CAS/DTM/库存优惠发货/退款分支仍未覆盖，未满足“全部关键分支 + 独立 oracle”。这些缺口已按 §9 去向记录：hardening/known limitation；其中 N1 是 AC-45 升级的主要阻断项，不是本 test-only change 的 blocker（生产路径未改、本 change 不声称 AC 已验证）。

**release_status: NOT RELEASE**；合入/Release 由人类决定；本审查不改代码/测试/plan/evidence，只新增本报告、更新台账与 SPEC §15.1 证据列（状态不变）。
