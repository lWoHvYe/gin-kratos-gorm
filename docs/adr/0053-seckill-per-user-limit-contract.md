# ADR-0053: Seckill per_user_limit 单件合同

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-30**（human approved Spec+ADR and high-risk classification；Release `SECKILL-PER-USER-LIMIT-01-R1`；release-target audit waived by human） |
| Change ID | `SECKILL-PER-USER-LIMIT-01` |
| Tier | 高风险（human 2026-12-30 confirmed：库存/资格入口的配置与发布门禁） |
| Date | 2026-12-30 |
| Deciders | human（2026-12-30 approved Spec+ADR）；lead（作者） |
| Related Spec | [SPEC-0036](../../specs/0036-seckill-per-user-limit/spec.md) |
| Related | [SPEC-0004](../../specs/0004-seckill/spec.md) §3.1/AC-SECK-06/13/§9 Gap 1、[ADR-0017](0017-seckill-admission-queue.md)、[ADR-0052](0052-seckill-qualification-recovery.md) |
| Integration owner | Seckill service；admin-web 为调用方 |

## 背景

现有 `CreateSeckillActivity`/`UpdateSeckillActivity` 只校验
`per_user_limit > 0`（`internal/services/seckill/service.go` 的
`validateFields`），并把任意正数存入 `seckill_activities.per_user_limit`。
但运行时从未实现多件：准入 Lua 只以每用户每活动一个 user marker 发一个
资格，DB 有 `uk_seckill_qualification_user (activity_id, user_id)`，订单命令
和 Worker 的 quantity 固定为 1；没有任何运行时代码读取该字段来决定多资格。
admin-web 的秒杀表单仍允许输入任意 >=1 的值。于是运营可以保存“每人 2 件”
的配置，系统却只给 1 件；这是 SPEC-0004 AC-SECK-13/§9 Gap 1 与 ADR-0017
记录的 known gap。

本 change 把这个未实现的能力从“可配置但未兑现”收敛为明确的单件合同：
只接受 1，其他值拒绝；不实现 `per_user_limit>1`。同时必须处理已有非 1
历史行：不能静默改写，不能让 DRAFT 非 1 发布，不能让 ACTIVE/READY 历史行
因此获得额外资格，必须可审计并由 human/operator 记录 disposition。本 ADR
不涉及支付通道、库存算法、跨服务状态机或恢复协议；ADR-0052 继续有效。

## Clarify decisions

| question | decision | owner | status | approved_by | date |
|---|---|---|---|---|---|
| 是否实现 `per_user_limit>1` 的多件/多资格 | 不实现；seckill 只承诺单 SKU、每资格 quantity=1、每用户每活动一个资格 | author | closed | human | 2026-12-30 |
| Create/Update 接受哪些值 | 只接受 `1`；0、负数、缺失（proto 默认 0）、>1 均 `InvalidArgument`，在写入前拒绝 | author | closed | human | 2026-12-30 |
| 已有非 1 存储值 | 不自动改写；DRAFT 必须经正常更新改为 1 后才能发布；READY/ACTIVE 运行时仍按一个资格运行，审计后记录 accept（非 DRAFT 原地 repair 不在本 change，需另开带 token/库存协议的 change） | author | closed | human | 2026-12-30 |
| DRAFT 非 1 的发布 | `PublishActivity` 在任何 Inventory/Redis/状态写前拒绝；只限制 DRAFT，READY/ACTIVE 历史行保持既有幂等预热/恢复 | author | closed | human | 2026-12-30 |
| Admin UI 与 promotion | seckill 表单固定显示并提交 1，legacy 非 1 需明确提示/确认；promotion campaign/rule 的独立 `per_user_limit` 不改 | author | closed | human | 2026-12-30 |
| 是否新增 schema/proto/event/迁移 | 不新增；只有一个已有字段的取值范围/错误合同变化，以及 admin UI 行为 | author | closed | human | 2026-12-30 |

