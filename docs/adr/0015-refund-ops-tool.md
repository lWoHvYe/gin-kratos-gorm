# ADR-0015 — 退款复核/释放的人工运维工具（refund-ops，服务端命令）

| 项 | 值 |
|---|---|
| Status | **Proposed 0.2（R3 round 2 草案；待独立审查 + 人类批准）** |
| Change ID | `OPS-TOOL-01` |
| Tier | L2（资金/状态机/跨服务恢复/权限） |
| Base | `de56421`（OPS-ALERTS-01 之后；R3 round 1 FAIL 后重写） |
| Human decisions | 2026-12-01：选择“完整写操作工具”；2026-12-01 追加：**服务端 admin RPC**、**新增 ops/finance 角色**、**工具为主 + 紧急 SQL 回退至 2026-12-31** |
| Supersedes | 仅在本 ADR 批准后：`docs/ops.md` PAY-OPS-REPLAY-01 的 no-tool/no-admin-RPC/授权表禁令；`0007-amd1-addendum-ops-manual.md` 的 SQL-only 补偿控制。人工 SQL 作为**紧急回退**保留至 2026-12-31，须工单/双人/Reviewer。 |
| 关联 | SPEC-0002 AC-61/62/69/71/72；ADR-0007 §8/§12.5.1；`cmd/refund-commitment-release`（既有 release 语义）；`refund_batches`/`refund_applications`（Order DB）、`after_sale_refund_tasks`（AfterSales DB） |

## 0. 背景与目标

- 现状：re-arm/abandon/release 只有人工 SQL runbook；`cmd/ops`/admin RPC/授权表在 2026-11-27 被撤回；AC-61/69/71 的“人工入口”无法验收。
- 目标：受控、可审计、服务端校验的 ops 工具，覆盖“发现 → 认领 → re-arm / abandon → release / 对账”，保持既有状态机、所有权与 D-24 矩阵。
- 非目标：不改自动路径；不自动 re-arm/release/close；不做 BFF 用户入口（ENTRY-01）；不改 AC-27A（仍 historical/AC-REF）。

## 1. 架构与所有权（R3 round 2）

- **Order admin RPC**（Order DB 所有者）：`AdminRefundReviewQueue`、`AdminAuthorizeRefundAction`、`AdminRearmRefundReview`、`AdminAbandonRefundReview`、`AdminReleaseRefundCommitment`、`AdminRefundRecon`。
- **AfterSales admin RPC**（AfterSales DB 所有者）：`AdminAbandonRefundTask`、`AdminClearRefundReviewMirror`、`AdminRefundTaskQueue`。
- **CLI `cmd/refund-ops`**：只做参数/身份透传、dry-run、调用 RPC、打印审计单；**不直连/不直写任何业务 DB**。
- AfterSales RPC 由 Order 在 admin 事务编排中调用（Order→AfterSales 内部命令）；AfterSales 仍拥有 task/`last_error`，Order 不跨库写。`refund_batches`/`refund_applications` 始终在 Order；batch **保持 `MANUAL_HOLD`**，只有 `refund_applications` 在 abandon 时置 `FAILED_PERMANENT`（ADR addendum errata 1.1）。

## 2. 授权/审计载体（Order DB）

迁移 `migrations/order/0026_refund_ops.sql`（0019 已被 legacy 占用，0025 为当前最大）：
- `refund_ops_authorizations`：`authorization_id` PK、`action`、`refund_id/after_sale_no/order_no/group_no/batch_id`、`amount_cent`、`operator_id/authorizer_id/reviewer_id`、`reason_code`、`evidence_ref`、`ticket=RVW:<refund_id>`、`owner_approval_ref`、`authorized_at`、`expires_at`、`used_at`、`version`。
- `refund_ops_actions`：`id`、`authorization_id`、`action`、`refund_id`、`before_version/after_version`、`before_state/after_state`、`operator_id`、`result`、`detail`、`created_at`；**只追加**，禁止 UPDATE/DELETE（DB 授权），`UNIQUE(authorization_id,action)`。
- `refund_review_claims`：`refund_id` PK、`owner_id`、`ticket`、`claimed_at`、`version`。
- identity 迁移 `migrations/identity/0005_ops_roles.sql`：新增 `ops`/`finance` 角色（seed），admin RPC 通过 identity 只读客户端校验 `users.status=active` + `user_roles`。

