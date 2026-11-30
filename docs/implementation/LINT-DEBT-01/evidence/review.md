# review — LINT-DEBT-01（R2，代码阶段；风险层升级 R3，停审）

| 项 | 值 |
|---|---|
| change_id | LINT-DEBT-01 |
| 级别 | 实现变更 |
| 阶段 | 代码 |
| 风险层 | R2（作者声明）→ **R3（审查者升级；§3 高危域下限）** |
| base | `ae5e330` |
| head | `dc45a29`（代码 `d6b9264`；`dc45a29` 为 baseline/evidence/docs） |
| 审查者 | `reviewer-lint-debt-01`（独立；未参与写作） |
| 裁决 | **FAIL（R2，1 blocker B1：证据基数 152 不可复现，实测 210）；并判 R2 低于高危域下限，升级 R3 → R2 停审/轮次不计，按 R3 重审** |
| 轮次 | R2 0/2（升级按 §3 重置；不按 R2 计数） |
| 未覆盖 | Redis 依赖测试（NOAUTH）；全量 `go test ./...`；`-race`/故障注入；真实 GitHub Actions；R3 模型/可达性/并发证据 |
| release_status | NOT RELEASE |
| AC 位移 | **无（无 Spec/AC；本 change 无 AC 变更）** |

## review_scope

- 代码：`git diff ae5e330..dc45a29`（95 文件；其中 Go 代码 86 文件，369/283 行；代码提交 `d6b9264`）；重点 `internal/platform/outbox/outbox.go`、`internal/services/{order,inventory,pricing,seckill,aftersales,catalog,payment,fulfillment}`、`cmd/*`；`ac44_test.go` 的 proto 重建。
- 配置/基线：`.golangci.yml`（新增 `issues.max-issues-per-linter: 0` / `max-same-issues: 0`）、`.golangci-baseline.txt`、`.golangci-baseline-counts.txt`；`Makefile:159-164`、`.github/workflows/go.yml`（本 range 未改）。
- 计划/证据：`docs/implementation/LINT-DEBT-01/{plan.md,tasks.md,evidence/evidence.md,evidence/static.txt,evidence/shallow.txt}`；`docs/lead/GOV-AB-BALANCE-01/C5-LINT-PLAN.md`；`docs/implementation/LINT-BASELINE-01/evidence/{review.md,review-round2.md,evidence.md}`。
- 未审：业务 AC/迁移（无 delta）；真实 CI 运行；R3 全模型（未提供）；Redis/`-race`/故障注入。
- 证据准入：`evidence.md` 的【测试范围】【未覆盖范围】【取舍】三节齐备且绑定 code head `d6b9264`，未触发 §5 退回。
- 只读；不改代码/测试/plan/evidence；不提交 git。

## 1. 独立复跑与事实（全部在 `dc45a29` 工作树/其 depth-1 克隆执行）

环境：`PATH=$PWD/.tmp/bin`、仓库内 `.tmp/*` cache、`GOFLAGS=-mod=readonly GOPROXY=off`、`GOSUMDB=off`；`golangci-lint v2.15.0 (go1.27.0)`；`go1.27.1 darwin/amd64`。

| # | 检查 | 结果 |
|---|---|---|
| 1 | `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --config .golangci.yml ./...` | **0 issues，exit 0**（`.tmp/review-lint.log`） |
| 2 | `make lint` | **0 issues**，exit 0 |
| 3 | `go vet ./...` | exit 0 |
| 4 | `go build ./...` | exit 0 |
| 5 | `golangci-lint config verify --config .golangci.yml` | exit 0 |
| 6 | depth-1 克隆 `dc45a29`；`git rev-parse ae5e330` → exit 128（base 不在克隆）；`make lint-new BASE_SHA=ae5e330` | **0 issues，exit 0**（`.tmp/review-shallow.log`） |
| 7 | depth-1 克隆 `ae5e330`；base `48b33a8` 不在克隆；`make lint-new BASE_SHA=48b33a8` | **56 issues（errcheck 50 / rowserrcheck 3 / sqlclosecheck 3），exit 2**；日志有 `can't prepare diff... bad revision '48b33a8'`；同一克隆 `git fetch --unshallow` 后 base 可解析，`make lint-new BASE_SHA=48b33a8` → **0/EXIT 0** —— 复现作者所述 CI 根因与 `--unshallow` 对照（`.tmp/review-shallow-base.log`） |
| 8 | base worktree `ae5e330`（clean）`golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --config .golangci.yml ./...` | **210 issues：errcheck 181 / rowserrcheck 20 / sqlclosecheck 9**（`.tmp/review-base-lint.txt`）—— **不是 152** |
| 9 | `go test -p 1 -count=1`：`./internal/platform/... ./internal/services/{order,aftersales,inventory,payment,catalog,identity,fulfillment,pricing}` | platform 全 ok；order **ok 274.659s**；aftersales **仅 `TestAC12RefundCappedByCapturedRemaining` FAIL**；inventory/payment/catalog/identity/fulfillment/pricing 全 ok（`.tmp/review-tests.log`） |
| 10 | `go test ./cmd/...` | 全 ok（有测试的两个包 PASS） |
| 11 | base `ae5e330` 单跑 AC12 | **FAIL**：`UNAVAILABLE: refund queued for retry: FAILED_PRECONDITION: after-sale refund lines exceed the effective amount`（`.tmp/review-ac12-base.log`）—— base 既有失败成立 |
| 12 | Redis `printf 'PING\r\n' \| nc 127.0.0.1 6379` | `-NOAUTH Authentication required.` —— 作者“本地 Redis 有 requirepass，Redis 依赖测试未跑”的披露成立 |

代码事实核对：

