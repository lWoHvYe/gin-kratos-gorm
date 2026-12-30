# specs/ — active Spec index

一个 domain/capability 只有一份 canonical active Spec；SPEC-0025 等 change packet 是 change 记录，不是第二份长期权威。状态/版本以本索引为准；AC 状态以 canonical Spec 验收表为准；Release 记录在 Spec/ADR；旧 ledger 已退役。

> **Spec 权威（2026-12-20，ADR-0046）**：一个 domain/capability 一份 canonical spec（长期行为权威）；`specs/<id>/` 的新 feature spec 是 change packet/delta。修改已有 domain 行为必须从 canonical spec 起步，Release 时合并回 canonical 并把旧条款标 `historical / superseded by ...`；不能只在新 change 的 Release record 宣称替代。当前显式登记：**seckill canonical = SPEC-0004（v1.5.0，已合入 SPEC-0025 的 SECK-AC-1..9、SPEC-0033 的 SECK-REC-01..10、SPEC-0036 的 SECK-LIMIT-01..06、SPEC-0037 的生产支付启动门禁），SPEC-0025/SPEC-0033/SPEC-0036/SPEC-0037 是已合入的 change packet/历史记录**；**payment-core canonical = SPEC-0013（v1.2.0，已合入 SPEC-0037 的生产支付启动门禁）、gateway canonical = SPEC-0021（v1.2.0，已合入 SPEC-0037）**；**SPEC-0024 已于 2026-12-20 合入 SPEC-0018 §13、SPEC-0028 §3.4/§4 与 SPEC-0002 §3 INV-44（Order/Inventory AC 按 owner 分列），保留为 change packet/历史**；SPEC-0005..0011 等 backfill 模块 spec 继续作为各自 domain canonical 直到显式替代；**fulfillment canonical = SPEC-0030（v1.0.0，approved 2026-12-20，Release `FULFILLMENT-CANONICAL-01-R1`；20 AC 未验证）**。变更前三问见 [spec-guide §6](../docs/guides/spec-guide.md)。