## 3. 授权矩阵（D-24）

- action ∈ `REARM|ABANDON|RELEASE|REPLAY`；`operator≠authorizer`；金额 ≥100000 cent 必须 `reviewer` 且与二者不同；`expires_at ≤ authorized_at+24h`；任一字段缺失/越权/过期/金额不符 → 拒绝，零变更。
- `AdminAuthorizeRefundAction` 创建授权行；每个 action RPC 在同一 Order tx 内以 `UPDATE ... SET used_at=NOW() WHERE authorization_id=? AND used_at IS NULL` 原子消费；重复/已用 → 拒绝。
- 角色：`operator` 需 `ops` 或 `admin`；`authorizer` 需 `admin` 或 `finance`；`reviewer` 需 `finance` 或 `admin`；S6 证据由 Fulfillment authorizer 签字（`evidence_ref`）。身份库不可用 → 写命令 fail-closed。

## 4. 状态机与命令语义

### 4.1 re-arm（终态①）

前置：`order_refund_admissions(result=REVIEW_REQUIRED,state=PENDING_REMOTE)`；**非** `FAILED_PERMANENT`；真实 S6 证据 + 授权 + 工单 + 未过期；task/批次已认领。
顺序（errata 1.1）：① Order `SELECT ... FOR UPDATE` 锁 admission，校验 version/状态；② AfterSales `SELECT ... FOR UPDATE` 锁 task（无 task 可跳过）并校验非 FAILED_PERMANENT；③ Order CAS `result='PENDING_REMOTE', state='PENDING_REMOTE', version=version+1 WHERE refund_id=? AND result='REVIEW_REQUIRED' AND state='PENDING_REMOTE' AND version=?`；④ 写 `refund_ops_actions`；⑤ AfterSales **不清** task `last_error`：保留 canonical `reason`/`ticket` 历史；re-arm 事实写入 `refund_ops_actions`，worker 下次成功/失败时按 AC-72 格式重写；task 保持 PENDING。
- CAS 0 行 → 读回并拒绝；重跑幂等（admission 已非 REVIEW 时不再写 action，也不改 task；action 表按 (authorization_id,action) 唯一）。
- abandon 后（task/application FAILED_PERMANENT）禁止 re-arm；必须新 `refund_id`。

### 4.2 abandon（终态② Step 1）

前置：REVIEW_REQUIRED/PENDING_REMOTE；D-24 `owner_approval_ref`。
顺序：① Order 校验授权；② AfterSales task `PENDING/PROCESSING→FAILED_PERMANENT`（lease/CAS，保留 `last_error`）；③ Order `refund_applications` PENDING/PROCESSING→FAILED_PERMANENT（`WHERE state IN (...)`）；④ `refund_batches` **保持 MANUAL_HOLD**；⑤ 写 action。
- admission 保持 `REVIEW_REQUIRED/PENDING_REMOTE`、承诺 `RESERVED`、permit 原值、组未关闭；不写 DONE、0 Payment。
- 两库部分失败：按 action 表逐步重试；任一步已终态则跳过。

### 4.3 release（AC-62/D-24）

- 仅两类触发：①打款前 `REJECTED/CANCELLED`（申请状态；admission 保持 REVIEW_REQUIRED）；②`FAILED_PERMANENT`/abandon 之后。
- 只 `RESERVED→RELEASED`（Order 单库 CAS），写 `refund_commitment_releases` + action；不恢复 permit、不关闭组、不写 DONE、不标已退款；幂等。
- 普通售后跨服务 task 校验仍为 known limitation（N-2，owner lead/2026-12-31）；不得声称 AC-62 AC-VERIFIED。

## 5. 崩溃/并发/重试（附录 B 五窗口）

| 窗口 | 恢复所有者 | 机制 |
|---|---|---|
| W1 本地授权行提交后、action 前崩溃 | CLI/Order | 未用授权可重试至 expires_at；used_at CAS 单次消费 |
| W2 RPC 成功、调用方崩溃 | CLI | 以 authorization_id 查询 action；重复调用返回首次结果 |
| W3 重复/乱序（re-arm 后 abandon、release 重放） | Order | admission/task version CAS；action 唯一 (authorization_id,action)；已终态拒绝 |
| W4 re-arm/adandon 两库部分提交 | Order 编排 + 重试 | action 表记录每步；AfterSales task 更新幂等；Order 侧 CAS 只成功一次；部分状态 fail-closed 告警 |
| W5 外部重放缺失 | Order/AfterSales | admission/task/action 行不删除；`version`/时间戳/`last_error` 可核；不做自动收敛 |

