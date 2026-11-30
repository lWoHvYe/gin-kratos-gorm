# C5-LINT-PLAN-AMENDMENT-01（post-review，实施前）

> 依据 `REVIEW-RESET.md` 的 B-B2 残留；不改变 LINT-BASELINE-01 的范围/风险层。B 仍为 SCOPED-PASS；本 amendment 只把两处实施口径写死。

## 1. 基线文件路径

- 基线文件必须提交到仓库根：`.golangci-baseline.txt`；计数文件 `.golangci-baseline-counts.txt`。
- 生成命令改为：
  ```bash
  set +e
  golangci-lint run --config .golangci.yml ./... > .golangci-baseline.txt 2>&1
  rc=$?
  set -e
  if [ "$rc" -gt 1 ]; then echo "golangci-lint tool failure: $rc"; cat .golangci-baseline.txt; exit "$rc"; fi
  grep -oE '\([a-z0-9]+\)$' .golangci-baseline.txt | tr -d '()' | sort | uniq -c > .golangci-baseline-counts.txt
  ```
- 证据 §5 的路径相应改为仓库根文件，不再只写 `/tmp`。

## 2. CI base 零 SHA guard

- `BASE_SHA` 取 PR base 或 push before；为空或全零均失败：
  ```bash
  case "${BASE_SHA:-}" in
    ""|0000000000000000000000000000000000000000) echo "base sha required"; exit 2 ;;
  esac
  ```
- 不用 `HEAD^` 猜测。

## 3. 权威措辞

- `C5-LINT-PLAN.md:14` 的“AGENTS 2.2 的书面工具变更决定”改为：人类书面工具变更决定（AGENTS 2.2 本身没有工具路由；本决定是例外记录，依据 `HUMAN-DECISION.md §4`）。

## 4. 新命中 gate 的 target

- 新增 `make lint-new`：读 `BASE_SHA`，空/全零失败，执行 `golangci-lint run --new-from-rev="$(BASE_SHA)" --config .golangci.yml ./...`。
- CI 的 Lint step 调 `make lint-new`，不调 `make lint`（后者是全量基线，会因既有 56 命中失败）。
- `make lint` 保留为全量基线/本地诊断；不加入 `verify`。

## 5. 状态

- B-B2 的 `.golangci-baseline.txt` 路径/零 SHA 两处关闭；B 仍按 `REVIEW-RESET.md` 的 SCOPED-PASS 记录，不重开 R2 轮次。
- 实施时按本 amendment；若 lint 配置语法与 v2.15.0 不符，只改 `.golangci.yml`/命令并记录，不改范围。