| ID | Title | Status | Version | Authority path | Owner | Supersedes | ADR |
|---|---|---|---|---|---|---|---|
| SPEC-0001 | 多仓按数量拆行、选仓优先级与承运商签收 | historical (QC delta closed 2026-11-28) | 1.7 | [specs/0001-fulfillment-quantity-split/spec.md](0001-fulfillment-quantity-split/spec.md) | Product Owner | 无 | ADR-0005 |
| SPEC-0002 | 支付结算与履约准入 | approved | 1.13.3 | [specs/0002-payment-settlement-admission/spec.md](0002-payment-settlement-admission/spec.md) | Product Owner | 无 | ADR-0007 / Amd1 |
| SPEC-0024 | INV-44 多组订单组级库存释放 | approved change packet 1.0.0 (human 2026-12-19; contract B PASS; merged 2026-12-20) | 1.0.0 | [specs/0024-inv44-multi-group-release/spec.md](0024-inv44-multi-group-release/spec.md) | lead | 无 | ADR-0007 + ADR-0042（ACCEPTED） |
| SPEC-0025 | Seckill S4 自动对账与安全修复 | approved change packet 1.0.0 (human 2026-12-20; SECKILL-S4-RECONCILE-01; merged into SPEC-0004) | 1.0.0 | [specs/0025-seckill-reconcile-repair/spec.md](0025-seckill-reconcile-repair/spec.md) | lead | SPEC-0004 §3.4/AC-SECK-11（partial） | ADR-0017 + ADR-0044（ACCEPTED） + ADR-0046 |
| SPEC-0026 | Spec Kit 原生流程回归 | approved governance change 1.0.0 (GOV-SPECKIT-REALIGN-01; not product canonical) | 1.0.0 | [specs/0026-gov-speckit-realign/spec.md](0026-gov-speckit-realign/spec.md) | lead | 无 | ADR-0045 |
| SPEC-0027 | 告警规则 Firing Coverage 完整化 | approved change packet 1.0.0 (human 2026-12-20; ALERT-COVERAGE-01-R1; merge pending) | 1.0.0 | [specs/0027-alert-firing-coverage/spec.md](0027-alert-firing-coverage/spec.md) | lead | 无 | 无 ADR |
| SPEC-0031 | 库存操作 Replay 的仓粒度选择 | approved change packet 1.0.0 (human 2026-12-20; INV-REPLAY-WAREHOUSE-01-R1; merged 2026-12-20) | 1.0.0 | [specs/0031-inventory-replay-warehouse/spec.md](0031-inventory-replay-warehouse/spec.md) | lead | SPEC-0028 INV-AC-08 | ADR-0049（ACCEPTED） |
| SPEC-0032 | AI Turn 与 turn-scoped Action 协议（P3-1 v1） | approved change packet 1.0.0 (human 2026-12-20; AI-TURN-ACTION-01-R1; merged 2026-12-20) | 1.0.0 | [specs/0032-ai-turn-action-protocol/spec.md](0032-ai-turn-action-protocol/spec.md) | lead | SPEC-0007 AC-AIC-10 | ADR-0050（ACCEPTED） |
| SPEC-0033 | Seckill 资格与订单归属恢复协议 | approved change packet 1.0.0 (human 2026-12-29; SECKILL-ORDER-RECOVERY-01-R1; merged 2026-12-30; target audit waived by human) | 1.0.0 | [specs/0033-seckill-qualification-recovery/spec.md](0033-seckill-qualification-recovery/spec.md) | lead | SPEC-0004 §3.3/§3.4 + SECK-REC-01..10；SPEC-0028 §3.3/INV-AC-11 | ADR-0052（ACCEPTED） |
| SPEC-0034 | AI Ops Brief 的取消与退款异常解释 | approved change packet 1.0.0 (human 2026-12-29; AI-OPS-EXPLAIN-01-R1; merged 2026-12-29) | 1.0.0 | [specs/0034-ai-ops-brief-anomaly-explanations/spec.md](0034-ai-ops-brief-anomaly-explanations/spec.md) | lead | 无 | 无新增（ADR-0023） |
| SPEC-0035 | 客户订单与售后上下文助手 | approved change packet 1.0.0 (human 2026-12-29; AI-CONTEXT-ASSIST-01-R1; merged 2026-12-30; live model/UAT as known limitation) | 1.0.0 | [specs/0035-order-context-assistant/spec.md](0035-order-context-assistant/spec.md) | lead | 无 | 无新增（ADR-0020 + ADR-0001） |
| SPEC-0036 | Seckill per_user_limit 单件合同 | approved change packet 1.0.0 (human 2026-12-30; Release SECKILL-PER-USER-LIMIT-01-R1; merged 2026-12-30; target audit waived by human) | 1.0.0 | [specs/0036-seckill-per-user-limit/spec.md](0036-seckill-per-user-limit/spec.md) | lead | SPEC-0004 §3.1/AC-SECK-06/13/§9 Gap1（merged 2026-12-30） | ADR-0053（ACCEPTED） |
| SPEC-0037 | 支付通道生产校验：非 dev mock 禁用与启动 fail-fast | approved change packet 1.0.0 (human 2026-12-30; Release PAYMENT-CHANNEL-PROD-VALIDATION-01-R1; merged 2026-12-30) | 1.0.0 | [specs/0037-payment-channel-production-validation/spec.md](0037-payment-channel-production-validation/spec.md) | lead | SPEC-0013 §2/§3.1/§7/§8/§9/§11；SPEC-0021 §2/§3/§5/§6；SPEC-0004 §3.3/§8/§9/§10/§11/§14（merged 2026-12-30） | ADR-0054（ACCEPTED） |

