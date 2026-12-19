# review — LINT-BASELINE-01（R2，代码阶段）

| 项 | 值 |
|---|---|
| change_id | LINT-BASELINE-01 |
| 级别 | 实现变更 |
| 阶段 | 代码 |
| 风险层 | R2 |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| head | WORKTREE（`.golangci.yml`、`.golangci-baseline*.txt`、`.github/workflows/go.yml`、`Makefile` 未提交） |
| 审查者 | `reviewer-gov-balance-01`（独立；未参与写作） |
| 裁决 | **FAIL（2 blocker：P2 evidence 事实不符、P3 权威/版本事实不符；P1 为 §5 退回条件）** |
| 轮次 | 1/2（R2 代码 round 1） |
| 未覆盖 | 已提交 HEAD 上的复跑；真实 GitHub Actions 运行；`go test`/`-race`（本 change 不改业务代码）；本 sandbox 内 golangci-lint 独立复跑（GOROOT/cache 失败）；生成物/第三方排除后的新命中行为 |
| release_status | NOT RELEASE |
| AC 位移 | **无（无 Spec/AC；本 change 无 AC 变更）** |

## review_scope

- 代码/工具：`.golangci.yml`、`Makefile:157-167`（`lint`/`lint-new`/`verify`）、`.github/workflows/go.yml:66-73`（Lint step）。
- 证据：`docs/implementation/LINT-BASELINE-01/evidence/{evidence.md,version.txt,lint-baseline.txt,lint-baseline-counts.txt,lint-new.txt,diff.txt}`；根目录 `.golangci-baseline.txt`、`.golangci-baseline-counts.txt`。
- 计划：`docs/lead/GOV-AB-BALANCE-01/C5-LINT-PLAN.md`、`C5-LINT-PLAN-AMENDMENT-01.md`、`HUMAN-DECISION.md §4`。
- 未审：业务代码/测试（本 change 无业务代码 delta）；CI 实跑；已提交 HEAD 的最终绑定；`go test`/`-race`；登录 GitHub Actions 的环境。
- 不给补丁；不改 live/代码。

## 1. 本地事实与可核部分

- `golangci-lint version`（预编译二进制 `.tmp/bin/golangci-lint`）：**v2.15.0**，built with **go1.27.0**，commit `25c5369a`，日期 2026-10-16；与 `evidence/version.txt` 一致。
- 全量基线：`.golangci-baseline.txt` 与 `evidence/lint-baseline.txt` 内容相同（`cmp` 0）；`56 issues`，`errcheck 50 / rowserrcheck 3 / sqlclosecheck 3`；`evidence/lint-baseline-counts.txt` 与根 `.golangci-baseline-counts.txt` 相同。
- 新命中：`evidence/lint-new.txt` 为 `BASE_SHA=f91d666... make lint-new` → `0 issues`。
- 零 SHA guard：`PATH=... make lint-new BASE_SHA=` 和 `BASE_SHA=0000...` 均 exit 2（`BASE_SHA required`）；`Makefile:162-164` 的 case 覆盖空/全零。
- `make lint` 是全量基线（会因既有 56 失败）；CI 用 `make lint-new`（`.github/workflows/go.yml:73`）；`verify:166` 不含 `lint`；CI Step 无 `continue-on-error`；`Makefile`/CI 无 `|| true` 吞失败。
- 业务代码无 delta：`git diff --name-only` 仅 `.github/workflows/go.yml`、`Makefile`、live 治理文本；`.golangci.yml`/baseline 为 untracked；没有 Go 业务代码改动。
- 既有 56 未修：证据披露；CI 只跑 `lint-new`，不会因 56 阻塞；符合计划“只阻断新增”。

## 2. 问题（文件:行号）

