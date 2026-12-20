---
id: SPEC-0027
title: 告警规则 Firing Coverage 完整化
status: approved
version: 1.0.0
updated_at: 2026-12-20
owner: lead
adr: []
change_id: ALERT-COVERAGE-01
approved_by: human
approved_at: 2026-12-20
---

# Feature Specification: 告警规则 Firing Coverage 完整化

> **权威分类（2026-12-20，ADR-0046）**：本文件是 change packet，不是 canonical；observability/alerts 尚无 canonical。Delta merge 仍 pending；owner lead / expiry 2026-12-31。

**Feature Branch**: `0027-alert-firing-coverage`  
**Created**: 2026-12-20  
**Status**: Approved 1.0.0
**Input**: [roadmap-status](../../docs/roadmap-status.md) 的推荐下一项 P3-8：在 CI 中补全 Prometheus 告警规则的 live firing coverage（promtool 已可通过）。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 每条告警规则都证明会真正触发 (Priority: P1)

作为值班/发布审查者，我希望监控规则库中的每一条告警规则都有可运行的 firing test，在规则条件成立并持续到 `for` 时长后确实触发，且标签与摘要符合当前告警合同；这样“规则存在”不等于“规则被验证”。

**Why this priority**：未覆盖的规则即使 YAML 语法正确，也可能因为表达式、阈值或 `for` 时长错误而在真实事故中不触发。当前 23 条规则中仍有 6 条只有解析校验，没有 firing test。

**Independent Test**：运行强制 promtool 的告警检查，所有 23 条规则均在本测试中被正向断言的 `exp_alerts` 覆盖；6 条当前缺失规则（Outbox backlog/stalled/deadlettered、AI error rate、AI budget exceeded、BFF 5xx）在 `for` 前不触发、达到时长后触发且标签/摘要正确。

**Acceptance Scenarios**：

1. **Given** 当前 `alerts.yml` 的全部 23 条规则，**When** 运行 `REQUIRE_PROMTOOL=1 make alerts-check`，**Then** 23/23 条规则都有至少一个非空 `exp_alerts` 的正向 firing test，promtool 退出 0。
2. **Given** 任一无 firing test 的规则被保留，**When** 运行告警检查，**Then** 检查失败并把缺失规则的名称列出来。
3. **Given** Outbox backlog、Outbox stalled、Outbox dead-lettered、AI error rate、AI budget exceeded、BFF 5xx 六条规则，**When** 测试序列在阈值以下运行、再维持到 `for` 之后，**Then** 前者不触发，达到时长后按预期 severity 与 summary 触发。

### User Story 2 - 结构登记和测试覆盖不会再漂移 (Priority: P2)

作为维护者，我希望告警检查同时对“关键规则期望”与“每条规则有 firing test”做结构约束，新增或改动告警规则却忘登记/补测试时 CI 直接失败；结构登记应覆盖全部 23 条，而不是只覆盖其中一部分。

**Why this priority**：当前的 promtool firing test 与结构 registry 分别只覆盖部分规则；只补测试而不加覆盖守卫，下一次新增规则仍可能悄无声息地漏测。

**Independent Test**：检查脚本报告 23 条规则均在结构 registry 中且 23 条都有正向 firing test；从临时副本中移除一个 alert 的测试或改动一个预期值时，脚本以非零退出并指出具体规则。

**Acceptance Scenarios**：

1. **Given** 当前全部 23 条 alert 规则，**When** 运行结构检查，**Then** 每条规则都有名称、表达式、`for` 时长和 severity 的明确登记，且没有登记不存在的规则。
2. **Given** 一个告警规则没有任何非空 firing assertion，**When** 运行检查，**Then** 失败信息包含该规则名。
3. **Given** 已有规则的一个预期表达式、时长或 severity 被故意改动，**When** 运行检查，**Then** 结构检查失败，避免语义漂移。

### User Story 3 - 运行手册准确说明覆盖与执行方式 (Priority: P3)

作为值班工程师，我希望 `docs/ops.md` 准确说明当前规则总数、firing coverage 与结构登记状态，并给出可复跑的命令；不再出现过期的“9 of 15”描述。

**Why this priority**：文档会直接影响对告警可靠性的判断；错误的覆盖数字会制造虚假的安全感。

