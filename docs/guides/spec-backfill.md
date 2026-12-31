# Spec Backfill（模块化全仓覆盖）

> 非规范；冲突以宪法/AGENTS 为准。目标：把已有代码的模块补成**可判定的模块 Spec**，让 Spec Kit 能在 brownfield 上按 feature 使用。
>
> **状态快照：2026-12-20（核对 HEAD `2f694c5`）。** 本文件是回填**计划/完成记录**的非规范视图，不是模块行为契约：canonical 归属/状态以 [specs/README.md](../../specs/README.md) 的 canonical inventory 与各 `specs/<id>/spec.md` 为准（ADR-0046/47）；本文件不写 AC/Release，也不得据此声称已验证。
>
> **2026-12-31 后续：** 本次 AC 治理调整（ADR-0055，Proposed，待 human 批准）取消当前 AC 验证台账；本文件中的旧回填记录、Pilot 指标和历史 AC 文本原样保留，不得据此导出新的验证结论。新的回填/变更按 [spec-guide.md](spec-guide.md) §3 执行，不重建 AC 验证台账。

## 1. 模型

- 全仓 Spec = `specs/` 下**多份模块/feature Spec**，不是一份大文档。
- 一个模块 = 一个**变更边界 + owner**，不是文件夹/包。
- 模块 Spec 是 as-is 基线；本次 change 是 delta。
- 一个 capability 只有一份 canonical（长期行为权威，见 specs/README canonical inventory）；新 feature 的 `specs/<id>/spec.md` 是 change packet，Release 时合回 canonical、保留旧条款原文并写明确的 `superseded_by` 映射（ADR-0046/47/55）；plan/tasks 可保留并提交。
- 模块过大（>20 AC / >5 页）拆成子模块；过小合并到所属域。

## 2. 模块清单（当前仓库）

> 2026-12-20 按 [specs/README.md](../../specs/README.md) canonical inventory 核对：除明确缺口 observability/alerts 外，当前 inventory 所列 capability 均已有 canonical（0019–0023 于 2026-12-13 approved backfill；0024/0025/0029/0031 已合并为 change packet）。原 Pilot 1/2 已完成，不再作为待办。Go/测试文件数为 2026-12-20 核对（`internal/services/<服务>/**` 下非 `_test.go`/`_test.go` 文件数，仅规模参考）。

