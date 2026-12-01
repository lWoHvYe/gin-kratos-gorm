# review — AC27-TASK-GUARD-01（R3，代码阶段；R3 1/2 PASS）

| 项 | 值 |
|---|---|
| change_id | `AC27-TASK-GUARD-01` |
| 级别 / 阶段 | 实现变更 / 代码 |
| 风险层 | **R3（作者声明；审查者不降级）** |
| base / head | `d220da6` / `daf6adc`（代码 `3885969`；`daf6adc` 仅 evidence/docs） |
| Spec / ADR | SPEC-0001 AC-27、§16.2 `AC-27-NOWB-01`（abandon 后禁止 re-arm，续办新 `refund_id`）；SPEC-0002 AC-62/69/71（本 change 不改状态）；ADR-0007 §8（Task 状态机 `PENDING -> PROCESSING -> DONE / PENDING(retry) / FAILED_PERMANENT`）/§5.5/§12.5.1；`docs/ops.md:1032-1043`（FAILED_PERMANENT never replayed） |
| 审查者 | `reviewer-ac27-task-01`（独立；未参与写作） |
| 裁决 | **PASS（R3 1/2；0 blocker；本 change 范围，不是 AC-27 全量验收）** |
| 未覆盖 | 部署式多服务 LIVE；AC-27A 告警/入口；ops 对 `REFUND_TASK_TERMINAL` 的人工新单入口；New-refund 正例只覆盖 amount-only legacy 行；旧终态在新退款后的行未在测试中重查（代码按 `after_sale_no` 隔离）；作者未入仓两 goroutine 同 key 测试（审查者临时探针覆盖） |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**（AC-27 仍 `有引用`；不声称 AC-VERIFIED；本 change 只关闭 `AC-27-LIVE-01` 的 explicit `Refund` KL 代码层） |

## review_scope

- 代码：`git diff d220da6..daf6adc`。仅 3 个 Go 文件变更：`internal/services/aftersales/workers.go`（+19/-10）、`refund_task_terminal_test.go`（新增 76 行）、`ac27_live_lease_test.go`（仅注释，+4/-3）；其余 4 个文件为 `docs/implementation/AC27-TASK-GUARD-01/{plan,tasks,evidence/evidence.md,evidence/checks.txt}`。`git diff 3885969..daf6adc -- internal/` 为空；`git diff d220da6..daf6adc -- internal/services/order migrations api` 为空（未触碰 TCC/Order/Payment/schema）。
- 已读：宪法 v5.0.0、AGENTS v4.4.1、review-task v1.6.1（§3 C4、§5、§6、§9）、`docs/development.md` 全文、台账顶部、SPEC-0001 AC-27/§16.2、SPEC-0002 AC-62/69/71 与 §15.2 AC-27 行、ADR-0007 §4.1/§5.5/§8/§9/§12.5.1、`docs/adr/0007-amd1-addendum-ops-manual.md` §3/§4/§8、`docs/ops.md:1000-1170`、plan/tasks/evidence、`internal/services/aftersales/{workers,service,shortage_consumer}.go` 及本包测试。
- 只读；未改代码/测试/plan/evidence；未提交 git。复跑 HEAD 用当前工作树（`daf6adc`；代码 `3885969`）；base 用 `git archive d220da6` 解到 `.tmp/ac27-base`（不进工作树）；并发探针用 `git archive 3885969` 解到 `.tmp/ac27-head` 并只在该临时树加入 probe 测试。

## 1. 独立复跑与事实

环境：仓库内 `.tmp/{bin,gocache,gotmp,modcache,gopath,golangci-cache}`；`GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=sum.golang.org GOTOOLCHAIN=go1.27.4`（`go version go1.27.4 darwin/amd64`）；`TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'`；MySQL 3306 可连；包间串行执行。

