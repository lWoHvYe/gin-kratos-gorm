# 0031 — Governance health: Spec template, release_status removal, G0 dormant, R3 independence

| 项 | 值 |
|---|---|
| Status | **PROPOSED 2026-12-11（B 审查中；人类未批准）** |
| Change ID | `GOV-HEALTH-01C` |
| Tier | 治理 |
| Base | `cf087e6` |
| Deciders | human 2026-12-11（继续剩余项）；lead（起草） |
| Supersedes | 无 |
| Related | 宪法 v7.1.0、AGENTS v6.3.0、review-task v3.3.0、`docs/lead/GOV-HEALTH-01/proposal.md` |

## 决策

1. **D-1 Spec 模板**：`.specify/templates/spec-template.md` 增加“验收状态表”（AC/状态/检查类型/检查引用/审查者·日期），状态由审查者写，check ref 指 test/contract/metric/oracle；Release record 仍单独写。
2. **D-2 去 release_status**：宪法头部/§10/Governance 行移除 `release_status` 字段；review-task 输出移除该行；字段不再作为状态字段；历史 ADR/ledger 可保留字符串，Release record 仍写 release_id/批准/日期/scope/AC/KL。
3. **D-5 G0-G2 dormant**：宪法 §18–20、AGENTS §2 表、review-task §2.1 标注 dormant；非 greenfield 期间不启用，人类书面宣布 greenfield 时启用。
4. **2.8 R3 独立性**：R3 高风险 B 换不同模型（不可用时人类全量读关键 diff）+ 人类抽查关键 diff；review-task 输出记 `reviewer_model`/`human_spot_check`。
5. **2.4/AGENTS 70**：AGENTS v6.3.0 = 70 非空行（≤70）；契约 B/人类批准/2-FAIL/A-Preflight/Gate/提交边界保留；不把 §8 移到非规范 guide。

## 后果

- 新 Spec 有统一的验收状态表；旧 Spec 不回填，按各 Spec 现状。
- 当前治理文本不再把 `release_status` 当状态；Release 只看 Spec/ADR Release record。
- G0-G2 在非 greenfield 期间不产生新流程门；重新启用需人类书面宣布。
- R3 高风险审查成本上升；“不同模型不可用”时由人类全量读关键 diff 兜底。
- AGENTS 到 70；60 未做，需另批预算/B。

## 指标 / 停止 / 回滚

- 指标：AGENTS 非空行 ≤70（当前 70）；review-task ≤65（当前 58）；宪法 ≤75（当前 50）；R3 高风险 B 输出含 `reviewer_model`/`human_spot_check`。
- 停止：模板/字段/ dormant 标注导致规则语义丢失 → 回退该项；R3 高风险因模型不可用无法执行 → 人类全量读关键 diff 或豁免。
- 回滚：revert 本治理 commit；ADR 不删，用新 ADR supersede；历史 ADR/ledger 不回改。

## Release record

待人类批准；本 ADR 为 PROPOSED，不预填 release_id/批准人/日期，不声称 Release。