- `SPEC-0001` 为 historical reference（QC delta 已于 2026-11-28 复审并随 v1.6 关闭；v1.7 2026-11-29 只同步 §16.2 终态② 为两步）：行为/AC 定义保留；不再新增/改 AC；§17 表为历史状态，不作 current release evidence。
- `SPEC-0002` 为 active；AC 状态以本 Spec §15 为准。**2026-11-30 `SPEC0002-AC-COVERAGE-RETIRE-01`：人类选择选项1；仅工具引用清理（`ac-coverage.tsv` → §15 + 台账），v1.13.1 approved（R2 PASS；人类 2026-11-30 批准）；不改 AC/INV/addendum/行为，作为 v1.13 冻结基线的引用修正例外。** **2026-11-29 `SPEC0002-CUT-01`：v1.13 冻结为最终基线，T5 只补证据（`EVIDENCE-READY`+`TEST-GAP`）；新范围进新 spec，不回填 0002**（见 [scope-cut.md](0002-payment-settlement-admission/history/scope-cut.md)）。v1.13（2026-11-29 批准）把人工放弃改为 NOWB abandon / AC-62 释放两步；AC-62/69/71 仍“有引用”；v1.12 引用同步不变。**v1.13.3（2026-12-20）只做 SPEC-0024 INV-44 多组 delta merge 的语义补充/指针，不改 §15 AC 状态。**
- `specs/sdd-struct-align-01` 为 historical，不进入本 index，不再作为当前证据。
- 新工作 `specs/<feature>/`：`spec.md`、`plan.md`、`tasks.md` 及 `research/data-model/contracts/quickstart/checklists` 是 Spec Kit 主体，提交并保留结构；AC 检查引用写各 Spec 验收表；evidence/review 放 `.tmp/review/<change_id>/`（不提交）。默认流程见 [spec-guide](../docs/guides/spec-guide.md)。
- legacy `docs/specs/` 重定向已删除；无 active Spec。
- 0001/0002 等历史 Spec 没有 `plan.md` 是既有事实，不是布局例外；不为了跑脚本补造 legacy plan。进行中/历史的 change-level plan/tasks 已迁入所属 Spec 或归档；历史迁移决定见 ADR-0041（原 proposal 见 git history）；`--paths-only` 只读取路径，`--require-spec` 只用于有 plan 的 Spec。

## Canonical inventory（2026-12-20，ADR-0046）

这个表是一次性盘点后的权威归属，不是重新批准旧 AC。`canonical` 是相应 capability 的唯一长期行为权威；`canonical（frozen）` 表示旧基线仍定义当前行为，但只能按原规则升版/解冻，不能静默改；`change packet` 是历史变更记录，不是第二份权威。无 canonical 的 capability 在下一个 touching change 前必须先建立 canonical。

