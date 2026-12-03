# 项目宪法 v7.0.0（初版）

> 2026-12-04 v7.0.0（MAJOR：以“交付合同/WIP=1/时间盒/独立审计”替换作者门与阶段链；删除自证规则；人类待确认后送审）。只写原则与附录，操作细节在 AGENTS.md。release_status: NOT RELEASE。

## I. 契约与变更

1. **行为变更先有 Spec。** 新增/修改行为或 AC：Spec 经独立审查、人类批准后实现。一个 change 一个交付目标/根因；不得混治理/契约/迁移/工具改造。
2. **一个 change 一个 outcome。** outcome 必须是调用方可见结果或一条 AC；plan 写 `outcome/done_when/deadline/blockers/follow_ups`；不得用 docs/index/format/边角测试充当 outcome。
3. **AC 是 Spec 的验收切片。** 每条 AC 必须有：状态（未验证/有引用/已验证/historical）、检查类型（测试/契约检查/可观测指标/独立 oracle）、检查引用、审查者/日期。AC 不链接 evidence 文件或日志。
4. **ADR 只记不可逆决策。** 跨服务协议/事件、数据模型/迁移、状态机、并发控制、技术选型必须写 ADR；一页一决策；备选/后果/回滚/取代；未命中附录 B 时写“无 ADR + 理由”。
5. **接口/数据/状态是契约。** proto/OpenAPI/event schema/error code/DB schema/migration 版本化、可兼容；状态字段唯一写入方；INV 不可违反。

## II. 独立审查

6. **审查者不是作者。** 另一个 agent 实例；不参与写作；只依据 Spec/ADR、精确 base/head 代码、测试/检查引用；不依据作者自述；不给补丁、不替作者设计。
7. **风险分层。** R0 文档/索引；R1 非行为性引用/版本；R2 已有 Spec 覆盖的实现变更；R3 行为/AC/ADR/跨服务/迁移/状态机/资金/库存/权限/安全。R0/R1/R2 最多 1 次 B；R3 最多 2 次 B（契约、代码各一次）。
8. **审查范围。** 由审查者确定并写明；至少覆盖 AC、状态所有权、兼容/回滚、代码/测试/检查引用；R3 还要覆盖相邻状态/迁移/后置；不得扩到无关未改文本。
9. **证据按风险，最小够用。** R0/R1 不执行证据、不声称测试通过；R2 一行命令/结果；R3 普通一行 E2E/受影响测试结果；R3 高风险另加一个负例/并发；不建 evidence 文件、逐 AC 日志或覆盖率矩阵；B 能复跑就复跑。
10. **PASS 与 Release。** 实现 PASS 不等于 Spec 全量验收；SCOPED-PASS 必须列未覆盖 AC/路径；Release 只能人类做；`release_status: PASS` 不是 Release；高危未覆盖/缺负例无豁免不得 PASS。

## III. 证据、记录与删除

11. **Evidence 是证明，不是契约。** 只证明某 HEAD 上执行过什么；不进入 AC 表；默认不提交；误提交同一 change 内删除。
12. **AC 检查引用是契约。** 没有检查引用的 AC 只能“有引用/未验证”；审查者写状态，作者不得自标；check ref 失效必须降级。
13. **已知限制/豁免。** 人类书面接受；写 owner/expiry/范围/受影响 INV；放 Spec §15 或 ADR；实际缺陷不得转 KL；到期人类裁决。
14. **运行契约。** 生产功能必须有 SLO/告警/人工队列/owner/runbook；放 `docs/ops.md`/runbook。

## IV. 人类裁决

15. **人类批准点。** 批准 Spec+ADR（同批一次）、合入、Release；回答业务裁决；批准豁免/KL；不逐条核对文字。
16. **作者不得自行决定。** 业务取舍、契约/状态所有权变更、架构缺陷交人类或回 Spec/ADR；范围内缺陷作者修；不得用删除/新 change_id/缩范围/KL 绕过 FAIL。
17. **提交边界。** 只提交契约/状态：Spec/ADR/AC、接口/schema/migration、运行契约、Release 记录、代码/测试；Spec Kit 主体提交并保留结构；ad-hoc plan/tasks 可保留；evidence/review/active board 放 `.tmp/review` 或 PR/CI。

## V. 流程修改

