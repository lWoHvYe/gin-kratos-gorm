# PAY-AC44-01 — 独立 R2 审查（round 1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC44-01` |
| 级别 / 阶段 / 风险层 | 实现变更（test-only）/ **代码** / **R2**（作者声明；审查者未升级） |
| 任务书 base..head | `994e40a..47fc22a`（代码 `0a3d3d1`；`0a3d3d1..47fc22a` 仅 evidence/台账） |
| 审查时仓库 HEAD | `47fc22a` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；未参与写作；只读；只新增本报告、更新台账与 SPEC §15 验收表） |
| 裁决 | **SCOPED-PASS（round 1/2；0 blocker）** |
| 未覆盖（SCOPED 边界） | AC-44 本地持久化失败不 ack（需故障注入）；AC-44 event dedup 路径未在测试内直接断言（仅效果计数）；AC-45 TCC confirm CAS 落败/post-read、TCC→DTM 端到端；AC-45 "不得库存/优惠/发货副作用"的既有测试未直接断言（overlay 通过）；AC-44/45 仍非"已验证" |
| release_status | **NOT RELEASE**；AC-44/45 由 `未验证` 更新为 `有引用`（见 SPEC §15.1），不声称 AC-VERIFIED |

## 0. 裁决摘要

**SCOPED-PASS，0 blocker。** 新增的 `TestAC44DuplicateCallbackSingleEffect` 是真实的回调幂等证据；AC-45 通过既有 `TestAC45TccConfirmRejectsSecondPayment` + `PAY-AC41-01` 的 ALLOCATED/并发测试绑定。测试计数未被测试自身写入污染；AC-44 的 event-level dedup 路径在审查者 oracle 中被独立确认，但测试本身只断言持久效果计数，未直接断言 dedup（列为 uncovered/硬化项）。AC-45 的 re-read/winner/idempotent 由 AC41 并发测试覆盖；"不得库存/优惠/发货副作用"未被被引用的 TCC 测试直接断言（审查者 overlay 通过），TCC CAS post-read/DTM 端到端未覆盖。

## 1. 审查方法与独立复跑

先读 SPEC-0002 AC-44/AC-45、`docs/implementation/PAY-AC44-01/{plan,tasks,evidence}`、`Callback`/`insertCallback`/`advance`/`markPaidTCC` 实现与 `PAY-AC41-01` 测试；作者自述只作输入。

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_ac44_rev_pay?parseTime=true' \
  go test -race ./internal/services/payment -run 'TestAC44' -count=1 -v
# PASS TestAC44DuplicateCallbackSingleEffect (0.21s)
TEST_MYSQL_DSN='.../mall_ac44_rev_payfull?parseTime=true' \
  go test -race ./internal/services/payment -count=1
# ok 15.042s（作者 14.022s；payment-race.txt 81 RUN/0 FAIL）
TEST_MYSQL_DSN='.../mall_ac44_rev_ord?parseTime=true' \
  go test -race ./internal/services/order -run 'TestAC45|TestAC41' -count=1 -v
