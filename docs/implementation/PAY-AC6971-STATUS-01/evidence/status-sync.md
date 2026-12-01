# PAY-AC6971-STATUS-01 — AC-69/AC-71 验收状态同步（doc-only，独立复查）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC6971-STATUS-01` |
| 级别 / 阶段 / 风险层 | 实现变更（doc-only 状态同步）/ 代码（验收表）/ **R2**（审查者不升级） |
| 任务书 base..head | `975d18f..工作树`（HEAD `975d18f46826041805c0a7934fb7377e9d57e1ad`；本 change 仅 docs，未提交、未改代码/测试） |
| Actor / Reviewed-by | `lead`（作者；未参与本次状态判定）/ `reviewer-ac6971-status`（独立；未参与写作） |
| Spec / ADR | `specs/0002-payment-settlement-admission/spec.md` AC-69（`:451-465`）/ AC-71（`:481-488`）/ §5.10（`:671-700`）/ §15.1（`:1109,1111`）；`docs/adr/0007-payment-settlement-admission.md` §8（`:884`）；`docs/adr/0007-amd1-addendum-ops-manual.md`（1.0 + errata 1.1） |
| 结论 | **AC-69 `有引用 -> 有引用`（保持）；AC-71 `有引用 -> 有引用`（保持）**；均不升级 `已验证`；`release_status: NOT RELEASE` |
| 改动范围 | 仅 `spec.md` §15.1 的 AC-69/AC-71 行（证据/审查者；状态保持）+ 本 evidence + 台账；未改 AC/INV 正文、其他 AC、§15.3、代码、测试 |

## 1. 判定

**结论：两条 AC 都保持 `有引用`，不升级 `已验证`；也不是 `未验证`。**

- **满足 `有引用`**：两条 AC 的核心自动路径（REVIEW 持久化、发起方镜像、幂等重放、`MANUAL_HOLD`、abandon 后禁止 re-arm、终态集合、多组 batch）都有已提交、可复跑的测试/演练证据，且本审查者在当前 HEAD `975d18f` 复跑通过（§4）。
- **不满足 `已验证`**：按 status-sync 判定规则，`已验证` 需要“AC 全部关键分支 + 独立复跑 + HEAD 绑定 + 独立 oracle”。两条 AC 的**人工 re-arm / abandon / 释放**关键分支目前只有 runbook SQL（`docs/ops.md:873-925,1045-1122`）与复制该 SQL 的测试/演练，**没有已交付的 ops 入口/工具/部署**，授权角色、真实 S6 证据、审计工单这些前置条件没有代码或测试强制；此外 AC-69 的“处置/每次 re-arm 结构化日志”“re-arm 后仍不可判定保持 REVIEW”“新 `refund_id` 重准入”、AC-71 的“同订单其他组不得打款/保持未关闭”“re-arm 后多组 Σ 预检 + 逐组打款”“AC-72 SLA 升级”均无当前 HEAD 的断言。逐项见 §5。
- **不能按“SCOPED-PASS = 全量”处理**：`PAY-OPS-MANUAL-02` 第 2 轮是 R3 **SCOPED-PASS**，其自身明确“不声称 AC-VERIFIED/Release”，范围只是 B-1…B-3（release guard、carrier-first、①/多组/D7b）。本状态同步只把它作为“有引用”的已审证据，不作为 `已验证` 依据。

> 不得把本判决当作 AC-69/AC-71 全量验收或 Release；`有引用` 只表示“关键分支有可复跑已审证据，但仍有未覆盖分支”。

## 2. 既有已提交证据（复核，不作为作者自述）

