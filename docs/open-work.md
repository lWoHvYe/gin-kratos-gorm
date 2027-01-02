# Open work — 剩余工作总览（快照，非权威）

> **快照**：2026-12-20 整理（核对至 2026-12-20 16:48 Asia/Shanghai；HEAD `2f694c5`）。上次完整快照：2026-12-11；2026-12-19 曾整理。本次按来源核对 2026-12-20 的 canonical merge，并把已完成/已关闭/已失效项从主表移出（见 §5）。2026-12-20 本次编辑前 `main` 相对 `origin/main` 为 **16 ahead / 0 behind**（本地领先、未推送；`git status --short` 为空）；本次文档修改尚未提交/推送，交付时需再确认。
>
> **本文件是视图，不是状态权威。** AC 只定义行为；本快照中的旧验证标签只是历史记录，不再作为当前验证或 Release 依据。当前验证判断看 Tasks/Review、代码/测试与实际证据；运行状态以代码/接口契约与 Spec/ADR 的 Release/Gate record 为准；裁决/冻结以相关 ADR/Spec 记录为准；AI/P0–P3 以 [ai-roadmap](ai-roadmap.md)、[roadmap-status](roadmap-status.md) 为准。冲突时以来源为准；不得用本文件声称已验收或 Release。
>
> **2027-01-01 AI Runtime v2 / 2A 更新**：SPEC-0039 已停止并由 mall-ai ADR-0002 supersede；AI 域 canonical specs（SPEC-0006..0011/0032/0038）已迁入 mall-ai 仓，本仓仅留指针；known-gaps 分类快照见 mall-ai `docs/open-work.md`；SPEC-0040（阶段 1）正在 mall-ai 实施。本快照中的旧 AI 条目仅保留为历史视图，不再作为 AI 当前状态依据。
>
> **2026-12-31 治理更新：** ADR-0055 已获 human 批准，旧 Spec 的 AC 验证表已清理；本快照中的“已验证/未验证/有引用”只保留为当时的历史记录，不重新解释为当前结论。
>
> **维护方式**：不随每次 change 更新。只在 P0/P1 关闭或新增、来源状态实质变化、或快照已误导时更新。平时看来源；需要时看本文件。

## 0. 一句话现状

- **Spec**：`SPEC-0002` active；AC-61/62/69/71 已验证（AC-61/71 有人类 waiver；其余见 Spec §15）。`SPEC-0001` historical（AC-27/27A 不作为当前 Release evidence）。`SPEC-0013/0015/0016` approved，Refund UAT SCOPED-PASS。
- **OPS-TOOL**：S1–S5 已落；AC-62/69/71 已验证；生产 Release/secret/部署/Release record 未完成。生产 cutover 与生产 Release 仍阻断全仓 Release。
- **Refund**：`REFUND-IMPLEMENT-01` UAT **RELEASED (SCOPED-PASS)**；最近 UAT 批次为 [UAT-RELEASE-2026-12-13-02](lead/UAT-RELEASE-2026-12-13-02/record.md)（candidate `6150a53`，CI success）。生产 cutover 未执行，`REFUND_ORCHESTRATOR_ENABLED` 默认关；**全仓仍 NOT production RELEASE**。
- **AI**：Phase 1–5/7 done；6/8/9 partial；Phase 10 deferred；AI 模块 Spec/ADR baseline 已批准。2026-11-29 `AI-READY-UAT-01`：生产就绪 = UAT；#1–#5 hardening 与 6/8/9 作观察项，不等于 Release。
- **UAT**：`UAT-RELEASE-2026-12-13-02` 为最近 UAT Release；仅 UAT，**不是生产 Release**；生产 blockers 见 §1 P0-4。
- **治理**：`GOV-SPECKIT-REALIGN-01`（ADR-0045）已执行，回到 Spec Kit 原生默认流程并收缩自建工具；旧 `GOV-SPECKIT-FLOW-01/02` 的记录仅作历史。见 AGENTS.md / docs/guides/spec-guide.md / docs/guides/high-risk-review.md。
- **Spec 权威**：ADR-0046（domain-canonical Living Spec + change packet）与 ADR-0047（delta/AC 历史结构约定）已于 2026-12-20 ACCEPTED；canonical 归属以 [specs/README.md](../specs/README.md) 的 canonical inventory 为准。当前已登记 inventory canonical SPEC-0028 v0.2.0、fulfillment canonical SPEC-0030 v1.0.0（20 AC 未验证）、seckill canonical SPEC-0004 v1.1.0（并入 SPEC-0025）；SPEC-0024 已 merged（Release `INV-44-MULTI-01-R1`）。

