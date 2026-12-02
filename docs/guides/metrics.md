# Metrics（可选，按 Release）

> 非规范；不用于个人绩效。没有 baseline 不设硬目标，不编造数据。

## 1. 每个 Release 可记

| 指标 | 口径 |
|---|---|
| time-to-demo | 从 kickoff 到首个可演示增量 |
| B 次数 | 契约/代码各自次数；R0–R2 应 ≤1，R3 ≤2 |
| 返工 | 同一问题 FAIL 次数/人工重置次数 |
| 缺陷 | Release 后发现的缺陷数（有记录才报） |

## 2. 使用

- 只用于流程校准；不评价个人。
- 数据来自 Release record/Spec §15；active board 仅临时，不作历史。
- 治理变更的停止条件由人类在变更时写；无 baseline 前只观察，不硬停。

## 3. 不做

- 不测 lead time/审查时长（会被空闲期污染）。
- 不强制每个 change 填指标。
- 不把指标当 PASS 条件。
