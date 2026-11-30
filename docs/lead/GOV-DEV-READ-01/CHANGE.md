# GOV-DEV-READ-01 — development.md 读取层级澄清（PATCH）

| 项 | 值 |
|---|---|
| change_id | GOV-DEV-READ-01 |
| 级别 / 风险层 | 治理变更（读取层级澄清）/ R0 |
| 状态 | 人类 2026-11-30 指示“改一下吧”；R0 PASS（1/1，0 blocker）；待提交 |
| base | `b519ec3`（worktree；R0 审查后提交） |
| 依据 | AGENTS v4.4.0 §0、review-task v1.6.0 §2；人类指出“不止代码阶段会用到 docs/development.md” |
| 版本（落地） | AGENTS v4.4.0 -> **v4.4.1**；review-task v1.6.0 -> **v1.6.1**；宪法不变 |

## 1. 目标与非目标

**目标**：把“代码阶段另读 `docs/development.md`”改为“任何阶段运行命令/写证据前读 §1；代码阶段另读全文”，避免只有代码阶段才看到 Go 代理/cache/工具口径。

**非目标**：
- 不改审查强度、轮次、R0–R3 分层、角色/批准点/状态文件。
- 不改 `docs/development.md` 的技术内容（已在 90a8b7a/0880a65/b519ec3 更新）。
- 不改宪法。

## 2. 拟改

- `AGENTS.md:8`：代码阶段另读 -> 任何阶段运行命令/写证据前读 §1；代码阶段另读全文。
- `.specify/memory/review-task.md:25`：同上。
- `docs/guides/mode-prompts.md` 公共前缀：加一行“需要运行命令/写证据时先读 §1”；版本引用改 v4.4.1/v1.6.1。
- `docs/guides/modes.md:3`：版本引用改 v4.4.1/v1.6.1。
- `docs/guides/mode-prompts.md:148`：review-task 版本改 v1.6.1。

## 3. 行数/风险

- AGENTS 125 -> 125（只改一行文字）；review-task 101 -> 101；宪法 99 不变。
- R0：只改读取指针/版本号，不改规范语义；实际缺陷仍阻断，格式只注记。
- 回滚：恢复 `AGENTS.md:8`、`review-task.md:25`、`mode-prompts.md` 公共前缀/版本、`modes.md:3`。

## 4. 审查任务书

```text
change_id: GOV-DEV-READ-01; 级别: 治理变更; Spec/ADR: 无
声称受影响的其他 Spec 的 AC: 无
base: b519ec3; head: WORKTREE
阶段: Spec
风险层: R0
```

审查者核：改动是否仅为读取指针/版本；是否有规范语义漂移；行数是否仍 125/101；是否与 `docs/development.md` §1 一致。

**审查结果**：`REVIEW.md` PASS（R0 1/1，0 blocker）；注记 `mode-prompts:156` 已按建议收口为“代码阶段另读全文”。
