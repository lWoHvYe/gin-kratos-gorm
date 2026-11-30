# Guides（按需读取，非规范）

这些文件只在对应场景读取；不是每次变更的必读，也不作为验收依据。
冲突时以 `.specify/memory/constitution.md` / `AGENTS.md` 为准。

| 文件 | 何时读 |
|---|---|
| `spec-writing.md` | 写新 Spec / 重写 AC 时（含目标/非目标/未决） |
| `modes.md` | 按 R0–R3 选执行模式 / phase gate |
| `mode-prompts.md` | 各 mode 的 copy-paste prompt |
| `ledger.md` | 写台账/尾注/AC 位移时 |
| `evidence.md` | 交付证据/独立 oracle/known limitation 时 |
| `metrics.md` | 观察期指标/诊断时 |
| `spec-kit.md` | 使用 specify/clarify/plan/tasks/implement 时 |
| `review-protocol.md` | 已归档到 `docs/archive/2026-11-30-governance/`；不再作为当前协议 |
| `spec-kit-upgrade.md` | 升级 specify CLI / DSH integration / preset / bundle，或重放模板 delta 时 |

checklists 见 `docs/checklists/README.md`；ADR 模板见 `docs/adr/template.md`。

环境/Go 代理/cache：任何阶段运行命令或写证据前读 [`development.md`](../development.md) §1；不限于代码阶段。
