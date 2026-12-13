# Open work — 剩余工作总览（快照，非权威）

> **快照**：2026-12-11 07:30，`HEAD` = 本快照提交；`origin/main` = `85b337d`；工作树干净。
>
> **本文件是视图，不是状态权威。** AC 状态以各 active Spec 的验收状态表为准（[SPEC-0002 §15](../specs/0002-payment-settlement-admission/spec.md)，含 §15.2 baseline；SPEC-0013/0015/0016 见各自 Spec）；[SPEC-0001 §16–17](../specs/0001-fulfillment-quantity-split/spec.md) 为历史裁决记录；运行状态以代码/接口契约与 Spec/ADR 的 Release/Gate record 为准；裁决/冻结以相关 ADR/Spec 记录为准（[review-tracking](review-tracking.md) 已于 2026-12-02 退役，仅作历史）；AI/P0-P3 以 [ai-roadmap](ai-roadmap.md)、[roadmap-status](roadmap-status.md) 为准。冲突时以来源为准；不得用本文件声称 AC-VERIFIED 或 Release。
>
> **维护方式**：不随每次 change 更新。只在以下情况改：P0/P1 项关闭或新增、来源文档的状态发生实质变化、或本快照已误导。平时看来源；需要时看本文件。

## 0. 一句话现状

- **Spec**：SPEC-0002 active v1.13（AC-50/62/69/71 已验证；**AC-61 已验证（ADR-0034 waiver）**）；**T5 已解冻**（`T5-UNFREEZE-01`），E/T 18 条已由 `PAY-T5-01` 绑定证据（B4 6/6 SCOPED-PASS）；SPEC-0001 historical v1.7（AC-27 整体 **SCOPED-PASS**，不是 AC-VERIFIED）；`sdd-struct-align-01` historical。
- **OPS-TOOL**：ADR-0015 refund-ops S1–S5 已落，**AC-62/69/71 已于 2026-12-10 升 `已验证`**（AC-71:491 投递/值班为人类 waiver；AC-61 已于 2026-12-12 升 `已验证`，残余见 ADR-0034 waiver）；生产 Release/secret/`REVIEW-REQUIRED-ALERTS-01` 未完成。
- **Refund**：`REFUND-IMPLEMENT-01` UAT **RELEASED (SCOPED-PASS)**（release_id `REFUND-IMPLEMENT-01-RELEASE-2026-12-05`，commit `c353acc`，CI success）；Order 单一 RefundCase/Payment executor；no-history cutover 已在 UAT 执行；生产 cutover 未执行，`REFUND_ORCHESTRATOR_ENABLED` 默认关。AC F1–F31 `有引用`/F20 `historical`，无 `已验证`。
- **AI**：Phase 1–5/7 done；**6/8/9 partial**；Phase 10 deferred；P3 AI（Turn/Action、版本化 RAG）被 Spec/ADR 门禁阻塞。**2026-11-29 人类决定 `AI-READY-UAT-01`：AI 生产就绪 = UAT；指标适度，无硬门槛；6/8/9 partial 与 hardening #1-5 作观察项。** **2026-12-03：AI 模块 Spec/ADR baseline approved（SPEC-0006..0011/ADR-0019..0024）；不等于 P3/Release 完成。**
- **UAT 可信**：`UAT-TRUST-01`（R2 2/2 PASS）→ `mall-uat` rev 8；权限矩阵落地、`check-ai-mesh.sh` 4/4；AI/RAG 已开（mock+hash）。
- **AI live drill**：`AI-RAG-LIVE-01`（R3 1/2 PASS）→ UAT crash/restart + build + rollback，hit@5 5/5。
- **A-B 试点**：`PAY-AC58-CHAIN-01`（R3 code-only，SCOPED-PASS）已记录于 [ab-mode-observation](implementation/ab-mode-observation.md)；R0/R1/R2 待做。
- **P0–P3**：P0–P2 基本 done（生产备份/恢复 deferred）；P3-0 done；P3 implementation blocked。
- **未来计划**：frontend（缺货 C 端已收口，支付状态仍缺）、seckill S4、HA/Ambient、phase-legacy 均有半成品；cost-reduction 已撤回。
- **UAT Refund Release 已记录**；**UAT-RELEASE-2026-12-13 已记录**（`docs/lead/UAT-RELEASE-2026-12-13/record.md`）；全仓仍 **NOT production RELEASE**（生产 cutover/Release 未做）；本批 commit 待推送。
- **2026-12-05 Payment 状态**：`REFUND-DOMAIN-01`/SPEC-0016/ADR-0026 已实现并在 UAT SCOPED-PASS；SPEC-0013/0015 approved + code implemented（AC C1–C8/S1–S6 `有引用`，无已验证；C1/C2 幂等/冲突证据已由 `PAY-IDEM-EVIDENCE-01` 补齐，§7 C1/C2 关闭）；SPEC-0012/0014 historical；ADR-0025 superseded。不是全仓 Release。

