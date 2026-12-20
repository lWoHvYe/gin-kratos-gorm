# specs/ — active Spec index

一个 domain/capability 只有一份 canonical active Spec；SPEC-0025 等 change packet 是 change 记录，不是第二份长期权威。状态/版本以本索引为准；AC 状态以 canonical Spec 验收表为准；Release 记录在 Spec/ADR；旧 ledger 已退役。

> **Spec 权威（2026-12-20，ADR-0046）**：一个 domain/capability 一份 canonical spec（长期行为权威）；`specs/<id>/` 的新 feature spec 是 change packet/delta。修改已有 domain 行为必须从 canonical spec 起步，Release 时合并回 canonical 并把旧条款标 `historical / superseded by ...`；不能只在新 change 的 Release record 宣称替代。当前显式登记：**seckill canonical = SPEC-0004（v1.1.0，已合入 SPEC-0025 的 SECK-AC-1..9），SPEC-0025 是已合入的 change packet/历史记录**；SPEC-0005..0011 等 backfill 模块 spec 继续作为各自 domain canonical 直到显式替代。变更前三问见 [spec-guide §6](../docs/guides/spec-guide.md)。

| ID | Title | Status | Version | Authority path | Owner | Supersedes | ADR |
|---|---|---|---|---|---|---|---|
| SPEC-0001 | 多仓按数量拆行、选仓优先级与承运商签收 | historical (QC delta closed 2026-11-28) | 1.7 | [specs/0001-fulfillment-quantity-split/spec.md](0001-fulfillment-quantity-split/spec.md) | Product Owner | 无 | ADR-0005 |
| SPEC-0002 | 支付结算与履约准入 | approved | 1.13.2 | [specs/0002-payment-settlement-admission/spec.md](0002-payment-settlement-admission/spec.md) | Product Owner | 无 | ADR-0007 / Amd1 |
| SPEC-0024 | INV-44 多组订单组级库存释放 | approved 1.0.0 (human 2026-12-19; contract B PASS) | 1.0.0 | [specs/0024-inv44-multi-group-release/spec.md](0024-inv44-multi-group-release/spec.md) | lead | 无 | ADR-0007 + ADR-0042（ACCEPTED） |
| SPEC-0025 | Seckill S4 自动对账与安全修复 | approved change packet 1.0.0 (human 2026-12-20; SECKILL-S4-RECONCILE-01; merged into SPEC-0004) | 1.0.0 | [specs/0025-seckill-reconcile-repair/spec.md](0025-seckill-reconcile-repair/spec.md) | lead | SPEC-0004 §3.4/AC-SECK-11（partial） | ADR-0017 + ADR-0044（ACCEPTED） + ADR-0046 |
| SPEC-0026 | Spec Kit 原生流程回归 | approved 1.0.0 (GOV-SPECKIT-REALIGN-01) | 1.0.0 | [specs/0026-gov-speckit-realign/spec.md](0026-gov-speckit-realign/spec.md) | lead | 无 | ADR-0045 |
| SPEC-0027 | 告警规则 Firing Coverage 完整化 | approved 1.0.0 (human 2026-12-20; ALERT-COVERAGE-01-R1) | 1.0.0 | [specs/0027-alert-firing-coverage/spec.md](0027-alert-firing-coverage/spec.md) | lead | 无 | 无 ADR |

- `SPEC-0001` 为 historical reference（QC delta 已于 2026-11-28 复审并随 v1.6 关闭；v1.7 2026-11-29 只同步 §16.2 终态② 为两步）：行为/AC 定义保留；不再新增/改 AC；§17 表为历史状态，不作 current release evidence。
- `SPEC-0002` 为 active；AC 状态以本 Spec §15 为准。**2026-11-30 `SPEC0002-AC-COVERAGE-RETIRE-01`：人类选择选项1；仅工具引用清理（`ac-coverage.tsv` → §15 + 台账），v1.13.1 approved（R2 PASS；人类 2026-11-30 批准）；不改 AC/INV/addendum/行为，作为 v1.13 冻结基线的引用修正例外。** **2026-11-29 `SPEC0002-CUT-01`：v1.13 冻结为最终基线，T5 只补证据（`EVIDENCE-READY`+`TEST-GAP`）；新范围进新 spec，不回填 0002**（见 [scope-cut.md](0002-payment-settlement-admission/history/scope-cut.md)）。v1.13（2026-11-29 批准）把人工放弃改为 NOWB abandon / AC-62 释放两步；AC-62/69/71 仍“有引用”；v1.12 引用同步不变。
- `specs/sdd-struct-align-01` 为 historical，不进入本 index，不再作为当前证据。
- 新工作 `specs/<feature>/`：`spec.md`、`plan.md`、`tasks.md` 及 `research/data-model/contracts/quickstart/checklists` 是 Spec Kit 主体，提交并保留结构；AC 检查引用写各 Spec 验收表；evidence/review 放 `.tmp/review/<change_id>/`（不提交）。默认流程见 [spec-guide](../docs/guides/spec-guide.md)。
- legacy `docs/specs/` 重定向已删除；无 active Spec。
- 0001/0002 等历史 Spec 没有 `plan.md` 是既有事实，不是布局例外；不为了跑脚本补造 legacy plan。进行中/历史的 change-level plan/tasks 已迁入所属 Spec 或归档；历史迁移决定见 ADR-0041（原 proposal 见 git history）；`--paths-only` 只读取路径，`--require-spec` 只用于有 plan 的 Spec。

