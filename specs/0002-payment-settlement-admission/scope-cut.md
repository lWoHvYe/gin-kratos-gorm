# SPEC-0002 切线圈定（scope cut）

| 项 | 值 |
|---|---|
| 决定 | `SPEC0002-CUT-01`（人类 2026-11-29） |
| 基线 | SPEC-0002 **v1.13 冻结为最终基线** |
| 性质 | **范围/流程决定，非规范**：不修改 `spec.md` 的任何 AC 正文、INV、状态；§15 仍由 Review 更新 |
| 关联 | `specs/README.md` 索引注；`docs/review-tracking.md` `SPEC0002-CUT-01`；T5 由 `PAY-T5-01` 推进 |

## 1. 为什么切

SPEC-0002 已成为"程序级规格"：34 条 AC + 15 条 INV、12 个 ADR-0007 addendum、6 天 8 个版本、台账 2000+ 行。
继续膨胀的机制不是 AC 数量，而是**每个实现/审查发现都被回写成新 AC**（例：AC-50 → AC-69…72；AC-63 → ADR-0011 的 receipt 表 + ack 事件）。
每次回写都新增永久验证债，冻结→解冻→再拆的循环由此产生。

## 2. 规则

1. **v1.13 冻结**：不再新增/修改 AC、INV、addendum。
   唯一例外：**live 缺陷**，或**人类产品决定**；例外必须单独登记 change_id 并写明来源。
2. **T5 只补证据**：T5（`PAY-T5-01`）只覆盖审计分类为 `EVIDENCE-READY` / `TEST-GAP` 的 AC。
   `FEATURE-GAP` / `BLOCKED` 的 AC **不进入 T5**：要么另开小 change，要么保留 `DEFERRED`。
3. **DEFERRED 必须可交代**：每条 `DEFERRED` 必须有 owner + expiry，并在 UAT 口径中明确"不覆盖"。
4. **新范围进新 spec**：`specs/0003-...` 起；**不回填 SPEC-0002**。
5. **一个 workstream 同时一个 change**；批次之间交证据再继续。

## 3. 分类与去向

| 审计分类 | 含义 | 去向 |
|---|---|---|
| `EVIDENCE-READY` | 现有测试真实覆盖关键断言 | T5 补 `evidence_path`，Review 核对后可标 AC-VERIFIED |
| `TEST-GAP` | 代码存在、测试缺/断言不全 | T5 写测试（本轮主要工作） |
| `FEATURE-GAP` | 实现缺失或与 AC 相反 | 独立小 change（需人类确认优先级）或 `DEFERRED` |
| `BLOCKED` | 依赖 T2/T3/T4/告警/前端入口 | 保留 `DEFERRED`（owner/expiry） |

## 4. 影响

- **不改变** SPEC-0002 AC 状态、§15、Release 状态（仍 `NOT RELEASE`）。
- `AC-62/69/71` 仍"有引用"；解冻 T5 不等于自动转"已验证"。
- `open-work.md` 的 P1-1 由"T5 冻结"改为"T5 解冻，按切线圈定补证据"。
- T5 的交付边界由本文件与 `PAY-T5-01` 的 plan 共同界定；两者冲突时以本文件为准（范围），以 plan 为准（批次顺序）。

## 5. 复审

- 若后续需要重新扩张 SPEC-0002（新增 AC/addendum），必须先由人类重开本决定；不得以"实现需要"为由自行回写。