## 1. P0 — 人类/收尾（先做）

| # | 事项 | 来源 | 状态 | 下一步 | 谁 |
|---|---|---|---|---|---|
| P0-1 | **推送本批 commit** | `git log origin/main..HEAD` | `85b337d` 已推送；本快照 commit 待推送；CI 未确认 | push；CI 复跑 | 人类 |
| P0-2 | ~~v5 治理草案决策~~ | PROMOTED（已删除，见 git history） | **已完成**：人类批准为 v4.1.0；草案留档 | 无需动作（v5.0.0 未生效） | — |
| P0-3 | ~~T5（PAY-SETTLE）冻结/解冻~~ | [SPEC-0002 §15](../specs/0002-payment-settlement-admission/spec.md) | **已解冻**；`PAY-T5-01` 已补 E/T 证据；**AC-62/69/71 已于 2026-12-10 升 `已验证`；AC-61 已于 2026-12-12 升 `已验证`（waiver）** | 无（AC-61 残余见 ADR-0034） | 人类 |
| P0-4 | **Release** | 台账 | **UAT-RELEASE-2026-12-13 PASS**（非生产）；OPS-TOOL **AC 已验证但未生产 Release**；全仓 `NOT production RELEASE` | OPS-TOOL 生产 Release 需真实 Payment/UAT、迁移/secret/CLI、Release record；全仓 AC-27 NOWB/LIVE 与 AC-72 告警投递/值班已 waiver；AC-61/AC-72 入口 verified；AC-27A alert done；AC-27 NOWB/LIVE waiver；其余 Release 项 | 人类 |

## 2. P1 — 高优先（spec/AI 收口）

| # | 事项 | 来源 | 状态 | 下一步 |
|---|---|---|---|---|
| P1-1 | **T5 + AC-62/69/71** | SPEC-0002 §15；[T5 plan](implementation/PAY-T5-01/plan.md) | **T5 E/T 已收口**（`PAY-T5-01`：B1–B4，18 条 AC 有证据；B4 6/6 SCOPED-PASS）；**AC-58 跨服务边界** `PAY-AC58-CHAIN-01` SCOPED-PASS（receipt 半段；因果边未覆盖）；**AC-62/69/71 已于 2026-12-10 升 `已验证`** | F/B 12 条与 AC-58 因果边按 owner/expiry 跟踪；AC-61 已 waiver verified |
| P1-2 | **AC-27A IF 告警** | SPEC-0001 AC-27A IF | **done 2026-12-13**：`observeAC27AAdmissionAlerts` + `TestAC27AAlertFromGetOrder`；AC-27A-STATE-01 closed | 无 |
| P1-3 | **explicit `Refund` RPC 重开 `FAILED_PERMANENT`** | ADR-0007 §8；`AC27-TASK-GUARD-01` | **已关闭**（`3885969`；R3 PASS `975d18f`；`ensureRefundTaskTx` 拒绝重开，要求新 refund_id；ADR 注记 2026-12-07） | 无（`0007-amd1-addendum-ops-manual.md` §4.1/§8 原文已按 guard 事实更新；`0007-amd1-addendum-ops-replay.md` 2026-12-07 实现注） |
| P1-7 | **生产 refund cutover** | SPEC-0016 §9/Release record | UAT only；flag 默认关 | 生产 flag on/drain + split TRUNCATE + E2E + 生产 Release record |
| P1-8 | **Payment refund AC 补证** | SPEC-0013/0015 | **C1/C2 已关闭**（`PAY-IDEM-EVIDENCE-01`：幂等/并发/异 payment 冲突；AC 仍 `有引用`）；C7/C8、S3/S4 仍 known gap；S5 有引用 | 下一片：C7 outbox 全字段 + C8 只读行为；再 S3/S4；owner lead/2026-12-31 |
| P1-9 | **OPS-TOOL-01 S5（AC-62/69/71 人工入口）** | ADR-0015 §12；[OPS-TOOL-01](implementation/OPS-TOOL-01/plan.md) | **S1–S5 已落**；S4-2/S5-1/S5-2/S5-3 独立审查 PASS；旧 worker fencing、N-2、Payment 事实收敛、非人工入口 gate 已补；**AC-62/69/71 已于 2026-12-10 升 `已验证`**（AC-71:491 人类 waiver） | 真实 Payment/Fulfillment 联调、生产 secret/deploy、OPS-TOOL Release record；owner lead/2026-12-31 |
| P1-4 | **AI hardening #1：RAG Job/CronJob UAT crash/restart drill** | [ai-hardening-review](ai-hardening-review.md) | **done**：`AI-RAG-LIVE-01` R3 PASS（crash/restart + build + rollback） | 人类合入；失败 build/并发 build 仍为观察项 |
| P1-5 | **AI hardening #2：浏览器 E2E** | 同上 | 观察项；UAT 已有 handler/Redis 测试 | 补 Playwright E2E（可选） |
| P1-6 | **AI Phase 6 剩余：指标 + 质量 + rollback** | [ai-roadmap](ai-roadmap.md) Phase 6 | rollback drill 已做（`AI-RAG-LIVE-01`）；指标/质量仍 UAT 观察 | 指标按 UAT 适度；`ai-rag-live-check` 硬化 backlog |

