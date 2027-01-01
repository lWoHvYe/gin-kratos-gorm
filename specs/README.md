# specs/ — active Spec index

一个 domain/capability 只有一份 canonical active Spec；SPEC-0025 等 change packet 是 change 记录，不是第二份长期权威。状态/版本以本索引为准；AC 行为以 canonical Spec 的 `AC | 验收标准` 表为准，验证判断由 Tasks/Review 承担；Release 记录在 Spec/ADR；旧 ledger 已退役。

> **2027-01-01 AI 域迁出（AI-2A P0 步骤 4）**：SPEC-0006..0011、SPEC-0032、SPEC-0038 的权威正文已迁入 **mall-ai** 仓 `specs/`；新增的 `ai-runtime` canonical v0（SPEC-0040，2027-01-01 Release `AI-RUNTIME-V2-01-R1`）亦在 mall-ai。本仓对应目录只保留指针占位文件，不再保留正文。本仓 `specs/README.md` 对已迁/新增条目只登记指针行；ADR 全部留本仓 `docs/adr/` 作历史，mall-ai `docs/adr/README.md` 重新起册并回链。
> **Spec 权威（2026-12-20，ADR-0046）：一个 domain/capability 一份 canonical spec（长期行为权威）；`specs/<id>/` 的新 feature spec 是 change packet/delta。修改已有 domain 行为必须从 canonical spec 起步，Release 时合并回 canonical 并保留旧条款原文并写 `superseded_by` 映射；不能只在新 change 的 Release record 宣称替代。当前显式登记：**seckill canonical = SPEC-0004（v1.5.0，已合入 SPEC-0025 的 SECK-AC-1..9、SPEC-0033 的 SECK-REC-01..10、SPEC-0036 的 SECK-LIMIT-01..06、SPEC-0037 的生产支付启动门禁），SPEC-0025/SPEC-0033/SPEC-0036/SPEC-0037 是已合入的 change packet/历史记录**；**payment-core canonical = SPEC-0013（v1.2.0，已合入 SPEC-0037 的生产支付启动门禁）、gateway canonical = SPEC-0021（v1.2.0，已合入 SPEC-0037）**；**SPEC-0024 已于 2026-12-20 合入 SPEC-0018 §13、SPEC-0028 §3.4/§4 与 SPEC-0002 §3 INV-44（Order/Inventory AC 按 owner 分列），保留为 change packet/历史**；SPEC-0005 等 backfill 模块 spec 继续作为各自 domain canonical 直到显式替代（SPEC-0006..0011 的 ai 域权威已于 2027-01-01 迁至 mall-ai，本仓只留指针）；**fulfillment canonical = SPEC-0030（v1.0.0，approved 2026-12-20，Release `FULFILLMENT-CANONICAL-01-R1`）**。变更前三问见 [spec-guide §6](../docs/guides/spec-guide.md)。

