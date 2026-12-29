---
id: SPEC-0036
title: Seckill per_user_limit 单件合同
status: approved
version: 1.0.0
updated_at: 2026-12-30
owner: lead
approved_by: human
approved_at: 2026-12-30
change_id: SECKILL-PER-USER-LIMIT-01
domain: seckill
supersedes: []
superseded_by: null
adr: [0017, 0053]
---

# Feature Specification: Seckill per_user_limit 单件合同

**Feature Branch**: `0036-seckill-per-user-limit`
**Created**: 2026-12-30
**Status**: Approved 1.0.0（human 2026-12-30 approved；merged 2026-12-30 Release `SECKILL-PER-USER-LIMIT-01-R1`；release-target audit waived by human）
**Input**: Human objective 2026-12-30: 在完成资格恢复后，按 Spec Kit 处理 `per_user_limit` 的“单件合同”。SPEC-0004/ADR-0017 已说明当前系统每个用户每个活动最多得到一个资格（quantity=1），`per_user_limit>1` 从未实现。本 change 把支持范围明确收敛为单件：seckill activity 的 `per_user_limit` 只允许 1；不再把它作为未实现的多件承诺。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0004](../0004-seckill/spec.md) §3.1 / AC-SECK-06 | seckill activity 创建/更新只接受 `per_user_limit=1`；0、负数与 >1 均拒绝且不写状态；不再表述为“只校验 >0” | merged 2026-12-30 in Release `SECKILL-PER-USER-LIMIT-01-R1`；旧 AC-SECK-06 historical → §4.4 SECK-LIMIT-01/04 |
| MODIFIED | SPEC-0004 §4.2/AC-SECK-13、§9 Gap 1 | `per_user_limit>1` 从“未实现的多件能力”明确为“不支持并拒绝的新写入”；历史非 1 记录进入只读审计，不自动改写；DRAFT 经正常更新到 1，READY/ACTIVE 只接受 disposition 记录、其存储值 repair 不在本 change 范围；旧 AC historical/superseded by 新合同 | merged 2026-12-30 in Release `SECKILL-PER-USER-LIMIT-01-R1`；旧 AC-SECK-13 historical → §4.4 SECK-LIMIT-01/03 |
| ADDED | 本 change 验收表 | 新增 SECK-LIMIT-01..06，覆盖 API 校验、admin UI、legacy 审计/发布阻断、并发资格唯一性、promotion 字段不受影响，以及单列的 release-target 人工 disposition | merged 2026-12-30 in Release `SECKILL-PER-USER-LIMIT-01-R1` |
| ADDED | admin web seckill 活动表单（无独立 canonical；遵循 admin/API 权限边界） | 秒杀活动的“每人限购”固定为 1，不允许提交其他值；legacy 非 1 活动显示需修正提示 | change record retained in SPEC-0036；no independent canonical；不改 promotion campaign/rule 的 per_user_limit |

本 change 不新增独立 canonical；delta 已于 2026-12-30 合并到 [SPEC-0004](../0004-seckill/spec.md) v1.4.0。本 change packet 保留为历史；现行 canonical 行为以 SPEC-0004 为准。

## Clarifications

### Session 2026-12-30（作者建议，随 Draft 交 human 决定）

- Q: 是否实现 `per_user_limit>1` 的多件/多资格？ → A: 不实现。当前产品与数据模型是单 SKU、每资格 quantity=1、每用户每活动一个资格；本 change 只把已经存在的单件行为写清楚并拒绝虚假的多件配置。
- Q: 已有存储中 `per_user_limit` 非 1 的活动怎么办？ → A: 不自动改写数据，不声称这些值是支持的；进入只读审计并由 human/operator 逐行记录 disposition。DRAFT 仍非 1 的活动不得发布，必须经正常更新（版本条件）改为 1 后才能发布；READY/ACTIVE 历史记录仍按现行每用户一个资格运行，不能因此获得额外资格。本 change 不支持原地修改 READY/ACTIVE 的存储值（其 `version` 参与准入 token HMAC，且现有 warmup 会重写 Redis 库存）；若必须 repair，需另开经批准的 Spec/ADR，明确在途/已发资格、token 身份、静默/对账边界和验证。
- Q: 重复提交 `per_user_limit=1` 或使用历史记录原值更新？ → A: 创建/更新请求只接受 1；历史 DRAFT 非 1 必须先显式改为 1 才能保存/发布。若请求携带非 1（包括从旧表单回显的值），必须拒绝并保持原记录/版本不变。
- Q: 是否修改 promotion campaign/rule 的 `per_user_limit`？ → A: 不修改。促销/优惠券的同名字段有独立语义；本 change 仅约束 seckill activity。
- Q: 是否新增表、列或 proto 字段？ → A: 不新增。复用既有必填字段，只改变其支持的取值和校验/展示。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Admin 无法配置不存在的“每人多件” (Priority: P1)

