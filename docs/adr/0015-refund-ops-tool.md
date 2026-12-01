# ADR-0015 — 退款复核/释放的受控运维工具（refund-ops，v0.3）

| 项 | 值 |
|---|---|
| Status | **Proposed 0.3（R3 reset 后重写；待独立审查 + 人类批准）** |
| Change ID | `OPS-TOOL-01` |
| Tier | L2（资金/状态机/跨服务恢复/权限） |
| Base | `de56421`（OPS-ALERTS-01 之后；R3 round 1/2 FAIL 后 reset） |
| Human decisions | 2026-12-01：完整写工具；**DTM Saga**；**两阶段独立审批**；**AC-61/72 拆出**；工具为主 + 紧急 SQL 回退至 2026-12-31 |
| Supersedes | 仅批准后：`docs/ops.md` PAY-OPS-REPLAY-01 的 no-tool/no-admin-RPC/授权表禁令；`0007-amd1-addendum-ops-manual.md` 的 SQL-only 补偿控制 |
| 关联 | SPEC-0002 AC-62/69/71（本 change）；AC-61/72 另立；AC-27A 不变（historical/AC-REF） |

## 0. 范围

**本 change 交付**：`cmd/refund-ops` CLI + Order/AfterSales admin RPC + 授权/审批/审计/认领表 + DTM Saga，覆盖 `claim`、`rearm`、`abandon`、`release`（AC-62 两类触发）。
**拆出**：AC-61 每日对账（Payment/Order/intent/非生效捕获/任务/REVIEW 六类）→ successor `PAY-AC61-RECON-01`（owner lead/expiry 2026-12-31）；AC-72 的 24h/7d SLA 升级动作/BFF 入口 → `PAY-AC72-SLA-01`（owner ops/lead/expiry 2026-12-31）。
**不改变**：自动路径、permit/commitment/Payment 语义、AC-27A、任何 AC 状态。

## 1. 角色与身份

- 角色：`operator`（ops/admin）、`authorizer`（admin/finance）、`reviewer`（finance/admin，金额 ≥100000 cent 必需）；三者不得同人。
- identity 迁移 `0005_ops_roles.sql`：新增 `ops`/`finance` 角色 seed。CLI 每个动作携带**该用户自己的**短时 identity token；Order 调 Identity `VerifyToken`（只读）校验 `users.status=ACTIVE` + 角色 + token 未撤销。
- 身份库不可用 → 写命令 fail-closed；dry-run/queue 可降级只读。

## 2. 表与迁移

Order `migrations/order/0026_refund_ops.sql`：