# PASS TestAC45TccConfirmRejectsSecondPayment
# PASS TestAC41SecondPaymentCarriesDuplicateCode / SecondPaymentOnAllocated... / ConcurrentMarkPaidLoser...
```

- **Reviewer oracle（AC-44）**：`TestReviewAC44DedupPathAndCounts`（overlay）PASS——`payment_callbacks=2`（重复 `EV-AC44-1` 未二次入库，`EV-AC44-2` 1 行）、intent/task/`payment.succeeded` 各 1、refunds 0；`MarkPaid` 被调用 **3 次**（首回调 + 重复 event/新 event 的 post-tx reconciliation，均为幂等，持久效果仍 1）。
- **Reviewer oracle（AC-45）**：`TestReviewAC45SecondPaymentNoSideEffects`（overlay）PASS——第二支付 TCC confirm 被拒后 outbox/status log 计数不变；同支付重试也不新增。
- `gofmt -l`/`git diff --check` 无输出；`994e40a..47fc22a` 只含 `internal/services/payment/ac44_test.go` + docs（Spec §15 验收表为审查者更新）；无生产代码/迁移/proto。

## 2. AC-44 测试真实性

- **计数不被测试污染**：测试只 `seedPaymentIntent`（PENDING）与 `settlementTaskTable`（空表）；被计数的 `payment_intents(SUCCEEDED)`/`payment_settlement_tasks`/`outbox_events(payment.succeeded)`/`refunds` 均由 `Callback` 产出，非测试手写。
- **第二次重复 event**：第二次 `Callback` 走 `insertCallback` 的 `UNIQUE(channel,event_id)` 重复分支（`repo.go:188-199`）→ `callbackPaymentNo` 同 payment → 返回 nil；oracle 的 `payment_callbacks=2` 证明重复 `EV-AC44-1` 未二次入库。
- **同 `payment_no` 新 event**：`EV-AC44-2` 插入 new callback row；`advance(SUCCEEDED,SUCCEEDED)` `changed=false`，不新增 task/outbox；oracle 的 counts 1/1/1/0。
- **post-tx reconciliation**：每个成功的 Callback 之后仍会执行 `markPaidTCC`（`service.go:334-347`），oracle 观察到 `MarkPaid` 3 次；均为同 payment 幂等调用，持久副作用仍 1。测试未断言该计数，也未断言 `payment_callbacks` 行数——因此测试本身不能区分 "event dedup 早期返回" 与 "仅靠 intent 状态幂等"；这是**测试硬化缺口**（uncovered），不是生产缺陷。
- **未覆盖**：本地持久化失败 → 返回可重试错误且不 ack（需故障注入）；金额/订单不一致（AC-39 引用）；订单已被其他 `payment_no` 结算（AC-41 引用）。evidence 已如实声明持久化失败未覆盖。

## 3. AC-45 绑定

- **serial TCC confirm**：`internal/services/order/duplicate_payment_integration_test.go:12` `TestAC45TccConfirmRejectsSecondPayment`——首笔 `PAY-A` 成功；第二笔 `PAY-B` 被拒（不当作幂等）；`PAY-A` 重试幂等。
- **重读权威状态/不把更新失败当幂等/唯一胜者**：`internal/services/order/ac41_duplicate_test.go:57` `TestAC41ConcurrentMarkPaidLoserGetsDuplicateCode`（双 goroutine，1 成功/1 `DUPLICATE_PAYMENT`，`settlement_payment_no` 为两者之一）覆盖 CAS 落败后的重读裁决；`:38` `TestAC41SecondPaymentOnAllocatedCarriesDuplicateCode` 覆盖 `ALLOCATED` 的 duplicate 信号与本笔幂等。
- **不得库存/优惠/发货副作用**：`internal/services/order/t5_ac46_test.go` `TestAC46MarkPaidSamePaymentIdempotentOtherPaymentConflicts` 断言 PAID 的异 payment 冲突无重复状态日志/outbox；审查者 overlay 进一步验证 TCC confirm 第二支付拒绝后 outbox/status log 不变。但 evidence 引用的 `TestAC45...` 本身只断言 error，没有副作用计数——绑定证据对 "不得副作用" 是**审查者 overlay + AC46 间接覆盖**，不是被引用测试直接断言；列为 uncovered。
- **否则退款**：Order 冲突后 Payment 的 dup/cancel 退款由 `PAY-AC41-01` 覆盖（AC-44 的 "订单已被其他 payment_no 结算" 亦引用 AC-41）。
- **未覆盖**：TCC confirm CAS 落败/post-read（并发 TCC）、TCC→DTM 端到端；evidence 已声明 TCC 端到端未覆盖。

## 4. 范围 / 证据

- `git diff 994e40a..47fc22a --name-status`：仅 `internal/services/payment/ac44_test.go` 与 `docs/implementation/PAY-AC44-01/**`、`docs/review-tracking.md`；无生产代码、无 Spec/ADR 正文（SPEC §15 验收表由审查者按职责更新）、无迁移/proto。
- evidence：`payment-race.txt` 81 RUN/0 FAIL；`order-ac45-race.txt` `TestAC45TccConfirmRejectsSecondPayment` PASS；与审查者复跑一致。
- `tasks.md` T1–T3 仍 `[ ]`：执行进度，不是状态；不阻断。

## 5. 未覆盖 / 已知限制

1. **AC-44 持久化失败不 ack**：需故障注入/事务回滚用例；evidence 已声明（owner lead/expiry 2026-12-31）。
2. **AC-44 event dedup 直接断言**：测试仅计数持久效果；建议补 `payment_callbacks` 行数（=2）与/或 `MarkPaid` 调用计数（=3 的幂等重跑）断言（硬化 backlog，不阻断本轮）。
3. **AC-45 "不得副作用"**：被引用的 `TestAC45...` 只断言错误；建议补 outbox/status log/库存调用的前后计数（或显式引用 `TestAC46...`）——审查者 overlay 已通过，故按 uncovered/硬化项。
4. **AC-45 TCC CAS 落败/post-read、TCC→DTM 端到端**：未覆盖（evidence 已声明）；direct MarkPaid 的并发/唯一胜者由 AC41 覆盖。
5. **AC-44/45 状态**：只到 `有引用`（未覆盖未清零），不声称 `已验证`；SPEC §15.1 已按证据更新。

## 6. 结论

**SCOPED-PASS（round 1/2；0 blocker）。** AC-44 新增测试是真实、可复跑的回调幂等证据（DB 计数 1/1/1/0；oracle 另验 callbacks=2、MarkPaid 3 次幂等重跑）；AC-45 的 serial 冲突/同支付幂等 + AC41 的 CAS 落败重读/唯一胜者绑定成立。剩余为已列明的未覆盖/测试硬化项（持久化失败不 ack、event dedup 直接断言、TCC CAS/DTM 端到端、不得副作用的既有测试断言），不构成 round 1 的 blocker。

SPEC §15.1：AC-44、AC-45 `未验证` → `有引用`（证据见本报告/验收表）；不声称 AC-VERIFIED。**release_status: NOT RELEASE；合入/Release 由人类决定。**