18. **治理变更先试点；人类可书面直接落地。** 必须写目标、指标、停止/回滚；无指标不落地。
19. **不新增角色/状态。** 只用作者/审查者/人类；状态只落 AC、Release、Gate record、代码/接口契约；不新增状态文件。
20. **上下文预算。** 常驻=宪法+AGENTS；review-task 仅审查者；guides 按需；宪法 ≤105、AGENTS ≤125、review-task ≤100。

## VI. Greenfield

21. **G0 原型。** 仅非生产；1–2 周 timebox；1 页 Spec/pitch + ADR-lite + demo；一次 B + 人类 go/no-go；不建正式 AC/ledger。资金/库存/权限/跨服务/迁移/真实用户不得 G0。
22. **G1 首个生产。** 补 Spec/AC/ADR、高风险 evidence；契约 B + 代码 B；写 Release record；禁止原型默认晋级。
23. **G2 生产。** 按 R0–R3。

## VII. 交付合同（v7 核心）

24. **WIP=1。** 一个作者同时只有一个 active change；一个 change 只有一个 outcome；只有 blocker 可插队，且须写“阻塞哪个 outcome”。
25. **只做 outcome/blocker。** follow-up（索引、格式、补充文档、边角测试、额外重构）记录但不做、不计进度；主 outcome 完成前不得做 follow-up。
26. **独立审计。** lead/人类每 1–2 turn 只看 diff：是否有 outcome 相关代码/测试/接线；连续 2 turn 只有 docs/index/format/边角测试 → 停；不得以作者自报代替。
27. **时间盒/大小。** R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；R2 连续 2 turn 无代码/测试 → 停；R3 超 3 turn 未出 caller switch → 人类；任何 change 连续 2 turn 只有 docs/index/format/边角 → 停；超过 2 服务/3 AC 组 → 拆 change；暗发布（默认关、无用户路径、下一批切换）允许，半接线线上可达不允许。
28. **2-FAIL 人类裁决。** 2 次 FAIL 后人类一 turn 内决定继续/缩范围/放弃/重开；重开最多 1 次；不得自动 reset 循环。

## 附录 A：Spec 最小契约

| 必备 | 内容 |
|---|---|
| 目标/非目标 | 做什么、不做什么、边界 |
| AC | 可判定；每条 check type + check ref |
| 状态所有权 | 每个核心状态唯一写入方 |
| 异常/恢复 | 超时/重复/乱序/部分成功/崩溃预期 + 恢复所有者 |
| 兼容/回滚 | 版本、兼容窗口、回滚、移除日期 |
| 未决 | `[NEEDS CLARIFICATION]` 清零或人类裁决/KL |
| Release | release_id/批准人/日期/scope/AC 状态/KL |

## 附录 B：ADR 触发

| 项 | 要求 |
|---|---|
| 何时写 | 跨服务协议/事件、数据模型/迁移、状态机、并发、技术选型之一 |
| 写什么 | 背景、决策、备选与否决、后果、回滚/兼容、取代、验证 |
| 多少 | 一页/一决策；addendum ≤1；超出用新 ADR supersede |

## 附录 C：领域与安全不变量

C1. **幂等/事务/恢复。** 跨服务写用唯一约束/CAS；调用有 deadline/timeout/重试；业务写与 outbox 同事务；恢复所有者持久。
C2. **事实与准入。** PaymentCaptured/OrderSettled/InventoryReady/FulfillmentAllowed 不合并；退款/发货由 permit 裁决；REVOKED 不自行恢复；`order.paid` 不作准入依据。
C3. **读写/多仓/静态守卫。** `skus.stock` 是投影，库存权威在 inventory；Read-Your-Writes；多仓显式 warehouse_id；跨服务禁包引用；事务核心 database/sql + 条件 UPDATE；GORM 仅读侧；错误 apperr；不改生成物。
C4. **AI 与安全。** AI 故障不影响浏览/下单/支付；写操作 draft→人工确认→RPC；身份只来自服务端；AI 工具默认只读；Mesh 显式 ALLOW；RAG 版本化索引。
C5. **技术栈与协议。** 不引入未批准技术栈；无测量不做极值优化；`main` 不新增半成品协议路径。

## Governance

- 本宪法 > AGENTS；冲突以宪法为准。
- 修订：作者起草、审查者审查、人类批准；删除/重定义原则为 MAJOR，新增为 MINOR，澄清为 PATCH。
- 版本：v7.0.0（初版，待人类确认后送审）；release_status: NOT RELEASE。
