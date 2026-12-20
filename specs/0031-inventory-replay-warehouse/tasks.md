# Tasks: Inventory Replay 的仓粒度选择

**Input**: `/specs/0031-inventory-replay-warehouse/`（spec、plan、research、contracts、quickstart）
**Prerequisites**: plan.md / research.md / contracts/replay-scope.md / ADR-0049（PROPOSED，待 human）
**Tests**: 行为与高风险测试是必需项；先核心 seam 红测试，再实现。
**Organization**: 按依赖顺序与 user stories 组织；所有路径相对仓库根。

## Phase 1: Setup

**Goal**: 固化实现前基线，开启独立可复核记录。
**Independent Test**: `.tmp/review/INV-REPLAY-WAREHOUSE-01/BASELINE.md` 有 base HEAD、现有 replay 测试命令/exit 与当前基线的相关事实。

- [x] T001 记录 `19c2c03` 基线：写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/BASELINE.md`（base HEAD、`git status` 中 0030 fulfillment 并发工作不属于本 change、当前 `ReplayInventoryOperation`/CLI/Admin 三条入口与 `INV-AC-08`/G4 行号）；运行现有 `TestReplaySameSKU|TestReplayMissingCancelItem` 集合并记录命令与 exit；不改行为（depends: 无；FR: none；AC: none；exit: 证据文件存在，baseline tests status 已记录）。
- [x] T002 `speckit-analyze` 只读检查 spec/plan/tasks/contract/ADR（implement 前）：将发现写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/ANALYZE.md`，发现回上游修；通过后写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/PRE-REVIEW.md` 所需的原始输入（spec/ADR/plan/tasks/analyze）。**Gate: 独立 PRE-REVIEW PASS + human 批准 SPEC-0031/ADR-0049 后才允许 T003+**（depends: T001；AC: all；exit: analyze 无未处置 blocker，review gate 已通过）。

## Phase 2: API contract scaffold + red seam

**Goal**: 先让 additive 接口可编译，再用真实 MySQL 行为测试证明缺口，最后实现选择；不接受“测试后补红”。

**Independent Test**: 在未实现选择前，`ReplayInventoryOperationScoped` 的新成功场景测试失败（同 SKU W2 DONE 阻塞 W1）；实现后同一测试通过并给出正确摘要。

- [x] T003 [US1] 在 `api/proto/mall/v1/mall.proto` 新增 additive `ReplayInventoryOperationScoped` / `ReplayInventoryOperationScopedRequest`（operation_id=1、sku_ids=2、warehouse_ids=3）与 `ReplayInventoryOperationScopedResponse`（operation_id、status、total/succeeded/failed/skipped/retryable 计数）；用 `make proto` 更新 `api/gen/mall/v1/*`；在 `internal/services/inventory/replay_rpc.go` 加编译 scaffold（先复用旧选择、忽略 warehouse 过滤并返回不完整/占位摘要，明确待替换为 T005；不得触及旧 `ReplayInventoryOperation` 请求/响应/语义）。`go test ./internal/services/inventory -run '^$'` 通过（depends: T002；FR: FR-001/FR-007/FR-009；AC: none；exit: 新 RPC 可编译生成，旧接口零 diff）。
- [x] T004 [US1][US2] 新增 `internal/services/inventory/replay_warehouse_integration_test.go` 的真实 MySQL 行为测试（helper 沿用 `seckillTestDB`；测试名前缀 `TestReplaySameSKUWarehouseScope` 以被现有 Makefile filter 覆盖）：① W1`MISSING`/`FAILED_PERMANENT` + W2`DONE`，W1 阻塞解除时选 W1 → summary `SUCCEEDED`、W1 DONE、W2 无额外 ledger/outbox；② 阻塞未解除 → OK + `PARTIAL`/skipped>0，不得 `SUCCEEDED`；③ warehouse-only 与 SKU∩warehouse；④ DONE 在选中范围（含非首项）整单 `CONFLICT`、状态/计数/ledger/outbox 零变化；⑤ 未知/无匹配/交集为空 `NOT_FOUND`、非正/非法 ID `INVALID_ARGUMENT`；⑥ 重叠错误优先级（无效输入 → op missing → unmatched → DONE）按 contract；⑦ 非首项无效不留前面项重置；⑧ 重复过滤去重、空 filter 走 legacy 语义；⑨ 成功后再用同范围重放 → CONFLICT 且无重复动作；⑩ 选中/未选中 `PENDING` 仍按原协议推进；⑪ legacy `[1,999]` 在 SKU1 有 DONE 时旧 RPC/CLI 仍为 CONFLICT，scoped 为 NOT_FOUND，二者均零重置。**实现前运行** `go test ./internal/services/inventory -run 'TestReplaySameSKUWarehouseScope' -count=1`；把 commit、命令、exit、实际 FAIL 断言写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/RED-SEAM.md`（depends: T003；FR: FR-001..FR-009；AC: INV-AC-20..22；exit: 至少目标成功/摘要场景 FAIL，失败命中新选择路径而非 compile/package guard）。
- [x] T005 [US1][US2] 在 `internal/services/inventory/operations.go` 与 `replay_rpc.go` 实现 scoped selection 与 outcome：旧 `warehouse_ids` 空路径复用当前选择算法（valid inputs）；有仓过滤时按交集匹配，要求每条提供的 SKU/仓至少匹配一个 item（否则 `NOT_FOUND`），按 contract 的输入校验与错误优先级；匹配集含 DONE → `CONFLICT`；否则只重置选中 `FAILED_PERMANENT`/`MISSING`，扣对应 counters、attempts=0、清 last_error；复用既有 `FOR UPDATE`/`withLocalTxRetry`/`runOperationLocal`，不改状态机或 schema。实现 `ReplayInventoryOperationScoped` 摘要映射：`Retryable>0→UNAVAILABLE`、`Failed>0→FAILED_PRECONDITION`、否则 OK + summary（`SUCCEEDED` 仅在 operation 真 SUCCEEDED；只有 skipped 的 `PARTIAL` 也须可见）。替换 T003 stub，运行 T004 的测试转绿（depends: T004；FR: FR-001..FR-009；AC: INV-AC-20..22；exit: T004 测试 PASS，旧 `TestReplaySameSKU` 仍 PASS）。
- [x] T006 [US2] 增加/运行并发与 race 证据：用真实 MySQL 的外部行锁/屏障制造两个 scoped replay 的实际重叠（不是仅并行启动）；允许设计上合法的单/双成功，但必须断言最终库存动作、ledger、outbox 各只有一次、状态/计数正确；`TEST_MYSQL_DSN=... go test -race ./internal/services/inventory -run 'TestReplaySameSKUWarehouseScope' -count=1`；记录到 `.tmp/review/INV-REPLAY-WAREHOUSE-01/NEGATIVE.md`（depends: T005；FR: FR-004/FR-005/FR-008；AC: INV-AC-22；exit: 并发/race PASS 且无重复库存动作）。

## Phase 3: User Story 3 — Admin / CLI parity and compatibility

**Goal**: 新 scoped Admin HTTP、gRPC 与 CLI 对同一选择一致；旧入口/旧响应保持，混合版本 fail-closed。
**Independent Test**: 新 Admin path 带 `warehouse_ids` 时走 scoped RPC 并返回 summary；严格拒绝未知字段；旧路由保持 legacy 且拒绝新字段；CLI `-warehouses` 可达同一选择；UNIMPLEMENTED 不回退旧 RPC。

- [x] T007 [US3] 修改 `internal/services/admin/catalog_write_handlers.go`：旧 `replay` 路由严格 JSON（拒绝 `warehouse_ids`/unknown，零 downstream）；新增 `POST /api/admin/v1/inventory/operations/:operationId/replay-scoped`（严格 JSON，`sku_ids` 可选、`warehouse_ids` 可选）调用 `ReplayInventoryOperationScoped` 并返回 summary JSON；**不得**把 `UNIMPLEMENTED` 回退成旧 RPC；old response 不变。新增 `internal/services/admin/catalog_write_handlers_test.go` 表驱动/ handler tests（fake client 记录请求）：新路由 forwarded；严格 reject 未知/拼错字段；旧路由不带新字段保持旧调用、带新字段被拒；UNIMPLEMENTED 时 old RPC 调用数为 0；旧 Admin BFF 无该 path 的结构边界说明（无 route）记录（ADR: 0049；FR: FR-007/FR-009；AC: INV-AC-23；depends: T005；exit: admin handler tests PASS）。
- [x] T008 [US3] 修改 `cmd/inventory/main.go` 的 `op-replay`：新增可选 `-warehouses`（逗号分隔正 ID，同 `-skus` 校验，非法输入退出 2），新增 `ReplayInventoryOperationScopedForCLI` 并走 T005 同一 selection，输出/记录 summary 的 status 与计数；保持无 `-warehouses` 调用旧行为。补 CLI parser helper 测试（非法/空/合法列表），并更新 `docs/services/inventory.md` 的命令/行为说明（ADR: 0049；FR: FR-007/FR-009；AC: INV-AC-23；depends: T005；exit: CLI tests + docs 完成）。
- [x] T009 [US3] 更新 `docs/openapi/admin.yaml`：旧 replay schema 保持且加严格说明；新增 `/inventory/operations/{operationId}/replay-scoped` path 与 summary response schema；运行 `(cd frontend && pnpm run generate:api)` 更新 `frontend/packages/api/src/generated/admin.ts`；核对现有 `TestOpenAPIAdminRoutesExist` 与 route count 通过（depends: T007；FR: FR-007/FR-009；AC: INV-AC-23；exit: OpenAPI/TS diff 只有旧 schema说明 + 新 path/response）。
- [x] T010 [US3] 新增实际入口接线 seam 测试（Admin HTTP → generated gRPC client → in-process gRPC server）：至少新 scoped path 的请求被真实 gRPC codec + generated method 送到 server 并返回 summary JSON；以及 `UNIMPLEMENTED` 时 Admin 报错且 old RPC 计数 0。用真实 gRPC server/client，不用只调用 handler 的 fake client 替代（真实 MySQL service-level seam 由 T004/T006 覆盖）；测试放 `internal/services/admin/catalog_write_handlers_test.go` 或相邻 test 文件（depends: T007；FR: FR-007；AC: INV-AC-23；exit: in-process gRPC seed PASS）。

## Phase 4: Polish — final verify / converge / review handoff

**Goal**: 同一 head 的真实 seam 两次 E2E、全量验证、converge、独立 code review 交接。
**Independent Test**: 同 head 连续两次 `TestReplaySameSKU` 真实 MySQL 运行均 PASS；`-race`、proto-guard、governance、diff-check 全绿；无未解决 blocker。

- [x] T011 运行最终验证：`go test ./internal/services/inventory -run 'TestReplaySameSKU' -count=1`（同一 `TEST_MYSQL_DSN` 基础）+ 紧接着第二次相同命令；`go test -race ./internal/services/inventory -run 'TestReplaySameSKUWarehouseScope' -count=1`；`go test ./internal/services/admin -run 'TestReplayInventoryOperation' -count=1`；`go test ./cmd/inventory -count=1`；`make proto-guard`；`go test ./...`（实际可跑的等价范围）；`git diff --check`；`python3 scripts/governance_check.py --base 19c2c03`。把命令/exit/head/residual 写 `.tmp/review/INV-REPLAY-WAREHOUSE-01/A-VERIFY.md`（depends: T006,T007,T008,T009,T010；FR/AC: all；exit: 全部 PASS，真实 E2E 连续两次同一 head）。
- [ ] T012 在实现后运行 `speckit-analyze` 复核与 `speckit-converge`；把缺口回补到源文件（不直接改已批准行为），重跑验证。把最终 code-review 输入包与 `.tmp/review/INV-REPLAY-WAREHOUSE-01/CODE-REVIEW.md` 交给独立 reviewer；作者不得自写 PASS/AC/Release（depends: T011；FR/AC: all；exit: converge 无缺口，独立 CODE-REVIEW PASS，无未关闭 blocker）。
- [ ] T013 [Release-gated] 仅人类批准 Release 后：在 `specs/0028-inventory/spec.md` 把 `INV-AC-08` 标 `historical`、新增 `INV-AC-20..23` 与 `### AC supersession history`，并同步 canonical 的 **§3.2 Replay、§5 RPC 清单、§7 兼容/回滚、§8 G4、§10 known_limitation/Release record、顶部状态/AC 计数**；合入 `SPEC-0028` 的 `INV-REPLAY-WAREHOUSE-01` merge record；在 `specs/0031.../spec.md` 加 `supersedes: ["SPEC-0028 INV-AC-08"]`、把 Change delta 结果写 `merged <release>`、写 Release record；更新 `specs/README.md` 索引/权威表、`docs/adr/README.md`、ADR-0049 的 `ACCEPTED` 状态与 Release。旧 G4 文本按历史指针保留（不得作为当前事实）。确认 `governance_check` PASS。**只由 human 的 Release 决定解锁**（depends: T012 + human Release；FR: all；AC: all；exit: canonical delta 合并、旧 AC historical、history 指针、所有 canonical 冲突位置、README/ADR/Release record 一致）。

## Dependencies & Execution Order

- T001 → T002 →（独立 PRE-REVIEW + human Spec/ADR 批准）→ T003 → T004（红）→ T005 → T006 → T007/T008/T009 → T010 → T011 → T012 → T013（human 后）。
- T004 的测试必须先于 T005；RED-SEAM 必须记录 commit/命令/exit/真实断言；不可补写冒充。
- `INVENTORY_TEST_DSN` 通过 `scripts/test-dsn.sh "$TEST_MYSQL_DSN" inventory` 派生；`TEST_MYSQL_DSN` 未设置时测试是 SKIP 而不是 PASS。
- 真实 MySQL 两次运行必须在实现后同一 head；`-race` 也同 head。

## Implementation Strategy

- MVP：US1（warehouse 过滤只重放选定仓并返回可判定 outcome）通过。US2 用负例/并发证明安全边界；US3 让新 scoped Admin/gRPC/CLI 与旧入口一致。
- 本 change 是 additive：旧 `ReplayInventoryOperation` / 旧 Admin `/replay` / 旧 CLI 参数不变；新 scoped RPC + 新 Admin path + 新 `-warehouses` 是 fail-closed 的混合版本边界。
- 不扩展为后台 scanner、schema migration、权限/UI 或其它 inventory 操作。
- 完成前必须：review pre + spec/ADR human gate、red seam、implementation、negative/race/E2E twice、converge、independent CODE-REVIEW、human Release、canonical delta merge。

## Requirement Traceability

| Requirement | Tasks |
|---|---|
| FR-001 | T003, T004, T005, T006, T007, T008 |
| FR-002 | T004, T005, T006, T010, T011 |
| FR-003 | T004, T005 |
| FR-004 | T004, T005, T006, T007 |
| FR-005 | T004, T005, T006 |
| FR-006 | T005, T011 |
| FR-007 | T007, T008, T009, T010 |
| FR-008 | T006, T011 |
| FR-009 | T003, T004, T005, T007, T008, T011 |
| SC-001 | T004, T005, T011 |
| SC-002 | T004, T005, T006 |
| SC-003 | T004, T005, T011 |
| SC-004 | T007, T008, T009, T010 |
| SC-005 | T011, T012 |
| SC-006 | T004, T005, T007, T008 |
| INV-AC-20 | T003, T004, T005 |
| INV-AC-21 | T004, T005, T011 |
| INV-AC-22 | T004, T005, T006 |
| INV-AC-23 | T007, T008, T009, T010 |
