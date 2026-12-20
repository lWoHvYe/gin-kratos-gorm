# Implementation Plan: 告警规则 Firing Coverage 完整化

**Branch**: `0027-alert-firing-coverage` | **Date**: 2026-12-20 | **Spec**: [spec.md](./spec.md)

## Summary

补齐剩余 6 条 Prometheus 告警规则的 promtool firing test，并把 `scripts/check-alerts.sh` 的结构 registry 扩展到全部 23 条规则；同时在检查脚本中加入正向 firing coverage 守卫 — 任何规则没有非空 `exp_alerts` 断言，或登记与规则集漂移时，`make alerts-check` 必须非零退出。同步修正 `docs/ops.md` 的过期覆盖数字/清单。**本次不修改任何告警规则语义，不改应用运行时代码。**

## Technical Context

**Language/Version**: Bash + 现有 embedded Ruby（`scripts/check-alerts.sh` 当前用 Ruby YAML 做结构检查）；PromQL/YAML 测试；不新增语言或依赖

**Primary Dependencies**: 现有 `scripts/check-alerts.sh`、`deploy/compose/observability/alerts.yml`、`deploy/compose/observability/alerts_test.yml`、Docker 中的 `prom/prometheus:v2.54.1` promtool

**Storage**: N/A（无数据存储变化）

**Testing**: `REQUIRE_PROMTOOL=1 make alerts-check`（结构检查 + promtool firing tests）；临时副本负例验证缺失 firing test / registry 漂移会失败

**Target Platform**: Ubuntu CI（`.github/workflows/alerts.yml`）与本地 macOS/Linux Docker；CI 固定 Prometheus `v2.54.1`

**Project Type**: 仓库级验证工具/可观测性测试配置（非运行时服务）

**Performance Goals**: 不改变服务运行时性能；现有 Alerts workflow 的检查时间级不增加（仍运行同一 promtool 镜像一次）

**Constraints**: 不改 `alerts.yml` 任一规则的表达式/阈值/`for`/labels/annotations；无新增外部服务/网络；覆盖率只按有非空 `exp_alerts` 的正向断言计；CI 在 `REQUIRE_PROMTOOL=1` 下缺 promtool 必须失败

**Scale/Scope**: 23 条告警规则、补齐 6 条缺失 firing tests、1 个检查脚本、1 份 ops 文档；不改 Go 代码、迁移、proto

## Constitution Check

*GATE: PASS（宪法 v8.0.0；不涉及高风险领域、不违反领域不变量）*

- **Spec**：本变更的 outcome、AC、边界、假设在 [spec.md](./spec.md) 定义；行为只涉及测试/检查工具，不改运行服务契约。
- **ADR**：无 ADR（不改跨服务协议、schema/迁移、状态机、并发、权限或不可逆技术选型）；以现有 `alerts.yml`/`alerts_test.yml`/`check-alerts.sh` 为权威。理由已写 spec Assumptions。
- **测试**：本 change 本身是 verifier 补全；红先行体现在先加 coverage guard 并记录 6 个缺失触发，再补 firing tests 转绿。最终 `REQUIRE_PROMTOOL=1 make alerts-check` 与负例路径均必须可复跑。
- **范围与提交**：只改 `scripts/check-alerts.sh`、`deploy/compose/observability/alerts_test.yml`、`docs/ops.md` 及相关 Spec 记录；不提交 `.tmp` evidence，不做无关清理。
- **工程不变量**：不触碰 C1–C5 运行时路径；不引入新依赖/技术栈。

## Project Structure

### Documentation (this feature)

```text
specs/0027-alert-firing-coverage/
├── spec.md
├── plan.md
├── research.md       # Phase 0: baseline + design decisions
├── quickstart.md     # Phase 1: reproducible validation
├── checklists/
│   ├── requirements.md
│   └── alert-coverage.md (后续 /speckit-checklist)
├── tasks.md          # 后续 /speckit-tasks
└── checklists/       # requirements-quality checklist（非 AC 证据）
```

无 `data-model.md` 和 `contracts/`：本变更不引入数据实体或外部接口；输入/输出的语义已由 spec 与现有告警测试 YAML 定义。

### Source Code (repository root)

```text
scripts/check-alerts.sh                         # 扩展 23 条 structure registry + coverage guard
deploy/compose/observability/alerts_test.yml    # 补 6 条 firing tests
docs/ops.md                                     # 更新当前覆盖数字/清单/运行方式
docs/open-work.md（如纳入 release 后标记排除 P3-8） # 可选的小文档收尾
```

**Structure Decision**：复用现有 shell+Ruby 检查入口和 Alerts workflow；不新建测试 runner、不修改 `.github/workflows/alerts.yml`（它已经对观察性文件路径触发并设置 `REQUIRE_PROMTOOL=1`/镜像 `v2.54.1`）。promtool 测试全部在既有 `alerts_test.yml` 中追加，保持单入口。

## Complexity Tracking

无 Constitution violation；无复杂度例外。无需新建 DB/服务/框架或修改规则语义。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：无 ADR；不改业务状态/存储/跨服务协议。MUST NOT 修改 `alerts.yml` 的规则语义；只读验证现有规则。
- **状态所有权 / 异常恢复**：无新增状态或写入路径；检查失败时 fail-closed（尤其 `REQUIRE_PROMTOOL=1` 缺 Docker/promtool）。
- **测试**：新增 6 条 firing tests；增加“缺失正向 firing test”的 coverage guard，并用临时副本验证触发失败；不降低既有测试强度。
- **范围**：仅上述两个实现文件及 ops 文档；不做别项清理/重构。`checklist` 是 reviewer-owned 需求质量清单，不是 AC 或实现完成状态。
- **环境**：promtool 使用与 CI 相同的 `prom/prometheus:v2.54.1` 镜像；证据/审查产物放 `.tmp/review/ALERT-COVERAGE-01/`，不提交。