## 决策

1. **seckill activity 的 `per_user_limit` 只有合法值 1。** 服务端创建/更新
   在 `validateFields` 处返回 `InvalidArgument`（`apperr.Invalid`，消息包含
   `per_user_limit must be 1`），且必须先于任何活动写入/版本递增/Inventory/
   Redis/资格或消息副作用。校验复用同一 predicate 给 Create、Update 和
   Publish 的 DRAFT gate，避免错误分类漂移。接受值 1 的既有重复 campaign+sku、
   DRAFT-only、version、发布语义不变；不得 clamp 或回退旧值。
2. **DRAFT 发布门禁在副作用前。** `PublishActivity` 是唯一把 DRAFT 变为
   READY/ACTIVE 的路径；在 DRAFT 分支、`AllocateSeckillStock` 之前检查存储
   值为 1。READY/ACTIVE 历史非 1 行允许既有幂等分配/预热，不因本 gate 被
   破坏，也不获得额外资格；`activateDue` 只做 READY→ACTIVE，不绕过本 gate。
3. **历史数据不是新的多件授权。** 不自动迁移/改写。DRAFT 非 1 只能通过正常
   update（version 条件）或 admin 表单确认改到 1，之后才可发布。READY/ACTIVE
   仍按每用户每活动一个资格/quantity=1 运行；Release 审计列出所有非 1 行，
   human/operator 逐行记录 accept 或（仅 DRAFT）通过正常更新 repair。**本
   change 不提供 READY/ACTIVE 存储值的原地 repair 路径。** 这些行的
   `version` 是 `Reserve` 确定性 token 的 HMAC 输入，改动会改变既有用户的
   token hash 并破坏重试幂等；现有 `WarmupActivity`/`warmup` 会把 DB
   available 写回 Redis stock，不是安全的 metadata-only 刷新。任何非 DRAFT
   repair 必须另开经批准的 Spec/ADR，定义在途/已发资格、token 身份、
   静默/对账边界和可执行验证；不能以 operator SQL 或 warmup 替代。
   DRAFT 在任何准入之前，版本条件更新不涉及已发资格。若 human 豁免目标环境
   审计，只能记录豁免，不能把审计/逐行决定写成已完成。
4. **Admin UI 只展示并提交 1。** seckill 表单的每人限购变为只读 1；打开 legacy
   非 1 DRAFT 编辑时显示存储旧值不受支持，要求操作者显式确认后才启用保存；
   确认状态必须绑定当前打开的对话框/行，不能带入另一个创建或编辑会话；
   保存 payload 仍恒为 1，并带原 version。客户端的提示/确认不替代服务端校验。
   列表标记 legacy 非 1 行；READY/ACTIVE 不能在本 change 内编辑，按 runbook
   处理。promotion campaign/rule 的独立字段、production/UI/API/types 和
   既有测试语义不变；新增独立真实 MySQL 回归证明其仍接受非 1 值，作为
   隔离证据，不改变 promotion 行为。
5. **运行时单件不变量保持不变。** Redis users/tokens marker 与 DB 唯一约束
   继续限制一个用户在一个活动的一个资格，quantity=1；本 change 不改
   Reserve、Worker、expiry、DLQ、Order、Inventory、Payment 或恢复协议。
6. **无 schema/proto/event/迁移。** 不添加 DB CHECK、迁移或数据修复 job。兼容性
   的边界是完整发布所有 seckill 实例：滚动部署期间旧实例仍可能接受非 1 写，
   Release 需要记录新校验已覆盖全部实例（这不是 DB 层强制）。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| `seckill_activities.per_user_limit` | Seckill Create/Update（admin UI 仅经 API/BFF 调用）；**无其他受支持 writer** | 新建只写 1；DRAFT 历史非 1 可经正常 update 写 1；DRAFT 发布门禁只读校验 | 非 1 历史值不被自动重写；READY/ACTIVE 原地 repair 不在本 change；不是可配置的多件能力 |