运营创建或编辑秒杀活动时，秒杀只支持每用户一个资格、每资格一件。`per_user_limit` 固定为 1；输入 0、负数或大于 1 都会被明确拒绝，不能创建/更新活动，也不能留下版本或 outbox 变化。历史记录如果仍是非 1 值，必须被标为 legacy 并先在可编辑状态修正。

**Why this priority**: 目前 API 接受任意正数，但运行时始终只发一个资格；这会让运营误以为配置了每人多件。先把写入口收紧，才不会继续制造错误配置。

**Independent Test**: 通过真实 API/MySQL 创建与更新 seckill activity：`per_user_limit=1` 成功；0、-1、2 返回明确的 InvalidArgument 且 0 活动写入/版本变化/outbox。管理员 UI 的秒杀表单不能提交其他值；legacy 非 1 行显示修正提示。

**Acceptance Scenarios**:

1. **Given** 合法的 seckill activity 创建请求且 `per_user_limit=1`，**When** 管理员创建，**Then** 活动创建成功并保存为 1。
2. **Given** 创建请求的 `per_user_limit` 为 0、负数或大于 1，**When** 管理员提交，**Then** 请求被拒绝（InvalidArgument）且没有活动、版本或 outbox 变化。
3. **Given** 已存在 DRAFT 活动的 `per_user_limit` 为 2，**When** 管理员打开编辑，**Then** 页面明确显示该旧值不受支持且必须改为 1；未改为 1 时保存被拒绝。

---

### User Story 2 - 顾客仍按每用户一个资格购买单件 (Priority: P1)

收银/下单路径仍只允许每个用户在每个秒杀活动得到一个资格、一个数量单位。单件合同不改变库存、订单、支付或恢复协议；并发请求也不会因为字段值或表单变化而多发资格。

**Why this priority**: per_user_limit 是购买资格的业务边界；收紧配置不能破坏单件购买或造成重复资格。

**Independent Test**: 对单个 ACTIVE 活动并发/重复准入，同用户只得到一个资格、一次扣减；既有单件订单/支付/恢复测试保持通过。

**Acceptance Scenarios**:

1. **Given** 一个可售 ACTIVE 活动，**When** 同一用户重复或并发请求准入，**Then** 最多得到一个有效资格，库存最多扣一次。
2. **Given** 一个历史 `per_user_limit>1` 的 ACTIVE 活动，**When** 用户准入，**Then** 仍最多得到一个资格，不能获得额外购买资格。

---

### User Story 3 - 历史非 1 配置可被发现而不会被静默改写 (Priority: P2)

运维/管理员可以在 Release 审计中找出历史 `per_user_limit` 非 1 的活动。系统不自动改数据库、不把非 1 当作已支持；DRAFT 非 1 不能发布，DRAFT 只能经正常更新到 1；ACTIVE 历史行不发生额外授权，operator/human 记录 accept（READY/ACTIVE 的存储值 repair 另开 change，不在本 change 内完成）。

**Why this priority**: 已有数据不应被静默重写，也不能在只读响应里被误读为支持多件。

**Independent Test**: 预置 DRAFT/ACTIVE 的非 1 记录，运行只读审计查询和发布路径；DRAFT 发布被拒绝且 0 状态变化，ACTIVE 行保持可查询但不获得额外资格；审计能列出全部候选并记录人工决定。

**Acceptance Scenarios**:

1. **Given** DRAFT 活动的 per_user_limit 非 1，**When** 管理员尝试发布，**Then** 发布被拒绝且活动状态/库存/outbox 不变。
2. **Given** Release 目标库有历史非 1 活动，**When** 运行只读审计，**Then** 每个候选被列出，不自动改为 1；human/operator 记录 accept，或对 DRAFT 经正常更新 repair；READY/ACTIVE 的存储值 repair 不在本 change 范围。