| ID | Title | Status | Version | Authority path | Owner | Supersedes | ADR |
|---|---|---|---|---|---|---|---|
| SPEC-0001 | 多仓按数量拆行、选仓优先级与承运商签收 | historical (QC delta closed 2026-11-28) | 1.7 | [specs/0001-fulfillment-quantity-split/spec.md](0001-fulfillment-quantity-split/spec.md) | Product Owner | 无 | ADR-0005 |
| SPEC-0002 | 支付结算与履约准入 | approved | 1.13.3 | [specs/0002-payment-settlement-admission/spec.md](0002-payment-settlement-admission/spec.md) | Product Owner | 无 | ADR-0007 / Amd1 |
| SPEC-0024 | INV-44 多组订单组级库存释放 | approved change packet 1.0.0 (human 2026-12-19; contract B PASS; merged 2026-12-20) | 1.0.0 | [specs/0024-inv44-multi-group-release/spec.md](0024-inv44-multi-group-release/spec.md) | lead | 无 | ADR-0007 + ADR-0042（ACCEPTED） |
| SPEC-0025 | Seckill S4 自动对账与安全修复 | approved change packet 1.0.0 (human 2026-12-20; SECKILL-S4-RECONCILE-01; merged into SPEC-0004) | 1.0.0 | [specs/0025-seckill-reconcile-repair/spec.md](0025-seckill-reconcile-repair/spec.md) | lead | SPEC-0004 §3.4/AC-SECK-11（partial） | ADR-0017 + ADR-0044（ACCEPTED） + ADR-0046 |
| SPEC-0026 | Spec Kit 原生流程回归 | approved governance change 1.0.0 (GOV-SPECKIT-REALIGN-01; not product canonical) | 1.0.0 | [specs/0026-gov-speckit-realign/spec.md](0026-gov-speckit-realign/spec.md) | lead | 无 | ADR-0045 |
| SPEC-0027 | 告警规则 Firing Coverage 完整化 | approved change packet 1.0.0 (human 2026-12-20; ALERT-COVERAGE-01-R1; merge pending) | 1.0.0 | [specs/0027-alert-firing-coverage/spec.md](0027-alert-firing-coverage/spec.md) | lead | 无 | 无 ADR |
| SPEC-0031 | 库存操作 Replay 的仓粒度选择 | approved change packet 1.0.0 (human 2026-12-20; INV-REPLAY-WAREHOUSE-01-R1; merged 2026-12-20) | 1.0.0 | [specs/0031-inventory-replay-warehouse/spec.md](0031-inventory-replay-warehouse/spec.md) | lead | SPEC-0028 INV-AC-08 | ADR-0049（ACCEPTED） |
| SPEC-0032 | AI Turn 与 turn-scoped Action 协议（P3-1 v1） | approved change packet 1.0.0 (human 2026-12-20; AI-TURN-ACTION-01-R1; merged 2026-12-20; 权威已迁 mall-ai) | 1.0.0 | 权威已迁至 mall-ai 仓 `specs/0032-ai-turn-action-protocol/spec.md`（本仓仅指针） | lead | SPEC-0007 AC-AIC-10 | ADR-0050（ACCEPTED） |
| SPEC-0033 | Seckill 资格与订单归属恢复协议 | approved change packet 1.0.0 (human 2026-12-29; SECKILL-ORDER-RECOVERY-01-R1; merged 2026-12-30; target audit waived by human) | 1.0.0 | [specs/0033-seckill-qualification-recovery/spec.md](0033-seckill-qualification-recovery/spec.md) | lead | SPEC-0004 §3.3/§3.4 + SECK-REC-01..10；SPEC-0028 §3.3/INV-AC-11 | ADR-0052（ACCEPTED） |
| SPEC-0034 | AI Ops Brief 的取消与退款异常解释 | approved change packet 1.0.0 (human 2026-12-29; AI-OPS-EXPLAIN-01-R1; merged 2026-12-29) | 1.0.0 | [specs/0034-ai-ops-brief-anomaly-explanations/spec.md](0034-ai-ops-brief-anomaly-explanations/spec.md) | lead | 无 | 无新增（ADR-0023） |
| SPEC-0035 | 客户订单与售后上下文助手 | approved change packet 1.0.0 (human 2026-12-29; AI-CONTEXT-ASSIST-01-R1; merged 2026-12-30; live model/UAT as known limitation) | 1.0.0 | [specs/0035-order-context-assistant/spec.md](0035-order-context-assistant/spec.md) | lead | 无 | 无新增（ADR-0020 + ADR-0001） |
| SPEC-0036 | Seckill per_user_limit 单件合同 | approved change packet 1.0.0 (human 2026-12-30; Release SECKILL-PER-USER-LIMIT-01-R1; merged 2026-12-30; target audit waived by human) | 1.0.0 | [specs/0036-seckill-per-user-limit/spec.md](0036-seckill-per-user-limit/spec.md) | lead | SPEC-0004 §3.1/AC-SECK-06/13/§9 Gap1（merged 2026-12-30） | ADR-0053（ACCEPTED） |
| SPEC-0042 | AI BFF/前端事件协议 v2 消费切片（阶段 2 consumer） | **merged 1.0.0（human 2027-01-01；Release `AI-STREAM-V2-01-R1`）** | 1.0.0 | [specs/0042-ai-bff-event-v2/spec.md](0042-ai-bff-event-v2/spec.md) | lead | 实际回写形态（相对原计划 G12.. 的收口调整）：SSE2-AC-01..12 家族合入 SPEC-0021 §5.1（含 §4 流错误锚句替代说明，无旧编号 AC 被替代）；SPEC-0022 A10 交叉引用；§4 锚句替代注记在 0021 §5.1 引言 | 引用 mall-ai ADR-0004 |
| SPEC-0037 | 支付通道生产校验：非 dev mock 禁用与启动 fail-fast | approved change packet 1.0.0 (human 2026-12-30; Release PAYMENT-CHANNEL-PROD-VALIDATION-01-R1; merged 2026-12-30) | 1.0.0 | [specs/0037-payment-channel-production-validation/spec.md](0037-payment-channel-production-validation/spec.md) | lead | SPEC-0013 §2/§3.1/§7/§8/§9/§11；SPEC-0021 §2/§3/§5/§6；SPEC-0004 §3.3/§8/§9/§10/§11/§14（merged 2026-12-30） | ADR-0054（ACCEPTED） |

