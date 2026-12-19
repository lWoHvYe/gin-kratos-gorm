# Guides（按需读取）

除下列规范性引用外，这些文件只在对应场景读取；不默认作为验收依据。
冲突时以 `.specify/memory/constitution.md` / `AGENTS.md` 为准。

**例外（规范性引用）**：`r3-flow.md`、`delivery-contract.md`、`preflight-r3-high-risk.md`、`spec-short-path.md`；由 `AGENTS.md` §0/§2/§5/§7 引入，是 AGENTS 的执行细则。`change-flow.md` 只是拆分后的 redirect。

| 文件 | 何时读 |
|---|---|
| `r3-flow.md` | R3 流程、人类门、高风险 Clarify/tasks/红 seam/design FAIL/“两次”（规范性引用） |
| `change-flow.md` | 已合并；redirect 到 `r3-flow.md` |
| `delivery-contract.md` | WIP/时间盒/2-FAIL/暗发布（规范性引用） |
| `preflight-r3-high-risk.md` | R3 高风险最小 A-Preflight（规范性引用） |
| `spec-short-path.md` | Spec Kit short path（规范性引用） |
| `spec-guide.md` | 写 Spec/AC、plan/tasks 写法（非规范） |
| `author-verification.md` | 完整 A 交付前验证（非规范；最小版见 preflight） |
| `author-precheck-template.md` | R3 高风险 contract B 前的作者自检模板（复制到 `.tmp/review/<change_id>/AUTHOR-PRECHECK.md`） |
| `ai-coding-handoff.md` | A-B 交接（非规范） |
| `greenfield.md` | 仅人类书面宣布 greenfield 时（dormant） |
| `spec-backfill.md` | brownfield 模块化回填、AI 模块回填 |
| `spec-kit-upgrade.md` | 升级 specify CLI / DSH / preset / bundle |

ADR 模板见 `docs/adr/template.md`。过程材料默认不提交；见 AGENTS §6。

环境/Go 代理/cache：任何阶段运行命令或写证据前读 [`development.md`](../development.md) §1；不限于代码阶段。
