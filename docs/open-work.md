# Open work — 剩余工作总览（快照，非权威）

> **快照**：2026-12-19 整理。上次完整快照：2026-12-11；本次按来源重新核对，并把已完成/已关闭/已失效项从主表移出（见 §5）。2026-12-19 核对时 `main` 与 `origin/main` 为 0 ahead / 0 behind；本次整理 commit 生成后需重新确认。
>
> **本文件是视图，不是状态权威。** AC 状态以各 active Spec 的验收状态表为准（[SPEC-0002 §15](../specs/0002-payment-settlement-admission/spec.md)；[SPEC-0013](../specs/0013-payment-core/spec.md)/[0015](../specs/0015-payment-settlement/spec.md)/[0016](../specs/0016-refund-orchestrator/spec.md) 见各自 Spec）；[SPEC-0001 §16–17](../specs/0001-fulfillment-quantity-split/spec.md) 为历史裁决记录；运行状态以代码/接口契约与 Spec/ADR 的 Release/Gate record 为准；裁决/冻结以相关 ADR/Spec 记录为准；AI/P0–P3 以 [ai-roadmap](ai-roadmap.md)、[roadmap-status](roadmap-status.md) 为准。冲突时以来源为准；不得用本文件声称 AC-VERIFIED 或 Release。
>
> **维护方式**：不随每次 change 更新。只在 P0/P1 关闭或新增、来源状态实质变化、或快照已误导时更新。平时看来源；需要时看本文件。

## 0. 一句话现状

- **Spec**：`SPEC-0002` active；AC-61/62/69/71 已验证（AC-61/71 有人类 waiver；其余见 Spec §15）。`SPEC-0001` historical（AC-27/27A 不作为当前 Release evidence）。`SPEC-0013/0015/0016` approved，Refund UAT SCOPED-PASS。
- **OPS-TOOL**：S1–S5 已落；AC-62/69/71 已验证；生产 Release/secret/部署/Release record 未完成。生产 cutover 与生产 Release 仍阻断全仓 Release。
- **Refund**：`REFUND-IMPLEMENT-01` UAT **RELEASED (SCOPED-PASS)**；最近 UAT 批次为 [UAT-RELEASE-2026-12-13-02](lead/UAT-RELEASE-2026-12-13-02/record.md)（candidate `6150a53`，CI success）。生产 cutover 未执行，`REFUND_ORCHESTRATOR_ENABLED` 默认关；**全仓仍 NOT production RELEASE**。
- **AI**：Phase 1–5/7 done；6/8/9 partial；Phase 10 deferred；AI 模块 Spec/ADR baseline 已批准。2026-11-29 `AI-READY-UAT-01`：生产就绪 = UAT；#1–#5 hardening 与 6/8/9 作观察项，不等于 Release。
- **UAT**：`UAT-RELEASE-2026-12-13-02` 为最近 UAT Release；仅 UAT，**不是生产 Release**；生产 blockers 见 §1 P0-4。
- **治理**：`GOV-SPECKIT-REALIGN-01`（ADR-0045）已执行，回到 Spec Kit 原生默认流程并收缩自建工具；旧 `GOV-SPECKIT-FLOW-01/02` 的记录仅作历史。见 AGENTS.md / docs/guides/spec-guide.md / docs/guides/high-risk-review.md。

## 1. P0 — 人类/收尾

| # | 事项 | 来源 | 状态 | 下一步 | 谁 |
|---|---|---|---|---|---|
| P0-4 | **生产 Release** | [UAT-RELEASE-2026-12-13-02](lead/UAT-RELEASE-2026-12-13-02/record.md)；[前次 UAT record](lead/UAT-RELEASE-2026-12-13/record.md) | 未做：仅 UAT PASS；全仓 **NOT production RELEASE**；OPS-TOOL 无生产 Release | 生产 refund cutover、production secrets、Alertmanager receiver/on-call、真实 Payment/Fulfillment 联调（如仍需）、production Release record | 人类/owner |

## 2. P1 — 高优先（仍未关闭）

