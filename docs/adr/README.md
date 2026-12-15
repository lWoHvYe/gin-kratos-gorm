# ADR / addendum index

> **记录索引，非现行政策。** 现行政策以 [宪法](../../.specify/memory/constitution.md) 和 [AGENTS](../../AGENTS.md) 为准。
> 共 60 个 `docs/adr/0*.md` 文件；状态从各文件首部 `Status`/`状态`/`release_status` 行推导；混合状态以 ADR 原文为准。
> `current` 仅表示源状态以 accepted 开头且未标 superseded/withdrawn；历史/draft/withdrawn 不作为当前依据。非决策记录（如 plan review/handoff/review）列在 unclassified，即使有状态行也不自动视为 ADR 决策。

## ADR-0007 current set（人工索引）

> ADR-0007 共 21 个文件；**当前有效集只有以下 4 个**。其余 17 个是已并入/已撤回/DRAFT/历史影响分析，不作为当前依据。

| File | 当前作用 |
|---|---|
| [`0007-payment-settlement-admission.md`](0007-payment-settlement-admission.md) | 主文件 Rev 2.3（已合并 Rev 1.0/Amendment 1/旧 addenda） |
| [`0007-amd1-addendum-ac50-nowaybill.md`](0007-amd1-addendum-ac50-nowaybill.md) | AC-50 `REVIEW_REQUIRED` 复核裁决（accepted 2026-11-26） |
| [`0007-amd1-addendum-ops-manual.md`](0007-amd1-addendum-ops-manual.md) | NOWB 人工处置 / AC-62 释放两步模型（accepted 2026-11-29） |
| [`0007-amd1-addendum-r0.4-c04-release.md`](0007-amd1-addendum-r0.4-c04-release.md) | R0.4 C-04 Release / Schema Ruling（accepted 2026-11-26） |

> 这 4 个是决策记录，不是当前实现手册；当前行为/AC/INV 以 active SPEC-0002/0015/0016 与当前代码/测试为准。其余 `0007*` 文件的历史正文保留在 git 与下方索引分组中。

## Current（源状态以 accepted 开头，未标 superseded/withdrawn）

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
| [`0039-governance-health-04.md`](0039-governance-health-04.md) | 0039 — GOV-HEALTH-04：合并 R3 文件、角色预算降级、ADR/Release 前移 | **ACCEPTED 2026-12-15（human approved 2/3/4；B PASS at 986c72f）** |
| [`0040-governance-health-05.md`](0040-governance-health-05.md) | 0040 — GOV-HEALTH-05：核心地图、记录索引、规则准入与退场 | **ACCEPTED 2026-12-15（human approved；B PASS at 0090502）** |

## Historical / superseded / withdrawn / rejected

