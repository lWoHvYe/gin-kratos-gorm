# 0046 — Spec 权威：domain-canonical Living Spec + change packet

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20**（human 批准终稿；Release `GOV-SPEC-AUTHORITY-01-R1`） |
| Change ID | `GOV-SPEC-AUTHORITY-01` |
| Tier | 治理语义变更（Spec 生命周期/索引/模板约定；不改产品行为） |
| Deciders | human |
| Related | [SPEC-0026](../../specs/0026-gov-speckit-realign/spec.md)、[spec-guide](../guides/spec-guide.md)、[SPEC-0004 §3.4/AC-SECK-11](../../specs/0004-seckill/spec.md)、[SPEC-0025](../../specs/0025-seckill-reconcile-repair/spec.md) |

## 背景

Spec Kit 官方将交付后的保留策略留给团队选择（flow-forward / flow-back / living spec / constitution-only），并明确 flow-forward 的风险是 duplication / fragmented context。社区对“哪个 spec 是当前真相”的普遍做法是保留一个 canonical/domain spec，并把 change 的 delta 合回 canonical（OpenSpec 的 sync-and-archive、Spec Kit 社区的 domain-spec/archive 等）。

本仓 `spec-guide` 已选 Living Spec，但实际把每个 feature/outcome 都放在独立 `specs/<id>/spec.md`，且没有规定新 spec 如何和 domain 的长期 spec 合并。2026-12-20 的 SECKILL-S4-RECONCILE-01 出现了具体漂移：SPEC-0004 §3.4 / AC-SECK-11 仍写“对账只告警，不自动修”，SPEC-0025 的 Release record 写“替代 AC-SECK-11”，但 SPEC-0004 没有指向新条款的 superseded 标记，SPEC-0025 的 `supersedes` 仍为空。读者无法从单份 active Spec 得到唯一当前行为。

## 决策

1. **每个 domain/capability 只有一个 canonical spec**，作为长期行为权威（例如 seckill = SPEC-0004，payment = SPEC-0002）。`specs/<id>/spec.md` 中新建的 feature/change packet 是本次 change 的 delta/历史记录，不与 canonical spec 并列为第二份长期权威。
2. **修改已有行为的 change 必须以 canonical spec 为起点**：明示受影响的 canonical spec 和条款/AC，clarify/plan/implement 都针对该基线；不能只在新建目录里写一套新行为而让旧 canonical spec 继续声称相反规则。
3. **Release 时执行 delta merge**：把批准后的行为/AC 合入 canonical spec；被替换的旧条款或 AC 标为 `historical`，并写 `superseded by <spec/AC>`（保留旧原文和旧状态为历史，不删除）。新 change packet 的 frontmatter 写 `supersedes`，被部分替代的 canonical spec 写明确指针；`specs/README.md` 的权威映射同步更新。
4. **保留 change packet 作为可审计历史**，但 plan/tasks 仍是该 change 的派生品；不把多个 feature spec 都当成当前行为真相。partial supersede 也必须显式关联（不能只写在新 spec 的 Release record）。
5. **不新增自动 gate**：由 reviewer/human 在规范 review 和 Release 时检查 canonical merge、旧条款 historical 标记、索引与 `supersedes` 链接。官方四模型的最终选择是本仓明确约定（domain Living Spec + change packet/delta merge）；若改用 flow-forward 等模型，须人类书面决定并更新 spec-guide，不能静默变化。

## 立即修正（本次）

- SPEC-0004 升至 v1.1.0：将 SPEC-0025 的对账行为合入 §3.4，将 SECK-AC-1..9（含已验证状态/check refs/审查者）合入 §4.1；AC-SECK-11 标为 `historical`（保留原文），§2/§3.4/§4.1/§8/§9/§10/§11 的旧“不自动修”陈述与过期 known gaps 同步修正。
- SPEC-0025 的 `supersedes: ["SPEC-0004 AC-SECK-11"]`；保留 SPEC-0025 为 change packet/历史；specs/README.md 把 SPEC-0004 登记为 seckill canonical 并记录 partial merge。
- [spec-guide.md](../guides/spec-guide.md) §2/§3/§6 与 preset spec template 记录此规则；不新建 workflow 或脚本。

## 后果

- 查找行为先看 domain canonical spec；看演变看 change packet 的 delta、Release record 与 superseded 指针。
- 减少 feature spec 碎片与相互矛盾，但增加一次 Release 时的规范归并工作；归并质量由 reviewer/human 判断。
- 旧 Spec/历史证据不改写；部分替代必须有链接。

## Release record

| 项 | 值 |
|---|---|
| release_id | `GOV-SPEC-AUTHORITY-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | domain-canonical Living Spec + change packet/delta merge；修订 spec-guide/AGENTS/template/specs index；SPEC-0004 v1.1.0 为 seckill canonical，合入 SPEC-0025 的 SECK-AC-1..9 且 AC-SECK-11 标 historical |
| verification | 独立治理复审 `review-spec-authority` PASS（3 blockers 关闭）；`python3 scripts/governance_check.py --base fe5bb4b` PASS；`git diff --check` clean；无产品代码/行为变更 |
| known_limitation | 规则不新增自动 gate，canonical 归并与 `supersedes` 链接仍靠 reviewer/human 在 review/Release 时检查；社区扩展未安装；SPEC-0004 旧研究笔记中的历史 discovery 措辞不擅改 |
| rollback | 若需改变模型，由人类决定并以新 ADR supersede 0046 并更新 spec-guide；已合并进 SPEC-0004 的产品行为不得随规则回退。 |