**Independent Test**：阅读文档与执行命令后，可以确认 23/23 条规则有 firing test、23/23 条在结构 registry 中、本地/CI 使用同一 pinned Prometheus 镜像，且不依赖人工记忆。

**Acceptance Scenarios**：

1. **Given** 本次改动完成，**When** 阅读 `docs/ops.md` 的告警节，**Then** 写明 23 条规则、23/23 firing coverage、23/23 结构登记与缺失测试的失败行为。
2. **Given** 本地 Docker 可用，**When** 按文档运行 `REQUIRE_PROMTOOL=1 make alerts-check`，**Then** 与 CI 相同的测试通过；Docker 不可用时 `REQUIRE_PROMTOOL=1` 必须失败而非静默降级。

### Edge Cases

- 测试中 `exp_alerts: []` 的“未触发”断言不能计作覆盖；必须有至少一个非空 `exp_alerts` 的正向断言。
- 布尔/增减率表达式在 `for` 时长结束前不得触发；测试的 `eval_time` 要晚于对应 `for`。
- 已通过的 17 条规则不能被重复计数掩盖：覆盖检查按 union of alert names 计算 23 条而非按测试块数量。
- 测试中若出现已删除/不存在的 alertname，必须暴露为失败或明确警告，而不是让覆盖率数字虚高。
- 不改任何告警规则的表达式、阈值、`for`、severity 或 summary；本次只补验证和登记。
- CI 在没有 Docker/ promtool 时必须失败（`REQUIRE_PROMTOOL=1`），不能回退为只看结构。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**：当前告警规则集合中的 23 条规则，每条 MUST 有至少一个正向 firing test（`exp_alerts` 非空），被 CI 实际执行。
- **FR-002**：缺少 firing test 的 6 条规则 MUST 补齐正向测试：Outbox backlog、Outbox stalled、Outbox dead-lettered、AI error rate、AI budget exceeded、BFF 5xx。
- **FR-003**：告警检查 MUST 维护全部 23 条规则的结构登记（规则名 → 预期表达式、`for`、severity）；缺失/多余的登记或预期漂移 MUST 使检查失败。
- **FR-004**：告警检查 MUST 在任意现有或新增规则没有正向 firing test 时失败，并在输出中指出缺失规则名称；只含 `exp_alerts: []` 的用例不算覆盖。
- **FR-005**：告警检查 MUST 不改变当前 23 条规则的表达式、阈值、`for`、severity 或 summary，也不新增生产告警规则。
- **FR-006**：CI 的 Alerts workflow MUST 在告警相关路径变更时继续运行 `REQUIRE_PROMTOOL=1` 的检查，promtool 镜像固定为当前部署同一版本 `v2.54.1`。
- **FR-007**：`docs/ops.md` MUST 描述当前 23 条规则、23/23 firing coverage、23/23 结构登记、覆盖检查失败语义和本地/CI 复跑命令，并删除“9 of 15”及“其余 6 条只做 parse 校验”的过期描述。

### Key Entities

- **Alert rule**：`alerts.yml` 中的一条告警，含 alert 名称、表达式、`for`、labels（至少 severity）和 annotations（summary）。
- **Firing test**：`alerts_test.yml` 中针对一个 alertname 的用例；正向覆盖指至少一次 `exp_alerts` 非空且断言 labels/annotations。
- **Structural registry**：`check-alerts.sh` 中每条规则的预期名称、表达式、时长、severity；用于防止规则语义静默漂移。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**：23/23 条 alert 规则在 `alerts_test.yml` 至少有 1 条正向 firing assertion（当前 17/23 → 23/23）。
- **SC-002**：23/23 条 alert 规则在 `check-alerts.sh` 的结构 registry 中；0 条规则缺失登记或存在过期登记（当前 15/23 → 23/23）。
- **SC-003**：在临时副本中删除任一条规则的 firing test，检查以非零退出并明确指出该规则；在临时副本中改动任一已登记预期表达式/时长/severity，结构检查也以非零退出。
- **SC-004**：`REQUIRE_PROMTOOL=1 make alerts-check` 在本地（Docker 可用）和 CI 中通过；`promtool` 使用与部署一致的 `v2.54.1` 镜像；无 Docker 且 `REQUIRE_PROMTOOL=1` 时必须失败。
- **SC-005**：`docs/ops.md` 不再出现过期覆盖数字/清单，且读者可按文档复跑同一检查。
- **SC-006**：`alerts.yml` 的语义内容（规则名、表达式、`for`、labels、annotations）零变更；此次只增加测试、登记与准确文档。

