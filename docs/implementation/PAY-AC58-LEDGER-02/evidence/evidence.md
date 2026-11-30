# PAY-AC58-LEDGER-02 evidence

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-LEDGER-02` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R3 code-only** / 代码 |
| base | `faf827b` |
| 代码 HEAD | `b412b8b`（round 2 修复提交；测试日志绑定该 HEAD） |
| 依据 | ADR-0007 §5.1/§5.2；AC-50/55/58；`docs/lead/PAY-SETTLE-01/t1.4b2-design.md` Rev 1.3 §4.1；LEDGER-01 注记 1/2；LEDGER-02 round 1 FAIL 的 B1/B2 |
| 裁决 | **pending（R3 round 2 验证）** |

## 0. Round 1 FAIL 与 Round 2 修复

| 项 | Round 1（`c819573`） | Round 2（`b412b8b`） |
|---|---|---|
| B1 低准入额 | 新增 `event < application → DONE` 分支；但 `commitment RESERVED` 等额校验先失败，分支只在不可达的 `SETTLED+PENDING` 状态可达；测试为假绿 | **删除低额 DONE**；`markRefundApplicationDoneTx` 要求严格等额，任何不一致 `Failed` 回滚；测试改用合法 `RESERVED` 首笔前态 + 账本行分歧的防御用例；运费 hold 低额列为既有已知缺口（本 change 前同样失败） |
| B2 空 source | 入口拒绝空 source，与已接受 T1.4b2 design Rev 1.3 §4.1“空串兼容”冲突；evidence 事实陈述错误 | **保持 approved 兼容**：入口显式 `"" → aftersale` + `log.Warn`；helper/release 不再各自默认（内部兜底）；不改契约 |

## 1. 变更内容

1. `AdmitRefund` 入口把空 `source` 显式归一为 `aftersale` 并 `log.Warn`（T1.4b2 design Rev 1.3 §4.1 的已接受兼容）；后续准入/账本/释放统一使用归一后的 source。`upsertRefundApplicationTx` 与 `refundReleaseSource` 不再各自静默默认，空值在 helper 层拒绝（防御）。
2. `markRefundApplicationDoneTx` 改为 `SELECT ... FOR UPDATE` 读取 `state/order_no/amount_cent` 后再判定：
   - `application.amount_cent <= 0` 或 `event.AmountCent <= 0` → `Failed`；
   - `event.AmountCent != application.amount_cent` → `Failed`（任何方向不一致都不 DONE，事务回滚）；
   - `==` → DONE；
   - 终态 `CANCELLED/REJECTED/FAILED_PERMANENT` 不重写，仅告警；`DONE` 幂等返回。

不变量：一次 `AdmitRefund` 对应一个 `refund_id`、一个 commitment、一个 application，金额固定；Payment 事实必须等额，否则是账本/Payment 不一致，交重试/DLQ 对账。

## 2. 测试范围（均绑定 `b412b8b`；串行执行，避免包间共享 schema 冲突）

| 命令 | 结果 | 日志 |
|---|---|---|
| `go build ./...` | PASS | `static.txt` |
| `go vet ./internal/services/order` | PASS | `static.txt` |
| `gofmt -l <改动文件>` | 无输出 | `static.txt` |
| `git diff --check faf827b..HEAD` | PASS | `static.txt` |
| `go test -race -p 1 ./internal/services/order -count=1` | **PASS（266.796s）** | `order-race.txt` |
| `go test -p 1 ./internal/integration ./internal/services/aftersales -run 'TestAC58\|TestZero' -count=1 -v` | **PASS**：integration 2/2（5.42s/2.90s）；aftersales AC58 6/6、zero 9/9 | `harness.txt` |
| `go test -p 1 ./internal/services/order -run '<LEDGER-02 focused>' -count=1 -v` | **PASS 5/5**（含 3 子例） | `focused.txt` |

聚焦用例：

- `TestAdmitRefundEmptySourceDefaultsToAfterSale`：空 source 准入成功（PRE）；release source=aftersale；`refund_applications.source=aftersale`（approved 兼容）。
- `TestRefundReleaseSourceMapping`：helper 层 `""`/空白/`payment`/`legacy_expired`/`unknown`/`system` 拒绝；四个合法 source 映射不变。
- `TestAdmitRefundUnsupportedReleaseSourceRejects`（既有回归）：显式非法 source 仍零写拒绝。
- `TestPaymentRefundedAmountMismatchFailsClosed`：
  - `first fact below admission`（RESERVED 10000、事件 9000）→ 报错；application PENDING、commitment RESERVED、订单 `refunded_cent=0`；
  - `first fact above admission`（事件 11000）→ 同上；
  - `application row diverges from commitment`（commitment 10000、application 9000、事件 10000）→ application 层报错；三表不变（防御 legacy/迁移/人工修复行）。
- `TestPaymentRefundedSettlesCommitmentApplicationAndBatch`（既有回归）：等额路径 DONE、batch DONE、投影 1 次、重放无第二次副作用。

## 3. 未覆盖范围

- **运费 hold/封顶导致的首笔低额 Payment 事实**：仍在 `refund_consumer.go:180-187` 的 commitment 等额校验处 `Failed`，application 不 DONE、订单不投影；这是本 change 之前的既有缺口，本次只保证“不静默 DONE”，未修复语义。owner `lead`/2026-12-31。
- 金额不一致仅有错误回滚/日志，无 metric/告警规则（hardening backlog）。
- payment-level（无 commitment）application 的 DONE 不在本 consumer 路径（既有行为）。
- 历史空 source 的 PENDING admission 行为未变（入口归一为 aftersale）。
- 未跑全量 `make test-integration`；多组并发退款、NATS 重放、TCC batch 低额场景未新增端到端。

## 4. 取舍

- **严格等额而非“低额 DONE”**：一个 `refund_id` 的金额在准入时固定，commitment 首笔校验本就要求等额；低额/部分执行必须使用新的 `refund_id`（补退）。宽松放行会让账本金额与 Payment 事实长期不一致。
- **空 source 保持兼容**：T1.4b2 design Rev 1.3 §4.1 是 accepted 且被 ADR-0007 指定为 withdrawn addendum 的取代文本；本 change 只把默认从 ledger writer 上移到 RPC 入口并告警，零行为变化、零契约变更。
- 终态非 DONE 仍只告警不重写（人工所有权，AC-62/69）。

## 5. 独立 oracle（供 reviewer 复跑）

- 直接读 `refund_applications`（state/amount/source）、`order_refund_commitments`（state/amount）、`orders.refunded_cent`、`outbox_events` 计数。
- 事件由 `applyPaymentRefunded`（生产 seam）驱动；空 source 用例走生产 `AdmitRefund` RPC。
- 统一 DSN：`root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC`；**包间串行运行**（本 evidence 的日志均单独运行，避免共享 schema 的 DROP/CREATE 干扰）。
- 复跑命令见 §2。

## 6. R3 模型一致性

见 [plan.md](../plan.md) §变更模型 R1–R4：状态/所有者/触发/后置条件/权威/AC 与代码一致；无新表/迁移/状态机；`refund_applications` 仍是 Order 唯一执行账本。

## 7. 待办

- 独立 R3 round 2 验证；PASS 后再单独送 AC-55/58 状态同步（Review 写 §15）。