```sql
CREATE TABLE refund_ops_authorizations (
  authorization_id VARCHAR(64) PRIMARY KEY,
  op_id            VARCHAR(64) NOT NULL,
  action           VARCHAR(16) NOT NULL,       -- CLAIM|REARM|ABANDON|RELEASE
  refund_id        VARCHAR(128) NOT NULL,
  order_no VARCHAR(64) NOT NULL, group_no VARCHAR(64) NOT NULL DEFAULT '',
  after_sale_no VARCHAR(64) NOT NULL DEFAULT '', batch_id VARCHAR(64) NOT NULL DEFAULT '',
  amount_cent BIGINT NOT NULL,
  state VARCHAR(16) NOT NULL,                  -- DRAFT|APPROVED|SECOND_APPROVED|EXECUTING|EXECUTED|REVOKED|EXPIRED
  operator_id BIGINT NOT NULL,
  reason_code VARCHAR(64) NOT NULL, evidence_ref VARCHAR(256) NOT NULL,
  ticket VARCHAR(128) NOT NULL, owner_approval_ref VARCHAR(128) NOT NULL DEFAULT '',
  authorized_at DATETIME(3) NULL, reviewed_at DATETIME(3) NULL, expires_at DATETIME(3) NOT NULL,
  revoked_at DATETIME(3) NULL, used_at DATETIME(3) NULL, version BIGINT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_refund_ops_op (op_id), KEY idx_refund_ops_refund (refund_id),
  CONSTRAINT chk_ops_amount CHECK (amount_cent > 0),
  CONSTRAINT chk_ops_action CHECK (action IN ('CLAIM','REARM','ABANDON','RELEASE')),
  CONSTRAINT chk_ops_state CHECK (state IN ('DRAFT','APPROVED','SECOND_APPROVED','EXECUTING','EXECUTED','REVOKED','EXPIRED')),
  CONSTRAINT chk_ops_ticket CHECK (ticket LIKE 'RVW:%'),
  CONSTRAINT chk_ops_expiry CHECK (expires_at > created_at)
);
CREATE TABLE refund_ops_approvals (
  id BIGINT AUTO_INCREMENT PRIMARY KEY, authorization_id VARCHAR(64) NOT NULL,
  role VARCHAR(16) NOT NULL, user_id BIGINT NOT NULL, token_id VARCHAR(64) NOT NULL,
  approved_at DATETIME(3) NOT NULL, UNIQUE KEY uk_ops_approval (authorization_id, role),
  CONSTRAINT chk_ops_role CHECK (role IN ('operator','authorizer','reviewer'))
);
CREATE TABLE refund_ops_actions (
  id BIGINT AUTO_INCREMENT PRIMARY KEY, op_id VARCHAR(64) NOT NULL,
  authorization_id VARCHAR(64) NOT NULL, action VARCHAR(16) NOT NULL,
  refund_id VARCHAR(128) NOT NULL, before_version BIGINT NOT NULL, after_version BIGINT NOT NULL,
  before_state VARCHAR(32) NOT NULL, after_state VARCHAR(32) NOT NULL,
  operator_id BIGINT NOT NULL, result VARCHAR(16) NOT NULL, detail VARCHAR(1024) NOT NULL,
  created_at DATETIME(3) NOT NULL, UNIQUE KEY uk_ops_action (authorization_id, action)
);
CREATE TABLE refund_review_claims (
  refund_id VARCHAR(128) PRIMARY KEY, owner_id BIGINT NOT NULL, ticket VARCHAR(128) NOT NULL,
  claimed_at DATETIME(3) NOT NULL, version BIGINT NOT NULL DEFAULT 1,
  CONSTRAINT chk_claim_ticket CHECK (ticket LIKE 'RVW:%')
);
```

AfterSales `0015_refund_ops_commands.sql`：`refund_ops_task_commands(op_id PK, refund_id, action, applied_at, CONSTRAINT chk_task_action CHECK (action IN ('REARM','ABANDON')))`，用于 task 分支幂等。
identity `0005_ops_roles.sql`：`INSERT INTO roles(code) VALUES ('ops'),('finance')`（幂等），不改既有角色。
- authorizations 仅状态/时间戳/version 更新；approvals/actions/claims 只追加；DB 账号禁止 DELETE 与对 approvals/actions 的 UPDATE。
- 回滚：停 CLI/RPC，保留表与审计；不删行、不回滚业务状态。

## 3. 审批流（两阶段独立）

1. `AdminRequestRefundOpsAction`（operator）：校验字段/S6/工单/金额/有效组，写 DRAFT + op_id；金额 ≥100000 时要求 reviewer。
2. `AdminApproveRefundOpsAction`（authorizer）：独立身份/token；仅 DRAFT→APPROVED；禁止直接置 SECOND_APPROVED；`authorized_at`，并校验 `expires_at ≤ authorized_at+24h`。
3. `AdminReviewRefundOpsAction`（reviewer，仅 ≥100000）：仅 APPROVED→SECOND_APPROVED；`reviewed_at`；低于阈值不得调用。
4. `revoke`：EXECUTE 前任一方可 REVOKED；已 EXECUTING/EXECUTED 不可撤销。
5. `AdminExecuteRefundOpsAction`：金额 <100000 要求 APPROVED；≥100000 要求 SECOND_APPROVED（单 APPROVED 拒绝）；`expires_at` 未过；S6 证据快照；`used_at` CAS + EXECUTING 原子；重复/已用拒绝。