| # | 检查 | 结果 |
|---|---|---|
| 1 | HEAD `daf6adc`（代码 `3885969`）`go test -p 1 ./internal/services/aftersales -count=1` | **PASS，ok 25.164s，exit 0**（与作者 `checks.txt` 的 24.670s 同量级；作者 evidence 文字写 23.147s，见 N3） |
| 2 | HEAD 聚焦 `TestRefundRPCDoesNotReopenFailedPermanentTask|TestOpsReplayAfterSaleScannerSkipsFailedTask|TestZeroRefundTaskExhaustionFailsPermanent -v` | **PASS 3/3，ok 1.966s，exit 0**（分别 0.71s/0.55s/0.60s） |
| 3 | HEAD 聚焦 `-race -run TestRefundRPCDoesNotReopenFailedPermanentTask` | **PASS，ok 1.844s，exit 0** |
| 4 | `make lint` / `go vet ./...` / `go build ./...` | **0 issues / exit 0 / exit 0**（作者 `checks.txt` 只有 lint 原始输出，vet/build 由审查者独立补跑，见 N3） |
| 5 | **base `d220da6` + 同一新测试**（`.tmp/ac27-base`，只读 base 解包 + 复制新测试） | **FAIL，exit 1**：`refund_task_terminal_test.go:36: reopen error = <nil>, want REFUND_TASK_TERMINAL conflict` —— 修复前 `ensureRefundTaskTx` 把 `FAILED_PERMANENT` 重置为 `PENDING`，第二次 `Refund` 成功，证明该测试是修复前会失败的检查 |
| 6 | 审查者并发探针（`.tmp/ac27-head`，4 goroutine 同 `after_sale_no` 同 `FAILED_PERMANENT`，`-race`） | **PASS**：4 个 `Refund` 全部返回 `Conflict`/`REFUND_TASK_TERMINAL`；task 仍 `FAILED_PERMANENT`；after-sale 仍 `REFUNDING`；`payment.refundCalls=0`。证明 INSERT + SELECT FOR UPDATE 在并发下串行化，不会重开 |
| 7 | 证据绑定核对 | `checks.txt:1` = `HEAD: 388596995d4a91c1602064e900e98afdb37f9531`；`daf6adc` 仅改 `evidence/checks.txt`/`evidence.md`；三节（测试范围/未覆盖/取舍）齐备，不触发 §5 退回 |
| 8 | TCC / schema 未误伤 | `git diff d220da6..daf6adc -- internal/services/order migrations api` 为空；`ensureRefundTaskTx` 只在 `service.go:649,663` 与 `shortage_consumer.go:197` 被调用；`refund_batches` 的 `MANUAL_HOLD/FAILED_PERMANENT` 复用同 batch/refund_id 语义未改（ADR-0007 §12.5.1） |

## 2. 模型（变更 + 相邻）

| # | 对象 | 所有者 | 触发 | 迁移/后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| T1 | `after_sale_refund_tasks` 的终态守卫（`workers.go:1039-1057`） | AfterSales | explicit `Refund`（REFUNDING 分支 `service.go:648-654`；APPROVED 分支 `service.go:655-687`）/ shortage consumer（`shortage_consumer.go:197`） | 无 task → INSERT PENDING；已有 task 在 `SELECT ... FOR UPDATE` 后：`FAILED_PERMANENT` → `Conflict("REFUND_TASK_TERMINAL...")`，不重置 attempts/status/last_error；`PENDING/PROCESSING/DONE` → no-op（仅行锁）；调用方 rollback | SPEC-0001 §16.2 `AC-27-NOWB-01`（abandon 后禁止 re-arm；续办新 `refund_id`）；ADR-0007 §8 Task 状态机；`docs/ops.md:1043` | AC-27；INV-45/INV-51 |
| T2 | 新退款（新 `after_sale_no` = `refund_id`） | AfterSales | 新售后 `CreateAfterSale` → `Approve` → `Refund` | 新 task 独立 INSERT PENDING；旧 task 的 key 不同，不受影响；`TestRefundRPCDoesNotReopenFailedPermanentTask:57-75` 断言新 task 非 `FAILED_PERMANENT` | 同上 | AC-27 |
| T3 | `after_sales` 状态与副作用 | AfterSales | T1 错误时 | REFUNDING 分支：`ensure` 在 `appendLog`/`outbox.Append` 之前，错误 → 回滚；APPROVED 分支：`UPDATE after_sales` 在 ensure 前，错误 → 回滚；两分支均 0 新 Payment、0 outbox/状态日志；after-sale 仍 REFUNDING（测试断言 `:46-52`） | `service.go:638-688` | AC-27 |
| T4 | TCC `refund_batches`（相邻，未改） | Order | TCC 补偿 | `MANUAL_HOLD/FAILED_PERMANENT` 复用同一 batch/同一 `refund_id`（ADR-0007 §12.5.1）；本 change 不经过 `ensureRefundTaskTx`，无 diff | ADR-0007 §5.9/§12.5.1 | AC-62/65；不升级 |
| T5 | 其他 `after_sale_refund_tasks` 写入点 | AfterSales | restock 完成 / claim / release / complete / scanner / migration / ops runbook | restock `INSERT ... ON DUPLICATE KEY UPDATE after_sale_no=after_sale_no`（`workers.go:224-228`）不重开；claim 跳过 `DONE/FAILED_PERMANENT`（`:926-935`）；release 只在 `PROCESSING`+owner 匹配时写 PENDING/FAILED（`:950-1000`）；complete/零元完成只写 DONE（`:1022-1034`、`:888-901`）；scanner 只选 `PENDING/PROCESSING`（`:324-345`）；migration 只在无 task 时 INSERT（`0010:123-130`）；ops re-arm 只 `status IN ('PENDING','PROCESSING')`（`docs/ops.md:1032-1036`；`scripts/drill-ops-replay.sh:333-344,451-454`） | 同上 | AC-27 |

