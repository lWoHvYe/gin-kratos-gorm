# RECON-08 plan（R3 code-only；真实延迟/超时注入，关闭 D-02）

| 项 | 值 |
|---|---|
| change_id | `RECON-08` |
| 级别 / 风险层 | 实现（R3 code-only；无 proto/迁移/AC 变更；DTM 客户端 deadline 传播是行为修正） |
| base | `473b1bf`（RECON-07 之后） |
| outcome | 真实延迟注入补上 D-02 的“超时”缺口：Payment→Order `MarkPaid` 延迟超过 3s deadline → 失败但结算任务可重试/恢复后 DONE；DTM `Submit` 慢于 caller deadline → `DeadlineExceeded`（不再等 `context.Background()`） |
| deadline | 2026-12-15（D-02） |
| blockers | 无 |
| done_when | ① Payment 超时测试在真实 gRPC server（延迟 5s）上 PASS，断言任务 PENDING/attempts=1/恢复 DONE；② DTM 慢 Submit 测试在真实 gRPC server（2s）上 PASS，断言 `DeadlineExceeded` 且 <1s 返回；③ `go build`/`dtm`+`payment` tests/`lint-new` 0；④ 复核者独立复跑 |

## 变更

- `internal/platform/dtm/dtm.go`：`Saga(ctx, gid)` 把 `ctx` 写入 `s.Saga.Context`，使 Submit/查询传播 caller deadline；原先固定 `context.Background()`，慢 DTM 会越过调用方 deadline。
- `internal/platform/dtm/dtm_timeout_test.go`：真实 `dtmgimp.Dtm/Submit` gRPC server 延迟 2s；caller ctx 250ms → `codes.DeadlineExceeded`，返回耗时 <1s。
- `internal/services/payment/settlement_timeout_test.go`：真实 OrderService gRPC server，`MarkPaid` 延迟 5s（> `orderCallTimeout` 3s）；`runSettlementOnce` 失败、任务 `PENDING/attempts=1`；恢复后重跑 `DONE`，MarkPaid ≥2 次。
- 证据：NATS chaos（RECON-07 已跑）；本 change 只补 Payment/DTM 延迟；`.tmp/review/RECON-08/evidence.md`。

## 非目标

- 不做 Order 全链路慢 DTM saga 的 E2E（client 级真实 gRPC 已覆盖 Submit/deadline；Order 流程需外部 pricing/inventory）。
- 不做 toxiproxy/chaos-mesh 网络延迟；不做 DTM branch 级悬挂。
- 不改 DTM 服务端/配置（`TimeoutToFail` 仍 30）。

## 已知限制（owner/expiry）

- DTM 测试验证 client↔DTM deadline 传播，不验证 Order saga 分支补偿；owner lead/2026-12-15。
- Payment 测试验证 Payment→Order 调用超时与任务重试，不验证回调响应丢失（ambiguous）场景；owner lead/2026-12-15。
- 延迟测试固定 2s/5s + 250ms/3s 窗口，CI 机器极慢时可能需放宽；当前通过。

## 审阅（2026-12-05，reviewer-recon-08：SCOPED-PASS，0 code blocker）

- R3 成立；code-only 可接受（无 proto/迁移/AC，回滚 revert），但 `dtm.Saga` 是生产行为修正，人类合入时需知情。
- 反证已独立复现：去掉 ctx 传播 → DTM 测试失败；`orderCallTimeout=10s` → Payment 测试失败。
- N1：D-02 不能由本 B 自动 closed；需人类书面接受“client 级真实 gRPC 延迟”范围重定义，否则保持 partial。
- N2：`dtm.TCC` 未传播 ctx（生产 `PAYMENT_TCC_ENABLED` 默认 true）→ TCC 路径仍无 caller deadline。
- N3：Payment 超时测试走 `markPaidDirect` fallback，不是生产默认 TCC 路径。
- N4：`architecture-baseline.md` 下单 Saga 描述未提 caller ctx；plan 缺显式 follow_ups 段。
- N5：DTM 测试是协议级 fake，不验证 DTM 服务端 TimeoutToFail/分支；Payment fake MarkPaid 非幂等。
- N6：注释“Submit/query”仅 Submit；nil ctx 分支未测；时间窗口固定。

## D-02 状态（partial，待人类裁决）

- 已覆盖：对账实现/Admin/指标告警（RECON-01..06）、Payment/DTM outage + NATS chaos（RECON-07）、client 级真实延迟（DTM Saga Submit 2s/250ms、Payment→Order MarkPaid 5s/3s）。
- 仍缺：Payment 生产默认 TCC 路径、Order 全链路慢 DTM/分支悬挂、网络级 toxiproxy/chaos-mesh；或人类书面接受 client 级重定义。
- 关闭判据：人类书面接受上述范围（则 register closed + TCC 等作 KL/follow-up），或补 TCC/网络级注入。
