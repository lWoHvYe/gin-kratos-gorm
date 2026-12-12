# ADR-0032: Payment settlement task manual replay

- Status: accepted
- Date: 2026-12-12
- Accepted: 2026-12-12 (human)
- Deciders: human (approved 2026-12-12); payments owner
- Related Spec: specs/0002-payment-settlement-admission/spec.md (AC-61, AC-43, AC-47)
- Integration owner: payment service (task owner); Admin BFF (entry)

## 背景

AC-61 要求对永久失败的退款/结算提供按 `payment_no` 的人工重放入口。当前
`payment_settlement_tasks` 在 `releaseSettlementTask` 达到
`settlementMaxAttempt=10` 时写 `FAILED_PERMANENT`（`internal/services/payment/settlement.go:101-124`），
之后没有任何复位路径；worker 只 claim `PENDING/PROCESSING`（`:62-72`），
`cmd/refund-ops` 只处理 Order 的 `refund_id`，不拥有该表。运维只能读库/人工
SQL，缺少 CAS、审计与并发保护。因此需要一条受控、可审计、只能由管理员发起的
`FAILED_PERMANENT → PENDING` 复位，让既有 worker 重新尝试，而不是新增自动重试。

## 决策

**只允许 Admin BFF 按 `payment_no` 发起一次受控复位：`FAILED_PERMANENT → PENDING`，
以 `payment_no + state + version` CAS；Payment 是唯一写者；复位只重新给现有
10 次重试预算，不自动退款、不直接把 Order 置 PAID。**

必须成立的不变量：

1. 只有 `FAILED_PERMANENT` 可复位；`PENDING/PROCESSING/DONE` 一律拒绝。
2. 复位与 worker 的 claim/finish/release 都用 state/version/lease CAS，旧 worker
   不得覆盖复位。
3. 复位不写 `payment_intents`、`refunds`、Order 状态；后续是否 PAID/退款仍由
   既有 worker/TCC/纠错路径决定，ADR 不承诺“无副作用”。
4. 入口只对 Admin 角色开放；operator 由 BFF session 派生，`reason/ticket` 必填。
5. 审计不新增表：结构化日志 + Admin 请求 id + 任务 `last_error` 的
   `manual_replay operator=... ticket=... reason=...` 标记（旧值先保留/截断）。
6. worker 关闭时只复位为 PENDING，不承诺立即处理；operator 必须确认 worker 开启。
7. 新增只读 `GetSettlementTask` RPC + Admin `GET` 路由，返回 state/version/attempts/created_at/last_error；
   replay 的 `expected_version` 由 operator 先读取，避免猜测。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| `payment_settlement_tasks.state` | Payment | `PENDING → PROCESSING`（claim）、`PROCESSING → DONE/FAILED_PERMANENT/PENDING`（finish/release）、`FAILED_PERMANENT → PENDING`（人工 replay） | `DONE`、`FAILED_PERMANENT` |
| `attempts` | Payment | claim 不变；release +1；replay 置 0 | — |
| `version` | Payment | 每次 CAS 写 +1 | — |
| `lease_owner/lease_until` | Payment | claim 设置；finish/release 清空；replay 清空 | — |

- worker claim 读取并携带 `version + lease_owner`；finish/release 以
  `payment_no + state=PROCESSING + lease_owner + version` CAS，RowsAffected=0 不改任何字段。
- Callback 的 `finishSettlementTask` 只以 `state IN (PENDING,PROCESSING)` 条件写 DONE，
  不要求 lease（callback 可能并发）；若任务已 `FAILED_PERMANENT/DONE` 则不改，保留人工 gate。
- `reason/ticket` 各 ≤512 字符；`expected_version` 必须 >0；成功响应返回
  `payment_no/state/version/attempts/last_error`。

- 非法迁移：replay 对非 `FAILED_PERMANENT` 或 version 不符返回 409；worker finish/release
  对已不是自己 lease/version 的行不修改任何字段（RowsAffected=0 视为 stale，不重试）。
- 死胡同：`FAILED_PERMANENT` 只能人工 replay；`DONE` 不再迁移；重复 replay 返回 409，
  由 operator 先查询任务当前 version。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 本地提交后崩溃 | 事务已提交 `PENDING`，worker 下一轮 claim | Payment worker | `payment_no` 主键 + state/version CAS | replay 集成测试 |
| RPC 成功后崩溃 | Admin 重试看到 `PENDING`，409；operator 查询任务状态/version 后决定 | Admin operator | 不做隐式幂等；重复 replay 409 | admin handler 测试 |
| 重复/乱序/延迟 | 旧 worker 的 finish/release 因 lease/version 不匹配被拒；不覆盖 replay | Payment worker | `payment_no+state+lease_owner+version` | worker CAS 测试 |
| 取消/确认竞态 | replay 不改 intent/refund；worker 可能继续 PAID 或既有纠错退款；不保证零副作用 | Payment/Order existing paths | 既有 TCC/CAS；ADR 不新增 | 现有 AC-43/47 测试 |
| 外部重放缺失 | worker 关闭时任务停在 PENDING；operator 看到并确认 worker | ops | 无自动补偿 | docs/ops runbook |