| # | 事项 | 来源 | 状态 | 下一步 |
|---|---|---|---|---|
| P1-1R | **SPEC-0002 残余证据（AC-58 因果边 / F/B 12 条）** | [SPEC-0002 §15](../specs/0002-payment-settlement-admission/spec.md) | T5、AC-62/69/71 已收口；AC-58 仍 **有引用**；F/B 12 条与 AC-58 因果边尚未全覆盖（按源 owner/expiry） | 按 owner/expiry 跟踪；T5 收口不替代这些剩余项 |
| P1-7 | **生产 refund cutover** | [SPEC-0016 §9](../specs/0016-refund-orchestrator/spec.md) / Release record | UAT only；flag 默认关 | 生产 flag on/drain + split TRUNCATE + E2E + 生产 Release record（归 P0-4） |
| P1-8 | **Payment refund AC 残余** | SPEC-0013 §7/§10、SPEC-0015 §7/§10 | C1/C2、C7/C8 缺口已关闭（`PAY-IDEM-EVIDENCE-01`、`PAY-C7C8-01`；AC-C7/C8 已验证）；C1/C2 AC 仍 **有引用**；S3/S4 仍 **有引用** + known gap；C4/C5 仍 gap（owner lead/2026-12-31） | S3/S4 证据与 C4/C5 收口；不再把 C7/C8 当 gap |
| P1-5 | **AI hardening #2：浏览器 E2E** | [ai-hardening-review](ai-hardening-review.md) | 观察项；UAT 已有 handler/Redis 测试 | 补 Playwright E2E（可选） |
| P1-6 | **AI Phase 6 剩余：指标 + 质量 + rollback** | [ai-roadmap](ai-roadmap.md) Phase 6 | rollback drill 已做（`AI-RAG-LIVE-01`）；指标/质量仍 UAT 观察 | 指标按 UAT 适度；`ai-rag-live-check` 硬化 backlog |

### 2.1 Waiver / 到期跟踪（不是已验证）

| # | 事项 | 来源 | 当前口径 | 下一步 |
|---|---|---|---|---|
| P2-1 | **AC-61 残余 / AC-72 入口** | SPEC-0002 AC-61/72；ADR-0034 | AC-61 已验证（ADR-0034 waiver）；AC-72 入口段完成（SCOPED）；告警投递/值班 2026-12-13 waiver | 按 owner/expiry 到期复核；不得声称告警已上线 |
| P2-2 | **AC-27 NOWB/LIVE 人工路径** | SPEC-0001 §16.2；`AC27-CLOSE-01` | **WAIVED 2026-12-13**：owner ops/AfterSales，expiry 2026-12-31；AC-27 历史记录，不按 AC-VERIFIED 使用 | 到期前交付自动收敛/ops drill 或再次 waiver |
| P3-14 | **存量 `result=PRE,state≠result` 审计** | SPEC-0001 §16.2 `AC-27-NOWB-01` | 未做；由 P2-2 **NOWB waiver** 覆盖，不声称审计完成 | 与 P2-2 一并到期复核 |

## 3. P2 — 中优先（仍未关闭）

| # | 事项 | 来源 | 状态 | 下一步 |
|---|---|---|---|---|
| P2-3 | **AI hardening #3：Phase 8 cross-user/no-memory eval** | ai-hardening-review | benchmark 一个 prompt family | 多 prompt family + 无记忆/跨用户 |
| P2-4 | **AI hardening #4：Phase 9 异常解释** | ai-hardening-review | HMAC/links/feedback 已做；解释有限 | 取消/退款异常解释 |
| P2-5 | **AI hardening #5：真 GitHub CI 跑一次** | ai-hardening-review | 未跑 | 真实 CI run |
| P2-6 | **Seckill S4** | [seckill-design](seckill-design.md) | S3 实现；S4 in progress | HA/load/WAF/自动对账；k6/chaos/runbook |
| P2-7 | **Frontend C-end** | [frontend-plan](frontend-plan.md) | 缺货选择/退款进度已收口（`D01-SHORTAGE-C-END`）；支付状态同步/售后创建 UI 仍有缺口 | 支付状态同步；其余按 frontend-plan follow-ups |
| P2-10 | **`INV-44-MULTI-01`** | [SPEC-0024](../specs/0024-inv44-multi-group-release/spec.md) | pilot in flight：SPEC-0024 1.0.0 approved / ADR-0042 ACCEPTED；contract B PASS；plan/tasks 下一步 | 2 组订单组级释放；验收/状态见 SPEC-0024 |
| P2-12 | **HA/Ambient 落地** | [production-ha](production-ha.md)、[istio-ambient](istio-ambient.md) | 目标/opt-in runbook | 确认当前部署状态；按需启用 |