- `.golangci-baseline.txt:1` 现为 `HEAD: d6b9264`、`0 issues`；`.golangci-baseline-counts.txt` 为 `0 errcheck / 0 rowserrcheck / 0 sqlclosecheck` —— 与 HEAD 的 lint 0 一致（不以 56 为基线，HEAD 无隐藏命中）。
- `01b2db1..ae5e330` 只有 `.golangci.yml` 变化、**无 Go 代码 delta**；`221ec80` 的代码与 `ae5e330` 相同。因此 210 不是“选错 base”造成的；在 `ae5e330`/`01b2db1`/`221ec80` 任一代码状态，caps 0 的命中都不可能是 152。
- 默认 caps（50/3/3）下 `ae5e330` 确为 56/50/3/3，作者的“56 是截断值”成立；“真实 152”不成立。

## 2. 问题

### B1（blocker，§8 证据内容与事实不符）基线真实数是 210，不是 152

- 位置：`docs/implementation/LINT-DEBT-01/evidence/evidence.md:15-16`、`plan.md:14`、`plan.md:53`、`tasks.md:3`；提交 `d6b9264` 的 message 也写 “152 findings”。
- 事实：在 `ae5e330` 的 clean worktree 用文档化命令 `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --config .golangci.yml ./...` 得到 **210 issues（181/20/9）**，随后 `git diff 450b99b..d6b9264` 的代码提交把它清到 0。`152（123/15/14）` 在 `ae5e330`、`01b2db1`、`221ec80` 任一相同代码状态、同版本 linter、同配置+flags 下均不可复现；该拆分也不可能来自同一基线（基线 `sqlclosecheck` 总数仅 9，不可能是 14）。
- 影响：plan/tasks/evidence/commit message 的“真实 152 / 清掉全部 152”是事实错误；实际清债量是 210。HEAD 的 0 与门禁结论不受影响，但 §8 把“证据内容与事实不符”列为阻断，且该数字是 plan 的依据/known limitation 的一部分。
- 关闭判据（满足即关闭，不写怎么改）：`evidence.md`/`plan.md`/`tasks.md` 以可复现的 commit+命令给出基线数（210 = errcheck 181 / rowserrcheck 20 / sqlclosecheck 9），并在 evidence 记录对 commit message “152” 的更正；若作者坚持 152，须给出产生 152 的精确 ref/命令/日志（修复前会失败的检查即上述命令，实测 210）。

### U1（升级原因，非缺陷 blocker；§3 风险层下限）R2 不足以覆盖高危域代码路径

本 change 的 diff 改写了宪法 12 高危域的代码路径，且不是“仅改文字”或“test-only”：

- 跨服务/事务：`internal/platform/outbox/outbox.go:194-253`（claimBatch 的 SELECT…FOR UPDATE SKIP LOCKED + lease 写入、提交边界）。
- 库存/数据完整性：`internal/services/inventory/ledger_archive.go:36-96`（ledger 归档 INSERT…SELECT + DELETE）、`internal/services/inventory/worker.go:22-56`（过期预留释放）。
- 订单状态：`internal/services/order/worker.go:27-60`（过期订单取消）、`order/shortage.go:265-283`、`order/legacy_resolution_worker.go:47-60,100-110,229-250`、`order/tcc_*.go`、`order/refund_release.go`。
- 资金：`internal/services/pricing/promotion_repo.go:497-570,638-655`（促销预算结算/释放）、`payment/repo.go:303-370`、`aftersales/workers.go:101-120,332-350`（退款/补货任务）。
- 库存/秒杀：`internal/services/seckill/reserve.go:180-228`、`seckill/expiry.go:39-54`、`seckill/reconcile.go:34-49`、`seckill/publish.go:118-140`。
- 履约：`internal/services/fulfillment/delivery.go:97-114,478-495`（自动确认/承运商）。

其中并非纯机械改动：worker 在 `rows.Err()` 时**跳过本轮批处理**（如 `order/worker.go:45-49`、`inventory/worker.go:45-49`），读路径由“返回部分数据”改为 **fail-closed**（如 `catalog/service.go:953-979,1070-1076`），三处售后读路径由“返回 Close 错误”改为**忽略 Close 错误**（`aftersales/refund_lines.go:205-217`、`dispute_consumer.go:190-202`、`shortage_consumer.go:285-300`）。这些是错误路径行为变化；review-task §3 明确“高危域代码路径被本 change 改动即 R3；‘重构/test-only’不是降层理由”，且仓库先例（`PAY-AC47-01` Order+Payment 代码）为 R3 code-only。

- 影响：按 R2 无法给出 PASS/SCOPED-PASS；R2 停审，作者须按 R3 补：变更+相邻模型表（状态/所有者/触发/迁移/后置条件/权威/AC）、矛盾清单、可达性（`文件:行号`）、HEAD 绑定证据与独立 oracle；高危错误路径还需故障注入/负例（宪法 12/14）。轮次按 §3 重置为 0。
- 说明：本节不是“代码有业务缺陷”的判定；预审未发现改变资金/库存/退款结果、双关闭、或在 rows 未关时复用连接的证据（见 §3）。

## 3. 已核对、未构成 blocker 的项

