# ADR-0015 — 退款复核/释放的人工运维工具（refund-ops）

| 项 | 值 |
|---|---|
| Status | **Proposed（草案；待独立审查 + 人类批准）** |
| Change ID | `OPS-TOOL-01` |
| Tier | L2（资金/状态机/跨服务恢复/权限） |
| Base | `de56421`（OPS-ALERTS-01 之后） |
| Human decisions | **2026-12-01**：选择“做完整写操作工具”，推翻 2026-11-27 C+A 的“no ops tool”方向；本 ADR 需重新批准后生效 |
| Supersedes | `docs/ops.md` PAY-OPS-REPLAY-01 的“no tool/no admin RPC/授权表”限制（仅限本 ADR 批准后）；`docs/adr/0007-amd1-addendum-ops-manual.md` 的人工 SQL-only 补偿控制（批准后升级为工具 + 人工双控） |
| 关联 | SPEC-0002 AC-61/62/69/71/72；ADR-0007 §8/§12.5.1；`cmd/refund-commitment-release`（既有 release 入口） |

## 0. 背景与目标

- 现状：re-arm/abandon/release 只有人工 SQL runbook，无工具；`cmd/ops`、授权表、admin RPC 在 2026-11-27 被撤回。AC-61/69/71 的“人工入口”因此无法验收。
- 目标：提供受控、可审计的 ops 工具，覆盖“发现 → 认领 → re-arm / abandon → release”，并保留既有状态机与 D-24 授权矩阵。
- 非目标：不改自动路径；不自动 re-arm/release/close；不做 BFF 用户入口（另立 ENTRY-01）；不改变 AC-27A 状态。

## 1. 工具形态（推荐，待批准）

**`cmd/refund-ops` CLI**（ops 侧执行，不暴露公网）：
- 连接 `ORDER_DSN`（准入/承诺/授权/审计）与 `AFTERSALES_DSN`（task/批次镜像）。
- 子命令：
  - `queue`：只读列出 `REVIEW_REQUIRED` 准入、`MANUAL_HOLD` 批次、`FAILED_PERMANENT`/PENDING task、金额/原因/账龄/owner。
  - `claim`：登记 owner/ticket（`refund_review_claims`），不改业务状态。
  - `rearm`：仅 `result=REVIEW_REQUIRED,state=PENDING_REMOTE` 且非 FAILED_PERMANENT；CAS `version` 清零回 `PENDING_REMOTE`，写授权/审计。
  - `abandon`：Step 1；task/批次 `MANUAL_HOLD`→`FAILED_PERMANENT`，admission 保持 REVIEW_REQUIRED；不释放、不调 Payment。
  - `release`：包装既有 `refund-commitment-release`（D-24 矩阵）；只 `RESERVED→RELEASED`。
  - `recon`：每日对账（AC-61）只读报表 + 差异退出码 + 可重放记录。
- 默认 dry-run；所有写命令必须显式 `--apply`。

## 2. 授权与审计载体（推荐，待批准）

新增 Order migration `0019_refund_ops.sql`：
- `refund_ops_authorizations`：`authorization_id` PK、`action`、`refund_id/after_sale_no/order_no/group_no/batch_id`、`amount_cent`、`operator/authorizer/reviewer`、`reason_code`、`evidence_ref`（S6）、`ticket=RVW:<refund_id>`、`owner_approval_ref`、`authorized_at`、`expires_at`、`used_at`、`version`。
- `refund_ops_actions`：`id`、`authorization_id`、`action`、`refund_id`、`before/after` version/state、`operator`、`result`、`detail`、`created_at`；只追加，不更新/删除。
- `refund_review_claims`：`refund_id` PK、`owner`、`ticket`、`claimed_at`、`version`。
- 授权/审计只在 Order DB；AfterSales 写通过 CLI 的第二 DSN，仍由 AfterSales 拥有其表。

## 3. 规则与不变量

- **re-arm**：仅 REVIEW_REQUIRED/PENDING_REMOTE，且 task/批次不是 FAILED_PERMANENT；要求真实 S6 证据 + 授权 + 工单 + 有效期；CAS 失败即拒绝；重复 re-arm 拒绝；abandon 后禁止。
- **abandon**：只停止自动重试（task/批次 FAILED_PERMANENT）；admission 保持 REVIEW_REQUIRED/PENDING_REMOTE；承诺 RESERVED、permit 原值、组未关闭；不释放、0 Payment。
- **release**：仅 D-24 合法触发；只释放额度；不恢复 permit、不关闭组、不写 DONE、不标已退款；幂等/CAS。
- **优先**：operator ≠ authorizer ≠ reviewer（≥1000 元必须第二复核）；字段缺失/越权/过期/金额不符 → 拒绝，零变更。
- 工具不得自动重试/自动收敛；所有写命令必须带授权单与操作人。