| 证据 | 位置 / HEAD | 在本判定中的作用 |
|---|---|---|
| `PAY-OPS-MANUAL-02` 第 2 轮 SCOPED-PASS | 台账 `docs/review-tracking.md`（2026-11-29，`f9e6edb..4206c27`；独立 reviewer `reviewer-pay-ops-impl-01`） | release guard、carrier-first re-arm、TCC ①/多组、drill D7b 的已审证据；明确只覆盖声明范围 |
| `TestAC62ReleaseRequiresAppTermination` | `internal/services/order/ac62_release_app_termination_test.go`；HEAD 复跑 PASS | AC-69/71 的“abandon 后不释放 / release 前置”边界（AC-62） |
| `TestAC71TccNoRearmAfterAbandon` / `TestAC71TccTerminalSetNoRearm` / `TestAC71TccMultiGroupBatchNoRearm` | `internal/services/order/ac71_rearm_after_abandon_test.go:14`、`ac71_terminal_set_test.go:13,90`；HEAD 复跑 PASS | abandon 后 0 rows、`FAILED_PERMANENT`/`REJECTED`/`CANCELLED` 终态、多组 batch 的 runbook guard |
| `TestAC50Review*`（19 个） | `internal/services/order/ac50_review_integration_test.go:102,159,203,261,347,374,405,438,469,510,537,567,597,714,751`；`ac50_review_audit_fault_test.go:18,117,184,248`；`ac50_review_race_test.go:59,102,143,179`；HEAD 复跑 PASS | AC-69 的持久化/镜像/重放/审计留存/并发/晚到 CANCELLED 不清洗 |
| `TestTCCReview*`（7 个） | `internal/services/order/tcc_review_integration_test.go:34,137,228,330,350,392,414`；HEAD 复跑 PASS | AC-71 的合法读回、`MANUAL_HOLD`、自动重试 0 写、re-arm 续跑、失败关闭、其他 batch 隔离 |
| `TestReviewTask*` / `TestReviewCanonicalParseAndTruncate` | `internal/services/aftersales/review_task_integration_test.go:33,64,109,133`；HEAD 复跑 PASS | 普通售后 task 镜像、canonical `last_error`、8 次上限仍 `PENDING`、非 REVIEW 仍 `FAILED_PERMANENT` |
| v1.13 “abandon 后禁止 re-arm”子句 | spec `:463`/`:487`；台账 2026-11-29 人类批准 | 本次判定依据的契约文本；不把契约文本当作执行证据 |

**HEAD 已前移，旧证据需重新绑定**：`4206c27..HEAD` 对 review 相关生产代码仍有实质改动（`git diff --stat 4206c27..HEAD`：`refund_admission.go` 92 行、`aftersales/workers.go` 62 行、`tcc_admission.go`/`tcc_settlement.go` 小改；含 `PAY-AC58-LEDGER-01` 的 `refund_applications` 写入与 `AC27-TASK-GUARD-01` 的 `FAILED_PERMANENT` 终态）。因此 `4206c27` 的 SCOPED-PASS 不能直接当作 `975d18f` 的绑定；本次以 §4 复跑 + §3 代码核对建立当前 HEAD 的事实。

## 3. 逐 clause 核对（当前 HEAD `975d18f` 代码 + 已提交测试）

### 3.1 AC-69（复核项的有界人工处置）

