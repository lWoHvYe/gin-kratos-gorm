# review — OPS-ALERTS-01（R2，代码阶段；复核队列 5 分钟告警规则）

| 项 | 值 |
|---|---|
| change_id | `OPS-ALERTS-01` |
| 级别 / 阶段 | 实现变更（ops 告警配置）/ 代码 |
| 风险层 | **R2**（作者声明；审查者不升级，理由见 §1） |
| base / head | `d70b520` / `738624ad5c0a71c984d993334ac1ac4b051dc007`（code/config `12726c7`；`738624a` 仅 evidence） |
| Spec / ADR | `specs/0002-payment-settlement-admission/spec.md` AC-61/AC-72（AC-69/AC-71 不改状态）；`docs/ops.md` 复核对账段；`REVIEW-REQUIRED-ALERTS-01`（DEFERRED，owner ops，2026-12-31） |
| 审查者 | `reviewer-ops-alerts-01`（独立；未参与写作；只读；只新增本报告、更新台账与台账待办） |
| 裁决 | **SCOPED-PASS（R2 2/2；本 change 规则段范围；非 AC-72 全量）** |
| 轮次 | R2 2/2（R2 1/2 的 FAIL 记录见 §4/§8；2/2 修复验证见 §9） |
| 未覆盖（SCOPED 边界） | 真实 Alertmanager 路由/值班部署；live Prometheus scrape/firing/告警投递；after-sale 告警与 review 告警的重复分页；abandon 负债项与 active review 的区分；真实 gauge 的 1m 刷新在故障/慢 DB 下的迟到；全包/集成测试（本 change 无 Go 改动） |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**：AC-61/69/71 保持 `有引用`；AC-72 仍只后端段 `已验证`；`REVIEW-REQUIRED-ALERTS-01` 仍 DEFERRED；不整体升级 AC-72/61 |

> **阅读顺序**：§1–§8 是 R2 1/2（HEAD `a8070e0`）的原始记录，保留 FAIL 与 B1/B2 的现场；§9 是 R2 2/2（HEAD `738624a`；code/config `12726c7`）的修复验证与最终裁决。最终结论以 §9 为准。

## review_scope