## Assumptions

- 当前告警规则的“正确性”以其现有发布配置为准；本次不评审阈值是否业务最优，只证明现有规则会在条件满足时触发。
- 本地用 Docker 运行 `prom/prometheus:v2.54.1` 的 promtool；CI 继续由 `.github/workflows/alerts.yml` 提供 Docker 与 `REQUIRE_PROMTOOL=1`，不需要新增外部服务。
- 不覆盖告警通知路由、Alertmanager 投递、on-call 排班和 Prometheus 抓取配置；它们属于运行验证的其他面。
- 无 ADR：不改变跨服务协议、数据/schema/迁移、状态机、权限或不可逆技术选型；只是验证覆盖与结构登记补全。已有 `check-alerts.sh` 与该规则文件作为权威来源。

## 项目验收与契约约定

> 仅追加本仓必需内容；上游 User Scenarios、Requirements、Success Criteria、Assumptions 结构不变。澄清直接使用上游 `/speckit-clarify` 写入的 `## Clarifications`；不要另建第二张澄清表、摘要文件或二次确认门。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-ALERT-1 23/23 条 alert 规则在 `alerts_test.yml` 有至少一个正向 firing assertion | 已验证 | test | `deploy/compose/observability/alerts_test.yml`；`scripts/check-alerts.sh` | alert-coverage-reviewer-01 / 2026-12-20 |
| AC-ALERT-2 6 条当前缺失规则各自有正确的 `for` 时序、severity、summary 的 firing test | 已验证 | test | `deploy/compose/observability/alerts_test.yml` | alert-coverage-reviewer-01 / 2026-12-20 |
| AC-ALERT-3 结构 registry 覆盖 23/23 条规则，缺失/多余登记或预期漂移会失败 | 已验证 | test | `scripts/check-alerts.sh` | alert-coverage-reviewer-01 / 2026-12-20 |
| AC-ALERT-4 任一规则无正向 firing test 时，告警检查失败并列出规则名 | 已验证 | test | `scripts/check-alerts.sh` | alert-coverage-reviewer-01 / 2026-12-20 |
| AC-ALERT-5 告警规则语义（表达式、阈值、for、severity、summary）零变更 | 已验证 | contract | `deploy/compose/observability/alerts.yml`（diff empty） | alert-coverage-reviewer-01 / 2026-12-20 |
| AC-ALERT-6 `docs/ops.md` 覆盖数字/清单/运行命令已更新，不再写 9 of 15 或其余 6 条未测 | 已验证 | contract | `docs/ops.md` | alert-coverage-reviewer-01 / 2026-12-20 |
| AC-ALERT-7 `REQUIRE_PROMTOOL=1 make alerts-check` 本地/CI 通过，pinned v2.54.1 | 已验证 | test | `scripts/check-alerts.sh`；`.github/workflows/alerts.yml` | alert-coverage-reviewer-01 / 2026-12-20 |

## Release record

| 项 | 值 |
|---|---|
| release_id | `ALERT-COVERAGE-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | P3-8 告警 firing coverage：补 6 条缺失规则的 promtool firing tests，structure registry 23/23，coverage guard（缺正向测试/未知名称/结构漂移失败），更新 ops 文档；无运行时/告警语义变更 |
| AC | AC-ALERT-1..7 已验证（reviewer `alert-coverage-reviewer-01`，2026-12-20；check refs 见上表）；独立 code review PASS（R1 的 pending-window blocker 修复后复审通过） |
| known_limitation | 未真正触发 GitHub Actions（本地 Docker promtool v2.54.1 + workflow 静态核对）；不覆盖 Alertmanager 路由/投递、抓取配置和阈值业务最优性；human_spot_check=not_run |
| rollback | 回退 ALERT-COVERAGE-01 的 commits；`alerts.yml` 未改，无数据/迁移/运行时回滚；verifier 回到基线 17/23 firing、15/23 registry |
