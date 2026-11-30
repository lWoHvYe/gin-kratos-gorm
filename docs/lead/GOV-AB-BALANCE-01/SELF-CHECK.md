# 作者送审前自检（GOV-AB-BALANCE-01）

| 项 | 值 |
|---|---|
| 阶段 | Spec（治理草案）；C5 为 plan；C6 为 R0 清单 |
| 自检者 | 作者（主会话）；**不是独立审查** |
| base | `f91d6666e8a1e8fae18838e689dca2e116af27f8` |
| 状态 | 已自检；待独立 R3 审查 |

## 1. 改动清单

| live 文件 | 草稿 | 行数 | 改动 |
|---|---|---|---|
| `.specify/memory/constitution.md` | `draft/constitution.v5.0.0.md` | 99/100 | §9 复审下限；§10 高危未覆盖豁免；§20 交付目标/根因 + hardening owner/expiry；版本头 |
| `AGENTS.md` | `draft/AGENTS.v4.4.0.md` | 125/125 | §2 交付目标；§2.1 step 4/hardening；§2.4 锚点；§3 复审范围；§4 高危 SCOPED-PASS；版本头 |
| `.specify/memory/review-task.md` | `draft/review-task.v1.6.0.md` | 101/105 | §3 高危下限、删硬化四行；§5 退回准入；§6 关闭判据/复审/组级冻结；§7 压缩；§8 阻断/不代劳；§9 四去向；版本头 |

非规范同步见 `C6-SYNC.md`；C5 计划见 `C5-LINT-PLAN.md`；baseline 见 `BASELINE.md`。

## 2. 已执行检查

- **行数**：宪法 99/100；AGENTS 125/125；review-task 101/105。均已到或低于预算。
- **尾随空白**：`grep -n '[[:blank:]]$'` 无命中。
- **旧标记**：草稿中无 `R8`、无 `宪法 28`、无“统一到 `docs/implementation`”的规范句；`review_started_at` 只出现在“不新增”的说明里。
- **live 未动**：`git status --short .specify/memory AGENTS.md docs/guides docs/checklists` 为空；本次只新增 `docs/lead/GOV-AB-BALANCE-01/**` 和 `docs/convert/proposal...` 的 redirect。
- **引用核对**：逐条打开 `review-task §3/§5/§6/§7/§8/§9`、`AGENTS §2/§2.1/§2.4/§3/§4`、`宪法 9/10/20`、`metrics.md L23-L24`、`ledger.md L17/L30`、`evidence.md L17`、`modes.md L42/L130/L195`、`mode-prompts.md L137-L139/L157-L158`、`docs/guides/README.md L15`、`checklists/README.md L18/L24`。
- **矛盾清单**：见 `MODEL.md §3`；14 项中 12 项已解决，1 项撤回（C5），1 项待实施复核（C6 行号/指针）。
- **行数预算**：review-task 101 -> 101（C4 定义 +2，其余净 -2）；AGENTS 116 -> 125（锚点表 9 行）；宪法 99 -> 99。

## 3. 未覆盖 / 已知限制

| # | 项 | owner | expiry | 说明 |
|---|---|---|---|---|
| 1 | 误报率/按 blocker 轮次无可用 pre-baseline | 作者统计 / 人类判定 | 落地后首 2 个 change | 只对轮次分布/重置数可算；见 BASELINE.md |
| 2 | C5 工具版本/基线未实测 | 作者 | LINT-BASELINE-01 启动前 | 工具未安装；计划已写命令/口径 |
| 3 | C6 行号/指针可能随 live 变化 | 实施 agent | GOV-AB-SYNC-01 执行时 | R0 抽查；不逐行全审 |
| 4 | C7 版本层 | 作者已判 MAJOR / 审查者复核 | R3 审查时 | 按宪法 v5.0.0；审查者不同意则停 |
| 5 | 证据路径政策仅在 proposal/C6 说明，AGENTS §5 未改 | 作者/审查者 | 本 change | 保留双路径；如需规范句，另开小 change |

## 4. 作者声明

- 本自检不是独立审查，不构成 PASS 或批准。
- 所有 `文件:行号` 已打开确认；没有把“未核实”写成“已验证”。
- 未修改任何 live 规范文件；未合入、未 Release。
- 若审查者发现新根因，作者按关闭判据修，不在本文件辩解。