| # | AC 关键分支 | 断言 / 代码位置（HEAD） | 覆盖 |
|---|---|---|---|
| 1 | 无法按 AC-50 合法分支判定 → 持久化 `REVIEW_REQUIRED`，与 PRE/POST 严格区分 | `TestAC50ReviewMapping`（`ac50_review_integration_test.go:102`）断言 admission `REVIEW_REQUIRED/PENDING_REMOTE`、无 PRE/POST、无 release、0 Payment；`writeAdmissionTx2`（`refund_admission.go:1074-1129`）只在 `result` 分支写 PRE/POST 事件 | 有 |
| 2 | 唯一权威载体 `order_refund_admissions`；发起方镜像分路径 | TCC：`persistTCCReviewTx`（`refund_admission.go:1036-1072`）写 batch `MANUAL_HOLD`+canonical `last_error` 与 `refund_applications.admission_result`，0 行即回滚；`TestTCCReviewManualHold`、`TestTCCReviewFreshSourceGate`、`TestTCCReviewGateApplicationMirrorZeroRows`。普通售后：`TestReviewTaskMirror`（task `PENDING`+canonical `last_error`）、`TestReviewTaskRetryStaysPending`；`TestAC50ReviewOrdinaryAfterSaleNoApplicationRow`（`:751`）断言 REVIEW 不新建 `refund_applications` 行 | 有 |
| 3 | 成功谓词只接受 `state=result` 且 `result ∈ {PRE,POST}`；REVIEW/`PENDING_REMOTE` 判为未成功 | `classifyExistingAdmission`（`refund_admission.go:158-176`）；`TestAC50ReviewUnknownProbeStatus`（`:714`）保持占位 `POST/PENDING` 不被误判；`TestAC50ReviewLateCancelDoesNotWash`（race `:179`）REVIEW 行不被晚到 CANCELLED 覆盖 | 有 |
| 4 | 同 `refund_id` 重放在任何 Payment 读/远程探测前返回同一结果，且不新增写入 | `TestAC50ReviewReplay`（`:261`）含 Payment down 的预置 REVIEW 行（get=0、cancel=0、version 不变）；`TestTCCReviewManualHold` 重放不探测；`TestAC50ReviewConsumerNoAutoPre`（audit `:248`）晚到 CANCELLED 后 3 次重放零 outbox | 有 |
| 5 | WHILE REVIEW：许可原值、承诺 `RESERVED`、订单生命周期/组进度/预留不变；不调 Payment、不释放、不关闭、不写 `DONE` | `TestAC50ReviewMapping`（permit `CONSUMED`、commitment `RESERVED`、0 release/0 Payment）；`TestAC50ReviewLegacyUnclassifiable`（permit 不变）；`TestAC50ReviewConsumerNoAutoPre` | 有 |
| 6 | 自动重试幂等；普通售后达到 8 次仍 `PENDING`、不自动 `FAILED_PERMANENT`；TCC `MANUAL_HOLD` | `TestReviewTaskRetryStaysPending`（attempts=8、`PENDING`、scanner 不再 claim）；`TestReviewTaskNonReviewKeepsPermanentFailure`（非 REVIEW 仍 `FAILED_PERMANENT`）；`TestTCCReviewManualHold`（稳定 token、version 不变） | 有 |
| 7 | 人工 re-arm：仅授权角色、真实 S6 证据、授权+审计工单，一次版本化清除 → `PENDING_REMOTE` 重评；证据不足/越权/重复 re-arm/仍不可判定 → 拒绝/保持 REVIEW；**abandon 后禁止 re-arm** | 正例只有 runbook SQL：`TestTCCReviewRearmResumes`（`tcc_review_integration_test.go:137`）、`TestOpsReplayTCCRearmReDriveConvergence`/`PostConvergence`、`TestOpsReplayNowbRearmConvergesToPre`、`TestAC50ReviewAuditAndRearmRetention`（`ac50_review_audit_fault_test.go:18`，raw SQL 版本 CAS）；abandon 后：`TestAC71TccNoRearmAfterAbandon`/`TerminalSet`/`MultiGroupBatch`（raw runbook SQL 0 rows）+ drill D7b。**没有生产 re-arm 入口**（`docs/ops.md:943-951`：`cmd/ops`、`0024`、授权表、admin RPC 已撤回；“no ops tool”）；授权角色/S6 证据/工单前置只由 runbook 人工程序保证，测试未覆盖越权/证据不足/重复 re-arm；**“re-arm 后仍不可判定 → 回到 REVIEW”无断言** | **缺（关键分支只到 runbook SQL）** |
| 8 | 新 `refund_id` 续办：先按 AC-62/D-24 处置旧承诺，再重新准入；不得改旧记录 | AC-62 release guard 有 `TestAC62ReleaseRequiresAppTermination`；**无“release 后新 `refund_id` 重新准入”的端到端断言** | **缺** |
| 9 | 可追溯审计：admission 行不删除、`version` 单调、`created_at`/`updated_at`；`last_error` canonical（512/1024）；结构化日志记录进入/每次 re-arm/处置；ops 工单记录操作人/授权人/证据/时间/金额/原因 | `TestAC50ReviewAuditAndRearmRetention`：REVIEW 行保留、`created_at` 不变、`version` 单调 +1、re-arm 后 batch `last_error` 仍在；`TestReviewTaskMirror`/`TestTCCReviewManualHold`/`TestReviewCanonicalParseAndTruncate`/`TestTCCReviewLastErrorTruncation1024` 覆盖 canonical 与截断。**未覆盖**：`updated_at` 断言、每次处置/re-arm 的结构化日志（代码只有进入日志 `refund_admission.go:629-634,1114-1119`；re-arm/处置日志是 runbook 人工步骤）、ops 工单字段（无工具/无校验）、删除/重置 admission 或清空 `last_error` 的负例 | **部分（审计工具面缺）** |

