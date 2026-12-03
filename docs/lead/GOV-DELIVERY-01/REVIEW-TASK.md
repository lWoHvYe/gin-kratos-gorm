# 审查任务书 — GOV-DELIVERY-01

```text
change_id: GOV-DELIVERY-01; 级别: 治理变更; Spec/ADR: 无
声称受影响的其他 Spec 的 AC: 无
base: 811068e; head: GOV-DELIVERY-01-R3（tag）
阶段: Spec
风险层: R3
```

## 审查对象

- `proposal.md`
- `draft/constitution.v7.0.0.md`
- `draft/AGENTS.v6.0.0.md`
- `draft/review-task.v3.0.0.md`
- `SELF-CHECK.md`
- `GUIDE-CONSOLIDATION.md`
- `README.md`、`MANIFEST.sha256`

## 重点

1. **删除是否过头**：作者门/Architect/Plan/Review-fix/DoD/if-else≥2/未自动化指标删除后，是否丢了 KL/豁免、Gate writer、不得静默掩盖、blocker 三类、R3 高风险 plan 控制等关键内容。
2. **是否真能解决根因**：作者用边角子调整冒充推进、挑容易 change、十几轮无主线；WIP=1/outcome/时间盒/非作者 diff 审计是否可执行，还是新的自报形式。
3. **是否仍可被绕过**：outcome 自选、follow-up 当 blocker、拆小 change 规避大小上限、暗发布滥用、1-turn checkpoint 无实际审计。
4. **一致性**：宪法/AGENTS/review-task 的行数 70/91/60 对 75/100/65；规则是否只在一个 normative home；是否还有历史冗余/负向声明。
5. **可执行性**：`next outcome` 由谁指派、非作者审计如何落地、时间盒超限谁停、2-FAIL 人类裁决是否清楚。
6. **版本/审批**：v7.0.0/v6.0.0/v3.0.0 是否合理；live 未改；是否可进入人类批准。
7. **不要**：把“删得多”当正确；不要把新字段当进度；不要默认 PASS。

## 输出

报告头 + PASS/SCOPED-PASS/FAIL + blocker（文件:行号 + 关闭判据）+ 非阻断注记 + review_scope。只读，不改 live/草案。