## 1. P0 — 人类/收尾

| # | 事项 | 来源 | 状态 | 下一步 | 谁 |
|---|---|---|---|---|---|
| P0-4 | **生产 Release** | [UAT-RELEASE-2026-12-13-02](lead/UAT-RELEASE-2026-12-13-02/record.md)；[前次 UAT record](lead/UAT-RELEASE-2026-12-13/record.md) | 未做：仅 UAT PASS；全仓 **NOT production RELEASE**；OPS-TOOL 无生产 Release | 生产 refund cutover、production secrets、Alertmanager receiver/on-call、真实 Payment/Fulfillment 联调（如仍需）、production Release record | 人类/owner |

## 2. P1 — 高优先（仍未关闭）

| # | 事项 | 来源 | 状态 | 下一步 |
|---|---|---|---|---|
| P1-1R | **SPEC-0002 §15 残余口径复核（原 AC-58 / “F/B 12 条”）** | [SPEC-0002 §15](../specs/0002-payment-settlement-admission/spec.md)、[SPEC-0030 §4.1](../specs/0030-fulfillment/spec.md) | 2026-12-20 更正：**AC-58 已 `historical`**（superseded by SPEC-0030 FULFILL-AC-11；映射见 §4.1 / SPEC-0002 §15.2/§15.3），不再是 current `有引用`；AC-21/22/35/37/57/58/59 共 7 条 fulfillment-specific 旧 AC 已 historical。旧“F/B 12 条”在本文件外无来源，**需复核**：§15.2 现余 8 条（AC-14/28/29/30 已验证，AC-25/27/31/32 有引用） | 复核“F/B 12 条”原来源与残余范围（标注需复核，不得照旧）；T5 收口不替代这些剩余项 |
| P1-7 | **生产 refund cutover** | [SPEC-0016 §9](../specs/0016-refund-orchestrator/spec.md) / Release record | UAT only；flag 默认关 | 生产 flag on/drain + split TRUNCATE + E2E + 生产 Release record（归 P0-4） |
| P1-8 | **Payment refund AC 残余** | SPEC-0013 §7/§10、SPEC-0015 §7/§10 | 2026-12-20 核对仍成立：gap C1/C2/C3 已关闭（`PAY-IDEM-EVIDENCE-01`、`PAY-C7C8-01`；AC-C7/C8 已验证）；AC-C1/C2 仍 **有引用**；AC-S3/S4 仍 **有引用** + known gap；gap C4/C5 仍开放（owner lead/2026-12-31） | S3/S4 证据与 gap C4/C5 收口；不再把 C7/C8 当 gap |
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
| P2-6 | **Seckill S4** | [SPEC-0004 §3.4/§4.1](../specs/0004-seckill/spec.md)、[SPEC-0025](../specs/0025-seckill-reconcile-repair/spec.md)、[seckill-design](seckill-design.md) | **自动对账切片已完成**：SPEC-0025 已 merged into SPEC-0004（v1.1.0；Release `SECKILL-S4-RECONCILE-01-R1`；SECK-AC-1..9 已验证；旧 AC-SECK-11 historical）。S4 未全清：**HA/load/WAF/k6/chaos/runbook 仍开放**（SPEC-0025 非目标/known limitations） | 按 seckill-design 补 HA/负载/WAF/k6/runbook；不得把整个 S4 标为完成 |
| P2-7 | **Frontend C-end** | [frontend-plan](frontend-plan.md) | 缺货选择/退款进度已收口（`D01-SHORTAGE-C-END`）；支付状态同步/售后创建 UI 仍有缺口 | 支付状态同步；其余按 frontend-plan follow-ups |
| P2-12 | **HA/Ambient 落地** | [production-ha](production-ha.md)、[istio-ambient](istio-ambient.md) | 目标/opt-in runbook | 确认当前部署状态；按需启用 |

### 3.1 来源已删除，需重新立案确认

