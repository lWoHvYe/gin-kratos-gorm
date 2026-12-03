# ADR-0025 — Payment 退款运维锁（PAY-OPS-LOCK-01）

| 项 | 值 |
|---|---|
| Status | **Superseded by ADR-0026（2026-12-03）；不再实现** |
| Change ID | `PAY-OPS-LOCK-01` |
| Tier | L2（资金/跨服务并发/权限） |
| Base | `7453457`（SPEC-0012 草稿） |
| Spec | `specs/0012-payment-refund-ops-lock/spec.md` |
| Human decisions | 2026-12-02：为关闭 OPS-TOOL-01 W4，拆出并在 Payment 侧加锁；2026-12-03：继续完整锁 |
| Supersedes | ADR-0015 §11.2 worker 的 W4 机制与 §11.3 W4 行（锁前置/重读改为 Payment 锁 + fence）；其余不变 |
| 依赖顺序 | 本 ADR/Spec 批准 → 实现并代码 B → OPS-TOOL-01 S3b 恢复 |

## 0. 问题

OPS-TOOL-01 的 re-arm/abandon 与 Payment 退款成功之间存在跨服务窗口；Order 侧重读无法消除（ADR-0015 amendment 0.5 B2）。本 ADR 在 Payment 侧按退款幂等键加短租约锁，使二者互斥，并用 fencing 防止过期 owner 继续写。

## 1. 决策

### 1.1 锁身份

- 唯一键 `(payment_no, idempotency_key)`，与 `refunds` 唯一键一致；`idempotency_key` ≤128。
- 规范化：显式 key 原样；空 key 用 Payment 既有派生 `payment_no:amount:reason`；禁止跨 payment 复用字符串。
- 批量：每个 item 的 key 按字典序取锁，all-or-none；任一 ACTIVE → 释放已取、返回 `REFUND_OPS_LOCKED`，零退款写。
- `RefundOrder`：逐 payment 取锁；失败项零写，已成功项保留并记录；返回 `REFUND_OPS_LOCKED`，调用方重试剩余项。

### 1.2 表（`migrations/payment/0013_refund_ops_locks.sql`）

```sql
CREATE TABLE IF NOT EXISTS refund_ops_locks (
  payment_no VARCHAR(128) NOT NULL,
  idempotency_key VARCHAR(128) NOT NULL,
  state VARCHAR(16) NOT NULL,            -- ACTIVE|RELEASED
  op_id VARCHAR(64) NOT NULL DEFAULT '',
  authorization_id VARCHAR(64) NOT NULL DEFAULT '',
  lease_until DATETIME(3) NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,     -- fencing token
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (payment_no, idempotency_key),
  KEY idx_refund_ops_lock_lease (state, lease_until),
  CONSTRAINT chk_refund_ops_lock_state CHECK (state IN ('ACTIVE','RELEASED'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```
- 懒创建：Acquire/Refund 先 `INSERT ... RELEASED ON DUPLICATE KEY UPDATE payment_no=payment_no`，再 `SELECT ... FOR UPDATE NOWAIT`；避免 gap-lock/长等待。
- Acquire 仅 RELEASED 或 `lease_until < NOW(3)` 可置 ACTIVE，`version+1`；否则 `Conflict`（内部重试）。
- TTL 30s–5m；Renew 仅 owner/未过期，累计 ≤30m；Release 仅 owner，CAS `(op_id,version)`。
- 过期可接管；旧 owner Renew/Release 失败；锁行不删除。

### 1.3 退款路径

- 所有写 `refunds` 的入口（Refund/RefundOrder/RefundBatch/取消/非生效/legacy/dup）在写 refund 前执行同一检查：
  - 已存在 refund（幂等重放）→ 直接返回既有结果，不受锁影响；
  - 否则 `SELECT ... FOR UPDATE NOWAIT`：ACTIVE 且未过期 → 返回 **`Unavailable`**，message 前缀 `REFUND_OPS_LOCKED`，details `lock/op/lease`；零 refund 写；
  - RELEASED/过期 → 继续。
- `REFUND_OPS_LOCKED` 是**可重试**错误（`CodeUnavailable`），不能映射为 `Conflict/AlreadyExists`；取消消费者/TCC 批次必须重试/退避，不得 ack 丢弃或 park `MANUAL_HOLD`。

### 1.4 fencing / 锁顺序