| `seckill_activities.status` | Seckill | 既有 DRAFT→READY/ACTIVE、READY→ACTIVE、暂停/结束/售罄路径 | 既有终态；本 change 不改转换图 |
| `seckill_qualifications` / Redis markers | Seckill Reserve/Worker/Expiry（既有） | 既有资格生命周期 | 本 change 不新增迁移 |
| promotion campaign/rule `per_user_limit` | Pricing | 既有独立语义 | 不属于本 change |
| stock bucket/ledger | Inventory | 既有 Allocate/Release/Hold 协议 | 本 change 不改 |

非法迁移/错误：非 1 的 Create/Update/Publish 在写入/外部调用前返回
`InvalidArgument`；历史 READY/ACTIVE 非 1 仍可运行但不获额外资格；DRAFT
非 1 发布被拒绝并需先修正。没有新增状态字段或“quarantine”状态，避免把
legacy 配置与运行时资格状态揉在一起。

直接数据库写入不在可信应用边界内，**不是**本 change 的受支持 repair 路径；
若发生并改变 `version`/token 身份或 Redis stock，视为越界操作/事故，需要
单独审计和经批准的修复 change，不能由 runbook 或部署步骤洗成正常流程。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 本地提交后崩溃 | Create/Update 先校验后单条 INSERT/UPDATE；校验失败无写入。正常提交后值必为 1；进程崩溃不产生新中间状态 | 既有 admin 操作者重试 | 既有 campaign+sku 唯一、DRAFT/version 条件；无非 1 的成功写入 | 真实 MySQL 测试：拒绝后行/version 不变；成功=1 |
| RPC 成功后崩溃（Inventory/Redis） | DRAFT 非 1 在 RPC 前被拒，无 RPC 可成功；READY/ACTIVE legacy 沿用既有发布/预热恢复 | 既有 PublishActivity/重试逻辑 | 既有 Allocate/warmup 幂等；gate 在调用前 | 计数 stub 证明拒绝时 Allocate/Hold 0 次；正向控制通过 |
| 重复/乱序/延迟 | 重复 Create 按唯一约束 Conflict；重复/迟到 Update 按 DRAFT/version；重复 Publish 为既有幂等路径。校验为纯比较，不因重试变化 | Seckill 既有 owner；admin 操作者 | 既有唯一约束/version；资格 `(activity_id,user_id)` | 真实 DB/Redis 测试；并发/重复准入单资格 |
| 取消/确认竞态 | 不适用：本 change 不涉及 Order/Payment/取消/确认状态 | 既有 Order/Inventory/Payment owner | 既有协议不变 | 非目标；现有恢复回归保持 |
| 外部重放缺失 | 不适用：不新增事件、消费者或 outbox | 既有 qualification republisher/runbook | 既有 `published_at` 恢复；本 change 不改 | 现有 recovery 回归 |

**滚动发布窗口（补充）**：新版本全部生效前，旧实例仍可能写非 1。发布门禁
读取存储值，因此 Release 必须确认所有 seckill 实例已切换；在此之前不把
gate 当作数据库范围强制，已发布活动的 READY/ACTIVE 幂等恢复不受影响。

## 备选与否决

- **实现 `per_user_limit>1`**：否决。需要多资格/多数量/订单/库存/恢复的
  完整新协议与数据模型，超出本 change 的 outcome；SPEC-0036 明确排除。
- **把 >1 静默 clamp 为 1**：否决。会吞掉运营的无效配置，让请求“成功”但
  与输入不一致，失去可审计性。
- **只改 admin UI 或只记录告警**：否决。直接 gRPC/HTTP 调用仍可制造假配置；
  客户端不是权威，告警不能阻止 DRAFT 被发布。
