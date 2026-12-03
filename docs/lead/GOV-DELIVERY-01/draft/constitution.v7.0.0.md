# 项目宪法 v7.0.0（初版·瘦身）

> 2026-12-04 v7.0.0（MAJOR：原则/操作分层；WIP=1/outcome/时间盒/独立审计；删除作者门与阶段链；待人类确认后送审）。只写原则与不变量；操作细节在 AGENTS.md。release_status: NOT RELEASE。
## I. 契约

1. **行为变更先有 Spec。** 新/改行为或 AC：Spec 经独立审查、人类批准后实现；一个 change 一个 outcome，WIP=1。
2. **Spec 写 what/why。** 目标/非目标、行为、AC、状态所有权、异常/兼容、未决；机制写 ADR；代码是实现。
3. **AC 是验收切片。** 每条 AC 有状态、检查类型、check ref、审查者/日期；不链接 evidence 文件；作者不得自标。
4. **ADR 只记不可逆决策。** 跨服务协议/事件、数据/迁移、状态机、并发、技术选型；一页一决策；不改，用新 ADR supersede；未命中写“无 ADR + 理由”。
5. **接口/数据/状态是契约。** proto/OpenAPI/event/error/schema/migration 版本化；状态唯一写入方；INV 不可违反。
## II. 审查

6. **审查者不是作者。** 独立实例；不写作；只看 Spec/ADR、精确 base/head、测试/check ref；不信自述；不给补丁。
7. **风险分层。** R0 文档；R1 非行为引用；R2 已批 Spec 的实现；R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限/安全。R0–R2 最多 1 B；R3 最多 2 B（契约、代码）。
8. **审查范围。** 审查者写明；覆盖 AC、状态所有权、兼容/回滚、代码/测试/check ref；R3 加相邻状态/迁移/后置；不扩无关文本。
9. **证据最小。** R0/R1 不执行、不声称测试；R2 一行命令/结果；R3 普通一行 E2E；R3 高风险加一个负例/并发；不建 evidence 文件/逐 AC 矩阵；能复跑就复跑。
10. **PASS/Release。** SCOPED-PASS 列未覆盖；Release 只人类；`release_status: PASS` 不是 Release；高危未覆盖无豁免不得 PASS。
## III. 人类与记录

11. **人类批准。** Spec+ADR（同批一次）、合入、Release；KL/豁免必须人类书面，写 owner/expiry/范围/INV，放 Spec/ADR；实际缺陷不得转 KL，到期裁决。
12. **作者不得自行决定。** 业务取舍、契约/状态所有权、架构缺陷交人类/Spec/ADR；不得用删除/新 change_id/缩范围/KL 绕过 FAIL。
13. **提交边界。** 只提交 Spec/ADR/AC、接口/schema/migration、运行契约、Release record、代码/测试、Spec Kit 主体；evidence/review/active board 放 `.tmp/review` 或 PR/CI，不提交。
14. **运行契约。** 生产功能有 SLO/告警/人工队列/owner/runbook；放 `docs/ops.md`/runbook。
## IV. 流程

15. **治理变更。** 先试点；人类可书面直接落地；写目标/指标/停止/回滚；无指标不落地。
16. **三角色/状态。** 作者/审查者/人类；状态只落 AC、Release、Gate record、代码/接口契约；不新增状态文件。
17. **上下文预算。** 常驻=宪法+AGENTS；review-task 仅审查者；guides 按需；宪法 ≤75、AGENTS ≤100、review-task ≤65。
## V. Greenfield

18. **G0 原型。** 仅非生产；1–2 周 timebox；1 页 Spec/pitch + ADR-lite + demo；一次 B + 人类 go/no-go；资金/库存/权限/跨服务/迁移/真实用户不得 G0。
19. **G1 首个生产。** 补 Spec/AC/ADR、高风险证据；契约 B + 代码 B；Release record；不许原型默认晋级。
20. **G2 生产。** 按 R0–R3。

## VI. 交付合同

21. **WIP=1。** 一个作者一个 active change；一个 outcome；只有 blocker 可插队，且写阻塞哪个 outcome。
22. **只做 outcome/blocker。** follow-up（索引/格式/文档/边角测试/额外重构）记录但不做、不计进度；完成前不得做。
23. **独立审计。** lead/人类每 1–2 turn 只看 diff 是否有 outcome 代码/测试/接线；连续 2 turn 只有边角 → 停；不采用作者自报。
24. **时间盒/大小。** R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；R2 连续 2 turn 无代码/测试 → 停；R3 超 3 turn 无 caller switch → 人类；任何 2 turn 只有边角 → 停；>2 服务/3 AC 组 → 拆。
25. **暗发布/2-FAIL。** 默认关、无用户路径、下一批切换可接受；半接线线上可达不算完成。2 次 FAIL 人类一 turn 裁决；重开最多 1 次；不自动 reset。

## 附录 A：Spec 最小

| 必备 | 内容 |
|---|---|
| 目标/非目标 | 做什么、不做什么 |
| AC | 可判定；check type + check ref |
| 状态所有权 | 唯一写入方 |
| 异常/恢复 | 超时/重复/乱序/崩溃 + 恢复 owner |
| 兼容/回滚 | 版本/窗口/回滚/移除 |
| 未决/Release | 清零或人类裁决；release_id/批准/日期/scope/AC/KL |

## 附录 B：ADR 触发

跨服务协议/事件、数据/迁移、状态机、并发、技术选型；一页一决策；备选/后果/回滚/取代；addendum ≤1。

## 附录 C：领域与安全不变量

C1. **幂等/事务/恢复。** 跨服务写唯一约束/CAS；调用 deadline/timeout/重试；业务写与 outbox 同事务；恢复 owner 持久。
C2. **事实/准入。** PaymentCaptured/OrderSettled/InventoryReady/FulfillmentAllowed 不合并；退款/发货由 permit 裁决；REVOKED 不自恢复；`order.paid` 不作准入依据。
C3. **读写/多仓。** `skus.stock` 是投影，库存权威在 inventory；Read-Your-Writes；多仓显式 warehouse_id；跨服务禁包引用；事务核心 database/sql + 条件 UPDATE；GORM 只读；错误 apperr；不改生成物。
C4. **AI/安全。** AI 故障不影响浏览/下单/支付；写操作 draft→人工确认→RPC；身份只来自服务端；AI 工具只读；Mesh 显式 ALLOW；RAG 版本化。
C5. **技术栈。** 不引入未批准技术栈；无测量不做极值优化；`main` 不新增半成品协议。

## Governance

- 宪法 > AGENTS；冲突以宪法为准。
- 修订：作者起草、审查者审查、人类批准；删除/重定义为 MAJOR，新增为 MINOR，澄清为 PATCH。
- 版本 v7.0.0（初版，待确认后送审）；release_status: NOT RELEASE。