## 备选与否决

- 自动重试到无限：否决；绕过 D-11/人工判断，放大资金错误。
- 新增 `payment_settlement_replays` 表：否决；本批不新增 schema；行级审计另立 `REVIEW-AUDIT-01`。
- 在 `cmd/refund-ops` 处理：否决；它是 Order `refund_id` 语义，不拥有 Payment 任务表。
- Payment 自建 RBAC：否决；沿用内部 gRPC 信任 + Admin BFF 角色门禁，避免第二套权限模型。
- 为什么不用“加锁/加 if/flag 默认 false”局部修补：无法表达 version/lease/审计和重复 replay 的语义，会留下静默覆盖。

## 反模式自省

- 没有把 `FAILED_PERMANENT` 和 `DONE` 揉进一个字段；state 仍是唯一迁移字段。
- 同一路径的状态分支收敛到 `finishSettlementTask`/`releaseSettlementTask` 与 replay 三处，且都带 CAS。
- 不把当前实现当设计：ADR 明确 replay 后 worker 仍可能 PAID/退款，不承诺零副作用。
- 兼容期：RPC/路由是新增；无 flag；回滚删除入口即可，已复位任务保持 PENDING。
- 不留下永久 flag/半成品协议；Admin UI 另立，API 入口先交付。

## 假设与不确定性

- **已 scope-out**：TCC `payment-confirm:<payment_no>` 的 replay 安全性不在本批；TCC 任务与迁移标记的 `legacy-unknown` 历史失败任务被 409 拒绝，另立 change。
  **2026-12-12 ADR-0034 supersedes this for TCC new-gid replay**：`PAY-AC61-TCC-REPLAY` 用新 gid 重放；old gid 不复用，`legacy-unknown` 仍 409。
- **假设**：Payment gRPC 只在内网/服务网格内可达；Payment 不实现角色认证，Admin BFF 是唯一入口。
- **假设**：worker 默认关闭；operator 必须先开启 worker，否则 replay 只复位不执行。
- **假设**：Admin GET 读接口只读、无写；operator 用它取得 `expected_version`；无 UI 时用 curl/runbook。
- **已记录**：`created_at` 仍是 D-11/30 分钟锚点；replay 不重置它，旧任务可能立即触发 D-11 取消/纠错退款；runbook 已警告。
- **不确定**：`last_error VARCHAR(1024)` 的审计标记可能被截断；代码需先保留旧值并截断新标记。
- **残余**：AC-61 的“退款任务永久失败”（`refund_id/after_sale_no/batch_id`）仍由
  `PAY-AC61-RECON-01` 的 owner 跟踪，不在本 ADR/入口内；permit conflict/reservation release
  入口同样另立。

## 兼容/回滚

- proto 只增 RPC/消息；旧客户端不受影响；OpenAPI/TS 同步。
- 新增 migration 0014（仅标记历史 FAILED_PERMANENT 行，不改状态/金额）；回滚删除 Admin 路由/RPC 或停用 worker；已复位任务保持 PENDING，
  自动路径不受影响；不删除任务/订单/退款记录。
- 数据/配置不会回滚：operator 的 reason/ticket 留在日志/`last_error`；不重建历史。

## 验证

- AC-61（`spec.md:325`）的 `payment_no` 人工入口：Admin→Payment→MySQL API 级 E2E（或人类书面豁免）。
- AC-43/AC-47 回归：callback finish 与 worker CAS 不破坏现有结算/纠错路径。
- 状态矩阵：FAILED→PENDING、PENDING/PROCESSING/DONE 拒绝、version 冲突、重复 replay、worker stale、worker 关闭。
- 并发/故障：`-race`、stale worker 覆盖测试、replay 事务崩溃窗口。
- 可观测：结构化日志字段 `ticket/operator/reason/before/after/request_id`；`last_error` 标记。
- 不能证明的 TCC gid 行为标“不能证明 intent”，不得写“已验证”。

## 后果

- 运维新增一个受控入口和 runbook；需要 ticket/值班/worker 开关确认；成本是一次 Admin 请求 + 一次 worker 重试预算。
- 监控沿用 `mall_payment_settlement_failed` 与 `MallPaymentSettlementFailed`；replay 后 gauge 随任务状态下降。
- 后续清理：Admin UI 按钮、行级审计、permit conflict/reservation release 入口另立；无 ADR 取代。
- Supersedes: 无。