- `SPEC-0001` 为 historical reference（QC delta 已于 2026-11-28 复审并随 v1.6 关闭；v1.7 2026-11-29 只同步 §16.2 终态② 为两步）：行为/AC 定义保留；不再新增/改 AC；旧验收表已按 ADR-0055 清理，历史见 Git。
- `SPEC-0002` 为 active，v1.13.3 为冻结基线；新范围进新 spec，不回填 0002（见 [scope-cut.md](0002-payment-settlement-admission/history/scope-cut.md)）。`INV-44-MULTI-01` 已合入；fulfillment 权限拆分与旧 AC 行为归属见本 Spec §15.1。旧 AC 验证表已按 ADR-0055 清理。
- `specs/sdd-struct-align-01` 为 historical，不进入本 index，不再作为当前证据。
- 新工作 `specs/<feature>/`：`spec.md`、`plan.md`、`tasks.md` 及 `research/data-model/contracts/quickstart/checklists` 是 Spec Kit 主体，提交并保留结构；行为 AC 写 `AC | 验收标准`，验证工作写 Tasks 并由 Review 判断；evidence/review 放 `.tmp/review/<change_id>/`（不提交）。默认流程见 [spec-guide](../docs/guides/spec-guide.md)。
- legacy `docs/specs/` 重定向已删除；无 active Spec。
- 0001/0002 等历史 Spec 没有 `plan.md` 是既有事实，不是布局例外；不为了跑脚本补造 legacy plan。进行中/历史的 change-level plan/tasks 已迁入所属 Spec 或归档；历史迁移决定见 ADR-0041（原 proposal 见 git history）；`--paths-only` 只读取路径，`--require-spec` 只用于有 plan 的 Spec。

## Canonical inventory（2026-12-20，ADR-0046）

这个表是一次性盘点后的权威归属，不是重新批准旧 AC。`canonical` 是相应 capability 的唯一长期行为权威；`canonical（frozen）` 表示旧基线仍定义当前行为，但只能按原规则升版/解冻，不能静默改；`change packet` 是历史变更记录，不是第二份权威。无 canonical 的 capability 在下一个 touching change 前必须先建立 canonical。