- 变更：`git diff d70b520..a8070e0 --name-status` = `deploy/compose/observability/alerts.yml`（M）、`alerts_test.yml`（M）、`scripts/check-alerts.sh`（M）、`docs/ops.md`（M）、`docs/implementation/OPS-ALERTS-01/{plan.md,tasks.md,evidence/checks.txt}`（A）。
- 范围核对：`git diff --name-only d70b520..a8070e0 -- internal migrations api frontend specs` **空**；无 `internal/`、迁移、`api/`、`frontend/`、`specs/` 改动；无 AC/INV 正文改动；无删除既有测试；无新增依赖。
- 审查对象：两条新增告警的 expr/for/severity 与 AC-72 指标语义；promtool 用例是否真实覆盖两条规则；`scripts/check-alerts.sh` 的 required map 是否同步；`docs/ops.md` 是否与规则实际一致；是否夹带 deploy 之外的高危代码/迁移/AC；是否有“告警规则已上线/值班部署已完成”的过度声明。
- 已读：宪法 v5.0.0、AGENTS v4.4.1、review-task v1.6.1（§3 C4、§5、§6、§9）、`docs/development.md` 全文、台账顶部、SPEC-0002 AC-61/AC-69/AC-71/AC-72 与 §15.1/§15.3、`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 的告警/AC-72 段、`docs/ops.md:800-950`、`docs/implementation/OPS-ALERTS-01/{plan.md,tasks.md,evidence/checks.txt}`、`deploy/compose/observability/{alerts.yml,alerts_test.yml,prometheus.yml}`、`scripts/check-alerts.sh`、`internal/platform/metrics/metrics.go`、`internal/services/order/worker.go`、`cmd/order/main.go`、`internal/services/aftersales/workers.go`。
- 不审：真实 Alertmanager/值班部署（本 change 非目标）；`REVIEW-REQUIRED-ENTRY-01` 用户入口；AC-61 人工 re-arm 入口实现；全仓集成/全包 `-race`（本 change 无 Go 改动）。
- 只读；未改代码/配置/plan/evidence/AC 正文；不提交 git。

## 1. 变更切片模型与风险层

| 模型 | 触发/位置 | 状态/所有者 | 后置条件 | 权威/oracle | AC |
|---|---|---|---|---|---|
| **M1 规则 `MallRefundReviewPending`** | `alerts.yml:64-69`；`mall_refund_review_backlog > 0`，`for: 1m`，warning | Prometheus rule（ops）；指标由 Order 既有 tick 刷新 | backlog 存在 ≥1m 后 firing；annotation 指向 `REVIEW_REQUIRED` 待处理 | `alerts.yml` + `promtool` + `scripts/check-alerts.sh` | AC-72/AC-61 |
| **M2 规则 `MallRefundReviewStalled`** | `alerts.yml:70-75`；`mall_refund_review_oldest_seconds > 300`，`for: 1m`，critical | 同上 | `oldest>300` 持续 1m 后 firing；annotation 指向 >5m | 同上 | AC-72/AC-61 |
| **M3 promtool 用例** | `alerts_test.yml:15-18,44-55`；series/eval_time/exp_labels/exp_annotations | `alerts_test.yml`（ops） | `promtool test rules` SUCCESS，两条规则各有一个正例 | `promtool test rules`（独立于实现自述） | AC-72 |
| **M4 结构守卫** | `scripts/check-alerts.sh:13-28`；required map + exact expr/for/severity | `scripts/`（仓库） | 6 条规则的 expr/for/severity 与 map 一致；缺/错即 abort | `./scripts/check-alerts.sh` | AC-72 |
| **M5 文档/证据** | `docs/ops.md:936-942`；`evidence/checks.txt`；`plan.md`/`tasks.md` | 作者/ops | docs 指向已实现规则；evidence 绑定 head + 三节 | `docs/ops.md`、`checks.txt`、`git` facts | AC-61/AC-72 |
| **M6 指标刷新依赖** | `cmd/order/main.go:34`（`RunExpiry(..., time.Minute)`）；`internal/services/order/worker.go:66-77`（`MIN(updated_at)`/`COUNT(*)`） | Order 既有 tick（未改） | gauge 每 1m 刷新；只看 `REVIEW_REQUIRED + PENDING_REMOTE` | `worker.go`、`metrics.go`、`prometheus.yml:13-15`（生产 eval 15s） | AC-72 |

**风险层结论**：作者声明 R2，审查者**不升级**。本 change 只改告警规则/测试/结构守卫/文档，不改生产 Go、迁移、schema、状态机、后端准入语义；但 M1/M2 是 AC-72 对外可见性交付，且涉及 5 分钟 SLA 语义与资金复核队列，故按 R2 的“可复跑 + 变更切片模型 + 证据”审，不降为 R1。若作者把 AC-72 整体升为 `已验证` 或把部署/值班算入本 change，则应升 R3；本 change 明确未这样做。

## 2. 独立复跑（HEAD `a8070e0`）

环境：仓库 `HEAD = a8070e0d19fb510a987120de1b7ee336ad5adff3`（工作树干净）；`ruby 2.6.10`；`docker 29.9.2`；镜像 `prom/prometheus:v3.1.0`（脚本默认）。未启动 compose/Prometheus/Alertmanager。

| # | 检查 | 结果 |
|---|---|---|
| 1 | HEAD `a8070e0`：`./scripts/check-alerts.sh` | **PASS**：`[alerts] OK (6 after-sale backlog rules)` / `SUCCESS` / `EXIT=0` |
| 2 | base `d70b520`（`git archive d70b520` 到临时树，只读）：`./scripts/check-alerts.sh` | **PASS，但输出为 `[alerts] OK (4 after-sale backlog rules)` / `SUCCESS` / `EXIT=0`**；base 的 `alerts.yml` 只有 63 行，required map 只有 4 条（`git show d70b520:scripts/check-alerts.sh`），见 B1 |
| 3 | 审查者临时 promtool 边界探针（不进仓库）：把 `alerts.yml` 复制到 `/tmp`，series `mall_refund_review_oldest_seconds = 0x5 301x10`，`eval_time` 5m/6m/7m；5m/6m 断言无 alert，7m 断言有 alert | **5m/6m 无 firing；7m firing**（`LATENCY2_EXIT=0`）；说明“条件在 5m 才成立”时 `for: 1m` 的首个 firing 至少晚于 5m；见 B2 |
| 4 | `git diff --name-only d70b520..a8070e0 -- internal migrations api frontend specs` | **空**（无高危代码/迁移/AC 正文夹带） |
| 5 | `git diff d70b520..a8070e0 --stat` | 7 files, +86/−4；与作者范围声明一致 |

**未跑**：真实 Alertmanager 路由/值班部署、live Prometheus scrape/firing、告警投递到 receiver、after-sale 与 review 告警的联合分页、abandon 负债项的告警行为、全包/集成测试（本 change 无 Go 改动）。这些不影响 B1/B2 的结论，但见 §6/§7。

## 3. 事实核对

### 3.1 expr / 指标语义

- `mall_refund_review_backlog`/`mall_refund_review_oldest_seconds` 在 `internal/platform/metrics/metrics.go:82-92` 定义，`internal/services/order/worker.go:66-77` 以 `result='REVIEW_REQUIRED' AND state='PENDING_REMOTE'` 计数、`MIN(updated_at)` 求最老；零元路径不写该表，故按构造不含零元。与 AC-72 的“持久化复核项计数/最老未处置时长、零元不混入”一致（零元不持久化）。
- `MallRefundReviewPending` 的 `backlog > 0` 与 `MallRefundReviewStalled` 的 `oldest > 300` 使用了正确的指标名和 5 分钟阈值；severity 分别为 warning/critical，符合“先警示、>5m 升级”的合理分层。
- `for: 1m` 作为去抖本身合理；但它与 `oldest > 300` 组合使 `MallRefundReviewStalled` 的**首个 firing 不可能早于 300s+1m**（生产 eval 15s 时约 6m；审查者 1m 步长探针首个 firing 在 7m）。`MallRefundReviewPending`（backlog>0）可在约 1-2m 内 firing，是本对规则中唯一能在 5 分钟内给出可见性的规则。plan `plan.md:30`（a8070e0）把两者统一称为“与 AC-72 5 分钟语义一致”，但未指定哪条规则承担 5 分钟 SLA；见 B2。

### 3.2 promtool 用例是否真实覆盖

- `alerts_test.yml:15-18` 新增 `mall_refund_review_backlog='1x20'`、`mall_refund_review_oldest_seconds='301x20'`；`:44-55` 对两条规则分别在 `eval_time: 6m` 断言 `exp_labels`（severity）与 `exp_annotations`（summary）。两段断言是真实的：删掉任一规则/改错 annotation/severity，promtool 会失败；HEAD 实跑 `SUCCESS`。
- 但两条用例都让条件从 t=0 起就为真（backlog=1、oldest=301），`eval_time: 6m` 只证明“持续为真时 firing”，**不能证明“条件在 5m 才成立时仍能在 5m 内 firing”**；这正好漏掉 B2 的边界。没有负例（backlog=0、oldest=299、条件在 5m 才成立）来证明阈值和 5 分钟语义。结构守卫 `scripts/check-alerts.sh` 额外把 expr/for/severity 精确 pin 住，能补一部分“阈值写错”的风险，但不能补“时间边界”的证据。
- `scripts/check-alerts.sh` 的 required map 已同步：`MallRefundReviewPending`/`MallRefundReviewStalled` 两条在 `:18-19`，expr/for/severity 与 `alerts.yml` 一致；HEAD 实跑 6 条 OK。

### 3.3 docs/ops.md 与实际规则

- `docs/ops.md:936-942` 指向 `deploy/compose/observability/alerts.yml`、两条规则名、指标名、promtool/结构守卫，并明确写“deployment/duty routing remains an ops responsibility (`REVIEW-REQUIRED-ALERTS-01`)”。**没有**“值班部署已完成”或“告警已上线”的声明；`docs/ops.md:827-830` 仍把 5 分钟告警/入口标为不属于该 runbook。故“误称值班部署已完成”这一项**不成立**。
- 但 `specs/0002-.../spec.md:1171` 的 DEFERRED 行仍写“5-minute alert rule/on-call deployment not delivered”；本 change 已交付规则文件（未部署），该 DEFERRED 行的“rule”半句已过期。状态仍是 DEFERRED（部署/值班未交付），不应整体升级；属文本同步注记（N4）。
- `docs/ops.md:936` 的“implemented”是仓库内规则实现，不是部署/上线声明；commit title “5-minute refund review alerts”同理。未发现 AC-72 禁止的“5 分钟告警已上线”过度声明。

### 3.4 与现有 after-sale 告警的冲突/重复

- `mall_aftersale_refund_backlog`/`oldest_seconds` 由 `internal/services/aftersales/workers.go:1074-1078` 对 `after_sale_refund_tasks.status IN ('PENDING','PROCESSING')` 计数；REVIEW_REQUIRED 的普通售后 task 按 SPEC 保持 `PENDING`，所以 `MallAfterSaleRefundBacklog`（>0, 10m warning）和 `MallAfterSaleRefundStalled`（>300, 5m critical）会与新的 review 告警**覆盖同一批普通售后 REVIEW 项**，可能重复分页。两者不是矛盾（指标不同、review 更早更具体），但属于运营噪声；见 N2，非阻断。

### 3.5 abandon 负债项

- abandon 后 admission 仍 `REVIEW_REQUIRED/PENDING_REMOTE`（SPEC-0002 v1.13 §12、`docs/ops.md:1203-1205`），`worker.go:66-77` 的 gauge 仍会计入；因此 `MallRefundReviewPending`/`Stalled` 会对 abandon 负债项持续 firing。SPEC 说 abandon 项“计入 AC-72 backlog（负债）”、但“未处置口径不含已 abandon 的人工持有项；按负债单列，不触发 7 天未处置阻断”；5 分钟告警不是 7 天阻断，runbook 也明确 liability is real。当前规则无法区分 active review 与 abandon 负债，可能把负债项当作 stalled review；见 N3，非阻断（若 PO 要求排除，需要指标/规则另立 change，不得在本 change 内夹带 metric 改动）。

### 3.6 范围/夹带/AC

- diff 仅 deploy/docs/scripts；`internal/migrations/api/frontend/specs` 为空；无 AC/INV 正文改动；未改 `REVIEW-REQUIRED-ENTRY-01`；未做值班路由/用户入口/ops 工具。与 plan 非目标一致。
- `tasks.md` T4 未勾选（evidence + 独立 R2 审查）符合“审查未完成”的状态；不是缺陷。

## 4. 阻断项（一次列全）

### B1（blocker，证据绑定/事实不符）— 证据 HEAD 是 base，且输出在 base 不可能产生；缺三节

- 位置：`docs/implementation/OPS-ALERTS-01/evidence/checks.txt:1` 写 `HEAD: d70b5204001c02056a6543327665e601359ed412`，但同一文件记录 `[alerts] OK (6 after-sale backlog rules)` + `SUCCESS`。
- 事实：base `d70b520` 的 `scripts/check-alerts.sh` 只有 4 条 required（`git show d70b520:scripts/check-alerts.sh`），`deploy/compose/observability/alerts.yml` 63 行、无两条 review 规则；审查者在 `git archive d70b520` 临时树实跑得到 `[alerts] OK (4 after-sale backlog rules)` / `SUCCESS` / exit 0。因此 `checks.txt` 记录的输出**不可能来自它声称的 HEAD**；它是用含未提交改动的 worktree 跑的，只把当时 HEAD（base）写进了证据。
- 同时，evidence 缺少宪法 13 / review-task §5 要求的【测试范围】【未覆盖范围】【取舍】；`plan.md` 的“检查”表和“已知限制”不能替代 evidence 三节。
- 影响：证据未绑定本次送审 HEAD（`a8070e0`），且内容与所称 HEAD 不一致；按 review-task §5 属于证据失效（本应退回、不计轮次），按 §8 的证据内容与事实不符属于证据缺口，构成阻断。
- 关闭判据（不写怎么改）：`checks.txt`（或新增 evidence）在本次送审 HEAD 上复跑，记录该 HEAD 的完整 hash、命令、原始输出；三节齐备；任何“HEAD: …”字段都能由该 HEAD 复现（`git archive <head>` 或干净 worktree 上运行得到同一输出）。修复前会失败的检查：在 `d70b520` 上运行 `./scripts/check-alerts.sh` 输出 4 条，而 `checks.txt` 在同一 HEAD 声称 6 条；该命令/事实核对即为失败项。

### B2（blocker，5 分钟语义/边界证据）— `MallRefundReviewStalled` 的 `oldest>300 + for:1m` 不能在 5 分钟内 firing，plan 的统一声明不成立

- 位置（a8070e0）：`alerts.yml:70-75`；`plan.md:30`（“规则 expr/for/severity 与 AC-72 5 分钟语义一致”）；`docs/ops.md:936-938`（“The 5-minute alert rules … both `for: 1m`”）；`alerts_test.yml:44-55`（6m 用例使用从 t=0 起就为 301 的 series）。
- 事实/算术：gauge 每 1m 由 Order 既有 tick 刷新（`cmd/order/main.go:34`、`worker.go:66-77`），`oldest_seconds` 只在复核项已经 5m 老之后才 >300；`for: 1m` 再要求该条件持续 1m。生产 eval 15s 时最早约 `300s + 1m`（≈6m）才 firing；审查者 1m 步长 promtool 探针（`0x5 301x10`，5m/6m/7m）显示 5m/6m 无 firing、7m firing。也就是说，`MallRefundReviewStalled` 不是“5 分钟内告警”，而是“超过 5m 后的延后升级”。`MallRefundReviewPending`（backlog>0）确实可以在约 1-2m 内 firing，可能是真正的 5 分钟可见性载体，但 plan/docs 没有指定它承担 SLA，也没有说明 critical 的 >5m 升级是设计意图；作者测试的 6m 用例（301 从 t=0）无法发现这一边界。
- 影响：AC-61/AC-72 的“5 分钟内告警”交付没有被证明；plan `:30` 的统一声明与事实不符。若 warning 是 5 分钟载体，则需要明确并接受 critical 的延后；若 critical 也必须在 5 分钟内，则当前规则不满足，且可能需要指标/规则层面的设计变更（回 Spec/ADR，不在本 change 内夹带）。
- 关闭判据（不写怎么改）：证据明确指定哪条规则承担 5 分钟 SLA，并给出从“复核项进入/条件成立”到 firing 的可复算时间（含 1m gauge 刷新与 eval 间隔）；若承担者是 `MallRefundReviewPending`，在 plan/docs 明示 `MallRefundReviewStalled` 是 >5m 升级并取得人类接受；若要求 critical 在 5 分钟内，则证明新规则能在 300s 内 firing。promtool 至少新增一个“条件在 5m 才成立”的边界用例（当前用例从 t=0 起为真，修复前不会失败）；若无法在当前指标/规则下满足，回到 Spec/ADR，不允许用本 change 内的局部补丁掩盖。修复前会失败的检查：审查者临时 promtool 探针（`0x5 301x10`，5m/6m 无 alert、7m 才有 alert）即为该边界的失败 oracle；作者现有 6m 用例不会失败，故 plan 需说明为何现有证据不足。

## 5. AC 状态判定

| AC | 本 change 前 | 本 change 后 | 依据 |
|---|---|---|---|
| AC-61 | 有引用 | **有引用（保持）** | 告警规则文件在仓库内，但未部署/值班路由；人工 re-arm 入口仍归 `REVIEW-REQUIRED-ENTRY-01`；B1/B2 已在 R2 2/2 关闭（§9），但部署/值班未交付；不升级 |
| AC-69 | 有引用 | **有引用（保持）** | 本 change 不改其代码/证据；无 AC/INV 正文改动 |
| AC-71 | 有引用 | **有引用（保持）** | 同上；`MANUAL_HOLD`/SLA 行为未改 |
| AC-72 | 后端段 `已验证`（整体明确不是 `已验证`） | **后端段 `已验证` 保持；告警规则段 SCOPED-PASS（§9），不整体升级** | 规则/promtool 在仓库内且 HEAD 复跑通过；B1/B2 已在 R2 2/2 关闭（§9），但部署/值班未交付；`REVIEW-REQUIRED-ALERTS-01` 仍 DEFERRED；不声称“5 分钟告警已上线” |

**明确不升级**：本 change 只交付规则段，不整体升级 AC-72/61；不把 `REVIEW-REQUIRED-ALERTS-01` 的 DEFERRED 行改成 `已验证`；不写 `AC-VERIFIED`。

## 6. 非阻断项与 §9 唯一去向

| # | 观察 | 去向（唯一） |
|---|---|---|
| N1 | promtool 只有正例（backlog=1、oldest=301 从 t=0 起），缺 backlog=0/oldest=299/条件在 5m 才成立的边界/负例；结构守卫 pin 了 expr，但仍缺时间边界证据 | **hardening**（test；owner lead/2026-12-31）；B2 关闭时一并补边界用例 |
| N2 | 普通售后 REVIEW task 保持 `PENDING`，`MallAfterSaleRefundBacklog`/`Stalled` 会与新 review 告警重复覆盖同一批项，可能重复分页；不是矛盾 | **hardening/backlog**（ops；owner ops/2026-12-31；可在 runbook 标注两条规则的分工，或另立 change 去重） |
| N3 | abandon 负债项仍计入 gauge，`MallRefundReviewPending`/`Stalled` 会持续 firing；SPEC 说 abandon 计入 backlog 但“未处置口径不含 abandon/按负债单列”；当前规则无法区分 active review 与负债 | **known limitation / 待人类接受**（范围：abandon 负债告警行为；owner ops/2026-12-31；若要求排除，需指标/规则另立 change，不夹带 metric 改动） |
| N4 | `spec.md:1171` 的 DEFERRED 行与 `docs/ops.md:827` 的“rule not delivered/until they land”对“规则段”已过期；部署/值班仍未交付，状态应保持 DEFERRED | **台账待办 / 文档同步**（owner lead/ops/2026-12-31；不改状态、不改 AC 正文） |
| N5 | `scripts/check-alerts.sh:2` 的注释仍写“after-sale backlog alerts”，`docs/ops.md:554`/Makefile 描述仍偏 after-sale；输出标签已在 12726c7 改为“backlog rules”；只是文案/标签 | **style/记账注记，不阻断**（无需单独 change；作者下次触碰该脚本/文档时顺手修正） |
| N7 | SLA 载体选择（warning 承担 5m、critical >5m 升级）是已批准 AC/ADR 内的 ops 解释；不要求新的准入批准 | **注记/部署确认**（owner ops/2026-12-31；ops 部署时确认，非 blocker；若人类希望正式接受该解释，可记 known limitation） |

## 7. 未覆盖与取舍

- **未覆盖**：真实 Alertmanager 路由/值班部署（本 change 明确非目标，`REVIEW-REQUIRED-ALERTS-01` deployment 半句仍 DEFERRED）；live Prometheus scrape/eval/firing 与告警投递；after-sale 与 review 告警联合分页；abandon 负债项的规则行为；慢 DB/Order tick 停摆时 gauge 的 1m 刷新迟到（pre-existing，不改）；全包/集成测试（本 change 无 Go 改动）。
- **取舍**：本 change 以 `promtool test rules` + 结构守卫替代 live Alertmanager；合成 series 能证明规则触发/annotation，但不能证明真实 gauge 的刷新延迟与 5m 边界（B2）；`for: 1m` 对 warning 是合理去抖，对 critical 是 5m 之后的升级去抖。若 AC 意图是“critical 也在 5 分钟内”，需重新设计/回 Spec；若 warning 承担 5m SLA，则 critical 的 >5m 延迟应被明确接受。
- **独立 oracle**：`git archive d70b520` + `./scripts/check-alerts.sh`（B1 的 base 事实）；`promtool` 临时边界探针（B2）；`internal/services/order/worker.go:66-77` + `cmd/order/main.go:34`（gauge 刷新频率）；`prometheus.yml:13-15`（生产 eval 15s）。不依赖作者自述。

## 8. 结论

**FAIL（R2 1/2；2 blocker）**。变更本身的规则文件、promtool 用例、结构守卫、`docs/ops.md` 指向在 HEAD `a8070e0` 可复跑通过，范围干净（无代码/迁移/AC 正文夹带），也没有“值班部署已完成/告警已上线”的过度声明；但：

1. **B1**：`checks.txt` 绑定 base `d70b520`，其“6 条规则 + SUCCESS”输出在 base 不可能复现（base 实跑 4 条），且缺 evidence 三节——证据失效/事实不符；
2. **B2**：`MallRefundReviewStalled` 的 `oldest>300 + for:1m` 最早约 6m（1m 探针 7m）才 firing，plan `:30` 的“5 分钟语义一致”不成立；warning 可能是真正的 5 分钟载体，但未被指定/接受，promtool 也没有覆盖 5m 边界。

`release_status: NOT RELEASE`。AC 无位移；AC-61/69/71 保持 `有引用`，AC-72 仍只后端段 `已验证`，`REVIEW-REQUIRED-ALERTS-01` 仍 DEFERRED；不整体升级 AC-72/61。B1/B2 关闭后按 R2 复审（同一 change 1/2 → 2/2；若人类按 review-task §5 把三节缺失判为退回，则本轮不计入轮次，以台账/人类裁决为准）。

> 本节为 R2 1/2 原始记录；B1/B2 的 2/2 关闭与最终裁决见 §9。

## 9. R2 2/2 修复验证（HEAD `738624a`；code/config `12726c7`）

### 9.1 范围

- `git diff --name-status a8070e0..12726c7`：`alerts_test.yml`（M）、`plan.md`（M）、`docs/ops.md`（M）、`scripts/check-alerts.sh`（M）；`alerts.yml` 规则本体未改（expr/for/severity 不变）。
- `git diff --name-status 12726c7..738624a`：`checks.txt`（M）、`evidence.md`（A）、`review.md`（A）——仅 evidence；`git diff 12726c7..738624a -- deploy scripts docs/ops.md internal migrations api frontend specs` 为空。
- `git diff --name-only d70b520..12726c7 -- internal migrations api frontend specs`：**空**；仍无代码/迁移/AC 正文夹带。

### 9.2 B1 关闭（证据绑定）

- `evidence/checks.txt:1` 现为 `HEAD: 12726c743108a47da4aea0eafdd499fbdbca12ee`；`:3` 命令 `./scripts/check-alerts.sh`；原始输出 `[alerts] OK (6 backlog rules)` + `SUCCESS` + `EXIT=0`。
- 审查者独立复现：`git archive 12726c7` 临时树运行同命令 → `[alerts] OK (6 backlog rules)` / `SUCCESS` / `EXIT=0`；`d70b520` 同命令 → `[alerts] OK (4 after-sale backlog rules)` / `SUCCESS` / `EXIT=0`（修复前 oracle 保持）。
- `evidence/evidence.md` 已有【测试范围】【未覆盖范围】【取舍】三节（§1–§3），并记录 B1/B2 更正、base 4 vs HEAD 6 对照。
- 绑定口径：`checks.txt` 绑 code/config HEAD `12726c7`；`738624a` 仅追加 evidence（`12726c7..738624a` 无配置/文档正文 delta），符合前例“code HEAD + evidence commit”的绑定方式；证据在 `12726c7` 可复现，故 B1 **关闭**。

### 9.3 B2 关闭（5 分钟语义/边界）

- `plan.md:16` 与 `docs/ops.md:936-941` 已明确：**5 分钟 SLA 载体 = `MallRefundReviewPending`**（backlog>0、`for:1m`，进入复核后约 1–2m firing，<5m）；`MallRefundReviewStalled`（oldest>300s、`for:1m`）是 **>5m 升级**，约 7m firing，不承担 300s SLA。
- promtool 用例改为 series `0x5 1x15` / `0x5 301x15`：`eval_time: 5m` 的 `MallRefundReviewPending` 为 `exp_alerts: []`，`eval_time: 7m` 两条规则分别断言 warning/critical + annotation；HEAD 实跑 `SUCCESS`。
- 审查者独立探针（`0x5 301x15`，5m/6m/7m）：`MallRefundReviewStalled` 在 **5m/6m 无 firing、7m firing**；`MallRefundReviewPending` 在 backlog 从 5m 起为 1 时 7m firing（距进入 2m，<5m）。与 plan/docs 的“1–2m 载体 / >5m 升级”一致。
- SLA 载体选择：`MallRefundReviewPending`（`backlog > 0`）符合 ADR 给出的规则内容（`backlog > 0` 或 `oldest > 0`，`for` 由 ops 定；PO 要求 5 分钟内），warning 在约 1–2m 可见，达到“5 分钟内告警”；critical 作为 >5m 升级不承担 300s SLA。该选择是已批准 AC/ADR 内的 ops 解释，**不要求新的准入批准**；作为注记（N7）让 ops 在部署时确认即可，不作为 blocker。
- 残余非阻断：作者 5m 断言只覆盖 `MallRefundReviewPending`，未对 `MallRefundReviewStalled` 加 5m/6m `exp_alerts: []` 对称断言；独立探针已证明行为，结构守卫也 pin 了 `for:1m`，故不阻断；见 N6。B2 **关闭**。

### 9.4 复跑结果

| # | 检查 | 结果 |
|---|---|---|
| 1 | HEAD `738624a`：`./scripts/check-alerts.sh` | **PASS**：`[alerts] OK (6 backlog rules)` / `SUCCESS` / `EXIT=0` |
| 2 | code HEAD `12726c7`（`git archive`）：同命令 | **PASS**：6 条 / `SUCCESS` / `EXIT=0` |
| 3 | base `d70b520`（`git archive`）：同命令 | **PASS，但为 4 条**：`[alerts] OK (4 after-sale backlog rules)` / `SUCCESS` / `EXIT=0` |
| 4 | 审查者临时 promtool 探针（`0x5 301x15`，5m/6m/7m） | **5m/6m 无 Stalled、7m firing**；`SUCCESS` |
| 5 | `git diff --name-only d70b520..12726c7 -- internal migrations api frontend specs` | **空** |

未跑：真实 Alertmanager/值班部署、live Prometheus scrape/firing、告警投递/去重、after-sale 与 review 告警联合分页、abandon 负债项区分、全包/集成测试（本 change 无 Go 改动）。

### 9.5 非阻断项（R2 2/2）

| # | 观察 | 去向（唯一） |
|---|---|---|
| N6 | 新增 5m 边界只对 `MallRefundReviewPending` 断言 `exp_alerts: []`；`MallRefundReviewStalled` 的 5m/6m no-fire 由审查者独立探针确认、结构守卫 pin `for:1m`，但测试本身未对称断言 | **hardening**（test；owner lead/2026-12-31）；建议补 5m/6m `Stalled` no-fire + backlog=0/oldest=299 负例 |
| N2 | after-sale `MallAfterSaleRefundBacklog`/`Stalled` 与 review 告警对普通售后 REVIEW 项重复覆盖/重复分页（非矛盾） | **hardening/backlog**（ops；owner ops/2026-12-31） |
| N3 | abandon 负债项仍计入 gauge，规则无法区分 active review 与负债；SPEC 只说按负债单列、不触发 7 天阻断 | **known limitation / 待人类接受**（owner ops/2026-12-31；若要求排除需另立指标/规则 change） |
| N4 | `spec.md:1171` / `docs/ops.md:827` 的“rule not delivered/until they land”对规则段已过期；部署/值班仍 DEFERRED | **台账待办 / 文档同步**（owner lead/ops/2026-12-31；不改状态、不改 AC 正文） |
| N5 | `scripts/check-alerts.sh:2` 注释仍写“after-sale backlog alerts”，`docs/ops.md:554`/Makefile 描述仍偏 after-sale；输出标签已在 12726c7 改为“backlog rules” | **style/记账注记，不阻断**（作者下次触碰时顺手修正） |

### 9.6 最终裁决

**SCOPED-PASS（R2 2/2；声明范围=告警规则段）**。B1、B2 关闭；规则文件/promtool/结构守卫/`docs/ops.md` 在 code HEAD `12726c7`（最终 HEAD `738624a` 仅 evidence）可复跑通过；无代码/迁移/AC 正文夹带；无“值班部署已完成/告警已上线”的过度声明。**不整体升级 AC-72/61**：AC-61/69/71 保持 `有引用`，AC-72 仅后端段 `已验证`，`REVIEW-REQUIRED-ALERTS-01` 仍 DEFERRED（部署/值班未交付）；`release_status: NOT RELEASE`。未覆盖：真实 Alertmanager/值班部署、live firing/投递、after-sale 重复分页、abandon 负债区分、慢 DB/tick 迟到、全包/集成测试。
