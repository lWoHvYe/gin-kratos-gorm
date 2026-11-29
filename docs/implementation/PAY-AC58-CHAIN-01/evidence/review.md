# PAY-AC58-CHAIN-01 — 独立 R3 code-only 审查（round 1 FAIL → round 2 SCOPED-PASS）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-01` |
| 级别 / 阶段 / 风险层 | 实现变更（test-only）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `31ef2b9..ef84037`（round 2；round 1 为 `31ef2b9..ceb0553`；区间另含已审 `GOV-AB-MODE-01` 的 `9aaaeba`/`b8cab9b`） |
| 审查时仓库 HEAD | `027bf7c`（代码 HEAD `ef84037`；round 1 时为 `5fb16b1`/`ceb0553`） |
| 审查者 | `reviewer-ac58-chain-01`（独立 subagent；未参与写作；只读代码/文档，除本报告与台账外未改文件） |
| 裁决 | **SCOPED-PASS（round 2/2）**；round 1 = FAIL（B1–B3） |
| R3 未决 | 0 blocker；非阻断 N2/N10 等；未覆盖见 §0A/§6 |
| release_status | **NOT RELEASE**；本裁决不批准合入 |

## 0A. Round 2 复审结论（最终）

**SCOPED-PASS（round 2/2；0 blocker）**。round 1 的 B1/B2/B3 关闭；未覆盖见本段与 §6。

### 关闭核对

- **B1 关闭**：`evidence.md:70` 已改为“未在测试内完成 Payment 退款执行；**AC-55 在 SPEC-0002 §15 仍为未验证**，因此本 change 不声称退款完成有证据”；
  `spec.md:1095` 的 AC-55 状态不变；台账该条已改。`grep -n "AC-55" docs/implementation/PAY-AC58-CHAIN-01/evidence/evidence.md`
  不再有“AC-55 覆盖”式表述。
- **B2 关闭**：`plan.md:35` 已把 `orders.refund_state` 归 `BlockShipmentForRefund`（`settlement.go:449-457`），
  明确“本测试不置位”；`orders.status` 行仍 `PAID`（`AdmitRefund` 不改生命周期）；测试不查 `refund_state`，
  与模型一致（`ac58_chain_test.go` 仅在种子 INSERT `:196,209` 出现该列）。
- **B3 最低关闭**：超额负例真实——`ac58_chain_test.go:324-337` 的 `AS-CHAIN-OVER` 5000 被拒，
  `AdmitRefund` 在 `amount+reserved > captured-refunded` 处返回错误且零写（`refund_admission.go` 该校验在 Tx 写之前）；
  幂等重放真实——`:284-291` 走 terminal 分支（`refund_admission.go:381-388` + `classifyExistingAdmission:158-175`），
  重放不新增行。
- **但“并发重复”不是首单竞态（非阻断，必须如实标注）**：两条 goroutine（`:292-323`）在已有 terminal admission
  **之后**调用，二者都命中 `findRefundAdmission` → `existingAdmissionTerminal` → `admissionReply` 的只读快路径，
  未进入 Tx/行锁/重复插入；`ledger 1/1` 在并发前已是 1/1，故该断言不是恒假，但对“首单并发”是**恒真/无覆盖**。
  不得据此声称覆盖了准入并发；first-admission race 列入未覆盖。
- **N2 未落地（非阻断）**：commit `ef84037` 消息称 `SetMaxOpenConns(1)`，但
  `grep -n "SetMaxOpenConns" internal/integration/ac58_chain_test.go` 无命中；`chainDB` 仍用 `sql.Open` 池
  （`:94-109`），依赖单线程复用 idle 连接。N2 仍是非阻断，commit message 该句不准确。
- **证据 head（记账）**：`evidence.md:10` 仍写 `head = ceb0553`（round 1）；round 2 的 `chain-race.txt` 在
  `ef84037` 提交，可 `git log -1 -- docs/implementation/PAY-AC58-CHAIN-01/evidence/chain-race.txt` 追溯，
  但证据表未写 `ef84037`，建议补。

