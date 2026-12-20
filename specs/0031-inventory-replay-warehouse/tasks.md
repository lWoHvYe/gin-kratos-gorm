# Tasks: Inventory Replay 的仓粒度选择

**Input**: `/specs/0031-inventory-replay-warehouse/`（spec、plan、research、contracts、quickstart）  
**Prerequisites**: plan.md / research.md / contracts/replay-scope.md / ADR-0049（PROPOSED，待 human）  
**Tests**: 行为与高风险测试是必需项；先核心 seam 红测试，再实现。  
**Organization**: 按依赖顺序与 user stories 组织；所有路径相对仓库根。

## Phase 1: Setup

**Goal**: 固化实现前基线，开启独立可复核记录。  
**Independent Test**: `.tmp/review/INV-REPLAY-WAREHOUSE-01/BASELINE.md` 有 base HEAD、现有 replay 测试命令/exit 与当前 23/23 等不相关的基线事实。

- [ ] T001 记录 `19c2c03` 基线：写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/BASELINE.md`（base HEAD、`git status` 中 0030 fulfillment 并发工作不属于本 change、当前 `ReplayInventoryOperation`/CLI/Admin 三条入口与 `INV-AC-08`/G4 行号）；运行现有 `TestReplaySameSKU` 集合并记录命令与 exit；不改行为（depends: 无；FR: none；AC: none；exit: 证据文件存在，baseline tests status 已记录）。
- [ ] T002 `speckit-analyze` 只读检查 spec/plan/tasks（implement 前）：将发现写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/ANALYZE.md`，发现回上游修；通过后写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/PRE-REVIEW.md` 所需的原始输入（spec/ADR/plan/tasks/analyze）。**Gate: 独立 PRE-REVIEW PASS + human 批准 SPEC-0031/ADR-0049 后才允许 T003+**（depends: T001；AC: all；exit: analyze 无未处置 blocker，review gate 已通过）。

## Phase 2: API contract scaffold + red seam

**Goal**: 先让 additive 接口可编译，再用真实 MySQL 行为测试证明缺口，最后实现选择；不接受“测试后补红”。

**Independent Test**: 在未实现选择前，`ReplayInventoryOperationScoped` 的新成功场景测试失败（同 SKU W2 DONE 阻塞 W1）；实现后同一测试通过。

- [ ] T003 [US1] 在 `api/proto/mall/v1/mall.proto` 新增 additive `ReplayInventoryOperationScoped` / `ReplayInventoryOperationScopedRequest`（operation_id=1、sku_ids=2、warehouse_ids=3）；用 `make proto` 更新 `api/gen/mall/v1/*`；在 `internal/services/inventory/replay_rpc.go` 加编译 scaffold（先复用旧选择、忽略 warehouse 过滤，明确待替换为 T005；不得触及旧 `ReplayInventoryOperation` 请求/语义）。`go test ./internal/services/inventory -run '^$'` 通过（depends: T002；FR: FR-001/FR-007；AC: none；exit: 新 RPC 可编译生成，旧接口零 diff）。
- [ ] T004 [US1][US2] 新增 `internal/services/inventory/replay_warehouse_integration_test.go` 的真实 MySQL 行为测试（helper 沿用 `seckillTestDB`）：① W1`MISSING`/`FAILED_PERMANENT` + W2`DONE`，选 W1 成功且 W2 无额外 ledger/outbox；② warehouse-only 与 SKU∩warehouse；③ DONE 在选中范围整单 `CONFLICT`、状态/计数/ledger/outbox 零变化；④ 未知/无匹配 selector `NOT_FOUND`、非正/非法 ID `INVALID_ARGUMENT`；⑤ 非首项无效时不留下前面项重置；⑥ 重复过滤去重；⑦ 旧 sku-only/无过滤行为保持。**实现前运行** `go test ./internal/services/inventory -run 'TestReplaySameSKUWarehouseScope' -count=1`；把 commit、命令、exit、实际 FAIL 断言写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/RED-SEAM.md`（depends: T003；FR: FR-001..FR-008；AC: INV-AC-20..22；exit: 至少目标成功场景 FAIL，失败命中新选择路径而非 compile/package guard）。
- [ ] T005 [US1][US2] 在 `internal/services/inventory/operations.go` 实现 scoped selection：旧 `warehouse_ids` 空路径复用当前算法；有仓过滤时去重+正数校验、按交集匹配并要求每条提供的 SKU/仓至少匹配一个 item（否则 `NOT_FOUND`）；匹配集含 DONE → 先 `CONFLICT`；否则只重置选中 `FAILED_PERMANENT`/`MISSING`，扣对应 counters、attempts=0、清 last_error；复用既有 `FOR UPDATE`/`withLocalTxRetry`/`runOperationLocal`，不改状态机或 schema。替换 T003 stub，运行 T004 的测试转绿（depends: T004；FR: FR-001..FR-006/FR-008；AC: INV-AC-20..22；exit: T004 测试 PASS，旧 `TestReplaySameSKU` 仍 PASS）。
- [ ] T006 [US2] 增加/运行并发与 race 证据：两个重叠 scoped replay 在真实 MySQL 上的串行化/不重复 ledger；`TEST_MYSQL_DSN=... go test -race ./internal/services/inventory -run 'TestReplaySameSKUWarehouseScope' -count=1`；记录到 `.tmp/review/INV-REPLAY-WAREHOUSE-01/NEGATIVE.md` 并核对拒绝路径的副作用计数为 0（depends: T005；FR: FR-004/FR-005/FR-008；AC: INV-AC-22；exit: 并发/race PASS 且无重复库存动作）。

## Phase 3: User Story 3 — Admin / CLI parity and compatibility

**Goal**: Admin HTTP、gRPC 与 CLI 对同一选择一致；旧入口与旧请求不变。  
**Independent Test**: Admin 带 `warehouse_ids` 时走 scoped RPC；空/缺省仍走旧 RPC；CLI `-warehouses` 可达同一选择；旧参数输出一致。

- [ ] T007 [US3] 修改 `internal/services/admin/catalog_write_handlers.go`：JSON 请求增加 `warehouse_ids`；非空时调用 `ReplayInventoryOperationScoped`，为空/缺省保留旧 `ReplayInventoryOperation` 调用；**不得**把 `UNIMPLEMENTED` 回退成旧 RPC。新增 `internal/services/admin/catalog_write_handlers_test.go` 表驱动 handler tests（使用 fake client 只记录请求）：非空进 scoped 请求、空/缺省仍进旧请求；旧 sku_ids 兼容（ADR: 0049；FR: FR-007；AC: INV-AC-23；depends: T005；exit: admin handler tests PASS）。
- [ ] T008 [US3] 修改 `cmd/inventory/main.go` 的 `op-replay`：新增可选 `-warehouses`（逗号分隔正 ID，同 `-skus` 校验），新增 `ReplayInventoryOperationScopedForCLI` 并走 T005 同一 selection；保持无 `-warehouses` 调用旧行为。补 CLI parser 测试（如果抽取 helper，则测试非法/空/合法列表），并更新 `docs/services/inventory.md` 的命令/行为说明（ADR: 0049；FR: FR-007；AC: INV-AC-23；depends: T005；exit: CLI tests + docs 完成）。
- [ ] T009 [US3] 更新 `docs/openapi/admin.yaml` 的 replay request schema 增加 optional `warehouse_ids` array；运行 `(cd frontend && pnpm run generate:api)` 更新 `frontend/packages/api/src/generated/admin.ts`（仅在生成 diff 合理时提交）；核对 `docs/openapi/admin.yaml` route/schema test 与现有 `TestOpenAPIAdminRoutesExist` 通过（depends: T007；FR: FR-007；AC: INV-AC-23；exit: OpenAPI/TS diff 只有 optional warehouse_ids）。

## Phase 4: Polish — final verify / converge / review handoff

**Goal**: 同一 head 的真实 seam 两次 E2E、全量验证、converge、独立 code review 交接。  
**Independent Test**: 同 head 连续两次 `TestReplaySameSKU` 真实 MySQL 运行均 PASS；`-race`、proto-guard、governance、diff-check 全绿；无未解决 blocker。

- [ ] T010 运行最终验证：`go test ./internal/services/inventory -run 'TestReplaySameSKU' -count=1`（同一 `TEST_MYSQL_DSN` 基础）+ 紧接着第二次相同命令；`go test -race ...`；`go test ./internal/services/admin -run 'TestReplayInventoryOperation' -count=1`；`go test ./cmd/inventory -count=1`；`make proto-guard`；`go test ./...`（无外部依赖的全量编译/单测）或实际可跑的等价范围；`git diff --check`；`python3 scripts/governance_check.py --base 19c2c03`。把命令/exit/head/residual 写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/A-VERIFY.md`（depends: T006,T007,T008,T009；FR/AC: all；exit: 全部 PASS，真实 E2E 连续两次同一 head）。
- [ ] T011 在实现后运行 `speckit-analyze` 复核与 `speckit-converge`；把缺口回补到源文件（不直接改已批准行为），重跑验证。把最终 code-review 输入包与 `.tmp/review/INV-REPLAY-WAREHOUSE-01/CODE-REVIEW.md` 交给独立 reviewer；作者不得自写 PASS/AC/Release（depends: T010；FR/AC: all；exit: converge 无缺口，独立 CODE-REVIEW PASS，无未关闭 blocker）。
- [ ] T012 [Release-gated] 仅人类批准 Release 后：在 `specs/0028-inventory/spec.md` 把 `INV-AC-08` 标 `historical`、新增 `INV-AC-20..23` 与 `### AC supersession history`，合入 `SPEC-0028` §3.2/§7 的 delta；在 `specs/0031.../spec.md` 加 `supersedes: ["SPEC-0028 INV-AC-08"]`（若尚未在 merge 时添加）、把 Change delta 结果写 `merged <release>`，写 Release record；更新 `specs/README.md` 管理表。确认 `governance_check` PASS。**只由 human 的 Release 决定解锁**（depends: T011 + human Release；FR: FR-005/FR-007/AC: all；exit: canonical delta 合并、旧 AC historical、history 指针、README 与 Release record 一致）。

## Dependencies & Execution Order

- T001 → T002 →（独立 PRE-REVIEW + human Spec/ADR 批准）→ T003 → T004（红）→ T005 → T006 → T007/T008/T009（可并行）→ T010 → T011 → T012（human 后）。
- T004 的测试必须先于 T005；RED-SEAM 必须记录 commit/命令/exit/真实断言；不可补写冒充。
- `INVENTORY_TEST_DSN` 通过 `scripts/test-dsn.sh "$TEST_MYSQL_DSN" inventory` 派生；`TEST_MYSQL_DSN` 未设置时测试是 SKIP 而不是 PASS。
- 真实 MySQL 两次运行必须在实现后同一 head；`-race` 也同 head。

## Implementation Strategy

- MVP：US1（warehouse 过滤只重放选定仓）通过。US2 用负例/并发证明安全边界；US3 让 Admin/gRPC/CLI 与旧入口一致。
- 本 change 是 additive：旧 `ReplayInventoryOperation` 请求/行为不变；新 `ReplayInventoryOperationScoped` 是 fail-closed 的混合版本边界。
- 不扩展为后台 scanner、schema migration、权限/UI 或其它 inventory 操作。
- 完成前必须：review pre + spec/ADR human gate、red seam、implementation、negative/race/E2E twice、converge、independent CODE-REVIEW、human Release、canonical delta merge。

## Requirement Traceability

| Requirement | Tasks |
|---|---|
| FR-001 | T003, T004, T005, T006, T007, T008 |
| FR-002 | T004, T005, T006, T010 |
| FR-003 | T004, T005 |
| FR-004 | T004, T005, T006, T007 |
| FR-005 | T004, T005, T006 |
| FR-006 | T005, T010 |
| FR-007 | T007, T008, T009, T010 |
| FR-008 | T006, T010 |
| SC-001 | T004, T005, T010 |
| SC-002 | T004, T005, T006 |
| SC-003 | T004, T005, T010 |
| SC-004 | T007, T008, T009, T010 |
| SC-005 | T010, T011 |
| INV-AC-20 | T003, T004, T005 |
| INV-AC-21 | T004, T005, T010 |
| INV-AC-22 | T004, T005, T006 |
| INV-AC-23 | T007, T008, T009, T010 |
