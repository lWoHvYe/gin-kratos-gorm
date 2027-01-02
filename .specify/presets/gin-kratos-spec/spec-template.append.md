## 项目验收与契约约定

> 仅追加本仓必需内容；上游 User Scenarios、Requirements、Success Criteria、Assumptions 结构不变。澄清直接使用上游 `/speckit-clarify` 写入的 `## Clarifications`；不要另建第二张澄清表、摘要文件或二次确认门。

| AC | 验收标准 |
|---|---|
| [AC-...] | [写出可判定的目标行为、条件和可观察结果] |

- AC 表只定义目标行为；不写验证状态、检查类型、检查引用、审查者或日期。验证责任在 Tasks 和 Review：Tasks 安排必要的测试/集成/人工或真实环境验证，Review 判断实现、测试和证据是否充分。任务完成不是仅写完代码；Docs CI 通过不等于验证发生。
- 修改/替代既有 canonical 行为（典型为声明非空 `supersedes`、需要 canonical merge）时，change packet 开头放最小 `## Change delta` 表：`| operation (ADDED/MODIFIED/REMOVED) | canonical reference | 变化 | 结果 |`；Release 时把结果写 `merged <release>`。纯新增 capability、不触既有 canonical 行为时不强制空表。
- partial AC supersession 保留旧 AC 编号/行为归属（已存在的 AC 行为原文不删除）和 `### AC supersession history` 映射：`| 被替代 AC | superseded_by | release |`。替代关系由映射表达，不在 AC 表增加验证状态列。
- 写清每个核心状态的唯一写入方、异常/恢复与兼容/回滚；机制/状态机/迁移以 ADR 为准，链接到相关 ADR/INV。
- 修改已有 domain/capability 行为时，先从 canonical spec 起步：在 spec 声明受影响 canonical spec 与被替代条款/AC，frontmatter 写 `supersedes`；Release 时必须把 delta 合回 canonical，保留旧条款原文并写明确的 `superseded_by` 映射（见 spec-guide §6、ADR-0046/0055）。
- 行为变更要有测试；高风险测试真实性、负例/并发/race 和 red seam 见 [high-risk-review.md](../../docs/guides/high-risk-review.md)。不适用写 `N/A + 理由`。
- 交付/合入后，在 Spec/ADR 末尾追加最终 Release record（release_id、批准人、日期、scope、known limitation）；它是最终记录，不承载逐轮审查或逐条 AC 验证状态。
