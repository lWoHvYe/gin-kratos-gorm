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
