# LINT-DEBT-01 evidence

| 项 | 值 |
|---|---|
| change_id | `LINT-DEBT-01` |
| 级别 / 风险层 / 阶段 | 实现变更 / **R3**（审查者升级；作者接受）/ 代码 |
| base | `ae5e330` |
| code HEAD | `d6b9264`（基线/证据提交 `dc45a29`；本文件为 B1 更正后的 R3 证据） |
| 依据 | 人类 2026-11-30“都修复掉而非浅 clone”；CI run `46442008447`；reviewer-lint-debt-01 B1/U1 |
| 裁决 | pending（R3 重审） |

## 0. B1 更正（事实基数）

- **base `ae5e330` 关闭上限后的真实命中是 210**：errcheck 181 / rowserrcheck 20 / sqlclosecheck 9（`base-210.txt`，clean worktree，命令见下）。
- 初版 plan/evidence 与提交 `d6b9264` message 写的 **152 是首批修复后的剩余数**，不是 base 总数；此前的“56”是 linter 默认上限（50 errcheck / 3 same）截断值。两者都不再作为基数。
- HEAD 已清到 **0**，与基数无关；B1 的关闭判据是“documented base count = 210 且 HEAD = 0”，已满足。

```text
base: git worktree add --detach /tmp/gk-base210 ae5e330
cmd : golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --config .golangci.yml ./...
out : 210 issues: errcheck 181, rowserrcheck 20, sqlclosecheck 9
```

## 1. 变更内容（与 plan M1–M8 对应）

- errcheck：忽略的 Close 改为显式 `_ =`（Close 无返回值的方法保持 `defer x.Close()`）；其余未检查错误按语义处理。
- rowserrcheck/sqlclosecheck：单次查询用 defer 关闭；循环内查询用闭包/helper，确保查询结束即关闭并检查 `rows.Err`；worker 记录告警并跳过本轮，查询函数返回错误。
- vet：`ac44_test` 用新构造的 `pb.CallbackRequest` 代替复制含锁 proto。
- `.golangci.yml` 关闭输出上限，避免基线再被截断。
- 无业务状态/迁移/AC 变更；`outbox` 的 rows 在闭包内关闭后才继续事务更新。

## 2. 测试范围（绑定 `d6b9264`；`dc45a29` 仅 baseline/docs）

| 命令 | 结果 | 日志 |
|---|---|---|
| `make lint` | **0 issues** | `static.txt` |
| `go vet ./...` | PASS | `static.txt` |
| `go build ./...` | PASS | `static.txt` |
| depth-1 克隆 + `make lint-new BASE_SHA=ae5e330` | **0 / EXIT 0** | `shallow.txt` |
| `go test -p 1` platform 全部 + order/aftersales/inventory/payment/catalog/identity/fulfillment/pricing + cmd | 除 AC12 外 **PASS**（order 335.252s） | `serial.txt` |
| base `ae5e330` 单跑 `TestAC12...` | FAIL（既有） | 见 reviewer 复跑/本文件 §4 |

## 3. 未覆盖范围

- Redis 依赖测试（ai HITL/RAG、seckill Lua）：本地 Redis `NOAUTH`，未跑；CI 的 Redis 无密码，由 CI 覆盖。
- 全量 `go test ./...` 并行：本地共享 schema 冲突；用 `-p 1` 串行替代。
- 完整 `make test-integration`：同上 Redis 限制；受影响包的串行测试已覆盖。
- 真实 GitHub Actions：本地用 depth-1 克隆 + `lint-new` 模拟。
- AC12：另立 `AC12-CAP-01`（R3）。

## 4. 取舍 / 行为差异

- **M7 三条读路径**（`aftersales/refund_lines.go`、`dispute_consumer.go`、`shortage_consumer.go`）不再返回 `rows.Close()` 错误；`rows.Err()` 仍返回迭代错误。这是本 change 唯一的行为差异，已列入 known limitation；不影响退款/任务终态。
- worker 的 `rows.Err` 只告警并跳过本轮，保持既有重试/租约语义。
- 不采用 `fetch-depth: 0`：清债后浅克隆下 `lint-new` 看到 0，门禁语义不变。

## 5. 独立 oracle

- base 210 / HEAD 0 的 golangci-lint 计数；`make lint` 退出码。
- depth-1 克隆下 `make lint-new` 0（不依赖 base 解析）。
- `go vet`/`go build` 退出码；串行测试 PASS/FAIL 列表（测试读 DB 行/状态，不依赖实现自述）。

## 6. 注记去向（reviewer-lint-debt-01 N1–N7）

| # | 去向 |
|---|---|
| N1 停止条件冲突 | **本 change 修**：plan 停止条件已改为“log+跳过”。 |
| N2 Close 错误描述不实 | **本 change 修**：plan/evidence 已改为“三条读路径不再返回 Close 错误”。 |
| N3 串行日志未入库 | **本 change 修**：`serial.txt` 已入库。 |
| N4 baseline 头 vs 任务 head | 已注明：code `d6b9264`，baseline 生成于该 HEAD；docs `dc45a29`。 |
| N5 range 含 `450b99b` | 说明：`450b99b` 是 GOV-AB-BALANCE-01 台账（docs-only），不改变代码。 |
| N6 `LINT-BASELINE-01/plan.md` 不存在 | 更正引用：计划在 `docs/lead/GOV-AB-BALANCE-01/C5-LINT-PLAN.md`。 |
| N7 覆盖缺口 | 见 §3。 |
