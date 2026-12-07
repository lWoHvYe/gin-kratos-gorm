# ADR-0007 Amendment 1 Addendum — NOWB 人工处置（终态①/②）与 AC-62 释放的两步模型

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 1.0（2026-11-29，human；独立审查 `reviewer-pay-ops-manual-02` PASS）**；**errata 1.1（`PAY-OPS-MANUAL-02` 实现/证据）：§3 载体预检先于任何 Order 写、终态含 `REJECTED/CANCELLED`、batch 按 `batch_id` 全组；人类 2026-11-29 批准方向，R3 第 2 轮复审后生效**（不代表 Release/AC-VERIFIED） |
| Change ID | **`PAY-OPS-MANUAL-02`**（人工处置契约；Parent `PAY-SETTLE-01` 为历史父变更） |
| Parent | `PAY-SETTLE-01`（historical parent；冻结/解冻状态见台账 2026-11-27 B-4） |
| Tier | **L2**（资金/履约准入、跨服务恢复、人工运维） |
| Base | `b6703e7`（SPEC-0002 v1.12；SPEC-0001 v1.6；ADR Addendum 0.6；runbook `OPS-RUNBOOK-01`） |
| Human decisions | **2026-11-27 C+A**：撤回 `cmd/ops`/`0024`/新 RPC，改 manual runbook + disposable drill；**2026-11-28 reset**：终态①/②、**abandon/release 两步**、LIVE 另立、先写“replay 只修组投影、不能驱动准入”；**2026-11-29 `OPS-RUNBOOK-01`**：runbook 批准，**abandon ≠ AC-62 release** |
| Actor | `lead`（作者） |
| Reviewed-by | `reviewer-pay-ops-manual-02`（独立，PASS，`638901b`）；human 2026-11-29 批准 |
| 硬边界 | 不新增/改代码、RPC、proto、表、迁移、worker、feature flag；不写 `docs/ops.md` 正文；不 presets AC-VERIFIED；abandon 不 release/恢复 permit/关闭组；不 commit（Lead 统一） |
| 取代 | `0007-amd1-addendum-ops-manual.md` **DRAFT 0.1**（未批准；本文件重写）；`0007-amd1-addendum-ops-replay.md` / `0007-amd1-ops-replay-impact.md`（**WITHDRAWN**，仅历史）；**Addendum 0.6 §8.2 终态② 行 / §8.3 `REVIEW_REQUIRED --人工放弃（AC-62 授权释放）-->` 单步映射**（批准后由本 ADR §4 两步取代；0.6 其余继续有效） |

## 0. 决策、范围与能力边界

- **两步模型**（人类 2026-11-28 reset；与 2026-11-29 批准的 runbook 一致）：
  1. **NOWB abandon（终态②）**：无法补齐 S6 组证明时，停止自动重试并把申请/task 记 `FAILED_PERMANENT`；admission 保持 `REVIEW_REQUIRED/PENDING_REMOTE`，承诺 `RESERVED`，permit 原值，组不关闭；不释放、不写 `DONE`、0 Payment。abandon 本身**不是** AC-62 release。
  2. **AC-62/D-24 释放（另行动作）**：如需释放额度，由 AC-62/D-24 授权执行一次 `RESERVED→RELEASED`；只释放额度，不恢复 permit、不关闭组、不写 `DONE`、不把退款标成已退款；可在 abandon 之后单独执行，不得由 abandon 或任何自动路径顺带执行。
- **终态①**：由 Fulfillment 提供/修复 S6 运单取消证据，ops 凭授权核对，re-arm 后按 AC-50 合法分支重放 → PRE → 组关闭。
- **能力边界**（reset 要求）：人工 replay（D1/D2）**只重驱动 `aftersale.completed` 的组投影**，不能驱动 `order_refund_admissions`；admission 的收敛只能走 re-arm（终态①）；abandon（终态②）**不收敛 admission**（保持 `REVIEW_REQUIRED/PENDING_REMOTE`），只停止自动重试并留下人工持有；Step 2 释放只处理额度，不改 admission。不得把 replay/abandon 当准入收敛、自动关闭或自动退款。
- **范围**：`AC-27-NOWB-01` 终态①/② + AC-62 释放边界（两步模型）。**不覆盖**：AC-61/`AC-27-LIVE-01`（另立）；AC-61/62 整体登记；自动 re-arm/release/close；BFF/UI；TCC 业务规则变更；批量数据修复；`cmd/ops` 工具路线。
- **不写 runbook 正文**：本 ADR 只定义前置、CAS、顺序、审计、禁止项、失败/回滚与演练期望；具体 SQL/NATS 命令见已批准 `docs/ops.md`（`OPS-RUNBOOK-01`）。

