# Implementation Plan: Seckill per_user_limit 单件合同

**Branch**: `0036-seckill-per-user-limit` | **Date**: 2026-12-30 | **Spec**: [spec.md](./spec.md)
**ADR**: [ADR-0053](../../docs/adr/0053-seckill-per-user-limit-contract.md)（ACCEPTED 2026-12-30；human approved）
**Risk**: 高风险（human 2026-12-30 确认）。本 change 修改库存/资格入口前的配置校验与 DRAFT 发布门禁；按 [high-risk-review.md](../../docs/guides/high-risk-review.md) 从严适用完整原生路径与两次独立审查。本计划按该分级完成 PRE-REVIEW R2 与独立 CODE-REVIEW，真实 seam 测试保持。

## Summary

把 seckill activity 的 `per_user_limit` 从“接受任意正数但运行时只支持一用户一资格”的错误配置入口，收敛为明确的单件合同：`CreateSeckillActivity`/`UpdateSeckillActivity` 只接受 1；0、负数、>1（含缺失/溢出后在 int32 范围内的值）在写入前返回 `InvalidArgument`，不留活动/版本/库存/Redis 变化。`PublishActivity` 在 DRAFT 分支、任何 Inventory/Redis 调用前拒绝存储值非 1 的活动；READY/ACTIVE 历史行保持现有幂等预热路径，不获得额外资格。Admin 秒杀表单固定显示并提交 1，历史非 1 记录显示“不受支持”并要求显式确认后才保存；服务端校验仍是最终权威。历史数据不自动迁移，由只读审计发现，DRAFT 通过正常更新改到 1，READY/ACTIVE 可由 human/operator 记录 accept（运行时已是单件）；**本 change 不提供 READY/ACTIVE 存储值的原地 repair**，需要另开带 token/库存协议的 change。不新增 schema、proto、事件或迁移；不改变 promotion 的独立字段，另加一个真实 MySQL regression 证明 promotion 仍独立接受并持久化非 1（不改 promotion production/UI/既有测试），不改变 Reserve/Order/Inventory/Payment/恢复协议。

## Technical Context

**Language/Version**: Go 1.27.0（仓库 `go.mod`）；Vue 3 + TypeScript（`frontend/apps/admin-web`）；MySQL 8（`database/sql`）；Redis。

**Primary Dependencies**: `internal/services/seckill` 的 `validateFields`、`CreateActivity`、`UpdateActivity`、`PublishActivity`；`internal/platform/apperr` 的 `CodeInvalidArgument`；admin BFF 的既有 `internal/services/admin/seckill_handlers.go` 透传；admin-web 的 `adminApi.seckill`、ElementPlus、Vue Query、Vitest；seckill 测试的真实 MySQL migrations + Redis harness（`newReconcileEnv`）。

**Storage**: 现有 `seckill_activities.per_user_limit INT NOT NULL DEFAULT 1`；不新增/修改列、索引或数据。`seckill_qualifications` 的现有唯一约束 `(activity_id,user_id)` 与 Redis users/tokens key 继续是单资格证据。无 outbox 表或事件变更。

**Testing**: 真实 MySQL（可丢弃库、按现有 migration chain 建表）+ 真实 Redis 的 seckill 包集成测试；服务层单元测试（错误码/消息/校验优先级）；Inventory seam 用可计数 stub 证明 0 调用（正向控制由可成功分配/预热的 stub 覆盖）；Vitest 驱动 admin-web 组件；现有 seckill 全包、inventory、跨服务恢复与 pricing 回归。

**Target Platform**: Linux Go 服务；admin-web 浏览器；本地 macOS 与 Docker/Compose 依赖（现有方式）。

**Project Type**: Web service（Go/gRPC + HTTP BFF）+ admin web（Vue 3/TypeScript）。

**Performance Goals**: 校验为 O(1) 内存比较，无新增 RPC、无额外 DB 读。`PublishActivity` 的 DRAFT 拒绝发生在现有 `getActivity` 之后、Inventory 分配之前。无性能或容量承诺变化。