### 3.2 AC-71（TCC 复核终态与人工持有）

| # | AC 关键分支 | 断言 / 代码位置（HEAD） | 覆盖 |
|---|---|---|---|
| 1 | `REVIEW_REQUIRED` 作为合法持久裁决读回；不判非法、不失败/回滚；返回带 `batch_id/refund_id/group_no/reason` 的 `REFUND_ADMISSION_CONFLICT` | `TestTCCReviewManualHold`（`tcc_review_integration_test.go:34`）；`ensureTccRemoteAdmissionTx`（`tcc_settlement.go:877-878`）把 REVIEW 列为合法值 | 有 |
| 2 | 批次 `MANUAL_HOLD`（非 `DONE/ADMITTED/PAYING/FAILED_PERMANENT`）；申请 `PENDING`+`admission_result=REVIEW_REQUIRED`；可查询原因（batch `last_error`） | `TestTCCReviewManualHold` 断言 batch `MANUAL_HOLD`、app `PENDING/REVIEW`、canonical `last_error`；`persistTCCReviewTx` | 有 |
| 3 | WHILE `MANUAL_HOLD`：停止自动重试/续跑/打款；不得只对已准入组打款；Σ 预检不变；不得当已退款/已释放/已关闭 | `TestTCCReviewManualHold`：`Payment.RefundBatch=0`、重试稳定 token + batch/app/admission version 不变；`persistTCCReviewTx` 对 batch/app 镜像 0 行的整事务回滚（`TestTCCReviewTx2BatchGateRollsBack`、`TestTCCReviewGateApplicationMirrorZeroRows`）；**“同 batch 多组中一组已准入、不得只对它打款”无直接断言**（Σ 预检由 AC-51/65 证据承担，二者仍 `有引用`） | 部分 |
| 4 | 同订单其他组/其他订单/其他 `payment_no` 不受本批阻塞；同订单其他组保持未关闭、不得打款直到本批处置完成 | `TestTCCReviewOtherBatchUnaffected`（`:414`）覆盖**其他订单/批次**（A `MANUAL_HOLD` 0 Payment，B 继续 1 Payment）；`TestAC71TccMultiGroupBatchNoRearm`（`ac71_terminal_set_test.go:90`）只断言多组 batch 保持 `MANUAL_HOLD`、G2 admission/commitment 不变，**未断言同订单健康组不得打款/保持未关闭** | 部分 |
| 5 | 人工 re-arm（仅 abandon 前）→ 同 batch/同 `refund_id` 重新准入；PRE/POST 后继续原 Σ 预检与逐组打款（跳过已 `SETTLED`/已退款组）；仍不可判定 → 再次 `MANUAL_HOLD` | `TestTCCReviewRearmResumes`（`:137`）re-arm → PRE → `Payment.RefundBatch=1`；`TestOpsReplayTCCRearmReDriveConvergence`/`PostConvergence`；`TestAC50ReviewAuditAndRearmRetention`。**未覆盖**：多组 re-arm 后跳过已 `SETTLED`/已退款组；re-arm 后仍不可判定再次 `MANUAL_HOLD`；这些测试的 re-arm 也是 raw SQL | 部分 |
| 6 | abandon 后禁止 re-arm；终态集合（`FAILED_PERMANENT`/`REJECTED`/`CANCELLED`）；多组 batch 全组 0 rows；强制 `ADMITTING` 时 driver 拒绝、0 Payment | `TestAC71TccNoRearmAfterAbandon`、`TestAC71TccTerminalSetNoRearm`、`TestAC71TccMultiGroupBatchNoRearm`；drill D7b（`PAY-OPS-MANUAL-02`）。**均是 runbook SQL + 测试内复制 SQL**，不是生产入口 | 有（runbook 范围） |
| 7 | 超过 AC-72 处置 SLA → 升级告警至运营负责人/财务；不得自动关闭/释放/退款/删除 | **无测试/无部署**：SLA 查询只在 `docs/ops.md:838-869` runbook；`REVIEW-REQUIRED-ALERTS-01`（5 分钟告警/值班部署）与 `REVIEW-REQUIRED-ENTRY-01`（人工入口）在 §15.3 仍为 **未验证**（`spec.md:1171-1172`）；AC-72 只后端段 `已验证` | **缺** |