- **双关闭/连接复用**：`defer` + 完整遍历时 `Rows.Next()` 返回 false 会由 `database/sql` 自动关闭，随后 `tx.ExecContext`/下一查询不会在同一连接上带着未关 rows；`outbox.claimBatch`、`ledger_archive`、`quote_cleanup`、`settlePromotions`、`releasePendingForAfterSaleTx`、`findTccBatchForResume` 均走完整遍历；提前 `return` 由 defer 关闭；未发现 loop 内的裸 `break` 导致 rows 在后续事务操作时仍打开。`Rows.Close` 二次调用幂等。
- **outbox**：`claimBatch` 的 SELECT 闭包在 UPDATE/COMMIT 前结束，租约/提交语义与 base 一致。
- **inventory**：`archiveLedgerOnce` 的 SELECT→归档/删除、`RunExpiry` 的释放列表语义未变；`rows.Err` 失败时跳过本轮，下一 tick 会重读，无永久丢失。
- **order**：过期取消、shortage、legacy resolution 的 `rows.Err` 失败路径为跳过/返回错误，DB 状态仍可下一轮重试；未见状态机新增/删除迁移。
- **pricing**：`settlePromotions` 的 FOR UPDATE + 预算更新仍在同一 tx；`rows.Err` 失败会使 tx 回滚/下一轮重试；`ReleaseExpired` 的批量释放语义未变。
- **seckill**：`reserve.go` 仅把 `releaseQualification` 的错误改为日志；未改补偿调用顺序/次数；expiry/reconcile 的 `rows.Err` 失败为跳过一轮。
- **ac44_test**：`replay := *cb` 改为显式构造 `pb.CallbackRequest`，字段（PaymentNo/Channel/EventId/AmountCent/Status）与 `cb` 一致；`Signature` 在 `cb` 中为空，未遗漏非零字段，测试 oracle 不变。
- **配置/基线**：caps 0 是“取消上限”，不是隐藏；HEAD baseline/counts 0 与实测 0 一致；`make lint-new` 仍用 `--new-from-rev`，零/空 BASE_SHA guard 未变；`make verify` 不含 lint；CI 未加 `continue-on-error`/`|| true`。

## 4. 注记（非阻断；§9 去向）

- **N1（本 change 修，plan 文字）**：`plan.md:47` 停止条件“发现 rows.Err 检查会改变现有 worker 语义 → 只记录告警，不返回”与 `plan.md:23`/`evidence.md:56`“记录告警并跳过本轮”冲突；代码实际是 log + 从闭包返回（跳过本轮，如 `order/worker.go:45-49`、`inventory/worker.go:45-49`、`aftersales/workers.go:112-116,343-347`、`aftersales/responsibility.go:307-312`、`seckill/expiry.go:50-54`、`seckill/reconcile.go:45-49`）。预审判断：跳过不造成永久丢失（下一 tick 重读 DB，无租约/重试计数变化），但 plan 两处文字需统一，并在 R3 模型写明该错误路径的触发/后置条件/重试窗口。
- **N2（本 change 修，plan/evidence 文字）**：`plan.md:51`/`evidence.md:54` 称“Close 错误仍显式忽略（与修复前一致）”；但 `aftersales/refund_lines.go:205-217`、`dispute_consumer.go:190-202`、`shortage_consumer.go:285-300` 在 base 是 `if err := rows.Close(); err != nil { return ... }`，本 change 改为只用 `rows.Err()`，Close 错误不再返回。属读路径错误处理变化（已完整遍历时 Close 错误罕见，且 `rows.Err` 覆盖迭代错误）；需在 R3 模型/known limitation 中如实写明，不能写“与修复前一致”。
- **N3（R3 evidence）**：`evidence.md:26` 的串行测试日志引用 `/tmp/lint-debt-serial.txt`（仓外、会话级）；summary 绑定了 `d6b9264` 且本审查者已独立复跑，但 R3 证据应把原始日志入库并绑 HEAD。
- **N4（本 change 修，label）**：`.golangci-baseline.txt:1`/`.golangci-baseline-counts.txt:1` 写 `HEAD: d6b9264`，而任务 head 是 `dc45a29`；`dc45a29` 只改 baseline/docs，代码相同，故不推翻结果，但需在 R3 evidence 明确“code head d6b9264 / evidence head dc45a29”，或重生成到 `dc45a29`。
- **N5（范围说明）**：`ae5e330..dc45a29` 之间含 `450b99b`（GOV-AB-BALANCE-01 观察 baseline 台账，docs-only、另有 change_id）；LINT-DEBT-01 的代码提交是 `d6b9264`。review 不把 `450b99b` 计入本 change，但 base 取 `450b99b` 可得到更干净的 delta。
- **N6（文档指针）**：任务书提到的 `docs/implementation/LINT-BASELINE-01/plan.md` 不存在；其 plan 实际在 `docs/lead/GOV-AB-BALANCE-01/C5-LINT-PLAN.md`。不影响本次事实核对。
- **N7（覆盖缺口，见 §5）**：Redis 依赖测试未跑（NOAUTH 已实测）；未跑全量 `go test ./...`（共享 schema 冲突，已用 `-p 1` 受影响包替代）；未跑 `-race`/故障注入；未在真实 GitHub Actions 运行。

## 5. 未覆盖范围

- 真实 GitHub Actions（`Lint (new issues)`/`go test`/`-race`）本次未运行；以 depth-1 本地克隆等效验证（#6/#7）。
- Redis 依赖路径（`internal/services/seckill` 的 Lua/reserve、`internal/services/ai` 的 HITL/RAG）：本地 Redis `NOAUTH`，未跑；`seckill` 仅做了静态 diff 审阅。
- 全量 `go test ./...`：共享 schema 会 DROP/CREATE 冲突；已按任务书 `-p 1` 跑受影响包（#9）。`cmd/...` 另跑（#10）。
- `-race`/并发/故障注入：R2 任务书未要求；R3 高危路径需补（尤其 outbox lease、inventory 归档/释放、order 过期取消、pricing 结算、seckill 预留）。
- R3 模型/矛盾清单/可达性/独立 oracle：本 change 未提供；升级后由作者补，审查者按 R3 重审。

## 6. 结论

**R2 FAIL（1 blocker：B1 证据基数 152 不可复现，实测 210）**；并且按 review-task §3，本 change 改写了高危域（资金/库存/订单/履约/跨服务 outbox/状态）代码路径，**R2 低于下限，升级 R3**：R2 停审、轮次按 §3 重置为 0，作者修正 B1 后按 R3 补模型/矛盾/可达性/HEAD 证据与故障注入，再送审。预审未发现改变业务结果、双关闭、rows 未关时复用连接的实际缺陷；HEAD 的 `make lint`/`go vet`/`go build`/depth-1 `make lint-new` 均 0，`TestAC12RefundCappedByCapturedRemaining` 为 base 既有失败（另 `AC12-CAP-01`）。