| File | Title | Status (source) |
|---|---|---|
| [`0006-collab-gates.md`](0006-collab-gates.md) | ADR 0006: 协作闸门可执行化（G-1 所有权 / G-2 版本 / G-3 AC↔测试） | **superseded / retired（2026-11-25）**（原 accepted：Architect 方案；Developer 实现，Reviewer 跑 A1…A5。Agent 工具链已整体删除，见下方 Retirement） |
| [`0007-amd1-addendum-ops-replay.md`](0007-amd1-addendum-ops-replay.md) | ADR-0007 Amendment 1 Addendum — PAY-OPS-REPLAY-01：AC-61 人工重放 / AC-27-NOWB 人工处置（L2） | **WITHDRAWN（工具路线，未批准；2026-11-27 human C+A；不实施）**（历史设计保留；由 `0007-amd1-addendum-ops-manual.md` 取代；不代表 AC-VERIFIED / merge / Relea… |
| [`0007-amd1-addendum-r03-ac27-readmodel.md`](0007-amd1-addendum-r03-ac27-readmodel.md) | ADR-0007 Amendment 1 Addendum — R0.3-R1b：AC-27 读模型裁决（运单 CANCELLED / 释放可观察性 / pre-ship REFUNDING / SPEC 漂移） | **SUPERSEDED / WITHDRAWN（2026-11-27）**——不再作为实现依据，仅保留历史；R-2 撤回且未实现 |
| [`0007-amd1-addendum-t12-contract-rulings.md`](0007-amd1-addendum-t12-contract-rulings.md) | ADR-0007 Amendment 1 Addendum 2 — T1.2/T1.3 Contract Rulings | **superseded by ADR-0007 Rev 2.3 (2026-11-25)**——原 accepted（Director 2026-11-24 批准；T1.2 Contract Rulings Addendum）；裁决已并入 Rev 2.… |
| [`0007-amd1-addendum-t14a-contract-rulings.md`](0007-amd1-addendum-t14a-contract-rulings.md) | ADR-0007 Amendment 1 Addendum 3 — T1.4a Contract Rulings | **superseded by ADR-0007 Rev 2.3 (2026-11-25)**——原 accepted（Director 2026-11-24 批准；T1.4a Contract Rulings Addendum）；裁决已并入 Rev 2… |
| [`0007-amd1-addendum-t14b2-inv44-group.md`](0007-amd1-addendum-t14b2-inv44-group.md) | ADR-0007 Amendment 1 Addendum — T1.4b2 INV-44 Group Reservation Ruling | **superseded / withdrawn**（2026-11-25 人类接受简化；不再作为实现依据）；**未并入 ADR-0007 Rev 2.3 (2026-11-25)** |
| [`0007-amd1-addendum-t16-payment-cancel.md`](0007-amd1-addendum-t16-payment-cancel.md) | ADR-0007 Amendment 1 Addendum — T1.6 Payment-Level Cancel Design | **superseded by ADR-0007 Rev 2.3 (2026-11-25)**——原 accepted（2026-11-25；QC-28 READY）；设计已并入 Rev 2.3（§3.4.2/§3.7/§10/§13），本文件仅保留历史… |
| [`0007-amd1-addendum-zero-after-sale.md`](0007-amd1-addendum-zero-after-sale.md) | ADR-0007 Amendment 1 Addendum 1 — 零元售后事实落点 | **superseded by ADR-0007 Rev 2.3 (2026-11-25)**——原 accepted（Director 2026-11-24 批准；Addendum 1）；条款已并入 Rev 2.3（§5.2.5/§5.7/§8/§13… |
| [`0007-amd1-ops-replay-impact.md`](0007-amd1-ops-replay-impact.md) | PAY-OPS-REPLAY-01 — 运维重放/ NOWB 人工处置 影响分析（WITHDRAWN） | **WITHDRAWN（工具路线，未批准；2026-11-27 human C+A；不实施）**；历史影响分析保留，由 `0007-amd1-addendum-ops-manual.md` 取代 |
| [`0007-amd1-refundbatch-c04-draft.md`](0007-amd1-refundbatch-c04-draft.md) | C-04 — Payment.RefundBatch（T1.4b1-R） | **accepted**（Director 2026-11-24 批准；C-04 RefundBatch）——**superseded by ADR-0007 Rev 2.3 (2026-11-25)**：规范内容已并入 Rev 2.3 §0.7/§5.… |
| [`0007-amd1-refundbatch-c04-rulings.md`](0007-amd1-refundbatch-c04-rulings.md) | ADR-0007 Amendment 1 Addendum 5 — RefundBatch C-04 语义裁决 | **superseded by ADR-0007 Rev 2.3 (2026-11-25)**——原 DRAFT；C-04 RefundBatch 已经 Director **accepted（2026-11-24）**，R-1…R-6 已并入 Rev … |
| [`0007-payment-settlement-admission-amd1.md`](0007-payment-settlement-admission-amd1.md) | ADR 0007 Amendment 1 — 准入后生命周期、历史支付解析、TCC Σ 预检与 `order.settled` 影子 | **superseded by ADR-0007 Rev 2.3 (2026-11-25)**——原 accepted（Director 2026-11-24 批准；Amendment 1）；条款已逐条并入 Rev 2.3，本文件仅保留历史/审计证据，不… |
| [`0009-spec-kit-dual-layout.md`](0009-spec-kit-dual-layout.md) | ADR-0009: Spec Kit 双布局试点（SDD-STRUCT-ALIGN-01） | **Superseded by ADR-0012**（2026-11-28 单布局迁移） |
| [`0013-business-error-codes.md`](0013-business-error-codes.md) | ADR-0013: 业务错误码的 wire 承载（`reason` 新增字段，`code` 与 `ErrorInfo.Reason` 不变） | **Rejected / Withdrawn**（2026-11-29 人类决定 `ERRCODE-CLOSE-01`：放弃 wire 变更；保留为设计记录） |
| [`0025-payment-refund-ops-lock.md`](0025-payment-refund-ops-lock.md) | ADR-0025 — Payment 退款运维锁（PAY-OPS-LOCK-01） | **Superseded by ADR-0026（2026-12-03）；不再实现** |
| [`0029-governance-v7-author-gate.md`](0029-governance-v7-author-gate.md) | ADR-0029 — 治理 v6.1：作者门、决策权与指标校准 | **SUPERSEDED（GOV-AB-MIN-01 2026-12-03；ADR-0030 2026-12-04）**：历史记录；v6.1 的 9 项门已被 v6.2 的 5 项门取代，v7 已删除作者门 |