| # | 事项 | 说明 |
|---|---|---|
| P2-8 | `aftersales-0012` 拆分链 | 原 `docs/implementation/aftersales-0012-remediation.md` 已被 process 清理删除（git history: `a26b6a0` 引入、`b4232a0` 删除）；当前无权威来源，不再当作可直接执行的 open item；如仍需，重新立 Spec/change |
| P2-11 | phase-legacy Batch A/B/C | 原 phase-legacy 计划已删除；不再跟踪本项，如仍有需求请重新给出来源 |

## 4. P3 — 未来/低优先（仍未关闭）

| # | 事项 | 来源 | 状态 |
|---|---|---|---|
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
| P3-16 | **`LEGACY-24H-MULTI-01`** | [SPEC-0018 §13](../specs/0018-order-lifecycle/spec.md) / [SPEC-0028](../specs/0028-inventory/spec.md)（SPEC-0024 §2/§9 为已合入 change packet） | 仍开放：legacy_24h 多组仍不写 release（SPEC-0024 merge 不解决）；owner lead，expiry 2026-12-31 |

## 5. 整理移出（已完成/已关闭/已失效，不再作为 open）

**2026-12-20 新增（canonical / 治理 / merge）：**

- **P3-1 AI Turn/Action v1**：**已发布（Release `AI-TURN-ACTION-01-R1`，SPEC-0032 / ADR-0050，human 2026-12-20）**；合入 SPEC-0007 v1.1.0 与 SPEC-0006 v1.1.0，`AC-AIC-10` historical → `AI-TA-11`，admin Chat UI 已交付；已从 P3 开放表移出。

- **P2-10 `INV-44-MULTI-01`**：已 merged（2026-12-20）into SPEC-0018 §13（Order 侧 INV44-AC-1/2/4/5，verified）、SPEC-0028 §3.4/§4（Inventory 侧 INV44-AC-3/4/6，verified）与 SPEC-0002 §3 INV-44 指针（Release `INV-44-MULTI-01-R1`；SPEC-0024 保留为 change packet）。不再是 pilot in flight。
- **inventory canonical**：SPEC-0028 approved v0.2.0（2026-12-20）；G2/G3/G4 已修复，G5 由 ADR-0048 修正（ACCEPTED 2026-12-20），G4 由 SPEC-0031/ADR-0049 关闭，G7 closed by SPEC-0024 merge；AC/known gaps 见 SPEC-0028。
- **fulfillment canonical**：SPEC-0030 approved v1.0.0（2026-12-20；Release `FULFILLMENT-CANONICAL-01-R1`，as-is；20 条 FULFILL-AC 全部 `未验证`）。SPEC-0002 的 7 条 fulfillment-specific 旧 AC（AC-21/22/35/37/57/58/59）已 `historical`（映射见 SPEC-0030 §4.1 / SPEC-0002 §15.2）；SPEC-0002 整体未被替代，Order 侧规则保留。
- **治理 / canonical 政策**：ADR-0046（Spec 权威：domain-canonical Living Spec + change packet）与 ADR-0047（delta / AC 历史状态约定）均 ACCEPTED 2026-12-20（Release `GOV-SPEC-AUTHORITY-01-R1` / `GOV-SPEC-AUTHORITY-02-R1`）。
- **Seckill S4 自动对账**：SPEC-0025 已 merged into SPEC-0004（v1.1.0；Release `SECKILL-S4-RECONCILE-01-R1`；SECK-AC-1..9 已验证；旧 AC-SECK-11 historical）。S4 的 HA/load/WAF/k6/runbook 仍开放，保留在 §3 P2-6。

**此前整理（保留）：**

- **P0-1 推送**：2026-12-19 核对时 `main...origin/main` = 0/0；**2026-12-20 复核 main 领先 origin/main 16 commits（未推送）**，见顶部快照。最新治理 commit 的 CI 未在本地确认；UAT 记录的 CI success 属于当日 candidate；本次整理 commit 还未推送。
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
- fulfillment-specific 旧 AC（SPEC-0002 AC-21/22/35/37/57/58/59）已 `historical`/superseded by SPEC-0030（2026-12-20）；不得再称 AC-58 current `有引用`。SPEC-0030 的 20 条 FULFILL-AC 全部 `未验证`。
- Payment：AC-C1/C2 等仍有 `有引用` 行（即使 gap 已关闭）；AC-S3/S4 仍有 `有引用`，gap C4/C5 仍开放（owner lead/2026-12-31）；不得写“全 Payment verified”。
- AI 的 benchmark 与 hardening #2–#5 是观察项；生产就绪按 `AI-READY-UAT-01` = UAT，不等于全仓 Release。
- `docs/implementation/` 与历史 evidence 已移出当前树；当前只保留 [ADR-0005 偏差登记](archive/implementation-2026/adr-0005-deviation-register.md)；其余历史材料见 git history。`scope-cut` 在 SPEC-0002 history。

