# AI 编码与 A-B 交接（非规范）

> 按需读，非规范；冲突以宪法 / `AGENTS.md` / `review-task.md` 为准。本文件只解释执行方式，不新增规则。

## 1. 三角色，不是四角色

| 角色 | 做什么 | 不做什么 |
|---|---|---|
| A 作者 | 一个上下文；内部按 A0 定界 → A1 契约（仅 R3 契约变更）→ A2 实现 → A3 自验交接 | 自判 PASS；改 B 裁决；Release |
| B 审查者 | 独立上下文；自己读契约、diff、检查结果；先建事实模型，再看 A 的摘要 | 写代码/补丁；替 A 设计；扩大范围 |
| Human | 批准 Spec+ADR、合入、Release；裁决/豁免 | 逐条核对文字 |

`lead` 是职责帽，不是第四角色：由人类或人类书面指定的非作者承担；未指定即人类。

## 2. 风险与工作方式

| 风险 | A 怎么做 | B |
|---|---|---|
| R0 文档/索引 | 直接改；不执行、不声称测试 | 1 |
| R1 非行为引用/版本 | diff + 核对；不执行无关测试 | 1 |
| R2 已批 Spec 的实现 | 现有 Spec + 一页 plan；代码/测试/check refs | 1（代码） |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR → 契约 B → 人类批 → plan/tasks → 代码/测试 → 代码 B | 2（契约/代码） |
| R3 code-only | 已有批 Spec/ADR，且不改 AC/状态所有权/兼容/回滚；不重复契约 B；只做代码 B | 1（代码） |

A 的阶段不是 gate，不单独产出报告；只有必要的决策和契约写进文件。

## 3. B Review Packet

A 提交给 B 的输入包：

| 字段 | 内容 |
|---|---|
| change_id / risk | 唯一编号；R0–R3 |
| outcome / done_when | 调用方可见结果；完成判据 |
| Spec / ADR | 原始路径、版本、章节；无 ADR 写“无 + 理由” |
| AC / INV | 受影响的验收标准和不变量 |
| base / head | 完整 Git SHA |
| diff | 精确变更内容 |
| checks | 命令、退出码、测试结果、覆盖范围 |
| uncovered | 未验证部分和剩余风险 |
| human_decisions | 已作出的人工决策 |

关键原则：

- B 不接收 A 的推理链、聊天记录、自我评价；A 的“我已经验证过”不是证据。
- B 必须能直接读原始 Spec/ADR、源代码 diff、测试结果；不能只看 A 的总结。
- B 先写自己的状态模型/结论，再对照 A 的 checks 摘要，降低锚定。
- R2 可用同模型的新独立上下文；R3 高风险（资金/库存/权限/跨服务状态机/迁移）建议不同模型或第二审查者。换模型也不等于统计独立，最终仍靠可复跑检查和人类决策。

## 4. B 的审查顺序

| 顺序 | 审查 | 核心问题 |
|---|---|---|
| 1 | Outcome | 本次目标究竟完成了没有？ |
| 2 | Contract | 是否满足 Spec、ADR、AC、INV？ |
| 3 | Implementation | 是否有逻辑错误、遗漏、错误状态迁移？ |
| 4 | Verification | 测试有没有真正证明预期行为？命令/退出码/未覆盖是否一致？ |
| 5 | Boundary | 是否越界、半接线、静默降级或遗留风险？ |

先判 outcome，再查材料完整性。B 只列阻断问题、文件位置、违反的契约、真实影响和关闭判据；设计缺口回 Spec/ADR，实现缺口回 A。

## 5. 风险驱动的验证

| 风险 | 必要验证 | 不应该做 |
|---|---|---|
| R0 | diff、文档事实、引用检查 | 声称代码测试通过 |
| R1 | 版本、引用、契约无变化核对 | 跑无关测试 |
| R2 | 受影响测试、异常/负例、check refs | 为小改动跑全套 E2E |
| R3 普通 | 受影响测试 + 一行 E2E + 契约核对 | 仅凭单元测试判通过 |
| R3 高风险 | E2E + 负例 + race/并发/故障注入 | 只验证 happy path |

本仓对应关系（示例）：

| 领域 | 应关注 |
|---|---|
| Payment | 重复支付、重复回调、金额与状态一致性 |
| Inventory | 超卖、并发扣减、释放与补偿 |
| Order / Fulfillment | 发货许可、退款与履约状态迁移 |
| DTM / Outbox | 重试、重复消息、崩溃恢复 |
| AI | 工具权限、身份边界、人工确认、故障隔离 |
| Frontend | typecheck、unit test、build、API 类型一致性 |

`make verify` 不等于完整 CI：它不含 lint 和集成测试；完整 CI 还含 lint、集成、proto/migration、govulncheck。B 按风险层选择，不无差别跑全套。

## 6. Spec Kit short path

- **R2**：不重新 specify；一页 plan（交付合同）；不生成 Phase 0/1 的 `research.md`、`data-model.md`、`contracts/`、`quickstart.md`；tasks 按垂直切片；行为变更必须有测试/验证任务；implement 不做 ignore/目录整理/无关重构。
- **R3**：Spec+ADR → 契约 B → 人类批 → plan/tasks → 代码/测试 → 代码 B；高风险才加 `baseline_impact/stop_conditions/AC→check`。
- `analyze` 只作 lint；`converge` 可选；不默认 full SDD。
- `.dsh/skills` 是生成物，不手改；项目覆盖走 `.specify/presets/`、模板 append、workflow overlay。

## 7. 工作流位置

```text
R3: A Specify + ADR → B Contract → Human Approve → A Plan/Implement/Test → B Code → Human Merge/Release
R2: A Existing Spec + Thin Plan → A Implement/Test → B Code → Human Merge
```

- plan 不是独立 B 门；`review-plan` 已由 overlay `gov-exec-binding-speckit` 移除。
- 实现后必须有代码 B；`review-code` / `review-fix` gate 只是人类确认点，不能替代实际 B 报告。
- gate 的 `approve` 字段本身不证明独立；必须有独立审查报告、精确 HEAD 和可复跑检查。

## 8. 试点与观察

- 3 个 change：R2、R3、blocked；记录 time-to-first-code、time-to-outcome、outcome completion、B blocker rate、rework、escaped defects、AC verification coverage。
- 不用“减少 B blocker/测试/Review 次数”制造效率提升；改善的定义是：缺陷逃逸不增加，完成同一目标所需交互、返工和交付时间减少。
- 停止/回滚见 [`GOV-EXEC-BINDING-01`](../lead/GOV-EXEC-BINDING-01/README.md)。

## 9. A 交付前验证（R3 高风险最小版，见 AGENTS §5）

- A 在交付 B 前做结果型 preflight：实际检查、变更 AC 对照 diff、反向自检、范围/残留检查；见 [`author-verification.md`](author-verification.md)。
- `A-VERIFY` 是 `.tmp/review/<change_id>/` 工作底稿，不提交、不是 evidence、不是 PASS；B 仍独立审查。
- 提升记录：[`GOV-AUTHOR-QUALITY-03`](../lead/GOV-AUTHOR-QUALITY-03/README.md)；历史试点见 [`GOV-A-PREFLIGHT-01`](../lead/GOV-A-PREFLIGHT-01/README.md)。