## 4. 可观测/对账

- 沿用 AC-72 canonical `last_error`、`order_refund_admissions.version`、结构化日志；工具追加 `refund_ops_actions`。
- `queue` 与 `recon` 消费已有 metric/表；告警规则已由 OPS-ALERTS-01 交付（backlog/5m）。

## 5. 上线、回滚与安全

- 迁移只新增表；工具默认 dry-run；回滚停用 CLI 即可，不删审计/授权行。
- 凭据：最小权限 DB 账号；工具不记录明文授权；工单/DB 审计与工具审计双轨。
- 不在本 ADR 承诺密码学不可抵赖；仍依赖命名账号、双人、工单与独立审查。

## 6. 已决事项（人类 2026-12-01 确认，替代原 [NEEDS CLARIFICATION]）

1. **工具形态**：仅 `cmd/refund-ops` CLI；本 change 不新增 admin RPC/HTTP API。
2. **授权载体**：新增 `refund_ops_authorizations`/`refund_ops_actions`/`refund_review_claims` 三表；不复用 release 行承载全部授权字段。
3. **BFF/用户入口**：不在本 change；继续归 `REVIEW-REQUIRED-ENTRY-01`。
4. **abandon 范围**：覆盖普通售后 task 与 TCC 批次 `MANUAL_HOLD→FAILED_PERMANENT`；两者均不改 admission、不释放、0 Payment。

## 6.1 身份与角色来源

- CLI 必填 `--operator`、`--authorizer`、`--reviewer`（≥1000 元）的命名账号（identity admin user id/name），不共享账号。
- 角色校验：CLI 连接 identity 只读 DSN（`IDENTITY_DSN`）核验 `user_roles`（`ops`/`admin`/`finance`）；任一缺失/越权 → 拒绝，零变更。若身份库不可用，写命令 fail-closed（dry-run 可读）。
- 不引入密码学 non-repudiation；审计由工具表 + DB 审计 + 工单双轨。

## 6.2 幂等/并发/崩溃窗口

| 窗口 | 恢复所有者 | 机制 |
|---|---|---|
| W1 授权行写入后崩溃 | CLI retry | `authorization_id` 唯一；`used_at` 为空则复用，已用则拒绝 |
| W2 CAS 前崩溃 | CLI retry | 无业务写；重跑 dry-run 校验 |
| W3 re-arm CAS 成功后、task 镜像前崩溃 | CLI retry | `order_refund_admissions.version` 已变；task 仍 PENDING/REVIEW，重跑 re-arm 检测到已非 REVIEW → 只补 task 清理，幂等 |
| W4 abandon task 与 batch 之间崩溃 | CLI retry | 两库分别提交；action 表记录每步；重跑跳过已完成步骤 |
| W5 并发 CLI/重复提交 | CAS/唯一键 | `version` 条件 + `authorization_id` 唯一；败者读回，不再写 |

- 每个写命令必须 `--apply`；默认 dry-run 只读。
- re-arm 顺序：先 Order CAS（result/state→PENDING_REMOTE，version+1）并写 action，再清 AfterSales task `last_error`、保持 PENDING；任一步失败保留审计并 fail-closed 告警。
- abandon 顺序：先 AfterSales task/批次 `FAILED_PERMANENT` + action，admission/commitment 不动；不释放、不调 Payment。
- release 复用既有 `refund-commitment-release` 的 CAS/幂等语义，CLI 只做参数与授权校验。

## 6.3 迁移与回滚

- 新增 Order migration `0019_refund_ops.sql`（只加表/索引，不改既有列）；AfterSales 不改 schema（写既有 task/batch 状态）。
- 回滚：停止 CLI、保留三表与审计；不删除授权/action/claim 行；业务数据不改回。
- 上线顺序：迁移 → CLI dry-run `queue` → 单笔 re-arm/abandon/release 演练（disposable MySQL）→ 生产受控。

## 7. 验收映射

| AC | 本 ADR 覆盖 |
|---|---|
| AC-61 | `recon` 每日对账 + 差异退出码/记录；告警规则已交付 |
| AC-62 | `release` 包装既有 D-24 CLI，保留零变更拒绝矩阵 |
| AC-69 | `rearm`/`abandon` 授权、S6、审计、禁止自动 |
| AC-71 | TCC `MANUAL_HOLD` 经 `abandon`/`rearm` 的批次/组规则 |
| AC-72 | canonical last_error/ticket、SLA 告警、owner/认领 |