### Edge Cases

- `per_user_limit=0`、负数、最大整数值溢出、非整数输入：写入必须拒绝；不得复用旧值/默认值静默成功。
- DRAFT 活动从旧表单回显非 1，管理员不改就保存/发布：必须拒绝并保持原版本/状态。
- 历史 ACTIVE/READY 非 1 活动不能编辑时：仍按现行每用户一个资格运行；进入 Release 审计，不能自动降级/激活/暂停。
- 同一请求重复提交 `per_user_limit=1`：创建仍按既有幂等/唯一约束处理，更新仍按 DRAFT+version 规则处理，不产生第二活动。
- admin UI 的客户端校验不可信：服务端必须独立拒绝非 1。
- promotion campaign/rule 的 `per_user_limit` 是独立字段：不得被本 change 的校验/UI 改动影响。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `CreateSeckillActivity` 和 `UpdateSeckillActivity` MUST 只接受 `per_user_limit=1`；0、负数、>1 或缺失必须返回明确的 InvalidArgument，且 MUST NOT 有活动/版本/库存/outbox/Redis 写入。
- **FR-002**: 服务端校验先于创建/更新写入；重复 campaign+sku、DRAFT-only、version 冲突、库存分配/预热等既有语义保持不变。客户端校验不是授权来源。
- **FR-003**: seckill 领域 MUST 只承诺单 SKU、每资格 quantity=1、每用户每活动最多一个资格；MUST NOT 宣称或实现 `per_user_limit>1` 的多件/多资格。
- **FR-004**: 历史存储的 `per_user_limit` 非 1 MUST 不被自动改写。DRAFT 非 1 活动 MUST 不能发布，DRAFT 只能经正常更新改为 1；ACTIVE/READY 历史活动 MUST 不因此获得额外资格，且必须可被只读审计发现并由 human/operator 记录 accept 或（仅 DRAFT）通过正常更新 repair。本 change MUST NOT 提供 READY/ACTIVE 存储值的原地 repair 路径；其 repair 需另开经批准的 Spec/ADR。
- **FR-005**: admin web 的秒杀活动创建/编辑表单 MUST 把 `per_user_limit` 固定为只读 1（不得提供可编辑控件、不可提交其他值），并在旧行非 1 时显示不受支持/需修正；legacy 保存必须显式确认，且确认状态 MUST 绑定当前打开的对话框/行、不得带入另一个创建或编辑会话；编辑保存必须由服务端再次校验。
- **FR-006**: 本 change MUST NOT 改变 promotion campaign/rule 的 `per_user_limit` 语义、促销规则 UI 或库存/订单/支付/资格恢复协议。
- **FR-007**: 不新增表、列、proto、事件或迁移；既有默认值 1 保持；rollback 仅恢复校验/UI 行为，不改写历史数据。
- **FR-008**: 真实依赖测试 MUST 覆盖 API 校验、admin UI 提交边界、DRAFT 非 1 发布阻断、重复/并发准入最多一资格、promotion 字段不变。高风险审查和 Release gate 由 human 决定。

### Key Entities

- **Seckill activity**：`per_user_limit` 是必填的兼容字段；支持值仅为 1；不表示多件容量。
- **Seckill qualification**：每 `(activity,user)` 最多一个；每资格 quantity=1；由 Redis 用户标记与 DB 唯一约束保护。
- **Promotion campaign/rule**：拥有独立的 `per_user_limit` 字段与语义，不属于本 change 的修改范围。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 对 `per_user_limit` 为 0、负数和任意 >1 的创建/更新请求，100% 返回拒绝且 0 活动/版本/outbox/库存/Redis 变化。
- **SC-002**: 被接受的新建/更新的 seckill activity 中，100% 的 `per_user_limit` 等于 1。
- **SC-003**: 对同一用户同一活动的并发/重复准入，始终最多产生一个有效资格和一次库存扣减；既有单件购买/恢复回归保持通过。
- **SC-004**: 管理员 UI 无法提交非 1 配置；历史非 1 活动可被审计发现，DRAFT 非 1 的发布尝试 100% 被拒绝且 0 状态变化。
- **SC-005**: promotion 的 `per_user_limit` 行为和既有测试保持不变；新增独立真实 MySQL 回归证明其仍接受并持久化非 1 值；无 schema/proto/事件迁移。

## Assumptions