## 1. 角色、授权与补偿控制

| 角色 | 职责 | 证据 |
|---|---|---|
| **operator** | 执行 SQL/NATS 的 DBA/ops；个人命名账号，禁止共享账号 | 变更单、DB 会话审计、命令日志 |
| **authorizer** | 业务授权人（admin 角色）；与 operator 不同人 | 变更单签字、admin 账号/角色快照 |
| **reviewer** | 金额 ≥1000 元（100000 cent）的第二复核人；与 authorizer 不同人 | 变更单复核栏、Reviewer 记录 |
| **Fulfillment authorizer** | 对 S6 证据真实性签字；admin 角色 | 变更单 + Fulfillment 证据引用 |
| **Reviewer（独立）** | 执行后核验 SQL 输出/DB 快照/无 release/无重复退款；更新 AC 台账 | 评审报告 + 证据路径 |

**授权单最小字段**（AC-62 D-24 的人工工单）：`authorization_id`（不得用 `ticket=RVW` 代替）、`action`（REPLAY/NOWB_REARM/NOWB_ABANDON）、`refund_id/after_sale_no/order_no/group_no/batch_id`、`amount_cent`、`operator/authorizer/reviewer`（姓名+admin user id）、`reason_code`、`evidence_ref`（S6）、`authorized_at`、`expires_at`（≤24h）、`ticket=RVW:<refund_id>`、`owner_approval_ref`（abandon）。任一缺失/过期/越权/≥1000 无 reviewer → **拒绝执行，零变更**。

**限制**：人工规程无工具级密码学校验；补偿控制是命名账号、双人、变更单、DB 审计、独立 Reviewer 与 AC-27 waiver。不得声称“技术不可抵赖”或“工具已实现”。

## 2. S6 组证明（re-arm 前置）

- **只接受 Fulfillment-owned 记录，且必须精确匹配 `order_no` + `fulfillment_group_no`**：
  - PRE 分支：`shipments` 行 `status='CANCELLED'`；`shipment_events` CANCELLED 行 **join `shipments`（`shipment_no`）** 且组/订单匹配；或承运商取消回执/归档等价物。
  - D6 已发货分支：`shipments` 行 `status='SHIPPED'`（同一 `order_no`+`group_no`）；映射 `POST_SHIP_ALLOWED`，组保持未关闭，**绝不写 PRE**。
  - 仓库**无** `shipment.cancelled` 事件（任何 replay 不得据此造证据）。
- Fulfillment authorizer 在工单签字并归档单据/查询输出；`evidence_ref` 必须指向它。`shipments` 行本身不是组证明；“曾存在但丢失”只接受上述归档/事件/回执。
- 无记录 → **停止 re-arm，转 abandon**；不得新建运单行/事件制造证据；组不匹配（D5b/D10b）或伪造 `authorization_id` → 拒绝，零变更。

## 3. 终态①：NOWB re-arm（AC-27-NOWB-01 ①）

> **errata 1.1（`PAY-OPS-MANUAL-02` 实现/证据，人类 2026-11-29 批准方向）**：终态载体预检/加锁必须在**任何 Order 写之前**；终态含 `FAILED_PERMANENT`/`REJECTED`/`CANCELLED`；TCC batch 按 `batch_id` 校验**全部**组。旧顺序（先 Order CAS、后 task 检查）在 ordinary 无 `refund_applications` 行时会把 admission 改写为 `PENDING_REMOTE`（B-1），并把 ① 终态与多组 batch 放行（B-2/B-3），已否决。

