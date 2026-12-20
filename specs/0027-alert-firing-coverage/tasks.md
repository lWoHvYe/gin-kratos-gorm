# Tasks: 告警规则 Firing Coverage 完整化

**Input**: Design documents from `/specs/0027-alert-firing-coverage/`（spec.md、plan.md、research.md、quickstart.md）  
**Prerequisites**: plan.md（必需）、spec.md（user stories）；无 data-model/contracts  
**Tests**: 本 change 的目标就是补验证覆盖，所以测试不是 optional；先让 coverage guard 报缺，再补 firing tests 转绿。  
**Organization**: 按 User Story 组织，叶任务均带准确路径。

## Phase 1: Setup

**Goal**: 固定实现前 baseline，不改文件内容。  
**Independent Test**: `.tmp/review/ALERT-COVERAGE-01/BASELINE.md` 记录 23 条规则、17 条正向 firing、15 条 registry，以及 `REQUIRE_PROMTOOL=1 make alerts-check` 的 PASS。

- [x] T001 记录 2026-12-20 基线：在 `deploy/compose/observability/alerts.yml` 数 23 条规则，`alerts_test.yml` 数 17 条有非空 `exp_alerts` 的 alertname，`scripts/check-alerts.sh` registry 数 15；运行 `REQUIRE_PROMTOOL=1 make alerts-check`（期望 PASS）并把命令、exit、head 与计数写入 `.tmp/review/ALERT-COVERAGE-01/BASELINE.md`（不提交；ADR: 无；FR: FR-001/FR-003；SC: SC-001/SC-002；AC: 无；depends: 无；exit: baseline 文件包含计数与命令结果）。

## Phase 2: Foundational

**Goal**: 先把结构/覆盖守卫做出来，使缺失覆盖成为可见的红色基线。  
**Independent Test**: T003 后同一 `make alerts-check` 在未补 6 条测试时失败并列出缺失规则。

- [x] T002 在 `scripts/check-alerts.sh` 的 Ruby registry 中补齐 8 条缺失登记（`MallOutboxBacklog`、`MallOutboxStalled`、`MallOutboxDeadLettered`、`MallAIErrorRate`、`MallAIBudgetExceeded`、`MallBFF5xx`、`MallRefundReviewDisposition7d`、`MallRefundReviewUnclaimed24h`），保持 23 条规则各自的 expr/for/severity 精确值；运行 `REQUIRE_PROMTOOL=1 make alerts-check` 并确认仍 PASS（ADR: 无；FR: FR-003；SC: SC-002；AC: AC-ALERT-3；depends: T001；exit: registry 23 条，当前检查通过）。
- [x] T003 在 `scripts/check-alerts.sh` 的 Ruby YAML 检查中加入 firing coverage guard：只把 `exp_alerts` 非空的 alertname 计入正向覆盖，要求 `alerts.yml` 的每条规则都在 `alerts_test.yml` 有正向前向断言；对未知 alertname 或缺失规则 fail-closed 并打印名称。在补 T004/T005 之前运行 `REQUIRE_PROMTOOL=1 make alerts-check`，确认它因 6 条缺失规则而失败；把命令、exit、精确缺失名单、head 写入 `.tmp/review/ALERT-COVERAGE-01/RED-SEAM.md`（不提交；ADR: 无；FR: FR-003/FR-004；SC: SC-002/SC-003；AC: AC-ALERT-1/4；depends: T002；exit: guard 先红且失败原因确为 6 条缺失，而非 promtool 不可用）。

## Phase 3: User Story 1 - 每条告警规则都证明会真正触发 (P1)

**Goal**: 补齐 6 条缺失的正向 firing tests；所有 23 条规则在 promtool 下通过。
**Independent Test**: `REQUIRE_PROMTOOL=1 make alerts-check` 成功，promtool 覆盖全部 23 条；6 条新规则在 `for` 前不触发、在 `for` 后按预期 severity/summary 触发。

