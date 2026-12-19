# GOV-SPECKIT-FLOW-02 — INV-44 pilot 后的流程硬化

> 来源：`INV-44-MULTI-01` pilot 复盘（2026-12-19）。仅治理流程/模板/脚本，不改产品行为。

> 状态：B 重开轮 **SCOPED-PASS**（`reviewer-gov-flow02-01`，head `a37861e`）；human 2026-12-20 接受并批准 Release `GOV-SPECKIT-FLOW-02-R1`（见 ADR-0043）。

## 1. 触发

`INV-44-MULTI-01` 最终 code-level Release；过程中暴露的流程问题：

- 契约 B R1 有 5 个可提前发现的设计/契约缺口（scope 矩阵、单组多 warehouse、幂等权威、错误矩阵、回滚、baseline）。
- 已确认的 Clarify Q1/Q3/Q4/Q5 文本在 B 后被实质改写却沿用旧 human 确认 → 契约 B R2 FAIL，需 human 2-FAIL 裁决重开。
- code B R1 抓出 `group_reservation_full` “逐 item 先副作用、后 permanent”：多 item 负例只测首项，未覆盖非首项失败。
- `group has no items` 子例实际先在 quota 被拒，是未命中目标分支的假绿。
- 一次提前修改 `docs/open-work.md` 超出 plan `allowed_paths`，后被 B 要求回退。

## 2. 调整

1. **Clarify 最终文本确认+摘要门**：在 author-apply-clarify 后增加 human-clarify-text-confirm；
   `check_clarify_closed.py` 支持 `--record-approval`/`--approval`，将 question/decision/owner/status/approved_by/date 的摘要写到
   `.tmp/review/<change_id>/CLARIFY-APPROVED.json`；contract B 前与 plan 前重验。文本变更立即要求重确认并重记。
2. **Author Pre-Contract Check**：R3 高风险在 contract B 前必须填写
   `.tmp/review/<change_id>/AUTHOR-PRECHECK.md`（模板 `docs/guides/author-precheck-template.md`），覆盖
   scope matrix / idempotency authority / validation-error / compatibility-rollback / baseline / stop / AC→check / red seam；
   workflow 用 `scripts/check_author_precheck.py` 检查必需章存在。
3. **测试真实性规则**：负例断言错误分类、状态不变、执行器/副作用 0 调用；多 item/batch 覆盖非首项；必须证明命中目标分支；
   核心 seam 先红；反向变异只能补充，不能冒充红先行。写入 r3-flow、preflight、author-verification 模板、tasks preset。
4. **allowed_paths 检查**：`scripts/check_allowed_paths.py` 读 plan 交付合同，检查变更路径；
   workflow 在 implement 后、A-Preflight 前运行。

## 3. 产物

- `.specify/workflows/gov-speckit/workflow.yml` v0.3.0（16 个 top-level steps）
- `.specify/presets/gin-kratos-spec` v0.4.1
- `scripts/check_clarify_closed.py` + tests
- `scripts/check_author_precheck.py` + tests
- `scripts/check_allowed_paths.py` + tests
- `docs/guides/author-precheck-template.md`、r3-flow、preflight、author-verification、spec-short-path
- ADR-0043（本变更决策记录）

## 4. 验证 / 边界

- 单测：clarify digest 9、author precheck 4、allowed paths 8；`WorkflowEngine().validate(wf)==[]`，v0.3.0，17 top-level steps。
- **不**把 `gov-speckit` 真实 headless 跑动算作已完成；仍需下一次 pilot 验证。
- 不改 INV-44 产品代码/AC/Release 记录；不改已有 AC 结论。
- 风险层：治理语义变更，1 B 一致性 + human 取舍；不升级为产品副作用。
