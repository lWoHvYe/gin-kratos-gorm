# Guides（按需读取）

除下述两个规范性引用外，这些文件只在对应场景读取；不默认作为验收依据。
冲突时以 `.specify/memory/constitution.md` / `AGENTS.md` 为准。

**例外（规范性引用）**：`change-flow.md`、`delivery-contract.md` 由 `AGENTS.md` §0 引入，是 AGENTS §2/§8 的执行细则；冲突仍以宪法/AGENTS 为准。

| 文件 | 何时读 |
|---|---|
| `change-flow.md` | R3 流程、Clarify、plan/tasks、红 seam、design FAIL 冻结（规范性引用） |
| `delivery-contract.md` | WIP/时间盒/2-FAIL/暗发布（规范性引用） |
| `spec-guide.md` | 写 Spec/AC、使用 Spec Kit short path、模板/preset |
| `spec-backfill.md` | brownfield 模块化回填、AI 模块回填 |
| `greenfield.md` | G0/G1/G2 |
| `spec-kit-upgrade.md` | 升级 specify CLI / DSH / preset / bundle |
| `ai-coding-handoff.md` | A-B 交接、B 输入包/审查顺序、风险验证矩阵、Spec Kit short path |
| `author-verification.md` | A 交付前验证（A-Preflight；AGENTS §5 要求 R3 高风险最小版） |

ADR 模板见 `docs/adr/template.md`。过程材料默认不提交；见 AGENTS §6。

环境/Go 代理/cache：任何阶段运行命令或写证据前读 [`development.md`](../development.md) §1；不限于代码阶段。
