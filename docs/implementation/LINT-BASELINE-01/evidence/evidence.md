# evidence — LINT-BASELINE-01

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 / 风险层 | 实现变更 / R2 |
| 依据 | live AGENTS v4.4.0 §2.2；live 宪法 v5.0.0 附录 C5；人类 2026-11-30 书面工具变更决定（`docs/lead/GOV-AB-BALANCE-01/HUMAN-DECISION.md §4`）；C5-LINT-PLAN |
| base / code head | `01b2db13230620c6698dc9e7bf1c943412f8ff25` / `221ec806980519f018582a02a77a78f27dc77436`（C5 工具提交）；evidence/docs commit `85a4e9e` |
| 结论 | 待审 / 未验证（工具接入完成；代码审查未做） |

## 变更

| 文件 | 变更 |
|---|---|
| `.golangci.yml` | 新增 v2 配置；启用 errcheck/rowserrcheck/sqlclosecheck |
| `Makefile` | 新增 `lint`、`lint-new`；`verify` 不含 lint |
| `.github/workflows/go.yml` | 新增 Lint step；`BASE_SHA` PR/push fallback；paths 加 `.golangci.yml` |
| `.golangci-baseline.txt` | 首次全量基线（HEAD/版本/命令头）；配置已排除 third_party/vendor/api/gen |
| `.golangci-baseline-counts.txt` | 按 linter 的计数 |

## 命令与结果

| 命令 | 结果 | 日志/HEAD |
|---|---|---|
| `golangci-lint version` | v2.15.0 (go1.27.0) | `evidence/version.txt` |
| `golangci-lint run --config .golangci.yml ./...` | 56 issues（errcheck 50 / rowserrcheck 3 / sqlclosecheck 3）；排除路径命中 0 | `.golangci-baseline.txt`、`evidence/lint-baseline.txt` |
| `BASE_SHA=01b2db1 make lint-new` | 0 issues（C5 diff 无新命中） | `evidence/lint-new.txt` |
| `BASE_SHA= make lint-new` | exit 2（guard） | 本地复跑 |

## 测试范围

- 全仓 `./...` 的静态检查；固定版本 v2.15.0。
- 基线、按 linter 计数、新命中 gate、零 SHA guard。
- CI workflow 的语法/路径 diff 已核对；未在 GitHub Actions 实跑。

## 未覆盖范围

- 未在真实 GitHub Actions 运行（本地模拟命令）；CI runner 的 `go install` 网络/缓存未验证。
- 未处理既有 56 个命中；只记录基线，不声称全仓干净。
- 排除路径（third_party/vendor/api/gen）经配置验证，baseline 对其命中为 0；未来新文件仍按同一配置排除。
- 未跑全量 `go test`/`-race`；本 change 不改业务代码，CI 原有步骤仍会跑。

## 取舍

- `make verify` 不包含 lint，避免本地无工具时 verify 失败；CI 单独跑 `lint-new`。
- 只阻断新增命中，不冻结既有 56 个；先建立基线，再逐步收敛。
- 用预编译 v2.15.0 二进制做本地基线，CI 用 `go install` 固定同版本；两者版本一致。

## 已知限制（owner / expiry / 范围 / 影响 INV）

| 限制 | owner | expiry | 范围/影响 |
|---|---|---|---|
| 既有 56 命中未修 | lead | 2026-12-31 | 只记录，不阻断本 change；后续 hardening |
| 生成物/第三方排除规则 | lead | 2026-12-31 | 已配置 `linters.exclusions.paths` + `generated: lax`；baseline 对它们命中 0 |
| CI 未实跑 | lead | 2026-12-15 | 本地命令已验证；合并前由 CI 复跑 |
| 工作树/提交绑定 | lead | 2026-12-15 | 已提交 `221ec80`；本地 prebuilt go1.27.0 vs CI setup-go 1.27.1，linter 版本同为 v2.15.0 |

## 复审轮次

| 轮次 | 内容 | 结果 |
|---|---|---|
| plan round 1 | B-B1…B-B4 | FAIL；B-B1 无 Spec/工具决定 |
| plan round 2 | 人类批准工具变更 + plan 修正 | SCOPED-PASS；B-B2 两处实施前修正 |
| code round 1 | 本证据/工具接入 | FAIL（P2/P3/P1）；已补 exclusions/版本/提交绑定 |
| code round 2 | 本证据/工具接入 | SCOPED-PASS；P2/P3 关闭，P1 标签已改为“code head 221ec80 / evidence head 85a4e9e”；CI 未实跑 |
