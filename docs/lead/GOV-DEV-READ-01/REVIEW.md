# REVIEW — GOV-DEV-READ-01（development.md 读取层级 PATCH，R0）

| 项 | 值 |
|---|---|
| change_id | GOV-DEV-READ-01 |
| 级别 | 治理变更（读取层级 PATCH） |
| 阶段 | Spec |
| 风险层 | R0 |
| base | `b519ec3` |
| head | WORKTREE（`AGENTS.md`、`.specify/memory/review-task.md`、`docs/guides/mode-prompts.md`、`docs/guides/modes.md` 未提交） |
| 审查者 | `reviewer-gov-balance-01`（独立；未参与写作） |
| 裁决 | **PASS（0 blocker）** |
| 轮次 | 1/1（R0） |
| 未覆盖 | 未执行命令/测试（本 change 无代码/行为）；未审历史包/旧 evidence（非当前规范）；未审 mode/gate 是否存在；未改 live |
| release_status | NOT RELEASE |
| AC 位移 | **无（治理变更；无 AC）** |

## 1. 独立事实与 diff 范围

- `git diff b519ec3 -- AGENTS.md .specify/memory/review-task.md docs/guides/mode-prompts.md docs/guides/modes.md` 仅 4 文件、10 插入/9 删除：AGENTS `:1/:3/:8`；review-task `:1/:3/:25`；mode-prompts `:3/:12/:149`；modes `:3`。`git diff --check` clean。
- 语义范围：全部是**读取指针/版本号/公共前缀**；没有改审查强度、R0–R3 分层、轮次/上限、角色、批准点、状态语义、AC/INV、代码/配置。没有新增状态文件/批准点。
- 行数：AGENTS **125**、review-task **101**、宪法 **99**，均未变；符合预算（125/105/100）。
- 当前规范/指南的版本引用：`AGENTS.md:1/:3` v4.4.1、review-task `:1/:3` v1.6.1、`mode-prompts.md:3/:149` v4.4.1/v1.6.1、`modes.md:3` v4.4.1/v1.6.1；对 `AGENTS.md`、`.specify/memory`、`docs/guides`、`docs/checklists` 的 grep 未发现当前规范/指南残留 `v4.4.0`/`v1.6.0`（历史 `docs/archive`、旧 evidence、旧 lead 包未计入）。
- `docs/guides/README.md:20` 已有“任何阶段运行命令或写证据前读 development.md §1；不限于代码阶段”，与本次指令方向一致；本次不需要改它。

## 2. 与 `docs/development.md` §1 的一致性

- `docs/development.md:1-16` 明确“not only a code-stage document; read §1 before any command that uses Go caches/proxies or writes evidence”。
- §1 实际包含：`GOCACHE`/`GOTMPDIR`/`GOMODCACHE`/`GOPATH`/`GOLANGCI_LINT_CACHE`/`GOSUMDB`/`GOFLAGS`/`GOPROXY`（`:23-42`）、工具安装 `GOPROXY=https://goproxy.cn,direct`（`:49-61`）、缓存清理（`:63-79`）、lint/`GOLANGCI_LINT_CACHE`（`:81-85`）。
- 新指针 `AGENTS.md:8`、`review-task.md:25`、`mode-prompts.md:12` 均写“Go 代理/cache/工具”，与 §1 内容一致；`AGENTS.md:8`/`review-task.md:25` 保留“代码阶段另读全文”，覆盖 §2/§3 的构建/集成命令、`SKIP≠PASS`、`-race` 等，不把 §1 误扩成全文。

## 3. R0 问题核对

- **逻辑/事实**：版本号、行数、指针对象均正确；`docs/development.md` 保留原内容，`AGENTS`/`review-task` 的指针没有改变审查规则。
- **冲突**：`AGENTS`/`review-task`/`mode-prompts` 公共前缀/`guides/README:20` 均指向“任何阶段命令/证据前 §1”；没有与现行宪法/AGENTS/review-task 的审查强度/轮次/角色/批准点/状态语义冲突。
- **完备性注记（不阻断）**：
  1. `docs/guides/mode-prompts.md:156`（Reviewer mode 内）仍写“代码阶段另读 docs/development.md”，没有重复“任何阶段命令/证据前 §1”；公共前缀 `:12` 已覆盖该要求，因此不是冲突；若想逐字统一，可把 `:156` 改为“代码阶段另读全文”，使“代码阶段”只限定“全文”而不像限定 §1。属格式/完备性注记，不阻断。
  2. `AGENTS.md:3`/`review-task.md:3` 的版本头从“人类批准/独立审查 PASS”改为“待独立 R0 审查”；对 draft 正确；落地时需恢复“人类批准 + R0 PASS”的批准记录（R0 注记，不阻断）。
  3. `CHANGE.md` 的“依据”写 `AGENTS v4.4.0 §0`/`review-task v1.6.0 §2`，这是改前基线版本，不是当前规范引用；可保留。
- **格式/行数**：AGENTS 125、review-task 101、宪法 99；`git diff --check` 通过；无尾随空白/表格破坏。

## 4. review_scope

- 读取：`AGENTS.md`、`.specify/memory/review-task.md`、`.specify/memory/constitution.md`；`docs/guides/{mode-prompts,modes,README}.md`；`docs/development.md` §1；`docs/lead/GOV-DEV-READ-01/CHANGE.md`；`git diff b519ec3`；当前版本引用/行数/whitespace。
- 未审：历史 `docs/archive/**`、旧 evidence/lead 包（仅用于排除版本引用）；运行测试/命令（本 change 无行为/代码）；mode/gate 是否存在；live 提交/合入。
- 不按 mode/gate 判 PASS；只读，未改 live。

## 结论

**PASS（R0，0 blocker，1/1）**。diff 只含读取指针/版本/公共前缀，行数不变；指针与 `docs/development.md` §1（GOPROXY/cache/GOLANGCI_LINT_CACHE）一致；当前规范/指南无漏改的 v4.4.0/v1.6.0。`mode-prompts.md:156` 的“代码阶段另读”是格式/完备性注记（公共前缀已覆盖任何阶段 §1），不是实际阻断。`release_status: NOT RELEASE`；AC 位移：无。
