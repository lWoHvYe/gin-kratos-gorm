# OPS-TOOL-01 plan（R3 code；refund-ops 完整写工具）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-01` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R3**（资金/状态机/跨服务/权限）/ 代码 |
| base | `69521a3`（ADR-0015 v0.4.1 已获人类批准） |
| Spec/ADR | ADR-0015 v0.4.1；SPEC-0002 AC-62/69/71 |
| 目标 | 交付受控的 `claim/rearm/abandon/release` 工具（CLI + Order/AfterSales admin RPC + DTM Saga + 授权/审批/审计/认领表），关闭 AC-69/71 人工入口缺口；AC-61/72 拆出 |

## baseline_impact

- 不改既有自动路径、permit/commitment/Payment 语义；`release` 重构为接受外部 tx，行为保持（D-24/CAS/幂等）。
- 新增表/迁移/RPC/CLI；现有服务启动/路由不受影响；无 AC 状态自动升级。
- 迁移只加表/角色，不改既有列。

## 允许 / 禁止路径

- 允许：`migrations/order/0026_refund_ops.sql`、`migrations/aftersales/0015_refund_ops_commands.sql`、`migrations/identity/0005_ops_roles.sql`、`api/proto/mall/v1/refund_ops.proto`、`api/gen/**`、`internal/services/order/refund_ops*.go`、`internal/services/aftersales/refund_ops*.go`、`cmd/refund-ops/**`、`docs/ops.md`（批准后 errata）、本目录。
- 禁止：自动 re-arm/release/close；恢复 permit/改 admission PRE/POST；把 abandon 当 release；写 Payment/Order 越界；改 AC/INV 正文；Release；`cmd/ops`/`0024` 旧名。

## 阶段

| 阶段 | 内容 | 停止条件 |
|---|---|---|
| S1 | migration 0026/0015/0005 + 表约束 + 回滚 | 迁移冲突/CHECK 不被 MySQL 支持 |
| S2 | proto `RefundOpsService`/AfterSales command RPC + 生成；models/repo；queue/request/approve/review/claim | proto 破坏性/既有服务无法启动 |
| S3 | DTM Saga：re-arm/abandon 三分支、lease/fencing、Payment/Ship 校验、UNKNOWN | DTM 不可用/分支不可幂等 |
| S4 | release 重构（外部 tx）+ CLI `cmd/refund-ops` + dry-run/apply | release 行为变化/既有测试失败 |
| S5 | 负例矩阵/集成测试/证据 + R3 代码审查 | 负例缺失/证据不绑定 |

## AC → 检查

| AC | 检查 |
|---|---|
| AC-62 | release 两类触发、SETTLED/CAS 0、零变更矩阵、ordinary N-2 KL |
| AC-69 | rearm/abandon 授权/S6/lease/负例；admission 不变 |
| AC-71 | TCC batch MANUAL_HOLD→ADMITTING、全组非终态、abandon batch 保持 MANUAL_HOLD |
| AC-61/72 | 不在本 change（successor `PAY-AC61-RECON-01`/`PAY-AC72-SLA-01`） |

## 负例矩阵（ADR §4.4）

- re-arm：DONE/FAILED_PERMANENT/active lease 拒绝；过期 lease 接管；abandon 后拒绝。
- abandon：DONE/REJECTED/CANCELLED 拒绝；active lease 拒绝/UNKNOWN；PROCESSING+过期 lease+Payment 成功拒绝；Payment 成功/SETTLED 拒绝。
- release：SETTLED/CAS 0 拒绝；重复 execute 拒绝；撤销后 execute 拒绝。
- 同 `op_id` PREPARE 重试幂等（N1）；FAILED_PERMANENT 清 lease（N2）。

## 停止条件

- DTM/身份库不可用导致无法 fail-closed；迁移 CHECK 不兼容 MySQL 8.4；release 重构改变既有语义；proto 破坏既有客户端；任一负例无法构造。

## 已知限制（owner/expiry）

- AC-61 对账/AC-72 SLA 拆出；部署/值班未验证；owner lead/2026-12-31。
- 服务端 admin RPC 的内部鉴权/网络隔离需部署验证；owner ops/2026-12-31。
