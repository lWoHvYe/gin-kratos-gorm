# BUILD-INTEGRATION-TEST-01 — 独立 R2 审查（round 1）

| 项 | 值 |
|---|---|
| change_id | `BUILD-INTEGRATION-TEST-01` |
| 级别 / 阶段 | 实现变更（构建/Makefile；无生产代码）/ **代码** |
| 风险层 | **R2**（作者声明；审查者未升级；Plan → Implement） |
| 任务书 base..head | `2cd5ea5..a682e89` |
| 审查时工作树 HEAD | `2458b0e`（a682e89 之后仅 docs；`git diff a682e89..2458b0e -- Makefile` 为空，故实际核验的 Makefile 状态 = `a682e89`） |
| 审查者 | `reviewer-build-integration-01`（独立 subagent；未参与写作；除本报告与台账该条外未改文件） |
| 裁决 | **PASS（R2 1/1；0 blocker；非阻断注记 N1–N7）** |
| 未决澄清题 | 0 |
| release_status | **NOT RELEASE**；本裁决不批准合入 |

## 0. 裁决摘要

五项核验全部满足：范围只有 `Makefile` + `docs/**`；新步骤遵守 `scripts/test-dsn.sh` 约定且不重复/破坏既有步骤；缺 DSN 前置检查仍生效；按任务书命令独立复跑 **1/1 PASS**；plan/evidence 的已知限制诚实（只接线、未跑完整 `test-integration`、未声称 CI 已接）；`Makefile` diff 只有 1 个 hunk。无 blocker。

未跑完整 `make test-integration`（不在本 change 的变更切片内；作者 evidence 已如实声明），因此本裁决只声明“新增步骤可执行 + 接线正确”，不声称整目标通过。

## 1. 审查方法与独立事实

- 先独立读宪法 v4.1.0、`AGENTS.md` v4.2.0、`.specify/memory/review-task.md` v1.4.0、`docs/development.md` §3/§7，
  再读作者 plan/tasks/evidence；作者自述只作输入，不作证据。
- 环境：本机 MySQL 8 可用（`127.0.0.1:3306`，root/root）；NATS/Redis 端口也在（未用于本次复跑）。
- 复跑使用与 Makefile 新步骤一致的命令（`-race`、`-count=1`），并额外核验了 Makefile 的实际展开：

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true' \
  sh -c 'TEST_MYSQL_DSN="$(./scripts/test-dsn.sh "$TEST_MYSQL_DSN" chain)" go test -race ./internal/integration -run "TestAC58" -count=1 -v'