| 服务 | Go/测试 | 风险 | 现有 Spec/ADR | 回填状态 |
|---|---:|---|---|---|
| order | 50/91 | 高 | SPEC-0018 v1.2.0（canonical；含 2026-12-13 addendum 与 2026-12-20 SPEC-0024 Order 侧 merge）、SPEC-0002（Order 侧规则）/0001（historical）、ADR-0007/0005 | **canonical 已建立**：§12 addendum 已补 ownership/event matrix/接口/异常；AC 仍有 `有引用`/`未验证`，不等于已验证（旧 “11 AC/3 切片、无模块总表、需 as-is audit” 口径已过时） |
| payment | 14/33 | 高 | SPEC-0002 v1.13.3（canonical frozen）、SPEC-0013 v1.1、SPEC-0015 v1.1、SPEC-0016 v1.1、ADR-0007 | **canonical 已建立**：0013/0015 addenda 与 0016 REFUND-API-01 已 applied（2026-12-13）；AC 多为 `有引用`，部分 `未验证`/`historical`；仍不声称“已审计/已验证”，gap 见 0013 §7、0015 §7；0002 §15.2 的 fulfillment-specific 7 条 AC 已 historical/superseded by SPEC-0030 |
| aftersales | 11/19 | 高 | SPEC-0023 v1.0.0（canonical，2026-12-13 approved）、跨边界 SPEC-0002/0016、ADR-0007 | **已完成回填（canonical baseline）**：after-sale lifecycle 独立 Spec 已 approved 1.0.0；AC 保守（`有引用`/`未验证`），known gaps 见 SPEC-0023 §7 |
| inventory | 19/20 | 高 | SPEC-0028（2026-12-20 approved canonical，v0.2.0；含 SPEC-0024/0031/0029 增量）；ADR-0005/0007/0042/0048/0049 | **已完成回填**（canonical）；AC/known gaps 见 SPEC-0028 §4/§8 |
| fulfillment | 8/8 | 高 | SPEC-0030（2026-12-20 approved canonical，v1.0.0）；ADR-0005/0007/0014/0026 | **已完成回填**（canonical）；20 条 FULFILL-AC 仍 `未验证`；SPEC-0002 的 7 条 fulfillment-specific 旧 AC 已 `historical`（§4.1）；SPEC-0001 仅 historical，SPEC-0002 保留 Order 侧规则 |
| seckill | 9/5 | 高 | SPEC-0004 v1.1.0（canonical；2026-12-20 合入 SPEC-0025） | 已完成（Pilot 1）；S4 自动对账已合入（SECK-AC-1..9 已验证）；S4 的 HA/load/WAF/k6/runbook 仍开放，见 open-work P2-6 |
| ai | 24/25 | 中高 | SPEC-0006–0011（backfill approved 1.0.0） | 已完成（6 个模块，2026-12-03 baseline） |
| catalog | 4/4 | 中 | SPEC-0005（backfill approved 1.0.0） | 已完成（Pilot 2） |
| pricing | 10/5 | 中 | SPEC-0017（approved 1.0；代码待实现） | 契约已覆盖；不是回填候选 |
| **cart** | 3/3 | 中 | SPEC-0020（canonical；approved 1.0.0，2026-12-13 backfill） | **已完成回填**（baseline；AC 保守，未验证/有引用） |
| **identity** | 4/5 | **高（认证/权限）** | SPEC-0019（canonical；approved 1.0.0，2026-12-13 backfill） | **已完成回填**（baseline；AC 保守，未验证/有引用） |
| gateway | 17/7 | 中高 | SPEC-0021（canonical；approved 1.0.0，2026-12-13 backfill） | **已完成回填**（BFF 边界；AC 保守） |
| admin | 16/10 | 中 | SPEC-0022（canonical；approved 1.0.0，2026-12-13 backfill） | **已完成回填**（内部 BFF；AC 保守） |

> 选择原则（历史）：**高风险 + 无 active Spec + 边界清晰 + 可在一轮内完成 + 不与现有 Spec 争权威**。2026-12-13 后 identity/cart/gateway/admin/aftersales 均已有 canonical，当前不再有“下一批候选”（见 §7.1）。

**覆盖率（2026-12-20，按 [specs/README.md](../../specs/README.md) canonical inventory）**：除明确缺口 observability/alerts 外，当前 inventory 所列 capability 均已有 canonical：seckill/catalog/AI×6（SPEC-0004–0011）、order-lifecycle（SPEC-0018）、payment（SPEC-0002/0013/0015/0016）、inventory（SPEC-0028 v0.2.0）、fulfillment（SPEC-0030 v1.0.0）、identity/cart/gateway/admin/aftersales（SPEC-0019–0023，2026-12-13 approved 1.0.0）。**回填 baseline 不等于 AC 已验证**：多数 AC 仍是 `有引用`/`未验证`，known gaps 未关闭；order/payment addenda 已 applied，SPEC-0002 的 7 条 fulfillment-specific AC 已 `historical`（SPEC-0030 §4.1）。SPEC-0024/0025/0029/0031 已并入 canonical，仅作 change packet；observability/alerts 仍无 canonical（SPEC-0027 merge pending）。

## 3. 回填流程

