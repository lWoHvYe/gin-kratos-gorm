# Spec Backfill（模块化全仓覆盖）

> 非规范；冲突以宪法/AGENTS 为准。目标：把已有代码的模块补成**可判定的模块 Spec**，让 Spec Kit 能在 brownfield 上按 feature 使用。

## 1. 模型

- 全仓 Spec = `specs/` 下**多份模块/feature Spec**，不是一份大文档。
- 一个模块 = 一个**变更边界 + owner**，不是文件夹/包。
- 模块 Spec 是 as-is 基线；本次 change 是 delta。
- `specs/<module>/spec.md` 是 canonical；plan/tasks 可保留并提交。
- 模块过大（>20 AC / >5 页）拆成子模块；过小合并到所属域。

## 2. 模块清单（当前仓库）

| 服务 | Go/测试 | 风险 | 现有 Spec/ADR | 回填优先级 |
|---|---:|---|---|---|
| order | 92/59 | 高 | SPEC-0002/0001、ADR-0007/0005 | 高（已在 active Spec 覆盖，不先做） |
| payment | 24/16 | 高 | SPEC-0002、ADR-0007 | 高（已覆盖，不先做） |
| aftersales | 20/11 | 高 | SPEC-0002、ADR-0007 | 高（已覆盖，不先做） |
| inventory | 36/17 | 高 | SPEC-0001/0002、ADR-0005/0007 | 高（已覆盖，不先做） |
| fulfillment | 14/7 | 高 | SPEC-0001、ADR-0005 | 高（已覆盖，不先做） |
| **seckill** | **12/3** | **高** | 无 active Spec；ADR 仅提及 | **Pilot 1** |
| ai | 41/17 | 中高 | 无 active Spec | 后续 |
| **catalog** | **8/4** | **中** | 无 active Spec | **Pilot 2** |
| pricing | 14/4 | 中 | 无 active Spec | 候选 |
| cart | 5/2 | 中 | 无 active Spec | 候选（可能太小） |
| identity | 4/1 | 中 | 无 active Spec | 候选 |
| gateway | 19/3 | 中高 | 无 active Spec | 候选 |
| admin | 17/4 | 中 | 无 active Spec | 候选 |

> Pilot 选择原则：**高风险 + 无 active Spec + 边界清晰 + 可在一轮内完成**。seckill/catalog 满足；order/payment 等已被 SPEC-0002 覆盖，不先回填以免双权威。

## 3. 回填流程

1. **圈模块**：写边界、owner、上下游、不做什么；一个 change 目标。
2. **还原 as-is**：从代码/测试/ADR/ops 提取当前行为；只写本次模块必须为真的行为，不写代码 walkthrough。
3. **写 Spec**：目标/非目标、行为、AC、状态所有权、接口/事件/schema、异常/恢复、兼容/回滚、未决。
4. **AC**：每条可判定；指向 test/contract/metric/oracle；无测试标 `未验证`；新增/变更 AC + 触碰行为回归 AC。
5. **ADR**：只在不可逆/跨服务/迁移/状态机/技术选型时写；无则写“无 ADR + 理由”；回填标 `inferred/unknown`，不编造备选。
6. **契约 B**：审查者审 Spec/ADR；确认边界、AC、状态所有权、未决；不审实现。
7. **进入 Spec Kit**：模块 Spec + plan/tasks；后续 change 用 `specify/plan/tasks/implement` 做 delta。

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
| AC | behavior | check type | check ref | status |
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
- 每个 AC 至少一个 check ref；没有则 `未验证`，不得 `已验证`。
- 高风险（钱/库存/权限/跨服务/迁移）AC 必须有负例/并发/故障或等价 oracle。
- ADR 只记决策，不写代码说明；一页一决策；旧 ADR 用新 ADR supersede。
- 回填 ADR 标 `backfilled`：未知备选/历史理由写 `inferred/unknown`，不假装完整。
- 不把历史偶然写成契约；无法判断的进 `[NEEDS CLARIFICATION]`/人类裁决。

## 6. Drift 控制

- 模块 Spec 必须有 owner；无 owner 不进入“已覆盖”。
- 任何触碰模块的 change 必须更新对应 Spec/AC；check ref 失效时 AC 降级。
- `specs/README.md` 维护模块索引：module -> spec -> owner -> status。
- 每季度抽样：Spec 行为 vs 代码/测试；漂移项进 known gap，不静默。
- 过程材料（evidence/review）仍 `.tmp`；模块 Spec/plan/tasks 提交。

## 7. Pilot

### Pilot 1 — seckill（高风险）

- 范围：秒杀库存预留/发布/过期/DLQ/对账；不含 order/payment 全链路。
- 输入：`internal/services/seckill/**`、3 个测试、相关 ADR/ops。
- 输出：`specs/0004-seckill/spec.md`（as-is + AC + 状态所有权 + 未知项）；必要时 ADR。
- 估算：discovery 2–3h；Spec 2–3h；契约 B 1–2h；合计 **0.5–1.5 人日**。
- 退出：Spec 契约 B PASS；AC 均有 check ref 或标未验证；未知项有 owner/expiry。

### Pilot 2 — catalog（中）

- 范围：商品/SKU 读模型、游标、库存投影消费；不含 inventory 写入。
- 输入：`internal/services/catalog/**`、4 个测试、`stock_consumer.go`/`stock_projection`。
- 输出：`specs/0005-catalog/spec.md`；如涉及跨服务投影，补 ADR 或明确“无 ADR + 理由”。
- 估算：discovery 1–2h；Spec 1–2h；契约 B 1h；合计 **0.5–1 人日**。
- 退出：同上；与 inventory/order 的边界写清。

### 共同指标

- 模块 Spec 页数/AC 数；
- AC 有 check ref 比例；
- 未知/歧义决策数；
- 契约 B blocker 数；
- 实际耗时 vs 估算；
- 回填后第一次 change 的 spec 复用情况。

### 停止条件

- 实际耗时 > 2x 估算；
- >30% AC 无 check ref 且无 owner/expiry；
- Spec 变成代码 walkthrough；
- 找不到 owner；
- 回填后第一次 change 仍需重写 Spec。

## 8. 不做

- 不一次性回填全仓；
- 不按文件夹/包拆模块；
- 不把代码当 Spec；
- 不伪造 ADR 备选/历史；
- 不给无 owner 的模块发“已覆盖”；
- 不把 evidence/review 提交进 repo。

## AI 模块回填

| 模块 | 文件 | 风险 | 顺序 |
|---|---|---|---|
| ai-tools-hitl | tools/cart_draft/adk_hitl | 高 | 1 |
| ai-chat | service/session/context/tool_stream/agent | 高 | 2 |
| ai-rag | rag/consumer/reconcile/lazy | 中高 | 3 |
| ai-provider | provider/breaker/limiter/usage | 中 | 4 |
| ai-knowledge | quality/policy/preferences/feedback | 中 | 5 |
| ai-ops-brief | ops_brief/scheduler | 低 | 6 |

- 顺序：写安全先于对话；对话依赖 tools/provider；RAG 依赖 catalog；knowledge 独立；ops brief 最后。
- 每个模块 discovery -> `specs/<id>/spec.md`（as-is + AC + known gaps）-> 命中 ADR -> 契约 B -> baseline。
- 不把 `internal/services/ai` 当一个模块；不启动实现，除 Spec/ADR/discovery。