## 4. 独立复跑（HEAD `975d18f`，包间串行）

环境（按任务书；只读；MySQL 127.0.0.1:3306）：

```bash
export PATH="$PWD/.tmp/bin:$PATH" GOCACHE="$PWD/.tmp/gocache" GOTMPDIR="$PWD/.tmp/gotmp" \
  GOMODCACHE="$PWD/.tmp/modcache" GOPATH="$PWD/.tmp/gopath" \
  GOLANGCI_LINT_CACHE="$PWD/.tmp/golangci-cache" GOSUMDB=sum.golang.org \
  GOTOOLCHAIN=go1.27.4 GOFLAGS=-mod=readonly GOPROXY=off
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'
```

| # | 命令 | 结果 | 原始日志 |
|---|---|---|---|
| 1 | `go test -p 1 ./internal/services/order -run 'TestAC71\|TestAC50Review\|TestAC62\|TestAC69' -count=1 -v` | **PASS 29/29**，`ok ... 65.401s`，EXIT 0；0 FAIL/0 SKIP | `rerun-order.txt` |
| 2 | `go test -p 1 ./internal/services/aftersales -run 'TestReview\|TestRefundTask' -count=1 -v` | **PASS 5/5**，`ok ... 4.073s`，EXIT 0；0 FAIL/0 SKIP | `rerun-aftersales.txt` |
| 3（补充） | `go test -p 1 ./internal/services/order -run 'TestTCCReview\|TestAC71' -count=1 -v` | **PASS 11/11**，`ok ... 15.268s`，EXIT 0；0 FAIL/0 SKIP | `rerun-order-tccreview.txt` |

说明：

- 第 1 条是任务书原命令；它匹配到 `TestAC50Review*`/`TestAC62*`/`TestAC71*`，但不含 `TestTCCReview*`（AC-71 的主测试文件 `tcc_review_integration_test.go` 的 `TestTCCReviewManualHold` 等）。因此加跑第 3 条，避免 AC-71 的“合法读回/`MANUAL_HOLD`/re-arm 续跑”只引用旧 HEAD 证据。
- 本次只跑聚焦集合，**不声称全包**；未跑 `-race`（`PAY-OPS-MANUAL-02` 在 `4206c27` 做过 order 全包 `-race`，但 HEAD 已前移，不能作为 `975d18f` 的 race 绑定；本状态同步不升级 `已验证`，不以此替代全包/race）。NATS 未设置且本集合不依赖；Redis 不适用。
- `go version` = `go1.27.4 darwin/amd64`（`.tmp/modcache` 内 toolchain）；复跑前工作树仅有本 change 未跟踪的 evidence 文件。

