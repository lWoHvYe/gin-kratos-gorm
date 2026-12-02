# ADR-0016 — Payment 退款运维锁（PAY-OPS-LOCK-01）

| 项 | 值 |
|---|---|
| Status | **Proposed（待 R3 契约审查 + 人类批准）** |
| Change ID | `PAY-OPS-LOCK-01` |
| Tier | L2（资金/跨服务并发/权限） |
| Base | `e2c9eaf`（OPS-TOOL-01 amendment 0.5.1 后；OPS-TOOL-01 S3b 暂停） |
| Human decisions | 2026-12-02：为关闭 OPS-TOOL-01 的 W4 竞态，拆出本 change，在 Payment 侧加退款运维锁 |
| 关联 | ADR-0015 §11（durable command）；SPEC-0002 AC-62/69/71；Payment `Refund`；OPS-TOOL-01 依赖本锁 |

## 0. 问题

OPS-TOOL-01 的 re-arm/abandon 与 Payment 退款执行可能并发：Order 完成 CAS 后、AfterSales 前，Payment 仍可能成功退款；仅靠 Order 侧重读无法消除窗口（ADR-0015 amendment 0.5 的 B2）。本 change 用 Payment 侧租约锁把“运维动作”与“退款成功”串行化。

## 1. 决策

新增 Payment 表（`migrations/payment/0013_refund_ops_locks.sql`）：
```sql
CREATE TABLE refund_ops_locks (
  lock_key VARCHAR(160) NOT NULL PRIMARY KEY,   -- refund_id / pay:<payment_no>:<reason>
  order_no VARCHAR(64) NOT NULL,
  group_no VARCHAR(64) NOT NULL DEFAULT '',
  payment_no VARCHAR(128) NOT NULL DEFAULT '',
  op_id VARCHAR(64) NOT NULL,
  state VARCHAR(16) NOT NULL,                   -- ACTIVE|RELEASED
  lease_until DATETIME(3) NOT NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  CONSTRAINT chk_ops_lock_state CHECK (state IN ('ACTIVE','RELEASED'))
);
```
- Payment admin RPC（内部）：
  - `AcquireRefundOpsLock(op_id, lock_key, order_no, group_no, payment_no, ttl≤5m)`：`INSERT ... ON DUPLICATE KEY` 仅当不存在或 `state=RELEASED` 或 `lease_until < NOW(3)` 时接管；CAS `version`；成功返回 lease。
  - `RenewRefundOpsLock(op_id, lock_key, ttl)`：仅 owner/未过期。
  - `ReleaseRefundOpsLock(op_id, lock_key)`：CAS owner；置 RELEASED。
- Payment `Refund`（以及任何会写 `refunds` 的路径，含 `RefundOrder`/批退款）在同一 Payment tx 内：
  - `SELECT ... FOR UPDATE` 对应 `lock_key`；
  - 若 `state=ACTIVE AND lease_until >= NOW(3)` → 返回稳定 `REFUND_OPS_LOCKED`（Conflict），零退款写；
  - 否则继续原逻辑。
- `lock_key` 生成与 `refund` 幂等键一致：Order/Aftersales 传入的 `refund_id`（如 `pay:<payment_no>:<reason>`、`after_sale_no`、`tcc:<payment_no>:<group_no>`）；Payment 负责规范化。
- OPS-TOOL-01 command worker：**先 Acquire** → Order CAS → AfterSales Apply → **Release**；Renew 在长步骤前；Acquire 失败/超时 → command `PENDING/backoff` 或 `UNKNOWN`（按失败类型）。
- 锁顺序固定：Payment lock → Order tx → AfterSales；Payment Refund 只检查/持有自身锁，不反向取 Order 锁，避免死锁。
- 过期锁：`lease_until < NOW(3)` 可被新 op 接管；旧 owner 的 Renew/Release CAS 失败；告警。

## 2. 状态与失败

- Acquire 成功是执行 OPS command 的前置；未持锁不得改 Order/AfterSales。
- Payment 退款在锁 ACTIVE 时拒绝；运维锁 RELEASED/过期后恢复正常。
- 锁丢失/过期：worker 停止后续步骤，置 `UNKNOWN`，不自动补偿；新 op 需重新 Acquire。
- 不改变 refund 金额/幂等/状态机；仅增加互斥。
- 锁表只追加/状态更新，不删除；审计保留。

## 3. 迁移/回滚

- 只新增 Payment 表；无既有列变更；迁移 0013。
- 回滚：停用 Acquire（OPS-TOOL-01 暂停），Payment 行为恢复；保留锁表与行。
- 不影响未使用 OPS 的退款路径（无 ACTIVE 锁时 SELECT 0 行）。

## 4. AC / 验收

| AC | 验收 |
|---|---|
| AC-62/69/71 | OPS-TOOL-01 的 re-arm/abandon 在锁内执行；Payment 退款被 `REFUND_OPS_LOCKED` 拒绝；锁释放后可退 |
| 并发 | 两 op 同时 Acquire 同一 key：仅一个成功；Payment 退款与 Acquire 竞争：二者互斥 |
| 过期 | 过期锁可接管；旧 owner Renew/Release 失败 |
| 负例 | 无锁/释放后退款正常；锁 ACTIVE 退款零写；Acquire 冲突零写 |

- 本 ADR 不升级任何 AC；实现后由独立 Review 判定。
- OPS-TOOL-01 S3b 依赖本 change 的 RPC/表；本 change 通过后才恢复。

## 5. 安全/权限

- Admin RPC 仅内部网络；调用方为 OPS-TOOL-01 的 Order worker（服务身份）。
- 锁不携带金额/PII；op_id 审计。
- `REFUND_OPS_LOCKED` 纳入错误码/可观测；不得用日志替代。

## 6. 未决

0。