`release_status: NOT RELEASE`；AC 位移：无。

---

# R3 重审 — LINT-DEBT-01（`4f5c6ac`；R3 1/2，从 0 起算）

| 项 | 值 |
|---|---|
| 风险层 | R3（R2→R3 升级；作者接受） |
| base / head | `ae5e330` / `4f5c6ac`（code `d6b9264`；`4f5c6ac` 为 R2 记录/证据文件） |
| 裁决 | **FAIL（R3，3 blockers B2/B3/B4；B1 关闭）** |
| 轮次 | R3 1/2（升级重置后第 1 轮；R2 不计） |
| release_status | NOT RELEASE |

## R3-0 B1 复核：关闭

- `evidence/base-210.txt` 与审查者在 base `ae5e330` clean worktree 的复跑一致：**210 issues（errcheck 181 / rowserrcheck 20 / sqlclosecheck 9）**；`plan.md:15-16`、`evidence.md:12-22`、`tasks.md:3-5` 已改为 210；HEAD 的 `make lint`/caps 0 = 0。B1 的关闭判据（documented base 210 + HEAD 0 + commit message 更正记录）满足，**B1 关闭**。
- 但 `plan.md:16` / `evidence.md:15` 的“152 是首批修复后的剩余数”没有对应日志/commit/ref；它不再是基数，也不能作为可核事实，仅作说明（N8；R3 证据不得引用为证据）。`base-210.txt` 本身无 HEAD/命令头，真值由 `evidence.md:14-22` 绑定且被审查者复跑匹配；建议在 B2 重绑时一并补头。

## R3-1 HEAD `4f5c6ac` 独立复跑

环境同 R2（仓库内 `.tmp` cache、`GOPROXY=off`、`GOFLAGS=-mod=readonly`；`golangci-lint v2.15.0`；`go1.27.1`）。

| 检查 | 结果 |
|---|---|
| `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --config .golangci.yml ./...` | **0**，exit 0 |
| `make lint` / `go vet ./...` / `go build ./...` | **0 / 0 / 0** |
| depth-1 克隆 `4f5c6ac`（base `ae5e330` 缺失）`make lint-new` | **0 / EXIT 0** |
| `go test -p 1` platform + order/aftersales/inventory/payment/catalog/identity/fulfillment/pricing | order **213.240s ok**；aftersales **仅 AC12 FAIL**；inventory 8.551s / payment 12.802s / catalog 0.396s / identity 0.081s / fulfillment 7.089s / pricing 0.132s 全 ok |
| base `ae5e330` + caps 0 / AC12 | **210（181/20/9）**；AC12 **FAIL**（base 既有） |
| Redis `PING` | `-NOAUTH`（依赖测试未跑，作者披露成立） |

**与作者 `serial.txt` 的差异**：作者日志 `serial.txt:1` 的 HEAD 是 **`450b99b`**（code 提交 `d6b9264` 的父提交），不是 code HEAD；`evidence.md:8,32` 却写“绑定 d6b9264”。该日志的通过/失败集合与本次 `4f5c6ac` 复跑一致（order 时间不同：335.252s vs 213.240s），但绑定不成立（见 B2）。

## R3-2 M1–M8 模型核对

| M | 路径 | 所有者/触发 | 与 base 的后置条件（独立核对） | 状态 |
|---|---|---|---|---|
| M1 | `platform/outbox:194-253` | Outbox / relay claim | 闭包内 rows 关闭后才 UPDATE/lease；claim 结果/lease/commit 与 base 一致；`rows.Err` → tx rollback，不租约 | 一致；无 rows 错误负例 |
| M2 | `inventory/ledger_archive.go:36-96`、`inventory/worker.go:22-56` | Inventory / 归档、定时 | 归档闭包；`rows.Err` → 跳过本轮（base 处理 partial list）；下一 tick 重读；成功路径不变 | 一致；无负例 |
| M3 | `order/worker.go:27-60`、`shortage.go:265-283`、`legacy_resolution_worker.go:47-60,100-110,229-250`、`tcc_*`、`refund_release.go` | Order / 定时、补偿 | worker `rows.Err` → log+跳过；shortage/legacy → 返回错误；无终态写入；下一轮重试 | 一致；无 rows 错误负例 |
| M4 | `pricing/promotion_repo.go:497-570,638-655`、`quote_cleanup.go:36-63` | Pricing / 结算、清理 | `settlePromotions` 的 `rows.Err` → tx 回滚（base 会把 partial list 提交）；`ReleaseExpired` → 处理前返回；无 partial 结果 | 一致；无负例；与 plan“结果不变”不同（见 B4） |
| M5 | `seckill/reserve.go:180-228`、`expiry.go:39-54`、`reconcile.go:34-49`、`publish.go:118-140` | Seckill / 准入、对账 | `releaseQualification` 错误仅 log；expiry/reconcile `rows.Err` → 跳过本轮；下一 tick | 一致；Redis 测试未跑 |
| M6 | `fulfillment/delivery.go:97-114,478-495` | Fulfillment / 自动确认 | 自动确认的 `rows.Err` 在 base 已检查；`enabledCarrierCodes` 的 `rows.Err` → **return nil**（不是“返回错误”），仅错误详情，批次状态不变 | M6 行文不准确（见 B4） |
| M7 | `aftersales/refund_lines.go:205-217`、`dispute_consumer.go:190-202`（读）；`shortage_consumer.go:277-303`（**tx 写**） | AfterSales / worker、读、退款预留 | 两条读路径 + 一条 tx 写路径的 Close 错误不再返回；`rows.Err` 仍返回迭代错误；tx 写路径在 Close 错误后继续 UPDATE，需后置条件证明/人类接受 | 模型称“三条读路径”不实（见 B4） |
| M8 | `payment/ac44_test.go`、vet | — / 测试 | 显式构造 `pb.CallbackRequest` 与原 `*cb` 字段等价（`Signature` 基为空）；vet 0 | 一致 |

