# ADR-0015 — 退款复核/释放的受控运维工具（refund-ops，v0.4）

| 项 | 值 |
|---|---|
| Status | **Proposed 0.4（第三轮；R3 reset 2/2 FAIL 后重写）** |
| Change ID | `OPS-TOOL-01` |
| Tier | L2（资金/状态机/跨服务恢复/权限） |
| Base | `de56421` |
| Human decisions | 2026-12-01：完整写工具；DTM Saga；两阶段独立审批；AC-61/72 拆出；**D6 SHIPPED→POST**；**UNKNOWN=Order 权威 + 新 op_id**；**精确 errata 允许本工具** |
| Supersedes | 仅批准后：`docs/ops.md` PAY-OPS-REPLAY-01 的 no-tool/no-RPC/授权表/新迁移禁令；`0007-amd1-addendum-ops-manual.md` 的“不新增代码/RPC/表/迁移/worker”硬边界（仅本工具路径） |
| 关联 | SPEC-0002 AC-62/69/71（本 change）；AC-61→`PAY-AC61-RECON-01`；AC-72 SLA→`PAY-AC72-SLA-01`；AC-27A 不变 |

## 0. 范围

**交付**：`cmd/refund-ops` CLI + Order/AfterSales admin RPC + DTM Saga + 授权/审批/动作/认领表；`claim`、`rearm`、`abandon`、`release`。
**拆出**：AC-61 每日对账（successor `PAY-AC61-RECON-01`）；AC-72 24h/7d SLA/入口（`PAY-AC72-SLA-01`）。
**不改变**：自动路径、permit/commitment/Payment 语义、AC-27A、任何 AC 状态。

## 1. 角色/身份

- `operator`（ops/admin）、`authorizer`（admin/finance）、`reviewer`（finance/admin，金额 ≥100000 cent）；三者不得同人。
- identity `0005_ops_roles.sql`：幂等 `INSERT INTO roles(code) SELECT 'ops' WHERE NOT EXISTS...`（同 finance）。
- 每个动作携带该用户的短时 identity token；Order 调 Identity `VerifyToken` 校验 `users.status=ACTIVE` + 角色 + token 未撤销；身份库不可用 → 写命令 fail-closed。

## 2. 表/迁移（含约束）

Order `0026_refund_ops.sql`：
```sql
CREATE TABLE refund_ops_authorizations (
  authorization_id VARCHAR(64) PRIMARY KEY, op_id VARCHAR(64) NOT NULL UNIQUE,
  action VARCHAR(16) NOT NULL, refund_id VARCHAR(128) NOT NULL,
  order_no VARCHAR(64) NOT NULL, group_no VARCHAR(64) NOT NULL DEFAULT '',
  after_sale_no VARCHAR(64) NOT NULL DEFAULT '', batch_id VARCHAR(64) NOT NULL DEFAULT '',
  amount_cent BIGINT NOT NULL, state VARCHAR(16) NOT NULL,
  operator_id BIGINT NOT NULL, reason_code VARCHAR(64) NOT NULL,
  evidence_ref VARCHAR(256) NOT NULL, ticket VARCHAR(128) NOT NULL,
  owner_approval_ref VARCHAR(128) NOT NULL DEFAULT '',
  authorized_at DATETIME(3) NULL, reviewed_at DATETIME(3) NULL,
  expires_at DATETIME(3) NOT NULL, revoked_at DATETIME(3) NULL, used_at DATETIME(3) NULL,
  version BIGINT NOT NULL DEFAULT 1, created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL,
  CONSTRAINT chk_ops_amount CHECK (amount_cent > 0),
  CONSTRAINT chk_ops_action CHECK (action IN ('CLAIM','REARM','ABANDON','RELEASE')),
  CONSTRAINT chk_ops_state CHECK (state IN ('DRAFT','APPROVED','SECOND_APPROVED','EXECUTING','EXECUTED','REVOKED','EXPIRED','UNKNOWN')),
  CONSTRAINT chk_ops_ticket CHECK (ticket LIKE 'RVW:%'),
  CONSTRAINT chk_ops_abandon_owner CHECK (action <> 'ABANDON' OR owner_approval_ref <> ''),
  CONSTRAINT chk_ops_expiry CHECK (expires_at > created_at)
);
CREATE TABLE refund_ops_approvals (
  id BIGINT AUTO_INCREMENT PRIMARY KEY, authorization_id VARCHAR(64) NOT NULL,
  role VARCHAR(16) NOT NULL, user_id BIGINT NOT NULL, token_id VARCHAR(64) NOT NULL,
  approved_at DATETIME(3) NOT NULL, UNIQUE KEY uk_ops_approval (authorization_id, role),
  CONSTRAINT chk_ops_role CHECK (role IN ('authorizer','reviewer'))
);
CREATE TABLE refund_ops_actions (
  id BIGINT AUTO_INCREMENT PRIMARY KEY, op_id VARCHAR(64) NOT NULL,
  authorization_id VARCHAR(64) NOT NULL, action VARCHAR(16) NOT NULL,
  branch VARCHAR(16) NOT NULL, refund_id VARCHAR(128) NOT NULL,
  before_version BIGINT NOT NULL, after_version BIGINT NOT NULL,
  before_state VARCHAR(32) NOT NULL, after_state VARCHAR(32) NOT NULL,
  operator_id BIGINT NOT NULL, result VARCHAR(16) NOT NULL, detail VARCHAR(1024) NOT NULL,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_ops_action_branch (op_id, branch),
  CONSTRAINT chk_ops_branch CHECK (branch IN ('ORDER_PREPARE','ORDER_COMMIT','AFTERSALES_PREPARE','AFTERSALES_COMMIT','RELEASE')),
  CONSTRAINT chk_ops_result CHECK (result IN ('OK','UNKNOWN','REJECTED'))
);
CREATE TABLE refund_review_claims (
  refund_id VARCHAR(128) PRIMARY KEY, owner_id BIGINT NOT NULL, ticket VARCHAR(128) NOT NULL,
  claimed_at DATETIME(3) NOT NULL, version BIGINT NOT NULL DEFAULT 1,
  CONSTRAINT chk_claim_ticket CHECK (ticket LIKE 'RVW:%')
);
```
AfterSales `0015_refund_ops_commands.sql`: `refund_ops_task_commands(op_id PK, refund_id, action, branch, applied_at, CHECK action IN ('REARM','ABANDON'), CHECK branch IN ('PREPARE','COMMIT'))`；幂等。
- authorizations 仅状态/时间戳/version 更新；approvals/actions/claims 只追加；DB 账号禁 DELETE、禁 UPDATE approvals/actions。回滚停用工具、保留行。