| Capability | Canonical spec | 状态 | 备注 |
|---|---|---|---|
| payment-settlement-admission | [SPEC-0002](0002-payment-settlement-admission/spec.md) | canonical（frozen） | 业务准入/支付结算边界；v1.13.3（2026-12-20 合入 SPEC-0024 的 INV-44 多组语义/指针）；refund 执行已由 0016 接管；2026-12-20 fulfillment authority split 后，7 条旧 AC 的行为归属见 SPEC-0002 §15.1（替代目标 [SPEC-0030](0030-fulfillment/spec.md)）；Order 侧权威与整个 spec 未被替代。**仅**同一 capability 的修正才谈解冻/升版；新 capability/新范围按原规则开新 canonical（在表中登记），不回填 0002 |
| seckill | [SPEC-0004](0004-seckill/spec.md) | canonical | v1.5.0（2026-12-30 Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`）；已合入 SPEC-0025/SPEC-0033/SPEC-0036/SPEC-0037 的生产支付启动门禁、资格恢复与 per_user_limit 合同；旧 AC 替代见 §4.2；release-target audit 的 human waiver 与 known gaps 见 spec |
| catalog | [SPEC-0005](0005-catalog/spec.md) | canonical | backfill baseline |
| inventory | [SPEC-0028](0028-inventory/spec.md) | canonical | approved v0.3.0（2026-12-30 Release `SECKILL-ORDER-RECOVERY-01-R1`）；G2/G3/G4 修复（G4 closed by SPEC-0031），G5 由 ADR-0048 修正；G7 closed（SPEC-0024 merge）；known gaps 与直接测试缺口见 §8；旧 AC 替代映射见 §4.1 |
| ai-tools-hitl | 权威已迁至 mall-ai 仓 `specs/0006-ai-tools-hitl/spec.md`（本仓仅指针） | migrated to mall-ai | v1.2.1（2027-01-01 阶段 1 关闭 #1/#3；2026-12-31 合入 SPEC-0038：`draft_cart` 纳入 5 秒工具预算、超时/依赖失败不发布成功草案，新增 AI-DCT-01..04；2026-12-20 已合入 SPEC-0032 turn-scoped action/Start 绑定） |
| ai-chat | 权威已迁至 mall-ai 仓 `specs/0007-ai-chat/spec.md`（本仓仅指针） | migrated to mall-ai | v1.2.2（2027-01-01 阶段 1 gap #4 关闭；2026-12-30 合入 SPEC-0035 客户订单/售后上下文）；旧 AC 未 supersede；真实模型 live/UAT/第二客户 live 为 known limitation |
| ai-rag | 权威已迁至 mall-ai 仓 `specs/0008-ai-rag/spec.md`（本仓仅指针） | migrated to mall-ai | 独立 capability |
| ai-provider | 权威已迁至 mall-ai 仓 `specs/0009-ai-provider/spec.md`（本仓仅指针） | migrated to mall-ai | v1.0.1（2027-01-01 阶段 1 关闭 #1/#2/#3） |
| ai-ops-brief | 权威已迁至 mall-ai 仓 `specs/0010-ai-ops-brief/spec.md`（本仓仅指针） | migrated to mall-ai | v1.1.0（2026-12-29 合入 SPEC-0034）；旧 AC 未 supersede |
| ai-knowledge | 权威已迁至 mall-ai 仓 `specs/0011-ai-knowledge/spec.md`（本仓仅指针） | migrated to mall-ai | 独立 capability |
| ai-runtime | 权威在 mall-ai 仓 `specs/0040-ai-runtime-v2/spec.md`（本仓仅指针） | new in mall-ai | canonical v0；2027-01-01 Release `AI-RUNTIME-V2-01-R1`（阶段 1：Eino v0.9.24、runtime 边界/中性词汇表/验证基建） |
| payment-core | [SPEC-0013](0013-payment-core/spec.md) | canonical | v1.2.0（2026-12-30 Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`，合入 SPEC-0037 生产支付启动门禁）；intent/callback/read/outbox；不含 refund execution |
| payment-settlement | [SPEC-0015](0015-payment-settlement/spec.md) | canonical | task/MarkPaid/TCC |
| refund-orchestrator | [SPEC-0016](0016-refund-orchestrator/spec.md) | canonical | 统一退款领域；0012/0014 已 historical |
| pricing | [SPEC-0017](0017-pricing/spec.md) | canonical | approved 1.0，代码待实现 |
| order-lifecycle | [SPEC-0018](0018-order-lifecycle/spec.md) | canonical | v1.2.0；order saga/过期/action policy；2026-12-20 合入 SPEC-0024 Order 侧 §13（INV44-AC-1/2/4/5） |
| identity | [SPEC-0019](0019-identity/spec.md) | canonical | backfill baseline |
| cart | [SPEC-0020](0020-cart/spec.md) | canonical | backfill baseline |
| gateway | [SPEC-0021](0021-gateway/spec.md) | canonical | v1.3.0（2026-12-30 合入 SPEC-0035/0037；2027-01-01 合入 SPEC-0042：SSE v2 转发/降级 AC 家族 §5.1，Release `AI-STREAM-V2-01-R1`）；public BFF |
| admin | [SPEC-0022](0022-admin/spec.md) | canonical | v1.1.0（2027-01-01 A10 合入 SPEC-0042 admin 交叉引用；Release `AI-STREAM-V2-01-R1`）；admin BFF |
| aftersales | [SPEC-0023](0023-aftersales/spec.md) | canonical | after-sale lifecycle |
| fulfillment | [SPEC-0030](0030-fulfillment/spec.md) | canonical | approved v1.0.0（2026-12-20 human；Release `FULFILLMENT-CANONICAL-01-R1`，as-is）；SPEC-0002 的 7 条 fulfillment-specific 旧 AC 的行为归属见 SPEC-0030 §4.1；known gaps（B1–B6/G3/G5/G9/G18 等）未关闭，owner lead / expiry 2026-12-31 |

