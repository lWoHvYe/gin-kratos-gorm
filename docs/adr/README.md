# ADR / addendum index

> **记录索引，非现行政策。** 现行政策以 [宪法](../../.specify/memory/constitution.md) 和 [AGENTS](../../AGENTS.md) 为准。
> 当前树保留的 ADR 及状态见下表；历史/草稿 ADR 已移出，历史正文见 git（`git show 565c8ec:<path>`）。

## ADR-0007 current set（人工索引）

> ADR-0007 历史 addenda 已移出当前树；当前只保留以下 4 个。

| File | 当前作用 |
|---|---|
| [`0007-payment-settlement-admission.md`](0007-payment-settlement-admission.md) | 主文件 Rev 2.3（已合并 Rev 1.0/Amendment 1/旧 addenda） |
| [`0007-amd1-addendum-ac50-nowaybill.md`](0007-amd1-addendum-ac50-nowaybill.md) | AC-50 `REVIEW_REQUIRED` 复核裁决（accepted 2026-11-26） |
| [`0007-amd1-addendum-ops-manual.md`](0007-amd1-addendum-ops-manual.md) | NOWB 人工处置 / AC-62 释放两步模型（accepted 2026-11-29） |
| [`0007-amd1-addendum-r0.4-c04-release.md`](0007-amd1-addendum-r0.4-c04-release.md) | R0.4 C-04 Release / Schema Ruling（accepted 2026-11-26） |

> 当前行为/AC/INV 以 active SPEC-0002/0015/0016 与当前代码/测试为准；ADR 是决策记录。

## Current

