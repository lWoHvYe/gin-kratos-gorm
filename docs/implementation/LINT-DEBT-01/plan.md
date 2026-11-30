# LINT-DEBT-01 plan（R2；清 lint/vet 静态债）

| 项 | 值 |
|---|---|
| change_id | `LINT-DEBT-01` |
| 级别 / 风险层 | 实现变更 / **R2**（静态检查与错误处理；不改业务/AC/迁移） |
| base | `ae5e330` |
| 目标 | `make lint`（全量）与 `go vet ./...` 归零，使 CI 的 `make lint-new` 在不改 checkout 深度的前提下可靠通过 |
| 依据 | 人类 2026-11-30：“都修复掉而非浅 clone”；`LINT-BASELINE-01` SCOPED-PASS 的 56 条基线；CI run `46442008447`（`ae5e330`）在 `Lint (new issues)` 失败 |

## 背景（关键事实）

- CI 失败根因：`actions/checkout@v4` 浅克隆导致 `make lint-new BASE_SHA=...` 无法解析 base，把基线命中全部当新增；本地 depth-1 复现 56/实际命中，`--unshallow` 后 0。
- `.golangci-baseline.txt` 只有 56 条是**被 linter 默认上限截断**的结果（`max-issues-per-linter: 50`、`max-same-issues: 3`）；关闭上限后真实命中 **152** 条（errcheck 123 / rowserrcheck 15 / sqlclosecheck 14）。
- 本 change 选择“清债”而不是 `fetch-depth: 0`：全量归零后，浅克隆下的 `lint-new` 也只会看到 0。

## 变更模型（静态检查，无业务状态）

| 类别 | 处理 | 后置条件 |
|---|---|---|
| `defer x.Close()` 未检查 | 包成 `defer func(){ _ = x.Close() }()`（或按类型保留原样，Close 无返回值） | 关闭错误显式忽略，行为不变 |
| `rows.Close()` 未检查 | 单次查询改为 `defer` + 移除手动 close；循环内查询用闭包/helper 保证查询结束即关闭；`rows.Err()` 必须检查 | 结果集及时关闭；迭代错误不再静默 |
| `rows.Err` 未检查 | 循环后检查；worker 记录告警并跳过本轮，查询函数返回错误 | 迭代错误可观测/可返回 |
| `sqlclosecheck` | 同 `defer` 规则 | 0 命中 |
| vet lock copy | `ac44_test.go` 用新构造的 proto 代替 `replay := *cb` | `go vet ./...` 0 |

## 非目标

- 不改 `.github/workflows/go.yml` 的 checkout 深度（不采用浅克隆 workaround）。
- 不改 lint 门禁语义（仍是 new-from-rev）；不改 AC/业务/迁移。
- 不修 `TestAC12RefundCappedByCapturedRemaining`（另立 `AC12-CAP-01`，R3）。

## AC → 检查

| 检查 | 期望 |
|---|---|
| `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0` | 0 issues |
| `make lint`（默认上限） | 0 issues |
| depth-1 克隆 + `make lint-new BASE_SHA=ae5e330`（模拟 CI） | 0 issues（清债后不依赖 base 可解析） |
| `go vet ./...` | 0 |
| `go build ./...` / 受影响包测试 | PASS（AC12 例外，另 change） |

## 停止条件

- 任一改动改变业务结果（退款/库存/价格/状态）→ 回退该处，改为显式忽略或最小化。
- `go vet`/build 失败 → 修到 0。
- 发现 `rows.Err` 检查会改变现有 worker 语义 → 只记录告警，不返回。

## 已知限制（owner/expiry）

- `Close` 错误仍显式忽略（与修复前一致）。owner `lead`；2026-12-31。
- 已完成查询的 rows 在少数函数里延迟到 return 才关闭（defer），对短查询无影响。owner `lead`；2026-12-31。
- 152 条是关闭 linter 上限后的真实数；`LINT-BASELINE-01` 的“56”为截断值，已在 evidence 记录。
