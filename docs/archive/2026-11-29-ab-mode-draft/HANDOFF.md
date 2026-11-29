# HANDOFF — context packet / 切换 / compact

> 非规范试点。目标：**只传 artifact 和指针，不传聊天记录**；A 连续，B 独立。
> **R2/R3 使用；R0/R1 不需要 packet/cards/compact。**

## 1. Context Packet（R2/R3 切换/送审；R0/R1 不需要）

```text
mode: PO | Architect | Developer | Review-fix
change_id:
risk_layer: R0 | R1 | R2 | R3
state: docs/review-tracking.md 顶部条目标题（或“无”）
contracts:
  - Spec: <path> <version> <sections>
  - ADR: <path> <revision> <sections>
  - active addenda: <paths or 无>
plan/tasks: <path or 无>
diff/evidence: <path/HEAD or 无>
known limitations: <owner/expiry/范围/INV or 无>
allowed_paths / forbidden_paths:
stop_conditions:
output_artifact:
```

规则：
- **pointer-first**：路径 + 版本 + 章节；需要引用时只引 ≤10 行。
- 不写“我们刚才讨论了……”；不复制聊天。
- 每个字段没有就写“无”，不要省略（省略会被当成没检查）。
- B 的 packet 不含 A 的推理链/自述；只含契约、diff、plan、测试日志、台账。

## 2. Mode 切换协议（R2/R3）

1. **结束当前 mode**：写 artifact（Spec/ADR/plan/tasks/修复 diff）。
2. **状态变化才更新台账**；mode 本身不是状态。
3. **compact**：
   - 保留：决策、约束、未决、证据指针、失败项；
   - 丢弃：讨论过程、重复解释、已否决方案的长文。
4. **加载下一个 mode 的 inputs**：只读 packet 里的指针。
5. **role bleed 检查**：
   - PO 谈实现 → 停；
   - Architect 写代码 → 停；
   - Developer 改 Spec/ADR → 停；
   - Review-fix 扩范围 → 停。
6. 有歧义/冲突 → 停，回上一个 mode 或人类；不要“先写着”。

## 3. Compact 规则（R2/R3；R0/R1 不 compact）

- 触发：mode 切换、上下文接近预算、B 送审前。
- 保留：
  - 当前 Spec/ADR 的版本与关键条款；
  - 未决问题/人类裁决；
  - 失败项与修复证据；
  - 已知限制（owner/expiry/INV）。
- 丢弃：
  - 已通过的中间解释；
  - 重复的代码/日志全文（留路径+HEAD）；
  - 被否决方案的长推理（保留一句否决理由）。
- 不做：把 compact 摘要当契约；契约仍以 Spec/ADR 为准。

## 4. B 的隔离

- B 只拿：Spec/ADR、diff、plan/tasks、测试日志、台账顶部、review-task。
- B 不拿：A 的聊天、A 的自述、A 的“我已经验证过”。
- B 的裁决写台账/报告；A 不改 B 的裁决。
- B 的上下文可以每次 fresh；R3 可要求不同模型/第二 reviewer。

## 5. 失败模式与检查

| 失败 | 现象 | 检查 |
|---|---|---|
| handoff loss | 下一个 mode 不知道已决策什么 | packet 的 state/contracts 是否齐 |
| role bleed | PO 写 API、Dev 改 AC | mode card 的 forbidden 是否被碰 |
| context bloat | 切 mode 后还带整段旧聊天 | 是否只带 packet |
| self-review | A 自己判 PASS | B 是否独立、是否只拿 artifacts |
| telephone | B 只看到 A 的摘要 | B 是否拿到原文/diff/日志 |
| false continuity | 摘要丢了关键约束 | 契约条款是否还在 Spec/ADR |
