# DIFF — live vs draft

> 只列改动位置；完整 diff 用下列命令复跑。Live 文件未改。

```bash
diff -u .specify/memory/constitution.md docs/lead/GOV-AB-BALANCE-01/draft/constitution.v5.0.0.md
diff -u AGENTS.md docs/lead/GOV-AB-BALANCE-01/draft/AGENTS.v4.4.0.md
diff -u .specify/memory/review-task.md docs/lead/GOV-AB-BALANCE-01/draft/review-task.v1.6.0.md
```

## 1. 宪法（99 行）

| 位置 | 改动 | 对应 |
|---|---|---|
| 头 | v4.1.0 -> v5.0.0（草案，MAJOR）；日期/说明 | 版本 |
| §9 末 | 追加复审下限：审查者确定范围但不得低于失败项/diff/受影响状态/相邻迁移/后置条件 | C3 |
| §10 末 | 追加高危未覆盖/缺负例须人类书面豁免，否则不得 PASS/SCOPED-PASS | C4 |
| §20 首条 | “一个问题” -> “一个交付目标或根因”，同 Spec/ADR 相关 AC 可合并送审 | C7 |
| §20 硬化条 | 追加 owner/expiry；到期转人类裁决；不自动阻断/不追溯 | C4 |
| 尾 | 版本行改为草案待审 | 版本 |

## 2. AGENTS（125 行，已到上限）

| 位置 | 改动 | 对应 |
|---|---|---|
| 头 | v4.2.0 -> v4.4.0（草案） | 版本 |
| §2 首条 | 一个问题 -> 一个交付目标/根因；相关 AC 可合并 | C7 |
| §2.1 step 4 | 可按阶段分批；代码阶段按 change 一次送审，证据覆盖全部批次 | C7 |
| §2.1 硬化条 | owner/expiry；到期转人类裁决；不自动阻断/不追溯 | C4 |
| §2.4 末 | 新增“审查强度锚点”表（6 行） | C8 |
| §3 末 | 复审范围按 review-task §6，但不低于宪法 9 下限 | C3 |
| §4 SCOPED-PASS | 高危未覆盖/缺负例且无豁免，不得 SCOPED-PASS | C4 |

## 3. review-task（101 行）

| 位置 | 改动 | 对应 |
|---|---|---|
| 头 | v1.4.0 -> v1.6.0（草案） | 版本 |
| §3 类型边界 | 追加高危域代码/事件/迁移/配置触及即 R3 的下限 | C4 |
| §3 | 删“R2/R3 硬化检查”四行；独有句“重复门禁 -> 注记”移入 §7 | C2 |
| §5 | 新增 R2/R3 代码阶段准入/退回（不计轮） | C1 |
| §6 | 替换 R2/R3 行为关闭判据/已有检查/同根因；新增复审范围/仅症状/组级冻结 | C3、C7 |
| §6 | 删“作者修完不得只改失败句”一行 | C3 |
| §7 | 五条压两行；保留“重复门禁 -> 注记” | C2 |
| §8 | 改写“格式/版本/台账字段/哈希”；新增阻断规则、不代劳 | C1、C2 |
| §9 | 新增“实质注记四去向” | C2 |

## 4. 非规范与实现

- `C6-SYNC.md`：R0 同步清单（不碰 AGENTS §5）。
- `C5-LINT-PLAN.md`：R2 lint 接入计划（无代码）。
- `BASELINE.md`：预落地 baseline（数据缺口已标注）。
- `MODEL.md`：模型表/invariant map/矛盾清单/可达性。
- `SELF-CHECK.md`：作者自检（不是独立审查）。
- `REVIEW-TASK.md`：一次送审的三个任务书。

## 5. 未改动

- `.specify/memory/constitution.md`、`AGENTS.md`、`.specify/memory/review-task.md` 的 live 文件均未改。
- `docs/guides/**`、`docs/checklists/**` 未改（C6 待批准后执行）。
- 代码/CI 未改（C5 待启动）。
