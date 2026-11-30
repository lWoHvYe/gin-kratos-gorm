# review-round2 — LINT-BASELINE-01（R2，代码 round 2）

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 | 实现变更 |
| 阶段 | 代码 |
| 风险层 | R2 |
| base | `01b2db13230620c6698dc9e7bf1c943412f8ff25`（pre-C5） |
| head | `85a4e9e`（工具提交 `221ec80`；`85a4e9e` 为 evidence rebind/docs） |
| 审查者 | `reviewer-gov-balance-01`（独立；未参与写作） |
| 裁决 | **SCOPED-PASS（P2/P3 关闭；P1 代码提交 221ec80，但 head 字段/声明为 85a4e9e 与证据 221ec80 不一致；CI/本地独立复跑未完成）** |
| 轮次 | 2/2（R2 代码 round 2） |
| 未覆盖 | 真实 GitHub Actions 运行；本 sandbox 的 linter 独立复跑（GOROOT/cache 失败）；`go test`/`-race`（无业务代码 delta）；精确 head `85a4e9e` 的独立复跑（证据绑定 221ec80） |
| release_status | NOT RELEASE |
| AC 位移 | **无（无 Spec/AC；本 change 无 AC）** |

## review_scope

- 代码/工具：`.golangci.yml`、`Makefile:159-167`、`.github/workflows/go.yml:66-73`；`git diff 01b2db1..221ec80`、`git show 85a4e9e`。
- 证据：`docs/implementation/LINT-BASELINE-01/evidence/*`、根 `.golangci-baseline.txt`、`.golangci-baseline-counts.txt`。
- 计划：`C5-LINT-PLAN.md`、`C5-LINT-PLAN-AMENDMENT-01.md`、`HUMAN-DECISION.md §4`。
- 未审：业务代码/测试（无 delta）；CI 实跑；精确 85a4e9e 的 lint 复跑；登录 GitHub Actions 环境。
- 只读；不改 live/代码。

## 1. 修复核对

### P2（阻塞项）— 关闭
- `.golangci.yml:1-14` 现为 v2 `linters.exclusions`：`generated: lax` + `paths: third_party/vendor/api/gen`；`golangci-lint config verify --config .golangci.yml` **exit 0**（本审查者实测）。
- `C5-LINT-PLAN.md:44-50` 同步为 v2 `linters.exclusions`；`evidence.md:40/:54` 改为“排除路径配置、baseline 对它们命中 0”，不再说“baseline 包含这些命中”。
- 根 `.golangci-baseline.txt` 对 `third_party|api/gen|vendor|_gen.go` 命中 **0**；与 `evidence.md` 表述一致。

### P3（阻塞项）— 关闭
- `evidence.md:7`、`C5-LINT-PLAN.md:8` 已改为 **live AGENTS v4.4.0 / 宪法 v5.0.0**；与当前 live 文件头一致。
- `C5-LINT-PLAN.md:14` 已改为“**人类书面工具变更决定**（AGENTS 2.2 本身没有工具路由；本决定是例外记录，依据 `HUMAN-DECISION.md §4`）”，与 `C5-LINT-PLAN-AMENDMENT-01.md §3` 一致。

### P1（部分/标签问题）
- 工具文件已提交 **`221ec80`**；证据文件在 `85a4e9e`（docs rebind）。`evidence.md:8` 的 base/head 为 `01b2db1 / 221ec80`。
- 但 `version.txt:1`、`lint-baseline.txt:1`、`lint-baseline-counts.txt:1`、`lint-new.txt:1` 的 HEAD 均为 **`221ec80`**，不是 **`85a4e9e`**；`git show --stat 85a4e9e` 只改 docs/evidence/baseline/plan，不改代码。也就是说：**代码绑定到 221ec80 是有效的**（85a4e9e 是 docs-only），但提交说明“baseline 头 HEAD=85a4e9e”与证据文件不符；`head` 字段 `85a4e9e` 也不在证据的 `HEAD:` 行。
- 影响：如果按“代码提交 221ec80”读，P1 的原始问题（证据只绑 base、未提交）已关闭；如果按任务书 `head=85a4e9e` 要求精确绑定，则证据尚未写到 85a4e9e，需重绑/改标签。当前不把它当第二个 blocker，但作为 SCOPED-PASS 的未覆盖/事实说明。

