# ADR-0033: Refund task permanent-failure manual replay

- Status: accepted (human 2026-12-12 A′: amend ADR-0007 D4 for automatic failure only)
- Date: 2026-12-12
- Deciders: human (approved 2026-12-12); AfterSales/Order ops owners
- Related Spec: specs/0002-payment-settlement-admission/spec.md (AC-61, AC-62, AC-69)
- Integration owner: AfterSales (task owner); Order RefundOpsService (entry)

## 背景

AC-61 要求退款任务永久失败时提供按 `refund_id/after_sale_no/batch_id` 的人工重放入口。
AfterSales 的 `after_sale_refund_tasks` 到 `FAILED_PERMANENT` 后，
`RefundTaskCommandService.ApplyCommand` 只允许 REARM/ABANDON，且
`applyRefundTaskCommand` 对非 PENDING/PROCESSING 返回 `REFUND_OPS_TASK_STATE`
（`internal/services/aftersales/refund_ops_commands.go:105-130`）；Order 的
`refund-ops REARM` 在 `TestRefundOpsADR44NegativeMatrix` 中明确拒绝
`FAILED_PERMANENT`。因此当前没有同任务 replay，运维只能升级/新开退款单，AC-61
无法声称人工入口完整。

## 对 ADR-0007 D4 / AC-62 / AC-69 的修订（人类 2026-12-12 A′）

ADR-0007 D4 “`FAILED_PERMANENT` 拒绝同 task 重放”继续适用于**人工 abandon 产生的**
`FAILED_PERMANENT`。本 ADR 只对**自动永久失败**开放同 task REPLAY：

- 自动永久失败：`after_sales.amount_state='RELEASED'`（`workers.go` 自动失败路径已释放
  pending/额度）；人工 abandon（ADR-0007 §4.1 Step 1）不释放额度，`amount_state` 不为
  `RELEASED`，REPLAY 一律 409、零写。
- REPLAY 必须在同一事务回补 `after_sale_amount_ledger.consumed_cent += effective_amount_cent`
  并把 `after_sales.amount_state` 置回 `CONSUMED`；否则额度长期少计。
- AC-62/69 的 REARM/ABANDON/RELEASE 语义不变；本 ADR 不改变人工 abandon 后“只能新 refund_id”的规则。

## 决策

**新增 RefundOps `REPLAY` action，仅用于 AfterSales 退款任务
`FAILED_PERMANENT → PENDING` 的人工重放；Order 只做授权/审计和签名命令，
AfterSales 是任务行唯一写者；不自动重试、不改 admission/commitment/Payment 事实。**

必须成立的不变量：

1. 只有**普通 AfterSales task**（`after_sale_no == refund_id`，非 `tcc:`/`legacy:`/batch-only）
   且 `status=FAILED_PERMANENT` **且 `after_sales.amount_state='RELEASED'`** 可 REPLAY；
   PENDING/PROCESSING/DONE/REJECTED/人工 abandon（非 RELEASED）一律 409。
   `batch_id` 在 ordinary REPLAY 中必须为空（仅作为 AC-61 的 TCC batch 残余，不提供 batch REPLAY）。
2. REPLAY 走既有 RefundOps `Request → Approve → Execute` 授权三角；action=`REPLAY`；
   reason/ticket/evidence/operator/authorizer 必填；沿用 REFUND_OPS_TOKEN。
3. AfterSales 在单事务中 `status=PENDING, attempts=0, lease_owner='', lease_until=NULL`，
   `consumed_cent += effective_amount_cent`、`amount_state='CONSUMED'`，写
   `refund_ops_task_commands(op_id, refund_id, REPLAY, APPLY)`；RowsAffected=0 → 409。
4. Order REPLAY 不执行 `applyRefundOpsOrderTx`/ORDER_APPLY，也不改 admission/commitment；
   `precheckRefundOpsReplay` 只调用 AfterSales `Precheck` 校验 `status/amount_state`，
   然后签发 REPLAY command；Order 只写 `refund_ops_actions` 审计行。worker 重新执行同一个
   `refund_id`，Payment.Refund 幂等，若已有成功退款则 REPLAY 拒绝（不重复退）。
   `REFUND_ORCHESTRATOR_ENABLED=true` 时 REPLAY 返回 409（Order refund_cases 无
   FAILED_PERMANENT 出边，不能安全重驱）；本批只在 orchestrator 关闭时启用。
5. 审计：Order `refund_ops_actions` + AfterSales command 行 + 结构化日志
   （operator/ticket/reason/before/after/version）。
6. TCC `batch_id` 只作为定位/证据字段，不新增 TCC 重放语义；TCC 退款任务仍按
   AC-62/71 的 release/re-arm 路径，另立。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| `after_sale_refund_tasks.status` | AfterSales | `FAILED_PERMANENT → PENDING`（REPLAY）；worker `PENDING → PROCESSING → DONE/FAILED_PERMANENT` | `DONE`、`FAILED_PERMANENT` |