### 3.1 来源已删除，需重新立案确认

| # | 事项 | 说明 |
|---|---|---|
| P2-8 | `aftersales-0012` 拆分链 | 原 `docs/implementation/aftersales-0012-remediation.md` 已被 process 清理删除（git history: `a26b6a0` 引入、`b4232a0` 删除）；当前无权威来源，不再当作可直接执行的 open item；如仍需，重新立 Spec/change |
| P2-11 | phase-legacy Batch A/B/C | 原 phase-legacy 计划已删除；不再跟踪本项，如仍有需求请重新给出来源 |

## 4. P3 — 未来/低优先（仍未关闭）

| # | 事项 | 来源 | 状态 |
|---|---|---|---|
| P3-1 | **P3 AI Turn/Action protocol** | [roadmap-status](roadmap-status.md) | blocked by Spec/ADR |
| P3-2 | **P3 RAG versioned release/recovery** | 同上 | blocked；Phase 6 部分先行 |
| P3-3 | **P3 quantity-level warehouse split** | 同上 | not started |
| P3-4 | **P3 warehouse cost/optimization allocator** | 同上 | not started |
| P3-5 | **P3 carrier integration** | 同上 | not started |
| P3-6 | **P3 multi-warehouse seckill** | 同上 | not started |
| P3-7 | **生产备份/恢复** | roadmap-status P2 | deferred（无大规模生产） |
| P3-9 | **legacy outbox 全量 typed** | 同上 | open |
| P3-10 | **`EARS-25/26-01`（AC-25/26 Gherkin）** | SPEC-0001 §16.2 | DEFERRED（PO） |
| P3-12 | **`M-9`/`T-3` 等 §16.1 DEFERRED** | SPEC-0001 §16.1 | 历史/文档债 |
| P3-15 | **`adr-0005-deviation-register` 残余项** | [implementation-archive](archive/implementation-2026/adr-0005-deviation-register.md) | 每项有 owner/expiry |
| P3-16 | **`LEGACY-24H-MULTI-01`** | [SPEC-0024](../specs/0024-inv44-multi-group-release/spec.md) §2/§9 | 本 change 不纳入；legacy_24h 多组仍不写 release；owner lead，expiry 2026-12-31 |

## 5. 2026-12-19 整理移出（已完成/已关闭/已失效，不再作为 open）

- **P0-1 推送**：2026-12-19 核对时 `main...origin/main` = 0/0；旧快照的 push 待办已清。最新治理 commit 的 CI 未在本地确认；UAT 记录的 CI success 属于当日 candidate；本次整理 commit 还未推送。
- **P0-2 治理草案**：已批准为 v4.1.0；v5.0.0 未生效，草案留档。
- **P0-3 T5（PAY-SETTLE）**：已解冻；`PAY-T5-01` 补 E/T 证据；AC-62/69/71 已验证；AC-61 已验证（waiver）。
- **P1-1 的已完成部分**：T5/AC-62/69/71/T5 收口已完成；残余见 §2 的 P1-1R。
- **P1-2 AC-27A IF 告警**：done 2026-12-13（`observeAC27AAdmissionAlerts`、`TestAC27AAlertFromGetOrder`；AC-27A-STATE-01 closed）。
- **P1-3 explicit Refund RPC 重开**：closed（`AC27-TASK-GUARD-01`，`3885969`，R3 PASS `975d18f`）。
- **P1-4 AI hardening #1**：done（`AI-RAG-LIVE-01` R3 PASS，crash/restart + build + rollback）。
- **P1-9 OPS-TOOL-01 S5**：S1–S5 已落并审查 PASS；AC-62/69/71 已验证。剩余生产 Release 归 §1 P0-4。
- **P2-9 v5 pilot**：已失效（草案已删除/未生效）。
- **P3-11 `SPEC-0002-REF-SYNC-01`**：已于 v1.12 完成（历史行遗留文档债）。
- **P3-13 AC-27A 迟到 shipment 告警/端到端**：已由 P1-2 的 done 覆盖，移出。
- **P2-1 / P2-2 / P3-14**：转为 §2.1 waiver/到期跟踪，不再在普通 open 中重复。
- **P3-8 Prometheus live firing coverage in CI**：2026-12-20 完成（SPEC-0027 / `ALERT-COVERAGE-01-R1`；23/23 firing + registry guard）。