- **自动 UPDATE 所有历史值**：否决。Spec 要求不自动改写；历史配置是人工
  审计对象，且没有安全自动修复所需的业务证据。
- **READY/ACTIVE 原地修复/“修完再 warmup”**：否决。`version` 参与准入 token
  HMAC，修改会让已发资格的 retry 查不到原 token hash（可能触发新 hold/
  库存扣减后 compensating error）；`WarmupActivity` 会重写 Redis stock，
  可能把库存上调，违反现有 report-only/不自动上调的 canonical 规则。该路径
  需要独立的 token/库存/静默设计，不是本 change 的收尾步骤；因此本 change
  只接受 READY/ACTIVE 的 audit disposition。
- **只允许 per_user_limit=1 后删除字段/加 DB CHECK**：否决。proto/DDL 兼容
  与历史行会扩大变更；本 change 用服务端权威校验和审计，不新增迁移。
- **禁止 READY/ACTIVE legacy 的一切操作/强制降级**：否决。它们已发布，
  运行时只发一个资格；阻断会破坏恢复/预热，且不能增加保护。DRAFT 才是可
  阻止的新发布入口。
- **用锁/if/默认 flag 局部修补**：本 change 没有并发状态或协议需要新锁；
  校验为纯函数 + 既有条件写入。引入 flag 会留下永久双路径，故不做。

## 反模式自省

- 没有把多个状态揉进一个字段：`per_user_limit` 是配置，不是资格/订单状态；
  legacy 只作为存储值被审计，不新增“legacy”状态位。
- 同一路径没有 2 处以上互斥状态分支：Create/Update 共享校验；Publish 只在
  DRAFT 分支检查存储值；READY/ACTIVE 既有分支不变。
- 没有把当前实现当设计：本 ADR 明确运行时单件是合同，不把旧 UI 的 >1
  输入当作能力；也不以“当前代码没读这个字段”替代对未来多件协议的决策。
- 兼容期不是默认切换/永久 flag：没有 flag、没有默认值切换、没有自动收口
  任务；历史非 1 仅存在直到 human/operator disposition（DRAFT 正常更新
  repair，READY/ACTIVE accept 或另开 change）。
- 没有半成品多件协议路径：不解析/存储 >1，也不建立多资格结构。

## 假设与不确定性

- `per_user_limit` 只由 admin BFF/服务路径写；未发现第二个应用写入方。
  本 change 不授权任何 operator SQL/第二 writer；直接数据库写入不在可信
  应用边界内，若执行了改变 `version`/Redis 的操作，需按事故/另行批准的
  change 处理。
- 运行时路径不读取该字段来决定资格/数量；若未来读取，必须重新设计并更新
  本 ADR/测试，不能沿用本合同的假设。
- 目标环境历史非 1 行的数量、状态分布、是否需要后续 repair change 未知；
  由 Release-target 只读审计和逐行 disposition 确定。本次不假设为 0，
  也不自动修复或原地修复 READY/ACTIVE。
- 滚动部署可能短暂存在旧版本写入；是否必然有混合版本由部署流程决定，
  因此 Release 记录完整发布证据，不以本 ADR 声称 DB 强制。

## 兼容/回滚

- **接口**：gRPC/HTTP 字段与类型不变；只改变已接受取值范围。此前使用非 1
  的创建/更新客户端会收到 `InvalidArgument`，这是有意的合同收紧，发布
  notes 需说明。admin-web 新表单发送 1，旧服务也可接受。
- **数据**：不写历史、不新增列/index/CHECK，因此部署/回滚都不需数据迁移；
  历史非 1 行保持原样，运行时本就只发一个资格。
- **部署**：服务端与 admin-web 均可独立部署；建议先完成所有 seckill 实例
  的新校验，再依赖 DRAFT gate。旧 UI + 新服务会收到明确的 InvalidArgument；
  新 UI + 旧服务仍发送 1，行为兼容。