# === RUN   TestAC58DisputeUpheldThenRefundKeepsReceipt
# --- PASS: TestAC58DisputeUpheldThenRefundKeepsReceipt (2.72s)
# PASS ; ok gin-kratos-gorm/internal/integration 3.856s ; exit=0
```

第二次按 `make -n` 展开的 `$PWD` 形式执行（`TEST_MYSQL_DSN="$($PWD/scripts/test-dsn.sh "$TEST_MYSQL_DSN" chain)" go test -race ...`）：
`--- PASS (2.63s)`，`ok 3.770s`，`exit=0`。两次均 1 RUN / 1 PASS / 0 SKIP / 0 FAIL。

### 独立 oracle

- 接线正确性的 oracle 是目标本身的可观察行为：`make -n test-integration` 实际展开的最后两步、`scripts/test-dsn.sh`
  的派生输出/拒绝输出、`make test-integration` 缺 DSN 时的真实退出，而不是作者的 `make-step.txt`。
- 测试结果由真实 `go test` 进程与 `internal/integration` 的 DB 断言产生；该测试本体已在 `PAY-AC58-CHAIN-01` 审查，
  本 change 未改测试。

## 2. 范围核对（PASS）

```bash
git diff --name-status 2cd5ea5..a682e89
# M  Makefile
# A  docs/implementation/BUILD-INTEGRATION-TEST-01/evidence/make-step.txt
# A  docs/implementation/BUILD-INTEGRATION-TEST-01/plan.md
# A  docs/implementation/BUILD-INTEGRATION-TEST-01/tasks.md
git diff --name-only 2cd5ea5..a682e89 -- . ':!Makefile' ':!docs' | wc -l   # 0
```

- 只有 `Makefile` + `docs/**`；无生产代码、`migrations/**`、`specs/**`、ADR、`scripts/**`、CI/流水线、`api/**`。
- `git show a682e89 -- Makefile` 只有 1 个 hunk（2 行新增，均在 `test-integration` 末尾）。
- 与任务书“Makefile 一行 + docs”的措辞差异只是“一步 = echo + 命令两行”，不是范围扩大。

## 3. 变更切片模型

| 对象 | 所有者/权威 | 触发 | 后置条件 | 本审核对 |
|---|---|---|---|---|
| `make test-integration` 目标新增步骤 | `Makefile:227`（构建脚本；权威 = Makefile + 任务书） | 有 `TEST_MYSQL_DSN` 时执行 `make test-integration` | `go test -race ./internal/integration -run 'TestAC58' -count=1` 被调用，AC-58 测试 1/1 PASS | ✔ `make -n` 展开；直接执行 1/1 PASS |
| 基 DSN → 派生 DSN | `scripts/test-dsn.sh:11-19`（既有约定，不改） | 新步骤调用 `test-dsn.sh "$TEST_MYSQL_DSN" chain` | 基 DSN 含 `/mall_integration_test` 时派生 `.../mall_integration_chain?...`；否则 exit 1 | ✔ 派生输出与错误分支均实测 |
| 缺 DSN 前置检查 | `Makefile:228`（既有，不改） | 未设置 `TEST_MYSQL_DSN` | 非零退出、不静默跳过 | ✔ `env -u TEST_MYSQL_DSN make test-integration` → 提示 + `Error 1` |
| 测试包 `internal/integration` | 测试本体（`PAY-AC58-CHAIN-01`；本 change 不改） | 上述 `go test` | 使用真实迁移、两个 disposable DB，断言 AC-58 | ✔ 运行通过（测试本体不属本 change 审查） |

无状态/迁移/AC/契约变化；本 change 不产生 SPEC/ADR/AC 位移。风险层 R2 合适，无需升级。

## 4. 接线正确性（PASS）

1. **遵守 `test-dsn.sh` 约定**：`scripts/test-dsn.sh:11-19` 要求基 DSN 含 `/mall_integration_test`；
   实测 `./scripts/test-dsn.sh 'root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true' chain`
   → `root:root@tcp(127.0.0.1:3306)/mall_integration_chain?parseTime=true`；
   错误基 DSN（`.../mall_outbox_test?...`）→ `TEST_MYSQL_DSN must contain /mall_integration_test ...`，exit 1。新步骤与既有步骤同构。
2. **不重复/不破坏既有步骤**：`grep -n 'internal/integration' Makefile` 只有 `:257`；`grep -c '^@@ '` = 1；
   既有 outbox/consumer/AI/seckill/inventory/order/payment/aftersales/fulfillment/catalog/pricing 步骤均未改。
3. **缺 DSN 前置检查仍生效**：`Makefile:228` 未改，且是目标第一行；实测 `env -u TEST_MYSQL_DSN make test-integration`
   → `set TEST_MYSQL_DSN, e.g. ...` + `make: *** [test-integration] Error 1`（make 进程状态 2，recipe `exit 1`）。未静默跳过。
4. **不引入新 DSN 变量**：新增行只出现 `TEST_MYSQL_DSN`；`TEST_DB_PREFIX` 仍是 `test-dsn.sh` 的既有读取项，
   没有被新步骤设置；未新增环境变量。
5. **步骤可被目标执行**：`make -n test-integration` 显示新步骤紧接 pricing 之后、位于 `test-race` 之前；配方用 `$(GO)`，无缩进/引号错误。

## 5. 可执行性（PASS）

见 §1 两次复跑：1/1 PASS，exit 0；无 SKIP。命令与任务书给出的验证命令一致（`-race`、`-count=1`、`-run TestAC58`）。
本机 MySQL 可用，故不属于“环境不允许”的例外。

## 6. 声明诚实性（PASS）

- `plan.md:43-45` 与 `evidence.md:40-43` 明确“只接线”“未跑完整 `make test-integration`”，owner `lead`、expiry 2026-12-31；
  这是真实的限制，不是把未验证写成已验证。完整目标确实未跑（本审也未跑，见 §9）。
- `evidence.md:28` 明示“不改 CI”；证据未声称 CI 已接入 `test-integration`；`make-step.txt` 只给手工命令与结果。
- 不声称 AC-58 已验证：`evidence.md:10` 写“待独立 R2 审查；不是 Release”；本 change 不改 Spec，AC-58 仍按
  `specs/0002-payment-settlement-admission/spec.md:1098` 为 `未验证`；本 PASS 也不是 AC-VERIFIED。
- `tasks.md:7` 的 T4 未勾选，符合“审查/合入尚未完成”的真实状态。

## 7. 回归（PASS）

- `Makefile` 只有 1 个 hunk、纯新增、位置在 `test-integration` 末尾；其他 target（含 `test-race`、`make help`、`.PHONY`）
  逐字未变。`make help` 仍在 `:56` 列出 `test-integration`。
- `git diff a682e89..2458b0e -- Makefile` 为空；a682e89 之后的提交只改 docs（evidence/台账/试点记录）。
- 新步骤在既有步骤之后执行，不会影响此前步骤；它失败只会使目标在该步失败（这是“接入”的预期语义）。

## 8. 非阻断注记（记录，不阻断）

- **N1（记账）**：`evidence.md` 与台账条目在 `2458b0e` 提交，晚于任务书 head `a682e89`；被审区间内只有
  `make-step.txt`（该文件确在 `a682e89`）。`make-step.txt` 内容可复现，故“证据绑定 HEAD”的实质成立；
  建议后续把 evidence 主文件与代码同批提交，或在 evidence 中注明后置 docs 提交。
- **N2（措辞）**：`plan.md:26` 写“目标按既有前置检查退出 1”；实测 recipe `exit 1`，`make` 进程状态为 2。
  语义（非零、不静默跳过）正确，但若未来脚本断言 make 的退出码需注意；不阻断。
- **N3（可移植性，非本文档声明缺陷）**：新步骤是 `test-integration` 中唯一带 `-race` 的步骤，`-race` 需要 cgo；
  CGO 关闭的环境会在此步失败（此前整目标不需要 cgo）。`docs/development.md:96-97` 要求跨服务/资金类用 `-race`，
  故该选择有据，但 plan/tasks 未记录 cgo 前置条件；建议在已知限制或文档中补一句。
- **N4（措辞）**：`plan.md:31` 写“仅 `Makefile` 一行步骤”，实际是 echo + 命令两行（同一步骤）；不影响模型。
- **N5（既有测试本体，非本 change 引入）**：`test-dsn.sh ... chain` 派生的 `mall_integration_chain` 并不会被测试使用：
  `ac58_chain_test.go:187-188` 使用固定库名 `mall_chain_order_t` / `mall_chain_fulfillment_t`，且 `chainDB` 只取
  DSN 的服务器/参数（`:74-95`）。因此 `TEST_DB_PREFIX` 不能隔离该步骤；这是 `PAY-AC58-CHAIN-01` 已审测试本体的特性，
  本 change 未改测试，不作为阻断。
- **N6（既有文字，未改）**：`Makefile:228` 的缺 DSN 示例仍写 `/mall_outbox_test`，与 `test-dsn.sh` 要求的
  `/mall_integration_test` 不一致（早于本 change；本审按“不要求改未改文本”只作注记）。新步骤复用既有约定，行为正确。
- **N7（记账）**：`tasks.md:5` 的 T2 未记录 `-race`；`evidence.md:24` 与 Makefile 实际命令含 `-race`。属任务描述省略，不影响证据。

## 9. 未覆盖（不属本 change 的声明范围）

1. **完整 `make test-integration`**：未运行其余套件（NATS/Redis/AI/order/inventory 等），因此本审不声称整目标通过；
   与作者 evidence 的已知限制一致。
2. **CGO-disabled/无 gcc 环境**：未验证 `-race` 的构建前置（N3）。
3. **`TEST_DB_PREFIX` 变体**：未验证派生 schema 的隔离效果（N5，测试固定库名）。
4. **竞态/故障注入**：不在“构建接线”切片内；AC-58 本体的负例与断言由 `PAY-AC58-CHAIN-01` 的 R3 审查覆盖，
   本 change 未新增测试。

## 10. 裁决与状态

- **PASS（R2 round 1/2；0 blocker）**：声明范围（`Makefile` 接线一条 + docs）内，范围/接线/可执行/声明/回归均满足。
- 非阻断注记 N1–N7 见 §8；无硬化项新增（本 change 无 blocker，无复发约束需要新增门禁）。
- **AC 位移：无**；本 change 不改 Spec/AC；AC-58 仍为 `未验证`，本裁决不是 AC-VERIFIED，也不是 Release。
- **release_status: NOT RELEASE**；合入由人类完成，合入时补 `Reviewed-by` 尾注。
