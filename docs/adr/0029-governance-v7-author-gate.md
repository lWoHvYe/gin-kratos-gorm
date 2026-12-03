# ADR-0029 — 治理 v6.1：作者门、决策权与指标校准

| 项 | 值 |
|---|---|
| Status | **SUPERSEDED（GOV-AB-MIN-01 2026-12-03；ADR-0030 2026-12-04）**：历史记录；v6.1 的 9 项门已被 v6.2 的 5 项门取代，v7 已删除作者门 |
| Change ID | `GOV-V7-01` |
| Tier | 治理 |
| Base | `1618c9f`（治理变更 base） |
| Date | 2026-12-03 |
| Deciders | human 2026-12-03 |
| Supersedes | ADR-0016（GOV-THIN-CORE-01）的版本/流程部分；**不 supersede** SPEC-0002 §5.9.1 Gate record；v6 宪法/AGENTS v5/review-task v2 作为历史基线 |
| Related | 宪法 v6.1.0、AGENTS v5.1.0、review-task v2.1.0、`docs/guides/author-check.md` |

## 背景

v5 thin-core 删除了 v4.4.1 的作者送审前自检门，导致本会话约 3/4 blocker 是 fact/自检类；需要在不删除 v6 条款的前提下恢复作者门，并避免用自动脚本/大重写引入新风险。

> **Superseded by GOV-AB-MIN-01（v6.2/v5.2/v2.2）**：本 ADR 记录 v6.1 的 9 项作者门/三原则；当前生效的是 v6.2 的 5 项作者门与合并后的 #27。保留本 ADR 仅作历史，不再作为现行契约。

## 决策

1. **保留 v6 全部条款/附录 A–C/Governance**；v6.1 只追加 VII.24–26（作者门/薄核心不减验证/指标校准），预算 100/120/90→105/125/100。
2. **作者门**：9 项手工门 + 证据落点（plan Model/Contradictions/Citations/Migration/Old Paths/E2E/Author Sign-off）；不是 B/审批点；自动脚本另立 `AUTHOR-TOOL-01`。
3. **决策权**：批准 Spec/ADR 内技术由作者；业务/契约/状态所有权/架构/不可逆交人类；反绕过保留。
4. **交付**：一个 change 一目标；checkpoint 必须可运行；禁止半接线；代码 B 一次；DoD/迁移回滚/半接线判据见 guide。
5. **2-FAIL**：fact→作者门+当前 change；design→Spec/ADR/人类；implementation→代码 B；reset 仅 design。
6. **版本**：宪法 v6.1.0、AGENTS v5.1.0、review-task v2.1.0；ADR-0016 保留历史，由本 ADR supersede 版本/流程部分（不含 Gate record）。

## 备选与否决

- 重写宪法/AGENTS：会删除现行 invariant，否决。
- 只加自动脚本：脚本未试点、误报高，否决；先手工门，`AUTHOR-TOOL-01` 后置。
- 只喊“更严格”：无证据/无门，否决。

## 后果

- 作者多 9 项手工证据；review 轮次不因 fact 增加；治理文本仅 +3 条/+§10/+§9。
- 退款 batch 先试点；工具化后置。

## 验证

- 审查者核对 v6→v6.1 invariant map、AGENTS §4/Gate record/SPEC-0002 引用、作者门 9 项、2-FAIL/DoD/回滚。
- 试点：退款 batch 手工门；fact blocker=0；旧 Payment 直退退役；端到端可切换。
- 指标：baseline 见 GOV-V7-01 proposal §4；停止/回滚见 proposal。

## 回滚

- revert 治理 commit，恢复宪法 v6/AGENTS v5/review-task v2；版本号回退并记录；ADR-0016 继续有效。
