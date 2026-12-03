# 项目宪法 v6.2.0

> 2026-12-03 v6.2.0（MINOR：A-B 执行完整性 + 证据最小化；保留 v6.1 全部条款）。人类 2026-12-03 批准（GOV-AB-MIN-01）。只写原则与附录，操作细节在 AGENTS.md。release_status: NOT RELEASE。

## I. 契约与变更

1. **行为变更先有 Spec。** 新增/修改行为或 AC：Spec 经独立审查、人类批准后实现。一个 change 一个交付目标或根因；不得混治理/契约/迁移/工具改造。
2. **Spec 写契约。** 只写目标/非目标、行为、AC、状态所有权、异常/兼容边界、未决；不写实现机制。机制写 ADR；代码是实现，不是契约。
3. **AC 是 Spec 的验收切片。** 每条 AC 必须有：状态（未验证/有引用/已验证/historical）、检查类型（测试/契约检查/可观测指标/独立 oracle）、检查引用（test path / contract check / metric / oracle id）、审查者/日期。**AC 不链接 evidence 文件或日志。**
4. **ADR 只记不可逆决策。** 跨服务协议/事件、数据模型/迁移、状态机、并发控制、技术选型必须写 ADR；一页一决策；备选/后果/回滚/取代关系；已接受 ADR 不改，用新 ADR supersede。未命中附录 B 时明确写“无 ADR + 理由”。
5. **接口/数据/状态是契约。** proto/OpenAPI/event schema/error code/DB schema/migration 是契约，版本化、可兼容；状态字段唯一写入方；INV 不可违反。

## II. 独立审查

6. **审查者不是作者。** 另一个 agent 实例；不参与写作；只依据 Spec/ADR、精确 base/head 代码、测试/检查引用；不依据作者自述；不给补丁、不替作者设计。
7. **风险分层。** R0 文档/索引；R1 非行为性引用/版本；R2 已有 Spec 覆盖的实现变更；R3 行为/AC/ADR/跨服务/迁移/状态机/资金/库存/权限/安全。R0/R1/R2 最多 1 次 B；R3 最多 2 次 B（契约、代码各一次）；同一问题 2 次 FAIL 停止/分类/重置，不自动放行。
8. **审查范围。** 由审查者确定并写明；至少覆盖 Spec/ADR 的 AC、状态所有权、兼容/回滚、代码/测试/检查引用；R3 还要覆盖相邻状态/迁移/后置条件；R3 代码 B 还须核对 plan/tasks 的 baseline_impact/stop_conditions/AC→检查/允许禁止路径；plan/tasks 不是独立 PASS；不得扩到无关未改文本。
9. **证据按风险，最小够用。** R0/R1 不执行证据、不声称测试通过；R2 一行命令/结果；R3 普通一行 E2E/受影响测试结果；R3 高风险（按 #7：资金/库存/跨服务/迁移/权限/安全/状态机/AC/ADR）另加一个负例或并发用例；不建 evidence 文件、逐 AC 日志或覆盖率矩阵；B 能复跑就复跑。
10. **PASS 与 Release。** 实现 PASS 不等于 Spec 全量验收；SCOPED-PASS 必须列未覆盖 AC/路径；Release 只能由人类做；`release_status: PASS` 不是 Release。高危未覆盖/缺负例且无人类书面豁免，不得 PASS/SCOPED-PASS；R3 高危的 `有引用/未验证` AC 不得算已覆盖，必须列未覆盖/豁免。

## III. 证据、记录与删除

11. **Evidence 是证明，不是契约。** 只证明某 HEAD 上执行过什么；不进入 AC 表，不作为契约依据；默认不提交，误提交的同一 change 内删除，不要求归档。
12. **AC 检查引用是契约。** 没有检查引用（test/contract/metric/oracle）的 AC 只能是“有引用”或“未验证”，不能“已验证”；审查者写状态，作者不得自标。check ref 被改名/删除后，AC 必须降级为 `有引用`/`historical`，不得保留 `已验证`。
13. **已知限制/豁免。** 人类书面接受；写 owner/expiry/范围/受影响 INV；放 Spec §15 或 ADR；实际缺陷不得转 known limitation/豁免；到期由人类裁决。
14. **运行契约。** 生产功能必须有 SLO/告警/人工队列/owner/runbook；放 `docs/ops.md`/runbook，不放进 Spec 正文。

## IV. 人类裁决

15. **人类批准点。** 批准 Spec 和链接 ADR（同批一次）、合入、Release；回答业务裁决题；批准豁免/known limitation；不逐条核对文字。
16. **作者不得自行决定。** 业务取舍、契约/状态所有权变更、架构缺陷交人类或回 Spec/ADR；范围内缺陷由作者修；不得用删除/新 change_id/缩范围绕过 FAIL。
17. **提交边界。** 默认只提交契约和状态：Spec/ADR/AC、接口/schema/migration、运行契约、Release 记录（含 scope）、代码/测试。**Spec Kit 主体文件例外**：`specs/<id>/spec.md`、`plan.md`、`tasks.md` 及生成后的 `research.md`/`data-model.md`/`contracts/`/`quickstart.md`/`checklists/` 是 feature package，必须提交并保留目录结构。ad-hoc `plan/tasks` 可保留/提交，不强制删除；它们不是契约，但可作为执行记录。evidence/review/active board 默认**不提交**，放 `.tmp/review/<change_id>/` 或 PR/CI artifact；误提交的在同一 change 内删除，**不用等到 Release**。Release 只写 record；删除前必须把 release_id/批准人/日期/scope/AC 状态/known limitation 写入 Spec/ADR。