| `attempts` | AfterSales | REPLAY 置 0；worker +1 | — |
| `lease_owner/lease_until` | AfterSales | REPLAY 清空；worker claim 设置 | — |
| `refund_ops_task_commands` | AfterSales | 追加 REPLAY/APPLY 幂等行 | — |

- 非法迁移：REPLAY 对非 FAILED_PERMANENT/有活跃 lease/已成功退款返回 409；重复
  op_id 返回既有结果（幂等），不同 op_id 重放同一已 PENDING/DONE 任务返回 409。
- 死胡同：`DONE` 不再 REPLAY；`FAILED_PERMANENT` 只能人工 REPLAY 或新开退款单。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 本地提交后崩溃 | 任务已 PENDING，worker 重新 claim | AfterSales worker | 任务行 `refund_id` 唯一；attempts=0 | 集成测试 |
| RPC 成功后崩溃 | Order 重试同 op_id 返回既有命令；不重复 reset | Order/AfterSales | `refund_ops_task_commands(op_id, branch)` | command 测试 |
| 重复/乱序/延迟 | 第二个 REPLAY 看到 PENDING/DONE → 409；旧 worker lease/version 不匹配不改 | AfterSales | 行锁 + status/lease | 并发测试 |
| 取消/确认竞态 | REPLAY 不改 admission/commitment；若退款已成功，Precheck 拒绝 | Order/AfterSales | Payment Refund 幂等 + 成功事实检查 | 负例 |
| 外部重放缺失 | worker 关闭时任务停在 PENDING；operator 确认 worker | ops | 无自动补偿 | runbook |

## 备选与否决

- 扩展 REARM 接受 FAILED_PERMANENT：否决；会改变 AC-69 已验收语义和现有负例。
- 直接 SQL 复位任务：否决；绕过授权/审计/命令幂等。
- 新 `refund_ops` 表/新服务：否决；复用现有 RefundOps/AfterSales command。
- 只让 ops 新开退款单：否决；不满足 AC-61 同任务 replay，且可能重复退款。

## 反模式自省

- 没有把 REPLAY 和 REARM 混成一个 action；authorization/日志/负例独立。
- 状态分支收敛在 `applyRefundTaskCommand` 的 REPLAY 分支和 Order action 校验。
- 不把当前实现当设计：REPLAY 后 worker 仍可能再次失败；ADR 不承诺成功。
- 新增 migration：Order `0030_refund_ops_replay.sql`（`chk_ops_action`/`chk_cmd_action` 加 REPLAY）+
  AfterSales `0017_refund_ops_replay.sql`（`chk_task_action` 加 REPLAY）；无新表/新 RPC。
- 回滚删除 REPLAY action/命令即可，已复位任务保持 PENDING。

## 假设与不确定性

- **假设**：Payment.Refund 按 `refund_id` 幂等；成功后 REPLAY 被 Precheck/成功事实拒绝。
- **不确定**：Order 退款 case 在 `FAILED_PERMANENT` 后的状态是否允许 AfterSales 重跑；
  代码阶段需核对 state guard，否则 REPLAY 会 409（不是重复退款）。
- **不确定**：TCC `batch_id` 退款任务的 replay 语义不在本批；只作为定位字段。
- **假设**：RefundOps 授权三角/REFUND_OPS_TOKEN 沿用现有实现；不新增权限模型。

## 兼容/回滚

- proto 只加 action 字符串值 + `RefundTaskCommandReply.amount_state` 只读字段；不新增 RPC（复用 Request/Execute/ApplyCommand/Precheck）；新增上述两个 CHECK migration。
- 回滚删除 REPLAY 分支/allowlist；已复位任务保持 PENDING；不删除命令/审计行。

## 验证

- AC-61 bullet 2：REPLAY by refund_id/after_sale_no；FAILED_PERMANENT→PENDING。
- AC-62/69 回归：REARM/ABANDON/RELEASE 语义不变；REARM 仍拒绝 FAILED_PERMANENT。
- 负例：PENDING/DONE/active lease/已成功退款/重复 op_id/无授权/非 REFUND_OPS_TOKEN。
- 并发/故障：`-race`、duplicate execute、worker crash/lease。
- 不能证明的 Order case guard 标“不能证明 intent”，不得写“已验证”。

## 后果

- 运维新增一个受控 action，需要 ticket/authorization/worker 开启；不自动退款。
- 监控沿用退款任务失败告警；REPLAY 后任务回到 PENDING，若再次失败仍 FAILED_PERMANENT。
- 后续清理：TCC batch replay、Admin UI、行级审计另立；无 ADR 取代。
