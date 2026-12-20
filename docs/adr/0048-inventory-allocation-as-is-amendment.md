# 0048 — Inventory `AllocateOrder`：以代码为准修正 ADR-0005 §5.2 的分配语义

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-20**（human 批准终稿；Release `INVENTORY-CANONICAL-FIX-01-R1`） |
| Change ID | `INVENTORY-CANONICAL-FIX-01` |
| Tier | 高风险：库存分配/只读预览的规范修正（不改分配器代码、测试或运行行为） |
| Deciders | human（2026-12-20 裁决：以代码为 as-is 权威，另写 ADR 修正 ADR-0005） |
| Related | [ADR-0005](0005-fulfillment-quantity-split.md)（仍 ACCEPTED；本文是经 human 批准的修订）、[SPEC-0028](../../specs/0028-inventory/spec.md)（approved canonical）、[SPEC-0001 §6.2](../../specs/0001-fulfillment-quantity-split/spec.md)（historical） |

## 上下文

Inventory canonical 回填（`INVENTORY-CANONICAL-01`）的独立审查发现：accepted
ADR-0005 §5.2 对 `AllocateOrder` 的候选排序、双仓拆分、方案比较与 DFS
记忆化要求，和 `internal/services/inventory/allocation.go` 的当前实现不一致。
human 2026-12-20 裁决 **按代码，另写 ADR 修正 0005**：代码是 as-is
权威，ADR-0005 的对应条款需要一份新 ADR 认账，而不是把已实现的分配器当作缺陷
改回 ADR 文本。

本 ADR 不修改 ADR-0005（已 ACCEPTED）正文，也不修改 ADR-0047；它记录 human 于
2026-12-20 批准的 ADR-0005 §5.2 修正。Release 记录见本文末尾，不把任何 AC 标为已验证。

## 决策

以下即为 `AllocateOrder`（`QUANTITY_SPLIT_ENABLED=true`）的 as-is 规范。
除本表明确修改的条款外，ADR-0005 §5.2 的其余约束继续有效。

| # | 修正的 ADR-0005 §5.2 条款 | 以代码为准的规范 |
|---|---|---|
| 1 | 第 1 步候选排序：`(-available, business_priority, warehouse_id)` | 读全部 warehouse 行（`availability` 含 available=0 的仓），按 `(business_priority_rank ASC, available DESC, warehouse_id ASC)` 稳定排序；`business_priority_rank` 是配置优先级列表里的零基下标，未配置的仓排在其后（rank = 列表长度）。`Priority` 返回该 rank，`Rank` 返回排序后的行下标。再取 `available > 0` 的前 8 个为候选。 |
| 2 | 第 2 步双仓分配：“先填可用量更大的仓，余量给另一仓；可用量相同再按优先级、id” | 候选按第 1 步顺序枚举。双仓对 `(i,j)`（`i<j`、`avail_i+avail_j >= q`）给**顺序靠前**的候选 `i` 先分 `min(avail_i, q)`，余量 `q-first` 给 `j`；余量 ≤0 或超过 `avail_j` 就跳过。候选顺序已含业务优先级，因此优先级高的仓可先被填满，不再要求先填 available 更大的仓。单仓方案与双仓方案都只从这一候选顺序生成；最多 8 单仓 + C(8,2)=28 双仓 = 36 个方案/SKU 是结构蕴含（候选 ≤8 且只枚举 ≤2 仓），没有独立的 36 计数上限。 |
| 3 | 第 3 步目标函数（5 级）与“不得把拆量 SKU 数插进序列”的禁令（另见 §19.1 #10） | `comparePlans` 的字典序（小者胜）为：① 使用仓数 `len(used)` 少；② **拆量 SKU 数** `splitSKUCount(rows)`（分配到 >1 个仓的 SKU 数）少；③ **被填满的仓数** `filledWarehouseCount` 多；④ 使用仓中业务优先级最高（priority 最小）的那个仓分得的**总数量** `topPriorityQuantity` 大（同一 priority 并列时取更小 warehouse_id 作确定 tie）；⑤ 业务优先级向量（使用仓 priority 升序）字典序小；⑥ 可用量向量（使用仓 available 降序）字典序大；⑦ `warehouse_id` 向量（升序）字典序小。<br/>因此：拆量 SKU 数**是**位于集中度之前的独立判据（推翻 §19.1 #10 的禁令）；原“单仓最大分配量”被“最高业务优先级已用仓的分得量”替换；filled 判定在实现里按 `warehouse_id` 汇总全部分配量，与候选 available（同仓出现在多个 SKU 时取后出现者）比较，且要求 `available > 0`。 |
| 4 | 第 3 步“有界 DFS + 记忆化（键=已用仓集合+SKU 下标）” | 有界 DFS，**没有记忆化**：SKU 按候选方案数升序稳定排序后搜索（最受限的先搜；结果仍按原始 item 顺序/`split_seq` 输出）；节点 ≤20000，总 deadline 1.5s（每 256 个节点检查一次），加入新仓后超过 3 个仓立即剪枝；超节点/超时整次预览返回 `UNAVAILABLE`。相同输入的决定性来自候选/方案枚举顺序与 `comparePlans` 只在严格更优时替换 best（平手保留先遇到者）。 |
| 5 | 第 1/3 步的错误详情字段 `max_available=0` 等 | 单 SKU 无候选：`FAILED_PRECONDITION`，details `sku_id`、`max_orderable_quantity=0`、`single_warehouse_max=0`；候选合计不足：`FAILED_PRECONDITION`，details `sku_id`、`max_orderable_quantity`、`suggestion="reduce_quantity"`；每个 SKU 各自可满足但整单超过 3 仓：`FAILED_PRECONDITION`，details `max_orderable_quantity`、`min_packages_needed`、`single_warehouse_max`、`suggestion`（`min_packages_needed<=3` 时 `reduce_quantity`，否则 `split_orders`）。不返回 ADR 文本里的 `max_available` 字段。 |

