# 0051 — 高风险缺陷走 bug extension 的预审、本地产物与 AC 收尾

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-27**（human 在首次 bug extension 复盘后确认“可以，按你建议的”；Release record 由人类后续写） |
| Change ID | `BUG-EXT-RETRO-01` |
| Tier | 治理语义变更（流程澄清；不改产品行为） |
| Deciders | human 2026-12-27 |
| Related | [AGENTS.md](../../AGENTS.md) §2–§4、[high-risk-review.md](../guides/high-risk-review.md) §1–§2、[spec-guide.md](../guides/spec-guide.md) §1/§3、[ADR-0045](0045-governance-speckit-realign.md) |

## 背景

2026-12-27 第一次使用官方 bug extension（`seckill-worker-ack-dlq`）时暴露三处口径空白：

1. 高风险缺陷同时满足“已批契约内缺陷走 bug extension”与“高风险走完整原生路径 + 两次独立审查”两条规则，未说明是否仍然必须做实施前独立预审。
2. bug extension 的三份报告（`assessment.md` / `fix.md` / `test.md`）不在提交白名单内，但 `.specify/bugs/` 没有被忽略；本次只能先加 `.git/info/exclude`，对其它 checkout 不可见。
3. 独立审查在复审 PASS 后没有规定谁把受影响 AC 的最终状态写完；作者更新 check refs 后停在“有引用”。

## 决策

1. **高风险缺陷不补 SDD 全套，但必须有实施前独立预审。** 已批契约内的缺陷仍走官方 bug extension（`assess → fix → test`），不补 `plan/tasks/analyze/converge`；assessment + remediation 视为设计稿，实施前必须做一次独立预审，fix 后做一次独立代码/测试审查。缺陷若改 AC/契约，回完整原生路径。人类书面豁免预审须记录。
2. **`.specify/bugs/` 是本地流程/证据记录，不入库。** 加进仓库级 `.gitignore`；审查报告和日志仍放 `.tmp/review/<change_id>/`。需要长期保留的内容写进 PR 说明或正式 Spec/ADR，不提交 bug extension 三份报告。
3. **复审 PASS 同轮完成 AC 收尾。** 审查者在 PASS 的同一轮写出受影响 AC 的最终状态（可仍为“有引用”，须说明原因/下一步）；作者只提交，不改 AC 状态。PASS 后作者只更新 check refs 的，仍由审查者补签最终状态。

## 修改的入口

- [AGENTS.md](../../AGENTS.md) §2（高风险入口）、§3（AC 收尾）、§4（高风险缺陷预审）。
- [high-risk-review.md](../guides/high-risk-review.md) §1（bug extension 的高风险入口）、§2（复审 AC 收尾）。
- [spec-guide.md](../guides/spec-guide.md) §1（高风险入口）、§3（复审 PASS 的 AC 收尾）。
- [.gitignore](../../.gitignore)（忽略 `.specify/bugs/`）。

## 后果

- 高风险缺陷流程保持轻量，但不再跳过实施前独立审查。
- bug extension 产物只在本机工作区；跨机器审计依靠提交里的代码/测试/AC check refs 与 PR 说明。
- 审查者 PASS 时必须顺手给出 AC 终态，不能把“有引用”留给作者猜。

## 验证

- `python3 scripts/governance_check.py --base e8870c8` PASS；`git diff --check` exit 0；文档链接检查通过。
- 无产品代码/行为变更：本次只改治理指南、ADR 与 `.gitignore`。

## 兼容/回滚

新 ADR supersede 0051 或直接回退本 commit 即可回滚；不涉及数据迁移和产品行为。
