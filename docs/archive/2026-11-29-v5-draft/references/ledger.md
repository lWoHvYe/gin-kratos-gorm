# 台账格式（v5 draft reference）

> **DRAFT。** 提升后放到 `docs/guides/ledger.md`；非规范，冲突以宪法/AGENTS 为准。
> 台账是**唯一运行状态源**：裁决、冻结、批准、Release、AC 位移。Spec/plan/tasks 不保存这些状态。

## 1. 位置与插入

- 文件：`docs/review-tracking.md`。
- **最新在上**，只有一个插入位置；同日条目按插入位置判定，日期只分组。
- 不重排历史；新增条目插在顶部（或当日组顶部）。

## 2. 条目格式

```text
### YYYY-MM-DD <审查裁决|人类决定|状态变化>: <change_id> - <一句话>
- Actor / Reviewed-by: ...; 级别: 契约变更 | 实现变更 | 治理变更; 阶段: Spec | 代码; base..head: ...
- Spec 和 ADR: <路径>
- 结论: PASS | SCOPED-PASS | FAIL | 批准 | 冻结 | Release; 范围: ...; release_status: NOT RELEASE | PASS
- 取代: <被取代条目的日期和标题>（没有写“无”）
- 阻断项: 总 n；非缺陷 k（人类判定）; 待办: ...
- AC 位移: <Spec> <AC 编号> <旧状态> -> <新状态>（证据路径）
- 风险层/模型/轮次: R0|R1|R2|R3; 模型: 全模型|变更切片|不适用; 轮次: n/上限; 升级: 无|Rn→Rm; 未决: ...
```

## 3. 语义

- `PASS`：声明范围内无阻断；不等于 Spec 全量验收/Release。
- `SCOPED-PASS`：只表示声明范围证据满足；必须列未覆盖 AC/路径。
- `release_status: PASS`：只表示审查范围证据满足；Release 只能由人类做。
- `R0/R1` 的 PASS 只表示声明范围内无实际缺陷；不要求证据段。
- **硬化不单列字段**：记入 `待办`（`hardening: ...`），可另建 `docs/implementation/hardening-backlog.md`；只有硬化升级为硬门禁时才新增字段/列。
- `Reviewed-by` 必须真实；未审写 `pending`；作者不得改审查者裁决/AC 状态。

## 4. 提交尾注

`change_id:`、`Actor:`、`Reviewed-by:`。作者不合入；人类在合入提交补尾注。

## 5. 指标

每次审查/批准记录：轮次、风险层、是否 FAIL、阻断总数、非缺陷阻断数、是否硬化；观察期汇总到 `docs/guides/metrics.md` 的口径。不要新增状态文件。
