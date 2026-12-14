# R3 flow（规范性引用）

> 由 AGENTS §2/§2.1 引入；冲突以宪法/AGENTS 为准。高风险细则见 `r3-high-risk.md`。

- 顺序：Spec+ADR → Clarify（仅 R3 高风险）→ 人类确认 → 契约 B → 人类批准 Spec+ADR → plan/tasks → 核心 seam 红测试 → 实现 → A-Preflight（仅高风险）→ 代码 B → AC/Release。
- Clarify：先清 open/人类确认；`clarify_decisions` 写 Spec/ADR；open 不得进契约 B。
- 契约 B：AC、状态所有权、兼容/回滚、未决、`clarify_decisions`、Spec/ADR outcome 可见性；code-only 且不改这些不重复。
- 人类门：Spec+ADR 批准一次（可含 Clarify）；合入/Release 人类；AC 只审查者写。
- R2：一页 plan，无契约 B；R3 普通 R3 按需 A-Preflight。
