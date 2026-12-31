## 项目验收与契约约定

> 仅追加本仓必需内容；上游 User Scenarios、Requirements、Success Criteria、Assumptions 结构不变。澄清直接使用上游 `/speckit-clarify` 写入的 `## Clarifications`；不要另建第二张澄清表、摘要文件或二次确认门。

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| [AC-...] | 未验证 / 有引用 / 已验证 / historical | test / contract / metric / oracle | `test: path/to/test_file.go`; `oracle: path/to/source_or_schema` | [reviewer/date] |

- 状态只由审查者写；check ref 必须可追踪。无 ref 不得“已验证”；失效必须降级；证据/审查报告放 `.tmp/review/<change_id>/` 或 PR，不提交。
- check ref 用稳定文件/suite/契约定位，检查引用列不写 `::TestXxx`、类/方法名或行号；精确测试用例、命令、HEAD 与输出留在 tasks/review/PR。`oracle` 是实现事实定位，不可替代行为测试。
- change packet 开头放最小 `## Change delta` 表：`| operation (ADDED/MODIFIED/REMOVED) | canonical reference | 变化 | 结果 |`；Release 时把结果写 `merged <release>`。
- 若 canonical 有 partial AC supersession，在 canonical AC 表后放 `### AC supersession history`：`| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |`；旧 AC 行本身仍保留并标 `historical`。

- 写清每个核心状态的唯一写入方、异常/恢复与兼容/回滚；机制/状态机/迁移以 ADR 为准，链接到相关 ADR/INV。
- 修改已有 domain/capability 行为时，先从 canonical spec 起步：在 spec 声明受影响 canonical spec 与被替代条款/AC，frontmatter 写 `supersedes`；Release 时必须把 delta 合回 canonical，并把旧条款标 `historical / superseded by ...`（见 spec-guide §6、ADR-0046）。
- 行为变更要有测试；高风险测试真实性、负例/并发/race 和 red seam 见 [high-risk-review.md](../../docs/guides/high-risk-review.md)。不适用写 `N/A + 理由`。
- 交付/合入后，在 Spec/ADR 末尾追加最终 Release record（release_id、批准人、日期、scope、AC 状态、known limitation）；它是最终记录，不承载逐轮审查历史。
