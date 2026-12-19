# Tasks: INV-44 多组订单组级库存释放

**Input**: Design documents from `specs/0024-inv44-multi-group-release/`（spec/plan/research/data-model/contracts/quickstart）  
**Prerequisites**: SPEC-0024 v1.0.0 approved；ADR-0042 ACCEPTED；contract B PASS（重开轮，8d75879）  
**Tests**: 本仓行为变更必须有测试；R3 高风险先写核心 seam 红测试，再实现。  
**Format**: `- [ ] [TaskID] [P?] [Story?] [ADR: 0042 Dx] ...（AC: …；depends: …；exit: …）`

## 依赖 / 风险边界

- `allowed_paths` / `forbidden_paths`、交付合同、stop_conditions 以 [plan.md](./plan.md) §0/§ADR Constraints/§stop_conditions 为准；禁止把 `migrations/`/`api/`/Payment/AfterSales/Fulfillment 纳入。
- 无 schema 迁移；不得修改/删除单组 order scope guard；不得用可 prune 的 outbox 当幂等账本。
- 本文件是 R3 高风险 tasks；A-Preflight 前不宣称 outcome/AC 通过，AC 状态只由 reviewer 写。
- 执行顺序：Setup → Foundational → US1 → US2 → US3 → Polish；同一文件改动不并行。

## Phase 1: Setup

**Goal**: 固定契约/测试基线；不做实现。  
**Independent test**: T001 能逐条列出 ADR 的 MUST/MUST NOT 与 stop_conditions；不声称行为验证。

- [X] T001 读 linked SPEC-0024 v1.0.0、ADR-0042、contracts/refund-release-contract.md、data-model.md，复述并记录 D1–D4 约束（ordered scope 矩阵、admission PK 幂等权威、group-scope 错误矩阵、consumer-first/回滚 stop）；不改代码（ADR: 0042 D1–D4；exit: 约束清单落实现记录；AC: 无）。
- [X] T002 运行不改代码的基线检查：`go test ./internal/platform/events ./internal/services/inventory` 与本 change 相关现有 `refund_release` 测试；确认当前多组 no-op 的预期现状，记录命令/exit（ADR: 0042 D1；exit: 现有旧语义可复跑；AC: 无；不得声称 outcome）。

## Phase 2: Foundational — event contract

**Goal**: 两种 scope 的 payload/validator 契约；所有后续实现共享。  
**Independent test**: event contract tests 覆盖 `order_reservation_full` 旧合法 payload 与 `group_reservation_full` 合法/非法 payload。

- [X] T003 在 `internal/platform/events/refund_release_test.go` 先新增 group-scope 合法矩阵与非法矩阵（多 warehouse、covered 非 `[group_no]`、group_count≠1、缺/重复 item、错误 release_id），先跑红；旧 `order_reservation_full` payload 必须继续通过（ADR: 0042 D2；AC: INV44-AC-1/6；exit: red 断言可在当前实现复现；depends: T001）。
- [X] T004 在 `internal/platform/events/events.go` 添加 `RefundReleaseScopeGroupReservationFull` 常量与字段/注释，按 `data-model.md` 的 `RefundReleaseRequested.group_count/group_no/covered_group_nos/items/release_id` 语义实现（ADR: 0042 D2；AC: INV44-AC-1/6；depends: T003；exit: 只新增 scope，不改旧常量）。
- [X] T005 在 `internal/platform/events/registry.go` 的 `validateRefundRelease` 增加按 scope 分支校验：旧 order scope 规则不变；group scope 校验 group_count=1、covered 精确 `[group_no]`、items 非空/同 warehouse/无重复、数量 >0，并保留 release_id=`rr:<refund_id>` 约束（ADR: 0042 D2/D3；AC: INV44-AC-1/6；depends: T004；exit: T003 绿、旧测试绿）。
- [X] T006 运行 `go test ./internal/platform/events -count=1`，记录 exit 与失败（若有）；更新计划中的实际检查名映射（ADR: 0042 D2；AC: INV44-AC-1/6；depends: T005；exit: events tests PASS）。

## Phase 3: US1 (P1) — 多组 PRE 产生 group-scoped 请求

**Goal**: 多组订单四类 PRE 来源产生仅触发组的 durable request；单组/legacy 旧 scope 不回归。  
**Independent test**: order integration test 从多组 seed 数据触发 `AdmitRefund`，断言 outbox payload。