| Capability | Canonical spec | 状态 | 备注 |
|---|---|---|---|
| payment-settlement-admission | [SPEC-0002](0002-payment-settlement-admission/spec.md) | canonical（frozen） | 业务准入/支付结算边界；v1.13.3（2026-12-20 合入 SPEC-0024 的 INV-44 多组语义/指针；§15 AC 状态除 2026-12-20 fulfillment-specific 7 条 historical 外未改）；refund 执行已由 0016 接管；**2026-12-20 fulfillment authority split（human）：fulfillment-specific 旧 AC（§15.1 AC-57/58/59、§15.2 AC-21/22/35/37）与 `SHIPMENT_CANCELLED` 条款已 historical/superseded by [SPEC-0030](0030-fulfillment/spec.md)；Order 侧权威/其余 AC 不变，整个 spec 未被替代。**仅**同一 capability 的修正**才谈解冻/升版；新 capability/新范围按原规则开新 canonical（在表中登记），不回填 0002 |
| seckill | [SPEC-0004](0004-seckill/spec.md) | canonical | v1.5.0（2026-12-30 Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`，合入 SPEC-0037 生产支付启动门禁；非 dev seckill 启动 fail-fast；旧实例需运维停排）；SPEC-0025 的 SECK-AC-1..9 已验证；旧 AC-SECK-11 historical；AC-SECK-08/09/10/12 historical → §4.3 SECK-REC-01..10；AC-SECK-06/13 historical → §4.4 SECK-LIMIT-01..06（01..05 已验证，06 有引用；release-target audit waived by human） |
| catalog | [SPEC-0005](0005-catalog/spec.md) | canonical | backfill baseline |
| inventory | [SPEC-0028](0028-inventory/spec.md) | canonical | approved v0.3.0（2026-12-30 Release `SECKILL-ORDER-RECOVERY-01-R1`）；G2/G3/G4 修复（G4 closed by SPEC-0031），G5 由 ADR-0048 修正；G7 closed（SPEC-0024 merge）；17 条 INV-AC 未验证 + 2 historical（INV-AC-08/13）+ 4 已验证 INV-AC（20..23）+ INV44-AC-3/4/6 已验证转录；INV-AC-11 disposition 有 refs 但整体仍未验证 |
| ai-tools-hitl | [SPEC-0006](0006-ai-tools-hitl/spec.md) | canonical | v1.1.0（2026-12-20 合入 SPEC-0032 turn-scoped action/Start 绑定/错误映射，AI-TA-05..12 的 action-facing 约束）；`domain: ai` 只是粗分类；这是独立 capability |
| ai-chat | [SPEC-0007](0007-ai-chat/spec.md) | canonical | v1.2.0（2026-12-30 合入 SPEC-0035 客户订单/售后上下文、AC-AIC-15..22；AC-AIC-18/20 已验证，其余有引用 live NOT RUN；旧 AC 未 supersede）；独立 capability |
| ai-rag | [SPEC-0008](0008-ai-rag/spec.md) | canonical | 独立 capability |
| ai-provider | [SPEC-0009](0009-ai-provider/spec.md) | canonical | 独立 capability |
| ai-ops-brief | [SPEC-0010](0010-ai-ops-brief/spec.md) | canonical | v1.1.0（2026-12-29 合入 SPEC-0034；AC-AIO-09..13 已验证；旧 AC 未 supersede） |
| ai-knowledge | [SPEC-0011](0011-ai-knowledge/spec.md) | canonical | 独立 capability |
| payment-core | [SPEC-0013](0013-payment-core/spec.md) | canonical | v1.2.0（2026-12-30 Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`，合入 SPEC-0037 生产支付启动门禁；PAYCHAN-01..05 已验证）；intent/callback/read/outbox；不含 refund execution |
| payment-settlement | [SPEC-0015](0015-payment-settlement/spec.md) | canonical | task/MarkPaid/TCC |
| refund-orchestrator | [SPEC-0016](0016-refund-orchestrator/spec.md) | canonical | 统一退款领域；0012/0014 已 historical |
| pricing | [SPEC-0017](0017-pricing/spec.md) | canonical | approved 1.0，代码待实现 |
| order-lifecycle | [SPEC-0018](0018-order-lifecycle/spec.md) | canonical | v1.2.0；order saga/过期/action policy；2026-12-20 合入 SPEC-0024 Order 侧 §13（INV44-AC-1/2/4/5） |
| identity | [SPEC-0019](0019-identity/spec.md) | canonical | backfill baseline |
| cart | [SPEC-0020](0020-cart/spec.md) | canonical | backfill baseline |
| gateway | [SPEC-0021](0021-gateway/spec.md) | canonical | v1.2.0（2026-12-30 合入 SPEC-0035 + SPEC-0037；optional AI chat context，user_id 仍来自 token；非 dev gateway 生产支付启动 fail-fast）；public BFF |
| admin | [SPEC-0022](0022-admin/spec.md) | canonical | admin BFF |
| aftersales | [SPEC-0023](0023-aftersales/spec.md) | canonical | after-sale lifecycle |
| fulfillment | [SPEC-0030](0030-fulfillment/spec.md) | canonical | approved v1.0.0（2026-12-20 human；Release `FULFILLMENT-CANONICAL-01-R1`，as-is）；20 条 FULFILL-AC 全部 `未验证`；SPEC-0002 的 7 条 fulfillment-specific 旧 AC 已 `historical`（映射见 SPEC-0030 §4.1）；known gaps（B1–B6/G3/G5/G9/G18 等）未关闭，owner lead / expiry 2026-12-31 |

### Change packets（不是 canonical）

