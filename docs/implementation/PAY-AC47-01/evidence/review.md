# PAY-AC47-01 — 独立 R3 code-only 审查（round 1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC47-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order 结算准入 + Payment worker）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `49c2e65..98534fb` |
| 审查时仓库 HEAD | `98534fb`（`98534fb..d8f8d0e` 仅 `evidence.md`/台账） |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；未参与本 change 写作；只读代码/测试/迁移/Spec/ADR；只新增本报告并更新台账该条） |
| 裁决 | **FAIL（round 1/2；3 blocker）** |
| 未覆盖（SCOPED 边界） | TCC 启用下 Payment→DTM→Order 的真实端到端（含 `TccConfirmMarkPaid` abort、D-11、TCC cancel 竞态）；跨实例 settlement worker；`CancelOrder` 与用户取消/发货/退款的真实竞态；`INVENTORY_NOT_READY_WAIT` 的非法值/边界与 `CancelOrder` 失败的独立用例；`checkOrderReady` 的 MISSING/HELD 分支测试；渠道回调 ack/`ERRCODE-CLOSE-01` |
| release_status | **NOT RELEASE**；AC-47 仍 `未验证`（`specs/0002-payment-settlement-admission/spec.md:1087`），本裁决不批准合入 |

## 0. 裁决摘要

**FAIL，3 个 blocker，均在库存失败/D-11 的资金与订单状态路径。** 作者的 AC-47 定向测试全部通过（payment 2/2、order 3/3），全包 `-race` PASS（payment 12.663s、order 317.036s），但独立 overlay 复现三个实际缺陷：

- **B1（技术失败被当明确失败，订单被取消/退款）**：`checkOrderReady` 的 `HELD` 分支对 `inventory.Confirm` 的**任何**错误都返回 `definite=true`（`order/service.go:927-935`），未走 `definiteInventoryFailure(cerr)`。一次瞬时的 `Unavailable` 会让 `MarkPaid`/`TccConfirmMarkPaid` 调 `abortForInventory` → `CancelOrder` → 订单 `CANCELLED` → Payment 退款，违反 AC-47“Inventory 技术失败/超时 → 持续重试”，也违反人类决策 #2 的 gRPC 分类。
- **B2（D-11 被扩大到非 Inventory 失败）**：`runSettlementOnce` 对 `markPaidTCC` 的**任何**未处理错误（Order/TCC/DB 技术失败，甚至 mismatch 退款失败留在 PENDING）在 2h 后都走 `CancelOrder(Reason=INVENTORY_NOT_READY)` + cancel 退款（`payment/settlement.go:158-185`）。AC-47 的 D-11 只授权 Inventory 技术失败/超时；作者 `TestAC47D11EscalationCancelsAndRefunds` 用的正是 `failMarkPaid`（Order unavailable），不是 Inventory 失败，因此该测试没有验证 AC-47 的触发条件，反而证明了非 Inventory 失败会被误取消/退款。
- **B3（新跨服务调用无 Deadline，fail-closed 不成立）**：D-11 的 `svc.orders.CancelOrder(ctx, ...)`（`payment/settlement.go:169`）使用 worker 的长生命周期 `ctx`，没有 `context.WithTimeout`；Order 服务不响应时 `runSettlementOnce` 会阻塞在调用上，`RunSettlementWorker` 的单循环停止处理其它任务，既不能退款也不能重试/告警。违反宪法 C1“跨服务调用必须有 Deadline/Timeout”与任务书重点 #3“超时后 CancelOrder 失败是否 fail-closed”。

## 1. 审查方法与独立复跑

先独立读宪法 v4.1.0、`AGENTS.md` v4.2.0、`review-task.md` v1.4.0、SPEC-0002 AC-47/INV-34/D-11、ADR-0007 §2.3/§2.4/§3.2、`docs/development.md`，再读本 change 的 plan/tasks/evidence；作者自述只作输入。复跑（同一 `mysql-unicorn`，payment/order 分开 schema，避免互相 DROP）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac47_rev_pay?parseTime=true' \
  go test -race ./internal/services/payment -run 'TestAC47' -count=1 -v
# PASS TestAC47D11EscalationCancelsAndRefunds / TestAC47BeforeD11RetriesWithoutRefund
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac47_rev_ord?parseTime=true' \
  go test -race ./internal/services/order -run 'TestAC47' -count=1 -v