## Backfill pilot（approved v1.0.0）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0004 | seckill | approved v1.1.0（backfill + 2026-12-20 SPEC-0025 partial merge） | [specs/0004-seckill/spec.md](0004-seckill/spec.md) | lead |
| SPEC-0005 | catalog | approved v1.0.0（backfill） | [specs/0005-catalog/spec.md](0005-catalog/spec.md) | lead |
| SPEC-0006 | ai-tools-hitl | approved v1.0.0（backfill） | [specs/0006-ai-tools-hitl/spec.md](0006-ai-tools-hitl/spec.md) | lead |
| SPEC-0007 | ai-chat | approved v1.0.0（backfill） | [specs/0007-ai-chat/spec.md](0007-ai-chat/spec.md) | lead |
| SPEC-0008 | ai-rag | approved v1.0.0（backfill） | [specs/0008-ai-rag/spec.md](0008-ai-rag/spec.md) | lead |
| SPEC-0009 | ai-provider | approved v1.0.0（backfill） | [specs/0009-ai-provider/spec.md](0009-ai-provider/spec.md) | lead |
| SPEC-0010 | ai-ops-brief | approved v1.0.0（backfill） | [specs/0010-ai-ops-brief/spec.md](0010-ai-ops-brief/spec.md) | lead |
| SPEC-0011 | ai-knowledge | approved v1.0.0（backfill） | [specs/0011-ai-knowledge/spec.md](0011-ai-knowledge/spec.md) | lead |

> 回填计划、已完成 Pilot 与下一批候选见 [docs/guides/spec-backfill.md](../docs/guides/spec-backfill.md) §2/§7.1；模块行为契约仍以本索引与各 Spec 为准。

## Payment refund-ops lock（Proposed）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0012 | payment-lock | historical (superseded by 0016/ADR-0026) | [specs/0012-payment-refund-ops-lock/spec.md](0012-payment-refund-ops-lock/spec.md) | lead |

## Module backfill（as-is）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0013 | payment-core | approved 1.1 (backfill addendum 2026-12-13); AC 有引用 (C1–C8) | [specs/0013-payment-core/spec.md](0013-payment-core/spec.md) | lead |
| SPEC-0014 | payment-refund | historical (superseded by 0016) | [specs/0014-payment-refund/spec.md](0014-payment-refund/spec.md) | lead |
| SPEC-0015 | payment-settlement | approved 1.1 (backfill addendum 2026-12-13); AC 有引用 (S1–S6) | [specs/0015-payment-settlement/spec.md](0015-payment-settlement/spec.md) | lead |

## Refund domain redesign（Proposed）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0016 | refund-orchestrator | approved 1.1 (REFUND-API-01 accepted 2026-12-13); AC 有引用/historical | [specs/0016-refund-orchestrator/spec.md](0016-refund-orchestrator/spec.md) | lead |

| SPEC-0017 | pricing | approved 1.0 (2026-12-03; code pending) | [specs/0017-pricing/spec.md](0017-pricing/spec.md) | lead |

## Order lifecycle backfill（as-is）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0018 | order-lifecycle | approved v1.1.0（backfill addendum 2026-12-13；AC 有引用/未验证） | [specs/0018-order-lifecycle/spec.md](0018-order-lifecycle/spec.md) | lead |
| SPEC-0019 | identity | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0019-identity/spec.md](0019-identity/spec.md) | lead |
| SPEC-0020 | cart | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0020-cart/spec.md](0020-cart/spec.md) | lead |
| SPEC-0021 | gateway | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0021-gateway/spec.md](0021-gateway/spec.md) | lead |
| SPEC-0022 | admin | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0022-admin/spec.md](0022-admin/spec.md) | lead |
| SPEC-0023 | aftersales | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0023-aftersales/spec.md](0023-aftersales/spec.md) | lead |
