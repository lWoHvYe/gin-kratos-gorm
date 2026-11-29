# PAY-AC58-LEDGER-02 evidence

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-02` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R3 code-only** / 代码 |
| base | `faf827b` |
| code HEAD | `c819573`（本 evidence 提交之前一提交；测试日志绑定该 HEAD） |
| 依据 | ADR-0007 §5.1/§5.2；AC-50/55/58；LEDGER-01 review 注记 1/2 |
| 裁决 | **pending**（独立 R3 审查） |

## 1. 变更内容

1. `AdmitRefund` 在任何订单/准入/账本写入之前拒绝空 `source`（`InvalidArgument`，details 带 `order_no`）；`upsertRefundApplicationTx` 不再把空 source 默认成 `aftersale`；`refundReleaseSource` 不再默认空 source（空值走既有 `REFUND_RELEASE_SOURCE_UNSUPPORTED`）。外层 RPC 校验 + 内层 helper 双重兜底。
2. `markRefundApplicationDoneTx` 改为 `SELECT ... FOR UPDATE` 读取 `state/order_no/amount_cent` 后再判定：
   - `amount_cent <= 0` 或 `event.AmountCent <= 0` → `Failed`（事务回滚）；
   - `event.AmountCent > amount_cent` → `Failed`（超出准入额，绝不 DONE；回滚后由重试/DLQ 对账）；
   - `event.AmountCent < amount_cent` → DONE + `log.Error` 对账日志（运费 hold/封顶的部分执行；AC-55 Payment 事实优先）；
   - `==` → DONE；
   - 终态 `CANCELLED/REJECTED/FAILED_PERMANENT` 不重写，仅告警；`DONE` 幂等返回。

不变量：`refund_applications.amount_cent` 是准入上限；Payment 事实不得**超过**它；低于它是已执行的 Payment 事实（AC-55），保留 DONE + 可观测告警。

## 2. 测试范围（均绑定 `c819573`）

| 命令 | 结果 | 日志 |
|---|---|---|
| `go build ./...` | PASS | — |
| `go vet ./internal/services/order` | PASS | — |
| `gofmt -l <改动文件>` | 无输出 | — |
| `git diff --check HEAD~1..HEAD` | PASS | — |
| `go test -race -p 1 ./internal/services/order -count=1` | **PASS（218.330s）** | `order-race.txt` |
| `go test -p 1 ./internal/integration ./internal/services/aftersales -run 'TestAC58\|TestZero' -count=1 -v` | **PASS**：integration 2/2（4.70s/2.50s）；aftersales AC58 6/6、zero 9/9 | `harness.txt` |
| `go test -p 1 ./internal/services/order -run '<LEDGER-02 focused>' -count=1 -v` | **PASS 6/6** | `focused.txt` |

聚焦用例：

- `TestAdmitRefundEmptySourceRejected`：空 source → `InvalidArgument`；`order_refund_admissions`/`refund_applications`/`order_refund_commitments`/release outbox 零写。
- `TestRefundReleaseSourceMapping`：`""`/空白/`payment`/`legacy_expired`/`unknown`/`system` 全部拒绝；四个合法 source 映射不变。
- `TestAdmitRefundUnsupportedReleaseSourceRejects`（既有回归）：显式非法 source 仍零写拒绝。
- `TestPaymentRefundedOverAdmittedAmountKeepsApplicationPending`：commitment 已 SETTLED、application PENDING/10000、事件 11000 → 报错；application 仍 PENDING；commitment 仍 SETTLED/10000；订单 `refunded_cent=0`。
- `TestPaymentRefundedUnderAdmittedAmountClosesApplicationDone`：application PENDING/10000、事件 9000 → DONE；订单 `refunded_cent=9000`（Payment 事实）。
- `TestPaymentRefundedSettlesCommitmentApplicationAndBatch`（既有回归）：等额路径 DONE、batch DONE、投影 1 次、重放无第二次副作用。

## 3. 未覆盖范围

- 超准入额在 commitment `RESERVED` 时的路径由既有 commitment 金额校验先拦截；本 change 的 over 分支用 `SETTLED` 重放态验证。
- payment-level（无 commitment）application 的 DONE 不在本 consumer 路径（既有行为，未改）。
- 历史空 source 的 PENDING admission 不再可 resume（UAT 无此类行；未迁移）。
- 低准入额的 metric/告警规则未加（仅 `log.Error`；hardening backlog）。
- 未跑全量 `make test-integration`；多组并发退款、NATS 重放、TCC batch 低额场景未新增端到端。

## 4. 取舍

- **不做严格相等**：普通售后在准入后按 `computeLineRefunds` 计算实际打款，运费 hold / `effectiveAmountCent` 封顶会合法地低于准入额；严格相等会误杀 AC-31/32 的 hold 路径。故只阻断“超过准入额”，低额 DONE + 对账。
- **空 source 拒绝**：当前 Spec/ADR 无“空 source=aftersale”条款；该兼容仅存在于已 withdrawn 的 T1.4b2 addendum（`docs/adr/0007-amd1-addendum-t14b2-inv44-group.md:5-7`）。仓内生产调用方（AfterSales/TCC/zero）均显式传 source；拒绝是 fail-closed，不是新契约。
- 终态非 DONE 仍只告警不重写（人工所有权，AC-62/69）。

## 5. 独立 oracle（供 reviewer 复跑）

- 直接读 `refund_applications`（state/amount/goods/freight）、`order_refund_commitments`（state/amount）、`orders.refunded_cent`、`outbox_events` 计数，不依赖 helper 自述。
- 事件由 `applyPaymentRefunded`（生产 seam）驱动，不直接改表；空 source 用例走生产 `AdmitRefund` RPC。
- 复跑命令见 §2；统一 DSN：`root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC`。

## 6. R3 模型一致性

见 [plan.md](../plan.md) §变更模型 R1–R4：状态/所有者/触发/后置条件/权威/AC 与代码一致；无新表/迁移/状态机；`refund_applications` 仍是 Order 唯一执行账本。

## 7. 待办

- 独立 R3 审查；PASS 后再单独送 AC-55/58 状态同步（Review 写 §15）。