## 3. P2 — 中优先

| # | 事项 | 来源 | 状态 | 下一步 |
|---|---|---|---|---|
| P2-1 | **AC-61 残余/AC-72 入口** | SPEC-0002 AC-61/72；ADR-0034 | **AC-61 已验证（waiver）**：TCC batch/capture/legacy/REVIEW abandoned/release replay/cross-service projection 见 ADR-0034；**AC-72 入口段已完成**（订单分组文案 + `RVW` ticket，SCOPED）；告警投递/值班 2026-12-13 waiver | AC-61/AC-72-alerts waiver 项按 owner/expiry | ops/BFF |
| P2-2 | **AC-27 NOWB/LIVE 人工路径** | AC-27-LIVE-01/NOWB-01 | **WAIVED 2026-12-13**：人工 AC-61 replay/task 重试/`refund-ops`；owner ops/AfterSales，expiry 2026-12-31 | 到期前交付自动收敛/ops drill 或再次 waiver |
| P2-3 | **AI hardening #3：Phase 8 cross-user/no-memory eval** | ai-hardening-review | benchmark 一个 prompt family | 多 prompt family + 无记忆/跨用户 |
| P2-4 | **AI hardening #4：Phase 9 异常解释** | ai-hardening-review | HMAC/links/feedback 已做；解释有限 | 取消/退款异常解释 |
| P2-5 | **AI hardening #5：真 GitHub CI 跑一次** | ai-hardening-review | 未跑 | 真实 CI run |
| P2-6 | **Seckill S4** | [seckill-design](seckill-design.md) | S3 实现；S4 in progress | HA/load/WAF/自动对账；k6/chaos/runbook |
| P2-7 | **Frontend C-end** | [frontend-plan](frontend-plan.md) | **缺货选择/退款进度已收口**（`D01-SHORTAGE-C-END`，2026-12-05；adr-0005 D-01 关闭）；支付状态同步/售后创建 UI 仍有缺口 | 支付状态同步；其余按 frontend-plan follow-ups |
| P2-8 | **`aftersales-0012` 拆分链** | [implementation](implementation/aftersales-0012-remediation.md) | 方案待批；**未实施** | Architect 签字 + 拆分链设计 + 回填工具 + 一次库演练 |
| P2-9 | **v5 pilot（若批准）** | PILOT（已删除，见 git history） | 未生效 | 2 个 change（1 R2 + 1 R3，至少一个含代码/测试）；不设日历期限 |
| P2-10 | **`INV-44-MULTI-01`** | SPEC-0001 §16.2 | DEFERRED；AC-27/27A PASS 不蕴含 | 2 组订单不产生组级释放请求；归 Inventory |
| P2-11 | **phase-legacy Batch A/B/C** | phase-legacy（已删除，见 git history） | 部分待执行；A-2a 需人类一句话 | L0 文档/治理文本/AC 台账清理 |
| P2-12 | **HA/Ambient 落地** | [production-ha](production-ha.md)、[istio-ambient](istio-ambient.md) | 目标/opt-in runbook | 确认当前部署状态；按需启用 |

## 4. P3 — 未来/低优先

| # | 事项 | 来源 | 状态 |
|---|---|---|---|
| P3-1 | **P3 AI Turn/Action protocol** | [roadmap-status](roadmap-status.md) | blocked by Spec/ADR |
| P3-2 | **P3 RAG versioned release/recovery** | 同上 | blocked；Phase 6 部分先行 |
| P3-3 | **P3 quantity-level warehouse split** | 同上 | not started |
| P3-4 | **P3 warehouse cost/optimization allocator** | 同上 | not started |
| P3-5 | **P3 carrier integration** | 同上 | not started |
| P3-6 | **P3 multi-warehouse seckill** | 同上 | not started |
| P3-7 | **生产备份/恢复** | roadmap-status P2 | deferred（无大规模生产） |
| P3-8 | **Prometheus live firing coverage in CI** | roadmap-status recommended next | open |
| P3-9 | **legacy outbox 全量 typed** | 同上 | open |
| P3-10 | **`EARS-25/26-01`（AC-25/26 Gherkin）** | SPEC-0001 §16.2 | DEFERRED（PO） |
| P3-11 | **`SPEC-0002-REF-SYNC-01` 历史行** | SPEC-0001 §16.2 | v1.12 已完成；历史行仍写 open（文档债） |
| P3-12 | **`M-9`/`T-3` 等 §16.1 DEFERRED** | SPEC-0001 §16.1 | 历史/文档债 |
| P3-13 | **AC-27A 迟到 shipment 告警/端到端** | 收口 open | 读模型用例已有；告警/链路未覆盖 |
| P3-14 | **存量 `result=PRE,state≠result` 审计** | SPEC-0001 §16.2 | 未做（AC-27-NOWB-01） |
| P3-15 | **`adr-0005-deviation-register` 残余项** | [implementation](implementation/adr-0005-deviation-register.md) | 每项有 owner/expiry |