## V. 流程修改

18. **治理变更先试点；人类可书面直接落地。** 必须写目标、可验证指标（baseline/口径/owner）、停止条件、回滚；无指标不落地。
19. **不新增角色/状态。** 只用作者/审查者/人类；状态只落 Spec §15（AC）、Spec/ADR（Release）、Spec §5.9.1 Gate record（仅 SHADOW→ON；reviewer 写、人类批准、作者不写；不是历史 ledger）、代码/接口契约；active board 只是 in-flight 索引，不是状态源；不新增状态文件。
20. **上下文预算。** 常驻=宪法+AGENTS；review-task 仅审查者；guides 按需；宪法 ≤105 行、AGENTS ≤125、review-task ≤100；细节转引用。

## VI. Greenfield

21. **G0 原型。** 仅非生产；1–2 周 timebox；1 页 Spec/pitch + ADR-lite + demo；一次 B + 人类 go/no-go；不建正式 AC/ledger。资金/库存/权限/跨服务/迁移/真实用户不得 G0。
22. **G1 首个生产。** 补 Spec/AC/ADR、高风险 evidence；契约 B + 代码 B；写 Release record；禁止原型默认晋级，实际缺陷不得转 known limitation。
23. **G2 生产。** 按 R0–R3。

## VII. 作者门与校准（v6.2 追加，不删除 v6 条款）

24. **作者门是流程前置，不是审批点。** 送审前必须完成 AGENTS §10/`docs/guides/author-check.md` 的 5 项（模型/矛盾/迁移/旧路径/E2E）；不过不送审。它不新增角色/状态/批准点。
25. **薄核心只减文本，不减验证。** 删除规则不得删除 v6 的 invariant、附录 C、AC/证据/迁移/单一写者约束。
26. **用指标校准松紧。** fact/design/implementation blocker、review 轮次、半接线时长、技术问题数、端到端时间；框架变更可一次改多变量，试点后逐变量校准；日常每次一个变量，有 2 个 change 数据；治理变更需 baseline/停止/回滚。
27. **A-B 执行完整性。** A 按 Spec→Architect（阶段名）→Plan→Implement→Review-fix 推进，上一阶段出口不过不得进入下一阶段；一个 batch 一个 binary exit（调用方切换/旧路径阻断/E2E）；反自我妥协/Fail-Closed：不得为完成砍复杂逻辑、用 if-else 掩盖或静默吞异常，同一路径同类缺陷反复加条件分支≥2 处时先停并说明为何不能用状态机/模型解决；flag=false/半成品/旧路径未退役不算完成；gate 是作者出口，不是批准点；进度只按调用方切换/AC 验证计。

## 附录 A：Spec 最小契约

| 必备 | 内容 |
|---|---|
| 目标/非目标 | 做什么、不做什么、边界 |
| AC | 可判定；每条有 check type + check ref |
| 状态所有权 | 每个核心状态唯一写入方 |
| 异常/恢复 | 超时/重复/乱序/部分成功/崩溃的预期；恢复所有者 |
| 兼容/回滚 | 版本、兼容窗口、回滚、移除日期（如适用） |
| 未决 | `[NEEDS CLARIFICATION]` 清零或人类裁决/known limitation |
| Release | release_id/批准人/日期/scope/AC 状态/known limitation |

## 附录 B：ADR 触发

| 项 | 要求 |
|---|---|
| 何时写 | 跨服务协议/事件、数据模型/迁移、状态机、并发控制、技术选型之一 |
| 写什么 | 背景、决策、备选与否决、后果、回滚/兼容、取代关系、验证 |
| 多少 | 一页/一决策；addendum 不超过 1 个；超出用新 ADR supersede |

## 附录 C：领域与安全不变量

C1. **幂等/事务/恢复。** 跨服务写用唯一约束/CAS；跨服务调用有 deadline/timeout/重试；业务写与 outbox 同事务；恢复所有者持久。
C2. **事实与准入。** PaymentCaptured/OrderSettled/InventoryReady/FulfillmentAllowed 不合并；退款/发货由 permit 裁决；REVOKED 不自行恢复；`order.paid` 不作准入依据。
C3. **读写/多仓/静态守卫。** `skus.stock` 是投影，真实库存在 inventory；Read-Your-Writes；多仓显式 warehouse_id；跨服务禁包引用；事务核心用 database/sql + 条件 UPDATE；GORM 仅指定读侧；错误用 apperr；不改生成物。
C4. **AI 与安全。** AI 故障不影响浏览/下单/支付；写操作草案→人工确认→RPC；身份只来自服务端；AI 工具默认只读；Mesh 显式 ALLOW；RAG 版本化索引。
C5. **技术栈与协议。** 不引入未批准技术栈；无测量不做极值优化；`main` 不新增半成品协议路径。

## Governance

- 本宪法 > AGENTS；冲突以宪法为准。
- 修订：作者起草、审查者审查、人类批准；删除/重定义原则为 MAJOR，新增规则为 MINOR，澄清为 PATCH。
- 版本：v6.2.0 | 2026-12-03 生效（人类批准 GOV-AB-MIN-01）；release_status: NOT RELEASE。
