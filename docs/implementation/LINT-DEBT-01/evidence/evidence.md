# LINT-DEBT-01 evidence

| 项 | 值 |
|---|---|
| change_id | `LINT-DEBT-01` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R2** / 代码 |
| base | `ae5e330` |
| code HEAD | `d6b9264`（测试日志在提交前的同一代码树上采集；提交仅加 baseline/docs） |
| 依据 | 人类 2026-11-30“都修复掉而非浅 clone”；CI run `46442008447`（`ae5e330`）Lint 失败 |
| 裁决 | pending（独立 R2） |

## 1. 关键事实

- CI `Lint (new issues)` 失败根因：`actions/checkout@v4` 深度 1，`--new-from-rev=BASE_SHA` 无法解析 base，把基线命中全部当新增（本地 depth-1 复现 56，`--unshallow` 后 0）。
- `.golangci-baseline.txt` 的 56 是 **linter 默认上限截断值**（`max-issues-per-linter: 50`、`max-same-issues: 3`）；关闭上限后真实 **152**（errcheck 123 / rowserrcheck 15 / sqlclosecheck 14）。
- 本 change 清掉全部 152，并把 `.golangci.yml` 的上限设为 0，避免未来基线再被截断；不改 checkout 深度（不采用浅 clone workaround）。

## 2. 测试范围（【测试范围】）

| 命令 | 结果 | 日志 |
|---|---|---|
| `make lint`（全量） | **0 issues** | `static.txt` |
| `go vet ./...` | PASS | `static.txt` |
| `go build ./...` | PASS | `static.txt` |
| depth-1 克隆 + `make lint-new BASE_SHA=ae5e330`（模拟 CI，base 不在克隆中） | **0 issues，EXIT 0** | `shallow.txt` |
| `go test -p 1`：platform 全部 + order + aftersales + inventory + payment + catalog + identity + fulfillment + pricing + cmd | 除 `TestAC12RefundCappedByCapturedRemaining` 外 **PASS**；order 335.252s | `/tmp/lint-debt-serial.txt`（会话日志；关键行见下） |

串行结果摘要：

```text
ok  internal/platform/...（全部）
ok  internal/services/order            335.252s
FAIL internal/services/aftersales      TestAC12RefundCappedByCapturedRemaining
ok  internal/services/inventory        17.962s
ok  internal/services/payment          17.605s
ok  internal/services/catalog          0.552s
ok  internal/services/identity         0.199s
ok  internal/services/fulfillment      17.093s
ok  internal/services/pricing          0.198s
ok  cmd/...（全部）
```

AC12 是 **base 既有失败**（已在 `faf827b` 工作树复现），另立 `AC12-CAP-01` 修复。

## 3. 未覆盖范围

- Redis 依赖测试（`ai` HITL/RAG、`seckill` Lua）本地未跑：本地 Redis 有 `requirepass`，测试客户端不带密码；CI 的 Redis 无密码，该步骤由 CI 覆盖。
- 未跑全量 `go test ./...` 并行：本地共享 schema 会 DROP/CREATE 冲突；已用 `-p 1` 串行替代。
- 未跑完整 `make test-integration`（同上 Redis 限制）；受影响包的串行测试已覆盖。
- AC12（另 change）。

## 4. 取舍

- Close 错误仍显式忽略（与修复前一致）；不引入日志噪声。
- 单次查询的 rows 改为 defer 关闭（函数返回即关）；循环内查询改为闭包/helper，确保查询结束即关闭。
- `rows.Err` 在查询函数返回错误；worker 记录告警并跳过本轮（不改变重试/租约语义）。
- 不采用 `fetch-depth: 0`：清债后浅克隆下 `lint-new` 也只能看到 0，门禁语义不变且更稳。

## 5. 独立 oracle

- `golangci-lint run` 退出码与 issue 数（0）。
- depth-1 克隆中 `make lint-new` 的 0/EXIT 0（不依赖 base 解析）。
- `go vet` 退出码；`go build`。
- 串行包测试的 PASS/FAIL 列表（测试自行读 DB 行，不依赖实现自述）。