## 5. 未覆盖与“为什么不是已验证”（独立判断）

### 5.1 阻断升级 `已验证` 的缺口（doc-only 0 blocker，但都是覆盖/交付缺口）

| # | 缺口 | 所属 AC | 判断依据 |
|---|---|---|---|
| G1 | **无已交付 ops 入口/工具/部署**：re-arm、abandon、release 只有 runbook SQL；`docs/ops.md:943-951` 明确 `cmd/ops`/admin RPC 已撤回，“no ops tool”，豁免仅 `AC-27-NOWB-01`/`AC-27-LIVE-01` | AC-69/71（受控人工 re-arm/处置） | AC-69 要求“授权角色 + 真实 S6 证据 + 授权 + 审计工单”；AC-71 要求“人工 re-arm 完成”；最关键的入口没有生产实现，测试复制 runbook SQL，无法证明授权/证据/工单前置被强制。**缺 ops 入口/部署阻断升级**（不阻断本次“保持 有引用”的 doc-only 结论）。 |
| G2 | **re-arm 的前置/负例未覆盖**：越权、证据不足、重复 re-arm、“re-arm 后仍不可判定保持 REVIEW”无测试 | AC-69 | 现有正例（`TestTCCReviewRearmResumes`、`TestOpsReplay*`）只覆盖“清除后重评成功”的路径；拒绝分支未断言。 |
| G3 | **审计的“处置面”未覆盖**：每次处置/每次 re-arm 的结构化日志、`updated_at`、ops 工单字段（操作人/授权人/证据/时间/金额/原因）无代码或测试；无法证明“不以删除/重置 admission/清空 `last_error` 作为处置”的负例 | AC-69 末条 | 代码只有“进入复核”日志（`refund_admission.go:629-634,1114-1119`）；re-arm/处置日志是 runbook 人工步骤；ops 工单无工具。 |
| G4 | **新 `refund_id` 续办未端到端**：AC-62 释放有测试，但“释放后以新 `refund_id` 重新准入、旧记录保留”无断言 | AC-69 | AC-69 倒数第二条。 |
| G5 | **同订单其他健康组“不得打款/保持未关闭”无直接断言**；re-arm 后多组 Σ 预检 + 跳过已 `SETTLED`/已退款组未覆盖 | AC-71 | `TestTCCReviewOtherBatchUnaffected` 只覆盖其他订单/批次；`TestAC71TccMultiGroupBatchNoRearm` 只覆盖多组 abandon 后 0 rows。 |
| G6 | **AC-72 SLA/告警/人工入口未交付**：`REVIEW-REQUIRED-ALERTS-01`（5 分钟告警/值班部署）与 `REVIEW-REQUIRED-ENTRY-01`（人工入口）在 §15.3 为未验证；AC-71 的“超 SLA 升级”无测试/无部署 | AC-71 末条（引用 AC-72） | `spec.md:1171-1172`；`docs/ops.md:838-869,940` 只有查询与 SLA 文字。 |
| G7 | **没有覆盖全量 SCOPED 的独立 oracle**：`PAY-OPS-MANUAL-02` SCOPED-PASS 的 oracle 是 AC/ADR 后置条件 + drill + 独立 SQL；对“人工入口/授权/审计/SLA”没有独立 oracle | AC-69/71 | 独立 oracle 必须不依赖实现自述；runbook SQL 与测试复制同一 SQL，属自证。 |

### 5.2 AC-61 边界（任务要求核对）

