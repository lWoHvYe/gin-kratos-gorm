# Guides（按需读取，非规范）

这些文件只在对应场景读取；不是每次变更的必读，也不作为验收依据。
冲突时以 `.specify/memory/constitution.md` / `AGENTS.md` 为准。

| 文件 | 何时读 |
|---|---|
| `spec-writing.md` | 写新 Spec / 重写 AC 时（check ref，无 evidence path） |
| `modes.md` | R0–R3 / G0–G2 一页矩阵 |
| `ledger.md` | active board（不提交）/ Release record |
| `evidence.md` | R3 高风险一页 evidence（不提交） |
| `metrics.md` | 按 Release 的可选指标 |
| `greenfield.md` | G0/G1/G2 |
| `spec-backfill.md` | brownfield 模块化全仓 Spec 回填 / pilot |
| `ai-module-backfill.md` | AI 模块拆分/回填顺序（下一批） |
| `spec-kit.md` | 使用 specify/plan/tasks/implement（short path）时 |
| `spec-kit-upgrade.md` | 升级 specify CLI / DSH integration / preset / bundle，或重放模板 delta 时 |

ADR 模板见 `docs/adr/template.md`。过程材料默认不提交；见 AGENTS §6。

环境/Go 代理/cache：任何阶段运行命令或写证据前读 [`development.md`](../development.md) §1；不限于代码阶段。