**模型一致性**：T1 的“终态不可重开”与 T2 的“新 id 独立”、T3 的“错误回滚/无副作用”、T4 的“TCC 例外不变”、T5 的“其他写入点不重开”相互一致；未发现第二条生产路径把 `FAILED_PERMANENT` 改回 `PENDING`（`grep` 全仓 `after_sale_refund_tasks` 的 INSERT/UPDATE 已逐条核对）。`INSERT ... ON DUPLICATE KEY UPDATE after_sale_no=after_sale_no` 对既有 `PENDING/PROCESSING/DONE` 行是 no-op，不改 `status/attempts/last_error`，也不改 `updated_at`（无列值变化）；随后 `SELECT ... FOR UPDATE` 只读。并发下两事务在 `after_sale_no` 行锁上串行化，后到者读到已提交状态。

## 3. 同根因出现点、错误语义与 TCC

- **同根因出现点**：除 `ensureRefundTaskTx` 外，唯一会“写 PENDING”的其它生产路径是 ops runbook（`docs/ops.md:1032-1036`、`scripts/drill-ops-replay.sh:333-344`）和 `releaseRefundTask`（`workers.go:939,970,983`）；前者 `WHERE status IN ('PENDING','PROCESSING')`，后者只在 `PROCESSING` + owner 匹配时写 PENDING；restock 完成路径的 `ON DUPLICATE KEY UPDATE` 是 no-op；scanner 只选 `PENDING/PROCESSING`。**未发现其他重开终态 task 的路径**。
- **错误语义**：`apperr.Conflict("REFUND_TASK_TERMINAL: ...")` 为稳定 message 承载（`ERRCODE-CLOSE-01`：放弃 wire 码变更，message 承载；无新增错误码），并附 `after_sale_no`/`task_status` details；测试断言 `CodeConflict` + message token（`refund_task_terminal_test.go:34-37`）。`Refund` RPC 在 `ensure` 错误处直接返回，不进入 `processRefundTask` 的 `Unavailable("refund queued for retry")` 包装。
- **TCC 未误伤**：本 change 无 `internal/services/order`、`migrations`、`api` diff；`ensureRefundTaskTx` 是 AfterSales 的 `after_sale_refund_tasks` helper，TCC 走 `refund_batches`/`refund_applications`（Order），ADR-0007 §12.5.1 的“同 batch/同 refund_id 重试”例外保持不变。
- **新 refund_id 正例**：`TestRefundRPCDoesNotReopenFailedPermanentTask:57-75` 创建第二个 after-sale（新 `after_sale_no`），`Refund` 成功，新 task 非 `FAILED_PERMANENT`；旧 task 在同一测试前段已断言仍 `FAILED_PERMANENT`/after-sale 仍 REFUNDING/0 Payment。代码按 `after_sale_no` 隔离，旧行不会被新退款改写（见 N4 的断言强度注记）。

## 4. Blocker

**无。** 未发现本 change diff 新增或改写行违反 Spec/ADR/宪法 14/附录 C 的实际缺陷：终态守卫、调用方回滚、无 Payment/outbox 副作用、新 `refund_id` 正例、TCC 例外均成立，且 HEAD 复跑与 base 反证均支持。

## 5. 非阻断注记（§9 唯一去向）