## 4. DTM Saga（跨服务）

- Order 发起 `gid=ops:<op_id>`；分支：
  1. **Order branch**：admission/application/commitment 的 CAS + `refund_ops_actions` 写（本地 tx，幂等 by op_id/action）。
  2. **AfterSales branch**：`AdminApplyRefundTaskCommand(op_id, refund_id, action)`，幂等 by `refund_ops_task_commands`；re-arm 复位 `attempts=0, lease_owner='', lease_until=NULL, status=PENDING`，保留 `last_error`；abandon 只 `PENDING/PROCESSING→FAILED_PERMANENT`，保留 canonical `last_error`。
- **执行前预检（saga 外，fail-closed）**：
  - Order 读取 admission/application/batch；调 AfterSales `AdminPrecheckRefundTask`（`FOR UPDATE`）确认 task 非 FAILED_PERMANENT、lease 可接管；
  - re-arm：调用 Fulfillment 实时查询精确 `order_no+group_no` 的运单；仅 `CANCELLED`（或无 CREATED/已取消）且提供 S6 `evidence_ref` 才继续；`SHIPPED/RECEIVED` → 拒绝；
  - abandon：读取 Payment 退款事实/commitment；若 Payment 退款已成功/SETTLED 或 Ship 已 `SHIPPED/RECEIVED` → 拒绝（不得把已打款/已发货当 review 放弃）；application `PROCESSING` → 拒绝；
  - 任一预检失败：零业务写，返回稳定原因。
- 顺序：
  - **re-arm**：预检 → Order branch（admission CAS；TCC 另 CAS batch `MANUAL_HOLD→ADMITTING` 并校验目标 app `PENDING`/全组非终态）→ AfterSales branch（task 镜像）；S6 证据必须含精确 `order_no+group_no`。
  - **abandon**：预检 → AfterSales branch（task `PENDING/PROCESSING→FAILED_PERMANENT`，lease/CAS）→ Order branch（application 仅 `PENDING→FAILED_PERMANENT`，**排除 PROCESSING**；batch 保持 `MANUAL_HOLD` 并更新 `last_error`）。
  - **release**：Order 单库 tx（无 AfterSales branch）；授权 `used_at` 与 `RESERVED→RELEASED` 同一 tx；`ReleaseRefundCommitment` 需重构成接受外部 tx（或把 release SQL 移入 admin RPC），禁止自开事务导致“授权已用未释放”。
- Saga 失败/未知：Order 侧动作行记 `result=UNKNOWN`，DTM 重试；人工只按 op_id 查 action/状态，不重复执行；不得自动 re-release/re-abandon。

## 5. 状态机与不变量

- re-arm：仅 `order_refund_admissions(result=REVIEW_REQUIRED,state=PENDING_REMOTE)`、非 FAILED_PERMANENT、task 非终态；TCC 另要求 `refund_batches(state=MANUAL_HOLD)`→`ADMITTING` CAS、目标 `refund_applications(state=PENDING)`、同批全组非终态；CAS 后 admission result/state→PENDING_REMOTE、version+1；abandon 后禁止，需新 refund_id。
- abandon：admission 保持 REVIEW_REQUIRED/PENDING_REMOTE；承诺 RESERVED；permit 原值；组未关闭；不写 DONE、0 Payment；application（仅 PENDING）→FAILED_PERMANENT；batch 保持 MANUAL_HOLD。
- release：仅 AC-62 两类触发；只 `RESERVED→RELEASED`；不恢复 permit/不关组/不写 DONE/不标退款；幂等。Payment 已退款/commitment 已 `SETTLED` → CAS 0 行拒绝；普通售后跨服务 task 校验 N-2 仍为 **human 2026-11-29 已接受 KL**（owner lead/expiry 2026-12-31）。
- claim：`AdminClaimRefundReview`（operator/ops）写 `refund_review_claims`（owner/ticket/claimed_at，version CAS）；仅登记，不改业务状态。
- 失败关闭：身份/授权/证据/CAS/两库任一异常 → 拒绝或 UNKNOWN+告警，零业务变更或保留已提交分支可重试。