## 7. 来源与再核对

| 要核对什么 | 看哪里 |
|---|---|
| canonical 归属/状态 | [specs/README.md](../specs/README.md) canonical inventory（ADR-0046/47） |
| 验证判断 | 受影响 AC 的行为、Tasks 与 Review 结论、代码/测试/实际证据；旧 Spec 验收表的状态仅作历史 |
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
2. P1-8 的 S3/S4 与 C4/C5（按 SPEC-0013 §7 / SPEC-0015 §7 核对）；P1-1R 原 AC-58 已 historical，残余“F/B 12 条”需按 §15.2 复核。
3. P2 的 AI hardening #2–#5、Seckill S4 剩余 HA/load/WAF/k6/runbook、Frontend 支付状态、HA/Ambient，以及 P3 deferred/文档债。
4. **完整 pilot**：2026-12-20 完成 SPEC-0027 / `ALERT-COVERAGE-01-R1`（P3-8）与 INV-44（P2-10）合并；后续可从剩余项选下一个独立、可复跑的项；不要选缺少权威来源的 §3.1 两项。

## 阶段 5 前置闸移交（2027-01-02，root 登记）

- ~~**BFF 客户端超时对齐**~~ — **代码与本地验证闭环（2027-01-02），真栈 UAT 验收② 待补**：本仓 bug extension `bff-ai-timeout`（assess→fix→test）：admin HITL unary（Start/Check/Resume/Abort + 兜底 Abort + confirm 链业务保存）改为 30s `WithoutCancel` 调用级预算；admin-web `AiChatView` 仅 `done` 终结帧后启用“发起审核”（消除 Start 409 竞态用户面），error/断流保持 disabled 并引导重生成。核清：本仓无 kratos 客户端 1s 默认（原生 grpc-go），当时 1s 截断源在 mall-ai 服务端已修；真实缺陷是 HITL 寄生 15s 全局。gateway 侧核对无需改（chat 120s、SubmitFeedback 5s 已显式；cart-draft 快调用）。brief：mall-ai `specs/0045-hitl-v2/cross-repo/bff-ai-timeout.md`；SPEC-0022 §3 已同步。真栈 UAT E2E 同 head×2 迁移至**观察窗任务 OBS-W1**（§10.39：与 mall-ai 默认面三轮复证合并执行，deadline=阶段 6 开工前，逾期转书面延后）。**OBS-W1 复证完成（2027-01-02，root 一次起栈）**：`frontend/e2e/admin-ai-turn-action.spec.ts` 4 例 ×2 同 head 全绿（run1 `4 passed (42.2s)` / run2 `4 passed (37.8s)`，rc=0；head 前后=gin `09d7f5bc`，被测代码面=镜像 `26f5f623`+文档差 0 实证；confirm 链 15.1/12.8s 入 30s 预算，Start-fail 单次调用+`{action_id,turn_id}` 键集断言，close-fail 重试收敛 SAVED）——**真栈 UAT 验收②闭合**，数据与披露见 pilot §10.41 / mall-ai 0045 spec 观察窗复证 addendum。
- ~~**storefront-ai-context SSR fetch route-mock 绕过**~~ — **OBS-W1 同栈评估完成（2027-01-02）**：本项为前端测试环境债（Nuxt SSR 服务端 fetch 不经浏览器 page.route 层），与 BFF 超时修复无关——修复未触 storefront 面（§10.39 会话 B 核清 gateway 无需改），本次 UAT 亦不含该 spec，债**维持在册**（owner gin/frontend，随阶段 6 或前端测试基建专项处理，不随本窗销账）。
- ~~**`contracts/ai v1.4.0` 换绑联调收尾**~~ — **DONE（2027-01-02 root）**：require v1.1.0→v1.4.0，tidy+build+bff/gateway/admin 全绿、consumer CDC 过、`--require-tag` PASS、TS 工件再生 diff 恰为 optional `agent` 枚举（纯 additive 实证）。