## 3. 审批流

1. `AdminRequestRefundOpsAction`（operator）：校验字段/S6/工单/金额/ABANDON 必填 `owner_approval_ref`/`expires_at` 未过；DRAFT。
2. `AdminApproveRefundOpsAction`（authorizer）：仅 DRAFT→APPROVED；`authorized_at`；校验 `expires_at ≤ authorized_at+24h`。
3. `AdminReviewRefundOpsAction`（reviewer，仅 ≥100000）：仅 APPROVED→SECOND_APPROVED；`reviewed_at`。
4. `revoke`：EXECUTE 前 REVOKED。
5. `AdminExecuteRefundOpsAction`：<100000 要 APPROVED，≥100000 要 SECOND_APPROVED；`used_at` CAS + EXECUTING；重复拒绝。

## 4. DTM Saga（分支/顺序）

- **re-arm**（3 分支）：
  1. `AFTERSALES_PREPARE`：SELECT task FOR UPDATE；**仅 `status IN ('PENDING','PROCESSING')`**；拒绝 `DONE`/`FAILED_PERMANENT`/`REJECTED`/`CANCELLED`；**仅 `lease_until IS NULL OR lease_until < NOW(3)` 可接管**（active lease 拒绝）；置 `lease_owner=op_id, lease_until=NOW()+5m, attempts=0, status=PENDING`（保留 `last_error`），写 command；旧 worker 的 lease 已被 fencing。
  2. `ORDER_COMMIT`：锁 admission/application/batch；Fulfillment 实时查精确组：
     - `SHIPPED/RECEIVED` → 允许 re-arm（D6；不写 PRE，后续准入按 POST 收敛）；
     - `CANCELLED/无 CREATED` + S6 → PRE 路径；其他 → 拒绝。
     - TCC：batch `MANUAL_HOLD→ADMITTING` CAS + 目标 app PENDING + 同批全组非终态；admission result/state→PENDING_REMOTE、version+1；写 action ORDER_COMMIT。
  3. `AFTERSALES_COMMIT`：校验 lease_owner=op_id；清 lease，保持 PENDING/`last_error`；写 command COMMIT。