### Change packets（不是 canonical）

| Spec | Canonical 目标 | Merge 状态 | 备注 |
|---|---|---|---|
| [SPEC-0024](0024-inv44-multi-group-release/spec.md) | SPEC-0002 §3 INV-44 + SPEC-0018 §13 + SPEC-0001 §16.2 gap + SPEC-0028 §3.4/§4 | **merged 2026-12-20** | 保留为 change packet/history；Release `INV-44-MULTI-01-R1`；INV44-AC-1/2/4/5 → SPEC-0018 §13，3/4/6 → SPEC-0028 §4；SPEC-0001 gap closed |
| [SPEC-0025](0025-seckill-reconcile-repair/spec.md) | SPEC-0004 | **merged 2026-12-20** | 保留为 change packet/history |
| [SPEC-0026](0026-gov-speckit-realign/spec.md) | — | n/a | 治理 change record（ADR-0045/0046），非产品 capability canonical |
| [SPEC-0027](0027-alert-firing-coverage/spec.md) | observability/alerts（无 canonical） | **pending** | owner lead / expiry 2026-12-31；下一个 alert change 前先建立 canonical；本文件先留为 change packet |
| [SPEC-0029](0029-inventory-canonical-fixes/spec.md) | SPEC-0028 | **merged 2026-12-20** | G2/G3/G4 修复 + G5；change record 保留 |
| [SPEC-0031](0031-inventory-replay-warehouse/spec.md) | SPEC-0028 | **merged 2026-12-20** | Release `INV-REPLAY-WAREHOUSE-01-R1`；`INV-AC-08` → `INV-AC-20..23`；change packet 保留 |
| [SPEC-0032（本仓指针）](0032-ai-turn-action-protocol/spec.md) | SPEC-0007 + SPEC-0006（canonical 已迁 mall-ai） | **merged 2026-12-20; authority migrated to mall-ai 2027-01-01** | Release `AI-TURN-ACTION-01-R1`；`AI-TA-01..12` 已合入；`AC-AIC-10` 由 `AI-TA-11` 替代；admin Chat UI 随 change 记录保留 |
| [SPEC-0033](0033-seckill-qualification-recovery/spec.md) | SPEC-0004 §3.3/§3.4 + AC-SECK-08/09/10/12；SPEC-0028 §3.3/INV-AC-11 disposition | **merged 2026-12-30** | Release `SECKILL-ORDER-RECOVERY-01-R1`；CODE-REVIEW R2 PASS；human 2026-12-30 waived release-target audit；旧 AC 映射到 §4.3；INV-AC-11 的非变更旧 RPC 仍无直接测试 |
| [SPEC-0034](0034-ai-ops-brief-anomaly-explanations/spec.md) | SPEC-0010 §3.1 / §4.1 | **merged 2026-12-29** | Release `AI-OPS-EXPLAIN-01-R1`；`AC-AIO-09..13` 已合入；旧 AC-AIO-01..08 未 supersede；admin-web status 查询随 change record 保留 |
| [SPEC-0035](0035-order-context-assistant/spec.md) | SPEC-0007 §3.1/§3.4/§4.3 + SPEC-0021 §4 | **merged 2026-12-30** | Release `AI-CONTEXT-ASSIST-01-R1`；真实模型 live/UAT/第二客户 live 未运行；F3 eval 断言与 session-reuse 由 human 接受为 follow-up；storefront UI 随 change record 保留 |
| [SPEC-0036](0036-seckill-per-user-limit/spec.md) | SPEC-0004 §3.1/AC-SECK-06/13/§9 Gap1 | **merged 2026-12-30** | Release `SECKILL-PER-USER-LIMIT-01-R1`；human 2026-12-30 approved Spec+ADR-0053+high-risk；PRE-REVIEW/CODE-REVIEW 记录见 SPEC-0036；human waived release-target audit；旧 AC 映射见 §4.4；admin UI change record 保留在 SPEC-0036；无 schema/proto/event/migration |
| [SPEC-0037](0037-payment-channel-production-validation/spec.md) | SPEC-0013 payment production mode + SPEC-0021 gateway + SPEC-0004 seckill | **merged 2026-12-30** | Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`；human 2026-12-30 approved SPEC-0037+ADR-0054+high-risk（含生产阻断、旧实例需停排）；PRE-REVIEW/CODE-REVIEW 记录见 SPEC-0037；本 change 不接真实 SDK；非 dev payment/gateway/seckill 因无真实 provider fail-fast，dev mock 保留；无 schema/proto/event/migration |
| [SPEC-0038（本仓指针）](0038-ai-draft-cart-timeout/spec.md) | SPEC-0006 §3.1/§4/§9（canonical 已迁 mall-ai） | **merged 2026-12-31; authority migrated to mall-ai 2027-01-01** | Release `AI-DRAFT-CART-TIMEOUT-01-R1`；`draft_cart` 同受 5 秒工具预算；超时/依赖失败不返回成功草案或发布提案；AI-DCT-01..04 合入；其他工具与 Chat 总时限不变；无 schema/proto/event/migration |
| [SPEC-0039（本仓历史指针）](0039-ai-context-session-binding/spec.md) | SPEC-0007 §4.1/§9（canonical 已迁 mall-ai） | **stopped; superseded by mall-ai ADR-0002 (2027-01-01)** | AI-CONTEXT-SESSION-BIND-01；human 2027-01-01 批准按提案 §7a 完整包 supersede；AI-CSB-01..06 去向见 mall-ai ADR-0002；本仓保留停止记录/指针 |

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
| SPEC-0006 | ai-tools-hitl | approved v1.2.1（2027-01-01 阶段 1 gap 关闭） | 权威已迁至 mall-ai 仓 `specs/0006-ai-tools-hitl/spec.md`（本仓仅指针） | lead |
| SPEC-0007 | ai-chat | approved v1.2.2（2027-01-01 阶段 1 gap 关闭，含 SPEC-0032/0035 历史合并） | 权威已迁至 mall-ai 仓 `specs/0007-ai-chat/spec.md`（本仓仅指针） | lead |
| SPEC-0008 | ai-rag | approved v1.0.0（backfill） | 权威已迁至 mall-ai 仓 `specs/0008-ai-rag/spec.md`（本仓仅指针） | lead |
| SPEC-0009 | ai-provider | approved v1.0.1（2027-01-01 阶段 1 gap 关闭） | 权威已迁至 mall-ai 仓 `specs/0009-ai-provider/spec.md`（本仓仅指针） | lead |
| SPEC-0010 | ai-ops-brief | approved v1.1.0（backfill + 2026-12-29 SPEC-0034 partial merge） | 权威已迁至 mall-ai 仓 `specs/0010-ai-ops-brief/spec.md`（本仓仅指针） | lead |
| SPEC-0011 | ai-knowledge | approved v1.0.0（backfill） | 权威已迁至 mall-ai 仓 `specs/0011-ai-knowledge/spec.md`（本仓仅指针） | lead |
| SPEC-0040 | ai-runtime | canonical v0 / released 1.0.0（2027-01-01 Release `AI-RUNTIME-V2-01-R1`） | 权威在 mall-ai 仓 `specs/0040-ai-runtime-v2/spec.md`（本仓仅指针） | lead |

> 回填计划、已完成 Pilot 与下一批候选见 [docs/guides/spec-backfill.md](../docs/guides/spec-backfill.md) §2/§7.1；模块行为契约仍以本索引与各 Spec 为准。

## Payment refund-ops lock（Proposed）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0012 | payment-lock | historical (superseded by 0016/ADR-0026) | [specs/0012-payment-refund-ops-lock/spec.md](0012-payment-refund-ops-lock/spec.md) | lead |

## Module backfill（as-is）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0013 | payment-core | approved 1.1 (backfill addendum 2026-12-13) | [specs/0013-payment-core/spec.md](0013-payment-core/spec.md) | lead |
| SPEC-0014 | payment-refund | historical (superseded by 0016) | [specs/0014-payment-refund/spec.md](0014-payment-refund/spec.md) | lead |
| SPEC-0015 | payment-settlement | approved 1.1 (backfill addendum 2026-12-13) | [specs/0015-payment-settlement/spec.md](0015-payment-settlement/spec.md) | lead |

## Refund domain redesign（Proposed）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0016 | refund-orchestrator | approved 1.1 (REFUND-API-01 accepted 2026-12-13) | [specs/0016-refund-orchestrator/spec.md](0016-refund-orchestrator/spec.md) | lead |

| SPEC-0017 | pricing | approved 1.0 (2026-12-03; code pending) | [specs/0017-pricing/spec.md](0017-pricing/spec.md) | lead |

## Order lifecycle backfill（as-is）

| ID | Module | Status | Path | Owner |
|---|---|---|---|---|
| SPEC-0018 | order-lifecycle | approved v1.2.0（backfill addendum 2026-12-13；2026-12-20 合入 SPEC-0024 Order 侧） | [specs/0018-order-lifecycle/spec.md](0018-order-lifecycle/spec.md) | lead |
| SPEC-0019 | identity | approved 1.0.0（backfill；human 2026-12-13） | [specs/0019-identity/spec.md](0019-identity/spec.md) | lead |
| SPEC-0020 | cart | approved 1.0.0（backfill；human 2026-12-13） | [specs/0020-cart/spec.md](0020-cart/spec.md) | lead |
| SPEC-0021 | gateway | approved 1.1.0（backfill + 2026-12-30 SPEC-0035 optional AI chat context partial merge） | [specs/0021-gateway/spec.md](0021-gateway/spec.md) | lead |
| SPEC-0022 | admin | approved 1.0.0（backfill；human 2026-12-13） | [specs/0022-admin/spec.md](0022-admin/spec.md) | lead |
| SPEC-0023 | aftersales | approved 1.0.0（backfill；human 2026-12-13） | [specs/0023-aftersales/spec.md](0023-aftersales/spec.md) | lead |
