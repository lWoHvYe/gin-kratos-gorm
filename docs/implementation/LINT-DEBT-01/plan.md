# LINT-DEBT-01 plan（R3；清 lint/vet 静态债）

| 项 | 值 |
|---|---|
| change_id | `LINT-DEBT-01` |
| 级别 / 风险层 | 实现变更 / **R3**（审查者从 R2 升级：diff 触及宪法 12 高危域代码路径；作者接受） |
| base | `ae5e330` |
| 目标 | `make lint`（全量）与 `go vet ./...` 归零，使 CI 的 `make lint-new` 在不改 checkout 深度的前提下可靠通过 |
| 依据 | 人类 2026-11-30：“都修复掉而非浅 clone”；`LINT-BASELINE-01` SCOPED-PASS；CI run `46442008447`（`ae5e330`）在 `Lint (new issues)` 失败；reviewer-lint-debt-01 的 B1/U1 |

## 背景（关键事实，已按 base 复核）

- CI 失败根因：`actions/checkout@v4` 浅克隆导致 `make lint-new BASE_SHA=...` 无法解析 base，把基线命中全部当新增。
- `.golangci-baseline.txt` 的 56 是 **linter 默认上限截断值**（`max-issues-per-linter: 50`、`max-same-issues: 3`）。
- **base `ae5e330` 关闭上限后的真实命中是 210**（errcheck 181 / rowserrcheck 20 / sqlclosecheck 9）；本 change 清到 HEAD 0。
- 更正：初版 plan/evidence 写的 152 是**首批修复后的剩余数**，不是 base 总数；已在 `evidence.md` 记录更正，提交 `d6b9264` message 的“152”同此说明。
- 本 change 不改 checkout 深度（不采用浅 clone workaround）；全量归零后，浅克隆下 `lint-new` 也只能看到 0。

## 变更模型（错误处理/静态检查；无业务状态迁移）

| # | 路径 | 所有者 | 触发 | 后置条件（vs base） | 权威 | AC |
|---|---|---|---|---|---|---|
| M1 | `platform/outbox` claim | Outbox | relay claim | rows 在闭包内关闭后再执行 UPDATE/lease；claim 查询与 lease 结果不变 | outbox lease | — |
| M2 | `inventory` archive / expiry worker | Inventory | 定时/归档 | `rows.Err` 由“未检查”改为：archive **rollback+return**；worker **log+跳过本轮**；成功路径不变 | inventory worker | — |
| M3 | `order` expiry / shortage / legacy / tcc | Order | 定时/补偿 | expiry worker `rows.Err` **log+跳过本轮**；shortage/legacy **return error**；tcc 仅 defer 关闭（scan 错误仍直接返回）；成功路径状态不变 | order worker | — |
| M4 | `pricing` promotion / quote | Pricing | 结算/清理 | settlePromotions `rows.Err` **return 并回滚 tx**；quote 每轮闭包关闭 rows，`rows.Err` **return**；优惠/报价结果不变 | pricing | — |
| M5 | `seckill` reserve / reconcile / expiry / publish | Seckill | 准入/对账 | `releaseQualification` 错误由“忽略”改为 **log**；reconcile/expiry `rows.Err` **log+return**；publish `rows.Err` **log**；成功路径不变 | seckill | — |
| M6 | `fulfillment` delivery | Fulfillment | 自动确认 | `enabledCarrierCodes` 的 `rows.Err` **返回 nil 列表**（函数无 error 返回）；`runAutoConfirmBatch` `rows.Err` **return error**（base 已有）；结果不变 | fulfillment | — |
| M7 | `aftersales` read + tx write | AfterSales | worker/读路径 | `ListLineRefunds`/`disputeItems`（读）与 `releasePendingForAfterSaleTx`（**tx 写路径**）用 named return + defer 传播 **Close 错误**（与 base 等价），`rows.Err` 在写之前检查并 return；worker `rows.Err` **log+跳过本轮**；成功路径/任务状态不变 | after-sales | — |
| M8 | tests / vet | — | 测试/静态 | `ac44_test` 用新构造 proto 代替复制锁值；`go vet` 0 | — | — |

**行为差异（相对 base，仅错误路径）**：①若干路径新增 `rows.Err` 检查（之前未检查/未处理）：按 M2–M7 的 log/skip/return/rollback；②`seckill` 的 `releaseQualification` 失败由静默改为 log；③Close 错误在 M7 三个路径保持返回（不是行为差异）；④happy path 的退款/库存/价格/任务结果与事件/状态不变。无新增/删除状态、事件、迁移；错误分支可达；无死代码。

## 非目标

- 不改 `.github/workflows/go.yml` 的 checkout 深度；不改 lint 门禁语义。
- 不改 AC/业务/迁移；不修 `TestAC12RefundCappedByCapturedRemaining`（另立 `AC12-CAP-01`，R3）。

## AC → 检查

| 检查 | 期望 |
|---|---|
| base `ae5e330` + caps 0 | 210 issues（事实基线） |
| HEAD `make lint`（caps 0） | 0 issues |
| HEAD depth-1 克隆 + `make lint-new BASE_SHA=ae5e330` | 0 issues（不依赖 base 解析） |
| `go vet ./...` / `go build ./...` | 0 |
| `go test -p 1`：platform 全部 + order/aftersales/inventory/payment/catalog/identity/fulfillment/pricing + cmd | PASS（AC12 例外，另 change） |
| base `ae5e330` 单跑 AC12 | 既有失败（证明非本 change 回归） |

## 停止条件

- 任一改动改变业务结果（退款/库存/价格/状态）→ 回退该处。
- `rows.Err` 在 worker 中只记录并跳过本轮（不返回），与既有重试/租约语义一致；若发现会改变语义 → 回退。
- `go vet`/build 失败 → 修到 0。

## 已知限制（owner/expiry）

- `rows.Err` 的新检查在部分 worker 中只 log+跳过本轮（不回传），保持既有重试/租约语义；owner `lead`；2026-12-31。
- 已完成的短查询 rows 在少数函数里 defer 到 return 才关闭；无长事务持有。owner `lead`；2026-12-31。
- 本地 Redis 有 auth，Redis 依赖测试未跑；由 CI 覆盖。owner `lead`；2026-12-31。
- 210 条是 base 真实数；`LINT-BASELINE-01` 的 56 为截断值；152 是首批修复后的剩余数（仅说明，不作基数）。
- **人类书面豁免（2026-12-01）**：LINT-DEBT-01 的 M2–M7 `rows.Err`/`Close` 错误分支不做故障注入负例（`database/sql` 标准库不可注入，自写 driver 不作为本 change 前置）；范围=错误分支，不覆盖 happy path；owner `lead`/expiry 2026-12-31；替代证据=`static.txt`（lint 0/vet 0/build 0）、`shallow.txt`（depth-1 lint-new 0）、`serial.txt`（串行包测试 PASS，AC12 除外）、独立 R3 审查；受影响不变量=无（错误路径 only）。