1. **先审计**：变更单 + 结构化 `review_rearm` 日志（authorization/op/ticket/refund/order/group/version/evidence/operator/authorizer/reviewer）；有 task 时在 AfterSales 事务内补 `after_sale_logs`。
2. **终态载体预检/加锁（任何写之前；必须）**：
   - **普通售后（有 task）**：AfterSales 事务 `SELECT status, lease_owner, lease_until, attempts FROM after_sale_refund_tasks WHERE after_sale_no='<refund_id>' FOR UPDATE`；必须 `PENDING/PROCESSING` 且 lease 空闲/过期；`FAILED_PERMANENT` → **停止，零写**（不得先做 Order CAS）。保持该行锁到 task 更新提交。
   - **TCC（有 `refund_applications`）**：Order 事务 `SELECT state FROM refund_batches WHERE batch_id='<batch_id>' FOR UPDATE`（必须 `MANUAL_HOLD`）；`SELECT refund_id, state FROM refund_applications WHERE batch_id='<batch_id>' FOR UPDATE`；**任一** app `FAILED_PERMANENT/REJECTED/CANCELLED` → **停止，零写**。目标 app 必须是 `PENDING`（re-arm 的合法起点）；不得以“目标 app 正常”放行已含终态组件的 batch。
3. **Order 写（仅在预检通过后）**：`order_refund_admissions` 目标必须 `REVIEW_REQUIRED/PENDING_REMOTE`；`UPDATE ... SET result='PENDING_REMOTE', version=version+1 WHERE refund_id=? AND result='REVIEW_REQUIRED' AND state='PENDING_REMOTE' AND version=?`，RowsAffected=1；**且** `NOT EXISTS` 目标 app 终态。有 batch 时 `refund_batches` 必须 `MANUAL_HOLD`；`UPDATE ... SET state='ADMITTING', version=version+1 WHERE batch_id=? AND state='MANUAL_HOLD' AND version=?`，RowsAffected=1；**且** `NOT EXISTS (SELECT 1 FROM refund_applications WHERE batch_id=? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`。保留 canonical `last_error`；`refund_applications.admission_result` 保持 `REVIEW_REQUIRED`，不新建行。
4. **AfterSales task 更新（有 task；预检锁仍持有）**：`UPDATE ... SET status='PENDING', attempts=0, lease_owner='', lease_until=NULL WHERE after_sale_no='<refund_id>' AND status IN ('PENDING','PROCESSING')`；**`last_error` 保持 canonical**；`INSERT after_sale_logs('OPS_NOWB_REARM', remark≤512)`；提交。task 表无 `version` 列，第三维是 `status+lease_owner+lease_until+attempts` 的行锁 CAS。
5. **重驱动**：有 task → 既有 worker（5s tick）；有 batch → 既有 `TccCancelMarkPaid`/DTM 重试；无 driver → `NO_REPLAY_DRIVER`，不猜 source（admission 无 source 列）。
6. **结果**：真实 `CANCELLED` → `PRE_SHIP_REVOKED`（组关闭）；`SHIPPED/ALREADY_SHIPPED` → `POST_SHIP_ALLOWED`（D6，组未关闭，不写 PRE）；仍无运单 → `REVIEW_REQUIRED`（`MANUAL_HOLD`/canonical `last_error`），0 Payment。
7. **崩溃恢复**：预检/锁阶段失败 → 零写，重跑；Order CAS 已提交/task 未更新 → 只重做 task 更新（task 仍 `PENDING/PROCESSING`）；task 已更新/worker 未跑 → 等待/重启；TCC `ADMITTING` 未驱动 → 重跑既有 TCC 入口；不重复 CAS。
8. **abandon / re-arm 互斥**：re-arm 仅适用于**未 abandon** 的 `REVIEW_REQUIRED/PENDING_REMOTE` 项；一旦 Step 1 abandon（application/task `FAILED_PERMANENT`）或 ① 终态（application `REJECTED/CANCELLED`），禁止再 re-arm 同一 `refund_id`/`batch_id`（**同一 `batch_id` 的任一 app 终态即禁止**）；续办只能 Step 2 释放 + 新 `refund_id`（或 ① 的 `REJECTED/CANCELLED` + 新 `refund_id`）。

## 4. 终态②：NOWB abandon 与 AC-62 释放（两步）

### 4.1 Step 1 — NOWB abandon（不释放）

