# GOV-HEALTH-03 — 收口清单：N/A、C/S 测量、已知限制与记录同步

| 项 | 值 |
|---|---|
| change_id | `GOV-HEALTH-03` |
| 级别 | 治理（PATCH/MINOR 级清理） |
| 人类决定 | 2026-12-14 人类“可以”，同意先做收口 1–4，不动试点 |
| 基线 | `60ee428` |
| owner | lead（draft）；人类批准；独立 B |
| B | PASS at cb76727（B1/B2 closed；N1-N5 主要关闭） |

## 目标

把 GOV-HEALTH-01/02 与 ADR-0037 的剩余收口项落地：

1. **N/A**：R3 高风险 A-Preflight 增加“不适用写 `N/A + 理由`”，AGENTS §5 同步（GOV-HEALTH-01 2.7）。
2. **C/S 测量**：新增 `make context-report`，报告 C 类任务参考（12 文件/2626 行，整文件尺度）与 S 类 skill catalog（12 skills/body 2341/descriptions 12）；k3s 进入 ownership matrix；不把 C 类冒充预算。
3. **Checker 缺口**：补 context fixture 的 missing-file 分支；锚点、`planned ref`、mode-card/copy 路径**不实现自动校验**，明确写为已知限制 + B/人类人工核对（GOV-HEALTH-01 6a follow-up 决策）。
4. **记录同步**：ownership matrix §4 收口状态、proposal §8、`docs/development`、ADR-0031 Addendum（60/D-6/D-8）、ADR-0038 Addendum（N7 已处理）。
5. **不做**：GOV-SDD 试点/观察、grill-me 试点、Superpowers、skill 安装、C 类硬预算、产品 Release。

## 说明

- C 类报告是**整文件尺度**，不是每任务必读；offsets 由 ownership-matrix/触发条件控制，避免把 ops 1225 行误当常驻。
- S 类是 skill catalog 的 name/description 常驻，body 按调用；当前 12 个 speckit，未安装新 skill。
- 锚点/planned ref/mode-card 的已知限制：`docs/development.md` §9 明确说明；需要时由 B/人类人工核对，不阻断本次清理。

## 指标 / 停止 / 回滚

- 指标：N/A 规则在 preflight/AGENTS 可见；C/S report 可复跑；checker 11 tests（新增 missing-file）；`make governance-check` PASS；无新 skill、无产品 Release。
- 停止：若 C/S report 被误用为硬预算导致无意义 gate → 降为报告；若 N/A 使高风险 A-Preflight 可被省略 → 回退 N/A 语句。
- 回滚：revert GOV-HEALTH-03 commits；ADR/历史不删；用新 ADR supersede（如需）。

## 验证

- B 审查：N/A 与 AGENTS 一致；C/S report 不改变 A/B 预算；known limitation 不冒充已实现；记录同步不伪造结果；无 skill/pilot。
- 命令：`python3 scripts/test_governance_check.py`（应 11 tests）；`make context-report`；`make governance-check`；`git diff --check`。