**Constraints**:
- 校验必须发生在任何活动写入、版本递增、Inventory 调用、Redis 写入、资格/消息发布之前；`UpdateActivity` 的非 1 应在 DRAFT/version/重复约束之前返回，避免被更晚的 guard“碰巧拒绝”。
- `PublishActivity` 只对 `DRAFT` 施加非 1 gate；`READY`/`ACTIVE` 历史行的已有 `AllocateSeckillStock`/warmup 幂等路径保留。
- 历史值不自动改写；DRAFT 必须经正常更新改为 1 后才能发布；READY/ACTIVE 历史行不能因此获得额外资格，必须可被只读审计发现并由 human/operator 记录 accept（本 change 不做非 DRAFT repair）。`per_user_limit` 的受支持写入方仍只有 Seckill Create/Update；不引入 operator SQL/第二 writer。
- Admin 表单不能提交非 1；服务端仍独立校验，客户端提示不是安全边界。
- 不改 promotion campaign/rule 的 `per_user_limit`、促销 UI/API/types/既有测试语义；只新增独立真实 MySQL regression 证明其仍接受非 1；不改 Reserve/Order/Inventory/Payment/恢复协议；不新增 schema/proto/event/migration。

**Scale/Scope**: 一个字段的写入口、一个既有发布 gate 和一个 admin 表单；历史数据规模由目标库审计统计，不在代码中假设。无后台批量任务、无自动迁移、无多件支持。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I.1 Spec 是行为契约**：SPEC-0036 已 specify；Change delta 指向 SPEC-0004 §3.1/AC-SECK-06/13/§9 Gap 1 和 admin UI change record；实现前先批准本 Spec/ADR。
- **I.2 What/why 与机制分层**：行为/AC 在 spec；校验落点、发布 gate 和测试机制在 plan；需要长期保留的合同决策在 ADR-0053。
- **I.3 AC 归属**：新 AC 由审查者写状态；作者只提交 check refs/证据，不预先写“已验证”。
- **I.4 契约/所有权**：错误使用既有 `apperr.Invalid`（gRPC `InvalidArgument`）；`seckill_activities` 仍只由 Seckill 写；admin UI 不直接写库；promotion 归属 Pricing，不复用本校验。
- **I.5 ADR 分层**：ADR-0053 记录“只支持 1、拒绝 >1、历史不自动改写、发布 gate”的不可逆合同取舍，并澄清 ADR-0017 的 >1 known gap。
- **II.6 人类决定**：Spec/ADR-0053、合入、Release 由 human；本计划不实现直到 human 批准。
- **II.7 高风险独立审查**：实施前 PRE-REVIEW、实现后 CODE-REVIEW；同模型独立上下文可接受；作者不审自己。
- **II.8 审查依据**：审查者读取原始 Spec/ADR、本 plan/tasks/analyze、精确 diff 与真实测试结果。
- **III C1**：不新增跨服务写/outbox/幂等协议；不改变事务边界；发布 gate 在任何副作用前。
- **III C2**：不涉及 PaymentCaptured/OrderSettled/InventoryReady/FulfillmentAllowed 的合并或退款/发货 permit。
- **III C3**：不跨服务包引用；事务/条件 UPDATE 沿用现有 `database/sql`；不改生成物。
- **III C4**：不涉及 AI、用户数据或安全入口；无新管理写权限。
- **IV 验证**：真实 MySQL+Redis、负例断言错误分类/状态不变/0 调用、竞态/重复准入、admin UI 真实组件测试；现有全包回归。
- **V 提交边界**：只提交本 change 的 Spec/ADR/plan/tasks/测试/代码/runbook/索引；审查证据留在 `.tmp/review/`。

## Project Structure

### Documentation (this feature)

```text
specs/0036-seckill-per-user-limit/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/per-user-limit.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md                  # /speckit-tasks（不是本命令创建）
docs/adr/0053-seckill-per-user-limit-contract.md   # ACCEPTED 2026-12-30
docs/runbooks/seckill-per-user-limit.md            # read-only audit + human/operator disposition
docs/runbooks/README.md                            # index
docs/seckill-design.md                             # align the single-item note (not an authority)
```