- **普通售后（有 task）**：AfterSales 事务 `FOR UPDATE`；要求 `PENDING/PROCESSING` 且 lease 空闲/过期；`UPDATE ... SET status='FAILED_PERMANENT', lease_owner='', lease_until=NULL`；**`last_error` 保持 canonical**；`INSERT after_sale_logs('OPS_NOWB_ABANDON', ...)`。**不得调用**自动永久路径（该路径会释放 pending/额度）。
- **TCC（有 `refund_applications`）**：Order 事务 `FOR UPDATE`；`UPDATE refund_applications SET state='FAILED_PERMANENT', version=version+1 WHERE refund_id=? AND state='PENDING' AND version=?`（**RowsAffected=1，否则回滚**）；batch 保持 `MANUAL_HOLD`、`last_error` 保留；admission 保持 `REVIEW_REQUIRED/PENDING_REMOTE`；commitment `RESERVED`；permit 原值；组不关闭。
- **Legacy 无 task/app**：拒绝 `NO_TERMINAL_CARRIER`；不新建行/不新建 `refund_applications`。
- **审计**：变更单 + `owner_approval_ref`（SPEC-0002 owner 对 AC-62/D-24 的书面口径）+ `after_sale_logs`/Order 行 version+时间戳 + 结构化日志；`authorization_id` 与 `ticket` 分开。
- **可见性**：admission 仍 REVIEW，计入 AC-72 backlog（负债未清）；abandon 不是已退款/已关闭/已释放。
- **用户再次 Refund**：自 `AC27-TASK-GUARD-01`（`3885969`；R3 PASS `975d18f`）起，`ensureRefundTaskTx` 返回 `REFUND_TASK_TERMINAL` 并要求新 `refund_id`；显式请求不再重开 `FAILED_PERMANENT` task，续办只能新 `refund_id`，不得自动重试/自动关闭。

### 4.2 Step 2 — AC-62/D-24 释放（另行动作）

- **唯一前置（`FAILED_PERMANENT`/人工放弃路径，②）**：Step 2 只能在 Step 1 abandon 之后执行，且**申请**已 `FAILED_PERMANENT`、D-24 授权齐备、金额/证据字段通过；**②路径禁止在 abandon 前释放**，不存在“未 abandon 的独立释放”。
- **AC-62 的两类触发与后置状态**：①打款前 `REJECTED/CANCELLED`（**申请**状态；**admission 仍保持 `REVIEW_REQUIRED`**，release 不改 admission；若用户改整组导致旧申请被标记 `REJECTED/CANCELLED`，按①直接释放，无需 Step 1；**释放后保持申请 `REJECTED/CANCELLED` 记录，不回写 `FAILED_PERMANENT`**）；②`FAILED_PERMANENT`/人工放弃 + D-24 授权（`REVIEW_REQUIRED` 的 `FAILED_PERMANENT` 由 Step 1 产生；**释放后保持 `FAILED_PERMANENT` 记录**）。
- 释放只释放额度，不恢复 permit、不关闭组、不写 `DONE`、不把退款申请改成已退款；幂等/并发/金额/冲突按 AC-62 现行条款（`cmd/refund-commitment-release`）；释放证据独立于 abandon 审计。
- **不得**由 abandon 顺带释放，也不得把 abandon 的授权单当作 D-24 release 授权。
- `docs/ops.md:903-905` 的“用户改整组”路径按本条：旧申请已 `REJECTED/CANCELLED` → ①；否则先 Step 1 abandon 再 ②。runbook 文本的措辞同步属 doc errata，不改变本前置。

### 4.3 两步的契约关系

- `AC-27-NOWB-01` 终态②的“人工放弃”= **Step 1 abandon**；AC-62 的“人工放弃/释放”在本 ADR 中拆为 Step 1/Step 2，**Step 2 才是 AC-62/D-24 释放**；Addendum 0.6 的“人工放弃（AC-62 授权释放）”仅指 Step 2（其单步映射由 §9 取代）。
- **abandon 与 re-arm 互斥**：abandon 是自动路径的 human-owned 终态，不得再 re-arm；D7/D11 后如需继续，只能 Step 2 释放 + 新 `refund_id`（或 AC-62 ① 的 `REJECTED/CANCELLED` 路径；此时**申请**是 `REJECTED/CANCELLED`，但 **admission 仍保持 `REVIEW_REQUIRED`**（release 不改 admission），不适用 Step 1）。
- SPEC-0002 v1.13 明确 AC-62 第 2 条与 S20 ③ 的两步措辞；SPEC-0001 v1.7 同步 §16.2 终态②。LIVE 不在本 ADR。