### 复核（round 2）

```bash
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_chain?parseTime=true' \
  go test -race ./internal/integration -run 'TestAC58' -count=3 -v
# 3 RUN / 3 PASS / 0 SKIP（HEAD 027bf7c，代码 ef84037）
env -u TEST_MYSQL_DSN go test ./internal/integration -run TestAC58 -v   # 1 SKIP
```

- `gofmt -l` 空；`go vet ./internal/integration` 干净；`scripts/check-architecture.sh` → `[arch] OK`。
- `git diff 31ef2b9..ef84037 -- internal/ ':!internal/integration' migrations/ specs/ api/` 为空；
  `git show --name-only ef84037` 仅 test + 4 个 docs。**未越界。**

### 未覆盖（SCOPED-PASS 边界）

1. **首单并发**（两请求同时首次 `AdmitRefund`）、退款与发货并发、`CancelIfCreated` 的
   `TRANSIENT_ERROR`/`ALREADY_SHIPPED`、`PRE_SHIP_REVOKED`、partial、`RESOLVED_REJECTED`。
2. **AfterSales 因果边**：`CreateAfterSale`/`Refund`/worker、`shipment.dispute_resolved` 消费、
   `BlockShipmentForRefund`（`refund_state=REFUNDING`）。
3. **Payment 退款执行**：`Payment.Refund`、`refund_applications` 到 `DONE`；AC-55 仍 `未验证`。
4. **订单侧投影来源**：`SHIPPED`/`CONSUMED` 是 SQL 种子，不是 Fulfillment 事件投影；多组/多仓/承运商签收/
   跨实例/网络分区。
5. **迁移 harness 故障注入**：单 session 保证仍依赖池复用（N2），未做迁移中断/DB 不可达故障。

### AC 状态

- AC-58 仍按 SPEC-0002 §15.1 `未验证`（任务书 Spec 只读，本审不改）；本 SCOPED-PASS **不是** AC-58
  AC-VERIFIED，也不是 Release。

## 0. Round 1 结论（历史）

**FAIL（round 1/2）**。harness 本体可复跑通过，真实迁移、真实 Fulfillment/Order 服务成立，
AC-58 的 7 项正向断言都由真实服务产生并经 DB 直读验证（见 §4）。阻断不在“测试跑不通”，而在
**证据/模型与仓库事实不符**：

- **B1**：`evidence.md:67` 与审查时台账 `review-tracking.md:9` 称“退款完成由 **AC-55 证据**覆盖”，但
  SPEC-0002 §15.1 `spec.md:1095` 的 AC-55 是 **未验证 / 无证据**。这是对未覆盖范围的虚假覆盖声明。
- **B2**：`plan.md:34` 的模型表把 `orders.refund_state → REFUNDING` 的后置归给 `AdmitRefund`；
  `AdmitRefund` 不写 `orders`（`refund_admission.go` 无 `UPDATE orders`），实际写入者是
  `BlockShipmentForRefund`（`settlement.go:413,449-457`），本测试既未调用也未断言。
- **B3**：R3 证据只有 happy path，没有并发/故障注入或等价负例，也没有人类书面豁免（宪法 12、
  `docs/development.md:97`、`review-task.md:64`）。

B1/B2 是文档/模型修正即可关闭；B3 需要补一个负例或取得书面豁免。三者关闭后，按本 change 的
**声明边界**可给 SCOPED-PASS（未覆盖清单见 §6），但 AC-58 整体仍不得标 AC-VERIFIED。

## 1. 审查方法与独立复跑

> 说明：§1–§10 为 **round 1** 的记录（保留审计轨迹）；round 2 的复核与最终裁决见 §0A。

- 先独立读 Spec/ADR/宪法/AGENTS/review-task/开发指南与目标代码，再读作者 plan/tasks/evidence；
  作者自述只作输入，不作证据。
- 复跑（本机 MySQL `mysql-unicorn`，审查时 HEAD `5fb16b1`，代码 HEAD `ceb0553`）：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_order_chain?parseTime=true' \
  go test -race ./internal/integration -run 'TestAC58' -count=1 -v