### P1（§5 退回条件）证据绑定的是 base，不是已提交 HEAD/worktree
- `docs/implementation/LINT-BASELINE-01/evidence/version.txt:1`、`lint-baseline.txt:1`、`lint-new.txt:1` 均写 `HEAD: f91d666...`；但 `.golangci.yml`、`.golangci-baseline*.txt` 是 **untracked**（`git status`），基准 56/新命中 0 是在 worktree 上用未提交的 `.golangci.yml` 跑出来的，不可能在 `f91d666` 这个提交上复现。`evidence.md:8` 的 `head` 行也写“WORKTREE（工具文件未提交；提交后重绑 HEAD）”，与三个日志的 `HEAD:` 行不一致。
- 影响：R2 代码阶段要求“命令/结果绑定 HEAD”；当前只能算“base + worktree 本地日志”，不能算“已提交 HEAD 的证据”，也不能标“已验证”。提交后必须重跑/重绑，CI 再复跑。
- 这是 §5 的“证据未绑定当前 HEAD”退回条件，不是工具逻辑缺陷；但日志的 `HEAD:` 标签是事实错误，需在提交前修正。当前不能据此判 PASS。

### P2（blocker，§8 证据内容与事实不符）`.golangci.yml` 少了计划中的生成物/第三方排除；证据对 baseline 内容的表述与事实不符
- 计划 `docs/lead/GOV-AB-BALANCE-01/C5-LINT-PLAN.md:44-50` 要求 `issues.exclude-dirs`（`third_party`、`vendor`、`api/gen`）和 `exclude-files`（`.*_gen\.go$`）；实际 `.golangci.yml:1-8` 只有 `linters`，没有 `issues` 段。
- `evidence.md:40` / `:54` 说“当前 baseline 包含这些命中”；但 `.golangci-baseline.txt` 对 `third_party|api/gen|vendor|_gen.go` 的实际命中为 **0**（grep 0）。实际问题是**配置没有排除这些路径**（未来新命中 gate 会扫描它们），不是“当前 baseline 含命中”。证据需改成“未排除路径；当前 baseline 无这些路径命中；后续新命中可能受影响”，而不是声称 baseline 含命中。
- 影响：`make lint-new` 的扫描范围比计划宽；若生成物/第三方未来产生命中，会被当新增阻断。这个偏差有 owner/expiry（`evidence.md:54`：lead / 2026-12-31），但证据事实错误需修正；当前不改变“56/new 0”的数字。

### P3（blocker，§8 证据内容与事实不符）权威/版本引用过期；amendment §3 未落到 plan
- `evidence.md:7` 与 `C5-LINT-PLAN.md:8` 写“live AGENTS v4.2.0 §2.2；live 宪法 v4.1.0 附录 C5”；但当前 live 已是 **AGENTS v4.4.0 / 宪法 v5.0.0**（`git status` 显示 live 已更新，文件头也是 v4.4.0/v5.0.0）。这不构成 draft A 依赖（human decision 是 authority），但证据/计划引用的是旧 live 版本。
- `C5-LINT-PLAN.md:14` 仍写“本批准是 AGENTS 2.2 的书面工具变更决定”；`C5-LINT-PLAN-AMENDMENT-01.md` §3 明确要求改为“人类书面工具变更决定（AGENTS 2.2 本身没有工具路由；本决定是例外记录，依据 HUMAN-DECISION §4）”，但 plan 未同步。
- 影响：B-B1 的准入由 `HUMAN-DECISION §4.2` 满足，不是 draft A；但 plan/evidence 的版本与措辞不准确，需在提交前同步。

### P4（版本口径说明）固定的是 linter v2.15.0；构建来源/Go 工具链不一致
- 本地预编译二进制是 **v2.15.0 built with go1.27.0**（`version.txt`）；CI 用 `go install ...@v2.15.0`，而 workflow 的 `setup-go` 是 **go1.27.1**（`.github/workflows/go.yml:47` 附近）。linter 版本一致（v2.15.0），但本地是预编译、CI 是源码 `go install`，Go 工具链 1.27.0 vs 1.27.1；严格说“CI/本地一致”是版本级一致，不是构建级一致。
- 影响：baseline 56 / new 0 在 CI 上不保证逐位复跑；这不是“固定版本”冲突（linter 版本固定），但证据 `evidence.md:47` 的“两者版本一致”只对 linter 版本成立，建议写明“构建来源/Go 工具链不同”。