- [X] T007 先写核心 seam 红测试 `internal/services/order/refund_release_integration_test.go`（新增 `TestMultiGroupRefundEmitsGroupScopedReleaseForTriggeringGroup`）：G1/G2 不同 warehouse，G1 PRE → 期望一条 `group_reservation_full` 且仅 G1 items；旧实现应红（0 条）（ADR: 0042 D1/D2；AC: INV44-AC-1/3；depends: T002；exit: red 可复跑）。
- [X] T008 修正 test fixture：给 `seedReleaseGroup` 增加 warehouse 参数并更新相关调用；多组 fixture 的 `order_fulfillment_groups.warehouse_id` 必须与 `order_items.warehouse_id`/`fulfillment_group_no` 一致；保留单组多 warehouse 旧 fixtures（ADR: 0042 D1；AC: INV44-AC-1/2；depends: T007；exit: fixture 不再固定 warehouse_id=1）。
- [X] T009 实现 Order producer：`internal/services/order/refund_release.go` 的 `appendRefundReleaseTx` 对 `group_count>1` 走 group scope（按 `data-model.md` 的 `order_items.fulfillment_group_no`/`order_fulfillment_groups.warehouse_id` 读取完整组 items、验证同 warehouse）；单组分支保留现有 `loadOrderReleaseItems` 与 `hasOrderReleaseEventTx(order)`/order scope；不改 `refund_admission.go` 的远程调用边界（ADR: 0042 D1/D2；AC: INV44-AC-1/2；depends: T008；exit: T007 绿）。
- [X] T010 在 `refund_release_integration_test.go` 补齐四类 PRE source（tcc/system_zero/system_shortage/aftersale）与 legacy_24h multi-group 不写 release 的矩阵测试；断言 POST/REVIEW 仍不写 release（ADR: 0042 D1；AC: INV44-AC-5；depends: T009；exit: source tests PASS）。
- [X] T011 重写旧的三个断言旧 no-op 测试 `TestMultiGroupRefundDoesNotWriteRelease`、`TestMultiGroupConcurrentRefundsDoNotWriteRelease`、`TestMultiGroupZeroRefundDoesNotWriteRelease`：改为断言新触发组 scope/无跨组释放；不删除它们（ADR: 0042 D1；AC: INV44-AC-1/5；depends: T009；exit: 三个 rewritten tests PASS）。
- [X] T012 跑 Order targeted MySQL tests（`TEST_MYSQL_DSN=... go test ./internal/services/order -run 'RefundRelease|MultiGroup' -count=1`）；记录命令/exit；若有 SKIP 必须说明并不得当 PASS（ADR: 0042 D1；AC: INV44-AC-1/2/5；depends: T011；exit: 目标测试 PASS）。

## Phase 4: US2 (P1) — Inventory 精确释放 + fail-closed 错误矩阵

**Goal**: group scope consumer 只释放触发组；缺/数量/多仓等 permanent→DLQ；旧 order scope 旧语义不变。  
**Independent test**: inventory handler tests（fake executor）与一个 Order outbox → consumer seam 验证。

- [X] T013 在 `internal/services/inventory/refund_release_consumer_test.go` 先新增 group-scope 正/负测试：仅释放 G1 warehouse；其它组/仓不动；missing reservation、quantity 不符、多 warehouse/空/重复、covered/group/count 不符 → `consumer.Permanent`；`RELEASED` no-op（ADR: 0042 D3；AC: INV44-AC-3/6；depends: T002；exit: red 可复跑）。
- [X] T014 实现 `internal/services/inventory/refund_release_consumer.go` 的 scope 分支和校验：`order_reservation_full` 原逻辑保持（missing no-op、quantity audit-only）；group scope 用 `data-model.md` 的 `stock_reservations.quantity/status` 做严格数量/状态校验，缺行/不一致 permanent；HELD→Release、CONFIRMED→TccCancelConfirm（该组权威 quantity）；不跨库查 group 映射（ADR: 0042 D3；AC: INV44-AC-3/6；depends: T013；exit: T013 绿且旧 consumer tests 绿）。
- [X] T015 新增/运行 Order→Inventory 的真实 seam 测试：多组 G1 PRE 经 outbox payload 交给 consumer，只释放 G1 的 reservation，G2 保持；G2 随后独立 PRE 再释放一次；记录测试路径/exit（ADR: 0042 D1/D3；AC: INV44-AC-3/5；depends: T009,T014；exit: seam 集成环境 PASS）。
- [X] T016 更新 `docs/services/inventory.md` 的 release consumer 说明：两种 scope、group-scope error matrix、missing 旧 scope 例外、consumer-first；不改其他文档（ADR: 0042 D3/D4；AC: INV44-AC-3/6；depends: T014；exit: 文档与实现一致）。

## Phase 5: US3 (P1) — 幂等、并发与单组回归