# === RUN … --- PASS (4.37s) ; ok gin-kratos-gorm/internal/integration 5.530s
```

- 负向环境复跑：`env -u TEST_MYSQL_DSN go test ./internal/integration -run TestAC58 -v`
  → `--- SKIP`（`ac58_chain_test.go:182-185`），**SKIP 未计为 PASS**，符合要求。
- `gofmt -l` 空；`go vet ./internal/integration` 干净；`scripts/check-architecture.sh` → `[arch] OK`。
- 越界核对：`git diff 31ef2b9..ceb0553 -- internal/ ':!internal/integration' migrations/ specs/ api/`
  为空；`git show --name-only ceb0553` 仅 `internal/integration/ac58_chain_test.go` 与
  `docs/implementation/PAY-AC58-CHAIN-01/evidence/chain-race.txt`。**未改生产代码/迁移/Spec/ADR。**
- 审查者未改动任何代码/测试/迁移/配置；仅新增本报告并更新台账该条。

## 2. 独立事实核对

| 事实 | 仓库事实 | 结论 |
|---|---|---|
| 两个 disposable DB | `ac58_chain_test.go:186-187` 用 `mall_chain_order_t` / `mall_chain_fulfillment_t`；`chainDB` drop/create（`:85-90`），`t.Cleanup` 删库（`:114-122`） | 成立 |
| 真实迁移 | `runMigrations` 以 `filepath.Glob(migrations/<svc>/*.sql)` 逐文件执行（`:126-140`），无内联 DDL；测试 INSERT 只作事实夹具 | 成立（局限见 N2/N3） |
| `DELIMITER`/`PREPARE`/`multiStatements` | `runSQLScript` 处理 `DELIMITER`（`:144-175`）；`multiStatements=true` 仅给迁移连接（`:97-107`）；迁移 `0014/0020/0018` 等实际执行成功 | 成立（N2：非单 session 保证） |
| Fulfillment 真实服务 | `fulfillment.New(fulfillmentDB, nil, logger, &chainOrderClient{…})`（`:219-221`），调用真实 `ConfirmReceipt`/`OpenReceiptDispute`/`ResolveReceiptDispute`（`:226-239`） | 成立 |
| Order 真实服务 | `order.New(orderDB, …)` + `EnableSettlementClients`（`:243-244`），调用真实 `AdmitRefund`（`:245-253`） | 成立 |
| 跨服务因果 | Order 侧 `AdmitRefund` 不读 Fulfillment DB/服务；`order_fulfillment_groups.SHIPPED` 与 permit `CONSUMED` 是测试 SQL 种子（`:207-216`），不是 Fulfillment 事件/投影结果 | **仅两段独立验证，非因果链**（作者已声明不接 AfterSales，但 plan/evidence 未把“Order 投影为夹具”写成未覆盖） |
| `source=aftersale` | `AdmitRefund` 仅用 `source` 判定 `system_zero` 与 TCC（`refund_admission.go:347,595`）；`aftersale` 在 POST 路径无行为差异 | **不是 AfterSales 边界的模拟**，只是请求字段 |
| 负例/故障 | 测试只有一条成功路径（`:245-253`）；fake 端口均无错误分支（`:30-60`） | 不满足 R3 证据要求（B3） |

## 3. 模型（变更 + 相邻）

| 事实/状态 | 所有者 | 迁移/后置条件 | 触发（本测试） | 权威 | 本测试核对 |
|---|---|---|---|---|---|
| `shipment_receipts` 1 行保留 | Fulfillment | 主键唯一；UPHELD 后不删 | `ConfirmReceipt`（`:226`） | SPEC-0002 AC-58 / SPEC-0001 P-07 / ADR-0005 §576-579 | ✔ `COUNT(*)=1`（`:286-291`），DB 直读 |
| `shipments.status` | Fulfillment | `SHIPPED → RECEIVED`，争议不回退 | `ConfirmReceipt` | 同上 | ✔ `RECEIVED`（`:293-301`） |
| `delivery_disputes.status` | Fulfillment | `OPEN → RESOLVED_UPHELD` | `Open`/`Resolve`（`:229-239`） | AC-58；ADR-0005 §577-579 | ✔ 按返回 id 直读（`:296-301`） |
| `order_refund_admissions.result/state` | Order | `POST_SHIP_ALLOWED` 一行 | `AdmitRefund` | SPEC-0002 AC-50/58 | ✔ reply + DB 行（`:251-263`） |
| `order_refund_commitments.state` | Order | `RESERVED` | `AdmitRefund` | AC-50/62 | ✔（`:265-271`） |
| `orders.status` | Order | `AdmitRefund` 不写；仍 `PAID` | 种子 + 断言不变 | AC-58 | ✔（`:273-281`）；属“不改写”断言，合理 |
| `order_shipping_permits.state` | Order | POST 不改；仍 `CONSUMED` | 种子 + 断言不变 | AC-50/62 | ✔（`:276-281`） |
| `orders.refund_state` / 组 `refund_state` | Order | 实际写入者 `BlockShipmentForRefund`（`settlement.go:449-457`），**不是** `AdmitRefund` | 本测试未调用 | AC-58 相邻（售后流程） | **✘ 未断言；`plan.md:34` 却声称 REFUNDING**（B2） |
| `refund_applications` | AfterSales/TCC | 真实「进入售后/退款流程」的持久申请 | 本测试未调用 AfterSales | AC-58 / AC-50 | **✘ 未覆盖**（§6） |
| `outbox_events` `order.refund_admitted` | Order | 同事务 outbox | `AdmitRefund` | AC-50 | 未断言（非 AC-58 必需，注记） |

## 4. AC-58 逐条核对

AC-58（`spec.md:303-304`）：已确认收货后的争议成立 → 保留已收货事实并进入售后/退款流程，不回滚 receipt。

| AC-58 子句 | 断言位置 | 结果 |
|---|---|---|
| 争议成立 | `delivery_disputes.status=RESOLVED_UPHELD`（`:296-301`） | ✔ 真实 `ResolveReceiptDispute` 产生 |
| 保留 receipt | `shipment_receipts` 仍 1 行（`:286-291`） | ✔ 真实 `ConfirmReceipt` 产生，DB 直读 |
| 不回滚收货事实 | `shipments.status=RECEIVED`（`:293-301`） | ✔ |
| 进入退款流程（准入） | `AdmitRefund` = `POST_SHIP_ALLOWED`；admission 行同值（`:251-263`） | ✔ 真实服务/DB |
| 退款承诺 | commitment `RESERVED`（`:265-271`） | ✔ |
| 订单不取消 | `orders.status=PAID`（`:273-281`） | ✔（种子值不变；`AdmitRefund` 不写 orders） |
| 许可不回退 | permit `CONSUMED`（`:276-281`） | ✔（种子值不变；POST 不写 permit） |
| **进入售后流程（因果）** | 无：未驱动 AfterSales、未消费 `shipment.dispute_resolved`、未调用 `BlockShipmentForRefund` | **✘**（§6） |

结论：7 项正向断言成立，且 receipt/shipment/dispute/admission/commitment 由真实服务写入、由 DB 直读
验证（不是断言测试自己写入的值）；但“争议成立 → 售后/退款”的因果边没有被验证。

## 5. Blockers（一次列全）

### B1 — 证据把未验证的 AC-55 说成“覆盖退款完成”（证据事实错误）

- 位置：`docs/implementation/PAY-AC58-CHAIN-01/evidence/evidence.md:67`；
  审查时台账 `docs/review-tracking.md:9`（本次审查已按 B1 改写该行）。
- 事实：`specs/0002-payment-settlement-admission/spec.md:1095` 明确 AC-55 = **未验证 / `-（无证据；ac-coverage.tsv:24）`**；
  `docs/implementation/PAY-T5-01/evidence/pay-t5-01/evidence.md:123` 也只说零元例外由 AC-67/68 覆盖。
  因此“AC-58 的退款完成由 AC-55 证据覆盖”不成立；`AdmitRefund` 在 `POST` 后并未执行 `Payment.Refund`，
  `refund_applications` 也没有进入 `DONE`。
- 违反：宪法 11/13（证据与独立 oracle；不得用测试绿灯冒充 intent-level 验证）、review-task §5（证据缺口阻断）、
  AGENTS §5（已知限制不得写成已覆盖）。
- 复现：

```bash
sed -n '67p' docs/implementation/PAY-AC58-CHAIN-01/evidence/evidence.md
sed -n '1095p' specs/0002-payment-settlement-admission/spec.md
sed -n '9p' docs/review-tracking.md
```

- 关闭条件：删除该 AC-55 覆盖声明，改为“Payment 退款执行未覆盖（AC-55 未验证）”，并在
  【未覆盖范围】登记 owner/expiry；不得据此声称 AC-58 整体已验证。

### B2 — 模型表把 `refund_state=REFUNDING` 错归给 `AdmitRefund`（模型矛盾）

- 位置：`docs/implementation/PAY-AC58-CHAIN-01/plan.md:34`
  （`orders.status / refund_state` → “仍 `PAID` / `REFUNDING`”，触发 `AdmitRefund`）。
- 事实：`internal/services/order/refund_admission.go` 的 `AdmitRefund` 只写
  `order_refund_admissions`（`:563`）、commitment、`order_shipping_permits`（PRE 分支 `:573`）与 outbox；
  **没有 `UPDATE orders`**。`orders.refund_state=REFUNDING` 的实际写入者是
  `BlockShipmentForRefund`（`internal/services/order/settlement.go:413,449-457`），本测试未调用。
  `ac58_chain_test.go` 也没有 `SELECT … refund_state` 断言（只在种子 INSERT 的列清单出现 `:195,208`）。
- 违反：review-task §9（R2/R3 模型矛盾阻断）、AGENTS §2「先写模型表，每条新句映射到表行」、宪法 11。
- 复现：

```bash
grep -n "UPDATE orders" internal/services/order/refund_admission.go      # 无输出
grep -n "SET refund_state = ?" internal/services/order/settlement.go     # 449, 456
grep -n "SELECT.*refund_state" internal/integration/ac58_chain_test.go   # 无输出
sed -n '34p' docs/implementation/PAY-AC58-CHAIN-01/plan.md
```

- 关闭条件：二选一并保持模型/测试一致——(a) 删除/改写该行，明确 `refund_state` 不在本测试范围；或
  (b) 在测试中真实调用 `BlockShipmentForRefund` 并断言 `PAID/REFUNDING`。不得保留“`AdmitRefund`
  产生 REFUNDING”的错误归因。

### B3 — R3 只有 happy path，无并发/故障注入或等价负例，且无书面豁免

- 位置：`internal/integration/ac58_chain_test.go:181-302`（单条成功路径；`AdmitRefund` 只调用一次且期望成功
  `:245-253`；fake 端口无错误返回 `:30-60`）。
- 规则：宪法 12（`constitution.md:30`）“资金、库存、履约、权限、跨服务、迁移、状态机的变更必须有
  并发/故障注入或等价负例；不适用必须取得人类书面豁免”；`docs/development.md:97`“a happy path is
  not enough”；review-task §5（`review-task.md:64`）。
- 事实：本 change 无书面豁免；台账/plan/evidence 只有已知限制，没有人类豁免行
  （`grep -n "豁免\|waiver" docs/implementation/PAY-AC58-CHAIN-01 docs/review-tracking.md` 命中的是其他 change）。
- 复现：

```bash
sed -n '181,302p' internal/integration/ac58_chain_test.go
sed -n '30,60p' internal/integration/ac58_chain_test.go
sed -n '30p' .specify/memory/constitution.md
sed -n '97p' docs/development.md
grep -rn "豁免\|waiver" docs/implementation/PAY-AC58-CHAIN-01 docs/review-tracking.md | grep -i ac58
```

- 关闭条件：补至少一个等价负例/故障注入（例如准入被拒/超额/重复准入后 receipt 与 shipment 仍不变，
  或迁移/服务失败时 harness 可靠失败），**或**取得人类书面豁免并逐台账写范围、期限、受影响不变量。

## 6. 未覆盖范围（round 1 记录；round 2 边界见 §0A）

1. **AfterSales 因果边**：未驱动 `CreateAfterSale`/`Refund`/worker，未消费
   `shipment.dispute_resolved`，未调用 `BlockShipmentForRefund`；`source=aftersale` 只是请求字段。
2. **Payment 退款执行**：未调用 `Payment.Refund`，未验证 `refund_applications` 的
   `PENDING→DONE` 与 `refund_id` 幂等；AC-55 未验证。
3. **订单侧投影来源**：`order_fulfillment_groups.SHIPPED` 与 `order_shipping_permits.CONSUMED` 是 SQL
   种子，不是 Fulfillment 收货/事件投影；Order→Fulfillment 的 `CancelIfCreated` 分支未进入（POST 不探测）。
4. **负例/故障**：`PRE_SHIP_REVOKED`、partial/超额、重复准入幂等、`RESOLVED_REJECTED`、`CancelIfCreated`
   的 `TRANSIENT_ERROR`/`ALREADY_SHIPPED`、迁移中途失败等均未覆盖。
5. **多组/多仓/承运商签收/跨实例/网络分区/并发退款与发货竞态**未覆盖（plan 已声明单组、同实例）。
6. **Makefile/CI 接线**：`make test-integration` 未包含 `./internal/integration`；证据只来自手工命令
   （已记 hardening backlog，非本裁决阻断项）。

### 6.1 因果链的最小可行扩大范围（判断）

- **本 change 的声明边界**是“最小跨服务边界测试”，两真实 DB + 两真实服务已满足；因此**不要求**
  在本 change 内完成完整 AfterSales + Payment 执行。
- 但若要把 AC-58 从“7 项正向断言”提升为**整体 AC-58 证据**，最小可行扩大范围是：
  ① 增加 AfterSales 服务（其真实 `migrations/aftersales/*.sql` + 服务实例），由 `shipment.dispute_resolved`
  outbox 或 `CreateAfterSale`/`Refund` 驱动到 `BlockShipmentForRefund` + `AdmitRefund`；
  ② 用 Payment 边界 fake 执行 `Refund`，断言 `refund_applications` 到 `DONE`、`refund_id` 幂等；
  ③ 回查 receipt 仍 1 行。这需要**第三个 disposable DB** 与 outbox 消费，属新的跨服务范围（一个 change
  一个问题），**不建议塞进本 test-only change**；可作为后续 change（owner/expiry 需人类批准）。
- 在**不接 AfterSales** 的前提下，本 change 最多能证明的是“售后准入 POST 与 Fulfillment 事实保留”两段，
  不能证明“争议成立触发售后/退款”的因果边；这与 `PAY-T5-01` §3e 的未覆盖声明一致。

## 7. 非阻断项（记录，不阻断）

- **N1** `plan.md:44` 的 AC→检查声称“无 `CANCELLED` 状态日志”，但测试从未查询 `order_status_logs`
  （`:255-281`）。AC-58 的“不取消”已由 `orders.status=PAID`/permit `CONSUMED` 覆盖，属计划句与实现的
  不一致，建议删句或补断言。
- **N2** `runMigrations` 用 `*sql.DB`（池）逐条 `Exec`（`:97-107,126-140`），没有像既有
  `applyOrderTestMigration`（`internal/services/order/settlement_integration_test.go:208-247`）那样持有
  单个 `*sql.Conn`；`migrations/order/0018_refund_commitment_composition.sql:17` 明确要求单 session。
  当前单线程执行会复用一个 idle 连接，实测通过；但该保证不由 harness 强制，属潜在 flaky（失败会 `Fatal`，
  不会误报 PASS）。
- **N3** 新 runner 与既有 helper 的切分语义不同：注释行以 `;` 结尾时（如 `0018:58`、`0020:18`）会把
  “纯注释”作为一条语句 `Exec`；MySQL 接受，无功能问题，但属重复实现/语义漂移。
- **N4** ADR 引用错误：`plan.md:9` 与 `tasks.md:6,8,10` 用 `§4.5` 指“POST 只退不取消”，实际在
  ADR-0007 Amd1 §4.1（`:236-241`，已离仓组只退款、permit 保持 `CONSUMED`）；§4.5 是支付级退款/`EXPIRED_REFUND`。
  `tasks.md` 的 `ADR: §Amd1 §4.5` 亦非有效节号写法。
- **N5** base..head 区间含治理 change `9aaaeba`/`b8cab9b`（`AGENTS.md`/`review-task.md`）；本 change 的
  实际 delta 是 `ceb0553`。`git diff 31ef2b9..ceb0553 -- internal/ ':!internal/integration'` 为空，
  不构成越界，但证据绑定/审阅范围应说明。
- **N6** `tasks.md:5-10` 的 T1–T3 仍未勾选，evidence 已交付；任务勾选只是进度，属记账。
- **N7** `chainDB` 的 cleanup 忽略 `DROP DATABASE` 错误（`:114-122`），迁移失败发生在注册 cleanup 之前时
  会留下 disposable DB（下次运行先 drop）；不会误报 PASS。
- **N8** 测试未接入 `make test-integration`（`Makefile:227-...`），证据只能手工复跑；plan 已记
  hardening backlog，按规则不阻断。
- **N9** `ac58_chain_test.go:241-242` 注释称退款“triggered by the upheld dispute”，实际由测试直接调用
  `AdmitRefund`；措辞应与“模拟 AfterSales 边界”一致。
- **N10** `chainFulfillment.CancelIfCreated` 对已发货运单返回 `CANCELLED`（`:52-56`），与真实边界的
  `ALREADY_SHIPPED/RECEIVED` 不符；POST 路径当前不调用它，若未来回归进入探测分支，这个 fake 值会干扰判断。

## 8. 独立 oracle 与 DoD（round 1 记录）

- AC-58 的 7 项正向断言有 DB 级 oracle（直接 `SELECT` 两边 DB，而非只看服务自报），规则映射
  `CONSUMED + SHIPPED → POST_SHIP_ALLOWED` 来自 ADR-0007 Amd1 §4.1/AC-50，可信。
- 但“争议成立 → 进入售后/退款”与“Payment 退款完成”没有独立 oracle 证据；作者也没有声称 AC-58
  AC-VERIFIED，这一点是正确的。
- R3 DoD：变更模型自洽 **未满足**（B2）；证据未清（B1/B3）；未决澄清题 0。故 **FAIL**。

## 9. 试点合规（非 PASS 依据）

- R3 code-only：Implement → Review-fix，无 PO/Architect/Spec/ADR；plan/tasks 有 G2/G3 材料；
  `AGENTS.md` v4.2.0 §2.5 / `docs/guides/modes.md` 的 mode/gate 仅作参考，未作为本裁决依据。
- 工作树：本审查只新增本报告并更新台账该条；未改代码/测试/迁移/配置/Spec/ADR。
- 作者侧未越界：`internal/` 非 integration 与 `migrations/`、`specs/`、`api/` 的 base..head diff 为空。

## 10. 裁决与状态（round 1 记录；最终见 §0A）

- **FAIL（round 1/2）**；blocker **B1/B2/B3**；未决澄清题 0。
- 作者一次修完 B1–B3 后，审查者只复跑失败项 + diff + 受影响状态的相邻模型；B1/B2 未闭合前不得
  PASS；B3 未补/未豁免前不得 PASS。
- 即使 B1–B3 关闭，本 change 的 PASS 也只能是 **SCOPED-PASS**（§6 未覆盖），不是 AC-58 整体
  AC-VERIFIED；AC 状态保持 Spec §15.1 的 `未验证`，由审查者后续按证据决定是否升 `有引用`。
- **release_status: NOT RELEASE**；合入/Release 只在人类。