### Source Code (repository root)

```text
internal/services/seckill/service.go                       # shared exact-1 validation + DRAFT publish gate
internal/services/seckill/service_test.go                  # validation classification/cases
internal/services/seckill/per_user_limit_integration_test.go  # real MySQL+Redis create/update/publish/admission
internal/services/pricing/promotion_per_user_limit_integration_test.go  # real MySQL: promotion still accepts/persists non-1
internal/services/admin/seckill_handlers.go                # read-only verification: existing error passthrough, no code change expected
frontend/apps/admin-web/src/views/promotions/SeckillView.vue   # fixed 1 display; legacy warning/ack; payload 1
frontend/apps/admin-web/src/__tests__/seckillPerUserLimit.spec.ts  # Vitest UI boundary
Makefile                                                   # add the new real-dependency tests to CI integration target
docs/runbooks/seckill-per-user-limit.md                    # audit query, accept/(DRAFT-only) repair record, no non-DRAFT in-place repair
docs/runbooks/README.md
docs/seckill-design.md
docs/adr/0053-seckill-per-user-limit-contract.md
docs/adr/README.md
specs/0004-seckill/spec.md                                 # only at Release: canonical delta merge
```

**Structure Decision**: 沿用现有分层。服务端合同校验留在 seckill service（单一写入方），测试用现有 `internal/services/seckill` 真实依赖 harness；admin UI 只改 `SeckillView.vue`，不触碰 promotion 视图；运维做法写 runbook，不引入新命令/服务。`internal/services/admin`, API client 和生成物不改。

## Design

### 1. Exact-1 service validation

- 在 `internal/services/seckill/service.go` 引入一个包内 predicate/错误构造（例如 `validateSeckillPerUserLimit`），只接受 `perUserLimit == 1`；错误为 `apperr.Invalid("per_user_limit must be 1: seckill supports one item per user per activity")`。`validateFields` 在既有必填/正数/时间校验顺序中调用它；`validateCreate` 与 `UpdateActivity` 继续复用 `validateFields`，所以 Create/Update 共用同一合同。
- 校验必须先于任何写入：`CreateActivity` 在 `createActivity`（INSERT）前调用；`UpdateActivity` 在 `updateActivity` 前调用。因此非 1 的 create/update 即使同时带有重复 campaign+sku、旧 version 或非 DRAFT 行，也返回 `InvalidArgument`，而不是 DB 的 Conflict；不会 INSERT/UPDATE、递增版本、分配库存、预热 Redis 或产生任何 outbox/资格记录。
- 接受的 1 不改变既有创建/更新语义：重复 campaign+sku 仍 Conflict；更新仍仅 DRAFT + version 匹配；库存分配/预热仍属于 Publish，不在 create/update。
- 不改 proto 类型/字段编号/默认值；缺失值继续等于 0 并被拒绝。非整数 JSON 在 BFF 绑定阶段失败，不能构造该 int32 请求；溢出 int32 同样不能进入服务，范围内任意 `>1` 被本条拒绝。

### 2. DRAFT publish gate (and only DRAFT)

- `PublishActivity` 在读取活动、结束时间/状态校验之后，进入 `case statusDraft:` 时，若 `a.perUserLimit != 1` 立即返回 `InvalidArgument`（复用同一 predicate/消息）。该判断位于 `Inventory.AllocateSeckillStock`、`setStatus` 和 `warmup` 之前，故 DRAFT 非 1 的 publish 不改变活动状态/version、不创建/释放库存桶、不写 Redis。
- `statusReady`/`statusActive` 分支保持现状：允许幂等 `AllocateSeckillStock` 与 warmup（历史非 1 记录继续可运行），不改变其资格/库存语义。scheduler 只做 `READY→ACTIVE`（`activateDue`），不把 DRAFT 直接激活，因此没有第二个 DRAFT 发布入口。
- 守卫不改变并发发布已有的 `setStatus` 条件更新（DRAFT→READY/ACTIVE）与幂等细节；新建/更新已不允许产生新的非 1 行。部署兼容性：滚动发布时旧实例仍可能接受非 1 写；在新的服务端校验覆盖全部 seckill 实例前，操作者不得把该 gate 当作新数据已全部收回的依据（Release 记录中确认完整发布）。
- 不把 `>1` clamp 成 1，不自动把 DRAFT 改为 1；操作者必须通过正常 update 显式改到 1，之后才能 publish。

