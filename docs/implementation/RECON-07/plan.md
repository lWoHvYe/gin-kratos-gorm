# RECON-07 plan（R2；D-02 真实故障注入收口）

| 项 | 值 |
|---|---|
| change_id | `RECON-07` |
| 级别 / 风险层 | 测试/运维脚本（R2；无生产代码/迁移/契约变更） |
| base | `a0b3d5a`（RECON-06 之后） |
| outcome | 真实 Payment/DTM 进程故障 + NATS 断连注入跑通：Payment 回调 fail-closed 且恢复后重试成功；DTM 停机时下单 fail-closed、无订单行、恢复后成功；NATS 断连 relay 不丢事件 |
| deadline | 2026-12-15（D-02） |
| blockers | 无（UAT `mall-uat` 可用；NATS chaos 用隔离容器） |
| done_when | ① 新脚本 `scripts/fault-payment-dtm-uat.sh` 在 `mall-uat` 通过（带 namespace 守卫与 trap 恢复）；② `scripts/chaos-nats.sh` PASS；③ 证据记录于 `.tmp/review/RECON-07/evidence.md`；④ 复核者检查脚本守卫/断言（UAT 重跑可选） |

## 范围

- 新脚本：`scripts/fault-payment-dtm-uat.sh`
  - Payment outage：place 后 scale payment=0 → mock pay 非 200、订单仍 `PENDING_PAYMENT`；恢复后重试 → `PAID`。
  - DTM outage：scale dtm=0 → place 非 200、订单行数不变；恢复后 place 成功。
  - 仅允许 `mall-uat*`；trap 恢复 payment/dtm；`--max-time` 防挂死。
- NATS：复用 `scripts/chaos-nats.sh`（隔离 MySQL/NATS 容器，停/起 NATS，断言 relay 不丢事件）。
- 证据：脚本输出 + UAT 订单号；不提交 evidence 文件（`.tmp`）。

## 非目标

- 不做网络延迟/latency 注入（无 chaos-mesh/toxiproxy）；用进程 outage 作为更强故障模型。
- 不做 split 专用 fault（`fault-split-uat.sh` 需两组库存；当前 UAT 为单组，未跑）。
- 不改生产代码/配置；不覆盖 RECON-06 之前功能。

## 审阅（2026-12-05，reviewer-recon-07：SCOPED-PASS）

- B1（must-fix-now）：D-02 不能 closed（outage ≠ timeout）→ 已改 partial；关闭判据见上。
- N1：DTM place 成功码是 201，原断言 `!=200` 过宽 → 改为精确 503，并保留订单行数检查。
- N2：`PAID` 是瞬态（约 1s 后 ALLOCATED）→ `wait_paid` 接受 PAID|ALLOCATED；已复跑。
- N3：Payment 失败原接受任意非 200 → 改为精确 503；DTM 同步精确 503。
- N4：restore 原先 `|| true` 吞错、无校验 → 保存原 replicas，恢复后校验 readyReplicas，失败退出非 0。
- N5：读请求补 `--max-time 10/20`。
- N6：NATS chaos 的 stop 时序可能早于 relay 启动（既有脚本）→ follow-up。
- N7：DATA_NS 已加 guard；临时文件改用 `-o /dev/null`；全表计数/并发误报仍 follow-up。

## 已知限制（owner/expiry）

- 注入是“进程不可用”（gRPC Unavailable/503），不是 `DeadlineExceeded` 延迟；延迟超时由 settlement task 重试/租约测试覆盖。owner lead/2026-12-15。
- DTM 停机时 gateway 返回 503 的直接断言依赖当前 DTM 客户端快速失败；若未来改为长超时需调整脚本。
- UAT 数据会新增测试订单；脚本不清理（与既有 fault 脚本一致）。

## D-02 状态（partial，不 closed）

- 已覆盖：§11 对账主体（RECON-01..06）+ Payment/DTM 进程 outage + NATS 断连注入。
- **未覆盖**：D-02 字面的“超时注入”（延迟/`DeadlineExceeded`；下游可能已成功的 ambiguous 结果）。当前 outage 是 fail-fast `Unavailable`（16ms/170ms），不是延迟超时，不能替代。
- 关闭判据：① 用 toxiproxy/chaos-mesh 注入超过调用 deadline 的延迟并断言超时/幂等恢复；或 ② 人类书面批准把 D-02 的“超时注入”改成“进程 outage + NATS 断连”并登记 KL。在此之前 D-02 保持 partial（owner lead/2026-12-15）。
