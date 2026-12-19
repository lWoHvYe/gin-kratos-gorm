## 本仓 Checklist 规则（preset append）

- 本仓的 `checklists/` 是 **author self-check** 辅助，不是 reviewer verdict，不是 gate，也不能把 AC 变成“已验证”。
- 可生成、可提交，保存在 `specs/<id>/checklists/`。
- `/speckit-implement` 不得把 checklist 未勾选项当 gate 或据此停止/放行；AC 状态只由审查者按 Spec 验收表写。
- 与上游 checklist 模板中的 “reviewer-owned” 字面冲突时，以本节的本仓规则为准。
