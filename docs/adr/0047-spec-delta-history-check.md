# 0047 — Spec delta / AC 历史状态的结构化最小约定

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20**（human 批准终稿；Release `GOV-SPEC-AUTHORITY-02-R1`） |
| Change ID | `GOV-SPEC-AUTHORITY-02` |
| Tier | 治理语义变更（模板、索引、脚本的结构约定；不改产品行为） |
| Deciders | human |
| Related | [ADR-0046](0046-spec-authority-delta-merge.md)、[spec-guide](../guides/spec-guide.md)、[governance_check.py](../../scripts/governance_check.py) |

## 上下文

ADR-0046 定义了 domain-canonical Living Spec + change packet/delta merge，但 delta 仍主要是自由文本，AC 的 `historical / superseded by` 只在 prose 中陈述；`governance_check.py` 也不检查这些关系。结果是同样的漂移仍可能通过客观检查（实际发生过：SPEC-0005 之前的 seckill 别名错误只能靠人工发现）。

## 决策

1. change packet 使用最小 `## Change delta` 表：`operation ∈ ADDED/MODIFIED/REMOVED | canonical reference | 变化 | 结果`。它是变更摘要，不是第二份行为全文，也不是完整 DSL；Release 后结果写 `merged <release>`。
2. 只要 canonical 的部分 AC 被替代，就在其 AC 表后维护 `### AC supersession history`：`被替代 AC | 状态 | superseded_by | release | 审查者/日期`；旧 AC 行保留并标 `historical`，`superseded_by` 指当前 AC/条款，change packet 的 `supersedes` 与之互为指针。
3. 在现有 `scripts/governance_check.py` 加轻量结构检查（不新建 workflow）：校验 `supersedes` 目标存在、旧 AC 状态 historical、AC history 行存在、change packet 有 `## Change delta`、canonical inventory 链接存在、pending merge 有 owner/expiry。只检查表格/字段，不做自然语言语义判断；`superseded_by` 只要求非空。本条有限修订 ADR-0046 决策 5 的“不新增自动 gate”：允许现有 governance_check 对上述结构字段 fail，语义仍归 reviewer/human。
4. 本规则只强制用于新/触碰的 change 和需要 partial supersede 的 canonical；不为全仓旧 Spec 补造 delta 历史，也不增加新的审批角色或审批状态。检查只覆盖决策 3 列出的结构字段，不代表语义正确性。

## 本次绑定

- 在 [SPEC-0025](../../specs/0025-seckill-reconcile-repair/spec.md) 顶部加入 Change delta，在 [SPEC-0004 §4.2](../../specs/0004-seckill/spec.md) 加入 `AC-SECK-11 → SECK-AC-1..9` 的 AC supersession history。
- 在 spec-guide §6、preset spec template 中记录上述最小结构；结构检查由 `scripts/governance_check.py` 承担。
- 后续 Inventory canonical 和 0024 merge 必须按此结构落。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SPEC-AUTHORITY-02-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | 决策 1–4：Change delta 表、AC supersession history、governance_check 结构检查、0004/0025 的 binding |
| verification | 独立复审 `review-spec-authority` PASS（5 blockers 关闭）；`python3 scripts/test_governance_check.py` 13/13 PASS；`python3 scripts/governance_check.py --base fb5ff55` PASS（19 warnings）；`git diff --check` clean；无产品代码/行为变更 |
| known_limitation | 检查只覆盖显式表格/字段：`superseded_by` 只校验非空，语义目标由 reviewer/human 核对；`## Change delta` 目前只在 `supersedes` 非空的 change packet 强制；不自动验证语义；历史 Spec 不强制补 delta |
| rollback | 新 ADR supersede 0047 并撤销相应 script/template 结构检查；已合入的 canonical 行为历史不随规则回退 |