## Draft / proposed

| File | Title | Status (source) |
|---|---|---|
| [`0007-amd1-ac50-impact-analysis.md`](0007-amd1-ac50-impact-analysis.md) | ADR-0007 Amd1 — AC-50-FIX-01 Technical Impact Analysis（DRAFT） | **DRAFT 0.4 — pending QC（QC round 9；ERRATA to 0.3）**（不构成实现依据；不代表 AC-VERIFIED / merge / Release PASS） |
| [`0007-amd1-addendum-legacy-release.md`](0007-amd1-addendum-legacy-release.md) | ADR-0007 Amendment 1 Addendum — PAY-SETTLE-01 T2.4 legacy `COMPENSATING` release source 裁决 | **DRAFT 0.1 — pending QC / human**（未批准；不构成实现依据） |
| [`0007-amd1-addendum-t14b1-payment-sigma.md`](0007-amd1-addendum-t14b1-payment-sigma.md) | ADR-0007 Amendment 1 Addendum 4 — T1.4b1 Payment Σ / 外部退款竞态裁决 | **DRAFT — 未批准、未生效；不批准 T1.4b1 实现**；**未并入 ADR-0007 Rev 2.3 (2026-11-25)** |
| [`0007-amd1-legacy-release-impact.md`](0007-amd1-legacy-release-impact.md) | PAY-SETTLE-01 T2.4 legacy release — 影响分析（DRAFT 0.1） | **DRAFT 0.1 — pending QC / human**；不构成实现依据 |
| [`0015-refund-ops-tool.md`](0015-refund-ops-tool.md) | ADR-0015 — 退款复核/释放的受控运维工具（refund-ops，v0.4） | **Proposed 0.4（第三轮；R3 reset 2/2 FAIL 后重写）** |
| [`0028-refund-case-api-allocation.md`](0028-refund-case-api-allocation.md) | ADR-0028 — RefundCase gRPC API 与 Order allocation planner | **Proposed（R3 契约 amendment）** |

## Unclassified / other records（非决策状态或未识别）

| File | Title | Status (source) |
|---|---|---|
| [`0007-amd1-ac50-plan-review.md`](0007-amd1-ac50-plan-review.md) | ADR-0007 AC-50 Addendum — Plan Review（L2-P1，Architect） | **PLAN REVIEW — READY (conditional on I-1..I-6 before P5)** |
| [`0007-payment-settlement-admission-amd1-c04-c05-handoff.md`](0007-payment-settlement-admission-amd1-c04-c05-handoff.md) | C-04 / C-05 Contract Handoff — PAY-SETTLE-01 (ADR-0007 Amendment 1) | **handoff（契约输入清单）— 非 C-04/C-05 批准、非实现依据**；**未并入 ADR-0007 Rev 2.1 (2026-11-25)** |
| [`0014-dispute-resolved-group-scope.review.md`](0014-dispute-resolved-group-scope.review.md) | ADR-0014 契约审查（R3，Spec 阶段） | **NOT RELEASE**；契约 PASS 后仍需人类批准，ADR 状态才可转 Accepted |

## 当前治理决策（人工提示）

- 治理 v7 基础：ADR-0016、ADR-0030
- GOV-HEALTH 系列：ADR-0031、ADR-0036、ADR-0039、ADR-0040
- GOV-SDD 补记：ADR-0038
- skill policy：ADR-0037