### P5（未覆盖）本地独立复跑失败；CI 未实跑
- 本 sandbox 内独立复跑 `golangci-lint run --new-from-rev=...` 失败：`failed to initialize build cache` / `package unsafe is not in std (...)`（GOROOT/cache 环境）；`BASE_SHA` 零/空 guard 已独立验证为 exit 2。
- `evidence.md:38` 明确“未在真实 GitHub Actions 运行”；`evidence.md:55` 的“CI 未实跑”是诚实的。baseline 56 / new 0 是作者日志，不是本审查者独立 oracle；R2 可复跑项未完全满足。
- 影响：SCOPED-PASS；合并前必须由 CI/已提交 HEAD 复跑。

### P6（证据完整性，注记）`diff.txt` 不含 untracked 工具文件
- `evidence/diff.txt` 只显示 `.github/workflows/go.yml` 与 `Makefile` 的 tracked diff；`.golangci.yml`、`.golangci-baseline*.txt` 为 untracked，未出现在 diff。`evidence.md:15-19` 的“变更”表列了它们，根目录也有文件；审查者可读到，但 `diff.txt` 作为 diff 证据不完整。提交时应把 4 个工具文件纳入 diff/commit。

## 3. 正面结论（支持工具接入本地可核的部分）

- 人类工具决定：`HUMAN-DECISION.md §4.2` 明确批准“按 C5-LINT-PLAN”的工具变更；`C5-LINT-PLAN.md:14` 已不依赖 draft A（虽然版本引用旧，见 P3）。
- B-B2 两处：`.golangci-baseline.txt` 已在仓库根生成（untracked，未提交）；`Makefile:162-164` 的零/空 SHA guard 已实现并实测 exit 2。
- 口径：`make lint-new` 用 `--new-from-rev`（`Makefile:164`）；CI 调 `make lint-new`（`.github/workflows/go.yml:73`）；`make verify` 不含 lint（`Makefile:166`）；无 `continue-on-error`；无 `|| true`。
- 证据数字：baseline 56（50/3/3）、new 0、既有 56 未修、CI 未实跑——这些与证据文件一致；`evidence.md:9` 的“待审/未验证”没有冒充“已验证”。
- 无业务代码行为改动；没有越界改业务代码；live 治理文本的改动属于 A 的落地，不是 LINT 的代码 delta（本审查不把它们当 LINT 变更）。

## 4. 结论

**FAIL**：工具/配置/CI 接入的本地形态可核，零 SHA guard、`lint-new` 接线、`verify` 不含 lint、无吞失败、无业务代码改动均成立；但 P2/P3 是 §8 的“证据内容与事实不符”blocker，P1 是 §5 的“证据未绑定当前 HEAD”退回条件。修复后需在已提交 HEAD/CI 复跑，进入代码 round 2。未覆盖/需在提交前修正：
1. 证据绑定改为已提交 HEAD（当前日志 `HEAD: f91d666` 与 worktree/untracked 工具文件不一致）；
2. `.golangci.yml` 是否补计划中的 `issues.exclude-dirs/exclude-files`，并修正 `evidence.md:40/:54` 的“baseline 含这些命中”（实际 0）；
3. 同步 `evidence.md:7` / `C5-LINT-PLAN.md:8` 的 live 版本到 v4.4.0/v5.0.0，并把 `C5-LINT-PLAN-AMENDMENT-01.md` §3 落到 `C5-LINT-PLAN.md:14`；
4. CI 实跑/已提交 HEAD 复跑后再转 PASS；本地预编译与 CI `go install` 的构建来源差异需在证据中写明。

`release_status: NOT RELEASE`；AC 位移：无。