- 产品当前唯一支持形态是单 SKU、单件；不在此 change 实现 `per_user_limit>1` 的多资格、多数量、分仓或库存重分配。
- 历史数据非 1 是未受支持配置，不等同于购买授权；不自动迁移/改写，Release 审计由 human/operator 决定。
- 本 change 不提供 READY/ACTIVE 非 1 存储值的原地 repair；`version` 是 `Reserve` 的确定性 token 输入，且 `WarmupActivity`/`warmup` 会重写 Redis stock，不能作为“无副作用”的字段修复。此类 repair 需要新的 Spec/ADR 及 token/库存证据；本 change 只接受 READY/ACTIVE 的 audit disposition，DRAFT 通过正常更新修复。
- 现有 Redis 用户标记、qualification 唯一约束、订单数量=1 和恢复协议保持；本 change 不重开它们的语义。
- promotion campaign/rule 的 per_user_limit 有独立 owner/语义，本 change 不触碰。
- admin UI 变更遵循现有 admin/API 权限边界；服务端校验是最终权威。
- SC-004 的服务端 `/100%` 语义在全部 seckill 实例都运行新校验/发布门禁后成立；滚动发布中旧实例仍可能接受非 1 写入，不能把新实例的 gate 当作数据库级强制。Release 证据须记录完整实例切换（见 plan/runbook）。

## 项目验收与契约约定

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| SECK-LIMIT-01 seckill activity 创建/更新只接受 `per_user_limit=1`；0/负数/>1 返回 InvalidArgument 且 0 活动/版本/outbox/库存/Redis 变化 | 已验证 | test | `internal/services/seckill/service_test.go:TestValidateFieldsPerUserLimitExactlyOne`；`internal/services/seckill/per_user_limit_integration_test.go:TestSeckillPerUserLimitCreateRejectsNonOne,TestSeckillPerUserLimitUpdateRejectsNonOne,TestSeckillPerUserLimitValidCreateUpdateAndLegacyDraftCorrection` | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-02 admin web 秒杀表单固定为 1、不可提交其他值；legacy 非 1 显示不受支持/需修正，客户端校验不能替代服务端 | 已验证 | test | `frontend/apps/admin-web/src/__tests__/seckillPerUserLimit.spec.ts`（4 个挂载组件用例：固定只读 1/无可编辑控件、legacy 确认与重置、创建 payload=1、列表标记）；服务端独立拒绝见 SECK-LIMIT-01 | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-03 DRAFT 非 1 发布被拒绝且 0 状态变化；ACTIVE 历史非 1 不获得额外资格；只读审计查询列出全部非 1 候选且不改写数据 | 已验证 | test; contract | `internal/services/seckill/per_user_limit_integration_test.go:TestSeckillPerUserLimitPublishGate,TestSeckillPerUserLimitLegacyAdmission,TestSeckillPerUserLimitLegacyAuditQuery`；`docs/runbooks/seckill-per-user-limit.md` | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-04 并发/重复准入每用户每活动最多一个资格、一次库存扣减；单件购买/恢复回归保持 | 已验证 | test | `internal/services/seckill/per_user_limit_integration_test.go:TestSeckillPerUserLimitLegacyAdmission`；既有 seckill worker/recovery/expiry 真实依赖回归（review evidence；未修改这些协议） | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-05 promotion campaign/rule 的 per_user_limit 行为、UI 和既有测试不受影响；新增独立真实 MySQL 回归证明 promotion 仍接受并持久化非 1 值；无新 schema/proto/event/migration | 已验证 | test; contract | `internal/services/pricing/promotion_per_user_limit_integration_test.go:TestPromotionPerUserLimitRemainsAccepted`；base/diff scope check 无 promotion production/UI/API/user-visible contract 改动、无 schema/proto/event/migration | reviewer-limit-code / 2026-12-30 |
| SECK-LIMIT-06 Release 目标库只读审计为每个 legacy 非 1 候选记录 human/operator accept（DRAFT repair 仅经正常更新；READY/ACTIVE 存储值 repair 不在本 change 范围、需另开 change）；或记录 human 明确豁免；豁免不得写成已验证 | 有引用 | contract | `docs/runbooks/seckill-per-user-limit.md`；T021；human 2026-12-30 explicitly waived release-target audit（not executed）；per-candidate dispositions not done | reviewer-limit-code / 2026-12-30；human waiver 2026-12-30 |