- 单执行者：`authorization_id` 唯一消费 + 行锁；并发 CLI 败者读回并停止。
- 命令顺序固定：re-arm 先 Order CAS 后 task 清理；abandon 先 AfterSales task 后 Order application；release 仅 Order。

## 6. 迁移、上线与回滚

- Order `0026_refund_ops.sql`（只加表/索引）；identity `0005_ops_roles.sql`（角色 seed）；不改既有列。
- 上线：迁移 → CLI dry-run `queue` → disposable MySQL 演练（D7/D11 重跑）→ 生产受控；工具默认 dry-run，写需 `--apply`。
- 回滚：停用 `cmd/refund-ops` 与 admin RPC；保留授权/action/claim 行；业务数据不回滚；紧急人工 SQL 回退至 2026-12-31（工单/双人/Reviewer/独立审查），之后仅工具路径。
- 不新增 worker/自动路径；不自动 re-arm/release/close。

## 7. AC 映射 / 证据计划（批准后）

| AC | 交付/检查 | owner/expiry |
|---|---|---|
| AC-61 | `AdminRefundRecon` 每日对账：①Payment `captured/refunded`；②intent 已收未 PAID（含时间窗）；③Order 投影；④非生效捕获退款；⑤未完成任务；⑥`REVIEW_REQUIRED` 笔数/金额/原因/账龄；差异非零退出 + 可重放记录；告警已由 OPS-ALERTS-01 交付 | lead/2026-12-31 |
| AC-62 | `AdminReleaseRefundCommitment` 包装既有 D-24 release；零变更拒绝矩阵回归；N-2 仍 KL | lead/2026-12-31 |
| AC-69 | `AdminRearmRefundReview`/`AdminAbandonRefundReview` 的授权/S6/审计/禁止自动；REVIEW admission 不变 | lead/2026-12-31 |
| AC-71 | TCC `MANUAL_HOLD` 批次经 `AdminAbandonRefundTask`/re-arm 的批次/组规则；batch 保持 MANUAL_HOLD | lead/2026-12-31 |
| AC-72 | canonical `last_error`/ticket 保留（re-arm 不清历史，action 表追加）；owner/claim；24h 首次响应/7d 处置/逾期升级字段（`claimed_at`、SLA 视图/查询）；告警段已交付 | lead/2026-12-31 |

- 本 ADR 不升级任何 AC；实施后由独立 Review 按 §15.1 判定。
- 未决：0（原 [NEEDS CLARIFICATION] 已由人类 2026-12-01 清除）。

## 7.1 精确取代与过渡（B10）

- 本 ADR **批准后**：修改 `docs/ops.md` PAY-OPS-REPLAY-01，把 re-arm/abandon/release 的**主路径**改为 `cmd/refund-ops` + admin RPC；保留“紧急 SQL 回退”节，明确须工单/双人/Reviewer/独立审查，有效期至 **2026-12-31**；删除/改写“no ops tool / no admin RPC / 授权表禁止”的现行禁令。
- 同步 `0007-amd1-addendum-ops-manual.md` errata：工具实现 D-24 授权/审计；人工 SQL 仅为紧急回退；abandon/release 两步语义不变。
- 2026-12-31 后人工 SQL 回退由人类另行决定延期/关闭；不得默认续期。
- 本 ADR 不改 AC-27A（仍 historical/AC-REF）；AC-27/61/62/69/71/72 不因本 ADR 自动升级，由 Review 按证据更新。

## 8. 风险与备选

- 选服务端 RPC（否）：CLI 直写两库（所有权违规、第三写入者未定义）；admin RPC 实现成本更高但边界正确。
- 新授权表（否）：复用 release 行无法承载 D-24 全字段/幂等/双人。
- 角色新增（否）：复用 admin 无法区分 ops/finance 双人。
- 失败开关：身份库不可用/授权不齐/CAS 失败/两库部分提交 → fail-closed，保留审计，人工处理。