**明确不变**：候选仓 ≤8/SKU、单 SKU ≤2 仓、整单 ≤3 组、预览不写
reservation/ledger、输出按原始 SKU 顺序 + `split_seq` 排序、`line_no` 顺序编号、
`split_seq` 从 1、`QUANTITY_SPLIT_ENABLED=false` 走旧的单仓 `allocateWholeSKUs`
（按 `(-available, warehouse_id)` 选仓；单仓装不下时失败详情为 `single_warehouse_max` +
`suggestion=reduce_quantity`，总量不足时带 `max_orderable_quantity` +
`single_warehouse_max`）。

## 修正依据（代码对照）

- `internal/services/inventory/allocation.go::loadStockSnapshot`（第 1 条候选排序）、
  `buildSchemes`（第 2 条双仓分配）、`comparePlans` / `splitSKUCount` /
  `filledWarehouseCount` / `topPriorityQuantity`（第 3 条）、`planner.dfs` /
  `planner.solve`（第 4 条）、`failure`（第 5 条）。
- 对应测试：`internal/services/inventory/allocation_integration_test.go`
  （单仓/双仓/第三仓拒绝/确定性/关闭开关/配置优先级/0 可用仓都返回）。
- ADR-0005 §5.2 第 323/329/335-342 行原文，以及 §19.1 #10 的“删除拆量 SKU
  数独立判据”决定。**ADR-0005 正文不改**；本 ADR 被 human 批准后，以本 ADR
  为上述条款的修订，ADR-0005 历史文本保留。

## 批准记录

human 2026-12-20 批准本 ADR 终稿：以代码为 as-is 权威，修订 ADR-0005 §5.2 的上述条款。`AllocateOrder` 的确定 tie 规则（同 priority 取更小 warehouse_id）见 SPEC-0028 §3.5 / AC-17。详见下方 Release record。

## Release record

| 项 | 值 |
|---|---|
| release_id | `INVENTORY-CANONICAL-FIX-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | 以 as-is 代码为准修订 ADR-0005 §5.2 的候选排序、双仓分配、方案比较、DFS 无记忆化与错误细节条款；不改 ADR-0005/0047 原文，不改分配器行为 |
| verification | 独立 reviewer `review-inventory-canonical` 复审 PASS（G2–G4 blocker 关闭）；相关 inventory/order tests PASS 含 `-race`；`governance_check` PASS |
| known_limitation | 只修订 ADR-0005 §5.2 的 AllocateOrder 条款；历史 ADR-0005 正文保留；G4 SKU-only replay 残余（同 SKU 任一仓 DONE→CONFLICT）已由 human 接受为 known limitation；G6 覆盖缺口仍开放 |
| rollback | 新 ADR supersede 本文并回退到 ADR-0005 原算法；需同步测试/规范，不可静默改历史 |
