## 项目任务约定

- 行为变更必须有测试/验证任务（上游 “tests optional” 在本仓不适用）；每条任务映射相关 AC/check 与 ADR 约束。纯文档治理任务写“无测试理由”。
- 高风险的核心 seam 先写红、负例断言错误分类/状态不变/0 副作用、多 item/batch 覆盖非首项、命中目标分支；真实 seam 两次+并发/race 见 [high-risk-review.md](../../docs/guides/high-risk-review.md)。
- `[P]` 不是并行义务；单作者按依赖和文件冲突决定。只做本 outcome，发现越界改 follow-up，不顺手重构/扩目录。
- checklist 是 reviewer-owned 需求质量清单，不是 AC 状态或实现完成证明；`/speckit-implement` 会读取其未勾选状态，但作者不能自行勾选它来放行。
