# Quickstart: 验证告警规则 Firing Coverage

## Prerequisites

- Repository root；Docker 可用（运行 `prom/prometheus:v2.54.1` 的 promtool，无需本地安装 promtool）。
- 本地 macOS/Linux 或 CI Ubuntu；不改 Go 环境。

## 1. 基础覆盖与结构检查

```bash
REQUIRE_PROMTOOL=1 make alerts-check
```

Expected（实现完成后）：

- 先输出结构/覆盖信息（23 条规则、23 条 registry、23 条正向 firing covered）；
- `promtool test rules alerts_test.yml` 输出 `SUCCESS`；
- exit code `0`。

## 2. 红测试基线（实现前）

当前 `0b5175f` 上，补齐 coverage guard 后应为非零：报告缺 firing test 的 6 个规则名。修复后同样命令转为 exit 0；记录在 `.tmp/review/ALERT-COVERAGE-01/RED-SEAM.md`（不提交）。

## 3. 负例：结构/覆盖漂移必须失败

在临时副本中删除 `alerts_test.yml` 任一处正向 `exp_alerts` 断言的 alertname（或新增一条无测试的 alertname），运行 `scripts/check-alerts.sh`：

- 期望：exit 非零；stderr/stdout 明确列出缺失规则名。
  再在临时副本中改变某条已登记规则的表达式、`for` 或 severity，运行同一脚本：
- 期望：结构检查非零并指出该规则。

不要直接改临时副本以外的真实规则；真实 `alerts.yml` 必须保持语义零变更。

## 4. 变更边界自检

```bash
git diff --name-only 0b5175f..HEAD
git diff -- deploy/compose/observability/alerts.yml
```

Expected：`alerts.yml` 无差异；实现路径仅 `scripts/check-alerts.sh`、`deploy/compose/observability/alerts_test.yml`、`docs/ops.md` 及本 Spec 文件。

## 5. 通过后的记录

- AC 状态和真实 check refs 由独立代码审查者写入 `spec.md`；
- `REQUIRE_PROMTOOL=1 make alerts-check` 的最终输出/exit/head 记录到 `.tmp/review/ALERT-COVERAGE-01/A-VERIFY.md`；
- Release record 写入 Spec 与 ADR（如无 ADR，则写 Spec 的 release record 并说明无 ADR 理由）。
