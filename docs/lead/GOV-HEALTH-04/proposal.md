# GOV-HEALTH-04 — Senior 复盘后的 2/3/4

| 项 | 值 |
|---|---|
| change_id | `GOV-HEALTH-04` |
| 级别 | 治理 |
| 人类决定 | 2026-12-15：先做 2、3、4；5 之后再考虑 |
| 基线 | `04598d9` |
| B | PASS at 986c72f（N1–N5 非阻断，N1/N5 已修） |
| 范围 | 合并 R3 文件；角色预算降级为警报；ADR/Release 合入前落地 |
| 不范围 | #5 真实 R3 观察/试点；grill-me；Superpowers；skill 安装；C/S 硬预算；产品 Release |

## 执行

1. `r3-high-risk.md` 并入 `r3-flow.md`；删除旧文件；`preflight-r3-high-risk.md` 与 `spec-short-path.md` 保留并说明理由；`change-flow.md` 保持 redirect。
2. `check_context_budget` 超限改 `WARN`；missing file 仍 FAIL；硬限 70/75/65 不变；当前 118/161/212。
3. 治理语义变更 ADR/Release 合入前落地；AGENTS §2.2 / review-task §5 写入；本 change 自身先建 ADR-0039，再 B/合入。
4. 记录同步：ADR-0036 addendum、ownership-matrix、README、AGENTS/review-task。
5. 不做 #5；不安装 skill。

## 指标/停止/回滚

- 指标：R3 活跃规范文件减少 1（r3-high-risk）；`context` 超限只 WARN；review-task 检查 ADR/Release 前移；11 tests；checker PASS。
- 停止：若合并导致高风险规则漏读/双写 → 回退合并；若告警导致 role budget 被忽略 → 保留 `context-report` 作为可见性；若 ADR 前移阻塞正常 R2 → 仅对治理语义变更适用。
- 回滚：revert 本 change；ADR 不删；历史文本用 addendum。