## 6. 已知限制（不得据此升级状态）

- 全仓不是 production Release；UAT 12-13-02 PASS 仅 UAT；生产 refund cutover、production secrets、Alertmanager receiver/on-call、production Release record 仍缺。
- `SPEC-0001` 是 historical；AC-27/27A 不作为当前 release evidence；AC-27 NOWB/LIVE 是 waiver，不是自动收敛。
- Payment：AC-C1/C2 等仍有 `有引用` 行（即使 gap 已关闭）；S3/S4、C4/C5 仍有缺口（owner lead/2026-12-31）；不得写“全 Payment verified”。
- AI 的 benchmark 与 hardening #2–#5 是观察项；生产就绪按 `AI-READY-UAT-01` = UAT，不等于全仓 Release。
- `docs/implementation/` 与历史 evidence 已移出当前树；当前只保留 [ADR-0005 偏差登记](archive/implementation-2026/adr-0005-deviation-register.md)；其余历史材料见 git history。`scope-cut` 在 SPEC-0002 history。

## 7. 来源与再核对

| 要核对什么 | 看哪里 |
|---|---|
| AC 状态 | 各 active Spec 验收表（0002 §15/§15.2；0013/0015/0016 各自）；0001 §16–17 仅历史 |
| 运行/裁决/冻结 | 代码/接口契约、Spec/ADR 的 Release/Gate record、相关 ADR |
| AI 进度 | [ai-roadmap](ai-roadmap.md) 表；[ai-hardening-review](ai-hardening-review.md) §Remaining |
| P0–P3 | [roadmap-status](roadmap-status.md) |
| 前端/秒杀/HA/Ambient | [frontend-plan](frontend-plan.md) §Implementation status；[seckill-design](seckill-design.md) 状态行；[production-ha](production-ha.md)；[istio-ambient](istio-ambient.md) |
| 半成品/方案 | [ADR-0005 偏差登记](archive/implementation-2026/adr-0005-deviation-register.md)；其余历史材料见 git history |
| 最近 UAT | [UAT-RELEASE-2026-12-13-02](lead/UAT-RELEASE-2026-12-13-02/record.md) |

再核对命令（不重复细节）：

```bash
git log -1 --oneline; git status --short; git log --oneline origin/main..HEAD
# 需要时再跑来源里的测试/评测命令，例如 make ai-rag-eval / go test ./internal/services/order ...
```

## 8. 建议顺序（不替代来源）

1. P0-4：生产 refund cutover、secret、Alertmanager receiver/on-call、production Release record；P1-7 是其中一项。
2. P1-8 的 S3/S4 与 C4/C5；P1-1R 的 AC-58/F-B 残余。
3. P2 的 AI hardening #2–#5、Seckill S4、Frontend 支付状态、HA/Ambient，以及 P3 deferred/文档债。
4. **完整 pilot**：2026-12-20 完成 SPEC-0027 / `ALERT-COVERAGE-01-R1`（P3-8）；后续可从剩余项选下一个独立、可复跑的项；不要选缺少权威来源的 §3.1 两项。