**可达性/矛盾/死代码**：

- 错误分支可达：`rows.Err` 非 nil 可由驱动/context 错误触发；`enabledCarrierCodes`、`releaseQualification` 分支可达；未发现不可达的新分支。新增 `defer`/二次 `Close` 是冗余安全网（`Rows.Close` 幂等），不是死代码；`listProductsSQL` 末尾的 `return out, rows.Err()` 与已检查的 Err 重复，但非缺陷。
- **无新增死代码**；happy path 与 base 一致（serial 失败测试 + 本次复跑的通过集合；成功路径的 SQL/状态写入未变）。
- **无双重关闭/连接复用**：完整遍历时 `Rows.Next()` 返回 false 自动关闭；随后 tx/查询不会在同一连接上带未关 rows；提前 return 由 defer 关闭；已核对 `ledger_archive`/`quote_cleanup` 的 `break` 在 rows 闭包之外；`outbox.claimBatch`/`settlePromotions`/`releasePendingForAfterSaleTx` 的 rows 在后续 tx 操作前结束。
- **租约/重试计数器**：outbox lease/attempts/next_attempt_at 未改；worker 的 skip 只延迟一个 tick，DB 状态下一轮重读，无租约/重试计数变化；但相对 base 的“处理 partial list”仍是行为差异（见 B4）。
- **资金/库存/退款结果**：happy path 未见结果变化；错误路径为 fail-closed/no-op+retry；唯一需要额外证明的是 M7 的 tx 写路径在 Close 错误后可能继续 UPDATE（见 B4）。

**矛盾清单**：

1. `plan.md:32` 称“唯一行为差异是 M7 的三条读路径不返回 Close 错误”不实：worker `rows.Err` 跳过、读路径 fail-closed、pricing `rows.Err` 回滚、M6 `enabledCarrierCodes` 返回 nil 也是相对 base 的错误路径差异。
2. `plan.md:29,58` 称“三条读路径”；`shortage_consumer.go:277-303` 是 `*sql.Tx` 写路径（UPDATE `after_sale_line_ledger`）。
3. `plan.md:28` M6 写“rows.Err 返回”；`delivery.go:110-112` 实际 `return nil`（无 error 返回）。
4. `plan.md:24,25,26,27` 的 M2/M3/M4/M5 未写明错误路径相对 base 的“partial vs skip/rollback”后置条件；“成功路径不变”不足以覆盖错误路径。
5. `evidence.md:8,32` 称 serial 绑定 `d6b9264`；`serial.txt:1` HEAD 是 `450b99b`（B2）。
6. `plan.md:16`/`evidence.md:15` 的“152 首批剩余”无日志/ref（N8，非基数）。

## R3-3 R3 证据是否满足宪法 12

- **static/shallow/base-210**：足以证明 lint 0、vet/build 0、depth-1 gate 0、base 210；`static.txt`/`shallow.txt` 绑 code `d6b9264`（`4f5c6ac` 为 docs/evidence，代码相同），可接受。`base-210.txt` 内容与复跑一致；缺自包含头，建议随 B2 补。
- **serial.txt**：绑定不成立（B2）。其内容（order 335.252s、AC12 失败、其余 PASS）与本次 `4f5c6ac` 复跑一致，但日志 HEAD 是 `450b99b`（base 代码），不能证明被测树是 `d6b9264`（86 个 Go 文件 + 测试文件在 `d6b9264` 才提交）。
- **宪法 12（R3）**：没有针对本 change 改动的错误分支（worker 的 `rows.Err` 跳过、M7 的 Close 错误读/写路径、pricing 的 `rows.Err` 回滚、outbox 的 `rows.Err`）的并发/故障注入或等价负例；现有 serial 失败测试是业务失败（legacy ack/payment、relay publish、AC58 fail-closed、fake refund errors），未映射到 M1–M8 的改动分支，不能直接算“等价负例”；也没有人类书面豁免。**B3**。
- **Redis/真实 CI/`-race`**：Redis `NOAUTH` 已披露（任务允许跳过）；真实 CI 用 depth-1 本地等效；`-race`/故障注入未跑（R3 高危路径需要，见 B3）。
- **M7 技术判定**：两条读路径（`refund_lines`、`dispute_consumer`）在完整遍历后忽略 Close 错误**技术可接受**（`Rows.Err` 仍返回迭代错误；Close 后数据已读完）。`shortage_consumer` 的 tx 写路径不能按“读路径”接受：需证明 Close 错误后继续 UPDATE/commit 不会提交 partial/错误结果（或恢复 Close 检查），并把该限制纳入 known limitation（受影响不变量）与人类书面接受。**B4**。

## R3-4 Blockers（关闭判据）

### B2（§5/§8 证据绑定/事实不符）serial.txt 绑的是 `450b99b`，不是 code HEAD
- 位置：`evidence/serial.txt:1`（`HEAD: 450b99b...`）、`evidence.md:8,32,40`（称绑定 `d6b9264`）；code HEAD `d6b9264`，任务 head `4f5c6ac`。
- 关闭判据：在 code HEAD（`d6b9264` 或 `4f5c6ac`）重跑 `go test -p 1 ...` 并把 `serial.txt` 的 HEAD/command/date 绑定到该 HEAD；或提供 diff/hash 证明 `450b99b` 工作树内容等于 `d6b9264`；同时给 `base-210.txt` 补 HEAD/base/command 头。修复前会失败的检查：`serial.txt:1` 与 `evidence.md:8` 的 HEAD 对不上。