- **AC-61 第 1 条（捕获后 30 分钟未结算的“支付处理中”与运营告警）**：属结算可见性（AC-47/AC-61），**不是 AC-69/AC-71 的分支**，不作为这两条 AC 的证据，也不单独阻断它们的升级判定。
- **AC-61 第 2/3 条（人工重放入口；按 `refund_id`、TCC 加 `batch_id` 的人工 re-arm 入口；不得只依赖 `last_error` 发现队列）**：直接对应 AC-69/AC-71 的人工路径；目前只有 `docs/ops.md:824-940` 的 runbook 查询与手工 SQL，无入口交付；AC-61 仍 `有引用`（§15.1），不能为 AC-69/71 提供“入口已验证”依据。
- **AC-61 第 4 条（每日对账，含 `REVIEW_REQUIRED` 复核项）**：只有 runbook 对账 SQL（`docs/ops.md:926-940`），无自动化/测试；属 AC-61/AC-72 边界，不作为 AC-69/71 `已验证` 的证据，并作为“未覆盖”记录。
- 结论：AC-61 边界**支持保持 `有引用`**；其中“人工入口/对账”是 AC-69/AC-71 升级缺口的一部分，“30 分钟”不是。

### 5.3 对“保持”的说明

- 保持 `有引用` 不是低估证据：两条 AC 的自动路径与 runbook 守卫确实有当前 HEAD 可复跑证据（§3/§4）。
- 保持也**不是**说它们只差“可以更好”的补充：G1/G2/G3/G5/G6 是 AC 正文要求的关键分支/交付面，不是 nit；在这些缺口关闭前写 `已验证` 会违反“AC 全部关键分支 + 独立 oracle”的判定规则。

## 6. 交付三件事

**【测试范围】**：HEAD `975d18f` 上包间串行复跑 order 聚焦 29/29（AC-50 复核 23（19 集成/审计 + 4 race）+ AC-62 3 + AC-71 3）、order TCC 复核/AC-71 11/11、aftersales 复核 5/5；均为真实 MySQL，聚焦集合无 SKIP。证据：`rerun-order.txt`、`rerun-order-tccreview.txt`、`rerun-aftersales.txt`。

**【未覆盖范围】**：本 change 是 doc-only 状态审查，未新增/修改测试；未跑全包、未跑 `-race`、未跑 drill（依赖 `PAY-OPS-MANUAL-02` 既有 drill 证据，未在本 HEAD 复跑）、未跑 DTM/NATS 端到端、未验证 ops 入口/授权/工单/SLA 告警部署、未验证 AC-61 对账自动化、未验证 AC-72 ENTRY/ALERTS。§5 的 G1–G7 即未覆盖/缺口清单。

**【取舍】**：不升级 `已验证`，避免把 SCOPED-PASS 当全量；不把“无 ops 工具”作为本次 doc-only 的 blocker（本次变更只做状态判定，0 blocker），但明确它阻断升级；不修改 AC/INV 正文、不改 §15.3、不改代码/测试；不提交 git。

## 7. HEAD 绑定与只读约束

- HEAD：`975d18f46826041805c0a7934fb7377e9d57e1ad`（`docs(aftersales): AC27-TASK-GUARD-01 R3 PASS + note corrections`）。
- 复跑前 `git status --porcelain` 仅本 change 未跟踪文件；本 change 只新增 `docs/implementation/PAY-AC6971-STATUS-01/**`、修改 `specs/0002-payment-settlement-admission/spec.md` §15.1 的 AC-69/AC-71 行（证据/审查者；状态不变）与 `docs/review-tracking.md` 顶部台账。
- 未改代码、测试、迁移、proto、AC/INV 正文或其他 AC；未改 §15.2/§15.3；未提交 git；`release_status: NOT RELEASE`。
- 风险层 R2（审查者不升级：doc-only，无行为/AC 语义变更；高风险 AC 的覆盖结论按 R2 证据规则记录）。
