# Research: 告警规则 Firing Coverage 完整化

## Baseline (2026-12-20, base `0b5175f`)

- `deploy/compose/observability/alerts.yml` 共 **23** 条规则。
- `alerts_test.yml` 有 **17** 条规则的正向 firing 断言；缺 6 条：
  - `MallOutboxBacklog`
  - `MallOutboxStalled`
  - `MallOutboxDeadLettered`
  - `MallAIErrorRate`
  - `MallAIBudgetExceeded`
  - `MallBFF5xx`
- `scripts/check-alerts.sh` 的 Ruby 结构 registry 有 **15** 条；缺 8 条（上面 6 条 + `MallRefundReviewDisposition7d`、`MallRefundReviewUnclaimed24h`）。
- 当前命令基线：`REQUIRE_PROMTOOL=1 make alerts-check` 通过，输出 `[alerts] OK (15 backlog rules)` + `promtool: SUCCESS`。
- `.github/workflows/alerts.yml` 已对 observability/alerts 相关路径触发，并设置 `REQUIRE_PROMTOOL=1` 与 `PROMTOOL_IMAGE=prom/prometheus:v2.54.1`；无需改 CI 基础接线。

## Decisions

1. **补测试位置**：在现有 `alerts_test.yml` 追加/扩展 promtool 测试块，不新建 runner。每个既有缺失规则至少有一个 `eval_time` 晚于其 `for` 时长、`exp_alerts` 非空且断言 labels/summary 的正向用例；在阈值以下不触发。
2. **覆盖计数**：仅 `exp_alerts` 非空的测试算“firing coverage”；空 `exp_alerts` 仅算负例。用 alertname 集合（union）计算 23 条，不按测试块数重复计数。
3. **结构 registry**：在 `check-alerts.sh` 显式登记全部 23 条的 `name → [expr, for, severity]`，并继续拒绝缺失/未知规则及任何期望值漂移。
4. **覆盖守卫**：同一 Ruby 块读取 `alerts_test.yml`，若任意规则没有正向 firing test，或测试含未知 alertname，则 fail-closed 并输出规则名。保持现有检查的输出/退出语义（`set -eu`，Ruby abort 非零；CI gate 不降级）。
5. **不修改规则语义**：不修改 `alerts.yml` 任何表达式/阈值/`for`/labels/annotations，也不新增规则。现有告警行为是权威。
6. **文档**：更新 `docs/ops.md` 的 9/15 过时描述，写清 23/23 coverage、结构 registry 23/23、覆盖守卫和 `REQUIRE_PROMTOOL=1` 命令。

## Alternatives considered

- 用单独的 Python 测试解析告警规则/测试：否决；与现有 shell+Ruby 检查重复且引入新依赖。继续复用 Ruby YAML 与 promtool。
- 只补 6 条测试、不加 coverage guard：否决；下一次新增规则仍可静默漏测，等于保留 P3-8 的根因。
- 改告警阈值/表达式“顺便统一”：否决；超出 outcome，且会改变真实告警语义。
- 修改 Alerts workflow 新加 job：否决；现有 workflow 已满足触发/镜像/`REQUIRE_PROMTOOL=1`，无需新入口。

## Risks / limitations

- 规则语义正确性不等于值班投递可用；本变更不覆盖 Alertmanager 路由/on-call。
- promtool 依赖 Docker；无 Docker 的本地环境以 `REQUIRE_PROMTOOL=1` 应失败而非静默通过。
- 仅证明已有 23 条规则在构造序列下按当前阈值触发；不新增业务规则的阈值评审。