### B3（宪法 12，R3 证据）缺改动错误分支的并发/故障注入或等价负例，且无人类书面豁免
- 位置：`evidence.md:34-41,57-61`（证据只列 lint/vet/build/serial/base）；`plan.md:41-48`（AC→检查全是 happy/static）；`evidence.md:43-49`（未覆盖只列 Redis/CI，未列错误分支负例）。
- 关闭判据：对每个改动错误类给出一个可复跑负例并绑 HEAD——至少：worker `rows.Err` 非 nil 时不处理 partial 列表且下一轮重试（order/inventory）；M7 读路径 `rows.Err` 返回错误、写路径 Close 错误不导致 partial commit；outbox claim 的 `rows.Err` 不租约/不提交；或取得人类书面豁免（范围/期限/受影响不变量）。现有失败测试若确能命中上述分支，可映射并说明；仅“happy path PASS”不足。

### B4（R3 模型矛盾/后置条件）M7 读/写分类与“唯一行为差异”不实，错误路径后置条件未写全
- 位置：`plan.md:32`（唯一行为差异）、`plan.md:29,58`（三条读路径）、`plan.md:28`（M6 rows.Err 返回）、`plan.md:24-27`（M2–M5 错误路径）、`shortage_consumer.go:277-303`（tx 写路径）、`delivery.go:110-112`（返回 nil）。
- 关闭判据：修正 M1–M8，使其逐条列出相对 base 的错误路径差异（worker skip、读路径 fail-closed、pricing rollback、M6 nil、M7 Close 错误）及后置条件/所有者/权威/受影响不变量；把 M7 明确为“两条读路径 + 一条 tx 写路径”，写路径给出“不 partial commit”的证明或负例 + 人类书面接受（或恢复 Close 检查），known limitation 同步；删除“唯一行为差异”表述。修复前会失败的检查：plan 文本与 `shortage_consumer.go`/`delivery.go` 的实际返回/写路径对不上。

## R3-5 结论

**FAIL（R3 1/2；B2/B3/B4；B1 关闭）**。B1 已按 210 更正并复核；HEAD `4f5c6ac` 的 lint/vet/build/depth-1 gate 全 0，`go test -p 1` 仅 base 既有 AC12 失败；预审未发现 happy path 的资金/库存/退款结果变化、双关闭、rows 未关复用连接或租约/重试计数器变化。剩余是 R3 证据与模型：serial 绑定（B2）、错误分支负例/豁免（B3）、M7 写路径与模型矛盾（B4）。未覆盖：Redis 依赖测试、真实 CI、`-race`/故障注入、M7 人类接受。`release_status: NOT RELEASE`；AC 位移：无。

---

# R3 第 2 轮 — LINT-DEBT-01（`6cd48c8`；R3 2/2）

| 项 | 值 |
|---|---|
| 风险层 | R3 |
| base / head | `ae5e330` / `6cd48c8`（代码/模型 `4e29bfd`；`6cd48c8` 为豁免/证据 docs） |
| 裁决 | **FAIL（R3 2/2；1 residual blocker B2；B3/B4 关闭）** |
| 轮次 | R3 2/2 |
| release_status | NOT RELEASE |

## R3-2-0 本轮核对范围

- 本轮代码只看 `4f5c6ac..4e29bfd`（3 个 aftersales 文件 + plan）；`4e29bfd..6cd48c8` 为 evidence/waiver docs。
- 复跑：`make lint`、`go vet`、`go build`、depth-1 `make lint-new`；`go test -p 1` platform + order/aftersales/inventory/payment/catalog/identity/fulfillment/pricing；base 210/AC12 对照；Redis `NOAUTH`。

## R3-2-1 B2（HEAD 绑定）：部分关闭（serial/base 已修；static/shallow 仍 stale）

- **已修**：`evidence/serial.txt:1` 现为 `HEAD: 4e29bfd...`，date `2026-12-01T00:01:20`，cmd 含 platform/order/.../cmd；order 211.388s，aftersales 仅 AC12，其余 PASS；与本次 `6cd48c8` 复跑一致（order 334.611s，同一 PASS/FAIL 集合）。`base-210.txt:1-4` 已有 `# base/# worktree/# command/# result`（210，181/20/9）。
- **未修（residual B2）**：`static.txt:1` 与 `shallow.txt:1` 仍是 `HEAD: d6b9264`（round-2 code `4e29bfd` 之前）；`evidence.md:32` 的节标题仍写“绑定 `d6b9264`”，而 `evidence.md:8` 与本轮 table 行写 code HEAD `4e29bfd`。即 lint/vet/build/depth-1 gate 的**作者证据**没有覆盖 round-2 代码。
- 本审查者在 `6cd48c8` 独立复跑 static 全 **0**、depth-1 gate **0**（见下），事实层面成立；但 `static.txt`/`shallow.txt` 未按“证据绑定当前 HEAD”重绑，属 §5/§8 证据绑定缺口。
- 关闭判据：在 code HEAD `4e29bfd`（或 `6cd48c8`）重跑 `make lint`/`go vet ./...`/`go build ./...`/depth-1 `make lint-new`，更新 `static.txt`/`shallow.txt` 的 HEAD/command/date，并把 `evidence.md:32` 的“绑定 d6b9264”改为 code HEAD；若人类明确接受本审查者 `6cd48c8` 的独立复跑替代作者 static 绑定，可把该 residual 降为注记（N9）。

## R3-2-2 B3（人类的错误分支豁免）：关闭