### 3. Legacy data disposition and audit

- 不新增数据迁移、后台 job、自动 UPDATE。历史非 1 行保持原存储值；读取（Get/List）继续返回存储值，由 admin UI 标记 legacy。
- 新建 `docs/runbooks/seckill-per-user-limit.md`，提供只读查询：
  ```sql
  SELECT id, campaign_id, sku_id, warehouse_id, name, status, per_user_limit,
         version, start_at, end_at, updated_at
  FROM seckill_activities
  WHERE per_user_limit <> 1
  ORDER BY status, id;
  ```
  该查询在 release-target 的只读事务中执行；每个候选记录 id、状态、旧值、disposition、operator/human、时间、ticket（模板见 runbook）。不自动接受、不自动修复。
- DRAFT 非 1：必须用正常 `UpdateActivity`（或 admin 编辑表单，显式确认）把值改为 1；成功后 version 递增，随后才可 publish；不得先发布后修正。
- READY/ACTIVE 非 1：运行时 `Reserve` 仍通过 Redis user marker 与 DB 唯一约束只发一个资格、quantity=1，不因存储值获得额外资格。accept 是合法 disposition。**本 change 不提供这些行的原地 repair**：`version` 是 `Reserve` 确定性 token 的 HMAC 输入（`reserve.go` `tokenFor`），修改它会让既有用户的 retry token hash 失配，破坏幂等；`WarmupActivity`/`warmup` 会把 DB available 写回 Redis stock，可能上调 live capacity，违反现有 report-only/不自动上调规则。直接数据库写入是可信边界外的行为，不是受支持 writer；若业务要求非 DRAFT repair，必须另开经批准的 Spec/ADR，定义在途/已发资格、token 身份、静默/对账边界和可执行验证。DRAFT 在准入之前，正常更新版本不涉及已发资格。
- 本 change 的 Release 证据要包含 audit query 结果和逐候选 disposition；若 human 明确豁免 release-target 审计，记录豁免并保留“有引用/未验证”的客观状态，不写成审计通过。

### 4. Admin web contract

- `SeckillView.vue` 创建/编辑表单把“每人限购”从可编辑的 `el-input-number` 改为只读显示 `1 件（每用户每活动仅支持 1 件）`；创建一个活动时 payload 的 `per_user_limit` 始终是常量 1。表单不再能构造/提交其他值。
- 编辑 legacy 非 1 的 DRAFT 行时：保留 `row.per_user_limit` 仅用于展示；显示明确的“旧值 X 不受支持，保存将更正为 1”提示，并要求操作者勾选显式确认后才启用保存。确认状态必须绑定当前打开的对话框/行，`openCreate/openEdit` 每次重置；不得把 A 行的确认带入 B 行或新建会话。保存 payload 仍固定为 1，附带原 `version`；若期间被他人修改，服务端版本冲突失败。未确认时没有 update 请求；服务端对任何非 1 仍独立返回 `InvalidArgument`。
- 列表在非 1 行显示“旧值不受支持”标记；DRAFT 的编辑入口是唯一可在本 change 内把旧值改为 1 的路径。READY/ACTIVE 行没有编辑入口，记录 accept；其存储值 repair 另开 change，不提供 runbook SQL/warmup。
- 不修改 `CampaignsView.vue`、`PromotionsView.vue`、promotion API/types 或任何 promotion 校验；seckill 校验也不复用 promotion 字段逻辑。promotion 的 `per_user_limit` 继续由 Pricing 独立拥有。
- UI 变化只影响 `per_user_limit` 提交边界；campaign/sku/price/stock/time 的现有行为保持。

