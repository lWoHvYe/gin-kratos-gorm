# GOV-SDD-03 — AGENTS as router / reference map

| 项 | 值 |
|---|---|
| change_id | `GOV-SDD-03` |
| 级别 | 治理（MINOR） |
| 人类决定 | **2026-12-12 direct landing**：人类指示“可以，同时参考主流社区经验”；不试点，直接落地；人类批准后合入 |
| 影响 | AGENTS v6.6.0、review-task v3.5.2（任务书格式移入 §0）、`docs/guides/README.md`、`change-flow.md`、`delivery-contract.md` |
| owner | lead；人类批准 |

## 人类批准

- 2026-12-12 人类批准 **GOV-SDD-03** direct landing（“可以，同时参考主流社区经验”）；当前 head 文本合入。
- 人类确认 N2：宪法 §IV.21“细则见 AGENTS §8”经 §8 指向 `delivery-contract.md`/`change-flow.md` 的两跳授权可接受。
- N7（UAT 镜像刷新文档）作为独立 runbook follow-up；N5/N6/N3 后续小修。

## 目标

AGENTS 同时充当“索引”和“手册”，70/70 行仍缺 build/deploy/UAT 引用。按社区经验（AGENTS.md 应短、精确、可执行；Spec/Plan/Tasks 分层；细节按需加载），把 AGENTS 改为路由器：

1. 只保留角色/风险路由/人类批准点/预算/引用地图；
2. 把 R3 流程、Clarify、plan/tasks、红 seam、design FAIL 移到 `docs/guides/change-flow.md`（规范性引用）；
3. 把 WIP/时间盒/2-FAIL/暗发布移到 `docs/guides/delivery-contract.md`（规范性引用）；
4. §0 补 build/test、build/deploy/k3s、UAT、Spec/plan/tasks、自检、A-B、审查引用。

## 指标

1. AGENTS 非空行 ≤70（目标 ≤65），且 §0 覆盖 build/test/build-deploy/UAT/Spec/自检/A-B/审查。
2. 所有 `docs/guides` 引用存在；README 标明两个规范性引用。
3. 下一个 R3 change 不再把流程细节写回 AGENTS；细节在 guide，AGENTS 只链接。
4. 不增加 R2 负担；R2 仍一页 plan。

## 停止条件

- 若移动后 AGENTS 与 guide 冲突/双写，停用并回退；
- 若 guide 变成无权威的“建议”，停用；规范性引用必须由 AGENTS §0 明确；
- 若 governance-check 无法验证引用存在，记录 follow-up，不阻塞本次文本迁移。

## 回滚

- 回退 AGENTS/README/两个 guide/review-task 到 `c61f07d`；无 schema/迁移/生产影响。
- 已写历史 tasks/ADRs 保留。

## 参考（社区经验）

- AGENTS.md 应短、精确、只写非默认约束，细节按需加载：
  https://developer.upsun.com/posts/ai/agents-md-less-is-more
- 不要把已有工具/文档能执行的规则重复写进 AGENTS；重复会降低成功率：
  https://www.morphllm.com/agents-md-guide
- AGENTS.md 是长期行为规则，不承载本次 Spec/Plan/Tasks：
  https://news.qiniu.com/archives/1793756538194
- Spec/Plan/Tasks 三阶段、任务带验收：
  https://kiro.dev/docs/specs/
- Spec Kit 的 spec/plan/tasks 分层：
  https://docsearch.algolia.com/mcp/docs/repo/github/spec-kit

## 验证

- B 检查非空行预算、引用存在、规范性声明、与宪法/AGENTS 一致；
- 人类批准 direct landing 后合入；
- 下一个 R3 change 观察是否真的按 router 使用。