- **abandon**（3 分支）：
  1. `ORDER_PREPARE`：锁 admission/application/commitment，重读 Payment refund/commitment（成功/SETTLED → 拒绝）与 Ship（SHIPPED/RECEIVED → 拒绝）；application 仅 PENDING（PROCESSING 拒绝）；写 action ORDER_PREPARE（无业务状态变更）。
  2. `AFTERSALES_PREPARE`：task FOR UPDATE；**仅 `status IN ('PENDING','PROCESSING')` 且 lease 空闲/过期**；active lease → 拒绝/UNKNOWN；`PROCESSING` 仅在 lease 过期且 ORDER_PREPARE 已确认 Payment 未成功时可接管；置 `lease_owner=op_id, lease_until=NOW()+5m` 后 `→FAILED_PERMANENT`；保留 `last_error`；写 command。
  3. `ORDER_COMMIT`：**再次**校验 Payment/Ship 与 app 仍 PENDING；application→FAILED_PERMANENT；batch 保持 MANUAL_HOLD 并更新 `last_error`；写 action ORDER_COMMIT。
- **release**：Order 单库 tx；授权 `used_at` + `RESERVED→RELEASED` 同 tx；`ReleaseRefundCommitment` 重构为接受外部 tx；Payment 已成功/SETTLED → CAS 0 拒绝；ordinary N-2 为 human 2026-11-29 接受 KL（lead/2026-12-31）。
- **claim**：`AdminClaimRefundReview` 写 claims（version CAS），不改业务状态。

### 4.4 负例矩阵（实现阶段必须覆盖）

| 场景 | 期望 |
|---|---|
| re-arm：task `DONE` | 拒绝，零变更 |
| re-arm：task `FAILED_PERMANENT` | 拒绝，需新 refund_id |
| re-arm：`PROCESSING` + active lease | 拒绝（不抢占） |
| re-arm：`PROCESSING` + lease 过期 | 允许接管，旧 worker fencing 失败 |
| abandon：task `DONE`/`REJECTED`/`CANCELLED` | 拒绝 |
| abandon：active lease | 拒绝/UNKNOWN，不置 FAILED |
| abandon：`PROCESSING` + lease 过期 + Payment 已成功 | 拒绝（ORDER_PREPARE/COMMIT 双检） |
| abandon：Payment refund 已成功/SETTLED | 拒绝 |
| release：commitment 已 SETTLED | CAS 0 拒绝 |
| 重复 execute/撤销后 execute | 拒绝（used_at/state CAS） |

## 5. 状态/不变量

- re-arm：仅 REVIEW_REQUIRED/PENDING_REMOTE、task 非 FAILED_PERMANENT；abandon 后禁止；需新 refund_id。
- abandon：admission 保持 REVIEW_REQUIRED/PENDING_REMOTE；承诺 RESERVED；permit 原值；组未关闭；不写 DONE、0 Payment；application 仅 PENDING→FAILED_PERMANENT；batch 保持 MANUAL_HOLD。
- release：仅 AC-62 两类触发；只 RESERVED→RELEASED；不恢复 permit/不关组/不标退款；幂等。
- 失败关闭：身份/授权/证据/CAS/预检任一异常 → 拒绝或 UNKNOWN，零业务变更或保留已提交分支可重试。

## 6. 五窗口

| 窗口 | 所有者 | 机制 |
|---|---|---|
| W1 本地提交后 | Order | op_id 唯一；state/used_at CAS；重跑按状态 |
| W2 RPC 成功、调用方崩溃 | CLI | 按 op_id 查 action/state；幂等 |
| W3 重复/乱序 | Order/DTM | 状态机 CAS + (op_id,branch) 唯一；终态拒绝 |
| W4 取消/确认竞态 | Order | ORDER_PREPARE 与 ORDER_COMMIT 各重读 Payment/Ship；已成功/已发 → 拒绝，不自动逆向 |
| W5 外部重放缺失 | Order/AfterSales | admission/task/action 不删；version/时间戳/last_error/op_id 可核 |

## 7. UNKNOWN/新 op_id（人类 2026-12-01）

- 分支永久失败：authorization `state=UNKNOWN` + 告警；action 行保留（`result=UNKNOWN`/`OK`），不自动补偿、不复用 op_id。
- 恢复：仅新 op_id（状态仍合法时）或新 refund_id；不得手工改已提交分支/伪造 DONE/PRE/POST；UNKNOWN 行不删除。

## 8. 取代/AC

- 批准后精确改写 `docs/ops.md`：删除 no-tool/no-RPC/授权表/新迁移/worker 禁令（仅本 ADR 路径），允许本工具 admin RPC/表/迁移/受控命令；保留“禁止自动 re-arm/release/close”；紧急 SQL 回退至 2026-12-31（工单/双人/Reviewer/独立审查）。
- `0007-amd1-addendum-ops-manual.md` 加 errata：本工具实现 D-24/两步语义；人工 SQL 仅紧急回退；AC-27A 不变。
- 本 change 不升级任何 AC；AC-61 → `PAY-AC61-RECON-01`，AC-72 SLA → `PAY-AC72-SLA-01`。