| Spec | Canonical 目标 | Merge 状态 | 备注 |
|---|---|---|---|
| [SPEC-0024](0024-inv44-multi-group-release/spec.md) | SPEC-0002 §3 INV-44 + SPEC-0018 §13 + SPEC-0001 §16.2 gap + SPEC-0028 §3.4/§4 | **merged 2026-12-20** | 保留为 change packet/history；Release `INV-44-MULTI-01-R1`；INV44-AC-1/2/4/5 → SPEC-0018 §13，3/4/6 → SPEC-0028 §4（已验证转录自 reviewer-inv44-code-01 2026-12-19）；SPEC-0001 gap closed |
| [SPEC-0025](0025-seckill-reconcile-repair/spec.md) | SPEC-0004 | **merged 2026-12-20** | 保留为 change packet/history |
| [SPEC-0026](0026-gov-speckit-realign/spec.md) | — | n/a | 治理 change record（ADR-0045/0046），非产品 capability canonical |
| [SPEC-0027](0027-alert-firing-coverage/spec.md) | observability/alerts（无 canonical） | **pending** | owner lead / expiry 2026-12-31；下一个 alert change 前先建立 canonical；本文件先留为 change packet |
| [SPEC-0029](0029-inventory-canonical-fixes/spec.md) | SPEC-0028 | **merged 2026-12-20** | G2/G3/G4 修复 + G5；change record 保留 |
| [SPEC-0031](0031-inventory-replay-warehouse/spec.md) | SPEC-0028 | **merged 2026-12-20** | Release `INV-REPLAY-WAREHOUSE-01-R1`；`INV-AC-08` → `INV-AC-20..23`（4 条已验证）；change packet 保留 |
| [SPEC-0032](0032-ai-turn-action-protocol/spec.md) | SPEC-0007 + SPEC-0006 | **merged 2026-12-20** | Release `AI-TURN-ACTION-01-R1`；`AI-TA-01..12` 已验证；`AC-AIC-10` historical → `AI-TA-11`；admin Chat UI 随 change 记录保留 |
| [SPEC-0033](0033-seckill-qualification-recovery/spec.md) | SPEC-0004 §3.3/§3.4 + AC-SECK-08/09/10/12；SPEC-0028 §3.3/INV-AC-11 disposition | **merged 2026-12-30** | Release `SECKILL-ORDER-RECOVERY-01-R1`；CODE-REVIEW R2 PASS；human 2026-12-30 waived release-target audit；AC-SECK-08/09/10/12 historical → §4.3 SECK-REC-01..10（01..09 已验证，10 有引用）；INV-AC-11 disposition 有 refs、整体仍 未验证 |
| [SPEC-0034](0034-ai-ops-brief-anomaly-explanations/spec.md) | SPEC-0010 §3.1 / §4.1 | **merged 2026-12-29** | Release `AI-OPS-EXPLAIN-01-R1`；`AC-AIO-09..13` 已验证；旧 AC-AIO-01..08 未 supersede；admin-web status 查询随 change record 保留 |
| [SPEC-0035](0035-order-context-assistant/spec.md) | SPEC-0007 §3.1/§3.4/§4.3 + SPEC-0021 §4 | **merged 2026-12-30** | Release `AI-CONTEXT-ASSIST-01-R1`；AC-AIC-18/20 已验证，其余有引用（真实模型 live/UAT/第二客户 live NOT RUN）；F3 eval 断言与 session-reuse 由 human 接受为 follow-up；storefront UI 随 change record 保留 |
| [SPEC-0036](0036-seckill-per-user-limit/spec.md) | SPEC-0004 §3.1/AC-SECK-06/13/§9 Gap1 | **merged 2026-12-30** | Release `SECKILL-PER-USER-LIMIT-01-R1`；human 2026-12-30 approved Spec+ADR-0053+high-risk；R1 PRE-REVIEW FAIL closed，R2 PRE-REVIEW PASS；CODE-REVIEW PASS（`SECK-LIMIT-01..05` 已验证，`SECK-LIMIT-06` 有引用；reviewer-limit-code 2026-12-30）；human waived release-target audit；旧 AC-SECK-06/13 historical → §4.4；admin UI change record 保留在 SPEC-0036；无 schema/proto/event/migration |
| [SPEC-0037](0037-payment-channel-production-validation/spec.md) | SPEC-0013 payment production mode + SPEC-0021 gateway + SPEC-0004 seckill | **merged 2026-12-30** | Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`；human 2026-12-30 approved SPEC-0037+ADR-0054+high-risk（含生产阻断、旧实例需停排）；PRE-REVIEW R1 FAIL (2 blockers) → R2 PASS；CODE-REVIEW R1 FAIL (docs-only B1) → R2 PASS（reviewer-payment-codereview）；PAYCHAN-01..05 均已验证（AC-05 经 Release record/canonical merge post-Release 确认）；本 change 不接真实 SDK；非 dev payment/gateway/seckill 因无真实 provider fail-fast，dev mock 保留；无 schema/proto/event/migration；Release record 已写入 |

### 明确缺口 / historical

- **无当前 canonical**（下一个 touching change 必须先建立 canonical，不能让新 feature 再造第二份长期权威）：
  - observability/alerts：无 canonical Spec；`alerts.yml`/`docs/ops.md` 是现行运行契约，0027 是 change packet；下一 alert change 前建立 canonical 并承接该运行契约。
- historical/withdrawn：SPEC-0003（withdrawn）、SPEC-0012（superseded by 0016）、SPEC-0014（superseded by 0016）、`specs/sdd-struct-align-01`（historical）；这些不进入 canonical 归属。SPEC-0001 也只保留 historical reference（见上）。
- `domain: ai` 的 6 份 spec 不是同一份 canonical：按 capability 分为 ai-tools-hitl / ai-chat / ai-rag / ai-provider / ai-ops-brief / ai-knowledge；`domain` 字段是粗分类，不等于 authority。
- SPEC-0002 的 frozen 规则继续有效：同一 capability 的修正才解冻/升版；新 capability 开新 canonical 并登记。SPEC-0001 不再当 canonical 使用，不能按其历史 AC 表投票。

## Backfill pilot（approved v1.0.0）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0004 | seckill | approved v1.3.0（backfill + SPEC-0025 partial merge + 2026-12-30 SPEC-0033 recovery） | [specs/0004-seckill/spec.md](0004-seckill/spec.md) | lead |
| SPEC-0005 | catalog | approved v1.0.0（backfill） | [specs/0005-catalog/spec.md](0005-catalog/spec.md) | lead |
| SPEC-0006 | ai-tools-hitl | approved v1.0.0（backfill） | [specs/0006-ai-tools-hitl/spec.md](0006-ai-tools-hitl/spec.md) | lead |
| SPEC-0007 | ai-chat | approved v1.2.0（backfill + 2026-12-20 SPEC-0032 partial merge + 2026-12-30 SPEC-0035 context assistant partial merge） | [specs/0007-ai-chat/spec.md](0007-ai-chat/spec.md) | lead |
| SPEC-0008 | ai-rag | approved v1.0.0（backfill） | [specs/0008-ai-rag/spec.md](0008-ai-rag/spec.md) | lead |
| SPEC-0009 | ai-provider | approved v1.0.0（backfill） | [specs/0009-ai-provider/spec.md](0009-ai-provider/spec.md) | lead |
| SPEC-0010 | ai-ops-brief | approved v1.1.0（backfill + 2026-12-29 SPEC-0034 partial merge） | [specs/0010-ai-ops-brief/spec.md](0010-ai-ops-brief/spec.md) | lead |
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
| SPEC-0018 | order-lifecycle | approved v1.2.0（backfill addendum 2026-12-13；AC 有引用/未验证；2026-12-20 合入 SPEC-0024 Order 侧） | [specs/0018-order-lifecycle/spec.md](0018-order-lifecycle/spec.md) | lead |
| SPEC-0019 | identity | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0019-identity/spec.md](0019-identity/spec.md) | lead |
| SPEC-0020 | cart | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0020-cart/spec.md](0020-cart/spec.md) | lead |
| SPEC-0021 | gateway | approved 1.1.0（backfill + 2026-12-30 SPEC-0035 optional AI chat context partial merge） | [specs/0021-gateway/spec.md](0021-gateway/spec.md) | lead |
| SPEC-0022 | admin | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0022-admin/spec.md](0022-admin/spec.md) | lead |
| SPEC-0023 | aftersales | approved 1.0.0（backfill；human 2026-12-13；AC 保守） | [specs/0023-aftersales/spec.md](0023-aftersales/spec.md) | lead |
