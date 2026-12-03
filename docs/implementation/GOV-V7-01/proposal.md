# GOV-V7-01 提案：从“松紧调音量”到“固定不变量 + 机械化自检”

| 项 | 值 |
|---|---|
| change_id | `GOV-V7-01` |
| 类型 | 治理变更（PATCH/MINOR；不新增角色/状态/审批点） |
| base | `e1aeb3d`（当前 HEAD） |
| 目标 | 用固定不变量、作者机械门、reviewer 判断门、人类业务裁决，替代松紧反复 |
| 指标 baseline | 近 8 个 R3 change：fact blocker 约占 3/4；review 轮次 2–4；半接线状态多次出现；技术问题上交人类多次 |
| 停止 | author-check 误报 >20% 或耗时 >总工时 15%；fact blocker 仍 >20% 连续 2 change |
| 回滚 | 保留旧宪法/AGENTS/review-task 于 git；按 commit revert |

## 1. 诊断

- 作者自检外包给 reviewer；reviewer 做事实核查，设计判断被稀释。
- 交付以 commit/单测/文档计，不以端到端可运行/旧路径退役计。
- 紧=加流程/轮次；松=删文字/自检；未改“谁验证、验证什么、何时完成”。

## 2. 调整

1. 宪法 v7：只写不变量/决策权/交付/验证/治理演进。
2. AGENTS v6：决策权、作者门、交付批次、2-FAIL 分类、指标。
3. review-task v2：契约 B/代码 B 只做判断；blocker 标 fact/design/implementation；reviewer 写 AC 状态。
4. `docs/guides/author-check.md` + `scripts/author-check.sh`：8 项机械检查，送审前必过。
5. 模板/DoD：模型表、矛盾/可达、file:line、迁移不可变、check ref、AC 状态、旧路径退役、端到端命令。

## 3. 试点

- 在退款 batch（AfterSales→TCC→legacy→cutover）先跑 author-check，再实现。
- 目标：contract/code B 的 fact blocker = 0；端到端可切换；旧 Payment 直退退役。
- 指标：fact blocker、review 轮次、半接线时长、技术问题数、端到端时间。

## 4. 不做

- 不新增角色/状态/审批点；
- 不放宽 2-FAIL/资金/迁移/AC 不变量；
- 不用更多 prose 替代脚本/模板；
- 不让 reviewer 做作者 QA。