## 5. “做了一半”清单（按可收口性）

1. **AI hardening 5 项**：RAG live drill 已收口（`AI-RAG-LIVE-01` R3 PASS）；#2–#5 仍是观察项。
2. **T5（PAY-SETTLE）**：已解冻并补 E/T 证据（`PAY-T5-01`）；F/B 12 条、AC-58 因果链（`PAY-AC58-CHAIN-01`）、AC-43 CANCELLED 分支另行。
3. **AC-27 P1**：AC-27A 告警、explicit Refund RPC（各一个独立 change）。
4. **`aftersales-0012`**：方案待批、未实施。
5. **Seckill S4**：HA/load/WAF/自动对账。
6. **Frontend C-end**：缺货选择/退款进度已收口（`D01-SHORTAGE-C-END`）；支付状态同步/售后 UI 仍缺。
7. **v5 草案**：未跟踪、未生效。
8. **本批 commit 待推送**（对账/缺口收口）。
9. **AI Phase 8/9**、`INV-44`、`EARS`、`adr-0005` 残余。

## 6. 已知限制（不得据此升级状态）

- AC-27 整体 SCOPED-PASS（不是 AC-VERIFIED）；三个前置 SCOPED-PASS；AC-27A/AC-61 仍有引用。
- AC-62/69/71 仍 有引用；T5 已解冻（`PAY-T5-01` 已补 E/T 证据，未升级 AC）。
- Payment C1/C2 已补证据（`PAY-IDEM-EVIDENCE-01`）但仍 `有引用`；C7/C8、S3/S4 仍 known gap（owner lead/2026-12-31）。
- AI 评估是 13/13 单次 + 15/15（含 grounded/refusal），不是生产准确率基准；缺成本预算/admin 权限边界/大 golden set。
- KL-1（pre-abandon admission re-arm）已接受；explicit Refund RPC 重开已由 `AC27-TASK-GUARD-01` 代码关闭（ADR addendum 文字待同步）；部署式 LIVE 未做。
- 生产备份/恢复 deferred；`INV-44` deferred；AC-25/26 EARS 债 deferred。
- Refund UAT Release = UAT SCOPED-PASS，不是生产 Release；AC 无 `已验证`；UAT 首个旧 case 做过一次人工 projection/ledger 修复。

## 7. 来源与再核对

| 要核对什么 | 看哪里 |
|---|---|
| AC 状态 | 各 active Spec 验收表（0002 §15/§15.2；0013/0015/0016 各自）；0001 §16–17 仅历史 |
| 运行/裁决/冻结 | 代码/接口契约、Spec/ADR 的 Release/Gate record、相关 ADR；[review-tracking](review-tracking.md) 仅历史 |
| AI 进度 | [ai-roadmap](ai-roadmap.md) 表；[ai-hardening-review](ai-hardening-review.md) §Remaining |
| P0–P3 | [roadmap-status](roadmap-status.md) |
| 前端/秒杀/HA/Ambient | [frontend-plan](frontend-plan.md) §Implementation status；[seckill-design](seckill-design.md) 状态行；[production-ha](production-ha.md)；[istio-ambient](istio-ambient.md) |
| 半成品/方案 | [implementation](implementation/) |
| 治理草案 | v5 draft（已删除，见 git history） |

再核对命令（不重复细节）：

```bash
git log -1 --oneline; git status --short; git log --oneline origin/main..HEAD
# 需要时再跑来源里的测试/评测命令，例如 make ai-rag-eval / go test ./internal/services/order ...
```

## 8. 建议顺序（不替代来源）

1. P0-1 `85b337d` 已推送；本快照 commit 待推送；CI 复跑。
2. P1-7 生产 refund cutover（若生产目标就绪；当前 UAT only、flag 默认关）；P1-3 代码 guard 已完成，不再作为备选。
3. P1-8 剩余片：C7/C8 → S3/S4（C1/C2 已完成）；P1-2 AC-27A 需先定历史 SPEC-0001 的处置。
4. P2 的 AC-61/部署 LIVE/Seckill S4/Frontend/`aftersales-0012`；P3 的 P3 deferred。