| File | Title | Status (source) |
|---|---|---|
| [`0001-internal-trust.md`](0001-internal-trust.md) | ADR 0001: internal service trust model | accepted (2026-11) |
| [`0002-cross-warehouse-split-orders.md`](0002-cross-warehouse-split-orders.md) | ADR 0002: cross-warehouse split orders (warehouse mode C) | Accepted 2026-11-21; phase 1 (schema/backfill/single-group shadow) and phase 2a (read-only allocator + checkout shadow) and pha… |
| [`0003-c-production-rollout.md`](0003-c-production-rollout.md) | ADR 0003: Production rollout and rollback for cross-warehouse orders | accepted; migration-runner hardening implemented |
| [`0004-p3-0-contract-and-production-scope.md`](0004-p3-0-contract-and-production-scope.md) | ADR 0004: P3-0 contract gate and production backup scope | accepted |
| [`0005-fulfillment-quantity-split.md`](0005-fulfillment-quantity-split.md) | ADR 0005: 多仓按数量拆行、选仓优先级与承运商签收 | **accepted**（甲方 2026-11-22 批准；Developer 可开工）；**Amendment 3 accepted（2026-11-28）** |
| [`0007-amd1-addendum-ac50-nowaybill.md`](0007-amd1-addendum-ac50-nowaybill.md) | ADR-0007 Amendment 1 Addendum — AC-50-FIX-01：`CancelIfCreated` 的“无运单行”additive 结果与 `REVIEW_REQUIRED` 复核裁决 | **ACCEPTED（2026-11-26，human C-5；QC R9 READY）**（0.6 errata 已 `ADR_APPROVED`；不代表 merge/Release/AC-VERIFIED；实现仍需人类 merge/Release） |
| [`0007-amd1-addendum-ops-manual.md`](0007-amd1-addendum-ops-manual.md) | ADR-0007 Amendment 1 Addendum — NOWB 人工处置（终态①/②）与 AC-62 释放的两步模型 | **ACCEPTED 1.0（2026-11-29，human；独立审查 `reviewer-pay-ops-manual-02` PASS）**；**errata 1.1（`PAY-OPS-MANUAL-02` 实现/证据）：§3 载体预检先于任何 O… |
| [`0007-amd1-addendum-r0.4-c04-release.md`](0007-amd1-addendum-r0.4-c04-release.md) | ADR-0007 Amendment 1 Addendum — R0.4 C-04 Release / Schema Ruling | **ACCEPTED（2026-11-26，human accepted；9 MINOR as TODO）**；设计已接受，不代表实现 PASS / merge / Release PASS / AC-VERIFIED |
| [`0007-payment-settlement-admission.md`](0007-payment-settlement-admission.md) | ADR 0007: 支付结算与履约准入（P0-A / P0-B） | **accepted（Revision 2.3）**——Rev 2.2 的增量：修复 N5 配置错误——`SETTLE_RELEASE_APPROVAL_ID` 非空但未请求 `settled` 时 **启动失败（非零退出）**，不得默认 `paid`；… |
| [`0010-legacy-refund-seq-autonomous.md`](0010-legacy-refund-seq-autonomous.md) | ADR-0010: legacy refund sequence 独立提交（PAY-SETTLE-01 T2.6） | **Accepted**（2026-11-27 人类裁决 A；reviewer PASS） |
| [`0011-legacy-24h-release-ack.md`](0011-legacy-24h-release-ack.md) | ADR-0011: legacy 24h release source + release 完成回执（T5 / AC-63） | **Accepted**（2026-11-27 人类裁决 A；reviewer 复审待） |
| [`0012-spec-single-layout.md`](0012-spec-single-layout.md) | ADR-0012: Spec 单布局迁移 | **Accepted**（2026-11-28 人类批准） |
| [`0014-dispute-resolved-group-scope.md`](0014-dispute-resolved-group-scope.md) | ADR-0014：`shipment.dispute_resolved` 增加组范围（争议退款按组归属） | **Accepted（2026-11-30 人类批准；契约审查 round 4 PASS）** |
| [`0016-thin-core-governance.md`](0016-thin-core-governance.md) | 0016 — Thin-core governance | Accepted 2026-12-02 |
| [`0017-seckill-admission-queue.md`](0017-seckill-admission-queue.md) | 0017 — Seckill admission, mirror, and order queue | Accepted 2026-12-02（backfill 回填，人类按建议确认） |
| [`0018-catalog-single-warehouse-projection.md`](0018-catalog-single-warehouse-projection.md) | 0018 — Catalog single-warehouse stock projection and cursor contract | Accepted 2026-12-02（backfill 回填，人类按建议确认） |
| [`0019-ai-hitl-tool-safety.md`](0019-ai-hitl-tool-safety.md) | 0019 — AI tool safety and HITL write boundary | Accepted 2026-12-03（backfill；human approved） |
| [`0020-ai-chat-orchestration.md`](0020-ai-chat-orchestration.md) | 0020 — AI chat orchestration and failure isolation | Accepted 2026-12-03（backfill；human approved） |
| [`0021-ai-rag-versioned-index.md`](0021-ai-rag-versioned-index.md) | 0021 — AI RAG versioned index, builder, and follower | Accepted 2026-12-03（backfill；human approved） |
| [`0022-ai-provider-runtime.md`](0022-ai-provider-runtime.md) | 0022 — AI provider runtime, limits, and usage | Accepted 2026-12-03（backfill；human approved） |
| [`0023-ai-ops-brief.md`](0023-ai-ops-brief.md) | 0023 — AI ops brief determinism and webhook delivery | Accepted 2026-12-03（backfill；human approved） |
| [`0024-ai-knowledge-surfaces.md`](0024-ai-knowledge-surfaces.md) | 0024 — AI knowledge, policy, preferences, and feedback surfaces | Accepted 2026-12-03（backfill；human approved） |
| [`0026-refund-orchestrator-single-writer.md`](0026-refund-orchestrator-single-writer.md) | ADR-0026 — 统一退款编排：Order 单一写者 + Payment 纯执行器 | **ACCEPTED 1.0（2026-12-03 human；R3 契约 B SCOPED-PASS）** |
| [`0027-pricing-quote-authority.md`](0027-pricing-quote-authority.md) | ADR-0027 — Pricing：Quote 权威、Coupon/Promotion 状态与清理 | **ACCEPTED 1.0（2026-12-03 human；R3 契约 B SCOPED-PASS）** |
| [`0030-governance-delivery-contract.md`](0030-governance-delivery-contract.md) | 0030 — Governance v7: delivery contract, WIP=1, timebox, non-author audit | ACCEPTED 2026-12-04（R3 SCOPED-PASS；human approved） |
| [`0031-governance-health-01c.md`](0031-governance-health-01c.md) | 0031 — Governance health: Spec template, release_status removal, G0 dormant, R3 independence | **ACCEPTED 2026-12-11（human approved；B PASS at 02abd3a；09ff535 non-blocking）** |
| [`0032-settlement-manual-replay.md`](0032-settlement-manual-replay.md) | ADR-0032: Payment settlement task manual replay | accepted |
| [`0033-refund-task-manual-replay.md`](0033-refund-task-manual-replay.md) | ADR-0033: Refund task permanent-failure manual replay | accepted (human 2026-12-12 A′: amend ADR-0007 D4 for automatic failure only) |
| [`0034-ac61-completion-scope.md`](0034-ac61-completion-scope.md) | ADR-0034: AC-61 completion scope | accepted（2026-12-12 human；TCC spike + UAT replay） |
| [`0035-identity-service-auth.md`](0035-identity-service-auth.md) | ADR-0035（draft）— Identity service authentication | accepted for implementation（human 2026-12-13）；code/chart implemented；contract B pending |
| [`0036-governance-health-02-context-budget.md`](0036-governance-health-02-context-budget.md) | 0036 — Governance health: referenced context budget, flow split, task book/Clarify | **ACCEPTED 2026-12-14（human approved；GOV-HEALTH-02 B PASS at 73320a7；ADR 记录经 GOV-SKILL-01 B 复核 PASS at 6910594）** |
| [`0037-skill-policy.md`](0037-skill-policy.md) | 0037 — Agent skill policy：先治理、再试点；不整包引入 Superpowers | **ACCEPTED 2026-12-14（human approved；B PASS at 6910594；未安装任何 skill）** |
| [`0038-gov-sdd-01-02-03.md`](0038-gov-sdd-01-02-03.md) | 0038 — GOV-SDD-01/02/03：R3 tasks / Clarify / AGENTS router（补记 ADR + Release） | **ACCEPTED 2026-12-12（human direct landing；B SCOPED-PASS/PASS，见 §4；late ADR/Release 记录 2026-12-14）** |
| [`0039-governance-health-04.md`](0039-governance-health-04.md) | 0039 — GOV-HEALTH-04：合并 R3 文件、角色预算降级、ADR/Release 前移（决策 3 操作条款已由 ADR-0045 有意移除） | **ACCEPTED 2026-12-15（human approved 2/3/4；B PASS at 986c72f）** |
| [`0040-governance-health-05.md`](0040-governance-health-05.md) | 0040 — GOV-HEALTH-05：核心地图、记录索引、规则准入与退场（决策 3 操作条款已由 ADR-0045 有意移除） | **ACCEPTED 2026-12-15（human approved；B PASS at 0090502）** |
| [`0041-speckit-author-workbench.md`](0041-speckit-author-workbench.md) | 0041 — Spec Kit 作者工作台：标准布局、可提交产物、workflow 内同模型独立 B | **ACCEPTED 2026-12-19（human approved；B PASS at d0fae77）** |
| [`0042-inv44-multi-group-release.md`](0042-inv44-multi-group-release.md) | 0042 — INV-44 多组订单组级库存释放（ACCEPTED） | **ACCEPTED 2026-12-19（human 批准；contract B 重开轮 PASS at 8d75879）** |
| [`0043-gov-speckit-pilot-hardening.md`](0043-gov-speckit-pilot-hardening.md) | 0043 — GOV-SPECKIT-FLOW-02：Clarify 确认、前置自查与范围检查（`author_preventable` 停止条件已由 ADR-0045 有意退役） | **ACCEPTED 2026-12-20（B SCOPED-PASS at a37861e；human accepted；Release R1）** |
| [`0044-seckill-reconcile-repair.md`](0044-seckill-reconcile-repair.md) | 0044 — Seckill S4 自动对账与安全修复（ACCEPTED） | **ACCEPTED 2026-12-20（human approved Spec+ADR）** |
| [`0045-governance-speckit-realign.md`](0045-governance-speckit-realign.md) | 0045 — GOV-SPECKIT-REALIGN-01：回到 Spec Kit 原生流程、收缩自建 SDD 层 | **ACCEPTED 2026-12-20；独立复核 PASS at c68e9b3；Release GOV-SPECKIT-REALIGN-01-R1** |
| [`0046-spec-authority-delta-merge.md`](0046-spec-authority-delta-merge.md) | 0046 — Spec 权威：domain-canonical Living Spec + change packet | **ACCEPTED 2026-12-20（human approved；Release GOV-SPEC-AUTHORITY-01-R1）** |
| [`0047-spec-delta-history-check.md`](0047-spec-delta-history-check.md) | 0047 — Spec delta / AC 历史状态的结构化最小约定 | **ACCEPTED 2026-12-20（human approved；Release GOV-SPEC-AUTHORITY-02-R1）** |
| [`0048-inventory-allocation-as-is-amendment.md`](0048-inventory-allocation-as-is-amendment.md) | 0048 — Inventory `AllocateOrder`：以代码为准修正 ADR-0005 §5.2 的分配语义 | **ACCEPTED 2026-12-20（human approved；Release INVENTORY-CANONICAL-FIX-01-R1）** |
| [`0049-inventory-replay-warehouse.md`](0049-inventory-replay-warehouse.md) | 0049 — Inventory operation Replay 的仓粒度选择 | **ACCEPTED 2026-12-20（human approved；Release INV-REPLAY-WAREHOUSE-01-R1）** |
| [`0050-ai-turn-action-protocol.md`](0050-ai-turn-action-protocol.md) | 0050 — AI Turn / turn-scoped Action 协议 v1 | **ACCEPTED 2026-12-20（human approved Spec+ADR；Release `AI-TURN-ACTION-01-R1`）** |
| [`0051-bug-extension-high-risk-closeout.md`](0051-bug-extension-high-risk-closeout.md) | 0051 — 高风险缺陷 bug extension 预审、本地产物与 AC 收尾 | **ACCEPTED 2026-12-27（human approved；Release 待人类）** |
| [`0052-seckill-qualification-recovery.md`](0052-seckill-qualification-recovery.md) | 0052 — Seckill 资格订单归属与恢复协议 | **ACCEPTED 2026-12-29（human approved；Release 待人类）** |
| [`0053-seckill-per-user-limit-contract.md`](0053-seckill-per-user-limit-contract.md) | 0053 — Seckill per_user_limit 单件合同 | **ACCEPTED 2026-12-30（human approved Spec+ADR and high-risk；Release `SECKILL-PER-USER-LIMIT-01-R1`；target audit waived by human）** |
| [`0054-payment-production-provider-gate.md`](0054-payment-production-provider-gate.md) | 0054 — 支付生产模式：无真实 Provider 时非 dev fail-fast | **ACCEPTED 2026-12-30（human approved SPEC-0037+ADR-0054+high-risk；Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`；merged 2026-12-30）** |
| [`0055-ac-verification-governance.md`](0055-ac-verification-governance.md) | 0055 — AC 回归行为契约，验证责任回到 Tasks 与 Review | **ACCEPTED 2026-12-31（human 批准；替代 ADR-0031/0045/0046/0047/0051 的 AC 验证台账部分；旧 Spec 验证表已清理）** |
| [`0056-ai-context-session-binding.md`](0056-ai-context-session-binding.md) | 0056 — AI Chat 上下文会话绑定与历史隔离 | **ACCEPTED 2026-12-31；v1.1.0 B1 修订 2027-01-01；2027-01-01 由 mall-ai ADR-0002 supersede（AI-CSB-01..06 去向/SPEC-0007 §4.1/§9 同步；本行保留历史与回链；PRE-REVIEW 复审/实现未完成）** |

## 当前治理决策（人工提示）

- 治理 v7 基础：ADR-0016、ADR-0030
- GOV-HEALTH 系列：ADR-0031、ADR-0036、ADR-0039、ADR-0040
- GOV-SDD 补记：ADR-0038
- skill policy：ADR-0037
- Spec Kit 原生流程回归：ADR-0045（supersede ADR-0041 部分决策与 ADR-0043 的过程校验决策；测试真实性规则保留）；其 [2026-12-29 Addendum](0045-governance-speckit-realign.md#addendum2026-12-29) 记录 ADR-0039 决策 3、ADR-0040 决策 3 的操作条款，以及 ADR-0043 的 `author_preventable` 停止条件与诊断字段系有意退役，不恢复。
- AC 验证治理：ADR-0055（ACCEPTED 2026-12-31；AC 只定义行为，验证由 Tasks/Review 承担；旧 Spec 的 AC 验证表已清理，保留行为、known gaps 与三列 supersession 映射）。