### P4（版本口径）— 关闭（说明性）
- linter 版本 **v2.15.0 一致**；本地 prebuilt built with **go1.27.0**，CI `setup-go:1.27.1`。`evidence.md:56` 已写明“linter 版本同 v2.15.0；本地 prebuilt go1.27.0 vs CI setup-go 1.27.1，Go builder 可能不同”。baseline 56/new 0 不保证 CI 逐位复跑；不是 linter 版本冲突。

### P5（未覆盖）— 仍存在
- 本审查者独立跑 lint 仍受 sandbox GOROOT/cache 限制（`package unsafe is not in std` / build cache 失败），未能独立复现 baseline 56/new 0；`config verify` 已独立 exit 0。
- `evidence.md:38` 明确 CI 未实跑；`evidence.md:55` 已知限制。合并前需在 85a4e9e/CI 实跑；当前只能 SCOPED-PASS。

### P6（证据完整性）— 关闭
- `evidence/diff.txt` 现含 `.golangci.yml` 新增、`Makefile`、`.github/workflows/go.yml`；与 `git diff 01b2db1..221ec80` 的 tracked diff 一致；工具文件已入提交 `221ec80`。

## 2. 其他核对

- baseline 56（`errcheck 50 / rowserrcheck 3 / sqlclosecheck 3`）：`evidence/lint-baseline.txt` 尾 `56 issues`，`lint-baseline-counts.txt` 与根 `.golangci-baseline-counts.txt` 均 50/3/3；根 baseline 与 evidence baseline `cmp` 0；counts `cmp` 0。
- new 0：`evidence/lint-new.txt` 为 `BASE_SHA=01b2db1 make lint-new`，`--new-from-rev=01b2db1`，`0 issues.`；C5 diff（`01b2db1..221ec80`）无 Go 业务代码。
- `make lint-new`（`Makefile:162-164`）用 `--new-from-rev`；空/全零 `BASE_SHA` 均 exit 2（本审查者实测）。
- CI `.github/workflows/go.yml:66-73` 调 `make lint-new`，非全量 `lint`；`Makefile:166` 的 `verify` 不含 lint；无 `continue-on-error`；无 `|| true`。
- 无业务代码 delta：`git diff 01b2db1..221ec80` 只有 `.github/workflows/go.yml`、`.golangci*`、`Makefile`、evidence；无 Go 业务代码。
- 一个注记：`221ec80` 工具提交中包含 `evidence/review.md`（round 1 审查报告）；它是证据/审查记录，不是业务代码，不影响代码审查结论；但工具提交与审查报告混在同一 commit，提交粒度可记录。

## 3. 问题（文件:行号）

1. **P1 标签/声明事实错误（非代码 blocker）**：`version.txt:1`、`lint-baseline.txt:1`、`lint-baseline-counts.txt:1`、`lint-new.txt:1` 均为 `HEAD: 221ec80`；任务书/提交说明“baseline 头 HEAD=85a4e9e”不成立；`evidence.md:8` 也是 221ec80。代码在 221ec80，85a4e9e 是 docs-only；若要求精确绑 85a4e9e，需重绑并改 `HEAD:` 行；否则应把说明改为“code head 221ec80；review/docs head 85a4e9e”。
2. **P5 未覆盖**：CI 未实跑；本 sandbox linter 独立复跑失败（GOROOT/cache）；baseline 56/new 0 为作者预编译二进制日志，不是本审查者独立 oracle。合并前必须 CI/85a4e9e 复跑。
3. **P4 说明**：linter v2.15.0 一致；本地 prebuilt go1.27.0 vs CI go1.27.1，Go builder 可能不同；`evidence.md:47`“两者版本一致”只对 linter 版本成立，`:56` 已补充。
4. **注记**：`221ec80` 提交含 `evidence/review.md`（round 1 报告）；不影响代码；提交粒度建议记录。

## 4. 结论

**SCOPED-PASS**：P2/P3 关闭；baseline 56（50/3/3）/new 0/计数与根证据一致；`lint-new`/零 SHA guard/CI lint-new/`verify` 不含 lint/无吞失败/无业务代码 delta 均成立。P1 的代码提交 221ec80 有效，但 `HEAD:` 行与任务书/说明的 85a4e9e 不一致（85a4e9e 为 docs-only），需重绑或更正说明；CI 未实跑、本 sandbox 无法独立复跑 linter，故只能 SCOPED-PASS。

`release_status: NOT RELEASE`；AC 位移：无。