- `plan.md` §已知限制与 `evidence.md` §6 记录了 **2026-12-01 人类书面豁免**：M2–M7 `rows.Err`/`Close` 错误分支不做故障注入负例；范围=错误分支（不覆盖 happy path）；owner `lead`/expiry 2026-12-31；替代证据 static/shallow/serial/独立 R3；受影响不变量=无（错误路径 only）。按宪法 12，这是人类书面豁免，本审查接受。
- M1（`platform/outbox` claim）不在豁免文字内，但 `serial.txt` 的 `internal/platform/outbox` PASS 含 `TestClaimLeasesRowsAndSkipsLeased` / `TestClaimBatchLeasesBeyondWorstCaseBatch`：两者调用 `claimBatch`，覆盖“rows 读完/关闭后再 UPDATE lease”的并发/租约路径；M1 的 `rows.Err` 分支为 tx rollback 的普通错误返回。按“并发/故障注入或等价负例”的“并发”分支，M1 由既有 outbox 并发测试覆盖，不需要 waiver 扩展。
- 注意：豁免的“替代证据=static.txt/shallow.txt”目前仍是 d6b9264（residual B2）；本审查者 `6cd48c8` 独立复跑 0 可作替代 oracle，但作者证据仍需重绑。

## R3-2-3 B4（模型/后置条件）：关闭

- `4e29bfd` 的 M7 修复与 base 等价：
  - `disputeItems`（`dispute_consumer.go:181-218`）：named return + defer；`rows.Err` 在构建 items 前返回；Close 错误时 `items=nil, err=cerr`（base 返回 `nil, err`）。
  - `ListLineRefunds`（`refund_lines.go:180-235`）：Close 错误时 `reply=nil, err=apperr.Internal("close line refund ledger rows")`（base 同）。
  - `releasePendingForAfterSaleTx`（`shortage_consumer.go:278-317`）：tx 写路径；`rows.Err` 在任何 UPDATE 前 return；Close 错误经 defer 返回；所有调用方（`service.go:458`、`workers.go:548,840,961`）检查错误并 rollback/不 commit——`releaseRefundTask` 为 void，但 defer `tx.Rollback()` 覆盖，未发现 partial commit。
- M6 已改为“`enabledCarrierCodes` 返回 nil 列表；`runAutoConfirmBatch` 返回 error（base 已有）”；M2–M5 已逐条写出 `rows.Err` 的 log/skip/return/rollback；删除“唯一行为差异”，改为 ① rows.Err 新增检查 ② seckill releaseQualification log ③ M7 Close 与 base 等价 ④ happy path 不变。与 `4e29bfd` 代码一致。
- 备注（N10）：若 `rows.Err` 与 `Close` 同时非 nil，新代码返回 `rows.Err` 错误（defer 只在 `err==nil` 时覆盖），base 先检查 Close 会返回 Close 错误；两者都是错误返回、调用方行为（不 commit/rollback）相同，不构成业务差异。

## R3-2-4 复跑（`6cd48c8`）

| 检查 | 结果 |
|---|---|
| `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0` / `make lint` | **0 / 0** |
| `go vet ./...` / `go build ./...` | **0 / 0** |
| depth-1 克隆 `6cd48c8`（base `ae5e330` 缺失）`make lint-new` | **0 / EXIT 0** |
| `go test -p 1` platform + order/aftersales/inventory/payment/catalog/identity/fulfillment/pricing | order **334.611s ok**；aftersales **仅 AC12 FAIL**；inventory 8.393s / payment 12.895s / catalog 0.372s / identity 0.080s / fulfillment 7.685s / pricing 0.166s 全 ok |
| base `ae5e330` + caps 0 / AC12 | **210（181/20/9）**；AC12 **FAIL**（既有） |
| Redis `PING` | `-NOAUTH`（依赖测试未跑，披露成立） |

M7 恢复后未发现回归：order/aftersales 全包仅 base 既有 AC12；读路径 Close 错误返回的调用方（dispute consumer/BFF）在错误时不再使用部分结果；tx 写路径的 Close 错误在 commit 前被调用方捕获并 rollback。

## R3-2-5 注记与未覆盖

- **N8（说明）**：`plan.md:16`/`evidence.md:15` 的“152 首批剩余”仍无日志/ref；仅说明，不作基数/证据。
- **N9（本 change 修，证据绑定）**：`static.txt`/`shallow.txt` 仍 d6b9264；`evidence.md:32` 标题 stale（同 B2 residual）。
- **N10（说明）**：M7 双错误 precedence；非业务差异。
- **未覆盖**：Redis 依赖（seckill/ai，NOAUTH）、真实 GitHub Actions、`-race`、人类豁免明确的错误分支故障注入（已书面豁免）、M1 rows.Err 注入（由并发测试覆盖）。AC12 属 `AC12-CAP-01`。

## R3-2-6 结论

**FAIL（R3 2/2；1 residual B2）**：B3、B4 关闭；B2 的 serial/base 部分已修，`static.txt`/`shallow.txt` 未随 round-2 code `4e29bfd` 重绑（审查者 `6cd48c8` 独立复跑均 0，事实成立但作者证据未绑 HEAD）。若人类接受审查者独立复跑替代作者 static 绑定，可将 B2 降为 N9 并转 PASS/SCOPED-PASS；否则需重绑静态证据后由人类按 §2.4/§6 处理（同一 HEAD-binding 根因第 2 次未关闭，不宜第三轮局部补丁）。`release_status: NOT RELEASE`；AC 位移：无。

---

# R3 2/2 最终裁决 — PASS（`282c2ed`/`31386a1` docs；code `4e29bfd`；B2 以 N9 关闭）

| 项 | 值 |
|---|---|
| 风险层 | R3 |
| base / head | `ae5e330` / `282c2ed`（code `4e29bfd`；`31386a1` 重绑 static/shallow；`282c2ed` 台账 docs） |
| 裁决 | **PASS（R3 2/2；0 blocker）** |
| 轮次 | R3 2/2 |
| release_status | NOT RELEASE |
| AC 位移 | 无（无 Spec/AC） |