## 5. 失败、回滚、禁止项

- 生产失败：停止、保留现状并告警；不自动反向改已提交的 CAS；不清 `last_error`、不删除 admission；按新工单/新 `refund_id` 前向处置。
- 禁止：`cmd/ops`、`0024`、授权表、新 admin RPC、新迁移/worker/自动化；自动 re-arm/release/close；把 abandon 当 release；恢复 permit；为被拒复核写 PRE/POST；伪造 S6；`ticket=RVW` 当授权；共享 DBA；无 Reviewer 证据标 AC-VERIFIED。
- 回滚：数据回滚只允许人工审计修复；旧代码忽略未知值并阻断相关退款；不得自动把复核行重映射为 PRE/POST。

## 6. 演练与证据（D1–D11）

| # | 演练 | 期望 |
|---|---|---|
| D1/D2 | DLQ replay / 缺失 | 只修组投影；重复发布幂等；缺失停止；不猜、不写 admission |
| D3 | 租约丢失 | worker/重启优先；手动只复位 task；不改 admission |
| D4 | `FAILED_PERMANENT` task | 拒绝同 task 重放；按 abandon/AC-62 |
| D5 | re-arm CANCELLED | 三 CAS；worker/TCC 重驱；PRE；审计完整；`last_error` 保留 |
| D5b/D10 | 错组/伪造 S6 | 拒绝，零写入 |
| D6 | re-arm SHIPPED | POST（组未关闭）；绝不 PRE |
| D7/D7b/D11 | abandon | task/app `FAILED_PERMANENT`；admission REVIEW；commitment `RESERVED`；permit 原值；组未关闭；0 release/0 Payment；用户 re-Refund 不自动重开；**abandon 后禁止 re-arm**（application human-owned），续办走 Step 2 释放 + 新 `refund_id` |
| D8 | 授权拒绝 | 缺字段/越权/≥1000 无 reviewer/过期/伪造 → 拒绝，零变更 |
| D9 | 并发/崩溃 | 仅一个 CAS 成功；重跑只补未完成步骤 |

- 在 disposable MySQL 8.4 + NATS 2.10 上跑 `./scripts/drill-ops-replay.sh`；exit 0 才可用；日志/快照绑定精确 HEAD；Reviewer 记录。
- **本 ADR 的证据范围**：D5–D11（终态①/②）；D1–D4 只用于验证“replay 只修组投影”的能力边界，**不**用于 AC-61/`AC-27-LIVE-01` 的关闭（LIVE 另立）。

## 7. AC / INV / baseline / 崩溃窗口

- **AC 映射**：
  - `AC-27-NOWB-01` 终态①：既有 `TestOpsReplayNowbRearmConvergesToPre`（`AC-27-OPS-CONV-01` SCOPED-PASS）；本 change 不重开。
  - `AC-27-NOWB-01` 终态②：本 ADR + D7/D7b/D11；证据在批准后的 drill 运行中产出；AC 状态由 Reviewer 写。
  - AC-62：Step 2 的 release 子行为仍按现行 AC-62/D-24（release 实现/既有 T3.2 证据）；AC-62 整体验收状态由 Reviewer 更新（本 change 新增 Step 1/两步顺序，无执行证据）。
  - **不登记** AC-61/62 整体；不 presets AC-VERIFIED；AC-27/27A 仍按台账 2026-11-27 ruling 6 = AC-REF。
