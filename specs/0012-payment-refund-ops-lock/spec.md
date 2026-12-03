# SPEC-0012 — Payment 退款运维锁（PAY-OPS-LOCK-01）

> **Withdrawn（superseded by SPEC-0016/ADR-0026，待批准）；不再作为 active Spec。**

| 项 | 值 |
|---|---|
| 版本 | v0.1（Proposed；R3 契约审查中） |
| 状态 | 未批准 |
| 作者 | lead |
| 依赖 | ADR-0015（OPS-TOOL-01 durable command）；ADR-0025 |
| 范围 | Payment 侧退款运维锁；不实现 ops 工具本身 |

## 1. 目标 / 非目标

**目标**：在 Payment 侧提供按退款幂等键的短租约锁，使 OPS 的 re-arm/abandon/release 与任何退款成功互斥；锁失败作为**可重试**错误，不得让合法退款被 ack 丢弃。
**非目标**：不改退款金额/幂等/状态机；不改 AfterSales 退款业务流程；不做 BFF/UI；不自动补偿。

## 2. 锁身份

- 唯一键：`(payment_no, idempotency_key)`，与 `refunds` 唯一键一致；`idempotency_key` 长度 ≤128。
- `idempotency_key` 规范化：显式 key 原样；空 key 用 Payment 既有派生规则 `payment_no:amount:reason`。**不允许**跨 payment 复用字符串。
- 批量退款：对每个 item 的 `(payment_no, idempotency_key)` 取锁；按字典序取，**all-or-none**；任一 ACTIVE → 释放已取锁并返回 `REFUND_OPS_LOCKED`，零退款写。
- `RefundOrder` 多 payment：逐 payment 取锁；任一失败 → 已退款 payment 保留（既有行为），未退款 payment 零写；返回 `REFUND_OPS_LOCKED`，调用方可重试剩余。必须记录已成功项。

## 3. 锁状态/租约

- 行状态 `RELEASED | ACTIVE`；`ACTIVE` 有 `op_id`、`authorization_id`、`lease_until`、`version`（fencing token）。
- Acquire：`INSERT ... RELEASED ON DUPLICATE KEY UPDATE payment_no=payment_no` 后 `SELECT ... FOR UPDATE NOWAIT`；仅当 RELEASED 或 `lease_until < NOW(3)` 可置 ACTIVE，`version+1`；否则返回 Conflict（内部重试）。
- 租约 TTL 30s–5m；Renew 仅 owner/未过期，累计持有 ≤30m；Release 仅 owner，CAS version。
- 锁行懒创建；无 ACTIVE 锁时退款路径只多一次唯一键/行读，不改变结果。

## 4. 退款路径

- 所有写 `refunds` 的入口（`Refund`、`RefundOrder`、`RefundBatch`、取消/非生效捕获/legacy/dup）在**写 refund 前**检查锁：
  - `SELECT ... FOR UPDATE NOWAIT`；ACTIVE 且未过期 → 返回 `Unavailable`，message 前缀 `REFUND_OPS_LOCKED`，details 含 lock/op/lease；**零 refund 写**。
  - RELEASED/过期 → 继续；过期行可被 Acquire 接管。
- 已退款幂等重放（同一 key 已存在 refund）：在检查锁**之前**返回既有结果，不因锁拒绝；不得重复写。
- `REFUND_OPS_LOCKED` 使用 `CodeUnavailable`（可重试），不使用 `Conflict/AlreadyExists`；消费者/批次必须重试/退避，不得 ack 丢弃或 park MANUAL_HOLD。

## 5.  fencing / 失败

- Acquire 返回 `version`（fence）；OPS worker 在 Order CAS 与 AfterSales 命令中携带 fence；Order/AfterSales 校验 fence 与锁 version 一致，失配拒绝。
- worker 在每个不可逆步骤前 Renew；Renew 失败 → 停止后续、置 `UNKNOWN`+告警，不自动补偿。
- 锁丢失/过期后旧 worker 的 Order/AfterSales 写必须因 fence 失配失败；Payment 退款不受旧 lease 影响（过期即可退款）。
- Acquire/Release 超时：同 op_id 重试幂等（已 ACTIVE 且 owner 相同 → 返回 lease；已 RELEASED → 重新 Acquire 或拒绝，按状态）。

## 6. 鉴权/审计

- Acquire/Renew/Release 为内部 admin RPC，需**签名服务 token**（绑定 `authorization_id/op_id/action/expires`，HMAC，secret 缺失 fail-closed）；不允许任意字符串 key，服务端校验 key 对应真实 intent/order。
- 审计：锁表保留 `op_id/authorization_id/version/lease`；Release 不删除；结构化日志 + metric `payment_refund_ops_lock_active`/`..._rejected_total`。

## 7. 迁移/回滚

- Payment `migrations/payment/0013_refund_ops_locks.sql`：可重入 guard、ENGINE/CHARSET、索引 `(state, lease_until)`；只加表。
- 部署：先建表 → 发布检查锁代码 → 再启用 OPS Acquire；回滚：停 OPS、等待 ACTIVE 过期/Release，保留表；不得先删表。
- 表缺失/不可用：退款路径 fail-closed（Unavailable），不得静默跳过锁；监控。

## 8. AC

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-L1 锁身份/唯一键 | 未验证 | test | Payment `refund_ops_lock_test.go`（待实现） | — |
| AC-L2 所有退款写路径命中锁、零写 | 未验证 | test | `refund_ops_lock_refund_test.go`（待实现） | — |
| AC-L3 批量 all-or-none + 排序 | 未验证 | test | `refund_ops_lock_batch_test.go`（待实现） | — |
| AC-L4 租约/fence/过期接管 | 未验证 | test + oracle | `refund_ops_lock_lease_test.go`（待实现） | — |
| AC-L5 `REFUND_OPS_LOCKED` 可重试、不丢退款 | 未验证 | test | 消费者重试/批次重试测试（待实现） | — |
| AC-L6 鉴权/审计/metric | 未验证 | test + metric | admin token 测试 + metric 断言（待实现） | — |
| AC-L7 迁移/回滚/无锁路径 | 未验证 | test | migration + no-lock regression（待实现） | — |

## 9. 验收/依赖

- OPS-TOOL-01 S3b 的 worker 必须在 Acquire 成功后执行；Release 失败/锁丢失 → UNKNOWN。
- AC-62/69/71 不因本 Spec 自动升级；由 OPS-TOOL-01 实现后的 Review 判定。
- 未决：0。
