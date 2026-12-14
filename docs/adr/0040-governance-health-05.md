# 0040 — GOV-HEALTH-05：核心地图、记录索引、规则准入与退场

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-15（human approved；B PASS at 0090502）** |
| Change ID | `GOV-HEALTH-05` |
| Tier | 治理 |
| Base | `d54e653` |
| Deciders | human 2026-12-15；lead（起草） |
| Supersedes | 无 |
| Related | ADR-0039、AGENTS v6.10.0、review-task v3.5.6、`docs/adr/README.md`、`README.md` |

## 决策

1. **Core map（A）**：README 增加 Kernel/Trigger/Playbook/Records/Ops 五层地图；Kernel = 宪法/AGENTS/review-task/r3-flow/delivery-contract；Trigger = preflight/spec-short；Records 是历史与证据，不是现行政策。
2. **ADR/记录索引（B）**：新增 `docs/adr/README.md`，按源文件 Status 推导 current/historical/draft/unclassified；不放宽旧 ADR，状态以原文为准；当前政策仍只看宪法/AGENTS/Kernel。
3. **规则准入与退场（C）**：AGENTS §2.2 增一条：**未来**新增治理规则（不回溯既有）须有事故/不变量、owner、gate、review-by，并替换/合并旧规则；每季度由人类（lead 协助）清理未使用/dormant；无 gate 只作 guidance。
4. **度量**：继续用 `make context-report`（C/S 报告）与 role 监控，但不新增行数目标、不新增 normative guide、不新增类目；#5 观察/skill pilot 保持后置。
5. **不范围**：不重写/删除 ADR；不改历史；不做 #5；不安装 skill；不做产品 Release。

## 目标 / 指标 / 停止

- 目标：README 五层地图可见；ADR 记录可索引；治理规则有准入/退场。
- 指标：Kernel 5 个文件；ADR 索引 60 文件（current 35 / historical 16 / draft 6 / unclassified 3）；11 tests；checker PASS；不新增 normative guide/skill/pilot。
- 停止：索引分组失真/链接失效 → 回退索引；规则准入阻断正常 R2 → 仅治理语义变更适用；无 gate 规则被误作核心 → 回退该行。

## 后果

- 核心路径变为显式的 5 层地图；历史 ADR/proposal/B 报告不再默认进入阅读路径。
- ADR 索引是导航与状态推导，不是二审；`unclassified` 仍可读原文。
- 规则增长有准入/退场机制；当前仍无新 skill、无 #5 试点。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-HEALTH-05-R1` |
| approved_by | human |
| approved_at | 2026-12-15 |
| scope | README core map、ADR 索引、AGENTS 规则准入/退场；无新 skill/pilot |
| AC | 无（治理变更） |
| known_limitation | ADR 索引由 Status 推导，混合状态以原文为准；B 同模型；CI 未实跑；#5 未做；不是产品 Release |
| rollback | revert GOV-HEALTH-05 commits；索引/README 可回退；ADR 不删，用新 ADR supersede |