1. **圈模块**：写边界、owner、上下游、不做什么；一个 change 目标。
2. **还原 as-is**：从代码/测试/ADR/ops 提取当前行为；只写本次模块必须为真的行为，不写代码 walkthrough。
3. **写 Spec**：目标/非目标、行为、AC、状态所有权、接口/事件/schema、异常/恢复、兼容/回滚、未决。
4. **AC**：每条可判定，只写目标行为；验证工作进入 Tasks（含必要的人工/真实环境确认），Review 判断是否充分；不写当前 AC 验证状态、检查类型或 check refs，不把旧台账值当新验证。
5. **ADR**：只在不可逆/跨服务/迁移/状态机/技术选型时写；无则写“无 ADR + 理由”；回填标 `inferred/unknown`，不编造备选。
6. **独立审查**：高风险时按 [high-risk-review.md](high-risk-review.md) 做独立审查；确认边界、AC、状态所有权、未决；审查者不审实现。
7. **进入 Spec Kit**：模块 Spec + plan/tasks；后续 change 走 `specify → (clarify) → plan → (checklist) → tasks → analyze → implement → converge`，缺陷走官方 bug extension。

## 4. 模块 Spec 最小模板

```text
# <module> — as-is module contract
status: backfilled | approved
owner: <role>
version/base: <commit>
scope: <bounded context / services / tables / events>
non-goals: <explicit>
behavior: <must-be-true, no code walkthrough>
AC:
| AC | 验收标准 |
ownership: <state -> unique writer>
interfaces: <proto/event/schema/error>
exceptions: <timeout/retry/duplicate/partial/crash>
compatibility/rollback: <if applicable>
known gaps: <owner/expiry>
ADR: <links or "none + reason">
backfill: <confidence/unknown decisions>
```

## 5. AC / ADR 规则

- AC 必须能判“是/否”；写不出判据的不是 AC。
- 不要求在 Spec 中为 AC 建 check-ref/状态映射；行为变更的测试、集成和人工验证进入 Tasks，由 Review 判断充分性。
- 高风险（钱/库存/权限/跨服务/迁移）AC 必须有负例/并发/故障或等价 oracle。
- ADR 只记决策，不写代码说明；一页一决策；旧 ADR 用新 ADR supersede。
- 回填 ADR 标 `backfilled`：未知备选/历史理由写 `inferred/unknown`，不假装完整。
- 不把历史偶然写成契约；无法判断的进 `[NEEDS CLARIFICATION]`/人类裁决。

## 6. Drift 控制

- 模块 Spec 必须有 owner；无 owner 不进入“已覆盖”。
- 任何触碰模块的 change 必须更新对应 Spec/AC 的行为与验证任务；旧 check ref/状态只作历史，不因引用失效而新建状态台账。
- `specs/README.md` 维护 canonical inventory：capability -> canonical spec -> status；change packet 单独列出（ADR-0046/47）。
- 每季度抽样：Spec 行为 vs 代码/测试；漂移项进 known gap，不静默。
- 过程材料（evidence/review）仍 `.tmp`；模块 Spec/plan/tasks 提交。

## 7. Pilot（已完成）

> 本节是 2026-12-20 前后的历史完成记录与当时指标；其中 check-ref 比例/退出条件不作为现行要求，现行规则见 §3。

### Pilot 1 — seckill（高风险）

- 状态：**已完成**。`specs/0004-seckill/spec.md` approved 1.0.0（backfill）；research 见同目录 `research.md`。
- 范围：秒杀库存预留/发布/过期/DLQ/对账；不含 order/payment 全链路。
- 输入：`internal/services/seckill/**`、3 个测试、相关 ADR/ops。
- 输出：`specs/0004-seckill/spec.md`（as-is + AC + 状态所有权 + 未知项）；必要时 ADR。
- 估算：discovery 2–3h；Spec 2–3h；独立审查 1–2h；合计 **0.5–1.5 人日**。
- 退出：Spec 独立审查 PASS；AC 均有 check ref 或标未验证；未知项有 owner/expiry。

### Pilot 2 — catalog（中）

