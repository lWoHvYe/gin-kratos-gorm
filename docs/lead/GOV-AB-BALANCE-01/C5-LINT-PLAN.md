# LINT-BASELINE-01 — 机器检查接入计划（草案）

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 / 风险层 | 实现变更 / R2 |
| 阶段 | plan（本文件只写计划；不改代码） |
| 依据 | live AGENTS v4.4.0 §2.2；live 宪法 v5.0.0 附录 C5；人类 2026-11-30 书面工具变更决定（`HUMAN-DECISION.md §4`） |
| 状态 | 人类已批准为工具变更；可启动实现；Live 代码/CI 未动 |

## 0. 准入

- 人类 2026-11-30 在会话中批准整体方向；round 2 后追加选择“现在批准为工具变更（按 C5-LINT-PLAN）”，见 `HUMAN-DECISION.md §4`。
- 本批准是**人类书面工具变更决定**（AGENTS 2.2 本身没有工具路由；本决定是例外记录，依据 `HUMAN-DECISION.md §4`），**不依赖未批准的 draft A**；批准范围：工具、启用 linter、CI 门禁、回滚方向。
- 不改业务行为/AC/契约；只新增静态检查与 CI 门禁。

## 1. 目标与非目标

**目标**：把 `rows.Err`、`sql.Rows.Close`、未检查 error 这类“可机械化、会复发”的缺陷前移到 CI；指标是这类问题在注记/blocker 中归零。

**非目标**：
- 不引入运行时依赖、不改业务行为。
- 不追求全仓零命中；只阻断**新增**命中。
- 不把 lint 失败当 Spec/AC 证据。
- 不把 C5 混进治理包。

## 2. 工具与配置

- 固定版本：`golangci-lint v2.15.0`（2026-10-16 发布）。
- 安装（CI/本地一致）：
  ```bash
  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
  ```
- 配置：仓库根 `.golangci.yml`（v2 格式）。

```yaml
version: "2"
linters:
  default: none
  enable:
    - errcheck
    - rowserrcheck
    - sqlclosecheck
  exclusions:
    generated: lax
    paths:
      - third_party
      - vendor
      - api/gen
```

- 生成物/第三方不纳入；`errcheck` 在测试/生成代码的误报只允许加精确排除，不允许关闭 linter 或 `continue-on-error`。

## 3. 接入点

- `Makefile` 新增：
  ```make
  lint:
  	golangci-lint run --config .golangci.yml ./...
  lint-new:
  	@case "$(BASE_SHA)" in ""|0000000000000000000000000000000000000000) echo "BASE_SHA required"; exit 2;; esac
  	golangci-lint run --new-from-rev="$(BASE_SHA)" --config .golangci.yml ./...
  ```
- **决定**：`make verify` **不包含** lint（避免本地无工具时 verify 失败）；CI 单独跑 `make lint`，失败即失败。
- `.github/workflows/go.yml` 新增 lint step：
  1. 安装 v2.15.0；
  2. `make lint-new`；
  3. 只用 `make lint-new` 的退出码，不加 `continue-on-error`。
- 本地开发：`make lint` 可选；CI 是门禁。

## 4. 基线与新命中口径

- 基线文件：`.golangci-baseline.txt`，**必须提交**，绑定 HEAD 与版本。
- 全量基线命令：
  ```bash
  set +e
  golangci-lint run --config .golangci.yml ./... > .golangci-baseline.txt 2>&1
  rc=$?
  set -e
  if [ "$rc" -gt 1 ]; then echo "golangci-lint tool failure: $rc"; cat .golangci-baseline.txt; exit "$rc"; fi
  # rc 0 = clean, 1 = issues; 计数按 linter 标签，不按日志总行数
  grep -oE '\([a-z0-9]+\)$' .golangci-baseline.txt | tr -d '()' | sort | uniq -c > .golangci-baseline-counts.txt
  cat .golangci-baseline-counts.txt
  ```
- 新命中命令：
  ```bash
  BASE="${BASE_SHA:-$(git merge-base HEAD origin/main 2>/dev/null || true)}"
  case "$BASE" in ""|0000000000000000000000000000000000000000) echo "base sha required"; exit 2;; esac
  golangci-lint run --new-from-rev="$BASE" --config .golangci.yml ./...
  ```
- CI 中 `BASE_SHA` 取 `${{ github.event.pull_request.base.sha }}`，push 取 `${{ github.event.before }}`；为空即失败，不用 `HEAD^` 猜。
- 只有“新命中”阻断；既有命中记录在 baseline，不改既有代码。基线文件/日志绑定 HEAD；HEAD 变化重跑。

## 5. 证据

- 命令、版本 `golangci-lint version`、HEAD、`.golangci-baseline.txt`、`.golangci-baseline-counts.txt`。
- `make lint-new` 本地 PASS（新命中 0）；`make lint` 只记录基线（既有 56，不是 PASS）；CI lint step PASS。
- 至少一个“修复前会失败”的样例（例如 `rows.Next` 后缺 `rows.Err`）被 lint 捕获；不伪造。
- 不声称“全仓零问题”；只声称“新增命中为 0”。

## 6. 风险与回滚

- 风险：`errcheck` 误报多、CI 变慢、版本不兼容。
- 缓解：固定 v2.15.0；CI 缓存；精确排除；先记录 `errcheck` 命中，再按文件加排除，不关闭 linter。
- 回滚：移除 `make lint` 调用与 CI step；保留 `.golangci.yml` 但不阻断；不改业务代码。
- 若 lint 导致既有 CI 大面积失败且无法在 change 内收敛，停止本 change，回滚接入。

## 7. 已决定项

| # | 项 | 决定 |
|---|---|---|
| 1 | 工具版本 | `golangci-lint v2.15.0` |
| 2 | 配置语法 | v2 格式（`version: "2"`） |
| 3 | `make verify` 是否含 lint | **不含**；CI 单独跑 `make lint` |
| 4 | CI base | PR 用 `github.event.pull_request.base.sha`；push 用 `github.event.before`；为空失败 |
| 5 | `errcheck` 初始命中 | 先记录 baseline；精确排除生成物/测试误报，不关闭 linter |
| 6 | 回滚 | 移除 lint target/CI step；不改业务代码 |

> 首轮 `errcheck` 命中数是**实施时要记录的数据**，不是未决决策；不影响“怎么跑/怎么阻断”的可执行性。
