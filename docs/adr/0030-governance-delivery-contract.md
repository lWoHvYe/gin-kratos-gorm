# 0030 — Governance v7: delivery contract, WIP=1, timebox, non-author audit

| 项 | 值 |
|---|---|
| Status | ACCEPTED 2026-12-04（R3 SCOPED-PASS；human approved） |
| Change ID | GOV-DELIVERY-01 |
| Tier | 治理 |
| Base | `6a8347f` |
| Deciders | Human 2026-12-04；lead（起草） |
| Supersedes | ADR-0029（v6.1 作者门，历史）、v6.2/v5.2/v2.2 的治理版本/流程部分；**不 supersede** SPEC-0002 §5.9.1 Gate record |
| Related | 宪法 v7.0.0、AGENTS v6.0.0、review-task v3.0.0；GOV-DELIVERY-01 |

## 决策

1. **WIP=1**：一个作者一个 active change；next outcome/done_when 由非作者 lead/人类指派/确认。
2. **只做 outcome/blocker**：follow-up 记录但不做、不计进度；升 blocker/拆分需非作者书面；不得拆同一 outcome 规避上限。
3. **时间盒/独立审计**：R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；非作者在 1-turn checkpoint 看 diff；连续 2 turn 只有边角 → 停；到上限/2-FAIL 无人类裁决默认停/缩范围。
4. **删作者门/阶段链/DoD/if-else 计数/未自动化指标**；架构进 ADR，plan 一页。
5. **保留/补回**：KL/豁免、Gate writer、不得静默掩盖、blocker 三类、R3 高风险 plan 控制、Spec/ADR/AC/INV/单一写者。
6. **Spec-first**：行为变更先 Spec；R3 契约 B + 代码 B；R2 一次代码 B。

## 后果

- 规则更少，但执行依赖非作者审计与人类裁决；没有审计则时间盒只是文本。
- 试点前 2 个 change 记录 turns/time-to-first-code 作 baseline；否则只观察。
- guides 收敛为 `spec-guide`、`spec-backfill`、`greenfield`、`spec-kit-upgrade`。
- 不是产品 Release；不改任何 Spec/AC。

## Release record

| 项 | 值 |
|---|---|
| release_id | GOV-DELIVERY-01-R1 |
| approved_by | human |
| approved_at | 2026-12-04 |
| scope | 宪法 v7.0.0、AGENTS v6.0.0、review-task v3.0.0、guide 收敛 |
| AC | 无（治理变更） |
| known_limitation | pilot 未跑；guide 迁移后需抽样；非作者审计依赖人类/lead；不是产品 Release |
| rollback | 恢复 v6.2.0/v5.2.0/v2.2.0；保留 git history |