**Goal**: 同 refund 重放/outbox 清理后不重复 append；G1/G2 并发各一次；单组 order scope 保持。  
**Independent test**: replay/race/legacy tests 独立通过；有同一 head 的连续复跑记录。

- [X] T017 增加 replay 测试：同一 `refund_id` 已 terminal（含 outbox 行清理/不存在后）再次 `AdmitRefund` 不 append 第二条、不再次释放；group scope 不依赖 `hasOrderReleaseEventTx(order)`；并断言单组 order scope 仍走原 guard（ADR: 0042 D2；AC: INV44-AC-4/2；depends: T009,T014；exit: replay tests PASS）。
- [X] T018 增加 G1/G2 并发退款与释放测试（并发 admission/consumer），断言各恰一次、无跨组影响；用 `-race` 复跑；验证 `order_refund_admissions.refund_id` PK + 订单锁 + terminal replay 为幂等权威（ADR: 0042 D2；AC: INV44-AC-4；depends: T017；exit: concurrent/race PASS）。
- [X] T019 跑单组回归：`TestAdmitRefundSingleGroupEmitsImmediately`、单组 zero/source tests（含单组多 warehouse fixtures）、旧 order-scope missing/no-op tests；断言只改多组 outcome、不改变单组 scope（ADR: 0042 D1/D3；AC: INV44-AC-2；depends: T011,T014；exit: 单组与旧 tests PASS）。
- [X] T020 运行 candidate targeted checks + `go test -race -p 1` 的相关包，记录命令/exit/head；核对没有触碰 `migrations/`/Payment/AfterSales/Fulfillment；如有失败停并修复（ADR: 0042 D1–D4；AC: 全部；depends: T018,T019；exit: 目标 tests PASS，无 SKIP 误报）。

## Phase 6: Polish / gate — R3 高风险交接

**Goal**: 实现与回归证据充分后完成 A-Preflight，准备 code B；本阶段不做范围外重构。  
**Independent test**: same environment/head 的 2 次真实 seam E2E PASS + 负例/并发/race；code B 输入包完整。

- [X] T021 做 A-Preflight（`docs/guides/preflight-r3-high-risk.md`）：同一环境/同一 head 真实 seam E2E 连续两次 PASS；补一个负例（missing/qty mismatch）、并发与 race；把复跑命令/结果放 `.tmp/review/INV-44-MULTI-01/`（不提交），标注 `human_spot_check` 状态（ADR: 0042 D3/D4；AC: INV44-AC-1..6；depends: T020；exit: 2/2 E2E 与负例/并发/race 记录；不把未跑写 PASS）。
- [X] T022 按 review-task §0 写 `.tmp/review/INV-44-MULTI-01/B-CODE-TASK.md`（outcome/done_when、Spec/ADR 版本、AC、base/head、diff、checks、uncovered、human_decisions），送独立 code B；修复 blocker 后按规则复审；不得自标 AC/Release（ADR: 0042 D1–D4；depends: T021；exit: B input 完整且已送审）。
- [ ] T023 核对 quickstart.md 场景 1–10 与 plan baseline_impact/stop_conditions/AC→check；只记录实际已跑结果与未覆盖；等待 human 合入/Release（ADR: 0042 D4；depends: T021,T022；exit: 交付状态由 human/gate 记录，不自行声明生产 Release）。

## Dependencies & Execution Order

- Phase 1（T001–T002）→ Phase 2（T003–T006）→ Phase 3（T007–T012）→ Phase 4（T013–T016）→ Phase 5（T017–T020）→ Phase 6（T021–T023）。
- T009 是核心 producer；T014 是核心 consumer；T015 seam 必须等两者。
- T017–T019 依赖 producer/consumer；T021 A-Preflight 只能在全部实现+测试后。
- 发现 group↔warehouse 不变量不成立、consumer 无法先行、或 outbox 清理后 replay 重复 → 立即按 plan stop_conditions 停，不继续补丁式实现。

## Independent Test Criteria

| Story | AC | independent check |
|---|---|---|
| US1 | INV44-AC-1/5 | Order seeded multi-group PRE → outbox scope/items、source matrix |
| US2 | INV44-AC-3/6 | Inventory fake executor + real seam → only G1 released / negatives permanent |
| US3 | INV44-AC-2/4 | replay/race + existing single-group/order-scope tests |

## MVP / 交付顺序

MVP = Foundational event contract + US1（多组 G1 请求）+ US2 basic Inventory release。US3 幂等/并发/单组回归必须在 A-Preflight 前补齐；不可仅停 happy path。最终只认 quickstart + A-Preflight 的实际结果，不认作者自评。