- **INV**：INV-01（`orders.status` 不由退款/关闭写）、INV-38（组级隔离/组关闭）、INV-42（退款申请不丢失/可恢复）、INV-43（先准入后打款）、INV-44（组退款后的库存处置有主；释放证据归 Inventory）、INV-45（permit 终态/承诺释放纪律）、INV-51（`REVIEW_REQUIRED` 有界、自动不收敛、唯一人工 re-arm）、INV-52（分类不用取消副作用）。
- **Integration owner**：Order（admission/batch/commitment）、AfterSales（task/镜像）、Fulfillment（S6）、ops（执行/工单）、Payment（退款事实）；release 归 Order/`cmd/refund-commitment-release`。
- **baseline_impact**：无代码/schema/迁移；SPEC-0002 v1.13（AC-62/S20 两步措辞）+ SPEC-0001 v1.7（§16.2 终态②）；AC-27/27A 仍 AC-REF；AC-61/62 不整体登记；不构成 Release。
- **5 个崩溃窗口与恢复所有者（另加 release 审计窗口）**：
  1. admission CAS 已提交、batch/task/审计未完成 → 重跑只补缺失步骤（Order/AfterSales）。
  2. task/app `FAILED_PERMANENT` 已提交、审计/工单缺失 → 补审计/工单，不改状态（AfterSales/ops）。
  3. 重复/乱序 re-arm/abandon → 版本 CAS；败者读回停止（Order/AfterSales）。
  4. 取消/确认竞态（S6 vs 实时运单）→ Fulfillment 授权 + 实时探测；SHIPPED 只走 POST（Fulfillment/Order）。
  5. 外部 replay 缺失（DLQ 超 7 天/无事件）→ 停止，不猜；转 abandon（ops/AfterSales）。
  6. release 已提交、审计缺失 → 幂等读回，不重复释放（Order）。

## 8. 假设与不确定性

- **[假设]** ops/DBA 具备 disposable MySQL 8.4 + NATS 与生产受控写权限；变更单/双人流程可用。
- **[假设]** Fulfillment 保留可核验 CANCELLED 证据；无记录按 abandon，不猜。
- **[已实现]** explicit `Refund` 被 guard 拒绝（`ensureRefundTaskTx` 返回 `REFUND_TASK_TERMINAL`）；续办要求新 `refund_id`（`AC27-TASK-GUARD-01`；`3885969`；R3 PASS `975d18f`）。
- **[已实现]** AC-62/D-24 release 已实现并通过既有测试（`cmd/refund-commitment-release`）；本 ADR 不重开其语义。
- **[风险]** 人工执行依赖 DBA 纪律；双人/命名账号/工单/Reviewer/drill 补偿；越权即停止。

## 9. 与 ADR-0007 / Addendum 0.6 的关系

- ADR-0007 Rev 2.3 与 Addendum 0.6（AC-50 `REVIEW_REQUIRED`）继续有效；本 ADR 不改变 permit/commitment/Payment 语义、不改变 release 的额度/许可/组语义、不改变 D-24；REVIEW 路径的释放前置由两步模型定义（AC-62 ② 文本同步）。
- **对 Addendum 0.6 的取代/errata（B-1）**：本 ADR 批准后，0.6 §8.2 的“AC-27-NOWB-01 终态②”行与 §8.3 的 `REVIEW_REQUIRED --人工放弃（AC-62 授权释放）--> 保留 REVIEW + 承诺 RELEASED + 申请 FAILED_PERMANENT` 单步映射（`0.6:602/620`）由本 ADR §4 的两步模型取代；0.6 的 AC-50/REVIEW_REQUIRED 其余内容继续有效。0.6 §1.3/M-3 的“release 未实现”状态注记以 HEAD 的 `cmd/refund-commitment-release` 与 AC-62 release 子行为的既有验证为准（errata；AC-62 整体状态仍以 Reviewer 的 §15.1 为准）。
- 本 ADR 是 AC-27-NOWB-01 终态①/②的人工规程与两步边界；LIVE 另立，不由本 ADR 承接。

## 10. Spec 侧落地

- **SPEC-0002 v1.13**：AC-62 第 2 条与 S20 ③ 明确“abandon 不释放；AC-62/D-24 释放另行动作”；§11 增 v1.13 关系块；§12 注明 abandon 计 AC-72 backlog；AC 状态表由 Reviewer 更新。
- **SPEC-0001 v1.7**（historical MINOR）：§16.2 `AC-27-NOWB-01` 终态②改为两步措辞；不改 AC 正文/§17。
- 批准后 `specs/README.md` 同步：SPEC-0001 1.6→1.7、SPEC-0002 1.12→1.13；本 ADR 由 DRAFT 转 approved（人类批准记录）。
- 不登记 AC-61/62 整体；不 presets AC-VERIFIED；AC-27/27A 仍 AC-REF。

## 11. 登记与状态

- 本 ADR 与 SPEC-0002 v1.13、SPEC-0001 v1.7 已于 2026-11-29 同批批准；实现/证据另阶段。
- 证据在批准后的同一 HEAD 上跑 D5–D11（及 D1–D4 边界）并交 Reviewer；AC 状态只由 Reviewer 写。