- **回滚**：回滚代码会重新接受 >0（旧行为）；不回滚/不自动改写历史配置。
  回滚边界是恢复校验/UI/错误合同，不影响已经在运行的资格/订单/库存数据。
  回滚后 READY/ACTIVE 可继续按既有路径；DRAFT 非 1 又可能被旧服务发布，
  因此回滚是治理决策并需记录风险。
- **取代关系**：本 ADR 收口 ADR-0017 决策 5 的 `per_user_limit>1` known gap
  （从“未实现能力”改为“明确不支持并拒绝新写入”）；不 supersede
  ADR-0017 其余库存/准入决策，也不改变 ADR-0052 的恢复协议。

## 验证

- **SECK-LIMIT-01**：unit 错误分类/消息/优先级 + 真实 MySQL+Redis
  Create/Update 0/-1/>1/缺失的零写入、接受 1、legacy DRAFT 正常更新。
- **SECK-LIMIT-02**：Vitest 挂载 admin-web；创建表单必须渲染只读固定 1 且
  没有可编辑的 `per_user_limit` 控件（该断言在 HEAD 必须红）；创建/编辑
  payload 恒为 1；legacy 旧值提示、显式确认、未确认无请求、确认状态不跨
  对话框/行泄露、服务端仍权威。
- **SECK-LIMIT-03**：真实 MySQL+Redis DRAFT legacy=2 发布拒绝且 0 副作用；
  只读审计查询列出所有非 1 且不改数据。
- **SECK-LIMIT-04**：真实 MySQL+Redis 并发/重复准入（含 legacy ACTIVE=2）
  仍只有一个资格/一次 Redis 库存扣减；既有恢复回归。
- **SECK-LIMIT-05**：新增真实 MySQL pricing 回归
  (`promotion_per_user_limit_integration_test.go`) 证明 `CreateCampaign`/
  `CreatePromotion` 仍接受并持久化非 1；无 Promotion production/UI/API/type
  源文件 diff、无 schema/proto/event/migration 改动；现有 pricing/admin-web
  测试与类型检查通过。
- **SECK-LIMIT-06**：Release 目标库只读审计的逐候选 disposition 由
  human/operator 在 Release 证据填写（READY/ACTIVE accept；DRAFT repair 仅
  经正常更新；非 DRAFT 存储值 repair 另开 change）；若 human 明确豁免，
  只记录豁免并保留未验证/有引用状态，不写成审计通过。
- 高风险流程：独立 PRE-REVIEW 与 CODE-REVIEW；AC 状态由审查者写，作者只
  提供 check refs/证据。没有独立 oracle 证明产品意图的部分（例如目标库
  逐行历史 disposition）在 Release 前保持未验证/待人工决定，不写成已验证。
- 不声称 T/US 审计完成、不声称 `per_user_limit>1` 已支持、不把“跳过审计”
  写成“审计通过”。

## 后果

- 运营不能再创建“每人多件”的虚假配置；已有 legacy 非 1 需按审计 disposition
  处理，DRAFT 必须先显式改到 1。API 调用方若长期依赖 >1 会开始收到明确
  拒绝，需要更新调用方/文档。
- 运行时资格/库存/订单/支付行为不变，无性能成本；admin UI 更简单但多一个
  legacy 确认步骤。历史 READY/ACTIVE 行可以继续运行，审计记录承担披露责任。
- 若产品未来要真正支持 `per_user_limit>1`，必须新开 Spec/ADR，设计多资格、
  订单数量/库存/恢复/事件协议，并更新本 ADR；不能把本 gate 临时放宽作为
  “支持多件”。本 ADR 不提供永久 flag 或双路径。
- 无自动迁移/收口日期；历史数据的 disposition 进入 Release 证据。本 change
  不提供 READY/ACTIVE 原地 repair；若需要，必须另开带 token/库存协议的
  Spec/ADR，不能以 operator SQL 或 warmup 代替。