- [x] T004 [US1] 在 `deploy/compose/observability/alerts_test.yml` 为 3 条 Outbox 规则增加 firing tests：`MallOutboxBacklog`（`mall_outbox_pending_events > 1000`，10m，warning）、`MallOutboxStalled`（`mall_outbox_oldest_pending_seconds > 300`，5m，critical）、`MallOutboxDeadLettered`（`increase(mall_outbox_dead_lettered_total[10m]) > 0`，1m，warning）；每例包含 `for` 前 `exp_alerts: []`、`for` 后非空断言 labels/annotations 的用例，并设置合理 input_series（ADR: 无；FR: FR-001/FR-002；SC: SC-001；AC: AC-ALERT-1/2；depends: T003；exit: 3 条新测试被 promtool 执行）。
- [x] T005 [US1] 在 `deploy/compose/observability/alerts_test.yml` 为 3 条 AI/BFF 规则增加 firing tests：`MallAIErrorRate`（`sum(rate(mall_ai_requests_total{result="error"}[5m])) > 0.05`，10m，warning）、`MallAIBudgetExceeded`（`increase(mall_ai_budget_exceeded_total[10m]) > 0`，1m，info）、`MallBFF5xx`（`sum(rate(mall_http_requests_total{status=~"5.."}[5m])) > 0.5`，10m，critical）；每例包含 `for` 前不触发与 `for` 后非空 labels/summary；`input_series` 需让 rate 值确实过阈值且保持足够时间（ADR: 无；FR: FR-001/FR-002；SC: SC-001；AC: AC-ALERT-1/2；depends: T003；exit: 3 条新测试被 promtool 执行）。
- [x] T006 [US1] 运行 `REQUIRE_PROMTOOL=1 make alerts-check`，确认 coverage guard 与 promtool 均 PASS；记录实际输出、exit、head 到 `.tmp/review/ALERT-COVERAGE-01/RED-SEAM.md`（追加 green 结果；ADR: 无；FR: FR-001/FR-006；SC: SC-001/SC-004；AC: AC-ALERT-1/2/7；depends: T004,T005；exit: all 23 firing tests PASS，无缺失）。

## Phase 4: User Story 2 - 结构登记和覆盖不再漂移 (P2)

**Goal**: 手动验证 guard 和 registry 在异常输入下确实失败；结构 registry 23/23。
**Independent Test**: 临时副本中删除一条正向 firing test 或改动预期 expr/for/severity，脚本非零并指出对应规则。

- [x] T007 [US2] 用临时目录副本（不改真实仓库规则）运行两类负例：从 `alerts_test.yml` 去掉一条规则的正向 `exp_alerts`（或其全部非空断言）→ `check-alerts.sh` 非零并指出该 alertname；加入未知 alertname → 覆盖检查非零并指出未知名称；改坏 registry 中一条规则的 expr 或 for 或 severity → 结构检查非零并指出规则。命令、exit、输出写入 `.tmp/review/ALERT-COVERAGE-01/NEGATIVE.md`（不提交；ADR: 无；FR: FR-003/FR-004；SC: SC-003；AC: AC-ALERT-3/4；depends: T002,T003,T006；exit: 三个负例（缺正向用例、未知 alertname、registry 漂移）都按预期失败且有明确规则名）。

## Phase 5: User Story 3 - 运行手册准确说明覆盖与执行方式 (P3)

**Goal**: 清理文档过时口径并说明新守卫。  
**Independent Test**: `docs/ops.md` 描述 23/23 coverage、23/23 结构登记、coverage guard、`REQUIRE_PROMTOOL=1` 命令；不再出现 9 of 15 等过期描述。

- [x] T008 [US3] 更新 `docs/ops.md` 的告警节：写 23 条规则，firing coverage 23/23、结构 registry 23/23，说明缺 firing test 时 fail-closed、`REQUIRE_PROMTOOL=1 make alerts-check` 与 `prom/prometheus:v2.54.1`；删除 “9 of the 15 rules / 其余 6 条未测” 的旧段落（ADR: 无；FR: FR-007；SC: SC-005；AC: AC-ALERT-6；depends: T006；exit: 文档计数与实际一致，无过期文案）。

## Phase 6: Polish

**Goal**: 边界/最终验证与交接。  
**Independent Test**: 最终命令全绿；`alerts.yml` 零语义变更；证据和 review 输入齐全。

