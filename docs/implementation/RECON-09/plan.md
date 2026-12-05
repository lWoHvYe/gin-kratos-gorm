# RECON-09 plan（R3 code-only；TCC 超时收口，关闭 D-02）

| 项 | 值 |
|---|---|
| change_id | `RECON-09` |
| 级别 / 风险层 | 实现（R3 code-only；无 proto/迁移/AC；TCC deadline 传播是生产行为修正） |
| base | `1a76ef9`（RECON-08 之后） |
| outcome | Production 默认 TCC 路径也有真实超时证据：`dtm.TCC` 传播 caller deadline；Payment `markPaidTCC` 使用 10s `callCtx`；真实 gRPC 慢 DTM TCC Prepare（12s）→ `DeadlineExceeded`、结算任务可重试 |
| deadline | 2026-12-15（D-02） |
| blockers | 无 |
| done_when | ① DTM TCC 慢 Prepare 真实 gRPC 测试 PASS（250ms 返回）；② Payment TCC 慢 Prepare（12s）测试 PASS（~10s deadline，任务 PENDING/attempts=1）；③ `dtm`/`payment` 全量、`go build`、`vet`、`lint-new` 0；④ 复核者独立复跑 |

## 变更

- `internal/platform/dtm/dtm.go`：`TCC` 在 custom 回调里 `tg.Context = ctx`，Prepare/Submit/Abort 与分支 Try 继承 caller deadline。
- `internal/services/payment/tcc.go`：`markPaidTCC` 把 `callCtx`（10s）传给 `TCC`，不再传外层 ctx（原先实际无 10s 上限）。
- 测试：
  - `dtm_timeout_test.go` 增加 `TestTCCHonoursCallerDeadline`（慢 Prepare 2s / caller 250ms）；
  - `settlement_timeout_test.go` 增加 `TestSettlementTCCTimeoutIsRetryable`（慢 DTM Prepare 12s，Payment TCC 10s deadline；任务 PENDING/attempts=1）。
- D-02：RECON-01..09 覆盖对账实现/Admin/指标告警/outage/NATS chaos/client 级真实延迟（含 TCC 默认路径）；close + KL（网络级 toxiproxy、Order 全链路慢 DTM、分支悬挂）。

## 非目标

- 不做 toxiproxy/chaos-mesh 网络级延迟；不做 Order 全链路慢 DTM saga/分支悬挂。
- 不改 DTM 服务端/配置；不改 proto/AC。

## 已知限制（owner/expiry）

- DTM/Payment 测试是协议级真实 gRPC server（Prepare/Submit 延迟），不是完整 DTM 服务端语义（TimeoutToFail/分支补偿）；owner lead/2026-12-15。
- Payment TCC 测试只覆盖 Prepare 超时，不覆盖 Try 分支部分成功/ambiguous；owner lead/2026-12-15。
- 网络级 toxiproxy/chaos-mesh 未做；owner lead/2026-12-15。

## 人类决定（2026-12-05）

- HUMAN-DECISION：人类选择技术收口 A，接受 client 级真实 gRPC 延迟作为 D-02 关闭证据；网络级 toxiproxy / Order 全链路慢 DTM / TCC Try ambiguous 作为 KL（owner lead/2026-12-15）。

## 审阅（2026-12-05，reviewer-recon-09：FAIL B1）

- B1 [must-fix]：Payment TCC 测试只断言“不能太快”，无上界/错误码；把 `TCC(callCtx)` 回退为 `TCC(ctx)` 仍 PASS 12.2s。已加上界 11s + `last_error` 含 DeadlineExceeded。
- N1：TCC 只覆盖 Prepare 超时；Submit/Abort/Try 由库语义保证、无慢 Try 用例。
- N2：库 `CallBranch` 的 `RegisterBranch` 用 `context.Background()`，分支注册阶段仍无 deadline。
- N3：deadline 后 deferred Abort 使用已过期 ctx，Abort 可能不送达，回滚依赖 DTM 自身超时/补偿。
- N4：payment 包因 12s fake 增至 30s；可考虑 `testing.Short()` 跳过（默认 CI 仍跑）。
- N5：人类决定已在 plan 记录；合入前可再持久化到台账。
- N6：10s 预算从 GetOrder 前起算，正常 TCC 远小于 10s；若 p99 高可拆分预算。
- N7：nil ctx 分支未测；依赖 otel nil 安全。

## D-02 关闭

- 真实 gRPC 延迟（Saga/TCC/Payment direct+TCC）+ NATS chaos + outage 覆盖 D-02 的“超时注入”；KL 见上（网络级、全链路、RegisterBranch/Abort）。
