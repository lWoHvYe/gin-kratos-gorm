# AI coding & A-B handoff（非规范）

> 按需读；冲突以宪法/AGENTS/review-task 为准。B 输入包以 `review-task.md` §0 为准。

## 1. 谁做什么

- A：一个上下文；内部按定界 → 契约（仅 R3 契约变更）→ 实现 → 自验交接；不自判 PASS。
- B：独立；自己读原始 Spec/ADR、diff、checks；不改代码/正文、不给补丁。
- Human：批准 Spec+ADR/合入/Release；裁决/豁免。

## 2. 顺序

- B 先建状态模型/事实，再看 A 的 checks；A 的推理/聊天/自评不是输入。
- R2：受影响测试 + 负例；R3：真实 seam E2E；R3 高风险：两次 + 负例/并发/race；B 可为同模型独立实例，保留人类抽查关键 diff。
- 复审只验失败项/diff/相邻状态；设计缺口回 Spec/ADR。

## 3. 禁止

- 不给补丁、不替作者设计、不把作者声明当边界、不把边角测试当 outcome、不逐轮加严。