- [x] T009 最终验证与边界检查：运行 `REQUIRE_PROMTOOL=1 make alerts-check`、`python3 scripts/governance_check.py`、`git diff --check`，清除 Docker 的 PATH 后运行 `REQUIRE_PROMTOOL=1 make alerts-check` 应非零（不得静默降级），确认 `git diff -- deploy/compose/observability/alerts.yml` 为空、改动仅限 spec 目录/`scripts/check-alerts.sh`/`alerts_test.yml`/`docs/ops.md`；把实际命令/exit/head 与未覆盖写 `.tmp/review/ALERT-COVERAGE-01/A-VERIFY.md`（不提交；ADR: 无；FR: FR-005/FR-006；SC: SC-004/SC-006；AC: AC-ALERT-5/7；depends: T006,T007,T008；exit: 所有命令 exit 0、无 Docker 负例非零，边界检查通过；同时核对 Alerts workflow 仍设 REQUIRE_PROMTOOL=1 且镜像 v2.54.1）。
- [ ] T010 在实现后运行 `speckit-analyze` 与 `speckit-converge`；把文档/测试/任务缺口回补到源文件（若 converge 追加任务，完成后重跑）；向独立代码审查者提交输入包并等待其写 `.tmp/review/ALERT-COVERAGE-01/CODE-REVIEW.md`；作者不写 PASS/AC/Release（ADR: 无；FR: FR-001..FR-007；SC: SC-001..SC-006；AC: 全部；depends: T009；exit: converge 结果与独立审查完成，无未关闭 blocker）。

## Dependencies & Execution Order

### Phase Dependencies

- T001 → T002 → T003（先让 coverage guard 红）→ T004/T005 → T006 → T007/T008 → T009 → T010。
- T004 与 T005 改同一 `alerts_test.yml`，不能并行；T007 只读真实文件、写 `.tmp` 证据、可在 T006 后与 T008 并行。

### User Story Dependencies

- **US1 (P1)**：依赖 T002/T003 的 guard 与 registry；由 T004/T005 补 firing tests。
- **US2 (P2)**：T002 的 registry 与 T003 guard 是全量覆盖基础；T007 用负例验证。
- **US3 (P3)**：T008 文档准确化；不做运行时/告警规则语义改动。

### Within Each User Story

- T003 必须先红（6 条缺失），再补 T004/T005 转绿；不许事后伪造红。
- 任一测试在旧规则语义上失败，先回 spec/plan 说明，不修改 `alerts.yml` 去迁就测试。
- T007 只在临时副本中破坏输入；真实 `.yml` 不改。

## Parallel Example

```bash
# T006 之后可并行（不同文件、无共享写）
Task: "T007 临时副本负例验证 guard/registry failure"
Task: "T008 更新 docs/ops.md 告警覆盖口径"
```

## Implementation Strategy

- 先 baseline（T001），再补 registry 与 guard，先记录 coverage 失败（T003）；再补 Outbox 3 + AI/BFF 3 的 firing tests 转绿。
- MVP 为 US1：23/23 firing tests 通过。US2 用负例证明不会再次静默漏测；US3 更新手册。
- 结束条件：T009 全绿 + T010 analyze/converge/独立审查完成；AC 状态与 Release 只由审查者/人类写。

## Notes

- 所有路径相对仓库根；不改 `alerts.yml`；不改 Go 代码/迁移/proto；不提交 `.tmp` 证据。
- 详细基线、决策与命令见 `research.md` 和 `quickstart.md`。
- Task 格式：`- [ ] Tnnn [P?] [USx?] description with file path`；本文件无 `[P]`，因为 US1 两任务共享文件。

## Post-review convergence

- [x] T011 [US1] 修复 `alert-coverage-reviewer-01` 的 B1：为 `MallOutboxDeadLettered` 与 `MallAIBudgetExceeded` 各补 `eval_time: 6m`、`exp_alerts: []` 的 pending 窗口负例（原 `for: 1m` 时序下通过，`for: 0m` 临时副本突变下必须失败）；更新 `.tmp/review/ALERT-COVERAGE-01/REVIEW-FIX.md` 记录两例突变证据。不得改告警规则语义（ADR: 无；FR: FR-001/FR-002；SC: SC-001/SC-003；AC: AC-ALERT-2；depends: T004,T005；exit: 两例 `for:0m` 突变均失败，原规则测试通过）。
