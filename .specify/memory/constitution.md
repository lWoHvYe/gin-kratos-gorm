# 项目宪法 v9.0.0

> 2026-12-31 v9.0.0（AC-VERIFICATION-GOV-01，human 2026-12-31 批准）：AC 回归行为契约，验证工作由 Tasks 与 Review 承担；旧 Spec 的 AC 验证表已清理，历史记录见 Git。操作流程见 AGENTS 和 docs/guides/spec-guide.md。

## I. Spec 是行为契约

1. **行为变更先有 Spec。** 新/改行为、AC 或接口契约先更新 Spec/ADR，再实现；一个 change 一个 outcome。
2. **Spec 写 what/why。** 目标/非目标、行为、AC、状态所有权、异常/恢复、兼容/回滚、未决；实现机制写 plan/ADR，不写进 Spec 当设计稿。
3. **AC 是行为契约。** 每条 AC 可判定，写目标行为、条件、结果和必要边界；不记录验证状态、检查类型、检查引用或审查者/日期。Tasks 安排实现与必要验证，Review 判断验证是否充分；不把 AC 表当验证台账。
4. **状态与接口是契约。** proto/OpenAPI/event/error/schema/migration 版本化；每个核心状态字段只有一个写入方；INV 不可违反。
5. **Spec 与 ADR 分层。** ADR 只记跨服务协议/事件、数据/迁移、状态机、并发、技术选型等不可逆决策；一页一决策，不改，用新 ADR supersede。机制不得用 plan 代替 ADR。

## II. 人类决定与审查

6. **人类拥有最终决定权。** Spec/ADR、合入、Release、业务取舍和豁免由人类批准；agent 不自批、不伪造 human 决定。
7. **高风险独立审查。** 资金、库存、权限/审批、跨服务状态机、迁移和安全入口的变更，必须有独立上下文的实施前审查和代码/测试审查；审查者不审自己，不改代码/正文，不给补丁。同模型独立上下文可接受。
8. **审查的范围与独立性。** 只以原始 Spec/ADR、精确 base/head、代码/测试及实际验证为依据；作者自述不是证据。设计缺口回 Spec/ADR，不靠补丁掩盖；一轮给全 blocker。
9. **审查、Release 与 Gate 分开。** 审查者给审查结论，包括受影响 AC 是否满足、验证限制和已接受例外；Release 只人类；记录只写最终裁决与结果，不把审查对话和中间批准嵌入 Spec。审查/证据默认放 `.tmp/review/<change_id>/` 或 PR，不提交。

## III. 工程不变量

- **C1 幂等/事务/恢复。** 跨服务写用唯一约束/CAS；调用有 deadline/timeout/重试；业务写与 outbox 同事务；恢复 owner 持久化。
- **C2 事实/准入。** PaymentCaptured、OrderSettled、InventoryReady、FulfillmentAllowed 不合并；退款/发货由 permit 裁决；REVOKED 不自恢复；`order.paid` 不作准入依据。
- **C3 读写/多仓。** `skus.stock` 是投影，库存权威在 inventory；Read-Your-Writes；多仓显式 warehouse_id；跨服务禁包引用；事务核心用 database/sql + 条件 UPDATE；GORM 只读；错误用 apperr；不改生成物。
- **C4 AI/安全。** AI 故障不影响浏览/下单/支付；写操作 draft → 人工确认 → RPC；身份只来自服务端；AI 工具只读；Mesh 显式 ALLOW；RAG 版本化。
- **C5 技术栈。** 不引入未批准技术栈；无测量不做极值优化；`main` 不新增半成品协议。

## IV. 验证与流程原则

10. **行为变更必须有测试。** 测试断言调用方可见结果和必要副作用，不只断言错误非空；高风险按审查指南做 red seam、负例、并发/race 和真实 seam E2E。非自动化验证必须在 Tasks 中安排并在 Review 中确认；test 引用留在测试、CI、PR 或 Review，不复制进 AC。unit/precheck-only 不能代替行为验收。
11. **使用 Spec Kit 原生质量闭环。** 正式 SDD 默认 `specify → (clarify) → plan → (checklist) → tasks → analyze → implement → converge`；clarify 用于实质歧义，checklist 是 reviewer-owned 需求质量检查，analyze 在 implement 前、converge 在 implement 后。不要用自定义流程重造这些门。
12. **缺陷走独立入口。** 已批契约内的缺陷优先走官方 bug extension；只有缺陷改变 AC/契约时才回到 SDD。
13. **治理可追溯。** 治理语义变更写 ADR/Release、由人类批准；改变流程须说明目标、验证、停止/回滚。不要以增加流程字段、逐条 AC 状态或证据矩阵代替测试和判断。

## V. 提交边界

14. 只提交 Spec/ADR（含行为 AC）、接口/schema/migration、运行契约、Release record、代码/测试和 Spec Kit 主体（spec/plan/tasks/research/data-model/contracts/quickstart/checklists）。evidence/review/active board/QC/MEMORY/threads 不提交。

## Governance

- 宪法 > AGENTS > guides；冲突以宪法为准。
- 修订：作者起草、人类批准；删除/重定义原则为 MAJOR，新增为 MINOR，澄清为 PATCH。
- 版本 v9.0.0（2026-12-31 MAJOR：AC-VERIFICATION-GOV-01，AC 回归行为契约，取消当前 AC 验证台账，验证责任移入 Tasks/Review；ADR-0055）。
