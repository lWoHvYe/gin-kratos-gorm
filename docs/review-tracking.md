> **RETIRED 2026-12-02（GOV-THIN-CORE-01）**：仅作历史；不再新增/更新（2026-12-11 仅修本横幅的失效引用/路径，不改历史条目）。当前 AC 状态看各 active Spec 的验收表（当前 0002 §15/§15.2；0013/0015/0016 各自）；SPEC-0001 §16–17 为历史，Release 看 Spec/ADR 的 Release record，Gate 看 Gate record；active board/work 放 `.tmp/review/<change_id>/`（不提交，见 AGENTS §6）。
>
> 历史条目中的 `证据路径` 不再维护；新 AC 使用 check ref（test/contract/metric/oracle）。

### 2026-12-01 最终验证: OPS-TOOL-01 - refund-ops v0.4.1 lease/状态前置（R3 最终验证 PASS；B1/B4 关闭）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-tool-adr`（独立；未参与写作；见 `docs/implementation/OPS-TOOL-01/evidence/review.md` 的 “R3 最终验证”节）
- 级别: 契约变更（ADR）; 阶段: Spec 最终验证; base..head: `de56421..ccf4fa0`（`31a88ff` → `ccf4fa0`；仅 ADR）
- Spec 和 ADR: `docs/adr/0015-refund-ops-tool.md` v0.4.1 的 §4.1/§4.2/§4.4；human 授权只验第三轮 B1/B4，不再接受新的设计 blocker
- 结论: **PASS（最终验证；B1/B4 关闭；0 blocker；2 non-blocking notes）**——**B1 关闭**：`AFTERSALES_PREPARE` 仅 `status IN ('PENDING','PROCESSING')`，拒绝 `DONE`/`FAILED_PERMANENT`；仅 `lease_until IS NULL OR lease_until < NOW(3)` 可接管；接管后 `lease_owner=op_id`/5m/attempts=0/PENDING（保留 `last_error`）；`AFTERSALES_COMMIT` 校验 owner/fencing；负例覆盖 DONE/FAILED/active lease/过期 lease。**B4 关闭**：abandon `AFTERSALES_PREPARE` 仅 PENDING/PROCESSING 且 lease 空闲/过期；active lease 拒绝/UNKNOWN；`PROCESSING` 仅在 lease 过期且 ORDER_PREPARE 确认 Payment 未成功时接管；`ORDER_COMMIT` 再次校验 Payment/Ship/app PENDING；负例覆盖 Payment 成功/SETTLED/active lease/过期 lease。**非阻断 N1/N2**：同一 op_id 的 PREPARE 重试需按 command 幂等（或允许 `lease_owner=op_id` 同 op 重入）；abandon FAILED 终态应清 lease；均转 plan/实现证据，不阻断 ADR。`release_status: NOT RELEASE`
- 内容: v0.4.1 只改 §4.1/§4.2 的 task status/lease 前置与 §4.4 负例矩阵，并加 AfterSales command `branch` CHECK；仅 ADR 改动，无代码/迁移/Spec
- 验证: 只读核对：`31a88ff..ccf4fa0` 仅 ADR；B1/B4 前置与 10 项负例矩阵存在；未运行测试/CLI/迁移（Spec 阶段无实现，不声称通过）
- 阻断项: 总 0；非阻断 N1/N2（同 op PREPARE 幂等；FAILED 终态清 lease）
- 已知限制（owner/expiry）: 无（ADR 未批准；不把 blocker 转 known limitation）
- 待办: 人类批准 ADR 后进入 plan/tasks/实现；plan/实现证据必须覆盖 §4.4 的 10 项负例与 N1（同 op PREPARE 幂等）/N2（FAILED 终态清 lease）；AC 状态由后续证据更新，本 ADR 不升级
- 取代: 无（不取代第三轮 FAIL / 前两轮记录）
- AC 位移: **无**（AC-62/69/71 仍 `有引用`；AC-61 仍 `有引用`、拆出；AC-72 仅后端段 `已验证`、整体不升级；AC-27A 仍 historical/AC-REF）
- 风险层/模型/轮次: R3; 模型: B1/B4 的 status/lease/Payment/负例矩阵；轮次: **最终验证 PASS（第三轮后）**; 升级: 无; 未决: 0 个 `[NEEDS CLARIFICATION]` 标签；0 blocker；2 non-blocking notes

### 2026-12-01 审查: OPS-TOOL-01 - refund-ops v0.4 三分支 fencing/D6/UNKNOWN（R3 第三轮 FAIL；2 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-tool-adr`（独立；未参与写作；见 `docs/implementation/OPS-TOOL-01/evidence/review.md` 的 “R3 第三轮审查”节）
- 级别: 契约变更（ADR）; 阶段: Spec; base..head: `de56421..31a88ff`（`1bf6240` → `31a88ff`；仅 ADR）
- Spec 和 ADR: `docs/adr/0015-refund-ops-tool.md` v0.4（129 行）；human 2026-12-01：D6 SHIPPED/RECEIVED→POST、UNKNOWN=Order 权威+新 op_id、精确 errata；ADR-0007、`0007-amd1-addendum-ops-manual.md`、`docs/ops.md` PAY-OPS-REPLAY-01、SPEC-0002 AC-62/69/71
- 结论: **FAIL（R3 第三轮；2 blocker）**——**B2/B3/B5/B6/B7/B8 关闭**：TCC batch CAS、审批门禁/24h、release 外部 tx/Payment/N-2、claim RPC/后继、identity 幂等/DDL CHECK/DB 授权、§8 精确取代与 AC-61/72 successor；**B1 未关闭**：`AFTERSALES_PREPARE`（re-arm）只拒绝 `FAILED_PERMANENT`，未要求 `status IN ('PENDING','PROCESSING')`，会把 `DONE` task 置回 `PENDING`；也未检查 `lease_until` 为空/过期，可覆盖 active worker lease；**B4 未关闭**：abandon 的 `AFTERSALES_PREPARE` 只写“task FOR UPDATE + lease/仅 PENDING/PROCESSING”，没有 lease 空闲/过期谓词，可中止 active worker 的 `PROCESSING` task；Payment 成功与 task FAILED 仍可能并发。`release_status: NOT RELEASE`
- 内容: v0.4 改为 3 分支（AFTERSALES_PREPARE/ORDER_COMMIT/AFTERSALES_COMMIT；abandon ORDER_PREPARE/AFTERSALES_PREPARE/ORDER_COMMIT）、`(op_id,branch)` 唯一/UNKNOWN、D6、owner CHECK、identity 幂等、§8 精确取代；仅 ADR 改动，无代码/迁移/Spec
- 验证: 只读核对：`1bf6240..31a88ff` 仅 ADR；task 状态 `DONE/FAILED` 终态、worker 检查 `PROCESSING`+未过期 lease；ADR re-arm PREPARE 无 PENDING/PROCESSING 限制、无 lease 条件；abandon PREPARE 仅 PENDING/PROCESSING、无 lease 条件；未运行测试/CLI/迁移（Spec 阶段无实现，不声称通过）
- 阻断项: 总 2（B1 re-arm task DONE/active lease；B4 abandon active worker lease）
- 已知限制（owner/expiry）: 无（ADR 未批准；不把 blocker 转 known limitation）
- 待办: 作者按 report §31 B1/B4 关闭判据修复（`AFTERSALES_PREPARE` 状态/lease 条件；Done/active lease 负例）；若拟改变 `DONE` 可 re-arm 或 active lease 可抢占，需人类书面接受并写 owner/expiry/受影响不变量；本轮第三轮 FAIL，按 reset/2-FAIL 规则交人类分类，不进入 plan/tasks/实现
- 取代: 无（不取代 reset 2/2 记录）
- AC 位移: **无**（AC-62/69/71 仍 `有引用`；AC-61 仍 `有引用`、拆出；AC-72 仅后端段 `已验证`、整体不升级；AC-27A 仍 historical/AC-REF；ADR 不升级任何 AC）
- 风险层/模型/轮次: R3; 模型: v0.4 的 M1 范围/M2 DDL/M3 审批/M4 三分支 Saga/M5 状态/M6 五窗口/M7 取代；轮次: **第三轮（reset 3-1）FAIL**; 升级: 无; 未决: 0 个 `[NEEDS CLARIFICATION]` 标签；无新增人类裁决；2 blocker

### 2026-12-01 审查: OPS-TOOL-01 - refund-ops v0.3.1 预检/审批/DDL（R3 reset 2/2 FAIL；4 remaining blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-tool-adr`（独立；未参与写作；见 `docs/implementation/OPS-TOOL-01/evidence/review.md` 的 “R3 reset 2/2 审查”节）
- 级别: 契约变更（ADR）; 阶段: Spec; base..head: `de56421..1bf6240`（`1185a97` → `1bf6240`；仅 ADR）
- Spec 和 ADR: `docs/adr/0015-refund-ops-tool.md` v0.3.1（148 行）；human 2026-12-01：DTM Saga/两阶段审批/AC-61/72 拆出；ADR-0007、`0007-amd1-addendum-ops-manual.md`、`docs/ops.md` PAY-OPS-REPLAY-01、SPEC-0002 AC-62/69/71、Order/AfterSales/Identity schema、`ReleaseRefundCommitment`
- 结论: **FAIL（R3 reset 2/2；4 remaining blocker）**——**B2/B3/B5/B6 关闭**：TCC `MANUAL_HOLD→ADMITTING`/目标 app PENDING/全组非终态；审批 `Approve` 仅 APPROVED、`Review` 仅 SECOND_APPROVED、`Execute` 按金额、24h；release 同 tx + Payment SETTLED + ordinary N-2 accepted；claim RPC + AC-61/72 successor。**B1/B4/B7/B8 未完全关闭**：B1 `AdminPrecheckRefundTask` 的 `FOR UPDATE` 是 saga 外独立 RPC，返回即释放锁且无 lease/fencing token；Fulfillment/Payment 只是预检快照；`SHIPPED/RECEIVED` 被拒与已批准 D6 “SHIPPED→POST” 冲突；`refund_ops_actions` 只追加 + `UNIQUE(authorization_id,action)`，而 Order branch 在 AfterSales branch 前写 action，§8.1 的“任一分支持久失败→action UNKNOWN”无法追加/更新；§8.1 的 new op_id 在 admission 已 `PENDING_REMOTE` 时不是合法 re-arm 前置；**B4** Payment 在预检后成功/Ship 变 SHIPPED 仍可 abandon，task 仍 `PENDING/PROCESSING→FAILED_PERMANENT`，`owner_approval_ref` 无必填规则；**B7** identity `0005` `INSERT INTO roles(code)` 非幂等（roles.code 唯一），`owner_approval_ref` 无 CHECK/ABANDON 条件，`chk_ops_expiry` 只 >created_at；**B8** §8 只删 no-tool/no-admin-RPC/授权表，旧 runbook `:1233-1238` 的 `cmd/ops`/`0024`/new migrations/workers/automation 与 addendum `:13` 硬边界未精确取代；AC-69 的 D6/owner 入口仍受 B1/B4 影响。`release_status: NOT RELEASE`
- 内容: v0.3.1 增加 saga 外预检（task/Fulfillment/Payment）、TCC batch CAS、审批门禁、release 外部 tx、claim RPC、AC-61/72 successor、DDL CHECK/identity INSERT、§8 精确化/§8.1 UNKNOWN；仅 ADR 改动，无代码/迁移/Spec
- 验证: 只读核对：`1185a97..1bf6240` 仅 ADR；`migrations/order` 最大 0025、`aftersales` 最大 0014、`identity` 最大 0004（0026/0015/0005 未占用）；DDL 有 CHECK 但 identity INSERT 非幂等；`AdminPrecheck`/`AdminClaim` 仍仅文档；未运行测试/CLI/迁移（Spec 阶段无实现，不声称通过）
- 阻断项: 总 4 剩余（B1 re-arm 预检/竞态/D6/UNKNOWN；B4 abandon Payment/owner approval；B7 identity INSERT/owner CHECK；B8 旧禁令/AC-69 入口）
- 已知限制（owner/expiry）: 无（ADR 未批准；不把 blocker 转 known limitation）
- 待办: 作者按 report §25 B1/B4/B7/B8 关闭判据修复；B1 的 D6 是否支持/拆出、UNKNOWN 恢复所有者、B8 旧禁令 errata 范围需人类/架构确认；本轮 reset 2/2 FAIL，按 2-FAIL/reset 规则交人类分类，不进入 plan/tasks/实现
- 取代: 无（不取代 reset 1/2 记录）
- AC 位移: **无**（AC-62/69/71 仍 `有引用`；AC-61 仍 `有引用`、拆出；AC-72 仅后端段 `已验证`、整体不升级；AC-27A 仍 historical/AC-REF；ADR 不升级任何 AC）
- 风险层/模型/轮次: R3; 模型: v0.3.1 的 M1 范围/M2 DDL/M3 审批/M4 Saga/预检/M5 状态/M6 五窗口/M7 取代；轮次: **R3 reset 2/2（FAIL）**; 升级: 无; 未决: 0 个 `[NEEDS CLARIFICATION]` 标签；3 个人类/架构裁决（D6、UNKNOWN 恢复、旧禁令 errata）+ 4 blocker

### 2026-12-01 审查: OPS-TOOL-01 - refund-ops v0.3 DTM Saga/两阶段审批（R3 reset 1/2 FAIL；8 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-tool-adr`（独立；未参与写作；见 `docs/implementation/OPS-TOOL-01/evidence/review.md` 的 “R3 reset 审查”节）
- 级别: 契约变更（ADR）; 阶段: Spec; base..head: `de56421..1185a97`（reset 记录 `a87794d`；v0.3 `1185a97` 仅 ADR）
- Spec 和 ADR: `docs/adr/0015-refund-ops-tool.md` v0.3（129 行）；人类 2026-12-01 reset 决定：DTM Saga、两阶段独立审批、AC-61/72 拆出；ADR-0007、`0007-amd1-addendum-ops-manual.md`、`docs/ops.md` PAY-OPS-REPLAY-01、SPEC-0002 AC-62/69/71、现有 Order/AfterSales/Identity schema、`ReleaseRefundCommitment`
- 结论: **FAIL（R3 reset 1/2；8 blocker）**——**B1** re-arm 的 Saga 仍是 Order branch → AfterSales branch；没有先锁/检查 task `FAILED_PERMANENT` 或 Fulfillment 实时 `CANCELLED/SHIPPED`；Order CAS 后 AfterSales 只能拒绝/UNKNOWN，回退 errata 1.1 的 B-1；**B2** TCC re-arm 只有 admission CAS，缺 `refund_batches MANUAL_HOLD→ADMITTING`、目标 app PENDING/全组非终态，AC-71 re-arm 不可达；**B3** `AdminApprove` 可直接置 `SECOND_APPROVED`，`AdminExecute` 接受 `APPROVED` 用于 ≥100000，绕过第二复核；`expires_at` 无 24h 规则；**B4** abandon 的 task 仍 `PENDING/PROCESSING→FAILED_PERMANENT`，无 lease/Payment 检查；W4 无 Payment/Ship 分支，UNKNOWN 无唯一处置；**B5** release 同 tx 方向对，但 ordinary N-2 未保留、`ReleaseRefundCommitment` 自开 tx 与“包装”矛盾、无 Payment 已成功→SETTLED 优先；**B6** `claim` 在本 change 但无 claim RPC；AC-61/72 拆出无 successor change_id/owner/expiry；**B7** DDL 只有 PK/UNIQUE/KEY，无 CHECK（金额/state/action/role/expiry/ticket），identity 0005 无 DDL，DB 只禁 DELETE 未禁 UPDATE；**B8** AC-62/69/71 工具入口未完整（ordinary N-2、AC-71 batch CAS、AC-69 precheck），§8 取代无精确条款/owner/时点，AC-61/72 拆出不可追踪。`release_status: NOT RELEASE`
- 内容: 0.3 改为 DTM Saga（`gid=ops:<op_id>`）、Order/AfterSales branch、两阶段审批（request/approve/review/execute）、四表（Order 0026）+ AfterSales 0015 + identity 0005、claim、AC-61/72 拆出；仅 ADR 改动，无 `internal/`/`migrations/`/`api/`/`specs/` 变更
- 验证: 只读核对：`57eb266..1185a97` 仅 ADR；`migrations/order` 最大 0025、`aftersales` 最大 0014、`identity` 最大 0004（0026/0015/0005 未占用）；DDL 无 CHECK；`AdminClaim` 无；未运行测试/CLI/迁移（Spec 阶段无实现，不声称通过）
- 阻断项: 总 8（B1 re-arm Saga 预检/顺序；B2 TCC batch CAS；B3 两阶段审批绕过/24h；B4 abandon Payment/Ship 竞态；B5 release ordinary/Payment；B6 claim/AC-61/72 successor；B7 DDL CHECK/append-only；B8 AC-62/69/71 入口/取代）
- 已知限制（owner/expiry）: 无（ADR 未批准；不把 blocker 转 known limitation）
- 待办: 作者按 report §19 B1–B8 关闭判据修复；B5/B6 的 ordinary N-2、AC-61/72 successor ID/owner/expiry 需人类/架构确认；B4/B1 的 UNKNOWN/永久失败恢复所有者需人类确认；修复后复审；人类批准 ADR 前不得进入 plan/tasks/实现
- 取代: 无（不取代 round 1/2 记录）
- AC 位移: **无**（AC-62/69/71 仍 `有引用`；AC-61 仍 `有引用`、拆出；AC-72 仅后端段 `已验证`、整体不升级；AC-27A 仍 historical/AC-REF；ADR 不升级任何 AC）
- 风险层/模型/轮次: R3; 模型: v0.3 的 M1 范围/M2 DDL/M3 审批/M4 Saga/M5 状态/M6 五窗口/M7 取代；轮次: **R3 reset 1/2（FAIL）**; 升级: 无; 未决: 0 个 `[NEEDS CLARIFICATION]` 标签；3 个人类/架构裁决（UNKNOWN/普通售后 N-2/AC-61/72 successor）+ 8 blocker

### 2026-12-01 审查: OPS-TOOL-01 - refund-ops 服务端 admin RPC 重写（R3 2/2 FAIL；8 剩余 blocker；2-FAIL 停止）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-tool-adr`（独立；未参与写作；见 `docs/implementation/OPS-TOOL-01/evidence/review.md` 的 “R3 2/2 复审”节）
- 级别: 契约变更（ADR）; 阶段: Spec; base..head: `de56421..57eb266`（round 1 `b583045`；0.2 `45379b8` + `57eb266`；`57eb266` 仅 ADR）
- Spec 和 ADR: `docs/adr/0015-refund-ops-tool.md` 0.2（107 行）；ADR-0007 Rev 2.3 §4.1/§5.6/§8/§9/§12.5.1、`0007-amd1-addendum-ops-manual.md` 1.0/errata 1.1、`docs/ops.md` PAY-OPS-REPLAY-01、SPEC-0002 AC-61/62/69/71/72、现有 Order/AfterSales/Identity schema、`ReleaseRefundCommitment`
- 结论: **FAIL（R3 2/2；8 剩余 blocker；2-FAIL 停止）**——**B10 完全关闭**：§7.1 精确取代 `docs/ops.md`/addendum、工具为主、紧急 SQL 回退至 2026-12-31、AC-27A 不变、AC 不自动升级；**B1/B2/B5/B6/B8 部分关闭**；**B3/B4/B7/B9 未关闭**。剩余 **R1** 跨服务：§1 `:24` “Order 在 admin 事务编排中调用 AfterSales” + §4.1 `:45` “AfterSales `SELECT ... FOR UPDATE` 锁 task”无法跨 RPC/两库保持，ADT 无 service 鉴权/暴露边界，`AdminClearRefundReviewMirror` 无定义；**R2** re-arm：§4.1 `:45` 只“task 保持 PENDING”，无 `attempts=0`/lease 清空，S6 未要求 `order_no+group_no` 精确组证明，CAS 后 action 崩溃按 `:46` 永久缺失；**R3** abandon：§4.2 `:52` 把 `refund_applications PENDING/PROCESSING→FAILED_PERMANENT`，但 `PROCESSING` 是 TCC 已准入待付款状态（`tcc_settlement.go:47`），且无 version CAS/lease，缺 `after_sale_logs`/batch `last_error`；**R4** release：§3 `:37` 授权消费“同一 Order tx” vs §4.3 `:59` “包装既有 release”，`ReleaseRefundCommitment` 自开事务（`refund_commitment_release.go:92`），可能出现授权已用未释放；**R5** 身份：仍无 `revoked_at`/`op_id`/`reviewed_at`，`AdminAuthorize` 单调用者填 authorizer/reviewer，审批真实性未定义；`users.status=active` 与实际 `ACTIVE` 不一致；**R6** 审计：`AdminClearRefundReviewMirror` 未定义，authorizations/claims 可删，ticket/owner 校验未落；**R7** AC：`refund_review_claims` 无 claim RPC，`REPLAY` 无 replay RPC，`AdminRefundRecon` 在 Order 但 AC-61 的 Payment/intent/非生效捕获无 Payment 读契约；AC-72 只有 `claimed_at`/“SLA 视图”，无逾期升级动作；**R8** B1：`0026`/`0005` 号已释放，但 ADR 仍无 DDL（PK/UNIQUE/CHECK/索引/回滚）。`release_status: NOT RELEASE`
- 内容: 0.2 改为服务端 admin RPC（CLI 只调 RPC）、Order/AfterSales 所有权、`0026`+`0005`、`refund_ops_authorizations/actions/claims`、D-24 角色矩阵、`used_at` CAS、W1–W5、AC 六类对账、§7.1 取代；仅 ADR 改动，无 `internal/`/`migrations/`/`api/`/`specs/` 变更
- 验证: 只读核对：`552bc32..57eb266` 仅 ADR；`migrations/order` 最大 0025、`migrations/identity` 最大 0004（0026/0005 未占用）；新 `Admin*` RPC 仅文档、无 Go/proto；`refund_applications.PROCESSING` 存在、`after_sale_refund_tasks` 无 version、`refund_commitment_releases` 已有 D-24 字段；未运行测试/CLI/迁移（Spec 阶段无实现，不声称通过）
- 阻断项: 总 8 剩余（R1 跨服务事务/信任；R2 re-arm 复位/S6/action；R3 abandon PROCESSING/version；R4 release 事务；R5 撤销/op_id/审批；R6 AdminClear/审计删除；R7 claim/replay/Payment/AC-72；R8 DDL 约束）
- 已知限制（owner/expiry）: 无（ADR 未批准；不把 blocker 转 known limitation）
- 待办: **2-FAIL 停止/分类/重置**（review-task §6/宪法 9/20；不得第三版局部补丁）；人类/架构裁决 R1 跨服务一致性/服务鉴权、R5 授权撤销/审批真实性、R7 Payment 对账/claim/replay/AC-72 升级归属；作者按 report §12 R1–R8 关闭判据修复并重跑 M1–M10；人类批准 ADR 前不得进入 plan/tasks/实现
- 取代: 无（不取代 round 1 记录；round 1 FAIL 保留在其下方）
- AC 位移: **无**（AC-61/62/69/71 `有引用 -> 有引用`；AC-72 仅后端段 `已验证` 保持、整体不升级；AC-27A 仍 historical/AC-REF；ADR §7.1 明确不自动升级）
- 风险层/模型/轮次: R3; 模型: round 1 M1–M10 + 本轮 R1–R8 剩余项；轮次: **R3 2/2（第二次 FAIL；2-FAIL 停止）**; 升级: 无; 未决: 0 个 `[NEEDS CLARIFICATION]` 标签；3 个人类/架构裁决（R1/R5/R7）+ 8 剩余 blocker

### 2026-12-01 审查: OPS-TOOL-01 - refund-ops 人工运维工具（R3 1/2 FAIL；10 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-tool-adr`（独立；未参与写作；见 `docs/implementation/OPS-TOOL-01/evidence/review.md`）
- 级别: 契约变更（ADR）; 阶段: Spec; base..head: `de56421..552bc32`（`552bc32` 只新增 `docs/adr/0015-refund-ops-tool.md`；无代码/迁移/Spec 改动）
- Spec 和 ADR: `docs/adr/0015-refund-ops-tool.md`（Proposed，101 行）；声称受影响 AC：SPEC-0002 AC-61/62/69/71/72；SPEC-0001 AC-27A（只声明不改状态）；依据 ADR-0007 §4.1/§5.6/§8/§9/§12.5.1、`0007-amd1-addendum-ops-manual.md` 1.0/errata 1.1、`docs/ops.md` PAY-OPS-REPLAY-01、`cmd/refund-commitment-release`、Order/AfterSales/Identity schema
- 结论: **FAIL（R3 1/2；10 blocker）**——模型/契约不可批准：**B1** ADR 新增 `0019_refund_ops.sql` 与现有 `migrations/order/0019_legacy_payment_resolution.sql` 冲突（Order 已到 0025），迁移不可达；**B2** ADR 把 `refund_batches` 当 AfterSales 表（实际 Order），并让 CLI 第二 DSN 直写 `after_sale_refund_tasks`，与 AC-69“AfterSales 拥有 task、Order 不得跨库写”的所有权边界冲突/未授权，W4 的“task 与 batch 两库提交”路径不存在；**B3** re-arm 写“CAS version 清零”，与 AC-69“version 单调递增”及自身 `:83` “version+1”矛盾；前置漏目标 app PENDING/整个 batch 非终态/batch MANUAL_HOLD/task lease/S6；`:83` 先 Order CAS 后 task 回退 errata 1.1 已否决的 B-1（terminal task 仍改写 admission），并漏 TCC batch→ADMITTING CAS 与 W3 恢复模式；**B4** abandon 写“task/批次 MANUAL_HOLD→FAILED_PERMANENT”，与 AC-71/runbook“batch 保持 MANUAL_HOLD、只 app→FAILED_PERMANENT”冲突，且漏普通 task lease、TCC version CAS、`after_sale_logs` 与 `owner_approval_ref`；**B5** release 只写“包装既有 D-24 CLI”，未写 AC-62 两类触发（①REJECTED/CANCELLED、②FAILED_PERMANENT+授权）、新授权表与既有 `refund_commitment_releases` 的权威/事务关系、ordinary 无 app 的 known limitation 与 `package main` 包装接口；**B6** `ops`/`finance` 角色在 Identity 迁移不存在（只 admin/user），无 `revoked_at`/`users.status`/24h 上限/三方互异精确矩阵，`used_at` 无原子消费、无 `op_id`；**B7** W1–W5 与宪法附录 B 五窗口不对应（缺外部 replay/取消确认竞态/release 审计窗口），W4 错误，无跨库 `op_id`/单执行者；**B8** `:50` 说沿用 canonical `last_error` 但 `:78/:83` 要“清”它，违反 AC-72/runbook；三表无追加/删除/唯一 action 保护，缺 `op_id`/撤销；**B9** AC-61 只给 `recon` 一行（无 replay 子命令/多源对账/30min）、AC-72 无 24h/7d/升级、`REVIEW-REQUIRED-ALERTS-01` 部署仍 DEFERRED，却称“规则已交付”；无 clause→检查→证据/owner/expiry；**B10** 未精确取代 runbook `:948-952,1233-1238`/addendum 的“no tool/授权表/禁止”文本，批准后文本冲突；未写 AC-61/62/69/71/72 不升级、人工 SQL 回退/双轨。`release_status: NOT RELEASE`
- 内容: 仅新增 ADR-0015（CLI queue/claim/rearm/abandon/release/recon；三张 Order 新表；D-24 字段；W1–W5；AC 映射）；无 `internal/`/`migrations/`/`api/`/`specs/` 改动；未实现 `cmd/refund-ops`
- 验证: 只读事实核对（本报告 §1/§9）：`git diff de56421..552bc32` 仅 ADR；`migrations/order/0019_legacy_payment_resolution.sql` 已占用 0019（最新 0025）；`refund_batches`/`refund_applications` 在 `migrations/order/0017`，`after_sale_refund_tasks` 在 `migrations/aftersales/0010`；Identity 只 seed `admin`/`user`；`refund_commitment_releases` 已有 D-24 字段/UNIQUE/CHECK；**未运行**任何测试/CLI/迁移（Spec 阶段无实现，不声称测试通过，不冒充 HEAD 证据）
- 阻断项: 总 10（B1 迁移编号；B2 跨服务所有权/DB 边界；B3 re-arm；B4 abandon；B5 release/D-24；B6 身份/权限；B7 并发/崩溃窗口；B8 canonical/审计防篡改；B9 AC 映射/证据计划；B10 取代/非目标/AC 不升级）
- 已知限制（owner/expiry）: 无（本 ADR 未批准；不把实际缺陷/blocker 转 known limitation）
- 待办: 作者按 `docs/implementation/OPS-TOOL-01/evidence/review.md` §4 的 B1–B10 关闭判据修复并重跑 M1–M10；B2/B6/B10 中“CLI 直写 AfterSales vs RPC”“ops/finance 角色模型”“已批准 runbook/addendum 取代范围与人工 SQL 回退”需人类/架构裁决；修复后复审；人类批准 ADR 前不得进入 plan/tasks/实现；N1–N3 hardening（CLI/DB 超时、并发 claim/转移测试、输出/审计 schema；owner `lead`/2026-12-31，不阻断）
- 取代: 无
- AC 位移: **无**（AC-61/62/69/71 `有引用 -> 有引用`；AC-72 仅后端段 `已验证` 保持、整体不升级；AC-27A 仍 historical/AC-REF；本 ADR 为 Proposed，不写 AC 状态）
- 风险层/模型/轮次: R3; 模型: M1 CLI/M2 三表/M3 re-arm/M4 abandon/M5 release/M6 身份/M7 并发崩溃/M8 迁移回滚/M9 可观测对账/M10 取代非目标；轮次: **R3 1/2**; 升级: 无（作者 R3，审查者维持）; 未决: 0 个 `[NEEDS CLARIFICATION]` 标签；3 个人类/架构裁决 + 10 blocker

### 2026-12-01 审查: OPS-ALERTS-01 - 复核队列 5 分钟告警规则（R2 2/2 SCOPED-PASS；B1/B2 关闭）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-alerts-01`（独立；未参与写作；见 `docs/implementation/OPS-ALERTS-01/evidence/review.md` §9）
- 级别: 实现变更（ops 告警配置）; 阶段: 代码; base..head: `d70b520..738624a`（code/config `12726c7`；`738624a` 仅 evidence）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-61/AC-72（AC-69/AC-71 不改状态）；`docs/ops.md` 复核对账段；`REVIEW-REQUIRED-ALERTS-01`（DEFERRED，owner ops/2026-12-31）
- 结论: **SCOPED-PASS（R2 2/2；声明范围=告警规则段；非 AC-72 全量）**——**B1 关闭**：`evidence/checks.txt` 绑 code HEAD `12726c7`，`./scripts/check-alerts.sh` → `[alerts] OK (6 backlog rules)` + `SUCCESS` + `EXIT=0`；审查者 `git archive 12726c7` 复现同输出，base `d70b520` 同命令为 4 条（修复前 oracle）；`evidence.md` 已有【测试范围】【未覆盖范围】【取舍】；`git diff 12726c7..738624a` 仅 evidence。**B2 关闭**：`plan.md:16`/`docs/ops.md:936-941` 明确 5 分钟 SLA 载体=`MallRefundReviewPending`（backlog>0，for 1m，约 1–2m firing），`MallRefundReviewStalled` 为 >5m 升级（约 7m）；promtool 边界 `0x5 1x15`/`0x5 301x15` 5m Pending 无告警、7m 两条 firing；审查者独立探针确认 Stalled 5m/6m 无 firing、7m firing。规则/测试/结构守卫/`docs/ops.md` 在 code HEAD 复跑通过；`git diff d70b520..12726c7 -- internal migrations api frontend specs` 空；无“值班部署已完成/告警已上线”的过度声明；`release_status: NOT RELEASE`
- 内容: round-2 diff 仅 `alerts_test.yml` 边界 series/eval_time、`plan.md` SLA 载体说明、`docs/ops.md` 5 分钟载体/升级说明、`scripts/check-alerts.sh` 输出标签；`alerts.yml` 规则本体未改；`738624a` 仅 evidence；未改代码/迁移/AC 正文
- 验证: 审查者 HEAD `738624a` 复跑 `./scripts/check-alerts.sh` **OK (6 backlog rules)/SUCCESS/EXIT 0**；code HEAD `12726c7`（`git archive`）同输出；base `d70b520` **OK (4 after-sale backlog rules)/SUCCESS**；独立 promtool 探针 **5m/6m 无 Stalled、7m firing**；未跑真实 Alertmanager/值班/live Prometheus（见 review §9.4/§9.6）
- 阻断项: 总 0（B1/B2 关闭）；非缺陷注记 N2–N7 非阻断
- 已知限制（owner/expiry）: 真实 Alertmanager 路由/值班部署未验证（范围 ALERTS-01 deployment；owner ops/2026-12-31）；after-sale 告警与 review 告警对普通售后 REVIEW 项重复覆盖/重复分页（owner ops/2026-12-31）；abandon 负债项仍计入 gauge、规则无法区分 active review 与负债（owner ops/2026-12-31；人类接受待定）；`spec.md:1171`/`docs/ops.md:827` 的“rule not delivered/until they land”对规则段已过期（owner lead/ops/2026-12-31）
- 待办: 人类合入/Release（SCOPED-PASS 不是 Release）；ALERTS-01 的部署/值班仍 DEFERRED（owner ops/2026-12-31）；N6 补 `MallRefundReviewStalled` 5m/6m no-fire + backlog=0/oldest=299 负例（hardening，owner lead/2026-12-31）；N2 去重 after-sale 告警（owner ops/2026-12-31）；N3 abandon 标注/人类接受（owner ops/2026-12-31）；N4 同步 DEFERRED 措辞；N5 注释/描述文案；N7 ops 部署时确认 SLA 载体选择（owner ops/2026-12-31，非 blocker）
- 取代: 无（不取代 round-1 记录；round-1 FAIL 保留在其下方）
- AC 位移: **无**（AC-61/69/71 `有引用 -> 有引用`；AC-72 仍仅后端段 `已验证`；`REVIEW-REQUIRED-ALERTS-01` 仍 DEFERRED，不整体升级 AC-72/61）
- 风险层/模型/轮次: R2; 模型: 变更切片（M1 规则/M2 promtool/M3 结构守卫/M4 文档/M5 证据/M6 指标刷新）；轮次: **R2 2/2（最终 SCOPED-PASS）**; 升级: 无; 未决: 0 blocker（N2–N7 非阻断）

### 2026-12-01 审查: OPS-ALERTS-01 - 复核队列 5 分钟告警规则（R2 1/2 FAIL；2 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ops-alerts-01`（独立；未参与写作；见 `docs/implementation/OPS-ALERTS-01/evidence/review.md`）
- 级别: 实现变更（ops 告警配置）; 阶段: 代码; base..head: `d70b520..a8070e0`
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-61/AC-72（AC-69/AC-71 不改状态）；`docs/ops.md` 复核对账段；`REVIEW-REQUIRED-ALERTS-01`（DEFERRED，owner ops/2026-12-31）
- 结论: **FAIL（R2 1/2；2 blocker）**——规则文件/promtool/结构守卫/`docs/ops.md` 指向在 HEAD `a8070e0` 可复跑通过（`./scripts/check-alerts.sh` → `[alerts] OK (6 after-sale backlog rules)` + `SUCCESS`，prom/prometheus:v3.1.0），diff 仅 deploy/docs/scripts、无代码/迁移/AC 正文；但 **B1** `evidence/checks.txt:1` 绑定 base `d70b520` 却记录 6 条规则，base 实跑只有 4 条（`git archive d70b520` 复现），且缺【测试范围】【未覆盖范围】【取舍】；**B2** `MallRefundReviewStalled` 的 `oldest > 300` + `for: 1m` 在 gauge 1m 刷新/eval 15s 下最早约 6m（1m 步长 promtool 探针 5m/6m 不 firing、7m firing），与 `plan.md:30`“5 分钟语义一致”不符；`MallRefundReviewPending` 可更早但 plan/docs 未指定其为 5 分钟 SLA 载体；`release_status: NOT RELEASE`
- 内容: 新增 `MallRefundReviewPending`/`MallRefundReviewStalled`、promtool 用例、`check-alerts.sh` required map、`docs/ops.md` 对账段与 implementation docs；无 `internal/`/`migrations/`/`api/`/`frontend/`/`specs/` 改动；未改 AC 正文
- 验证: 审查者 HEAD `a8070e0` 复跑 `./scripts/check-alerts.sh` **OK/SUCCESS/EXIT 0**；base `d70b520`（`git archive` 临时树）复跑 **OK (4 …)/SUCCESS/EXIT 0**；审查者临时 promtool 探针（`0x5 301x10`，eval 5m/6m/7m）**5m/6m 无 firing，7m firing**；未跑真实 Alertmanager/值班部署/live Prometheus（未覆盖，见 review.md §7）
- 阻断项: 总 2（B1 证据绑定/三节/事实不符；B2 5 分钟告警语义/边界证据）；非缺陷 0
- 已知限制（owner/expiry）: 真实 Alertmanager 路由/值班部署未验证（范围 ALERTS-01 deployment；owner ops/2026-12-31）；after-sale 告警与 review 告警对普通售后 REVIEW 项重复覆盖/重复分页（owner ops/2026-12-31）；abandon 负债项仍计入 gauge、规则无法区分 active review 与负债（owner ops/2026-12-31；人类接受待定）；`spec.md:1171`/`docs/ops.md:827` 的“rule not delivered/until they land”对规则段已过期（owner lead/ops/2026-12-31）
- 待办: 按 B1/B2 关闭判据修复（B1 在送审 HEAD 复跑并重绑 + 三节；B2 明确 5 分钟 SLA 载体、补“条件在 5m 才成立”的边界用例并同步 plan/docs；若无法满足则回 Spec/ADR，不夹带 metric 改动）；N1 hardening 边界/负例（owner lead/2026-12-31）；N2 去重 after-sale 告警（owner ops/2026-12-31）；N3 abandon 标注/人类接受（owner ops/2026-12-31）；N4 同步 DEFERRED 措辞；人类合入/Release（FAIL 不是 Release）
- 取代: 无
- AC 位移: **无**（AC-61/69/71 `有引用 -> 有引用`；AC-72 仍仅后端段 `已验证`；`REVIEW-REQUIRED-ALERTS-01` 仍 DEFERRED，不整体升级 AC-72/61）
- 风险层/模型/轮次: R2; 模型: 变更切片（M1 规则/M2 promtool/M3 结构守卫/M4 文档/M5 证据/M6 指标刷新）；轮次: **R2 1/2**（若人类按 review-task §5 把三节缺失判为退回，则本轮不计）；升级: 无; 未决: B1/B2

### 2026-12-01 状态变化: PAY-AC6971-STATUS-01 - AC-69/AC-71 保持 有引用（不升级 已验证）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac6971-status`（独立；未参与写作；见 `docs/implementation/PAY-AC6971-STATUS-01/evidence/status-sync.md`）
- 级别: 实现变更（doc-only 状态同步）; 阶段: 代码（验收表）; base..head: `975d18f..工作树`（HEAD `975d18f`；本 change 仅 docs，未提交、未改代码/测试）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-69/AC-71/§5.10；`docs/adr/0007-payment-settlement-admission.md` §8；`docs/adr/0007-amd1-addendum-ops-manual.md` 1.0+errata 1.1
- 结论: **状态保持（R2；0 blocker）**——AC-69/AC-71 均 `有引用 -> 有引用`，不升级 `已验证`：自动路径/REVIEW 持久化/镜像/幂等/终态集合/abandon 后 0 rows 有已审证据且本审查者 HEAD `975d18f` 复跑通过（order 29/29、TCC 复核 11/11、aftersales 5/5）；但关键人工分支仍只有 runbook SQL（`docs/ops.md:943-951` 无 ops 工具，豁免仅 AC-27-NOWB/LIVE），授权/S6 证据/审计工单前置无代码或测试强制；re-arm 拒绝分支/处置日志/工单、新 `refund_id` 续办、同订单其他健康组不得打款、re-arm 后多组 Σ/仍不可判定、AC-72 SLA 与人工入口（REVIEW-REQUIRED-ALERTS-01/ENTRY-01 未验证）、AC-61 对账未覆盖；SCOPED-PASS 非全量；`release_status: NOT RELEASE`
- 内容: 只改 `spec.md` §15.1 AC-69/AC-71 行（证据/审查者；状态保持）+ 本 evidence + 台账；不改 AC/INV 正文、其他 AC、§15.3；不改代码/测试；不提交 git
- 验证: HEAD `975d18f` 独立复跑（MySQL 127.0.0.1:3306；包间串行）：order `TestAC71|TestAC50Review|TestAC62|TestAC69` **PASS 29/29（65.401s）**、order `TestTCCReview|TestAC71` **PASS 11/11（15.268s）**、aftersales `TestReview|TestRefundTask` **PASS 5/5（4.073s）**；聚焦无 SKIP；未跑全包/race/drill（不声称）；日志见 `docs/implementation/PAY-AC6971-STATUS-01/evidence/`；`go1.27.4`（repo-local toolchain）
- 阻断项: 总 0；非缺陷 0（未升级原因是覆盖/交付缺口，不是本次 doc-only 的 blocker）
- 已知限制（owner/expiry）: 人工 re-arm/abandon/释放无 ops 入口/工具（runbook SQL；`docs/ops.md:943-951`）、re-arm 拒绝分支/处置日志/工单/新 `refund_id` 续办/AC-61 对账未覆盖（AC-69）；同订单其他健康组不得打款、re-arm 后多组 Σ/跳过 `SETTLED`/仍不可判定、AC-72 SLA 告警与人工入口（REVIEW-REQUIRED-ALERTS-01/ENTRY-01）未覆盖（AC-71）；范围 AC-69/AC-71；受影响不变量 INV-51/INV-45；owner `lead`/expiry 2026-12-31；人类接受待定
- 待办: 人类合入/Release（状态同步不是 Release）；后续升级 `已验证` 前补 evidence §5.1 G1–G7（ops 入口/授权/审计工单、拒绝分支负例、新 `refund_id` 续办、多组 Σ/跳过 `SETTLED`、AC-72 SLA 告警/入口、AC-61 对账），并重新独立复跑 + 独立 oracle；不把本次 `有引用` 当全量验收
- 取代: 无（不取代 `PAY-OPS-MANUAL-02` SCOPED-PASS；只更新其 AC-69/71 状态陈述的证据/审查者列）
- AC 位移: `specs/0002-payment-settlement-admission/spec.md` AC-69 `有引用 -> 有引用`、AC-71 `有引用 -> 有引用`（无状态位移；§15.1 证据/审查者更新，明确不升级）
- 风险层/模型/轮次: R2; 模型: 变更切片（AC-69 clause 1–9 / AC-71 clause 1–7 的覆盖矩阵与缺口）; 轮次: R2 1/2（doc-only；0 blocker）; 升级: 无; 未决: 未覆盖分支见已知限制（不阻断“保持 有引用”）

### 2026-12-01 审查: AC27-TASK-GUARD-01 - explicit Refund 拒绝重开 FAILED_PERMANENT（R3 1/2 PASS；0 blocker；KL 关闭）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac27-task-01`（独立；未参与写作；见 `docs/implementation/AC27-TASK-GUARD-01/evidence/review.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `d220da6..daf6adc`（代码 `3885969`；`daf6adc` 仅 evidence/docs）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` AC-27/§16.2 `AC-27-NOWB-01`；`specs/0002-payment-settlement-admission/spec.md` AC-62/69/71（不改状态）；`docs/adr/0007-payment-settlement-admission.md` §8（Task 状态机）/§5.5/§12.5.1；`docs/ops.md:1043`
- 结论: **PASS（R3 1/2；0 blocker；本 change 范围）**——`ensureRefundTaskTx` 的 INSERT + SELECT FOR UPDATE 串行化；`FAILED_PERMANENT` 被拒（`Conflict`/`REFUND_TASK_TERMINAL`），PENDING/PROCESSING/DONE 无数据副作用；`Refund` REFUNDING/APPROVED 两分支与 shortage 调用方在错误时回滚（after-sale 不变、0 Payment/outbox）；新售后/新 `refund_id` 创建独立 task；TCC `refund_batches` 同 batch/refund_id 重试语义未改（无 order/migrations/api diff）。`release_status: NOT RELEASE`
- 内容: 收窄 `ensureRefundTaskTx`（`workers.go:1039-1057`）；新增 `TestRefundRPCDoesNotReopenFailedPermanentTask`；更新 scanner 测试注释；无 schema/TCC/Payment/Order 改动
- 验证: 审查者 HEAD `daf6adc`（代码 `3885969`）独立复跑（MySQL 127.0.0.1:3306；包间串行）：`go test -p 1 ./internal/services/aftersales -count=1` **PASS 25.164s**；聚焦 3/3 **PASS 1.966s**；聚焦 `-race` **PASS 1.844s**；`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；base `d220da6` + 新测试 **FAIL**（`reopen error = <nil>`，`refund_task_terminal_test.go:36`），证明修复前可失败；审查者临时并发探针（4 goroutine 同 `after_sale_no`，`-race`）**PASS**：全部 Conflict、task 仍 FAILED_PERMANENT、0 Payment；`git diff 3885969..daf6adc -- internal/` 空；`git diff d220da6..daf6adc -- internal/services/order migrations api` 空
- 阻断项: 总 0；非缺陷 0
- 已知限制（owner/expiry）: 部署式多服务 LIVE、AC-27A 告警/入口、ops 对 `REFUND_TASK_TERMINAL` 的人工新单入口未覆盖（owner `lead`/2026-12-31）；范围本 change；受影响不变量 INV-45/INV-51；人类接受待定
- 待办: 人类合入/Release（PASS 不是 Release）；AC-27 整体仍 `有引用`，不声称 AC-VERIFIED；作者同步 ADR/AC 文字（`docs/open-work.md` P1-3：`0007-amd1-addendum-ops-manual.md` §4.1/§8 的“无代码 guard；显式新请求可能重开”已过期；owner `lead`/2026-12-31）与 evidence 的 vet/build 日志/计时（N1–N5，非阻断）；hardening: 并发同 key 拒绝/新 refund_id 正例的断言（含旧终态重查、outbox/admission 零调用；owner `lead`/2026-12-31）
- 取代: 无
- AC 位移: 无（AC-27/27A 仍 `有引用`；SPEC-0002 AC-62/69/71 不改状态；本 change 只关闭 `AC-27-LIVE-01` 的 explicit `Refund` KL 代码层）
- 风险层/模型/轮次: R3; 模型: 变更 + 相邻（T1 task 终态 / T2 新 refund / T3 调用方副作用 / T4 TCC refund_batches / T5 其他写入点）; 轮次: **R3 1/2**; 升级: 无; 未决: 0 blocker（N1–N5 非阻断）

### 2026-12-01 状态变化: PAY-AC41-STATUS-01 - AC-41 验收状态 未验证 -> 有引用（R2 doc-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac41-status`（独立；未参与写作；见 `docs/implementation/PAY-AC41-STATUS-01/evidence/status-sync.md`）
- 级别: 实现变更（doc-only 状态同步）; 阶段: 代码（验收表）; base..head: `4cecd86..工作树`（HEAD `4cecd86`；本 change 仅 docs，未提交、未改代码/测试）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-41；`docs/adr/0007-payment-settlement-admission.md` §4.1/§5.1（`pay:<payment_no>:dup`）
- 结论: **状态变化（R2；0 blocker）**——AC-41 三个 clause 已有可复跑已审证据：Payment 非生效捕获 dup 退款/账本/任务 `DONE`、Order 第二支付 `DUPLICATE_PAYMENT` 与并发 CAS 唯一胜者、同 `payment_no` 回调重放幂等；独立审查 `PAY-AC41-01` R3 2/2 SCOPED-PASS（HEAD `22f49be`）+ 本次 HEAD `4cecd86` 复跑（payment 3/3、order 3/3、AC-44 1/1，含 `-race`）。**不升级 `已验证`**：仍有未覆盖关键分支（并发败者退款执行 Payment 侧无端到端断言、全额退款金额未直接断言、`refund_state=FULL`（`REFUNDED`）或 `REFUNDING` 的 `DUPLICATE_PAYMENT` 信号 N1、TCC DTM/NATS 与跨实例 worker、TCC 并发 CAS 落败、legacy 空身份 second capture §4.4）；`release_status: NOT RELEASE`
- 内容: 只改 `spec.md` §15.1 AC-41 行（状态/证据/审查者）+ 本 evidence + 台账；不改 AC/INV 正文、其他 AC；不改代码/测试；不提交 git
- 验证: 任务书命令在 HEAD `4cecd86` 独立复跑（MySQL 127.0.0.1:3306；包间串行）：payment AC-41 **PASS 3/3（1.026s）**、order AC-41 **PASS 3/3（2.593s）**、payment AC-44 **PASS 1/1（0.516s）**；附加 `-race` 同集合 **PASS**（2.077s / 3.463s / 1.551s）；聚焦运行无 `SKIP`，NATS 未设置且本集合不依赖，Redis 不适用；日志见 `docs/implementation/PAY-AC41-STATUS-01/evidence/`
- 阻断项: 总 0；非缺陷 0
- 已知限制（owner/expiry）: 并发败者退款执行（Payment 侧）无端到端断言、全额退款金额未直接断言、`refund_state=FULL`（`REFUNDED`）或 `REFUNDING` 的 `DUPLICATE_PAYMENT` 信号 N1（Payment 仍退款）、TCC DTM/NATS 端到端/跨实例 worker/TCC 并发 CAS 落败、legacy 空身份 second capture 依赖 §4.4；范围 AC-41 三 clause；受影响不变量 INV-31/INV-37/INV-39；owner `lead`/expiry 2026-12-31；人类接受待定
- 待办: 人类合入/Release（状态变化不是 Release）；后续补 AC-41 并发败者退款端到端/全额金额断言/TCC DTM 证据后再评估 `已验证`；不把本次 `有引用` 当全量验收
- 取代: 无
- AC 位移: `specs/0002-payment-settlement-admission/spec.md` AC-41 `未验证 -> 有引用`（证据见 §15.1；`docs/implementation/PAY-AC41-STATUS-01/evidence/status-sync.md`）
- 风险层/模型/轮次: R2; 模型: 变更切片（AC-41 clause 1/2/3 分支覆盖与缺口）; 轮次: R2 1/2（doc-only；0 blocker）; 升级: 无; 未决: 未覆盖分支见已知限制（不阻断 `有引用`）

### 2026-12-01 审查: SEC-DEPS-01 - R3 2/2 最终 PASS（B1 关闭；0 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-sec-deps-01`（独立；未参与写作；见 `docs/implementation/SEC-DEPS-01/evidence/review.md` 的“R3 2/2 修复验证”节）
- 级别: 实现变更（依赖安全 + AI provider 适配）; 阶段: 代码; base..head: `9815e3f..f62d0ef`（code `a871211`；`f62d0ef` 仅 evidence/docs；`a871211..f62d0ef` 无 `internal/`/go.mod/go.sum delta）
- Spec 和 ADR: 无（依赖安全；AI provider 适配不改 AC）
- 结论: **PASS（R3 2/2；0 blocker；B1 关闭）**——B1 根因消除：实际 `go list -m` = `x/net v0.61.0`/`compress v1.20.2`/`quic-go v0.59.1`，与 plan/evidence 一致；19 个额外升级（sonic/gin JSON/validator/mimetype/sse/goccy-json/mongo-driver/toml/ugorji/cpuid/go-urn/isatty/x-arch/x-mod 等）已移除并保持 base；provider 所需 `eino-ext/openai v0.1.13`、`eino-ext/libs/acl/openai v0.1.17`、`evanphx/json-patch v0.5.2`、`meguminnnnnnnnn/go-openai v0.1.2` 齐全；MVS 强制 `x/crypto v0.58.0`/`x/sync v0.24.0`/`x/sys v0.49.0`/`x/text v0.43.0`/`x/tools v0.51.0` 由 `go mod graph` 证实（x/net→x/crypto·x/sys·x/text；x/text→x/sync·x/tools）；`deepseek-go`/`ollama`/`godotenv` 移除（`go mod why` 均“不需要”，`go.sum` 0）；`genproto/rpc` 仅 direct/indirect 分类，版本不变；`go mod tidy -diff` 0；新 `go.mod` 与审查者 round 1 独立最小化仿真逐字节一致。HEAD `f62d0ef`（code `a871211`）Go 1.27.4 `govulncheck ./...` **0 可达**、`go test ./...` **0 FAIL**、`-race ai` **PASS（1.154s）**、`make lint`/`go vet`/`go build` **0**；provider 语义/契约测试仍成立，CI 安全门禁无抑制/`continue-on-error`。`release_status: NOT RELEASE`
- 内容: 从 base `9815e3f` 重建最小依赖集；只保留 provider 切换、三个修复版、五个 MVS 强制项与 `genproto/rpc` 分类；移除初版 19 个额外升级；evidence §0 记录 B1 更正与实测版本
- 验证: 审查者 HEAD `f62d0ef`（code `a871211`）独立复跑：`govulncheck ./...` **0/EXIT 0**；`go test ./... -count=1 -p 1` **EXIT 0（0 FAIL）**；`go test -race ./internal/services/ai -count=1` **EXIT 0（1.154s）**；`go test -run TestDeepSeekAdapter -v` **PASS**；`make lint` **0 issues**、`go vet ./...` **0**、`go build ./...` **0**、`go mod tidy -diff` **0**；`git diff a871211..f62d0ef -- internal/ go.mod go.sum` 空；`checks.txt:1` 绑 `a871211`
- 阻断项: 总 0；非缺陷 0
- 已知限制（owner/expiry）: 真实 DeepSeek live/流式/工具调用差异未验证（范围：真实 DeepSeek OpenAI 兼容 endpoint；受影响不变量：AI provider 契约与 `AI_PROVIDER=deepseek` 配置语义；owner `lead`/2026-12-31；人类接受待定）；N1 `TestDeepSeekAdapterContract` 未断言 request model、未覆盖 `BaseURL` 空回退/`MaxTokens=0`（hardening，owner lead/2026-12-31）；N3 `static.txt:1` 仍绑 `9009505` 而 `evidence.md:31-32` 仍引用它、`evidence.md:38` race 耗时仍为 round-1 的 1.994s（round-2 `checks.txt` 为 1.159s），但 `checks.txt` 已绑 `a871211` 且含 lint/vet/build，审查者独立复跑 tidy/lint/vet/build 均 0（证据 hygiene，非行为缺口；作者下次 docs 提交重绑或改指针）；N4 `docs/ai-design.md:32` 措辞（未改文本，非阻断）；N5 CI `govulncheck@latest` 未 pin/`Dockerfile:11` 浮动 tag/`go.mod:7` toolchain `1.27.1`（hardening/backlog，owner lead/2026-12-31）
- 待办: 人类合入/Release（PASS 不是 Release）；N3 的 `static.txt` 重绑/表指针修正随下次 docs 提交；N1 hardening、N2 人类接受、N5 backlog 按 owner/expiry 跟踪
- AC 位移: 无（无 Spec/AC；不改 AI 对外 `AI_PROVIDER` 语义）
- 风险层/模型/轮次: R3; 模型: D1 依赖图（满足）/ D2 CI Go / D3 AI provider / D4 安全门禁 / D5 配置部署 / D6 回滚 / D7 live AI；轮次: **R3 2/2（最终 PASS）**; 升级: 无（作者 R3）；未决: 0 blocker（N1–N5 非阻断）

### 2026-12-01 审查: SEC-DEPS-01 - 依赖漏洞清零 + AI provider 适配（R3 1/2 FAIL；1 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-sec-deps-01`（独立；未参与写作；见 `docs/implementation/SEC-DEPS-01/evidence/review.md`）
- 级别: 实现变更（依赖安全 + AI provider 适配）; 阶段: 代码; base..head: `9815e3f..916e1c9`（code `9009505`；`916e1c9` 仅 evidence/docs）
- Spec 和 ADR: 无（依赖安全；AI provider 适配不改 AC）
- 结论: **FAIL（R3 1/2；1 blocker B1）**——审查者独立复现：HEAD `916e1c9`（code `9009505`）Go 1.27.4 `govulncheck ./...` **0 可达**；base `9815e3f` 用 Go 1.27.1 复跑 **23 条可达**（摘要：3 modules + Go 标准库；条目含 compress 1/x-net 5/quic-go 1/ollama 8，其中 5 条 x-net 与 stdlib http2 共用受影响面；与 CI run `46528274053` 的 23 一致），base 用 1.27.4 为 15；ollama/deepseek-go 已从 `go.mod`/`go.sum` 移除（`go mod why` 均“不需要”）；`go test ./... -p 1`、`go test -race ./internal/services/ai`、`make lint`、`go vet ./...`、`go build ./...`、`go mod tidy -diff` 全部 0。**B1**：plan `plan.md:14`、evidence `evidence.md:15,40`、commit `9009505` 只声明 `x/net v0.61.0`/`compress v1.20.2`/`quic-go v0.59.1`，实际 `go list -m` 为 `x/net v0.61.0`、**`compress v1.20.3`**、**`quic-go v0.64.1`**；`go.mod` 另含 19 个未声明、非修复必需的升级（sonic/sse/validator/mimetype/goccy-json/mongo-driver/toml/ugorji/x-arch/x-mod 等）。独立最小化仿真（base + 仅 openai 适配器 + 三个修复版本 + x/crypto）经 `go mod tidy` 后 19 个模块保持 base 版本，`govulncheck` 仍 0、AI 测试 PASS，证明额外升级不是 provider 切换/漏洞修复所需；evidence 的 before/after 表因此不完整。`release_status: NOT RELEASE`
- 内容: CI Go `1.27.1`→`1.27.4`；移除 `ollama v0.6.5`/`deepseek-go`，provider 从 `eino-ext/deepseek` 切到 `eino-ext/openai`（DeepSeek OpenAI 兼容 endpoint）；`MaxTokens` 仅 >0 传指针；`BaseURL` 空回退 `https://api.deepseek.com`；mock 不变
- 验证: 审查者 HEAD `916e1c9`（code `9009505`）独立复跑：`govulncheck ./...` **0/EXIT 0**；`go test ./... -count=1 -p 1` **EXIT 0（无 FAIL）**；`go test -race ./internal/services/ai` **EXIT 0（2.302s）**；`make lint` **0 issues**、`go vet ./...` **0**、`go build ./...` **0**；`go mod tidy -diff` **0**；`go mod why` 无 ollama/deepseek-go，`go.sum` 无残留。base `9815e3f` Go 1.27.1 `govulncheck` **23/EXIT 3**、Go 1.27.4 **15/EXIT 3**；最小化仿真 `govulncheck` **0**、AI 测试 PASS；审查者 overlay request-body 测试确认 model/`max_tokens`（0 不传）/temperature 行为。CI API 确认 run `46528274053` 唯一失败 step 为 `Vulnerability scan`，其余 18 step success
- 阻断项: 总 1（B1 依赖版本/范围声明与 `go.mod` 事实不符、含未声明且非必需的额外升级；证据 before/after 不完整）；非缺陷 0
- 已知限制（owner/expiry）: live DeepSeek/流式/工具调用差异未验证（范围：真实 DeepSeek OpenAI 兼容 endpoint；受影响不变量：AI provider 契约与 `AI_PROVIDER=deepseek` 配置语义；owner `lead`/2026-12-31；人类接受待定）；真实 GitHub Actions/完整集成测试/全仓 `-race`/Docker 构建未跑（owner `lead`/2026-12-31）
- 待办: 按 B1 关闭判据修正（版本与 `go list -m` 一致；额外升级移除或逐项声明理由/风险/覆盖，R3 模型 D1 与 evidence before/after 完整）；N1 hardening：`TestDeepSeekAdapterContract` 未断言 request model，且未覆盖 `BaseURL` 空回退/`MaxTokens=0`（owner lead/2026-12-31）；N2 known limitation 补范围/受影响不变量并取得人类接受；N3 `static.txt` 缺 vet/build 原始输出、`checks.txt` 未列命令/环境（证据格式注记）；N4 `docs/ai-design.md:32` “DeepSeek ChatModel (eino-ext)” 措辞（未改文本，非阻断）；N5 CI `govulncheck@latest` 未 pin、`Dockerfile:11` 浮动 `golang:1.27-alpine`、`go.mod:7` `toolchain go1.27.1`（hardening/backlog，owner lead/2026-12-31）；人类合入/Release（FAIL 不是 Release）
- AC 位移: 无（无 Spec/AC；不改 AI 对外 `AI_PROVIDER` 语义）
- 风险层/模型/轮次: R3; 模型: D1 依赖图 / D2 CI Go / D3 AI provider / D4 安全门禁 / D5 配置部署 / D6 回滚 / D7 live AI; 轮次: **R3 1/2**; 升级: 无（作者 R3）；未决: B1

### 2026-12-01 审查: PAY-FB-01 - AC-44/45 回调去重与第二支付零副作用证据（R2 SCOPED-PASS）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-fb-01`（独立；未参与写作；见 `docs/implementation/PAY-FB-01/evidence/review.md`）
- 级别: 实现变更（test-only）; 阶段: 代码; base..head: `c63666a..d4c4a46`（code `84cfba1`；`84cfba1..d4c4a46` 仅 evidence/docs）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-44/45（AC-41 既有证据不改）；无 ADR 变更
- 结论: **SCOPED-PASS（R2 1/2；0 blocker）**——AC-44 新增 `payment_callbacks=2`/`MarkPaid=3` 断言（`internal/services/payment/ac44_test.go:56-65`），与 `Callback` post-tx 重放语义一致（3 次回调各一次 `MarkPaid`，无额外扇出）；AC-45 第二支付 `DUPLICATE_PAYMENT` + 订单 `status/paid_cent/settlement_payment_no` 与 status logs/outbox/refund admissions/refund applications 前后快照不变、同支付重试零新增（`internal/services/order/duplicate_payment_integration_test.go:31-65`）；diff 仅 2 测试 + docs，无生产/schema/AC，无删除既有测试；`release_status: NOT RELEASE`
- 内容: 补强 AC-44/45 证据断言；不改生产/迁移/AC
- 验证: 审查者 HEAD `d4c4a46`（code `84cfba1`）独立复跑：`go test -p 1 ./internal/services/payment ./internal/services/order -count=1` **PASS**（payment 23.270s / order 396.614s；作者 16.016s/300.609s）；聚焦 AC-44 **0.478s**、AC-45 **1.643s** PASS；focused `-race` AC-44 **2.005s**、AC-45 **2.430s** PASS；`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；`git diff 84cfba1..d4c4a46 -- internal/` 空；MySQL 127.0.0.1:3306，Redis 不适用；NATS 未设置，order 包 NATS 依赖测试 SKIP（SKIP≠PASS；AC-44/45 不依赖）
- 阻断项: 总 0；非缺陷 0
- 已知限制（owner/expiry）: AC-44 持久化失败不 ack（范围 AC-44 失败路径；受影响 INV: fail-closed/ack-after-commit；lead/2026-12-31，人类接受待定）；AC-45 TCC CAS 落败/post-read、DTM e2e（范围 AC-45 TCC 裁决/恢复；受影响 INV: 结算状态迁移；lead/2026-12-31，人类接受待定）；AC-45 退款执行由 AC-41 引用（AC-41 仍 `未验证`，§15.3 Developer/2026-12-31）
- 待办: 人类合入/Release（PASS 不是 Release）；AC-44/45 保持 `有引用`，不声称已验证；hardening: AC-45 库存/优惠/发货断言、AC-44 per-event/per-callback 计数、AC-45 快照内容、AC-44/45 focused `-race`（owner lead/expiry 2026-12-31）；作者下次 test/docs 提交可修正测试注释 N7 与 `checks.txt` N8（非阻断）
- 取代: 无
- AC 位移: 无（AC-44 `有引用 -> 有引用`、AC-45 `有引用 -> 有引用`；§15.1 证据列更新，不升级）
- 风险层/模型/轮次: R2; 模型: 变更切片（M1 AC-44 回调幂等/去重；M2 AC-45 结算冲突；M3 副作用面未覆盖）; 轮次: **R2 1/2**; 升级: 无（作者 R2；审查者不升级）; 未决: 0 blocker；AC-44/45 升级未决（关键分支未覆盖）
- v5 baseline #1（只记录）: 轮次 R2 1/2；blocker 总数 0；非缺陷阻断 0；按 blocker 计 B 轮次 0；退回 0；注记去向 hardening 4（N1/N5/N6/N9）/ known limitation 3（N2/N3/N4）/ 不适用 2（N7/N8）/ 新 change 0 / 无去向 0；硬化 是

### 2026-12-01 审查: PROTO-GEN-01 - generated mall.pb.go 与 pinned 生成器同步（R2 PASS）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-lint-debt-01`（独立；未参与写作；见 `docs/implementation/PROTO-GEN-01/evidence/review.md`）
- 级别: 实现变更（generated artifact）; 阶段: 代码; base..head: `ba7a37a..8e0d265`（code `e7bd7aa`；`8e0d265` 为 evidence；`922b479` 为无关 GOV docs）
- Spec 和 ADR: 无（generated `api/gen` 与 pinned 生成器同步；CI run `46495741650` `Generated protobuf is current`）
- 结论: **PASS（R2 1/2；0 blocker）**——`api/gen/mall/v1/mall.pb.go` 仅 `CancelIfCreatedReply.status` 注释排版（4 insertions / 9 deletions，全部 `//`/空行）；无 `api/proto`/业务/CI 配置改动；本地 pinned 生成器版本与 CI 一致（protoc-gen-go v1.36.12 / protoc-gen-go-grpc 1.5.1 / libprotoc 36.2）；`make proto` 后 `git diff --exit-code -- api/gen` **0**、`make proto-guard` **OK（1002）**、`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**、`go test ./...`（无 DSN）**PASS**；未发现掩盖 proto 字段演进/生成物漂移；`release_status: NOT RELEASE`
- 内容: 重新生成 `api/gen/mall/v1/mall.pb.go`，仅注释排版与 pinned 生成器输出对齐；无 proto 源/版本/行为变化
- 验证: 审查者 `922b479`（code `e7bd7aa`）独立复跑：`.tmp/bin/protoc-gen-go v1.36.12`、`protoc-gen-go-grpc 1.5.1`、`libprotoc 36.2`；`make proto` + `git diff --exit-code -- api/gen` **0**；`make proto-guard` **OK 1002**；lint/vet/build **0**；`go test ./...` 无 DSN **PASS**；`api/proto`/CI/Makefile/scripts diff **空**；generated 13 行变更全为注释
- 阻断项: 0；非缺陷 0
- 已知限制（owner/expiry）: 真实 GitHub Actions 未实跑（lead/2026-12-15）；带 MySQL/NATS/Redis 的集成测试未跑（lead/2026-12-15）；`make proto-guard` 校验字段演进、generated currency 由 `make proto` + diff 覆盖
- 待办: 人类合入；push 后由 CI 的 `Generated protobuf is current` 复验；无需代码改动
- AC 位移: 无（无 Spec/AC）
- 风险层/模型/轮次: R2; 模型: generated artifact/注释（生产者 pinned、幂等、无状态迁移）; 轮次: **R2 1/2**; 升级: 无; 未决: 真实 CI/集成测试

### 2026-12-01 审查: AC12-CAP-01 - R3 2/2 最终 PASS（B1 关闭；0 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac12-cap-01`（独立；未参与写作；见 `docs/implementation/AC12-CAP-01/evidence/review.md` 的“R3 2/2 修复验证”节）
- 级别: 实现变更; 阶段: 代码; base..head: `5f043ff..55b900c`（本轮代码 `d279a44`；证据 `8516d9d`；`55b900c` 为 round-1 FAIL 台账）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` AC-12（historical）；`specs/0002-payment-settlement-admission/spec.md` AC-50/55；`docs/adr/0007-payment-settlement-admission.md` §5.2
- 结论: **PASS（R3 2/2；0 blocker）——B1 关闭**：恢复 base 5 个测试（`TestBuildRefundAdmissionRequest` freight=200、`LegacyAmountOnly`、`CapsOverAmount` 新语义、`HoldsUndeterminedFreight`、`NormalizesResponsibility`）；`CapsLines` 4 子例（含后行归零）；`RejectsZeroAmountWithLines`/`RejectsNegativeAmount`/`RejectsNegativeLine`；代码新增 `workers.go:738-741` amount<0、`:759-762` amount=0 且有正行拒绝。**N2 关闭**（plan base `5f043ff`）；**N3 关闭**（人类 2026-12-01 选“修读模型”：`remainingLineFacts` qty 耗尽 → 0/0，`refund_lines.go:186-196`；`computeLineRefunds:77-80` 同步归一化；`TestRemainingLineFacts` 5 例）；**N4 关闭**（plan/evidence 声明原地修改入参）；**N1 实质关闭、文字残留**（base `5f043ff` AC12 FAIL round 1 已复现；evidence §6 写 `ae5e330`、§6.1 称“§4”而 §4 未列，无原始日志/ref）；**N5/N6 非阻断**（`evidence.md:24` 标题仍“绑定 bb7e55c”但 `checks.txt:1`/表格行绑 `d279a44`，实际证据未失效；§2 R2 未列读模型；`refund_lines.go:180-185` 注释错位）。`release_status: NOT RELEASE`
- 内容: 恢复 base 测试 + cap 边界/负例 + amount 守卫 + 读模型归一化；`buildRefundAdmissionRequest` 按 line 顺序封顶（`workers.go:767-781`），未封顶路径不变
- 验证: 审查者 HEAD `d279a44` 独立复跑 `go test -p 1 ./internal/services/aftersales -count=1` **ok 35.652s**；聚焦 `TestAC1[0-3]|TestBuildRefundAdmissionRequest|TestRemainingLineFacts -v` **PASS 2.535s**（恢复 5 + CapsLines 4 子例 + 3 负例 + RemainingLineFacts 5 子例 + AC10/11/12/13）；同集合 `-race` **ok 3.653s**；`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；`checks.txt:1` 绑 `d279a44`；`git diff d279a44..HEAD -- internal/` 为空；base `5f043ff` AC12 FAIL 为 round 1 复现
- 阻断项: 0；非缺陷 0
- 已知限制（owner/expiry）: Order 侧真实准入未集成（fake Order，未校验 Lines/Freight；作者已披露）；`ListLineRefunds` 端点/BFF 展示断言未新增（仅 `remainingLineFacts` 单测）；3+ 行/多组 partial captured 组合未覆盖；比例分摊不做（行序封顶）；全包 `-race` 未跑，聚焦 `-race` PASS；Redis 本包不需要
- 待办: 人类合入/Release（PASS 不是 Release）；N1/N5/N6 文字/标签修正（作者下次 docs 提交，非阻断）；N1 建议补 base 失败原始日志/精确 ref
- AC 位移: 无（AC-12 为 SPEC-0001 historical，不改状态；SPEC-0002 AC-50/55 无位移、未改验收表）
- 风险层/模型/轮次: R3; 模型: M1 准入行组成 / M2 Payment+line ledger / M3 Order 组成校验（未改）/ M4 零元·缺货·TCC 调用方 / M5 读模型 `remainingLineFacts`; 轮次: **R3 2/2（最终 PASS）**; 升级: 无（作者 R3）; 未决: 0（N1/N5/N6 非阻断记录）

### 2026-12-01 审查: AC12-CAP-01 - R3 1/2 FAIL（1 blocker B1：封顶负例/边界证据缺口）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac12-cap-01`（独立；未参与写作；见 `docs/implementation/AC12-CAP-01/evidence/review.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `5f043ff..444008d`（代码 `bb7e55c`；`444008d` 为 evidence/docs）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` AC-12（historical）；`specs/0002-payment-settlement-admission/spec.md` AC-50/55；`docs/adr/0007-payment-settlement-admission.md` §5.2
- 结论: **FAIL（R3 1/2；1 blocker B1，证据缺口）**——base `5f043ff` 单跑 AC12 **FAIL**（`after-sale refund lines exceed the effective amount`），HEAD 全包 **ok 35.715s**、聚焦 AC10/11/12/13+CapsLines PASS、聚焦 `-race` **ok 4.598s**、`make lint` **0**、`go vet`/`go build` **0** 均由审查者独立复现。封顶按 line 顺序，与 `processRefundTask` 既有循环一致；封顶后 `Σgoods+freight==amount`，AC12 断言 Payment 300/ledger 300（DB 事实），未发现 over/under-refund；zero/freight hold、AC10/11/13、未封顶路径均未回归；`buildRefundAdmissionRequest` 仅 `refundAdmissionRequest` 调用，零元/TCC/缺货未被封顶误伤。**B1**：测试重写删除了 base 中仍通过的 `HoldsUndeterminedFreight`（唯一 fail-closed 负例）、`LegacyAmountOnly`、`NormalizesResponsibility` 与未封顶 freight=200 断言，新用例只有 3 个 happy path，未覆盖 amount=0/负值/空 lines/多行 remaining 耗尽；高危资金路径缺负例且无人类书面豁免（C4/宪法 10），故不得 PASS/SCOPED-PASS。`release_status: NOT RELEASE`
- 内容: `buildRefundAdmissionRequest` 在 `Σline.goods>amount` 时按 line 顺序封顶 goods 到 amount、freight=0；未封顶路径不变；新增 `TestBuildRefundAdmissionRequestCapsLines`（3 例）；AC12 集成测试转 PASS
- 验证: 见 `docs/implementation/AC12-CAP-01/evidence/review.md` §1：base `5f043ff`（`git archive` 只读）AC12 FAIL；HEAD `go test -p 1 ./internal/services/aftersales -count=1` ok 35.715s；聚焦 `TestAC1[0-3]|TestBuildRefundAdmissionRequestCapsLines` PASS；同集合 `-race` ok 4.598s；`make lint` 0；`go vet ./...`/`go build ./...` exit 0；`checks.txt:1` 绑定 `bb7e55c`，`444008d` 仅 docs
- 阻断项: 总 1（B1 负例/边界证据缺口：删除 fail-closed 测试、未覆盖 amount=0/负值/空 lines/remaining 耗尽、未封顶 freight>0；无人类豁免）；非缺陷 0
- 已知限制（owner/expiry）: Order 侧真实准入未集成（fake Order，作者已披露；owner/expiry 待作者声明）；3+ 行/多组 partial captured 组合未覆盖（同上）；比例分摊不做（行序封顶，作者已声明）；封顶行按全量 quantity 记账可能产生 `remaining_amount>0 & remaining_quantity=0` 读模型（N3；未发现订单级 over/under-refund；待作者声明 known limitation 的 owner/expiry 并经人类接受）；全包 `-race` 未跑；Redis 本包不需要
- 待办: 按 B1 关闭判据补边界/负例测试或取人类书面豁免并在 evidence §4 声明；人类合入/Release（PASS 不是 Release）；N1 base 失败日志/ref、N2 plan base 记录、N3 known limitation 表述、N4 “纯函数”措辞由作者处理（非阻断）
- AC 位移: 无（AC-12 为 SPEC-0001 historical，不改状态；SPEC-0002 AC-50/55 无位移、未改验收表）
- 风险层/模型/轮次: R3; 模型: M1 准入行组成 / M2 Payment+line ledger / M3 Order 组成校验（未改）/ M4 零元·缺货·TCC 调用方; 轮次: **R3 1/2**; 升级: 无（作者 R3）; 未决: B1

### 2026-12-01 审查: LINT-DEBT-01 - R3 2/2 最终 PASS（B2 以 N9 关闭；0 blocker）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-lint-debt-01`（独立；未参与写作；人类 2026-12-01 按 2-FAIL 裁决；见 `docs/implementation/LINT-DEBT-01/evidence/review.md` 的“R3 2/2 最终裁决”节）
- 级别: 实现变更; 阶段: 代码; base..head: `ae5e330..282c2ed`（代码 `4e29bfd`；`31386a1` 重绑 static/shallow；`282c2ed` 台账 docs）
- Spec 和 ADR: 无（静态检查；R3 由审查者从 R2 升级，作者接受；依据 `C5-LINT-PLAN`）
- 结论: **PASS（R3 2/2；0 blocker）**——**B1 关闭**（base 210 = 181/20/9，`base-210.txt` 有 `# base/# worktree/# command/# result`；HEAD 0）。**B2 关闭（N9）**：人类 2026-12-01 接受审查者 `6cd48c8` 独立复跑替代作者 static/shallow 绑定；作者 `31386a1` 已重绑 `static.txt`/`shallow.txt` 到 `HEAD: 6cd48c8`（make lint 0/vet 0/build 0；depth-1 lint-new 0/EXIT 0）并修正 `evidence.md:32` 标题；`31386a1`/`282c2ed` 无 Go delta。**B3 关闭**：2026-12-01 人类书面豁免 M2–M7 `rows.Err`/`Close` 错误分支不做故障注入负例（范围/owner/expiry/替代证据/受影响不变量齐全）；M1 outbox claim 由 `TestClaimLeasesRowsAndSkipsLeased`/`TestClaimBatchLeasesBeyondWorstCaseBatch` 并发/租约测试覆盖。**B4 关闭**：`4e29bfd` 恢复 M7 两条读路径 + `releasePendingForAfterSaleTx` tx 写路径 Close 错误返回（named return + defer），`rows.Err` 在写前 return，调用方检查错误并 rollback/不 commit，未发现 partial commit；M6 `enabledCarrierCodes` 返回 nil、M2–M5 后置条件写全、删除“唯一行为差异”。`release_status: NOT RELEASE`
- 内容: 清 static 债（base 210→HEAD 0）；`.golangci.yml` caps 0；baseline/counts 0；M1–M8 模型/人类豁免；M7 Close 语义恢复
- 验证: 审查者 `6cd48c8` 独立复跑 lint caps0 **0**、`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；depth-1 克隆（base 缺失）`make lint-new` **0/EXIT 0**；`go test -p 1`：order **334.611s ok**，aftersales 仅 `TestAC12RefundCappedByCapturedRemaining` FAIL，inventory 8.393s/payment 12.895s/catalog 0.372s/identity 0.080s/fulfillment 7.685s/pricing 0.166s 全 ok；base `ae5e330` + caps 0 **210（181/20/9）**；base 单跑 AC12 FAIL；Redis `NOAUTH`；作者 serial `4e29bfd`（order 211.388s；aftersales 仅 AC12；其余 PASS）与本复跑集合一致；static/shallow 已重绑 `6cd48c8`
- 阻断项: 0；非缺陷 0
- 已知限制（owner/expiry）: 人类豁免 M2–M7 错误分支故障注入（lead/2026-12-31）；Redis 依赖测试未跑、真实 CI/`-race` 未跑（lead/2026-12-15）；M7 双错误 precedence 为说明（N10）
- 待办: 人类合入/Release（PASS 不是 Release）；N8“152 首批剩余”无日志/ref，仅说明不作证据；N9 人类接受独立复跑替代绑定已记录
- AC 位移: 无（无 Spec/AC）
- 风险层/模型/轮次: R3; 模型: M1–M8 + 人类豁免; 轮次: **R3 2/2（最终 PASS）**; 升级: R2→R3（已接受）; 未决: 0（未覆盖 Redis/CI/-race 已列，非 blocker）

### 2026-12-01 审查: LINT-DEBT-01 - R3 2/2（FAIL 1 residual B2；B3/B4 关闭）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-lint-debt-01`（独立；未参与写作；见 `docs/implementation/LINT-DEBT-01/evidence/review.md` 的 R3 第 2 轮节）
- 级别: 实现变更; 阶段: 代码; base..head: `ae5e330..6cd48c8`（代码/模型 `4e29bfd`；`6cd48c8` 为人类豁免/证据 docs）
- Spec 和 ADR: 无（静态检查；R3 由审查者从 R2 升级，作者接受；依据 `C5-LINT-PLAN`）
- 结论: **FAIL（R3 2/2，1 residual B2）**——**B3 关闭**：2026-12-01 人类书面豁免 M2–M7 `rows.Err`/`Close` 错误分支不做故障注入负例（范围/owner/expiry/替代证据/受影响不变量齐全），M1 outbox claim 由 `TestClaimLeasesRowsAndSkipsLeased`/`TestClaimBatchLeasesBeyondWorstCaseBatch` 并发/租约测试覆盖。**B4 关闭**：`4e29bfd` 恢复 M7 两条读路径 + `releasePendingForAfterSaleTx` tx 写路径的 Close 错误返回（named return + defer），`rows.Err` 在写前 return，调用方检查错误并 rollback/不 commit，未发现 partial commit；M6 `enabledCarrierCodes` 返回 nil、M2–M5 后置条件已写全、删除“唯一行为差异”。**B2 部分关闭**：`serial.txt:1` 已绑 `4e29bfd`（order 211.388s；aftersales 仅 AC12；其余 PASS），`base-210.txt` 已补 `# base/# worktree/# command/# result`（210，181/20/9）；但 `static.txt:1`/`shallow.txt:1` 仍为 `HEAD: d6b9264`，`evidence.md:32` 节标题仍写“绑定 d6b9264”，round-2 code `4e29bfd` 的作者 static/shallow 证据未重绑；本审查者 `6cd48c8` 独立复跑 static 全 0、depth-1 gate 0，事实成立但作者证据未绑 HEAD。`release_status: NOT RELEASE`
- 内容: 清 static 债（base 210→HEAD 0）；`.golangci.yml` caps 0；baseline/counts 0；M1–M8 模型/豁免；M7 Close 语义恢复
- 验证: 审查者 `6cd48c8` 独立复跑 lint caps0 **0**、`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；depth-1 克隆（base 缺失）`make lint-new` **0/EXIT 0**；`go test -p 1`：order **334.611s ok**，aftersales 仅 `TestAC12RefundCappedByCapturedRemaining` FAIL，inventory 8.393s/payment 12.895s/catalog 0.372s/identity 0.080s/fulfillment 7.685s/pricing 0.166s 全 ok；base `ae5e330` + caps 0 **210（181/20/9）**；base 单跑 AC12 FAIL；Redis `NOAUTH`；作者 serial 4e29bfd 与本复跑 PASS/FAIL 集合一致
- 阻断项: 总 1（B2 residual: static/shallow 未随 `4e29bfd` 重绑；serial/base 已修）；非缺陷 0
- 已知限制（owner/expiry）: 人类豁免 M2–M7 错误分支故障注入（lead/2026-12-31）；Redis 依赖测试未跑、真实 CI/`-race` 未跑（lead/2026-12-15）；M7 双错误 precedence 为说明（N10）
- 待办: 在 code HEAD `4e29bfd`/`6cd48c8` 重跑并重绑 `static.txt`/`shallow.txt`，修正 `evidence.md:32` 的“绑定 d6b9264”；若人类接受审查者 `6cd48c8` 独立复跑替代作者 static 绑定，则 B2 降为 N9 并转 PASS/SCOPED-PASS；否则由人类按 §2.4/§6 处理（同一 HEAD-binding 根因第 2 次未关闭，不第三轮局部补丁）；N8“152 首批剩余”仍无日志/ref，不作证据
- AC 位移: 无（无 Spec/AC）
- 风险层/模型/轮次: R3; 模型: M1–M8 + 人类豁免; 轮次: **R3 2/2**; 升级: R2→R3（已接受）; 未决: B2 residual（static/shallow 重绑或人类接受独立复跑）

### 2026-11-30 审查: LINT-DEBT-01 - R3 重审（FAIL 3 blockers；B1 关闭）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-lint-debt-01`（独立；未参与写作；见 `docs/implementation/LINT-DEBT-01/evidence/review.md` 的 R3 节）
- 级别: 实现变更; 阶段: 代码; base..head: `ae5e330..4f5c6ac`（代码 `d6b9264`；`4f5c6ac` 为 R2 记录/证据文件）
- Spec 和 ADR: 无（静态检查；R3 由审查者从 R2 升级，作者接受；依据 `C5-LINT-PLAN`）
- 结论: **FAIL（R3 1/2，3 blockers）**——B2 `serial.txt:1` HEAD 为 `450b99b`（`d6b9264` 的父提交），`evidence.md:8,32` 却称绑定 `d6b9264`；B3 缺改动错误分支（worker `rows.Err`、M7 Close 错误读/写、pricing `rows.Err`、outbox claim）的并发/故障注入或等价负例，且无人类书面豁免；B4 `plan.md:32`“唯一行为差异”不实、`plan.md:29,58` 把 `shortage_consumer.go:277-303` 的 tx 写路径称为“读路径”、`plan.md:28` M6 实际 `return nil` 而非“rows.Err 返回”，M2–M5 错误路径后置条件未写全。**B1 关闭**：base 210（181/20/9）已由 `base-210.txt` + 审查者复跑确认，HEAD 0；`release_status: NOT RELEASE`
- 内容: 清 static 债（base 210→HEAD 0）；`.golangci.yml` caps 0；baseline/counts 0；不改 checkout 深度；R3 模型 M1–M8
- 验证: 审查者 `4f5c6ac` 独立复跑 `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0` **0**、`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；depth-1 克隆 `4f5c6ac`（base 缺失）`make lint-new` **0/EXIT 0**；base `ae5e330` + caps 0 **210（181/20/9）**；`go test -p 1`：order **213.240s ok**，aftersales 仅 `TestAC12RefundCappedByCapturedRemaining` FAIL，inventory/payment/catalog/identity/fulfillment/pricing 全 ok；base 单跑 AC12 FAIL；Redis `NOAUTH`
- 阻断项: 总 3（B2 证据绑定/事实不符；B3 宪法 12 负例/豁免；B4 R3 模型矛盾）；非缺陷 0
- 已知限制（owner/expiry）: M7 两条读路径忽略 Close 错误技术可接受；`shortage_consumer.go:277-303` tx 写路径需证明/负例 + 人类接受（owner lead/expiry 2026-12-31）；Redis 依赖测试未跑、真实 CI/`-race` 未跑（lead/2026-12-15）
- 待办: B2 在 code HEAD 重跑 serial 并绑 HEAD（或给出 450b99b 工作树 = d6b9264 的 diff/hash），补 `base-210.txt` 头；B3 补/映射错误分支负例或人类书面豁免；B4 修正 M1–M8（M6 返回 nil、M7 读/写分类、M2–M5 错误路径后置条件、删除“唯一行为差异”），M7 写路径证明/负例 + 人类接受；N8“152 首批剩余”无日志/ref，不得作为证据
- AC 位移: 无（无 Spec/AC）
- 风险层/模型/轮次: R3; 模型: M1–M8（outbox/inventory/order/pricing/seckill/fulfillment/aftersales/tests）; 轮次: **R3 1/2**（从 0 起算；R2 不计）; 升级: R2→R3（已接受）; 未决: B2/B3/B4、M7 人类接受

### 2026-11-30 审查: LINT-DEBT-01 - 清 lint/vet 静态债（R2 FAIL 1 blocker + 风险层升级 R3 停审）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-lint-debt-01`（独立；未参与写作；见 `docs/implementation/LINT-DEBT-01/evidence/review.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `ae5e330..dc45a29`（代码 `d6b9264`；`dc45a29` 为 baseline/evidence/docs）
- Spec 和 ADR: 无（人类 2026-11-30“都修复掉而非浅 clone”；依据 `LINT-BASELINE-01`/`C5-LINT-PLAN`）
- 结论: **FAIL（R2，1 blocker B1：证据基数 152 不可复现，实测 210 = errcheck 181 / rowserrcheck 20 / sqlclosecheck 9）；并判 R2 低于高危域下限（order/inventory/payment/pricing/fulfillment/seckill/outbox 代码路径被改），升级 R3，R2 停审/轮次不计，按 R3 重审**；HEAD 的 `make lint`/`go vet`/`go build`/depth-1 `make lint-new` 均 0（`release_status: NOT RELEASE`）
- 内容: 清 static 债（审查者实测基线 **210** = 181/20/9，非作者声称 152）；`.golangci.yml` 加 `max-issues-per-linter: 0`/`max-same-issues: 0`；baseline/counts 归 0；不改 checkout 深度
- 验证: 审查者 `dc45a29` 独立复跑 `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0` **0**、`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**；depth-1 克隆 `dc45a29`（base 缺失）`make lint-new BASE_SHA=ae5e330` **0/EXIT 0**；depth-1 克隆 `ae5e330`（base 缺失）复现 CI 根因 **56（50/3/3）/EXIT 2**（同克隆 `--unshallow` 后 **0/EXIT 0**）；base `ae5e330` + caps 0 实测 **210（181/20/9）**；`go test -p 1`：platform/order(274.659s)/inventory/payment/catalog/identity/fulfillment/pricing 全 PASS，aftersales 仅 `TestAC12RefundCappedByCapturedRemaining` FAIL；`go test ./cmd/...` PASS；base `ae5e330` 单跑 AC12 FAIL（base 既有失败成立）；`golangci-lint config verify` exit 0；Redis `NOAUTH`（Redis 依赖测试未跑，作者披露成立）
- 阻断项: 总 1（B1 证据事实不符）；非缺陷 0；升级原因 U1: 高危域代码路径被改（§3 下限），R2 不能裁决
- 已知限制（owner/expiry）: 见 `review.md` §4/§5；R2 证据缺 R3 模型/矛盾/可达性/故障注入（owner lead/expiry 2026-12-15）；Redis 依赖测试未跑（lead/2026-12-15）；真实 CI 未实跑（lead/2026-12-15）
- 待办: 修正 B1（evidence/plan/tasks 的 152→210，或给出 152 的精确 ref/命令）；按 R3 补变更+相邻模型表/矛盾清单/可达性/HEAD 证据与独立 oracle（高危错误路径需故障注入/负例）；校对 N1（plan:47 vs plan:23）与 N2（Close 错误不再返回，`plan:51`“与修复前一致”不实）；R3 证据提交原始日志、绑定 code head；人类决定是否接受升级
- AC 位移: 无（无 Spec/AC）
- 风险层/模型/轮次: R2→**R3**; 模型: 静态检查/资源关闭/错误路径（worker 跳过、读路径 fail-closed、Close 错误忽略）; 轮次: R2 0/2（升级按 §3 重置；按 R3 重计）; 升级: **R2→R3**; 未决: R3 模型/证据、B1

### 2026-11-30 状态变化: GOV-AB-BALANCE-01 - 观察 baseline 台账（v5.0.0 已合入；首个 post-landing 审查前补齐）

- Actor / Reviewed-by: `lead`（记录）/ `human`（2026-12-01 接受 P0-2 baseline 台账与偏差补救；不构成 Release/AC 位移）
- 级别: 治理变更; 阶段: Spec; base..head: `01b2db1..ae5e330`（v5 live `01b2db1`；`ae5e330` 于 2026-11-30 22:42:37 合入 `origin/main`）
- Spec 和 ADR: 无（治理变更）；依据 `docs/lead/GOV-AB-BALANCE-01/proposal.md` §6、`BASELINE.md`、`HUMAN-DECISION.md` §6
- 结论: **baseline 登记完成（非 PASS/非 Release）**——v5.0.0 已合入 `origin/main`；本条目在首个 post-landing R2/R3 审查前补齐；**偏差记录**：落地时 baseline 台账尚未先写入（`HUMAN-DECISION.md` §6“未写不落地”），以本条目补救，不改 v5 规则；`release_status: NOT RELEASE`
- 人类确认: 2026-12-01 接受 P0-2 baseline 台账（含“落地时未先写入、首个 post-landing 审查前补齐”的偏差记录）；观察窗口按台账执行。
- 内容: 两阶段固定窗口——baseline = 落地后第 1–2 个 R2/R3 审查裁决，只记录、建立误报率/按 blocker 计轮次/退回数/注记去向数；Evaluation = 第 3–5 个裁决，与 baseline 比较，触发停止条件才停
- 目标: 观察 C1–C4/C7/C8 是否降低过松（缺陷被注记化、高危未覆盖、无去向注记）、不抬高过严（误报阻断率）、改善效率（按 blocker 计的 B 轮次/触顶重置）
- 指标/口径（作者记录、人类判定）: ①误报阻断率 = 人类判定非缺陷的阻断 / 总阻断；预落地无可用 baseline（`BASELINE.md` 的 34/28/5 仅方向性），首 2 个 change 首测，期望不上升；②按 blocker 计的 B 轮次、触顶重置数，期望下降；③诊断项：退回数、注记去向数、hardening backlog，只看是否无界增长，不作停止条件；台账固定写法 `阻断项: 总 n；非缺陷 k`，不新增字段
- 停止条件: **立即生效** #3 高危未覆盖且无人类书面豁免仍 PASS/SCOPED-PASS；#4 无去向注记或 blocker 转新 change_id 绕过；**baseline 后生效** #1 误报阻断率相对 baseline 上升；#2 按 blocker 计的 B 轮次连续 2 个 change 不降；任一触发停止本轮校准
- 回滚: 回滚到 v4.1.0 对应条款；按依赖图撤句，至少验证：只撤 C1 退回规则、只撤 C2 注记四去向、撤 C3 复审范围、撤 C7 组级冻结、C1+C3 同撤；作者起草、审查者确认、人类批准
- 阻断项: 总 0；非缺陷 0（记录型，无审查范围）; 待办: 首个 post-landing R2/R3 change 的选择与 baseline 记录（作者记录/人类判定）；`BASELINE.md` 缺口 #1–#4（误报率无非缺陷记录、blocker 数格式不统一、重置次数抽样、非审查条目剔除）；`LINT-BASELINE-01` 的 CI 实跑与既有 56 条清理（另 change）
- AC 位移: 无（治理变更）
- 风险层/模型/轮次: R0; 模型: 不适用; 轮次: 1/1; 升级: 无; 未决: baseline 首测

### 2026-11-30 人类批准: GOV-DEV-READ-01 - development.md 读取层级 PATCH（R0 PASS）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-gov-balance-01`（独立 R0；PASS 1/1，0 blocker；见 `docs/lead/GOV-DEV-READ-01/REVIEW.md`）
- 级别: 治理变更; 阶段: Spec; base..head: `b519ec3..48b33a8`
- Spec 和 ADR: 无（读取层级 PATCH）；AGENTS v4.4.1、review-task v1.6.1；宪法 v5.0.0 不变
- 结论: **PASS（R0 1/1；0 blocker）**——任何阶段运行命令/写证据前读 `docs/development.md` §1（Go 代理/cache/工具）；代码阶段另读全文；mode-prompts 公共前缀/版本引用同步；未改审查强度/轮次/角色/批准点/状态
- 内容: AGENTS §0、review-task §2、mode-prompts 公共前缀与版本、modes 版本；无代码/配置/AC 变更
- 验证: R0 审查者核对 diff 仅 4 文件 10/9 行；AGENTS 125、review-task 101、宪法 99 不变；`git diff --check` clean
- 阻断项: 0（非缺陷 0）
- 已知限制（owner/expiry）: 无；`mode-prompts:156` 已按注记收口为“代码阶段另读全文”
- 待办: 人类合入；无需 Release
- AC 位移: 无（治理变更）
- 风险层/模型/轮次: R0; 模型: 读取指针/版本引用; 轮次: 1/1; 升级: 无; 未决: 0

### 2026-11-30 状态变化: GOV-AB-SYNC-01 - guides/checklists 同步到 v5.0.0（R0 4/4 closed）

- Actor / Reviewed-by: `lead`（执行）/ `reviewer-gov-balance-01`（C6 4/4 closed，见 `docs/lead/GOV-AB-BALANCE-01/REVIEW-RESET.md`；不请求新 R0 轮次）
- 级别: 治理变更（非规范同步）; 阶段: 代码（文档同步；无代码 delta）; base..head: `01b2db1..e1ef577`
- Spec 和 ADR: 无（非规范同步）；依据 GOV-AB-BALANCE-01 v5.0.0/v4.4.0/v1.6.0
- 结论: **完成（C6 4/4 关闭；不请求新 R0）**——mode-prompts/modes 版本与复审判据、README 归档指针、metrics 退回/注记/两阶段 baseline、review-protocol 归档；未改 AGENTS §5/evidence 路径/ledger 枚举/字段；release_status: NOT RELEASE
- 阻断项: 0（C-B1…C-B4 已关闭；非缺陷 0）
- 已知限制（owner/expiry）: 归档目录已建；`只报题` 等关键词 live 无命中；owner `lead`/expiry 2026-12-15
- 待办: 人类合入；后续按需清理归档目录的历史引用
- AC 位移: 无（非规范同步）
- 风险层/模型/轮次: R0; 模型: guides/checklists 指针与版本; 轮次: 1/1（已用）；升级: 无; 未决: 0

### 2026-11-30 审查 SCOPED-PASS: LINT-BASELINE-01 - golangci-lint v2.15.0 新命中门禁（R2 2/2）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-gov-balance-01`（独立 R2；round 1 FAIL P2/P3/P1；round 2 SCOPED-PASS；见 `docs/implementation/LINT-BASELINE-01/evidence/review.md`、`review-round2.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `01b2db1..85a4e9e`（code head `221ec80`；evidence/docs head `85a4e9e`；review 提交 `1aedc7d`）
- Spec 和 ADR: 无（人类 2026-11-30 书面工具变更决定，`docs/lead/GOV-AB-BALANCE-01/HUMAN-DECISION.md §4`）
- 结论: **SCOPED-PASS（2/2；P2/P3 关闭；P1 code/evidence head 标签已修正）**——v2.15.0、v2 config + exclusions、`make lint` 全量基线、`make lint-new` 新命中 gate、CI 调 lint-new、`verify` 不含 lint；baseline 56（errcheck 50/rowserrcheck 3/sqlclosecheck 3），pre-C5 base 新命中 0；**未覆盖** CI 实跑、本 sandbox 独立 lint 复跑、既有 56 清理；release_status: NOT RELEASE
- 阻断项: 0（round 1 的 P2/P3/P1 已关闭；非缺陷 0）
- 已知限制（owner/expiry）: 既有 56 未修（lead/2026-12-31）；CI 未实跑（lead/2026-12-15）；本地 prebuilt go1.27.0 vs CI 1.27.1，linter 版本同 v2.15.0
- 待办: CI 复跑；既有 56 收敛 backlog；人类合入
- AC 位移: 无（无 Spec/AC）
- 风险层/模型/轮次: R2; 模型: lint 接入/基线/新命中/CI; 轮次: 2/2; 升级: 无; 未决: CI 实跑

### 2026-11-30 人类批准: GOV-AB-BALANCE-01 - 审查平衡校准 v5.0.0/v4.4.0/v1.6.0（R3 PASS，reset 1/2）

- Actor / Reviewed-by: `lead`（作者/记录人类决定）/ `reviewer-gov-balance-01`（独立 R3；round 1 FAIL 10；round 2 FAIL 1（A-B4 同一根因）；人类 2026-11-30 分类“记录同步/实现错误”并 reset；reset 审查 PASS，10/10 关闭）
- 级别: 治理变更; 阶段: Spec; base..head: `f91d666..01b2db1`（审查包 `docs/lead/GOV-AB-BALANCE-01/`；live 应用提交 `01b2db1`，合入/Release 待人类）
- Spec 和 ADR: 无（治理变更）；`.specify/memory/constitution.md` v5.0.0、`AGENTS.md` v4.4.0、`.specify/memory/review-task.md` v1.6.0
- 结论: **PASS（reset 1/2；A-B1…A-B10 关闭；A-B4 经人类分类后 reset 关闭）**——C1 准入/退回不计轮、C2 注记按类型唯一去向、C3 复审保留宪法 9 下限并加“失败项”、C4 高危定义与 C4 下限、C7 交付目标/根因（MAJOR）、C8 锚点；范围: C1–C4、C7、C8；未覆盖: 落地前 baseline 台账、C6 非规范同步执行、C5 实现/CI、Release；release_status: NOT RELEASE
- 内容: 宪法 v5.0.0（MAJOR：C7 重定义；C1–C4/C8 规则）、AGENTS v4.4.0、review-task v1.6.0；不改业务 AC/代码
- 验证: 审查者独立核对 `MANIFEST.sha256` 14/14；draft 行数 99/125/101（预算 100/125/105）；live 规范文件在审查期间未改；作者按人类“按顺序开始”指示应用 live 并提交 `01b2db1`，合入/Release 仍待人类
- 阻断项: 0（历史 A-B4 2-FAIL 已由人类 2026-11-30 分类 reset；非缺陷 0）
- 已知限制（owner/expiry）: 落地前 baseline 台账（owner lead/expiry 落地前）；C6 执行（owner lead/expiry A 批准后）；C5 实施（owner lead/expiry 2026-12-15）；C7 MAJOR 版本批准（人类/落地前）；owner `lead`/expiry 2026-12-15
- 待办: 落 live 提交（人类合入）；执行 `C6-SYNC.md`；启动 `LINT-BASELINE-01`（C5 已批准工具变更）；补落地前 baseline 台账
- AC 位移: 无（治理变更；未改任何 Spec AC/§15/§17）
- 风险层/模型/轮次: R3; 模型: 治理状态机（change/退回/注记/复审/关闭/hardening/高危豁免/组级冻结/锚点）; 轮次: **reset 1/2**（历史 round 1/2 FAIL、round 2/2 FAIL 1；人类 reset）; 升级: 无; 未决: 落地前 baseline/C6/C5

### 2026-11-30 审查/状态同步: PAY-AC58-STATUS-SYNC-01 - SPEC-0002 §15.1 AC-55/AC-58 状态同步（保持 有引用）

- Actor / Reviewed-by: `reviewer-ac55-ac58-status`（独立；doc-only 状态同步；未参与 LEDGER/CHAIN 写作）; 级别: 实现变更（doc-only 状态同步）; 阶段: 代码（验收状态表写入；无代码 delta）; base..head: `f789174`（写入前 HEAD；行为代码 `b412b8b`；`f789174` 仅注释/台账）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` §15.1；ADR-0007 §5.1/§5.2；ADR-0014（Accepted）
- 结论: **状态同步完成（0 blocker；AC-55 `有引用 → 有引用`；AC-58 `有引用 → 有引用`；0 升级）**——证据补充 LEDGER-02 严格等额/空 source 兼容与 chain3 的 `refund_applications=DONE`（LEDGER-01 写入 application 行）与订单投影（CHAIN-04 接入）；未升级因关键分支未覆盖（AC-55：运费 hold 低额正例/超时未知/payment-level/补退新 `refund_id`/展示语义；AC-58：adapter stub/Payment 金额状态/NATS-DTM/多组并发跨实例）；release_status: NOT RELEASE
- 内容: 只改 §15.1 AC-55/AC-58 两行证据/审查者；修正 CHAIN-04 时点“POST 无 `refund_applications` 行”的过时描述；不改 AC/INV/§15.2/§15.3/其他 AC
- 验证: 本审查者 HEAD `f789174` 独立复跑（包间串行）：order 聚焦 5/5 PASS（6.075s，含金额三分支）；`./internal/integration -run TestAC58` 2/2 PASS（10.327s）；aftersales `TestAC58` 6/6 PASS（2.829s）；MySQL/NATS/Redis 127.0.0.1
- 阻断项: 0（非缺陷 0）
- 已知限制（owner/expiry）: AC-55 运费 hold/封顶首笔低额仍 fail-closed（既有缺口；owner `lead`/expiry 2026-12-31）；Payment 金额/状态、adapter 真实接线、NATS/DTM、多组/并发待后续
- 待办: 人类接受 AC-55 既有 low-gap known limitation；硬化 backlog：金额不一致 metric/告警、Payment 退款金额/状态断言、adapter 真实接线、NATS/DTM、多组/并发；AC-55/58 仍 `有引用`，不声称 AC-VERIFIED
- AC 位移: SPEC-0002 **AC-55 有引用 -> 有引用**（证据补充）；**AC-58 有引用 -> 有引用**（证据补充/过时描述修正）；无 AC 升 已验证；其他 AC/§15.2/§15.3 无位移
- 风险层/模型/轮次: R2; 模型: AC-55/58 验收状态（证据→状态映射）; 轮次: 1/1（审查者一次写入）；升级: 无; 未决: 0

### 2026-11-30 审查 SCOPED-PASS: PAY-AC58-LEDGER-02 - Round 2 严格等额与空 source 兼容（R3 2/2）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ledger-02`（独立；R3 round 2 **SCOPED-PASS**；0 blocker；B1/B2 均关闭；见 `docs/implementation/PAY-AC58-LEDGER-02/evidence/review.md` §9）
- 级别: 实现变更; 阶段: 代码; base..head: `faf827b..699eb11`（round 2 代码 `b412b8b`；`b412b8b..699eb11` evidence）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-50/55/58；`docs/adr/0007-payment-settlement-admission.md` §5.1/§5.2；`docs/lead/PAY-SETTLE-01/t1.4b2-design.md` Rev 1.3 §4.1（accepted）
- 结论: **SCOPED-PASS（2/2；0 blocker）**——B1 关闭：删除“低额→DONE+log”，`markRefundApplicationDoneTx` 改为 `event.AmountCent != application.amount_cent` 即 `Failed` 回滚；新测试 `TestPaymentRefundedAmountMismatchFailsClosed` 使用合法 `RESERVED/10000 + application PENDING/10000` 前态（无手工 SETTLED），低/高/账本分歧三子例均 fail-closed；独立探针低额事件 9000 返回 commitment 等额错误、application PENDING、commitment RESERVED/10000、order 0。运费 hold/封顶低额仍为既有缺口（base 已有同一 commitment 等额校验，非本 change 回归），plan/evidence 已披露。B2 关闭：入口空 source 显式归一 `aftersale` + `log.Warn`，helper/release 拒绝空值；空 source PRE 成功、application/release source=`aftersale`，独立探针核实；plan/evidence 已改为引用 accepted design §4.1。release_status: NOT RELEASE
- 内容: `AdmitRefund` 空 source 入口归一；`markRefundApplicationDoneTx` 严格等额；测试改为合法 RESERVED 金额不一致三子例 + 空 source 兼容回归
- 验证: 审查者独立复跑 `go test -race -p 1 ./internal/services/order` **PASS 241.560s**；`go test -p 1 ./internal/integration ./internal/services/aftersales -run 'TestAC58|TestZero'` **PASS**（integration 2/2 8.369s；aftersales AC58 6/6 + zero 9/9 7.421s）；聚焦 5/5 PASS（4.323s，含 3 子例）；`go build ./...`/`go vet`/`gofmt`/`git diff --check` PASS；作者 evidence 日志绑定 `b412b8b`
- 阻断项: 0（round 1 B1/B2 均关闭）；非缺陷 0（另有非阻断文档注记：tasks.md 旧描述、helper/release 注释旧措辞、composition 仍有 source 兜底）
- 已知限制（owner/expiry）: 运费 hold/封顶首笔低额不 DONE/不投影（既有缺口）；金额不一致仅错误回滚/日志无 metric；payment-level application 不 DONE；DONE 重放不同金额未校验；显式 payment/legacy POST 入口封闭不完整；owner `lead`/expiry 2026-12-31
- 待办: 更新 `tasks.md` T1/T2/T3 与 helper/release 注释；AC-55/58 单独状态同步（保持 `有引用`）；hardening：金额不一致 metric/告警；人类接受既有 low-gap known limitation
- AC 位移: 无（AC-55/58 仍 **有引用**；本轮不升级）
- 风险层/模型/轮次: R3; 模型: 变更+相邻（R1–R4 + A1–A5）; 轮次: 2/2; 升级: 无; 未决: 0

### 2026-11-30 审查 FAIL: PAY-AC58-LEDGER-02 - 空 source 拒绝与退款金额判定（R3）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ledger-02`（独立；R3 **FAIL**；2 blocker；见 `docs/implementation/PAY-AC58-LEDGER-02/evidence/review.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `faf827b..07b3725`（代码 `c819573`；`c819573..07b3725` docs）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` AC-50/55/58；`docs/adr/0007-payment-settlement-admission.md` §5.1/§5.2；被变更设计文本：`docs/lead/PAY-SETTLE-01/t1.4b2-design.md` Rev 1.3 §4.1
- 结论: **FAIL（2 blocker；6 非阻断注记）**——B1 低准入额路径不可达：`refund_consumer.go:180-187` 的 commitment 等额校验先于 `markRefundApplicationDoneTx`，真实首笔低额 Payment 事实失败回滚，application 仍 PENDING、order `refunded_cent=0`；新增 under 测试以 `SETTLED + PENDING + refunded=0` 的不可达前态制造绿灯。B2 空 source 拒绝与已接受 design §4.1“空串兼容”冲突，plan/evidence 称兼容“仅存在于 withdrawn addendum”与事实不符。release_status: NOT RELEASE
- 内容: `AdmitRefund` 入口拒绝空 source；helper/release 去默认；`markRefundApplicationDoneTx` 比对 application amount（超→Failed、低→DONE+log、等→DONE）；order 准入/消费者测试
- 验证: 审查者独立复跑 `go test -race -p 1 ./internal/services/order` **PASS 214.563s**；`go test -p 1 ./internal/integration ./internal/services/aftersales -run 'TestAC58|TestZero'` **PASS**（integration 2/2 7.878s；aftersales AC58 6/6 + zero 9/9 6.449s）；聚焦 6/6 PASS；`go build ./...`/`go vet`/`gofmt`/`git diff --check` PASS；独立低额首笔探针（RESERVED 10000/事件 9000）返回 `payment refunded amount does not match the reserved commitment`，application PENDING/commitment RESERVED/order 0；日志绑定 `c819573`
- 阻断项: 2（B1 低额不可达/假绿；B2 空 source 与已接受 design 冲突/证据事实错误）；非缺陷 0（另有 6 非阻断注记）
- 已知限制（owner/expiry）: 历史空 source PENDING 不可 resume（UAT 无行，未迁移）；低额仅 log 无 metric；payment-level application 不 DONE；POST 无 commitment 的 ADR 偏差为既有；owner `lead`/expiry 2026-12-31
- 待办: 作者修 B1（reachable 低额前态 + commitment/application 金额对齐 + 真实负例/正例）；处理 B2（引用人类决定并更新 design/plan 引用，或按契约变更）；后重跑 order 全包/integration/aftersales；AC-55/58 仍 `有引用`；§15.1 本轮未追加证据
- AC 位移: 无（AC-55/58 仍 **有引用**；本轮不升级）
- 风险层/模型/轮次: R3; 模型: 变更+相邻（R1–R4 + A1–A5）; 轮次: 1/2; 升级: 无; 未决: 2 blocker

### 2026-11-30 实现变更: PAY-AC58-LEDGER-01 - A1 统一退款执行账本（R3）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；R3 **SCOPED-PASS**；0 blocker；3 非阻断注记；见 `docs/implementation/PAY-AC58-LEDGER-01/evidence/review.md`）
- 级别: 实现变更（Order 准入写 `refund_applications`）; 阶段: 代码; base..head: `c0f6449..3fc2aa7`（LEDGER 实现 `98dc630`；`3fc2aa7` docs；range 还含已审 CLEANUP `6b63975/6c9cf1b`）
- Spec 和 ADR: ADR-0007 §5.1；AC-50/55/58；人类 2026-11-30 选 A1（applications 为唯一执行账本；REVIEW 例外 O19）
- 结论: **SCOPED-PASS（0 blocker；3 非阻断注记）**——A1 PRE/POST upsert `state=PENDING`/`admission_result`/`amount=准入额`/`goods=amount`/`freight=0` 满足 `chk_refund_app_amount`；REVIEW 不写（O19 测试 0 行）；TCC/零元各自 writer，`ON DUPLICATE` 由 `refund_id` 主键兜住且只改 `admission_result/version`；两阶段 `needsProbe` Tx1 不写/Tx2 写；`payment.refunded` 置 DONE（integration 恢复断言）；**注记**：空 source 默认 `aftersale`（绕过来源守卫）、`payment.refunded` 未比对 application amount、range 含 CLEANUP 提交、order 全包 356s 未独立复跑；AC-55/58 仍 `有引用`；release_status: NOT RELEASE
- 内容: `AdmitRefund` 对 aftersale/system_shortage 的 PRE/POST upsert application；REVIEW 不写；TCC/零元各自 writer；两阶段仅 Tx2 写；`payment.refunded` 置 DONE
- 验证: 审查者独立复跑 `internal/integration` **2/2 PASS（14.414s，含 application DONE 断言）**；作者 order 全包 `-race` PASS（356.134s）采纳；AC-50 REVIEW 无行/unsupported source PASS；`refund_applications` PK `refund_id`/`chk_refund_app_amount`/`ON DUPLICATE` 语义核对通过
- 阻断项: 0（3 非阻断注记见结论）
- 已知限制（owner/expiry）: 空 source 守卫、payment.refunded amount 比对、system_shortage 端到端、order 全包未独立复跑；application.amount=准入 goods 上限（运费另计）；历史无 application 存量不迁移；owner `lead`/expiry 2026-12-31
- 待办: 人类合入/Release；硬化：空 source 拒绝/显式化、markDONE 比对 application amount、补 system_shortage 与金额冲突测试；AC-55/58 保持 `有引用`
- AC 位移: 无（AC-55/58 仍 **有引用**；证据补充不升级）

### 2026-11-30 实现变更: PAY-AC58-CLEANUP-01 - 消费者 seam 复用 + N+1（R2）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；R2 **SCOPED-PASS**；0 blocker；1 非阻断正确性注记；见 `docs/implementation/PAY-AC58-CLEANUP-01/evidence/review.md`）
- 级别: 实现变更（重构）; 阶段: 代码; base..head: `c0f6449..6c9cf1b`（代码 `6b63975`；`6b63975..6c9cf1b` docs）
- Spec 和 ADR: 无（纯重构）
- 结论: **SCOPED-PASS（0 blocker；1 非阻断注记）**——seam 复用等价（JSON/空 order/负值/Permanent 分类与 `RunDisputeConsumer` 的 `apperr.IsCode` 分类保留；`RunRefundConsumer` 同构）；`disputeItems` 单次 `GROUP BY line_no` 与逐行 SUM 在空/重复/`status <> 'REJECTED'` 路径等价；`rows.Close`/`Scan` 错误处理保留；**注记**：缺少 `rows.Err()`（`rows.Next` 中途错误可能静默）、`Scan/Close` raw error 未包 `apperr.Internal`（重试分类不变，错误码语义变化）；AC-58 状态不变；release_status: NOT RELEASE
- 内容: `RunDisputeConsumer`/`RunRefundConsumer` 复用 `Handle*JSON`；`disputeItems` 单次 GROUP BY 查询
- 验证: 审查者独立复跑 aftersales `TestAC58` **6/6 PASS（4.385s）**、`internal/integration` **2/2 PASS（15.128s）**；作者 order 全包 `-race` **PASS（415.701s）**；seam 的 JSON/空 order/负值/Permanent 与 GROUP BY 的 happy path 等价；错误路径（`rows.Err`）未覆盖
- 阻断项: 0（`rows.Err`/raw error 为非阻断正确性注记）
- 已知限制（owner/expiry）: `disputeItems` 的 `rows.Next` 迭代错误路径未覆盖；`Scan/Close` 错误码语义变化；order 全包 415s 未独立复跑（采纳作者证据）；owner `lead`/expiry 2026-12-31
- 待办: 人类合入；硬化：补 `rows.Err()` 检查、`Scan/Close` 包 `apperr.Internal`、增加空/重复/错误路径单测
- AC 位移: 无（AC-58 状态不变）

### 2026-11-30 实现变更: PAY-AC58-CHAIN-04 - Order 投影接缝 + 断言加强（R3）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；R3 **SCOPED-PASS**；0 blocker；见 `docs/implementation/PAY-AC58-CHAIN-04/evidence/review.md`）
- 级别: 实现变更（test-only + 导出 JSON seam）; 阶段: 代码; base..head: `1bc69ce..e282673`（代码 `6401056`；`6401056..e282673` docs）
- Spec 和 ADR: SPEC-0002 AC-58；无契约变更
- 结论: **SCOPED-PASS（0 blocker）**——`order.HandlePaymentRefundedJSON` 与 `RunRefundConsumer` 同构（decode → 空/负值 nil → `applyPaymentRefunded`；非 JSON Permanent），无新逻辑；harness 读 Payment outbox `payment.refunded` → seam → 订单投影 `1000/REFUNDED/FULL`（订单初始 `0/''/NONE`，非测试直接改）；after-sale `REFUND_ONLY/1000/DISPUTE:*/G1 item`；**POST 正数路径不建 `refund_applications` 行**（INSERT 只在零元/legacy/TCC），`DONE` 不适用，evidence 已改为订单投影并 SCOPED；**未覆盖** Payment refund 金额/状态、dispute 终态、NATS/DTM、多组、并发、运营审批直调、seam 同构复制、aftersales 2 个 base 既有失败；AC-58 仍 `有引用`；release_status: NOT RELEASE
- 内容: seam + harness 投影/断言；`payment.refunded` outbox → Order 投影；after-sale type/amount/key/group
- 验证: 审查者独立复跑 `TestAC58FourServiceDisputeToRefund` **1/1 PASS（8.03s）**；作者 `./internal/integration` `-race` **2/2 PASS**（7.85s+4.60s，integration-race.txt）；seam 非 JSON/空 order/负值与消费者原行为一致；order projection 由真实 seam/DB 写入，after-sale 由 handler 创建；未发现假绿
- 阻断项: 0（SCOPED 边界见结论）
- 已知限制（owner/expiry）: POST 无 `refund_applications` 行（`DONE` 不适用）；Payment refund 金额/状态、dispute 终态未断言；NATS/DTM、多组、并发、运营审批直调未覆盖；seam 与消费者同构复制；aftersales 2 个 base 既有失败非本 change；owner `lead`/expiry 2026-12-31
- 待办: 人类合入/Release；硬化：seam 复用/公共函数、Payment 金额/状态与 dispute 终态断言、NATS/DTM、多组/并发；AC-58 保持 `有引用`
- AC 位移: 无（AC-58 仍 **有引用**；证据补充不升级）

### 2026-11-30 实现变更: PAY-AC58-CHAIN-03 - 四服务 AC-58 端到端 harness（R3）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；R3 **SCOPED-PASS**；0 blocker；见 `docs/implementation/PAY-AC58-CHAIN-03/evidence/review.md`）
- 级别: 实现变更（test-only + 导出 JSON handler）; 阶段: 代码; base..head: `0ca9f76..2865b7e`（代码 `4867b4b`；`4867b4b..2865b7e` docs）
- Spec 和 ADR: SPEC-0002 AC-58；ADR-0014（Accepted）；无契约变更
- 结论: **SCOPED-PASS（AC-58 主链路通过；0 blocker）**——4 disposable DB + 真实 migration + 真实服务：Fulfillment 争议 UPHELD → outbox → AfterSales 建单 → Approve → Refund 任务 → RunRefundWorker → Order AdmitRefund `POST_SHIP_ALLOWED` → Payment `refunds` → after-sale `REFUNDED/1000`、receipt 1/shipment `RECEIVED`；**未覆盖** Order `payment.refunded` 投影（`refund_applications=DONE`/订单 refunded）、Payment→Order 空 adapter、Order→Fulfillment `chainFulfillment{}` stub、after-sale `type/amount/items/key`/dispute 终态/Payment 退款金额/状态未断言、多组/并发、NATS/DTM、运营审批直调；AC-58 仍 `有引用`；release_status: NOT RELEASE
- 内容: 4 DB + in-process adapters；Fulfillment `ConfirmReceipt→OpenReceiptDispute→Resolve(UPHELD)`；outbox `shipment.dispute_resolved`；`HandleDisputeResolvedJSON`；`Approve/Refund`；`RunRefundWorker`；`AdmitRefund`/`RefundOrder`；receipt/shipment 不回滚
- 验证: 审查者独立复跑 `TestAC58FourServiceDisputeToRefund` **1/1 PASS（4.60s）**；作者 `./internal/integration` `-race` **2/2 PASS**（7.01s+4.08s，integration-race.txt）；4 个 DB 各跑真实 migrations；worker 用 `context.WithCancel` + 15s 超时 + 100ms 轮询，`-race` 通过；after-sale 由 handler 创建、非测试直接改；未发现假绿
- 阻断项: 0（SCOPED 边界见结论）
- 已知限制（owner/expiry）: Order 投影 `payment.refunded`/`refund_applications=DONE`/订单 refunded 未接；Payment→Order/Order→Fulfillment 为 stub；after-sale type/amount/items/key、dispute 终态、Payment 退款金额/状态未断言；多组/并发、NATS/DTM、运营审批直调；aftersales 2 个 base 既有失败非本 change；owner `lead`/expiry 2026-12-31
- 待办: 人类合入/Release；CHAIN-03 后续补 `payment.refunded` 投影/真实 Payment→Order、Order→Fulfillment 接线、after-sale type/amount/items/key 与 Payment 金额/状态断言、多组/并发；AC-58 保持 `有引用`
- AC 位移: 无（AC-58 仍 **有引用**；证据补充不升级）

### 2026-11-30 实现变更: PAY-AC58-CHAIN-02（ADR-0014 重置后） - 按组争议售后（R3）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-adr-0014`（契约 round 4 PASS；人类 2026-11-30 批准 Accepted）；实现审查 `reviewer-pay-ac41-01`（同域复用；R3 **SCOPED-PASS** reset 后 2/2；0 blocker；B1–B3 关闭；见 `docs/implementation/PAY-AC58-CHAIN-02/evidence/review.md`）
- 级别: 契约 + 实现变更; 阶段: 代码; base..head: `a2a77dd..ff3dca3`（实现 `06e027c`/`2a3ade0`；`2a3ade0..ff3dca3` docs）
- Spec 和 ADR: SPEC-0002 AC-58；`docs/adr/0014-dispute-resolved-group-scope.md` Accepted（修订 ADR-0005:1404）
- 结论: **SCOPED-PASS（reset 后 2/2；0 blocker；B1–B3 关闭）**——B1 registry required 恢复 `{shipment_no, order_no}`，`shipmentEvent` 补可选 `dispute_id/resolved_at_unix`、`inventoryEvent` 误加字段移除，与 ADR-0014 §7 一致；B2 producer 改 `JOIN shipments` 取真实组，空组 fail-closed，无静默 G1；B3 `disputeGroup` 校验组属于订单，否则 fail-closed（`TestAC58UnknownGroupFailsClosed`）；**未覆盖** 部分剩余/1 分余数/运费后置、并发投递、旧无组事件、`RunDisputeConsumer`/NATS JSON、CHAIN-03、B2 producer 空组/无 shipment 测试、无 groups + 非 G1 事件组边界；AC-58 仍 `有引用`；release_status: NOT RELEASE
- 内容: producer 带 `fulfillment_group_no`（+dispute_id/status/resolved_at_unix）；consumer 按组行 INV-47 剩余建 REFUND_ONLY/REQUESTED，`computeLineRefunds` 算 expected，剩余 0 跳过，缺组多组 fail-closed，key `DISPUTE:<dispute_id>`/`DISPUTE:S:<shipment>`
- 验证: 审查者复跑 aftersales `TestAC58` **6/6 PASS**（MultiGroup/MissingGroup/Reopen/Key/Zero/UnknownGroup，-race）、`fulfillment + platform/events` 全包 `-race` PASS（101 RUN，9.917s+1.112s）；剩余口径与 `validateAgainstOrder` 逐字同源；expected 与 final 对 post-receipt 同源；多组/缺组/剩余 0/key/未知组均通过；未发现新回归；aftersales 2 个 base 既有失败非本 change
- 阻断项: 0（B1/B2/B3 关闭；剩余为未覆盖/证据项）
- 已知限制（owner/expiry）: 部分剩余/1 分余数/运费后置、并发投递、旧无组事件、`RunDisputeConsumer`/NATS JSON、CHAIN-03 未覆盖；B2 producer 空组/`JOIN` 失败无独立测试；无 groups + 非 G1 事件组边界未测；aftersales 2 个 base 既有失败非本 change；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3
- 待办: 人类合入/Release；CHAIN-03 harness；硬化：补部分剩余/1 分/运费/并发/旧事件/JSON、producer 空组/无 shipment、无 groups 边界测试；AC-58 保持 `有引用`
- AC 位移: 无（AC-58 仍 **有引用**；证据补充不升级）
- 风险层/模型/轮次: R3; 模型: dispute event/组范围/行剩余/computeLineRefunds/after_sales key/registry/producer; 轮次: **reset 后 2/2**（ADR-0014 Accepted 后实现审查）; 升级: 无; 未决: 0

### 2026-11-30 人类决定: SPEC0002-AC-COVERAGE-RETIRE-01 - ac-coverage 引用退场（R2，冻结例外）

- Actor / Reviewed-by: `lead`（记录）/ `human`（2026-11-30 选择选项1并批准 v1.13.1）/ `rev-accov-retire-r2`（R2 PASS）
- 级别: 契约变更; 阶段: Spec; base..head: `809275a..ec0696c`（R2 PASS）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` v1.13.1 approved；无 ADR
- 决定: 选项1——`ac-coverage.tsv` 不再作 current authority；改为 `Spec §15` + 台账；仅引用退场，不改 AC/INV/addendum/行为；作为 v1.13 冻结基线的引用修正例外；R2 **PASS**（1/2，0 blocker）；人类 2026-11-30 批准 v1.13.1
- 阻断项: 无; 待办: 无（引用退场完成；AC 状态不变）
- AC 位移: 无（引用退场，不改状态）
- 风险层/模型/轮次: R2; 模型: 引用/状态映射; 轮次: 1/2（R2 PASS）; 升级: 无; 未决: 0

### 2026-11-29 契约变更: ADR-0014 - `shipment.dispute_resolved` 组范围（R3，Spec；round 4 PASS）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-adr-0014`（独立 R3 Spec 审查；round 1 **FAIL** 7；round 2 **FAIL** 4；round 3 **FAIL** 1；round 4 **PASS 0 blocker + 8 注记**；见 `docs/adr/0014-dispute-resolved-group-scope.review.md`）
- 级别: 契约变更; 阶段: **Spec**; base..head: `a2a77dd..d78d731`（ADR `3dd5386` + `d78d731`；CHAIN-02 重置 `9d9749f`）
- Spec 和 ADR: `docs/adr/0014-dispute-resolved-group-scope.md`（Proposed）；ADR-0005 §18.8；SPEC-0002 AC-58；声称受影响 AC: AC-58
- 结论: **PASS（round 4；0 blocker；8 注记）**——**B3R 关闭**：`ADR:31` 主键 `DISPUTE:<dispute_id>` + 旧事件无 id 回退 `DISPUTE:S:<shipment_no>`，`ADR:54` §5 旧事件行、`ADR:72` 兼容窗口、`ADR:112` owner/expiry；B1/B2/B4a/B4b/B5/B6/B7 无回归（`ADR:42` 金额改以既有 `computeLineRefunds` 为准；`ADR:63-67` 五窗口；CHAIN-02 plan/tasks/evidence 已重置，§8 有测试行）；注记：回退键与现 draft `dispute_consumer.go:109-118` 的 `DISPUTE:<order>:<shipment>` 不一致（draft NOT RELEASE，无生产行，新实现须统一/迁移）、§6 行 3 Order 快照 vs 账本剩余、行 4 CAS 措辞、行 1/2 标签、B5 §18.8 required 延后显式化、B7 旧 `evidence/review.md` 历史、ADR 头仍 round 3；AC-58 仍 `有引用`；release_status: NOT RELEASE
- 阻断项: 0（8 非阻断注记；详见 review.md）
- 未覆盖（SCOPED 边界）: Spec 阶段未跑测试/未改代码（宪法 11）；未审 ADR-0005 其余事件行；Payment 退款执行/CHAIN-03 不在本 ADR；AC-58 §15.1 证据行待代码阶段补“按组/剩余”分支
- 待办: 人类批准三点（ADR-0014 Proposed → Accepted；AC-58 维持 `有引用`；CHAIN-02 重置范围）；随后实现 producer/consumer + 测试 + CHAIN-03；实现时统一回退键/补 alias、§6 行 3/4 措辞、B5 延后声明、B7 历史标注、ADR 头 round 4
- AC 位移: 无（AC-58 仍 **有引用**；本 ADR 不升级 AC 状态）
- 风险层/模型/轮次: R3; 模型: 完整（事件/组/shipment/售后单/金额与行账本/运费 hold/registry/兼容回退）; 轮次: **4（人类授权重置后）**; 升级: 无; 未决: 0（§11/§7 owner/expiry）

### 2026-11-29 实现变更: PAY-AC58-CHAIN-02 - 争议成立进入售后（R3 code-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；round 1 **FAIL** 2 blocker；round 2 **FAIL** 1 新 blocker B3 + B2 残留；见 `docs/implementation/PAY-AC58-CHAIN-02/evidence/review.md`）
- 级别: 实现变更（AfterSales/Fulfillment/registry）; 阶段: 代码; base..head: `3a2f774..45f5176`（代码 `c658b33`；`c658b33..45f5176` 仅 evidence/台账）
- Spec 和 ADR: SPEC-0002 AC-58；`shipment.dispute_resolved` 事件（ADR-0005 §18.8/registry）；无 Spec/ADR 变更
- 决策: 人类 2026-11-29——UPHELD 建"仅退款、待审"售后单，不自动打款
- 结论: **FAIL（round 2/2；1 新 blocker B3 + B2 残留 + 证据缺口）**——B1 键截断碰撞已关闭（`disputeAfterSaleKey` 用 `DISPUTE:<dispute_id>`/shipment 回退/sha256 缩写，`TestAC58DisputeKeyIsBoundedAndUnique` PASS）；B2 主路径已对齐（producer 补 `dispute_id/status/resolved_at_unix`；registry 要求 `dispute_id/status`；consumer 以 `status` 为准），但 registry 仍未要求 `resolved_at_unix`、`shipmentEvent` 类型无 `dispute_id/resolved_at_unix`（B2 残留）；**B3**：单组订单两个不同 shipment 都按整单 `paid_cent=1000` 建售后单，第一张占满 captured，第二张 `after-sale amount 1000 exceeds remaining refundable amount 0`（InvalidArgument → `consumer.Permanent`/DLQ），第二笔争议无售后单；plan 的 known limitation 只写多组，未写同组多 shipment；AC-58 仍 `有引用`；release_status: NOT RELEASE
- 内容: 订阅 `shipment.dispute_resolved`；UPHELD → `REFUND_ONLY` 待审单（`client_request_id=DISPUTE:<dispute_id>`，无 id 时 shipment 回退/hash）；REJECTED 无操作；零元跳过；producer/registry 补 ADR 字段
- 验证: 审查者复跑 aftersales `TestAC58` 3/3 PASS、`platform/events` PASS、fulfillment 全包 `-race` PASS 10.387s（101 RUN）；B1 旧 overlay 不再碰撞但第二笔在金额处 FAIL（B3 复现）；B2 oracle 显示缺 `resolved_at_unix` 仍通过 registry；aftersales 2 个既有失败在 base `3a2f774` 同样失败，非本 change
- 阻断项: 1（B3 单组多 shipment 整单金额）；B2 残留（`resolved_at_unix`/`shipmentEvent` 类型）为非阻断合同强化项
- 已知限制（owner/expiry）: 多组/拆单（known）；同组多 shipment 金额（B3）；并发投递、`RunDisputeConsumer`/NATS JSON、`source` 旧 producer 回退、Payment 退款执行/CHAIN-03；`after_sales.source='USER'`、`order.paid_cent` vs captured、`GetOrder` 无 deadline；既有 2 个失败非本 change；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3
- 待办: **B3/B2 残留 2-FAIL 停止**；分类：实现遗漏（B3 同组多 shipment 无金额/拆单模型；B2 registry 类型/必填遗漏）；交人类决定：契约扩展 / SCOPED 收口 / 针对性重置
- AC 位移: 无（AC-58 仍 **有引用**；本 review 补充 AfterSales 一段证据，不升级已验证）
- 风险层/模型/轮次: R3; 模型: dispute event/after_sales/idempotency key/contract; 轮次: **2/2**; 升级: 无; 未决: 0（1 blocker B3 + B2 残留）

### 2026-11-29 实现变更: PAY-AC44-01 - 回调幂等证据 + AC-45 绑定（R2）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；R2 round 1 **SCOPED-PASS** 0 blocker；见 `docs/implementation/PAY-AC44-01/evidence/review.md`）
- 级别: 实现变更（test-only）; 阶段: 代码; base..head: `994e40a..47fc22a`（代码 `0a3d3d1`；`0a3d3d1..47fc22a` 仅 evidence/台账）
- Spec 和 ADR: SPEC-0002 AC-44/AC-45；无 Spec/ADR 变更（SPEC §15.1 验收表由审查者更新）
- 结论: **SCOPED-PASS（round 1/2；0 blocker）**——`TestAC44DuplicateCallbackSingleEffect` 真实可复跑（重复 `(channel,event_id)` + 同 `payment_no` 新 event → intent/task/`payment.succeeded` 各 1、refunds 0；审查者 oracle 另验 `payment_callbacks=2`、`MarkPaid` 3 次幂等重跑）；AC-45 由 serial TCC confirm 拒绝 + AC-41 ALLOCATED/并发落败重读/唯一胜者绑定；**未覆盖** 持久化失败不 ack、event dedup 路径未在测试内直接断言、AC-45 TCC CAS post-read/DTM 端到端、不得副作用的既有测试断言；AC-44/45 §15.1 `未验证` -> `有引用`（不声称已验证）；release_status: NOT RELEASE
- 内容: 新增 `TestAC44DuplicateCallbackSingleEffect`（重复 event/同 payment 新 event → 1 intent/task/outbox、0 退款）；AC-45 绑定既有 `TestAC45TccConfirmRejectsSecondPayment` + AC-41 测试
- 验证: 审查者复跑 `TestAC44` PASS、payment 全包 `-race` PASS 15.042s（作者 14.022s；81 RUN/0 FAIL）、order `TestAC45|TestAC41` 4/4 PASS；overlay `TestReviewAC44DedupPathAndCounts`（callbacks=2、counts 1/1/1/0、MarkPaid 3）PASS、`TestReviewAC45SecondPaymentNoSideEffects`（outbox/status log 不变）PASS；`gofmt`/`git diff --check`/范围检查通过
- 阻断项: 0
- 已知限制（owner/expiry）: 持久化失败不 ack（需故障注入）；event dedup 路径未在测试内直接断言（仅效果计数）；AC-45 TCC CAS 落败/post-read、TCC→DTM 端到端未覆盖；AC-45 "不得库存/优惠/发货副作用" 的既有测试未直接断言（审查者 overlay 通过）；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R2 → Plan → Implement；G2+G3
- 待办: 人类合入；硬化 backlog：AC-44 测试补 `payment_callbacks` 行数/MarkPaid 计数断言；AC-45 补 outbox/status log/库存调用前后计数（或显式绑定 `TestAC46...`）；TCC CAS/DTM 端到端与持久化故障注入为后续 known limitation
- AC 位移: SPEC-0002 **AC-44/AC-45 未验证 -> 有引用**（证据：`internal/services/payment/ac44_test.go:13`、`internal/services/order/duplicate_payment_integration_test.go:12`、`internal/services/order/ac41_duplicate_test.go:38,57`、`internal/services/order/t5_ac46_test.go`；审查者 `reviewer-pay-ac41-01`；未覆盖见 review.md）
- 风险层/模型/轮次: R2; 模型: callback/intent/task/outbox + AC-45 re-read/winner; 轮次: **1/2**; 升级: 无; 未决: 0

### 2026-11-29 实现变更: PAY-AC47-01 - 库存失败终止与 D-11 升级（R3 code-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（同域复用；round 1 **FAIL** 3 blocker；round 2 **FAIL** 2 blocker residual；人类按宪法 20 分类并授权**针对性重置**；reset round 3 **SCOPED-PASS** 0 blocker；见 `docs/implementation/PAY-AC47-01/evidence/review.md`）
- 级别: 实现变更（Order + Payment + platform/inventoryfail）; 阶段: 代码; base..head: `49c2e65..94311e2`（round 1 `98534fb`；round 2 `eb70148`；reset round 3 `94311e2`）；审查 HEAD `94311e2`（`94311e2..9287a7c` 仅 evidence/台账）
- Spec 和 ADR: SPEC-0002 AC-47/INV-34；ADR-0007 §2.3/§2.4/§3.2/D-11；不改 Spec/ADR
- 决策: 人类 2026-11-29——D-11 计时器归 Payment worker；错误按 gRPC 状态分类；B2/B3 2-FAIL 后授权针对性重置（共享 inventory marker + bounded GetOrder）
- 结论: **SCOPED-PASS（reset 后 1/2；0 blocker；B2/B3 关闭）**——B2 新增 `internal/platform/inventoryfail`（`Marker/Mark/Is`），Order 初始 Confirm 瞬态/readiness 瞬态/HELD 瞬态/abort 与 Payment `isInventoryFailure` 共用；B3 `handleSettlementFailure`/`markPaidDirect`/`markPaidTCC` 错误 `GetOrder` 与 `CancelOrder` 均 `context.WithTimeout(ctx, orderCallTimeout)`；AC-47 §15 仍 `未验证`；未覆盖 TCC 端到端/跨实例 worker/取消竞态/`AuthorizeShipment` 与 abort 失败 marker/DTM TCC 调用 deadline/message 判据；release_status: NOT RELEASE
- 内容: 明确库存失败 → 订单 `CANCELLED`(INVENTORY_NOT_READY) + message 码；技术失败重试；D-11 2h 后 CancelOrder + cancel 退款 + DONE + 告警日志
- 验证: 审查者复跑 payment AC-47 4/4 PASS、order AC-47 4/4 PASS、payment 全包 `-race` PASS 15.895s、order 全包 `-race` PASS 219.222s；overlay B2 初始 Confirm marker PASS、B2 marker→D-11 PASS、B3 post-cancel GetOrder deadline PASS（3.22s）；作者 `TestAC47D11GetOrderHasDeadline` 3.21s；`gofmt`/`git diff --check`/范围检查通过
- 阻断项: 0（reset round 3；历史 round 1/2 的 B1–B3 已关闭）
- 已知限制（owner/expiry）: D-11 默认 2h 可配；告警仅日志（AC-61）；BFF 文案未改；TCC 端到端/跨实例 worker/取消竞态未覆盖；`inventoryfail.Is` 仍 message 判据；`AuthorizeShipment`/`abortForInventory` CancelOrder 失败未标；`VerifyPayment`/`TccQueryMarkPaid` 非 worker 无 deadline；`markPaidTCC` 的 DTM `TCC` 调用仍用 worker `ctx`；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3
- 待办: 人类合入/Release；TCC 端到端/跨实例/取消竞态、`inventoryfail` 非 message 判据、`AuthorizeShipment`/abort 失败 marker、DTM `TCC` deadline 为 known limitation/后续硬化；补 TCC abort/TCC Try 技术失败/`INVENTORY_NOT_READY_WAIT` 边界测试
- AC 位移: 无（AC-47 仍 **未验证**）
- 风险层/模型/轮次: R3; 模型: inventory definite/transient/HELD confirm/order status/D-11 created_at/cancel refund/task/inventoryfail marker/bounded GetOrder; 轮次: **reset 后 1/2**（round 1/2 FAIL 已按人类宪法 20 授权针对性重置，不继承旧轮次）; 升级: 无; 未决: 0

### 2026-11-29 实现变更: PAY-AC41-01 - 重复支付信号与 dup 退款身份（R3 code-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac41-01`（独立 R3 code-only；round 1 **FAIL** 3 blocker；round 2 **SCOPED-PASS** 0 blocker + 1 residual N1；见 `docs/implementation/PAY-AC41-01/evidence/review.md`）
- 级别: 实现变更（Order + Payment）; 阶段: 代码; base..head: `760e3fc..22f49be`（round 1 `64cd040`；round 2 `22f49be`）；审查 HEAD `22f49be`（`22f49be..14c845e` 仅 evidence/台账）
- Spec 和 ADR: SPEC-0002 AC-41；ADR-0007 §2.3/§4.1/§5.1/§5.4；不改 Spec/ADR
- 结论: **SCOPED-PASS（round 2/2；0 blocker；1 residual N1）**——B1 空身份 `settlement != ""` 不再 dup 退款；B2 `settledByAnotherPayment` 覆盖 `ALLOCATED+` 且 Order 返回 `DUPLICATE_PAYMENT`；B3 CAS 落败重读比较 `settlement_payment_no`，非本笔返回冲突；独立 overlay 三个 blocker 复现全部转 PASS；全包 payment 76/76、order 340.953s PASS；**未覆盖** TCC 真实 DTM 端到端、跨实例 worker、`REFUNDED/FULL`/`REFUNDING` 的 Order 信号（Payment 仍退款，N1）、legacy 空身份 second capture 依赖 §4.4；AC-41 §15.1 仍 `未验证`；release_status: NOT RELEASE
- 内容: Order 第二支付冲突 message 携带 `DUPLICATE_PAYMENT`；Payment 在订单已由另一支付结清时以 `pay:<no>:dup` 全额退款、写非生效账本、任务 DONE
- 验证: 审查者复跑 payment AC-41 3/3 PASS、order AC-41 3/3 PASS（`-count=5` 稳定）、payment 全包 `-race` PASS（76 RUN/0 FAIL）、order 全包 `-race` PASS 340.953s、AC-39/AC-43/cancel/legacy 回归 PASS；round 1 三个 overlay 复现转 PASS，额外 settled 状态与 `REFUNDED/FULL` 退款 overlay PASS；`gofmt`/`git diff --check`/范围检查通过
- 阻断项: 0（round 2；round 1 为 3）；残余 N1 1（非资金信号，见 review.md）
- 已知限制（owner/expiry）: TCC 启用路径真实 DTM 端到端未覆盖、跨实例 worker 未覆盖、legacy 空身份 second capture 依赖 §4.4、`REFUNDED/FULL`/`REFUNDING` 的 Order 信号被 RefundState guard 前置（Payment 已退款）；旧 `pay:...:duplicate` key 无存量；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3
- 待办: 人类合入/Release；N1（`REFUNDED/FULL`/`REFUNDING` 的 `DUPLICATE_PAYMENT` 信号）可后续 change；证据修正：`evidence.md:37` 74/74→76/76、`order-ac41-race.txt` 补 round 2 两个新测试；TCC 端到端/跨实例/legacy §4.4 为 known limitation；硬化 backlog：`mapOrderError` 的 `AlreadyExists`/`DUPLICATE_PAYMENT` message 断言、`settledStatus` 与测试 fake 状态表一致性、账本更新错误处理
- AC 位移: 无（AC-41 仍 **未验证**）
- 风险层/模型/轮次: R3; 模型: settlement_payment_no/refund/ledger/task/legacy 空身份/ALLOCATED+/CAS 并发/RefundState guard; 轮次: **2/2**; 升级: 无; 未决: 0

### 2026-11-29 人类决定: PILOT-AB-MODE-01 - v4.2.0 试点判定生效

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 级别: 治理变更; 阶段: Spec; base..head: `不适用（观察判定，无代码/契约变更）`
- Spec 和 ADR: 无（治理变更）
- 结论: 人类判定 v4.2.0 模式/阶段出口已生效（输出/表现与之前不同）；**不新增 mode/gate log 或判定标准**；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: 保持 v4.2.0；不加 telemetry；后续按需评估
- AC 位移: 无（治理变更）
- 风险层/模型/轮次: 不适用（观察判定）; 升级: 无; 未决: 无

### 2026-11-29 实现变更: PAY-AC39-01 - 金额维度足额校验（R3 code-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac39-01`（独立 R3 code-only；round 1 **FAIL** 3 blocker；round 2 **FAIL** 1 blocker B4；人类按宪法 20 分类并授权**结构化重置（选项 C：单点聚合 helper）**；reset round 1 **SCOPED-PASS** 0 blocker；见 `docs/implementation/PAY-AC39-01/evidence/review.md` §Round 3）
- 级别: 实现变更（Order + Payment）; 阶段: 代码; base..head: `8a738aa..92f5a63`（reset 后 round 3；历史 round 1 `5b243a1`、round 2 `9da9e25`；审查 HEAD `92f5a63`，`2ef26ba` 仅 evidence/台账）
- Spec 和 ADR: SPEC-0002 AC-39；ADR-0007 §2.1–§2.4/§3.2/§5.4/§4.1；不改 Spec/ADR
- 结论: **SCOPED-PASS（reset 后 1/2；0 blocker）**——B4 由单点 `repo.orderRefundedCent`（`NOT EXISTS payment_duplicate_captures`）关闭，`Refund`/`RefundBatch` 共用、grep 只剩 helper 一处；`RefundBatch` 的 `NonEffectiveCapture:false` 语义正确（有效批量退款，order 级仅排除非生效 capture）；B1/B2/B3 未回退；未覆盖 TCC 端到端（`payment/tcc.go:42/:83`）、历史 `paid_cent < pay_cent`、`captured_cent=0` 遗留守卫、`CLOSED`/多渠道、`RefundOrder` 非生效、cancel 未入账本、仓外 `payment.succeeded`；release_status: NOT RELEASE
- 内容: Order `paidAmount` 严格等于 `pay_cent`；Payment 回调记录实际 captured；worker 判 `captured != pay_cent` → `pay:<no>:mismatch` 支付级退款 + 非生效记账 + 任务 DONE
- 验证: 审查者复跑 payment `-race` **73/73 PASS**、order AC-39 2/2 PASS（order 全包 round 2 已 PASS 230.062s，order 代码本轮未变）；B4 原 overlay 复跑转 **PASS**（`RefundBatch` 有效 200 + 非生效 800 → `order_refunded_cent=200`，事件 `non_effective_capture=NULL`/false）；作者测试 `RefundBatch 200→200`、`Refund 200→400`；`grep 'SUM(i.refunded_cent)'` 仅 helper 一处；N1 head/73/73/order-ac39/AC-39 未验证已修
- 已知限制（owner/expiry）: 回调 ack/异步退款；TCC 启用触发点未覆盖；旧少付数据无迁移；`captured_cent=0` 遗留守卫（N2）、`RefundOrder` 非生效路径（N3）、cancel 路径未入 `payment_duplicate_captures`（N4）为硬化 backlog；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3
- 待办: 人类合入/Release；TCC 端到端/历史少付/CLOSED/多渠道 known limitation（owner `lead`/expiry 2026-12-31）；硬化 backlog：`capturedAmount` 统一三处守卫、`RefundOrder` 排除非生效、cancel 路径入账本；`tasks.md` T5/T6 勾选收口（执行进度，不阻断）；人类保留本 reset 轮次记录
- AC 位移: 无（AC-39 仍 **未验证**；evidence 已改为“§15.1 未验证、本 change 不声称升级”，不再写“有引用”）
- 风险层/模型/轮次: R3; 模型: paid_cent/intent captured/refund/ledger/task/order-level aggregate helper/TCC confirm + 正常订单回归; 轮次: **reset 后 1/2**（历史 round 1/2 FAIL 已按人类宪法 20 授权结构化重置；不继承旧轮次）; 升级: 无; 未决: 0

### 2026-11-29 实现变更: PAY-AC43-01 - CANCELLED 捕获修正使用支付级退款身份（R3 code-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ac43-01`（独立 R3 code-only；round 1 **SCOPED-PASS**；0 blocker；见 `docs/implementation/PAY-AC43-01/evidence/review.md`）
- 级别: 实现变更（生产代码：payment）; 阶段: 代码; base..head: `a7d517a..62c96ff`（审查 HEAD `9d29315`；代码一致）
- Spec 和 ADR: ADR-0007 Amd1 §4.5/§4.8（已批准）；SPEC-0002 AC-43；不改 Spec/ADR
- 结论: **SCOPED-PASS（round 1/2；0 blocker）**——`tcc.go` 三处 CANCELLED/CLOSED 修正均用 `pay:<payment_no>:cancel` + `payment cancel` + `non_effective_capture=true`，与 ADR §4.5/§4.8 一致；duplicate 分支未被误用、consumer 路径零 diff、`handleSettlementFailure` 同 key 幂等不冲突、退款失败仍 fail-closed；**未覆盖**：默认 TCC 生产路径的 `tcc.go:42-44`/`:77-82` 两个触发点（新测试只走 TCC 关闭的 `markPaidDirect`）、`CLOSED` 变体、Order consumer 与结算 worker 跨生产者同 key 并发/崩溃重放、退款失败负例；release_status: NOT RELEASE
- 内容: `tcc.go` 3 处 CANCELLED/CLOSED 修正改为 `refundNonEffective(..., "cancel")`（`pay:<payment_no>:cancel`、`payment cancel`、`non_effective_capture=true`）；删除死函数 `refundUnpayable`
- 验证: payment 全包 `-race` **71/71 PASS**（作者 71 RUN；审查者以 `mall_payment_ac43_rev` 独立复跑 71 RUN/71 PASS/0 SKIP/exit 0）；新测试 `TestAC43CancelledOrderUsesPaymentLevelCancelIdentity` 断言 key/reason/flag/intent/task；审查者 DB 直读复核退款行/outbox/intent/task，Order 相邻 non-effective 投影 2/2 PASS；`gofmt`/`go vet` 干净
- 已知限制（owner/expiry）: AC-43 HELD/CONFIRMED+INV-44 仍缺；旧 key 无存量迁移（UAT 无；旧退款成功后 intent 已 `REFUNDED`，`runSettlementOnce` 的状态门不二次退款）；owner `lead`/expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3
- 待办: 人类合入；补默认 TCC 路径（`tcc.go:42-44`/`:77-82`）/`CLOSED`/跨生产者重放/退款失败负例覆盖或按宪法 12 取得人类书面豁免；更新 `t5_ac43_test.go:166-170` 过期 NOTE 与 AC-43 §15.1 证据列的“CANCELLED FEATURE-GAP”子句（保留 HELD/CONFIRMED+INV-44）；硬化 backlog：同 `refund_id` 跨生产者重放断言（观察项，不阻断）
- AC 位移: 无（AC-43 仍“有引用”；HELD/CONFIRMED+INV-44 未覆盖；依赖尚未提交的 T5 状态同步，见 review.md N2）
- 风险层/模型/轮次: R3; 模型: refund identity/intent/task/outbox + consumer 相邻; 轮次: **1/2**; 升级: 无; 未决: 0

### 2026-11-29 审查/状态同步: T5-STATUS-SYNC-01 - SPEC-0002 §15.1 AC 状态同步（Review 写；按 PAY-T5-01 已审证据）

- Actor / Reviewed-by: `reviewer-t5-status-sync-01`（独立审查者；Review 写 §15；未改代码/测试/Spec AC 正文）; 级别: 实现变更（状态同步，doc-only）; 阶段: 代码（状态写回；无代码 delta）; base..head: `a7d517a`（写入前 HEAD）；证据绑定 `7cae2c5`（B0）、`d9f546d`（B1）、`9df4224`（B2a）、`398fba2`（B2b-1）、`2360ef6`（B2b-2）、`68c95c2`（B3）、`68280ed`（B4 29 行）、`ef84037`（AC-58 链）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` §15.1（AC 状态/证据/审查者）；未改 §15 表头规则、AC/INV 正文；SPEC-0002 v1.13；ADR-0007 Amd1
- 范围: 只写 SPEC-0002 §15.1 AC-39…72 行的状态/证据路径/审查者（含 B0 绑定）；未改 §15.2/§15.3、AC/INV 正文、代码/测试/迁移/proto；未覆盖见下条
- 结论: **状态同步完成（Review 写入；0 blocker）**——§15.1 **11 行 未验证 → 有引用**（AC-40/43/46/48/52/53/54/55/57/58/68），**0 行升 已验证**；AC-62 保持 有引用（B4 29 行矩阵补充 + 跨服务 task KL）；AC-50/51/60/63/65/67 补 B0 绑定；F/B 12 条保持原状；release_status: NOT RELEASE
- 依据: `PAY-T5-01` B0–B4（B1 2/2 SCOPED-PASS、B2a 2/2、B2b-1 1/2、B2b-2 2/2、B3 2/2、B4 6/6 SCOPED-PASS）与 `PAY-AC58-CHAIN-01` R3 2/2 SCOPED-PASS；逐 AC 判定依据/未覆盖/旧新差异见 `docs/implementation/PAY-T5-01/evidence/pay-t5-01/status-sync.md`
- 未覆盖（写入 §15.1 证据列括注）: AC-40 正金额捕获退款（AC-39 F）/零元→PAID；AC-43 CANCELLED（FEATURE-GAP）/HELD-CONFIRMED+INV-44/故障注入；AC-46 取消胜出/CAS；AC-48 Ship-on-CANCELLED/同 shipment 幂等/承运商；AC-52 多组运费分摊/端到端/责任归因；AC-53 PAID 前 captured 起点；AC-54 CancelIfCreated；AC-55 Payment 退款执行（不得当“退款完成”证据）；AC-57 承运商/CANCELLED 状态/幂等返回/错误码 message；AC-58 半段（AfterSales 因果边/Payment 退款执行/首单并发/PRE/多组）；AC-62 KL（普通售后跨服务 task 校验）；AC-68 DONE(zero_amount) 展示/正金额边界
- §15.3/规则: **未关闭任何行、未改文本**（无 AC 升 已验证；剩余缺口写入 §15.1 括注）；观察项：§15.3 仍列 AC-60/63 的 tsv 迁移行（§15.1 已 已验证，属迁移清单，未改）；§15 表头规则未改，“证据路径照录 tsv”为 `GOV-CONVERT-01` 迁移时点陈述
- AC 位移: SPEC-0002 **AC-40/43/46/48/52/53/54/55/57/58/68 未验证 -> 有引用**；**AC-62 有引用 -> 有引用**（证据补充）；AC-50/60/63 已验证 -> 已验证（B0 非回归）；AC-51/65/67 有引用 -> 有引用（B0 绑定）；无 AC 升 已验证；AC-39/41/42/44/45/47/49/56/59/64/66 未验证不变；AC-61 有引用不变；§15.2 无位移
- 轮次/模型: R2（验收表状态语义；不改行为/契约/迁移）; 模型: AC-39…72 验收状态（证据→状态映射）; 轮次: 1/1（审查者一次写入，无作者返工）；升级: 无; 未决: 0
- 限制: 未复跑测试（状态同步不新增证据，判定基于已审且独立复跑的批次证据：B0/B1/B2a/B2b/B3/B4/AC-58 链）；不声称 AC-VERIFIED；人类合入/Release 仍待人类

### 2026-11-29 人类决定: AB-MODE-CLOSE-01 - A-B 试点结论：提升（文本已生效）

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 决定: PILOT 选项 **1（提升 AGENTS §2.5 + review-task v1.4）**；试点四层各一个 change 已完成并独立审查（R0 `OPEN-WORK-R0-01` 1/1 PASS；R1 `SPEC0001-REFSYNC-01` 1/1 PASS；R2 `BUILD-INTEGRATION-TEST-01` 1/1 PASS；R3 `PAY-AC58-CHAIN-01` 2/2 SCOPED-PASS）
- 现状: `AGENTS.md` v4.2.0 与 `.specify/memory/review-task.md` v1.4.0 **已于 `9aaaeba` 提升并经人类批准 `GOV-AB-MODE-01`**；本次**不再改治理文本**，只记录试点结论
- 试点观察: over-process 0、phase bleed 0、B 独立性未削弱；返工仅 R3 的 1 次（真实缺陷）；详见 `docs/implementation/ab-mode-observation.md`
- 保留: `docs/guides/{modes,mode-prompts}.md` 为非规范参考，不作证据/批准点
- 待办（非阻断）: `open-work.md` P3-11 随 R1 失效（下次 R0 校正）；`Makefile:228` 示例 DSN 文字陈旧；R1 处置偏差待人类确认
- AC 位移: 无（治理/试点记录）

### 2026-11-29 实现变更: BUILD-INTEGRATION-TEST-01 - internal/integration 接入 make（R2）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-build-integration-01`（独立 R2；1/1 **PASS**；见 `docs/implementation/BUILD-INTEGRATION-TEST-01/evidence/review.md`）
- 级别: 实现变更（构建/Makefile）; 阶段: 代码; base..head: `2cd5ea5..a682e89`
- Spec 和 ADR: 无（构建接线；不改 Spec/ADR）
- 结论: **PASS（R2 1/1；0 blocker）**——范围仅 `Makefile`+`docs/**`（1 hunk）；新步骤遵守 `test-dsn.sh` 约定（基 DSN 含 `/mall_integration_test`）、不新增 DSN 变量、缺 DSN 前置检查仍生效；独立复跑 1/1 PASS（-race，exit 0）；plan/evidence 的“只接线、未跑完整 `test-integration`、不改 CI”已如实声明；非阻断注记 N1–N7 见 review.md；release_status: NOT RELEASE
- 内容: `make test-integration` 新增一步 `./internal/integration`（`test-dsn.sh ... chain`，-race）；不新增 DSN 变量/不改 CI
- 验证: 新步骤用基 DSN（`/mall_integration_test`）→ **1/1 PASS**（`make-step.txt`）；缺 DSN 前置检查不变
- 已知限制（owner/expiry）: 只接线；本地/CI 需自备 MySQL 与基 DSN；未跑完整 `test-integration`。owner `lead`；expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R2 → Plan → Implement；G2+G3；试点记录见 `docs/implementation/ab-mode-observation.md`
- 待办: 人类合入（合入提交补 `Reviewed-by` 尾注）；非阻断注记 N1–N7 见 review.md（记账/措辞/cgo 前置/固定库名等，均不阻断）；可选：在已知限制补 `-race` 需 cgo 一句
- AC 位移: 无
- 风险层/模型/轮次: R2; 模型: 变更切片（`test-integration` 接线）; 轮次: 1/2 PASS; 升级: 无; 未决: 0

### 2026-11-29 契约变更: SPEC0001-REFSYNC-01 - SPEC-0001 §16.2 引用同步债关闭（R1 PASS）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-spec0001-refsync-01`（独立 R1；1/1 **PASS**）
- 级别: 契约变更（非行为性引用同步）; 阶段: Spec; base..head: `9331b9b..2379571`
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.7（historical）；无 ADR
- 结论: **PASS（R1 1/1）**；只改 §16.2 `SPEC-0002-REF-SYNC-01` 一行（关闭状态 + 指向 2026-11-29 v1.12 批准条目）；无 AC/INV/行为/状态变更；不升版；release_status: NOT RELEASE
- 依据: SPEC-0002 v1.12（2026-11-29 批准）版本记录/范围行/§11.12 关系块；台账同日 `SPEC-0002-REF-SYNC-01` 批准条目
- 非阻断注记（审查）: ① §16.3/§16.4 的“需由 0002 下次升版同步到 v1.6”两句仍过时（先于本提交）；② `open-work.md` P3-11 随本提交失效，下次快照校正；③ **处置偏差**：台账 `:353` 曾写“由台账记关闭（0001 文本不改）”，本提交改写了 0001 文本——债务已关闭且引用属实，交人类合入时确认；④ 未升版导致文件不再与 v1.7 批准字节逐字节一致（债务登记簿可接受，或按 :353 口径回退）
- 待办: 人类合入时确认处置（保留 0001 行关闭 / 回退为仅台账关闭）；R0/R2 试点待做
- AC 位移: 无（SPEC-0001 仍 historical；无 AC 变化）
- 风险层/模型/轮次: R1; 模型: 引用/版本; 轮次: 1/1 PASS; 升级: 无; 未决: 0

### 2026-11-29 实现变更: PAY-AC58-CHAIN-01 - AC-58 跨服务链路 harness（R3 code-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac58-chain-01`（独立 R3 code-only；round 2 **SCOPED-PASS（2/2）**；round 1 FAIL → B1–B3 关闭；见 `docs/implementation/PAY-AC58-CHAIN-01/evidence/review.md`）
- 级别: 实现变更（test-only；新增跨服务测试 harness）; 阶段: 代码; base..head: `31ef2b9..ef84037`（round 1 `ceb0553`；round 2 `ef84037`）
- Spec 和 ADR: SPEC-0002 v1.13 AC-58（已批准）；ADR-0007 Amd1 §4.1（POST）/§4.5；不改 Spec/ADR
- 结论: **SCOPED-PASS（2/2；0 blocker）**——harness 可复跑通过（1/1 PASS；复审 3/3 PASS，`-race`），真实迁移/双真实服务成立；B1（AC-55 覆盖声明）已删、B2（`refund_state` 归因/ADR §4.1）已修、B3 最低关闭（超额负例真实 + 幂等重放真实）；**首单并发未覆盖**（“并发重复”是 terminal admission 重放，非首单竞态，见 review.md §0A）；未覆盖：AfterSales 因果边、Payment 退款执行（AC-55 未验证）、首单并发/PRE/partial/REJECTED、多组/跨实例。release_status: NOT RELEASE
- 内容: 新增 `internal/integration`；两个 disposable DB 各跑真实 `migrations/{order,fulfillment}`；Fulfillment `ConfirmReceipt → OpenReceiptDispute → Resolve(UPHELD)`；Order `AdmitRefund(source=aftersale)` → `POST_SHIP_ALLOWED`；回查 receipt/shipment/permit/order 不回滚
- 验证: `go test -race ./internal/integration -run TestAC58` **1/1 PASS**（`chain-race.txt`，`ef84037`）；复审 **3/3 PASS**（HEAD `027bf7c`/代码 `ef84037`）；无 DSN → 1 SKIP；无生产代码/迁移/Spec/ADR diff
- 已知限制（owner/expiry）: 不接 AfterSales（`source=aftersale` 仅为请求字段）；两 DB 同实例；仅单组；**首单并发未覆盖**（并发重复为 terminal 重放，非首单竞态）；**Payment 退款执行未覆盖（AC-55 未验证，不得引用为证据）**。owner `lead`；expiry 2026-12-31
- 模式（v4.2.0 §2.5）: R3 code-only → Implement → Review-fix；G2+G3；试点记录见 `docs/implementation/ab-mode-observation.md`
- 待办: 人类合入；可选后续 change：首单并发竞态/AfterSales 因果边/Payment 退款执行；修正 commit `ef84037` 消息中未落地的 `SetMaxOpenConns(1)` 表述（N2 仍非阻断）；补 `evidence.md:10` 的 round 2 head `ef84037`
- AC 位移: 无（Spec 只读；AC-58 保持 §15.1 `未验证`；SCOPED-PASS 不等于 AC-VERIFIED）
- 风险层/模型/轮次: R3; 模型: receipt/dispute/admission/commitment/permit/orders; 轮次: **2/2**; 升级: 无; 未决: 0（B1–B3 关闭；N2 非阻断）

### 2026-11-29 人类批准: GOV-AB-MODE-01 - v4.2.0 模式/阶段出口切换（R3 PASS）

- Actor / Reviewed-by: `lead`（记录人类批准）/ `rev-ab-mode`（独立 R3；B1/B2 关闭；N 非阻断；草案审查 base `31ef2b9..工作树`）
- 级别: 治理变更; 阶段: Spec; base..head: `31ef2b9..9aaaeba`
- Spec 和 ADR: 无（治理变更）；`AGENTS.md` v4.2.0、`.specify/memory/review-task.md` v1.4.0、`docs/guides/{modes,mode-prompts}.md`
- 结论: 批准（v4.2.0 MINOR；R3 PASS 2/2；B1/B2 关闭；gate/card 非阻断）；release_status: NOT RELEASE
- 取代: 无（v4.1.0 保留为历史；宪法 v4.1.0 不变）
- 阻断项: 无; 待办: R0/R1/R2/R3 试点；gate/card 非规范；不新增角色/状态
- AC 位移: 无（治理变更）
- 风险层/模型/轮次: R3; 模型: 全模型; 轮次: 2/2; 升级: 无; 未决: 0

### 2026-11-29 人类决定: ERRCODE-CLOSE-01 - 放弃业务错误码 wire 变更（message 承载）

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 决定: **B**——放弃 `ERRCODE-01` 的 wire 变更（新增 `reason` 字段）；SPEC-0001/0002 AC 的“返回 `CODE`”子句由 **message 承载**（PO 裁决）
- 依据: `ERRCODE-01` R2 **2/2 FAIL**（`docs/review-tracking.md` 该条；`specs/0003-business-error-codes/evidence/errcode-01/review.md`）；分类=设计问题（`Metadata["reason"]` 与既有 `Details["reason"]` 同键；同一 reason 的 transport code 按调用点不同）+ 作者实现错误
- 处理: `SPEC-0003` → **withdrawn**；`ADR-0013` → **Rejected/Withdrawn**（仅历史）；`scope-cut.md` §6 记录口径
- known limitation: owner `PO`，expiry **2026-12-31**；重启条件——出现真实消费方（前端按码分支/运维按码告警），届时先出逐调用点事实表再开新 change
- 影响: `ERRCODE-01` 关闭（未实现、无代码 diff）；T5 的错误码 known limitation 采用同一口径；**不改 AC 正文/状态**
- AC 位移: 无

### 2026-11-29 契约变更: ERRCODE-01 - 业务错误码（SPEC-0003 v0.2 + ADR-0013）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-errcode-01`（独立 R2 契约审查；round 1 **FAIL** → v0.2 已修 → round 2 **FAIL**（2/2；B1/B4 同根因二次 FAIL）；见 `specs/0003-business-error-codes/evidence/errcode-01/review.md`）
- 级别: 契约变更; 阶段: Spec; base..head: `21b79e6..ea876b0`（v0.1 `5880d1e`，v0.2 `ea876b0`；无代码 diff）
- Spec 和 ADR: `specs/0003-business-error-codes/spec.md` **v0.2-draft**；`docs/adr/0013-business-error-codes.md` **Proposed**（v0.1 的 0012 已撤销）
- 声称受影响的其他 Spec 的 AC: SPEC-0002 AC-39/41/44/45/46/47/50/51/56/57/59/60/62/64/65/67/70/71（正文含 §5.6 码或 §5.6 映射指向）；SPEC-0001 v1.7 为 historical、无错误码表（其 `PRE_SHIP_REVOKED`/`POST_SHIP_ALLOWED` 是谓词值，不进闭集）
- 结论: **CLOSED（2/2 FAIL 后人类决定放弃）**——4 blocker 见 review.md；治理分类=设计问题+作者实现错误；人类 2026-11-29 选 **B（放弃 wire 变更，message 承载）**，见 `ERRCODE-CLOSE-01`；未实现、无代码 diff；release_status: NOT RELEASE
- 决定: `code` 与 `ErrorInfo.Reason` 不变；reason 走 `ErrorInfo.Metadata["reason"]` + BFF 顶层 `reason`（闭集 22 + `INTERNAL`，=SPEC-0002 §5.6）；BFF 传播不重推导；无行为变更；按服务分批迁移
- 未决: 4（R2-B1–R2-B4；其中 B2 是 wire 键设计、B1 是映射模型，均需人类裁决方向）
- 背景: AC 点名的业务码全仓不存在，导致 T5 审计在 F/T 间反复；见 `PAY-T5-01` audit
- AC 位移: 无（未批准前不实现；不改 SPEC-0001/0002 正文）
- 待办: **B4 29 行矩阵（人类授权补最后 2 行）待复审**；B1–B3 已 PASS；通过后 T5 E/T 收口（AC-58 半段 SCOPED-PASS）
- 风险层/模型/轮次: R2（契约）; 模型: 错误呈现契约; 轮次: 2/2（FAIL；round 1 FAIL → round 2 FAIL）; 升级: 无; 未决: 0（作者声明）

### 2026-11-29 实现变更: PAY-T5-01 - T5 证据矩阵 B0/B1（test-only）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-t5-01`（独立 R2；**B1 2/2 SCOPED-PASS**；**B2a 2/2 PASS**；**B2b-1 1/2 PASS**；**B2b-2 2/2 PASS**；**B3 2/2 PASS**；**B4 6/6 SCOPED-PASS**；见 `docs/implementation/PAY-T5-01/evidence/pay-t5-01/review.md`）
- 级别: 实现变更（test-only）; 阶段: 代码; base..head: `7cae2c5..68280ed`（B1 `d9f546d`；B2a `9df4224`；B2b-1 `398fba2`；B2b-2 `2360ef6`；B3 `68c95c2`；B4 29 行矩阵 `68280ed`）
- Spec 和 ADR: SPEC-0002 v1.13 §9/§15；`specs/0002-payment-settlement-admission/scope-cut.md`（`SPEC0002-CUT-01`）；[T5 audit](implementation/PAY-T5-01/audit.md)
- 结论: **B1 = SCOPED-PASS（2/2）**；**B2a = PASS（2/2）**；**B2b-1 = PASS（1/2）**；**B2b-2 = PASS（2/2）**；**B3 = PASS（2/2）**；**B4 = SCOPED-PASS（6/6；AC-58 因果链未覆盖）**：29 行矩阵（同授权非 RELEASED、`reason_code=""` 等均已覆盖）+ changed-auth 成立；B4-order 49/49、B4-fulfillment 1/1；AC-58 仅 receipt 保留半段，因果链需新跨服务 harness（另立 `PAY-AC58-CHAIN-01`，owner lead/expiry 2026-12-31）；release_status: NOT RELEASE
- B0: AC-50/51/60/63/65/67/68 在 HEAD `7cae2c5` 复跑（order **143 RUN/143 PASS/0 SKIP/0 FAIL**（含 `TestAdmitRefund*`/`TestTccCancel`/`TestTCCReview`）；aftersales **9/9/0/0**；MySQL+NATS；命令见 `b0-*.txt`）
- B1: `payment/t5_ac43_test.go`（Callback 同事务持久化 + 租约过期恢复）、`fulfillment/t5_ac57_test.go`（收货门禁/幂等/争议）；`-race` PASS（2/2、1/1）
- 未纳入（按切线圈定）: FEATURE-GAP AC-39/41/44/45/47/49/56/59/64；BLOCKED AC-42/61/66；B2a/B2b-1/B2b-2/B3 已审（`9df4224`/`398fba2`/`2360ef6`/`68c95c2`）；B4 证据已提交（`d323801`，AC-58/62 绑定）
- 已知限制（owner/expiry）: **错误码按 message 承载**（`ERRCODE-CLOSE-01`：wire 变更放弃；AC 的 code 子句由 message 承载），owner PO/expiry 2026-12-31；AC-57 只断言行为；**AC-43 CANCELLED 分支为 FEATURE-GAP**（`non_effective_capture`/`refund_id` 身份不符 ADR-0007 Amd1 §4.5/§4.8），owner Developer/expiry 2026-12-31
- 待办: AC-58 因果链另立 change（`PAY-AC58-CHAIN-01` 建议，owner lead/expiry 2026-12-31）；AC-43 CANCELLED FEATURE-GAP 独立 change；多组运费分摊/`system_shortage` 端到端；`evidence.md:88` 的“本批不新增测试”文案更新；人类合入（SCOPED-PASS 不是 Release，AC-40/53/55/58/62 未整体 AC-VERIFIED）
- AC 位移: 无（作者不标 AC-VERIFIED；§15 由 Review 更新）
- 风险层/模型/轮次: R2; 模型: 结算任务 + 收货门禁; 轮次: **B1 2/2 SCOPED-PASS；B2a 2/2 PASS；B2b-1 1/2 PASS；B2b-2 2/2 PASS；B3 2/2 PASS；B4 6/6 SCOPED-PASS**; 升级: 无; 未决: 0（错误码已按 `ERRCODE-CLOSE-01` 关闭）

### 2026-11-29 人类决定: SPEC0002-CUT-01 - SPEC-0002 切线圈定（v1.13 冻结）

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 决定: **A 策略**——SPEC-0002 **v1.13 冻结为最终基线**；**T5 只补证据**（`EVIDENCE-READY` + `TEST-GAP`），`FEATURE-GAP`/`BLOCKED` 不进 T5；新范围进新 spec，不回填 0002
- 规则: 不再新增/修改 AC、INV、addendum（例外：live 缺陷或人类产品决定，须单独 change_id 并写明来源）；每条 DEFERRED 必须有 owner/expiry 且 UAT 不覆盖；一个 workstream 同时一个 change
- 依据: `specs/0002-payment-settlement-admission/scope-cut.md`；`T5-UNFREEZE-01`；T5 重审分类
- 影响: T5 范围收敛为"补证据"；AC-62/63/64/66 等依赖 T2/T3/T4 的保持 DEFERRED；**不改变 AC 正文/状态/§15**；Release 仍 `NOT RELEASE`
- AC 位移: 无

### 2026-11-29 人类决定: T5-UNFREEZE-01 - T5（PAY-SETTLE 证据矩阵）解冻

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 决定: **解冻 T5**；由 `PAY-T5-01` 推进 AC-39…68 的证据矩阵（先补小范围 feature gap，再 test-only，依赖 T2/T3/T4/运维的 AC 明确保留 DEFERRED）
- 依据: `docs/lead/PAY-SETTLE-01/tasks.md` T5.1–T5.7；`docs/implementation/PAY-SETTLE-01-T5-audit.md`（旧审计，将按当前 HEAD 重审）；`docs/adr/0011-legacy-24h-release-ack.md`（Accepted）
- 影响: P1-1 从"T5 冻结"解除；AC-62/69/71 可按解冻后补矩阵；**不改变 SPEC-0002 AC 正文**；AC 状态仍只由 §15/Review 更新；Release 仍 `NOT RELEASE`
- 约束: 仍按 R2/R3 分层审查；测试证据绑定 HEAD；SKIP/FAIL 不计；不得以"T5 解冻"声称 AC-VERIFIED
- AC 位移: 无（仅解除冻结；AC 状态未改）

### 2026-11-29 实现变更: AI-RAG-LIVE-01 - UAT RAG live drill（crash/restart + build + rollback）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ai-rag-live-01`（独立 R3；round 1 PASS；见 `docs/implementation/ai-rag-live-01/evidence/ai-rag-live-01/review.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `ed2d9ab..ed2d9ab`（**无代码 diff**；live drill 在该 HEAD 的 `mall-uat`）
- Spec 和 ADR: 无 active Spec（AI）；`AI-READY-UAT-01`；`docs/ai-rag-rollback.md` §1–7
- 结论: **PASS**（R3 1/2，声明范围；无 blocker；独立 oracle: `make ai-rag-eval` 5/5 + `FT.SEARCH` + 复跑 crash/restart/rollback/roll-forward；见 `review.md`）；release_status: NOT RELEASE
- 前置: `UAT-TRUST-01`（R2 2/2 PASS）后 UAT rev 8，AI/RAG 已开；起点 `ai_kb_v1795924742976298530`（42 docs）
- 验证: hit@5 **5/5** 四次（baseline / crash-restart / build / rollback-after-reload）；删 AI pod → 新 pod 只 load 同 index、不重建、browse 200；`RAG_BUILD_FORCE=true` Job → 新 index `ai_kb_v1795926399987860145`（42 docs）+ alias/pointer 切换 + follower **15s** reload；rollback 四件套（alias/cache 11+2→0/pointer）→ follower **≤1m** reload → eval 恢复 → 回滚到最新；旧版本保留（42 keys，TTL -1，7d 注册表裁剪）
- 已知限制（owner/expiry）: hash/mock UAT 口径；只验证 retrieval（grounded/refusal 不做门槛）；`mall_ai_rag_documents`/`versions` 在 follower 恒 0（build-only gauge）；单节点单副本；未构造失败 build/并发 build。owner `lead`/expiry 2026-12-31
- 待办: 人类批准后合入；硬化 backlog `make ai-rag-live-check`（index/alias/pointer/reload/eval 一致性）；已知限制按 owner `lead`/expiry 2026-12-31 跟踪；非阻断注记见 `review.md` §5/§7
- AC 位移: 无（不改 Spec AC；不声称 AC-VERIFIED）
- 风险层/模型/轮次: R3; 模型: RAG index/alias/pointer/follower + eval; 轮次: 1/2 PASS; 升级: 无; 未决: 0

### 2026-11-29 实现变更: UAT-TRUST-01 - mall-uat 恢复可信（权限矩阵落地 + failed release 修复 + AI/RAG 开启）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-uat-trust-01`（独立 R2；round 1 **FAIL** → round 2 **PASS**（2/2，rev 8）；见 `docs/implementation/uat-trust-01/evidence/uat-trust-01/review.md`）
- 级别: 实现变更; 阶段: 代码; base..head: `3491701..a8fd9ee`（round 1 `59a1d4f`，round 2 `a8fd9ee`；证据随后提交）
- Spec 和 ADR: 无 active Spec（AI）；`docs/adr/0001-internal-trust.md` §Compensating controls / §What actually enforces it；`docs/ext-review-1123.md` §0/H5；`AI-READY-UAT-01`
- 结论: **PASS**（R2 2/2；round 1 的 2 个 blocker 已修复并 live 复验：admin-web 服务端代理 200/401、`allow-aftersales-inventory` 精确放行；rev 8 部署；范围: `3491701..a8fd9ee` + live `mall-uat`）；release_status: NOT RELEASE
- 背景: `mall-uat` 被定为生产就绪口径，但 helm rev 6 failed（AP conflict）7 天；live `deny-ai-writes` 只有 1 条 path（chart 82 条）；`allow-ingress` 仍含 `mall-uat` 命名空间；`ai-sa` 实测可调 `PricingService/LockCoupon` 与 `OrderService/MarkPaid`；UAT AI/RAG 全关、无 build CronJob
- 变更: `helm upgrade --server-side --force-conflicts --take-ownership`（rev 7/8）；`allow-ingress` 收窄为 `[istio-system]`；`deny-ai-writes` 1→82 path；新增 `storefront-web-sa`+`allow-storefront`、`admin-web-sa`+`allow-admin-web`、`allow-aftersales-inventory`（只放行 `VerifyRestockAuthorization`）；UAT 开 `ai.enabled/ragEnabled/ragBuild.enabled`；`check-ai-mesh.sh` 改用 repo proto（不扩 reflection 权限）并加 Order 写探针
- 验证: release deployed rev 8；`check-ai-mesh.sh` 4/4（读 Catalog 允许；写 Catalog/Pricing/Order 均 PermissionDenied）；storefront SSR 200；admin-web 服务端代理 `/api/v1/`=200、`/api/admin/v1/`=401；`ai-rag-build-scheduled` 手动 Job Complete（42 docs）；`ai_kb_current` 与 `ai:rag:current` 一致；全部 Deployment ready
- 已知限制（owner/expiry）: hash/mock UAT 口径；只验证 build 链路（hit@5/crash/rollback 属 `AI-RAG-LIVE-01`）；path 级授权（ADR-0001 残余风险 2）；owner `lead`/expiry 2026-12-31
- 待办: 人类批准后合入；硬化 backlog（helm 管理对象禁 kubectl apply、live AP 与 chart 渲染 diff、旧 last-applied annotation）；证据小修（`frontend-paths-after.txt` 的 SSR bytes、`kubectl-diff-preview.txt` 补 rev 8、evidence #4/#6 细节）；checkout/TCC live 冒烟按 known limitation
- AC 位移: 无（不改 Spec AC；不声称 AC-VERIFIED）
- 风险层/模型/轮次: R2; 模型: 权限矩阵 + UAT 部署; 轮次: 2/2 PASS; 升级: 无; 未决: 0

### 2026-11-29 人类决定: AI-READY-UAT-01 - AI 生产就绪 = UAT；指标适度，不做硬性要求

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 适用范围: AI（RAG/assistant/personalization/ops copilot）；不改变已批准 Spec 的 AC/Release
- 定义: **生产就绪 = UAT 通过**；不要求生产部署、>500 docs、真实 embedding/全量真实模型、13/13 benchmark；指标按 UAT 适度，不设硬门槛；open items 作观察项（owner/expiry 2026-12-31）
- 证据: UAT 运行日志/检索 hit@5/grounded/refusal/UAT E2E；不声称生产/Release
- 影响: ai-roadmap Phase 6/8/9 的 partial 不再是阻断；ai-hardening #1-5 作观察项；AI-RAG-LIVE-01 在 `mall-uat` 执行
- AC 位移: 无（AI 无 active Spec；不改变已批准 AC）

### 2026-11-29 人类批准: AC-27-CLOSE-01 - AC-27 整体 SCOPED-PASS + AC-50-FIX-01 实质关闭

- Actor / Reviewed-by: `lead`（记录人类批准）/ `reviewer-ac27-close-01`（SCOPED-PASS；`68ddf42..ca8fe2b`；6 处证据修正 `8d2e90a`）
- 级别: 证据/审查; 阶段: 代码; base..head: `68ddf42..8d2e90a`（证据 `ca8fe2b`；修正/台账 `8d2e90a`）
- Spec 和 ADR: SPEC-0001 v1.7（approved，historical）AC-27/27A/§16.2/§16.3；SPEC-0002 v1.13 AC-50/61/69/71；ADR-0005 Rev 1.3；ADR-0007 Rev 2.3 + errata 1.1
- 结论: 批准（**SCOPED-PASS**；**不是 AC-VERIFIED**；AC-27 仍 **有引用**；不声称 Release PASS/merge）；`release_status: NOT RELEASE`
- 四前置: `AC-50-FIX-01` **实质 closed**（SPEC-0002 AC-50 已验证 + tests + 台账记录）；`AC-27-NOWB-01`/`AC-27-LIVE-01`/`AC-27A-STATE-01` **SCOPED-PASS（not closed）**
- 开放项（接受，继续跟踪）: AC-27A IF 告警、AC-61 人工入口/30min/对账、部署式多服务 LIVE、explicit `Refund` RPC 重开 `FAILED_PERMANENT`、KL-1、AC-27A 迟到 shipment 告警/端到端、存量 `result=PRE,state≠result` 审计；owner/expiry 2026-12-31；受影响 INV-38/42/43/44/45/51/52
- 待办: 开放项按 §16.2 owner/expiry；AC-27 仍 有引用；不声称 AC-VERIFIED；合入/推送（人类）
- AC 位移: 无（AC-27 仍 有引用；AC-27A/AC-61 仍 有引用；AC-50 已验证 无位移）
- 验证: reviewer focused 32.927s、order `-race` 277.039s、aftersales 3.599s、projection 1.567s；author 44.089s/175.751s/3.816s；HEAD `ca8fe2b`；修正 `8d2e90a`
- 风险层/模型/轮次: R3; 模型: 全模型（变更+相邻）; 轮次: 1/2（SCOPED-PASS；6 处证据修正）; 升级: 无; 未决: 0（开放项按 known limitation 跟踪）

### 2026-11-29 状态变化: AC-50-FIX-01 - 实质关闭（代码/测试确认；SPEC-0002 AC-50 已验证）

- Actor / Reviewed-by: `lead` / `reviewer-ac27-close-01`（AC-27-CLOSE-01 SCOPED-PASS）
- 结论: 实质 closed；本台账作为 §16.2 正式记录；不影响 AC-27 整体（仍 有引用；其他三前置 SCOPED-PASS）
- 证据: SPEC-0002 AC-50 **已验证**；`TestAC50*`（正金额/TCC/`system_zero`/legacy）；`TestOpsReplayNowbRearmConvergesToPre`；`AC-27-OPS-CONV-01`；HEAD `ca8fe2b`
- 待办: AC-27 整体 SCOPED-PASS（不是 AC-VERIFIED）；其他三前置 SCOPED-PASS（not closed）；开放项按 §16.2 owner/expiry 跟踪
- AC 位移: AC-50 **已验证**（无位移）；AC-27 仍 **有引用**

### 2026-11-29 人类批准: GOV-V5-DRAFT-01 - v4.1.0 核心文件收敛（R3 PASS，限定范围）

- Actor / Reviewed-by: `lead`（记录人类批准）/ `rev-v5-draft`（独立 R3；B1–B7 关闭；B4/B5 最终核验 PASS；审查草案基于 `f314334..工作树`）
- 级别: 治理变更; 阶段: Spec; base..head: `dfa5b70..7597b0a`（内容提交；父提交 `dfa5b70` 为其他 change，未混入本提交）
- Spec 和 ADR: 无（治理变更）；`.specify/memory/constitution.md` v4.1.0、`AGENTS.md` v4.1.0、`.specify/memory/review-task.md` v1.3.0
- 结论: 批准（人类批准 v4.1.0 MINOR；R3 PASS 限定范围；B1–B7 关闭；B4/B5 最终核验 PASS）；release_status: NOT RELEASE
- 取代: 无（v4.0.0 保留为历史；本条目生效 v4.1.0；版本由 v5.0.0 降为 v4.1.0，change_id 保留）
- 阻断项: 无; 待办: 观察 2 个 change（不设日历期限）；硬化 backlog 可选；`docs/guides/{ledger,evidence,metrics}.md` 已建
- AC 位移: 无（治理变更）
- 风险层/模型/轮次: R3; 模型: 全模型; 轮次: 2/2 + B4/B5 最终核验; 升级: 无; 未决: 0

### 2026-11-29 人类批准: AC-27-OPS-CONV-01 - T5 SCOPED-PASS + KL-1（pre-abandon admission re-arm）

- Actor / Reviewed-by: `lead`（记录人类批准）/ `reviewer-ac27-ops-conv-01`（T5 补审 SCOPED-PASS；`cd34f70..8040776`；证据 `7482f63`）
- 级别: 实现变更（test-only）; 阶段: 代码; base..head: `cd34f70..7482f63`（测试 `8040776`；证据 `7482f63`）
- Spec 和 ADR: SPEC-0001 v1.7（approved，historical）AC-27A IF/§16.2；SPEC-0002 v1.13 AC-50/69/71；ADR-0005 Rev 1.3；ADR-0007 Rev 2.3 + ops-manual errata 1.1
- 结论: 批准（T5 SCOPED-PASS + 人类批准）；范围: `TestOpsReplayNowbRearmConvergesToPre` + OPS-P5b D1/D5 复跑；未覆盖: carrier-first runbook/S6-first/audit/version CAS/task、AfterSales task/worker、terminal ②/AC-62（PAY-OPS-MANUAL-02 已覆盖）、AC-27A 告警/迟到 shipment、AC-50/69/71 全量、AC-27 全量/Release；release_status: NOT RELEASE
- 已知限制（接受）: KL-1 —— 本测试的 re-arm 是 **pre-abandon admission re-arm**（只清 `REVIEW_REQUIRED`、同 `refund_id`、`version+1`；无 carrier 预检/审计/version CAS/task；S6 为 `fakeFulfillmentPort`），不是当前 carrier-first runbook/真实 `shipments`；owner `lead`/`ops`；expiry **2026-12-31**；影响 `INV-51`/`INV-52`；人类 2026-11-29 接受
- 待办: AC-27 整体仍 有引用（`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27A-STATE-01`）；合入/推送（人类）
- AC 位移: 无（AC-27/27A 有引用；AC-27-NOWB-01/LIVE-01 有引用；AC-50 已验证、AC-69/71 有引用 不变；不声称 AC-VERIFIED）
- 验证: `8040776`；`go build ./...` PASS；`go vet` PASS；`-run TestOpsReplay` PASS 5.580s（4/4）；`-race` 6.736s；order 全包 268.191s（MySQL/NATS，非 SKIP）；`git diff --check cd34f70 8040776` 0；证据 `7482f63`
- 风险层/模型/轮次: R3; 模型: 变更+相邻; 轮次: 2/2; 升级: 无; 未决: 0（KL-1 人类接受）

### 2026-11-29 审查裁决: AC-27-OPS-CONV-01 - T5 补审 NOWB 终态① 收敛 SCOPED-PASS（runbook 声明收窄）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac27-ops-conv-01`（独立 subagent，未参与写作）; 级别: 实现变更（test-only）; 阶段: 代码; base..head: `cd34f70..8040776`（复跑 `8040776`；测试文件 blob `3b2f803`，HEAD `8bb4dc2` 同 blob）
- Spec 和 ADR: SPEC-0001 v1.7（approved，historical）AC-27A IF/§16.2；SPEC-0002 v1.13 AC-50/69/71；ADR-0005 Rev 1.3；ADR-0007 Rev 2.3 + ops-manual errata 1.1（仅用于收窄）
- 结论: SCOPED-PASS（本范围；无阻断）；范围: `TestOpsReplayNowbRearmConvergesToPre` + OPS-P5b D1/D5 复跑（test-only，无生产代码）；未覆盖: carrier-first runbook/S6-first/audit/version CAS/task re-arm、AfterSales task/worker、terminal ②/AC-62（PAY-OPS-MANUAL-02 已覆盖）、AC-27A 告警/迟到 shipment、AC-50/69/71 全量、AC-27 全量/Release；release_status: NOT RELEASE
- 取代: 无（T5 补审；与 2026-11-28 reviewer-ac27ops SCOPED-PASS 一致）
- 阻断项: 无（本范围）；已知限制 KL-1: “runbook re-arm/real S6”声明过宽，实际为 **pre-abandon admission re-arm**（无 carrier 预检/审计/version CAS/task；S6 为 fake port）；owner `lead`/`ops`；expiry 2026-12-31；范围 AC-27-NOWB-01 ①/AC-27-LIVE-01 证据；影响 INV-51/INV-52；待人类接受；不阻断本测试断言
- 待办: 人类接受 KL-1；合入/推送；AC-27 整体仍 有引用
- AC 位移: 无（AC-27/27A 有引用；AC-27-NOWB-01/LIVE-01 有引用；AC-50 已验证、AC-69/71 有引用 不变；不声称 AC-VERIFIED）
- 风险层/模型/轮次: R3; 模型: 变更+相邻; 轮次: 2/2（2026-11-28 初判 + 2026-11-29 T5 补审；无 FAIL/升级）; 未决: 0（KL-1 待人类接受）
- 验证: `8040776`；go build ./... PASS；go vet PASS；`-run TestOpsReplay` PASS 5.580s（4/4）；`-race` 6.736s；单跑 1.262s；order 全包 268.191s（MySQL/NATS，非 SKIP）；`git diff --check cd34f70 8040776` 0；独立 oracle: DB orders PAID、admission PRE/PRE v4、permit CONSUMED、group ALLOCATED/NONE/HELD、commitment 1 RESERVED、outbox 2 admitted + 1 release

### 2026-11-29 人类批准: AC-27-LIVE-01 - SCOPED-PASS + explicit Refund RPC known limitation

- Actor / Reviewed-by: `lead`（记录人类批准）/ `reviewer-ac27-live-01`（R3 2/2 SCOPED-PASS；`c163204..db2fac8`；N-1…N-5 收口 `6c4ffe7`）
- 级别: 实现变更（test-only）; 阶段: 代码; base..head: `c163204..6c4ffe7`（测试 `117e110`；修复 `db2fac8`；证据收口 `6c4ffe7`）
- Spec 和 ADR: SPEC-0001 v1.7（approved，historical）AC-27A IF/§16.2；SPEC-0002 v1.13 AC-61/69/71；`docs/adr/0007-amd1-addendum-ops-manual.md` §4.1/D7
- 结论: 批准（SCOPED-PASS + 人类批准）；范围: lease 恢复/active lease/scanner 不重放 + DLQ/re-arm 重跑；未覆盖: Order-side PRE/组关闭、AC-27A 告警、AC-61 人工入口/对账、replay-conflict→NOWB、explicit Refund RPC、部署式多服务 LIVE、admission/payment 成功后崩溃窗口；release_status: NOT RELEASE
- 已知限制（接受）: explicit `Refund` RPC 经 `ensureRefundTaskTx` 可重开 `FAILED_PERMANENT` task（ADR §4.1 无代码 guard）；owner `lead`；expiry **2026-12-31**；影响 AC-27-NOWB-01/INV-45/INV-51；人类 2026-11-29 接受
- 待办: `AC-27-OPS-CONV-01` T5 仍待；AC-27 整体仍 有引用（`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27A-STATE-01`）；合入/推送（人类）
- AC 位移: 无（AC-27/27A/61 仍 有引用；AC-27-LIVE-01 仍 有引用；不声称 AC-VERIFIED）
- 验证: `db2fac8` aftersales 2.454s（3/3）、`-race` 3.403s；order replay 5.090s（4/4）；`git diff --check c163204 db2fac8` 0；N-1…N-5 `6c4ffe7`
- 风险层/模型/轮次: R3; 模型: 变更+相邻; 轮次: 2/2; 升级: 无; 未决: 无（B-1/B-2 关闭；known limitation 人类接受；注记已收口）

### 2026-11-29 审查裁决: AC-27-LIVE-01 - R3 代码审查第 2/2 轮 SCOPED-PASS（B-1/B-2 关闭）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-ac27-live-01`（独立 subagent，未参与写作）; 级别: 实现变更; 阶段: 代码; base..head: `c163204..db2fac8`（初版 `117e110`；修复 `db2fac8`）
- Spec 和 ADR: SPEC-0001 v1.7（approved，historical）AC-27A IF/§16.2；SPEC-0002 v1.13 AC-61/69/71；`docs/adr/0007-amd1-addendum-ops-manual.md` §4.1/D7
- 结论: SCOPED-PASS（本范围；B-1/B-2 关闭）；范围: lease 恢复/active lease/scanner 不重放 + 重跑 DLQ/re-arm；未覆盖: Order-side PRE/组关闭、AC-27A 告警、AC-61 人工入口/对账、replay-conflict→NOWB、explicit Refund RPC、部署式多服务 LIVE、admission/payment 成功后崩溃窗口；release_status: NOT RELEASE
- 取代: 2026-11-29 第 1/2 轮 FAIL 的 B-1/B-2（已关闭）；不取代 AC-27-OPS-CONV-01/PAY-OPS-MANUAL-02 的裁决
- 阻断项: 无（本范围）；已知限制: explicit `Refund` RPC 经 `ensureRefundTaskTx` 可重开 `FAILED_PERMANENT` task（ADR §4.1 无代码 guard；owner `lead`；expiry 2026-12-31；影响 AC-27-NOWB-01/INV-45/INV-51；人类 2026-11-29 接受）；非阻断注记 N-1…N-5 已收口（tasks/evidence/INV/同 refund_id/§15.2）
- 待办: 人类批准/合入；`AC-27-OPS-CONV-01` T5 仍待；AC-27 整体仍 有引用
- AC 位移: 无（AC-27/27A/61 仍 有引用；不声称 AC-VERIFIED）
- 风险层/模型/轮次: R3; 模型: 变更+相邻; 轮次: 2/2（reviewer 计数）; 升级: 无; 未决: 无（B-1/B-2 关闭；known limitation 人类接受；注记非阻断）
- 验证: HEAD `db2fac8`；aftersales `-run TestOpsReplayAfterSale` PASS 2.454s（3/3）；`-race` PASS 3.403s；order `-run TestOpsReplay` PASS 5.090s（4/4）；`git diff --check c163204 db2fac8` exit 0；独立 oracle: 生产 runRefundBatch/claimRefundTask/releaseRefundTask/ensureRefundTaskTx + DB 行

### 2026-11-29 人类批准: PAY-OPS-MANUAL-02 - AC-62/69/71 carrier-first + ADR errata 1.1

- Actor / Reviewed-by: `lead`（记录人类批准）/ `reviewer-pay-ops-impl-01`（R3 2/2 SCOPED-PASS；`f9e6edb..4206c27`；证据 `4ed9c9d`）
- 级别: 实现变更; 阶段: 代码; base..head: `a73f240..4ed9c9d`（实现 `f9e6edb`、修复 `4206c27`、证据/§15 `4ed9c9d`）
- Spec 和 ADR: SPEC-0002 v1.13（approved）；`docs/adr/0007-amd1-addendum-ops-manual.md` 1.0 + **errata 1.1（carrier-first；本批准生效）**
- 结论: 批准（SCOPED-PASS + 人类批准）；范围: B-1…B-3 关闭（release guard、carrier-first re-arm、①/多组、D7b）；未覆盖: 全量 AC-VERIFIED、其他模块、跨服务运行时、Release；release_status: NOT RELEASE
- 取代: 2026-11-29 第 1 轮 FAIL 的 B-1…B-3（已关闭）；不取代 GOV-TIERING-01/GOV-REVIEW-TIERS-01
- 阻断项: 无（本范围）；已知限制: N-2 ordinary release 无法跨服务校验 AfterSales task；owner `lead`；expiry 2026-12-31；影响 AC-62 ②/INV-45；**人类接受**；N-1/证据绑定已修
- 待办: 合入/推送（人类）；AC-62/69/71 仍 有引用；SPEC-0001 AC-27/27A 仍 AC-REF（drill D7/D11 仅相邻非回归）；`AC-27-LIVE-01` 另立；观察期按台账
- AC 位移: 无（AC-62/69/71 仍 有引用；不声称 AC-VERIFIED）
- 验证: `4206c27` focused 17.039s PASS；`-race -p 1` 307.400s PASS；drill 79/0 PASS；`git diff --check f9e6edb 4206c27` 0；证据/§15 `4ed9c9d`
- 风险层/模型/轮次: R3（资金/状态机）；模型: 全模型（变更+相邻）；轮次: 2/2；升级: 无；未决: 无（B-1…B-3 关闭；N-1/证据绑定已修；N-2 人类接受）

# Architecture review tracking

This is the canonical running status ledger. Update it every round with evidence
and remaining gaps. `docs/handoff.md` was retired on 2026-11-27 (archived); this
ledger is the only running-status source.

> **唯一运行状态台账（2026-11-25 人类批准）**：裁决、冻结、PASS/FAIL、治理决策以本文件为准；`tasks.md`、`plan.md`、`handoff.md`（已停用）、协作线程均为视图，冲突时以本文件为准。

> 2026-11-27 D-2 归档：旧路线图、GOV-COST-01、collab-gates、pair/线程相关历史与已被取代的 11-23/11-24 条目已移至 `docs/review-tracking-archive.md`；主文件不再重复。只移动，不改内容；不重排。

Source: 2026-11-20 handoff plus follow-up implementation. `done` means the code
and the stated verification exist; `partial` means a safe subset shipped and a
named gap remains. This file was rewritten after a 2026-11-21 audit because the
old table still described P2#10 as rejected and Phase 7 as not started.

### 2026-11-29 审查裁决: PAY-OPS-MANUAL-02 - R3 代码审查第 2/2 轮 SCOPED-PASS（B-1…B-3 关闭；ADR errata 1.1 carrier-first）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ops-impl-01`（独立 subagent，未参与写作）; 级别: 实现变更; 阶段: 代码; base..head: `f9e6edb..4206c27`
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` v1.13（approved）；`docs/adr/0007-amd1-addendum-ops-manual.md` 1.0 + **errata 1.1（carrier-first；人类批准方向，最终批准待本轮 PASS/合入）**；声称受影响: SPEC-0001 AC-27/27A（仍 AC-REF；不声称 AC-VERIFIED）
- 结论: SCOPED-PASS; 范围: 第 1 轮 B-1…B-3 + diff + 受影响相邻模型（release/abandon/re-arm/admission/batch/task）；未覆盖: 全量 Spec/AC-VERIFIED、Release、其他 Spec/模块、跨服务 AfterSales 运行时（N-2 known limitation）
- 取代: 2026-11-29 第 1 轮 FAIL 的 B-1…B-3（已关闭）；不取代 SPEC/ADR 批准
- 阻断项: 无（本范围）；N-2 ordinary release 跨服务 task 校验 known limitation 保持（owner lead/expiry 2026-12-31；ADR §1；影响 AC-62 ②/INV-45）；N-1 plan.md 模型行未随本轮 diff 修正（非阻断，合入前修）
- AC 位移: 无（AC-62/69/71 仍 有引用；§15.1 证据/审查者已更新；SPEC-0001 AC-27/27A 仍 AC-REF；未写 verified）
- 风险层/模型/轮次: R3; 模型: 变更切片+相邻; 轮次: 2/2（reviewer 计数）; 升级: 无; 未决: 无（N-2 known limitation；N-1 非阻断注记）
- 验证: HEAD `4206c27`；focused `TestAC62|TestAC71|TestReleaseCommitment` PASS（17.0s）；order `-race -p 1` PASS（307.4s）；drill PASS 79/0（HEAD log `/tmp/drill-review-r2.log`）；`git diff --check f9e6edb 4206c27` exit 0；独立 oracle = AC/ADR 后置条件 + drill + 独立 SQL（B-2/B-3 守卫 0 rows；B-1 carrier-first drill 断言 admission 不变）；ADR errata 生效条件满足，待人类最终批准/合入

### 2026-11-29 审查裁决: PAY-OPS-MANUAL-02 - R3 代码审查第 1 轮 FAIL（abandon 后 re-arm 守卫未覆盖 ordinary admission / ① 终止 / 多组 batch；设计缺口）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ops-impl-01`（独立 subagent，未参与写作）; 级别: 实现变更; 阶段: 代码; base..head: `a73f240..f9e6edb`
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` v1.13（approved）；`docs/adr/0007-amd1-addendum-ops-manual.md` 1.0（ACCEPTED）；声称受影响: SPEC-0001 AC-27/27A（仍 AC-REF；本 change 不声称 AC-VERIFIED）
- 结论: FAIL; 范围: HEAD `f9e6edb` 的 `internal/services/order/refund_commitment_release.go` release guard、`docs/ops.md` re-arm guard、`scripts/drill-ops-replay.sh` D7b、`ac62_*`/`ac71_*` 测试、plan/evidence；未覆盖: 全量 Spec/Release、`AC-27-LIVE-01`、跨服务 AfterSales task 校验
- 取代: 无
- 阻断项: **B-1（设计缺口）** ordinary task `FAILED_PERMANENT` 后 admission CAS 仍可 re-arm（ADR §3 step 2 在 step 3 之前；`docs/ops.md:1070-1088`；drill 只跑 task CAS；复现 admission CAS RowsAffected=1）；**B-2** TCC app `REJECTED/CANCELLED`（AC-62 ① 终止路径）未被 re-arm guard 拦截（仅检查 `FAILED_PERMANENT`）；**B-3** 多组 TCC batch 的 batch CAS 仅按单个 `refund_id` 校验，另一组 `FAILED_PERMANENT` 时仍可 CAS（ADR §3.7 要求 `refund_id`/`batch_id`）；待办: 回 Spec/ADR 修 ADR §3 顺序 + runbook guard + drill 全序列，重跑失败项+diff+相邻模型
- AC 位移: 无（AC-62/69/71 仍有引用；未写 verified；SPEC-0001 AC-27/27A 仍 AC-REF）
- 风险层/模型/轮次: R3; 模型: 全模型（变更+相邻）; 轮次: 1/2（reviewer 计数）; 升级: 无; 未决: B-1/B-2/B-3
- 验证: HEAD `f9e6edb`；targeted tests PASS（12.2s）；order `-race -p 1` PASS（243s）；drill PASS（69/0，`/tmp/drill-review.log` HEAD 行 `f9e6edb`）；`git diff --check` exit 0；独立 oracle = AC/ADR 后置条件 + drill 快照 + 独立 SQL 复现（B-1 ordinary admission CAS=1；B-2 REJECTED admission CAS=1；B-3 多组 batch CAS=1→ADMITTING）；证据原文仍写“base + 工作树”，由本次 HEAD 复跑绑定

### 2026-11-29 人类批准: GOV-REVIEW-TIERS-01 - 宪法/AGENTS v4.0.0 + review-task v1.2（R0–R3 分层审查）

- Actor / Reviewed-by: `lead`（记录人类批准）/ `reviewer-gov-review-tiers-01`（R3 第 2/2 轮 SCOPED-PASS，`0c13a75`/`8d1992b`/`059b51c`；N-1…N-6 后仅摘要/白名单修正，最终字节 `c8df612`/`cc90b7e`/`e53a6c4`）
- 级别: 治理变更; 阶段: Spec; base..head: `7c44376..工作树`（最终字节 `c8df612`/`cc90b7e`/`e53a6c4`；提交只加批准元数据/台账，规范正文不变）
- Spec 和 ADR: 无（治理变更）；`.specify/memory/constitution.md` v4.0.0、`AGENTS.md` v4.0.0、`.specify/memory/review-task.md` v1.2
- 结论: 批准（治理变更；SCOPED-PASS + 人类批准）；范围: R0–R3 分层、白名单、轮次上限、模型表/自检、已知限制、风险层升级、R0 批准点；未覆盖: 三文件无关句全量重审、未改宪法 1–5/7/8/14–17、其他 Spec/ADR、代码/测试、台账；release_status: NOT RELEASE
- 取代: 2026-11-29 第 1 轮 FAIL 的 B-1…B-6（已关闭）；v3.2.0 审查规则由本 change 取代（自本批准生效）；不取代 GOV-TIERING-01 的其他批准
- 阻断项: 无; 待办: 观察期 2 个 change 按人类决定指标（R0/R1 ≤1、R2/R3 ≤2、送审前自检捕获率、PASS 后逃逸率、误报阻断率、R3 未决清零）；不达标回滚 v3.2.0；B-1…B-6 已闭
- AC 位移: 无（治理变更；未改任何 Spec AC/§15/§17）
- 验证: 2026-11-29；最终字节 `c8df612`/`cc90b7e`/`e53a6c4`；`git diff --check` exit 0；静态审查、未跑测试（无代码 delta，不声称测试通过）
- 风险层/模型/轮次: R3（治理流程/状态机）；模型: 全模型（变更+相邻）；轮次: 2/2；升级: 无；未决: 无（B-1…B-6 关闭，N-1…N-6 已收口/记录）

### 2026-11-29 审查裁决: GOV-REVIEW-TIERS-01 - R0–R3 分层审查（R3 第 2/2 轮；SCOPED-PASS，本范围）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-gov-review-tiers-01`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `7c44376..工作树`（被审 宪法 blob `0c13a75`、AGENTS `8d1992b`、review-task `059b51c`；SCOPED-PASS 后按 N-1/N-2/N-3/N-6 仅修摘要/白名单/悬空引用，规范模型未变，最终字节 `c8df612`/`cc90b7e`/`e53a6c4`）
- Spec 和 ADR: 无（治理变更）；`.specify/memory/constitution.md` v4.0.0、`AGENTS.md` v4.0.0、`.specify/memory/review-task.md` v1.2
- 分档: R3（治理流程/状态机；reviewer 同意）；模型: 全模型（变更+相邻）；轮次: 2/2；未决: 无（B-1…B-6 关闭；N-1…N-6 非阻断已收口/记录）
- 结论: SCOPED-PASS（本范围；只复跑 B-1…B-6 + diff + 相邻模型；不是全量 PASS/批准/Release）；范围: B-1…B-6 关闭、相邻状态（R0 治理/非治理、R1→R2/R3、R2→R3 升级、R3 known limitation/未决、delta-only、2-FAIL/冻结）、diff；未覆盖: 三文件无关句全量重审、未改宪法 1–5/7/8/14–17、其他 Spec/ADR、代码/测试、台账；release_status: NOT RELEASE
- 取代: 2026-11-29 第 1 轮 FAIL 的 B-1…B-6（已关闭）；不取代 GOV-TIERING-01 的批准
- 阻断项: 无（本范围）；N-1…N-6 非阻断注记（R0 白名单摘要、R0 known limitation 字段、R1 白名单措辞、指标 baseline、台账字段、§2.1 悬空引用）已按建议收口或记录
- 待办: 人类批准 v4.0.0；批准后提交；观察期 2 个 change 按人类决定指标；B-1…B-6 已闭，不触发 2-FAIL 重置
- AC 位移: 无（治理变更；未改任何 Spec AC/§15/§17）
- 验证: base `7c44376`；被审 blobs `0c13a75`/`8d1992b`/`059b51c`；`git diff --check` exit 0；`git diff --stat` 4 files（含台账，不在被审三文件）；静态审查、未跑测试（无代码 delta，不声称测试通过）；独立 oracle = base/HEAD 字节与已批准 v3.2.0 文本
- 受影响 INV / baseline_impact: 无业务 INV；治理状态机变更（R0–R3/轮次/升级/判定/证据/批准点）；baseline 由人类批准确定；不构成 Release

### 2026-11-29 人类决定: GOV-REVIEW-TIERS-01 - R0–R3 分层审查直接落地（观察期 2 个 change）

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 结论: 按宪法 18 书面决定**直接落地**（不先试点）；观察期 2 个 change / 2 周；目标/指标/停止/回滚如下。
- 目标: 治理/文档类不再 6–7 轮；高危严格但有界；自检前移，避免“只修一句、下一轮又冒一处”。
- 指标: ①R0/R1 轮次 ≤1、R2/R3 ≤2；②送审前自检捕获率（作者抓到的模型矛盾/总矛盾）上升；③PASS 后逃逸率下降；④误报阻断率（nit/风格被当 blocker）≈0；⑤R3 未决问题清零。
- Baseline/口径/owner: R0 治理文本 6–7 轮（GOV-TIERING-01 先例）、R2/R3 2–3 轮（PAY-OPS-MANUAL-02 B-3 3 轮）；②③④ 以观察期前 2 个 change 的实测为 baseline（首测记录，观察期结束对比）；measurement = 台账轮次/送审前自检记录/误报阻断记录；owner = lead；观察期结束由 human 复盘。
- 风险层/模型/轮次: R3（治理流程/状态机）；模型: 全模型（变更+相邻）；轮次: 2/2（第 1 轮 FAIL、第 2 轮 SCOPED-PASS）；升级: 无；未决: 无（B-1…B-6 关闭，N-1…N-6 非阻断已收口）。
- 停止/回滚: 若 R0/R1 >1 轮、R2/R3 >2 轮、或误报阻断率显著上升，回滚到 v3.2.0 审查规则；回滚由作者起草、审查者确认、人类批准；观察期结束由人类复盘决定保留/调整。
- 范围: 宪法 6/7/9/10/11/12/13/18/19/20、AGENTS §1/§2/§2.1/§3/§4/§5/§6、review-task §1–§8；不改 AC/业务行为/代码。
- 待办: 独立审查（R3）→ 人类批准 → 提交；观察期指标记台账。
- 取代: 不取代 GOV-TIERING-01 的批准；v3.2.0 审查规则由本 change 取代（批准后生效）。
- AC 位移: 无（治理变更；未改任何 Spec AC）。

### 2026-11-29 人类批准: PAY-OPS-MANUAL-02 - SPEC-0002 v1.13 + SPEC-0001 v1.7 + ops-manual ADR

- Actor / Reviewed-by: `lead`（记录人类批准）/ `reviewer-pay-ops-manual-02`（B-1…B-4 闭环，PASS，`638901b`/`9d2001e`/`0f97e2a`）
- 级别: 契约变更; 阶段: Spec; base..head: `b6703e7..工作树`（被批准规范正文：ADR `638901b`、0001 `9d2001e`、0002 `0f97e2a`；批准提交只加 YAML/§14/ADR Status/README 元数据 + 0002 头部位置/范围/版本描述修正，规范正文不变）
- Spec 和 ADR: SPEC-0002 v1.13（approved）；SPEC-0001 v1.7（historical MINOR，approved）；ADR `0007-amd1-addendum-ops-manual.md` 1.0（ACCEPTED）；Addendum 0.6 的终态②单步行由本 ADR §9 取代
- 结论: 批准（两步模型 + 终态①/②）；范围: 0002 AC-62/S20/§5.7/§5.10/AC-69/71 子句/§11/§12/§13；0001 §16.2 终态②；ADR 全篇；未覆盖: 代码/测试/运行时、AC-VERIFIED、Release、`AC-27-LIVE-01`；release_status: NOT RELEASE
- 取代: 本 change 的 FAIL 记录（第 1 轮、第 2 轮 B-3 残余）与 PASS 前的草案状态；不取代 2026-11-27 ruling 6、2026-11-28 AC-27A SCOPED-PASS
- 阻断项: 无; 待办: ①提交（spec + README + ADR + 台账）；②实现/证据阶段补 AC-62/69/71 的 `TestAC*`/drill（abandon 后 re-arm 拒绝、两步顺序）后才能升“已验证”；③`AC-27-NOWB-01` 终态② 的 drill evidence 待批准后跑；④`AC-27-LIVE-01` 另立；⑤AC-27/27A 仍 AC-REF；0001 §16.3 四项仍开；PAY-SETTLE T5 仍冻结
- AC 位移: AC-62/69/71 有引用 -> 有引用（无位移）；AC-27/27A 有引用 -> 有引用；§15.2 无位移
- 验证: 2026-11-29；批准规范字节 `638901b`/`9d2001e`/`0f97e2a`；`git diff --check` exit 0；YAML 解析 approved/historical；未跑测试（Spec 阶段、无代码 delta）
- 注记: ① 0002 头部位置/范围/版本在 PASS 后仅作描述修正（“不改其他 AC” → 实际含 AC-69/71 子句），规范正文未变；② 审查者非阻断注记（ADR §4.3 摘要、§5.10 表头、AC-72:507、drill D7b、runbook doc errata、0.6 M-3）留待实现/文档阶段。

### 2026-11-29 审查裁决: PAY-OPS-MANUAL-02 - NOWB abandon/release 两步（B-3 复跑；PASS，本范围）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ops-manual-02`（独立 subagent，未参与写作）; 级别: 契约变更; 阶段: Spec; base..head: `b6703e7..工作树`（被审 ADR blob `638901b`、0001 blob `9d2001e`、0002 规范正文 blob `0f97e2a`；§15.1 AC-62/69/71 仍“有引用”）
- Spec 和 ADR: SPEC-0002 v1.13 draft；SPEC-0001 v1.7 draft；ADR DRAFT 1.0；Addendum 0.6；runbook `OPS-RUNBOOK-01`
- 分档: 高风险
- 结论: PASS（本范围；B-1/B-2/B-3/B-4 均关闭；只表示 Spec 审查范围通过，不是批准/Release/实现依据）；范围: B-3 复跑 + diff；未覆盖: 未改部分、代码/测试/运行时、ADR-0007 全文、runbook 全文、合并/Release；release_status: NOT RELEASE
- 取代: 2026-11-29 B-3 第 2 轮 FAIL 的 B-3（已关闭）；不取代 B-1/B-2/B-4 的关闭结论；不取代人类 2026-11-29“新子问题”决定
- 阻断项: 无（本范围）。B-3 关闭证据：`spec:335` 改为“permit 原值 + 申请原终止记录（`REJECTED/CANCELLED` 或 `FAILED_PERMANENT`）”；`spec:331` ② 按 ①/② 分开；ADR §4.2 唯一前置改为 `FAILED_PERMANENT`/② 路径、① 明确“申请 `REJECTED/CANCELLED`、admission 仍 `REVIEW_REQUIRED`（release 不改）”；ADR §4.3 删除“admission 不是 `REVIEW_REQUIRED`”；§5.10 图 release 分 ①/② 两条；§9 errata 不再写“AC-62 已验证”。
- 非阻断注记: ① ADR:81 的 ① 括号是摘要式表述，按 §4.2 执行（① 误用会被 `USER_WITHDRAW`/`BUSINESS_REJECT` 校验拒绝）；② 0002 头部“位置/范围”仍写“不改其他 AC”，但 B-4 已改 AC-69/71——审批/台账按实际 diff 记录（作者在本轮后修描述，见批准条）；③ §5.10 分界表“是否收敛/可继续”列仍含 abandon，结论 `:700` 已三分，表头可后续统一；④ drill D7b 未实际断言 abandon 后 re-arm 被拒（脚本不在本 diff；实现/演练前补）；⑤ `ops.md:903-905` 待 doc errata；⑥ AC-72:507“复核终局”未区分 abandon 与 PRE/POST；⑦ 0.6 §1.3/M-3 由 §9 errata 收敛；⑧ AC-62/69/71 保持“有引用”，新子句无执行证据。
- 待办: 人类批准 SPEC-0002 v1.13 + SPEC-0001 v1.7 + ADR Addendum；批准后同步 README（1.6→1.7、1.12→1.13）、YAML 元数据、§14/ADR Status，提交；实现/证据阶段按 §9 补 `TestAC*`/drill 后才能升“已验证”；AC 状态由审查者写，作者不自标。
- AC 位移: SPEC-0002 **AC-62/AC-69/AC-71 有引用 -> 有引用**（无位移；B-3 修复不新增执行证据；§15.1 由审查者更新）；SPEC-0001 **AC-27/AC-27A 有引用 -> 有引用**（无位移）；§15.2 无位移；其余 AC 无位移。
- 验证: 2026-11-29，base `b6703e7`；`git hash-object` = `638901b`/`9d2001e`/`0f97e2a`；`git diff --check` exit 0；`git diff --stat` 4 files（含台账记录，不在本轮对象）；独立 oracle = 实际字节、S20/AC-69、ADR §0/§4、台账人类决定；未跑测试（Spec 阶段、无代码 delta，不声称测试通过）。
- 受影响 INV / baseline_impact: 无 INV 正文变化；B-3 关闭后 INV-45 与 S20/AC-69 的释放路径一致；无代码/schema/迁移；baseline 为 SPEC-0002 v1.13 + SPEC-0001 v1.7 + ADR DRAFT 1.0 + runbook，**Spec baseline 可接受**（B-1..B-4 关闭）；不构成 Release。

### 2026-11-29 人类决定: PAY-OPS-MANUAL-02 - B-3 ① 后置条件分类为“新子问题”，允许定点修

- Actor / Reviewed-by: `lead`（记录人类决定）/ `human`（2026-11-29）
- 结论: 分类：**新子问题**（AC-62 v1.11 既有后置条件缺口：① `REJECTED/CANCELLED` 释放路径被 `spec:335` 写成“申请 `FAILED_PERMANENT` 记录”）；不按 B-3 同一问题第 2 次 FAIL 重置；允许**定点修** ①/② 后置条件并只复跑 **B-3 + diff**。B-3 闭前不得批准/进入实现。
- 待办: ①AC-62 通用释放后置条件改为“保持申请原终止记录（`REJECTED/CANCELLED` 或 `FAILED_PERMANENT`）”；②AC-62 ②/ADR §4.2 明确 ① 路径保持 `REJECTED/CANCELLED`、② 路径保持 `FAILED_PERMANENT`；③ADR §4.3/§7/§9 的术语与 AC-62 状态注记同步；④复跑 B-3 + diff。
- 取代: 不取代第 2 轮 FAIL 的 B-1/B-2/B-4 关闭结论；不改变 AC-62/69/71 的“有引用”状态。

### 2026-11-29 审查裁决: PAY-OPS-MANUAL-02 - NOWB abandon/release 两步（B-1…B-4 复跑；第 2 轮 FAIL，B-3 残余）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ops-manual-02`（独立 subagent，未参与写作）; 级别: 契约变更; 阶段: Spec; base..head: `b6703e7..工作树`（被审 ADR blob `70afb28`、0001 blob `9d2001e`、0002 规范正文 blob `e9c7089`；审查者更新 §15.1 后 0002 blob `f0584cc`）
- Spec 和 ADR: SPEC-0002 v1.13 draft；SPEC-0001 v1.7 draft；ADR DRAFT 1.0；Addendum 0.6；runbook `OPS-RUNBOOK-01`
- 分档: 高风险
- 结论: FAIL（只复跑 B-1…B-4 + diff）；范围: B-1/B-2/B-3/B-4 及 diff；未覆盖: 未改部分、代码/测试/运行时、ADR-0007 全文、runbook 全文、合并/Release；release_status: NOT RELEASE
- 复跑: **B-1 CLOSED**（0.6 §8.2/§8.3 单步映射批准后由 ADR §4 两步取代；0.6 其余继续有效；0.6 §1.3/M-3 release 状态 errata）；**B-2 CLOSED**（admission 收敛只走 re-arm；abandon 不收敛，保持 REVIEW；release 只处理额度）；**B-4 CLOSED**（abandon 后禁止 re-arm；续办 Step 2 + 新 `refund_id`；D7/D11 期望补断言；AC-69/71/S20/0001 同步）；**B-3 部分关闭**：独立释放/未 abandon 释放已关闭（ADR §4.2 唯一前置），**残余**：AC-62 ② 的 ① `REJECTED/CANCELLED` 路径与 AC-62 通用释放后置条件 `spec:335`“保持申请 `FAILED_PERMANENT` 记录”冲突——① 的申请是 `REJECTED/CANCELLED`（`refund_commitment_release.go:248-266` 校验），不会变 `FAILED_PERMANENT`。同一句“不得在 abandon 前释放”紧接 ① 分支，AC 文本未把 ①/② 后置条件分开。
- 2-FAIL: 本轮为 B-3 的第 2 次 FAIL（第 1 轮 B-3 前置/触发不唯一；第 2 轮 ① 后置条件冲突）。按宪法 20/AGENTS §2，高风险契约同一问题 2 次 FAIL 必须停止/分类/重置，不得第三版局部补丁；分类（契约缺口/设计问题/证据不足/环境）与重置方式待人类裁决。审查者同时指出：若人类认定 ① 后置条件是**新的子问题**（非同一 B-3），则允许定点修复并只复跑 B-3 + diff。
- 非阻断注记: ① ADR:135“不改变 AC-62 release”与 §4.2 新前置口径宜改“release 的额度/许可/组语义不变，REVIEW 路径前置由两步模型定义”；② ADR:137“AC-62 已验证”与 §15.1 已“有引用”不一致，只应指 release 子行为；③ ADR:81“AC-62 ① 的 REJECTED/CANCELLED，不适用于 REVIEW_REQUIRED”术语歧义（admission vs application）；④ §5.10 图/表 release 转移只写 `FAILED_PERMANENT`，未画 ①；表的“是否收敛/可继续”仍列 abandon；⑤ AC-72:507“复核终局”未区分 abandon 与 PRE/POST 收敛；⑥ drill D7b 未实际尝试 re-arm 并断言拒绝（脚本不在本 diff）；⑦ 0.6 M-3 与 runbook `ops.md:903-905` 待 doc errata；⑧ README 1.6→1.7/1.12→1.13 待批准后登记。
- 待办: 人类按 2-FAIL 分类/重置；不修第三版局部补丁；AC-62/69/71 已由审查者置“有引用”，作者不得自标；B-3 未闭前不得批准/进入实现。
- AC 位移: **SPEC-0002 AC-62 已验证 -> 有引用**（reviewer 更新 §15.1；Step 1/两步顺序无执行证据）；**AC-69 已验证 -> 有引用**（“abandon 后禁止 re-arm”子句无负例证据）；**AC-71 已验证 -> 有引用**（“仅 abandon 前 re-arm”无负例证据）；SPEC-0001 AC-27/AC-27A 有引用不变；§15.2 无位移；其余 AC 无位移。
- 验证: 2026-11-29，base `b6703e7`；`git hash-object` = `70afb28`/`9d2001e`/`e9c7089`（§15.1 后 `f0584cc`）；`git diff --check` exit 0；`git diff --stat` 4 files（含台账首轮记录，不在本轮对象）；独立 oracle = 实际字节、0.6/runbook、`refund_commitment_release.go:248-266`、台账 reset；未跑测试（Spec 阶段、无代码 delta）。
- 受影响 INV / baseline_impact: 无 INV 正文变化；B-3 残余触 INV-45（release 触发/承诺释放纪律）与 AC-62；B-1/B-2/B-4 已闭；baseline 仍不可接受（①/② 后置条件不唯一）；release_status NOT RELEASE。

### 2026-11-29 审查裁决: PAY-OPS-MANUAL-02 - NOWB abandon/release 两步（Spec 阶段；第 1 轮 FAIL）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-pay-ops-manual-02`（独立 subagent，未参与写作）; 级别: 契约变更; 阶段: Spec; base..head: `b6703e7..工作树`（被审字节 `specs/0002-payment-settlement-admission/spec.md` blob `ba7297a`、`specs/0001-fulfillment-quantity-split/spec.md` blob `8e74b2c`、`docs/adr/0007-amd1-addendum-ops-manual.md` blob `8665bb1`；工作树仅这三个 `M`）
- Spec 和 ADR: SPEC-0002 v1.13 draft；SPEC-0001 v1.7 draft；ADR `0007-amd1-addendum-ops-manual.md` DRAFT 1.0；交叉 Addendum 0.6（ACCEPTED）、runbook `OPS-RUNBOOK-01`、台账 2026-11-28 reset
- 分档: 高风险（作者声明；Spec/ADR 不得文档类；审查者同意）
- 结论: FAIL; 范围: 三份被审字节的完整 delta，交叉 SPEC-0001/0002 的 AC/INV/S20/§15/§16.2、ADR-0007 Rev 2.3、Addendum 0.6、runbook、reset 决定与 TCC 驱动代码事实；未覆盖: 代码/测试/运行时（Spec 阶段；仅静态事实）、ADR-0007 Rev 2.3 全文、runbook 全文、合并/Release；release_status: NOT RELEASE
- 阻断项: **B-1 与 Addendum 0.6 的“人工放弃→RELEASED”单步映射冲突**：新 ADR 称 0.6 继续有效，但 0.6 §8.2/§8.3（`0.6:602/620`）仍把 `REVIEW_REQUIRED` 的“人工放弃（AC-62 授权释放）”直接映射为“保留 REVIEW + 承诺 RELEASED + 申请 FAILED_PERMANENT”；v1.13 两步则 Step 1 不释放、Step 2 才释放。新 ADR 的“取代”只列 DRAFT 0.1/WITHDRAWN，未取代/errata 0.6 该行；同一输入两个结果（释放 vs 不释放），违反宪法 3（已批准 ADR 不得静默改写；要变就升版/新 ADR 取代并重新批准）。**B-2 把 abandon 说成 admission 的收敛路径**：`spec:918`/`ADR:22` 写“admission 的收敛只能走 re-arm 或 abandon”，但同一 Spec/ADR 明确 abandon 后 admission 仍 `REVIEW_REQUIRED/PENDING_REMOTE`（`spec:104/331/678`、`ADR:64`）；AC-69（`spec:453/459/461`）/INV-51 规定 REVIEW 非准入结果、不参与关闭；abandon 不收敛 admission，措辞错误。**B-3 Step 2 释放前置/触发未唯一**：`ADR:71` 写“只在 abandon 之后（或独立触发）”；独立触发时申请仍 PENDING，违反 `spec:335/343/679` 的“释放后申请 FAILED_PERMANENT”与 AC-62 两类触发（`spec:343`/INV-45）；runbook `ops.md:903-905` 亦未要求先 abandon；ADR 同句自相矛盾。**B-4 TCC abandon 后 re-arm 不可达/互斥未定义**：`ADR:63` 把 TCC `refund_applications.state` 置 `FAILED_PERMANENT`；`ADR:52` re-arm 只校验 admission/batch/task，不复位 application；`tcc_settlement.go:793-840` 对非 PENDING/PROCESSING 返回 not resumable（`tcc_admission.go:158` 注明 FAILED_PERMANENT human-owned）；按 ADR re-arm 后 batch `ADMITTING`、admission `PENDING_REMOTE`，app 仍 FAILED，TCC 卡死。ADR 未规定 abandon 后是否允许 re-arm / app 复位或拒绝；D7/D11 只演练 abandon。需 Spec/ADR 裁决（AC-69/AC-71/INV-42/51），不得实现补丁吸收。
- 非阻断注记: ① SPEC-0001 v1.7 YAML `status: historical`/`approved_by: Director（v1.7 待批准）`/`approved_at: 2026-11-28` 与表头/§13 “v1.7 draft 待批准”不一致；批准前不得表现为已批准。② `spec:898` v1.11 §11 第 2 条仍写单步“人工放弃→AC-62 授权释放”，v1.13 块未明确取代。③ AC-69:465/§5.10:700 把 abandon 写成收敛/继续路径；措辞需对齐。④ ADR:67“§5/§6”悬空引用；ADR:110 INV-44 描述不准；ADR:77 的“AC-62 人工放弃/释放=Step 2”与新 AC-62 伞形概念不一致。⑤ AC-72 backlog 未区分“未处置”与“已处置但负债未清”，abandon 项可能永久触发日报阻断。⑥ ADR §4.1 TCC abandon CAS 未要求 `RowsAffected=1`。⑦ SPEC-0002:26/30 的“位置/范围”未含 §2 S20/§5.10 条目/表。⑧ 0.6 §1.3/M-3 的 release 未实现状态注记与 HEAD 的 release 实现/验证冲突，0.6“全部继续有效”需收敛。⑨ SPEC-0001 v1.7 批准后的 README 登记计划未写。
- 待办: 作者一次修 B-1..B-4（B-1 明确 0.6 该行的取代/errata 与权威；B-2 把 abandon 从 admission 收敛句中移除；B-3 定义 Step 2 唯一前置/触发；B-4 定义 abandon/re-arm 互斥或 TCC app 复位/拒绝）；修后只复跑 B-1..B-4 + diff；AC-62 的 §15.1 状态由审查者更新为“有引用”，作者不得自标；B-1..B-4 未闭前不得批准/进入实现；若修复后再次 FAIL，按宪法 20 交人类分类，不得第三版局部补丁。
- AC 位移: **SPEC-0002 AC-62 已验证 -> 有引用**（既有证据只覆盖 Step 2 release；新增 Step 1 abandon/两步顺序无执行证据；§15.1 由审查者更新）；SPEC-0001 **AC-27 有引用 -> 有引用**（无位移；§16.2 终态②仍无执行证据）；SPEC-0001 **AC-27A 有引用 -> 有引用**（无位移）；SPEC-0002 §15.2 的 AC-27/27A 行无位移；其余 AC 无位移。
- 验证: 2026-11-29，base `b6703e7`；`git hash-object` = `ba7297a`/`8e74b2c`/`8665bb1`；sha256 `315a8a35…`/`926b9c59…`/`9c0745c5…`；`git diff --stat` 3 files +155/−163；`git diff --check` exit 0；逐行核对 spec `:104/331/335/343/453/459/461/463/465/487/678/679/700/898/918/939`、0001 `:4-8/645/868`、ADR `:22/52/63/64/66/67/71/77/110/131`、0.6 `:602/620/650`、ops.md `:903-905`、`tcc_settlement.go:711/793-840`、`tcc_admission.go:158`；未跑测试（Spec 阶段，无代码 delta，不声称测试通过）；独立 oracle = base/head 字节、0.6/runbook、代码事实、reset 决定。
- 受影响 INV / baseline_impact: 无 INV 正文变化；B-3 违反 INV-45；B-2/B-4 违反 INV-51；B-4 触 INV-42 与 AC-69/AC-71。baseline: 三份 Markdown，无代码/schema/迁移；影响 AC-62 语义/验收状态；AC-27/27A 状态不变；B-1/B-3 使 release/abandon 权威与触发不唯一，B-4 使 TCC `MANUAL_HOLD→ADMITTING` re-arm 不可达，baseline 不可接受；release_status NOT RELEASE。

### 2026-11-29 人类批准: SPEC-0002-REF-SYNC-01 - SPEC-0002 v1.12 引用同步（0001 v1.6 / Addendum 0.6）

- Actor / Reviewed-by: `lead`（作者，记录人类批准）/ `reviewer-spec0002-refsync`（B-1 复跑 PASS，`5db2f97`）; 级别: 契约变更; 阶段: Spec; base..head: `1392246..工作树`（被批准字节 `specs/0002-payment-settlement-admission/spec.md` blob `5db2f97`/sha256 `f81f0df5…`；批准提交只加 `status/approved_by/approved_at`/标题/§13/§14 元数据，规范正文不变）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` v1.12（approved）；SPEC-0001 v1.6（`f1f7af1`；historical `dee75b0`）；`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.6（C-5 ACCEPTED）
- 结论: 批准（引用同步）；范围: 只批准 v1.12 的 0001 v1.6 / Addendum 0.6 引用同步与两个同步债的关闭；不改 0002 的 AC/INV/行为/§15 表；release_status: NOT RELEASE
- 取代: 2026-11-29 SPEC-0002-REF-SYNC-01 首轮 FAIL（B-1 已由 PASS 关闭）；不取代 ruling 6/AC-27A SCOPED-PASS
- 阻断项: 无; 待办: ①提交 v1.12（spec + README + 台账）；②0001 §16.2 的 `SPEC-0002-REF-SYNC-01` 行由台账记关闭（0001 文本不改）；③`AC-27-NOWB-01` 终态②/`AC-27-LIVE-01` 重放、`AC-50-FIX-01`、`AC-27A-STATE-01` 仍开；AC-27/27A 仍 AC-REF；④PAY-SETTLE T5 仍冻结
- AC 位移: 无（未改 AC/§15 表；AC-27/27A 有引用不变；两个同步债不是 AC）
- 验证: 2026-11-29；被批准字节 blob `5db2f97`/sha256 `f81f0df5…`；`git diff --check` exit 0；批准元数据提交后以提交字节为准；未跑测试（纯 Spec 引用同步，不声称测试通过）

### 2026-11-29 审查裁决: SPEC-0002-REF-SYNC-01 - SPEC-0002 v1.12 引用同步（B-1 复跑；PASS，本范围）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-spec0002-refsync`（独立 subagent，未参与写作）; 级别: 契约变更; 阶段: Spec; base..head: `1392246..工作树`（被审字节 `specs/0002-payment-settlement-admission/spec.md` blob `5db2f97`/sha256 `f81f0df5…`；工作树另含 `M docs/review-tracking.md`，不在本审查对象）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` v1.12 draft；`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.6 ACCEPTED；SPEC-0001 v1.6（`f1f7af1`；historical `dee75b0`）
- 分档: 高风险（按 AGENTS §3 / review-task §3 类型边界；首轮“文档类”声明无效，已记录在首轮 FAIL）
- 结论: PASS（本范围；只表示首轮 B-1 已修复且 diff 无新增 blocking，不是 Spec 全量验收/批准/Release/实现依据）；范围: 只复跑 B-1 + `1392246..工作树` 的完整 v1.12 delta，核对 SPEC-0001 v1.6 AC-27/AC-27A/§16.2/§16.3/§16.5、Addendum 0.6 头部、`specs/README.md`、台账 ruling 6；未覆盖: 代码/测试/运行时（Spec 阶段不要求）、ADR-0007 与 Addendum 0.6 全文（只核头部/errata 摘要）、0002 的 AC/INV 正文（本 diff 未改）、`docs/review-tracking.md` 工作树改动（不在对象）、`docs/ops.md` 正文、合并/Release；release_status: NOT RELEASE
- 取代: 2026-11-29 对 SPEC-0002-REF-SYNC-01 的首轮 FAIL 的 B-1（已关闭）；不取代 2026-11-27 ruling 6 与 2026-11-28 AC-27A SCOPED-PASS 的 AC 状态；不取代首轮 FAIL 条目中 B-1 以外的文字
- 阻断项: 无（本范围）；B-1 CLOSED：`:29` 依据已改 0.6；`:898` 明确“v1.11 批准时为 0.5；v1.12 起以 0.6 errata 为准”；`:900` 实现批准点同步；`:910` 取代清单覆盖第 3 条版本时点；`:911` 改为“0.5→0.6 在本版同步”并列 0.6 errata 的 Tx2 CAS 等约束；0.5 只作 v1.11 历史时点，二者不再并列。非阻断注记: ① `:909`“AC-27/27A 仍按 ruling 6 = AC-REF”引用不精确（ruling 6 字面只裁 AC-27；AC-27A 依据 §15.2:1112 与 2026-11-28 复核），当前状态正确；② `:909`“AC-50-FIX-01/AC-27-NOWB-01/AC-27-LIVE-01 终态①/②”为概括（仅 AC-27-NOWB-01 有①②），AC-27A-STATE-01 已单独写准；③ `:911` `docs/ops.md:941-1210` 行号含下一节，已声明不在本版；均不要求本轮修。
- 待办: 人类批准 v1.12；批准后更新 `specs/README.md`（1.12 approved）、YAML `status/approved_by/approved_at`、§14 批准记录；关闭 `SPEC-0002-REF-SYNC-01`/`AC50-OUTCOME-SPEC-SYNC` 待批准后生效；仍不得据本版声称 AC-VERIFIED/Release；0001 §16.3 四项仍开，AC-27/27A 仍 AC-REF。
- AC 位移: SPEC-0001 **AC-27 有引用 -> 有引用**（无位移；当前值 SPEC-0002 §15.2:1112）；SPEC-0001 **AC-27A 有引用 -> 有引用**（无位移；同 §15.2 行）；SPEC-0002 **§15.1/§15.2 表无状态位移**（只改 §15.2 注）；两个同步债不是 AC，本 PASS 不改 AC 状态，最终关闭待人类批准。
- 验证: 2026-11-29，base `1392246`；`git status --porcelain` = `M docs/review-tracking.md`、`M specs/0002-payment-settlement-admission/spec.md`；`git hash-object` = `5db2f97…`；`shasum -a 256` = `f81f0df5…`；`git diff --stat 1392246 -- specs/...` = 1 file +25/−17；`git diff --check` exit 0；逐行核对 `:29/:898/:900/:910/:911`、Addendum 0.6 `:1-8`、0001 v1.6 `:592-645`/`:862-888`/`:890-900`、`specs/README.md:8`、台账 ruling 6；未跑测试（Spec 阶段纯文档，不声称测试通过）；独立 oracle: 上述实际文本/字节；非作者自述。
- 受影响 INV / baseline_impact: 无 INV 变化（0002 INV-30…52、baseline INV-01…16 未改）；AC-27A 依赖 INV-45/51/01；0.6 errata 的 Tx2 CAS 双谓词是 INV-51 实现约束，现已正确引用。baseline_impact: 0002 契约基线引用 = SPEC-0001 v1.6（`f1f7af1`；historical `dee75b0`）+ Addendum 0.6；0002 自身 AC/INV/行为不变；无代码/schema/迁移；v1.12 仍 draft，`specs/README.md:8` 仍 approved 1.11，批准后才登记；本 PASS 不构成实现/Release 依据；0001 §16.3 四项仍开，AC-27/27A 仍 AC-REF。

### 2026-11-29 审查裁决: SPEC-0002-REF-SYNC-01 - SPEC-0002 v1.12 引用同步（Spec 阶段；第 1 轮 FAIL）

- Actor / Reviewed-by: `lead`（作者）/ `reviewer-spec0002-refsync`（独立 subagent，未参与写作）; 级别: 契约变更; 阶段: Spec; base..head: `70dd969..工作树`（实际 HEAD `1392246`；被审字节 `specs/0002-payment-settlement-admission/spec.md` blob `4dc0ffa`/sha256 `b77e0379…`；工作树仅该文件有改动）
- Spec 和 ADR: `specs/0002-payment-settlement-admission/spec.md` v1.12 draft；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3；`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.6 ACCEPTED
- spec_version/adr_revision: SPEC-0002 v1.12 draft（v1.11 approved 的引用同步草案）；ADR-0007 Rev 2.3；Amd1 Addendum 0.6
- 分档: 作者声明“文档类”无效；审查者按**高风险**档审（AGENTS §3 / review-task §3 类型边界：Spec/ADR 永远不是文档类）
- 结论: FAIL; 范围: 只审 `specs/0002-payment-settlement-admission/spec.md` 在 `70dd969..工作树` 的 delta（YAML/表头、§依据、§11 新增 v1.12 关系块、§15.2 注、§13 变更记录），及其与 SPEC-0001 v1.6 AC-27/AC-27A/§16.2/§16.3/§16.5、ADR-0007 Rev 2.3、Addendum 0.6、`specs/README.md`、台账 2026-11-27 ruling 6 的一致性；未覆盖: 代码/测试/运行时（Spec 阶段不要求）、ADR-0007 与 Addendum 0.6 全文（只核头部状态/版本）、0002 的 AC/INV 正文（本 diff 未改）、`docs/ops.md` 正文、合并/Release；release_status: NOT RELEASE
- 取代: 无（不取代同 change 的既有裁决——无；不取代 2026-11-27 ruling 6 与 2026-11-28 AC-27A SCOPED-PASS 的 AC 状态）
- 阻断项: **B-1（事实错误 + 文本内部冲突）ADR addendum 的权威修订在同一 Spec 内同时是 0.5 和 0.6，且 v1.12 的取代清单没有覆盖旧的 0.5 陈述。** `spec.md:29`（依据行）仍写 addendum **0.5**；`:898`（v1.11 §11 第 3 条）仍写该 addendum **当前为 0.5**；`:911`（v1.12 §11 第 4 条）却写“0.5→0.6 不在本版；以 HEAD 的 **0.6 ACCEPTED** 为准”；`:910`（v1.12 §11 第 3 条）只取代 v1.11 §11 第 2/6 条与 `## 改动影响` §6，未取代第 3 条。仓库事实：Addendum 0.6 头部 `:5-6` 为 **ACCEPTED（2026-11-26，human C-5；QC R9 READY）**、Revision **0.6**（ERRATA；含 Tx2 CAS 双谓词、REVIEW 行不可被自动探测覆盖）。实现者无法确定 0002 的 addendum 依据是 0.5 还是 0.6；0.6 errata 的 Tx2 CAS 双谓词直接关系到 S20/AC-69 的 `REVIEW_REQUIRED` 行不被自动探测覆盖（INV-51 实现约束）。这不是纯记账，是契约依据的事实错误与内部冲突，并与 accepted ADR 文本冲突；作者“ADR 同步不在本版”的声明不能消除“:911 断言 0.6 权威、:29/:898 断言 0.5 当前”的并存。需统一 addendum 权威版本：`依据`、§11.3、§11.4 指向同一权威修订；若不做 0.5→0.6 同步，则不能同时保留“以 0.6 ACCEPTED 为准”的断言，或必须把 `:29/:898` 明确标为历史/延后。
- 非阻断注记: ① 台账 2026-11-27 ruling 6 的字面只直接裁决 AC-27；AC-27A 的 AC-REF 依据是 §15.2:1112 行与 2026-11-28 AC-27A 复核，v1.12 §11 的合并表述不改变当前状态，但引用不精确。② §11 v1.12 第 2 条把 §16.2 四项概括为“前置与终态①/②不变”，而 `AC-27A-STATE-01` 是 v1.6 新登记阻断项且无终态①②；建议修 B-1 时写准。③ P-1 程序性：作者声明 Spec 为“文档类”无效；后续同一 change 送审必须用高风险模板。
- 待办: 作者一次修 **B-1**（统一 addendum 权威版本；若不同步 0.5→0.6，则删除/改写“以 0.6 ACCEPTED 为准”的断言，或把 `:29/:898` 明确标为历史/延后，不能二者并存）；修后只复跑 **B-1 + diff**；B-1 未闭前不得批准、不得进入代码阶段、不得据本版关闭 `SPEC-0002-REF-SYNC-01` 或声称任何 AC-VERIFIED。
- AC 位移: SPEC-0001 **AC-27 有引用 -> 有引用**（无位移；当前值在 SPEC-0002 §15.2:1112；证据 `internal/services/order/ops_replay_convergence_test.go:55,145,182,220-295`、`ac27a_closure_integration_test.go:20,158-220`、`docs/ops.md:941-1210`、`scripts/drill-ops-replay.sh`；本 change 不改该行）；SPEC-0001 **AC-27A 有引用 -> 有引用**（无位移；同一 §15.2 行，证据含 `specs/0001-fulfillment-quantity-split/evidence/AC-27A-STATE-01/evidence.md`；2026-11-28 复核保持 AC-REF；本 change 不改该行）；SPEC-0002 **§15.1/§15.2 表无状态位移**（v1.12 只改 §15.2 注 v1.5→v1.6，不改表行）。关闭 `SPEC-0002-REF-SYNC-01`/`AC50-OUTCOME-SPEC-SYNC` 两个同步债不是 AC，且 B-1 未闭前不接受该关闭。
- 验证: 2026-11-29，实际 HEAD `1392246`；`git status --porcelain` = `M specs/0002-payment-settlement-admission/spec.md`；`git hash-object` = `4dc0ffaa…`；`shasum -a 256` = `b77e0379…`；`git diff --stat 70dd969 -- specs/...` = 1 file +23/−15；`git diff --check` exit 0；`git show -s --format='%h %ci %s' f1f7af1 dee75b0 4215b3c 70dd969`；静态核对 SPEC-0001 v1.6 `:592-645`/`:862-888`/`:890-900`、SPEC-0002 `:29`/`:898`/`:909-911`/`:1105`/`:1112`、Addendum 0.6 `:1-8`、`specs/README.md:8`、台账 ruling 6 与 2026-11-29 OPS 条目；未跑测试（Spec 阶段纯文档，不声称测试通过）；独立 oracle: SPEC-0001 v1.6 实际文本、Addendum 0.6 头部、`specs/README.md`、台账、git 提交字节；非作者自述。
- 受影响 INV / baseline_impact: 无 INV 变化（0002 INV-30…52、baseline INV-01…16 未改；v1.12 不改 AC/INV 正文）；受影响的是 AC-27A 依赖的 INV-45、INV-51、INV-01；0.6 errata 的 Tx2 CAS 双谓词是 INV-51 的实现约束，B-1 使其版本不确定。baseline_impact: 0002 的契约基线引用从 SPEC-0001 v1.5（`4215b3c`）→ v1.6（`f1f7af1`；同日 historical `dee75b0`）；v1.6 的 AC-27A 第 5/6 条与 IF 增加 `state = result`，注的 `result` 取值含 `REVIEW_REQUIRED`，§16.2 新登记 `AC-27A-STATE-01` 阻断项；§16.2 的 `AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01` 继续适用。0002 自身 AC/INV/行为不变；无代码/schema/迁移；v1.12 是 draft；`specs/README.md:8` 仍为 approved 1.11，批准后才登记新版本。若批准，0002 的 AC-27A 依赖为 v1.6；0001 §16.3 四项仍未关闭，AC-27/27A 仍 AC-REF。B-1 使 addendum 版本基线（0.5 vs 0.6）不可绑定，故 baseline 不可接受。

### 2026-11-29 人类批准: OPS-RUNBOOK-01 - docs/ops.md 人工运维 runbook 定稿（S6 组证明 / AC-27 状态归属 / TCC token）

- Actor / Reviewed-by: `lead`（作者，记录人类批准） / `human`（2026-11-29 文档类批准；按宪法 6 runbook 自检 + 人类批准，未抽样独立审查）; 级别: 文档类（runbook）; 阶段: Spec（文档类，无 AC）; base..head: `6c41755..工作树`（`docs/ops.md` HEAD blob `196fd90` → 工作树 blob `2a0b446`；提交后以提交字节为准）
- Spec 和 ADR: 无（runbook，`docs/ops.md:941-1198`；不新建/不改 ADR；`docs/adr/0007-amd1-addendum-ops-manual.md` DRAFT 0.1 仍为另案）
- 豁免（人类 2026-11-29 正式化）: 范围 `AC-27-NOWB-01`/`AC-27-LIVE-01` 的人工运维入口（无 `cmd/ops`/授权表/新 RPC；补偿控制 = 命名 DBA + 双人 + 变更单 + DB 审计 + 独立 Reviewer）；期限 2026-12-31；受影响不变量 INV-38/42/43/44/45/51；**不** 解除 `AC-50-FIX-01`/`AC-27A-STATE-01`/`SPEC-0002-REF-SYNC-01`，**不** 授权 AC-VERIFIED
- 结论: 批准（文档类；只批 runbook 文本，不批任何 AC-27/27A/61/62 状态）；范围: `docs/ops.md:941-1198` 的 runbook 文本与 5 处实质修正（AC-27 状态归台账、S6 join 组证明、SHIPPED=D6 POST 分支、TCC `MANUAL_HOLD` 门、页脚 AC-VERIFIED 收口）+ 标题注记；未覆盖: 代码/测试复跑、D1–D11 drill 在本 HEAD 的执行、ADR 重写、`AC-27-NOWB-01` 终态②/`AC-27-LIVE-01` 的实际重放；release_status: NOT RELEASE
- 取代: 无（不取代 `PAY-OPS-REPLAY-01` 的两次 FAIL/reset；本条只批 runbook 文本）
- 阻断项: 无; 待办: ①`AC-27-NOWB-01` 终态②/AC-62 人工放弃、`AC-27-LIVE-01` 重放仍开（按 SPEC-0001 §16.2 expiry 2026-12-31）；②`SPEC-0002-REF-SYNC-01`、`EARS-25/26-01`、`INV-44-MULTI-01`、`SPEC-INDEX-01` 仍开；③PAY-SETTLE T5 仍冻结；④ops-manual ADR 重写与 DRAFT 0.1 的旧表述待另案清理
- 注记: ①`docs/ops.md:941` 段标题仍写 `PAY-OPS-REPLAY-01`，是 runbook 内容来源；批准主体为本条 `OPS-RUNBOOK-01`。②`docs/adr/0007-amd1-addendum-ops-manual.md` DRAFT 0.1（未批准）仍含 `TCC_APP_ABANDONED` 与“演练+Reviewer 后可标 AC-VERIFIED”，与已批准 runbook/台账冲突，读者不得引用。③D6 是已发货分支（POST，组保持未关闭），不是 `AC-27-NOWB-01` 终态①（PRE/关闭）。
- AC 位移: 无（未改任何 Spec 的 AC/§15/§17；AC-27/27A 仍按 2026-11-27 ruling 6 = AC-REF；AC-61/62 状态不变）
- 验证: 2026-11-29，HEAD `6c41755`，工作树；`git diff --check` exit 0；`git diff docs/ops.md`（6 hunk，+25/−16）；事实核对 `migrations/fulfillment/0002_shipment_events.sql:1-10`（`shipment_events` 仅 `shipment_no`）、`0003_group_shipments.sql:1-6`（`shipments.fulfillment_group_no` 唯一键）、`internal/platform/events/registry.go:370-377`（无 `shipment.cancelled`）、`internal/services/order/tcc_settlement.go:131,538-566`（`TCC_BATCH_REQUIRES_MANUAL_HANDLING`；`MANUAL_HOLD`/`FAILED_PERMANENT` 拒绝自动续跑）、`internal/services/order/refund_admission.go:950-954`（CANCELLED→PRE；ALREADY_SHIPPED/RECEIVED→POST）；残留 token grep（`TCC_APP_ABANDONED`/`shipment.cancelled`/`AC-VERIFIED` 仅剩“无此 token/事件”与“never presets”语境）；未跑测试（纯文档，不声称测试通过）；独立 oracle: 上述代码/迁移事实 + 已批准 SPEC-0001 v1.6 §16.2/§16.3 + 台账 2026-11-27 ruling 6。
- 受影响 INV / baseline_impact: 文档类无业务 INV 变化；人工处置约束见“豁免”行（INV-38/42/43/44/45/51）。baseline_impact: runbook 从“D1–D11 + Reviewer 后可标 AC-27 AC-VERIFIED”改为“状态归台账/Reviewer/human，runbook 不 presets”；S6 组证明 join、SHIPPED D6 POST、TCC `MANUAL_HOLD` 门与代码/已批准 Spec 对齐；不改代码/schema/迁移/AC 状态；本条批准不构成 Release。

### 2026-11-28 审查裁决: GOV-TIERING-01 - 宪法 6/20 + AGENTS §2/§3 三层约束、状态源收敛、审查有界（9e89e68；第 5 轮 FAIL）

- Actor / Reviewed-by: `lead`（作者） / `reviewer-core-v32-r3`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..9e89e68`（HEAD `9e89e68`；被审字节：`.specify/memory/constitution.md` blob `1758cb5`/sha256 `0a6b6f5a…`、`AGENTS.md` blob `f4da775`/sha256 `aefb1fba…`、`specs/README.md` blob `9982677`/sha256 `99c592ea…`；本条目写入前工作树仅 `M docs/ops.md`（`PAY-OPS-REPLAY-01`），不在本审查范围；无 `docs/collab/qc-reports/EVID-2026-11-28-GOV-TIERING-01.md`）
- Spec 和 ADR: 无（治理变更；按宪法 Governance 不需 Spec/ADR）；被审 `.specify/memory/constitution.md` 4 `:10`、5 `:11`、6 `:15`、18 `:36`、19 `:37`、20 `:39-44`、Governance `:87-89`；`AGENTS.md` `:1`/`:3`、§2 `:27-31`、§2.3 `:59-60`、§3 `:89-90`、§5 `:116-118`；`specs/README.md:3`
- spec_version/adr_revision: 无 Spec/ADR；宪法 v3.2.0（`:1`/`:89`）、AGENTS v3.2.0（`:1`/`:3`）
- 结论: FAIL; 范围: 只审上述三文件在 `64cedcc..9e89e68` 的 delta，及其与宪法 1–20/Governance、AGENTS §0–§6、base 已批准文本、2026-11-28 人类裁定（本台账 `:46-51`、`:113-118`）的一致性；未覆盖: `docs/ops.md`（`PAY-OPS-REPLAY-01`）、台账既有历史条目、`docs/guides/**`、`docs/checklists/**`、`.specify/presets/**`、`specs/0001|0002|sdd-struct-align-01/**`（只核权威行，不重审 AC 正文）、代码/测试/运行时（纯文档，不声称测试通过）；release_status: NOT RELEASE
- 取代: 不取代同 change 的 r1–r4 FAIL；r4 的 B-1（宪法 19 `:37` 只写两载体）已由 `:37` 修复；r4 B-2 的 `status` 部分已由 `:11` 修复，但其 `version` 部分与 `specs/README.md:3` 未修（见 B-1）。本条按提交字节 `9e89e68` 重审，不继承 r3/r4 结论。按宪法 20 `:42` 治理文本属文档类，FAIL 不计数，由人类裁决是否重审。
- 阻断项: **B-1 草案态版本仍无权威载体，README 第 3 条与宪法 5/AGENTS §2.3 冲突（治理状态机/高风险）**：宪法 5 `:11` 首句“Spec 版本/生命周期只在 `specs/README.md`”，同句“草案期以 Spec YAML 的 `status` 为权威（不进 README）”只给草案 `status` 授权，未给 `version`；`.specify/templates/spec-template.md:5` 的草案 YAML 明确有 `version: 0.1.0`。`specs/README.md:3`（本 delta 改动行）仍写“状态/版本以本索引为准”，未写草案例外（`AGENTS.md:60` 也只写“草案期以 YAML `status` 为准”）。因此草案 `version` 的权威载体在宪法 4/5/19、AGENTS §2.3、README 第 3 条之间未闭合，且 README 的“以本索引为准”与“草案不进 README”互斥。违反宪法 4 `:10`/5 `:11`/19 `:37`、AGENTS §2.3 `:60`；状态机（治理状态源）阻断未闭，按宪法 9 `:18` 不得 PASS。
**B-2 流程变更缺宪法 18/20 要求的目标/可验证收益/停止条件/试点/invariant map**：本 delta 重写宪法 4/5/6/19/20 与 AGENTS §2/§2.3/§3/§5（`git diff 64cedcc..9e89e68`；`AGENTS.md:29` 只列“质量指标（台账记）”，§4 `:95-104` 无指标字段，无 baseline/目标/停止条件）。仓库无 `docs/collab/qc-reports/EVID-2026-11-28-GOV-TIERING-01.md`，无目标/非目标、可验证收益、试点数据、停止条件或 invariant map（保留/替换/退役/延后）；`docs/guides/review-protocol.md:73-78`（非规范）亦要求试点有效后再写进 AGENTS/宪法。宪法 18 `:36` 要求“必须从最小增量开始，写明可验证收益与停止条件；无数据不把假设写成硬规则”，20 `:43-44` 要求 invariant map 与目标/非目标/可验证指标；2026-11-28 人类裁定 `:116` 只把“版本分类/EVID 格式/三件套/工作树隔离等记账问题”降为非阻断，未豁免 18/20，台账也无逐条书面豁免（宪法 17 `:32`）。违反宪法 18 `:36`/20 `:43-44`、AGENTS §2 `:29`。
- 非阻断注记（按 2026-11-28 人类裁定 `:116`，规则文件的版本分类/EVID/三件套/工作树隔离等记账问题只作注记，不据此 FAIL）：① `AGENTS.md:28` 的“文档用脚本查…版本/状态四源一致/禁用 token”仍无可执行脚本（`scripts/` 无 doc-check），且与 `:89-90`“版本…只作非阻断注记”同词不同层，建议裁定“版本/状态四源一致”是否仍属机器门。② `specs/README.md:3` 的“状态/版本以本索引为准”与 `:10-12` 的 `sdd` 不入 index 的写法，使“四源一致”无法覆盖未入表的 historical 条目（只作数据质量注记）。③ 本 change 版本头 v3.2.0/MINOR（`:1`/`:3`、宪法 `:89`），但改写 4/5 状态权威与 20 的 2-FAIL 范围是否属 Governance `:88`“删除/重定义原则=MAJOR”未说明；按人类裁定不作阻断，请人类在批准记录中固定。④ 提交 `9e89e68` 的 `Reviewed-by: pending` 与提交说明“按人类 2026-11-28 指示提交”未在台账落人类决定条；`docs/ops.md` 仍为另案工作树改动。⑤ 台账顶部 r4 条绑定旧工作树 blob（宪法 `63ee8de`、AGENTS `ee13b6d`），与提交字节不同；按提交字节复核时以本条 blob 为准。⑥ `AGENTS.md:89-90` 的文档类模板与 §3 任务书 `:76-83` 的 1–6 输出仍并存（模板以“Spec/ADR/代码仍按 1–6”收窄），建议在任务书内写明文档类例外，避免审查者按任务书产出 AC/INV/baseline。⑦ `AGENTS.md:29` 的“质量指标（台账记）”在 §4 `:95-104` 无字段；若保留，需定义记录位置与停止条件（注记，不阻断）。
- 待办: 作者一次修 B-1/B-2（B-1：为草案 `version` 指定唯一权威并统一宪法 4/5/19、AGENTS §2.3、`specs/README.md:3` 的草案例外，或明确“版本只在批准时确定”；B-2：补目标/非目标/可验证收益/指标/停止条件/试点与 invariant map，或取得人类逐条书面豁免并落台账）；修后只复跑 B-1/B-2 + diff；B-1/B-2 未闭前不得批准、不得合入、不得据本 diff 修订 live 宪法/AGENTS。本 change 无 Spec，Spec 验收表不改。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表，本裁决不迁移 AC 状态。检查类型: 静态文档一致性；证据路径: 宪法 `:10-11`/`:15`/`:36-37`/`:39-44`、AGENTS `:27-31`/`:59-60`/`:89-90`、`specs/README.md:3`、`.specify/templates/spec-template.md:4-5`、`docs/guides/review-protocol.md:73-78`）
- 验证: 2026-11-28，HEAD `9e89e68`，base `64cedcc`；`git rev-parse 64cedcc 9e89e68`、`git diff --check 64cedcc..9e89e68`（exit 0）、`git diff --stat 64cedcc..9e89e68`（4 files, +135/-19）、`git hash-object`（宪法 `1758cb5`、AGENTS `f4da775`、README `9982677`、台账写入前 `44acf7f`）、`shasum -a 256`（宪法 `0a6b6f5a…`、AGENTS `aefb1fba…`、README `99c592ea…`、台账 `f8b55cb9…`）、`ls docs/collab/qc-reports | grep -i TIER`（无 EVID）、`ls scripts | grep -i doc`（无文档检查脚本）、`git show 9e89e68:...` 行号核对、`git branch -a --contains 9e89e68`（`main`）、`git log -1 --format=%B`（`Reviewed-by: pending`）。未跑测试（Spec 阶段纯文档，不声称测试通过）。独立 oracle: base `64cedcc` 的宪法/AGENTS/README 原文、head 提交字节、`.specify/templates/spec-template.md` 的草案 YAML、宪法 4/5/9/17/18/19/20 与 Governance `:87-89`、AGENTS §2/§2.3/§3/§4/§5、2026-11-28 人类裁定（本台账 `:113-118`）、`docs/guides/review-protocol.md:73-78`；非作者自述。
- 受影响 INV / baseline_impact: 资金=无业务 INV 变化（无代码/schema/API/资金路径）；库存=无；履约=无业务 INV 变化（宪法 6 路由未降低）；权限=无；跨服务=无；迁移=无；状态机=**治理状态源有**（B-1：草案 status/version 与 README 的权威边界未闭合；B-2：流程变更未落 18/20 的试点/停止条件/invariant map；业务 INV-01…52 未改）；安全/数据完整性=仅宪法 6 审查路由新增，无业务 INV 变化。baseline_impact: 若按本 diff 接受，README 成为批准后版本/生命周期权威、草案 status 落 YAML，机器门/有界审查/2-FAIL 范围改变，影响后续所有 change 的审查强度与证据负担；但 B-1/B-2 未闭，批准无法绑定唯一可执行的状态源与流程 baseline，故 baseline 不可接受。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 审查裁决: GOV-TIERING-01 - 宪法 6/20 + AGENTS §2/§3 三层约束、状态源收敛、审查有界（工作树；第 4 轮 FAIL，当前字节）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-core-v32-r2`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（实际 HEAD `64cedcc`；被审字节：`.specify/memory/constitution.md` blob `63ee8de`/sha256 `66f8ff68…`、`AGENTS.md` blob `ee13b6d`/sha256 `f913efc2…`、`specs/README.md` blob `9982677`/sha256 `99c592ea…`、本台账写入前 blob `154607c`/sha256 `0c942200…`；工作树另含 `PAY-OPS-REPLAY-01` 的 `docs/ops.md`，不在本审查范围；当前无 `docs/collab/qc-reports/EVID-2026-11-28-GOV-TIERING-01.md`）
- Spec 和 ADR: 无（治理变更；按宪法 Governance，不需要 Spec/ADR）；被审 `.specify/memory/constitution.md` 4 `:10`、5 `:11`、6 `:15`、19 `:37`、20 `:39-44`、Governance `:87-89`（v3.2.0）；`AGENTS.md` `:1`/`:3`、§2 `:27-31`、§2.3 `:60`、§3 `:83`/`:89`、§5 `:116-118`（v3.2.0）；`specs/README.md:3`
- spec_version/adr_revision: 无 Spec/ADR；宪法 v3.2.0（`:1`/`:89`）、AGENTS v3.2.0（`:1`/`:3`）
- 结论: FAIL; 范围: 只审上述三文件相对 `64cedcc` 的工作树 delta，及其与宪法 1–20/Governance、AGENTS §0–§6、2026-11-28 人类裁定/决定（本台账 GOV-TIERING-01 授权条、GOV-DOC-SELFCHECK-01 规则文件审查标准条）的一致性；未覆盖: `docs/ops.md`（`PAY-OPS-REPLAY-01`）、`docs/review-tracking.md` 既有历史条目、`specs/0001|0002|sdd-struct-align-01/**` 的 AC 正文（只核权威行）、`docs/guides/**`、`docs/checklists/**`、`.specify/presets/**`、代码/测试/运行时（纯文档，不声称测试通过）；release_status: NOT RELEASE
- 取代: 不取代同 change 第 1/2/3 轮 FAIL；r3 条目绑定 `AGENTS.md` blob `3cfd5cf`/EVID sha256 `16b9640f…`，当前 AGENTS 为 blob `ee13b6d`/sha256 `f913efc2…` 且无该 EVID，r3 的 B-1“§3 ≤3 条”已不在当前文本；B-2 的“全局降级”已收窄为“仅文档类”并加“业务 Spec/ADR/代码不适用本条”；B-3 的治理文本已与抽样层分开——r3 三条所指缺陷的原始形态均不适用于当前字节；本条按当前字节重审，不继承 r3 结论。按宪法 20 `:42` 治理文本属文档类，FAIL 不计数，由人类裁决是否重审。
- 阻断项: **B-1 状态源规则仍自相矛盾（状态机/治理高风险）**：宪法 4 `:10`/5 `:11` 新增“版本/生命周期状态只在 `specs/README.md`”，`specs/README.md:3` 与 AGENTS `:60` 同；但宪法 19 `:37` 仍写“状态只落 Spec 验收表与台账”（只两处），未纳入 README，也未把 19 的“状态”限定为 AC/运行状态。同一份宪法给出“README 是版本/生命周期唯一来源”与“状态只在 Spec 验收表与台账”两个互斥答案；这正是本 change 要收敛的状态源，且与 r2 B-2 对“README 成为第三状态载体”的阻断同源。违反宪法 4/5/19；状态机类高风险阻断未闭，按宪法 9 `:18` 不得 PASS。
**B-2 草案期生命周期无权威载体（与宪法 20 冲突）**：宪法 20 `:41` 要求“草案不得写到 live；live 只放评审通过/人类批准的文本”，而 4/5 把“版本/生命周期”唯一来源定为 live 的 `specs/README.md`，5 `:11` 又声明 Spec YAML 的 status/version 只是副本；未批准草案的 `draft` 生命周期因此既不能进 README（会被 20 判为草案写 live），也不能以 YAML 为权威（5 已声明其为副本）。草案/新 Spec 是常规路径（AGENTS `:62` 新工作 `specs/<feature>`），该缺口会使首个草案的版本/生命周期无权威来源。违反宪法 4/5/20、AGENTS §2.3；状态机（治理）高风险阻断。
- 非阻断注记（按 2026-11-28 人类裁定，规则文件的版本分类/EVID/三件套/工作树隔离等记账问题只作注记，不据此 FAIL）：① “文档类”定义不一致：宪法 20 `:40` 列举 runbook/索引/治理文本，漏“非规范文档”，而 6 `:15`、AGENTS `:28`/`:89` 含非规范文档；非规范文档无独立审查，实际影响低，建议对齐。② AGENTS `:28` 的“版本/状态四源一致”“禁用 token”无定义，`scripts/` 无对应文档检查脚本，机器门目前不可执行；且 `:89` 的“版本”与 `:28` 的“版本/状态四源一致”同词，若仅指版本分类应写明，否则读者无法判断版本一致性算机器门还是非阻断注记；`:29` 的“质量指标（台账记）”在 §4 `:97-104` 的台账格式中无字段，且无停止条件/baseline（宪法 18 `:36`、20 `:44`）。③ 当前工作树无 `EVID-2026-11-28-GOV-TIERING-01.md`（r3 条目所引 EVID sha256 `16b9640f…` 不存在），本 change 自身未附其 §2 `:31` 要求的“跨文档一致性表”，也无目标/非目标/停止条件/invariant map。④ 版本分类：宪法 4/5 的状态权威改写、20 的 2-FAIL 范围收窄是否属 Governance `:88`“删除/重定义原则为 MAJOR”未说明，现标 MINOR；按人类裁定版本分类只作注记，但请人类在批准记录中固定。⑤ 工作树未隔离（`docs/ops.md` 属另案），base..head 只能靠 blob/sha 绑定；台账无本 change 当前字节的作者提交条（r3 条目绑定旧字节）。
- 待办: 作者一次修 B-1/B-2（统一宪法 4/5/19 的状态源，并定义草案期版本/生命周期权威；审查者不指定文本方案）；修后只复跑 B-1/B-2 + diff；B-1/B-2 未闭前不得批准、不得合入、不得按本 diff 修订 live 宪法/AGENTS。本 change 无 Spec，Spec 验收表不改。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表，本裁决不迁移 AC 状态。检查类型: 静态文档一致性；证据路径: 宪法 `:10-11`/`:15`/`:37`/`:39-44`、AGENTS `:27-31`/`:60`/`:89`、`specs/README.md:3`、本台账 GOV-TIERING-01 授权条与 GOV-DOC-SELFCHECK-01 规则文件审查标准条）
- 验证: 2026-11-28，HEAD `64cedcc`，工作树；`git rev-parse HEAD`、`git status --porcelain`、`git diff --check 64cedcc`（exit 0）、`git diff 64cedcc -- .specify/memory/constitution.md AGENTS.md specs/README.md`（sha256 `00f4175d…`）、`git hash-object`（宪法 `63ee8de`、AGENTS `ee13b6d`、README `9982677`、台账 `154607c`）、`shasum -a 256`（宪法 `66f8ff68…`、AGENTS `f913efc2…`、README `99c592ea…`、台账 `0c942200…`）、`find`/`ls`（无 GOV-TIERING EVID）、grep/read 静态核对；未跑测试（Spec 阶段纯文档，不声称测试通过）。独立 oracle: base `64cedcc` 的宪法/AGENTS/README 原文与工作树 delta、宪法 4/5/6/7/9/11/13/15/18/19/20 与 Governance 原文、AGENTS §3 任务书/§4/§5 原文、2026-11-28 人类裁定条（本台账）、`git diff`/blob/sha；非作者自述。
- 受影响 INV / baseline_impact: 资金=无业务 INV 变化、库存=无、履约=无业务 INV 变化（宪法 6 高风险枚举含履约，审查路由未降低）、权限=无（6 枚举含权限）、跨服务=无、迁移=无、状态机=**治理状态源有**（B-1/B-2：AC/版本/生命周期/运行状态的唯一来源在 4/5/19/20 之间不一致；业务 INV-01…52 未改）；安全/数据完整性=仅宪法 6 审查路由新增，业务 INV 未改。baseline_impact: 若按当前 diff 接受，README 成为版本/生命周期权威、机器门/有界审查与 20 的停止口径改变，影响后续所有 change 的审查强度与证据负担；但 B-1/B-2 未闭（状态源规则互斥、草案期无权威），批准无法绑定唯一可执行的状态机 baseline，故 baseline 不可接受。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 审查裁决: GOV-TIERING-01 - 宪法 6/20 + AGENTS §2/§3 三层约束、状态源收敛、审查有界（工作树；第 3 轮 FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-core-v32`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（实际 HEAD `64cedcc`；被审字节：`.specify/memory/constitution.md` blob `63ee8de`/sha256 `66f8ff68…`、`AGENTS.md` blob `3cfd5cf`/sha256 `e8368d48…`、`specs/README.md` blob `9982677`/sha256 `99c592ea…`、EVID sha256 `16b9640f…`、本台账写入前 sha256 `eb38807b…`；工作树另含 `PAY-OPS-REPLAY-01` 的 `docs/ops.md`、未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md`，不在本审查范围）
- Spec 和 ADR: 无（治理变更，按宪法 Governance；本 change 不需要 Spec/ADR）；被审 `.specify/memory/constitution.md` 4 `:10`、5 `:11`、6 `:15`、20 `:40-42`、Governance `:87-89`（v3.2.0）；`AGENTS.md` `:1`/`:3`、§2 `:27-31`、§2.3 `:60`、§3 `:83`/`:89`、§5 `:116-118`（v3.2.0）；`specs/README.md:3`
- spec_version/adr_revision: 无 Spec/ADR；宪法 v3.2.0（`:1`/`:89`）、AGENTS v3.2.0（`:1`/`:3`）
- 结论: FAIL; 范围: 只审上述三文件相对 `64cedcc` 的工作树 delta，及其与宪法 1–20/Governance、AGENTS §0–§6、2026-11-28 人类裁定/决定（台账 `:31-36`、`:91-102`）的一致性；未覆盖: `docs/ops.md`、`docs/adr/0007-amd1-addendum-ops-nowb.md`（另案 `PAY-OPS-REPLAY-01`）、台账既有历史条目、`docs/guides/**`、`docs/checklists/**`、`.specify/presets/**`、`specs/0001|0002|sdd-struct-align-01/**`（只核对权威行，不重审 AC 正文）、代码/测试/运行时（纯文档，不声称测试通过）；release_status: NOT RELEASE
- 取代: 不取代 2026-11-28 对 GOV-TIERING-01 的第 1/2 轮 FAIL；本条为同一 change 第 3 轮 review（按台账 `:36` 待办，由人类判定送第 3 轮）。按宪法 20 `:42` 治理文本属文档类，FAIL 不计数，由人类裁决是否重审。B-1..B-3 未闭前不得批准、不得合入、不得按本 diff 修订 live 宪法/AGENTS。
- 阻断项: **B-1 §3“≤3 条”与宪法 9 的“列全”及 §3 任务书自相矛盾**：AGENTS `:89` 新增“只列…≤3 条”，而同节任务书 `:83` 要求“一次给全所有 blocking 问题”，宪法 9 `:18` 要求“审查者同一轮列全 blocking 问题；作者一次修完，只复跑失败项+diff”。三者不能同时成立；若真实阻断 ≥4 条，按 `:89` 必须漏报，违反宪法 9/7（高风险必须阻断）、AGENTS §3。另 `:89` 的“无实质缺陷即 PASS”与宪法 6 `:15`（代码阶段不能复跑须人类书面豁免，无豁免不得 PASS）、11/13（绑定 HEAD 的证据/独立 oracle）冲突：无证据缺陷不等于无实质缺陷，可被读成允许未验证 PASS。违反宪法 6/7/9/11/13/15、AGENTS §3/§5。
**B-2 §3 把“格式/版本/台账/证据记账”全局降为非阻断，越出人类裁定范围并冲突宪法 3/6/11/12/13/15 与 AGENTS §5**：AGENTS `:89` 写在 §3（适用于所有 Spec/ADR/代码审查），而 2026-11-28 人类裁定（台账 `:101`）只把版本分类/EVID 格式/三件套/隔离等记账问题对**规则文件**降为非阻断，并明确“业务 Spec/ADR/代码仍按原标准”。按 `:89`，业务 Spec/ADR 未升版（宪法 3 `:9`）、代码无 HEAD 绑定测试日志/独立 oracle（宪法 11 `:23`、13 `:25`）、高风险无并发/故障证据（宪法 12 `:24`）都只作“非阻断注记”而仍可 PASS，直接违反宪法 3/6/9/11/12/13/15 与 AGENTS §5 `:118`（缺项按证据不足退回）。其中资金/库存/履约/权限/跨服务/迁移/状态机的证据阻断被降级，属高风险阻断；按宪法 9 `:18` 末句，未解决不得 PASS。
**B-3 §2 把“治理文本”并入抽样层、并漏掉“非规范文档”，与宪法 6 的分类及 Governance `:88` 冲突**：宪法 6 `:15` 把“runbook/索引/非规范文档”放在“自检 + 人类批准 + 抽样”，另把“治理文本”单列为“只看逻辑/纰漏/冲突”（即有独立审查、仅限该三类）；AGENTS `:28` 却把“治理文本”并入“作者自检 + 人类批准 + 抽样 N%”并漏掉“非规范文档”。按 AGENTS 字面，治理文本/AGENTS 修订可仅经作者自检 + 人类批准 + 抽样（可能未被抽中）即报批，绕过 Governance `:88`“修订：作者起草、审查者审查、人类批准”与宪法 6 `:15` 的治理文本审查；且 2026-11-28 人类裁定 `:101` 对规则文件的“审查只校验逻辑/纰漏/冲突”预设了审查发生。违反宪法 6/Governance `:88`、AGENTS §2。
- 非阻断注记（按台账 `:101` 人类裁定，规则文件的版本分类/EVID/三件套/工作树隔离等记账问题只作注记，不据此 FAIL）：① EVID `:8`/`:21` 称“AGENTS §2 表”“宪法 9/12/AGENTS §2 表”含高风险枚举，但当前 AGENTS §2 无表、宪法 9 `:18`/12 `:24` 不含“安全/数据完整性/AC 语义”；EVID `:24` 称“宪法 4/5、README、台账未改”，与本 delta（宪法 4/5 `:10-11`、README `:3` 已改）不符；EVID 未随第 3 版更新（sha256 同 r2 `16b9640f…`）。② EVID `:11`“6 轮 FAIL”仍为 [TODO]（台账未定位）；`:14-16` 无 baseline/试点，宪法 18 `:36`“先试点/无数据不写硬规则”与宪法 20 `:43` invariant map 未落实。③ AGENTS `:28` 的“禁用 token”“版本/状态四源一致”、`:29`“台账记”指标无定义/无台账字段/无对应脚本（`scripts/` 无文档检查脚本），机器门不可执行。④ 工作树未隔离（`docs/ops.md`、未跟踪 ADR addendum 属另案），base..head 只能靠 blob/sha 绑定；台账无本 change 作者提交条。⑤ 版本分类：宪法 4/5 的状态权威改写、20 的 2-FAIL 范围收窄是否属 Governance `:88`“重定义原则（MAJOR）”未说明，现标 MINOR。⑥ 2026-11-28 人类裁定 `:31-36` 与 `:91-95` 两条同日方向（自检保留 vs 撤回自检 bullet）在台账内未明示前者取代后者，仅按插入位置判定。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表，本裁决不迁移 AC 状态。检查类型: 静态文档一致性；证据路径: 宪法 `:10-11`/`:15`/`:40-42`、AGENTS `:28-31`/`:60`/`:89`、`specs/README.md:3`、EVID、台账 `:31-36`/`:91-102`）
- 验证: 2026-11-28，HEAD `64cedcc`，工作树；`git status --porcelain`、`git diff --stat 64cedcc`、`git diff --check`（exit 0）、`git diff 64cedcc -- .specify/memory/constitution.md AGENTS.md specs/README.md`、`git hash-object`（宪法 `63ee8de`、AGENTS `3cfd5cf`、README `9982677`）、`shasum -a 256`（宪法 `66f8ff68…`、AGENTS `e8368d48…`、README `99c592ea…`、EVID `16b9640f…`、台账写入前 `eb38807b…`）、grep/read 静态核对；未跑测试（Spec 阶段纯文档，不声称测试通过）。独立 oracle: 宪法/AGENTS/README 的 base `64cedcc` 原文与工作树 delta、宪法 3/6/7/9/11/12/13/15/18/19/20 与 Governance `:87-89` 原文、AGENTS §3 任务书与 §5 原文、2026-11-28 人类裁定/决定（台账 `:31-36`/`:91-102`）、EVID；非作者自述。
- 受影响 INV / baseline_impact: 资金=无业务 INV 变化（B-2 使证据/版本阻断降级，影响资金类高风险证据门；INV-01…52 未改）、库存=同上、履约=同上、权限=同上、跨服务=同上、迁移=同上、状态机=同上；安全/数据完整性=仅宪法 6 `:15` 路由新增，业务 INV 未改；AC 语义=未改。baseline_impact: 若按本 diff 接受，宪法 4/5 的状态权威、6/20 的分级/停止口径、AGENTS §2/§3/§5 的审查与证据规则将改变，影响后续所有 change 的审查强度/证据负担；但 B-1..B-3 未闭，批准无法绑定唯一可执行 baseline，故 baseline 不可接受。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-29 人类批准: GOV-TIERING-01 - 类型边界补丁（1392246 + 1145b31）

- Actor / Reviewed-by: lead（记录人类批准） / reviewer-core-v32-r5（`1392246` PASS；`1145b31` 为其非阻断注记修正，未送审）
- 级别: 治理变更; 阶段: Spec; base..head: `6c41755..1145b31`
- Spec 和 ADR: 无（治理变更）；`review-task.md` §3 类型边界与白名单、`AGENTS.md` §3 分档槽
- 结论: 批准；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: ①“evidence 记录”**不含** `specs/<id>/evidence/**`（Spec 验收证据随 Spec 走高风险 11/13）；②版本仍 v3.2.0（补丁不升版）
- AC 位移: 无

### 2026-11-29 人类批准: GOV-TIERING-01 - 宪法/AGENTS v3.2.0 + review-task

- Actor / Reviewed-by: lead（记录人类批准） / reviewer-core-v32-r5（靶向复审 PASS，`ba34f62`）
- 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..04f49b1`
- Spec 和 ADR: 无（治理变更）；`.specify/memory/constitution.md` v3.2.0、`AGENTS.md` v3.2.0、`.specify/memory/review-task.md`（新增）、`specs/README.md` 状态行、`docs/collab/qc-reports/EVID-2026-11-28-GOV-TIERING-01.md`
- 结论: 批准；release_status: NOT RELEASE
- 取代: 本日 GOV-TIERING-01 的 r1–r7 FAIL 条目（已修复或被替代）
- 阻断项: 无; 待办: §7/§8 **仅适用文档类**（人类 2026-11-29 确认）；质量指标台账字段、doc-check 脚本延后
- AC 位移: 无

### 2026-11-28 人类裁定: GOV-TIERING-01 - 一次一个问题仅限最高级别；FAIL 后是否重审由人判定

- Actor / Reviewed-by: lead（记录人类方向） / human（2026-11-28）
- 结论: ①“一个 change 只解决一个问题”只约束最高级别（高风险契约/代码）；文档类可合并。②文档类 FAIL 后的修改稿是否重审，由人类判定；审查者不得以“未重审”阻断。③2026-11-28“自检（含代码）要保留”的人工要求成立，作为本 change 的授权依据。
- 取代: r2 B-1（自检无授权/捆绑违规）与 B-2（修改稿重审不明）作为阻断的效力
- 待办: 修改稿是否送第 3 轮由人类判定

### 2026-11-28 审查裁决: GOV-TIERING-01 - 宪法 6/20 + AGENTS §2 按工件风险分级（工作树；第 2 轮 FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-gov-tiering-r2`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（实际 HEAD `64cedcc`；被审字节：`AGENTS.md` blob `f3daa8d`/sha256 `ec9e65d8…`、`.specify/memory/constitution.md` blob `625559c`/sha256 `5de05079…`、EVID sha256 `16b9640f…`、本台账写入前 sha256 `a5e35276…`；`git diff 64cedcc -- .specify/memory/constitution.md AGENTS.md` sha256 `d331faad…`；工作树另含 `PAY-OPS-REPLAY-01` 的 `docs/ops.md`、未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md`，不在本审查范围）
- Spec 和 ADR: 无（治理变更，按宪法 Governance；本 change 不需要 Spec/ADR）；被审 `.specify/memory/constitution.md` 6 `:15`（末句新增）、20 `:42`（2-FAIL 限定）、`AGENTS.md` §2 `:27-37`（停止口径 + 风险表 + 自检前置）、`docs/collab/qc-reports/EVID-2026-11-28-GOV-TIERING-01.md`
- spec_version/adr_revision: 无 Spec/ADR；宪法 v3.1.0（`:1`/`:89`）、AGENTS v3.1.0（`:1`/`:3`）均未升版；EVID `:6` 声称 MINOR
- 结论: FAIL; 范围: 只审上述两文件相对 `64cedcc` 的工作树 delta、EVID 及其与宪法 6/7/9/12/16/18/19/20、Governance `:87-89`、AGENTS §0/§1/§2.1/§3/§4/§5/§6、2026-11-28 人类决定（台账 `:69-81`）的一致性；未覆盖: `docs/ops.md`、`docs/adr/0007-amd1-addendum-ops-nowb.md`（另案 `PAY-OPS-REPLAY-01`）、`docs/review-tracking.md` 既有 GOV-DOC-SELFCHECK-01/PAY 条目（历史/另案）、`docs/guides/**`、`docs/checklists/**`、`.specify/presets/**`、`specs/**`（本 change 无 Spec，故 Spec 验收表不更新）、代码/测试/运行时（纯文档，不声称测试通过）；release_status: NOT RELEASE
- 取代: 不取代 2026-11-28 对 GOV-TIERING-01 的第 1 轮 FAIL；本条为同一 change 第 2 次 review FAIL。按宪法 20 `:42`，治理文本属文档类，FAIL 不计数，由人类直接裁决（重写/修改/放弃）；本 FAIL 不触发高风险 2-FAIL 停止，但 B-1/B-2 未闭前不得批准、不得合入、不得按本 diff 修订 live 宪法/AGENTS。
- 阻断项: **B-1 自检前置与 2026-11-28 人类决定冲突，且无台账授权**：AGENTS `:37` 新增“所有工件送审/报批前，作者必须自检（不过不送审）”，其内容即 2026-11-28 人类决定（台账 `:69-74`）撤回的 v3.2.0 `§5 自检 bullet`（“撤回 AGENTS v3.2.0（§5 自检 bullet）与 EVID；不再以‘加一条规则’方式处理审查效率问题，改为结构性修订（宪法 6 + AGENTS §2 按工件风险分级）”）。本 change 以新 change_id `GOV-TIERING-01` 在 §2 重新引入同一硬规则，EVID `:23` 称“人类 2026-11-28 明确要求保留”为 [TODO]（台账无该人类决定/批准记录），作者自述不能作为证据（宪法 6/7）；且“一个 change 只解决一个问题”（宪法 20 `:40`）被 tiering + 自检两件事打破。即便假设人类授权，“不过不送审”仍无可验证判据/记录，EVID 的指标不覆盖自检，违反宪法 18 `:36`“无数据不把假设写成硬规则”。违反宪法 15/16/18/20、AGENTS §4/§5。
**B-2 治理文本“1 轮”与宪法 9/20 的复跑/裁决口径仍未闭合**：AGENTS 表 `:35` 把治理文本定为“1，无三者即 PASS”，而同节 `:27` 与宪法 20 `:42` 说文档类“FAIL 不计数，由人类直接裁决（重写/修改/放弃）”；宪法 9 `:18` 要求“作者一次修完，只复跑失败项+diff”。三条合读，治理文本 FAIL 后若人类选“修改”，`1 轮`未说明修改稿是否重审；按字面可不再经独立审查即报批，违反 Governance `:88`“作者起草、审查者审查、人类批准”与宪法 6 `:15` 独立审查。另宪法 20 `:42` 的“文档类”未定义（AGENTS `:27` 才限定为 runbook/索引/治理文本），高风险契约的 Spec/ADR 也可被主张为“文档类”而绕开 2-FAIL 停止；与 EVID `:12` 非目标“不降低…跨服务/迁移/状态机…审查要求”冲突。违反宪法 6/9/20、Governance `:88`、AGENTS §2/§3。
- 非阻断注记（按 2026-11-28 人类裁定 `:76-81`，规则文件的版本分类/EVID 格式/三件套/工作树隔离等记账问题只作注记，不据此 FAIL）：① 两文件版本头仍 v3.1.0（宪法 `:1`/`:89`、AGENTS `:1`/`:3`），EVID `:6` 却称 MINOR；批准无法绑定唯一修订版本（且改 20 的 2-FAIL 范围是否属“重定义原则/MAJOR”未说明）。② EVID `:21` 称宪法 9/12 含安全/数据完整性/AC 语义，实际 9 `:18`/12 `:24` 只列资金/库存/履约/权限/跨服务/迁移/状态机；6 `:15` 的新枚举与 9/12 不是同一集合，一致性表“是”不成立；建议声明 6 为审查路由清单、9/12 为阻断/证据清单，或同步 9/12。③ EVID `:24` 称“台账未改”，但 `docs/review-tracking.md` 在工作树中已改（第 1 轮 FAIL 条目 + 本条），声明不实。④ EVID `:11` 的“6 轮 FAIL” [TODO]（未在台账/证据中定位）；`:16` 停止条件“文档类 2 个 change 后平均轮次未降到 ≤1”在 runbook/索引/非规范文档不进入独立审查后近乎恒真；`:15`“高风险类保持 ≥1 轮”亦近乎恒真；`:14-16` 未写 baseline；宪法 18 `:36` 的“先试点”未落实（EVID 是事后停止条件，不是试点），且 `docs/guides/review-protocol.md:73-78`（非规范）要求试点有效后再写进 AGENTS/宪法。⑤ 未写宪法 20 `:43` 要求的 invariant map（保留/替换/退役/延后）；EVID 的“改动”/一致性表不能替代。⑥ 工作树未隔离（`docs/ops.md`、未跟踪 ADR addendum 属另案；台账另有他 change 条目），`base..head` 只能靠 blob/sha 绑定；台账亦无本 change 的作者提交条。⑦ `.specify/memory/constitution.md:15` 的“只看逻辑/纰漏/冲突”未写明与宪法 11/13/15 证据条款的关系（按人类裁定作记账注记，但建议正文澄清）。; 待办: 作者一次修 B-1/B-2（移除或经台账人类决定重新授权“自检前置”，并把它从本 change 拆出；明确治理文本 FAIL 后修改稿的重审规则与“文档类”定义，确保高风险契约 Spec/ADR 不被归入文档类；补正 EVID 的一致性表/指标/试点/invariant map 与版本分类）。修后只复跑 B-1/B-2 + diff；B-1/B-2 未闭前不得批准、不得合入、不得按本 diff 修订 live 宪法/AGENTS。本 change 无 Spec，验收表不改。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表；本裁决不迁移 AC 状态。检查类型: 静态文档一致性；证据路径: 宪法 `:15`/`:42`、AGENTS `:27-37`、EVID `:11-24`、台账 `:69-81`）
- 验证: 2026-11-28，HEAD `64cedcc`，工作树；`git status --porcelain`、`git diff --stat 64cedcc`、`git diff --check`（exit 0）、`git diff 64cedcc -- .specify/memory/constitution.md AGENTS.md`（sha256 `d331faad…`）、`git hash-object`（AGENTS `f3daa8d`、宪法 `625559c`）、`shasum -a 256`（AGENTS `ec9e65d8…`、宪法 `5de05079…`、EVID `16b9640f…`、台账 `a5e35276…`）、grep/read 静态核对；未跑测试（Spec 阶段纯文档，不声称测试通过）。独立 oracle: 宪法/AGENTS 的 base `64cedcc` 原文与工作树 delta、2026-11-28 人类决定（台账 `:69-81`）、EVID、`git diff`；非作者自述。
- 受影响 INV / baseline_impact: 资金=无（无代码/schema/API/资金路径；治理路由未降低资金类高风险审查）、库存=无、履约=治理路由受影响（6/AGENTS 新高风险枚举含履约；业务 INV-01…52 无变化）、权限=无、跨服务=无、迁移=无、状态机=无（治理状态载体与 AC 状态权威未改；宪法 4/5/10/11/19 未改）；安全/数据完整性/AC 语义=仅审查路由新增，无业务 INV/代码变化。baseline_impact: 若按本 diff 接受，宪法 6/20 与 AGENTS §2 的审查路由/停止规则将改变（高风险 2 轮、runbook/索引/非规范文档不进独立审查、治理文本 1 轮、作者自检前置），影响后续所有 change 的审查强度与证据负担；但 B-1/B-2 未闭，且版本未升、EVID 一致性表与部分声明不实，批准无法绑定唯一 baseline，故 baseline 不可接受。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 审查裁决: GOV-TIERING-01 - 宪法 6/20 + AGENTS §2 按工件风险分级（工作树；FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-gov-tiering`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（实际 HEAD `64cedcc`；被审字节：`AGENTS.md` blob `056b251`/sha256 `76d9c086…`、`.specify/memory/constitution.md` blob `7fdfd05`/sha256 `b87d2e83…`；工作树另含 `PAY-OPS-REPLAY-01` 的 `docs/ops.md`、未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md` 及台账既有 GOV-DOC-SELFCHECK-01/PAY 条目，不在本审查范围）
- Spec 和 ADR: 无（治理变更，按宪法 Governance；本 change 不需要 Spec/ADR）；被审 `.specify/memory/constitution.md` 6 `:15`（末句新增）、20 `:42`（限定）；`AGENTS.md` §2 `:27-37`（风险路由表 + 作者自检前置）；两文件版本头仍为 v3.1.0（宪法 `:1`/`:89`、AGENTS `:1`/`:3`）
- 结论: FAIL; 范围: 只审上述两文件相对 `64cedcc` 的工作树 delta 及其与宪法 6/7/9/12/16/18/19/20、Governance `:87-89`、AGENTS §0/§1/§2.1/§3/§4/§5/§6 的一致性；未覆盖: `docs/ops.md`、`docs/adr/0007-amd1-addendum-ops-nowb.md`（另案 `PAY-OPS-REPLAY-01`）、`docs/review-tracking.md` 既有 GOV-DOC-SELFCHECK-01/PAY 条目（历史/另案）、`docs/guides/**`、`docs/checklists/**`、`.specify/presets/**`、`specs/**`（本 change 无 Spec，故不更新 Spec 验收表）、代码/测试/运行时（纯文档，不声称测试通过）；release_status: NOT RELEASE
- 取代: 无（不取代本日 GOV-DOC-SELFCHECK-01 的各条目；该 change 已被人类撤回，v3.2.0 仅历史）
- 阻断项: **B-1 高风险枚举漏“履约”（及安全/数据完整性）**：宪法 6 `:15` 新增句与 AGENTS §2 表 `:33` 把高风险列为“资金/库存/权限/跨服务/迁移/状态机/AC 语义”，但宪法 9 `:18` 与 12 `:24` 明确把“履约”与资金/库存等并列为高风险（12 要求并发/故障证据，9 要求阻断未解决不得 PASS），AGENTS §2.1 `:50`、§3 `:86`、§5 `:124` 也列履约；新枚举把履约移出高风险，履约类改动可被路由为非高风险/弱审查，与 9/12 冲突。另宪法 7 `:16` 要求“安全/数据完整性”风险阻断，新枚举未含。违反宪法 6/7/9/12、AGENTS §2.1/§3/§5。
**B-2 AGENTS §2 停止口径自相矛盾**：§2 `:27` 仍写“同一问题 2 次 review FAIL 停止/分类/重置”（未限定高风险），新表 `:34` 把 runbook/索引/非规范文档排除独立审查、`:35` 把治理文本定为“1 轮”，宪法 20 `:42` 又把 2-FAIL 停止限定为“仅限高风险契约/代码；文档类不计数，由人类直接裁决”；同一节对文档类给出三种口径，且“1 轮”与宪法 9 `:18` 的“作者一次修完、只复跑失败项+diff”未衔接（FAIL 后能否复跑/谁裁决不明）。违反宪法 20/9、AGENTS §2 内部一致性。
**B-3 新硬规则缺宪法 18/20 要求的目标/指标/试点/停止条件**：AGENTS `:37` 新增“所有工件送审/报批前，作者必须自检（不过不送审）”硬门槛（含文档一致性表），宪法 6 `:15` 同时改写审查强度；但仓库无 `GOV-TIERING-01` 的 EVID/plan/试点记录（`grep -rn GOV-TIERING-01` 0 命中，`docs/collab/qc-reports/` 无本 change 证据），未写可验证收益、停止条件、目标/非目标/指标，也无试点数据。宪法 18 `:36` 要求“从最小增量开始，写明可验证收益与停止条件；无数据不把假设写成硬规则”，宪法 20 `:44` 要求“大改先写目标/非目标/可验证指标；无指标不做流程重写”；“不过不送审”无可验证判据。违反宪法 18/20。另该自检段基本复现 2026-11-28 人类决定已撤回的自检规则（是否重新引入需人类明确批准），且本 change 自身未附它要求的一致性表。; 待办: 作者一次修 B-1..B-3（高风险枚举与 9/12/7 对齐——补履约/安全/数据完整性并明确 AC 语义与履约的关系；统一 AGENTS §2 `:27` 与 `:34-35`、宪法 20 `:42` 的停止口径并定义 FAIL 后复跑；按宪法 18/20 补目标/非目标/可验证收益/指标/试点/停止条件，或从本 change 移除“自检前置”硬规则另案试点）；修后只复跑失败项+diff；B-1..B-3 未闭前不得批准、不得合入、不得按本 diff 修订 live 宪法/AGENTS。本 change 无 Spec，验收表不改。
- 非阻断注记（记账/登记类，按台账 2026-11-28 人类裁定的规则文件审查标准只作注记，不据此 FAIL）：① 新增规则未按宪法 Governance `:88` 分类/升版，宪法仍 v3.1.0、AGENTS 仍 v3.1.0，批准无法绑定唯一修订版本；② 无 `GOV-TIERING-01` 的 EVID（AGENTS §5 要求治理变更证据放 `docs/collab/qc-reports/`）、无作者提交条；③ 工作树未隔离（`docs/ops.md`、未跟踪 ADR addendum 属 `PAY-OPS-REPLAY-01`，台账另有他 change 条目），`base..head` 只能靠 blob/sha 绑定；④ 宪法 6 `:15` 的“只看”未写“记账问题作非阻断注记”，与宪法 11/13/15 的关系建议在正文澄清；⑤ `docs/guides/review-protocol.md` §5/§7 的试点风险分级含履约且要求“试点有效后再写进 AGENTS/宪法”，但该指南为非规范参考，不作为本裁决依据。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表；本裁决不迁移 AC 状态。检查类型: 静态文档一致性；证据路径: 宪法 `:15`/`:42`、AGENTS `:27-37`）
- 验证: 2026-11-28，HEAD `64cedcc`，工作树；`git status --porcelain`、`git diff -- .specify/memory/constitution.md AGENTS.md`、`git diff --stat`/`--numstat`、`git diff --check`（exit 0）、`git hash-object`/`shasum -a 256`（AGENTS `056b251`/`76d9c086…`，宪法 `7fdfd05`/`b87d2e83…`）、`grep -rn GOV-TIERING-01`（0）、grep/read 静态核对；未跑测试（Spec 阶段；纯文档，不声称测试通过）。独立 oracle: 宪法 base `64cedcc` 的 6/7/9/12/16/18/19/20/Governance 原文、AGENTS base 的 §2.1/§3/§5 原文、`git diff` 的实际 delta；非作者自述。
- 受影响 INV / baseline_impact: 资金=无、库存=无、履约=治理路由受影响（B-1：新高风险枚举漏履约，与宪法 9/12 冲突；业务 INV-01…52 无变化）、权限=无、跨服务=无、迁移=无、状态机=无（业务/治理状态载体均未改）；baseline_impact: 若按本 diff 接受，宪法 6/20 与 AGENTS §2 的审查路由/停止规则将改变（高风险 2 轮、runbook/索引/非规范文档不进独立审查、治理文本 1 轮、作者自检前置），影响后续所有 change 的审查强度与证据负担；无代码/DB/API/AC 变更，不影响既有 Spec 已验证 AC。但 B-1..B-3 未闭，故 baseline 不可接受。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 审查裁决: GOV-DOC-SELFCHECK-01 - AGENTS §5 作者送审前自检（按 2026-11-28 人类裁定重审；PASS）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-gov-selfcheck-r4`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（实际 HEAD `64cedcc`；被审字节：`AGENTS.md` blob `7139aa3`/sha256 `cbd3f54a…`、EVID sha256 `5c3cf500…`、本台账 r4 写入前 sha256 `c61bc37d…`；工作树另含 `PAY-OPS-REPLAY-01` 的 `docs/ops.md` 与未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md`，不在本审查范围）
- Spec 和 ADR: 无（治理变更，按宪法 Governance；本 change 不需要 Spec/ADR）；被审 `AGENTS.md`（v3.1.0 -> v3.2.0；`:1`/`:3` 版本头 + §5 `:116` 新 bullet，净增 1 行）、`docs/collab/qc-reports/EVID-2026-11-28-GOV-DOC-SELFCHECK-01.md`、本文件作者提交条及 2026-11-28 人类裁定（规则文件审查标准）；宪法 v3.1.0 未改（sha256 `8fe82329…`）
- 结论: PASS; 范围: 按 2026-11-28 人类裁定只校验逻辑/纰漏/冲突：AGENTS delta 与宪法 Governance `:88`/6/7/9/11/13/15/17/18/19/20、AGENTS §1/§2.2/§3/§4/§5/§6、EVID 及台账条目的关系；未覆盖: `PAY-OPS-REPLAY-01` 的 `docs/ops.md`/`docs/adr/0007-amd1-addendum-ops-nowb.md`（另案）、代码/测试/运行时（纯文档，不声称测试通过）、`docs/guides/**`、`.specify/presets/**`、`specs/**`（本 change 无 Spec，Spec 验收表不更新）；release_status: NOT RELEASE
- 取代: 2026-11-28 审查裁决: GOV-DOC-SELFCHECK-01 - AGENTS §5 作者送审前自检（最小版；FAIL）的结论/阻断效力（按同日人类裁定重审；r3 条目保留为历史）
- 阻断项: 无（本范围）。非阻断注记（按人类裁定只作记账，不得据此 FAIL）：① EVID `:26` 将删除的“状态放 README”句对应“上一次 FAIL 的 B-2/B-3”，实际对应 r2 B-2；r2 B-3 是硬规则/试点，引用不精确。② 作者提交条称 `base..head`“仅 `AGENTS.md` 净增 1 行 + EVID”，同工作树实际另有 `M docs/ops.md`、`M docs/review-tracking.md`、未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md`；作者已声明后两者属另一 change，本审不纳入。③ 2026-11-28 人类裁定条目未按 AGENTS §4 全字段记录（缺级别/阶段/base..head/Spec/ADR/AC 位移），也未写期限；作为本次重审的输入有效，但建议人类在合入/后续治理变更中补记，避免与 AGENTS §3/§5 证据条款并存产生歧义。; 待办: 人类批准/合入 AGENTS v3.2.0 并在合入提交补 `Reviewed-by`；本 PASS 不是 Release。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表，本裁决不迁移任何 AC 状态。检查类型: 静态文档一致性；证据路径: `AGENTS.md:116`、EVID、本台账）
- 验证: 2026-11-28，HEAD `64cedcc`，工作树；`git status --porcelain`、`git diff -- AGENTS.md docs/review-tracking.md`、`git diff --stat`/`--check`、`git hash-object`+`shasum -a 256`（AGENTS blob `7139aa3`；宪法与 HEAD 一致）、`git diff --word-diff=porcelain`、grep/read 静态核对；未跑测试（Spec 阶段；纯文档，不声称测试通过）。独立 oracle: 宪法 Governance `:88`/6/7/9/11/13/15/17/18/19/20、AGENTS §1/§2.2/§3/§4/§5/§6 原文、2026-11-28 人类裁定、EVID `DOC-CONSISTENCY-01`/`GOV-V3-HARDEN-01` 先例；非作者自述。
- 受影响 INV / baseline_impact: 资金=无、库存=无、履约=无、权限=无、跨服务=无、迁移=无、状态机=无（delta 仅 AGENTS 版本头 + §5 一条作者流程 bullet；无代码/schema/RPC/迁移/资金路径；未改状态权威、角色、状态载体，宪法 19；业务 INV-01…52 无变化）。baseline_impact: 若接受，AGENTS 基线由 v3.1.0 升到 v3.2.0，新增“作者送审前自检（不过不送审）”门槛与文档类一致性表交付负担；首轮 blocker 数/首轮 PASS 率为收益指标，EVID 已写停止条件。无代码/DB/API/AC 变更，不影响既有 Spec 已验证 AC。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 审查裁决: GOV-DOC-SELFCHECK-01 - AGENTS §5 作者送审前自检（最小版；FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-gov-selfcheck-r3`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（实际 HEAD `64cedcc`；被审字节：`AGENTS.md` blob `4e63218`/sha256 `35604a38…`、EVID sha256 `94517af9…`；工作树另含 `PAY-OPS-REPLAY-01` 的 `docs/ops.md` 与未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md`，不在本审查范围；审查期间另一 change 的文件集合发生过变化）
- Spec 和 ADR: 无（治理变更，按宪法 Governance；本 change 不需要 Spec/ADR）；被审 `AGENTS.md`（v3.1.0 -> v3.1.1；`:1`/`:3` 版本头 + §5 `:116` 新 bullet）、`docs/collab/qc-reports/EVID-2026-11-28-GOV-DOC-SELFCHECK-01.md`、本文件作者提交条（下方）；宪法 v3.1.0 未改（`git status` 无 M），无 Spec/ADR 修订
- 结论: FAIL; 范围: 只审上述 AGENTS delta、EVID 与台账登记，及其与宪法 Governance `:88`/11/13/15/18/19/20、AGENTS §2.2/§4/§5 `:107-116`、既有治理先例（`DOC-CONSISTENCY-01` PATCH v3.0.1 证据三件套；`GOV-V3-HARDEN-01` v3.1.0 分类/收益-停止条件）的一致性；未覆盖: 代码/测试/运行时（纯文档，不声称测试通过）、`PAY-OPS-REPLAY-01` 的 `docs/ops.md`/`docs/adr/0007-amd1-addendum-ops-nowb.md`（另案）、`docs/guides/**`、`.specify/presets/**`；本 change 无 Spec，故 Spec 验收表不更新；release_status: NOT RELEASE
- 取代: 无（不取代 2026-11-28 对 v3.2.0 的 FAIL；本条是同一 change 第二次 review FAIL，按宪法 20 触发停止/分类/重置）
- 阻断项: **B-1 版本/分类自相矛盾**：AGENTS `:1`/`:3` 同时写 `v3.1.1` 与 `MINOR：§5 增作者送审前自检`；EVID `:6`/`:7`/`:22` 写“MINOR：AGENTS 新增一条操作规则”“v3.1.0 -> v3.1.1”“版本分类 MINOR … 是（宪法 Governance：新增规则=MINOR）”。按宪法 Governance `:88`，新增规则=MINOR（应升 minor 位）；先例 `AGENTS v3.0.1` 是“无新规则”的 PATCH（`docs/collab/qc-reports/EVID-2026-11-28-DOC-CONSISTENCY.md:9,16`），`v3.1.0` 是新增规则。v3.1.0→v3.1.1 是 patch 位却标 MINOR，批准无法绑定唯一分类/版本；r2 B-1 未闭。违反宪法 Governance `:88`、AGENTS `:1`/`:3`。
**B-2 交付证据缺 AGENTS §5/宪法 11/13 要件**：EVID 只有目标/非目标、收益指标/停止条件、一致性表、取舍（`:10-26`），没有 base..head/HEAD、diff、验证命令、【测试范围】【未覆盖范围】，也没有“纯文档、未跑测试”的显式声明；AGENTS §5 `:111` 要求 diff + 测试日志绑定 HEAD + 三件套，`:115` 缺一项即证据不足退回。Spec 阶段不要求已提交 HEAD（宪法 11），但草案仍须绑定被审字节并写三件套；先例 DOC-CONSISTENCY EVID `:8`/`:45-62` 已给格式。r2 B-4 未闭。违反宪法 11/13、AGENTS §5。
**B-3 EVID 一致性表与事实不符**：表 `:22` 称“版本分类 MINOR … 是”，与 v3.1.1 矛盾（见 B-1）；表 `:23` 称“宪法 4/5、`specs/README.md`、台账均未改”，但 `docs/review-tracking.md` 正被本 change 修改（`git status` M；本轮新增 9 行作者条目），“台账均未改”不成立；`:26` 又把被删的“状态放 README”句归为“上一次 FAIL 的 B-2/B-3”，实际对应 r2 B-2（B-3 是硬规则/试点问题）。该表是本 change 自定的“文档类一致性表”交付物，自身不一致，不能作为“已自检”的证据。违反宪法 15/11、AGENTS §5 `:116`（跨文档同义句对齐/一致性表）。
**B-4 工作树/台账登记不隔离且声明不实**：作者提交条的 base..head 行（下方）称 `base..head`“仅 `AGENTS.md` 净增 1 行 + EVID”；实际同一工作树还有 `M docs/ops.md`、`M docs/review-tracking.md`、未跟踪 `docs/adr/0007-amd1-addendum-ops-nowb.md`，且审查期间 ADR/Spec 文件从 modified 变为 untracked/new。r2 B-4 的待办“把本 change 从 PAY 工作树隔离”未完成；`base..head` 不能隔离到本 change，台账/证据也没有 blob/hash 绑定，无法复核“被审字节=提交字节”。违反 AGENTS §2.2、§5 `:113`、宪法 11。; 待办: 作者按 B-1..B-4 一次修复（分类/版本一致；EVID 补 base..head/HEAD 绑定、diff/验证、三件套并声明纯文档未跑测试；一致性表逐行对照事实；隔离本 change 的 base..head 或用 blob/hash 精确绑定并修正台账“仅”声明）。**本条为同一 change 第二次 review FAIL，按宪法 20 停止第三版局部补丁，转人类分类（实现错误/证据不足/设计问题/契约缺口/环境）并重置；B-1..B-4 未闭前不得批准、不得合入。**
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表；本裁决不迁移任何 AC 状态。检查类型: 静态文档一致性；证据路径: `AGENTS.md:116`、EVID、台账）
- 验证: 2026-11-28，HEAD `64cedcc`，工作树；`git diff -- AGENTS.md docs/review-tracking.md`、`git hash-object`/`shasum -a 256`、`git status --porcelain`、`git diff --check`、grep/read 静态核对；未跑测试（Spec 阶段不要求；纯文档不声称测试通过）。独立 oracle: 宪法 Governance `:88`/11/13/15/18/19/20、AGENTS §2.2/§4/§5 原文、EVID `DOC-CONSISTENCY-01`（PATCH v3.0.1 + 【测试范围】/【未覆盖范围】/【取舍】 + base..head）与 `GOV-V3-HARDEN-01`（v3.1.0 新规则 + 收益/停止条件）；非作者自述。
- 受影响 INV / baseline_impact: 资金=无、库存=无、履约=无、权限=无、跨服务=无、迁移=无、状态机=无（delta 仅 AGENTS 版本头 + §5 一条作者流程 bullet；无代码/schema/RPC/迁移/资金路径；未改状态权威、角色、状态载体，宪法 19；业务 INV-01…52 无变化）。baseline_impact: 若按本提交接受，AGENTS 增加作者送审前自检门槛并改变后续交付证据负担；但当前版本号/分类矛盾、EVID 一致性表与事实不符、证据缺三件套与 base..head 绑定，且工作树混入另一 change，批准无法绑定唯一 AGENTS 版本/被审字节，故 baseline 不可接受。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 人类决定: 撤回 GOV-DOC-SELFCHECK-01 v3.2.0 修订

- Actor / Reviewed-by: lead（记录人类方向） / human（2026-11-28）
- 结论: 撤回 AGENTS v3.2.0（§5 自检 bullet）与 EVID；不再以“加一条规则”方式处理审查效率问题，改为**结构性修订**（宪法 6 + AGENTS §2 按工件风险分级）。AGENTS 回到 v3.1.0。
- 取代: 本日 GOV-DOC-SELFCHECK-01 的提交/裁定/PASS 条目仅作历史，不再生效
- 待办: 结构性修订提案（作者起草→审查→人类批准）

### 2026-11-28 人类裁定: GOV-DOC-SELFCHECK-01 - 规则文件审查标准

- Actor / Reviewed-by: lead（记录人类方向） / human（2026-11-28 裁定）
- 结论: 对**规则文件**（宪法/AGENTS）变更，审查只校验**逻辑、纰漏、冲突**三类；三者皆无即判 **PASS**。版本分类、EVID 格式、三件套、工作树隔离等记账问题只作**非阻断注记**，不得据此 FAIL。业务 Spec/ADR/代码仍按原标准。
- 取代: 本日 `GOV-DOC-SELFCHECK-01` r3 FAIL 中 B-1（版本位）与 B-2/B-3/B-4（证据/一致性表/隔离）作为阻断的效力；内容类问题（若有逻辑/纰漏/冲突）仍阻断。
- 待办: 按本标准重审本 change。
### 2026-11-28 作者提交: GOV-DOC-SELFCHECK-01 - 作者送审前自检（最小版）

- Actor / Reviewed-by: lead（作者） / pending（待独立审查）; 级别: 治理变更; 阶段: Spec; base..head: `64cedcc..工作树`（仅 `AGENTS.md` 净增 1 行 + EVID）
- Spec 和 ADR: 无（治理变更）；`AGENTS.md` §5；EVID `docs/collab/qc-reports/EVID-2026-11-28-GOV-DOC-SELFCHECK-01.md`
- 结论: 提交审查（不碰宪法、不加硬规则、不动状态归属）；release_status: NOT RELEASE
- 取代: 本日两次被撤回的 `GOV-DOC-SELFCHECK-01` 草案（v3.2.0 与净减版）
- 阻断项: 无（待审）; 待办: 独立审查；PASS 后人类合入
- AC 位移: 无

### 2026-11-28 审查裁决: GOV-DOC-SELFCHECK-01 - 宪法 4/5 + AGENTS §0/§5 自检规则（工作树；FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `reviewer-gov-selfcheck-r2`（独立 subagent，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `122a2aa..工作树`（实际 HEAD `4df9604`；被审字节：`AGENTS.md` blob `c050580`/sha256 `c74fc3da…`、`.specify/memory/constitution.md` blob `d48d11c`/sha256 `8efc093c…`；`git diff -- AGENTS.md .specify/memory/constitution.md` sha256 `ab21dd6e…`。同一工作树另含 `PAY-OPS-REPLAY-01` 的 ADR/`docs/ops.md`/SPEC-0002/台账未提交改动，不在本审查范围）
- Spec 和 ADR: 无（治理变更，按宪法 Governance；本 change 不需要 Spec/ADR）；被审 `AGENTS.md`、`.specify/memory/constitution.md`（工作树；宪法 v3.1.0 文本被改写但版本号未升）
- 结论: FAIL; 范围: 只审上述两文件相对 `122a2aa` 的工作树 delta（宪法 4/5 `:10-11`、AGENTS §0 `:12`、§5 `:117`）及其与宪法 Governance `:88-89`/5/18/19/20、AGENTS §2.3 `:57-58`、`specs/README.md:3/8/10-12`、台账既有治理变更先例的一致性；未覆盖: 代码/测试/运行时（纯文档，不声称测试通过）、`.specify/presets/**` 与 `docs/guides/**`（`1247d64`/`4df9604` 已提交、另案）、`PAY-OPS-REPLAY-01` 工作树改动（另案 FAIL）、`docs/adr/**`/`docs/ops.md`；本 change 无 Spec，故 Spec 验收表不更新；release_status: NOT RELEASE
- 取代: 无
- 阻断项: **B-1 版本/修订分类缺失**：宪法 `:1`/Governance `:89` 与 AGENTS `:1`/`:3` 仍为 v3.1.0，但 delta 重写了宪法 4/5 并删除旧 4 的 `0001 historical/0002 active/sdd historical`、旧 5 的 `0002 AC 状态以 §15 为准` 等规范性文本，未按 Governance `:88` 给出 MAJOR/MINOR/PATCH 分类与升版；AGENTS §0 `:12` 自设“修订须写明删除/合并”，本次无删除/合并记录。违反宪法 Governance、20、AGENTS §0/§5。
**B-2 状态唯一来源自相矛盾（治理状态机/高风险）**：新宪法 4 `:10` 同时写“状态只在权威 Spec 的验收状态表”与“Spec 的版本/状态以 `specs/README.md` 与台账为准”；宪法 5 `:11` 仍写“验收状态只在权威 Spec 的验收状态表；运行状态（裁决、冻结、批准、Release）只在 `docs/review-tracking.md`”；AGENTS `:12` 写“状态放 `specs/README.md` 与台账”；`specs/README.md:3` 写“状态/版本以 Spec YAML 为准”。同一问题四个答案；AGENTS `:12` 把 README 新增为状态载体，与宪法 5/19（状态只落 Spec 验收表与台账、不新增状态载体）冲突。另 AGENTS `:57-58` 仍保留 `0001`/`0002`/`sdd-struct-align-01` 状态，与 `:12`“本文件只放稳定规则”自相矛盾——按本 diff 新增的 §5 自检规则 `:117`，这正是“声明与正文矛盾”，应判重写。违反宪法 4/5/10/11/19、Governance。
**B-3 新硬规则无试点/目标/指标/停止条件**：AGENTS `:117` 新增“文档类首轮 FAIL 若为‘声明与正文矛盾’，判重写，不交补丁版”，并把“文档类附一致性表”等设为“不过不送审”的硬门槛；本次治理变更未写目标/非目标/可验证指标、可验证收益与停止条件，也无试点数据；且“判重写”与宪法 9 的有界复审（作者一次修完、只复跑失败项+diff）和 2 轮上限/人类分类未定义衔接。违反宪法 18、20、9。
**B-4 证据与登记缺失**：仓库内 `GOV-DOC-SELFCHECK-01` 0 命中（tracked + untracked），`docs/collab/qc-reports/` 无本 change 的 EVID；无【测试范围】【未覆盖范围】【取舍】、无文档类一致性表、无收益/停止条件、无台账条目（change_id 未登记）。提交 head 又把本 change 与已 FAIL 的 `PAY-OPS-REPLAY-01` 工作树混在一起，`base..head` 不可隔离。违反宪法 11/13、AGENTS §4/§5/§2。
**B-5 删除未写 invariant map**：宪法 20 要求“旧文本只作来源；先写 invariant map（保留/替换/退役/延后）”；本 delta 删除/替换宪法 4/5 的状态指定与 §15 指针，未给出保留/替换/退役/延后映射（`0001`/`0002`/`sdd-struct-align-01` 指定散落在 AGENTS `:57-58` 与 `specs/README.md:10-12`，但未声明何处保留/退役）。违反宪法 20、AGENTS §0。; 待办: 作者一次修 B-1..B-5（版本/分类、单一状态权威、删除/合并与 invariant map、自检规则的试点/指标与 9 的衔接、EVID+一致性表+台账登记并把本 change 从 PAY 工作树隔离）；修后只复跑失败项+diff；B-1..B-5 未闭前不得批准、不得合入、不得按本 diff 修订 live 宪法；本 change 无 Spec，验收表不改。
- AC 位移: 无（治理变更；未改任何 Spec 的 AC 文本/§15/§17 验收表，本裁决不迁移任何 AC 状态）。受影响的是“状态权威规则”本身（B-2），不是 AC 状态；若 B-2 修法改为移动状态权威，需在下一轮列 SPEC-0001 §17（historical）与 SPEC-0002 §15 的旧/新权威路径，本裁决不预判。
- 验证: 2026-11-28，HEAD `4df9604`，工作树；`git diff 122a2aa`、`git diff -- AGENTS.md .specify/memory/constitution.md`、`sha256sum`/`git hash-object`、`git grep`/`grep`、`git status --porcelain` 静态核对；未跑测试（Spec 阶段不要求；纯文档不声称测试通过）。独立 oracle：宪法 Governance `:85-89`/5/18/19/20 原文、AGENTS §0/§2.3/§4/§5 原文、`specs/README.md:3`、台账既有治理变更先例（`DOC-CONSISTENCY-01` 的 EVID 含版本分类 PATCH v3.0.1 + 收益/停止条件（宪法 18）；`GOV-V3-HARDEN-01` 的 v3.1.0 分类与复审）。
- 受影响 INV / baseline_impact: 资金/库存/履约/权限/跨服务/迁移=无（纯治理文档，无代码/schema/RPC/迁移/资金路径）；**状态机（治理）=有**：AC 状态机（未验证/有引用/已验证）与运行状态（裁决/冻结/批准/Release）的唯一来源、写入者与载体——受影响条款：宪法 4/5/10/11/19、Governance；业务 INV-01…52 无变化。baseline_impact: 若按本提案接受，README 成为第三处状态权威、AC/运行状态唯一来源被改写，并给审查流程加“首轮 FAIL 即重写”的硬规则；未经升版批准将使宪法 v3.1.0 文本与版本号不一致，后续 change 的“状态唯一来源”证据无法绑定唯一宪法版本（高风险/状态机阻断未闭）。本审查不改文本/版本/AC 状态；无代码阶段，release_status NOT RELEASE。

### 2026-11-28 审查裁决: PAY-OPS-REPLAY-01 - reset 后 ADR DRAFT 2.0 + SPEC-0002 v1.12 NOWB 登记（FAIL）

- Actor / Reviewed-by: `reviewer-opsman-r3`（独立 subagent，未参与写作） / `pending（人类分类/批准）`; 级别: 契约变更; 阶段: Spec; base..head: `122a2aa..工作树`（实际 HEAD `4df9604`；被审 ADR blob `750aa1c`、SPEC blob `d984011`、`docs/ops.md` blob `1c1da36`；作者工作树只改这三份 + 本台账；`1247d64`/`4df9604` 的 `.specify/**`/`docs/guides/**`/`.gitignore` 是无关 speckit 变更，不在本审查范围）
- Spec 和 ADR: `docs/adr/0007-amd1-addendum-ops-manual.md` **DRAFT 2.0**（工作树；未提交）；`specs/0002-payment-settlement-admission/spec.md` **v1.12 DRAFT**（工作树）；`docs/ops.md`（同批 TCC token 修正）；基线 `specs/0001-fulfillment-quantity-split/spec.md` v1.6 §16.2/§16.3、SPEC-0002 v1.11 AC-61/62/S20/§15.2、ADR-0007 Rev 2.3、`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.6、台账 2026-11-27 C+A/ruling 6 与 2026-11-28 reset 决定
- 结论: FAIL; 范围: **只审 reset 决定后的 DRAFT 2.0（覆盖范围/能力边界/S6/re-arm/abandon/release 边界/演练/INV）与 SPEC-0002 v1.12 3.1 登记、`docs/ops.md` 同批 TCC 修正，及其与 SPEC-0001 v1.6 §16.2/§16.3、SPEC-0002 v1.11 AC-61/62/S20/§15.2、ADR-0007 Rev 2.3、HEAD 代码/迁移/台账事实的一致性**；未覆盖: AC-27/27A/61/62 的代码实现与测试复跑、D1–D11 在本 HEAD 的执行、`docs/ops.md` 正文逐条验收、AC-50/69…72、`cmd/refund-commitment-release` 行为审查、`.specify/**`/`docs/guides/**` speckit 变更；release_status: NOT RELEASE
- 取代: 2026-11-28 对 DRAFT 1.1 的 FAIL 仅作 reset 依据保留；本条是 reset 重写后的首次审查，不是第三次局部补丁，不自动沿用 2 次 FAIL 的停止判定；未闭合的高风险仍阻断
- 阻断项: **B-1 reset 范围未落实（AC-61 残留）**：ADR `:5`/`:20` 只覆盖 `AC-27-NOWB-01` 终态①/②并明说 DLQ/租约重放（AC-61/LIVE）不属本 ADR，但 `:38` §2（AC-61/AC-27-LIVE-01 定位）、`:45-55` §3（仍保留 1–7 重放步骤）、`:57-62` §4（AC-61 租约）、`:110-124` §8 D1–D4（AC-61 演练）、`:128`（AC-61/62 仍按 Reviewer 证据登记）继续给 AC-61/62 规程与验收；与 2026-11-28 reset 决定“范围只到 NOWB；LIVE 另立；先写能力边界”冲突。SPEC-0002 `:900` 3.1 又以“§1–§9、§12”整体登记为 NOWB 规范入口（§2/§3/§4/§8 含 AC-61），登记范围与 §0 覆盖声明不一致。违反宪法 3/5/20、附录 B（范围/决策/验收映射）、AGENTS §2.1/§3。
**B-2 AC-27 状态/豁免未闭合**：ADR `:128` 仍称 2026-11-27 C+A waiver 允许 D1–D11+Reviewer 后把 AC-27 标 `AC-VERIFIED`；`:10` 已改为“仅豁免工具入口、不预设 AC-27 状态”，`docs/ops.md:943-951` 仍称“AC-27 may be marked AC-VERIFIED only after D1–D11 + Reviewer”，与 2026-11-27 台账 ruling 6（AC-27 退回 AC-REF；C+A 未 formalized；`docs/review-tracking.md` `ROLLOUT 11 rulings` B-3 与 `GOV-CONVERT-01` B-3）、SPEC-0001 v1.6 §16.3（四项未关不得 AC-VERIFIED；`:881`）、SPEC-0002 §15.2 AC-27 仍“有引用”（`:1106`）冲突。AC 状态只能由审查者写；waiver 未在台账写范围/期限/不变量即不得据此升级。违反宪法 5/10/15/17。
**B-3 代码/命令引用不实（可达性）**：ADR `:61` 称自动永久路径在 `workers.go:858-888`；实际 `internal/services/aftersales/workers.go:858-888` 是零元完成/claim，自动永久释放 pending/额度在 `:944-1000`（`releasePendingForAfterSaleTx` `:953`）。`:96` 称“`workers.go:980` 起”会释放，实际 `:980` 已是 metric 注释，释放发生在 `:953`；`:83` 写 `refund_applications.admission_result` 保持 `REVIEW`，实际持久值为 `REVIEW_REQUIRED`（`migrations/order/0017_refund_batch_ledger.sql:56`、`internal/services/order/refund_admission.go:25`/`tcc_admission.go:202`、SPEC-0002 S20 `:90`）。`:96` 的 `INSERT after_sale_logs('OPS_NOWB_ABANDON', remark=...)` 缺 `after_sale_id/from_status/to_status`（列见 `migrations/aftersales/0001_init.sql:31-41`；runbook `docs/ops.md:1119-1122` 已给正确列），按 ADR 正文不可执行。违反附录 A 可达性（文件:行号）、宪法 11/14、AGENTS §5。
**B-4 S6/D6 证据口径冲突（资金/履约高风险）**：ADR `:69-73` §5.1 只接受 `shipments/shipment_events` 的 `CANCELLED`（并要求 `order_no+fulfillment_group_no`），无记录 → 停止 re-arm 转 abandon；但 `:119` D6 期望“re-arm SHIPPED → POST”，`docs/ops.md:1095` 与 `scripts/drill-ops-replay.sh:222,391-414` 接受 `SHIPPED` 证据并映射 POST，`docs/ops.md:1159` D8 也接受 `SHIPPED` 作 D6 证据。ADR 未定义“SHIPPED 是否可作为 re-arm 证据/与 CANCELLED 冲突时的优先级”，同一场景可被 §5.1 判 abandon、被 D6/drill 判 POST。违反 AC-27-NOWB-01 终态①、INV-38、宪法 7/12、附录 A。
**B-5 SPEC-0002 版本身份/登记基线不一致**：YAML `:4/:8` 为 `draft`/`PAY-OPS-REPLAY-01`、标题 `:18` 为 v1.12，但表头 `:23` 日期仍 2026-11-26、`:24` change_id 仍 `PAY-AC50-REVIEW-01`、`:29` 依据仍 SPEC-0001 **v1.5**、`:897` 仍称“v1.5 继续有效且文本不变”（0001 实为 v1.6，AC-27A 正文已改；`SPEC-0002-REF-SYNC-01` 仍开）。批准无法绑定唯一版本/change_id；违反宪法 5/11/15、AGENTS §4。3.1 只登记 `AC-27-NOWB-01`，未登记 SPEC-0001 AC-27/AC-27A 的当前值（0001 §16.2/§16.3；§15.2 AC-27 行），与 reset 声称的影响面不一致。
**B-6 runbook 与 ADR/已批准基线冲突（同批未闭）**：`docs/ops.md:943-951` 仍授权 AC-27 AC-VERIFIED（见 B-2）；`:1046-1048` 的 S6 证据只要求 `shipments` CANCELLED/`shipment_events` “belongs to the order”，未按 ADR `:70` 要求 join `shipments` 同时匹配 `order_no+fulfillment_group_no`，错组事件仍可被接受；`:1095/:1159` 与 B-4 同。本批只修 TCC token（`:1140`），其余 runbook 冲突未修；ADR `:13` 又声明“不写 runbook 正文”。若 ADR 为规范入口、runbook 为执行文本，两者必须同批一致，否则 ops 按 runbook 会绕过 S6 组证明/AC-27 状态控制。违反宪法 3/11/15、AC-27/AC-62/INV-38。; 待办: 作者一次修 B-1..B-6；修后只复跑失败项+diff；B-1..B-6 未闭前不得批准、不得进入代码阶段、不得据本 ADR 标 AC-VERIFIED；B-2/B-6 的 `docs/ops.md` 修正由 Developer 同批或收窄登记；B-4/B-6 的 S6 证据口径必须由 Spec/ADR 统一定稿（runbook/drill 不得单方面扩展或收窄；不得只留在 D6/drill）
- AC 位移: 无（Spec 阶段，本裁决不迁移任何 AC 状态）。SPEC-0001 **AC-27 有引用 -> 有引用**（`specs/0002-payment-settlement-admission/spec.md:1106`；检查类型 测试/可观测指标；证据 `internal/services/order/ops_replay_convergence_test.go:55,145,182,220-295`、`internal/services/order/ac27a_closure_integration_test.go:20,158-220`、`docs/ops.md:941-1210`、`scripts/drill-ops-replay.sh`；本审查未复跑）；SPEC-0001 **AC-27A 有引用 -> 有引用**（同 §15.2 AC-27 行；检查类型 测试；证据 `ac27a_closure_integration_test.go:20-151,158-220`；本 ADR 未覆盖 AC-27A，未复跑）；SPEC-0002 **AC-61 有引用 -> 有引用**（`:1082`；检查类型 可观测指标；证据 `docs/ops.md`、`internal/services/order/ac50_review_audit_fault_test.go:18`；ADR 声明不属本 change，状态不因本草案改变）；SPEC-0002 **AC-62 已验证 -> 已验证（无位移）**（`:1083`；既有 code review `TestReleaseCommitment*`/`REV-PAY-SETTLE-01-T3.2.md`；本 Spec 审查不复跑、不重新认证；ADR 只定义 release 边界，不改 AC-62）。**不标任何“已验证”。**§15 表不改（无位移）。
- 验证: 2026-11-28，HEAD `4df9604`，工作树；`git diff 122a2aa`/`git hash-object` + `git grep`/`grep` 静态核对 ADR/SPEC/ops.md 与代码/迁移/台账；未跑测试（Spec 阶段不要求）、未复跑 D1–D11/AC-27/27A/61/62（代码阶段才要求）；独立 oracle：已批准 SPEC-0001 v1.6 §16.2/§16.3、SPEC-0002 v1.11 S20/AC-61/62/§15.2、ADR-0007 Rev 2.3、migrations/代码事实、台账 2026-11-27 C+A/ruling 6 与 2026-11-28 reset 决定；非作者自述。
- 受影响 INV / baseline_impact: INV-01（`orders.status` 不由退款/关闭写）、INV-38（组级隔离/组关闭；S6 错组）、INV-42（退款申请不丢失/可恢复）、INV-43（先准入后打款）、INV-44（`reservation_state` 不作关闭输入；释放归 Inventory）、INV-45（permit 终态/承诺释放纪律）、INV-51（`REVIEW_REQUIRED` 有界、自动不收敛、唯一人工 re-arm）、INV-52（分类不用取消副作用）；权限=AC-62/D-24（无独立 INV 编号，ADR §12 已写明）；跨服务=Order/AfterSales/Fulfillment/ops/Payment（integration owner 见 ADR §12）；迁移=无（ADR 硬边界）；状态机=S20 admission（REVIEW_REQUIRED→PENDING_REMOTE 仅人工 re-arm）、S15 承诺（RESERVED→RELEASED 仅授权）、`refund_batches`（MANUAL_HOLD→ADMITTING）、task（PENDING→FAILED_PERMANENT 仅人工）。baseline_impact: 若按本提案接受，会把 AC-61/LIVE 规程夹带进 NOWB 登记、把 AC-27 状态/豁免重新打开、并以未定的 S6 SHIPPED 口径影响组关闭/退款准入（资金/履约/权限/跨服务高风险）；本审查不改代码/schema/AC 状态；当前无代码阶段 PASS，release_status NOT RELEASE。

### 2026-11-28 审查裁决: PAY-OPS-REPLAY-01 - ops-manual ADR DRAFT 1.1 + SPEC-0002 v1.12 链接提案（FAIL；同一 change 第二次 FAIL）

- Actor / Reviewed-by: `reviewer-opsman-r2`（独立 subagent，未参与写作） / `pending（人类分类/批准）`; 级别: 契约变更; 阶段: Spec; base..head: `f225f12..工作树`（实际 HEAD `f225f12`；被审 ADR blob `69c5cc0`、SPEC blob `d03ef90`；作者工作树修改仅 `docs/adr/0007-amd1-addendum-ops-manual.md` 与 `specs/0002-payment-settlement-admission/spec.md`，另加本条台账）
- Spec 和 ADR: `docs/adr/0007-amd1-addendum-ops-manual.md` **DRAFT 1.1**（footer 仍 `DRAFT 0.1`）；`specs/0002-payment-settlement-admission/spec.md` **v1.12 DRAFT 提案**（标题/YAML 仍 `approved` v1.11）；基线 `specs/0001-fulfillment-quantity-split/spec.md` v1.6 §16.2/§16.3（approved 2026-11-28；§17 historical）、SPEC-0002 v1.11 AC-61/62/§15.1/§15.2、`docs/adr/0007-payment-settlement-admission.md` Rev 2.3、`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.6（ACCEPTED 2026-11-26）、`docs/ops.md:941-1210`
- 结论: FAIL; 范围: **只审 DRAFT 1.1 对 DRAFT 1.0 的 B1–B9 关闭情况、其规范内容、SPEC-0002 v1.12 的 Addendum 登记，以及与 SPEC-0001 v1.6 §16.2/§16.3、SPEC-0002 v1.11 AC-61/62/§15.2、ADR-0007 Rev 2.3、`docs/ops.md`、HEAD 代码/迁移事实的一致性**；未覆盖: AC-27/27A/61/62 的代码实现复跑、D1–D11 drill 在本 HEAD 的执行、`docs/ops.md` 正文逐条验收、AC-50/69…72、`cmd/refund-commitment-release` 行为审查；release_status: NOT RELEASE
- 取代: 无（2026-11-28 对 DRAFT 1.0 的 FAIL 保留；本条是同一 change/同一问题的第二次 FAIL）
- 阻断项: **B-1 版本身份/状态自相矛盾**：ADR `:5` 写 `DRAFT 1.1`、`:162` 仍写 `DRAFT 0.1`；SPEC 表 `:22` 写 `v1.12 DRAFT 提案`，标题 `:17` 与 YAML `:2-5` 仍为 `approved`/`version: 1.11`/`updated_at: 2026-11-26`；ADR Status 又称“B1–B9 整改”，而 B2/B4/B5/B8 未闭。批准记录无法绑定唯一版本，违反宪法 5/11/15、AGENTS §4。**B-2 AC-27 状态/基线未闭合（上轮 B2）**：ADR `:9` 契约基线仍引 SPEC-0001 **v1.5**（现行为 v1.6 §16.2/§16.3，approved 2026-11-28）；`:10` 已改为“仅豁免工具入口、不预设 AC-27 状态”，但 `:128` 仍称“C+A waiver 允许 D1–D11 + Reviewer 后把 AC-27 标 AC-VERIFIED”，`docs/ops.md:941-948` 同口径；与 `specs/0001-fulfillment-quantity-split/spec.md:866-881` §16.2/§16.3（四项未关不得 AC-VERIFIED）、`specs/0002-payment-settlement-admission/spec.md:1106` AC-27 仍“有引用”、台账 2026-11-27 B-3/ruling 6（AC-27 退回 AC-REF；C+A 未 formalized）冲突。违反宪法 3/5/10/15/17；AC 状态只能由审查者写。**B-3 代码引用错误（上轮 B4）**：ADR `:61` 称自动永久路径在 `workers.go:858-888`，实际自动永久释放 pending/额度在 `internal/services/aftersales/workers.go:943-1000`（858-888 是零元完成/claim）；`:101` 的 `ensureRefundTaskTx` 已改 `1000-1014`、`:83` 已改 `REVIEW_REQUIRED`、`:86` 已补列，但 `:61` 未修。违反附录 A 可达性（文件:行号）、宪法 11、AGENTS §5。**B-4 S6 组证明/重放证据未闭合（上轮 B5）**：§5.1 `:69` 已要求 `order_no+fulfillment_group_no`，但 `:70` 仍只要求 `shipment_events.status='CANCELLED'` + “`shipment_no` 对应 `shipments.order_no`”，未要求 `fulfillment_group_no`（`shipment_events` 只有 `shipment_no`，组在 `shipments.fulfillment_group_no`；`migrations/fulfillment/0002_shipment_events.sql:1-10`、`0003_group_shipments.sql:1-6`），错组事件仍可被接受；§8 D6 `:119` 期望“re-arm SHIPPED→POST”，但 §5.1 只接受 CANCELLED 证据、未定义 SHIPPED 证据/授权（`docs/ops.md:1032-1055` 要求 exact `order_no+group_no`；`scripts/drill-ops-replay.sh` 的 `S6_GROUP_MISMATCH`/D5b/D10b 拒绝错组）。违反 INV-38、AC-27-NOWB-01 终态①、宪法 7/12/附录 A；资金/履约高风险。**B-5 §3 前置不可达/AC-27-LIVE 映射未闭合（上轮 B8）**：`:49` 仍要求“task `DONE` + `order_refund_admissions` 仍 `PENDING_REMOTE` 或投影缺失”；`applyAfterSaleCompleted` 只更新 `order_fulfillment_groups.refund_state` 与 `order_shortage_cases`（`internal/services/order/aftersale_consumer.go:39-56`），task DONE 时 admission 已为 PRE/POST（INV-51/S20），该分支不可达；`:20` 虽改为“只重驱动组投影、不驱动准入”，但 §5.2 `:81` 的 re-arm UPDATE 只接受 `result='REVIEW_REQUIRED'`，普通 `PENDING_REMOTE` 无 re-arm 路径，AC-27-LIVE-01 的“重放收敛→PRE/关闭”没有端到端落点。违反附录 A 可达性/契约与异常恢复、AC-61、宪法 14。**B-6 SPEC-0002 登记范围过宽且缺 AC-27/27A（上轮 B1）**：`specs/0002-payment-settlement-admission/spec.md:900` 3.1 把 **AC-61/AC-62 整体**与 `docs/ops.md` 交给 Addendum §1–§9 作“规范入口”，但 ADR §0 `:20` 的“覆盖 AC-61”只覆盖 DLQ/租约重放，AC-61 的 30 分钟可见性/告警与每日对账、AC-62 的 release 幂等/冲突/对账不在 Addendum §1–§9（`:107` 明示 release 由 `cmd/refund-commitment-release` 执行）；同时未登记 SPEC-0001 **AC-27/AC-27A**（0001 §16.2/§16.3；SPEC-0002 §15.2 `:1106`）——而 Addendum §5/§6 正是 AC-27-NOWB-01 终态①/②。§12 `:171` 又指向“SPEC-0002 §11.3”（实际新增为 §11 3.1）与“ADR-0007 头部 addenda 清单”（头部只有 Supersedes/Related）。违反宪法 3/4、附录 A（单一权威/可达性）；不得用宽泛“规范入口”取代已批准 AC 条款。**B-7 runbook 与 ADR 冲突（上轮 B3/B4/B6 的 runbook 侧）**：`docs/ops.md:1140` 仍写 `ensureTccApplicationTx (TCC_APP_ABANDONED)`（仓库无该 code token；ADR `:97` 已改为 `MANUAL_HOLD`/`TCC_BATCH_REQUIRES_MANUAL_HANDLING`）；`docs/ops.md:941-948` 仍称演练+Reviewer 后可标 AC-27 AC-VERIFIED（与 B-2 同）；`docs/ops.md:1158-1161` 的 D8 接受 `SHIPPED` 作 D6 POST 证据（与 §5.1 只收 CANCELLED 冲突）。v1.12 3.1 使 ops.md 成为规范入口，未修前不得登记；ADR `:13` 的硬边界又声明不写 runbook 正文，需由 Developer 同批修或收窄登记。违反宪法 3/11/15；AC-27/AC-62。**B-8 受影响 INV 不完整**：§12 `:166` 只列 INV-01/38/44/45/51，遗漏 INV-42（退款申请不丢失/可恢复）与 INV-43（先准入后打款）；重放/abandon 直接依赖二者（`:47`、`:90`、`:94-101`）。权限维度仅引 AC-62/D-24，未给 INV 映射。违反 AGENTS §3（资金/履约/权限/跨服务必须写 INV）、宪法 12/附录 A。**上轮关闭情况**：B3（release 已实现）/B6（ADR 侧 TCC token）/B7（§12 INV/owner/baseline/崩溃窗口/关系）/B9（两步 abandon/release 与 AC-62 第三段、0001 §16.2 终态②一致）关闭；B1 仅部分落地（见 B-6）；B2/B4/B5/B8 未闭（见 B-2/B-3/B-4/B-5）。**2 次 FAIL 停止**：本 change 已在 2026-11-28 对 DRAFT 1.0 FAIL 一次，本次为同一 change/同一问题的第二次 FAIL；按宪法 20 与 AGENTS §2“同一问题 2 次 review FAIL 必须停止、分类并重置，不得用第三版局部补丁继续”。本清单供人类分类/重置；不得据此直接进入第三版局部补丁或代码阶段。; 待办: 人类按宪法 20 分类（设计问题/证据不足/契约缺口/环境）并决定重置方式；若重置后重走，需先修 B-1…B-8 且仅复跑失败项+diff；B-2/B-4/B-5/B-7/B-8 未闭前不得批准、不得进入代码阶段、不得据本 ADR 标 AC-VERIFIED；B-7 的 `docs/ops.md` 修正由 Developer 同批处理（ADR 不写 runbook 正文）
- AC 位移: 无（本裁决不产生任何 AC 状态迁移；Spec §15 验收表不改）。SPEC-0001 **AC-27 有引用 -> 有引用**（0001 §17 historical；当前值 `specs/0002-payment-settlement-admission/spec.md:1106`；检查类型 测试/可观测指标；证据 `internal/services/order/ops_replay_convergence_test.go:55,145,182,220-295`、`internal/services/order/ac27a_closure_integration_test.go:20,158-220`、`docs/ops.md:941-1210`、`scripts/drill-ops-replay.sh`）；SPEC-0001 **AC-27A 有引用 -> 有引用**（同 §15.2；`internal/services/order/ac27a_closure_integration_test.go:20-151,158-220`、`specs/0001-fulfillment-quantity-split/evidence/AC-27A-STATE-01/evidence.md`）；SPEC-0002 **AC-61 有引用 -> 有引用**（`spec.md:1082`；`docs/ops.md`、`internal/services/order/ac50_review_audit_fault_test.go:18`）；SPEC-0002 **AC-62 已验证 -> 已验证（无位移）**（`spec.md:1083`；prior code review `TestReleaseCommitment*`/`REV-PAY-SETTLE-01-T3.2.md`；本 Spec 审查不复跑、不重新认证）；SPEC-0002 **AC-69…72 无位移**。本审查不标任何“已验证”。
- 验证: 2026-11-28，HEAD `f225f12`，工作树；静态审查 + `git diff`/`git show`/`git grep`/`git hash-object` + migrations/schema/代码行号核对；未跑测试（Spec 阶段不要求）、未复跑 D1–D11（代码阶段才要求）；独立 oracle：已批准 Spec 文本（0001 v1.6 §16.2/§16.3、0002 v1.11 S20/AC-62）、migrations/代码事实、台账人类决定；非作者自述。
- 受影响 INV / baseline_impact: INV-01（`orders.status` 不由退款/关闭写）、INV-38（组级隔离/组关闭）、INV-42（退款申请不丢失）、INV-43（先准入后打款）、INV-44（`reservation_state` 不作关闭输入；释放归 Inventory）、INV-45（permit 终态/承诺释放纪律）、INV-51（`REVIEW_REQUIRED` 有界、自动不收敛、唯一人工 re-arm）；权限/跨服务/迁移/状态机：权限=AC-62/D-24（无独立 INV 编号，ADR 应写明）；跨服务=Order/AfterSales/Fulfillment（无新协议，integration owner 见 ADR §12）；迁移=无（ADR 硬边界）；状态机=S20 admission（REVIEW_REQUIRED→PENDING_REMOTE 仅人工 re-arm）、S15 承诺（RESERVED→RELEASED 仅授权）、`refund_batches`（MANUAL_HOLD→ADMITTING）、task（PENDING→FAILED_PERMANENT 仅人工）。baseline_impact: 若按本提案接受，将改变 AC-27/27A/61/62 的证据基础与人工处置口径（资金/履约/权限/跨服务高风险），并可能以过宽“规范入口”改写 AC-61/AC-62 的验收范围；本审查不改代码/schema/AC 状态；当前无代码阶段 PASS，release_status NOT RELEASE。

### 2026-11-28 人类决定: PAY-OPS-REPLAY-01 - 两次 FAIL 分类为“设计问题/契约缺口”，重置重写

- Actor / Reviewed-by: lead（作者，记录人类方向） / 无（人类分类，非审查）; 级别: 契约变更; 阶段: Spec; base..head: `f225f12..工作树`（两份草案已回退）
- Spec 和 ADR: `docs/adr/0007-amd1-addendum-ops-manual.md`（0.1 DRAFT 保留）；`specs/0002-payment-settlement-admission/spec.md` v1.11（未改）
- 结论: 分类：**设计问题/契约缺口**；重置为**新 ADR 重写**，范围只到 `AC-27-NOWB-01` 终态①/②（S6 组证明、re-arm、abandon/release 两步）；LIVE 另立；登记范围不再包 AC-61/62 整体；先写“replay 只修组投影、不能驱动准入”的能力边界。release_status: NOT RELEASE
- 取代: 本日 DRAFT 1.0 与 DRAFT 1.1 两次提案（均未提交、不生效）
- 阻断项: 无（当前无 live 改动）; 待办: 新 ADR 草案 + 能力边界；两条 FAIL 记录保留供重置引用
- AC 位移: 无（AC-27/27A/61/62 状态不变）

### 2026-11-28 审查裁决: PAY-OPS-REPLAY-01 - ops-manual ADR DRAFT 1.0 正式化提案（FAIL）

- Actor / Reviewed-by: `reviewer-opsman`（独立 subagent，未参与写作） / `pending（人类批准）`; 级别: 契约变更; 阶段: Spec; base..head: `cd34f70..工作树`（实际 HEAD `d0c265c`；被审 `docs/adr/0007-amd1-addendum-ops-manual.md` 工作树 blob `28ea223`，HEAD blob `4e8c218`；工作树仅此文件修改）
- Spec 和 ADR: `docs/adr/0007-amd1-addendum-ops-manual.md` DRAFT 1.0；基线 `specs/0001-fulfillment-quantity-split/spec.md` v1.6 §16.2/§16.3（approved 2026-11-28；§17 仍 historical）、`specs/0002-payment-settlement-admission/spec.md` v1.11 AC-61/AC-62/§15.1/§15.2/§15.3、`docs/adr/0007-payment-settlement-admission.md` Rev 2.3、`docs/ops.md:941-1210`；交叉参照 `docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.6、`scripts/drill-ops-replay.sh`
- 结论: FAIL; 范围: **只审 DRAFT 1.0 的规范内容、其引用的台账/代码事实，以及与 SPEC-0001 v1.6、SPEC-0002 v1.11、ADR-0007 Rev 2.3、`docs/ops.md` 的一致性**；未覆盖: AC-27/27A/61/62 的代码实现与复跑、D1–D11 drill 在本 HEAD 的执行、`docs/ops.md` 正文验收、AC-50/69…72、`cmd/refund-commitment-release` 行为审查; release_status: NOT RELEASE
- 取代: 无
- 阻断项: **B1** 契约变更只有 ADR、无 Spec 侧落地：工作树仅 ADR 修改；`specs/0002-payment-settlement-admission/spec.md:1080`（AC-61）仍只引 `docs/ops.md`；`:1104`（AC-27 行）、`specs/0001-fulfillment-quantity-split/spec.md:862-881`（§16.2/§16.3）未引用本 ADR；ADR §12 却称批准后 AC-27/27A/62 可直接引用 §1–§9。违反宪法 1/3/4/5 与 AGENTS §2.1 步 1（Spec 与 ADR 同批、ADR 由 Spec 链接）。作者声明受影响的 SPEC-0002 §15.3 并无任何 AC-27/61/62 豁免表述（`grep waiver/豁免` 仅 `:1032` 的 K-8，无关）；实际豁免在台账 `:1317-1343` 与 0001 §16.3。**B2** ADR 头部 Human decision、§8（`:128`）、§12（`:167`）仍称“C+A waiver 允许演练+Reviewer 后标 AC-27 AC-VERIFIED（expiry 2026-12-31）”：与已批准 SPEC-0001 v1.6 §16.3 `:881`（`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01`/`AC-27A-STATE-01` 未关闭前不得标 AC-VERIFIED）及 §16.2 `:866`（AC-50-FIX-01 阻断 AC-27）冲突；台账 `:1180-1181`（2026-11-27 B-3/ruling 6）已把 AC-27 退回 AC-REF 且称 C+A waiver 未 formalized；SPEC-0002 §15.2 `:1104` 当前 AC-27 仍“有引用”。违反宪法 3/5/10/17；AC 状态只能由审查者写，豁免须台账写范围/期限/不变量。**B3** §11 `:158` 称“AC-62 D-24 release 独立流程未实现”，与仓库事实冲突：`cmd/refund-commitment-release/main.go`、`internal/services/order/refund_commitment_release.go`、`refund_commitment_release_integration_test.go` 存在，SPEC-0002 §15.1 `:1081` AC-62 为“已验证”（`TestReleaseCommitment*`/`REV-PAY-SETTLE-01-T3.2.md`），ADR-0007 §5.6 `:692-700` 亦有 release 规范。违反宪法 11/15、附录 A 假设与不确定性，并构成 baseline_impact 误判。**B4** 代码/命令引用不实：§4 `:61` 称自动永久路径在 `workers.go:858-888`，实际自动永久释放 pending/额度在 `internal/services/aftersales/workers.go:945-985`（858-888 是零元完成/claim）；§6 `:101` 称 `ensureRefundTaskTx` 在 `workers.go:915-929`，实际 `:1000-1014`（915-929 是 `releaseRefundTask` 开头）；§5.2 `:83` 写 `refund_applications.admission_result` 保持 `REVIEW`，实际持久值为 `REVIEW_REQUIRED`（SPEC-0002 S20 `:90`/AC-69 `:455`；`tcc_settlement.go:46-48`）；§5.2 `:86` 的 `after_sale_logs('OPS_NOWB_REARM')` 缺 `after_sale_id/from_status/to_status`（`migrations/aftersales/0001_init.sql:31-41`），且 D5 无 task、未演练该写。违反附录 A 可达性（文件:行号）、宪法 11、AGENTS §5。**B5** §5.1 S6 证据规则过弱且含不存在事实：`:69` 只要求 `shipments.order_no` + `status='CANCELLED'`，未要求 `fulfillment_group_no`（`migrations/fulfillment/0003_group_shipments.sql:1-6` 已按组唯一）；`:70` `shipment_events` 无组维度；`:71` 接受“真实 `shipment.cancelled` 事件”，但 `internal/platform/events/registry.go:370-377` 无该事件，取消只写 `shipments.status`（`cancel_if_created.go`）无 outbox 事实。与已提交 `docs/ops.md:1046-1055,1151-1161`（exact `order_no+group_no`）、`scripts/drill-ops-replay.sh:216-222,382-388,518-528`（`S6_GROUP_MISMATCH`/D5b/D10b 拒绝错组）及 2026-11-27 人类 waiver 残余 #1（S6 group 由 authorizer 按 `order_no+group_no` 签字/归档）冲突；§8 D6 期望“re-arm SHIPPED→POST”，但 §5.1 不接受 SHIPPED 证据、§5.2 只要求 CANCELLED。若按 §12 让 AC 引用 §5，等于把组级 S6 控制弱化。违反宪法 7（资金/数据完整性必须阻断）、12、附录 A；AC-27-NOWB-01 终态①。**B6** §6 `:97`、§8 D11 `:124`、§10 M-2 `:147` 要求 `TCC_APP_ABANDONED`：仓库无该 token（`git grep` 仅文档，含已 WITHDRAWN 的 `0007-amd1-addendum-ops-replay.md`）；实际普通 TCC retry 在 `findTccBatchForResume` 因 batch `MANUAL_HOLD` 直接 `tccBatchManualError`（`internal/services/order/tcc_settlement.go:131-140,557-564`，`tcc_error=TCC_BATCH_REQUIRES_MANUAL_HANDLING`），`ensureTccApplicationTx` 对非 PENDING/PROCESSING 仅返回通用 `apperr.Failed`（`:824-836`）；D11 演练只断言 app/batch/commitment 行状态，未断言 retry 被拒（`scripts/drill-ops-replay.sh:449-475`），也不含该 token。违反宪法 11/13/15、附录 A（AC 可判定）、宪法 12（高风险负例）。**B7** 附录 B/AGENTS §3 必备项缺失：全文无 INV 编号（`grep INV` 为空），无 Integration owner、无 `baseline_impact`、无 5 个崩溃窗口与恢复所有者映射、无“取代哪条已批准 ADR”的明确声明（`取代` 只列 WITHDRAWN 文档，未说明与 ADR-0007 Rev 2.3 的关系/是否需父 ADR 升版或登记）；ADR-0007 头部 `:7-24` 的 addenda/Related 清单未登记本 ADR，SPEC-0002 §11.3 仍称 Rev 2.3 latest。违反附录 B、AGENTS §3（跨服务 integration owner/baseline_impact；资金/履约/权限/跨服务必须写 INV）、宪法 3。**B8** §3.1 `:49` 前置“task DONE + `order_refund_admissions` 仍 `PENDING_REMOTE` 或投影缺失”不可达：`applyAfterSaleCompleted` 只更新 `order_fulfillment_groups.refund_state` 与 `order_shortage_cases`（`internal/services/order/aftersale_consumer.go:39-56`），不写 admission；准入 PRE/POST 在退款前写入（INV-51/S20），task DONE 时 admission 不可能是 PENDING_REMOTE。故 §3 只能修组投影，不能实现 AC-27-LIVE-01 `:868` 的“重放收敛→PRE/关闭”；§0 `:20` 的覆盖声明与 §3 的实际能力不符。违反附录 A（可达性/契约与异常恢复）、AC-27-LIVE-01/AC-61、宪法 14。**B9** abandon 与 AC-62/S20“人工放弃”的映射未定义/冲突：SPEC-0002 S20 `:90,104` 与 AC-62 `:331` 把“人工放弃”定义为“AC-62/D-24 授权释放 + 申请记 FAILED_PERMANENT”，已批准的 `0007-amd1-addendum-ac50-nowaybill.md:586,602` 亦称“AC-62/D-24 授权释放旧 RESERVED 是唯一释放路径”；ADR §6 `:94-101`/§7 `:107` 则定义 abandon 不释放、release 是另一个独立动作，并称“不改 AC-62 语义”。这需要明确的两步模型并回 Spec（AC-62/S20/0001 §16.2 终态②）取得书面口径，否则 ops 按 ADR 执行 abandon 会与 AC-62 的“人工放弃→授权释放”冲突。违反宪法 3、附录 A；资金/额度高风险。HIGH RISK 未解决; 待办: 作者一次修 B1–B9；修后只复跑失败项+diff；B1/B2/B5/B6/B9 未闭合前不得进入代码阶段、不得批准、不得据本 ADR 标 AC-VERIFIED；B3/B4 需同步 `docs/ops.md:1140` 的同类错误（runbook 属交叉参照，不在本审查正文范围）；首轮 FAIL，未触发宪法 20 的 2 次停止
- AC 位移: 无（本裁决不产生任何 AC 状态迁移；Spec 验收表不改）。SPEC-0001 **AC-27 有引用 -> 有引用**（0001 §17 historical；当前值 `specs/0002-payment-settlement-admission/spec.md:1104`；证据 `internal/services/order/ops_replay_convergence_test.go:55,145,182,220-295`、`docs/ops.md:941-1210`、`scripts/drill-ops-replay.sh`）；SPEC-0001 **AC-27A 有引用 -> 有引用**（同 §15.2 行；证据 `internal/services/order/ac27a_closure_integration_test.go:20-151,158-220`、`specs/0001-fulfillment-quantity-split/evidence/AC-27A-STATE-01/evidence.md`）；SPEC-0002 **AC-61 有引用 -> 有引用**（`specs/0002-payment-settlement-admission/spec.md:1080`；`docs/ops.md`、`internal/services/order/ac50_review_audit_fault_test.go:18`）；SPEC-0002 **AC-62 已验证 -> 已验证**（`:1081`；`TestReleaseCommitment*`、`REV-PAY-SETTLE-01-T3.2.md`、`cmd/refund-commitment-release/main.go`）；SPEC-0002 **§15.3 无位移**（无 AC-27/61/62 行；`grep waiver/豁免` 未发现作者所称的豁免表述）
- 验证: 2026-11-28，HEAD `d0c265c`，工作树；静态审查 + `git show`/`git grep`/migration/schema 事实核对；未跑测试（Spec 阶段不要求），未复跑 D1–D11（本阶段不要求；代码阶段须复跑）；独立 oracle：已批准 Spec 文本、migrations/代码事实、runbook/drill 的显式断言，非作者自述。
- 受影响 INV / baseline_impact: INV-01（`orders.status` 不由退款/关闭写）、INV-38（组级隔离/组关闭）、INV-44（`reservation_state` 不作关闭输入；释放归 Inventory）、INV-45（permit 终态、释放纪律）、INV-51（REVIEW_REQUIRED 有界、自动不收敛、唯一人工 re-arm）；B9 另触 AC-62/INV-45 的承诺释放口径。baseline_impact: 若按提案接受，将改变 AC-27/27A/61/62 的证据基础与人工处置口径（资金/履约/权限/跨服务高风险）；本审查不改任何代码/schema/AC 状态，生产行为无变化；ADR §11 对 AC-62 的“未实现”误述会破坏已“已验证”的 AC-62 基线，未闭合前不得接受/Release。

### 2026-11-28 审查裁决: AC-27-OPS-CONV-01 - NOWB 终态① 收敛断言（SCOPED-PASS）

- Actor / Reviewed-by: `reviewer-ac27ops`（独立 subagent，未参与写作） / `pending（人类合入）`; 级别: 实现变更（test-only，无生产代码）; 阶段: 代码; base..head: `cd34f70..92cd38c`（被审实现提交 `8040776`；证据提交 `92cd38c`；实际复跑 HEAD `92cd38c`；工作树干净）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6（2026-11-28 批准）AC-27A / §16.2 `AC-27-NOWB-01`/`AC-27-LIVE-01`；`docs/adr/0005-fulfillment-quantity-split.md` Revision 1.3 §21；交叉参照 `specs/0002-payment-settlement-admission/spec.md` v1.11 AC-50/AC-69/AC-71；人工规程 `docs/adr/0007-amd1-addendum-ops-manual.md`（DRAFT 0.1）/`docs/ops.md:1044-1100`
- 结论: SCOPED-PASS; 范围: **只审新增 `TestOpsReplayNowbRearmConvergesToPre`（`internal/services/order/ops_replay_convergence_test.go:220-295`）的“REVIEW → 人工 re-arm → Fulfillment CANCELLED → 生产 `AdmitRefund` → PRE → 读模型组关闭 / `orders.status` 不变 / 0 Payment”代码路径，以及 OPS-P5b D1/D5 在本 HEAD 的复跑**；不含 AC-27/AC-27A 全量、`AC-50-FIX-01`、AC-62、NOWB 终态②、AC-61 人工重放入口、本 HEAD 的 D1–D11 drill、`make verify`/其它包；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无（本范围）。**未覆盖/证据边界（不阻断本范围 SCOPED-PASS，但阻断 AC-27/AC-27A 标“已验证”）**：① 本用例的 re-arm 是简化 SQL（`ops_replay_convergence_test.go:262-268`），未按 `docs/ops.md:1057-1075`/ADR ops-manual §5.2 做 `FOR UPDATE` + `version` CAS + `RowsAffected=1` + `review_rearm` 审计；S6 `CANCELLED` 在 re-arm 之后才由 `fakeFulfillmentPort` 设置（runbook 要求 S6 证据先行）; ② 重驱直调生产 `AdmitRefund`，fixture 无 AfterSales task/TCC batch（runbook `NO_REPLAY_DRIVER`；AC-27-LIVE-01 的人工重放入口依赖 2026-11-27 人类 waiver，见下）; ③ NOWB 终态②/AC-62 人工放弃未覆盖; ④ AC-27A IF 的“保持未关闭并告警”、迟到 `SHIPPED/RECEIVED` 重开/告警未覆盖; ⑤ 2026-11-27 人类 waiver（`PAY-OPS-REPLAY-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01`，expiry 2026-12-31）只免“cmd/ops 工具入口”，**不豁免**本审查的复跑；同日人类裁决 6 已把 AC-27 退回 AC-REF 且 C+A waiver 未 formalized，故不得据此把 AC-27 标 AC-VERIFIED; ⑥ 0001 §16.3 四项（`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01`/`AC-27A-STATE-01`）未全关；`AC-50-FIX-01` 的代码已有 REVIEW_REQUIRED 分支且 SPEC-0002 AC-50 已验证，但 0001 §16.3 未关闭，AC-27 仍不得 已验证; 待办: 若要把 AC-27-NOWB-01 终态① 升“已验证”，需补齐/复跑 runbook 的 S6-first + audit + version-CAS + 真实 driver，并由人类裁决 AC-27 的 waiver/状态。
- AC 位移: SPEC-0001 **AC-27 有引用 -> 有引用**（0001 §17 仍 historical，按宪法 5 不改；当前值在 SPEC-0002 §15.2 AC-27 行已补 `ops_replay_convergence_test.go:220-295` 证据；§16.2 `AC-27-NOWB-01` 终态① 有引用、终态② 未验证；`AC-27-LIVE-01` 有引用）；SPEC-0001 **AC-27A 有引用 -> 有引用**（无位移；AC-27A IF 告警/迟到 shipment/全量未复跑）；SPEC-0002 **AC-50/AC-69/AC-71 已验证 -> 已验证（无位移）**（test-only，无生产代码；full package 复跑仅作非回归，不重新认证）
- 验证: 2026-11-28，HEAD `92cd38c`，MySQL 8（容器 `mysql-unicorn`，`TEST_MYSQL_DSN=root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC`），NATS `nats://127.0.0.1:4222`，`GOFLAGS=-mod=readonly`，仓库本地 `GOCACHE=.gocache`：`go build ./...` PASS；`go vet ./internal/services/order` PASS；`go test ./internal/services/order -run 'TestOpsReplay' -count=1 -v` PASS（4/4，新增用例 1.12s）；`go test ./internal/services/order -count=1` PASS 245.017s。独立 oracle：生产 `AdmitRefund` 的 `finishRemoteAdmission`（`internal/services/order/refund_admission.go:939-965`）+ 生产读模型 `loadFulfillmentGroups`/`groupIsClosed`/`effectiveGroupStatus`（`internal/services/order/fulfillment_groups.go:93-140`、`internal/services/order/settlement.go:82-110`）+ 直接 `order_refund_admissions` 行断言；非作者自述。
- 受影响 INV / baseline_impact: INV-01（组关闭不写 `orders.status`；新用例复跑）、INV-38（S2 组级关闭投影）、INV-44（`reservation_state` 不作关闭输入；释放归 Inventory；本 change 0 release 断言）、INV-45（`CONSUMED` 不降级、`REVOKED` 终态；只读）、INV-51（`REVIEW_REQUIRED`/`PENDING_REMOTE` 不关闭、不写 PRE/不打款/不释放；新用例前半 + O1 既有负例）、INV-52（未改分类/未先取消再拒绝）；无 schema/迁移/写路径/跨服务协议/资金/权限变更。baseline_impact: 仅新增一个测试；无生产行为变化；无新增并发窗口（测试单线程；D9 并发 drill 未在本 HEAD 复跑）。

### 2026-11-28 审查裁决: AC-27A-STATE-01 - 有效 PRE 关闭谓词对齐（SCOPED-PASS）

- Actor / Reviewed-by: `reviewer-ac27a`（独立 subagent，未参与写作） / `pending（人类合入）`; 级别: 实现变更; 阶段: 代码; base..head: `dee75b0..9585a06`（实际 HEAD `9585a06`；被审实现提交 `16e472e`；证据提交 `9585a06`）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6（2026-11-28 批准）AC-27A 第 5/6 条与 IF；`docs/adr/0005-fulfillment-quantity-split.md` Revision 1.3 §21；交叉参照 `specs/0002-payment-settlement-admission/spec.md` v1.11 AC-50/AC-69/AC-71
- 结论: SCOPED-PASS; 范围: **只审 AC-27A 第 5 条“有效 PRE = `result = PRE_SHIP_REVOKED` 且 `state = result`”与第 6 条未关闭面的读模型派生实现**（`internal/services/order/fulfillment_groups.go:93-129` 的 EXISTS 增加 `a.state = a.result`；`internal/services/order/settlement.go:65-96` 注释对齐）；不含 AC-27A 全量验证、AC-27/AC-50/69/71 的重新认证、其它 §16.2 前置项；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无（本范围）。**未覆盖（不阻断本谓词 SCOPED-PASS，但阻断 AC-27A 全量“已验证”）**：AC-27A IF 的“保持未关闭并告警”在本实现中只有“未关闭”，无读模型/告警路径；迟到 `SHIPPED/RECEIVED` 重新打开/告警端到端；DLQ/AfterSales 租约丢失的 AC-61 人工重放窗口；AC-27 EARS-1/EARS-2 全量收敛；`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01`/`SPEC-0002-REF-SYNC-01` 仍开（§16.2）；`make verify` 全套（arch/dtm-contract/migrations-check/proto-guard）与其它包集成测试未跑；NATS 依赖用例（未设 `TEST_NATS_URL`）按既有 SKIP 逻辑跳过，不计 PASS；待办: 上述残余按 §16.2 owner/expiry 跟踪；AC-27A 保持 AC-REF，不得据此标“已验证”。
- AC 位移: SPEC-0001 **AC-27A 有引用 -> 有引用**（0001 §17 仍 historical，按宪法 5 不改；当前回归状态按本台账/0002 §15.2；检查类型: 测试；证据 `internal/services/order/ac27a_closure_integration_test.go:20-151,158-220`、`specs/0001-fulfillment-quantity-split/evidence/AC-27A-STATE-01/evidence.md`）；SPEC-0002 **AC-50/AC-69/AC-71 已验证 -> 已验证（无位移）**（本变更只改读模型派生，不触写路径；复跑相关 race 用例 PASS，不重新认证原验收）；SPEC-0001 **AC-27 有引用 -> 有引用**（§16.3 四项未全关；0002 §15.2 已更新证据行）。
- 验证: 2026-11-28，HEAD `9585a06`，MySQL 8（容器 `mysql-unicorn`，`TEST_MYSQL_DSN=...mall_integration_test`），`GOFLAGS=-mod=readonly`，仓库本地 `GOCACHE/GOMODCACHE`：`go build ./...` PASS；`go vet ./internal/services/order` PASS；`go test ./internal/services/order -run 'TestAC27|TestGroupRefundStateProjection|TestMultiGroupShadow' -count=1` PASS（含新增负例 `pre_ship_revoked_with_mismatched_state_stays_open`）；`go test ./internal/services/order -count=1` PASS 232.865s；`go test -race -p 1 ./internal/services/order -run 'TestAC27A|TestAC50Review|TestTCCReview|TestGroupRefundStateProjection|TestMultiGroupShadow' -count=1` PASS 27.015s。独立 oracle：AC-27A 正文“有效 PRE”谓词 + 直接种子 `order_refund_admissions` 行断言 `PreShipAdmission/groupIsClosed/effectiveGroupStatus`，以及真实 `AdmitRefund` 写路径正例；非作者自述。
- 受影响 INV / baseline_impact: INV-01（关闭不写 `orders.status`；正例复跑）、INV-38（S2 组级隔离投影）、INV-44（`reservation_state` 不作输入，释放归 Inventory）、INV-45（`CONSUMED` 不降级、`REVOKED` 终态；只读）、INV-51（`REVIEW_REQUIRED`/`PENDING_REMOTE` 不关闭）；无 schema/迁移/写路径/跨服务协议/资金/权限变更。baseline_impact: 仅 `result=PRE` 且 `state≠result` 的异常/存量行由“已关闭”变为“未关闭”（fail-closed），当前写路径不产生该组合（`refund_admission.go:523/551/557/952` 终态写均为 `result=state=PRE`）；无新增并发窗口（只读 EXISTS），以负例等价覆盖宪法 12。

### 2026-11-28 实现交付: AC-27-OPS-CONV-01 - NOWB re-arm 收敛断言（test-only，待审）

- Actor / Reviewed-by: lead（作者） / pending（待独立代码审查）; 级别: 实现变更（test-only）; 阶段: 代码; base..head: `cd34f70..8040776`
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6 AC-27A / §16.2；`specs/0002-…/spec.md` v1.11 AC-50/69/71；证据 `specs/0001-fulfillment-quantity-split/evidence/AC-27-OPS-CONV-01/evidence.md`
- 结论: 实现完成，待代码阶段独立审查；`AC-27-NOWB-01`/`AC-27-LIVE-01` 是否可关闭由审查者裁决；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无（待审）; 待办: 代码审查；AC-62/NOWB 终态 ② 与工具入口（人类已waive）不在本 change
- AC 位移: 无（作者不自标；待审查者）

### 2026-11-28 实现交付: AC-27A-STATE-01 - PreShipAdmission 只认有效 PRE（待代码审查）

- Actor / Reviewed-by: lead（作者） / pending（待独立代码审查）; 级别: 实现变更; 阶段: 代码; base..head: `dee75b0..16e472e`
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6 AC-27A；`docs/adr/0005-fulfillment-quantity-split.md` Rev 1.3 §21；证据 `specs/0001-fulfillment-quantity-split/evidence/AC-27A-STATE-01/evidence.md`
- 结论: 实现完成，待代码阶段独立审查；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无（待审）; 待办: 代码审查；存量 `result=PRE,state≠result` 审计归 §16.2 `AC-27-NOWB-01`
- AC 位移: 无（待审查者裁决）

### 2026-11-28 状态变化: PAY-SETTLE-01 - SPEC-0001 v1.6 批准后标回 historical

- Actor / Reviewed-by: lead（作者，按人类 2026-11-28 授权） / human（授权，非独立审查）; 级别: 契约变更; 阶段: Spec; base..head: `f1f7af1`（批准提交）..工作树
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md`（YAML `status: approved -> historical`；§17 注同步）；`specs/README.md` 索引 v1.5 -> v1.6
- 结论: 状态变化：approved -> historical（0001 不恢复 active；AC 状态不变）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: 实现阶段项见 §16.2（`AC-27A-STATE-01`、`SPEC-0002-REF-SYNC-01`、`AC-50-FIX-01`、`AC-27-NOWB-01`、`AC-27-LIVE-01`）
- AC 位移: 无（§17 表仍全 historical）

### 2026-11-28 人类批准: PAY-SETTLE-01 - SPEC-0001 v1.6 与 ADR-0005 Amendment 3（同批）

- Actor / Reviewed-by: lead（作者，记录人类批准） / reviewer-spec0001（第 3 轮 SCOPED-PASS）; 级别: 契约变更; 阶段: Spec; base..head: `f7430f1..工作树`（被审 spec blob `e24a7c0`、ADR blob `7944260`；批准提交只加批准元数据，规范正文不变）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6（approved）；`docs/adr/0005-fulfillment-quantity-split.md` Revision 1.3 / Amendment 3（accepted）
- 结论: 批准（Spec + 链接 ADR 同批）；B-1/B-2/B-3 关闭；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无（Spec/ADR 范围）；`AC-27A-STATE-01`、`SPEC-0002-REF-SYNC-01`、`AC-50-FIX-01`、`AC-27-NOWB-01`、`AC-27-LIVE-01` 仍为后续阶段项; 待办: 提交后标回 `historical` 并同步 `specs/README.md` 索引
- AC 位移: 无（批准不产生 AC-VERIFIED；0001 §17 仍 historical）

### 2026-11-28 审查裁决: PAY-SETTLE-01 - SPEC-0001 v1.6/ADR-0005 Amd3 第 3 轮复审（SCOPED-PASS）

- Actor / Reviewed-by: `reviewer-spec0001`（独立 subagent，未参与写作） / `pending（人类批准）`; 级别: 契约变更; 阶段: Spec; base..head: `f7430f1..工作树`（实际 HEAD `a8fc358`；spec blob `e24a7c0`；ADR blob `7944260`；实际 spec base `f7430f1:specs/0001-fulfillment-quantity-split/spec.md` blob `dc0e950`）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6 DRAFT；`docs/adr/0005-fulfillment-quantity-split.md` §21 Amendment 3 DRAFT（当前生效仍为 Revision 1.2）；交叉参照 `specs/0002-payment-settlement-admission/spec.md` v1.11
- 结论: SCOPED-PASS; 范围: **只复核第 2 轮 FAIL 的 B-4/B-5/B-6 修复**；B-1/B-2/B-3 内容不重开；B-4（AC-27A IF 有效 PRE 定义）、B-5（§16.3 base 改 `f7430f1:specs/...` `dc0e950`）、B-6（ADR `Normative` 条件化 + §16.5 B-1 改“DRAFT 修复完成/待批准生效”）均已修；release_status: NOT RELEASE
- 取代: 2026-11-28 审查裁决: PAY-SETTLE-01 - SPEC-0001 v1.6/ADR-0005 Amd3 第 2 轮复审（FAIL）的 **B-4/B-5/B-6 阻断**（第 2 轮的 B-1/B-2/B-3 内容结论保留；不替代人类批准）
- 阻断项: 无（**仅本 SCOPED-PASS 范围内的 B-4/B-5/B-6** 已修）；代码阶段 `AC-27A-STATE-01` 仍阻断 AC-VERIFIED（不在本 Spec 范围）；待办: ①人类批准 v1.6 + ADR-0005 Amendment 3（B-1 在批准前仍以 Revision 1.2 为准，ADR `Normative` 已写明）；②`AC-27A-STATE-01` 未修前 AC-27A 不得 AC-VERIFIED（`internal/services/order/fulfillment_groups.go:105-118` 未含 `state = result`）；③`SPEC-0002-REF-SYNC-01` 由 0002 下次升版同步 v1.6 引用（不得原地改 0002）；④`AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01` 仍开；⑤`AC-27A-STATE-01`/`SPEC-0002-REF-SYNC-01` 的 expiry 2026-12-31；⑥非阻断：§17 注仍写“待第 2 轮独立复审”，可在提交时改为“第 3 轮/待独立复审”；`specs/README.md` 索引在提交时同步 v1.6 状态
- AC 位移: 无状态迁移（SCOPED-PASS；不新增“已验证”）；SPEC-0001 AC-27 仍 historical（0001 §17），0002 §15.2:1104 有引用；SPEC-0001 AC-27A 仍 historical/有引用（v1.6 文本已改为“有效 PRE = `result=PRE` 且 `state=result`”；`AC-27A-STATE-01` 未修前不得 AC-VERIFIED）；SPEC-0002 AC-25（§15.2:1103 有引用）、AC-48（§15.1:1067 未验证）无位移；AC-50/62/69…71/72 后端（§15.1:1069/1081/1088-1091）仅照录 0002 原状态（本次 Spec 审查未复跑、不重新认证）

### 2026-11-28 人类决定: PAY-SETTLE-01 - 第 2 轮 FAIL 分类为“实现错误”（授权修复）

- Actor / Reviewed-by: lead（作者，记录人类方向） / 无（人类分类，非审查）; 级别: 契约变更; 阶段: Spec; base..head: `f7430f1..工作树`（v1.6 DRAFT；HEAD `a8fc358`）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6 DRAFT；`docs/adr/0005-fulfillment-quantity-split.md` §21 Amendment 3 DRAFT
- 结论: 分类：实现错误（作者起草/绑定错误），非设计问题（语义 `state = result` 与 ADR 路由已定）；授权一次修 B-4/B-5/B-6 后交第 3 轮，只复跑这三项 + diff; release_status: NOT RELEASE
- 取代: 无
- 阻断项: B-4/B-5/B-6（本轮修复）; 待办: 第 3 轮复审；B-1/B-2/B-3 内容不重开；`AC-27A-STATE-01`/`SPEC-0002-REF-SYNC-01` 仍为代码/文档阶段项
- AC 位移: 无（FAIL 不产生 AC 状态迁移）

### 2026-11-28 审查裁决: PAY-SETTLE-01 - SPEC-0001 v1.6/ADR-0005 Amd3 第 2 轮复审（FAIL）

- Actor / Reviewed-by: `reviewer-spec0001`（独立 subagent，未参与写作） / `pending（人类批准）`; 级别: 契约变更; 阶段: Spec; base..head: `f7430f1..工作树`（实际 HEAD `a8fc358`；spec blob `67b75d7`；ADR blob `c0d8db1`；实际 spec base `f7430f1:specs/0001-fulfillment-quantity-split/spec.md` blob `dc0e950`）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6 DRAFT；`docs/adr/0005-fulfillment-quantity-split.md` §21 Amendment 3 DRAFT；交叉参照 `specs/0002-payment-settlement-admission/spec.md` v1.11
- 结论: FAIL; 范围: 第 2 轮只复核上轮 B-1/B-2/B-3 的修复 + v1.6/ADR §21 的 diff；B-1/B-2/B-3 内容已闭合（B-1 待 ADR Amendment 3 人类批准后生效），但新增 B-4/B-5/B-6 阻断；release_status: NOT RELEASE
- 取代: 无
- 阻断项: **B-1** 内容闭合（ADR-0005 §21 DRAFT 准确追认 S1/S2/S3；待人类批准生效）；**B-2** 内容闭合（AC-27A 第 5/6 条含 `state = result`；实现缺口登记 `AC-27A-STATE-01`）；**B-3** 内容闭合（注含 `REVIEW_REQUIRED`；§16.3 引 v1.11；`AC50-OUTCOME-SPEC-SYNC` 关闭）。**B-4（新）** AC-27A 的 IF 条件为“`result` 不是 PRE”，但括注列了 `state ≠ result`；`result=PRE, state≠result` 时 IF 不触发，step 6 只判未关闭、无显式告警，AC 对“是否告警”不可独立判定（附录 A；B-2 的残余）。**B-5（新）** §16.3 的 base 写成 `4215b3c:docs/specs/...` `d08bf87`，实际 v1.6 base 是 `f7430f1:specs/...` `dc0e950`；从 `d08bf87` 起的 diff 会包含 §17 表/状态，不能证明“仅 B-1/B-2/B-3”（宪法 11、AGENTS §5）。**B-6（新）** ADR-0005 header 的 `Normative` 把 DRAFT §21 作为冲突优先，`Revision` 又说当前生效仍为 1.2；v1.6 §16.5 在 Amendment 3 批准前称 B-1“关闭”（宪法 3/16、AGENTS §4）。HIGH RISK 未解决; 待办: 作者一次修 B-4/B-5/B-6：AC-27A IF 条件与括注一致；§16.3 base 改为实际 blob；ADR header/§16.5 的 B-1 状态改为“DRAFT/待批准”；修后只复跑 B-4/B-5/B-6 + diff；未修前不得进入代码、不得 AC-VERIFIED
- AC 位移: 无状态迁移（FAIL）；SPEC-0001 AC-27 仍 historical（0001 §17），0002 §15.2:1104 有引用；SPEC-0001 AC-27A 仍 historical/有引用（0002 §15.2 同 AC-27 行；v1.6 文本加 `state = result`，但 `AC-27A-STATE-01` 未修前不得 AC-VERIFIED）；SPEC-0002 AC-25（§15.2:1103 有引用）、AC-48（§15.1:1067 未验证）无位移；AC-50/62/69…71/72 后端（§15.1:1069/1081/1088-1091）仅照录 0002 原状态（本次 Spec 审查未复跑、不重新认证）

### 2026-11-28 人类决定: PAY-SETTLE-01 - 授权 SPEC-0001 v1.6 在 historical 期内临时修 AC-27A

- Actor / Reviewed-by: lead（作者，记录人类方向） / 无（人类方向，尚无独立审查）; 级别: 契约变更; 阶段: Spec; base..head: `44a9ae9..4215b3c`（被审 v1.5 delta）+ 工作树 v1.6 DRAFT
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md` v1.6 DRAFT；`docs/adr/0005-fulfillment-quantity-split.md` Amendment 3（Revision 1.3，DRAFT）
- 结论: 批准（方向）：0001 在 historical 期内临时回到 approved 流程，仅修 QC delta 复审 FAIL 的 B-1/B-2/B-3；批准并第 2 轮复审 PASS 后标回 `historical`; release_status: NOT RELEASE
- 取代: 无
- 阻断项: B-1/B-2/B-3 待第 2 轮独立复审（本轮 DRAFT 已按 §16.5 修复）; 待办: v1.6 + ADR §21 审查；`AC-27A-STATE-01`（实现加 `state = result`）、`SPEC-0002-REF-SYNC-01`（0002 引用同步）
- AC 位移: 无（v1.6 DRAFT 未批准，AC 状态不改；0001 §17 historical 不变）

### 2026-11-28 审查裁决: PAY-SETTLE-01 - SPEC-0001 v1.5 QC delta 复审（FAIL）

- Actor / Reviewed-by: `reviewer-spec0001`（独立 subagent，未参与写作） / `pending（人类批准）`; 级别: 契约变更; 阶段: Spec; base..head: `44a9ae9..4215b3c`（被审 blob `d08bf87`；当前 HEAD `f7430f1`，0001 已迁 `specs/` 且 §17 标 historical）
- Spec 和 ADR: `specs/0001-fulfillment-quantity-split/spec.md`（被审正文 `4215b3c:docs/specs/0001-fulfillment-quantity-split.md`，blob `d08bf87`）；`docs/adr/0005-fulfillment-quantity-split.md` v1.2（accepted）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3；`docs/adr/0007-amd1-addendum-ac50-nowaybill.md` 0.5（accepted）；交叉参照 `specs/0002-payment-settlement-admission/spec.md` v1.11
- 结论: FAIL; 范围: 仅 SPEC-0001 v1.4→v1.5 delta（§4.1/§4.2/§6.6.1/§6.7/§7.1/§7.2/§7.5/§9 AC-27/AC-27A/§13/§14/§16）及其对 ADR-0005、ADR-0007 Rev 2.3/0.5、SPEC-0002 v1.11 的交叉影响；不含 R0.4 实现/代码、ADR 正文修订、0002 AC 代码复跑、0001 §17 historical 迁移; release_status: NOT RELEASE
- 取代: 无
- 阻断项: **B-1** 违反已接受 ADR-0005 §2.1/§3.1/§3.2.1：delta 把 `PAID→ALLOCATED` 触发改为“首组运单创建”（原“首组发货”）、把“G2 退款（未发）+G1 已发”的 S2 从 `PARTIALLY_SHIPPED` 改为 `SHIPPED`、把 S3 写者“退款撤许可”移除；§16.4 未要求 ADR-0005 升版/新 ADR（宪法 3、附录 A）。**B-2** AC-27A 第 5 条仅以 `result=PRE_SHIP_REVOKED` 关闭，未要求 `state=result`；与 SPEC-0002 v1.11 AC-69/S20（成功当且仅当 `state=result`，不得据 `result` 单独判定）、§11.2“且 state 已终态”冲突；base..head 内 `refund_admission.go` Tx1 已存在 `result=POST,state=PENDING_REMOTE` 的分离态，状态机/资金门禁（INV-45/INV-51）。**B-3** AC-27A 注“`result` 只允许 PRE/POST”及 §16.3/§13“AC-50 仍按 v1.10”与 v1.11 AC-69/INV-51 的持久值 `REVIEW_REQUIRED` 冲突；0002 §11.6/ADR 0.5 已登记 `AC50-OUTCOME-SPEC-SYNC`（PO/2026-12-31），但 delta 自身未载入该同步项且未引用 0.5。HIGH RISK 未解决; 待办: 作者一次修复 B-1/B-2/B-3：ADR-0005 升版或新 ADR；AC-27A 与 AC-69 的 `state=result` 对齐；v1.10→v1.11 引用与 `result` 枚举同步（或在 §16.2 登记 `AC50-OUTCOME-SPEC-SYNC` 并在台账登记）；修复后只复跑失败项+diff；修复前不得进入代码
- AC 位移: 无状态迁移（FAIL）；SPEC-0001 AC-27 v1.4 -> v1.5（text/读模型口径；0001 §17 historical；0002 §15.2:1104 有引用；证据 `internal/services/order/ac27a_closure_integration_test.go:20,156`）；SPEC-0001 AC-27A 新增（0001 §17 historical；0002 §15.2 同 AC-27 行“有引用”，为 R0.3-R1c 后续测试、非本 delta 绑定）；SPEC-0002 AC-25（§15.2:1103 有引用）、AC-48（§15.1:1067 未验证）无位移；AC-50/AC-62/AC-69…71/AC-72 后端（§15.1:1069/1081/1088-1091）仅照录 0002 表原状态（表内记“已验证”；本次 Spec 审查未复跑、不重新认证、不构成本 delta 的独立 oracle）；§15.2 AC-14/21/25/27/31/32 与 AC-22/28/29/30/35/37 状态照录

### 2026-11-28 审查裁决: GOV-V3-HARDEN-01 - 上轮 FAIL 修复复核（SCOPED-PASS）

- Actor / Reviewed-by: lead（作者） / reviewer-v31（独立 reviewer，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `6eb1933..52e4b90 + 工作树（4 文件）`
- Spec 和 ADR: 无（治理变更）；`AGENTS.md`; `.specify/memory/constitution.md`
- 结论: SCOPED-PASS; 范围: B1/B2/M1/M2/M3/m4/m6 修复复核；不含代码/测试/Spec AC; release_status: NOT RELEASE
- 取代: 无（补记 2026-11-28 人类决定: GOV-V3-HARDEN-01 的 independent review 状态：FAIL -> SCOPED-PASS）
- 阻断项: 无（B1/B2/M1-M3/m4/m6 已修）; 待办: m3/m7 非阻断遗留；v3.1.0 未做全量代码/AC 复核
- AC 位移: 无（治理变更，未改 AC 状态/§15/§17）

### 2026-11-28 人类决定: GOV-V3-HARDEN-01 - v3.1.0 核心加固

- Actor / Reviewed-by: lead (author, recording human direction) / reviewer-v31 (independent; FAIL -> SCOPED-PASS; see review entry above); 级别: 治理变更; 阶段: Spec; base..head: `6eb1933..52e4b90 + 工作树`
- Spec 和 ADR: `AGENTS.md`; `.specify/memory/constitution.md`
- 结论: 批准（人类方向）；独立 review FAIL；release_status: NOT RELEASE
- 取代: 无（历史提案：`docs/archive/2026-11-28-v3/GOV-V3-HARDEN-01.md`）
- 阻断项: B1/B2/M1-M3（复审见同日 SCOPED-PASS 条目）
- 收益/停止条件: 已验证 evidence 可绑定 committed HEAD；若 Spec 审查被要求豁免或证据不可绑定，停止扩规则
- AC 位移: 无

### 2026-11-28 审查裁决: DOC-CONSISTENCY-01 - B4 证据复核（PASS）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `rev-doc-cleanup`（独立 reviewer，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `db27510..工作树（未提交；HEAD=db27510）`
- Spec 和 ADR: 无（治理变更）；B4 证据：`docs/collab/qc-reports/EVID-2026-11-28-DOC-CONSISTENCY.md`（未跟踪，提交时必须纳入并回填最终 head）
- 结论: PASS; 范围: 仅 B4 证据（grep 已收窄至 5 个改动文件，0 命中；review-tracking 4 处例外已显式列出：本轮 review 条目 1、旧 2026-11-28 条目 2、历史段 1；`git status --short` 6 M + 1 ??）；B1/B2/B3 已消解，B5 出范围; release_status: NOT RELEASE
- 取代: 2026-11-28 审查裁决: DOC-CONSISTENCY-01 - 证据复跑（FAIL）
- 阻断项: 无（B4 已消解）; 待办: 提交时纳入 EVID 并回填最终 head；`SPEC-INDEX-01` 待登记
- AC 位移: 无（治理变更，未改 AC 状态/§15/§17 验收表）

### 2026-11-28 审查裁决: DOC-CONSISTENCY-01 - 证据复跑（FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `rev-doc-cleanup`（独立 reviewer，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `db27510..工作树（未提交；HEAD=db27510）`
- Spec 和 ADR: 无（治理变更）；复跑 B1–B5；本轮 diff：`.specify/memory/constitution.md`、`AGENTS.md`、`docs/guides/review-protocol.md`、`docs/guides/spec-kit.md`、`docs/collab/qc-reports/REV-2026-11-28-SPEC-LAYOUT.md`、`docs/review-tracking.md`；新增 `docs/collab/qc-reports/EVID-2026-11-28-DOC-CONSISTENCY.md`（未跟踪）
- 结论: FAIL; 范围: B1/B2/B3 已消解；B5 按作者声明留 `SPEC-INDEX-01`；B4 证据仍有可复现性/准确性问题; release_status: NOT RELEASE
- 取代: 2026-11-28 审查裁决: DOC-CONSISTENCY-01 - 文档术语/状态一致性收口（FAIL）
- 阻断项: B4（残余）EVID 的验证命令/结果与工作树不符：`grep -rn "QC delta" <上述改动文件> # 0` 实际在 `docs/review-tracking.md` 旧 2026-11-28 条目与历史段命中 3 处（旧条目为历史保留，但报告未声明例外/未收窄命令）；`git status --short # 仅 6 个 M` 实际还有未跟踪的 `EVID-2026-11-28-DOC-CONSISTENCY.md`（`??`），证据文件未纳入提交前的 diff。违反 AGENTS §5、宪法 11/15。; 待办: 修正 EVID 的 grep 范围/结果与 `git status` 结果，声明 review-tracking 历史条目例外；将 EVID 纳入提交并回填最终 head；在台账登记 `SPEC-INDEX-01`
- AC 位移: 无（治理变更，未改 AC 状态/§15/§17 验收表）

### 2026-11-28 审查裁决: DOC-CONSISTENCY-01 - 文档术语/状态一致性收口（FAIL）

- Actor / Reviewed-by: `lead`（作者，工作树未提交） / `rev-doc-cleanup`（独立 reviewer，未参与写作）; 级别: 治理变更; 阶段: Spec; base..head: `db27510..工作树（未提交；HEAD=db27510）`
- Spec 和 ADR: 无（治理变更）；被改 9 文件：`.specify/memory/constitution.md`、`AGENTS.md`、`docs/guides/review-protocol.md`、`docs/guides/spec-kit.md`、`docs/review-tracking.md`、`docs/collab/qc-reports/REV-2026-11-28-SPEC-LAYOUT.md`、`specs/README.md`、`specs/0001-fulfillment-quantity-split/spec.md`、`specs/0002-payment-settlement-admission/spec.md`
- 结论: FAIL; 范围: 上述 9 文件静态 diff（无代码/运行时测试/plan/pilot 指标）; release_status: NOT RELEASE
- 取代: 无
- 阻断项: B1 声明治理变更/无 Spec，却改写已批准 SPEC-0002 v1.11 与 SPEC-0001 v1.5 正文（0002 新增注还称 active 正文为“历史正文”），未升版/重批且混入契约与工具文档（宪法 3/4/20；0001 冻结规则；AGENTS §2.1）；B2 新增注释使 0001/0002 行号 +2，`0002:90`、`0001:622-625` 等 ADR/plan 锚点漂移（附录 A 可达性、宪法 11）；B3 作者改写台账 AC 位移/状态行且未新增本 change 条目（宪法 10/15、AGENTS §4）；B4 无 DOC-CONSISTENCY-01 独立证据，EVID 仍是 LEAN-CORE-01/SPEC-LAYOUT-01 的 `6ee05df..b5377a8`（AGENTS §5、宪法 11）；B5 0001 运行状态在 README/正文/台账/EVID 四处不一致（宪法 5）; 待办: 作者按 B1–B5 一次修复；人类批准前补 v3.0 的 PATCH 分类/版本与收益/停止条件；B4 补绑定 `db27510..最终 head` 的证据；0001 状态与 `Spec.md:5` 的 QC 残留一并收口
- AC 位移: 无（治理变更，未改 AC 状态/§15/§17 验收表；状态表述不一致见 B5）

### 2026-11-28 人类决定: LEAN-CORE-01 / SPEC-LAYOUT-01 - v3 + 单布局

- Actor / Reviewed-by: lead / human (direction; independent review pending); 级别: 治理变更（含 Spec 布局）; 阶段: Spec; base..head: `6ee05df..b5377a8`（布局+收口）; 范围: v3 core + 单布局
- Spec 和 ADR: `specs/README.md`; `docs/adr/0012-spec-single-layout.md`; `docs/adr/0009-spec-kit-dual-layout.md` 已标 superseded
- 结论: 人类批准合并/单布局；独立 reviewer 对最终 diff FAIL 的 B/M 项正在收口；release_status: NOT RELEASE
- 取代: ADR-0009 by ADR-0012；`specs/sdd-struct-align-01` historical；`docs/specs` 只重定向
- 阻断项: independent review pending；0001 QC delta 待复审；0001 §17 为 historical 表；0002 §15 为 active
- AC 位移: 0001 approved/QC pending -> historical reference (QC delta pending; 无 current evidence)；0002 active；sdd historical（证据：`specs/0001.../spec.md` §17、`specs/README.md`）

### 2026-11-27 过程纠正: PAY-SETTLE-01 T5 证据的 Review trailer

- **事实**：`0416bc6` 在 commit 时尚未复审（后来 `a9758c7` 才由 reviewer-syntax 补审 PASS）；
  `ec36339`、`9a80fd2` **从未复审**，却写了 `Reviewed-by: reviewer-syntax`。这违反 reviewer 独立、
  AC/任务状态归 reviewer 的规则，不得据此宣称 PASS。
- **处置**：`T5.2` 从 `[x]` 退回 `[ ]`（作者自跑证据，待复审）；`T5.3` 保持 `[ ]`；
  T5.2/T5.3 evidence 文档标记“author-run only, reviewer pending”；不伪造新的 Reviewed-by。
- **不改写历史 commit**（未 push）；由人类决定是否 rebase/重写这三个 commit 的 trailer，或补审后
  在台账记录“补审有效”。
- 继续 T5 前，T5.2/T5.3 证据必须经独立 reviewer 复审；不得用“goal 进度”替代审查。

### 2026-11-24 Phase 1 parallel authorization

Director authorized T1.2/T1.3 (TCC batch + permit Tx1 + resume) to proceed in
parallel with the AC-40 zero after-sales amendment. This is a scoped waiver of
the "any contract gap stops implementation" rule for this isolated gap. T1.0
Order-side work is complete; AC-40 end-to-end remains blocked until the PO/
Architect amendment is approved. No AC-VERIFIED or Release PASS.

### 2026-11-25 T1.4 re-decomposition (Option A accepted)

Director accepted re-decomposition instead of patching T1.4b2. The draft is
`docs/lead/PAY-SETTLE-01/decomposition-review.md`: WP-R1 Payment refund,
WP-R2 Order refund ledger, WP-R3 Zero, WP-I1 group reservation identity,
WP-I2 release, WP-I3 restock, WP-B1/B2 backfill, WP-E1..E4 compatibility,
WP-V1 evidence. Each WP owns one invariant, one branch, one scoped Reviewer.
T1.4b2 is frozen until WP-I1 fixes reservation identity. No code yet.

### 2026-11-25 T1.5 re-scope: TCC no longer uses refund_requested

- Verified `TccCancelMarkPaid` no longer emits `shop.order.refund_requested.v1`
  (T1.4 admission/batch path uses `refund_applications` + `RefundBatch`).
- The only remaining producer is `refundCancelledAfterConfirm` (payment-level
  cancel after inventory confirm). Making the consumer observe-only now would
  drop that refund. Therefore T1.5 is closed as "TCC bypass removed"; the
  remaining consumer stays until T1.6 adds the durable payment-level cancel
  path (`pay:<payment_no>:cancel`) and then becomes observe-only.
- No code change in T1.5.

### 2026-11-25 P0 WIP merged to main (human approved)

- Director approved merge; merge commit `d7c2f30` on `main` (18 commits ahead
  of origin, not pushed).
- Main now contains the PAY-SETTLE-01 P0 WIP: settlement/refund, RefundBatch,
  zero after-sale, single-group release, payment-level cancel, reconcile.
- **Not a Release PASS**: T1.7/T5 evidence, T2/T3/T4, AC-VERIFIED, release
  gates remain open. Multi-group physical release is deferred (reserved).
- `inventory.confirm.requested` warehouse_id remains a separate task.

### 2026-11-25 T1.6-R PASS (scoped)

- Reviewer PASS for `8dc1766..20df5b7`: warehouse_id, PENDING authoritative
  snapshot, durable compensation, legacy net. T1.6 scoped close; no merge.
- Residual: `inventory.confirm.requested` lacks warehouse_id (paid-confirm
  path); separate task, not T1.6 blocker.

### 2026-11-25 T1.6 FAIL — warehouse/captured/compensation

- B1: `order.cancelled`/compensation payload lacks `warehouse_id`; multi-warehouse
  W2 reservation is not released/restocked.
- B2: PENDING_PAYMENT with request PaidCent=0 does not read Payment snapshot;
  captured funds can be cancelled without a payment cancel command.
- B3: inventory nil/queue failure is silent; legacy cancel-after-confirm uses
  PaidCent, not captured-refunded net.
- T1.6 frozen; T1.6-R required; no merge.

### 2026-11-25 T1.4b2a P0-R2 PASS (scoped)

- Reviewer PASS for `60130e1..1de09e3`: group_count=1, single-group release,
  multi-group reserved/P1, no scan/backfill. T1.4b2a scoped close; T1.4 still
  WIP. No merge/Release; T1.5/T1.6 next with Amendments.

### 2026-11-25 P0 simplification: single-group physical release only (Tier L2)

Director accepted: for P0, only single-group orders emit an immediate full
Inventory release. Multi-group orders complete refund admission but do not emit
a physical release; stock stays reserved and is deferred to P1/manual. This
removes the TCC group REFUNDED projection, deferred scan, watermark/cursor,
manual queue and production backfill. No AC-VERIFIED/Release PASS; no merge.

### 2026-11-25 T1.4b2-R FAIL — deferred release still too complex

- B1: TCC groups stay REFUNDING; no TCC REFUNDED projection, so multi-group
  last-active never emits. B2: scan has no watermark/cursor; starves and would
  backfill production. B3: shared POST/unknown group has no durable manual
  marker; unknown group can fail-open release.
- Old group/reservation B1 and system_shortage B2 are closed.
- T1.4b2 frozen. Proposed simplification: P0 releases only single-group orders;
  multi-group physical release deferred to P1/manual. Awaiting human decision.

### 2026-11-25 T1.4b2 FAIL — group/reservation identity

- B1 [ARCHITECTURAL_FLAW]: release event carries group quantity, but Inventory
  reservations are order/sku/warehouse totals and Release/TccCancelConfirm
  require the full reservation. A partial group refund cannot release a shared
  reservation; DLQ, INV-44 not executed.
- B2: SYSTEM shortage source is sent as `aftersale`, not `system_shortage`.
- B3: existing PRE admissions/S19 have no release/backfill path.
- T1.4b2 frozen; Architect ruling required before code; no merge.

### 2026-11-25 T1.4b1-R2 PASS (scoped)

- B2 persistent reconcile worker/order projection and B3 selfcheck closed;
  Reviewer PASS for `198c623..6ac218e`.
- Continue WIP; no merge. T1.4b2 next: INV-44 release/restock + zero
  AfterSales task; C-04 release event no separate human approval.

### 2026-11-25 T1.4b1-R FAIL — B2/B3

- B1 external refund/atomicity closed; B2 lazy reconcile is not persistent and
  does not update order amount projection; B3 Plan/selfcheck not bound to
  `198c623`.
- T1.4b1-R frozen; T1.4b1-R2 required: persistent reconcile worker + order
  projection in same tx + canonical selfcheck/Plan status. No merge.

### 2026-11-24 C-04 RefundBatch accepted

Director accepted the C-04 `RefundBatch` contract (expected_total/new-only
remaining, first-reply idempotency, batch ledger schema, error mapping). Payment
WIP `fc295e5` remains unapproved; Order preflight and Reviewer are next. No
merge/AC-VERIFIED.

### 2026-11-24 T1.4b1-R scope approved

Director approved the atomic `Payment.RefundBatch` + T1.4b1-R scope. Contract
and plan still require Architect/QC review; no code until then.

### 2026-11-24 T1.4b1 Reviewer FAIL — stop-the-line

- Scope `dff267d..1f4f2d1`; FAIL. B1: pre-payment does not re-read Payment
  remaining vs batch outstanding, so an external partial refund can allow G1
  payment then G2 rejection (partial payment). Must preflight all groups before
  any Payment.Refund; distinguish own accepted refunds via GetRefundByKey from
  external refunds; mismatch -> MANUAL_HOLD with zero payments.
- T1.4b1 frozen; no merge; T1.4b2 not started.
- Requires Architect/Plan ruling and Reviewer re-review.

### 2026-11-24 T1.4a Addendum approved

Director approved the T1.4a contract rulings Addendum (R-A INV-44 owner,
R-B POST commitment timing, R-C zero cancel). T1.4a code `6be5c5a` remains
WIP; T1.4b/T3 and Reviewer are still required. No AC-VERIFIED/merge.

### 2026-11-24 T1.2-R2 PASS (scoped)

- G1/g1/g2/g3 closed; Reviewer PASS for `e7e29e5..72b984b`.
- T1.2 scoped close; still WIP, no merge, no T1.4 yet.
- No AC-VERIFIED; AC-51/AC-65 remain DEFERRED.

### 2026-11-24 T1.2-R Reviewer PASS (scoped)

- Scope `a3f080f..e7e29e5`; PASS for T1.2-R B1/B2/M1/M2/m1. Not merge/Release.
- G1 remains MAJOR: legacy orders with no fulfillment group and status
  SHIPPED/COMPLETED can be misclassified as not shipped when ListShipments has
  no facts; fix before T1.4. g1 mixed composition/g2 no-active dependency are
  minor follow-ups.
- T1.2 is still WIP; T1.4/T1.6/T1.7/T5 not done.

### 2026-11-24 T1.2-R approved

Director approved the T1.2-R remediation plan (B1/B2/M1/M2/m1); implementation
of R-1..R-5 is authorized on the WIP branch. T1.2 remains unmerged; Reviewer
re-review and human merge decision are still required.

### 2026-11-24 T1.2/T1.2b Reviewer FAIL — stop-the-line

- Review scope `998e896..4e5d07f`; verdict FAIL:
  B1 real lifecycle states (ALLOCATED/SHIPPED/COMPLETED) are silently ignored
  by TCC cancel (no batch/permit/refund); B2 missing canonical Developer
  self-check/test-scope artifact; M1 historical commitment composition can
  block whole TCC; M2 no-active-group case still creates FROZEN batch;
  M3 Plan approval state stale.
- `PAY-SETTLE-01` is frozen: no further managed code, no merge, no T1.4.
- Required: T1.2 remediation plan, regression tests for real lifecycle states,
  canonical self-check, Reviewer re-review, then human merge decision.
- Zero after-sale amendment remains approved; T1.2 code is not approved.

### 2026-11-25 human decisions: WIP continuation and amendment waiver

- T1.4b1-R2: if Reviewer PASS, continue on the WIP branch; do not merge main.
- T1.4b2 C-04 release event: no separate human approval required.
- T1.5/T1.6: if they touch the `order.refund_requested` consumer or
  payment-level refund semantics, issue an Amendment first.
- Merge after P0 closure still requires explicit human approval.
- **Temporary waiver (scoped)**: during the PAY-SETTLE-01 WIP, ADR/SPEC
  Amendments do not require separate human approval. QC/Architect review still
  applies; merge, Release PASS, and AC-VERIFIED are NOT waived. Scope ends at
  P0 closure/merge decision (or 2026-12-31, whichever is earlier). Recorded per
  constitution Article Governance 6.

### 2026-11-25 R0.4b/c WIP (not approved)

- `90b502c`: Fulfillment startup switch gate + `order/0022` checks. Addendum is
  DRAFT; no QC/Architect/human/Reviewer. Shadow runtime rejected until T4.4;
  range deploy wiring and `verify-r01-migrations.sh` 0022 entry remain open.
- R0.3 still FAIL: AC-27 AC-REF, INV-45..50 DEFERRED/description gaps,
  regression AC-14/21/25/27/31/32 not run, 12 orphan open.

### 2026-11-25 R0.3 progress: AC-27 branches, regression, Architect ruling

- Developer `fe1600b` + selfcheck `34d0466`: AC-27 EARS-2
  (`REFUNDED`+`REVOKED` via real row read-back), `CANCELLED` group, §7.5
  all-refunded-unshipped, post-ship `REFUNDING/REFUNDED` reverse — PASS.
  Regression AC-14/21/25/27/31/32 real MySQL PASS (no SKIP); T1.7 + zero
  evidence paths verified. No AC-VERIFIED.
- **3 branches BLOCKED** with time-sequence counterexamples: waybill
  `CANCELLED` absent from Order read model; refund release does not write
  `reservation_state`; pre-ship `REFUNDING` closure semantics. Developer did
  not add `if-else` or change production semantics.
- Lead withdrew the unsupported "refunding must not project CANCELLED" line
  (not in AC-27); recorded in `tasks.md`.
- Architect DRAFT `111516f` (R-1..R-5): closure predicate =
  Order-owned `order_refund_admissions.result=PRE_SHIP_REVOKED` (not
  `refund_state`); R-2 requires re-aggregating order lifecycle inside the
  existing `aftersale.completed` projection (single tx, CAS, outbox unchanged);
  R-3 forbids Order writing `reservation_state` and records the multi-group
  release gap (`refund_release.go:182-186`, P1/manual); R-4 keeps current
  pre-ship `REFUNDING` closure; R-5 is SPEC §7.5 drift for PO next version.
  Pending QC; no code until accepted.

### 2026-11-26 GOV-SDD-HYGIENE-01: P1 governance text cleanup (L2 light path)

- **Human decision (2026-11-26, Director)**: approved the P1 cleanup **without**
  a Spec Kit path-boundary declaration. Project-structure alignment with Spec
  Kit is a separate later evaluation (`SDD-STRUCT-ALIGN-01`, not started).
- **Change scope**: `AGENTS.md:15` (§0.5) and `AGENTS.md:77` (§2 item 4) retire
  live pair-thread wording (Lead routing + historical archive);
  `docs/collab/CONVENTIONS.md` removes the §4 original protocol summary,
  replaces the G-1 "thread exists" check with Tier-applicable §3 fields, and
  removes the §7.2 executor-limitation history. No new rule/gate/state; no Spec
  Kit boundary text.
- **Change input**: base `472e64f`; head = reviewed working tree; allowed_paths:
  `AGENTS.md`, `docs/collab/CONVENTIONS.md`,
  `docs/collab/qc-reports/QC-GOV-SDD-HYGIENE-01.md`,
  `docs/collab/qc-reports/REV-GOV-SDD-HYGIENE-01.md`, `docs/review-tracking.md`;
  forbidden: code/contracts/migrations/`scripts/**`/CI/`.specify/**`/
  `docs/specs/**`; tests: docs-only, none claimed.
- **Benefit (grep-checkable)**: `线程只承载` / `线程是否存在` live checks gone;
  §4 protocol summary and §7.2 limitation list gone; G-1 references §3 fields.
- **Stop condition**: only the two governance files in this increment; if the
  cleanup needs constitution/ADR/scripts/CI or a Spec Kit boundary, stop and
  split. Revert if the next governance review finds the removed history still
  needed or new ambiguity appears.
- **Delta audit (constitution :96, 2026-11-26)**: `AGENTS.md` blob `e7759cd`,
  `CONVENTIONS.md` v3 blob `d465d50`; 5 hunks; all roles must reread both;
  `prompt/**` unchanged; no MEMORY running-state changes. Known MINOR accepted:
  constitution `:96/:75` remains broader (delta audit may still cite threads);
  future PATCH, not a blocker.
- **Actors**: Architect `arch-gov`, QC `qc-gov` (READY, 0 BLOCKER/0 MAJOR),
  Reviewer `reviewer-gov` (PASS, `REV-GOV-SDD-HYGIENE-01`, base `472e64f`,
  5 hunks, `NOT RELEASE`); human approval 2026-11-26 (Director).
- **Tier**: L2 (governance text is always L2, `AGENTS.md:85`; only two
  governance files → light path, `AGENTS.md:84`/constitution `:77`/
  `CONVENTIONS.md:94`). `baseline_impact`: 不涉及 INV (no
  behavior/contract/status change).

### 2026-11-26 GOV-SDD-CLOSURE-01: PO approval write-back (L2 light path)

- **Human decision (2026-11-26)**: approved the one-line PO rule. The Spec Kit
  draft clause was removed after QC C-1 to respect the 2026-11-26 "no Spec Kit
  path-boundary" decision.
- **Change scope**: `prompt/Product-Owner.md:18` only: on `SPEC_APPROVED`, sync
  `Spec.md` + `docs/specs/README.md` in the same round; new ACs are EARS-
  rewritten, numbered, and handed to Reviewer for `ac-baseline.txt` +
  `ac-coverage.tsv` (ledger owner remains Reviewer).
- **Change input**: base `f1946e74`; allowed_paths: `prompt/Product-Owner.md`,
  `docs/collab/qc-reports/QC-GOV-SDD-CLOSURE-01.md`,
  `docs/collab/qc-reports/REV-GOV-SDD-CLOSURE-01.md`, `docs/review-tracking.md`;
  forbidden: code/contracts/migrations/`scripts/**`/CI/`.specify/**`/
  `docs/specs/**`; tests: docs-only, none claimed.
- **Benefit (grep/check)**: closes the index-drift recurrence point; new AC
  registration now names both ledgers; no new tool/gate/state.
- **Stop condition**: only this prompt line; if the rule needs a Spec Kit path
  or toolchain change, stop and split. Revert if the next two approvals show no
  improvement in index/AC registration.
- **Delta audit (constitution :96, 2026-11-26)**: `prompt/**` changed; PO must
  reread its prompt; Lead/QC/Reviewer aware; no MEMORY running-state changes.
- **Actors**: Architect `arch-closure`; QC `qc-closure` (READY, 0 BLOCKER/0
  MAJOR, 5 MINOR); Reviewer `reviewer-closure` PASS (`REV-GOV-SDD-CLOSURE-01`;
  base `f1946e74`; prompt blob `453eb3d`; 1-line diff; `NOT RELEASE`). Human
  approval 2026-11-26 covers the reviewed blob.
- **Reviewer MINOR (non-blocking)**: A-3 numbering continuation, B-1 explicit
  Gherkin ban, D-2 Spec YAML/change log, F-1 second-source pointer, R-1 approval
  identity/blob — accepted as TODOs for a later increment.
- **Tier**: L2 (governance text light path; `prompt/**`). `baseline_impact`:
  不涉及 INV (no behavior/contract/status change).

### 2026-11-26 R0.4e-R2 PASS (scoped): F-1/F-2 closed

- Reviewer `49d030b` (base `da0cdd1`, head `4549ccb`): **R0.4e-R2 PASS
  (scoped)**. F-1 closed with real MySQL 8.4 `ADD CHECK` evidence
  (`INPLACE/LOCK=NONE` rejected, COPY + `SHARED_NO_WRITE` MDL 43.7s/16.0s,
  write blocking, `DROP CHECK` online); F-2 closed with branch A
  (0022 byte-identical `90b502c`, 0023 `_v2` add-then-drop, fresh
  `0017→0022→0023`, ledger checksums, staging/prod unreachable -> branch A).
- Exact HEAD tests: `TestR04Checks` PASS 4.452s, `-race` PASS 7.232s,
  `verify-r01-migrations.sh` EXIT=0.
- Residual MINOR (not blockers): F-1 raw log header is `da0cdd1`; 0022's
  frozen header still contains the superseded "re-run safe" sentence;
  Lead Plan/evidence matrix references were updated to 0021/0022/0023.
- **NOT RELEASE**; R0.4 scoped PASS only. AC-27 still AC-REF; AC-50-FIX-01
  blocked.

### 2026-11-26 governance delta audit: GOV-SDD-HYGIENE-01

- `AGENTS.md` §0.5: cross-role info only via Lead; review-tracking only
  structured decisions/canonical pointers. §2.4: thread CLOSED marked
  historical. `CONVENTIONS.md` §4 protocol summary removed; §7.1 G-1 now
  checks Tier-applicable §3 fields.
- No role/Tier/phase change; `PAY-AC50-REVIEW-01` Plan/Tasks unaffected.
  SDD structural alignment deferred to `SDD-STRUCT-ALIGN-01`.
- All roles re-read AGENTS/CONVENTIONS at next step; no old-summary reliance.

### 2026-11-26 integrity: unowned housekeeping edits reverted

- At 21:56 (after the T0 verdict commit), five files had uncommitted edits
  outside the T0 scope and not attributable to the T0 verdict:
  `Spec.md`, `docs/collab/ac-baseline.txt`, `docs/collab/ac-coverage.tsv`,
  `docs/specs/0001-fulfillment-quantity-split.md`, `docs/specs/README.md`.
- The diff (74 lines) was saved to `.tmp/unexpected-housekeeping-2026-11-26.patch`
  and the files were reverted to HEAD to keep the T0 checkpoint exact.
- Owner routing: PO must apply the SPEC-0001 v1.5 / SPEC-0002 v1.11 index
  sync (`Spec.md`, `docs/specs/README.md`, the `未 commit` note in SPEC-0001);
  Reviewer must add `ac-baseline` AC-69…72 and the AC-72 three-part rows in
  **T7**, not during T0.
- T0 checkpoint remains `e374384` (code) / `c796580` (selfcheck) / `84f5acd`
  (verdict); no status change.

### 2026-11-27 人类决定: PAY-SETTLE-01 T2.5/T2.6/T2.7 - 回填工具 + seq 取号 + 测试

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（实现 PASS）;
  `级别: 实现变更`; `阶段: 合入前`.
- **T2.5**：`cmd/order-legacy-backfill` + `legacy_backfill.go`；默认 dry-run，`-apply` 唯一写开关；
  只选 `PAID AND settlement_payment_no=''`；dry-run 分类 unique/zero/ambiguous，apply 复用
  `ensureLegacyResolution`；重入不重复退款/队列；部分失败报错 exit 1。
- **T2.6**：`nextLegacyRefundSeq` + `legacyRefundID`；人类裁决 A=独立短事务提交（ADR-0010），
  调用方持 orders 行锁；rollback 不复用，允许 seq gap；20 并发唯一。
- **T2.7**：`TestLegacy*` 全量 PASS（含 dry-run/apply/幂等/并发/rollback/部分失败）。
- 证据：`go test ./internal/services/order -run 'TestLegacy'` → ok 24.361s；
  `go build ./cmd/order-legacy-backfill`、`go vet` exit 0；边界 diff 0。
- AC-60/AC-63 **仍未验证**（T2.5/T2.6/T2.7 为子集；T2.8/T3/T5 未做）；`NOT RELEASE`；
  合入由人类执行。本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T3.1/T3.3 - 不变量验证；T3 缺口审计

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（SCOPED-PASS）;
  `级别: 实现变更`; `阶段: 合入前`.
- **T3.1**：现有 6 处 permit 写路径无 `REVOKED→NONE/GRANTED`；新增
  `TestRevokedPermitCannotBeRestored`（AdmitRefund/BlockShipmentForRefund/AuthorizeShipment
  后仍 REVOKED；AuthorizeShipment 断言 revoked 分支）。
- **T3.3**：现有 `AdmitRefund` 在写 admission/commitment/outbox 前完成 over-amount/partial
  校验；新增 `TestRejectedAdmissionWritesNoCommitment`（零行、permit 仍 NONE）。
- **T3.2/T3.4/T3.5/T3.6 缺口**：T3.4 proto/`0018` 列已存在但 `AdmitRefund` 未使用
  `lines/responsibility/freight_refundable_cent`；T3.2 无 `RELEASED` 写路径/ release 命令；
  T3.6 未接线；均需 Plan/人类批准。详见 `docs/lead/PAY-SETTLE-01/t3-audit.md`。
- 证据：`go test ./internal/services/order -run 'TestRevokedPermitCannotBeRestored|TestRejectedAdmissionWritesNoCommitment'`
  → PASS；无代码/契约/迁移改动；AC-60/63 仍未验证；`NOT RELEASE`。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T3.4/T3.5 Phase 1 - 行组成 + commitment lines

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（SCOPED-PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `0740286`.
- **范围**：`AdmitRefund` 读取 `lines`，行剩余 = `line_paid - RESERVED/SETTLED commitment lines`
  （S14/S15 由 commitments 表达）；`Σ goods + freight = amount`；freight ≤ 组剩余；known=0 拒绝行级；
  header + `order_refund_commitment_lines` 落库并回读校验；无 lines 的旧 amount-only 路径不变。
- **测试**：正常落库/幂等、行超限、Σ 不匹配、known=0 拒绝、正运费 line 0、SETTLED 行剩余；
  `TestAdmitRefund|TestTccAdmission|TestLegacy` full **51.969s PASS**（reviewer 复跑）。
- **未做**：responsibility/reason_code 封闭枚举、168h 运费挂起、T3.6 AfterSales 接线、
  post-departure partial 强制 lines、T3.2 release。T3.4/T3.5 仍 `[ ]`。
- **NB**：quantity=0 的部分金额语义需产品/架构确认（NB-7）；known=1 无 lines 的 amount-only 不发现（NB-5）；
  并发/known=0 amount-only/mixed 测试缺口。AC-60/63 仍未验证；`NOT RELEASE`。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T3.5 Phase 2 - responsibility/reason + quantity=0

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（SCOPED-PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `5db0f0b`.
- **共享枚举**：新增 `internal/platform/refundpolicy`，AfterSales 的 party 常量改为 alias、
  `validParty/validReason` 改共享包；行为等价。
- **Order 校验**：空 responsibility 兼容旧调用；非空必须合法且 reason 配对；reason 无 responsibility 拒绝；
  `UNDETERMINED` + `freight_refundable_cent>0` 拒绝（商品照退、运费由 AfterSales hold）；
  `quantity=0` 表示部分金额、不消耗整件，`quantity>0` 仍校验数量剩余。
- **测试**：非法 party/跨 party/orphan reason/UNDETERMINED 运费/正运费通过；quantity=0 落库；
  quantity 超退；full `TestAdmitRefund|TestTccAdmission|TestLegacy` **44.274s PASS**。
- **未做**：T3.6 AfterSales 实际传 lines/responsibility/freight；168h hold worker；AC-60/63 仍未验证。
- NB-1/NB-5 测试已在 reviewer 之后补强（仅测试）；NB-2 产品边界仍建议书面确认；`NOT RELEASE`。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T3.6 - AfterSales 退款行/责任映射

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（SCOPED-PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `07291e6`.
- **映射**：`processRefundTask` 用 `after_sale_items.line_no/pending_amount_cent` 组装
  `RefundLine`；`freight = effective_amount - Σ goods`；传 `responsibility/reason`；
  负数 pending fail-closed；responsibility/reason 归一化；`UNDETERMINED + freight>0` 拒绝。
- **兼容**：pending 全 0 的 legacy 行保持 amount-only；zero 路径未改；shortage/TCC 回归 PASS。
- **测试**：`TestBuildRefundAdmissionRequest*`（含 lower-case 归一化）；AfterSales 定向
  `TestAC14|TestAC30|TestAC33|TestFreightResponsibilityDisabled` **2.564s PASS**；`go vet` 0。
- **未做/NB**：纯运费（所有行 goods=0）仍需产品确认（NB-1）；缺真实 `processRefundTask`
  断言 `AdmitRefundRequest` 的集成测试（NB-3）；T3.4/T3.5 仍 `[ ]`；AC-60/63 仍未验证。
- **说明**：工作树 `.dsh/.specify` 的 Spec Kit 1.4.5 自动升级未纳入本提交。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T3.2 - 人工释放 ops CLI

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（SCOPED-PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `4f7793c`.
- **服务**：`ReleaseRefundCommitment` 只 `RESERVED→RELEASED`；D-24 字段/阈值/双人复核/过期/
  金额一致；reason 封闭枚举 + `refund_applications` 状态；写 `refund_commitment_releases` +
  CAS；同 release_id 幂等（含 authorized_at/expires_at/reviewed_at），同 refund/authorization
  冲突；`DryRun` 零写入；不碰 permit/订单/组/Payment。
- **CLI**：`cmd/refund-commitment-release`，默认 dry-run，`-apply` 唯一写开关；exit 2 配置/1 业务。
- **测试**：9 个 `TestReleaseCommitment*` PASS（成功+幂等+reviewed_at、SETTLED、双人复核、
  过期/金额/order/group、trigger 变体、授权复用、dry-run、并发）；full 41.502s PASS；vet 0。
- **AC-62**：有引用 → **已验证**（reviewer 更新 `docs/specs/0002` 验收表）；AC-60/63 仍未验证。
- **NB**：仅授权角色依赖 ops 主机/DB 凭证/授权流程（部署控制，人类批准 A）；Payment 对账窗口
  由 ops runbook 在 `-apply` 前核对；`reviewed_at` 幂等已补；permit/订单/组不变与 trigger 变体
  已补测试。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T3 收口 - T3.4/T3.5/T3.7

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `4a743ee`.
- **新增测试**（仅测试）：并发同一行只一个 admission/commitment/line；prior known=0 组仍允许
  整组 amount-only；mixed known=0+1 带 lines fail-closed。
- **已有证据**：Order full `TestAdmitRefund|TestTccAdmission|TestLegacy|TestReleaseCommitment`
  **49.365s PASS**；AfterSales `TestAC14|TestAC31|TestAC32|TestAC33|TestFreightResponsibilityDisabled`
  **1.965s PASS**（含 168h hold timeout）；T3.6 映射/T3.2 release 已 PASS。
- **任务**：T3.1/T3.2/T3.3/T3.4/T3.5/T3.6/T3.7 全部 `[x]`；T3 收口。
- **AC**：AC-62 已验证；**AC-60/63 仍未验证**（等 T5/TestAC60/63）；`NOT RELEASE`。
- **NB-2 校正**：T3.2 `TestReleaseCommitment*` 实际 9 个（reviewer 早期按 7 个计），tasks 的
  “9 tests” 正确。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5 - ADR-0011 + 真实迁移/AC60/63 证据

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更（Spec/代码混合）`; `阶段: 合入前`; base `a92c53a`..`0416bc6`.
- **ADR-0011**：人类裁决 A；`legacy_24h` + `LEGACY_24H_EXPIRY`；Inventory ack 同事务；
  Order `refund_release_receipts`；Payment 前必须 RELEASED；失败保持 COMPENSATING；多组/无组人工，
  有离仓组优先 EXPIRED_FINANCE；consumer-first。
- **T5 证据**：`TestT5RealMigrationSchemaAndAC60Backfill`（22 个真实迁移 + AC-60 回填）；
  `TestAC60`（读取/回填/有售后退款/发货）；`TestAC63`（unique/ambiguous/zero/COMPENSATING 前缀）；
  migration runner 支持 `DELIMITER $$`。T5 tests **7.984s PASS**；vet 0。
- **AC**：AC-60/63 仍未验证（AC-63 全链路 ack/Payment/EXPIRED_REFUND 未实现；AC-60 无售后自动分配/
  Inventory HELD/缺货未接线）；T5.2/3/5/6/7 未做；`NOT RELEASE`。
- **NB 修复**：多组 shipped carve-out、legacy_expired 后缀说明、旧 consumer DLQ、planned tests、
  迁移归属、t5-status 已提交。下一步 Phase 1（events source + ack 事件）。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5 Phase 1 - legacy_24h + ack 契约

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `a9758c7`.
- **events**：新增 `legacy_24h` + `LEGACY_24H_EXPIRY`；旧 source 仍封闭；
  ack `inventory.refund_release_completed`（RELEASED/FAILED、release_id/refund_id/order/released_at）。
- **Inventory**：consumer 接受 `legacy_24h`（consumer-first）；未发 producer。
- **未做**：ack producer、Order receipt、Payment-last、migration；AC-63 仍未验证。
- 测试：events source/ack 正反例 + inventory 接受；`go test ./internal/platform/events -run TestRefundRelease`
  0.100s、inventory 0.117s PASS；vet 0；boundary 0。
- **NB**：ack `items` 未 required/validated；FAILED `error` 可选；FAILED `released_at` 语义待 Phase 2。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5 Phase 2 - Inventory release + ack 同事务

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `9853e01`.
- **实现**：`source=legacy_24h` 路由到 ack 路径；一个 `svc.write` 事务内逐项
  `releaseTx`/`cancelReservationTx`，成功写 Inventory outbox
  `inventory.refund_release_completed`（RELEASED）；永久失败回滚后写 FAILED ack；
  可重试失败不写 ack；ack 去重。
- **测试**：同事务释放+ack、重复消息只 1 ack、永久失败 FAILED ack、部分释放回滚
  （新增）；Inventory `2.412s`/`0.720s` PASS；events PASS；vet 0。
- **未做**：Order `refund_release_receipts`/ack consumer/Payment last/EXPIRED_REFUND（Phase 3）；
  AC-63 仍未验证；T5.2/3/5/6/7 未做；`NOT RELEASE`。
- **NB**：ack 去重无 `(event_type,aggregate_id)` 唯一键（并发 no-row 可重复）；FAILED ack
  阻断后续 RELEASED 的语义待 Phase 3；FAILED ack 写失败仅 DLQ。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5 Phase 3a - Order release receipt + ack consumer

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `f27c17c`.
- **迁移 0024**：`refund_release_receipts`（PENDING/RELEASED/FAILED、lease、version、refund UNIQUE）。
- **ack consumer**：订阅 Inventory ack；只 `PENDING→RELEASED/FAILED`；重复 no-op；终态不降级；
  FAILED 记 last_error；order 不匹配/未知 fail-closed；`cmd/order` 启动。
- **未做**：legacy worker 写 release/receipt、Payment-last、EXPIRED_REFUND（Phase 3b）；
  AC-63 仍未验证；T5.2/3/5/6/7 未做；`NOT RELEASE`。
- **测试**：真实迁移 23 个文件 + ack 2 例 **4.146s PASS**；vet 0。
- **NB**：`insert` 同 refund 不同 release 静默 no-op（Phase 3b 校验）；未知 receipt/终态/order mismatch
  测试缺口；启动接线无集成测试。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5 Phase 3b - AC-63 全链路

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `098e7fe`.
- **实现**：`compensateLegacyResolution` 写 `refund_applications(legacy_expired)` + release
  (`legacy_24h`) + PENDING receipt（同事务）；PENDING/FAILED 零 Payment；RELEASED 后
  `Payment.Refund`（幂等键 `pay:<payment_no>:legacy_expired`、non-effective）→ app DONE →
  `EXPIRED_REFUND`；Payment 失败保持 COMPENSATING。
- **worker**：scan/claim 扩展 COMPENSATING；shipped 优先 `EXPIRED_FINANCE`；多组/无组人工。
- **测试**：`TestLegacy24hAckThenPaymentAndExpiredRefund`（ack 前 0 Payment、ack 后 1、
  EXPIRED_REFUND、app DONE）、`TestLegacy24hFailedAckKeepsCompensatingAndPaysNothing`；
  full `TestLegacy|TestT5RealMigration|TestAC60|TestAC63|TestRefundReleaseAck|TestReleaseCommitment`
  **41.224s PASS**；vet 0。
- **AC-63**：未验证 → **已验证**（单组自动 + 多组人工 ADR-0011 A）；**AC-60 仍部分**；
  T5.2/3/5/6/7 未做；`NOT RELEASE`。
- **NB**：release/receipt 只对应第一个 refund（其余在 applications/Payment）；app DONE 与
  EXPIRED_REFUND 非同一 tx；Payment 永久错误仍按 Unavailable 重试；FAILED/PENDING 无专用告警；
  重试重调所有 refund（依赖 Payment 幂等）。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5 - AC-60 收口

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 实现变更`; `阶段: 合入前`; base `4202747`.
- **proto**：`AdmitRefundRequest.client_request_id=11`（additive；只重生成 `mall.pb.go`）。
- **迁移 0025**：`legacy_refund_allocations(order_no, request_id, refund_id)`；
  `AdmitRefund` 空 refund_id 时按 request_id 幂等分配 `legacy:<order_no>:<seq>`。
- **发货**：`checkOrderReady` 读行状态；HELD→Confirm；CONFIRMED→放行；MISSING/确认失败→
  shortage/refund 错误，不消费 permit。
- **测试**：自动分配幂等、HELD/MISSING 发货；full **61.813s/41.902s PASS**；proto-guard OK；
  vet 0；`internal/services/inventory` 0 改动。
- **AC-60**：未验证 → **已验证**；**AC-63 保持已验证**；T5.2/3/5/6/7 未做；`NOT RELEASE`。
- **NB**：无并发 loser/空 request_id/CONFIRMED/Confirm 失败专门测试；D-11 确认失败上限未实现
  （ops 可 `ReportGroupShortage`，非永久阻断）；分配在 order 状态检查前会消耗 seq。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 状态变化: PAY-SETTLE-01 T5.2/T5.3 - race + 故障证据

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: -（T5.6 复审待）`;
  `级别: 实现变更（测试/证据）`; `阶段: T5`; base `f98f662`.
- **T5.2**：`go test -race ./internal/services/order` → **195.753s PASS**（MySQL；order 全包）。
  可标 `[x]`（order 范围）；payment/inventory/aftersales 未跑。
- **T5.3**：AC-50 crash replay、Ship/Cancel race、T17 crash、AC-63 Payment 失败/FAILED ack
  → **3.895s PASS**；AC-43/47/55/56/59/61、TCC crash/lazy reconcile、DLQ 未跑；保持 `[ ]`。
- **AC-60/63** 保持已验证；T5.1/T5.5/T5.6/T5.7 未做；`NOT RELEASE`。
- 证据：`docs/lead/PAY-SETTLE-01/t5.2-t5.3-evidence.md`；新增
  `TestLegacy24hPaymentFailureKeepsCompensating`。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5.3 - AC-59 退款投影先于捕获拒绝

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS，部分）;
  `级别: 实现变更`; `阶段: 合入前`; base `ec36339`.
- **实现**：`applyPaymentRefunded` 读取 `paid_cent`；`RefundedCent>0 && paid_cent<=0` →
  `EVENT_OUT_OF_ORDER`，在 ledger/金额/commitment 写入前返回；消费者可有限重试。
- **测试**：`TestPaymentRefundedBeforeCaptureRejected`（PENDING_PAYMENT/paid=0 → 错误、
  refunded_cent 仍 0）；既有累计较老事件仍 SETTLED；full **100.678s PASS**；vet 0。
- **AC-59**：只完成 1/4（退款投影先于捕获）；收货先于发货、库存失败先于支付成功、缺货解决先于
  上报未做；**AC-59 仍未验证**；T5.3 仍部分；AC-60/63 不变；`NOT RELEASE`。
- **NB**：历史 PAID paid=0 会 fail-closed（需回填/告警）；未断言 ledger/commitment 零行；
  未测 consumer 重试/DLQ 分类。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5.3 - AC-59 3/4 + AC-57 CREATED

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS，部分）;
  `级别: 实现变更`; `阶段: 合入前`; base `54013a6`.
- **缺货解决先于上报**：无 case → `EVENT_OUT_OF_ORDER` + Warn，不建案/不写 outbox。
- **收货先于发货 / AC-57 CREATED**：`confirmReceiptTx` 仅 `SHIPPED/RECEIVED`，其余
  （含 CREATED）→ `EVENT_OUT_OF_ORDER`，在 receipt/evidence/status 写入前拒绝。
- **测试**：`TestAC59ShortageResolutionBeforeReportRejected`、
  `TestAC59ReceiptBeforeShipmentRejected`；order **40.648s**、fulfillment **5.660s PASS**；vet 0。
- **AC-59 3/4**（库存失败先于支付成功未做）；**AC-57 部分**（仅 CREATED）；AC-60/63 不变；
  T5.3 仍部分；`NOT RELEASE`。
- **NB**：无 case 告警仅 Warn（无指标）；未来新 shipment 状态会被守卫判乱序；无 CANCELLED/RECEIVED
  新专门测试。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 人类决定: PAY-SETTLE-01 T5.3 - AC-43 settlement crash/resume

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS，部分）;
  `级别: 实现变更`; `阶段: 合入前`; base `aad98a1`.
- **修复**：`claimSettlementTask` 原来只认 `PENDING`，崩溃后 `PROCESSING` 任务永不恢复；
  改为 `state IN (PENDING,PROCESSING)` 且 `lease_until` 过期可 claim，UPDATE 同条件 CAS。
- **测试**：`TestSettlementTaskCrashResume`（过期后新 owner 恢复并 DONE）、
  `TestSettlementTaskMaxAttemptsFailsPermanent`（10 次 → FAILED_PERMANENT）；3 PASS 2.155s；
  `TestSettlement` 2.149s PASS；vet 0。
- **AC-43 部分**：crash/resume + max attempts；CANCELLED 全额退款/HELD-CONFIRMED 未做；
  AC-59 3/4（第 4 条库存失败事件契约缺）；AC-60/63 不变；T5.3 仍部分；`NOT RELEASE`。
- **NB**：无活跃 lease 第二 claim 断言；UPDATE RowsAffected 未查；max attempt 未断言无 Payment；
  sleep 1.2s 有时序余量。
- 本条落盘后由本提交记录，**未 merge**。

### 2026-11-27 状态变化: PAY-SETTLE-01 T5.3 - AC-47/55/56 + TCC 对账证据

- `change_id: PAY-SETTLE-01`; `Actor: lead`; `Reviewed-by: -（T5.6 复审待）`;
  `级别: 实现变更（测试/证据）`; `阶段: T5`; base `ef867f4`.
- **AC-47**：新增 `TestAC47MarkPaidConfirmFailureCompensates`（Confirm 失败→TccCancelConfirm、
  保持 PENDING_PAYMENT、无 paid outbox）。
- **AC-55/56/TCC**：`TestAC25RefundProjection...`、`TestRefundProjection...`、
  `TestGroupShortageChoiceAndDefaultRefund`、`TestTccRefundBatchLazyReconcile*`、
  `TestTccReconcileWorker*` → **16.449s PASS**。
- **AC-61**：仍只有 `docs/ops.md` runbook，无告警/入口/每日对账代码证据。
- **T5.3 仍部分**：AC-59 第 4 条、AC-56 4h/48h、AC-61、AC-43 CANCELLED/HELD-CONFIRMED 未完成；
  AC-60/63 不变；`NOT RELEASE`。
- 证据：`docs/lead/PAY-SETTLE-01/t5.2-t5.3-evidence.md`。

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5.3 AC-43 Payment crash/resume PASS（部分）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `aad98a1`..工作树（未提交；HEAD=`aad98a1`；payment settlement/test；无 api/migration；2.155s/2.149s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-43；AC-59/AC-60/63 不变）；`docs/adr/0007-payment-settlement-admission.md`
- 结论: PASS（AC-43 部分（crash/resume + max attempts）；T5.3 仍部分；AC-60/63 不变；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: active-lease/RowsAffected；CANCELLED/HELD-CONFIRMED；AC-59 第 4 条；T5.3
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-43 未验证 -> 未验证（部分）；AC-60/63 不变

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5.3 AC-59 第 2/3 分支 + AC-57 CREATED PASS（部分）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `54013a6`..工作树（未提交；HEAD=`54013a6`；shortage/delivery/tests；无 api/migration；order 40.648s、fulfillment 5.660s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-59/AC-57；AC-60/63 不变）；`docs/adr/0007-payment-settlement-admission.md`
- 结论: PASS（AC-59 3/4；AC-57 部分（仅 CREATED）；AC-60/63 不变；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: shortage 告警/metric；AC-57 其余条款；AC-59 库存失败分支；T5.3
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-59 未验证 -> 未验证（3/4）；AC-57 未验证 -> 未验证（部分 CREATED）；AC-60/63 不变

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5.3 AC-59 第一条 PASS（部分）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `ec36339`..工作树（未提交；HEAD=`ec36339`；refund_consumer.go/test；无 api/migration；full 100.678s、targeted 2.597s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-59；AC-60/63 不变）；`docs/adr/0007-payment-settlement-admission.md`
- 结论: PASS（AC-59 部分（仅第一条）；T5.3 仍部分；AC-60/63 不变；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: 历史 PAID paid=0 fail-closed risk；consumer retry test；ledger/commitment zero-write assertion；AC-59 其余 3 分支；T5.3
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-59 未验证 -> 未验证（仅 1/4 分支；AC-60/63 不变）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5 AC-60 收口 PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `4202747`..工作树（未提交；HEAD=`4202747`；proto/migration 0025/allocation/shipping/tests；无 inventory；full 41.902s、proto-guard OK 1002、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63/INV-46）；`docs/adr/0011-legacy-24h-release-ack.md`
- 结论: PASS（AC-60 已验证；AC-63 保持已验证；T5.2/3/5/6/7 未做；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: 并发 allocation/空 request/CONFIRMED/confirm-failure 测试；D-11 上限；分配先于状态检查；无 lines 兼容测试；AC-63；T5.2/3/5/6/7
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60 未验证 -> 已验证（无售后自动分配/发货 HELD/MISSING + T5；CONFIRMED 代码路径；D-11 NB）；AC-63 已验证 -> 已验证

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5 ADR-0011 Phase 3b PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `098e7fe`..工作树（未提交；HEAD=`098e7fe`；worker/test；无 migration/api/inventory；full 41.224s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-63/INV-46）；`docs/adr/0011-legacy-24h-release-ack.md`
- 结论: PASS（Phase 3b 可合入；AC-63 已验证（单组自动 + 多组人工 ADR-0011 A）；AC-60 仍部分；T5.2/3/5/6/7 未做；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: Payment failure/GetRefundByKey/permanent；app DONE+terminal 非原子；FAILED/PENDING scan 无告警；多组人工文档；Payment failure/multi-group/shipped 测试缺口；AC-60/T5.2/3/5/6/7
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-63 未验证 -> 已验证（单组自动 + 多组人工 ADR-0011 A；`TestLegacy24hAckThenPaymentAndExpiredRefund`/`...FailedAck` + T5 AC-63 prefix）；AC-60 未验证 -> 未验证（部分）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5 ADR-0011 Phase 3a PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `f27c17c`..工作树（未提交；HEAD=`f27c17c`；migration `0024`、ack consumer、`cmd/order`、2 tests；无 inventory/api；tests 4.146s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-63/INV-46）；`docs/adr/0011-legacy-24h-release-ack.md`
- 结论: PASS（Phase 3a 可合入；Phase 3b Payment-last 未做；AC-63 仍未验证；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: insert `ON DUPLICATE` one-to-one；unknown/terminal/order-mismatch/startup tests；direct apply 绕过 validator；Phase 3b；AC-63/T5.2/3/5/6/7
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-63 未验证 -> 未验证（Phase 3a 回执，不是 Payment/EXPIRED_REFUND；报告 §7）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5 ADR-0011 Phase 2 PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `9853e01`..工作树（未提交；HEAD=`9853e01`；`refund_release_consumer.go` `34b0e8d8…`、integration test `eb9b2d78…`；无 order/migration/api；inventory 2.312s、events 0.103s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-63/INV-46）；`docs/adr/0011-legacy-24h-release-ack.md`
- 结论: PASS（Phase 2 可合入；Phase 3 Order receipt/Payment 未做；AC-63 仍未验证；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: ack dedup 无 unique/并发；FAILED ack 阻塞 later RELEASED；retryable/partial rollback/CONFIRMED/no-row 测试；decode/group_count 错误无 FAILED ack；Phase 3；AC-63/T5.2/3/5/6/7
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-63 未验证 -> 未验证（Phase 2 release+ack，不是 Payment/EXPIRED_REFUND；报告 §8）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5 ADR-0011 Phase 1 PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `a9758c7`..工作树（未提交；HEAD=`a9758c7`；`events.go` `eaa8dcb0…`、`registry.go` `fdfc9728…`、tests `da6bdb34…`/`8bd4e100…`；无 order/migration/api；events 0.100s、inventory 0.117s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-63/INV-46）；`docs/adr/0011-legacy-24h-release-ack.md`
- 结论: PASS（Phase 1 可合入；Phase 2 Inventory ack 未做；AC-63 仍未验证；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: ack `items` 未 required/validated；FAILED `error` 可选；`released_at` 对 FAILED 语义；Phase 2/3；AC-63/T5.2/3/5/6/7
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-63 未验证 -> 未验证（Phase 1 不是全链路；报告 §7）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T5 ADR-0011 + 证据 PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更（Spec/代码混合）; 阶段: Spec/代码; base..head: `a92c53a..0416bc6`；新增 ADR-0011、T5 plan/status、T5 tests、migration runner；`migrations/api` 0；T5 tests 7.984s、vet 0、boundary 0
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63/INV-46）；`docs/adr/0011-legacy-24h-release-ack.md` Accepted
- 结论: PASS（ADR-0011 可进入 Phase 1 实现；AC-60/63 仍未验证；T5.2/3/5/6/7 未做；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: NB-1 多组 shipped EXPIRED_FINANCE carve-out；NB-2 legacy_expired source/refund_id 与旧 addendum source 取代；NB-3 旧 consumer DLQ；NB-4 ADR 核对 future tests；NB-5 t5-status “未提交”；NB-6 ADR 新迁移属 Phase 3；AC-60/63/T5.1/2/3/5/6/7
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（T5.4 真实迁移/前缀不是 AC 全条；报告 §7）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3.4/T3.5/T3.7 收口 PASS（仅测试）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `4a743ee`..工作树（未提交；HEAD=`4a743ee`；仅新增 `t3_7_refund_admission_integration_test.go`；无生产代码/迁移/契约；3 tests 1.996s、full 69.961s、AfterSales 3.623s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/63 不升级；T3.4/T3.5/T3.7 无独立 AC）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3 / Amd1
- 结论: PASS（T3.4/T3.5/T3.7 可标 [x]；AC-60/63 仍未验证；NOT RELEASE）
- 取代: 无
- 阻断项: 无; 待办: AC-60/63 等 T5/TestAC60/TestAC63；NB-1 并发错误文本未断言；NB-2 T3.2 tasks “9 tests” 与 7 不符；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（T3.4/T3.5/T3.7 收口，不是 AC 验证；报告 §0/§9）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3.2 人工释放 ops CLI SCOPED-PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `4f7793c`..工作树（未提交；HEAD=`4f7793c`；`refund_commitment_release.go` `2ba93949…`、CLI `d3ccfc6d…`、test `b9a4ce24…`、plan `86d714cb…`；`.gitignore`/drop list 测试卫生；7 tests 6.122s、full 63.232s、vet/build 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-62/INV-45/D-24）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3 / Amd1 §4.3/§6.4
- 结论: SCOPED-PASS（T3.2 ops CLI；“仅授权角色”依赖 ops 部署控制；AC-60/63 仍未验证）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: ops runbook 在 -apply 前核对 Payment 对账窗口（AC-62）；reviewed_at 未参与幂等比较；测试未显式断言 permit/order/group 不变；USER_WITHDRAW/CANCELLED/同 authorization 不同 release 测试缺口；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-62 有引用 -> 已验证（T3.2 ops CLI；`TestReleaseCommitment*` 7 PASS；角色/对账窗口部署控制 NB）；AC-60/AC-63 未验证 -> 未验证

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3.6 AfterSales→Order 映射 SCOPED-PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `07291e6`..工作树（未提交；HEAD=`07291e6`；`workers.go` `3ea335a4…`、`refund_admission_request_test.go` `cc7260b6…`、plan `2bf321aa…`；`.dsh/.specify` 自动升级排除；`internal/services/order`/api/migrations/docs/specs 未改；pure 0.089s、aftersales 2.074s、order 52.293s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3 / Amd1 §4.4
- 结论: SCOPED-PASS（T3.6 AfterSales→Order 映射；168h hold 由既有 AfterSales worker；T3.6 可标 [x] 映射范围；T3.4/T3.5 仍 [ ]）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: 无真实 processRefundTask 集成断言（NB-3）；freight-only goods0/freight>0 归入 legacy amount-only（NB-1）；negative pending 被跳过（NB-2）；helper UNDETERMINED 未 normalize（NB-4）；no-lines 早返回绕过 UNDETERMINED 检查（NB-5）；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（T3.6 映射子集；报告 §0/§9）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3.4/T3.5 Phase 2 SCOPED-PASS（Order 侧）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `5db0f0b`..工作树（未提交；HEAD=`5db0f0b`；`refund_composition.go` `8aa0d0ef…`、`aftersales/responsibility.go` `87237f8d…`、plan `4758182f…`、settled test `7110890c…`；新增 `refundpolicy` `61106c25…`/`31dbba21…`、`t3_5_phase2_integration_test.go` `722a1f75…`；`refund_admission.go` 未改；`tasks.md` T3.4/T3.5 仍 `[ ]`；order 42.730s、policy 0.063s、AfterSales 定向 1.302s、vet 0、boundary 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3 / Amd1 §4.4
- 结论: SCOPED-PASS（Phase 2 Order 侧；AfterSales 枚举源等价；T3.6/168h 未做）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: T3.6 AfterSales 接线/168h 未做；quantity>0 数量超退测试缺口；quantity=0 部分金额边界产品确认；AfterSales 不 normalize 一致性；无 lines UNDETERMINED 错误文案；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（Phase 2 子集；报告 §0/§9）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3.4/T3.5 Phase 1 delta SCOPED-PASS（NB 加固）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `0740286`..工作树（未提交；HEAD=`0740286`；`refund_admission.go` 6/6；`refund_composition.go` `2a2468d4…`、`t3_5_line_composition_integration_test.go` `f1a7086d…`、plan `3abc51c7…`；6 个 Phase 1 测试 PASS；full 51.969s；`git diff 0740286 -- migrations api docs/specs` = 0）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3 / Amd1 §4.4
- 结论: SCOPED-PASS（Phase 1 delta；NB-1/2/4/6 已修；新增 NB-7 quantity=0 产品语义）；release_status: NOT RELEASE
- 取代: 无（原 2026-11-27 Phase 1 SCOPED-PASS 仍有效；本条为 NB 加固后的 delta 确认）
- 阻断项: 无; 待办: T3.4/T3.5 其余未做；NB-7 quantity=0 部分金额语义需产品裁决（不阻断 Phase 1）；NB-5 known=1 无 lines 的 amount-only 未发现；并发/known=0 amount-only/mixed 测试缺口；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（Phase 1 子集；报告 §0A/§10）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3.4/T3.5 Phase 1 行组成 SCOPED-PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `0740286`..工作树（未提交；HEAD=`0740286`；`refund_admission.go` 6/6；新增 `refund_composition.go` `6115b48f…`、`t3_5_line_composition_integration_test.go` `c5d4b9d1…`、plan `316b1dce…`；`tasks.md` T3.4/T3.5 仍 `[ ]`）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3 / Amd1 §4.4
- 结论: SCOPED-PASS（Phase 1 行组成 + commitment lines；T3.4/T3.5 其余未做）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: responsibility/reason_code/168h/T3.6 未做；SETTLED/known=1 prior/positive freight/idempotency/concurrency 测试缺口；plan Draft 状态与“唯一键兜底”措辞；header 冲突未比较 order/group/source；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（Phase 1 子集；报告 §0/§10）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T3 审计 + T3.1/T3.3 不变量测试 SCOPED-PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `7d103a5`..工作树（未提交；HEAD=`7d103a5`；新增 `t3_invariants_integration_test.go` `e167630e…`、`t3-audit.md` `44236a31…`；`tasks.md` `7796b327…`；`git diff` 无内部非测试代码/迁移/proto/契约）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md` v1.11（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission.md` Rev 2.3（§4.4/Amd1 §6.5）
- 结论: SCOPED-PASS; 范围: T3.1/T3.3（公共路径测试 + 全包 permit 写路径 grep）；T3.2/T3.4/T3.5/T3.6 缺口审计；release_status: NOT RELEASE
- 取代: 无
- 阻断项: 无; 待办: tcc/worker permit 路径未测试（grep 审计）；CONSUMED partial 分支未测试；outbox 断言按 aggregate_id；审计“Tx1 前”应改为“Tx1 内写前”；审计行号/GRANTED→REVOKED/zero UPDATE 829/EOF 修正；T3.2/T3.4/T3.5/T3.6 需 Plan/人类批准；AC-60/63 未验证
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（T3.1/T3.3 子集；报告 §5）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T2.5/T2.6/T2.7 复审 PASS（B1 消解；ADR-0010）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待合入；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `45fe958`..工作树（未提交；HEAD=`45fe958`；`refund_seq.go` `8c02a7c2…`、`refund_seq_integration_test.go` `77d4d54e…`、`legacy_backfill_integration_test.go` `dd205dbb…`、`ADR-0010` `c5b6643a…`、plan `77ef33ed…`、tasks `75abf7a1…`；tracked diff 仅 `tasks.md` 3/3 行）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md`（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission-amd1.md` §6.5（事务范围由 **ADR-0010** 取代）；`docs/adr/0010-legacy-refund-seq-autonomous.md`（Accepted）
- 结论: PASS（实现阶段；T2.5/T2.6/T2.7；B1 消解；ADR-0010）；**可交人类合入**；T2.8/T3 未做；AC-60/AC-63 仍未验证（子集）；release_status: NOT RELEASE（PASS 只表示该范围证据满足，不是 Release）
- 取代: 2026-11-27 `审查裁决: PAY-SETTLE-01 - T2.5/T2.6/T2.7 实现复审 FAIL（1 阻断）`（仅结论 FAIL -> PASS；原条目保留）
- 阻断项: 无（B1 消解：`nextLegacyRefundSeq` 独立短事务 commit、rollback 不复用；`TestLegacyRefundSeqRollbackDoesNotReuse` PASS；ADR-0010 Accepted 取代 Amd1 §6.5 事务范围）；待办: AC-60/63 等 T3.5/T3/T5；T2.8/T3 未做；NB: 0019 注释 stale、ADR-0010 标题/Status、plan“不新开”、测试未持 orders 行锁、CLI exit 2 文档
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（T2.5/T2.6/T2.7 子集；报告 §0A/§6）

### 2026-11-27 审查裁决: PAY-SETTLE-01 - T2.5/T2.6/T2.7 实现复审 FAIL（1 阻断）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待裁决；作者 `lead` 不作 Reviewed-by）; 级别: 实现变更; 阶段: 代码; base..head: `45fe958`..工作树（未提交；HEAD=`45fe958`；新文件未跟踪：`legacy_backfill.go` `f686acee…`、`refund_seq.go` `7b5a340a…`、两个测试 `72fd8179…`/`a22bdb41…`、`cmd/.../main.go` `f888d860…`、`t2.5-plan.md` `7721b90e…`；tracked diff 仅 `tasks.md` 3/3 行）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md`（AC-60/AC-63）；`docs/adr/0007-payment-settlement-admission.md` §4.4；`docs/adr/0007-payment-settlement-admission-amd1.md` §6.5/§12.5.5
- 结论: FAIL; 范围: T2.5/T2.6/T2.7；T2.5/T2.7 测试通过，T2.6 B1（同 tx rollback 复用 seq）；AC-60/AC-63 未验证（T2.5/T2.6/T2.7 子集）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: **B1** T2.6 `nextLegacyRefundSeq` 在调用方事务内取号；rollback 回滚 `next_seq`，下一次复用同一 seq（实测两次 `seq=1`），与 ADR Amendment 1 §6.5“不得复用/回退”、迁移 `0019:55-58`“never reused or rolled back”冲突；代码注释自行弱化为“committed allocations”（宪法 4/7/20/22）。; 待办: 人类/架构裁决“独立提交取号”vs“修正‘不得复用/回退’为已提交 id 不复用”；加 rollback 测试；NB-1 部分失败、NB-2 零元+已捕获、NB-3 计数、NB-4 exit 2、NB-5 引用；T2.8/T3 未做
- AC 位移: `docs/specs/0002-payment-settlement-admission.md` AC-60/AC-63 未验证 -> 未验证（T2.5/T2.6/T2.7 子集；T2.6 B1；报告 §6）

### 2026-11-27 人类批准: SDD-STRUCT-ALIGN-01 - Spec Kit 双布局试点（Spec + 实现 PASS）

- `change_id: SDD-STRUCT-ALIGN-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（Spec PASS + 实现 PASS）;
  `级别: 契约变更（工具链）`; `阶段: 合入前`.
- 人类 2026-11-27 批准方案 A（双布局 + 自举试点）+ Spec.md 一行指针；Spec 链接的
  `docs/adr/0009-spec-kit-dual-layout.md` 同批接受。
- Spec: `specs/sdd-struct-align-01/spec.md` **Approved**；ADR-0009 **Accepted**；
  AC-1…AC-6 **已验证**（reviewer 独立实测；AC-1 修正为 `FEATURE_DIR` + `--paths-only`
  的 `FEATURE_SPEC` 两条断言）。
- 实现：新增 `specs/README.md`、`Spec.md` 末行一行指针；`docs/specs/0001/0002` 未迁移/未改写；
  核心模板/脚本/代码未改；无业务行为/AC。
- 结果：实现 **PASS**；`NOT RELEASE`；合入由人类执行。本条落盘，**未 commit/未 merge**。

### 2026-11-27 审查裁决: SDD-STRUCT-ALIGN-01 - 实现复审 PASS（AC-4/AC-5 已验证）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待合入；作者 `lead` 不作 Reviewed-by）; 级别: 契约变更（工具链）; 阶段: 代码; base..head: `6a66ea5`..工作树（未提交；HEAD=`6a66ea5`；spec sha256 `d8384b192fdd1462ebfe4de2480366bcde1b32d9636615b504fbb70a6c274bb7`、`specs/README.md` `4c9a7f06e46ce483b7a58045ef75acd7ab400019a15351f4bff4b1ea3dd36b57`、`Spec.md` `5866ee3ee29ddfd56c9f88d79311aac8ba41e2ad816fee2f59d3dc82b5731a40`、ADR `87bc3688b35f90ddc0e0992ba15f84fbbd893092f6d842681490c112ceed7e09`；`docs/specs/`/核心模板/脚本 diff 0）
- Spec 和 ADR: `specs/sdd-struct-align-01/spec.md`；`docs/adr/0009-spec-kit-dual-layout.md`（Proposed）
- 结论: PASS（实现阶段；AC-4/5 已验证，AC-1/2/3/6 保持已验证）；**可交人类合入**；release_status: NOT RELEASE（PASS 只表示该范围证据满足，不是 Release）
- 取代: 无
- 阻断项: 无; 待办: 人类合入；Release 由人类；NOT RELEASE；合入前作者把 Spec header `Status` 从 Draft 更新为 Approved（人类已批准，非阻断）
- AC 位移: `specs/sdd-struct-align-01/spec.md` AC-4 未验证 -> 已验证（`docs/specs/0001/0002` diff 0；`Spec.md` 仅 +1 行、无删改；报告 §0B）；AC-5 未验证 -> 已验证（`specs/README.md` 28 行覆盖 AC-5；报告 §0B）；AC-1/2/3/6 保持已验证

### 2026-11-27 审查裁决: SDD-STRUCT-ALIGN-01 - Spec 复审 PASS（B1 消解）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 契约变更（工具链）; 阶段: Spec; base..head: `6a66ea5`..工作树（未提交；HEAD=`6a66ea5`；spec sha256 `b2303b5cdc295d7e27461adf9b1261ce2c469784072891748db639a4b66890d3`、ADR `87bc3688b35f90ddc0e0992ba15f84fbbd893092f6d842681490c112ceed7e09`、plan `239d054b5ac4e593f9dd827835e3b139372935e59d9f1cc969e1fca224c99322`、tasks `aef4a686f61958975af4209bcf8388bc85ae33f08bf48d3add48fab44c0a9155`；新文件未跟踪，final sha 以文件 sha256 为准）
- Spec 和 ADR: `specs/sdd-struct-align-01/spec.md`；`docs/adr/0009-spec-kit-dual-layout.md`（Proposed）
- 结论: PASS（Spec 阶段；AC-1/2/3/6 已验证，AC-4/5 未验证、实现阶段复审）；**Spec 可交人类批准**；release_status: NOT RELEASE（PASS 只表示该范围证据满足，不是 Release）
- 取代: 2026-11-27 `审查裁决: SDD-STRUCT-ALIGN-01 - Spec Kit 双布局试点 Spec FAIL（1 阻断）`（仅结论 FAIL -> PASS；原条目保留）
- 阻断项: 无（B1 消解：FR-001/AC-1 改为 `--json --require-spec` 的 `FEATURE_DIR` + `--paths-only --json` 的 `FEATURE_SPEC`，两条实测 exit 0；NB-1 行号 `check-prerequisites.sh:20/:110-125/:139-169`、`create-new-feature.sh:280/:424-425` 已核；NB-2 AC↔FR 已加；NB-3/NB-4 ADR 已改）；待办: 人类批准后实现 AC-4（`Spec.md` 指针）与 AC-5（`specs/README.md`），代码阶段复审；AC-4/5 不得在 Spec 阶段标已验证
- AC 位移: `specs/sdd-struct-align-01/spec.md` AC-1 未验证 -> 已验证（两条命令 exit 0；报告 §0A）；AC-2/3/6 保持已验证；AC-4/5 保持未验证（实现阶段）

### 2026-11-27 审查裁决: SDD-STRUCT-ALIGN-01 - Spec Kit 双布局试点 Spec FAIL（1 阻断）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 契约变更（工具链）; 阶段: Spec; base..head: `6a66ea5`..工作树（未提交；HEAD=`6a66ea5`；新文件全部未跟踪：spec sha256 `eb29fe1a1b518743a47e661eb97d4a2181295255ef011edea6027960a18d1520`、ADR `a489df1c24c9cf42d5232b6807447f240ec195f62d8d79ece7ce34bbc59f4d8a`、plan `c9f0797e20addc06c7196a7ac18697687df28dd3bd0d1236b16bb899e4aa6258`、tasks `aef4a686f61958975af4209bcf8388bc85ae33f08bf48d3add48fab44c0a9155`；tracked diff vs base = 0）
- Spec 和 ADR: `specs/sdd-struct-align-01/spec.md`；`docs/adr/0009-spec-kit-dual-layout.md`（Proposed）
- 结论: FAIL; 范围: Spec 完整性/ADR/命令实测/边界/AC 状态；AC-2/3/6 已验证，AC-1 未验证（FR-001 `FEATURE_SPEC` 不在 `--json` 输出），AC-4/5 未验证（实现阶段）；release_status: NOT RELEASE
- 取代: 无
- 阻断项: **B1** FR-001/AC-1 断言 `check-prerequisites.sh --json --require-spec` 的 `FEATURE_SPEC`，但 JSON 模式只输出 `FEATURE_DIR`/`AVAILABLE_DOCS`（`FEATURE_SPEC` 只在 `--paths-only`）；Spec Assumptions 禁改脚本，AC-1 不可达；修正 FR-001/AC-1 后重审。; 待办: NB-1 可达性只给 `common.sh:163-230`（check-prerequisites/create-new-feature 无行号）；NB-2 AC 表原无 AC↔FR 映射（reviewer 已补）；NB-3 ADR 核对仍写“本仓待验证”；NB-4 ADR 背景把 tasks 说成总是要求；人类批准后实现 AC-4/5 并复审
- AC 位移: `specs/sdd-struct-align-01/spec.md` AC-1 未验证 -> 未验证（FR-001/`--json` 无 `FEATURE_SPEC`；报告 §2）；AC-2 未验证 -> 已验证（`--require-tasks` exit 0，`AVAILABLE_DOCS:["tasks.md"]`；报告 §2）；AC-3 未验证 -> 已验证（缺 plan/tasks/spec/目录 exit 1；报告 §2）；AC-4 未验证 -> 未验证（`Spec.md` 指针待实现；报告 §3）；AC-5 未验证 -> 未验证（`specs/README.md` 未创建；报告 §3）；AC-6 未验证 -> 已验证（resolver 含附录 A；报告 §2）

### 2026-11-27 人类决定: GOV-C2-TEMPLATE-01 - C-2 以 preset append 加附录 A

- `change_id: GOV-C2-TEMPLATE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（PASS）;
  `级别: 治理变更`; `阶段: 落地`.
- 人类选择 **B（装 PyYAML + preset append）**；user-site `pyyaml 6.0.4` 已安装（经人类批准；
  只写用户目录，未改 Homebrew 系统包）。
- `.specify/presets/gin-kratos-spec/`：`preset.yml` 为 Spec Kit 1.4.3 schema 1.0；
  `spec-template.append.md` 含附录 A 8 项；`specify preset list` 显示 enabled；
  `resolve-template.sh spec-template` exit 0、145 行 = 核心模板 + 附录 A；override 已删；
  核心模板未改。
- 维护：preset append 自动叠加核心模板；宪法附录 A 变化时更新 append 文件
  （preset description 已注明）。
- 未 commit/未 merge（本条落盘后由 C-2 提交）。

### 2026-11-27 审查裁决: GOV-C2-TEMPLATE-01 - Spec 模板附录 A 对照 preset append PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更; 阶段: Spec; base..head: `a0ec6ba`..工作树（未提交；HEAD=`a0ec6ba`；preset.yml sha256 `74d7ceb1bea644daf62c4e97c174b0899b98c0bdf46a93ea22691224d6225828`，append sha256 `31b56a1066085be7c557923bbc1f5642e055215e4fbf8f315d653b7e629854e9`，.registry sha256 `b945dd764b47180c9af7eae6800d51ec93d864d9b7e140722bf2882eb5ec780a`，核心模板 sha256 `3945437fc35cd30a5b2bf7beea680337c3516826d3efa5a6b92c4a7eca1ba28e`，resolver sha256 `829e227096abc8bf0889889ec9f792f503ca5d395b7836a8a7eb739ee75214e7`；宪法/AGENTS 与 base 相同 `414b94a6b9419a01abc7573036de9eceda4c0f75120f9d6bd9cf9b2163b8ba4f`/`05d948fbac7f466d187bb054143f9fff3d44d310295d62e90a06fc7bc804021b`）
- Spec 和 ADR: 无（`.specify/presets/gin-kratos-spec/{preset.yml,spec-template.append.md}` + `.specify/presets/.registry`；override 已删除；核心模板/宪法/AGENTS 未改）
- 结论: PASS（**preset append 不影响 PASS**）; 范围: preset append（8 项含 NB-1/2/3 的 EARS/MUST、AC 编号、延期禁止项）；resolver 输出=核心模板+附录段（145 行，附录 A 对照 1 处；`--json` `TEMPLATE_CONTENT` 5324 字符）；无实例名/业务 AC 变更；release_status: NOT RELEASE（PASS 只表示该范围证据满足，不是 Release）
- 取代: 无
- 阻断项: 无; 待办: NB-1…NB-5 已消解（append 内容补 EARS/MUST、AC 编号、延期禁止项；override 删除后 NB-4 消失；description 明写“Appendix A 变化时同步本文件”）；preset append 自动叠加核心模板，人类 B 选择的维护风险已由该方式覆盖
- AC 位移: 无（工具链/治理变更，不涉及 AC 状态）；方案变更: 原 override 方案（sha256 `a546438a75131c57d6e65229e64064eed9c0cad0b8063b4002e5a1bc409c1d8a`）已删除，改为 preset append；final sha: `preset.yml` `74d7ceb1bea644daf62c4e97c174b0899b98c0bdf46a93ea22691224d6225828`、`spec-template.append.md` `31b56a1066085be7c557923bbc1f5642e055215e4fbf8f315d653b7e629854e9`、`.registry` `b945dd764b47180c9af7eae6800d51ec93d864d9b7e140722bf2882eb5ec780a`（preset 文件未跟踪；diff hash 会随条目文字变化，故不作为绑定）；证据: `docs/collab/qc-reports/REV-GOV-C2-TEMPLATE-01.md` §0A

### 2026-11-27 人类批准: GOV-SPEC-SYNTAX-01 / GOV-CORE-RESTORE-01 - 宪法 v2.2.0 生效

- `Actor: human (Director)`; `Reviewed-by: reviewer-syntax`（final PASS）；`级别: 治理变更`.
- 人类批准宪法 **v2.2.0** 最终文本（含 v2.1.0 的 Spec Kit 语法放宽与 v2.2.0 的 L2/L3 恢复）；
  `AGENTS.md` 同次批准。`Approved/Effective/Last Amended = 2026-11-27`。
- 批准前已确认：无“外部复审”概念，reviewer 即独立 subagent；术语更正不影响 PASS。
- 生效范围：治理文本；不改代码/AC 状态。未 commit/未 merge；合入由人类执行，并需一并提交
  `docs/archive/**`、`docs/review-tracking-archive.md`、审查报告与 `docs/convert/**` 等未跟踪文件。

### 2026-11-27 人类更正: GOV-CORE-RESTORE-01 - 不存在“外部复审”；reviewer 是独立 subagent

- 人类指出：本项目没有“外部复审”这一角色/概念；审查者就是独立 subagent（AGENTS §1）。
- 措辞更正（不改变规则语义）：宪法 12 与 AGENTS §3 改为“审查者（独立 subagent）的裁决是
  唯一审查结论；审查者之外的其他输入（外部 agent、顾问、自动扫描、对话建议）只作问题提案”。
- 旧 CONVENTIONS §2.2 的原意（非审查者输入不能直接成为契约/AC/阻断依据）保留，但不再使用
  “外部复审”这个名称。
- 请 reviewer 同步更正其报告与台账条目中的“外部复审”措辞；本更正不改 AC/状态，
  不 commit/merge。

### 2026-11-27 人类决定: GOV-CORE-RESTORE-01 - 恢复 L2 治理元数据与 L3 高风险领域条款；宪法 v2.2.0

- `change_id: GOV-CORE-RESTORE-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（final PASS）;
  `级别: 治理变更`; `阶段: 落地`; `人类批准: 2026-11-27（v2.2.0 最终文本批准）`.
- 宪法 v2.1.0 -> **v2.2.0**（MINOR：新增/恢复规则，不是删除或重定义原则；非 MAJOR）。
- **L2**：宪法 12 明确审查者（独立 subagent）的裁决是唯一审查结论；审查者之外的其他输入
  只作问题提案、必须引用当前 HEAD、找不到标 `[不确定]`、已裁决按文档漂移处理、且不削弱
  第 9 条的安全/权限/数据完整性/迁移阻断；AGENTS §2 跨服务
  integration owner（既有角色兼任，不新增角色）；AGENTS §3 裁决补 `review_scope`/
  `release_status`/`spec_version`/`adr_revision`/`verification`/INV/`baseline_impact`，
  HEAD 变化重新确认，plan 写 `baseline_impact` 与 `stop_conditions`。
- **L3**：宪法 15 覆盖订单/开发默认值、必需依赖构造期必填/启动 fail-fast、可选能力显式
  Options、测试替身仅 `_test.go`/build tag、启动失败非零退出；宪法 23 恢复 II.5 两条
  IF/THEN、`REVOKED` permit 不得自行恢复、commitment 规则、Σ 等式、`order.paid` 兼容期
  两层（兼容期四项+禁 flag；灰度影子期 ADR 切换/owner/收口+生产默认 OrderSettled）；
  宪法 26 恢复 `database/sql`+CAS、GORM 文件级读侧、`apperr`/`fmt.Errorf("%w")`/
  `docs/contracts.md` 错误映射。
- 收益：恢复 v1.3.0 的资金/履约/启动失败硬约束，使 L2/L3 审查有可引用条款。
  停止条件：若恢复条款与宪法 8/9/17 冲突，或同一变更因恢复条款第二次判为设计问题，
  回退对应条款并记台账；连续两个变更后复查。
- 独立审查：SCOPED-PASS -> NB-11 逐字化 FAIL -> 两层结构恢复 **final PASS**；
  报告 `docs/collab/qc-reports/REV-GOV-CORE-RESTORE-01.md`。
- 人类更正（2026-11-27）：不存在“外部复审”；reviewer 就是独立 subagent；其他输入才作问题提案。
- 未 commit/未 merge；人类批准最终文本后生效。

### 2026-11-27 审查裁决: GOV-CORE-RESTORE-01 - NB-11 两层结构恢复 final PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更; 阶段: Spec; base..head: `9e81497`..工作树（未提交；HEAD=`9e81497`；final head：宪法 sha256 `beffa845af65d32bec3de24c031d726e7beee4ed26414fb7e70ba01f873c629d`、AGENTS sha256 `597fb0f700727a99c596f561b5699daffa97474f1abdf58a3c4e91571cee874e`、`git diff 9e81497` sha256 `3ff0c5a95038ddc4dd61faa51863fdd450b2e38678310ca4cb952abbfe6f2e19`；落盘后 hash 见报告 §8）
- Spec 和 ADR: 无（宪法 v2.2.0 / `AGENTS.md` 修改）
- 结论: PASS; 范围: NB-11 两层结构恢复（兼容期四项 + flag 禁止；灰度影子期 ADR 切换步骤/owner/收口日期 + 生产默认 `OrderSettled`/ADR 等价事实）；NB-8/NB-12/NB-13 已确认；release_status: NOT RELEASE（PASS 只表示该范围证据满足，不是 Release）
- 取代: 2026-11-27 `审查裁决: GOV-CORE-RESTORE-01 - NB-11 逐字化 FAIL（1 阻断）`（仅结论 FAIL -> PASS；原条目保留）
- 阻断项: 无（B1 已消解）; 待办: 人类批准前补收益/停止条件与 2.2.0 MINOR 理由；NB-10 段落过载不阻断；“ADR 批准的版本化兼容期”未逐字（附录 B + 影子期 ADR 要求可推出，不阻断）
- AC 位移: 无（治理变更，不涉及 AC 状态）；证据: `docs/collab/qc-reports/REV-GOV-CORE-RESTORE-01.md` §0C
- 术语更正: 2026-11-27 人类更正“外部复审” → “审查者之外的其他输入”（审查者 = AGENTS §1 独立 subagent）；规则语义未变，**术语更正不影响 PASS**（B1/NB 不受影响）。

### 2026-11-27 审查裁决: GOV-CORE-RESTORE-01 - NB-11 逐字化 FAIL（1 阻断）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更; 阶段: Spec; base..head: `9e81497`..工作树（未提交；HEAD=`9e81497`；NB-11 final head：宪法 sha256 `2121158a023214b8d4a5bf8e06cf8595f312004aaf963431201de1b211bdb887`、AGENTS sha256 `597fb0f700727a99c596f561b5699daffa97474f1abdf58a3c4e91571cee874e`、`git diff 9e81497` sha256 `38c24b6c315cc87679fc5bf842d74ab43b7a9f2727ab55456f09b841a96d87d0`；落盘后 hash 见报告 §8）
- Spec 和 ADR: 无（宪法 v2.2.0 / `AGENTS.md` 修改）
- 结论: FAIL; 范围: NB-11 逐字化后的宪法 23 兼容期范围；NB-8/NB-12/NB-13 逐字化已复核无新问题；release_status: NOT RELEASE
- 取代: 2026-11-27 `审查裁决: GOV-CORE-RESTORE-01 - final confirmation PASS`（仅结论 PASS -> FAIL；原条目保留）
- 阻断项: **B1（NB-11 逐字化）** 新 23 把“默认消费者切换/收口条件/移除日期/回滚路径”和“不得以 flag 默认 false 长期保留”全部挂在“灰度影子期的兼容期”下；旧 II.1 第一段把这些要求挂在“版本化兼容期”（含 BFF/旧消费者双发），只有 ADR 切换步骤/owner/收口日期与生产默认 `OrderSettled` 属于灰度影子期。纯 BFF 兼容期因此不再需要移除日期/回滚/收口条件，可长期保留 → 违反旧 II.1 的兼容期控制与宪法 6 的渐进式兼容。; 待办: 把四项+flag 禁止恢复到“兼容期”（含 BFF），ADR 切换步骤/owner/收口日期留在“灰度影子期”；重新审查后 PASS；人类批准前补收益/停止条件与版本理由
- AC 位移: 无（治理变更，不涉及 AC 状态）；证据: `docs/collab/qc-reports/REV-GOV-CORE-RESTORE-01.md` §0B

### 2026-11-27 审查裁决: GOV-CORE-RESTORE-01 - final confirmation PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更; 阶段: Spec; base..head: `9e81497`..工作树（未提交；HEAD=`9e81497`；final head：宪法 sha256 `d6f21e2d9dd5f7f42942c91d8e8e75f1af4570a4e5bf7f3bc627fe3d5329ae94`、AGENTS sha256 `fb2f7a6e7e82d8d28e1cbf6e876a73903f9f163d83d87577373fc2903b375c19`、`git diff 9e81497` sha256 `d44e0812128230923265f04266a40cdb7a12333c2409ef8a8962c337197a28dd`（评审输入）；落盘后 hash 见报告 §8）
- Spec 和 ADR: 无（宪法 v2.2.0 / `AGENTS.md` 修改）
- 结论: PASS; 范围: 补入 §5 的 II.5 两条 IF/THEN、II.1 第二段、I.2 限定、III.4 apperr、§2.2 后果 + NB-1…NB-9 + §3 复审纪律；release_status: NOT RELEASE（PASS 只表示该范围证据满足，不是 Release）
- 取代: 2026-11-27 `审查裁决: GOV-CORE-RESTORE-01 - L2/L3 高风险条款恢复 SCOPED-PASS`（仅结论 SCOPED-PASS -> PASS；原条目保留）
- 阻断项: 无; 待办: NB-8 的“写入审查报告”措辞、NB-10 段落过载（不阻断）、NB-11/NB-12/NB-13 观察；人类批准前补收益/停止条件与 2.2.0 MINOR 理由
- AC 位移: 无（治理变更，不涉及 AC 状态）；证据: `docs/collab/qc-reports/REV-GOV-CORE-RESTORE-01.md` §0A

### 2026-11-27 审查裁决: GOV-CORE-RESTORE-01 - L2/L3 高风险条款恢复 SCOPED-PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待批准；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更; 阶段: Spec; base..head: `9e81497`..工作树（未提交；HEAD=`9e81497`；评审输入 `git diff 9e81497` sha256 `682be3ca70ff76ead2ec2eeffc852ad1e01902b648b73536b226f37097bd7b53`，宪法 sha256 `32ae52cfa1b5d05699f3bf12d886314f4ea8e12742e30df2bd3a09c3c97bf81b`，AGENTS sha256 `baf82ba092e02ffbb5d6154cf44fe1d91f87ae81416482a60ebd70b99ccfe409`；落盘后 hash 见报告 §8）
- Spec 和 ADR: 无（宪法 v2.2.0 / `AGENTS.md` 修改）
- 结论: SCOPED-PASS; 范围: L2（审查者之外的其他输入、integration owner、reviewer 元数据）+ L3（15/23/26）+ 版本 2.2.0；未覆盖: II.5 两条 IF/THEN、II.1 ADR/影子期/生产默认、I.2 开发默认值/订单范围、III.4 apperr 契约映射、§2.2 `[不确定]`/文档漂移、§3 变更输入/HEAD 重确认/baseline_impact 依据、§4.1 spec_version/adr_revision/verification/INV 依据/数据迁移（详见报告 §5）
- 取代: 无
- 阻断项: 无（列出的恢复项无阻断；12/9 交互、23“commitment 创建”措辞、integration owner 角色、`release_status=PASS` 定义为 NB）; 待办: NB-1…NB-10 + 人类批准前补收益/停止条件、版本 2.2.0 MINOR 理由、§5 未覆盖旧限定
- AC 位移: 无（治理变更，不涉及 AC 状态）；证据: `docs/collab/qc-reports/REV-GOV-CORE-RESTORE-01.md`

### 2026-11-27 人类决定: GOV-SPEC-SYNTAX-01 - 允许 Spec Kit 原生语法；宪法 v2.1.0

- `change_id: GOV-SPEC-SYNTAX-01`; `Actor: lead`; `Reviewed-by: reviewer-syntax`（re-review PASS）;
  `级别: 治理变更`; `阶段: 落地`; `人类批准: 2026-11-27（v2.1.0 批准）`.
- 宪法 v2.0.0 -> **v2.1.0**（MINOR：放宽 EARS 强制 + 新增延期清单/治理变更级别；非 MAJOR）。
- 改动：附录 A 行 1 允许 EARS 或 Spec Kit 原生语法（Given/When/Then + FR/SC）；新增
  “Spec Kit 兼容”注（Acceptance Scenarios 必须映射到 AC；默认布局用目录名作 change_id，
  迁入扁平布局保留台账已登记 id）；Spec 必须回答附录 A 问题而非固定章节；新增延期清单
  （延期≠豁免）；change_id 与 Spec 身份分开（长期 Spec 在台账登记，历史不回溯补登；
  同一时间一个 change_id）；tasks `[X]` 只是执行进度；审查者改为有运行时的外部 subagent
  （静态回退需人类书面豁免）；`speckit-implement` 分批/无阶段参数；台账同日按插入位置；
  尾注在合入提交；evidence 路径分流；模板覆盖层 replace vs append；实现变更做第 4-8 步、
  plan 一页以内；AGENTS 级别加“治理变更”。
- 收益：`speckit-specify` 生成的 Spec 不再需要改写为 EARS；可判定性、异常分支、错误码、
  证据要求不降低。停止条件：若出现用 Spec Kit 语法规避可判定 AC、异常分支或证据，
  恢复 EARS 强制并记入台账；连续两个变更后复查。
- 独立审查：`reviewer-syntax` 首轮 **FAIL**（B1：change_id 与 SPEC-0002 已登记
  `PAY-AC50-REVIEW-01` 冲突）→ 作者修复 → **re-review PASS**；报告
  `docs/collab/qc-reports/REV-GOV-SPEC-SYNTAX-01.md`。
- 未 commit/未 merge；人类批准最终文本后生效。

### 2026-11-27 审查裁决: GOV-SPEC-SYNTAX-01 - 宪法 v2.1.0/AGENTS 治理调整 re-review PASS

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（待人类批准；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更; 阶段: Spec; base..head: `9e81497`..工作树（未提交；HEAD=`9e81497`；re-review 被审状态 = 作者修复后、reviewer 落 L5/台账前的 `git diff 9e81497` sha256 `23cbdb0b8a9ece434dbf2890419ef83031cf8325866d2fdf3ec9873389c68800`，宪法 sha256 `1314c3a169848bc10351bb228241ef53623d15c6a63579b473733013ead3e95a`，`AGENTS.md` sha256 `cd6d4394ac286bc23ae1221377e00dfed09a8cceb95324fb885d013af842f3cb`；落盘后 hash 见报告 §0A。**final head（实例名移除后）**：宪法 sha256 `f844060ee4b51d1d9c01d666b577b1bc874595a40a4f7d487b7c9af08be374b6`、AGENTS sha256 `e6e05c3dde851a7528e627a672ff133707ce92cd366b1a4a0abd8c62a6456d6f`、`git diff 9e81497` sha256 `0d3f4abc0caaaa64dba57521f7f985dffe8bdaadb9c80c4ea1314a774cf57535`（含 reviewer 前一轮落盘；本轮落盘后见报告 §0A））
- Spec 和 ADR: 无（宪法/`AGENTS.md` 修改）；被审：`.specify/memory/constitution.md` v2.1.0、根 `AGENTS.md`、`docs/specs/0002-payment-settlement-admission.md` §15.2/§15.3（L5 补行与更新）
- 结论: PASS（**final confirmation：实例名移除不影响 B1**，PASS 仍成立）; 范围: re-review B1 + NB-1…NB-10 + NB-14 + L1 + L4 + L5；静态审查；不含代码、SPEC-0001/0002 其余 AC 语义、C-2/C-3/C-4/D-2、13 个 addendum
- 取代: 2026-11-27 `审查裁决: GOV-SPEC-SYNTAX-01 - 宪法 v2.1.0/AGENTS 治理调整 FAIL（1 阻断）`（仅结论 FAIL -> PASS；原条目保留为历史）
- 阻断项: 无（B1 已消解：宪法 30 分离 Spec 身份与 change_id，点名 SPEC-0002 `PAY-AC50-REVIEW-01`/父 `PAY-SETTLE-01`，历史不回溯补登；附录 A 验收表行分离 AC 编号与 change_id）; 待办: NB-13 + R-4 + R-5 **本次不阻断**（NB-12 已由 2026-11-27 人类指示条目记录收益/停止条件）；R-1/R-2/R-3 已由最终改动消解；L2/L3 **本次不阻断**、另行修订
- AC 位移: SPEC-0001 AC-22/28/29/30/35/37 未验证 -> 未验证（原仅 §15.3 延期清单、无验收表落点；本次在 SPEC-0002 §15.2 补当前值行，证据/备注指向 §15.3；状态未变）；其余 AC 无位移；证据: `docs/collab/qc-reports/REV-GOV-SPEC-SYNTAX-01.md` §0A

### 2026-11-27 审查裁决: GOV-SPEC-SYNTAX-01 - 宪法 v2.1.0/AGENTS 治理调整 FAIL（1 阻断）

- Actor / Reviewed-by: `reviewer-syntax`（独立 subagent，与作者 `lead` 不同 actor） / `human`（本次调整的人类指示人；**尚未批准本裁决或 v2.1.0 文本**；作者 `lead` 不作 Reviewed-by）; 级别: 治理变更（宪法 Governance；AGENTS §4 的“级别”只列契约/实现，本值不在格式内，见报告 NB-14）; 阶段: Spec; base..head: `9e81497`..工作树（未提交；HEAD=`9e81497`；评审字节绑定：`git diff 9e81497` sha256 `21b4a9941e6d9d8b59305529591dea51b3e0a7739c8f7ca11757f07523849868`，宪法 sha256 `411b15f46c594c635258b2ffce218d9a3a076d98e6658f3fec3384458f2e829b`，`AGENTS.md` sha256 `444e75ae69ead387a4c75ab6cba1404f3389fae281fdce99a1a4867280c2d5bf`）
- Spec 和 ADR: 无（宪法/`AGENTS.md` 修改；`.specify/memory/constitution.md` v2.1.0 与根 `AGENTS.md` 工作树）
- 结论: FAIL; 范围: 宪法 v2.1.0（1/27/30/附录 A/Governance 版本）与 `AGENTS.md` §1–§6 的 v2.1 调整；静态审查（仅工具行为实测：`check-prerequisites` exit 1、`common.sh:642-650` override=replace、`git diff --check` exit 0）；不含代码、SPEC-0001/0002 AC 语义、C-2/C-3/C-4/D-2、13 个 addendum
- 取代: 无
- 阻断项: **B1** 宪法 30 新增“扁平文件取文件名主干”分支，与 SPEC-0002 已登记 `change_id: PAY-AC50-REVIEW-01`/`parent_change_id: PAY-SETTLE-01`（`docs/specs/0002-payment-settlement-admission.md:8-9`）、SPEC-0001 无 change_id、以及“扁平 Spec 原地升版、一生多 change_id”（`docs/specs/README.md:3,59-76`）冲突；文本未限定“新 Spec”，“登记后不得更换”只挂在“两者都没有”分支，使同一 Spec 出现两个 change_id，违反宪法 30“一个 Spec 一个 change_id”与“登记后不得更换”; 待办: NB-1（`FR/SC` 来源 vs 编号、Acceptance Scenarios 未逐条入表）、NB-2（`MUST` 未纳入 `SHALL/THEN` 形容词禁令）、NB-3（Spec Kit 目录 vs 扁平文件布局）、NB-4（静态回退无可判定触发条件）、NB-5（`checklists` 的 `[x]` 语义与 AGENTS §6 冲突）、NB-6（`speckit-implement` 在本仓不可运行且无阶段参数）、NB-7（同日/补记台账）、NB-8（宪法 30“提交尾注”vs AGENTS §4“合入提交”）、NB-9（审查报告 evidence 路径与本仓实际/qc-reports 冲突）、NB-10（延期 vs 豁免边界、缺 INV/逐台账/status/thread）、NB-11（SPEC-0002 §15.3“附录 A 尚未定义”已过时）、NB-12（最小增量未写可验证收益/停止条件）、NB-13（2.1.0 版本语义可争，[TODO]）、NB-14（“治理变更”不在宪法 3/AGENTS §4 级别内）；继承项 L1–L5 只列不改
- AC 位移: 无（治理变更，不涉及 AC 状态）；证据: `docs/collab/qc-reports/REV-GOV-SPEC-SYNTAX-01.md`（头部 review_scope/release_status/INV/Actor/Reviewed-by 齐全）

### 2026-11-27 human decision: freeze lift extended to T2->T3->T4->T5->P0

- Human decision (2026-11-27, after `reviewer-c3` G-1): the ruling 9-A freeze lift is
  extended from "Phase 0-R closeout + T2.4 remaining" to the full order
  **T2->T3->T4->T5->P0 closure** (ruling 7-B). T2.5/T2.6/T2.7, T3, T4 and T5 may
  proceed under the parent; no merge/Release; all other freeze constraints remain.
- This resolves the G-1 gate in `REV-GOV-CONVERT-01-C3.md`; the reviewer's
  SCOPED-PASS stands. `tasks.md` remains a view; this entry is authoritative.

### 2026-11-27 审查裁决: GOV-CONVERT-01 - B-1…B-6 状态对齐 + SPEC-0002 验收状态表 SCOPED-PASS

- Actor / Reviewed-by: `reviewer-c3`（独立 subagent，与作者 `lead` 不同 actor） / `human`（11 项裁决与冻结范围；作者 `lead` 不作 Reviewed-by）; 级别: 契约变更（状态迁移，不是行为变更）; 阶段: Spec; base..head: `9e81497`..工作树（未提交；含 B 阶段状态对齐与 C-1 落地）
- Spec 和 ADR: `docs/specs/0002-payment-settlement-admission.md`（新增 §15 验收状态表/延期清单，未改 AC 正文）；`docs/adr/0007-amd1-addendum-ac50-nowaybill.md`（`:7/:8/:98` 状态注记）
- 结论: SCOPED-PASS; 范围: B-1…B-6 状态对齐 + SPEC-0002 §15 表/延期清单 + 本台账条目；不含实现/merge/Release、AC-22/28/29/30/35/37 迁回 SPEC-0001、13 个 addendum 合并（C-3 后续）
- 取代: 2026-11-27 `OPS-P5b PASS; AC-27 AC-VERIFIED` 与 `PAY-SETTLE-01 Phase 0-R CLOSED` 中的 AC-27 AC-VERIFIED 表述（→ AC-REF）；2026-11-27 `T2a`/`T2.4 scoped PASS` 中的 AC-60/63 AC-REF 表述（→ DEFERRED）；AC-72 无台账条目被取代（台账原已写 "backend only"；本次只把 `ac-coverage.tsv` 单行 `AC-72` 拆为 `AC-72-BACKEND` + 两个 DEFERRED 工作项）；历史条目原文不改写
- 阻断项: 无（本裁决范围内，0 BLOCKER）；待办: ①裁决 9 的冻结放开范围仅 `Phase 0-R 收口 + T2.4 剩余`，而裁决 7-B 的下一步 `T2.5/T2.6/T2.7` 与 T3/T4/T5 不在放开范围，需人类在启动前明确（下一阶段门禁，非本裁决 FAIL）；②`docs/lead/PAY-SETTLE-01/tasks.md:60` 仍写“Phase 0-R 未闭合”与 `:26` 矛盾（Plan 视图漂移，台账为准）；③ADR nowaybill `:99` 残留“冻结 Parent”；④宪法附录 A 未定义延期清单/owner/expiry 格式（MINOR，见审查报告）
- AC 位移: AC-60 有引用 -> 未验证（`ac-coverage.tsv:29`；无 `TestAC60`）；AC-63 有引用 -> 未验证（`ac-coverage.tsv:32`；无 `TestAC63`）；AC-72 整体已验证 -> `AC-72-BACKEND` 已验证 + `REVIEW-REQUIRED-ALERTS-01`/`ENTRY-01` 未验证（`ac-coverage.tsv:47-49`）；AC-27 已验证 -> 有引用（`ac-coverage.tsv:41`；人类裁决 6）；证据路径见 SPEC-0002 §15 与 `docs/collab/qc-reports/REV-GOV-CONVERT-01-C3.md`

### 2026-11-27 人类决定: GOV-CONVERT-01 - 治理模型 v2.0 落地

- `change_id: GOV-CONVERT-01`; `Actor: lead`; `Reviewed-by: human (Director 2026-11-27)`;
  `级别: 治理变更（宪法 Governance；非契约/实现变更）`; `阶段: 落地`.
- **人类批准**：宪法 v2.0.0 与根 `AGENTS.md` 替换稿于 2026-11-27 批准并生效；
  `.specify/memory/constitution.md` 已替换，`AGENTS.md` 已替换。批准依据=2026-11-27 的
  11 项裁决（见下一条台账条目）+ C-1 最终文本批准。
- **A-2 取代关系（只记人类确认过的内容，不补推）**：
  - 取代旧清理方案 `docs/phase-legacy-cleanup-and-optimization-plan.md` 的 A/B/C 动作；
    Batch B 未完成的 MINOR 随旧治理文件停用而终止，**不追认为已完成**。
  - 取代 `GOV-COST-01` / `collab-gates` / pair 线程 / L0-L1-L2 分级 / 六角色矩阵 /
    `CONVENTIONS.md` / `prompt/**` / `ac-coverage.tsv` / `docs/handoff.md` /
    `docs/lead/PAY-SETTLE-01/backlog.md` 的现行效力；这些文件按裁决 4-B 在 C-4 归档，
    旧路径留 stub，历史引用不回溯改写。
  - 台账 `:966-968`（2026-11-25）记的 "`prompt/Developer.md` 指针 not done" 与事实不符：
    `prompt/Developer.md:4` 已存在 `docs/development.md` 指针（QC-34-DEV-POINTER /
    REV-DEV-POINTER 已记录）；本条更正为**已完成**，不补推其他 Batch B 项。
  - `SDD-STRUCT-ALIGN-01` 仍无 owner/expiry；按裁决 10-A 作为新模型试点候选，
    不因本次落地自动关闭。
- 未决：C-3（SPEC-0002 验收状态表 + 开放 AC 迁移 + 13 个 addendum 合并为新 ADR）、
  C-4（归档/停用旧文件）、D-2（台账归档，不重排）。C-3 的新 ADR 仍需独立审查与人类批准。
- 本变更未 commit、未 merge；按裁决 2-B，合入由人类执行。

### 2026-11-27 human decisions: ROLLOUT 11 rulings; B-1..B-6 state alignment

- `Actor: lead`; `Reviewed-by: human (Director rulings 2026-11-27)`; `Tier: L2`.
- Rulings: 1=A (external subagent reviewer with runtime); 2=B (human merge retained);
  3=A (new flow + state alignment first); 4=B (archive + stubs); 5=A (AC-72 split);
  6=B (AC-27 back to AC-REF); 7=B (correct the 11-27 reorder; T2->T3->T4->T5->P0);
  8=B (archive only, no reorder); 9=A (lift freeze for Phase 0-R + T2.4 remaining;
  no merge/Release); 10=A (next contract change as pilot); 11=A (no emergency path).
- Drafts adjusted but **not landed**: constitution 16 = three human approval points
  (Spec, merge, Release); AGENTS section 1 / step 7 merge by human; AGENTS section 2
  = no emergency path. C-1 landing still needs explicit final approval.
- **B-1**: AC-60/63 are **DEFERRED**, not AC-REF: no `TestAC60/63` exists; only
  production comments (`tcc_precheck.go:97`, `legacy_resolution.go:14`,
  `refund_admission.go:679`). The AC-REF wording at `:465/:473/:495` is superseded;
  `ac-coverage.tsv:29,32` stays DEFERRED.
- **B-2**: AC-72 split per ruling 5: `AC-72-BACKEND` AC-VERIFIED;
  `REVIEW-REQUIRED-ALERTS-01` / `REVIEW-REQUIRED-ENTRY-01` stay DEFERRED and are
  now prefixed AC-72-ALERTS/ENTRY in `ac-coverage.tsv:47-49`. AC-72 is not overall
  verified.
- **B-3**: AC-27 reverted to **AC-REF** per ruling 6; `tasks.md:57` remains in force;
  the C+A waiver is not formalized (`ac-coverage.tsv:41` updated).
- **B-4**: **PAY-SETTLE-01 freeze lifted** for Phase 0-R closeout + T2.4 remaining
  scope only (ruling 9 A); retroactively ratifies the T2.4 completed work (scoped
  PASS); no merge/Release; other frozen scopes unchanged. This updates the freeze
  state recorded at `:175/:198/:741/:789/:982` only to that extent.
- **B-5**: **11-27 reorder corrected** (ruling 7 B): authoritative order is
  T2->T3->T4->T5->P0 closure (`:502-509`); the "resume Phase 0-R first; T2/T3/T4
  behind P0" entry at `:620-625` is superseded; `tasks.md:26` corrected.
- **B-6**: SPEC-0002 `:9/:24` and ADR `0007-amd1-addendum-ac50-nowaybill`
  `:7/:8/:98` parent-frozen notes synced to "historical parent; freeze/de-freeze
  state in ledger (2026-11-27 B-4)"; historical records `0002:1011/:1038` untouched.
- **取代**: OPS-P5b/P5 的 AC-27 AC-VERIFIED（-> AC-REF）；T2a/T2.4 的 AC-60/63
  AC-REF（-> DEFERRED）；resume-Phase-0-R-first 重排（-> T2->T3->T4->T5->P0）；
  2026-11-25 `:966-968` 的 Developer pointer "not done"（-> 已完成，见
  `prompt/Developer.md:4`）。历史条目原文不改写。
- A-2/C/D remain pending. C-1 has been approved and landed (see the
  `GOV-CONVERT-01` entry above); C-4 will move retired files to `docs/archive/`
  with stubs; D-2 archive only.
- Line refs in this entry are the pre-insertion snapshot; this insertion shifts
  later lines. `docs/convert/A1-SELFCHECK.md` line refs are bound to HEAD `9e81497`.

### 2026-11-27 T2.4 scoped PASS

- Reviewer `bda09a7` (base `d428dfd`, head `deeac4a`, code `4016c15`):
  T2.4 scoped PASS, `NOT RELEASE`.
- COMPENSATING owner/SLA/queue/expiry, backlog/oldest gauges, 4 stable alert
  keys, 7-day EXPIRED_FINANCE close/escalation, REJECTED no-reopen PASS;
  0 release/0 Payment/0 EXPIRED_REFUND; no new worker/migration/RPC.
- AC-63/INV-46 remain **AC-REF**: COMPENSATING→EXPIRED_REFUND needs T3
  release completion/receipt/multi-group. ADR legacy ruling DRAFT pending
  human. T2.5/T2.6 not done.

### 2026-11-27 T2.4 legacy-release ruling QC READY

- QC: no `legacy_expired` release source; T3 owns release completion/receipt;
  T2.4 stays COMPENSATING prefix (0 release/0 Payment/0 EXPIRED_REFUND);
  AC-63/INV-46 remain AC-REF.
- MAJOR: COMPENSATING long-stay needs owner/SLA/manual queue/expiry and a
  concrete alert key; 7-day EXPIRED_FINANCE and REJECTED can be done
  independently (must not impersonate AC-63).
- Next: monitoring/queue + 7-day/REJECTED, then T2.4 scoped review; no
  release/Payment before T3.

### 2026-11-27 T2.4 BLOCKED: legacy_expired release source

- Zero gate MAJOR fixed (system_zero resolves historical zero before the
  short-circuit; no direct CONFLICT).
- T2.4 worker/queue implemented (`e6d8bf9`), but `legacy_expired` is not a
  legal INV-44 release source (`refund_release.go:32-48` closed enum; events
  lack source/reason). Worker stops at `COMPENSATING` with permit REVOKED,
  0 release/0 refund; `EXPIRED_REFUND`/7-day close/`REJECTED` not delivered.
- Needs Architect ruling: add `legacy_expired` release source/reason
  (additive event value, no RPC/migration) or explicit deferral to T3.
- No AC-60/63 VERIFIED.

### 2026-11-27 T2a PASS scoped; zero gate MAJOR

- Reviewer `b907d26` (base `106e5ac`, head `b73ac51`, code `1e57c15`):
  T2.1–T2.3 PASS scoped, `NOT RELEASE`; AC-60/63 stay AC-REF.
- MAJOR: `source=system_zero` bypasses the legacy gate
  (`refund_admission.go:341`); historical zero with empty settlement is not
  resolved and zero refund hits `REFUND_ADMISSION_CONFLICT`. Fail-closed but
  AC-60 zero path not closed; fix before T2.4/T2.5.
- Next: zero gate fix + T2.4 queue/SLA/COMPENSATING/admin entry.

### 2026-11-27 human resequencing: T2 -> T3 -> T4 -> T5 -> P0 closure

- Director chose option B: implement T2 (historical PAID/legacy), T3
  (line/freight/commitment release), T4 (fail-closed/shadow) first; then T5
  full AC-39…68 (including the 4 P0 blockers AC-39/41/57/59 and 17 test gaps);
  then P0 closure.
- Phase 0-R scoped closeout is unchanged. AC-62..68 stay deferred until their
  phases land. No merge/Release.

### 2026-11-27 T5.0 audit verified; 4 P0 blockers

- Reviewer `528fe5d`: audit acceptable baseline with corrections; `NOT RELEASE`.
- Evidence-ready: AC-50/67/68. TEST-GAP 17. FEATURE-GAP corrected:
  T2 = AC-40/60/63; T3 = AC-62/64; AC-61 = T5.3/ops.
- **P0 blockers**: AC-39 (callback amount mismatch -> no full refund,
  `payment/service.go:297-300`/`order/service.go:1341`); AC-41 (MarkPaid
  Conflict, no non-effective refund, `order/service.go:604-612`); AC-57
  (`ConfirmReceipt` does not reject `CREATED`, `fulfillment/delivery.go:386`);
  AC-59 (no `EVENT_OUT_OF_ORDER`; audit citation too broad).
- These must be fixed/tested before T5/P0 closure. T5.0 is not AC-VERIFIED.
- Decision needed: fix blockers under parent + T5 test gaps vs T2/T3/T4 first.

### 2026-11-27 T5 start: evidence audit

- Human: continue after Phase 0-R closure.
- T5.0 audit AC-39…68: classify each as EVIDENCE-READY (test exists),
  TEST-GAP (code exists, test missing), or FEATURE-GAP (needs T2/T3/T4).
  AC-62…68 depend on unimplemented T2/T3/T4; P0 closure scope must account.
- No code yet.

### 2026-11-27 PAY-SETTLE-01 Phase 0-R CLOSED (scoped)

- Reviewer `67fd571`: Phase 0-R **CLOSED (scoped)**, `NOT RELEASE`; not P0
  closure/merge.
- R0.1 PASS; R0.2 C-01..C-05 PASS; R0.3 **AC-27 AC-VERIFIED** (waiver C+A),
  AC-27A via R0.3-R1c, regression/INV/12 orphan checked; R0.4 Addendum
  ACCEPTED, R0.4e-R2 F-1/F-2 CLOSED; R0.5 matrix SPEC v1.10/v1.5 +
  migration scope.
- Architect R-2 now SUPERSEDED/WITHDRAWN (docs-only commit).
- Residual: 9 MINOR, INV-44/46/47/49/50 AC-REF/DEFERRED, AC-61/62 AC-REF,
  AC-72 ALERTS/ENTRY DEFERRED, F7b BLOCKED, UAT/prod maintenance window not
  executed, tasks/evidence-matrix MINOR drift.
- **Not included**: T2/T3/T4.4/T5, P0-A/B/C, Release. Next: T5/AC-39…68.

### 2026-11-27 OPS-P5b PASS; AC-27 AC-VERIFIED; PAY-OPS-REPLAY-01 complete

- Reviewer `bbcf8f6` (base `7b7beb5`, head `a8fc1b3`): OPS-P5b PASS scoped;
  **AC-27 upgraded to AC-VERIFIED** under human waiver C+A.
- Evidence: real `RunAfterSaleConsumer` (REFUNDING→REFUNDED; admission stays
  REVIEW_REQUIRED/PENDING_REMOTE; no release; duplicate idempotent; invalid
  JSON DLQ) + TCC re-drive (CANCELLED→PRE / SHIPPED→POST; exactly one
  RefundBatch). Test-only; `migrations` empty.
- AC-27A via R0.3-R1c only; AC-61/62 remain AC-REF; AC-72/F7b not upgraded.
  NOT RELEASE.
- `PAY-OPS-REPLAY-01` complete (manual runbook + drill + convergence; tool
  design withdrawn). Parent Phase 0-R R0.3 now satisfied; next: Architect
  withdraws R-2, Phase 0-R closeout, then T5.

### 2026-11-27 OPS-P4 PASS scoped; AC-27 AC-REF (convergence gap)

- Reviewer `b1e8409`: OPS-P4 runbook/drill PASS scoped, `NOT RELEASE`.
  Drill `5ef1b35` at HEAD `e3c68a2`: MySQL 8.4.13 + NATS 2.10.29,
  EXIT=0 / 60 OK; D1–D11, wrong-group, re-Refund, forged/expired/same-person,
  concurrency, zero duplicate/release/permit change PASS.
- **AC-27 not upgraded**: D1 uses a synthetic DLQ wrapper (no real Order
  `aftersale.completed` consumer); D5 only verifies re-arm CAS, not
  worker/TCC re-drive to PRE/POST. Terminal ② abandon covered; ① and LIVE
  convergence lack real assertions.
- Minimal remaining: test-only convergence with existing consumer/worker
  (no production code); owner Developer/ops/AfterSales, expiry 2026-12-31.

### 2026-11-27 human waiver: manual residual risks accepted

- Scope: `PAY-OPS-REPLAY-01` / `AC-27-NOWB-01` / `AC-27-LIVE-01`; expiry
  2026-12-31.
- Director explicitly accepts the manual-procedure residuals:
  1. S6 group proof relies on the Fulfillment authorizer signing/archiving
     `order_no+group_no` evidence (shipments alone has no group_no).
  2. No code guard against a user `Refund` reopening an abandoned task; ops
     ticket/named-account procedure must intercept.
  3. `authorization_id`/`owner_approval_ref` may be ticket-reported.
  4. No technical non-repudiation; named accounts, dual control, tickets and
     DBA audit compensate.
- This waiver does not waive Release/merge or any other AC; runbook + drill +
  Reviewer may mark AC-27 AC-VERIFIED per C+A.

### 2026-11-27 human waiver: manual ops procedure replaces tool entry

- Scope: `PAY-OPS-REPLAY-01` / `AC-27-NOWB-01` / `AC-27-LIVE-01`.
- Decision (C+A): no `cmd/ops`, no `ops_action_authorizations`, no `0024`, no
  new RPC. A **manual ops runbook** (DBA/ops SQL + dual control + audit log)
  is the entry; a **disposable MySQL 8.4 drill** of DLQ replay and NOWB
  re-arm/abandon, bound to HEAD and verified by Reviewer, may mark **AC-27
  AC-VERIFIED** (acceptance-semantics waiver).
- Expiry 2026-12-31; does not waive Release/merge or any other AC; the
  withdrawn `cmd/ops`/0024 design is not a contract.
- Affected invariants: INV-45 (no release/permit restore), AC-61/62;
  manual procedure must preserve canonical `last_error` and audit.

### 2026-11-27 change freeze: PAY-OPS-REPLAY-01 opened

- Human chose option A: new bounded L2 `PAY-OPS-REPLAY-01` for real AC-61
  manual replay + NOWB manual abandon/re-arm. `PAY-SETTLE-01` paused again.
- Plan/Tasks: `docs/lead/PAY-OPS-REPLAY-01/`. No code until Architect design,
  QC, and human Plan approval. No merge/Release.

### 2026-11-27 Phase 0-R closeout FAIL: NOWB open, LIVE blocked

- Reviewer `e02677d`: `AC-27-NOWB-01` **OPEN**, `AC-27-LIVE-01` **BLOCKED**;
  AC-27 remains **AC-REF**; Phase 0-R not closable, `NOT RELEASE`.
- NOWB: O19/O22/O20 + runbook only prove retain/audit/re-arm simulation; no
  real S6 evidence registration or ops replay entry; no AC-62 manual-abandon
  entry (AC-62 still AC-REF).
- LIVE: T6c is a NATS consumer test, not an AC-61 manual replay entry; proto
  has only internal `AdmitRefund`; `ReplayDLQ` is seckill-only; runbook is text.
- Decision needed: new bounded L2 for ops replay/AC-62 manual abandon, or
  defer NOWB/LIVE to T3 and accept AC-27 AC-REF, or redefine Phase 0-R.

### 2026-11-27 human decision: resume PAY-SETTLE-01 Phase 0-R

- Director: resume the parent and continue **Phase 0-R closeout** first:
  `AC-27-NOWB-01` / `AC-27-LIVE-01`, then T5 evidence. T2/T3/T4/P3/Release
  remain gated behind P0 closure (original constraint).
- No merge/Release; WIP only.

### 2026-11-27 R0.3-R1c PASS (scoped); AC-27 still AC-REF

- Reviewer `ce10714` (base `ce0f6b4`, head `36b747a`, code `9a57d01`):
  R0.3-R1c PASS scoped, `NOT RELEASE`.
- `groupIsClosed`: fixed order; branch 5 = `CONSUMED` + EXISTS
  `order_refund_admissions.result='PRE_SHIP_REVOKED'`; `refund_state`/
  `reservation_state` do not participate; **no `orders.status` write**;
  late SHIPPED/RECEIVED has no contract conflict (S3 shipped -> open;
  no event -> keep closed, no PRE).
- AC-27 remains **AC-REF**: `AC-27-NOWB-01` / `AC-27-LIVE-01` still open.
  `AC-50-FIX-01` write path is delivered by the L2 (AC-50 AC-VERIFIED).
- Architect DRAFT AC-27 R-2 (writes `orders.status`) conflicts with SPEC
  v1.5 -> must be withdrawn/errata; Phase 0-R remains open.

### 2026-11-27 parent resume: PAY-SETTLE-01 R0.3-R1c

- Human direction: after L2 completion, resume the paused `PAY-SETTLE-01`
  **only for R0.3-R1c** (AC-27A steps 5/6). No other parent scope reopens.
- Scope: Order read model closes an unshipped group on
  `order_refund_admissions.result=PRE_SHIP_REVOKED`; shipped/received guard
  first; `refund_state`/`reservation_state` do not participate; **no
  `orders.status` write**, no migration/schema, no new RPC/worker.
- WIP only; no merge/Release. Reviewer scoped verdict required.

### 2026-11-27 L2 residual PASS; PAY-AC50-REVIEW-01 complete (scoped)

- Reviewer `91b7310` (base `b731a9f`, head `d119894`, code `d90daf0`):
  T7-R residual PASS; T0–T8 scoped PASS maintained; `NOT RELEASE`.
  T7-R2/R3 PASS; F7b full-chain `[BLOCKED]` accepted (no cross-service
  harness; static guard forbids single-test cross-service imports; no fixture
  substitution), residual owner Lead/QA expiry 2026-12-31.
- Ledger unchanged: AC-50/69/70/71/72-backend AC-VERIFIED; AC-51/61/62/65/67
  AC-REF; AC-72 ALERTS/ENTRY DEFERRED; AC-27 AC-REF; AC-21/25/31/32 AC-REF.
- **PAY-AC50-REVIEW-01 is complete (scoped)**: T0–T8 + T7-R; no deploy/merge/
  Release. Parent `PAY-SETTLE-01` resumes R0.3-R1c (AC-27A 5/6) next.

### 2026-11-27 human direction: continue L2 residual hardening

- Director: keep advancing `PAY-AC50-REVIEW-01`; return to paused
  `PAY-SETTLE-01` only after the L2 residuals are closed.
- Scope (test-only, no new behavior/contract): F7b late `order.paid`
  placeholder, TCC 1024 truncation, app 0-row/empty `batch_id`, unknown probe
  status, O19 `refund_applications` 0 rows / O1b other-batch isolation.
- Parent stays frozen; no deploy/merge/Release.

### 2026-11-27 PAY-AC50-REVIEW-01 final PASS (scoped) + handback

- Reviewer `f0420fc` (base `3ce0d7d`, head `c8f6c9c`): **T0–T8 PASS
  scoped**, `NOT RELEASE`, no merge/P0 closure.
- Ledger: AC-50/69/70/71/72-backend **AC-VERIFIED**; AC-51/61/62/65/67
  **AC-REF**; AC-72 ALERTS/ENTRY **DEFERRED**; AC-14 remains AC-VERIFIED.
- Residuals: `REVIEW-REQUIRED-ALERTS-01`/`ENTRY-01` deferred; F7b late
  placeholder not constructed; W8 = AC-27-LIVE-01; AC-21/25/31/32 limits.
- Handback (L2-R3): `PAY-SETTLE-01` may resume R0.3-R1c (AC-27A 5/6) and the
  rest of Phase 0-R; AC-27 remains **AC-REF**; no release/merge.

### 2026-11-27 T3-T6 re-review PASS; freeze lifted

- Reviewer `18933e9` (base `72575f6`, head `9d9f79d`, code `c097e98`):
  T3-R1 BLOCKER CLOSED; T3–T6 PASS scoped, `NOT RELEASE`.
- fresh Tx1/Tx2 share `persistTCCReviewTx`; batch/app mirror require
  `RowsAffected==1` (0-row rolls back); `source=tcc` partial/legacy produce
  `MANUAL_HOLD` + canonical `last_error` + app REVIEW + token, 0 probe/payment.
- Residual: T6b command package (fulfillment), app 0-row/empty batch_id lacks
  an independent test, F7b late placeholder `[未覆盖]`, W8 = AC-27-LIVE-01.
- change_id unfrozen for T7/T8 only; no deploy.

### 2026-11-27 T3-T6 scoped FAIL: TCC fresh REVIEW bypass

- Reviewer `e4e8a61` (base `30c6f16`, head `849cf78`, code `13a586a`+`f1946e7`):
  **T3/T4 FAIL**, T5/T6 PASS, `NOT RELEASE`.
- BLOCKER: fresh Tx1 REVIEW (`refund_admission.go:544-551`) bypasses the T1c
  hold gate (`writeAdmissionTx2:940-970`). For `source=tcc` partial/legacy
  unclassifiable, REVIEW admission+commitment is committed while the batch
  stays `ADMITTING`, the application is not mirrored, `last_error` is absent,
  and `admitTccBatch` returns `Unavailable` instead of
  `TCC_BATCH_REQUIRES_MANUAL_HANDLING` (AC-71/ADR W12). T3/T4 tests only cover
  `source=aftersale`.
- **change_id frozen** until T3-R1/T3-R2 + re-review. T5/T6 remain PASS.
- Residual: T6b test lives in `fulfillment`, not `order`; F7b/W8 not
  constructed; TCC 1024 truncation not triggered.

### 2026-11-26 T1/T2 PASS (scoped)

- Reviewer `30c6f16` (base `ff0d912`, head `7b28024`, code `ff7a847`):
  T1/T2 PASS scoped, NOT RELEASE. MySQL 8.4.13 order/aftersales tests +
  `-race` PASS; T0 regression PASS; no forbidden TCC files/migrations/RPC.
- Residuals (not FAIL): T1c batch/app mirror `RowsAffected` unchecked;
  O19 0-row / O1b other-batch / TCC 1024 truncation not asserted; O16 audit
  simulated. T3–T6 not landed -> no standalone deploy.
- Next: T3/T4 (partial, zero, legacy) + T1c hardening.

### 2026-11-26 T0 release unit PASS (scoped)

- Reviewer `84f5acd` (base `a34c845`, head `c796580`, code `e374384`):
  **T0/T0b/T0c PASS (scoped)**, `NOT RELEASE`, no AC-VERIFIED.
- Real MySQL 8.4.13 independent schemas: order `TestAC50Review` PASS
  (11.965s), `-race` PASS (13.370s); fulfillment `TestCancelIfCreated` PASS
  (2.011s); existing `TestAdmitRefund*` PASS; `make proto-guard` OK;
  `migrations` diff empty.
- `NO_WAYBILL` does not create a row; REVIEW persisted with typed details,
  existing-first; no PRE/POST outbox/release/`Payment.Refund`; Tx2 CAS
  `state='PENDING_REMOTE' AND result <> 'REVIEW_REQUIRED'`; REVIEW cannot be
  washed to PRE.
- Residual: unknown/future probe status lacks a T0 test (code defaults
  `Unavailable`); partial `CONSUMED+NO_WAYBILL` still writes REVIEW until T3;
  T1/T2/T3 not landed -- **must not deploy alone**. Wire token is
  `NO_WAYBILL` (ADR `<NO_WAYBILL>` is a placeholder); record in Brief.

### 2026-11-26 human approval C-5 + P5

- Director approved **ADR 0.6 errata** (`ADR_APPROVED`, C-5) and the
  `PAY-AC50-REVIEW-01` **Plan/Tasks** (`P5`) on 2026-11-26.
- Implementation authorized: T0+T0b+T0c release unit first, then T1–T8.
- No merge/Release/AC-VERIFIED implied; PAY-SETTLE-01 remains frozen.

### 2026-11-26 PAY-AC50-REVIEW-01 Plan review: four roles READY

- Plan/Tasks rewritten after the first review round: atomic tasks
  (T0/T0b/T0c/T1a-e/T2a-c/T3/T4a-b/T5a-c/T6a-d/T7/T8), ADR §10 F/O/W
  binding (incl. W13/O11d), per-task test file/command/expected/HEAD,
  AC-72 three-part ledger, T5c ops runbook.
- **Architect P1b READY** (R-1..R-6 closed; ADR 0.6 allows the selfcheck file,
  `api/gen` only via `make proto`).
- **QC P2c READY** (0 BLOCKER; 1 non-blocking TODO).
- **Developer P3d READY** (commands/env/ops runbook closed).
- **Reviewer P4b READY** (evidence paths/AC-72/tsv boundary; C-5 pending).
- **ADR 0.6 errata: QC R9 READY (0 BLOCKER)**; needs human errata
  `ADR_APPROVED` (C-5). Plan needs human **P5** approval. No code.

### 2026-11-26 human approval C-4: SPEC-0002 v1.11 + ADR AC-50 0.5

- Director **approved** SPEC-0002 v1.11 (`SPEC_APPROVED`) and ADR-0007 AC-50
  Addendum 0.5 (`ADR_APPROVED`) on 2026-11-26, and authorized the four-role
  Plan review (`PAY-AC50-REVIEW-01`, L2-P1..P4).
- This is **contract approval only**: no implementation/merge/Release/
  AC-VERIFIED. Plan P5 (human Plan approval) is still required before code.
- QC basis: `QC-PAY-SETTLE-01-AC50-NOWB.md` R8 READY (0 BLOCKER; 2 TODO).

### 2026-11-26 PAY-AC50-REVIEW-01 contract closure: QC R8 READY

- SPEC-0002 **v1.11** (`d159300`, in-review), ADR-0007 AC-50 Addendum
  **DRAFT 0.5** (`b2491cb`), impact analysis DRAFT 0.3 (`3ae8e79`), Plan
  (`e725a5c`) : QC round 8 **READY, 0 BLOCKER** (`QC-PAY-SETTLE-01-AC50-NOWB.md`).
  - `REVIEW_REQUIRED` (15 chars) fits existing columns; **no migration**.
  - Single authority `order_refund_admissions`; normal after-sales mirrors
    `after_sale_refund_tasks.last_error`, task stays `PENDING` (no auto
    `FAILED_PERMANENT`); TCC parks the batch in `MANUAL_HOLD`; partial amount
    never calls `CancelIfCreated`; replay returns the persisted decision before
    any Payment read; audit reuses the admission row (no new table).
  - Canonical: `REVIEW_REQUIRED reason=<CODE> ticket=RVW:<refund_id>`; no
    `arm`; overflow appends ` truncated=1`.
- 2 non-blocking TODOs: R8-T1 version stamps; R8-T2 AC-72 three-part ledger
  rows.
- **Next**: human `SPEC_APPROVED`/`ADR_APPROVED`, then Plan review
  (L2-P1..P4) and human Plan approval. **No code**; PAY-SETTLE-01 stays frozen.

### 2026-11-26 change freeze: PAY-SETTLE-01 paused; PAY-AC50-REVIEW-01 opens

- Director chose option (a): the AC-50 `CONSUMED+无运单` fix becomes an
  **independent L2 change**, `change_id=PAY-AC50-REVIEW-01`
  (Plan/Tasks: `docs/lead/PAY-AC50-REVIEW-01/`).
- **PAY-SETTLE-01 remains frozen** (D-LC-5): no further managed code or
  ledger state under the parent; AC-27 stays **AC-REF**; Phase 0-R stays open.
- New L2 starts at **contract closure**: QC R4-B1/B2/B3 + 3 MAJOR (PO/Architect
  -> QC round 5 -> human `SPEC_APPROVED`/`ADR_APPROVED`), then the five-party
  Plan review and human Plan approval; **no code before that**.
- One `change_id` at a time: PAY-SETTLE-01 resumes only after the L2 handback
  (`L2-R3`, AC-27A steps 5/6). No merge/Release/P0 closure.

### 2026-11-26 SPEC-0002 v1.11 / ADR 0.4: QC round 4 BLOCKED

- PO v1.11 (`c2bca33`, in-review) adds `REVIEW_REQUIRED`
  (`result=REVIEW_REQUIRED`, `state=PENDING_REMOTE`; application
  `admission_result=REVIEW_REQUIRED`, `PENDING`; TCC batch `MANUAL_HOLD`) plus
  S20/INV-51/52/AC-69…72 and an impact section.
- Architect DRAFT 0.4 + impact analysis (`43bbe5a`): **no schema migration**
  (15-char value fits `VARCHAR(32)`/`VARCHAR(24)`); TCC is the largest change
  (`tcc_settlement.go`/`tcc_admission.go` must accept REVIEW and park the batch
  in `MANUAL_HOLD`); partial amount never calls `CancelIfCreated` (three-way
  classification from Order-owned facts); idempotent replay before
  `Payment.GetIntent`; Tx2 needs a `state='PENDING_REMOTE'` CAS.
- QC round 4 (`6401cba`) BLOCKED: R4-B1 normal after-sales has no
  `refund_applications` row (conflicts with S20/AC-69); R4-B2 zero-amount
  no-persist exception missing (conflicts with AC-67/69); R4-B3 AC-69/72
  require retaining the original review record but ADR §8.3 keeps
  `REVIEW-AUDIT-01` deferred. Majors: stale ADR 0.3 reference; AC-72 user/ops
  entry separate; `tcc_*.go` PO authorization is not human implementation
  approval.
- Implementation **not approved**. Needs scope decision: fix the three
  blockers + human `ADR_APPROVED`, or narrow the amendment / keep the PRE
  deviation.

### 2026-11-26 human decision: PO authorized to upgrade SPEC-0002 (AC-50 outcome)

- Director authorized the PO to issue a **SPEC-0002 v1.11** amendment adding a
  **bounded, persisted CONFLICT/PENDING admission outcome** (and its TCC
  handling), so AC-50 `CONSUMED+no-waybill` no longer silently maps to PRE.
- Scope: AC-50/51/62/65, INV-45/46; impact analysis (business + technical)
  must be produced and QC-reviewed before implementation. No code until
  accepted; no merge/Release/AC-VERIFIED implied.

### 2026-11-26 AC-50-FIX-01 BLOCKED (QC round 2)

- Architect amendment `docs/adr/0007-amd1-addendum-ac50-nowaybill.md`
  DRAFT 0.2 (`c9be297`) is **not accepted**. QC round 1 BLOCKED (Tx1 already
  wrote admission/commitment/outbox; `GetIntent`; W6), round 2 BLOCKED
  (`QC-PAY-SETTLE-01-AC50-NOWB.md`, `3366e9c`): R-2a `ListShipments` pre-read
  conflicts with accepted ADR Rev 2.3 §5.2.2 ("CONSUMED does not depend on an
  out-of-tx pre-read"); same-`refund_id` replay with persisted POST can return
  PARTIAL/Unavailable on timeout (AC-50 `0002:227`); B-3 partial
  (`order.paid` fallback can still create a placeholder).
- No code was written. AC-27 remains **AC-REF**; AC-50-FIX-01 remains open.
- Options for human/Architect: (a) amend ADR §5.2.2 via a versioned
  ADR revision (bounded pre-read + deadline + persisted-result replay), then
  re-QC; (b) keep the current PRE mapping as an explicit deviation with
  expiry 2026-12-31; (c) redesign the admission protocol as a separate L2
  change_id. No option may be chosen by Lead/Developer alone.
- **2026-11-26 human decision: route A** — drop the `ListShipments` pre-read;
  accept the Tx1-written artifacts and route `NO_SHIPMENT` to
  `REFUND_ADMISSION_CONFLICT` + manual `AC-27-NOWB-01` queue (commitment
  stays RESERVED, outbox placeholder kept, no PRE/refund/release). No
  ADR §5.2.2 exception. Architect to revise DRAFT 0.3, then QC round 3.
- **2026-11-26 AC-50-FIX-01 FROZEN (QC round 3 BLOCKED)**: route A as drafted
  still cannot be implemented without a contract change —
  R3-B1 `result=CONFLICT` is not a legal TCC admission result
  (`tcc_settlement.go:847-876`; `tcc_*.go` outside the amendment's
  allowed_paths); R3-B2 partial `CONSUMED+CANCELLED` makes `CancelIfCreated`
  cancel the `CREATED` waybill before returning `PARTIAL`, violating
  AC-50 `0002:217`; R3-B3 route A did not authorize persisting `CONFLICT` or
  "same `refund_id` no re-probe" (SPEC-0001:645 only allows PRE/POST;
  `CONFLICT-SPEC-SYNC` was only a stop condition); R3-B4 "application stays
  retryable" vs "no re-probe" contradiction.
- **Decision needed**: PO/SPEC-0002 must either (a) add a bounded, persisted
  CONFLICT/PENDING admission outcome and authorize TCC handling of it, or
  (b) keep the current PRE mapping as an explicit deviation to 2026-12-31.
  No Lead/Developer patch. AC-27 stays AC-REF.

### 2026-11-26 human decisions: F-2 branch A, UAT as prod, AC-50-FIX-01 start

- Director chose **branch A** for the 0022/0023 decision: restore
  `migrations/order/0022_r04_checks.sql` byte-identically and add
  `order/0023_r04_checks_v2.sql` (replace both checks, `_v2` names, add then
  drop old; no missing-constraint window).
- Director directed that **UAT is treated as prod** for the R0.4 migration
  preflight/evidence and lock/maintenance-window scope until further notice.
- Director authorized starting **AC-50-FIX-01**: ADR §5.3 additive amendment
  first (no-waybill `CancelIfCreated` result; Order maps to
  `REFUND_ADMISSION_CONFLICT`, never PRE), then QC, then implementation.
- No merge/Release/AC-VERIFIED implied.

### 2026-11-26 Reviewer verdicts: R0.4e FAIL, R0.3-R2 scoped PASS

- Reviewer `fd208b2` (base `90b502c`, head `9322e75`, code `c38c54f`):
  - **R0.4e FAIL (scoped)**: F-1 missing `ADD CHECK` lock/MDL/maintenance-window
    evidence (Addendum §2.4/§2.6 R0.4d2); F-2 preflight did not cover
    staging/prod, so branch B is not safe under §2.3.3 fail-closed. Gate/code
    behavior, four-package `go test`/`-race`, `verify-r01-migrations.sh`
    (EXIT=0) and compose/Helm render otherwise pass.
  - **R0.3-R2 PASS (scoped)**: AC-27 assertions real and re-run at HEAD;
    AC-27 stays **AC-REF** because AC-27A steps 5/6 are not implemented and
    `AC-50-FIX-01`/`AC-27-NOWB-01`/`AC-27-LIVE-01` remain open. Regression
    AC-14/21/25/27/31/32 re-run; ledger now AC-14 **AC-VERIFIED**, others
    AC-REF; 12 orphan mapped to T5.x/T3.
- INV-44 evidence row missing the missing-reservation metric deferral
  (Lead-owned) is now recorded in `evidence-matrix.md`.
- **Phase 0-R is not closable**: R0.3-R1c, R0.4e F-1/F-2, T2/T3/T4.4, ops
  alarm drill remain. No merge/Release/P0 closure.

### 2026-11-26 R0.4 implementation + SPEC-0001 v1.5 (WIP)

- **R0.4 Addendum accepted** (`c432ed6`; human 2026-11-26; QC R3 READY
  `bd7c239`; 9 MINOR as TODO).
- Developer R0.4 `c38c54f` + selfcheck `9322e75`: 0022 **branch B** (preflight
  showed no apply in reachable envs), 24h equality CHECK, exit 3/4 +
  `mode/approval_id/reason`, compose/Helm/ops wiring (default `paid`),
  `verify-r01-migrations.sh` 0021/0022; real MySQL 8.4.13 + `mall/migrate:dev`
  EXIT=0. **Reviewer R0.4e pending**; not implementation PASS yet.
- **SPEC-0001 v1.5 approved** (`4215b3c`; Director authorized 2026-11-26; QC
  V15 BLOCKED -> R2 READY -> N-1..N-4 confirmed): AC-27 EARS-1 is the S2 read
  model (no `orders.status` write on refund); AC-27A closure predicate uses
  Order-owned `permit` + `order_refund_admissions.result`; §7.5 drift fixed;
  AC-50 `CONSUMED+no-waybill` stays `REFUND_ADMISSION_CONFLICT`.
- Prerequisites registered, **not closed**: `AC-50-FIX-01`,
  `AC-27-NOWB-01`, `AC-27-LIVE-01` (owner/expiry 2026-12-31). Until then
  AC-27 stays **AC-REF, not AC-VERIFIED**, and R0.3-R1c (AC-27A predicate
  implementation) must not be claimed converged.
- Phase 0-R remains open; no merge/Release.

### 2026-11-26 R0.4 Addendum human acceptance (R0.4a3)

- Director accepted `docs/adr/0007-amd1-addendum-r0.4-c04-release.md`
  (DRAFT 0.3 r3, `d5dda12`; ACCEPTED `c432ed6`) on **2026-11-26**, with the
  **9 MINORs tracked as TODO** (S-1/S-4/S-5/S-8 etc.).
- Basis: QC round 3 `READY` (0 BLOCKER / 9 MINOR), report `bd7c239`.
- Scope: Addendum only. Does **not** approve `90b502c`, does not waive
  Reviewer re-review (R0.4b/c), does not approve R0.4d implementation,
  merge, Release or AC-VERIFIED.

### 2026-11-26 human decision: PO SPEC-0001 v1.5 authorized

- Director authorized PO to issue **SPEC-0001 v1.5** to resolve the AC-27
  conflict with §6.6.1/AC-25 (persisted lifecycle vs read-model projection),
  the §7.5:405/:409 drift, and the AC-50 `CONSUMED`+no-waybill deviation.
- QC delta review is still required before implementation; no code until the
  PO/QC/Architect path completes. No merge/Release/AC-VERIFIED implied.

### 2026-11-25 human decision: R0.4 shadow runtime

- Director decision (scoped to R0.4): keep
  `FULFILLMENT_SETTLE_CONSUMER_MODE=shadow` **hard-rejected at startup until
  T4.4** delivers the observe-only dual consumer. R0.4 does not implement
  shadow consumption; the Addendum must record the runtime ruling, the
  fail-closed exit semantics and the T4.4 exit condition. Default stays `paid`.
- Scope: R0.4 only. Does not approve `90b502c`, does not waive Reviewer/
  Architect review, human merge, Release or AC-VERIFIED.

### 2026-11-25 R0.2 FAIL (dated 2026-11-25)

- C-01/C-02/C-03/C-05 contract/evidence PASS; **C-04 FAIL**: release RPC still
  missing (R0.4). B2 AC-27 ledger absent; B3 INV-45..50 evidence/ledger absent
  (R0.3/R0.5). No backdating; Phase 0-R remains open.

### 2026-11-25 T1.7 TEST PASS (scoped)

- Reviewer PASS for `93380d5..2a05c1d` test-only: Sigma mismatch, REFUNDING vs
  Ship, crash resume, partial group failure, legacy no-group G1, shipped POST.
- No production/contract/migration change; no AC-VERIFIED. Non-blocking note:
  test header says "real C-05 migrations" but uses inline mirrored schema; T5
  still needs real-migration rehearsal.