- Acquire 返回 `version`；OPS worker 在 Order CAS 与 AfterSales 命令中携带 `fence`；Order/AfterSales 校验 fence = 当前 lock version，失配拒绝。
- worker 在 Order CAS 前、AfterSales 前 Renew；Renew 失败 → 停止、`UNKNOWN`+告警，不自动补偿。
- **无等待锁**：Acquire/Refund 都 `NOWAIT`，冲突立即返回；Payment 行锁只在短 tx 内持有，不跨 Order/AfterSales。因此不存在 Payment↔AfterSales 的等待环；AfterSales 现有“持 task 锁 → Payment”路径遇到 ACTIVE 锁会立即 `REFUND_OPS_LOCKED`，不阻塞。
- 全局顺序：Ops worker 先 Acquire（短 tx）→ Order CAS（fence）→ AfterSales（fence）→ Release；Payment 退款只在短 tx 内检查锁，不取 Order/AfterSales 锁。

### 1.5 失败/UNKNOWN

- Acquire 失败（ACTIVE 他人/冲突）→ command `PENDING` 退避；不可重试（key 不存在/鉴权）→ `FAILED`，auth `UNKNOWN`（不写业务）。
- lock 丢失/过期 → worker 停止；Order 已提交但 AfterSales 未完成 → auth `UNKNOWN`；`AdminRetryRefundOpsAction` 只补 AfterSales（同 op_id，不重做 Order CAS）。
- Payment 退款在锁 ACTIVE 时被拒；过期/Release 后恢复；已退款重放仍返回既有结果。
- 不自动补偿/回滚。

### 1.6 鉴权/审计/可观测

- Acquire/Renew/Release 内部 admin RPC；请求带**签名服务 token**（HMAC，绑定 `authorization_id/op_id/action/expires`，TTL ≤5m；secret 缺失 fail-closed）。Payment 校验 key 对应真实 `payment_intents`/`refunds`，拒绝任意 key。
- 累计续租上限 30m、最大持有告警；提供受控 force-release（ops/admin + 审计）用于死锁处置。
- 审计：锁表保留 op/auth/version；`refund_ops_lock_rejected_total`、`refund_ops_lock_active`、`refund_ops_lock_held_seconds` 指标；告警接入 ops。
- 不承诺密码学不可抵赖；依赖签名 token + 审计 + 工单。

### 1.7 迁移/部署/回滚

- 迁移可重入（IF NOT EXISTS + information_schema guard）、ENGINE/CHARSET、索引；只加表。
- 部署：建表 → 发布检查代码（无锁路径行为不变）→ 启用 OPS Acquire；回滚：停 OPS → 等待 ACTIVE 过期/Release → 回滚代码 → 表保留（不删审计）。
- 表缺失/不可用：退款路径 fail-closed（Unavailable），不静默跳过；监控。

## 2. 备选与否决

- **仅 Order 侧重读/接受残余**：无法消除 W4，否决（人类选择锁）。
- **AfterSales 退款改 outbox、去掉“持 task 锁 → Payment”**：范围更大，否决。
- **MySQL advisory lock**：连接作用域、难 fencing/审计，否决。
- **长期持锁行锁跨服务**：会与 AfterSales 退款形成等待环，否决；采用短租约 + NOWAIT + fence。

## 3. AC / 验收

| AC | 检查 | 说明 |
|---|---|---|
| AC-L1 锁身份/唯一键 | `refund_ops_lock_test.go` | 显式/空 key、跨 payment、长度边界 |
| AC-L2 所有退款写路径零写 | `refund_ops_lock_refund_test.go` | Refund/RefundOrder/RefundBatch/取消/非生效/legacy |
| AC-L3 批量 all-or-none | `refund_ops_lock_batch_test.go` | 排序、重叠 key、部分失败回滚 |
| AC-L4 租约/fence/过期 | `refund_ops_lock_lease_test.go` | 接管、旧 owner fence 失败、TTL 边界 |
| AC-L5 可重试不丢退款 | 消费者/批次重试测试 | `Unavailable` → 重试；不 ack/park |
| AC-L6 鉴权/审计/metric | admin token + metric 断言 | 未授权/任意 key/续租上限 |
| AC-L7 迁移/回滚/无锁路径 | migration + regression | 可重入、表缺失 fail-closed |

- 本 ADR/Spec 不升级 AC-62/69/71；OPS-TOOL-01 完成后由 Review 判定。
- 未决：0。

## 4. 后果

- 所有退款路径多一次锁行检查；无 ACTIVE 锁时结果不变，延迟略增。
- OPS 工具必须依赖本锁与 fence；OPS-TOOL-01 S3b 在本 change 代码 B 通过后恢复。
- 锁表/续租/force-release 成为资金运维面，需值班/告警 owner。
