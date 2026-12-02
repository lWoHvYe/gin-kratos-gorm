# Active change board（不是历史台账）

> 非规范；冲突以宪法/AGENTS 为准。只记 in-flight change，不保存历史状态。

## 1. 位置与格式

- 位置：`.tmp/review/ACTIVE.md` 或 PR/issue board；**不提交**；`docs/review-tracking.md` 退役。
- 一行一个 in-flight change：
  `change_id | 级别/风险层 | 阶段 | next action | owner | date`
- 最新在上；不写长论证；详情在 Spec/ADR/evidence。

## 2. 语义

- 不是状态源；只记 in-flight 的下一步。状态只在 Spec §15（AC）、Spec/ADR（Release）、代码/契约。
- Release 只能人类；Release record 写 Spec/ADR，不写历史 ledger。

## 3. 删除

- 不提交 active board；Release 时写 record（release_id/批准人/日期/scope/AC/known limitation）；`.tmp` 行可随时删。
- 不提交；不保存历史 ledger；误提交的同一 change 内删除。
- 若外部审计需要，保留 Spec/ADR 的 Release record + git tag；不保留逐条过程日志。

## 4. 禁止

- 不在 ledger 写 AC 状态/证据路径/长篇 blocker；这些在 Spec/ADR/evidence。
- 不用 ledger 代替 Spec/ADR/AC。
- 不把历史条目搬来搬去；旧格式一次性迁移后删除。
