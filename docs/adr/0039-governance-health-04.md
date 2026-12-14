# 0039 — GOV-HEALTH-04：合并 R3 文件、角色预算降级、ADR/Release 前移

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-15（human approved 2/3/4；B PASS at 986c72f）** |
| Change ID | `GOV-HEALTH-04` |
| Tier | 治理 |
| Base | `04598d9` |
| Deciders | human 2026-12-15；lead（起草） |
| Supersedes | 无（对 ADR-0036 的 R3 拆分/预算做精简） |
| Related | ADR-0036、ADR-0037、ADR-0038、AGENTS v6.9.0、review-task v3.5.5、`docs/lead/GOV-HEALTH-04/proposal.md` |

## 决策

1. **合并 R3 文件（#2）**：`r3-high-risk.md` 并入 `r3-flow.md`（r3-flow 16 行）；更新 AGENTS/review-task/delivery-contract/preflight/author-verification/README/context 预算。`preflight-r3-high-risk.md` 保留（真正的最小版分离）；`spec-short-path.md` 保留（它是规范性 short path，并入非规范 spec-guide 会削弱权威）；`change-flow.md` 保留 redirect。
2. **角色预算降级（#3）**：`CONTEXT_BUDGET` 从硬失败改为警报（超限 `WARN`，不阻断；missing file 仍 FAIL）；A/R3 作者/R3 B 当前 118/161/212；AGENTS/宪法/review-task 硬限 70/75/65 不变；`make context-report` 保留测量。
3. **ADR/Release 前移（#4）**：治理语义变更的 ADR/Release record 须在合入前落地，不得先合后补；历史遗留用 addendum 承接。AGENTS §2.2、review-task §5 同步。
4. **不做 #5**：GOV-SDD 试点/观察、grill-me 试点、Superpowers、skill 安装、C/S 硬预算、产品 Release 均不在本 ADR；留待后续。

## 后果

- R3 少一个导航文件；`r3-high-risk.md` 路径删除（当前链接已更新；历史 ADR-0036 文本保留并用 addendum 说明）。
- 超限上下文只告警，不再阻断；硬行数仍只约束 AGENTS/宪法/review-task。
- 治理语义变更不再接受“先合后补 ADR”；未来 addendum 只用于历史/澄清。
- 现有 skill policy/ADR-0037 不变；仍无 skill/pilot。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-HEALTH-04-R1` |
| approved_by | human |
| approved_at | 2026-12-15 |
| scope | 合并 r3-high-risk→r3-flow、context budget 降级为告警、治理 ADR/Release 前移；无 skill/pilot |
| AC | 无（治理变更） |
| known_limitation | 同模型 B、CI 未实跑、#5 未做；历史 ADR-0036 仍引用旧 r3-high-risk 文本（addendum 解释）；无产品 Release |
| rollback | revert GOV-HEALTH-04 commits；ADR 不删；用新 ADR supersede |
