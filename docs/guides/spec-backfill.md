# Spec Backfill（模块化全仓覆盖）

> 非规范；冲突以宪法/AGENTS 为准。目标：把已有代码的模块补成**可判定的模块 Spec**，让 Spec Kit 能在 brownfield 上按 feature 使用。
>
> **状态快照：2026-12-13（核对 HEAD `96ba285`）。** 本文件是回填**计划/清单**的主视图，不是模块行为契约：模块状态以 [specs/README.md](../../specs/README.md) 与各 `specs/<id>/spec.md` 为准；本文件不写 AC/Release，也不得据此声称已验证。

## 1. 模型

- 全仓 Spec = `specs/` 下**多份模块/feature Spec**，不是一份大文档。
- 一个模块 = 一个**变更边界 + owner**，不是文件夹/包。
- 模块 Spec 是 as-is 基线；本次 change 是 delta。
- `specs/<module>/spec.md` 是 canonical；plan/tasks 可保留并提交。
- 模块过大（>20 AC / >5 页）拆成子模块；过小合并到所属域。

## 2. 模块清单（当前仓库）

> 2026-12-12 核对：`specs/README.md` 已登记 0004/0005/0006–0011（backfill approved）、0013/0015/0016/0017/0018，以及 historical 0001/0012/0014。原 Pilot 1/2 已完成，不再作为待办。

| 服务 | Go/测试 | 风险 | 现有 Spec/ADR | 回填状态 |
|---|---:|---|---|---|
| order | 50/90（prod/test 文件） | 高 | SPEC-0002/0001/0018、ADR-0007/0005 | **部分覆盖/不足**：0018 只有 11 AC/3 切片且明确不复制 0001/0002/0016；无 order 模块级状态/事件/接口/异常总表。需 as-is audit，不等于已回填 |
| payment | 14/33（prod/test 文件） | 高 | SPEC-0002/0013/0015/0016、ADR-0007 | **有引用覆盖，不足**：0013/0015 已加 2026-12-13 addenda；0016 REFUND-API-01 已于 2026-12-13 批准；TCC replay 在 0002；AC 仍多为有引用，需独立审计 |
| aftersales | 20/17 | 高 | SPEC-0002/0001/0016、ADR-0007/0005 | **部分覆盖**：退款/准入/回库边界散在 0001/0002/0016；无独立 as-is 模块 Spec，需审计后再定 |
| inventory | 36/17 | 高 | SPEC-0028（2026-12-20 approved canonical，v0.2.0；含 SPEC-0024/0031 增量）；ADR-0005/0007/0042/0048/0049 | **已完成回填**（canonical）；AC/known gaps 见 SPEC-0028 §4/§8 |
| fulfillment | 14/7 | 高 | SPEC-0030（2026-12-20 approved canonical，v1.0.0）；ADR-0005/0007/0014/0026 | **已完成回填**（canonical）；20 条 FULFILL-AC 仍 `未验证`；SPEC-0001 仅 historical，SPEC-0002 保留 Order 侧规则 |
| seckill | 12/3 | 高 | SPEC-0004（backfill approved 1.0.0） | 已完成（Pilot 1） |
| ai | 41/17 | 中高 | SPEC-0006–0011（backfill approved 1.0.0） | 已完成（6 个模块，2026-12-03 baseline） |
| catalog | 8/4 | 中 | SPEC-0005（backfill approved 1.0.0） | 已完成（Pilot 2） |
| pricing | 14/4 | 中 | SPEC-0017（approved 1.0；代码待实现） | 契约已覆盖；不是回填候选 |
| **cart** | 5/2 | 中 | 无 active Spec | **下一批候选（状态/幂等/选中）** |
| **identity** | 4/1 | **高（认证/权限）** | 无 active Spec | **下一批首选（安全）** |
| gateway | 21/4 | 中高 | 无 active Spec | 候选（BFF 路由/契约边界，勿复制领域 AC） |
| admin | 19/5 | 中 | 无 active Spec | 候选（内部 CRUD/BFF，优先级最低） |

> 选择原则：**高风险 + 无 active Spec + 边界清晰 + 可在一轮内完成 + 不与现有 Spec 争权威**。identity 风险按“认证/权限”上调为高；cart 次之；gateway/admin 只写 BFF 边界与所有权，不重复 order/payment 的领域 AC。

**覆盖率（2026-12-13）**：已回填 seckill/catalog/AI×6（SPEC-0004–0011）；order/payment 为**有引用覆盖但未完成 as-is 契约审计**（0001/0002/0013/0015/0016/0018 只覆盖切片/feature，不等于完整模块 Spec）；全部核心模块已有 Spec：order/payment addenda、identity/cart/gateway/admin/aftersales approved 1.0.0（backfill，2026-12-13）；seckill/catalog/AI 已有 backfill。后续按 known gaps/AC 提升处理。order/payment addenda 已 applied，但 AC 仍保守。

## 3. 回填流程

1. **圈模块**：写边界、owner、上下游、不做什么；一个 change 目标。
2. **还原 as-is**：从代码/测试/ADR/ops 提取当前行为；只写本次模块必须为真的行为，不写代码 walkthrough。
3. **写 Spec**：目标/非目标、行为、AC、状态所有权、接口/事件/schema、异常/恢复、兼容/回滚、未决。
4. **AC**：每条可判定；指向 test/contract/metric/oracle；无测试标 `未验证`；新增/变更 AC + 触碰行为回归 AC。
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

## 7. Pilot（已完成）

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

## 7.1 下一批回填建议（2026-12-12）

按“高风险 + 无 active Spec + 边界清晰 + 一轮可完成”排序：

1. **identity（首选，安全）**：4 Go / 1 test，无 active Spec。契约应写清登录/刷新/登出、JWT 声明与过期、密码与 secret 处理、用户/角色/权限的**唯一写者**、失败/锁定/审计；AC 必须有越权/过期/重放负例。这是生产 Release 前最值得先补的高风险缺口；预计 0.5–1 人日 + 独立审查。
2. **cart（次选，状态）**：5 Go / 2 test，无 active Spec。契约应写清购物车行/选中/数量合并/幂等键/价格与库存校验/清理；AC 用 `AddItem`/`GetCart`/`ClearSelected` 的现有测试做 check ref；与 checkout/pricing 的边界写清，不复制它们的 AC。
3. **gateway（BFF 边界）**：21 Go / 4 test，无 active Spec。只写路由/鉴权透传/错误映射/上游所有权/契约检查（`make contract-check` 可作 oracle），不重复 order/payment 领域 AC；若发现路由与 spec 冲突，先记 known gap。
4. **admin（内部 BFF）**：19 Go / 5 test，无 active Spec。CRUD/权限/审核入口；优先级最低，等 identity 的权限模型定稿后做，避免双写权限规则。

另：**aftersales 先审计再决定**。现有 0001/0002/0016/ADR-0005 覆盖退款/准入/回库边界，但 `aftersales` 还有退货/回库 worker、S9 状态与 settlement 细节散在多处；若审计发现无单一 owner，按模块补 as-is Spec，不要直接新增行为。

退出条件与 §7 相同：独立审查 PASS、AC 有 check ref 或标未验证、每个未知项有 owner/expiry；回填后第一次 change 能直接复用 Spec。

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