### 5. Runtime qualification invariant (unchanged)

- `Reserve` 的 Redis Lua user marker（`seckill:{activity}:users`）和 DB `uk_seckill_qualification_user (activity_id,user_id)` 共同保证每用户每活动最多一个资格；每次资格 quantity=1，order command 固定 quantity=1。没有代码读取 `per_user_limit` 来决定多件资格。
- 本 change 不改 `Reserve`/worker/expiry/DLQ，因此 READY/ACTIVE legacy 非 1 行仍最多一个资格；并发/重复准入必须继续只有一次 Redis 库存扣减和一个 durable 资格。用新增真实 MySQL+Redis seam 测试证明该性质，既有恢复/跨服务回归也必须保持。

### 6. Testing and verification

- **Unit (`service_test.go`)**: 保留既有 `TestValidateFields` 有效/无效用例；新增覆盖 `per_user_limit` 为 1/0/-1/2/max int32 的用例，断言 `apperr.CodeInvalidArgument`（映射 gRPC `InvalidArgument`）、消息包含 `per_user_limit must be 1`，并确认校验优先级。
- **Real MySQL+Redis (`per_user_limit_integration_test.go`)**，使用现有 migration chain；新增测试自己执行 fail-closed 环境检查（`TEST_REQUIRE_INTEGRATION=1` 时缺 `TEST_MYSQL_DSN`/`TEST_REDIS_ADDR` 必须失败，不能沿用 `newReconcileEnv` 的静默 skip）：
  1. create/update 非 1（0/-1/2/max）、缺失字段：错误分类为 InvalidArgument；活动行计数、version、bucket/ledger、再无 outbox（该服务无 outbox）、Inventory 调用计数、Redis 写入计数均不变；invalid 请求带重复 campaign+sku 或错误 version 时仍返回 InvalidArgument（命中校验分支，而非后续 Conflict）。
  2. create/update=1 成功；legacy DRAFT=2 用 1 更新成功并递增 version；新 create=2 始终拒绝。
  3. DRAFT legacy=2 的 `PublishActivity`：InvalidArgument，状态仍 DRAFT、version 不变、Inventory 分配/释放调用 0、Redis warmup key 不存在。正向控制：DRAFT=1 仍能成功 publish/warmup；READY/ACTIVE legacy=2 仍能走既有幂等预热（不因 gate 回归）。
  4. 同一 ACTIVE legacy=2 活动、同一用户并发/重复 `Reserve`：恰好一个资格行、Redis stock 只扣一次、其余返回已有资格/既有错误而非额外资格；库内用户 marker/token 与 DB 唯一证据一致。MQ 可为 nil（publish deferred）以隔离无关发布；Inventory Hold 使用可计数成功 stub，但资格/库存核心用真实 MySQL+Redis。
  5. 只读审计：种子插入 DRAFT/ACTIVE 非 1 行与 limit=1 行，执行 runbook 的查询，确认只列出非 1 候选且不改数据。