# PASS TestAC47MarkPaidConfirmFailureCompensates / TestAC47DefiniteInventoryFailureCancelsOrder / TestAC47TransientInventoryFailureStaysPending
TEST_MYSQL_DSN='.../mall_ac47_r2_payfull?parseTime=true' go test -race ./internal/services/payment -count=1
# ok 12.663s（payment-full-race.txt 14.909s）
TEST_MYSQL_DSN='.../mall_ac47_r2_ordfull?parseTime=true' go test -race ./internal/services/order -count=1
# ok 317.036s（order-full-race.txt 321.000s）
```

- 三个 blocker 均用 `go test -overlay` 在 `.tmp/repro` 的临时副本上复现，未改仓库代码/测试/迁移/配置。
- `gofmt -l` 对 diff 内 9 个 `.go` 文件无输出；`git diff --check` 无输出。
- `git diff 49c2e65..98534fb --name-status` 只含 Order/Payment 代码+测试+`docs/implementation/PAY-AC47-01/**`+`docs/review-tracking.md`，无 Spec/ADR/迁移/proto/其他服务。
- `git diff 98534fb..d8f8d0e` 仅 `evidence.md`/台账。

## 2. 模型（变更 + 相邻）

| 事实/状态 | 所有者 | 触发 | 迁移/后置 | 权威 | 结论 |
|---|---|---|---|---|---|
| Inventory 明确/技术失败（Order） | Order | `MarkPaid` 初始 `Confirm` / `checkOrderReady` | 明确→`CANCELLED` + `INVENTORY_NOT_READY`；技术→重试 | AC-47/INV-34；人类决策 #2 | 初始 `Confirm`、`CheckOrderReady` RPC、`ready=false`、MISSING 分支正确；**`HELD` 的 `Confirm` 错误一律 definite → B1** |
| `orders.status PENDING→CANCELLED` | Order | `abortForInventory` / D-11 `CancelOrder` | 仅 `PENDING_PAYMENT`；`CANCELLED` 幂等；`PAID/SHIPPED/...` 拒绝 | AC-46/AC-47 | 静态核对通过（`CancelOrder:433-438`） |
| `payment_settlement_tasks.created_at` | Payment | Callback 同事务 `ensureSettlementTask` | 捕获本地时间；`claimSettlementTask` 读取 | ADR §2.4/D-11 | 通过（DB 往返实测 `time.Since` 与 `created_at` 一致；`created_at` 不因 ON DUP 重置） |
| D-11 升级 | Payment worker | 任务 `now-created_at >= INVENTORY_NOT_READY_WAIT`（默认 2h） | `CancelOrder` → CANCELLED → `pay:<no>:cancel` → task DONE + 告警日志 | AC-47 D-11；人类决策 #1 | 时间/前/后逻辑基本通过；**触发范围过宽 → B2；CancelOrder 无 deadline → B3** |
| `payment_duplicate_captures` / `refunds` | Payment | `refundNonEffective("cancel")` | `pay:<no>:cancel`、`payment cancel`、`non_effective_capture=true` | ADR §5.1/§5.4 | 通过（现有 cancel 路径复用；未改身份） |
| `order.cancelled` → Inventory | Order/Inventory | `CancelOrder` outbox | Inventory consumer 按 items 释放 HELD/CONFIRMED | INV-44 | 事件链存在（`inventory/consumer.go:30`）；真实消费未在本 change 测试 |
| `INVENTORY_NOT_READY` 信号 | Order（message） | `abortForInventory` | `apperr.Failed` message/details；无 proto/wire | ERRCODE-CLOSE-01；AC-47 | 通过（未改 wire；未改 BFF 文案为 known limitation） |

**矛盾清单**：

1. AC-47“Inventory 技术失败/超时 → 持续重试” vs `checkOrderReady` `HELD` 分支无条件 `definite=true` → 立即 cancel/refund（B1）。
2. AC-47 D-11 的触发是“Inventory 技术失败/超时未决” vs `runSettlementOnce` 对任何未处理 settlement 错误升级（B2）；`TestAC47D11...` 使用 `failMarkPaid`（Order unavailable）而非 Inventory 失败。
3. 宪法 C1/任务书 #3 的 fail-closed/Deadline vs `CancelOrder` 使用无 deadline 的 worker `ctx`（B3）。
4. `definiteInventoryFailure` 已在初始 `Confirm`（`service.go:705`）和 `CheckOrderReady` RPC（`:912`）使用，但 `HELD` 的 `Confirm`（`:931-935`）没有使用同一分类，形成分类不一致。
5. plan 允许路径只列 `order/{service.go,tcc.go}`，实际还改了 `order/settlement.go`（`AuthorizeShipment` 的签名适配）与 `payment/ports.go`；属机械适配，但 plan 未同步（非阻断注记 N1）。

## 3. Blockers

### B1 — `checkOrderReady` 的 HELD Confirm 技术失败被当成明确失败，订单被取消/退款（资金/履约）

**违反**：AC-47 第二条（Inventory 技术失败/超时 → 持续重试并保持“支付处理中”；只有明确不可补足才立即终止）、第三条（D-11 前不得退款/取消）；INV-34；人类决策 #2（NotFound/InvalidArgument/FailedPrecondition/Aborted/AlreadyExists/ResourceExhausted = 明确；Unavailable/DeadlineExceeded/Internal = 技术失败）。

**代码**：

- `internal/services/order/service.go:927-935`：`case "HELD"` 调用 `s.inventory.Confirm`；只要 `cerr != nil` 就 `return true, apperr.Failed("inventory confirmation failed; shortage/refund required")`，**没有**调用 `definiteInventoryFailure(cerr)`。因此 `Unavailable`/`DeadlineExceeded`/`Internal` 也被标成 definite。
- `internal/services/order/service.go:713-716`（`MarkPaid`）与 `tcc.go:101-105`（`TccConfirmMarkPaid`）：`definite=true` → `abortForInventory` → `service.go:610-617` 的 `CancelOrder(admin, INVENTORY_NOT_READY)` → 订单 `CANCELLED`；Payment 的 cancel 路径退款。
- 对照初始 `Confirm` 循环的 `definiteInventoryFailure(err)`（`service.go:705`）和 `CheckOrderReady` RPC 错误的 `definiteInventoryFailure(err)`（`:912`）：同一 Inventory 错误在 HELD 的 `Confirm` 分支没有得到同样分类。

**可达性**：TCC 确认是默认生产路径（`PAYMENT_TCC_ENABLED=true`）；历史订单/`HELD` 预留（`AC-60`）在 `TccConfirmMarkPaid` 的 `checkOrderReady` 中走 `HELD` 分支；Inventory 瞬时 `Unavailable` 完全可能。`MarkPaid` 路径在初始 `Confirm` 成功后 `CheckOrderReady` 报 `HELD` 时同样可达。

**复现**（overlay 在 `internal/services/order` 包；fake `CheckOrderReady` 返回 `HELD` 行、fake `Confirm` 返回 `codes.Unavailable`，调用 `TccConfirmMarkPaid`）：

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac47_rev_ordrepro?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-ac47-order.json ./internal/services/order \
  -run 'TestReproAC47HeldConfirmTransientStaysPending' -count=1 -v
# --- FAIL: transient HELD confirm aborted the order:
#     status=CANCELLED err=FAILED_PRECONDITION: INVENTORY_NOT_READY: inventory cannot fulfill the order
#     (want PENDING_PAYMENT, retryable)
```

**测试真实性/缺口**：作者 `TestAC47DefiniteInventoryFailureCancelsOrder`/`TestAC47TransientInventoryFailureStaysPending` 只覆盖 `MarkPaid` 的**初始** `Confirm`（`ac47Inventory.CheckOrderReady` 直接返回 ready=true），没有覆盖 `checkOrderReady` 的 `HELD`/MISSING 分支；`TccConfirmMarkPaid` 的 abort 也没有用例。因此 B1 未被现有测试发现。

### B2 — D-11 对任何未处理 settlement 错误升级，非 Inventory 技术失败也会取消/退款（语义/资金）

**违反**：AC-47 第三条（D-11 的触发前提是 **Inventory 技术失败/超时未决**，超过等待上限才按明确失败）；人类决策 #1/#2；ADR §2.4（`ORDER_CANCELLED`/`DUPLICATE_PAYMENT`/`PAYMENT_AMOUNT_MISMATCH` 才转 DONE + 支付级退款，其他技术错误应重试）。

**代码**：

- `internal/services/payment/settlement.go:158-185`：`markPaidTCC` 失败 → `handleSettlementFailure`；只有 `handled=false`（订单不是 PAID/CANCELLED）时进入 D-11。该分支不检查失败原因/错误类别，任何 PENDING 订单的未处理错误（Order RPC 失败、TCC 失败、DB/退款命令失败等）在 `created_at` 超过 2h 后都调用 `CancelOrder(... Reason: "INVENTORY_NOT_READY")`，随后 `handleSettlementFailure` 看到 CANCELLED → `refundNonEffective("cancel")` → 任务 DONE。
- 对比 `handleSettlementFailure`（`:204-224`）只识别 `PAID/CANCELLED`，没有 inventory 错误分类；`markPaidTCC` 的错误在到达 worker 时已丢失“是否 inventory”上下文。
- 作者 `TestAC47D11EscalationCancelsAndRefunds`（`payment/ac47_d11_test.go:14-54`）用 `failMarkPaid: true`（fake `MarkPaid` 返回 `codes.Unavailable "order unavailable"`），不是 Inventory 失败；测试断言 fake 订单被 `CancelOrder` 置 CANCELLED、`pay:<no>:cancel` 退款、任务 DONE。这正是非 Inventory 失败被当成 D-11 的证据。

**可达性**：Order 服务/DB/TCC 的瞬时技术失败都会让 `markPaidTCC` 返回 `Unavailable`/`Internal`，订单仍 `PENDING_PAYMENT`；任务存在超过 2h（worker 停机、持续故障）即触发取消/退款。用户实际库存可能充足，订单却以“INVENTORY_NOT_READY”取消；`INVENTORY_NOT_READY` 的消息/原因不真实。

**复现**（overlay 在 `internal/services/payment` 包；3h 旧任务、fake `MarkPaid` 返回 `codes.Unavailable "order service unavailable"`、fake `CancelOrder` 记录 reason）：

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac47_rev_payrepro?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-ac47-payment.json ./internal/services/payment \
  -run 'TestReproAC47D11NonInventoryFailureMustNotCancel' -count=1 -v
# --- FAIL: non-inventory technical failure after D-11 cancelled the order
#     with reason "INVENTORY_NOT_READY"; AC-47 D-11 is inventory-only
#     （且 refunds 1 行）
```

**证据/测试真实性**：evidence 的“D-11 超时 → 3h 旧任务 → 取消订单 → refund → DONE”只证明机制；`TestAC47D11...` 的失败源是 Order unavailable，不是 Inventory 技术失败；D-11 的 AC-47 触发条件未被端到端验证。若人类确实要把 D-11 扩大到“任何 settlement 技术失败”，那是对 AC-47 的语义扩展，应回 Spec/人类决策并同步证据；否则应只对 Inventory 技术失败升级。

### B3 — D-11 的 `CancelOrder` 跨服务调用没有 Deadline，worker 可被挂起（fail-closed/可靠性）

**违反**：宪法 C1“跨服务调用必须有 Deadline/Timeout”；AC-47/INV-34 的 fail-closed（超时/异常不得静默放行，必须有界重试或持久补偿）；任务书重点 #3“超时后 CancelOrder 失败是否 fail-closed”。

**代码**：

- `internal/services/payment/settlement.go:169-171`：`svc.orders.CancelOrder(ctx, ...)` 直接使用 `runSettlementOnce` 传入的 worker `ctx`，没有 `context.WithTimeout`；`RunSettlementWorker`（`:125-141`）是单 goroutine 循环，`runSettlementOnce` 阻塞时该 worker 不再处理任何任务。
- 同一包内 `markPaidDirect` 使用 `orderCallTimeout=3s`（`service.go:52-53`、`tcc.go:109`），`markPaidTCC` 使用 10s（`tcc.go:36`）；D-11 的新调用没有对齐，属于新增的未限时跨服务调用。
- `handleSettlementFailure` 的 `GetOrder`（`:208`）也使用无 deadline 的 `ctx`（既有问题）；但 D-11 的新 `CancelOrder` 是本次新增，且位于资金/取消路径。

**可达性**：Order gRPC 连接/服务无响应（网络半开、进程暂停、下游过载）时，调用可能不返回；worker 循环停止，任务 lease 过期后另一实例可 claim，但本实例无法继续处理其它 payment；没有退款/告警，不能称 fail-closed。

**复现**（overlay 在 `internal/services/payment` 包；3h 旧任务、fake `CancelOrder` 阻塞在 channel，`ctx=context.Background()`）：

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_ac47_rev_payrepro?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-ac47-payment.json ./internal/services/payment \
  -run 'TestReproAC47D11CancelOrderHasNoDeadline' -count=1 -v
# --- FAIL: D-11 CancelOrder has no per-call deadline:
#     runSettlementOnce blocked on the Order call (>300ms) with context.Background()
```

## 4. 通过的检查（不构成 PASS 依据）

- **初始 `Confirm` 的明确失败**：`TestAC47DefiniteInventoryFailureCancelsOrder`（`NotFound`）断言 `MarkPaid` 错误含 `INVENTORY_NOT_READY`、订单 `CANCELLED`、status log reason、无 `order.paid`；PASS。
- **初始 `Confirm` 的技术失败**：`TestAC47TransientInventoryFailureStaysPending`（`Unavailable`）断言订单仍 `PENDING_PAYMENT`、错误不含 `INVENTORY_NOT_READY`；`TestAC47MarkPaidConfirmFailureCompensates`（非 gRPC `errors.New` → `Unknown`）断言补偿调用 1 次、订单 PENDING、无 paid 事件；PASS。
- **`CancelOrder` 状态语义**：`internal/services/order/service.go:433-440` 仅取消 `PENDING_PAYMENT`，`CANCELLED` 幂等返回，`PAID/SHIPPED/COMPLETED/CLOSED` 返回错误；`abortForInventory`/D-11 不会把 `PAID` 单取消（静态核对）。
- **`INVENTORY_NOT_READY` 只 message、未改 wire**：`apperr.Failed` + details；diff 无 `api/**`/proto；`CancelOrder` reason 同码。
- **D-11 时间语义**：`ensureSettlementTask` 与捕获同事务写 `created_at`；`claimSettlementTask` 读取；`TestAC47BeforeD11...`（now）不退款/不取消，`TestAC47D11...`（-3h）退款/任务 DONE；DB 往返实测 `time.Since(created_at)` 与 Go 本地时钟一致；`INVENTORY_NOT_READY_WAIT` 解析失败/≤0 回退 2h（代码，未单独测试）。
- **Ship 路径忽略 definite**：`order/settlement.go:344` 只用 error 阻断 `AuthorizeShipment`，不在 PAID/ALLOCATED 订单上 abort/退款；语义安全（AC-47 只约束 PAID 前结算）。
- **回归**：payment 全包 `-race` PASS、order 全包 `-race` PASS；AC-39/AC-41/AC-43/cancel/legacy 由全包覆盖通过；`orderPort` 新方法的所有测试 fake 已实现（`create_intent_test.go`、`t5_ac43_test.go`）。
- **范围/gofmt**：只 Order/Payment+测试+docs；无 Spec/ADR/迁移/proto；`gofmt`/`git diff --check` 干净。

## 5. 非阻断观察 / 测试缺口（记录，不作为本轮 blocker 依据）

1. **N1（plan 路径）**：plan 的允许路径只列 `order/{service.go,tcc.go}`，实际改 `order/settlement.go`（`AuthorizeShipment` 的 `checkOrderReady` 签名适配）与 `payment/ports.go`；属机械适配，plan 未同步。
2. **N2（证据断言）**：evidence 表“明确失败 … 补偿调用 1 次”对应 `TestAC47Definite...`，但该测试没有断言 `inventory.cancelCalls`；补偿断言在 `TestAC47MarkPaidConfirmFailureCompensates`（非 gRPC `errors.New`）里。证据表应把测试名/断言对齐。
3. **N3（D-11 测试真实性）**：`TestAC47D11...` 的 `failMarkPaid` 是 Order unavailable，不是 Inventory 技术失败；`ac43OrderPort.CancelOrder` fake 忽略 `Admin/Reason` 且无条件把订单置 CANCELLED（真实 `CancelOrder` 会拒绝 PAID）。测试证明了 D-11 机制，但没有证明 AC-47 的 Inventory 触发与真实取消语义。
4. **N4（测试缺口）**：无 `checkOrderReady` MISSING/HELD（B1）、`TccConfirmMarkPaid` abort、`abortForInventory` 的 `CancelOrder` 失败/PAID/CANCELLED 幂等、D-11 `CancelOrder` 失败（fail-closed）、`INVENTORY_NOT_READY_WAIT` 非法值/边界、`created_at` 零值的独立用例。
5. **N5（D-11 告警/可观测）**：仅 `logger.Error`，未接 metrics/告警通道；evidence 已声明 owner/expiry，属 AC-61 范围。
6. **N6（用户文案）**：`INVENTORY_NOT_READY` 由错误 message 承载，未改 BFF“库存不足，已退款”文案；evidence 已声明。
7. **N7（证据绑定）**：`payment-full-race.txt`/`order-full-race.txt` 只有一行 `ok`，无逐用例；`evidence.md` 的 head 为 `98534fb`，可接受，但合入前建议附可复跑命令/计数。
8. **N8（已知限制）**：evidence 已声明 TCC 端到端、取消竞态未覆盖；但**未声明** B1/B2/B3 相关的 HELD 分支、D-11 非 Inventory 触发、CancelOrder 无 deadline；需在修复后同步。

## 6. 未覆盖 / 审查边界

- TCC 启用下 Payment→DTM→Order 的真实端到端（`TccTry`/`TccConfirm`/`TccCancel`、D-11、inventory Try 失败、`TccConfirmMarkPaid` abort）。
- 跨实例 settlement worker 的 `FOR UPDATE SKIP LOCKED`/lease/D-11 竞态；`CancelOrder` 与用户取消、发货、退款准入的真实竞态。
- D-11 的 `CancelOrder` 失败/超时/半开连接、`INVENTORY_NOT_READY_WAIT` 非法值/边界、`created_at` 历史/零值。
- `checkOrderReady` 的 MISSING/HELD 的明确/技术两分支（B1 仅覆盖技术失败反例）、`AuthorizeShipment` 忽略 definite 的调用方语义。
- order.cancelled → Inventory 消费的端到端释放（INV-44）、Payment cancel 退款失败/重放。
- 渠道回调 ack/`ERRCODE-CLOSE-01` 映射；AC-47 仍 `未验证`；本报告不写 AC 状态、不批准合入/Release。

## 7. 结论与下一步

**FAIL（round 1/2；3 blocker）。** B1/B2/B3 均为库存失败/D-11 的实际缺陷：

1. B1：`HELD` 的 `Confirm` 技术失败被当成明确失败 → 订单取消/退款；违反 AC-47 技术失败重试与人类决策 #2。
2. B2：D-11 对任何未处理 settlement 错误升级 → 非 Inventory 失败被以 `INVENTORY_NOT_READY` 取消/退款；AC-47 D-11 只授权 Inventory 技术失败/超时。
3. B3：D-11 的新 `CancelOrder` 无 Deadline → worker 可被挂起，fail-closed/退款不可保证；违反 C1。

作者需在 plan 允许路径内修 B1–B3，并重跑受影响状态（初始/HELD 明确与技术失败、`TccConfirmMarkPaid` abort、D-11 前/后、非 Inventory 失败、CancelOrder 失败/超时、正常首笔、AC-39/41/43 回归）后提交绑定新 HEAD 的证据；不得用局部补丁绕过。按 `review-task.md` §6，下一轮由独立审查者复验 blocker + 相邻状态。**release_status: NOT RELEASE；AC-47 仍 `未验证`；合入/Release 由人类决定。**

---

# Round 2（2026-11-29，head `eb70148`；最终轮）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC47-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment）/ **代码** / **R3** |
| 任务书 base..head | `49c2e65..eb70148`（round 1 `98534fb`；round 2 `eb70148`） |
| 审查时仓库 HEAD | `eb70148`（`eb70148..0b54d5a` 仅 `evidence.md`/台账） |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只追加本段并更新台账该条） |
| 裁决 | **FAIL（round 2/2；2 blocker residual；B1 关闭）** |
| 未覆盖（SCOPED 边界） | TCC→DTM→Order 真实端到端；跨实例 worker；`CancelOrder`/取消/发货竞态；`TccConfirmMarkPaid` abort；`INVENTORY_NOT_READY_WAIT` 非法值/边界；`handleSettlementFailure` 的 `GetOrder` 超时；AC-47 仍 `未验证` |
| release_status | **NOT RELEASE**；本 round 2 FAIL 触发 review-task §6 的 2-FAIL 停止/分类 |

## R2.0 结论摘要

**B1 关闭；B2/B3 只关闭了声明的一半，仍有 2 个 blocker。** 作者 round 2 测试全通过（payment 3/3、order 4/4），全包 `-race` PASS（payment 19.014s、order 345.220s）。独立 overlay：

- **B1 关闭**：`order/service.go:939-948` 的 `HELD` 分支改用 `definiteInventoryFailure(cerr)`；技术失败返回 `Unavailable`，`TccConfirmMarkPaid`/`MarkPaid` 不再 abort。作者 `TestAC47HeldConfirmTransientStaysPending` 与审查者 overlay 均 PASS（订单仍 `PENDING_PAYMENT`，非 definite 文案）。
- **B2 残留（false negative，资金）**：`isInventoryFailure` 仅匹配 message 含 `INVENTORY_NOT_READY`（`payment/settlement.go:280-284`）。`MarkPaid` 的**初始 `Confirm` 循环**技术失败返回 `"confirm inventory before payment: <inventory error>"`（`order/service.go:708`），不保证含该 token；真实 `Unavailable "inventory unavailable"` 时 D-11 不触发，任务重试到 `FAILED_PERMANENT`，无退款。作者 positive D-11 测试用 `markPaidErr` 人工构造 token，未覆盖此真实路径。
- **B3 残留（未覆盖所有 D-11 跨服务调用）**：`CancelOrder` 已加 `context.WithTimeout(ctx, orderCallTimeout)`（`settlement.go:169-174`，overlay 确认有 deadline），但 D-11 分支随后调用的 `handleSettlementFailure`（`:208`）仍用无 deadline 的 `GetOrder`；`markPaidDirect` 错误路径的 `GetOrder`（`tcc.go:113`）同样无 deadline。Order 服务挂起时 worker 仍被阻塞，`CancelOrder` 的 3s 超时覆盖不到。
- 按 `review-task.md` §6，round 1 FAIL + round 2 FAIL 的同一 B2/B3 根因触发 **2-FAIL 停止/分类**，不做第三版局部补丁。

## R2.1 独立复跑

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_ac47_r2_pay?parseTime=true' go test -race ./internal/services/payment -run 'TestAC47' -count=1 -v
# PASS TestAC47D11EscalationCancelsAndRefunds / TestAC47BeforeD11RetriesWithoutRefund / TestAC47D11NonInventoryFailureDoesNotCancel
TEST_MYSQL_DSN='.../mall_ac47_r2_ord?parseTime=true' go test -race ./internal/services/order -run 'TestAC47' -count=1 -v
# PASS MarkPaidConfirmFailureCompensates / DefiniteInventoryFailureCancelsOrder / TransientInventoryFailureStaysPending / HeldConfirmTransientStaysPending
TEST_MYSQL_DSN='.../mall_ac47_r2_payfull2?parseTime=true' go test -race ./internal/services/payment -count=1
# ok 19.014s（作者 13.4s）
TEST_MYSQL_DSN='.../mall_ac47_r2_ordfull2?parseTime=true' go test -race ./internal/services/order -count=1
# ok 345.220s（作者 314s）
```

- B1 overlay：`TestReproAC47R2HeldConfirmTransientStaysPending` **PASS**。
- B2 非 Inventory overlay：`TestReproAC47R2NonInventoryDoesNotCancel` **PASS**（不取消/不退款）。
- B2 初始 `Confirm` overlay：`TestReproAC47R2InitialConfirmTransientMissedByD11` **FAIL**（无 `CancelOrder`/退款）。
- B3 `CancelOrder` deadline overlay：`TestReproAC47R2D11CancelOrderDeadline` **PASS**。
- B3 post-cancel `GetOrder` overlay：`TestReproAC47R2D11PostCancelGetOrderNoDeadline` **FAIL**（worker 阻塞 >300ms）。
- `gofmt -l`/`git diff --check` 无输出；范围仍只有 Order/Payment+测试+docs（无 Spec/ADR/迁移/proto）。

## R2.2 B1–B3 逐条

| Blocker | 代码 | 结论 |
|---|---|---|
| B1 HELD Confirm 技术失败 | `order/service.go:939-948`（`definiteInventoryFailure(cerr)`；transient → `Unavailable`） | **关闭**；overlay/作者测试 PASS |
| B2 D-11 仅 Inventory 失败 | `payment/settlement.go:169` + `isInventoryFailure:280-284` | **残留**：初始 `Confirm` 技术失败无 token → 不升级；message 依赖误判/漏判 |
| B3 CancelOrder deadline | `payment/settlement.go:169-174`（`context.WithTimeout`） | **部分**：`CancelOrder` 有 deadline；`handleSettlementFailure` `GetOrder`（`:208`）/`markPaidDirect` `GetOrder`（`tcc.go:113`）无 deadline |

### B2 residual — `isInventoryFailure` 漏判初始 `Confirm` 的 Inventory 技术失败（资金）

**违反**：AC-47 第三条（Inventory 技术失败/超时未决 → 持续重试，超过 D-11 按明确失败退款/取消）；人类决策 #2。

**代码**：

- `order/service.go:705-708`：初始 `inventory.Confirm` 的技术失败（如 `Unavailable`）返回 `apperr.Unavailable("confirm inventory before payment: "+err.Error(), err)`，message 是否含 `INVENTORY_NOT_READY` 取决于 Inventory 的 `Confirm` 错误文本。
- `payment/settlement.go:280-284` `isInventoryFailure` 只做 `strings.Contains(err.Error(), "INVENTORY_NOT_READY")`；`markPaidDirect` 的 `mapOrderError`（`tcc.go:126-137`）把该错误映射成 `apperr.Unavailable("order service unavailable", err)`，若初始 Confirm 错误不含 token，D-11 分支不执行。
- 结果：任务继续 `releaseSettlementTask`，`attempts` 到 10 → `FAILED_PERMANENT`；订单 PENDING、捕获资金不退款，AC-47 D-11 的 2h 终态未实现。

**可达性**：`MarkPaid` 对每个 item 的初始 `Confirm` 是 direct 路径的第一道库存调用；Inventory 瞬时 `Unavailable` 是 AC-47 的典型技术失败；`PAYMENT_TCC_ENABLED=false` 回退或 TCC 外的 direct 路径均可达。TCC 路径的 Inventory Try 技术失败同样不保证携带 token（TCC 端到端未覆盖）。

**复现**：

```bash
TEST_MYSQL_DSN='.../mall_ac47_r2_payrepro?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-ac47-payment-r2.json ./internal/services/payment \
  -run 'TestReproAC47R2InitialConfirmTransientMissedByD11' -count=1 -v
# --- FAIL: D-11 missed the inventory technical failure from the initial Confirm loop:
#     no CancelOrder (message-based isInventoryFailure false)
```

**测试真实性**：作者 `TestAC47D11EscalationCancelsAndRefunds` 用 `markPaidErr: status.Error(codes.Unavailable, "INVENTORY_NOT_READY: inventory confirmation temporarily failed")`，是人工 token；真实初始 `Confirm` 错误是 `"confirm inventory before payment: ..."`。`TestAC47D11NonInventoryFailureDoesNotCancel` 只证明“无 token 不升级”，没有证明“有 inventory 技术失败但无 token 时应升级”。

### B3 residual — D-11 的 `handleSettlementFailure.GetOrder` 仍无 deadline（fail-closed）

**违反**：宪法 C1“跨服务调用必须有 Deadline/Timeout”；AC-47/INV-34 fail-closed；任务书 #3“B3 的超时是否覆盖所有 D-11 跨服务调用”。

**代码**：

- `payment/settlement.go:169-174`：`CancelOrder` 已用 `callCtx, cancelOrder := context.WithTimeout(ctx, orderCallTimeout)`；但 `:179` 之后 `handleSettlementFailure(ctx, in)` 内的 `s.orders.GetOrder(ctx, ...)`（`:208`）仍用无 deadline 的 worker `ctx`。
- `payment/tcc.go:113` 的 `markPaidDirect` 错误路径 `GetOrder(ctx, ...)` 同样无 deadline；在 D-11 之前就可达。
- 结果：Order 服务半开/挂起时，`CancelOrder` 的 3s 超时结束后，worker 仍可能阻塞在 `GetOrder`；`RunSettlementWorker` 单循环停止，无法处理其它任务/退款/告警。

**复现**：

```bash
TEST_MYSQL_DSN='.../mall_ac47_r2_payrepro?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-ac47-payment-r2.json ./internal/services/payment \
  -run 'TestReproAC47R2D11PostCancelGetOrderNoDeadline' -count=1 -v
# --- FAIL: D-11 post-CancelOrder GetOrder has no deadline: worker still blocked (>300ms)
```

**测试真实性/证据**：作者 evidence 的 B3 修复只写“代码审查（调用点）”，没有 B3 测试；`TestAC47...` 的 fake `GetOrder` 立即返回，不会暴露无 deadline。

## R2.3 回归/通过的检查

- **B1 关闭**：`TestAC47Held...` + overlay PASS；`checkOrderReady` 的 `HELD` 技术失败返回 `Unavailable`，订单 PENDING，不 abort。
- **初始 `Confirm` 明确/技术**：`TestAC47Definite...`（NotFound→CANCELLED/INVENTORY_NOT_READY）、`TestAC47Transient...`（Unavailable→PENDING）PASS；`definiteInventoryFailure` 新增的 apperr 码（NotFound/Conflict/InvalidArgument/FailedPrecondition）使 AC-48 既有 `apperr.Failed` 用例仍走 definite，order 全包 PASS。
- **D-11 前/后**：`TestAC47Before...` 不退款/不取消；`TestAC47D11...` 3h 旧任务 → fake CANCELLED → `pay:<no>:cancel` → DONE（但 fake 错误含人工 token，见 B2 residual）。
- **D-11 非 Inventory**：`TestAC47D11NonInventoryFailureDoesNotCancel` PASS；`isInventoryFailure` 对 `"order unavailable"` 不升级。
- **`CancelOrder` deadline**：overlay 确认 `context.WithTimeout` 生效；`CancelOrder` 仅 PENDING、CANCELLED 幂等、PAID/SHIPPED/... 拒绝。
- **回归**：payment 全包 `-race` PASS、order 全包 `-race` PASS；AC-39/AC-41/AC-43/cancel/legacy 随全包通过；`INVENTORY_NOT_READY` 仍只 message、无 wire。
- **范围**：`49c2e65..eb70148` 只 Order/Payment+测试+docs；无 Spec/ADR/迁移/proto；`gofmt`/`git diff --check` 干净。

## R2.4 非阻断观察 / 测试缺口

1. **`isInventoryFailure` 的 message 依赖**：除了 B2 的 false negative，还可能 false positive（任何错误文本含 `INVENTORY_NOT_READY` 即升级，包括非 Inventory 的包装错误）；更稳的判据应是显式错误类型/码（例如 Order 侧返回可分类的 sentinel/错误码），而不是字符串。
2. **B1 transient message 含 definite token**：`checkOrderReady` 技术失败返回 `apperr.Unavailable("INVENTORY_NOT_READY: ... temporarily failed")`；这既让 D-11 gate 命中，也把 AC-47 的 definite 码放进 transient message；BFF/用户可能按 message 误读。属于与 B2 相关的语义混用。
3. **`definiteInventoryFailure` apperr 码不全**：新增 apperr NotFound/Conflict/InvalidArgument/FailedPrecondition，但未覆盖 apperr `CodeRateLimited`（gRPC ResourceExhausted，人类决策的 definite）；in-process `apperr.RateLimited` 会被当 transient。生产 Inventory 走 gRPC，影响有限。
4. **B1 测试的 item 缺失**：`TestAC47HeldConfirmTransientStaysPending` 用 `seedTccPendingOrder` 但未 `seedLegacyItem`，`checkOrderReady` 的 HELD line 来自 fake；覆盖了 HELD 分支，但不是完整订单行。
5. **B3 无测试**：evidence 的 B3 只有“代码审查”；未覆盖 `CancelOrder` 超时/失败、`handleSettlementFailure.GetOrder` 挂起、`markPaidDirect.GetOrder` 挂起。
6. **D-11 正例测试的 token 是人工构造**（B2）；没有真实的 Order `MarkPaid` 初始 Confirm 技术失败到 Payment D-11 的端到端。
7. **evidence 已知限制**仍只列 TCC/取消竞态；未列 B2 初始 Confirm false negative、B3 GetOrder 无 deadline、`isInventoryFailure` 脆弱性；需在修复后同步。
8. **plan 允许路径**仍只列 `order/{service.go,tcc.go}`，实际改 `order/settlement.go`/`payment/ports.go`（机械适配，N1 沿袭）。

## R2.5 未覆盖 / 边界

- TCC 启用下 Payment→DTM→Order 端到端（`TccConfirmMarkPaid` abort、TCC Inventory Try 技术失败、TCC cancel 竞态）。
- 跨实例 settlement worker、`CancelOrder` 与用户取消/发货/退款的真实竞态。
- `handleSettlementFailure.GetOrder`/`markPaidDirect.GetOrder` 的超时与挂起；`INVENTORY_NOT_READY_WAIT` 非法值/边界；`created_at` 零值/历史任务。
- `order.cancelled → Inventory` 消费的端到端释放（INV-44）；Payment cancel 退款失败/重放；渠道 ack/`ERRCODE-CLOSE-01`。
- AC-47 仍 `未验证`；本报告不写 AC 状态、不批准合入/Release。

## R2.6 结论

**FAIL（round 2/2；2 blocker residual；B1 关闭）。** B1 的 HELD 分类已修；B2 的 `isInventoryFailure` 仍有 **初始 `Confirm` 技术失败漏判**（任务重试到 FAILED_PERMANENT，无 D-11 退款）；B3 的 `CancelOrder` deadline 已加，但 `handleSettlementFailure`/`markPaidDirect` 的 `GetOrder` 仍无 deadline（worker 可被挂起）。两者均为 AC-47 资金/fail-closed 路径的实际缺陷。

按 `review-task.md` §6，round 1 FAIL + round 2 FAIL 的同一 B2/B3 根因触发 **2-FAIL 停止**；人类需在“实现错误/证据不足/设计问题/契约缺口/环境”中分类并决定后续（不得第三版局部补丁）。**release_status: NOT RELEASE；AC-47 仍 `未验证`；合入/Release 由人类决定。**

---

# Round 3（人类按宪法 20 分类并授权**针对性重置**后的 reset round 1；head `94311e2`）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC47-01` |
| 级别 / 阶段 / 风险层 | 实现变更（Order + Payment + platform/inventoryfail）/ **代码** / **R3** |
| 任务书 base..head | `49c2e65..94311e2`（round 1 `98534fb`；round 2 `eb70148`；reset round 3 `94311e2`） |
| 审查时仓库 HEAD | `94311e2`（`94311e2..9287a7c` 仅 `evidence.md`/台账） |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只追加本段并更新台账该条） |
| 裁决 | **SCOPED-PASS（reset 后 1/2；0 blocker；B2/B3 关闭）** |
| 未覆盖（SCOPED 边界） | TCC 启用下 Payment→DTM→Order 真实端到端（Inventory TCC Try、`TccConfirmMarkPaid` abort、TCC cancel 竞态）；跨实例 worker；取消/发货竞态；`AuthorizeShipment` 的 checkOrderReady 错误未加 marker；`abortForInventory` 的 `CancelOrder` 失败未保留 marker；`VerifyPayment`/`TccQueryMarkPaid` 非 worker 无 deadline；`markPaidTCC` 的 DTM `TCC` 调用仍用 worker `ctx`；`inventoryfail.Is` 仍是 message 判据 |
| release_status | **NOT RELEASE**；AC-47 仍 `未验证`；本裁决不批准合入/Release |

## R3.0 重置授权

人类按宪法 20 对 round 2 的 2-FAIL 分类，授权**针对性重置**（B2 用共享 inventory marker、B3 给 worker `GetOrder` 加 deadline）。本段是 reset 后的 **round 1/2**，不是对 round 2 的第三版局部补丁；round 1/2 记录保留。B1 在 round 2 已关闭，本段复核未回退。

## R3.1 B2 关闭（独立复验）

- **共享 marker**：`internal/platform/inventoryfail/inventoryfail.go` 提供 `Marker/Mark/Is`；Order 的初始 `Confirm` 瞬态（`order/service.go:712`）、`checkOrderReady` RPC 瞬态（`:920`）、HELD 瞬态（`:945`）、`abortForInventory`（`:620`）均使用 `inventoryfail.Mark`；Payment 的 `isInventoryFailure` 改为 `inventoryfail.Is`（`payment/settlement.go:284`）。
- **Order overlay**：`TestReproAC47R3InitialConfirmTransientMarker` **PASS**（初始 `Confirm` 技术失败携带 marker，订单 `PENDING_PAYMENT`）。
- **Payment overlay**：`TestReproAC47R3InitialConfirmMarkerD11` **PASS**（3h 旧任务 + marker → `CancelOrder`、`pay:<no>:cancel` 退款、任务 `DONE`）。
- 作者测试：`TestAC47TransientInventoryFailureStaysPending` 已改为断言瞬态错误**携带** marker；`TestAC47D11EscalationCancelsAndRefunds` 用 `inventoryfail.Mark`；均 PASS。
- **残留（非阻断）**：`inventoryfail.Is` 仍是 `strings.Contains` message 判据（共享常量已消除 Order/Payment 漂移，但非 Inventory 错误若含该文本仍可能误标）；`AuthorizeShipment` 的 `checkOrderReady` 错误未加 marker（ship 路径，不进入 D-11）；`abortForInventory` 的 `CancelOrder` 失败返回 `apperr.Internal` 未保留 marker（definite 失败 + 取消技术失败，D-11 不会升级，订单保持 PENDING/重试，fail-closed 人工）。

## R3.2 B3 关闭（独立复验）

- `handleSettlementFailure` 的 `GetOrder` 已用 `context.WithTimeout(ctx, orderCallTimeout)`（`payment/settlement.go:212-215`）；`markPaidDirect`/`markPaidTCC` 错误路径的 `GetOrder` 同样（`tcc.go:89-91`、`:118-120`）；`CancelOrder` 保留 deadline（`settlement.go:169-174`）；`markPaidTCC` 初始 `GetOrder` 为 10s（`:36-38`），`MarkPaid` 为 3s（`:112-114`）。
- 作者 `TestAC47D11GetOrderHasDeadline`（hung Order）**PASS**，实测 3.21s（≤ `orderCallTimeout+2s`）。
- 审查者 overlay `TestReproAC47R3D11PostCancelGetOrderDeadline` **PASS**（3.22s，post-cancel `handleSettlementFailure.GetOrder` 有界）。
- **残留（非阻断）**：`VerifyPayment`（operator RPC）的 `GetOrder`/`TccQueryMarkPaid` 仍无 deadline，但不在 settlement worker 路径；`markPaidTCC` 的 `s.tcc.client.TCC(ctx, ...)`（`tcc.go:67`）仍用 worker `ctx`（DTM 跨服务调用无 deadline），属 TCC 端到端未覆盖范围，非本轮 B3 的 Order 调用。

## R3.3 回归/证据

```bash
# AC-47 定向
payment 4/4 PASS（D11 / BeforeD11 / NonInventory / GetOrderDeadline）
order   4/4 PASS（Compensates / Definite / Transient / Held）
# 全包
payment -race PASS 15.895s（作者 14.5s）
order   -race PASS 219.222s（作者 237s）
```

- AC-39/AC-41/AC-43/cancel/legacy 随全包通过；`CheckOrderReady`/`CancelOrder`/`PAID/ALLOCATED` 正常路径未回退。
- `gofmt -l`/`git diff --check` 无输出；`49c2e65..94311e2` 只含 Order/Payment/`platform/inventoryfail`+测试+docs，无 Spec/ADR/迁移/proto；`94311e2..9287a7c` 仅 evidence/台账。
- evidence 仍声明 TCC 端到端、跨实例 worker、取消竞态未覆盖（符合任务书 #5）；但“Order 所有库存失败消息统一加标记”不严格成立（见 R3.4）。

## R3.4 inventoryfail 覆盖 / 误标检查

| 出口 | 是否带 marker | 结论 |
|---|---|---|
| 初始 `Confirm` 明确（→`abortForInventory`） | 是 | 通过 |
| 初始 `Confirm` 瞬态 | 是（B2 修复） | 通过；Payment D-11 可识别 |
| `checkOrderReady` RPC 明确/瞬态 | 明确→abort marker；瞬态 marker | 通过（Payment 只见 abort/瞬态） |
| `checkOrderReady` HELD 明确/瞬态 | 明确→abort marker；瞬态 marker | 通过 |
| `checkOrderReady` `!ready` 无 lines / MISSING | 错误本身未标；`definite→abortForInventory` 标 | 通过（ship 路径见下） |
| `TccConfirmMarkPaid` | 复用 `checkOrderReady`；明确 abort、瞬态 marker | 通过（TCC 端到端未覆盖） |
| `AuthorizeShipment` 的 `checkOrderReady` | **否** | 非 D-11 路径（PAID 后发货），仅阻断发货；不误退款 |
| `abortForInventory` 的 `CancelOrder` 失败 | **否**（`apperr.Internal`） | 残留：definite 失败 + 取消技术失败；D-11 不升级；fail-closed/人工 |
| Inventory `TccTryConfirm` 错误（TCC Try） | **否**（Inventory 服务未使用该 package） | TCC 端到端未覆盖；D-11 可能漏判（known limitation） |

**误标风险**：`inventoryfail.Is` 只按 message 含 `INVENTORY_NOT_READY`；共享常量消除了 Order/Payment 漂移，但非 Inventory 错误若包装了该文本仍可能误标。当前 Order 的 Payment-visible 库存出口均使用共享 marker；未发现明显非库存来源。

## R3.5 未覆盖 / 边界

- TCC 启用下 Payment→DTM→Order 端到端：Inventory TCC Try、`TccConfirmMarkPaid` abort、TCC cancel 竞态；`markPaidTCC` 的 DTM `TCC` 调用仍用 worker `ctx`（无 deadline）。
- 跨实例 settlement worker（`FOR UPDATE SKIP LOCKED`/lease）、`CancelOrder` 与用户取消/发货/退款竞态；`order.cancelled → Inventory` 消费的端到端释放。
- `AuthorizeShipment`/`abortForInventory` CancelOrder 失败/`VerifyPayment` 的 marker/deadline 边界；`INVENTORY_NOT_READY_WAIT` 非法值/边界；`inventoryfail` 非 message 判据的硬化。
- AC-47 仍 `未验证`；本报告不写 AC 状态、不批准合入/Release。

## R3.6 结论

**SCOPED-PASS（reset 后 1/2；0 blocker；B2/B3 关闭）。** B2 的共享 `inventoryfail` marker 使初始 `Confirm` 瞬态/readiness/HELD/abort 的 Payment-visible 出口可被 D-11 识别；B3 的 `handleSettlementFailure`/`markPaidDirect`/`markPaidTCC` 错误 `GetOrder` 与 `CancelOrder` 均已有界（author test 3.21s、overlay 3.22s）。全包 `-race`、AC-47 定向、回归均 PASS；未发现新资金/状态迁移缺陷。

剩余均为已列明的未覆盖/残留（TCC 端到端、跨实例 worker、取消竞态、`AuthorizeShipment`/abort 失败 marker、DTM `TCC` 调用 deadline、message 判据），不构成 reset round 1 的 blocker。**release_status: NOT RELEASE；AC-47 仍 `未验证`；合入/Release 由人类决定。**