- **N1（权威引用；去向：本 change 修，plan/evidence/代码注释文字）**：`plan.md:23`/`evidence.md:20` 与 `workers.go:1037`、`refund_task_terminal_test.go:12` 都把“Task 终态”指向 **ADR-0007 §4.1**；实际 §4.1 是“生效支付与订单级金额”，Task 状态机在 **ADR-0007 §8**，`abandon 后禁止 re-arm/续办新 refund_id` 的规范来源是 **SPEC-0001 §16.2 `AC-27-NOWB-01`** 与 `docs/ops.md:1043`。建议改正引用（不影响行为/测试结论）。
- **N2（ADR 文字同步；去向：本 change docs 或新 change_id；owner `lead`/expiry 2026-12-31）**：`docs/adr/0007-amd1-addendum-ops-manual.md` §4.1/§8 仍写“无代码 guard；显式新请求可能重开 task”；本 change 加了 guard 后该描述过期。`docs/open-work.md` P1-3 明确要求“另立 R3 代码 change（拒绝重开/要求新 refund_id）；同步 ADR/AC”。建议作者同步 ADR/AC 文字（或登记新 change_id），本 review 不据此阻断代码（规范状态机 §8 与 SPEC-0001 §16.2 已支持终态）。
- **N3（证据 hygiene；去向：本 change 修，evidence）**：`evidence.md:30` 写“23.147s 作者”，但 `checks.txt:14` 为 24.670s（审查者复跑 25.164s）；`checks.txt` 只有 lint 原始输出，没有 `go vet`/`go build` 行，而 `evidence.md:32` 声称两者 0。审查者已独立复跑 vet/build 0（§1 #4），不改变结论；建议下次 docs 提交补日志/统一计时。
- **N4（测试断言强度；去向：本 change 修 test，或 hardening）**：新测试未断言 (a) 新退款后旧 task 仍 `FAILED_PERMANENT`、(b) 被拒重试的 outbox/admission 调用数不变、(c) 新 task 最终 `DONE`；正例使用 amount-only legacy 行（`CreateAfterSale` 不传 items）。代码路径与 after_sale_no 隔离已核对，故不阻断；建议补断言或登记 hardening（owner `lead`/2026-12-31）。
- **N5（plan/tasks 完整性；去向：本 change 修 plan/tasks 文字）**：`tasks.md` 的 T3/T4 仍未勾选；`plan.md` 未列 `baseline_impact` 与 allowed/forbidden paths（AGENTS §2.1 步 4）。属执行/文档进度，不影响代码裁决。

## 6. 未覆盖范围

- **部署式多服务 LIVE**：本复跑是 in-process true worker/consumer + live MySQL；Order/Payment 在测试中为 fake port。AC-27-LIVE-01 的部署式 LIVE 仍未验证（作者已披露）。
- **AC-27A 告警/入口、ops 对 `REFUND_TASK_TERMINAL` 的人工新单入口**：未新增（plan 非目标）；AC-27 整体仍 `有引用`。
- **两 goroutine 同 key 的仓内测试**：作者未入仓；审查者临时探针已覆盖并 PASS，但该探针不在仓库，属于本次审查证据而非长期回归测试。
- **新 refund_id 正例的 item 路径**：正例用 amount-only legacy 行；item-based 新售后未在同一测试中覆盖（既有全包测试覆盖 item 路径）。
- **全仓 `-race`**：未跑；本包聚焦 `-race` PASS。
- **NATS/Redis**：本 change 不依赖；未设置/未跑。

## 7. 结论

**PASS（R3 1/2；0 blocker；本 change 范围）**。`ensureRefundTaskTx` 的 INSERT + SELECT FOR UPDATE 在并发下串行化；`FAILED_PERMANENT` 被稳定拒绝且不产生 after_sale/Payment/outbox 副作用；`Refund` 两分支与 shortage 调用方在错误时回滚；新售后/新 `refund_id` 正常创建独立 task；TCC `refund_batches` 的同 batch/refund_id 例外未改。base `d220da6` 上同一新测试失败、HEAD 上全包/聚焦/`-race`/lint/vet/build 全绿，构成独立 oracle。

`release_status: NOT RELEASE`。**AC 位移：无**（AC-27/27A 仍 `有引用`，不声称 AC-VERIFIED；本 change 只关闭 `AC-27-LIVE-01` 的 explicit `Refund` KL 代码层；ADR 文字同步见 N2）。**验收表未改**（状态无位移）。