- **Inventory seam**: 用计数 stub 证明负例 0 Allocate/Hold 等；正向控制使用只实现本测试所需成功行为的 stub。若测试通过 stub 而真实 Inventory 行为可能变化，回归依赖现有 `make test-integration` 的 inventory/seckill 线路。
- **Frontend Vitest (`seckillPerUserLimit.spec.ts`)**: mock `adminApi`+ElementPlus+VueQuery；用真实组件挂载（不是只测提取函数）。**必须先在 HEAD 产生红测试**：创建表单渲染固定 1 且不存在可编辑的 `per_user_limit` 控件；仅检查默认 payload=1 不够（HEAD 已默认 1）。创建/编辑请求 payload 始终 `per_user_limit: 1`；legacy 行显示旧值提示、未确认不能保存/无 update 调用，确认后调用 update 且仍发送 1 与原 version；普通行不出现 legacy 提示；列表对 legacy 行显示不受支持；打开 legacy A 确认后取消，再打开 legacy B（或新建），确认状态必须为未确认、保存不可用。服务端对任何非 1 的独立拒绝由 T004/T006 覆盖。
- **Promotion regression**: 不改 Pricing production/促销 UI/API/types/既有测试；新增 `internal/services/pricing/promotion_per_user_limit_integration_test.go` 用真实 MySQL migrations（同样的 `TEST_REQUIRE_INTEGRATION` fail-closed 环境检查）证明 `CreateCampaign` 与 `CreatePromotion` 仍接受并持久化 `per_user_limit` 非 1 值（例如 2/3），并运行现有 pricing 测试与 admin-web 测试/typecheck。这样 FR-008 的“promotion 字段不变”有真实依赖证据，不以“没有改文件”代替测试；该测试只证明独立行为未被本 change 影响，不改变 promotion 语义。
- **CI**: 在 `Makefile` 的 integration target 增加 seckill-limit 的真实 MySQL+Redis 行（`-race`），并确保 `TEST_REQUIRE_INTEGRATION` 在该行缺失依赖时失败；新测试文件同样在缺环境时按仓库惯例 skip/fail，避免假绿。
- **实现顺序（high-risk）**：先写新行为的失败测试（unit validation、real publish gate、Vitest），确认失败后再实现；runtime 单件回归测试是既有行为的保护，不是新行为的 red seam。实现后 code review 前，seckill 全包 `-race`、新测试连跑两次、Inventory/跨服务相关回归、frontend test/typecheck、`gofmt`/`go vet`、governance check。

### 7. Human gates, reviews, Release

- 本计划/ADR 于 2026-12-30 经 human 批准（SPEC-0036 1.0.0、ADR-0053、风险分级；T002）。独立 PRE-REVIEW R1 FAIL 由 R2 PASS 关闭，human approval 已记录；实现与独立 CODE-REVIEW 均 PASS。Release 已于 2026-12-30 完成（`SECKILL-PER-USER-LIMIT-01-R1`）；human 豁免 release-target 审计；`SECK-LIMIT-06` 保持有引用；完整实例切换证据未由作者验证，Release record 记录限制；canonical 已合并入 SPEC-0004 v1.4.0。
- 高风险流程：独立 PRE-REVIEW（R1 FAIL → R2 PASS，无 blocker）与 human approval 已记录；实现后独立 CODE-REVIEW PASS（无 blocker）。审查证据留在 `.tmp/review/SECKILL-PER-USER-LIMIT-01/`，不提交。
- Release（2026-12-30）已更新 SPEC-0004 的 canonical delta（§3.1、§4.2/§4.4、§8、§9、§10、§11、§13 Release record）、旧 AC-SECK-06/13 historical 与 admin UI change record（保留在 SPEC-0036）；完整实例切换证据未由作者验证，Release record 记录该限制与 human 审计豁免；不把新实例 gate 写成 DB 级强制。
- 不提交 `.tmp` 审查/证据；不 push；不绕过 human 的合入/Release 决定。

## Out of Scope

- 实现 `per_user_limit>1` 的多资格/多件、按用户多订单、多 SKU/campaign 级共享限购、分仓/库存重分配。
- 修改 promotion campaign/rule 的 `per_user_limit`、促销 UI、促销 API/types 或既有测试语义（新增独立 regression test 不属于修改 promotion 行为）。
- 修改 Reserve/Worker/Expiry/DLQ/消费者状态机、Order/Payment/Inventory 行为或恢复协议。
- 新增 schema/migration/proto/event、数据库 CHECK 约束、自动数据修复 job、operator SQL 写路径、READY/ACTIVE 原地 repair 或新的管理写权限。
- 目标环境是否已有 legacy 非 1 行的实际数量与逐行 disposition（由 human/operator 在 Release 门禁记录；若被豁免，明确保持未验证/有引用）。

## Complexity Tracking

无 Constitution Check 违规项；本 change 不新增例外、不需要临时 flag 或迁移。