## 9. 未决

0（3 项人类裁决已定：D6→POST、UNKNOWN=Order 权威+新 op_id、精确 errata）。

## 11. Amendment 0.5（2026-12-02）：durable command/outbox 取代 DTM Saga

**触发**：S3b 实现前发现 DTM `SagaGrpc` 的补偿语义与终态不可逆/UNKNOWN 策略冲突（补偿会误报 rolled back，或真实回滚终态）。人类 2026-12-02 决定改为 durable command/outbox + 签名 op token。

### 11.1 取代范围

- 本 amendment **取代 §4 的 DTM Saga 分支编排**与 §6 中依赖 DTM 的 W 窗口；其余（授权/审批/表/状态/负例/取代/UNKNOWN）继续有效。
- 不再使用 `s.dtm.Saga`/`dtm.Branch` 执行 refund-ops；不新增 DTM 分支 RPC。

### 11.2 执行模型

1. `AdminExecuteRefundOpsAction`（Order）：
   - 校验授权（APPROVED/SECOND_APPROVED、金额、过期、未用）；
   - 预检 Payment/Ship/AfterSales（只读）并记录快照；
   - 单 Order tx：authorization → `EXECUTING`（`used_at` CAS）+ `refund_ops_actions(branch='ENQUEUE', result='OK')` + outbox `refund_ops.command`（payload 含 op_id/action/refund_id/order/group/amount/actor/precheck 快照）；commit；
   - 返回 `EXECUTING`；不等待 AfterSales。
2. Outbox worker（Order）：
   - 按 `op_id` 至多一次消费；构造**签名 op token**（HMAC-SHA256，payload `op_id|refund_id|action|expires_at`，TTL 5m，secret `REFUND_OPS_SECRET`）；
   - 调用 AfterSales `ApplyCommand`；成功写 `refund_ops_actions(branch='APPLY', result='OK')`，authorization → `EXECUTED`；
   - 明确永久失败（4xx/业务拒绝）→ authorization `UNKNOWN` + 告警 + action `UNKNOWN`；可重试错误按 outbox 重试；
   - 不自动补偿、不回滚已提交分支。
3. `release`：仍 Order 单库 tx（`used_at` + `RESERVED→RELEASED` 同 tx），不进 outbox。
4. AfterSales `ApplyCommand`：
   - 校验签名 token（op_id/refund_id/action/expiry/constant-time HMAC）；
   - 按 `op_id+branch` 幂等执行 Prepare/Commit 的最终状态（REARM：PENDING/attempts=0/lease 清；ABANDON：FAILED_PERMANENT/lease 清）；
   - 不读 Order DB；不写 admission/commitment。
5. 负例：token 过期/签名错/action 不符/op_id 重放（幂等）/active lease/DONE/FAILED 仍按 §4.4。

### 11.3 五窗口（outbox 版）

| 窗口 | 所有者 | 机制 |
|---|---|---|
| W1 Execute tx 提交后 worker 崩溃 | Order outbox | 至少一次投递；Apply 幂等 by op_id；重试 |
| W2 worker 调 Apply 成功后崩溃 | Order | 重投；AfterSales op_id 幂等返回首次结果 |
| W3 重复/乱序 | Order/AfterSales | authorization state CAS + op_id/branch 唯一 + 终态拒绝 |
| W4 取消/确认竞态 | Order | ENQUEUE 前预检；Apply 前 Order 重读 Payment/Ship；已成功/已发 → UNKNOWN，不自动逆向 |
| W5 外部重放缺失 | Order/AfterSales | outbox/action/authorization/task 行不删；op_id/version/时间戳可核 |

### 11.4 安全

- `REFUND_OPS_SECRET` 只注入 Order/AfterSales；token 短 TTL、constant-time 校验；AfterSales admin 端口仍仅内部网络。
- Token 不含 PII；审计只存 op_id/hash。

### 11.5 表/迁移调整（in-flight，未发布）

- `refund_ops_actions.branch` CHECK 改为 `('ENQUEUE','APPLY','RELEASE')`；`refund_ops_task_commands` 保留（AfterSales 幂等）。
- 迁移 0026 尚未发布，直接改 CHECK；已 apply 的本地测试库需重建（测试 helper 会 DROP/CREATE）。
- 不新增 worker 表；复用 outbox。

### 11.6 影响

- 删除 DTM 依赖/分支 RPC 的实现计划；S3b 改为 outbox worker + ApplyCommand。
- AC/状态不变；仍需独立 R3 code B。