## 最终-0 人类裁决 / B2 关闭（N9）

- 人类 2026-12-01 按 2-FAIL 规则裁决：**接受审查者在 `6cd48c8` 的独立复跑替代作者 static/shallow 绑定**，不新开第三轮；B2 residual 记为 **N9（人类接受独立复跑替代绑定）**，关闭。
- 作者 `31386a1` 已把 `static.txt`/`shallow.txt` 在 `6cd48c8` 重跑重绑（`static.txt:1`/`shallow.txt:1` = `HEAD: 6cd48c8`；`make lint` 0、vet 0、build 0；depth-1 `lint-new` 0/EXIT 0），并修正 `evidence.md:32` 标题为“绑定 `6cd48c8`；代码 `4e29bfd`；round-2 code 之后的 static/shallow 已重绑”。`6cd48c8..31386a1` 与 `31386a1..282c2ed` 均 **无 Go 代码 delta**（`git diff --name-only ... | grep '\.go$'` 空；282c2ed 仅台账 docs）。
- N9 保留为说明：原 static/shallow 曾停留 d6b9264；人类接受审查者 `6cd48c8` 独立复跑作为 B2 关闭依据；作者随后重绑，证据链闭合。

## 最终-1 B1/B2/B3/B4 关闭

- **B1 关闭**：base `ae5e330` + caps 0 = **210（181/20/9）**，`base-210.txt` 有 `# base/# worktree/# command/# result`；HEAD 0；152 仅作“首批剩余”说明（N8，不作基数/证据）。
- **B2 关闭（N9）**：serial `4e29bfd`；base-210 头；static/shallow 重绑 `6cd48c8`；evidence.md:32 修正；审查者独立复跑 0。
- **B3 关闭**：2026-12-01 人类书面豁免 M2–M7 `rows.Err`/`Close` 错误分支不做故障注入负例（范围/owner/expiry/替代证据/受影响不变量齐全）；M1 outbox claim 由 `TestClaimLeasesRowsAndSkipsLeased`/`TestClaimBatchLeasesBeyondWorstCaseBatch` 并发/租约测试覆盖。
- **B4 关闭**：`4e29bfd` 恢复 M7 两条读路径 + `releasePendingForAfterSaleTx` tx 写路径 Close 错误返回（named return + defer）；`rows.Err` 在写前 return；调用方 `service.go:458`/`workers.go:548,840,961` 检查错误并 rollback/不 commit（`releaseRefundTask` 的 void 路径由 defer rollback 覆盖），未发现 partial commit；M6 `enabledCarrierCodes` 返回 nil、`runAutoConfirmBatch` 返回 error（base 已有）；M2–M5 后置条件写全；删除“唯一行为差异”。

## 最终-2 模型一致性（R3 DoD）

- M1–M8 的所有者/触发/后置条件/权威与代码一致：M1 outbox claim；M2 inventory archive/worker；M3 order expiry/shortage/legacy/tcc；M4 pricing promotion/quote；M5 seckill reserve/reconcile/expiry/publish；M6 fulfillment；M7 aftersales read + tx write；M8 tests/vet。
- 无新增/删除状态、事件、迁移；happy path 的退款/库存/价格/任务结果不变；错误路径为 log/skip/return/rollback（M2–M7）且 rows.Err 在写前检查；未发现双重关闭、rows 未关时复用连接、租约/重试计数器改变；M7 Close 与 base 等价（N10 双错误 precedence 仅为错误返回差异，调用方不 commit/rollback）。
- 高危错误分支的负例由人类书面豁免（B3）+ M1 并发测试覆盖；无未决 blocker。

## 最终-3 复跑 / 证据绑定

- `6cd48c8` 复跑：`make lint` **0**、`go vet ./...` **0**、`go build ./...` **0**、depth-1 `make lint-new` **0/EXIT 0**；`go test -p 1` order **334.611s ok**、aftersales 仅 AC12 FAIL、inventory 8.393s/payment 12.895s/catalog 0.372s/identity 0.080s/fulfillment 7.685s/pricing 0.166s 全 ok；base 210/AC12 base FAIL；Redis `-NOAUTH`。
- 作者 `serial.txt` HEAD `4e29bfd`（order 211.388s；aftersales 仅 AC12；其余 PASS）与本复跑 PASS/FAIL 集合一致；`static.txt`/`shallow.txt` 重绑 `6cd48c8`；`31386a1`/`282c2ed` docs-only，代码 `4e29bfd` 未变。

## 最终-4 未覆盖（列出，非 blocker）

- **Redis 依赖测试**（seckill Lua/reserve、ai HITL/RAG）：本地 `NOAUTH`，未跑；作者披露，任务允许跳过；CI 覆盖。
- **真实 GitHub Actions**：未实跑；用 depth-1 克隆 + `make lint-new` 等效。
- **`-race`**：未跑；R3 高危错误分支的故障注入已由人类书面豁免，M1 有 outbox 并发测试；AC12 属 `AC12-CAP-01`。
- N8：“152 首批剩余”无日志/ref，仅说明；N9：人类接受独立复跑替代作者 static/shallow 绑定；N10：M7 双错误 precedence 说明。

## 最终-5 结论

**PASS（R3 2/2；0 blocker）**：B1/B2/B3/B4 全部关闭；变更/相邻模型自洽（M1–M8），HEAD 绑定证据（serial `4e29bfd`、static/shallow `6cd48c8`、base 210、审查者独立复跑）与人类书面豁免（B3）、人类 2-FAIL 裁决（B2/N9）齐备；未覆盖仅限 Redis/真实 CI/`-race`（已列，非 blocker）。`release_status: NOT RELEASE`（Release 仅人类）；AC 位移：无。
