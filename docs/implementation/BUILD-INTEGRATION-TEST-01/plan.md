# BUILD-INTEGRATION-TEST-01 plan（R2；接线 `internal/integration`）

| 项 | 值 |
|---|---|
| change_id | `BUILD-INTEGRATION-TEST-01` |
| 级别 | 实现变更（构建/Makefile；无生产代码） |
| 风险层 | **R2**（Plan → Implement；G2+G3；不启用 PO/Architect） |
| base | `2cd5ea5` |
| 依据 | `PAY-AC58-CHAIN-01` 审查非阻断项（`make test-integration` 未接线）；`internal/integration/ac58_chain_test.go`；`scripts/test-dsn.sh`；Makefile `test-integration:227` |

## 目标

把 `internal/integration` 接入 `make test-integration`，复用既有 `scripts/test-dsn.sh` 约定（基 DSN 必须含 `/mall_integration_test`），使 AC-58 跨服务测试可被常规集成测试命令发现。

## 非目标

- 不改 CI/流水线；不改其他包的测试目标；不引入新的 DSN 变量。
- 不改 `internal/integration` 测试本体（已在 `PAY-AC58-CHAIN-01` 审查）。

## AC→检查

| 检查 | 期望 |
|---|---|
| 目标发现 | `grep -n 'internal/integration' Makefile` 命中 `test-integration` 步骤 |
| 可执行 | 用基 DSN 跑该步骤 → 1/1 PASS |
| 缺 DSN | 未设 `TEST_MYSQL_DSN` 时目标按既有前置检查退出 1（不静默跳过整个目标） |
| 无回归 | `make help` 仍列出 `test-integration`；其他步骤未改 |

## baseline_impact

- 仅 `Makefile` 一行步骤 + docs；无生产代码/迁移/Spec/ADR。

## stop_conditions

- `scripts/test-dsn.sh` 约定无法复用 → 停，记录；不改脚本语义。
- 新步骤导致 `make test-integration` 失败而其他步骤正常 → 停，回退该行。

## 允许/禁止路径

- 允许：`Makefile`、`docs/**`。
- 禁止：生产代码、`migrations/**`、`scripts/test-dsn.sh` 语义、Spec/ADR。

## 已知限制（owner/expiry）

- 只在 `test-integration` 增加一步；本地/CI 仍需自备 MySQL 与基 DSN。owner `lead`；expiry 2026-12-31。