## 6. 五窗口（附录 B）

| 窗口 | 恢复所有者 | 机制 |
|---|---|---|
| W1 本地提交后（授权/审批/action） | Order | op_id 唯一；EXECUTING/used_at CAS；重跑按状态返回 |
| W2 RPC 成功后调用方崩溃 | CLI | 按 op_id 查 action/状态；重复调用幂等 |
| W3 重复/乱序（approve/execute/rearm/abandon） | Order/DTM | 状态机 CAS + op_id/action 唯一；终态拒绝 |
| W4 取消/确认竞态（付款/发货 vs abandon/rearm） | Order | admission/application/commitment version CAS；Payment 已成功或 Ship 胜出 → 拒绝/UNKNOWN，不自动逆向 |
| W5 外部重放缺失 | Order/AfterSales | admission/task/action 行不删；version/时间戳/last_error/op_id 可核；outbox/DTM 重试 |

- 单执行者：`authorization_id` 唯一消费 + 行锁；并发败者读回。
- action 表每 op_id 每 action 一行；部分完成由 DTM 分支与 action 表共同表达，不拆多行。

## 7. 安全与运维

- CLI 默认 dry-run；写命令 `--apply` + 每个动作独立 token；RPC 仅在内部监听/网络策略内暴露，公网不可达。
- DB 账号最小权限：CLI 不持有 DB 凭据；RPC 服务账号仅本服务 DB。
- 审计：`refund_ops_authorizations/approvals/actions` + 结构化日志 + 工单；不承诺密码学不可抵赖。
- 紧急 SQL 回退（至 2026-12-31）：须工单/双人/Reviewer/独立审查；不得用 `ticket=RVW` 当授权；到期由人类决定延期/关闭。

## 8. 取代与 AC

- 批准后：在 `docs/ops.md` 的 PAY-OPS-REPLAY-01 节把 re-arm/abandon/release 主路径改为 `cmd/refund-ops`，保留“紧急 SQL 回退”至 2026-12-31（工单/双人/Reviewer/独立审查）；删除 no-tool/no-admin-RPC/授权表禁令；在 `0007-amd1-addendum-ops-manual.md` 加 errata 指向本 ADR。
- 本 change 只覆盖 AC-62/69/71 的工具入口与 claim；AC-61 → `PAY-AC61-RECON-01`；AC-72 SLA/入口 → `PAY-AC72-SLA-01`；不因本 ADR 升级任何 AC。
- AC-27A 不变（historical/AC-REF）。

### 8.1 UNKNOWN/永久失败的唯一处置

- Saga 任一分支永久失败：Order `refund_ops_actions` 记 `result=UNKNOWN`，告警；**不自动补偿**、不重放原 op_id。
- 人工按 `op_id` 查 admission/task/action 与 Payment 事实，只允许：① 新 `op_id` 重新审批执行（若状态仍合法）；② 保持现状转人工/新 `refund_id`；不得手工改回已提交分支或伪造 DONE/PRE/POST。
- UNKNOWN 行不得删除；AC 状态不受影响。

## 9. 未决

0（原 3 项人类裁决已定：DTM Saga、两阶段独立审批、AC-61/72 拆出）。

## 10. 失败/回滚开关

- DTM 不可用/身份库不可用/审批不齐/CAS 失败/部分分支 UNKNOWN → 停写、告警、保留审计；不自动补偿业务状态；人工按 op_id 处置。