- 状态：**已完成**。`specs/0005-catalog/spec.md` approved 1.0.0（backfill）；research 见同目录 `research.md`。
- 范围：商品/SKU 读模型、游标、库存投影消费；不含 inventory 写入。
- 输入：`internal/services/catalog/**`、4 个测试、`stock_consumer.go`/`stock_projection`。
- 输出：`specs/0005-catalog/spec.md`；如涉及跨服务投影，补 ADR 或明确“无 ADR + 理由”。
- 估算：discovery 1–2h；Spec 1–2h；独立审查 1h；合计 **0.5–1 人日**。
- 退出：同上；与 inventory/order 的边界写清。

### 共同指标

- 模块 Spec 页数/AC 数；
- AC 有 check ref 比例；
- 未知/歧义决策数；
- 独立审查 blocker 数；
- 实际耗时 vs 估算；
- 回填后第一次 change 的 spec 复用情况。

### 停止条件

- 实际耗时 > 2x 估算；
- >30% AC 无 check ref 且无 owner/expiry；
- Spec 变成代码 walkthrough；
- 找不到 owner；
- 回填后第一次 change 仍需重写 Spec。

## 7.1 后续（2026-12-20：回填候选已完成）

原 2026-12-12 的“下一批候选”identity/cart/gateway/admin/aftersales 均已有 canonical Spec（SPEC-0019–0023，approved 1.0.0，2026-12-13），不再是待回填项；当前不排“下一批回填”。

- identity（SPEC-0019）、cart（SPEC-0020）、gateway（SPEC-0021）、admin（SPEC-0022）、aftersales（SPEC-0023）：回填 baseline 已 approved，AC 保守（`有引用`/`未验证`），known gaps 见各 Spec，需按 owner/expiry 复核与验证。
- inventory（SPEC-0028 v0.2.0）与 fulfillment（SPEC-0030 v1.0.0）已是 canonical；fulfillment 20 条 FULFILL-AC 全部 `未验证`。
- observability/alerts 仍无 canonical（SPEC-0027 是 pending change packet）；下一个 alert change 前先建立 canonical。

以上只是计划视图，不构成 AC/Release 结论；是否关闭/验证以 [specs/README.md](../../specs/README.md) 与 canonical Spec 为准。

## 8. 不做

- 不一次性回填全仓；
- 不按文件夹/包拆模块；
- 不把代码当 Spec；
- 不伪造 ADR 备选/历史；
- 不给无 owner 的模块发“已覆盖”；
- 不把 evidence/review 提交进 repo。

## AI 模块回填（已完成，2026-12-03 baseline）

| 模块 | 文件 | 风险 | 顺序 | 状态 |
|---|---|---|---|---|
| ai-tools-hitl | tools/cart_draft/adk_hitl | 高 | 1 | SPEC-0006 approved 1.0.0 |
| ai-chat | service/session/context/tool_stream/agent | 高 | 2 | SPEC-0007 approved 1.0.0 |
| ai-rag | rag/consumer/reconcile/lazy | 中高 | 3 | SPEC-0008 approved 1.0.0 |
| ai-provider | provider/breaker/limiter/usage | 中 | 4 | SPEC-0009 approved 1.0.0 |
| ai-knowledge | quality/policy/preferences/feedback | 中 | 5 | SPEC-0011 approved 1.0.0 |
| ai-ops-brief | ops_brief/scheduler | 低 | 6 | SPEC-0010 approved 1.0.0 |

- 顺序：写安全先于对话；对话依赖 tools/provider；RAG 依赖 catalog；knowledge 独立；ops brief 最后。
- 每个模块 discovery -> `specs/<id>/spec.md`（as-is + AC + known gaps）-> 命中 ADR -> 必要时高风险独立审查 -> baseline。
- 不把 `internal/services/ai` 当一个模块；不启动实现，除 Spec/ADR/discovery。
- 2026-12-12 核对：6 个模块均已 approved 1.0.0（SPEC-0006–0011）；本节保留为历史计划，不再新增 AI 模块 Spec，除非出现新边界。
